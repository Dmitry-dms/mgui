// Command uitest-mcp exposes the headless MGUI harness over the Model Context
// Protocol. It lets an agent build a small UI from JSON, click and type into it,
// inspect widget state and render screenshots without a GPU or a window.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	ui "github.com/Dmitry-dms/mgui"
	"github.com/Dmitry-dms/mgui/fonts"
	"github.com/Dmitry-dms/mgui/render"
	"github.com/Dmitry-dms/mgui/styles"
	"github.com/Dmitry-dms/mgui/uitest"
	"github.com/Dmitry-dms/mgui/widgets"
	"golang.org/x/image/font"
)

const serverName = "mgui-uitest"
const serverVersion = "0.1.0"

type textureStore struct {
	textures map[render.TextureID]texEntry
	next     render.TextureID
}

func newTextureStore() *textureStore {
	return &textureStore{textures: map[render.TextureID]texEntry{}, next: 1}
}

func (t *textureStore) add(img image.Image) render.Texture {
	id := t.next
	t.next++
	t.textures[id] = texEntry{img: img}
	b := img.Bounds()
	return render.NewTexture(id, b.Dx(), b.Dy(), [4]float32{0, 0, 1, 1})
}

func (t *textureStore) addCoverage(img image.Image) render.Texture {
	id := t.next
	t.next++
	t.textures[id] = texEntry{img: img, coverage: true}
	b := img.Bounds()
	return render.NewCoverageTexture(id, b.Dx(), b.Dy(), [4]float32{0, 0, 1, 1})
}

type mcpServer struct {
	session *uiServer
}

type openArgs struct {
	Width    float32 `json:"width"`
	Height   float32 `json:"height"`
	FontSize int     `json:"font_size"`
	FontPath string  `json:"font_path"`
}

// openSession creates a headless context with the bundled UI fonts. Atlases are
// registered in a CPU texture store so screenshots can sample real glyphs.
func openSession(args openArgs) (*uiServer, error) {
	width := args.Width
	if width <= 0 {
		width = 900
	}
	height := args.Height
	if height <= 0 {
		height = 600
	}
	size := args.FontSize
	if size <= 0 {
		size = 16
	}
	if size > 256 {
		size = 256
	}

	store := newTextureStore()
	mgr := fonts.NewManager()
	mgr.SetUploader(func(img *image.RGBA, filter render.TextureFilter) render.Texture {
		return store.add(img)
	})
	mgr.SetHinting(font.HintingFull)
	mgr.SetFilter(render.FilterNearest)
	mgr.SetPadding(1)
	if err := registerFonts(mgr, args.FontPath); err != nil {
		return nil, err
	}

	def := mgr.Font("sans", fonts.WeightRegular, size)
	if def == nil {
		return nil, fmt.Errorf("no usable font found; set font_path or MGUI_TEST_FONT")
	}

	recorder := &uitest.Renderer{}
	ctx := ui.NewContext(recorder)
	ctx.SetFontManager(mgr)
	ctx.AddFont(def)

	style := styles.DefaultStyle
	style.FontFamily = "sans"
	style.MonoFontFamily = "mono"
	style.FontSize = size
	style.MonoFontSize = size
	style.HeadingFontSize = size + 4
	style.FontScale = 1
	ctx.PushStyle(style)

	harness := &uitest.Harness{Ctx: ctx, Renderer: recorder, Width: width, Height: height}
	log.Printf("ui_open: %dx%d, font %dpx", int(width), int(height), size)
	return newUIServer(harness, store, size), nil
}

