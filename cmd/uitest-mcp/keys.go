package main

import (
	"strings"

	ui "github.com/Dmitry-dms/mgui"
)

// keyFromName resolves a scripted key name. Uppercase letters imply Shift.
func keyFromName(name string) (ui.GuiKey, bool, bool) {
	raw := strings.TrimSpace(name)
	if raw == "" {
		return 0, false, false
	}
	if len(raw) == 1 {
		r := rune(raw[0])
		if r >= 'A' && r <= 'Z' {
			return ui.GuiKey_A + ui.GuiKey(r-'A'), true, true
		}
		return runeKey(r)
	}
	switch strings.ToLower(raw) {
	case "enter", "return":
		return ui.GuiKey_Enter, false, true
	case "escape", "esc":
		return ui.GuiKey_Escape, false, true
	case "space":
		return ui.GuiKey_Space, false, true
	case "tab":
		return ui.GuiKey_Tab, false, true
	case "backspace":
		return ui.GuiKey_Backspace, false, true
	case "delete", "del":
		return ui.GuiKey_Delete, false, true
	case "insert":
		return ui.GuiKey_Insert, false, true
	case "home":
		return ui.GuiKey_Home, false, true
	case "end":
		return ui.GuiKey_End, false, true
	case "pageup":
		return ui.GuiKey_PageUp, false, true
	case "pagedown":
		return ui.GuiKey_PageDown, false, true
	case "up", "arrowup":
		return ui.GuiKey_UpArrow, false, true
	case "down", "arrowdown":
		return ui.GuiKey_DownArrow, false, true
	case "left", "arrowleft":
		return ui.GuiKey_LeftArrow, false, true
	case "right", "arrowright":
		return ui.GuiKey_RightArrow, false, true
	case "f1":
		return ui.GuiKey_F1, false, true
	case "f2":
		return ui.GuiKey_F2, false, true
	case "f3":
		return ui.GuiKey_F3, false, true
	case "f4":
		return ui.GuiKey_F4, false, true
	case "f5":
		return ui.GuiKey_F5, false, true
	case "f6":
		return ui.GuiKey_F6, false, true
	case "f7":
		return ui.GuiKey_F7, false, true
	case "f8":
		return ui.GuiKey_F8, false, true
	case "f9":
		return ui.GuiKey_F9, false, true
	case "f10":
		return ui.GuiKey_F10, false, true
	case "f11":
		return ui.GuiKey_F11, false, true
	case "f12":
		return ui.GuiKey_F12, false, true
	}
	return 0, false, false
}

// runeKey maps a typed character to a key plus whether Shift is needed.
func runeKey(r rune) (ui.GuiKey, bool, bool) {
	switch {
	case r >= 'a' && r <= 'z':
		return ui.GuiKey_A + ui.GuiKey(r-'a'), false, true
	case r >= 'A' && r <= 'Z':
		return ui.GuiKey_A + ui.GuiKey(r-'A'), true, true
	case r >= '0' && r <= '9':
		return ui.GuiKey_0 + ui.GuiKey(r-'0'), false, true
	}
	switch r {
	case ' ':
		return ui.GuiKey_Space, false, true
	case '\n':
		return ui.GuiKey_Enter, false, true
	case '\t':
		return ui.GuiKey_Tab, false, true
	case ',':
		return ui.GuiKey_Comma, false, true
	case '.':
		return ui.GuiKey_Period, false, true
	case '-':
		return ui.GuiKey_Minus, false, true
	case '/':
		return ui.GuiKey_Slash, false, true
	case ';':
		return ui.GuiKey_Semicolon, false, true
	case '\'':
		return ui.GuiKey_Apostrophe, false, true
	case '=':
		return ui.GuiKey_Equal, false, true
	case '[':
		return ui.GuiKey_LeftBracket, false, true
	case ']':
		return ui.GuiKey_RightBracket, false, true
	case '\\':
		return ui.GuiKey_Backslash, false, true
	case '`':
		return ui.GuiKey_GraveAccent, false, true
	// Shifted symbols.
	case '!':
		return ui.GuiKey_1, true, true
	case '@':
		return ui.GuiKey_2, true, true
	case '#':
		return ui.GuiKey_3, true, true
	case '$':
		return ui.GuiKey_4, true, true
	case '%':
		return ui.GuiKey_5, true, true
	case '^':
		return ui.GuiKey_6, true, true
	case '&':
		return ui.GuiKey_7, true, true
	case '*':
		return ui.GuiKey_8, true, true
	case '(':
		return ui.GuiKey_9, true, true
	case ')':
		return ui.GuiKey_0, true, true
	case '_':
		return ui.GuiKey_Minus, true, true
	case '+':
		return ui.GuiKey_Equal, true, true
	case ':':
		return ui.GuiKey_Semicolon, true, true
	case '"':
		return ui.GuiKey_Apostrophe, true, true
	case '<':
		return ui.GuiKey_Comma, true, true
	case '>':
		return ui.GuiKey_Period, true, true
	case '?':
		return ui.GuiKey_Slash, true, true
	case '{':
		return ui.GuiKey_LeftBracket, true, true
	case '}':
		return ui.GuiKey_RightBracket, true, true
	case '|':
		return ui.GuiKey_Backslash, true, true
	case '~':
		return ui.GuiKey_GraveAccent, true, true
	}
	return 0, false, false
}
