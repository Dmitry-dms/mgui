package ui

import (
	// "fmt"
	"fmt"
	"math"
	"strings"

	"math/rand"

	// "math/rand"

	//"github.com/Dmitry-dms/moon/pkg/gogl"
	"github.com/Dmitry-dms/mgui/draw"
	"github.com/Dmitry-dms/mgui/fonts"
	"github.com/Dmitry-dms/mgui/render"
	"github.com/Dmitry-dms/mgui/styles"
	"github.com/Dmitry-dms/mgui/utils"
	"github.com/Dmitry-dms/mgui/widgets"
)

type Window struct {
	toolbar    Toolbar
	x, y       float32 // top-left corner
	w, h       float32
	active     bool
	Id         string
	outerRect  utils.Rect
	minW, minH float32

	//render
	buffer *draw.CmdBuffer

	mainWidgetSpace    *WidgetSpace
	currentWidgetSpace *WidgetSpace
	focusedWidgetSpace *WidgetSpace

	//widgSpaceWantFocus bool

	widgSpaces []*WidgetSpace

	capturedV, capturedH  bool
	capturedWin           bool
	capturedInsideWin     bool
	capturedTextSelection bool

	delayedWidgets []func()

	VisibleTexts []*widgets.Text
	textRegions  []utils.Rect
	// selectableRects caches selectable text bounds from the previous frame so
	// BeginWindow does not start dragging the window when a text selection
	// begins. VisibleTexts is cleared at the end of every frame.
	selectableRects []utils.Rect

	//intent
	wantResizeH, wantResizeV bool
	resizable                bool
	// moving is true while the body drag actually moves the window. A drag
	// captured by a widget (viewport image, scrollbar) does not set it.
	moving bool
}

// Dragging reports whether the user is currently moving the window.
func (w *Window) Dragging() bool { return w.moving }

// Position returns the window's top-left corner.
func (w *Window) Position() (x, y float32) {
	return w.x, w.y
}

// Size returns the window's current size.
func (w *Window) Size() (width, height float32) {
	return w.w, w.h
}

func (c *UiContext) nextWindowID() string {
	c.windowIDCounter++
	return fmt.Sprintf("wnd-%d", c.windowIDCounter)
}

func (c *UiContext) NewCustomWindow(x, y, w, h float32) *Window {
	id := c.nextWindowID()
	wnd := Window{
		Id:              id,
		toolbar:         Toolbar{},
		x:               x,
		y:               y,
		w:               w,
		h:               h,
		outerRect:       utils.Rect{Min: utils.Vec2{X: x, Y: y}, Max: utils.Vec2{X: x + w, Y: y + h}},
		minW:            200,
		minH:            50,
		resizable:       true,
		mainWidgetSpace: newWidgetSpace(c, fmt.Sprintf("main-widg-space-%s", id), x, y, w, h, Default),
		buffer:          draw.NewBuffer(c.io.DisplaySize),
		widgSpaces:      make([]*WidgetSpace, 0),
		delayedWidgets:  []func(){},
		VisibleTexts:    []*widgets.Text{},
	}

	wnd.currentWidgetSpace = wnd.mainWidgetSpace
	return &wnd
}

func (c *UiContext) NewWindow(x, y, w, h float32) *Window {
	tb := NewToolbar(x, y, w, 30)
	id := c.nextWindowID()

	wnd := Window{
		Id:              id,
		toolbar:         tb,
		x:               x,
		y:               y,
		w:               w,
		h:               h,
		outerRect:       utils.Rect{Min: utils.Vec2{X: x, Y: y}, Max: utils.Vec2{X: x + w, Y: y + h}},
		minW:            200,
		minH:            50,
		resizable:       true,
		mainWidgetSpace: newWidgetSpace(c, fmt.Sprintf("main-widg-space-%s", id), x, y+tb.h, w, h-tb.h, Default),
		buffer:          draw.NewBuffer(c.io.DisplaySize),
		widgSpaces:      make([]*WidgetSpace, 0),
		delayedWidgets:  []func(){},
		VisibleTexts:    []*widgets.Text{},
	}

	wnd.currentWidgetSpace = wnd.mainWidgetSpace
	return &wnd
}

const (
	defx, defy, defw, defh = 300, 100, 900, 500
	scrollChange           = 2
)

func (c *UiContext) BeginCustomWindow(id string, x, y, w, h, wsX, wsY, wsW, wsH float32, texture render.Texture, widgFunc func()) {
	var wnd *Window
	wnd, ok := c.windowCache.Get(id)
	if !ok {
		wnd = c.NewCustomWindow(x, y, w, h)
		c.Windows = append(c.Windows, wnd)
		wnd.Id = id
		c.windowCache.Add(id, wnd)
	}
	newX := wnd.x
	newY := wnd.y
	newH := wnd.h
	newW := wnd.w

	// logic
	{
		//Прямоугольник справа
		//vResizeRect := utils.NewRect(wnd.x+wnd.w-scrollChange, wnd.y, scrollChange+5, wnd.h)
		//hResizeRect := utils.NewRect(wnd.x, wnd.y+wnd.h-scrollChange, wnd.w, scrollChange+5)
		//if utils.PointInRect(c.io.MousePos, hResizeRect) && c.ActiveWindow == wnd {
		//	c.io.SetCursor(VResizeCursor)
		//	c.wantResizeH = true
		//} else if utils.PointInRect(c.io.MousePos, vResizeRect) && c.ActiveWindow == wnd {
		//	c.io.SetCursor(HResizeCursor)
		//	c.wantResizeV = true
		//} else {
		//	c.io.SetCursor(ArrowCursor)
		//}
		//c.dragBehavior(vResizeRect, &wnd.capturedV)
		//c.dragBehavior(hResizeRect, &wnd.capturedH)
		//// Изменение размеров окна
		//if c.wantResizeH && c.ActiveWindow == wnd && wnd.capturedH {
		//	n := newH
		//	n += c.io.MouseDelta.Y
		//	if n > wnd.minH {
		//		newH = n
		//		if wnd.mainWidgetSpace.scrlY != 0 {
		//			wnd.mainWidgetSpace.scrlY -= c.io.MouseDelta.Y
		//		}
		//	}
		//} else if c.wantResizeV && c.ActiveWindow == wnd && wnd.capturedV {
		//	n := newW
		//	n += c.io.MouseDelta.X
		//	if n > wnd.minW {
		//		newW = n
		//	}
		//}

		// Only the title bar moves a window; the content must never start a
		// window drag (and therefore a dock operation).
		if wnd.toolbar.h > 0 {
			c.dragBehavior(utils.NewRect(wnd.x, wnd.y, wnd.w, wnd.toolbar.h), &wnd.capturedWin)
		} else {
			wnd.capturedWin = false
		}
		// Изменение положения окна
		wnd.moving = c.ActiveWindow == wnd && wnd.capturedWin && !wnd.wantResizeV &&
			!wnd.wantResizeH && !wnd.capturedInsideWin && !wnd.capturedTextSelection &&
			!c.dragStartedInSelectableText(wnd) && !c.dragStartedInDragBlock()
		if wnd.moving && !c.io.MouseClicked[0] {
			// Ignore the approach delta on the press frame.
			newX += c.io.MouseDelta.X
			newY += c.io.MouseDelta.Y
		}
	}

	wnd.x = newX
	wnd.y = newY
	wnd.h = newH
	wnd.w = newW

	wnd.outerRect = utils.NewRect(wnd.x, wnd.y, wnd.w-wnd.mainWidgetSpace.verticalScrollbar.w, wnd.h)

	wnd.mainWidgetSpace.X = wnd.x + wsX
	wnd.mainWidgetSpace.Y = wnd.y + wsY
	wnd.mainWidgetSpace.W = wsW
	wnd.mainWidgetSpace.H = wsH

	wnd.mainWidgetSpace.cursorX = wnd.mainWidgetSpace.X
	wnd.mainWidgetSpace.cursorY = wnd.mainWidgetSpace.Y

	wnd.mainWidgetSpace.ClipRect = [4]float32{wnd.mainWidgetSpace.X, wnd.mainWidgetSpace.Y,
		wnd.mainWidgetSpace.W - wnd.mainWidgetSpace.verticalScrollbar.w, wnd.mainWidgetSpace.H}

	//wnd.buffer.CreateWindow(cmdw, draw.NewClip(draw.EmptyClip, [4]float32{wnd.x, wnd.y, wnd.w, wnd.h}))
	//wnd.widgetSpaceLogic(wnd.mainWidgetSpace, func() draw.ClipRectCompose {
	//	cl := [4]float32{wnd.x, wnd.y, wnd.w, wnd.h}
	//	return draw.NewClip(draw.EmptyClip, cl)
	//})

	//// Draw selected text regions. We doo it here because we don't want to draw it in front of text.
	//// Maybe in future I will change text selection algorithm and rework this.
	//for _, region := range wnd.textRegions {
	//	b := region.Min
	//	wnd.buffer.CreateRect(b.X, b.Y, region.width(), region.ContentHeight(), 0, draw.StraightCorners, 0,
	//		softGreen, wnd.DefaultClip())
	//}

	c.DrawImageQuad(wnd.buffer, "custom-wnd-back-"+id, wnd.x, wnd.y, wnd.w, wnd.h, texture,
		whiteColor, draw.NewClip(draw.EmptyClip, [4]float32{wnd.x, wnd.y, wnd.w, wnd.h}))
	c.windowStack.Push(wnd)

	widgFunc()

	for _, f := range wnd.delayedWidgets {
		f()
	}
	wnd.delayedWidgets = []func(){}

	wnd.VisibleTexts = []*widgets.Text{}
	wnd = c.windowStack.Pop()

	wnd.mainWidgetSpace.checkVerScroll()
	var clip = draw.NewClip(draw.EmptyClip, wnd.mainWidgetSpace.ClipRect)
	wnd.buffer.SeparateBuffer(emptyTexture, clip, render.PipelineImage) // Make sure that we didn't miss anything
	wnd.mainWidgetSpace.AddVirtualHeight(c.CurrentStyle.BotMargin)

	wnd.mainWidgetSpace.lastVirtualHeight = wnd.mainWidgetSpace.virtualHeight
	wnd.mainWidgetSpace.virtualHeight = 0
	wnd.mainWidgetSpace.lastVirtualWidth = wnd.mainWidgetSpace.virtualWidth
	wnd.mainWidgetSpace.virtualWidth = 0
}

var emptyTexture = render.Texture{}

// SetWindowPosition sets the position of a window the first time BeginWindow creates it.
// Call it before the first frame that opens that window.
func (c *UiContext) SetWindowPosition(windowName string, x, y float32) {
	if wnd, ok := c.windowCache.Get(windowName); ok {
		wnd.x = x
		wnd.y = y
		return
	}
	c.pendingWindowPos[windowName] = [2]float32{x, y}
}

// ContentRect returns the free area of the current window starting at the
// layout cursor: x, y, width and height in screen pixels. It is meant for
// widgets that fill the remaining space, such as an aspect-fitted viewport.
func (c *UiContext) ContentRect() (x, y, w, h float32) {
	wnd := c.getPeekWindow()
	if wnd == nil {
		return 0, 0, 0, 0
	}
	ws := wnd.currentWidgetSpace
	x, y, _ = ws.getCursorPosition()
	right := ws.X + ws.W - ws.verticalScrollbar.w - c.CurrentStyle.LeftMargin
	bottom := ws.Y + ws.H - c.CurrentStyle.BotMargin
	w = utils.Max(0, right-x)
	h = utils.Max(0, bottom-y)
	return
}

// SetWindowResizable enables or disables edge resizing for a window. Docked
// panels use this so the layout owns their size.
func (c *UiContext) SetWindowResizable(windowName string, resizable bool) {
	if wnd, ok := c.windowCache.Get(windowName); ok {
		wnd.resizable = resizable
		return
	}
	c.pendingWindowResizable[windowName] = resizable
}

// SetWindowSize sets the size of a window the first time BeginWindow creates it.
func (c *UiContext) SetWindowSize(windowName string, w, h float32) {
	if wnd, ok := c.windowCache.Get(windowName); ok {
		wnd.w = w
		wnd.h = h
		return
	}
	c.pendingWindowSize[windowName] = [2]float32{w, h}
}

