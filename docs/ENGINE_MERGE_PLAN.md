# План объединения MGUI и Moon

> **Статус:** этапы 0–4 выполнены; реальный вынос модулей отложен до отдельного указания
> **Дата:** 2026-11-24
> **Ветка:** `refactor/render` (импорт выполнен прямо в неё)
> **Источник движка:** `D:\бэкап с флэшки\Dmitry-dms\moon` (ветка `ui`, коммит `a584c84`)

## 1. Короткий вывод

Объединять можно и логично: **Moon — это родительский проект, из которого MGUI был выделен в отдельный репозиторий**.
Последний коммит Moon так и называется: `Ui was removed to separate git project: .../mgui`.

Что это значит на практике:

- `pkg/ui` в Moon — **старая копия** UI, а не второй независимый UI. Её не надо переносить: текущий MGUI новее и чище.
- `pkg/fonts` и `pkg/sprite_packer` в Moon также дублируют текущие пакеты MGUI.
- Редактор Moon использует **imgui только для панелей**: demo-window, инспектор, выбор спрайта и вьюпорт. Игровое ядро (сцена, компоненты, рендер спрайтов, физика) от imgui не зависит.
- Движок — **прототип**, а не готовый продукт: основной цикл `Core.Run` в снапшоте в значительной степени закомментирован, обновление/рендер сцены отключены, редактор показывает в основном imgui-demo. Но код собирается: `go build ./cmd ./internal/... ./pkg/gogl/...` проходит (кроме `test/wasm`, который вне области).

Вывод: **да, объединяем в один монорепозиторий**, но не копированием всего подряд, а переносом игрового ядра и переписыванием редактора на MGUI с удалением imgui/SDL.

## 2. Что есть в Moon

| Пакет / файлы | Назначение | Состояние | Решение |
|---|---|---|---|
| `cmd/main.go` | точка входа | запускает `core.Window.Run()` | заменить на `cmd/editor` и `cmd/game` |
| `internal/core` | синглтон окна, цикл, смена сцен | цикл частично закомментирован, `changeScene(0)` отключён | переписать в `engine/app` без синглтона |
| `internal/scenes` | `GameWorld`, `EditorScene`, `Scene` | редактор на imgui, `LevelScene` закомментирован | перенести сцену, редактор переписать на MGUI |
| `internal/components` | `GameObject`, `Transform`, `SpriteRenderer`, `MouseControls` | рабочее, но есть баги (`SetColor` рекурсия, JSON через reflect) | перенести и почистить |
| `internal/renderers` | батчи спрайтов, камера, FBO, debug lines, imgui-рендереры | игровой рендер есть, imgui-рендеры лишние | разделить на `engine/render2d` и удалить imgui-часть |
| `internal/platforms` | GLFW/SDL + imgui backend | всё завязано на imgui IO | заменить на текущий `platform` + `backend/glfw` |
| `internal/listeners` | глобальные мышь/окно/клавиши | синглтоны, привязаны к GLFW | заменить на `ui.Io` + `engine/editor/input` |
| `internal/editor` | вьюпорт игры через `imgui.Image` | 43 строки | переписать на `ui.Image` |
| `internal/demo` | imgui demo | демо | удалить |
| `internal/physics2d` | AABB, circle, raycast, rigidbody | чистый Go, почти не интегрирован | перенести как `engine/physics2d` |
| `pkg/gogl` | текстуры, шейдеры, спрайты, камера, asset pool | рабочий прототип, есть легаси | портировать в `engine/render2d` / `engine/assets` |
| `pkg/ui` | старая копия MGUI | устарела | **удалить** |
| `pkg/fonts` | старая копия шрифтов | устарела | **удалить**, использовать `fonts/` |
| `pkg/sprite_packer` | старая копия упаковщика | устарела | **удалить**, использовать `sprite_packer/` |
| `pkg/math` | rotate/compare | мелочь | перенести в `engine/math` или `utils` |
| `assets/` | шейдеры, картинки, шрифты | нужно движку | перенести в корневой `assets/` |
| `saves/` | JSON сцены | хрупкий формат | заменить новым сценарием сцены |
| `test/` | wasm/ui/shapes/json_reflect | эксперименты | не переносить, кроме нужных идей |
| `*.exe`, `.idea`, `imgui.ini` | артефакты | мусор | не переносить |

