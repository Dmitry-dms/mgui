# Moon engine (imported)

This directory is the original **Moon** 2D game engine, imported into the MGUI
monorepo with `git subtree` (source commit `a584c84`).

Phase 0 status:

- the old UI (`pkg/ui`), fonts, sprite packer and imgui layers were removed;
- the nested `go.mod` was removed, imports now use `github.com/Dmitry-dms/mgui/engine/...`;
- remaining engine packages build as part of the main module;
- imgui, SDL2 and the imgui demo/platform layers are gone.

Phase 1 progress:

- `engine/scene`, `engine/assets`, `engine/render2d` and `engine/app` exist;
- `engine/physics2d` is public;
- `cmd/editor` shows one sprite rendered into an sRGB FBO via `c.Image`;
- old `engine/internal/...` and `engine/pkg/gogl` remain transitional.

See [`../docs/ENGINE_MERGE_PLAN.md`](../docs/ENGINE_MERGE_PLAN.md) for the full
plan and phase checklist.
