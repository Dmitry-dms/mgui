// Package draw converts widget geometry into render.DrawList primitives.
//
// It knows nothing about widgets, fonts or GPU APIs: callers pass neutral
// glyphs and rectangles, and the package emits vertices, indices and batches.
package draw