## 3. Что удаляем и чем заменяем

### 3.1. imgui — полностью

Удалить:

- `internal/demo/*` — демо imgui;
- `internal/platforms/imgui_layer.go` — бэкенд imgui поверх OpenGL;
- `internal/platforms/sdl.go` — SDL-платформа (нужна была для imgui-примера; GLFW достаточно);
- `internal/renderers/OpenGL3.go` — imgui-рендерер для SDL;
- imgui-код из `internal/platforms/glfw.go`, `internal/core/core.go`, `internal/scenes/editor.go`, `internal/editor/game_window.go`, `internal/components/game_object.go`.

Замены:

| Было (imgui) | Станет (MGUI) |
|---|---|
| `imgui.Begin/End` | `c.BeginWindow` / `c.EndWindow` |
| `imgui.Text` | `c.Text` |
| `imgui.Button` | `c.Button` |
| `imgui.Image` | `c.Image` |
| `imgui.ImageButton` | новый `c.ImageButton` (добавить в MGUI) |
| `imgui.ColorPicker4` | новый `c.ColorEdit4` (добавить) |
| `imgui.DragFloat/DragFloat2/DragInt` | новые `c.DragFloat*` (добавить) |
| `imgui.ShowDemoWindow` | удалить |
| `imgui.BeginTable` | `Row`/`Column` или таблица на кнопках (MVP) |

### 3.2. Зависимости

Убрать из `go.mod` после переноса:

- `github.com/inkyblackness/imgui-go/v4`;
- `github.com/veandco/go-sdl2`;
- `github.com/nuberu/webgl` (только wasm-тест, не переносим);
- `github.com/pkg/errors` (заменить на `fmt.Errorf`/`errors`).

Оставить/унифицировать:

- `github.com/go-gl/gl` и `github.com/go-gl/glfw` — те же версии, что в MGUI;
- `github.com/go-gl/mathgl` — заменён локальным `engine/math` (vec2/3/4, mat4);
- `golang.org/x/image`, `golang.org/x/text` — уже есть в MGUI.

## 4. Целевая структура

```
mgui/                                module github.com/Dmitry-dms/mgui
├── (текущие пакеты UI: render, draw, widgets, fonts, styles, cache, utils,
│   sprite_packer, platform, backend/gl, backend/glfw, backend/null, uitest)
├── engine/
│   ├── app/          App: окно, цикл, время, сцены, ui-контекст
│   ├── scene/        Scene, World, GameObject, Transform, SpriteRenderer
│   ├── render2d/     интерфейс Renderer, Camera, Target
│   │   └── gl/       OpenGL-реализация (батчи спрайтов, FBO, debug lines)
│   ├── assets/       AssetStore, Texture/Shader/Sprite refs, пути от AssetRoot
│   ├── physics2d/    AABB, circle, raycast, rigidbody (чистый Go)
│   ├── editor/       панели редактора на MGUI, вьюпорт, инспектор
│   └── input/        преобразование ui.Io → мировые координаты вьюпорта
├── cmd/
│   ├── editor/       main редактора
│   └── game/         main рантайма (позже)
├── assets/           shaders/, images/, fonts/ (ресурсы движка)
├── saves/            сцены (позже — пользовательская папка)
├── examples/         демо MGUI (остаётся)
└── docs/
```

Почему `engine/`, а не `internal/`: позже эти пакеты нужно выносить в отдельные репозитории и подменять. `internal` этого не позволит.
Внутри `engine/render2d` можно держать `gl` как приватную реализацию, а публичный интерфейс — в `engine/render2d`.

## 5. Границы модулей на будущее

Чтобы потом было просто вынести/подменить:

```go
// engine/render2d
type Renderer interface {
    Begin(target *Target)
    Draw(world *scene.World, camera *Camera)
    DrawGizmos(gizmos []Gizmo, camera *Camera)
    End()
    CreateTarget(width, height int) (*Target, error)
    Dispose()
}
```

