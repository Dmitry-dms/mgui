package renderers

import (
	_ "embed" // using embed for the shader sources

	"fmt"

	"github.com/go-gl/gl/v4.2-core/gl"
)

// OpenGL42 initializes the game OpenGL context state.
type OpenGL42 struct {
}

// NewOpenGL42 initializes OpenGL function pointers and default blend state.
// An OpenGL context has to be established before calling this function.
func NewOpenGL42() (*OpenGL42, error) {
	err := gl.Init()
	if err != nil {
		return nil, fmt.Errorf("failed to initialize OpenGL 4.2-core: %w", err)
	}

	renderer := &OpenGL42{}

	gl.Enable(gl.BLEND)
	gl.BlendFunc(gl.ONE, gl.ONE_MINUS_SRC_ALPHA)

	return renderer, nil
}

// Render translates the ImGui draw data to OpenGL42 commands.
func (renderer *OpenGL42) Render() {

}

func (renderer *OpenGL42) Dispose() {

}

func (renderer *OpenGL42) PreRender(clearColor [3]float32) {

}
