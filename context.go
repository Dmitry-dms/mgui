package ui

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/Dmitry-dms/mgui/cache"
	"github.com/Dmitry-dms/mgui/draw"
	"github.com/Dmitry-dms/mgui/fonts"
	"github.com/Dmitry-dms/mgui/render"
	"github.com/Dmitry-dms/mgui/styles"
	"github.com/Dmitry-dms/mgui/utils"
	"github.com/Dmitry-dms/mgui/widgets"
)

// currentContext is the context used by the package-level helper functions.
// It is not a hard singleton: SetCurrentContext lets an application switch
// between contexts (for tests, editors or multiple windows).
var currentContext *UiContext

func init() {
	currentContext = NewContext(nil)
}

func ctx() *UiContext {
	if currentContext == nil {
		panic("mgui: no current context; call ui.SetCurrentContext")
	}
	return currentContext
}

// SetCurrentContext selects the context used by package-level helpers.
func SetCurrentContext(c *UiContext) {
	currentContext = c
}

// CurrentContext returns the context used by package-level helpers.
func CurrentContext() *UiContext {
	return ctx()
}

// PushID opens a scope for widget IDs. Empty ids inside the scope are
// generated from the call site.
func PushID(id string) {
	ctx().PushID(id)
}

func (c *UiContext) PushID(id string) {
	if id == "" {
		id = autoID(2)
	}
	c.idStack = append(c.idStack, id)
}

// PopID closes the most recent PushID scope.
func PopID() {
	ctx().PopID()
}

func (c *UiContext) PopID() {
	if n := len(c.idStack); n > 0 {
		c.idStack = c.idStack[:n-1]
	}
}

// resolveID applies the current ID scope and generates an ID from the call
// site when the caller passes an empty string.
func (c *UiContext) resolveID(id string) string {
	if id == "" {
		id = autoID(3)
	}
	if len(c.idStack) == 0 {
		return id
	}
	return strings.Join(c.idStack, "/") + "/" + id
}

func autoID(skip int) string {
	_, file, line, ok := runtime.Caller(skip)
	if !ok {
		return "auto"
	}
	return fmt.Sprintf("%s:%d", filepath.Base(file), line)
}

type UiContext struct {
	// rq *RenderQueue

	renderer UiRenderer
	io       *Io

	//Widgets
	Windows          []*Window
	sortedWindows    []*Window
	ActiveWidget     string
	LastActiveWidget string
	idStack          []string

	ActiveWindow *Window

	//widg space
	ActiveWidgetSpaceId              string
	WantScrollFocusWidgetSpaceId     string
	WantScrollFocusWidgetSpaceLastId string
	ActiveWidgetSpace                *WidgetSpace
	FocusedWidgetSpace               *WidgetSpace

	// For now, it uses as mark which tells there is something that must be handled inside global buffer.
	// For example GlobalWidgetSpace.
	CurrentGlobalWidgetSpace *WidgetSpace

	//SelectableText *widgets.Text
	SelectedText string

	SelectedTexts     []*widgets.Text
	SelectedTextStart *widgets.Text
	SelectedTextEnd   *widgets.Text

	FocusedTextInput *widgets.Text

	PriorWindow       *Window
	HoveredWindow     *Window
	LastHoveredWindow *Window
	WindowCounter     int // Shows how much active windows on the screen

	displaySize [2]float32
	dpi         float32

	//cache
	windowCache *cache.RamCache[*Window]
	// pendingWindowPos stores positions requested via SetWindowPosition before a window is created.
	pendingWindowPos  map[string][2]float32
	pendingWindowSize map[string][2]float32
	lastFrameTime     time.Time
	frameIndex        uint64
	windowStack       Stack
	//widgetsCache   *cache.RamCache[widgets.Widget]
	widgetsCache   *widgets.WidgetsCache
	widgSpaceCache *cache.RamCache[*WidgetSpace]

	//refactor
	Time float32

	//style
	CurrentStyle       *styles.Style
	prevStyle          *styles.Style
	styleStack         []styles.Style
	styleChangeCounter int
	StyleChanged       bool

	//fonts
	font *fonts.Font

	globalBuffer *draw.CmdBuffer
	frameBuffer  render.DrawList
}