func registerFonts(mgr *fonts.Manager, custom string) error {
	if custom != "" {
		if _, err := os.Stat(custom); err != nil {
			return fmt.Errorf("font_path %q: %w", custom, err)
		}
		mgr.Register("sans", fonts.WeightRegular, custom)
		mgr.Register("mono", fonts.WeightRegular, custom)
		return nil
	}
	for _, dir := range fontDirs() {
		sans := filepath.Join(dir, "sans.ttf")
		if !fileExists(sans) {
			continue
		}
		mgr.Register("sans", fonts.WeightRegular, sans)
		if bold := filepath.Join(dir, "sans-bold.ttf"); fileExists(bold) {
			mgr.Register("sans", fonts.WeightBold, bold)
		}
		mono := filepath.Join(dir, "JetBrainsMono-Regular.ttf")
		if fileExists(mono) {
			mgr.Register("mono", fonts.WeightRegular, mono)
			if bold := filepath.Join(dir, "JetBrainsMono-Bold.ttf"); fileExists(bold) {
				mgr.Register("mono", fonts.WeightBold, bold)
			}
		} else {
			mgr.Register("mono", fonts.WeightRegular, sans)
		}
		mgr.SetFallbacks("sans", "mono")
		return nil
	}
	for _, candidate := range []string{
		os.Getenv("MGUI_TEST_FONT"),
		"C:/Windows/Fonts/arial.ttf",
		"C:/Windows/Fonts/times.ttf",
	} {
		if candidate == "" {
			continue
		}
		if fileExists(candidate) {
			mgr.Register("sans", fonts.WeightRegular, candidate)
			mgr.Register("mono", fonts.WeightRegular, candidate)
			return nil
		}
	}
	return errors.New("no TTF font found; pass font_path or set MGUI_TEST_FONT")
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// fontDirs lists plausible locations of the bundled fonts. The source-relative
// entry keeps `go test ./cmd/uitest-mcp` and `go run` working from any cwd.
func fontDirs() []string {
	dirs := []string{"engine/assets/fonts"}
	if _, file, _, ok := runtime.Caller(0); ok {
		root := filepath.Dir(filepath.Dir(filepath.Dir(file)))
		dirs = append([]string{filepath.Join(root, "engine", "assets", "fonts")}, dirs...)
	}
	return dirs
}

// ---------------------------------------------------------------- state JSON

type stateWindow struct {
	ID     string  `json:"id"`
	X      float32 `json:"x"`
	Y      float32 `json:"y"`
	W      float32 `json:"w"`
	H      float32 `json:"h"`
	Open   bool    `json:"open"`
	Active bool    `json:"active"`
}

type stateNode struct {
	ID        string     `json:"id"`
	Type      string     `json:"type"`
	BBox      [4]float32 `json:"bbox"`
	Text      string     `json:"text,omitempty"`
	Value     any        `json:"value,omitempty"`
	Cursor    *int       `json:"cursor,omitempty"`
	Selection []int      `json:"selection,omitempty"`
	Active    bool       `json:"active,omitempty"`
	Clicked   int        `json:"clicked,omitempty"`
}

type stateWidget struct {
	ID   string     `json:"id"`
	Node string     `json:"node,omitempty"`
	Kind string     `json:"kind"`
	BBox [4]float32 `json:"bbox"`
}

type stateResult struct {
	Display          [2]float32    `json:"display"`
	Frame            int           `json:"frame"`
	ActiveWindow     string        `json:"active_window,omitempty"`
	HoveredWindow    string        `json:"hovered_window,omitempty"`
	FocusedTextInput string        `json:"focused_text_input,omitempty"`
	SelectedText     string        `json:"selected_text,omitempty"`
	Windows          []stateWindow `json:"windows"`
	Nodes            []stateNode   `json:"nodes"`
	Widgets          []stateWidget `json:"widgets"`
	Events           []uiEvent     `json:"events,omitempty"`
}

func (s *uiServer) state() stateResult {
	res := stateResult{Frame: s.frame}
	ctx := s.harness.Ctx
	res.Display = [2]float32{ctx.GetIo().DisplaySize.X, ctx.GetIo().DisplaySize.Y}
	if ctx.ActiveWindow != nil {
		res.ActiveWindow = ctx.ActiveWindow.Id
	}
	if ctx.HoveredWindow != nil {
		res.HoveredWindow = ctx.HoveredWindow.Id
	}
	if ctx.FocusedTextInput != nil {
		res.FocusedTextInput = ctx.FocusedTextInput.Id()
	}
	res.SelectedText = ctx.SelectedText

	if s.scene != nil {
		for _, wn := range s.scene.Windows {
			sw := stateWindow{ID: wn.ID, X: wn.X, Y: wn.Y, W: wn.W, H: wn.H, Open: true}
			if wn.Open != nil {
				sw.Open = *wn.Open
			}
			for _, w := range ctx.Windows {
				if w.Id != wn.ID {
					continue
				}
				x, y := w.Position()
				ww, hh := w.Size()
				sw.X, sw.Y, sw.W, sw.H = x, y, ww, hh
				sw.Active = ctx.ActiveWindow == w
			}
			res.Windows = append(res.Windows, sw)
		}
	}

	for _, wn := range s.sceneWindows() {
		s.collectNodes(ctx, wn.Widgets, &res)
	}
	res.Events = append([]uiEvent(nil), s.events...)
	return res
}

func (s *uiServer) collectNodes(ctx *ui.UiContext, nodes []*Node, res *stateResult) {
	for _, n := range nodes {
		ids := s.nodeWidgets[n.ID]
		node := stateNode{ID: n.ID, Type: n.Type, Clicked: s.buttons[n.ID]}
		if len(ids) > 0 {
			if w, ok := ctx.GetWidget(ids[0]); ok {
				node.BBox = w.BoundingBox()
			}
			if st, ok := s.values[n.ID]; ok {
				switch st.kind {
				case "text":
					node.Text = st.text
				case "float":
					node.Value = st.value
				case "vec2":
					node.Value = [2]float32{round2(st.vec2[0]), round2(st.vec2[1])}
				case "color":
					node.Value = [4]float32{round2(st.color[0]), round2(st.color[1]), round2(st.color[2]), round2(st.color[3])}
				}
			}
			if txt := textWidget(ctx, ids[0]); txt != nil {
				if txt.Message != "" {
					node.Text = txt.Message
				}
				if n.Type == "text_input" && txt.Editor != nil {
					cur := txt.Editor.Cursor()
					node.Cursor = &cur
					if txt.Editor.HasSelection() {
						node.Selection = []int{txt.Editor.SelectionBegin, txt.Editor.SelectionEnd}
					}
				}
			}
			if btn := buttonWidget(ctx, ids[0]); btn != nil {
				node.Active = btn.IsActive
			}
		}
		res.Nodes = append(res.Nodes, node)

		for _, id := range ids {
			w, ok := ctx.GetWidget(id)
			if !ok {
				continue
			}
			sw := stateWidget{ID: id, Node: n.ID, Kind: widgetKind(w), BBox: w.BoundingBox()}
			res.Widgets = append(res.Widgets, sw)
		}
		if len(n.Children) > 0 {
			s.collectNodes(ctx, n.Children, res)
		}
	}
}

func textWidget(ctx *ui.UiContext, id string) *widgets.Text {
	if w, ok := ctx.GetWidget(id); ok {
		if t, ok := w.(*widgets.Text); ok {
			return t
		}
	}
	return nil
}

func buttonWidget(ctx *ui.UiContext, id string) *widgets.Button {
	if w, ok := ctx.GetWidget(id); ok {
		if b, ok := w.(*widgets.Button); ok {
			return b
		}
	}
	return nil
}

func widgetKind(w widgets.Widget) string {
	switch w.(type) {
	case *widgets.Text:
		return "text"
	case *widgets.Button:
		return "button"
	case *widgets.Slider:
		return "slider"
	case *widgets.HybridLayout:
		return "layout"
	case *widgets.VSpace:
		return "space"
	case *widgets.Image:
		return "image"
	default:
		return fmt.Sprintf("%T", w)
	}
}

func round2(v float32) float32 {
	return float32(int(v*100+0.5*sign(v))) / 100
}

func sign(v float32) float32 {
	if v < 0 {
		return -1
	}
	return 1
}

// ---------------------------------------------------------------- actions

func (s *uiServer) centerOf(id string) (float32, float32, error) {
	w, ok := s.findWidget(id)
	if !ok {
		return 0, 0, fmt.Errorf("widget %q not found; available: %s", id, strings.Join(s.nodeIDs(), ", "))
	}
	b := w.BoundingBox()
	if b[2] <= 0 || b[3] <= 0 {
		return b[0] + 2, b[1] + 2, nil
	}
	return b[0] + b[2]/2, b[1] + b[3]/2, nil
}

func (s *uiServer) nodeIDs() []string {
	ids := make([]string, 0, len(s.nodeWidgets))
	for id := range s.nodeWidgets {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func (s *uiServer) clickPoint(id string, x, y *float32, button string) (float32, float32, error) {
	var cx, cy float32
	if id != "" {
		var err error
		cx, cy, err = s.centerOf(id)
		if err != nil {
			return 0, 0, err
		}
	} else if x != nil && y != nil {
		cx, cy = *x, *y
	} else {
		return 0, 0, errors.New("pass either id or x and y")
	}
	if button == "" {
		button = "left"
	}
	if button != "left" && button != "right" {
		return 0, 0, fmt.Errorf("unknown button %q (use left or right)", button)
	}
	return cx, cy, nil
}

func mouseButton(name string) ui.MouseKey {
	if name == "right" {
		return ui.MouseBtnRight
	}
	return ui.MouseBtnLeft
}

func (s *uiServer) click(args clickArgs) (map[string]any, error) {
	cx, cy, err := s.clickPoint(args.ID, args.X, args.Y, args.Button)
	if err != nil {
		return nil, err
	}
	start := len(s.events)
	io := s.harness.Ctx.GetIo()
	btn := mouseButton(args.Button)
	s.harness.Move(cx, cy)
	io.MouseBtnCallback(btn, ui.Press)
	s.harness.Frame(s.draw)
	io.MouseBtnCallback(btn, ui.Release)
	s.harness.Frame(s.draw)
	return map[string]any{"id": args.ID, "x": cx, "y": cy, "events": s.events[start:]}, nil
}

func (s *uiServer) move(x, y float32) (map[string]any, error) {
	start := len(s.events)
	s.harness.Move(x, y)
	s.harness.Frame(s.draw)
	return map[string]any{"x": x, "y": y, "events": s.events[start:]}, nil
}

func (s *uiServer) press(args clickArgs) (map[string]any, error) {
	cx, cy, err := s.clickPoint(args.ID, args.X, args.Y, args.Button)
	if err != nil {
		return nil, err
	}
	start := len(s.events)
	s.harness.Move(cx, cy)
	s.harness.Ctx.GetIo().MouseBtnCallback(mouseButton(args.Button), ui.Press)
	s.harness.Frame(s.draw)
	return map[string]any{"x": cx, "y": cy, "events": s.events[start:]}, nil
}

func (s *uiServer) release(button string) (map[string]any, error) {
	start := len(s.events)
	s.harness.Ctx.GetIo().MouseBtnCallback(mouseButton(button), ui.Release)
	s.harness.Frame(s.draw)
	return map[string]any{"events": s.events[start:]}, nil
}

func (s *uiServer) drag(args dragArgs) (map[string]any, error) {
	cx, cy, err := s.clickPoint(args.ID, args.X, args.Y, args.Button)
	if err != nil {
		return nil, err
	}
	steps := args.Steps
	if steps <= 0 {
		steps = 4
	}
	if steps > 240 {
		steps = 240
	}
	start := len(s.events)
	io := s.harness.Ctx.GetIo()
	btn := mouseButton(args.Button)
	s.harness.Move(cx, cy)
	io.MouseBtnCallback(btn, ui.Press)
	s.harness.Frame(s.draw)
	for i := 1; i <= steps; i++ {
		px := cx + args.Dx*float32(i)/float32(steps)
		py := cy + args.Dy*float32(i)/float32(steps)
		s.harness.Move(px, py)
		s.harness.Frame(s.draw)
	}
	io.MouseBtnCallback(btn, ui.Release)
	s.harness.Frame(s.draw)
	return map[string]any{
		"from":   [2]float32{cx, cy},
		"to":     [2]float32{cx + args.Dx, cy + args.Dy},
		"events": s.events[start:],
	}, nil
}

func (s *uiServer) scroll(args scrollArgs) (map[string]any, error) {
	if args.X != nil && args.Y != nil {
		s.harness.Move(*args.X, *args.Y)
	}
	start := len(s.events)
	s.harness.Ctx.GetIo().ScrollY = args.Dy
	s.harness.Frame(s.draw)
	return map[string]any{"dy": args.Dy, "events": s.events[start:]}, nil
}

func (s *uiServer) key(args keyArgs) (map[string]any, error) {
	key, shift, ok := keyFromName(args.Key)
	if !ok {
		return nil, fmt.Errorf("unknown key %q", args.Key)
	}
	mods := append([]string(nil), args.Mods...)
	if shift && !containsString(mods, "shift") {
		mods = append(mods, "shift")
	}
	start := len(s.events)
	s.pressMods(mods)
	s.harness.Ctx.GetIo().KeyCallback(key, ui.UnknownMod, true)
	s.harness.Frame(s.draw)
	s.harness.Ctx.GetIo().KeyCallback(key, ui.UnknownMod, false)
	s.releaseMods(mods)
	return map[string]any{"key": args.Key, "mods": mods, "events": s.events[start:]}, nil
}

func (s *uiServer) pressMods(mods []string) {
	for _, m := range mods {
		if key, mk, ok := modKey(m); ok {
			s.harness.Ctx.GetIo().KeyCallback(key, mk, true)
		}
	}
}

func (s *uiServer) releaseMods(mods []string) {
	for _, m := range mods {
		if key, mk, ok := modKey(m); ok {
			s.harness.Ctx.GetIo().KeyCallback(key, mk, false)
		}
	}
}

func modKey(name string) (ui.GuiKey, ui.ModKey, bool) {
	switch strings.ToLower(name) {
	case "ctrl", "control":
		return ui.GuiKey_LeftCtrl, ui.ModCtrl, true
	case "shift":
		return ui.GuiKey_LeftShift, ui.ModShift, true
	case "alt":
		return ui.GuiKey_LeftAlt, ui.ModAlt, true
	case "super", "cmd", "win":
		return ui.GuiKey_LeftSuper, ui.ModSuper, true
	}
	return 0, 0, false
}

func (s *uiServer) typeText(text string) (map[string]any, error) {
	var plan []rune
	for _, r := range text {
		if _, _, ok := runeKey(r); !ok {
			return nil, fmt.Errorf("cannot type rune %q", r)
		}
		plan = append(plan, r)
	}
	for _, r := range plan {
		key, shift, _ := runeKey(r)
		if shift {
			s.pressMods([]string{"shift"})
		}
		io := s.harness.Ctx.GetIo()
		io.KeyCallback(key, ui.UnknownMod, true)
		s.harness.Frame(s.draw)
		io.KeyCallback(key, ui.UnknownMod, false)
		if shift {
			s.releaseMods([]string{"shift"})
		}
	}
	return map[string]any{"typed": string(plan)}, nil
}

func (s *uiServer) setValue(args setValueArgs) (map[string]any, error) {
	st, ok := s.values[args.ID]
	if !ok {
		return nil, fmt.Errorf("node %q has no editable value", args.ID)
	}
	switch st.kind {
	case "text":
		var v string
		if err := json.Unmarshal(args.Value, &v); err != nil {
			return nil, fmt.Errorf("value must be a string")
		}
		st.text = v
	case "float":
		if err := json.Unmarshal(args.Value, &st.value); err != nil {
			return nil, fmt.Errorf("value must be a number")
		}
	case "vec2":
		if err := json.Unmarshal(args.Value, &st.vec2); err != nil {
			return nil, fmt.Errorf("value must be [x, y]")
		}
	case "color":
		if err := json.Unmarshal(args.Value, &st.color); err != nil {
			return nil, fmt.Errorf("value must be [r, g, b, a]")
		}
	default:
		return nil, fmt.Errorf("node %q is not editable", args.ID)
	}
	s.harness.Frame(s.draw)
	state := s.state()
	for _, n := range state.Nodes {
		if n.ID == args.ID {
			return map[string]any{"node": n}, nil
		}
	}
	return map[string]any{"id": args.ID}, nil
}

func (s *uiServer) drawlist(full bool) map[string]any {
	list := s.harness.Renderer.Last
	out := map[string]any{
		"frame":    list.Frame,
		"draws":    s.harness.Renderer.Draws,
		"vertices": len(list.Vertices),
		"indices":  len(list.Indices),
		"batches":  len(list.Batches),
	}
	if full {
		out["vertices_data"] = list.Vertices
		out["indices_data"] = list.Indices
	}
	out["batches_data"] = list.Batches
	return out
}

func (s *uiServer) screenshot(args screenshotArgs) (map[string]any, error) {
	if s.harness.Renderer.Draws == 0 {
		s.harness.Frame(s.draw)
	}
	path := args.Path
	if path == "" {
		path = filepath.Join(os.TempDir(), "mgui-uitest.png")
	}
	bg := [3]float32{0.05, 0.06, 0.08}
	if args.Background != nil {
		bg = *args.Background
	}
	img, missing, lines := rasterize(s.harness.Renderer.Last, s.store.textures, bg)
	if err := writePNG(path, img); err != nil {
		return nil, err
	}
	abs, _ := filepath.Abs(path)
	return map[string]any{
		"path":             abs,
		"width":            img.Bounds().Dx(),
		"height":           img.Bounds().Dy(),
		"missing_textures": missing,
		"line_batches":     lines,
	}, nil
}

func clampInt(v, def, min, max int) int {
	if v <= 0 {
		return def
	}
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func containsString(list []string, v string) bool {
	for _, item := range list {
		if item == v {
			return true
		}
	}
	return false
}
