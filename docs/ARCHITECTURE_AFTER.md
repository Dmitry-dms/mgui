# MGUI — как устроен кадр после рефакторинга

> Снимок после глав 1–10 (ветка `refactor/render`).
> Схема «до» — в [`ARCHITECTURE.md`](ARCHITECTURE.md).

## 1. Карта модулей и интерфейсов

```
┌──────────────────────────────────────────────────────────────────────────────┐
│                          examples  (package main)                           │
│  main.go    окно GLFW, цикл кадра, флаги (-screenshot/-font/-width)          │
│             ассеты в examples/assets                                        │
│  использует только публичный API: backendgl.NewRenderer, TextureFromImage   │
└──────────┬───────────────────────────────────────────────────────┬───────────┘
           │ ui.* (текущий контекст)                              │ ui.SetRenderer
           ▼                                                      ▼
┌────────────────────────────── ui  (корень модуля) ───────────────────────────┐
│  currentContext — переключаемый, не жёсткий синглтон                        │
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
                                                     │ backend/null (JSON)      │
                                                     └──────────────────────────┘
```

### Границы интерфейсов

| Граница | Тип Go | Кто реализует | Что передаётся |
|---|---|---|---|
| UI → бэкенд | `UiRenderer` | `gl.Renderer`, `null.Renderer` | `NewFrame()`, `Draw(size, render.DrawList)` |
| Текстуры | `render.Texture` + `render.TextureManager` | `gl.Renderer` | opaque ID, размер, UV |
| Внутри UI | `widgets.Widget` | виджеты | состояние и bbox |
| Платформа | интерфейса пока нет | GLFW напрямую | события → `ui.Io` |
| Контракт кадра | `render.DrawList` | строит `draw`, потребляет бэкенд | вершины, индексы, батчи |

## 2. Один кадр

```
 main loop (examples)
   │
   ├─1 glfw.PollEvents ─────────────► callbacks → ui.Io
   │                                   (MousePos делится на DPI)
   ├─2 gl.Clear
   ├─3 ui.NewFrame(w,h)                      [ui.Context]
   │      ├─ UpdateMouseInputs
   │      ├─ DeltaTime = now - lastFrame (clamp 0.25s)
   │      ├─ widgetsCache.SetFrame(n)
   │      └─ renderer.NewFrame()
   │
   ├─4 ui.BeginWindow("demo", &open)
   │      ├─ windowCache / pending position+size
   │      ├─ WidgetSpace: cursor, ClipRect, Row/Column стеки
   │      ├─ фон и тулбар → wnd.buffer (draw.CmdBuffer)
   │      └─ SeparateBuffer
   │
   ├─5 виджеты: ui.Text / Button / Image / ...
   │      ├─ ID: resolveID (PushID/PopID, авто по call site)
   │      ├─ widgetsCache: состояние по ID (TTL/LRU)
   │      ├─ draw: примитивы/глифы → render.Vertex + []uint32
   │      ├─ SendToBuffer: относительные индексы + база вершин
   │      └─ SeparateBuffer: клип = пересечение Rect'ов,
   │                          склейка с предыдущим батчем по
   │                          (texture, pipeline, clip, screenPxRange)
   │
   ├─6 ui.EndWindow()
   │      ├─ delayedWidgets (tooltip/context menu)
   │      ├─ selection
   │      └─ SeparateBuffer (flush)
   │
   ├─7 ui.EndFrame(w,h)                      [ui.Context]
   │      ├─ frameBuffer.Reset + FrameInfo{w,h,DPI,SRGB}
   │      ├─ Append(window.List) + Append(globalBuffer.List)
   │      ├─ renderer.Draw(size, frameBuffer)   ← один вызов на кадр
   │      └─ widgetsCache.Prune(600, 10000)
   │
   ├─8 gl.Renderer.Draw                      [backend/gl]
   │      ├─ BindVertexArray (создан один раз в NewRenderer)
   │      ├─ один upload вершин и индексов (STREAM_DRAW)
   │      ├─ uniform-локации из кэша
   │      └─ для каждого батча:
   │            BindTexture(TextureID), pipeline → textureType,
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
        │  один VBO/EBO upload, scissor на батч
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
| глобальный `uiCtx` | переключаемый `currentContext` + `SetCurrentContext` |
| `DeltaTime = 1/60` | реальное время кадра с клампом |
| кэш виджетов рос вечно | TTL + LRU-лимит |
| строковые ID вручную | `PushID/PopID`, авто-ID по call site |
| стиль менялся глобально | стек `PushStyle/PopStyle`, `DefaultStyle` не мутируется |
| бэкенд в `examples` | `backend/gl` + `backend/null` |
| нет golden-тестов | скриншот + JSON-кадр `backend/null` |

## 5. Что осталось за пределами плана

1. **sRGB** — текстуры/блендинг пока линейные.
2. **Полное удаление current context** — API всё ещё пакетный; цель — методы `c.BeginWindow(...)`.
3. **Платформенный слой** — GLFW вызывается из примера напрямую; wasm-порт вне области.
4. **Vulkan/DX12** — только после стабилизации GL-контракта.
5. **LICENSE** — не выбран.
6. **Косметика примеров** — закомментированные эксперименты в `examples/main.go`.
