# uitest MCP: headless UI для агентов

`cmd/uitest-mcp` превращает headless-харнесс `uitest` в MCP-сервер. Он даёт
агенту (и человеку) возможность собирать небольшой UI из JSON, кликать, тайпать,
тянуть мышью, читать состояние виджетов и сохранять PNG-скриншоты **без GPU и
без окна**.

## Запуск

Сервер общается по stdio (JSON-RPC 2.0, MCP tools). Вручную:

```powershell
go run ./cmd/uitest-mcp
```

В OpenCode сервер уже прописан в `.opencode/opencode.json` (`mcp.servers.uitest`,
`protocol: "legacy"`). После изменения конфигурации OpenCode перечитывает его
сам; если инструменты не появились — `/reload`.

Проверить соединение:

```powershell
opencode mcp list
```

Инструменты называются `uitest_<tool>` (в Code Mode — `tools.uitest.*`).

## Инструменты

| Инструмент | Что делает |
|---|---|
| `ui_open` | Новая сессия: `width`, `height`, `font_size`, `font_path`. Заменяет старую. |
| `ui_scene` | Задать сцену и выполнить один кадр. Возвращает состояние. |
| `ui_step` | Выполнить N кадров (`frames`). |
| `ui_click` | Нажать и отпустить по `id` или `x/y`; `button`: left/right. |
| `ui_move` | Двинуть мышь и выполнить кадр. |
| `ui_press` / `ui_release` | Раздельные нажатие/отпускание для drag-сценариев. |
| `ui_drag` | Нажать, подвинуть на `dx/dy` за `steps` кадров, отпустить. |
| `ui_scroll` | Колесо мыши (`dy`) в точке `x/y` или под текущим курсором. |
| `ui_key` | Нажатие клавиши с модификаторами (`ctrl`, `shift`, `alt`, `super`). |
| `ui_type` | Ввод текста в сфокусированное поле, по одному символу за кадр. |
| `ui_set_value` | Программно выставить значение `text_input`/`drag_float`/`drag_float2`/`slider`/`color_edit4`. |
| `ui_state` | Окна, узлы, виджеты, bbox, значения, фокус, выделение, события. |
| `ui_events` | История кликов по кнопкам; `clear: true` очищает. |
| `ui_drawlist` | Сводка последнего `DrawList`; `full: true` добавляет вершины и индексы. |
| `ui_screenshot` | Растеризовать последний кадр в PNG; возвращает абсолютный путь. |

## Сцена

```json
{
  "windows": [
    {
      "id": "demo",
      "x": 10, "y": 10, "w": 480, "h": 380,
      "widgets": [
        {"type": "heading", "id": "title", "text": "MGUI MCP"},
        {"type": "text", "id": "hint", "text": "Hello", "flag": "selectable"},
        {"type": "text_input", "id": "name", "w": 300, "value": "Mario"},
        {"type": "row", "id": "buttons", "gap": 8, "children": [
          {"type": "button", "id": "ok", "label": "Apply"},
          {"type": "button", "id": "cancel", "label": "Cancel"}
        ]},
        {"type": "drag_float", "id": "speed", "w": 200, "value": 12.5, "min": 0, "max": 100},
        {"type": "color_edit4", "id": "tint", "value": [1, 0.5, 0.25, 1]},
        {"type": "slider", "id": "vol", "value": 0.6}
      ]
    }
  ]
}
```

Типы узлов: `text`, `heading`, `text_wrapped`, `text_fitted`, `text_input`,
`button`, `drag_float`, `drag_float2`, `slider`, `color_edit4`, `space`, `row`,
`column`.

Поля: `id` (обязательно), `type`, `text`, `label`, `w`, `h`, `value`, `min`,
`max`, `speed`, `gap`, `flag` (`selectable|words|chars|fit|editable`),
`font_size`, `bold`, `mono`, `ellipsis`, `children`.

Производные id виджетов: `drag_float2` создаёт `<id>-x` и `<id>-y`,
`color_edit4` — `<id>-R/-G/-B/-A`. Клик по базовому id попадает в первый из них.

## Типичный сценарий

1. `ui_open` → `ui_scene`.
2. `ui_state` — найти bbox и id.
3. `ui_click` по кнопке или `ui_click` по полю + `ui_key("end")` + `ui_type`.
4. `ui_drag` для drag-полей, `ui_scroll` для скролла.
5. `ui_state`/`ui_events` для проверки; `ui_screenshot` для визуальной проверки.

Пример вызова (MCP `tools/call`):

```json
{"name": "ui_drag", "arguments": {"id": "speed", "dx": 60, "steps": 2}}
```

## Ограничения

- Только декларативные виджеты MGUI; произвольный Go-код в сцену не передаётся.
- Нет GL: изображения/шейдеры/игровой FBO не рендерятся. `ui_drawlist` и
  `ui_state` показывают только UI-слой.
- Скриншоты считаются на CPU: NEAREST-сэмплинг, premultiplied alpha как в GL,
  но смешивание в sRGB, а не в линейном пространстве. Для поиска вёрстки и
  текста этого достаточно, для пиксельных golden — нет.
- `PipelineLine` батчи пропускаются (в UI их почти нет).
- Шрифты берутся из `engine/assets/fonts` (или `font_path`/`MGUI_TEST_FONT`).
- Сессия одна; `ui_open` заменяет предыдущую.

## Тесты

```powershell
go test ./cmd/uitest-mcp
```

Покрыто: клик и ввод текста, drag поля, скриншот с текстом (различие пикселей),
протокол `initialize`/`tools/list`/`tools/call`.