func (c *UiContext) BeginWindow(windowName string, opened *bool) {
	if *opened == false {
		return
	}

	wnd, ok := c.windowCache.Get(windowName)
	if !ok {

		w, h := float32(defw), float32(defh)
		if size, ok := c.pendingWindowSize[windowName]; ok {
			w, h = size[0], size[1]
			delete(c.pendingWindowSize, windowName)
		}

		x, y := defx+float32(rand.Intn(500)), defy+float32(rand.Intn(300))
		if pos, ok := c.pendingWindowPos[windowName]; ok {
			x, y = pos[0], pos[1]
			delete(c.pendingWindowPos, windowName)
		} else if dw, dh := c.io.DisplaySize.X, c.io.DisplaySize.Y; dw > 0 && dh > 0 {
			// Keep new windows inside the visible area.
			if x+w > dw {
				x = dw - w
			}
			if y+h > dh {
				y = dh - h
			}
			if x < 0 {
				x = 0
			}
			if y < 0 {
				y = 0
			}
		}
		wnd = c.NewWindow(x, y, w, h)
		if resizable, ok := c.pendingWindowResizable[windowName]; ok {
			wnd.resizable = resizable
			delete(c.pendingWindowResizable, windowName)
		}
		c.Windows = append(c.Windows, wnd)
		wnd.Id = windowName
		c.windowCache.Add(windowName, wnd)
	}
	c.WindowCounter++

	newX := wnd.x
	newY := wnd.y
	newH := wnd.h
	newW := wnd.w

	// logic
	{
		if wnd.resizable {
			//Прямоугольник справа
			vResizeRect := utils.NewRect(wnd.x+wnd.w-scrollChange, wnd.y, scrollChange+5, wnd.h)
			hResizeRect := utils.NewRect(wnd.x, wnd.y+wnd.h-scrollChange, wnd.w, scrollChange+5)
			if utils.PointInRect(c.io.MousePos, hResizeRect) && c.ActiveWindow == wnd {
				c.io.SetCursor(VResizeCursor)
				wnd.wantResizeH = true
			} else if utils.PointInRect(c.io.MousePos, vResizeRect) && c.ActiveWindow == wnd {
				c.io.SetCursor(HResizeCursor)
				wnd.wantResizeV = true
			} else {
				c.io.SetCursor(ArrowCursor)
			}
			c.dragBehavior(vResizeRect, &wnd.capturedV)
			c.dragBehavior(hResizeRect, &wnd.capturedH)
			// Изменение размеров окна
			if wnd.wantResizeH && c.ActiveWindow == wnd && wnd.capturedH {
				n := newH
				n += c.io.MouseDelta.Y
				if n > wnd.minH {
					newH = n
					if wnd.mainWidgetSpace.scrlY != 0 {
						wnd.mainWidgetSpace.scrlY -= c.io.MouseDelta.Y
					}
				}
			} else if wnd.wantResizeV && c.ActiveWindow == wnd && wnd.capturedV {
				n := newW
				n += c.io.MouseDelta.X
				if n > wnd.minW {
					newW = n
				}
			} else {
				wnd.wantResizeH = false
				wnd.wantResizeV = false
			}
		} else {
			wnd.wantResizeH = false
			wnd.wantResizeV = false
			c.io.SetCursor(ArrowCursor)
		}

		// Only the title bar moves a window; the content must never start a
		// window drag (and therefore a dock operation).
		if wnd.toolbar.h > 0 {
			c.dragBehavior(utils.NewRect(wnd.x, wnd.y, wnd.w, wnd.toolbar.h), &wnd.capturedWin)
		} else {
			wnd.capturedWin = false
		}
		// Изменение положения окна
		wnd.moving = c.ActiveWindow == wnd && wnd.capturedWin && !wnd.wantResizeV &&
			!wnd.wantResizeH && !wnd.capturedInsideWin && !wnd.capturedTextSelection &&
			!c.dragStartedInSelectableText(wnd) && !c.dragStartedInDragBlock()
		if wnd.moving && !c.io.MouseClicked[0] {
			// Ignore the approach delta on the press frame.
			newX += c.io.MouseDelta.X
			newY += c.io.MouseDelta.Y
		}
	}

	wnd.x = newX
	wnd.y = newY
	wnd.h = newH
	wnd.w = newW

	wnd.outerRect = utils.NewRect(wnd.x, wnd.y, wnd.w-wnd.mainWidgetSpace.verticalScrollbar.w, wnd.h)

	wnd.mainWidgetSpace.X = newX
	wnd.mainWidgetSpace.Y = newY + wnd.toolbar.h
	wnd.mainWidgetSpace.W = newW
	wnd.mainWidgetSpace.H = newH - wnd.toolbar.h

	wnd.mainWidgetSpace.cursorX = wnd.mainWidgetSpace.X + c.CurrentStyle.LeftMargin
	wnd.mainWidgetSpace.cursorY = wnd.mainWidgetSpace.Y + c.CurrentStyle.TopMargin

	wnd.mainWidgetSpace.ClipRect = [4]float32{wnd.mainWidgetSpace.X, wnd.mainWidgetSpace.Y,
		wnd.mainWidgetSpace.W - wnd.mainWidgetSpace.verticalScrollbar.w, wnd.mainWidgetSpace.H}

	hoveredWs := c.hoverBehavior(wnd, utils.NewRectS(wnd.mainWidgetSpace.ClipRect))
	actWind := c.ActiveWindow == wnd && c.HoveredWindow == wnd
	wdig := wnd.mainWidgetSpace.widgetSpaceLogic(hoveredWs, actWind, c.io.ScrollY != 0, wnd.buffer, func() draw.ClipRectCompose {
		cl := [4]float32{wnd.x, wnd.y, wnd.w, wnd.h}
		return draw.NewClip(draw.EmptyClip, cl)
	})
	wnd.addDelayedWidget(wdig)

	c.DrawRoundedRect(wnd.buffer, windowName+"-main", wnd.x, wnd.y, wnd.w, wnd.h, mainWindowClr2, draw.AllRounded, 10)
	//c.DrawRect(wnd.buffer, windowName+"-main", wnd.x, wnd.y, wnd.w, wnd.h, mainWindowClr2)
	toolbar := wnd.toolbar
	c.DrawRoundedRect(wnd.buffer, windowName+"-toolbar", wnd.x, wnd.y, wnd.w, toolbar.h, toolbar.clr, draw.TopRect, 10)
	wnd.buffer.SeparateBuffer(emptyTexture, draw.NewClip(draw.EmptyClip, [4]float32{wnd.x, wnd.y, wnd.w, wnd.h}), render.PipelineImage)
	if toolbar.h > 0 {
		titleClip := draw.NewClip(draw.EmptyClip, [4]float32{wnd.x, wnd.y, wnd.w, toolbar.h})
		c.drawButtonLabel(windowName+"-title", windowName, wnd.x+12, wnd.y, wnd.w-24, toolbar.h,
			wnd.buffer, titleClip, Bold())
	}

	if len(c.SelectedTexts) != 0 {
	}

	c.windowStack.Push(wnd)

	if wnd.toolbar.h != 0 {
		//b, hovered, clicked := c.ButtonEX(windowName+"-btn", wnd, wnd.x+wnd.w-25, wnd.y, 25, 25)
		//if hovered {
		//	b.SetColor(softGreen)
		//} else {
		//	b.SetColor(red)
		//}
		//if clicked {
		//	*opened = !*opened
		//}

		//txt, _, _, _, out := c.TextEX(wnd.mainWidgetSpace, windowName+"-txt", windowName, 0, DefaultTextFlag)
		//if out { // Prevent cursor changing because we draw it outside main widget space
		//	wnd.mainWidgetSpace.addCursor(-txt.width(), -txt.ContentHeight())
		//	wnd.mainWidgetSpace.AddVirtualWH(-txt.width(), -txt.ContentHeight())
		//}
		//txt.UpdatePosition([4]float32{wnd.x, wnd.y, txt.width(), txt.ContentHeight()})
		//c.DrawText(wnd.x, wnd.y, txt, c.font.Texture, wnd.buffer, draw.NewClip(draw.EmptyClip, [4]float32{wnd.x, wnd.y, wnd.w, wnd.h}))
	}

	// Draw selected text regions. We do it here because we don't want to draw it in front of text.
	// Maybe in future I will change text selection algorithm and rework this.
	for i, region := range wnd.textRegions {
		coords := region.Min
		bound := region.Max
		c.DrawRect(wnd.buffer, fmt.Sprint(i)+"tregfg", coords.X, coords.Y, bound.X-coords.X, bound.Y-coords.Y, softGreen)
	}
	wnd.buffer.SeparateBuffer(emptyTexture, draw.NewClip(draw.EmptyClip, [4]float32{wnd.x, wnd.y, wnd.w, wnd.h}), render.PipelineImage)
}

var step float32 = 100

func (ws *WidgetSpace) widgetSpaceLogic(hovering, actWind, isScrollable bool, buffer *draw.CmdBuffer, scrollClip func() draw.ClipRectCompose) (delayedWidgets func()) {
	c := ws.ctx

	if hovering {
		c.ActiveWidgetSpaceId = ws.id
		if ws.flags&Scrollable != 0 {
			c.WantScrollFocusWidgetSpaceId = ws.id
		}
	}
	// Scrollbar behavior
	if ws.flags&Scrollable != 0 {
		ws.vertScrollBar()
		//if c.ActiveWindow == wnd && c.HoveredWindow == wnd && c.io.ScrollY != 0 && c.WantScrollFocusWidgetSpaceLastId == ws.id && c.FocusedWidgetSpace == nil {
		if actWind && isScrollable && c.WantScrollFocusWidgetSpaceLastId == ws.id && c.FocusedWidgetSpace == nil {
			ws.handleMouseScroll(float32(c.io.ScrollY))
		}
		if ws.flags&ShowScrollbar != 0 && ws.isVertScrollShown {
			delayedWidgets = func() {
				scrlClip := scrollClip()
				scrl := ws.verticalScrollbar
				c.DrawRoundedRect(buffer, ws.id+"-vertScroll", scrl.x, scrl.y, scrl.w, scrl.h, scrl.clr, draw.AllRounded, 5)
				c.DrawRoundedRect(buffer, ws.id+"-vertScroll-btn", scrl.bX, scrl.bY, scrl.bW, scrl.bH, c.CurrentStyle.BtnColor, draw.AllRounded, 5)
				buffer.SeparateBuffer(emptyTexture, scrlClip, render.PipelineImage)
			}
		}
	}
	return
}

var (
	whiteColor     = [4]float32{255, 255, 255, 1}
	softGreen      = [4]float32{231, 240, 162, 0.8}
	inputBg        = [4]float32{45, 52, 64, 1}
	black          = [4]float32{0, 0, 0, 1}
	red            = [4]float32{255, 0, 0, 1}
	transparent    = [4]float32{0, 0, 0, 0}
	mainWindowClr  = [4]float32{231, 158, 162, 0.8}
	mainWindowClr2 = [4]float32{28, 32, 39, 1}
	letterboxColor = [4]float32{11, 12, 15, 1}
)

func (c *UiContext) getWidget(id string, f func() widgets.Widget) widgets.Widget {
	var widg widgets.Widget
	widg, ok := c.GetWidget(id)
	if !ok {
		widg = f()
		c.AddWidget(id, widg)
	}
	return widg
}

//func ResolvePadding(x, y float32) (padLeft, padTop float32, box [4]float32) {
//	c := ctx()
//	padLeft = c.CurrentStyle.Padding.Left
//	padTop = c.CurrentStyle.Padding.Top
//
//}

// TODO(@Dmitry-dms): Create Stack widget and rework this.
func (c *UiContext) TextButtonEX(wnd *Window, ws *WidgetSpace, id string, msg string) (btn *widgets.Button, txt *widgets.Text, x, y float32, isRow, out, clicked, hovered bool) {
	padding := c.controlPadding()
	txt, _, _, isRow, out = c.TextEX(ws, id+"-text", msg, 0, DefaultTextFlag)
	if out {
		// Prevent cursor changing, because by default if widget is outside widget space,
		// cursor automatically increments by widget's width and height. But in this case TreeNode is a composite
		// widget, so we don't want to lose correct positions inside TreeNode.
		// TODO(@Dmitry-dms): Illustrate this problem.
		ws.addCursor(-txt.Width(), -txt.Height())
		ws.AddVirtualWH(-txt.Width(), -txt.Height())
	}

	btn, x, y, isRow, out = c.ButtonEX(ws, id+"-btn", txt.Width()+padding.WidthSum(), txt.Height()+padding.HeightSum())
	if out {
		//ws.addCursor(-btn.width(), -btn.height())
		//ws.AddVirtualWH(-btn.width(), -btn.height())
		return
	}
	hovered = IsHovered(wnd, ws, btn)
	pressed := hovered && c.io.MouseDown[0]
	clicked = hovered && c.io.MouseClicked[0]
	switch {
	case pressed:
		btn.SetColor(c.CurrentStyle.BtnActiveColor)
	case hovered:
		btn.SetColor(c.CurrentStyle.BtnHoveredColor)
	case btn.IsActive:
		btn.SetColor(c.CurrentStyle.BtnActiveColor)
	default:
		btn.SetColor(c.CurrentStyle.BtnColor)
	}
	if clicked {
		btn.ChangeActive()
	}
	return
}

func (c *UiContext) TextButton(id string, msg string) bool {
	id = c.resolveID(id)
	wnd, ws := c.IsWidgetSpaceAvailable()
	if ws == nil {
		panic("mgui: no active widget space (call BeginWindow before drawing widgets)")
	}
	padding := c.controlPadding()
	btn, txt, x, y, isRow, out, clicked, _ := c.TextButtonEX(wnd, ws, id, msg)
	if out {
		ws.addCursor(-txt.Width(), -txt.Height()-padding.HeightSum())
		ws.AddVirtualWH(-txt.Width(), -txt.Height()-padding.HeightSum())
	}

	clip, buffer := ws.UpdateWidgetPosition(x, y, isRow, wnd, btn)
	c.DrawButton(x, y, btn, buffer, clip)

	txt.UpdatePosition([4]float32{x + padding.Left, y + padding.Top, txt.Width(), txt.Height()})

	c.DrawText(x+padding.Left, y+padding.Top, txt, c.textTexture(txt), buffer, clip)
	return clicked
}

