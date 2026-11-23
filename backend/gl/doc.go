// Package gl implements the OpenGL backend for MGUI.
//
// It owns the GPU resources (VAO/VBO/EBO, shaders, textures, the offscreen
// color target) and implements ui.UiRenderer by consuming render.DrawList.
// UI colors are blended in linear space in a transparent RGBA16F framebuffer;
// a resolve pass encodes the result to sRGB and composites it over the scene
// already rendered into the default framebuffer. This is the only package that
// imports go-gl.
package gl
