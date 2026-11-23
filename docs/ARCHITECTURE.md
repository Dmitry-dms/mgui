# MGUI — как устроен кадр (состояние до главы 3)

> Схема зафиксирована на коммите `57c35d9` (ветка `refactor/render`).
> Пакет `render` уже существует, но в старом пути отрисовки ещё не используется.
> После рефакторинга здесь появится вторая схема — «как стало».
>
> **Обновление после главы 3:** `CmdBuffer` теперь производит `render.DrawList`,
> `UiRenderer.Draw` принимает `render.DrawList`, а `draw` больше не импортирует
> `widgets`/`fonts`. Эта схема остаётся снимком «до миграции»; итоговая схема
> появится после завершения плана.

## 1. Карта модулей и интерфейсов

```
┌──────────────────────────────────────────────────────────────────────────────┐
│                          examples  (package main)                           │
│                                                                              │
│  main.go    окно GLFW, цикл кадра, колбэки ввода, загрузка ассетов          │
│  opengl.go  GLRender  ── реализует UiRenderer                               │
│             Texture   ── реализует utils.Texture                            │
│  glfw.go    glfwHandler, маппинг клавиш/кнопок                              │
└──────────┬──────────────────────────────────────────────────────┬────────────┘
           │ ui.NewFrame / BeginWindow / Text / ...               │ ui.AddRenderer
           ▼                                                      ▼
┌────────────────────────────── ui  (корень модуля) ───────────────────────────┐
│                                                                              │
│  uiCtx — глобальный Context (context.go)                                    │
│   ├── Io                сырой ввод + clicked / released / delta             │
│   ├── Window            окно: x/y/w/h, toolbar, mainWidgetSpace             │
│   ├── WidgetSpace       курсор, clip rect, скролл, Row/Column стеки         │
│   ├── widgetsCache      состояние виджетов по строковому ID                 │
│   ├── windowCache       окна по имени                                       │
│   ├── CurrentStyle      styles.Style                                        │
│   └── renderer          UiRenderer  ◄══ ЕДИНСТВЕННЫЙ интерфейс UI→бэкенд    │
│                                                                              │
│  BeginWindow/EndWindow, Text/Button/Image/... — процедурный фасад           │
└───────┬───────────────────────────┬────────────────────────────┬─────────────┘
        │ widgets.Widget            │ draw.CmdBuffer / Clip       │ fonts.Font
        ▼                           ▼                             ▼
┌───────────────────┐      ┌──────────────────────┐      ┌──────────────────────┐
│ widgets           │      │ draw                 │      │ fonts                │
│                   │      │                      │      │                      │
│ Widget (interface)│      │ CmdBuffer            │      │ Font                 │
│ baseWidget        │      │ DrawCall             │      │ CharInfo             │
│ Button, Text,     │      │ ClipRectCompose      │      │ bitmap/MSDF атлас    │
│ Slider, Editor…   │      │ CreateText/Rect/…    │      │ метрики текста       │
└───────────────────┘      └──────────────────────┘      └──────────────────────┘

utils: Rect, Vec2, Stack, а также интерфейс utils.Texture
       (Width/Height/Bind/Unbind/IsValid/OpenglId/UV)
       └── реализация: examples.Texture (GL-текстура), invalidTexture (пустая)

render (НОВОЕ, пока не подключено): Vertex, Batch, DrawList, Rect, ClipStack,
       TextureID, PipelineID — целевой контракт для главы 3.
```

### Границы интерфейсов

| Граница | Тип Go | Кто реализует | Что через неё проходит |
|---|---|---|---|
| UI → бэкенд | `UiRenderer` (`context.go`) | `examples.GLRender` | `NewFrame()`, `Draw(size, draw.CmdBuffer)` |
| UI/шрифты → текстура | `utils.Texture` | `examples.Texture` | `OpenglId()`, `Bind()`, `UV()` |
| Внутри виджетов | `widgets.Widget` | `Button`, `Text`, `Image`… | bounding box, цвет, render info |
| Платформа | **интерфейса нет** | GLFW напрямую + `ui.GetIo()` | события мыши/клавиатуры/скролла |
| Будущий контракт | `render.DrawList` | пока никто | вершины, индексы, батчи, клипы |

