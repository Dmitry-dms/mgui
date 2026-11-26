package editor

import (
	ui "github.com/Dmitry-dms/mgui"
)

type dockZone int

const (
	dockFloating dockZone = iota
	dockTop
	dockLeftTop
	dockLeftBottom
	dockCenter
	dockRight
)

const (
	dockPanelToolbar   = "Toolbar"
	dockPanelHierarchy = "Hierarchy"
	dockPanelAssets    = "Assets"
	dockPanelViewport  = "Viewport"
	dockPanelInspector = "Inspector"
)

const (
	dockMargin float32 = 12
	dockGap    float32 = 8
	// dockTopExtra is the window title bar plus the toolbar's inner margins.
	dockTopExtra float32 = 50
)

// dockTopHeight returns the height of the top toolbar strip. It follows the
// font metrics, so the strip grows with the chosen text size.
func dockTopHeight(c *ui.UiContext) float32 {
	return c.ControlHeight() + dockTopExtra
}

var dockPreviewFill = [4]float32{80, 140, 255, 60}
var dockPreviewBorder = [4]float32{120, 180, 255, 255}

func defaultDocks() map[string]dockZone {
	return map[string]dockZone{
		dockPanelToolbar:   dockTop,
		dockPanelHierarchy: dockLeftTop,
		dockPanelAssets:    dockLeftBottom,
		dockPanelViewport:  dockCenter,
		dockPanelInspector: dockRight,
	}
}

// ResetDockLayout returns every panel to the default docked layout.
func (e *Editor) ResetDockLayout() {
	e.docks = defaultDocks()
	e.draggingPanel = ""
	e.dropZone = dockFloating
	e.Status = "layout reset"
}

// updateDocking applies the dock layout and handles drag-to-dock. A docked
// window follows the cursor while dragged; releasing it over a zone docks it
// there and swaps with any occupant.
func (e *Editor) updateDocking(c *ui.UiContext) {
	if e.docks == nil {
		e.docks = defaultDocks()
	}
	io := c.GetIo()

	for _, wnd := range c.Windows {
		if _, ok := e.docks[wnd.Id]; !ok || !wnd.Dragging() {
			continue
		}
		if e.draggingPanel != wnd.Id {
			e.draggingPanel = wnd.Id
		}
	}

	rects := e.dockRects(c)
	if e.draggingPanel != "" {
		e.dropZone = e.zoneAt(io.MousePos.X, io.MousePos.Y, rects)
		if io.MouseReleased[0] {
			if e.dropZone != dockFloating {
				e.dockPanel(e.draggingPanel, e.dropZone)
			} else {
				e.docks[e.draggingPanel] = dockFloating
			}
			e.draggingPanel = ""
			e.dropZone = dockFloating
		}
	}

	for panel, zone := range e.docks {
		if zone == dockFloating || panel == e.draggingPanel {
			c.SetWindowResizable(panel, true)
			continue
		}
		r := rects[zone]
		c.SetWindowPosition(panel, r[0], r[1])
		c.SetWindowSize(panel, r[2], r[3])
		c.SetWindowResizable(panel, false)
	}
}

func (e *Editor) dockPanel(panel string, zone dockZone) {
	old := e.docks[panel]
	if old == zone {
		return
	}
	occupant := ""
	for name, z := range e.docks {
		if name != panel && z == zone {
			occupant = name
			break
		}
	}
	e.docks[panel] = zone
	if occupant != "" {
		e.docks[occupant] = old
	}
	e.Status = "docked"
}

func (e *Editor) dockRects(c *ui.UiContext) map[dockZone][4]float32 {
	size := c.GetIo().DisplaySize
	w, h := size.X, size.Y
	if w < 320 || h < 240 {
		w, h = 1600, 900
	}

	leftW := float32(300)
	rightW := float32(396)
	available := w - 2*dockMargin
	if leftW+rightW+2*dockGap+220 > available {
		leftW = (available - rightW - 2*dockGap - 220) * 0.5
		if leftW < 180 {
			leftW = 180
		}
	}
	centerW := available - leftW - rightW - 2*dockGap
	if centerW < 200 {
		centerW = 200
	}

	top := float32(dockMargin)
	topH := dockTopHeight(c)
	contentTop := dockMargin + topH + dockGap
	contentH := h - contentTop - dockMargin
	if contentH < 160 {
		contentH = 160
	}
	leftH := (contentH - dockGap) / 2
	leftBottomH := contentH - leftH - dockGap

	return map[dockZone][4]float32{
		dockTop:        {dockMargin, top, w - 2*dockMargin, topH},
		dockLeftTop:    {dockMargin, contentTop, leftW, leftH},
		dockLeftBottom: {dockMargin, contentTop + leftH + dockGap, leftW, leftBottomH},
		dockCenter:     {dockMargin + leftW + dockGap, contentTop, centerW, contentH},
		dockRight:      {w - dockMargin - rightW, contentTop, rightW, contentH},
	}
}

func (e *Editor) zoneAt(x, y float32, rects map[dockZone][4]float32) dockZone {
	for zone, r := range rects {
		if x >= r[0] && x <= r[0]+r[2] && y >= r[1] && y <= r[1]+r[3] {
			return zone
		}
	}
	return dockFloating
}

// drawDockPreview paints the target zone above all panels while dragging.
func (e *Editor) drawDockPreview(c *ui.UiContext) {
	if e.draggingPanel == "" || e.dropZone == dockFloating {
		return
	}
	r := e.dockRects(c)[e.dropZone]
	c.OverlayRect("dock-preview", r[0], r[1], r[2], r[3], dockPreviewFill)
	const border float32 = 3
	c.OverlayRect("dock-preview-top", r[0], r[1], r[2], border, dockPreviewBorder)
	c.OverlayRect("dock-preview-bottom", r[0], r[1]+r[3]-border, r[2], border, dockPreviewBorder)
	c.OverlayRect("dock-preview-left", r[0], r[1], border, r[3], dockPreviewBorder)
	c.OverlayRect("dock-preview-right", r[0]+r[2]-border, r[1], border, r[3], dockPreviewBorder)
}
