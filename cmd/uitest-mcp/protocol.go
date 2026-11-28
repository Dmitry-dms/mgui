package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
)

// ------------------------------------------------------------- tool arguments

type sceneArgs struct {
	Scene *Scene `json:"scene"`
}

type stepArgs struct {
	Frames int `json:"frames"`
}

type clickArgs struct {
	ID     string   `json:"id"`
	X      *float32 `json:"x"`
	Y      *float32 `json:"y"`
	Button string   `json:"button"`
}

type dragArgs struct {
	ID     string   `json:"id"`
	X      *float32 `json:"x"`
	Y      *float32 `json:"y"`
	Button string   `json:"button"`
	Dx     float32  `json:"dx"`
	Dy     float32  `json:"dy"`
	Steps  int      `json:"steps"`
}

type scrollArgs struct {
	Dy float64  `json:"dy"`
	X  *float32 `json:"x"`
	Y  *float32 `json:"y"`
}

type keyArgs struct {
	Key  string   `json:"key"`
	Mods []string `json:"mods"`
}

type typeArgs struct {
	Text string `json:"text"`
}

type setValueArgs struct {
	ID    string          `json:"id"`
	Value json.RawMessage `json:"value"`
}

type eventsArgs struct {
	Clear bool `json:"clear"`
}

type drawlistArgs struct {
	Full bool `json:"full"`
}

type screenshotArgs struct {
	Path       string      `json:"path"`
	Background *[3]float32 `json:"background"`
}

// ------------------------------------------------------------- JSON-RPC types

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

const instructions = `Headless MGUI testing over MCP. Workflow:
1. ui_open (optional width/height/font_size).
2. ui_scene with {"scene":{"windows":[...]}} to build a UI and run one frame.
3. Click/type/drag, then read ui_state or save ui_screenshot.

Scene widget types: text, heading, text_wrapped, text_fitted, text_input,
button, drag_float, drag_float2, slider, color_edit4, space, row, column.
Node fields: id (required), type, text, label, w, h, value, min, max, speed,
gap, flag (selectable|words|chars|fit|editable), font_size, bold, mono,
ellipsis, children.
Clicks use node ids; derived widget ids are <id>-x/<id>-y for drag_float2 and
<id>-R/G/B/A for color_edit4. Text input focus: click it, then ui_type.
Coordinates are screen pixels with the origin at the top-left of the window.`

// ------------------------------------------------------------- server methods

func (m *mcpServer) require() (*uiServer, error) {
	if m.session == nil {
		return nil, errors.New("call ui_open first")
	}
	return m.session, nil
}

func (m *mcpServer) open(args openArgs) (any, error) {
	sess, err := openSession(args)
	if err != nil {
		return nil, err
	}
	m.session = sess
	return map[string]any{
		"width":     sess.harness.Width,
		"height":    sess.harness.Height,
		"font_size": sess.fontSize,
		"hint":      "call ui_scene to build the UI",
	}, nil
}

func (m *mcpServer) scene(args json.RawMessage) (any, error) {
	sess, err := m.require()
	if err != nil {
		return nil, err
	}
	var a sceneArgs
	if err := json.Unmarshal(args, &a); err != nil {
		return nil, fmt.Errorf("bad arguments: %w", err)
	}
	sc := a.Scene
	if sc == nil {
		var direct Scene
		if err := json.Unmarshal(args, &direct); err != nil {
			return nil, fmt.Errorf("scene is required: %w", err)
		}
		sc = &direct
	}
	if err := sess.setScene(sc); err != nil {
		return nil, err
	}
	return sess.state(), nil
}

func (m *mcpServer) step(args json.RawMessage) (any, error) {
	sess, err := m.require()
	if err != nil {
		return nil, err
	}
	var a stepArgs
	if len(args) > 0 {
		if err := json.Unmarshal(args, &a); err != nil {
			return nil, err
		}
	}
	frames := clampInt(a.Frames, 1, 1, 600)
	start := len(sess.events)
	for i := 0; i < frames; i++ {
		sess.harness.Frame(sess.draw)
	}
	return map[string]any{"frames": frames, "frame": sess.frame, "events": sess.events[start:]}, nil
}