const (
	Selectable      = widgets.Selectable
	SplitWords      = widgets.SplitWords
	SplitChars      = widgets.SplitChars
	FitContent      = widgets.FitContent
	Editable        = widgets.Editable
	DefaultTextFlag = widgets.Default
)

func NewContext(frontRenderer UiRenderer) *UiContext {
	c := UiContext{
		// rq:            NewRenderQueue(),
		renderer:          frontRenderer,
		io:                NewIo(),
		Windows:           make([]*Window, 0),
		sortedWindows:     make([]*Window, 0),
		windowCache:       cache.NewRamCache[*Window](),
		pendingWindowPos:  make(map[string][2]float32),
		pendingWindowSize: make(map[string][2]float32),
		//widgetsCache:   cache.NewRamCache[widgets.Widget](),
		widgetsCache:   widgets.New(),
		windowStack:    NewStack(),
		widgSpaceCache: cache.NewRamCache[*WidgetSpace](),
		CurrentStyle:   &styles.DefaultStyle,
		SelectedTexts:  []*widgets.Text{},
		dpi:            1,
	}
	c.globalBuffer = draw.NewBuffer(c.io.DisplaySize)
	// Default no-op so that a missing SetChangeCursorFunc doesn't panic the first frame.
	c.io.SetCursor = func(CursorType) {}

	return &c
}

//	func UploadFont(path string, size int, dpi float32, from int, to int) (*fonts.Font, *image.RGBA) {
//		c := ctx()
//		f, data := fonts.NewFont(path, size, dpi, from, to)
//		c.font = f
//		return f, data
//	}
func AddFont(font *fonts.Font) {
	c := ctx()
	c.font = font
}

func AddRenderer(frontRenderer UiRenderer) {
	c := ctx()
	c.renderer = frontRenderer
}

// SetRenderer connects a rendering backend. It is an alias for AddRenderer.
func SetRenderer(frontRenderer UiRenderer) {
	AddRenderer(frontRenderer)
}

func SetChangeCursorFunc(f func(c CursorType)) {
	c := ctx()
	c.io.SetCursor = f
}

func (c *UiContext) getPeekWindow() *Window {
	if c.windowStack.Length() != 0 {
		return c.windowStack.Peek()
	}
	return nil
}

func (c *UiContext) dragBehaviorInWindow(rect utils.Rect, captured *bool) {
	if !*captured {
		*captured = utils.PointInRect(c.io.MousePos, rect) && c.io.DragStarted(rect) && c.io.IsDragging
		if c.ActiveWindow != nil {
			// FIXME(@Dmitry-dms): The next frame window moves a bit.
			c.ActiveWindow.capturedInsideWin = *captured
		}
	} else {
	}
	if c.io.MouseReleased[0] {
		*captured = false
		if c.ActiveWindow != nil {
			c.ActiveWindow.capturedInsideWin = false
		}
	}
}

func (c *UiContext) dragBehavior(rect utils.Rect, captured *bool) {
	if !*captured {
		*captured = utils.PointInRect(c.io.MousePos, rect) && c.io.DragStarted(rect) && c.io.IsDragging
	}
	if c.io.MouseReleased[0] {
		*captured = false
	}
}

func (c *UiContext) SetScrollY(scrollY float32) {
	wnd := c.windowStack.Peek()
	wnd.currentWidgetSpace.setScrollY(scrollY)
}

func (c *UiContext) AddWidget(id string, w widgets.Widget) bool {
	return c.widgetsCache.Add(id, w)
}

func (c *UiContext) GetWidget(id string) (widgets.Widget, bool) {
	return c.widgetsCache.Get(id)
}

func GetIo() *Io {
	c := ctx()
	return c.io
}

func NewFrame(displaySize [2]float32) {
	c := ctx()
	c.UpdateMouseInputs()

	now := time.Now()
	if !c.lastFrameTime.IsZero() {
		dt := float32(now.Sub(c.lastFrameTime).Seconds())
		if dt > 0.25 {
			dt = 0.25 // avoid huge steps after a pause or breakpoint
		}
		c.io.DeltaTime = dt
	}
	c.lastFrameTime = now
	c.frameIndex++
	c.widgetsCache.SetFrame(c.frameIndex)

	c.renderer.NewFrame()

	c.io.SetDisplaySize(displaySize[0], displaySize[1])

}
func (c *UiContext) pushWindowFront(w *Window) {
	for i := len(c.sortedWindows) - 1; i >= 0; i-- {
		if c.sortedWindows[i] == w {
			if i == len(c.sortedWindows)-1 {
				return
			}
			c.sortedWindows[i] = c.sortedWindows[len(c.sortedWindows)-1]
			c.sortedWindows[len(c.sortedWindows)-1] = w
			return
		}
	}
}