- `engine/scene`, `engine/physics2d`, `engine/assets` **не импортируют** `ui`, GLFW и GL.
- `engine/editor` импортирует `ui` и публичные интерфейсы движка.
- `engine/app` — единственное место, где соединяются `platform`, `backend/glfw`, `backend/gl`, `ui` и `render2d/gl`.
- UI (`render`, `draw`, `widgets`, корневой пакет) **не импортирует** `engine`.
- Позже: `github.com/Dmitry-dms/mgui` (UI), `github.com/Dmitry-dms/moon-engine`, `github.com/Dmitry-dms/moon-editor`; в разработке — `replace`.

## 6. Как соединяется рендер

### 6.1. Кадр редактора

```
platform.PollEvents
  → app.NewFrame(w,h)
  → scene.UpdateEditor(dt)
  → render2d.Begin(sceneTarget)          // FBO
      render2d.Draw(world, camera)        // спрайты
      render2d.DrawGizmos(...)            // сетка/выделение
  → render2d.End()
  → ui.NewFrame(w,h)
      editor.DrawUI(ctx)                  // панели + c.Image(sceneTarget.Texture)
  → ui.EndFrame(w,h)                      // UI-композит поверх default framebuffer
  → platform.SwapBuffers
```

- Игровая сцена рисуется в **отдельный FBO**.
- Редактор показывает его как обычную текстуру через `c.Image("viewport", w, h, tex)`.
- MGUI уже умеет композитить UI поверх сцены (sRGB resolve), это готово.
- В режиме Play можно рисовать игру сразу в default framebuffer, а UI — как HUD поверх.

### 6.2. Текстура вьюпорта

Нужен публичный `render.Target` (FBO + color texture), который:

- создаёт FBO и текстуру нужного размера;
- отдаёт `render.Texture` для `c.Image`;
- умеет `Bind/Unbind` для игрового рендера;
- корректно работает с sRGB.

Рекомендация: color attachment — `GL_SRGB8_ALPHA8`.
Тогда MGUI-сэмплер сам декодирует её в linear, а resolve закодирует обратно.
Игровой рендер пока легаси (блендинг в sRGB), но непрозрачные спрайты будут выглядеть корректно; единый color pipeline — отдельная задача после MVP.

### 6.3. Состояние GL

Два рендерера используют один контекст. Нужно зафиксировать порядок:

1. игровой проход: свой VAO/VBO/шейдер → `End()` сбрасывает состояние;
2. UI-проход: `backend/gl` сам привязывает VAO/шейдер/FBO и выставляет blend/scissor.

Нельзя оставлять включённым `SCISSOR_TEST`, чужой `glUseProgram` или чужой FBO между проходами. Для этого `render2d.Backend.End()` должен явно сбрасывать VAO, программу, scissor и framebuffer.

## 7. Ввод и редактор

Сейчас в Moon глобальные `internal/listeners` и `GetOrthoX/Y` завязаны на GLFW и окно.

План:

- убрать `internal/listeners` как глобальный синглтон;
- в `engine/editor` брать `ui.Io` и прямоугольник вьюпорта;
- переводить координаты:
  ```
  local = mouse - viewportMin
  ndc   = (local / viewportSize) * 2 - 1
  world = inverse(camera.Projection * camera.View) * ndc
  ```
- клики/перетаскивание обрабатывать только если мышь над вьюпортом и UI не захватил её (`ui` уже знает hovered/active);
- `MouseControls` (pickup/place) переписать на эти координаты;
- клавиши Play/Pause/Delete брать из `ui.Io`, а не из GLFW.

## 8. Этапы работ

### Этап 0. Ветка и импорт (0.5–1 день)