// DragFloat draws a compact numeric field. Dragging horizontally changes the
// value; the window does not move because the field is a drag-block widget.
// Size(w, h) overrides the default 200px width and the control height.
func (c *UiContext) DragFloat(id string, v *float32, speed, min, max float32, opts ...WidgetOption) {
	id = c.resolveID(id)
	wnd, ws := c.IsWidgetSpaceAvailable()
	if ws == nil {
		panic("mgui: no active widget space (call BeginWindow before drawing widgets)")
	}

	o := widgetOptions{width: 200}
	for _, opt := range opts {
		opt(&o)
	}
	width := o.width
	if width <= 0 {
		width = 200
	}
	height := c.ControlHeight(Mono())
	if o.height > 0 {
		height = o.height
	}
	btn, x, y, isRow, out := c.ButtonEX(ws, id, width, height)
	if out {
		return
	}

	hovered := IsHovered(wnd, ws, btn)
	dragging := hovered && c.io.MouseDown[0]
	// Ignore the pointer delta on the press frame: it is the approach motion,
	// not a drag, and would otherwise jump the value when the mouse lands on
	// the field and clicks in the same frame.
	if dragging && !c.io.MouseClicked[0] {
		*v += c.io.MouseDelta.X * speed
		if *v < min {
			*v = min
		}
		if *v > max {
			*v = max
		}
	}

	switch {
	case dragging:
		btn.SetColor(c.CurrentStyle.BtnActiveColor)
	case hovered:
		btn.SetColor(c.CurrentStyle.BtnHoveredColor)
	default:
		btn.SetColor(c.CurrentStyle.BtnColor)
	}

	clip, buffer := ws.UpdateWidgetPosition(x, y, isRow, wnd, btn)
	c.dragBlockRectsNext = append(c.dragBlockRectsNext, utils.NewRect(x, y, width, height))
	c.DrawButton(x, y, btn, buffer, clip)
	c.drawButtonLabel(id, fmt.Sprintf("%.2f", *v), x, y, width, height, buffer, clip, Mono())
}

// DragFloat2 draws two DragFloat fields stacked vertically.
func (c *UiContext) DragFloat2(id string, x, y *float32, speed, min, max float32, opts ...WidgetOption) {
	c.DragFloat(id+"-x", x, speed, min, max, opts...)
	c.DragFloat(id+"-y", y, speed, min, max, opts...)
}

// ColorEdit4 draws four normalized RGBA DragFloat fields.
func (c *UiContext) ColorEdit4(id string, r, g, b, a *float32) {
	for i, label := range []string{"R", "G", "B", "A"} {
		c.Text(fmt.Sprintf("%s-%s-title", id, label), label, DefaultTextFlag)
		var value *float32
		switch i {
		case 0:
			value = r
		case 1:
			value = g
		case 2:
			value = b
		case 3:
			value = a
		}
		c.DragFloat(fmt.Sprintf("%s-%s", id, label), value, 0.005, 0, 1)
	}
}

func (c *UiContext) Slider(id string, i *float32, min, max float32) {
	id = c.resolveID(id)
	wnd, ws := c.IsWidgetSpaceAvailable()
	if ws == nil {
		panic("mgui: no active widget space (call BeginWindow before drawing widgets)")
	}
	slider := c.getWidget(id, func() widgets.Widget {
		return widgets.NewSlider(id, 0, 0, 200, 50, min, max, c.CurrentStyle)
	}).(*widgets.Slider)
	x, y, isRow, out := c.WidgetEX(ws, slider.Width(), slider.Height())
	if out {
		return
	}

	// logic
	{
		slider.HandleMouseDrag(c.io.MouseDelta.X, i, c.dragBehaviorInWindow)
		slider.CalculateNumber(i)
		// In the first launch if number more or less than borders values, we have to make it equal one of them
		if *i > max {
			*i = max
		} else if *i < min {
			*i = min
		}
	}

	clip, buffer := ws.UpdateWidgetPosition(x, y, isRow, wnd, slider)
	c.dragBlockRectsNext = append(c.dragBlockRectsNext, utils.NewRect(x, y, slider.Width(), slider.Height()))

	sl := slider.MainSliderPos()
	c.DrawRect(buffer, id+"slider", sl[0], sl[1], sl[2], sl[3], softGreen)
	btn := slider.BtnSliderPos()
	c.DrawRect(buffer, id+"sliderBtn", btn[0], btn[1], btn[2], btn[3], black)
	wnd.buffer.SeparateBuffer(emptyTexture, clip, render.PipelineImage)
}
func (c *UiContext) DrawRect(buff *draw.CmdBuffer, id string, x, y, w, h float32, clr [4]float32) *widgets.Rectangle {
	return c.DrawRectEX(buff, id, x, y, w, h, clr, draw.StraightCorners, 0)
}

// OverlayRect draws a screen-space rectangle above all windows. It is used for
// drop previews and other overlays that must not be clipped by a panel.
func (c *UiContext) OverlayRect(id string, x, y, w, h float32, clr [4]float32) {
	clip := draw.NewClip(draw.EmptyClip, [4]float32{0, 0, c.io.DisplaySize.X, c.io.DisplaySize.Y})
	c.DrawRect(c.globalBuffer, c.resolveID(id), x, y, w, h, clr)
	c.globalBuffer.SeparateBuffer(emptyTexture, clip, render.PipelineImage)
}

func (c *UiContext) DrawRoundedRect(buff *draw.CmdBuffer, id string, x, y, w, h float32, clr [4]float32, shape draw.RoundedRectShape, radius int) *widgets.Rectangle {
	return c.DrawRectEX(buff, id, x, y, w, h, clr, shape, radius)
}

func (c *UiContext) DrawImageQuad(buffer *draw.CmdBuffer, id string, x, y, w, h float32, texture render.Texture, clr [4]float32, clip draw.ClipRectCompose) {
	img := c.getWidget(id, func() widgets.Widget {
		img := widgets.NewImage2(id, x, y, w, h, texture, clr)
		img.ToggleUpdate()
		return img
	}).(*widgets.Image)
	img.UpdatePosition([4]float32{x, y, w, h})

	if img.Updated {
		img.Vertices, img.Indices = buffer.CreateTexturedRect(x, y, img.Width(), img.Height(), img.TexCoords, img.Color())
		img.Updated = false
	}
	buffer.SendToBuffer(img.Vertices, img.Indices)
	buffer.SeparateBuffer(img.Texture, clip, render.PipelineImage)
}

func (c *UiContext) DrawRectEX(buff *draw.CmdBuffer, id string, x, y, w, h float32, clr [4]float32, shape draw.RoundedRectShape, radius int) *widgets.Rectangle {
	r := c.getWidget(id, func() widgets.Widget {
		r := widgets.NewRectangle(id, x, y, w, h, clr)
		r.ToggleUpdate()
		return r
	}).(*widgets.Rectangle)

	r.UpdatePosition([4]float32{x, y, w, h})

	if r.Updated {
		switch shape {
		case draw.StraightCorners:
			r.Vertices, r.Indices = buff.CreateRect(x, y, r.Width(), r.Height(), r.BackgroundColor)
		default:
			r.Vertices, r.Indices = buff.CreateRoundedRect(x, y, r.Width(), r.Height(), radius, shape, r.BackgroundColor)
		}
		r.Updated = false
	}
	buff.SendToBuffer(r.Vertices, r.Indices)
	return r
}

func RuneIndex(s string, c rune, fromIndex int) int {
	r := []rune(s)
	if fromIndex < 0 {
		fromIndex = 0
	}
	for i := fromIndex; i < len(r); i++ {
		if r[i] == c {
			return i
		}
	}
	return -1
}
func LastRuneIndex(s string, c rune) int {
	r := []rune(s)
	for i := len(r) - 1; i >= 0; i-- {
		if r[i] == c {
			return i
		}
	}
	return -1
}

// wrap Taken from https://commons.apache.org/proper/commons-lang/apidocs/org/apache/commons/lang3/text/WordUtils.html
// FIXME: found a bug when width of the first word less than wrapLength. The first char replaces with '\n'.
func wrap(msg string, wrapLength int) string {
	if wrapLength <= 0 {
		return msg
	}
	str := []rune(msg)
	inputLineLength := len(str)
	offset := 0
	sb := strings.Builder{}
	sb.Grow(len(str))
	for inputLineLength-offset > wrapLength {
		if str[offset] == ' ' {
			offset++
			continue
		}
		spaceToWrapAt := LastRuneIndex(string(str[:wrapLength+offset+1]), ' ')
		if spaceToWrapAt >= offset {
			sb.Write([]byte(string(str[offset:spaceToWrapAt])))
			sb.Write([]byte(string(' '))) // Add space in case of words selection. Without it, words can stick together.
			sb.Write([]byte(string('\n')))
			offset = spaceToWrapAt + 1
		} else {
			spaceToWrapAt = RuneIndex(string(str), ' ', wrapLength+offset)
			if spaceToWrapAt >= 0 {
				sb.Write([]byte(string(str[offset:spaceToWrapAt])))
				sb.Write([]byte(string('\n')))

				offset = spaceToWrapAt + 1
			} else {
				sb.Write([]byte(string(str[offset:])))
				offset = inputLineLength
			}
		}
	}
	if offset > len(str) {
	} else {
		sb.Write([]byte(string(str[offset:])))
	}
	return sb.String()
}

// FitTextToWidth is used to split long string to lines with defined width in px.
// If the length of the word more than border, its chars will be moved to the next line.
// |the quick brown fox jum|
// |ps over the lazy dog   |
func (c *UiContext) FitTextToWidth(_, w float32, msg string) string {
	return fitTextToWidth(c.resolveTextFont(widgetOptions{}), w, msg)
}

func fitTextToWidth(f *fonts.Font, w float32, msg string) string {
	if f == nil || w <= 0 {
		return msg
	}
	r := []rune(msg)
	sb := strings.Builder{}
	sb.Grow(len(r))
	var dw float32
	for _, l := range r {
		if l == '\n' {
			dw = 0
			sb.WriteRune('\n')
			continue
		}
		char := f.GetCharacter(l)
		if char == nil {
			continue
		}
		if dw+float32(char.Advance) < w {
			dw += float32(char.Advance)
			sb.WriteRune(l)
		} else {
			dw = float32(char.Advance)
			sb.WriteRune('\n')
			// Do not let to create space at the new line
			if l != ' ' {
				sb.WriteRune(l)
			}
		}
	}
	return sb.String()
}

// wrapToWidth breaks text into lines using real font advances. It prefers
// spaces and only hard-breaks a word that alone does not fit.
func wrapToWidth(f *fonts.Font, width float32, msg string) string {
	if f == nil || width <= 0 {
		return msg
	}
	var out strings.Builder
	paragraphs := strings.Split(msg, "\n")
	for pi, paragraph := range paragraphs {
		if pi > 0 {
			out.WriteByte('\n')
		}
		runes := []rune(paragraph)
		start := 0
		for start < len(runes) {
			var lineWidth float32
			end := start
			prev := rune(-1)
			lastSpace := -1
			for end < len(runes) {
				r := runes[end]
				char := f.GetCharacter(r)
				if char == nil {
					end++
					continue
				}
				advance := float32(char.Advance)
				if prev >= 0 {
					advance += float32(f.KernChars(prev, r))
				}
				if end > start && lineWidth+advance > width {
					break
				}
				lineWidth += advance
				if r == ' ' {
					lastSpace = end
				}
				prev = r
				end++
			}
			if end >= len(runes) {
				out.WriteString(string(runes[start:]))
				break
			}
			breakAt := end
			if lastSpace > start {
				breakAt = lastSpace
			}
			if breakAt <= start {
				breakAt = start + 1
			}
			out.WriteString(string(runes[start:breakAt]))
			out.WriteByte('\n')
			start = breakAt
			for start < len(runes) && runes[start] == ' ' {
				start++
			}
		}
	}
	return out.String()
}

func (c *UiContext) ClearTextSelection(wnd *Window) {
	c.SelectedTextStart = nil
	c.SelectedTextEnd = nil
	c.SelectedText = ""
	wnd.textRegions = []utils.Rect{}
}

