package main

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"

	ui "github.com/Dmitry-dms/mgui"
	"github.com/Dmitry-dms/mgui/uitest"
	"github.com/Dmitry-dms/mgui/widgets"
)

// Scene is the declarative UI description used by the MCP session.
type Scene struct {
	Windows []*WindowNode `json:"windows"`
}

// WindowNode is one MGUI window with a widget tree inside.
type WindowNode struct {
	ID      string  `json:"id"`
	X       float32 `json:"x"`
	Y       float32 `json:"y"`
	W       float32 `json:"w"`
	H       float32 `json:"h"`
	Open    *bool   `json:"open,omitempty"`
	Widgets []*Node `json:"widgets"`
}

// Node describes a widget. Type selects the builder; Children is used by
// "row" and "column".
type Node struct {
	Type     string          `json:"type"`
	ID       string          `json:"id"`
	Text     string          `json:"text,omitempty"`
	Label    string          `json:"label,omitempty"`
	W        float32         `json:"w,omitempty"`
	H        float32         `json:"h,omitempty"`
	Value    json.RawMessage `json:"value,omitempty"`
	Min      float32         `json:"min,omitempty"`
	Max      float32         `json:"max,omitempty"`
	Speed    float32         `json:"speed,omitempty"`
	Gap      float32         `json:"gap,omitempty"`
	Flag     string          `json:"flag,omitempty"`
	FontSize int             `json:"font_size,omitempty"`
	Bold     bool            `json:"bold,omitempty"`
	Mono     bool            `json:"mono,omitempty"`
	Ellipsis bool            `json:"ellipsis,omitempty"`
	Children []*Node         `json:"children,omitempty"`
}

type valueState struct {
	kind     string
	explicit bool
	text     string
	value    float32
	vec2     [2]float32
	color    [4]float32
}

type uiEvent struct {
	Frame int    `json:"frame"`
	Kind  string `json:"kind"`
	ID    string `json:"id"`
}

// uiServer owns one headless MGUI session.
type uiServer struct {
	harness  *uitest.Harness
	scene    *Scene
	values   map[string]*valueState
	buttons  map[string]int
	events   []uiEvent
	frame    int
	store    *textureStore
	fontSize int

	// nodeWidgets maps a DSL node id to the actual widget ids it creates.
	nodeWidgets map[string][]string
}

func newUIServer(h *uitest.Harness, store *textureStore, fontSize int) *uiServer {
	return &uiServer{
		harness:     h,
		store:       store,
		fontSize:    fontSize,
		values:      map[string]*valueState{},
		buttons:     map[string]int{},
		nodeWidgets: map[string][]string{},
	}
}

// setScene validates the scene, applies window bounds and runs one frame so the
// widgets exist for queries and clicks.
func (s *uiServer) setScene(sc *Scene) error {
	if s.harness == nil {
		return fmt.Errorf("ui_open has not been called")
	}
	if sc == nil {
		sc = &Scene{}
	}
	used := map[string]bool{}
	s.nodeWidgets = map[string][]string{}
	values := map[string]*valueState{}

	for _, w := range sc.Windows {
		if w.ID == "" {
			return fmt.Errorf("every window needs an id")
		}
		if used[w.ID] {
			return fmt.Errorf("duplicate window id %q", w.ID)
		}
		used[w.ID] = true
		if w.W <= 0 {
			w.W = 480
		}
		if w.H <= 0 {
			w.H = 320
		}
		for _, n := range w.Widgets {
			if err := s.prepareNode(n, used, values); err != nil {
				return err
			}
		}
	}

	s.scene = sc
	old := s.values
	s.values = values
	for id, st := range values {
		if st.explicit {
			continue
		}
		if prev, ok := old[id]; ok && prev.kind == st.kind {
			*st = *prev
		}
	}
	s.buttons = map[string]int{}
	s.events = nil
	s.frame = 0

	for _, w := range sc.Windows {
		s.harness.Ctx.SetWindowPosition(w.ID, w.X, w.Y)
		s.harness.Ctx.SetWindowSize(w.ID, w.W, w.H)
	}
	s.harness.Frame(s.draw)
	return nil
}