- [x] Импортировать Moon в `engine/` через `git subtree` в текущую ветку `refactor/render`.
- [x] Удалить `engine/pkg/ui`, `engine/pkg/fonts`, `engine/pkg/sprite_packer`, `engine/internal/demo`, `engine/internal/platforms`, `engine/internal/core`, `engine/internal/editor`, `engine/internal/listeners`, `engine/internal/renderers/OpenGL3.go`, `engine/test/`, `engine/cmd`, `.idea`, бинарники, `imgui.ini`.
- [x] Убрать вложенный `engine/go.mod`/`go.sum`, переписать импорты на `github.com/Dmitry-dms/mgui/engine/...`.
- [x] Унифицировать зависимости: `go-gl/gl`, `go-gl/glfw` версии MGUI; `mathgl` заменён на `engine/math`.
- [x] Удалить imgui из кода и ассетов: импортов `imgui-go` больше нет.
- [x] Удалить старые шейдеры `imgui.glsl`, `gui.glsl`, `fonts.glsl`; оставить `default.glsl` и `debugLine2D.glsl`.
- [x] `go build ./engine/...` и `go test ./engine/...` проходят.
- [x] `engine/README.md` описывает статус импорта.

**Готово, когда:** `go build ./engine/...` проходит без imgui, дубли UI удалены, импорты используют новый module path.

**Фактический результат этапа 0**

- импорт: коммит `c9a700f` (`Add 'engine/' from commit 'a584c84'`);
- `go build ./engine/...` — успешно;
- `go test ./engine/...` — успешно (тест физики);
- `go vet ./engine/...` пока даёт легаси-предупреждения: json-теги на неэкспортируемых полях, недостижимый код в `game_object.go`. Это исправляется на этапе 1 вместе с DTO сцены;
- остались только комментарии, упоминающие imgui; кода и зависимостей нет.


### Этап 1. Игровое ядро без UI (2–3 дня) — MVP выполнен

- [x] `engine/scene`: базовые `GameObject`, `Transform`, `Sprite`, `World`; ID, добавление, порядок. DTO и `Save/Load` — на этапе 3.
- [x] `engine/assets`: `Store` с настраиваемым корнем и внешним `TextureLoader`; без глобального `init()`.
- [x] `engine/render2d`: камера, FBO `Target` (sRGB8), батчи спрайтов по текстуре, шейдер, `render.Texture` для UI. Debug/grid ещё не перенесены.
- [x] `engine/physics2d`: примитивы и тесты перенесены из `internal`, публичный путь `engine/physics2d/...`.
- [x] `engine/app`: явный `App` с `platform.Window` + `ui.UiContext`, колбэки `OnFrame`/`OnUI`/`AfterFrame`; синглтона `core.Window` больше нет.
- [x] `cmd/editor`: окно, один спрайт в FBO, `c.Image` с этим FBO, текст MGUI, скриншот-режим.

**Готово, когда:** редактор запускается, показывает спрайт во вьюпорте, `go test ./engine/...` покрывает сцену/физику, imgui нет.

**Фактический результат первого среза этапа 1**

- `go run ./cmd/editor` открывает окно: панель MGUI «Scene», текст и Mario из FBO;
- `go run ./cmd/editor -screenshot docs/editor.png -frames 5` сохраняет кадр;
- цикл вынесен в `engine/app`; физика — в `engine/physics2d`;
- `go build ./engine/... ./cmd/editor` и `go test ./engine/scene ./engine/assets ./engine/physics2d/...` проходят;
- старые `engine/internal/...` и `engine/pkg/gogl` пока остаются как источник для следующих шагов.

**Осталось на потом (не блокирует этап 2):**

- перенести `debug_draw`/`grid_lines` в `engine/render2d`;
- заменить `engine/pkg/gogl` спрайтшитами/assets внутри `engine/assets`;
- удалить переходные `engine/internal/{components,renderers,scenes}` после переноса нужных частей.

### Этап 2. Редактор на MGUI (3–5 дней) — закрыт

