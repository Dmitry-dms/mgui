package utils

// Texture interface was made in case of opengl/webgl compatibility. Opengl's texture have uint32 id, webgl have js.Value.
type Texture interface {
	Width() int
	Height() int
	Bind(int)
	Unbind()
	IsValid() bool
	OpenglId() uint32
	UV() [4]float32
	Activate(int)
}