func (m *mcpServer) click(args json.RawMessage) (any, error) {
	sess, err := m.require()
	if err != nil {
		return nil, err
	}
	var a clickArgs
	if err := json.Unmarshal(args, &a); err != nil {
		return nil, err
	}
	if sess.harness.Renderer.Draws == 0 {
		sess.harness.Frame(sess.draw)
	}
	return sess.click(a)
}

func (m *mcpServer) move(args json.RawMessage) (any, error) {
	sess, err := m.require()
	if err != nil {
		return nil, err
	}
	var a struct {
		X float32 `json:"x"`
		Y float32 `json:"y"`
	}
	if err := json.Unmarshal(args, &a); err != nil {
		return nil, err
	}
	return sess.move(a.X, a.Y)
}

func (m *mcpServer) press(args json.RawMessage) (any, error) {
	sess, err := m.require()
	if err != nil {
		return nil, err
	}
	var a clickArgs
	if err := json.Unmarshal(args, &a); err != nil {
		return nil, err
	}
	return sess.press(a)
}

func (m *mcpServer) release(args json.RawMessage) (any, error) {
	sess, err := m.require()
	if err != nil {
		return nil, err
	}
	var a struct {
		Button string `json:"button"`
	}
	if len(args) > 0 {
		if err := json.Unmarshal(args, &a); err != nil {
			return nil, err
		}
	}
	return sess.release(a.Button)
}

func (m *mcpServer) drag(args json.RawMessage) (any, error) {
	sess, err := m.require()
	if err != nil {
		return nil, err
	}
	var a dragArgs
	if err := json.Unmarshal(args, &a); err != nil {
		return nil, err
	}
	return sess.drag(a)
}

func (m *mcpServer) scroll(args json.RawMessage) (any, error) {
	sess, err := m.require()
	if err != nil {
		return nil, err
	}
	var a scrollArgs
	if err := json.Unmarshal(args, &a); err != nil {
		return nil, err
	}
	return sess.scroll(a)
}

func (m *mcpServer) key(args json.RawMessage) (any, error) {
	sess, err := m.require()
	if err != nil {
		return nil, err
	}
	var a keyArgs
	if err := json.Unmarshal(args, &a); err != nil {
		return nil, err
	}
	return sess.key(a)
}

func (m *mcpServer) typeText(args json.RawMessage) (any, error) {
	sess, err := m.require()
	if err != nil {
		return nil, err
	}
	var a typeArgs
	if err := json.Unmarshal(args, &a); err != nil {
		return nil, err
	}
	return sess.typeText(a.Text)
}

func (m *mcpServer) setValue(args json.RawMessage) (any, error) {
	sess, err := m.require()
	if err != nil {
		return nil, err
	}
	var a setValueArgs
	if err := json.Unmarshal(args, &a); err != nil {
		return nil, err
	}
	return sess.setValue(a)
}

func (m *mcpServer) state() (any, error) {
	sess, err := m.require()
	if err != nil {
		return nil, err
	}
	return sess.state(), nil
}

func (m *mcpServer) events(args json.RawMessage) (any, error) {
	sess, err := m.require()
	if err != nil {
		return nil, err
	}
	var a eventsArgs
	if len(args) > 0 {
		if err := json.Unmarshal(args, &a); err != nil {
			return nil, err
		}
	}
	out := append([]uiEvent(nil), sess.events...)
	if a.Clear {
		sess.events = nil
	}
	return map[string]any{"events": out}, nil
}

func (m *mcpServer) drawlist(args json.RawMessage) (any, error) {
	sess, err := m.require()
	if err != nil {
		return nil, err
	}
	var a drawlistArgs
	if len(args) > 0 {
		if err := json.Unmarshal(args, &a); err != nil {
			return nil, err
		}
	}
	return sess.drawlist(a.Full), nil
}

func (m *mcpServer) screenshot(args json.RawMessage) (any, error) {
	sess, err := m.require()
	if err != nil {
		return nil, err
	}
	var a screenshotArgs
	if len(args) > 0 {
		if err := json.Unmarshal(args, &a); err != nil {
			return nil, err
		}
	}
	return sess.screenshot(a)
}

