# Разделение MGUI на модули

Документ фиксирует целевую структуру модулей и порядок выноса. Сейчас всё
живёт в одном модуле `github.com/Dmitry-dms/mgui`; границы уже проверяются
тестами `engine/app/boundary_test.go`.

> **Статус:** вынос модулей отложен по решению пользователя. Не создавать
> вложенные `go.mod` и не менять структуру импортов без отдельного указания.

## Целевые модули

| Модуль | Содержимое | Зависит от |
|---|---|---|
| `github.com/Dmitry-dms/mgui` | `ui`, `render`, `draw`, `widgets`, `fonts`, `styles`, `cache`, `utils`, `sprite_packer`, `platform`, `uitest`, `backend/null` | `x/image`, `x/text` |
| `.../mgui-engine` | `engine/math`, `engine/scene`, `engine/assets`, `engine/app`, `engine/physics2d` | `mgui` (`render`) |
| `.../mgui-render2d` | `engine/render2d` | `mgui-engine`, `mgui`, `go-gl/gl` |
| `.../mgui-editor` | `engine/editor`, `cmd/editor` | `mgui`, `mgui-engine`, `mgui-render2d`, `go-gl/gl`, `go-gl/glfw` |
| `.../mgui-backend-glfw` | `backend/glfw` | `mgui`, `go-gl/glfw` |

`backend/gl` и `backend/glfw` можно оставить в корневом модуле до появления
альтернативных бэкендов: они не тянут за собой движок.

## Правила границ

1. Ядро UI не импортирует `engine/...` (проверяется тестом).
2. `scene`, `assets`, `app`, `physics2d` не импортируют GL/GLFW, `render2d`
   или `editor` (проверяется тестом).
3. `render2d` не импортирует `editor`.
4. `editor` не импортирует `backend/gl` или `backend/glfw`; окно и рендерер
   приходят через `platform.Window` и `render2d.SceneRenderer`.
5. Общие контракты — узкие интерфейсы: `platform.Window`,
   `render2d.SceneRenderer`, `assets.Source`.

## Порядок выноса

1. **Подготовка (сделано).** Удалены `engine/internal`, `engine/pkg/gogl`,
   `engine/pkg/math`; `physics2d/primitives` переведён на `engine/math`. Добавлены
   интерфейсы и boundary-тесты.
2. **`mgui-engine`.** Создать репозиторий/модуль, перенести `engine/scene`,
   `engine/assets`, `engine/app`, `engine/physics2d`. В корневом `go.mod`
   добавить `replace github.com/Dmitry-dms/mgui-engine => ../mgui-engine`.
3. **`mgui-render2d`.** Перенести `engine/render2d`; он остаётся единственным
   местом с `go-gl/gl`.
4. **`mgui-editor`.** Перенести `engine/editor` и `cmd/editor`; в модуле
   редактора держать `replace` на все локальные модули.
5. **Теги.** После стабилизации заменить `replace` на версии и теги
   `v0.x.y`. До этого сборка и CI работают с локальными путями.

## Проверка границ

```powershell
go test ./engine/app -run 'TestCore|TestEngineCore|TestNoLegacy'
go list -deps ./cmd/editor | Select-String 'engine/internal|engine/pkg'
```

Вторая команда должна ничего не выводить. CI дополнительно собирает ядро с
`CGO_ENABLED=0`, а GL-часть — с MinGW.
