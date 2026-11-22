// Package render defines the backend-agnostic data model for one UI frame.
//
// A DrawList is produced by the UI layer and consumed by a rendering backend
// (OpenGL today, other APIs later). This package must stay free of GPU API
// types: it knows nothing about OpenGL, textures handles, shaders or windows.
//
// Contract
//
//   - Coordinates are logical pixels with the Y axis pointing down.
//     The origin is the top-left corner of the frame.
//   - A Rect is half-open: X and Y belong to it, X+W and Y+H do not.
//     A rect with W <= 0 or H <= 0 is empty.
//   - Clipping is computed by the UI (see ClipStack) and stored per batch.
//     A backend must not intersect clips itself; it only applies the rect.
//   - Texture is an opaque identifier owned by the backend. The zero value
//     means "no texture" (solid color geometry).
//   - Pipeline identifies the shader/blend state a batch needs.
//   - Vertices and indices are owned by the DrawList. They stay valid until
//     Reset is called. Callers must not keep slices across frames.
//   - A batch covers Indices[IndexOffset : IndexOffset+IndexCount]. Batches are
//     stored in draw order. Call AddBatch before appending the indices that
//     belong to it, then CloseBatch.
//
// # Buffer reuse
//
// DrawList is designed to be reused: Reset truncates slices but keeps their
// capacity, so a steady-state frame performs no allocations.
package render