func (m *mcpServer) callTool(name string, args json.RawMessage) (any, error) {
	switch name {
	case "ui_open":
		var a openArgs
		if len(args) > 0 {
			if err := json.Unmarshal(args, &a); err != nil {
				return nil, err
			}
		}
		return m.open(a)
	case "ui_scene":
		return m.scene(args)
	case "ui_step":
		return m.step(args)
	case "ui_click":
		return m.click(args)
	case "ui_move":
		return m.move(args)
	case "ui_press":
		return m.press(args)
	case "ui_release":
		return m.release(args)
	case "ui_drag":
		return m.drag(args)
	case "ui_scroll":
		return m.scroll(args)
	case "ui_key":
		return m.key(args)
	case "ui_type":
		return m.typeText(args)
	case "ui_set_value":
		return m.setValue(args)
	case "ui_state":
		return m.state()
	case "ui_events":
		return m.events(args)
	case "ui_drawlist":
		return m.drawlist(args)
	case "ui_screenshot":
		return m.screenshot(args)
	default:
		return nil, fmt.Errorf("unknown tool %q", name)
	}
}

// ------------------------------------------------------------- protocol

func serve(r io.Reader, w io.Writer, server *mcpServer) error {
	dec := json.NewDecoder(r)
	enc := json.NewEncoder(w)
	for {
		var req rpcRequest
		if err := dec.Decode(&req); err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
		if req.Method == "" {
			continue
		}
		if len(req.ID) == 0 {
			// Notification: initialized, cancelled, ...
			continue
		}
		resp := handleRequest(server, req)
		if err := enc.Encode(resp); err != nil {
			return err
		}
	}
}

func handleRequest(server *mcpServer, req rpcRequest) rpcResponse {
	resp := rpcResponse{JSONRPC: "2.0", ID: req.ID}
	switch req.Method {
	case "initialize":
		var p struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		_ = json.Unmarshal(req.Params, &p)
		version := p.ProtocolVersion
		if version == "" {
			version = "2024-11-05"
		}
		resp.Result = map[string]any{
			"protocolVersion": version,
			"capabilities": map[string]any{
				"tools": map[string]any{},
			},
			"serverInfo": map[string]any{
				"name":    serverName,
				"version": serverVersion,
			},
			"instructions": instructions,
		}
	case "ping":
		resp.Result = map[string]any{}
	case "tools/list":
		resp.Result = map[string]any{"tools": toolCatalog()}
	case "tools/call":
		var p struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			resp.Error = &rpcError{Code: -32602, Message: "invalid tools/call params: " + err.Error()}
			return resp
		}
		value, err := server.callTool(p.Name, p.Arguments)
		if err != nil {
			log.Printf("tool %s failed: %v", p.Name, err)
			resp.Result = toolError(err)
			return resp
		}
		resp.Result = toolResult(value)
	default:
		resp.Error = &rpcError{Code: -32601, Message: "method not found: " + req.Method}
	}
	return resp
}

func toolResult(v any) map[string]any {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return toolError(err)
	}
	return map[string]any{
		"content": []map[string]any{{
			"type": "text",
			"text": string(b),
		}},
	}
}

func toolError(err error) map[string]any {
	return map[string]any{
		"isError": true,
		"content": []map[string]any{{
			"type": "text",
			"text": err.Error(),
		}},
	}
}

func objSchema(props map[string]any, required ...string) map[string]any {
	schema := map[string]any{"type": "object", "properties": props}
	if len(required) > 0 {
		schema["required"] = required
	}
	return schema
}

