// Package gl implements the OpenGL backend for MGUI.
//
// It owns the GPU resources (VAO/VBO/EBO, shaders, textures) and implements
// ui.UiRenderer by consuming render.DrawList. This is the only package that
// imports go-gl.
package gl
