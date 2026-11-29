# AGENTS.md

Правила и карта репозитория MGUI для агентов и контрибьюторов.

## Сборка и тесты

```powershell
# ядро без cgo
go build . ./render/... ./draw/... ./widgets/... ./fonts/... ./styles/... ./cache/... ./utils/... ./sprite_packer/... ./backend/null/... ./uitest/... ./platform/... ./engine/math/... ./engine/scene/... ./engine/assets/... ./engine/demo/... ./engine/app/... ./engine/physics2d/...

# ядро + тесты
go test . ./widgets/... ./render/... ./draw/... ./fonts/... ./backend/null/... ./uitest/... ./engine/math/... ./engine/scene/... ./engine/assets/... ./engine/demo/... ./engine/app/... ./engine/physics2d/... ./cmd/uitest-mcp

# GL-пример (нужен MinGW-w64 и gcc в PATH)
go build ./backend/gl/... ./backend/glfw/... ./examples ./cmd/editor ./cmd/player
go run ./examples

# standalone-плеер в dist/player (exe + assets + demo.json)
powershell -ExecutionPolicy Bypass -File scripts/build-player.ps1

# скриншот для golden
go run ./examples -screenshot docs/golden/demo.png -frames 20 -width 1920 -height 1080
go run ./cmd/player -screenshot docs/player.png -frames 60
```

`go vet` запускается с `-composites=false`: в старом коде есть unkeyed
`utils.Vec2` литералы.

## Карта

- `render/` — контракт кадра. **Не импортирует** GL, `widgets`, `fonts`.
- `draw/` — геометрия в `render.DrawList`. **Не импортирует** `widgets`/`fonts`.
- `ui/` (корень) — контекст, окна, layout, фасад. Может импортировать всё.
- `widgets/` — состояние виджетов и кэш; не рисует.
- `fonts/` — атласы и метрики.
- `backend/gl/` — OpenGL; единственное место с `go-gl`.
- `backend/glfw/` — GLFW: окно, ввод, курсор; единственное место с `go-glfw`.
- `backend/null/` — запись `DrawList` в JSON, тесты без GPU.
- `platform/` — контракт окна (`platform.Window`), независимый от GLFW и GL.
- `uitest/` — headless-харнесс: скриптовый ввод, запись кадров, тесты виджетов без GL.
- `cmd/uitest-mcp/` — MCP-сервер поверх `uitest`: JSON-сцена, клики, ввод, состояние и PNG-скриншоты без GPU; см. `docs/UITEST_MCP.md`.
- `examples/` — демо; ассеты в `examples/assets`.
- `engine/` — ядро бывшего Moon: `scene`, `assets`, `app`, `physics2d`, `render2d`, `editor`.
- `engine/math/` — локальные `Vec2/3/4` и `Mat4`, замена `mathgl`.
- `engine/scene/` — мир, объекты, физика AABB, тайлмап и версионированный JSON сцены.
- `engine/game/` — игровой слой поверх мира: ввод, патрули, триггеры, камера; без GL и UI.
- `engine/demo/` — общие демо-уровни: Sunny Land (`sunnyland.go`, по умолчанию)
  и старое демо с Марио (`demo.go`).
- `engine/render2d/` — единственное место игрового GL: FBO, спрайты, сетка, гизмо.
- `engine/editor/` — панели редактора на MGUI (hierarchy, viewport, inspector, assets).
- `cmd/editor/` — точка входа редактора: окно, игровой FBO, `c.ImageAspect`.
- `cmd/player/` — самостоятельный плеер сцены: окно, HUD, пауза/рестарт, скриншоты; `-assets` ищет `assets` рядом с exe.
- `cmd/internal/desktop/` — общий запуск шрифтов и сохранение скриншотов для `cmd/editor` и `cmd/player`.
- `scripts/build-player.ps1` — сборка `dist/player` (exe, assets, demo.json, README).
- `docs/opengl.html` — справочник по фактическим GL-вызовам проекта (открывать в браузере).
- `docs/ENGINE_MERGE_PLAN.md` — план слияния с движком Moon и удаления imgui.
- `docs/MODULE_SPLIT.md` — целевые модули и порядок выноса через `replace`.
- `docs/EDITOR.md` — управление редактором, горячие клавиши, undo/redo.
- `docs/PLAYER.md` — standalone-плеер: флаги, управление, HUD, ограничения.
- `docs/LEVEL_SUNNYLAND.md` — ассеты Sunny Land, кадры анимаций, устройство
  уровня и пересборка `engine/saves/platformer.json`.
- `docs/BUILD_PLAYER.md` — сборка дистрибутива плеера в `dist/player`.
- `docs/FONT_PLAN.md` — план правильной работы со шрифтами и текстом (monospace).
- `docs/UITEST_MCP.md` — MCP-сервер `cmd/uitest-mcp`: инструменты, DSL сцены, ограничения.

## Правила

1. Ядро (`render`, `draw`) не должно зависеть от GL или высокоуровневых пакетов.
2. Новые виджеты: состояние в `widgets`, геометрия через `draw`, фасад в корне.
3. Не мутируйте `styles.DefaultStyle`; используйте `PushStyle`/`PushStyleVar`.
4. `render.Rect` полуоткрытый: `X+W` и `Y+H` не входят.
5. Индексы в `DrawList` абсолютные для своего списка; `DrawList.Append` их
   перебазирует.
6. Цветовые текстуры создавайте с `render.ColorSpaceSRGB` (спрайты, PNG),
   данные — с `render.ColorSpaceLinear` (MSDF-атласы, coverage-маски).
   Бэкенд смешивает в линейном пространстве и кодирует кадр в sRGB.
7. Каждый этап рефакторинга должен сохранять golden-скриншот (или изменение
   должно быть осознанным и зафиксированным).
8. Атлас UI-шрифта растрируется ровно в целевом кегле (1:1), `FontScale == 1`;
   начало текста и квады глифов — целые. UI-текст сэмплируется `NEAREST`,
   coverage-атлас грузится как `R8` (`TextureFromImageCoverage`) с паддингом
   ≥ 1 px.
9. Роли шрифта задаются через `styles.Style`: тело и заголовки — `sans`
   (Open Sans, заголовки — bold `HeadingFontSize`), поля и значения — `mono`
   (JetBrains Mono). Размеры: `FontSize`, `MonoFontSize`, `HeadingFontSize`.
10. Метрики текста берутся только из `fonts.Metrics` (`Ascent`, `Descent`,
    `LineGap`, `LineHeight`, `CellWidth`); `Measure`, перенос и рендер обязаны
    использовать один и тот же layout.
11. Отсутствующие руны берутся из fallback-шрифта (`fonts.Manager.SetFallbacks`)
    и рисуются отдельным run'ом с атласом этого шрифта; если руны нет нигде —
    видимый «тофу». Кернинг между разными шрифтами не применяется.

## Golden

- Скриншот: `docs/golden/demo.png`, инструкция — `docs/golden/README.md`.
- JSON-кадр: `backend/null/testdata/frame.json`, обновление:
  `go test ./backend/null -run TestGoldenFrameJSON -update`.

## Коммиты

Формат: `type(scope): summary`, тело — маркированным списком. Типы: `feat`,
`fix`, `perf`, `refactor`, `docs`, `test`, `chore`.