func toolCatalog() []map[string]any {
	str := map[string]any{"type": "string"}
	num := map[string]any{"type": "number"}
	bl := map[string]any{"type": "boolean"}
	return []map[string]any{
		{
			"name":        "ui_open",
			"description": "Create a fresh headless UI session. Call before any other ui_* tool. Replaces the previous session.",
			"inputSchema": objSchema(map[string]any{
				"width":     num,
				"height":    num,
				"font_size": map[string]any{"type": "integer"},
				"font_path": str,
			}),
		},
		{
			"name":        "ui_scene",
			"description": "Replace the UI scene and run one frame. Returns the full state. Scene: {\"windows\":[{\"id\",\"x\",\"y\",\"w\",\"h\",\"widgets\":[nodes]}]}. Node types and fields are described in the server instructions.",
			"inputSchema": objSchema(map[string]any{
				"scene": map[string]any{"type": "object"},
			}),
		},
		{
			"name":        "ui_step",
			"description": "Run N animation frames (default 1).",
			"inputSchema": objSchema(map[string]any{
				"frames": map[string]any{"type": "integer"},
			}),
		},
		{
			"name":        "ui_click",
			"description": "Press and release at a widget center (id) or coordinates. Returns click events.",
			"inputSchema": objSchema(map[string]any{
				"id":     str,
				"x":      num,
				"y":      num,
				"button": map[string]any{"type": "string", "enum": []string{"left", "right"}},
			}),
		},
		{
			"name":        "ui_move",
			"description": "Move the pointer and run one frame.",
			"inputSchema": objSchema(map[string]any{"x": num, "y": num}, "x", "y"),
		},
		{
			"name":        "ui_press",
			"description": "Press a mouse button at a widget center or coordinates and run one frame.",
			"inputSchema": objSchema(map[string]any{
				"id":     str,
				"x":      num,
				"y":      num,
				"button": map[string]any{"type": "string", "enum": []string{"left", "right"}},
			}),
		},
		{
			"name":        "ui_release",
			"description": "Release a mouse button and run one frame.",
			"inputSchema": objSchema(map[string]any{
				"button": map[string]any{"type": "string", "enum": []string{"left", "right"}},
			}),
		},
		{
			"name":        "ui_drag",
			"description": "Press at a widget center or coordinates, move by dx/dy in steps, then release. dx and dy are optional and default to 0.",
			"inputSchema": objSchema(map[string]any{
				"id":     str,
				"x":      num,
				"y":      num,
				"button": map[string]any{"type": "string", "enum": []string{"left", "right"}},
				"dx":     num,
				"dy":     num,
				"steps":  map[string]any{"type": "integer"},
			}),
		},
		{
			"name":        "ui_scroll",
			"description": "Send a mouse wheel delta and run one frame.",
			"inputSchema": objSchema(map[string]any{"dy": num, "x": num, "y": num}, "dy"),
		},
		{
			"name":        "ui_key",
			"description": "Press a key with optional modifiers (ctrl, shift, alt, super) and run one frame.",
			"inputSchema": objSchema(map[string]any{
				"key": str,
				"mods": map[string]any{
					"type":  "array",
					"items": map[string]any{"type": "string"},
				},
			}, "key"),
		},
		{
			"name":        "ui_type",
			"description": "Type text into the focused input, one key per frame. Click the input first.",
			"inputSchema": objSchema(map[string]any{"text": str}, "text"),
		},
		{
			"name":        "ui_set_value",
			"description": "Set a text_input/drag_float/drag_float2/slider/color_edit4 value by node id.",
			"inputSchema": objSchema(map[string]any{
				"id":    str,
				"value": map[string]any{},
			}, "id", "value"),
		},
		{
			"name":        "ui_state",
			"description": "Return windows, nodes, widgets, focus, selection and events.",
			"inputSchema": objSchema(map[string]any{}),
		},
		{
			"name":        "ui_events",
			"description": "Return recorded button events; set clear to reset them.",
			"inputSchema": objSchema(map[string]any{"clear": bl}),
		},
		{
			"name":        "ui_drawlist",
			"description": "Return the last DrawList summary, or full vertices/indices with full=true.",
			"inputSchema": objSchema(map[string]any{"full": bl}),
		},
		{
			"name":        "ui_screenshot",
			"description": "Rasterize the last frame to a PNG and return its absolute path.",
			"inputSchema": objSchema(map[string]any{
				"path":       str,
				"background": map[string]any{"type": "array", "items": num},
			}),
		},
	}
}