func (c *UiContext) InputTextEX(ws *WidgetSpace, wnd *Window, id string, inputMsg string, inpmsg *string, key GuiKey, flag widgets.TextFlag, opts ...WidgetOption) (txt *widgets.Text, x, y float32, isRow, outOfWs bool) {
	o := widgetOptions{}
	for _, opt := range opts {
		opt(&o)
	}
	font := c.resolveTextFont(o)
	txt = c.getWidget(id, func() widgets.Widget {
		txt = widgets.NewText(id, *inpmsg, ws.cursorX, ws.cursorY, font, c.CurrentStyle, flag)
		txt.Updated = true
		return txt
	}).(*widgets.Text)
	if font != nil && txt.Font != font {
		txt.SetFont(font)
		txt.ToggleUpdate()
	}

	x, y, isRow, outOfWs = c.WidgetEX(ws, txt.Width(), txt.Height())

	// Reflect programmatic changes of the bound string.
	if txt.Message != *inpmsg {
		w, h := txt.Editor.ReplaceBuffer(*inpmsg)
		txt.Message = *inpmsg
		txt.SetWH(w, h)
		txt.ToggleUpdate()
	}

	if key != GuiKey_None && flag&widgets.Editable != 0 && c.FocusedTextInput == txt {
		if c.io.IsKeyModPressed(ModCtrl) && key == GuiKey_A {
			if txt.Editor.Buff.Len() > 0 {
				txt.Editor.SelectionBegin = 0
				txt.Editor.SelectionEnd = txt.Editor.Buff.Len() - 1
				txt.Editor.SelectionPoint = 0
				c.SelectedTextStart = txt
				c.SelectedTextEnd = txt
			}
		} else if key == GuiKey_Home {
			txt.Editor.MoveLineStart()
		} else if key == GuiKey_End {
			txt.Editor.MoveLineEnd()
		} else if key == GuiKey_Backspace {
			txt.Editor.Backspace()
		} else if key == GuiKey_RightArrow {
			txt.Editor.MoveCharRight()
		} else if key == GuiKey_UpArrow {
			txt.Editor.MoveLineUp()
		} else if key == GuiKey_DownArrow {
			txt.Editor.MoveLineDown()
		} else if key == GuiKey_Delete {
			txt.Editor.Delete()
		} else if key == GuiKey_LeftArrow {
			txt.Editor.MoveCharLeft()
		} else if key == GuiKey_Enter {
			txt.Editor.InsertText("\n")
		} else if IsCommandKey(key) {

		} else if key != GuiKey_None {
			txt.Editor.InsertText(inputMsg)
		}

		if !txt.Editor.HasSelection() {
			c.SelectedTextStart = nil
			c.SelectedTextEnd = nil
			wnd.textRegions = wnd.textRegions[:0]
		}

		// Keep the widget, the caller's string and the cached geometry in sync.
		*inpmsg = txt.Editor.String()
		txt.Message = *inpmsg
		txt.SetWH(txt.Editor.TextWidth, txt.Editor.TextHeight)
		txt.ToggleUpdate()
	}
	return
}

func (c *UiContext) getTextInput() (string, GuiKey) {
	k := ""
	key := GuiKey_None
	if c.io.KeyPressedThisFrame && c.FocusedTextInput != nil {
		key = c.io.PressedKey
		k = c.io.keyToString(key)
	}
	return k, key
}

func (c *UiContext) TextInput(id string, w, h float32, message *string) {
	id = c.resolveID(id)
	wnd, rootWs := c.IsWidgetSpaceAvailable()
	if rootWs == nil {
		panic("mgui: no active widget space (call BeginWindow before drawing widgets)")
	}
	var txt *widgets.Text
	if h <= 0 {
		h = c.ControlHeight(Mono())
	}
	x, y, _ := wnd.currentWidgetSpace.getCursorPosition()
	ws := c.subWidgetSpaceHelperWithBackground(wnd, wnd.buffer, id, x, y, w, h, 0, 6, inputBg, draw.AllRounded, Scrollable|FitWidth, func() {
		currWs := wnd.currentWidgetSpace
		msg, key := c.getTextInput()
		txtTmp, x, y, isRow, out := c.InputTextEX(currWs, wnd, id, msg, message, key, widgets.Editable|Selectable, Mono())
		if out {
			return
		} else {
			wnd.VisibleTexts = append(wnd.VisibleTexts, txtTmp)
		}
		txt = txtTmp

		// A single line of text is centered in the field height, so fields keep
		// their designed size while the text follows the font metrics.
		if h > txt.Height() {
			y += (h - txt.Height()) / 2
		}
		x += c.controlPadding().Left
		clip, buffer := currWs.UpdateWidgetPosition(x, y, isRow, wnd, txt)
		c.DrawText(x, y, txt, c.textTexture(txt), buffer, clip)
		if c.FocusedTextInput == txt {
			cx, cy, cw, ch := txt.Editor.CursorPos()
			c.DrawRect(buffer, id+"-caret", x+cx, y+cy, cw, ch, c.CurrentStyle.TextColor)
			buffer.SeparateBuffer(emptyTexture, clip, render.PipelineImage)
		}
	})
	// It is necessary to always monitor the state of the focused text.
	if c.FocusedTextInput == txt && c.io.MouseClicked[0] {
		if utils.PointOutsideRect(c.io.MouseClickedPos[0], utils.NewRectS(ws.ClipRect)) {
			c.FocusedTextInput = nil
			txt.ToggleUpdate()
		}
	}

	if c.hoverBehavior(wnd, utils.NewRectS(ws.ClipRect)) && c.io.MouseClicked[0] {
		c.FocusedTextInput = txt
		if txt != nil {
			pos := c.io.MouseClickedPos[0]
			b := txt.BoundingBox()
			txt.Editor.SetCursorAt(pos.X-b[0], pos.Y-b[1])
			txt.ToggleUpdate()
		}
	}
	rootWs.AddVirtualHeight(ws.H)
	rootWs.addCursor(ws.W, ws.H)
	//wnd.currentWidgetSpace.AddVirtualHeight(ws.H)
	//wnd.addCursor(ws.W, ws.H)
}

// TextWrapped draws text wrapped to width using word splitting.
func (c *UiContext) TextWrapped(id string, width float32, msg string, flag widgets.TextFlag, opts ...WidgetOption) {
	id = c.resolveID(id)
	wnd, ws := c.IsWidgetSpaceAvailable()
	if ws == nil {
		panic("mgui: no active widget space (call BeginWindow before drawing widgets)")
	}

	txt, x, y, isRow, out := c.textEX(ws, id, msg, width, flag|widgets.SplitWords, opts...)
	if out {
		return
	}
	if flag&Selectable != 0 {
		wnd.VisibleTexts = append(wnd.VisibleTexts, txt)
	}

	hovered := IsHovered(wnd, ws, txt)
	if hovered && flag&Selectable != 0 {
		txt.SetTextColor(softGreen)
	} else {
		txt.SetTextColor(c.CurrentStyle.TextColor)
	}
	clip, buffer := ws.UpdateWidgetPosition(x, y, isRow, wnd, txt)

	c.DrawText(x, y, txt, c.textTexture(txt), buffer, clip)
	buffer.SeparateBuffer(emptyTexture, clip, render.PipelineImage)
}

// TextFitted draws text inside w. By default it wraps words; pass Ellipsis()
// to keep one line cut with an ellipsis instead.
func (c *UiContext) TextFitted(id string, w float32, msg string, opts ...WidgetOption) {
	id = c.resolveID(id)
	wnd, ws := c.IsWidgetSpaceAvailable()
	if ws == nil {
		panic("mgui: no active widget space (call BeginWindow before drawing widgets)")
	}
	o := widgetOptions{}
	for _, opt := range opts {
		opt(&o)
	}
	flag := Selectable | widgets.SplitWords
	if o.ellipsis {
		flag = Selectable | widgets.Ellipsis
	}
	txt, x, y, isRow, out := c.textEX(ws, id, msg, w, flag, opts...)
	if out {
		return
	}
	hovered := c.hoverBehavior(wnd, utils.NewRectS(txt.BoundingBox())) && c.ActiveWidgetSpaceId == ws.id
	if hovered {
		txt.SetTextColor(softGreen)
	} else {
		txt.SetTextColor(c.CurrentStyle.TextColor)
	}
	clip, buffer := ws.UpdateWidgetPosition(x, y, isRow, wnd, txt)

	c.DrawText(x, y, txt, c.textTexture(txt), buffer, clip)
}

func (wnd *Window) DefaultClip() draw.ClipRectCompose {
	return draw.NewClip(wnd.currentWidgetSpace.ClipRect, wnd.mainWidgetSpace.ClipRect)
}

func CalculateWidgetInfo(w, h float32, ws *WidgetSpace) (x, y float32, isRow, outWindow bool) {
	x, y, isRow = ws.getCursorPosition()
	if y+h > ws.Y && y <= ws.Y+ws.H {
		y += ws.resolveRowAlign(h)
		return
	} else {
		outWindow = true
		return
	}
}

// Widget
// Может рисоваться внутри окна (w,h)->clip.default или на произвольном месте (x,y,w,h)->clip.ignore
// Если внутри, нужна проверка на сущ. окно и возвращает => (x,y)
// ImageEX(id,x,y,w,h,tuid,tcoords)
// Image(id,w,h,tuid,tcoords) -> WidgetInfo() -> ImageEX(x,y)
// Global.Image(id,x,y,w,h,tuid,tcoords) -> ImageEX(x,y)

// ButtonEx(id,x,y,w,h,tuid,tcoords,clr)
// Button(id,w,h) -> WidgetInfo() -> ButtonEx(x,y,w,h,0,nil)
// Global.Button -> ButtonEx
// ImageButton() -> WidgetInfo() -> ButtonEX(x,y,w,h,1,[4])

// TextEX(id,x,y,w,h,msg,flag)

func (c *UiContext) WidgetEX(ws *WidgetSpace, w, h float32) (x, y float32, isRow, outOfWs bool) {
	x, y, isRow, outOfWs = CalculateWidgetInfo(w, h, ws)
	if outOfWs {
		ws.addCursor(w, h)
		if !isRow {
			ws.AddVirtualWH(w, h)
		}
	}
	return
}

func (c *UiContext) TextEX(ws *WidgetSpace, id string, msg string, newWidth float32, flag widgets.TextFlag) (txt *widgets.Text, x, y float32, isRow, outOfWs bool) {
	return c.textEX(ws, id, msg, newWidth, flag)
}

func (c *UiContext) textEX(ws *WidgetSpace, id string, msg string, newWidth float32, flag widgets.TextFlag, opts ...WidgetOption) (txt *widgets.Text, x, y float32, isRow, outOfWs bool) {
	o := widgetOptions{}
	for _, opt := range opts {
		opt(&o)
	}
	font := c.resolveTextFont(o)

	txt = c.getWidget(id, func() widgets.Widget {
		txt := widgets.NewText(id, msg, ws.cursorX, ws.cursorY, font, c.CurrentStyle, flag)
		txt.Updated = true
		return txt
	}).(*widgets.Text)

	fontChanged := false
	if font != nil && txt.Font != font {
		txt.SetFont(font)
		fontChanged = true
	}

	x, y, isRow, outOfWs = c.WidgetEX(ws, txt.Width(), txt.Height())

	if txt.SourceMessage != msg || fontChanged || (newWidth != 0 && txt.LastWidth != newWidth) {
		txt.ToggleUpdate()
		laidOut := msg
		if flag&widgets.Ellipsis != 0 && newWidth > 0 && font != nil {
			laidOut, _ = font.TruncateEllipsis(msg, newWidth)
		} else if flag&widgets.SplitChars != 0 {
			laidOut = fitTextToWidth(font, newWidth, msg)
		} else if flag&widgets.SplitWords != 0 {
			laidOut = wrapToWidth(font, newWidth, msg)
		}
		width, height := txt.Editor.ReplaceBuffer(laidOut)
		txt.Message = laidOut
		txt.SourceMessage = msg
		txt.SetWH(width, height)
		txt.LastWidth = newWidth
	}
	return
}

// ControlHeight returns the height of a single-line button or field for the
// given text options, rounded to whole device pixels. It follows the font line
// height and Style.ControlPadding, so controls stay proportional to the text.
func (c *UiContext) ControlHeight(opts ...WidgetOption) float32 {
	o := widgetOptions{}
	for _, opt := range opts {
		opt(&o)
	}
	line := c.lineHeight(o)
	pad := c.controlPadding()
	h := line + pad.Top + pad.Bottom
	if h < line {
		h = line
	}
	return float32(math.Max(1, math.Round(float64(h))))
}

// MeasureText returns the pixel size of msg with the given text options.
func (c *UiContext) MeasureText(msg string, opts ...WidgetOption) (width, height float32) {
	o := widgetOptions{}
	for _, opt := range opts {
		opt(&o)
	}
	f := c.resolveTextFont(o)
	if f == nil {
		return 0, 0
	}
	return f.Measure(msg)
}

// ControlWidth returns the width of a label plus Style.ControlPadding, rounded
// to whole device pixels.
func (c *UiContext) ControlWidth(msg string, opts ...WidgetOption) float32 {
	w, _ := c.MeasureText(msg, opts...)
	pad := c.controlPadding()
	return float32(math.Max(1, math.Round(float64(w+pad.Left+pad.Right))))
}

// controlPadding returns the inner padding used by buttons and fields.
func (c *UiContext) controlPadding() styles.Padding {
	if c.CurrentStyle == nil {
		return styles.DefaultStyle.ControlPadding
	}
	return c.CurrentStyle.ControlPadding
}

