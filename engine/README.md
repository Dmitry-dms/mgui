# Moon engine (imported)

This directory is the original **Moon** 2D game engine, imported into the MGUI
monorepo with `git subtree` (source commit `a584c84`).

Phase 0 status:

- the old UI (`pkg/ui`), fonts, sprite packer and imgui layers were removed;
- the nested `go.mod` was removed, imports now use `github.com/Dmitry-dms/mgui/engine/...`;
- remaining engine packages build as part of the main module;
- imgui, SDL2 and the imgui demo/platform layers are gone.

The tree is transitional. The next step is to move the game core into public
`engine/...` packages (`scene`, `render2d`, `assets`, `app`, `editor`) and add a
new MGUI-based editor entry point.

See [`../docs/ENGINE_MERGE_PLAN.md`](../docs/ENGINE_MERGE_PLAN.md) for the full
plan and phase checklist.
