# Сборка standalone-плеера

Плеер — обычный Go-бинарник `cmd/player`. Скрипт собирает его в
`dist/player` вместе с ассетами и демо-сценой.

## Требования

- Go 1.27+;
- MinGW-w64 (cgo) и `gcc` в `PATH` — как для редактора и GL-примеров;
- GPU/драйвер с OpenGL 4.2.

## Одна команда

```powershell
powershell -ExecutionPolicy Bypass -File scripts/build-player.ps1
```

Скрипт:

1. включает `CGO_ENABLED=1`, при необходимости подставляет `C:/msys64/mingw64`;
2. собирает `dist/player/mgui-player.exe` с `-trimpath -ldflags "-s -w"`;
3. копирует `engine/assets` в `dist/player/assets`;
4. копирует `engine/saves/platformer.json`, `engine/saves/level2.json` и
   `engine/saves/demo.json` в `dist/player`;
5. пишет короткий `README.txt` с управлением.

`dist/` не коммитится.

## Запуск

```powershell
cd dist\player
.\mgui-player.exe
.\mgui-player.exe -scene platformer.json
.\mgui-player.exe -scene level2.json
.\mgui-player.exe -scene demo.json
```

Можно запускать и двойным кликом: плеер ищет ассеты рядом с exe (`assets`),
затем `engine/assets` относительно рабочего каталога. Флаг `-assets <dir>`
задаёт корень явно.

Управление: `A/D`/`←/→`, `Space` — прыжок, `W/↑` — лестница вверх,
`S/↓` — лестница вниз/приседание, `R` — рестарт, `Esc` — пауза,
`Ctrl+Q` — выход.

## Ручная сборка

```powershell
$env:CGO_ENABLED="1"
go build -trimpath -ldflags "-s -w" -o dist/player/mgui-player.exe ./cmd/player
Copy-Item -Recurse engine/assets dist/player/assets
Copy-Item engine/saves/platformer.json dist/player/platformer.json
Copy-Item engine/saves/level2.json dist/player/level2.json
Copy-Item engine/saves/demo.json dist/player/demo.json
```

На Linux/macOS команда та же (нужен OpenGL-контекст и cgo); пути к ассетам
резолвятся тем же `-assets`/рядом-с-exe способом.

## Скриншот

```powershell
dist\player\mgui-player.exe -screenshot docs/player.png -frames 60
```

Скриншот-режим использует фиксированный шаг `1/60`, поэтому кадр
воспроизводим.

## Что внутри

- `cmd/player` — цикл, ввод, HUD, пауза/рестарт, скриншоты;
- `engine/game` — игрок, патрули, триггеры, камера;
- `engine/render2d` — FBO и спрайты;
- `engine/assets` — текстуры и шрифты;
- `engine/saves/platformer.json`, `level2.json` — кампания Sunny Land;
- `engine/saves/demo.json` — старое демо с Mario.

Редактор и его сцены в дистрибутив не входят.
