# MGUI — как устроен кадр после рефакторинга

> Снимок после глав 1–10 и пост-плана: method API и sRGB (ветка `refactor/render`).
> Схема «до» — в [`ARCHITECTURE.md`](ARCHITECTURE.md).

## 1. Карта модулей и интерфейсов

```
┌──────────────────────────────────────────────────────────────────────────────┐
│                          examples  (package main)                           │
│  main.go    окно через platformglfw, цикл кадра, флаги (-screenshot/-font/-width) │
│             ассеты в examples/assets                                        │
│  использует только публичный API: platformglfw.NewWindow, backendgl.NewRenderer │
└──────────┬───────────────────────────────────────────────────────┬───────────┘
           │ c.* методы UiContext                                 │ c.SetRenderer
           ▼                                                      ▼
┌────────────────────────────── ui  (корень модуля) ───────────────────────────┐
│  UiContext — явный объект; глобального current context нет                   │
│   ├── Io                ввод, DPI-масштабирование мыши, DeltaTime           │
│   ├── Window/WidgetSpace курсор, Row/Column, VSpace, ClipRect               │
│   ├── widgetsCache      TTL 600 кадров + LRU-лимит 10 000                   │
│   ├── idStack           PushID/PopID + авто-ID по call site                 │
│   ├── styleStack        PushStyle/PushStyleVar, DefaultStyle не мутируется  │
│   └── renderer          UiRenderer ◄══ контракт UI → бэкенд                 │
│                                                                              │
│  frameBuffer render.DrawList — сюда сливаются все окна за кадр              │
└───────┬──────────────────────────┬────────────────────────────┬──────────────┘
        │ widgets.Widget           │ draw.CmdBuffer              │ render.Texture
        ▼                          ▼                             ▼
┌────────────────────┐   ┌────────────────────────┐   ┌────────────────────────┐
│ widgets            │   │ draw                   │   │ render                 │
│                    │   │                        │   │                        │
│ состояние виджетов │   │ Glyph, примитивы       │   │ DrawList / Vertex      │
│ кэш, Row/Column    │   │ CmdBuffer → DrawList   │   │ Batch / Rect / Clip    │
│ ничего не рисует   │   │ склейка батчей         │   │ Texture / TextureMgr   │
│                    │   │ без widgets/fonts      │   │ без GL и widgets       │
└────────────────────┘   └────────────────────────┘   └───────────┬────────────┘
                                                                  │ DrawList
                                                     ┌────────────┴─────────────┐
                                                     │ backend/gl               │
                                                     │  RGBA16F offscreen       │
                                                     │  → resolve в sRGB        │
                                                     │ backend/null (JSON)      │
                                                     └──────────────────────────┘
```

### Границы интерфейсов

| Граница | Тип Go | Кто реализует | Что передаётся |
|---|---|---|---|
| UI → бэкенд | `UiRenderer` | `gl.Renderer`, `null.Renderer` | `NewFrame()`, `Draw(size, render.DrawList)` |
| Текстуры | `render.Texture` + `render.TextureManager` | `gl.Renderer` | opaque ID, размер, UV, `ColorSpace` |
| Внутри UI | `widgets.Widget` | виджеты | состояние и bbox |
| Платформа | `platform.Window` | `platformglfw.Window` | события → `ui.Io`, размеры, DPI/cursor |
| Контракт кадра | `render.DrawList` | строит `draw`, потребляет бэкенд | вершины, индексы, батчи |

## 2. Один кадр