// lineHeight returns the line height of the font a widget would use.
func (c *UiContext) lineHeight(o widgetOptions) float32 {
	if f := c.resolveTextFont(o); f != nil && f.Metrics.LineHeight > 0 {
		return float32(f.Metrics.LineHeight)
	}
	if o.fontSize > 0 {
		return float32(o.fontSize)
	}
	if c.CurrentStyle != nil && c.CurrentStyle.FontSize > 0 {
		return float32(c.CurrentStyle.FontSize)
	}
	return 16
}

// resolveTextFont maps style defaults and per-widget options to a font.
func (c *UiContext) resolveTextFont(o widgetOptions) *fonts.Font {
	style := c.CurrentStyle
	family := o.fontFamily
	size := o.fontSize
	weight := o.fontWeight
	if weight == "" {
		weight = fonts.WeightRegular
	}
	if family == "" {
		if o.mono {
			if style != nil {
				family = style.MonoFontFamily
			}
			if family == "" {
				family = "mono"
			}
		} else {
			if style != nil {
				family = style.FontFamily
			}
			if family == "" {
				family = "sans"
			}
		}
	}
	if size <= 0 && style != nil {
		if o.mono {
			size = style.MonoFontSize
		} else {
			size = style.FontSize
		}
	}
	if size <= 0 {
		size = 16
	}
	if c.fontManager != nil {
		if f := c.fontManager.Font(family, weight, size); f != nil {
			return f
		}
	}
	return c.font
}

// textTexture returns the atlas texture of the text's font.
func (c *UiContext) textTexture(txt *widgets.Text) render.Texture {
	if txt != nil && txt.Font != nil && txt.Font.Texture.IsValid() {
		return txt.Font.Texture
	}
	if c.font != nil {
		return c.font.Texture
	}
	return emptyTexture
}

func (c *UiContext) ImageEX(ws *WidgetSpace, id string, w, h float32, texture render.Texture, clr [4]float32) (img *widgets.Image, x, y float32, isRow, outOfWs bool) {
	img = c.getWidget(id, func() widgets.Widget {
		img2 := widgets.NewImage2(id, ws.cursorX, ws.cursorY, w, h, texture, clr)
		img2.Updated = true
		return img2
	}).(*widgets.Image)

	x, y, isRow, outOfWs = CalculateWidgetInfo(w, h, ws)
	if outOfWs {
		ws.addCursor(w, h)
		if !isRow {
			ws.AddVirtualWH(w, h)
		}
		outOfWs = true
		return
	}
	// The widget is cached by id, but callers may resize or move it (for
	// example the viewport when the editor window or a dock panel changes
	// size). Keep hit-testing in sync with the current frame.
	img.UpdatePosition([4]float32{x, y, w, h})
	return
}

func ClipRect(wnd *Window) draw.ClipRectCompose {
	var clip draw.ClipRectCompose
	if wnd.currentWidgetSpace.flags&IgnoreClipping != 0 {
		clip = draw.NewClip(draw.EmptyClip, wnd.currentWidgetSpace.ClipRect)
	} else {
		clip = wnd.DefaultClip()
	}
	return clip
}
func (c *UiContext) DrawButton(x, y float32, btn *widgets.Button, buffer *draw.CmdBuffer, clip draw.ClipRectCompose) {
	if btn.Updated {
		btn.Vertices, btn.Indices = buffer.CreateRoundedRect(x, y, btn.Width(), btn.Height(),
			6, draw.AllRounded, btn.Color())
		btn.Updated = false
	}
	buffer.SendToBuffer(btn.Vertices, btn.Indices)
	buffer.SeparateBuffer(emptyTexture, clip, render.PipelineImage)
}
func (c *UiContext) DrawImage(x, y float32, img *widgets.Image, buffer *draw.CmdBuffer, clip draw.ClipRectCompose) {
	if img.Updated {
		img.Vertices, img.Indices = buffer.CreateTexturedRect(x, y, img.Width(), img.Height(), img.TexCoords, img.Color())
		img.Updated = false
	}
	buffer.SendToBuffer(img.Vertices, img.Indices)
	buffer.SeparateBuffer(img.Texture, clip, render.PipelineImage)
}

func (c *UiContext) GlobalWidgetSpace(id string, x, y, w, h float32, flag WidgetSpaceFlag, widgFunc func()) {
	id = c.resolveID(id)
	c.subWidgetSpaceHelper(nil, c.globalBuffer, id+"global-ws", x, y, w, h, flag, func() {
		ws := c.getWidgetSpace(id+"global-ws", w, h, flag)
		// Widgets inside a global space must target the global buffer even when
		// the call happens between BeginWindow and EndWindow. Restore the flag
		// afterwards so later window widgets keep using the window buffer.
		prevGlobal := c.CurrentGlobalWidgetSpace
		c.CurrentGlobalWidgetSpace = ws
		defer func() { c.CurrentGlobalWidgetSpace = prevGlobal }()
		if wnd := c.windowStack.Peek(); wnd != nil {
			prevWs := wnd.currentWidgetSpace
			wnd.currentWidgetSpace = ws
			widgFunc()
			wnd.currentWidgetSpace = prevWs
			return
		}
		widgFunc()
	})
}

//func GlobalImage(id string, x, y, w, h float32, texId uint32, texCoords [4]float32) bool {
//	c := ctx()
//	var ws *WidgetSpace
//	var clicked bool
//	ws = c.subWidgetSpaceHelper(nil, c.globalBuffer, "wsp-"+id, x, y, w, h, IgnoreClipping, func() {
//		ws = c.getWidgetSpace("wsp-"+id, w, h, IgnoreClipping)
//		img, x, y, isRow, out := c.ImageEX(ws, id, w, h, texId, texCoords, whiteColor)
//		if out {
//			return
//		}
//		hovered := utils.PointInRect(c.io.MousePos, utils.NewRectS(img.BoundingBox()))
//		clicked = hovered && c.io.MouseClicked[0]
//		if hovered {
//			img.SetColor(red)
//		} else {
//			img.SetColor(whiteColor)
//		}
//		clip, buff := ws.UpdateWidgetPosition(x, y, isRow, nil, img)
//
//		c.DrawImage(x, y, img, buff, clip)
//	})
//
//	return clicked
//}

func (c *UiContext) IsWidgetSpaceAvailable() (wnd *Window, ws *WidgetSpace) {
	wnd = c.getPeekWindow()
	if wnd != nil {
		ws = wnd.currentWidgetSpace
	} else if c.CurrentGlobalWidgetSpace != nil {
		ws = c.CurrentGlobalWidgetSpace
	}
	return
}

func IsHovered(wnd *Window, ws *WidgetSpace, w widgets.Widget) (hovered bool) {
	c := ws.ctx
	if wnd == nil {
		hovered = utils.PointInRect(c.io.MousePos, utils.NewRectS(w.BoundingBox())) && c.ActiveWidgetSpaceId == ws.id
	} else {
		hovered = c.hoverBehavior(wnd, utils.NewRectS(w.BoundingBox()))
		//hovered = hovered && c.ActiveWidgetSpaceId == ws.id
	}
	if hovered {
		c.ActiveWidget = w.Id()
	}
	return
}

func (c *UiContext) Image(id string, w, h float32, texture render.Texture) bool {
	id = c.resolveID(id)

	wnd, ws := c.IsWidgetSpaceAvailable()
	if ws == nil {
		panic("mgui: no active widget space (call BeginWindow before drawing widgets)")
	}

	img, x, y, isRow, out := c.ImageEX(ws, id, w, h, texture, whiteColor)
	if out {
		return false
	}

	hovered := IsHovered(wnd, ws, img)
	clicked := hovered && c.io.MouseClicked[0]
	if hovered {
		c.setActiveWidget(img.Id())
	}
	img.SetColor(whiteColor)
	clip, buffer := ws.UpdateWidgetPosition(x, y, isRow, wnd, img)
	//println(int(x))
	//js.Global().Get("console").Call("log", "img", x, y)
	c.DrawImage(x, y, img, buffer, clip)
	return clicked
}

// ImageAspect draws an image inside a w×h box, scaled to fit while keeping its
// aspect ratio. The unused space is filled with a dark letterbox. The widget
// occupies the whole box, so clicks on the bars are reported as well.
func (c *UiContext) ImageAspect(id string, w, h float32, texture render.Texture) bool {
	id = c.resolveID(id)

	wnd, ws := c.IsWidgetSpaceAvailable()
	if ws == nil {
		panic("mgui: no active widget space (call BeginWindow before drawing widgets)")
	}

	img, x, y, isRow, out := c.ImageEX(ws, id, w, h, texture, whiteColor)
	if out {
		return false
	}

	hovered := IsHovered(wnd, ws, img)
	clicked := hovered && c.io.MouseClicked[0]
	if hovered {
		c.setActiveWidget(img.Id())
	}
	img.SetColor(whiteColor)
	clip, buffer := ws.UpdateWidgetPosition(x, y, isRow, wnd, img)

	c.DrawRect(buffer, id+"-letterbox", x, y, w, h, letterboxColor)
	fw, fh := utils.FitSize(w, h, float32(texture.Width()), float32(texture.Height()))
	if fw > 0 && fh > 0 {
		fx := x + (w-fw)/2
		fy := y + (h-fh)/2
		c.DrawImageQuad(buffer, id+"-scaled", fx, fy, fw, fh, texture, whiteColor, clip)
	}
	return clicked
}

func (c *UiContext) Text(id string, msg string, flag widgets.TextFlag, opts ...WidgetOption) {
	id = c.resolveID(id)
	wnd, ws := c.IsWidgetSpaceAvailable()
	if ws == nil {
		panic("mgui: no active widget space (call BeginWindow before drawing widgets)")
	}

	txt, x, y, isRow, out := c.textEX(ws, id, msg, 0, flag, opts...)

	if out {
		return
	} else if flag&Selectable != 0 {
		wnd.VisibleTexts = append(wnd.VisibleTexts, txt)
	}
	hovered := IsHovered(wnd, ws, txt)
	if hovered && flag&Selectable != 0 {
		txt.SetTextColor(softGreen)
	} else {
		txt.SetTextColor(c.CurrentStyle.TextColor)
	}
	clip, buffer := ws.UpdateWidgetPosition(x, y, isRow, wnd, txt)

	c.DrawText(x, y, txt, c.textTexture(txt), buffer, clip)
	buffer.SeparateBuffer(emptyTexture, clip, render.PipelineImage)
}

func (c *UiContext) DrawText(x, y float32, txt *widgets.Text, texture render.Texture, buffer *draw.CmdBuffer, clip draw.ClipRectCompose) {
	if txt.Updated {
		txt.Runs = c.textRuns(buffer, txt, x, y)
		txt.Updated = false
	}
	// TODO(@Dmitry-dms): Is there a way to place all text widgets on screen in 1 draw call? However, we may lose the ability to trim the text within the boundaries.
	for _, run := range txt.Runs {
		buffer.SendToBuffer(run.Vertices, run.Indices)
		runTexture := texture
		opts := draw.BatchOptions{}
		font := run.Font
		if font == nil {
			font = c.font
		}
		if font != nil && font.Type == "msdf" {
			opts.ScreenPxRange = font.ScreenPxRange()
		}
		pipeline := c.textPipelineFor(font)
		if font != nil && font.Texture.IsValid() {
			runTexture = font.Texture
			if font.Texture.IsCoverage() {
				pipeline = render.PipelineCoverageText
			}
		}
		buffer.SeparateBufferWith(runTexture, clip, pipeline, opts)
	}
}

// textPipeline maps the loaded font type to the render pipeline.
func (c *UiContext) textPipeline() render.PipelineID {
	return c.textPipelineFor(c.font)
}

func (c *UiContext) textPipelineFor(font *fonts.Font) render.PipelineID {
	if font != nil && font.Type == "msdf" {
		return render.PipelineMSDFText
	}
	return render.PipelineBitmapText
}

// textRuns converts laid-out characters into neutral draw.Glyph quads grouped
// by the font that owns each glyph. This keeps the draw package free of widgets
// and fonts while allowing fallback fonts in one text widget. The text origin
// is snapped once, so every glyph quad stays on the pixel grid.
func (c *UiContext) textRuns(buffer *draw.CmdBuffer, txt *widgets.Text, x, y float32) []widgets.TextRun {
	chars := txt.Editor.CharsInfo
	originX := float32(math.Round(float64(x)))
	originY := float32(math.Round(float64(y)))
	yFlipped := c.io.DisplaySize.Y - originY

	var runs []widgets.TextRun
	var glyphs []draw.Glyph
	var runFont *fonts.Font
	flush := func() {
		if len(glyphs) == 0 {
			return
		}
		vertices, indices := buffer.CreateTextGlyphs(glyphs)
		runs = append(runs, widgets.TextRun{Font: runFont, Vertices: vertices, Indices: indices})
		glyphs = glyphs[:0]
	}

	for _, ch := range chars {
		info := ch.Info
		if info == nil || info.Width <= 0 || info.Height <= 0 {
			continue
		}
		font := info.Font
		if font == nil {
			font = txt.Font
		}
		if len(glyphs) > 0 && font != runFont {
			flush()
		}
		runFont = font
		glyphs = append(glyphs, draw.Glyph{
			X:     originX + ch.Xpos,
			Y:     yFlipped - ch.Ypos,
			W:     float32(info.Width),
			H:     float32(info.Height),
			U0:    info.TexCoords[0].X,
			V0:    info.TexCoords[0].Y,
			U1:    info.TexCoords[1].X,
			V1:    info.TexCoords[1].Y,
			Color: txt.CurrentColor,
		})
	}
	flush()
	return runs
}
func (ws *WidgetSpace) UpdateWidgetPosition(xPos, yPos float32, isRow bool, wnd *Window, w widgets.Widget) (clip draw.ClipRectCompose, buffer *draw.CmdBuffer) {
	c := ws.ctx
	w.UpdatePosition([4]float32{xPos, yPos, w.Width(), w.Height()})
	if wnd != nil {
		// Window.addCursor also applies the row/column item spacing.
		wnd.addCursor(w.Width(), w.Height())
	} else {
		ws.addCursor(w.Width(), w.Height())
	}
	if !isRow {
		ws.AddVirtualWH(w.Width(), w.Height())
	}
	if wnd == nil || c.CurrentGlobalWidgetSpace != nil {
		clip = ws.Clip()
		buffer = c.globalBuffer
	} else {
		clip = ClipRect(wnd)
		buffer = wnd.buffer
	}
	return
}