func (c *UiContext) findHoveredWindow() {
	var hovered *Window
	if len(c.sortedWindows) == 0 {
		return
	}

	for i := 0; i <= len(c.sortedWindows)-1; i++ {
		window := c.sortedWindows[i]
		bb := window.outerRect

		if !bb.Contains(c.io.MousePos) {
			continue
		}
		if c.io.MouseClicked[0] && c.ActiveWindow != window {
			if !utils.PointInRect(c.io.MousePos, c.ActiveWindow.outerRect) {
				c.ActiveWindow = window
				c.pushWindowFront(window)
			}
		}

		if c.ActiveWindow == window {
			hovered = window
		} else {
			hovered = c.LastHoveredWindow
		}
		c.LastHoveredWindow = window

	}
	if c.ActiveWindow == nil {
		c.ActiveWindow = c.sortedWindows[len(c.sortedWindows)-1]
	}
	c.HoveredWindow = hovered

}

func (c *UiContext) UpdateMouseInputs() {

	io := c.io

	if io.IsMousePosValid(&io.MousePos) && io.IsMousePosValid(&io.MousePosPrev) {
		io.MouseDelta = io.MousePos.Sub(io.MousePosPrev)
	} else {
		io.MouseDelta = utils.Vec2{0, 0}
	}

	io.MousePosPrev = io.MousePos
	for i := 0; i < len(io.MouseDown); i++ {
		io.MouseClicked[i] = io.MouseDown[i] && io.MouseDownDuration[i] < 0
		io.MouseClickedCount[i] = 0
		io.MouseReleased[i] = !io.MouseDown[i] && io.MouseDownDuration[i] >= 0
		io.MouseDownDurationPrev[i] = io.MouseDownDuration[i]
		if io.MouseDown[i] {
			if io.MouseDownDuration[i] < 0 {
				io.MouseDownDuration[i] = 0
			} else {
				io.MouseDownDuration[i] += io.DeltaTime
			}
		} else {
			io.MouseDownDuration[i] = -1
		}

		if io.MouseClicked[i] {
			isRepeatedClick := false
			if c.Time-float32(io.MouseClickedTime[i]) < io.MouseDoubleClickTime {
				var delta utils.Vec2
				if io.IsMousePosValid(&io.MousePos) {
					delta = io.MousePos.Sub(io.MouseClickedPos[i])
				} else {
					delta = utils.Vec2{0, 0}
				}

				if delta.LengthSqr() < io.MouseDoubleClickMaxDist*io.MouseDoubleClickMaxDist {
					isRepeatedClick = true
				}
			}

			if isRepeatedClick {
				io.MouseClickedLastCount[i]++
			} else {
				io.MouseClickedLastCount[i] = 1
			}

			io.MouseClickedTime[i] = c.Time
			io.MouseClickedPos[i] = io.MousePos
			io.MouseClickedCount[i] = io.MouseClickedLastCount[i]
			io.MouseDragMaxDistanceSqr[i] = 0
		} else if io.MouseDown[i] {
			// Maintain the maximum distance we reaching from the initial click position, which is used with dragging threshold
			var deltaSqrPos float32
			if io.IsMousePosValid(&io.MousePos) {
				deltaSqrPos = (io.MousePos.Sub(io.MouseClickedPos[i])).LengthSqr()
			} else {
				deltaSqrPos = 0
			}
			io.MouseDragMaxDistanceSqr[i] = utils.Max(io.MouseDragMaxDistanceSqr[i], deltaSqrPos)
		}
		// We provide io.MouseDoubleClicked[] as a legacy service
		io.MouseDoubleClicked[i] = (io.MouseClickedCount[i] == 2)

	}

}

func copyWindows(w []*Window) []*Window {
	r := make([]*Window, len(w))
	for i, v := range w {
		r[i] = v
	}
	return r
}

var lastWinL = 0