## 2. Инициализация (один раз)

```
main()
 ├─ glfw.Init → glfw.CreateWindow → MakeContextCurrent → SwapInterval(1)
 ├─ window.SetSizeCallback / KeyCallback / CursorPos / MouseButton / Scroll
 ├─ gl.Init()
 ├─ NewGlRenderer()                 [examples]
 │     ├─ //go:embed gui.glsl
 │     └─ NewShaderProgramFromSource → CreateProgram → gl.CreateProgram/Link
 ├─ ui.AddRenderer(front)            [ui]  → uiCtx.renderer = front
 ├─ ui.SetChangeCursorFunc(setCursor)
 ├─ sprite_packer.GetSpriteSheetFromFile("atlas.json", "debug.png")
 │     └─ UploadRGBATextureFromMemory → examples.Texture (GL texture)
 ├─ initializeFont(fontPath, 40)
 │     ├─ fonts.NewFont(ttf, size, dpi, 32, 256) → bitmap-атлас
 │     ├─ font.Texture = spritePackerAtlas
 │     └─ ui.AddFont(font)            → uiCtx.font
 └─ цикл кадра
```

## 3. Один кадр простого окна

Код, который рассматриваем:

```go
ui.NewFrame([2]float32{w, h})
ui.BeginWindow("demo", &open)
ui.Text("hello", "Hello", ui.DefaultTextFlag)
ui.EndWindow()
ui.EndFrame([2]float32{w, h})
```

Последовательность:

```
 main loop (examples)
   │
   ├─1 glfw.PollEvents ─────────────► GLFW callbacks (examples/main.go)
   │                                    MousePos / MouseBtn / Key / Scroll
   │                                        │
   │                                        ▼
   │                                    ui.Io  (сырое состояние)
   │
   ├─2 gl.ClearColor + gl.Clear
   │
   ├─3 ui.NewFrame(w,h)                          [ui.Context]
   │      ├─ io.UpdateMouseInputs()   → MouseClicked/Released/DoubleClicked/Delta
   │      ├─ renderer.NewFrame()      [UiRenderer]  (сейчас пустой)
   │      └─ io.SetDisplaySize(w,h)
   │
   ├─4 ui.BeginWindow("demo", &open)             [ui.Context]
   │      ├─ windowCache.Get("demo")
   │      │     └─ нет → NewWindow(x,y,900,500) + запись в кэш
   │      ├─ drag/resize окна (читает ui.Io.MousePos / MouseDelta)
   │      ├─ пересчёт mainWidgetSpace: x/y/w/h, cursor, ClipRect
   │      ├─ windowStack.Push(wnd)
   │      ├─ DrawRoundedRect(фон окна)  ─┐
   │      ├─ DrawRoundedRect(toolbar)   ─┼─► wnd.buffer (draw.CmdBuffer)
   │      └─ SeparateBuffer(...)        ─┘   → DrawCall[0] {texId, clip, type}
   │
   ├─5 ui.Text("hello", "Hello", flag)           [ui.Context]
   │      ├─ widgetsCache.Get("hello")
   │      │     └─ нет → widgets.NewText(...) + запись в кэш
   │      ├─ fonts: посчитать ширину/высоту, UV глифов
   │      ├─ WidgetSpace.UpdateWidgetPosition(...)
   │      │     ├─ cursor → x,y (вертикальный поток) или HybridLayout (Row)
   │      │     ├─ clip = пересечение clip окна и clip виджет-спейса
   │      │     └─ сдвиг курсора на размер виджета
   │      ├─ draw.CreateText(...) → vertices[] + indices[]  (9 float на вершину)
   │      ├─ wnd.buffer.SendToBuffer(vertices, indices)
   │      └─ wnd.buffer.SeparateBuffer(font.Texture, clip, "bitmap")
   │                                        └─► DrawCall[1]
   │
   ├─6 ui.EndWindow()                            [ui.Context]
   │      ├─ solveTextSelection, сброс выделения
   │      ├─ delayedWidgets: tooltip / context menu
   │      ├─ windowStack.Pop()
   │      ├─ checkVerScroll()
   │      └─ SeparateBuffer(...)  — добить хвост
   │
   ├─7 ui.EndFrame(w,h)                          [ui.Context]
   │      ├─ findHoveredWindow()
   │      ├─ for each window:
   │      │     renderer.Draw(w,h, *wnd.buffer)   [UiRenderer]
   │      │     wnd.buffer.Clear()               (capacity сохраняется)
   │      ├─ if globalBuffer не пуст → renderer.Draw(globalBuffer)
   │      └─ reset: ScrollX/Y, ActiveWidget, PressedKey, модификаторы
   │
   ├─8 GLRender.Draw(w,h, buffer)                [backend, examples/opengl.go]
   │      ├─ shaderProgram.Use()
   │      ├─ GenBindVAO()                        (новый VAO на каждый Draw)
   │      ├─ bind VBO/EBO + gl.BufferData(STREAM_DRAW)
   │      │     ├─ vertices: len*4 байт
   │      │     └─ indices : len*4 байт
   │      ├─ uniform uProjection = ортопроекция под w×h
   │      ├─ Enable(SCISSOR_TEST)
   │      └─ for each DrawCall:
   │            ├─ TexId != 0 → ActiveTexture/BindTexture + uniform Texture
   │            ├─ Type == "msdf" → textureType = 1, иначе 0
   │            ├─ gl.Scissor(clipRect)          (Y переворачивается here)
   │            └─ gl.DrawElements(TRIANGLES/LINES, Elems, UNSIGNED_INT, ...)
   │      └─ DeleteVertexArrays, shaderProgram.Detach()
   │
   └─9 window.SwapBuffers()                      [platform]
```