func (w *Window) addDelayedWidget(f func()) {
	if f != nil {
		w.delayedWidgets = append(w.delayedWidgets, f)
	}
}

// VSpace adds vertical space. The default height is 20 pixels.
func (c *UiContext) VSpace(id string, height ...float32) {
	id = c.resolveID(id)
	wnd := c.windowStack.Peek()
	var s *widgets.VSpace
	x, y, isRow := wnd.currentWidgetSpace.getCursorPosition()

	h := float32(20)
	if len(height) > 0 {
		h = height[0]
	}

	s = c.getWidget(id, func() widgets.Widget {
		s := widgets.NewVertSpace(id, [4]float32{x, y, 100, h})
		return s
	}).(*widgets.VSpace)
	s.UpdatePosition([4]float32{x, y, 100, h})

	wnd.currentWidgetSpace.UpdateWidgetPosition(x, y, isRow, wnd, s)
}

// HSpace adds horizontal space without advancing to a new line. It is used
// for indentation inside rows.
func (c *UiContext) HSpace(id string, width ...float32) {
	id = c.resolveID(id)
	wnd := c.windowStack.Peek()
	x, y, isRow := wnd.currentWidgetSpace.getCursorPosition()

	w := float32(8)
	if len(width) > 0 {
		w = width[0]
	}
	if w < 0 {
		w = 0
	}

	s := c.getWidget(id, func() widgets.Widget {
		return widgets.NewVertSpace(id, [4]float32{x, y, w, 0})
	}).(*widgets.VSpace)
	s.UpdatePosition([4]float32{x, y, w, 0})

	wnd.currentWidgetSpace.UpdateWidgetPosition(x, y, isRow, wnd, s)
}

func (c *UiContext) hoverBehavior(wnd *Window, rect utils.Rect) bool {
	inRect := utils.PointInRect(c.io.MousePos, utils.NewRect(rect.Min.X, rect.Min.Y, rect.Width(), rect.Height()))
	if wnd == nil {
		// FIXME: incorrect calculation
		focusedWidgSpace := false
		// Accept widget actions only from focused widget space
		if c.FocusedWidgetSpace != nil {
			if c.CurrentGlobalWidgetSpace.id != c.ActiveWidgetSpaceId {
				focusedWidgSpace = true
			}
		}
		return inRect && !focusedWidgSpace
	}
	inWindow := RegionHit(c.io.MousePos.X, c.io.MousePos.Y, wnd.x, wnd.y, wnd.w, wnd.h)

	focusedWidgSpace := false
	// Accept widget actions only from focused widget space
	if c.FocusedWidgetSpace != nil {
		if wnd.currentWidgetSpace != c.FocusedWidgetSpace {
			focusedWidgSpace = true
		}
	}
	// Hover follows the topmost window under the pointer, not only the window
	// that was clicked last; clicking still controls focus and raising.
	return c.HoveredWindow == wnd && inRect && inWindow && !focusedWidgSpace
}

func (c *UiContext) TreeNode(id string, msg string, widgFunc func()) bool {
	id = c.resolveID(id)

	wnd, ws := c.IsWidgetSpaceAvailable()
	if ws == nil {
		panic("mgui: no active widget space (call BeginWindow before drawing widgets)")
	}
	padding := c.controlPadding()
	//PushStyleVar1f(FontScale, 1)
	btn, txt, x, y, isRow, out, clicked, _ := c.TextButtonEX(wnd, ws, id, msg)
	if out {
		ws.addCursor(-txt.Width(), -txt.Height()-padding.HeightSum())
		ws.AddVirtualWH(-txt.Width(), -txt.Height()-padding.HeightSum())
	}
	//PopStyleVar()

	btn.SetWidth(wnd.w)
	clip, buffer := ws.UpdateWidgetPosition(x, y, isRow, wnd, btn)
	c.DrawButton(x, y, btn, buffer, clip)

	txt.UpdatePosition([4]float32{x + padding.Left, y + padding.Top, txt.Width(), txt.Height()})

	c.DrawText(x+padding.Left, y+padding.Top, txt, c.textTexture(txt), buffer, clip)
	if btn.IsActive {
		x += 50 // TODO(@Dmitry-dms): remove this literal
		childWs := c.subWidgetSpaceHelper(wnd, wnd.buffer, id, x, y+btn.Height(), 0, 0, NotScrollable|Resizable, widgFunc)
		ws.addCursor(childWs.W, childWs.H)
		ws.AddVirtualWH(childWs.W, childWs.H)
	}

	return clicked
}

//func (c *UiContext) textButton(id string, wnd *Window, msg string, x, y float32, align widgets.TextAlign) (tBtn *widgets.TextButton, hovered, clicked bool) {
//	tBtn = c.getWidget(id, func() widgets.Widget {
//		w, h, _, p := c.font.CalculateTextBounds(msg, c.CurrentStyle.FontScale)
//		return widgets.NewTextButton(id, x, y, w, h, msg, p, align, widgets.AllPadding, c.CurrentStyle)
//	}).(*widgets.TextButton)
//	if msg != tBtn.Message {
//		tBtn.Message = msg
//		w, h, _, p := c.font.CalculateTextBounds(msg, c.CurrentStyle.FontScale)
//		tBtn.Text.Chars = p
//		tBtn.SetWH(w, h)
//	}
//	hovered = c.hoverBehavior(wnd, utils.NewRectS(tBtn.BoundingBox()))
//	if hovered {
//		c.setActiveWidget(tBtn.Id)
//	}
//	clicked = c.io.MouseClicked[0] && hovered
//	if clicked {
//		tBtn.ChangeActive()
//	}
//	return
//}

func (c *UiContext) ButtonEX(ws *WidgetSpace, id string, w, h float32) (btn *widgets.Button, x, y float32, isRow, outOfWs bool) {
	btn = c.getWidget(id, func() widgets.Widget {
		return widgets.NewButton(id, ws.cursorX, ws.cursorY, w, h, c.CurrentStyle.BtnColor)
	}).(*widgets.Button)
	x, y, isRow, outOfWs = CalculateWidgetInfo(w, h, ws)
	if outOfWs {
		ws.addCursor(w, h)
		if !isRow {
			ws.AddVirtualWH(w, h)
		}
		outOfWs = true
		return
	}
	return
}

// WidgetOption customizes a widget.
type WidgetOption func(*widgetOptions)

type widgetOptions struct {
	label         string
	width, height float32
	color         [4]float32
	hasColor      bool

	fontFamily string
	fontSize   int
	fontWeight fonts.Weight
	mono       bool
	hasFont    bool
	ellipsis   bool
}

// Label adds a text label (currently used by Button).
func Label(text string) WidgetOption {
	return func(o *widgetOptions) { o.label = text }
}

// Size overrides the widget size.
func Size(w, h float32) WidgetOption {
	return func(o *widgetOptions) { o.width, o.height = w, h }
}

// Color overrides the widget color.
func Color(clr [4]float32) WidgetOption {
	return func(o *widgetOptions) {
		o.color = clr
		o.hasColor = true
	}
}

// FontFamily selects a font family registered in UiContext's font manager.
func FontFamily(family string) WidgetOption {
	return func(o *widgetOptions) {
		o.fontFamily = family
		o.hasFont = true
	}
}

// FontSize sets the text size in device pixels for this widget.
func FontSize(sizePx int) WidgetOption {
	return func(o *widgetOptions) {
		o.fontSize = sizePx
		o.hasFont = true
	}
}

// Bold selects the bold weight of the current font family.
func Bold() WidgetOption {
	return func(o *widgetOptions) {
		o.fontWeight = fonts.WeightBold
		o.hasFont = true
	}
}

// Mono selects the monospace role (fields and numeric values).
func Mono() WidgetOption {
	return func(o *widgetOptions) {
		o.mono = true
		o.hasFont = true
	}
}

// Ellipsis keeps text on one line, cutting it with "…" when it does not fit.
func Ellipsis() WidgetOption {
	return func(o *widgetOptions) { o.ellipsis = true }
}

func (c *UiContext) Button(id string, opts ...WidgetOption) bool {
	id = c.resolveID(id)

	o := widgetOptions{width: 100, height: 100}
	for _, opt := range opts {
		opt(&o)
	}

	wnd, ws := c.IsWidgetSpaceAvailable()
	if ws == nil {
		panic("mgui: no active widget space (call BeginWindow before drawing widgets)")
	}

	var clicked, hovered bool
	btn, x, y, isRow, out := c.ButtonEX(ws, id, o.width, o.height)
	if out {
		return false
	}
	hovered = IsHovered(wnd, ws, btn)
	pressed := hovered && c.io.MouseDown[0]
	clicked = hovered && c.io.MouseClicked[0]

	switch {
	case o.hasColor:
		btn.SetColor(o.color)
	case pressed:
		btn.SetColor(c.CurrentStyle.BtnActiveColor)
	case hovered:
		btn.SetColor(c.CurrentStyle.BtnHoveredColor)
	case btn.IsActive:
		btn.SetColor(c.CurrentStyle.BtnActiveColor)
	default:
		btn.SetColor(c.CurrentStyle.BtnColor)
	}

	clip, buffer := ws.UpdateWidgetPosition(x, y, isRow, wnd, btn)

	c.DrawButton(x, y, btn, buffer, clip)
	if o.label != "" {
		c.drawButtonLabel(id, o.label, x, y, o.width, o.height, buffer, clip)
	}
	return clicked
}

// drawButtonLabel draws a centered label without advancing the layout cursor.
func (c *UiContext) drawButtonLabel(id, label string, x, y, w, h float32, buffer *draw.CmdBuffer, clip draw.ClipRectCompose, opts ...WidgetOption) {
	txtID := id + "-label"
	o := widgetOptions{}
	for _, opt := range opts {
		opt(&o)
	}
	font := c.resolveTextFont(o)
	txt := c.getWidget(txtID, func() widgets.Widget {
		return widgets.NewText(txtID, label, x, y, font, c.CurrentStyle, DefaultTextFlag)
	}).(*widgets.Text)
	fontChanged := font != nil && txt.Font != font
	if fontChanged {
		txt.SetFont(font)
	}

	// A label that does not fit is cut with an ellipsis instead of overflowing
	// the button and being clipped in the middle of a glyph.
	shown := label
	if font != nil && w > 4 {
		if cut, ok := font.TruncateEllipsis(label, w-4); ok {
			shown = cut
		}
	}
	if txt.SourceMessage != label || txt.Message != shown || fontChanged {
		width, height := txt.Editor.ReplaceBuffer(shown)
		txt.Message = shown
		txt.SourceMessage = label
		txt.SetWH(width, height)
		txt.ToggleUpdate()
	}
	txt.SetTextColor(c.CurrentStyle.TextColor)

	tx := x + (w-txt.Width())/2
	ty := y + (h-txt.Height())/2
	txt.UpdatePosition([4]float32{tx, ty, txt.Width(), txt.Height()})
	c.DrawText(tx, ty, txt, c.textTexture(txt), buffer, clip)
}

func (wnd *Window) addCursor(width, height float32) {
	row, ok := wnd.currentWidgetSpace.getCurrentRow()
	if !ok {
		ws := wnd.currentWidgetSpace
		ws.cursorY += height
		spacing := ws.ctx.CurrentStyle.VerticalSpacing
		if height > 0 && spacing > 0 {
			ws.cursorY += spacing
			ws.AddVirtualHeight(spacing)
		}
	} else {
		if row.RequireColumn {
			step := height + row.ItemSpacing
			row.CursorY += step
			row.UpdateColWidth(width)
			row.AddColHeight(step)
		} else {
			step := width + row.ItemSpacing
			row.CursorX += step
			row.W += step
			row.UpdateHeight(height)
		}
	}
}

func (c *UiContext) setActiveWidget(id string) {
	c.ActiveWidget = id
}