func EndFrame(size [2]float32) {
	c := ctx()
	//if c.WindowCounter == 0 {
	//	return
	//}
	// Если количество окон не изменилось, в копировании нет нужды
	if lastWinL != len(c.Windows) {
		c.sortedWindows = copyWindows(c.Windows)
		lastWinL = len(c.Windows)
	}

	c.findHoveredWindow()
	//if len(c.sortedWindows) == 0 {
	//	return
	//}

	c.frameBuffer.Reset()
	c.frameBuffer.Frame = render.FrameInfo{
		Width:  int(size[0]),
		Height: int(size[1]),
		DPI:    c.dpi,
		SRGB:   true,
	}

	for _, v := range c.sortedWindows {
		c.frameBuffer.Append(&v.buffer.List)
		v.buffer.Clear()
	}
	if c.globalBuffer.BatchCount() != 0 {
		c.frameBuffer.Append(&c.globalBuffer.List)
		c.globalBuffer.Clear()
	}

	// Draw the whole frame in one call: one vertex/index upload per frame.
	c.renderer.Draw(size, c.frameBuffer)

	//c.renderer.End()

	//if !c.io.IsDragging && c.wantResizeH == true {
	//	c.wantResizeH = false
	//
	//} else if !c.io.IsDragging && c.wantResizeV == true {
	//	c.wantResizeV = false
	//}

	c.io.ScrollX = 0
	c.io.ScrollY = 0

	// Drop widgets that have not been touched for a while (closed windows,
	// removed rows) and keep the cache bounded.
	c.widgetsCache.Prune(600, 10000)

	c.LastActiveWidget = c.ActiveWidget
	c.ActiveWidget = ""

	if c.ActiveWindow != nil {
	} else {
		c.ActiveWidgetSpaceId = ""
	}

	// Используется для удаления фокуса, если ЛКМ была кликнута снаружи WidgetSpace
	if c.FocusedWidgetSpace != nil {
		if utils.PointOutsideRect(c.io.MouseClickedPos[0], utils.NewRectS(c.FocusedWidgetSpace.ClipRect)) {
			c.FocusedWidgetSpace = nil
		}
	}

	//if c.FocusedTextInput != nil {
	//	if utils.PointOutsideRect(c.io.MouseClickedPos[0], utils.NewRectS(c.FocusedTextInput.BoundingBox())) {
	//		ToggleAllWidgets()
	//		fmt.Println("outside - ", c.FocusedTextInput.Id())
	//		c.FocusedTextInput = nil
	//	}
	//}

	c.WantScrollFocusWidgetSpaceLastId = c.WantScrollFocusWidgetSpaceId
	c.WantScrollFocusWidgetSpaceId = ""

	c.io.MouseClickedPos[0] = utils.Vec2{}
	//c.ActiveWindow.widgSpaces = []*WidgetSpace{}

	c.io.PressedKey = GuiKey_None
	c.io.modPressed = [8]bool{}
	c.io.KeyPressedThisFrame = false

	c.WindowCounter = 0
}

func SetDisplaySize(w, h float32) {
	c := ctx()
	c.io.SetDisplaySize(w, h)
	// Need to redraw all widgets
	ToggleAllWidgets()
}

// SetDPI sets the logical-to-physical pixel ratio for mouse input.
func SetDPI(dpi float32) {
	ctx().SetDPI(dpi)
}

// SetDPI sets the logical-to-physical pixel ratio for this context.
func (c *UiContext) SetDPI(dpi float32) {
	if dpi <= 0 {
		dpi = 1
	}
	c.dpi = dpi
	c.io.SetDPI(dpi)
}

// DPI returns the logical-to-physical pixel ratio.
func DPI() float32 {
	return ctx().dpi
}

// Scale converts a design-space value to physical pixels using the current DPI.
func (c *UiContext) Scale(v float32) float32 {
	return v * c.dpi
}

// ToggleAllWidgets is responsible for setting the Update=true flag for all widgets.
// TODO(@Dmitry-dms): Should it be only visible widgets?
func ToggleAllWidgets() {
	c := ctx()
	for _, i := range c.widgetsCache.Map() {
		i.ToggleUpdate()
	}
}

func GET_CONTEXT() *UiContext {
	return ctx()
}

type StyleVar4f uint
type StyleVar1f uint

const (
	ButtonColor StyleVar4f = iota
	ButtonHoveredColor
	ButtonActiveColor
	TextColor
	SliderColor
	SliderButtonColor
	TabButtonColor
	TabButtonActiveColor
	TransparentColor
)

