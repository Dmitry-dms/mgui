// Package ui implements an immediate-mode GUI for Go on top of OpenGL.
//
// The package-level API operates on the current context:
//
//	ui.SetCurrentContext(ui.NewContext(renderer))
//	ui.NewFrame([2]float32{w, h})
//	ui.BeginWindow("Demo", &open)
//	ui.Text("hello", "Hello", ui.DefaultTextFlag)
//	ui.EndWindow()
//	ui.EndFrame([2]float32{w, h})
//
// The UI produces a render.DrawList; a backend (see backend/gl) consumes it.
// The package does not import any GPU API.
package ui