func (s *uiServer) prepareNode(n *Node, used map[string]bool, values map[string]*valueState) error {
	if n == nil {
		return nil
	}
	n.Type = strings.ToLower(strings.TrimSpace(n.Type))
	if n.Type == "" {
		n.Type = "text"
	}
	if n.ID == "" {
		return fmt.Errorf("%s node needs an id", n.Type)
	}
	if used[n.ID] {
		return fmt.Errorf("duplicate id %q", n.ID)
	}
	used[n.ID] = true

	ids := []string{n.ID}
	switch n.Type {
	case "drag_float2":
		ids = []string{n.ID + "-x", n.ID + "-y"}
	case "color_edit4":
		ids = []string{n.ID + "-R", n.ID + "-G", n.ID + "-B", n.ID + "-A"}
	}
	for _, id := range ids {
		if id != n.ID && used[id] {
			return fmt.Errorf("derived widget id %q collides with another id", id)
		}
		used[id] = true
	}
	s.nodeWidgets[n.ID] = ids

	switch n.Type {
	case "text", "heading", "text_wrapped", "text_fitted", "button", "space", "row", "column":
	case "text_input":
		st := &valueState{kind: "text", explicit: len(n.Value) > 0}
		if len(n.Value) > 0 {
			if err := json.Unmarshal(n.Value, &st.text); err != nil {
				return fmt.Errorf("%s: value must be a string", n.ID)
			}
		}
		values[n.ID] = st
	case "drag_float", "slider":
		st := &valueState{kind: "float", explicit: len(n.Value) > 0}
		if len(n.Value) > 0 {
			if err := json.Unmarshal(n.Value, &st.value); err != nil {
				return fmt.Errorf("%s: value must be a number", n.ID)
			}
		}
		values[n.ID] = st
	case "drag_float2":
		st := &valueState{kind: "vec2", explicit: len(n.Value) > 0}
		if len(n.Value) > 0 {
			if err := json.Unmarshal(n.Value, &st.vec2); err != nil {
				return fmt.Errorf("%s: value must be [x, y]", n.ID)
			}
		}
		values[n.ID] = st
	case "color_edit4":
		st := &valueState{kind: "color", explicit: len(n.Value) > 0, color: [4]float32{1, 1, 1, 1}}
		if len(n.Value) > 0 {
			if err := json.Unmarshal(n.Value, &st.color); err != nil {
				return fmt.Errorf("%s: value must be [r, g, b, a]", n.ID)
			}
		}
		values[n.ID] = st
	default:
		return fmt.Errorf("unknown widget type %q", n.Type)
	}
	for _, child := range n.Children {
		if err := s.prepareNode(child, used, values); err != nil {
			return err
		}
	}
	return nil
}

func (s *uiServer) draw(c *ui.UiContext) {
	s.frame++
	if s.scene == nil {
		return
	}
	for _, w := range s.scene.Windows {
		open := true
		if w.Open != nil {
			open = *w.Open
		}
		c.BeginWindow(w.ID, &open)
		if w.Open != nil {
			*w.Open = open
		}
		s.drawNodes(c, w.Widgets)
		c.EndWindow()
	}
}

func (s *uiServer) drawNodes(c *ui.UiContext, nodes []*Node) {
	for _, n := range nodes {
		s.drawNode(c, n)
	}
}

