package main

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func openTestSession(t *testing.T) *uiServer {
	t.Helper()
	sess, err := openSession(openArgs{Width: 640, Height: 480})
	if err != nil {
		t.Skip(err)
	}
	return sess
}

func TestSceneClickAndType(t *testing.T) {
	sess := openTestSession(t)
	scene := &Scene{Windows: []*WindowNode{{
		ID: "w", X: 10, Y: 10, W: 400, H: 300,
		Widgets: []*Node{
			{Type: "text_input", ID: "inp", W: 220, Value: json.RawMessage(`"abc"`)},
			{Type: "button", ID: "btn", Label: "Press"},
		},
	}}}
	if err := sess.setScene(scene); err != nil {
		t.Fatal(err)
	}

	if _, err := sess.click(clickArgs{ID: "btn"}); err != nil {
		t.Fatal(err)
	}
	if sess.buttons["btn"] != 1 {
		t.Fatalf("button clicks = %d, want 1", sess.buttons["btn"])
	}

	if _, err := sess.click(clickArgs{ID: "inp"}); err != nil {
		t.Fatal(err)
	}
	if _, err := sess.key(keyArgs{Key: "end"}); err != nil {
		t.Fatal(err)
	}
	if _, err := sess.typeText(" hi!"); err != nil {
		t.Fatal(err)
	}
	if got := sess.values["inp"].text; got != "abc hi!" {
		t.Fatalf("text = %q, want %q", got, "abc hi!")
	}

	state := sess.state()
	if len(state.Windows) != 1 || state.Windows[0].ID != "w" {
		t.Fatalf("windows = %+v", state.Windows)
	}
	var node *stateNode
	for i := range state.Nodes {
		if state.Nodes[i].ID == "inp" {
			node = &state.Nodes[i]
		}
	}
	if node == nil {
		t.Fatal("input node missing from state")
	}
	if node.Text != "abc hi!" {
		t.Fatalf("state text = %q", node.Text)
	}
	if node.Cursor == nil || *node.Cursor != 7 {
		t.Fatalf("cursor = %v, want 7", node.Cursor)
	}
}

func TestDragFloatValue(t *testing.T) {
	sess := openTestSession(t)
	scene := &Scene{Windows: []*WindowNode{{
		ID: "w", X: 10, Y: 10, W: 400, H: 200,
		Widgets: []*Node{
			{Type: "drag_float", ID: "num", W: 200, Value: json.RawMessage(`5`), Min: 0, Max: 100},
		},
	}}}
	if err := sess.setScene(scene); err != nil {
		t.Fatal(err)
	}
	if _, err := sess.drag(dragArgs{ID: "num", Dx: 60, Steps: 2}); err != nil {
		t.Fatal(err)
	}
	if got := sess.values["num"].value; got == 5 {
		t.Fatalf("drag did not change the value: %v", got)
	}
	if _, err := sess.setValue(setValueArgs{ID: "num", Value: json.RawMessage(`42`)}); err != nil {
		t.Fatal(err)
	}
	if got := sess.values["num"].value; got != 42 {
		t.Fatalf("set value = %v, want 42", got)
	}
}

func TestScreenshotRendersText(t *testing.T) {
	sess := openTestSession(t)
	dir := t.TempDir()
	scene := &Scene{Windows: []*WindowNode{{ID: "w", X: 10, Y: 10, W: 300, H: 200}}}
	if err := sess.setScene(scene); err != nil {
		t.Fatal(err)
	}
	plain := filepath.Join(dir, "plain.png")
	if _, err := sess.screenshot(screenshotArgs{Path: plain}); err != nil {
		t.Fatal(err)
	}

	scene.Windows[0].Widgets = []*Node{{Type: "text", ID: "t", Text: "Hello, MGUI!"}}
	if err := sess.setScene(scene); err != nil {
		t.Fatal(err)
	}
	withText := filepath.Join(dir, "text.png")
	if _, err := sess.screenshot(screenshotArgs{Path: withText}); err != nil {
		t.Fatal(err)
	}

	a := loadPNG(t, plain)
	b := loadPNG(t, withText)
	if a.Bounds() != b.Bounds() || a.Bounds().Dx() != 640 || a.Bounds().Dy() != 480 {
		t.Fatalf("screenshot size = %v / %v", a.Bounds(), b.Bounds())
	}
	diff := 0
	for y := 0; y < a.Bounds().Dy(); y++ {
		for x := 0; x < a.Bounds().Dx(); x++ {
			if a.At(x, y) != b.At(x, y) {
				diff++
			}
		}
	}
	if diff < 20 {
		t.Fatalf("text did not change the screenshot (%d different pixels)", diff)
	}
}

func loadPNG(t *testing.T, path string) image.Image {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	return img
}

func TestMCPProtocol(t *testing.T) {
	if _, err := openSession(openArgs{}); err != nil {
		t.Skip(err)
	}
	request := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25"}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"ui_open","arguments":{"width":400,"height":300}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"ui_scene","arguments":{"scene":{"windows":[{"id":"w","x":5,"y":5,"w":200,"h":100,"widgets":[{"type":"button","id":"b","label":"Hi"}]}]}}}}`,
		`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"ui_click","arguments":{"id":"b"}}}`,
		`{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"ui_state","arguments":{}}}`,
	}, "\n") + "\n"

	var out bytes.Buffer
	server := &mcpServer{}
	if err := serve(strings.NewReader(request), &out, server); err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(bytes.NewReader(out.Bytes()))
	var responses []map[string]json.RawMessage
	for {
		var resp map[string]json.RawMessage
		if err := dec.Decode(&resp); err != nil {
			break
		}
		responses = append(responses, resp)
	}
	if len(responses) != 6 {
		t.Fatalf("responses = %d, want 6", len(responses))
	}
	if !bytes.Contains(responses[0]["result"], []byte(`"name":"mgui-uitest"`)) {
		t.Fatalf("initialize result = %s", responses[0]["result"])
	}
	if !bytes.Contains(responses[1]["result"], []byte(`"ui_screenshot"`)) {
		t.Fatal("tool catalog is missing ui_screenshot")
	}
	stateJSON := toolText(t, responses[5])
	var state stateResult
	if err := json.Unmarshal([]byte(stateJSON), &state); err != nil {
		t.Fatal(err)
	}
	if len(state.Windows) != 1 || state.Windows[0].ID != "w" {
		t.Fatalf("state windows = %+v", state.Windows)
	}
	if len(state.Nodes) != 1 || state.Nodes[0].Clicked != 1 {
		t.Fatalf("state nodes = %+v", state.Nodes)
	}
}

func toolText(t *testing.T, resp map[string]json.RawMessage) string {
	t.Helper()
	var result struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		IsError bool `json:"isError"`
	}
	if err := json.Unmarshal(resp["result"], &result); err != nil {
		t.Fatal(err)
	}
	if result.IsError || len(result.Content) == 0 {
		t.Fatalf("tool error: %s", resp["result"])
	}
	return result.Content[0].Text
}