- [x] Панели: `Toolbar`, `Hierarchy`, `Viewport`, `Inspector`, `Assets` (базовые окна MGUI).
- [x] Иерархия: список объектов и выбор.
- [x] Инспектор: позиция/масштаб/цвет/z-index через `DragFloat`/`DragFloat2`/`ColorEdit4`.
- [x] Ассеты: сетка превью на `Image`; клик создаёт объект.
- [x] Play/Pause/Step: переключатели, `World.Update` с velocity и bounce, счётчик кадров.
- [x] Добавлены `DragFloat`, `DragFloat2`, `ColorEdit4`; `ImageButton` пока не нужен — ассеты используют `Image`.
- [x] Вьюпорт: клик выбирает объект по AABB, панорама СКМ/ПКМ, зум колесом; `ScreenToWorld` учитывает позицию и zoom камеры.
- [x] Ассеты: drag-and-drop превью во вьюпорт, клик создаёт объект в центре.
- [x] Play/Pause/Step работают на копии мира (`World.Clone`), editor-мир не меняется.
- [x] Aspect-fit/letterbox: `c.ImageAspect` + `c.ContentRect`, клики/зум/дроп пересчитываются в координаты FBO.
- [x] Полировка тулбара: кнопки фиксированного размера через `Button`+`Label`, `RowGap` теперь реально раздвигает элементы.

**Готово, когда:** можно создать спрайт, подвинуть/масштабировать/перекрасить, выбрать другой спрайт, нажать Play и увидеть симуляцию.

**Фактический результат первого среза этапа 2**

- `go run ./cmd/editor` открывает пять панелей; Mario виден во вьюпорте;
- выбор в иерархии и кликом по вьюпорту, редактирование transform/color/z через `DragFloat`;
- клик или drag-and-drop превью ассета создаёт объект;
- камера: панорама СКМ/ПКМ, зум колесом;
- Play/Step работают на копии мира, editor-мир не меняется;
- вьюпорт вписан в панель с letterbox, панорама/зум/выбор работают в координатах FBO;
- тулбар: кнопки `Play`/`Pause`, `Step`, `Reset` фиксированной ширины с зазором;
- `docs/editor.png` обновлён; golden MGUI не изменился.

### Этап 3. Сцена, сохранение, гизмо (3–4 дня) — закрыт

- [x] Сетка и гизмо: `render2d.DrawGrid`, `DrawAxes`, `DrawOutline`; рамка выделения и AABB-обводка solid-объектов.
- [x] JSON сцены v2: версия, стабильные ID, `next_id`, bounds, transform/velocity/solid/sprite; загрузка legacy-массивов.
- [x] `physics2d`: AABB-body, MTV-разрешение пересечений и импульс; `World.Update` двигает solid-объекты; debug-обводка коллайдеров.
- [x] Камера: панорама, зум, fit-to-view (`F` — выделение или весь `World.Bounds`).
- [x] Горячие клавиши: `Space` play/pause, `Delete`, `Ctrl+S`, `Ctrl+O`, `F`, `G` (сетка), `C` (коллайдеры).
- [x] Тулбар: Play/Pause, Step, Reset, Save, Load, Grid, Fit и статус сохранения.

**Готово, когда:** сцена сохраняется и загружается без потерь, Play/Pause работает на отдельном мире.

**Фактический результат этапа 3**

- `engine/scene` сохраняет и загружает JSON v2 с версией, `bounds`, `next_id`, стабильными ID и всеми полями объекта; legacy-массив читается без потерь.
- `Save`/`Load` в тулбаре и `Ctrl+S`/`Ctrl+O` работают с файлом сцены в `engine/saves`.
- `physics2d` содержит AABB-body, MTV и импульсное разрешение; solid-объекты сталкиваются в `World.Update`, состояние `solid` сохраняется в сцене.
- Во вьюпорте видны сетка, оси, рамка выделения и зелёные обводки коллайдеров; `G`/`C` переключают их.
- `F` вписывает выделенный объект или весь `World.Bounds`; `Space` переключает Play/Pause, `Delete` удаляет выбранное в редакторе.

### Этап 4. Модульность и вынос (2–3 дня) — закрыт