func (s *uiServer) drawNode(c *ui.UiContext, n *Node) {
	switch n.Type {
	case "text":
		c.Text(n.ID, n.Text, parseTextFlag(n.Flag), s.textOpts(n)...)
	case "heading":
		opts := s.textOpts(n)
		if n.FontSize <= 0 {
			opts = append(opts, ui.FontSize(c.CurrentStyle.HeadingFontSize))
		}
		if !n.Bold {
			opts = append(opts, ui.Bold())
		}
		c.Text(n.ID, n.Text, parseTextFlag(n.Flag), opts...)
	case "text_wrapped":
		c.TextWrapped(n.ID, sizeOr(n.W, 300), n.Text, parseTextFlag(n.Flag)|widgets.SplitWords, s.textOpts(n)...)
	case "text_fitted":
		opts := s.textOpts(n)
		if n.Ellipsis {
			opts = append(opts, ui.Ellipsis())
		}
		c.TextFitted(n.ID, sizeOr(n.W, 300), n.Text, opts...)
	case "text_input":
		st := s.values[n.ID]
		c.TextInput(n.ID, sizeOr(n.W, 300), n.H, &st.text)
	case "button":
		label := n.Label
		if label == "" {
			label = n.Text
		}
		w := n.W
		h := n.H
		if w <= 0 {
			w = c.ControlWidth(label)
		}
		if h <= 0 {
			h = c.ControlHeight()
		}
		opts := []ui.WidgetOption{ui.Label(label), ui.Size(w, h)}
		opts = append(opts, s.textOpts(n)...)
		if c.Button(n.ID, opts...) {
			s.buttons[n.ID]++
			s.events = append(s.events, uiEvent{Frame: s.frame, Kind: "button", ID: n.ID})
		}
	case "drag_float":
		st := s.values[n.ID]
		min, max := rangeOrDefault(n.Min, n.Max)
		c.DragFloat(n.ID, &st.value, speedOr(n.Speed, 1), min, max, ui.Size(sizeOr(n.W, 200), 0))
	case "drag_float2":
		st := s.values[n.ID]
		min, max := rangeOrDefault(n.Min, n.Max)
		c.DragFloat2(n.ID, &st.vec2[0], &st.vec2[1], speedOr(n.Speed, 1), min, max,
			ui.Size(sizeOr(n.W, 200), 0))
	case "slider":
		st := s.values[n.ID]
		min, max := n.Min, n.Max
		if min == 0 && max == 0 {
			min, max = 0, 1
		}
		c.Slider(n.ID, &st.value, min, max)
	case "color_edit4":
		st := s.values[n.ID]
		c.ColorEdit4(n.ID, &st.color[0], &st.color[1], &st.color[2], &st.color[3])
	case "space":
		c.VSpace(n.ID, sizeOr(n.H, 10))
	case "row":
		c.Row(n.ID, widgets.NoAlign, func() {
			s.drawNodes(c, n.Children)
		}, ui.RowGap(gapOr(n.Gap, 6)))
	case "column":
		c.Column(n.ID, func() {
			s.drawNodes(c, n.Children)
		})
	}
}

func (s *uiServer) textOpts(n *Node) []ui.WidgetOption {
	var opts []ui.WidgetOption
	if n.FontSize > 0 {
		opts = append(opts, ui.FontSize(n.FontSize))
	}
	if n.Bold {
		opts = append(opts, ui.Bold())
	}
	if n.Mono {
		opts = append(opts, ui.Mono())
	}
	return opts
}

func parseTextFlag(s string) widgets.TextFlag {
	var flag widgets.TextFlag
	for _, part := range strings.Split(s, "|") {
		switch strings.ToLower(strings.TrimSpace(part)) {
		case "selectable":
			flag |= widgets.Selectable
		case "words":
			flag |= widgets.SplitWords
		case "chars":
			flag |= widgets.SplitChars
		case "fit":
			flag |= widgets.FitContent
		case "editable":
			flag |= widgets.Editable
		}
	}
	return flag
}

func sizeOr(v, def float32) float32 {
	if v > 0 {
		return v
	}
	return def
}

func gapOr(v, def float32) float32 {
	if v != 0 {
		return v
	}
	return def
}

func speedOr(v, def float32) float32 {
	if v != 0 {
		return v
	}
	return def
}

func rangeOrDefault(min, max float32) (float32, float32) {
	if min == 0 && max == 0 {
		return -1e6, 1e6
	}
	return min, max
}

// findWidget resolves a DSL node id or an actual widget id.
func (s *uiServer) findWidget(id string) (widgets.Widget, bool) {
	if w, ok := s.harness.Ctx.GetWidget(id); ok {
		return w, true
	}
	if ids, ok := s.nodeWidgets[id]; ok {
		for _, actual := range ids {
			if w, ok := s.harness.Ctx.GetWidget(actual); ok {
				return w, true
			}
		}
	}
	return nil, false
}

func (s *uiServer) sceneWindows() []*WindowNode {
	if s.scene == nil {
		return nil
	}
	return s.scene.Windows
}

// clamp01 keeps values finite for screenshots and state dumps.
func clamp01(v float32) float32 {
	if math.IsNaN(float64(v)) || v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
