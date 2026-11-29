# Moon engine (imported)

This directory is the original **Moon** 2D game engine, imported into the MGUI
monorepo with `git subtree` (source commit `a584c84`).

Phase 0 status:

- the old UI (`pkg/ui`), fonts, sprite packer and imgui layers were removed;
- the nested `go.mod` was removed, imports now use `github.com/Dmitry-dms/mgui/engine/...`;
- remaining engine packages build as part of the main module;
- imgui, SDL2 and the imgui demo/platform layers are gone.

Phase 2–3 progress:

- `engine/scene`, `engine/assets`, `engine/render2d` and `engine/app` are public;
- `engine/physics2d` has an AABB solver used by `scene.World`;
- scenes save/load as versioned JSON with stable IDs (`engine/saves/demo.json`);
- the editor renders into an sRGB FBO shown by `c.ImageAspect`, with grid, axes,
  selection frame, collider debug outlines, camera pan/zoom/fit and hotkeys;
- `engine/internal`, `engine/pkg/gogl` and `engine/pkg/math` are removed;
- boundary tests enforce that the UI core does not import the engine and that
  engine core packages stay free of GL/GLFW.

See [`../docs/ENGINE_MERGE_PLAN.md`](../docs/ENGINE_MERGE_PLAN.md) for the full
plan and phase checklist.