func (c *UiContext) Selection(id string, index *int, data []string, arrowBtn render.Texture) {
	id = c.resolveID(id)
	wnd, ws := c.IsWidgetSpaceAvailable()
	if ws == nil {
		panic("mgui: no active widget space (call BeginWindow before drawing widgets)")
	}
	padding := c.controlPadding()
	var s *widgets.Selection
	// Need to use WS because text may not fit into ButtonEX, so it should be clipped
	c.SubWidgetSpace(id+"---", 0, 0, Resizable|HideScrollbar, func() {
		c.Row(id+"row--", widgets.VerticalAlign, func() {
			originX, originY, isRow := wnd.currentWidgetSpace.getCursorPosition()

			// text at first, because selection height depends on text's height
			txt, _, _, _, _ := c.TextEX(ws, data[*index]+"--"+id, data[*index], 0, DefaultTextFlag)

			s = c.getWidget(id, func() widgets.Widget {
				return widgets.NewSelection(id, originX, originY, 300, txt.Height()+padding.HeightSum())
			}).(*widgets.Selection)

			// arrow button
			img, _, imgY, _, out := c.ImageEX(ws, id+"sel-arrow", s.Height(), s.Height(), arrowBtn, whiteColor)
			if out {
				return
			}

			img.UpdatePosition([4]float32{originX + s.Width() - img.Width(), imgY, img.Width(), img.Height()})
			hovered := IsHovered(wnd, ws, img)

			clicked := hovered && c.io.MouseClicked[0]
			c.DrawRect(wnd.buffer, id+"sel-rect", originX, originY, s.Width(), s.Height(), whiteColor)

			wnd.currentWidgetSpace.UpdateWidgetPosition(originX, originY, isRow, wnd, s)
			wnd.buffer.SeparateBuffer(emptyTexture, wnd.DefaultClip(), render.PipelineImage)

			c.DrawImage(originX+s.Width()-img.Width(), imgY, img, wnd.buffer, wnd.DefaultClip())

			txt.UpdatePosition([4]float32{originX + padding.Left, originY + padding.Top, txt.Width(), txt.Height()})

			txtClip := wnd.DefaultClip()
			txtClip.ClipRect[2] = txtClip.ClipRect[2] - img.Width()
			c.DrawText(originX+padding.Left, originY+padding.Top, txt, c.textTexture(txt), wnd.buffer, txtClip)

			if clicked {
				s.Opened = true
				c.setActiveWidget(id)
			}
			if c.ActiveWidget != id {
				s.Opened = false
			}
		})
	})

	c.ContextMenu(id, IgnoreClipping, func() {
		for i, datum := range data {
			childWs := wnd.currentWidgetSpace
			//x, y, _ := wnd.currentWidgetSpace.getCursorPosition()
			btn, txt, x, y, isRow, _, clicked, _ := c.TextButtonEX(nil, childWs, datum+"_btnT_"+id, datum)
			//tbt, _, clicked := c.textButton(datum+"_btnT_"+id, wnd, datum, x, y, widgets.Left)
			if clicked {
				*index = i
				c.FocusedWidgetSpace = nil
			}
			btn.SetWidth(s.Width())

			clip, buffer := childWs.UpdateWidgetPosition(x, y, isRow, nil, btn)
			c.DrawButton(x, y, btn, buffer, clip)

			txt.UpdatePosition([4]float32{x + padding.Left, y + padding.Top, txt.Width(), txt.Height()})

			c.DrawText(x+padding.Left, y+padding.Top, txt, c.textTexture(txt), buffer, clip)
		}
	})
}

func (c *UiContext) ContextMenu(ownerWidgetId string, flag WidgetSpaceFlag, widgFunc func()) {
	wnd := c.windowStack.Peek()
	var bb [4]float32
	widg, ok := c.GetWidget(ownerWidgetId)
	if !ok {
		return
	}
	bb = widg.BoundingBox()
	id := ownerWidgetId + "-ws-context"
	ws := c.getWidgetSpace(id, 0, 0, Resizable|FitWidth|flag)
	if c.LastActiveWidget == widg.Id() {
		c.FocusedWidgetSpace = ws
	}
	if c.FocusedWidgetSpace == ws {
		f := func() {
			c.DrawRect(wnd.buffer, id, bb[0], bb[1]+widg.Height(), ws.W, ws.H, whiteColor)
			c.subWidgetSpaceHelper(wnd, wnd.buffer, id, bb[0], bb[1]+widg.Height(), widg.Width(), 0, Resizable|FitWidth|flag, widgFunc)
		}
		wnd.addDelayedWidget(f)
	}
}
func (c *UiContext) Tooltip(id string, widgFunc func()) {
	id = c.resolveID(id)
	x, y := c.io.MousePos.X+10, c.io.MousePos.Y+5
	//wnd := c.windowStack.Peek()

	//ws := c.getWidgetSpace(id, 0, 0, Resizable|IgnoreClipping)
	c.GlobalWidgetSpace(id+"global-ws", x, y, 0, 0, Resizable|IgnoreClipping, widgFunc)

	//wnd.addDelayedWidget(func() {
	//c.GlobalWidgetSpace(id+"glWs", x, y, 0, 0, Resizable|IgnoreClipping, widgFunc)
	//c.subWidgetSpaceHelperWithBackground(wnd, wnd.buffer, id, x, y, 0, 0, 0, 0, black, draw.StraightCorners, Resizable|IgnoreClipping, widgFunc)
	//wnd.buffer.CreateRect(x, y, ws.W, ws.H, 0, draw.StraightCorners, 0, black, draw.NewClip(draw.EmptyClip, ws.ClipRect))
	//c.subWidgetSpaceHelper(wnd, wnd.buffer, id, x, y, 0, 0, Resizable|IgnoreClipping, widgFunc)
	//})
}

func (c *UiContext) Column(id string, widgFunc func()) {
	id = c.resolveID(id)
	wnd := c.windowStack.Peek()
	var hl *widgets.HybridLayout
	hl, ok := wnd.currentWidgetSpace.getCurrentRow()
	if !ok {
		return
	}
	hl.RequireColumn = true
	hl.CurrentColH, hl.CurrentColW = 0, 0

	widgFunc()

	hl.RequireColumn = false
	hl.CursorY = hl.InitY
	if hl.CurrentColH > 0 && hl.ItemSpacing > 0 {
		hl.CurrentColH -= hl.ItemSpacing
	}

	hl.W += hl.CurrentColW
	hl.CursorX += hl.CurrentColW
	hl.UpdateHeight(hl.CurrentColH)
}

func (wnd *Window) debugDrawS(x [4]float32) {
	wnd.buffer.CreateBorderBox(x[0], x[1], x[2], x[3], 2, red)
}
func (wnd *Window) debugDraw(x, y, w, h float32, clr [4]float32) {
	wnd.buffer.CreateBorderBox(x, y, w, h, 2, clr)
}

var wsWantRebuffer bool

func (c *UiContext) getWidgetSpace(id string, width, height float32, flags WidgetSpaceFlag) *WidgetSpace {
	ws, ok := c.widgSpaceCache.Get(id)
	if !ok {
		ws = newWidgetSpace(c, id, 0, 0, width, height, flags)
		c.widgSpaceCache.Add(id, ws)
		wsWantRebuffer = true
	}
	//wnd.widgSpaces = append(wnd.widgSpaces, ws)
	return ws
}

func (c *UiContext) subWidgetSpaceHelperEx(wnd *Window, buff *draw.CmdBuffer, id string, x, y, width, height float32, texId uint32, radius int, clr [4]float32, shape draw.RoundedRectShape, flags WidgetSpaceFlag, widgFunc func()) *WidgetSpace {
	//wnd := c.windowStack.Peek()

	ws := c.getWidgetSpace(id, width, height, flags)
	var prevWS *WidgetSpace
	if wnd != nil {
		prevWS = wnd.currentWidgetSpace
		wnd.currentWidgetSpace = ws
	}

	ws.X = x
	ws.Y = y
	ws.cursorY = y
	ws.cursorX = x

	//wnd.debugDraw(ws.X, ws.Y, ws.W, ws.H, red)

	outOfWindow := false
	if wnd != nil {
		if y < wnd.mainWidgetSpace.Y {
			outOfWindow = true
			// vs-clip-1.png
			if ws.isVertScrollShown {
				ws.ClipRect = [4]float32{x, wnd.mainWidgetSpace.Y, ws.W - ws.verticalScrollbar.w, ws.H - (wnd.mainWidgetSpace.Y - y)}
			} else {
				//ws.ClipRect = [4]float32{x, wnd.mainWidgetSpace.Y, ws.W, ws.H - (wnd.mainWidgetSpace.Y - y)}
				ws.ClipRect = [4]float32{x, wnd.mainWidgetSpace.Y, ws.W, ws.H}
			}
			//wnd.debugDrawS(ws.ClipRect)
		} else if y+ws.H > wnd.mainWidgetSpace.Y+wnd.mainWidgetSpace.H {
			ws.ClipRect = [4]float32{x, y, ws.W, ws.H - (wnd.mainWidgetSpace.Y - y)}
		} else {
			if ws.isVertScrollShown {

				ws.ClipRect = [4]float32{x, y, ws.W - ws.verticalScrollbar.w, ws.H}
			} else {
				ws.ClipRect = [4]float32{x, y, ws.W, ws.H}
			}
		}
	} else {
		if ws.isVertScrollShown {
			ws.ClipRect = [4]float32{x, y, ws.W - ws.verticalScrollbar.w, ws.H}
		} else {
			ws.ClipRect = [4]float32{x, y, ws.W, ws.H}
		}
	}

	if flags&FitWidth != 0 {
		if ws.isVertScrollShown {
			ws.ClipRect[2] = width - ws.verticalScrollbar.w
		} else {
			ws.ClipRect[2] = width
		}
		ws.W = width
	}

	var hoveredWs, actWind, scrollable bool
	if wnd != nil {
		//hoveredWs = c.hoverBehavior(wnd, utils.NewRectS(ws.ClipRect))
		hoveredWs = c.hoverBehavior(wnd, utils.NewRect(ws.X, ws.Y, ws.W, ws.H))
		scrollable = c.io.ScrollY != 0
		actWind = c.ActiveWindow == wnd && c.HoveredWindow == wnd
	} else {
		hoveredWs = utils.PointInRect(c.io.MousePos, utils.NewRectS(ws.ClipRect))
		scrollable = c.io.ScrollY != 0
		actWind = true
	}

	// TODO(@Dmitry-dms): Should each widget space have its own LastVertices,LastIndices etc... for drawing a scrollbar.
	// Now, global buffer handle it, so it redraws every frame if needed. If it would be a window buffer
	// we should handle its vertices carefully, because it breaks all widgets inside the window.
	widg := ws.widgetSpaceLogic(hoveredWs, actWind, scrollable, buff, func() draw.ClipRectCompose {
		cl := [4]float32{ws.X, ws.Y, ws.W, ws.H}
		if outOfWindow {
			cl[1] = wnd.mainWidgetSpace.Y
		}
		return draw.NewClip(cl, wnd.mainWidgetSpace.ClipRect)
	})
	if wnd != nil {
		wnd.addDelayedWidget(widg)
	} else if widg != nil {
		widg()
	}

	if flags&FillBackground != 0 {
		if texId == 0 {
			if shape == draw.StraightCorners {
				c.DrawRect(buff, id+"back", ws.X, ws.Y, ws.W, ws.H, clr)
			} else {
				c.DrawRoundedRect(buff, id+"back", ws.X, ws.Y, ws.W, ws.H, clr, shape, radius)
			}
		} else {
			//TODO: Add textured rect method
			//wnd.buffer.CreateTexturedRect()
		}
		buff.SeparateBuffer(emptyTexture, ws.Clip(), render.PipelineImage)
	}

	widgFunc()
	ws.checkVerScroll()

	ws.lastVirtualHeight = ws.virtualHeight
	ws.virtualHeight = 0
	ws.lastVirtualWidth = ws.virtualWidth
	ws.virtualWidth = 0

	if ws.flags&Resizable != 0 {
		ws.H = ws.lastVirtualHeight
		ws.W = ws.lastVirtualWidth
	}

	//wnd.buffer.CreateRect(wnd.mainWidgetSpace.X, ws.H+y, wnd.w, 2,
	//	0, draw.StraightCorners, 0, c.CurrentStyle.WidgSpaceDividerColor, wnd.DefaultClip())
	//wnd.debugDraw(x, y, ws.W, ws.H)
	if wnd != nil {
		wnd.currentWidgetSpace = prevWS
	}
	return ws
}

func (c *UiContext) subWidgetSpaceHelperWithBackground(wnd *Window, buff *draw.CmdBuffer, id string, x, y, width, height float32, texId uint32, radius int, clr [4]float32, shape draw.RoundedRectShape, flags WidgetSpaceFlag, widgFunc func()) *WidgetSpace {
	return c.subWidgetSpaceHelperEx(wnd, buff, id, x, y, width, height, texId, radius, clr, shape, flags|FillBackground, widgFunc)
}

func (c *UiContext) subWidgetSpaceHelper(wnd *Window, buff *draw.CmdBuffer, id string, x, y, width, height float32, flags WidgetSpaceFlag, widgFunc func()) *WidgetSpace {
	return c.subWidgetSpaceHelperEx(wnd, buff, id, x, y, width, height, 0, 0, black, draw.StraightCorners, flags, widgFunc)
}