- [x] Удалены `engine/internal`, `engine/pkg/gogl`, `engine/pkg/math`; `physics2d/primitives` переведён на `engine/math` и локальный `Line2D`.
- [x] Границы проверяются `engine/app/boundary_test.go`: ядро UI не импортирует `engine`, а `scene`/`assets`/`app`/`physics2d` — GL/GLFW/`render2d`/`editor`.
- [x] Вынесены интерфейсы `render2d.SceneRenderer`, `assets.Source`, `platform.Window`; редактор работает через них.
- [x] CI: ядро собирается и тестируется без cgo, GL-часть — с MinGW; добавлены boundary-тесты.
- [x] Подготовлен сплит: [`docs/MODULE_SPLIT.md`](MODULE_SPLIT.md) с составом модулей, правилами и порядком выноса через `replace`.
- [ ] Реальный вынос модулей — отложен, выполнять только по отдельному указанию.

**Готово, когда:** `go list -deps` подтверждает границы, редактор собирается без imgui, можно начинать вынос модулей.

### Редактор после этапа 4 — сделано

- [x] Гизмо: угловые маркеры, перемещение объекта мышью, масштабирование от противоположного угла, Shift-привязка к 1/8 клетки.
- [x] Undo/Redo (64 снимка): drag, инспектор, создание, удаление, дублирование, загрузка сцены и переименование.
- [x] `Ctrl+D`, стрелки (1/10 px), переименование объекта в инспекторе, кнопки Duplicate/Delete.
- [x] Мультивыбор: Shift/Ctrl-клик, рамка выделения, групповое перемещение/удаление/дублирование.
- [x] Буфер обмена: `Ctrl+C`/`Ctrl+V` с нарастающим смещением, `Ctrl+A`.
- [x] Поворот: `Transform.Rotation`, повёрнутые спрайты, маркер поворота, hit-testing и масштабирование в локальных осях; rotation в JSON.
- [x] Видимость и блокировка: флаги `Hidden`/`Locked`, кнопки в иерархии и инспекторе, `H`/`L`, запрет редактирования locked-объектов; флаги в JSON.
- [x] Докинг панелей: пять зон, drag-to-dock с подсветкой и обменом зон, плавающие панели, кнопка Dock и блокировка ресайза у пристыкованных окон.
- [x] Шрифт редактора уменьшен до 17 px, тулбар расширен — подписи кнопок больше не выходят за границы.
- [x] Поиск по иерархии, импорт ассетов (`Rescan` сканирует `engine/assets/images`, drag & drop PNG/JPG копирует файл в ассеты и спавнит объект) и сетка превью с переносом строк.
- [x] Браузер сцен: path-поле, New/Save/Load/Find, список `.json`/`.txt` файлов и загрузка по клику; `Ctrl+N`.
- [x] Вложенные группы: дерево в иерархии с отступами и сворачиванием, Parent/Detach (`Ctrl+P`/`Ctrl+Shift+P`), перемещение/поворот/масштаб поддерева, каскадное удаление, дублирование и копирование с детьми; JSON v3 с полем `parent`.
- [x] Мультивыбор в инспекторе: выравнивание по шести краям и равномерное распределение по X/Y с переносом поддеревьев.
- [x] Префабы: сохранение выбранного поддерева в `engine/prefabs`, нормализация к началу координат, список и спавн с новыми ID в центре вьюпорта.
- [x] Физика для playtest: скорость в инспекторе, Static-платформы, гравитация мира, bounds сцены.
- [x] Мини-игра: игровой ввод, Player/Patrol/Trigger, follow-камера, счёт и HUD в тулбаре и поверх игрового кадра.
- [x] Stamp-кисть Paint: копирование выбранного объекта по сетке с линией и одним шагом undo.
- [x] Коллайдеры: custom offset/size, one-way платформы, триггеры и grounded по коллайдеру.
- [x] Sprite UV-редактор и анимация по sprite sheet: сетка `frames × rows`, клипы idle/run/jump/fall по движению объекта.
- [x] Тайлмап: сетка из атласа, палитра, кисть с линией и Undo, заливка области и стирание правой кнопкой; солидные тайлы с коллизией по объединённым рядам; автотайлинг 3×3; несколько слоёв с порядком и блокировкой; one-way слои-платформы; 45°-склоны (right/left) с односторонней коллизией.
- [x] Standalone-плеер `cmd/player`: загрузка сцены, HUD, пауза/рестарт, скриншоты; демо-уровень вынесен в `engine/demo`.
- [x] Вкладки инспектора Object/Sprite/Game и панели Assets Files/Tiles/Prefabs/Scenes: плотные панели разведены.
- [x] Состояние редактора между запусками: вкладки, сетка, докинг, атлас/слой, `ScenePath` (`engine/editor_state.json`).
- [x] Сборка standalone-плеера: `scripts/build-player.ps1` → `dist/player` (exe, assets, `demo.json`); ассеты ищутся рядом с exe.
- [x] `mathgl` заменён на `engine/math` (Vec2/3/4, Mat4, Ortho/Translate3D/Scale3D/Mul4); зависимость удалена из `go.mod`, скриншоты не изменились.
- [x] Документация управления: [`docs/EDITOR.md`](EDITOR.md), [`docs/PLAYER.md`](PLAYER.md).
- [x] Основа текстового конвейера: атлас 1:1, Open Sans + JetBrains Mono 16 px, целые квады,
  `NEAREST`, `fonts.Manager`; осталось — плотность виджетов и DPI: [`docs/FONT_PLAN.md`](FONT_PLAN.md).

