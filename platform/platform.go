// Package platform defines the native window contract used by MGUI examples
// and future editors. Concrete implementations live in backend/*.
package platform

// Window is a native application window.
type Window interface {
	ShouldClose() bool
	SetShouldClose(close bool)
	PollEvents()
	SwapBuffers()
	Size() (width, height int)
	FramebufferSize() (width, height int)
	ContentScale() (x, y float32)
	// OnContentScale registers a callback that fires when the window moves to
	// another monitor with a different DPI scale.
	OnContentScale(f func(x, y float32))
	SetTitle(title string)
	SetCursor(cursor Cursor)
	Close()
}

// Cursor identifies a standard mouse cursor owned by the platform.
type Cursor int

const (
	Arrow Cursor = iota
	IBeam
	HorizontalResize
	VerticalResize
)