## 4. Куда течёт одна вершина

```
widgets.Text (состояние + метрики)
        │
        ▼
draw.CmdBuffer.CreateText
        │  vertices: [x, y, r, g, b, a, u, v, texId] × N
        ▼
CmdBuffer.Vertices []float32   +   Indices []int32
        │
        ▼
CmdBuffer.SeparateBuffer(tex, clip, type)
        │  DrawCall{Elems, IndexOffset, TexId, Type, ClipRect}
        ▼
Window.buffer (CmdBuffer)
        │
        ▼
UiRenderer.Draw → GLRender.Draw
        │
        ▼
VBO/EBO + gl.DrawElements → framebuffer → SwapBuffers
```

## 5. Что видно на схеме как проблема

1. **Батч на каждый виджет.** `SeparateBuffer` вызывается из `Text`, `Image`, `Button`, скроллбара и т.д. — десятки draw call'ов там, где хватило бы единиц.
2. **Каждое окно рисуется отдельным `Draw`.** `EndFrame` вызывает `renderer.Draw` для каждого окна плюс для `globalBuffer` → полная перезаливка VBO/EBO несколько раз за кадр.
3. **Контракт протекает.** `CmdBuffer` несёт `TexId uint32`, `Type string`, шаг вершины 9 float; бэкенд обязан всё это знать.
4. **Клип считается в `draw`, а не в layout.** `SeparateBuffer` пересекает прямоугольники сам, причём с ошибками.
5. **Платформа не абстрагирована.** `examples` напрямую вызывает GLFW и пишет в `ui.Io`; для wasm — отдельная копия.
6. **`render.DrawList` пока не используется.** Он существует и покрыт тестами, но старый путь идёт мимо него.

Именно это меняет глава 3: `CmdBuffer` начнёт производить `render.DrawList`,
а `draw` перестанет импортировать `widgets`.

---

**Актуальная схема после рефакторинга:** [`ARCHITECTURE_AFTER.md`](ARCHITECTURE_AFTER.md).