## 9. Зависимости: было → станет

| Сейчас в Moon | Решение |
|---|---|
| `inkyblackness/imgui-go/v4` | удалить, заменить MGUI |
| `veandco/go-sdl2` | удалить, оставить GLFW |
| `nuberu/webgl` | не переносить (wasm-тест) |
| `pkg/errors` | заменить stdlib |
| `go-gl/glfw` (2021) | унифицировать с MGUI (2022) |
| `go-gl/gl` v4.2 | оставить, версия как в MGUI |
| `go-gl/mathgl` | заменён на `engine/math`, зависимость удалена |
| `x/image`, `x/text` | уже есть в MGUI, унифицировать |
| `pkg/ui`, `pkg/fonts`, `pkg/sprite_packer` | удалить, использовать текущие пакеты |

## 10. Риски

1. **Два рендера в одном контексте.** Утечка GL-состояния (scissor, program, FBO) → странные артефакты. Лечится явным `End()` и тестами.
2. **Координаты.** Игра снизу-слева, UI сверху-слева; ошибки на 1 px и перевёрнутая ось Y. Нужны тесты на mapping вьюпорта.
3. **sRGB.** Игровой рендер легаси; сначала компромисс, потом единый linear pipeline.
4. **Старый код.** В Moon есть баги и закомментированные ветки; переносить только рабочие части, не тащить demo.
5. **История git.** Импорт через subtree может быть капризным на Windows с кириллическим путём; fallback — копия + ссылка на исходный коммит.
6. **Дубли пакетов.** Если случайно оставить `pkg/ui`, начнётся расхождение двух UI. Удалить сразу.
7. **Сериализация.** Reflect-JSON и regex-парсер сцен не переживут редактор; заменить до первого сохранения.

## 11. Открытые вопросы

1. Сохраняем ли историю Moon через subtree или импортируем копией?
2. ~~Оставляем ли `mathgl` или сразу делаем `engine/math`?~~ Решено: `engine/math`.
3. Нужен ли SDL-бэкенд в будущем? По умолчанию — нет.
4. Делаем ли докинг панелей в MVP или простые окна MGUI?
5. Игровой рендер сразу в linear RGBA16F + resolve или на MVP в sRGB8?
6. Где хранить пользовательские сцены: `saves/` в репозитории или `%APPDATA%/moon`?

## 12. Рекомендуемый первый шаг

Начать с **этапов 0–1** и не трогать старый редактор:

1. импортировать движок;
2. удалить imgui-слои и дубли UI;
3. собрать `engine/scene`, `engine/render2d`, `engine/app`;
4. запустить `cmd/editor` с одним спрайтом в FBO и `c.Image`.

Это даст проверяемый фундамент: окно, игровой FBO, UI поверх него — без imgui и без попытки сразу воспроизвести старый редактор.