func (c *UiContext) SubWidgetSpace(id string, width, height float32, flags WidgetSpaceFlag, widgFunc func()) {
	id = c.resolveID(id)

	wnd, ws := c.IsWidgetSpaceAvailable()
	if ws == nil {
		panic("mgui: no active widget space (call BeginWindow before drawing widgets)")
	}

	x, y, _, _ := CalculateWidgetInfo(width, height, ws)

	childWs := c.subWidgetSpaceHelper(wnd, wnd.buffer, id, x, y, width, height, flags, widgFunc)

	ws.addCursor(childWs.W, childWs.H)
	ws.AddVirtualWH(childWs.W, childWs.H)
}

func (c *UiContext) TabItem(name string, widgFunc func()) {
	wnd := c.windowStack.Peek()
	var tb *widgets.TabBar
	tb, ok := wnd.currentWidgetSpace.getCurrentTabBar()
	x, y, _ := wnd.currentWidgetSpace.getCursorPosition()
	if !ok {
		return
	}
	wspId := name + "-wsp-" + tb.Id()
	_, index := tb.FindTabItem(name, wspId)

	var ws *WidgetSpace
	if index == tb.CurrentTab {
		ws = c.subWidgetSpaceHelper(wnd, wnd.buffer, wspId, x, y, 0, 0, Resizable|HideScrollbar, widgFunc)
	}
	if ws != nil {
		tb.SetHeight(ws.H)
		tb.SetWidth(ws.W)
	}
}

func (c *UiContext) TabBarEX(ws *WidgetSpace, id string, width, height float32) (tab *widgets.TabBar, x, y float32, isRow, outOfWs bool) {
	tab = c.getWidget(id, func() widgets.Widget {
		return widgets.NewTabBar(id, ws.cursorX, ws.cursorY, width, height)
	}).(*widgets.TabBar)

	x, y, isRow, outOfWs = c.WidgetEX(ws, tab.Width(), tab.Height())

	return
}

func (c *UiContext) TabBar(id string, width, height float32, widgFunc func()) {
	id = c.resolveID(id)

	wnd, ws := c.IsWidgetSpaceAvailable()
	if ws == nil {
		panic("mgui: no active widget space (call BeginWindow before drawing widgets)")
	}

	tab, x, y, _, out := c.TabBarEX(ws, id+"-tabbar", width, height)
	if out {
		return
	}

	var rowHeight, rowWidth float32
	childWs := c.subWidgetSpaceHelper(wnd, wnd.buffer, id, x, y, 0, 0, Resizable|NotScrollable, func() {
		c.DrawRect(wnd.buffer, id+"background", x, y, tab.Width(), tab.Height(), softGreen)
		//wnd.buffer.SeparateBuffer(emptyTexture, wnd.DefaultClip(), draw.CallInfo{Type: "filledImage"})
		cr := wnd.currentWidgetSpace
		c.Row("t4trgrg", widgets.NoAlign, func() {

			for i, item := range tab.Bars {
				x, y, _ := wnd.currentWidgetSpace.getCursorPosition()
				btn, txt, _, _, isRow, _, clicked, hovered := c.TextButtonEX(wnd, cr, item.Name, item.Name)
				if clicked {
					tab.CurrentTab = i
				}
				if hovered {
					btn.SetColor(c.CurrentStyle.TabBtnActiveColor)
					if clicked {
						tab.ChangeActive(item)
					}
				} else if item.Active {
					btn.SetColor(c.CurrentStyle.TabBtnActiveColor)
				} else {
					btn.SetColor(c.CurrentStyle.TabBtnColor)
				}

				txt.SetTextColor(whiteColor)
				//btn.SetHeight(btn.height() - (btn.height() - txt.height()) + c.CurrentStyle.AllPadding)
				c.DrawRect(wnd.buffer, item.Name+"bar", x, y, btn.Width(), btn.Height(), btn.Color())

				clip, buffer := cr.UpdateWidgetPosition(x, y, isRow, wnd, btn)
				padding := c.controlPadding()
				txt.UpdatePosition([4]float32{x + padding.Left, y + padding.Top, txt.Width(), txt.Height()})
				c.DrawText(x+padding.Left, y+padding.Top, txt, c.textTexture(txt), buffer, clip)

				row, _ := cr.getCurrentRow()
				if i != len(tab.Bars)-1 {
					row.CursorX += 10
					row.W += 10
				}
				if row.Height() > rowHeight {
					rowHeight = row.Height()
				}
				rowWidth = row.Width()
			}
		})

		cr.cursorY += 5 // TODO: remove this

		tab.BarsHeight = rowHeight

		cr.tabStack.Push(tab)
		widgFunc()
		cr.tabStack.Pop()
	})
	tab.SetWidth(rowWidth)
	tab.SetHeight(tab.Height() + tab.BarsHeight + 5)

	childWs.W = tab.Width()
	childWs.H = tab.Height()

	wnd.addCursor(childWs.W, childWs.H)
	wnd.currentWidgetSpace.AddVirtualWH(childWs.W, childWs.H)
}

// RowOption customizes a Row container.
type RowOption func(*widgets.HybridLayout)

// RowGap sets the spacing between items in a Row/Column.
func RowGap(gap float32) RowOption {
	return func(r *widgets.HybridLayout) {
		r.ItemSpacing = gap
	}
}

func (c *UiContext) Row(id string, align widgets.RowAlign, widgFunc func(), opts ...RowOption) {
	id = c.resolveID(id)

	wnd, ws := c.IsWidgetSpaceAvailable()
	if ws == nil {
		panic("mgui: no active widget space (call BeginWindow before drawing widgets)")
	}

	var row *widgets.HybridLayout
	x, y, _ := wnd.currentWidgetSpace.getCursorPosition()
	// Need to return cursor back, because internal row cursor shouldn't know anything about outer
	y += wnd.currentWidgetSpace.scrlY

	row = c.getWidget(id, func() widgets.Widget {
		return widgets.NewHLayout(id, x, y, align, c.CurrentStyle)
	}).(*widgets.HybridLayout)
	for _, opt := range opts {
		opt(row)
	}
	row.UpdatePosition([4]float32{x, y, row.Width(), row.Height()})
	wnd.currentWidgetSpace.rowStack.Push(row)

	widgFunc()

	hl := wnd.currentWidgetSpace.rowStack.Pop()
	if hl.W > 0 && hl.ItemSpacing > 0 {
		hl.W -= hl.ItemSpacing
	}
	wnd.addCursor(0, hl.H)
	//wnd.endWidget(x, y, false, row)

	wnd.currentWidgetSpace.AddVirtualWH(hl.W, hl.H)
	hl.LastWidth = hl.W
	hl.LastHeight = hl.H
	hl.H = 0
	hl.W = 0
}

// solveTextSelection is responsible for finding selected texts on the window
// TODO: improve this algorithm
// TODO: add upstring selection with several Text widgets. Today, works only downstring selection
func (c *UiContext) solveTextSelection(wnd *Window) {
	// The drag endpoint follows the pointer even after it leaves the text
	// widget, which is the standard selection behaviour. Pick the selectable
	// text under the pointer once, and fall back to the anchor text when the
	// pointer is outside every text (clamped to the edge by IndexAt).
	var endpointText *widgets.Text
	if c.SelectedTextStart != nil {
		for _, t := range wnd.VisibleTexts {
			if t.Flag&Selectable == 0 {
				continue
			}
			if c.FocusedTextInput != nil && t != c.FocusedTextInput {
				continue
			}
			if utils.PointInRect(c.io.MousePos, utils.NewRectS(t.BoundingBox())) {
				endpointText = t
			}
		}
		if endpointText == nil {
			endpointText = c.SelectedTextStart
		}
	}

	// Iterate through all visible texts on the screen
	for _, t := range wnd.VisibleTexts {
		if t.Flag&Selectable == 0 {
			continue
		}
		// If there are focused input text, don't let to select others text widgets
		// FIXME: Is this logic should be separated?
		if c.FocusedTextInput != nil {
			if t != c.FocusedTextInput {
				continue
			}
		}
		b := t.BoundingBox()
		// If we don't have a selected text yet, place a cursor to it
		if c.hoverBehavior(wnd, utils.NewRectS(b)) && c.io.MouseClicked[0] {
			c.dragBehavior(wnd.outerRect, &wnd.capturedTextSelection)
			x := c.io.dragStarted.X - b[0]
			y := c.io.dragStarted.Y - b[1]

			t.StartInd = t.Editor.IndexAt(x, y)
			t.Editor.Selection = true
			t.Editor.StartSelection(t.StartInd)
			c.SelectedTextStart = t
			// Do not reuse the endpoint of a previous selection:
			// otherwise the first frame of a new selection spans
			// from the new anchor to the old endpoint.
			c.SelectedTextEnd = nil
			wnd.textRegions = wnd.textRegions[:0]
			continue
		}

		// If text start was founded, drag delta helps to find boundaries of selected texts
		if endpointText == t && c.SelectedTextStart != nil {
			c.dragBehavior(wnd.outerRect, &wnd.capturedTextSelection)
			if wnd.capturedTextSelection {
				x := c.io.dragStarted.X + c.io.dragDelta.X - b[0]
				y := c.io.dragStarted.Y + c.io.dragDelta.Y - b[1]

				t.EndInd = t.Editor.IndexAt(x, y)
				t.Editor.SelectionEnd = t.EndInd
				c.SelectedTextEnd = t
				if t.EndInd < t.Editor.SelectionBegin {
					t.Editor.SelectionPoint = t.Editor.SelectionBegin
				}
			}
		}

		if c.SelectedTextStart != nil && c.SelectedTextEnd != nil {
			tmp := []*widgets.Text{} // It's a temporary slice which contains selected text widgets
			if c.SelectedTextStart == c.SelectedTextEnd {
				tmp = append(tmp, c.SelectedTextStart)
			} else { // If selected widgets have more than 1 widget, find the first, and add to tmp in order of creation until the last
				startFounded := false
				for _, text := range wnd.VisibleTexts {
					if text == c.SelectedTextStart {
						text.Editor.SelectionEnd = text.Editor.Buff.Len() - 1
						tmp = append(tmp, text)
						startFounded = true
						continue
					}
					if startFounded {
						tmp = append(tmp, text)
						if text == c.SelectedTextEnd {
							break
						}
					}
				}
			}
			rects := []utils.Rect{} // Boundaries for each selected line
			selectedString := ""
			for _, text := range tmp {
				msg, regions := text.Editor.GetTextSelection(text.BoundingBox()[0], text.BoundingBox()[1])
				selectedString += msg + " "
				rects = append(rects, regions...)
			}
			wnd.textRegions = rects
			c.SelectedText = selectedString
		}
	}
}

func (c *UiContext) EndWindow() {
	wnd := c.getPeekWindow()
	if wnd == nil {
		return
	}

	c.solveTextSelection(wnd)
	count := 0
	if len(wnd.VisibleTexts) != 0 {
		for _, text := range wnd.VisibleTexts {
			if utils.PointOutsideRect(c.io.MouseClickedPos[0], utils.NewRectS(text.BoundingBox())) {
				count++
			}
		}
		if count == len(wnd.VisibleTexts) {
			c.SelectedTextStart = nil
			c.SelectedTextEnd = nil
			c.SelectedText = ""
			wnd.textRegions = []utils.Rect{}
			//ToggleAllWidgets()
		}
	}

	for _, f := range wnd.delayedWidgets {
		f()
	}
	wnd.delayedWidgets = wnd.delayedWidgets[:0]

	// Remember selectable text bounds for the next frame: BeginWindow uses them
	// to avoid dragging the window when a text selection starts.
	wnd.selectableRects = wnd.selectableRects[:0]
	for _, text := range wnd.VisibleTexts {
		if text.Flag&widgets.Selectable != 0 {
			wnd.selectableRects = append(wnd.selectableRects, utils.NewRectS(text.BoundingBox()))
		}
	}

	wnd.VisibleTexts = wnd.VisibleTexts[:0]

	wnd = c.windowStack.Pop()
	wnd.mainWidgetSpace.checkVerScroll()

	//var clip = draw.NewClip(draw.EmptyClip, wnd.mainWidgetSpace.ClipRect)
	var clip = draw.NewClip(draw.EmptyClip, [4]float32{wnd.x, wnd.y, wnd.w, wnd.h})
	wnd.buffer.SeparateBuffer(emptyTexture, clip, render.PipelineImage) // Make sure that we didn't miss anything

	wnd.mainWidgetSpace.AddVirtualHeight(c.CurrentStyle.BotMargin)

	wnd.mainWidgetSpace.lastVirtualHeight = wnd.mainWidgetSpace.virtualHeight
	wnd.mainWidgetSpace.virtualHeight = 0
	wnd.mainWidgetSpace.lastVirtualWidth = wnd.mainWidgetSpace.virtualWidth
	wnd.mainWidgetSpace.virtualWidth = 0
}

func RegionHit(mouseX, mouseY, x, y, w, h float32) bool {
	return mouseX >= x && mouseY >= y && mouseX <= x+w && mouseY <= y+h
}