```
 main loop (examples)
   │
   ├─1 window.PollEvents ──────────► callbacks → ui.Io
   │                                   (MousePos делится на DPI)
   ├─2 gl.Clear
   ├─3 c.NewFrame(w,h)                       [UiContext]
   │      ├─ UpdateMouseInputs
   │      ├─ DeltaTime = now - lastFrame (clamp 0.25s)
   │      ├─ widgetsCache.SetFrame(n)
   │      └─ renderer.NewFrame()
   │
   ├─4 c.BeginWindow("demo", &open)
   │      ├─ windowCache / pending position+size
   │      ├─ WidgetSpace: cursor, ClipRect, Row/Column стеки
   │      ├─ фон и тулбар → wnd.buffer (draw.CmdBuffer)
   │      └─ SeparateBuffer
   │
   ├─5 виджеты: c.Text / c.Button / c.Image / ...
   │      ├─ ID: resolveID (PushID/PopID, авто по call site)
   │      ├─ widgetsCache: состояние по ID (TTL/LRU)
   │      ├─ draw: примитивы/глифы → render.Vertex + []uint32
   │      ├─ SendToBuffer: относительные индексы + база вершин
   │      └─ SeparateBuffer: клип = пересечение Rect'ов,
   │                          склейка с предыдущим батчем по
   │                          (texture, pipeline, clip, screenPxRange)
   │
   ├─6 c.EndWindow()
   │      ├─ delayedWidgets (tooltip/context menu)
   │      ├─ selection
   │      └─ SeparateBuffer (flush)
   │
   ├─7 c.EndFrame(w,h)                       [UiContext]
   │      ├─ frameBuffer.Reset + FrameInfo{w,h,DPI,SRGB}
   │      ├─ Append(window.List) + Append(globalBuffer.List)
   │      ├─ renderer.Draw(size, frameBuffer)   ← один вызов на кадр
   │      └─ widgetsCache.Prune(600, 10000)
   │
   ├─8 gl.Renderer.Draw                      [backend/gl]
   │      ├─ BindVertexArray (создан один раз в NewRenderer)
   │      ├─ один upload вершин и индексов (STREAM_DRAW)
   │      ├─ uniform-локации из кэша
   │      ├─ sRGB-путь: Clear прозрачного RGBA16F FBO → батчи (linear blend)
   │      ├─ resolve: fullscreen triangle, linear → sRGB, alpha-композит
   │      │            поверх уже нарисованной сцены
   │      └─ для каждого батча:
   │            BindTexture(TextureID; sRGB8_ALPHA8 декодирует на сэмпле),
   │            pipeline → textureType, uSRGB (декод вершинных цветов),
   │            uScreenPxRange для MSDF, Scissor(Clip),
   │            DrawElements(TRIANGLES/LINES)
   │
   └─9 window.SwapBuffers
```

## 3. Путь одной вершины

```
widgets.Text / Image / Button
        │
        ▼
draw.CmdBuffer (CreateTextGlyphs / CreateRect / ...)
        │  render.Vertex{Pos, UV, Color uint32} + []uint32
        ▼
SendToBuffer: индексы + база вершин → DrawList
        │
        ▼
SeparateBuffer → render.Batch{TextureID, PipelineID, Rect, IndexOffset, IndexCount}
        │
        ▼
UiContext.frameBuffer ← Append всех окон
        │
        ▼
UiRenderer.Draw → gl.Renderer
        │  один VBO/EBO upload, scissor на батч,
        │  linear blend в RGBA16F, затем sRGB resolve
        ▼
GPU → SwapBuffers
```

## 4. Что изменилось по сравнению со схемой «до»

| Было | Стало |
|---|---|
| `CmdBuffer` с `TexId uint32` и `Type string` | `render.DrawList` с `TextureID` и `PipelineID` |
| батч на каждый виджет | склейка по состоянию, 10k прямоугольников → 1 батч |
| `Draw` на каждое окно + `globalBuffer` | один `Draw` и один upload на кадр |
| клип — эвристика в `draw` | `render.Rect.Intersect`, пустые клипы отбрасываются |
| `utils.Texture`-интерфейс с GL-методами | `render.Texture` (ID + размер + UV) |
| `uiCtx` — глобальный синглтон | `UiContext` — явный объект, API на методах |
| блендинг в sRGB-пространстве | линейный `RGBA16F` таргет + sRGB resolve |
| `DeltaTime = 1/60` | реальное время кадра с клампом |
| кэш виджетов рос вечно | TTL + LRU-лимит |
| строковые ID вручную | `PushID/PopID`, авто-ID по call site |
| стиль менялся глобально | стек `PushStyle/PopStyle`, `DefaultStyle` не мутируется |
| бэкенд в `examples` | `backend/gl` + `backend/null` |
| нет golden-тестов | скриншот + JSON-кадр `backend/null` |

## 5. Что осталось за пределами плана

1. **Vulkan/DX12** — только после стабилизации GL-контракта.
2. **LICENSE** — не выбран.
3. **HiDPI-рендер** — контракт окна уже отдаёт `ContentScale`, но UI пока рисует в логических пикселях.
4. **wasm** — платформенный слой готов к отдельной реализации, но порт вне области.