const (
	Margin StyleVar1f = iota
	FontScale
	AllPadding
	LeftPadding
	TopPadding
	RightPadding
	BottomPadding
)

// PushStyle replaces the current style with a copy of style.
func PushStyle(style styles.Style) {
	ctx().PushStyle(style)
}

func (c *UiContext) PushStyle(style styles.Style) {
	c.styleStack = append(c.styleStack, *c.CurrentStyle)
	s := style
	c.CurrentStyle = &s
	c.StyleChanged = true
}

// PopStyle restores the style that was active before PushStyle/PushStyleVar.
func PopStyle() {
	ctx().PopStyle()
}

func (c *UiContext) PopStyle() {
	if n := len(c.styleStack); n > 0 {
		prev := c.styleStack[n-1]
		c.styleStack = c.styleStack[:n-1]
		c.CurrentStyle = &prev
	} else {
		c.CurrentStyle = &styles.DefaultStyle
	}
	c.StyleChanged = true
}

func (c *UiContext) beginStyleChange() {
	if c.styleChangeCounter == 0 {
		c.PushStyle(*c.CurrentStyle)
	}
	c.styleChangeCounter++
}

func PushStyleVar1f(v StyleVar1f, val float32) {
	c := ctx()
	c.beginStyleChange()
	switch v {
	case Margin:
		c.CurrentStyle.Margin = val
	case FontScale:
		c.CurrentStyle.FontScale = val
	case LeftPadding:
		c.CurrentStyle.Padding.Left = val
	case RightPadding:
		c.CurrentStyle.Padding.Right = val
	case TopPadding:
		c.CurrentStyle.Padding.Top = val
	case BottomPadding:
		c.CurrentStyle.Padding.Bottom = val
	case AllPadding:
		c.CurrentStyle.Padding = styles.Padding{
			Left:   val,
			Top:    val,
			Right:  val,
			Bottom: val,
		}
	}
	c.StyleChanged = true
}

func PushStyleVar4f(v StyleVar4f, m [4]float32) {
	ctx().PushStyleVar4f(v, m)
}

func (c *UiContext) PushStyleVar4f(v StyleVar4f, m [4]float32) {
	c.beginStyleChange()
	switch v {
	case ButtonColor:
		c.CurrentStyle.BtnColor = m
	case ButtonHoveredColor:
		c.CurrentStyle.BtnHoveredColor = m
	case ButtonActiveColor:
		c.CurrentStyle.BtnActiveColor = m
	case TextColor:
		c.CurrentStyle.TextColor = m
	case SliderColor:
		c.CurrentStyle.SliderColor = m
	case SliderButtonColor:
		c.CurrentStyle.SliderBtnColor = m
	case TabButtonColor:
		c.CurrentStyle.TabBtnColor = m
	case TabButtonActiveColor:
		c.CurrentStyle.TabBtnActiveColor = m
	case TransparentColor:
		c.CurrentStyle.TransparentColor = m
	}
	c.StyleChanged = true
}

func PopStyleVar() {
	c := ctx()
	c.styleChangeCounter = 0
	c.PopStyle()
}
func (c *UiContext) LineArc() {
	//wnd := c.windowStack.Peek()
	//x, y, _ := wnd.currentWidgetSpace.getCursorPosition()
	//wnd.buffer.CreateBezierQuad(300, 500, 20, 150, 300, 300, [4]float32{255, 0, 0, 1}, wnd.DefaultClip())
	//wnd.buffer.RoundedBorderRectangle(x, y, 200, 100, 30, 15, red, wnd.DefaultClip())
}

func (c *UiContext) Bezier() {
	wnd := c.windowStack.Peek()
	wnd.buffer.CreateBezierQuad(300, 500, 20, 150, 300, 300, 20, [4]float32{255, 0, 0, 1})
}
func (c *UiContext) Line(end float32) {
	wnd := c.windowStack.Peek()
	wnd.buffer.CreateLine(0, 0, end, end, [4]float32{255, 0, 0, 1})

}

func (c *UiContext) SeparateBuffer(wnd *Window, texid float32, clip draw.ClipRectCompose) {

}

type UiRenderer interface {
	NewFrame()
	Draw(displaySize [2]float32, list render.DrawList)
}
