# MGUI

![Редактор MGUI: Play, движение, прыжок, наскок на врага и сбор монет](docs/editor-demo.gif)

Immediate-mode GUI для Go поверх OpenGL. Не обёртка над Dear ImGui — своя
реализация: окна, виджеты, скролл, текст (bitmap и MSDF), редактор, контекстные
меню.

> **Статус:** идёт полный рефакторинг (ветка `refactor/render`).
> План и прогресс — в [`docs/REFACTOR_PLAN.md`](docs/REFACTOR_PLAN.md).

## Быстрый старт

Требования:

- Go 1.27+;
- **MinGW-w64** (cgo) — например, MSYS2 с `mingw-w64-x86_64-gcc`, `gcc` в `PATH`;
- GPU/драйвер с OpenGL 4.2.

```powershell
# из корня репозитория
go run ./examples
```

Редактор движка (первый вертикальный срез):

```powershell
go run ./cmd/editor
# старая сцена с Марио
go run ./cmd/editor -scene engine/saves/demo.json
# скриншот без ручного клика
go run ./cmd/editor -screenshot docs/editor.png -frames 8
```

Первый срез редактора: [`docs/editor.png`](docs/editor.png). PNG/JPG можно
перетащить в окно редактора — файл скопируется в `engine/assets/images` и
появится в сцене. В Assets есть поиск и карточка выбранного ассета, в Tiles —
увеличенное превью, индекс, размер палитры, чипы слоёв с перетаскиванием,
прозрачность и дублирование, а в тулбаре — Undo/Redo. Сцены сохраняются через
**Save As**, а при изменениях раз в 30 секунд получают аварийный снимок; при
следующем запуске редактор предложит его восстановить.

Standalone-плеер сцены (без редактора). По умолчанию запускается кампания из
двух уровней на бесплатном CC0-паке: **Sunny Land** и **Sunset Ridge**.

```powershell
go run ./cmd/player
go run ./cmd/player -scene engine/saves/platformer.json
go run ./cmd/player -scene engine/saves/level2.json
go run ./cmd/player -scene engine/saves/demo.json
# скриншот с фиксированным шагом симуляции
go run ./cmd/player -screenshot docs/player.png -frames 60
```

`-scene engine/saves/platformer.json` стартует кампанию с первого уровня и
после двери переходит на второй; `-scene engine/saves/level2.json` запускает
сразу второй. Произвольная сцена играется одним уровнем.

Управление и флаги: [`docs/PLAYER.md`](docs/PLAYER.md). Ассеты, кадры и
устройство уровней: [`docs/LEVEL_SUNNYLAND.md`](docs/LEVEL_SUNNYLAND.md).
В игре есть coyote time, jump buffer, переменная высота прыжка, приседание,
лестницы, здоровье, урон с неуязвимостью, стомп врагов, орлы и one-shot
эффекты.
Сборка standalone-плеера в `dist/player`:

```powershell
powershell -ExecutionPolicy Bypass -File scripts/build-player.ps1
```

Кадр плеера: [`docs/player.png`](docs/player.png).

Сборка без запуска:

```powershell
go build -o examples.exe ./examples
```

 Скриншот демо (детерминированный кадр, без ручного клика):

```powershell
go run ./examples -screenshot docs/golden/demo.png -frames 20 -width 1920 -height 1080
```

Ассеты лежат в `examples/assets` (`atlas.json`, `test.json`, `test.png`,
`debug.png`). Часть из них не входит в git (`.gitignore`), без них демо не
запустится.

## Использование

API методовый: контекст создаётся явно, глобального current context нет.

```go
c := ui.NewContext(renderer) // renderer реализует ui.UiRenderer

for !window.ShouldClose() {
    c.NewFrame([2]float32{w, h})
    c.BeginWindow("Demo", &open)
    c.Text("hello", "Hello", ui.DefaultTextFlag)
    if c.Button("save", ui.Label("Save"), ui.Size(120, 32)) {
        save()
    }
    c.EndWindow()
    c.EndFrame([2]float32{w, h})
}
```

Несколько контекстов (редактор + рантайм, тесты) живут независимо: у каждого
свой ввод, кэш виджетов, ID- и style-стеки.

## Из чего состоит

| Пакет | Назначение |
|---|---|
| `render` | Контракт кадра: `DrawList`, `Vertex`, `Batch`, `Rect`, `ClipStack`, `Texture` |
| `draw` | Построение геометрии: примитивы, текст, батчи |
| `ui` (корень) | Контекст, окна, layout, фасад виджетов |
| `widgets` | Состояние виджетов и кэш |
| `fonts` | Шрифты, bitmap/MSDF атласы, метрики |
| `backend/gl` | OpenGL-бэкенд: `Renderer`, `TextureFromImage`, sRGB offscreen-таргет |
| `backend/glfw` | Окно, ввод и курсор на GLFW; единственное место с `go-glfw` |
| `platform` | Контракт окна (`platform.Window`), не зависит от GLFW и GL |
| `backend/null` | Headless-бэкенд: записывает `DrawList` в JSON для тестов |
| `examples` | Демо на GLFW |
| `sprite_packer` | Утилита упаковки спрайтов |

## Как устроен кадр

```
NewFrame → BeginWindow → виджеты (Text/Button/Image/...) → EndWindow → EndFrame
   → UiRenderer.Draw(render.DrawList) → backend/gl (linear FBO → sRGB resolve) → GPU
```

- UI знает только `render.DrawList`; GL-типы в него не проникают.
- Батчи склеиваются по `(texture, pipeline, clip)`, один upload на кадр.
- Клип — честное пересечение прямоугольников, пустые клипы отбрасываются.
- Текстуры — opaque-хендлы `render.Texture`, с явным `ColorSpace`.
- Цвет: UI рисуется в прозрачный линейный `RGBA16F` таргет (blending в
  linear space), resolve-шейдер кодирует результат в sRGB и композитит его
  поверх уже нарисованной сцены. Текстуры с `ColorSpaceSRGB` декодируются
  сэмплером (`GL_SRGB8_ALPHA8`), MSDF/coverage — линейные.

Подробная схема «до рефакторинга» — в [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md).

## Документация по графике

- [`docs/opengl.html`](docs/opengl.html) — справочник «OpenGL изнутри»: все GL-вызовы,
  которые реально использует проект, с пошаговым разбором кадра, FBO, VAO/VBO/EBO,
  батчей, текстур, scissor и sRGB.
- [`docs/ENGINE_MERGE_PLAN.md`](docs/ENGINE_MERGE_PLAN.md) — план объединения MGUI
  с игровым движком Moon: что переносим, что удаляем, как убираем imgui и как
  разделяем модули.

## Тесты

```powershell
go test . ./widgets/... ./render/... ./draw/... ./fonts/... ./backend/null/...
```

- `render` — клипы, батчи, reuse без аллокаций;
- `draw` — пересечение клипов, склейка батчей, 10k прямоугольников / 5k глифов;
- `fonts` — метрики, Unicode-набор, `screenPxRange`;
- `backend/null` — запись/JSON и golden-кадр (`testdata/frame.json`);
- `uitest` — сценарный ввод без GPU: клик, drag, выделение текста;
- `backend/gl` — transfer function и clear color.
- Визуальный эталон — `docs/golden/demo.png`; как обновлять, написано в
  [`docs/golden/README.md`](docs/golden/README.md). Переход на sRGB осознанно
  изменил эталон: отличаются только пиксели с альфа-смешением (края глифов и
  спрайтов), непрозрачные области остались прежними.

## Лицензия

Пока не выбрана. До добавления `LICENSE` использовать код в сторонних проектах
не рекомендуется.
