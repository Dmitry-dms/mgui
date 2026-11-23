// Package ui implements an immediate-mode GUI for Go on top of OpenGL.
//
// The API is method-based: every context is an explicit object, and there is
// no package-level current context or global state.
//
//	c := ui.NewContext(renderer)
//	c.NewFrame([2]float32{w, h})
//	c.BeginWindow("Demo", &open)
//	c.Text("hello", "Hello", ui.DefaultTextFlag)
//	c.EndWindow()
//	c.EndFrame([2]float32{w, h})
//
// The UI produces a render.DrawList; a backend (see backend/gl) consumes it.
// The package does not import any GPU API.
package ui
