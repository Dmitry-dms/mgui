package widgets

import (
	"github.com/Dmitry-dms/mgui/fonts"
	"github.com/Dmitry-dms/mgui/utils"
	"strings"
)

// https://www.youtube.com/watch?v=w_yXlnjeAy4
type Editor struct {
	CharsInfo                                    []Character
	Buff                                         *Buffer
	Lines                                        []Line
	linesCount                                   int
	cursor                                       int
	font                                         *fonts.Font
	Scale                                        float32
	TextWidth, TextHeight                        float32
	Selection                                    bool
	SelectionEnd, SelectionBegin, SelectionPoint int
}

type Buffer struct {
	Data []rune
}

type Character struct {
	Rune          rune
	Xpos, Ypos    float32
	PenX          float32 // caret cell start: Xpos includes kerning and left bearing
	absoluteYpos  float32 //uses in case of selection
	Width, Height float32
	Info          *fonts.CharInfo
}

func newBuffer(initCap int) *Buffer {
	b := Buffer{Data: make([]rune, 0, initCap)}
	return &b
}

func (b *Buffer) replace(msg string) {
	b.Data = b.Data[:0]
	b.Data = append(b.Data, []rune(msg)...)
}

func (b *Buffer) grow() {
	buf := make([]rune, len(b.Data), 2*cap(b.Data))
	copy(buf, b.Data)
	b.Data = buf
}

func (e *Editor) String() string {
	return string(e.Buff.Data)
}
func (b *Buffer) insertIntoBuffer(txt string, cursor int) {

	if cap(b.Data) <= len(b.Data)+len(txt) {
		b.grow()
	}
	b.Data = append(b.Data[:cursor], append([]rune(txt), b.Data[cursor:]...)...)
}
func (b *Buffer) Cap() int {
	return cap(b.Data)
}
func (b *Buffer) Len() int {
	return len(b.Data)
}

func NewEditor(f *fonts.Font, scale float32) *Editor {
	e := Editor{
		Buff:      newBuffer(10),
		Lines:     make([]Line, 1),
		CharsInfo: make([]Character, 0, 10),
		font:      f,
		Scale:     scale,
	}

	return &e
}

type Line struct {
	Begin, End    int
	Xpos, Ypos    float32
	Width, Height float32
}

var sb strings.Builder

func (e *Editor) StartSelection(i int) {
	e.SelectionBegin = i
	e.SelectionEnd = i
	e.SelectionPoint = i
}

// IndexAt returns the character index under (x, y), where the point is relative
// to the text origin. It clamps to the line selected by y and to that line's
// first/last character on x.
func (e *Editor) IndexAt(x, y float32) int {
	if len(e.CharsInfo) == 0 || len(e.Lines) == 0 {
		return 0
	}

	lineIdx := 0
	for i, line := range e.Lines {
		if y >= line.Ypos {
			lineIdx = i
		}
	}
	line := e.Lines[lineIdx]

	if line.Begin >= len(e.CharsInfo) {
		return len(e.CharsInfo) - 1
	}
	if line.Begin >= line.End {
		return line.Begin
	}
	if x <= e.CharsInfo[line.Begin].Xpos {
		return line.Begin
	}
	for i := line.Begin; i < line.End; i++ {
		char := e.CharsInfo[i]
		if x <= char.Xpos+char.Width {
			return i
		}
	}
	return line.End - 1
}

func (e *Editor) GetTextSelection(x, y float32) (text string, selectedRegions []utils.Rect) {
	if len(e.CharsInfo) == 0 || len(e.Lines) == 0 {
		return
	}

	begin, end := e.SelectionBegin, e.SelectionEnd
	if end < begin {
		begin, end = end, begin
	}
	if begin < 0 {
		begin = 0
	}
	if end >= len(e.CharsInfo) {
		end = len(e.CharsInfo) - 1
	}
	if begin > end {
		return
	}

	lineHeight := e.Lines[0].Height
	currentY := e.CharsInfo[begin].absoluteYpos
	line := utils.Rect{
		Min: utils.Vec2{X: x + e.CharsInfo[begin].PenX, Y: y + currentY},
	}
	line.Max = utils.Vec2{X: line.Min.X, Y: line.Min.Y + lineHeight}

	for i := begin; i <= end; i++ {
		char := e.CharsInfo[i]
		if char.absoluteYpos != currentY {
			selectedRegions = append(selectedRegions, line)
			currentY = char.absoluteYpos
			line.Min = utils.Vec2{X: x + char.PenX, Y: y + currentY}
			line.Max = utils.Vec2{X: line.Min.X, Y: line.Min.Y + lineHeight}
		}

		r := char.Rune
		if r == 0 && char.Info != nil {
			r = char.Info.Rune
		}
		sb.WriteRune(r)
		// Width is the advance from PenX to the next caret cell. Deriving the
		// right edge from the last character (instead of summing widths from
		// Min.X) keeps it stable when selecting backwards.
		line.Max.X = x + char.PenX + char.Width
	}

	selectedRegions = append(selectedRegions, line)
	text = sb.String()
	sb.Reset()

	return
}

func (e *Editor) Backspace() {
	if !e.HasSelection() {
		if e.cursor > e.Buff.Len() {
			e.cursor = e.Buff.Len()
		}
		if e.cursor == 0 {
			return
		}
		e.Buff.Data = append(e.Buff.Data[:e.cursor-1], e.Buff.Data[e.cursor:]...)
		e.cursor--
		e.retokenize()
		return
	}
	e.DeleteSelection()
}

func (e *Editor) ReplaceBuffer(msg string) (width, height float32) {
	e.Buff.replace(msg)
	e.retokenize()
	if e.cursor > e.Buff.Len() {
		e.cursor = e.Buff.Len()
	}
	width = e.TextWidth
	height = e.TextHeight
	return
}

func (e *Editor) Delete() {
	if e.HasSelection() {
		e.DeleteSelection()
		return
	}
	if e.cursor >= e.Buff.Len() {
		return
	}

	e.Buff.Data = append(e.Buff.Data[:e.cursor], e.Buff.Data[e.cursor+1:]...)

	e.retokenize()
}
func (e *Editor) MoveCharLeft() {
	if e.cursor > 0 {
		e.cursor--
	}
}
func (e *Editor) MoveCharRight() {
	if e.cursor < e.Buff.Len() {
		e.cursor++
	}
}

func (e *Editor) insertIntoBuffer(txt string) {
	e.Buff.insertIntoBuffer(txt, e.cursor)
}
func (e *Editor) InsertText(txt string) {
	if e.HasSelection() {
		e.DeleteSelection()
	}
	if e.cursor > e.Buff.Len() {
		e.cursor = e.Buff.Len()
	}

	e.insertIntoBuffer(txt)
	e.cursor += len([]rune(txt))

	e.retokenize()
}

// SetCursor moves the caret to i, clamped to the buffer bounds.
func (e *Editor) SetCursor(i int) {
	if i < 0 {
		i = 0
	}
	if i > e.Buff.Len() {
		i = e.Buff.Len()
	}
	e.cursor = i
}

// Cursor returns the caret index.
func (e *Editor) Cursor() int {
	return e.cursor
}

// MoveLineStart moves the caret to the beginning of the current line.
func (e *Editor) MoveLineStart() {
	e.SetCursor(e.Lines[e.cursorRow()].Begin)
}

// MoveLineEnd moves the caret to the end of the current line.
func (e *Editor) MoveLineEnd() {
	e.SetCursor(e.Lines[e.cursorRow()].End)
}

// MoveBufferStart moves the caret to the beginning of the buffer.
func (e *Editor) MoveBufferStart() {
	e.SetCursor(0)
}

// MoveBufferEnd moves the caret to the end of the buffer.
func (e *Editor) MoveBufferEnd() {
	e.SetCursor(e.Buff.Len())
}

// HasSelection reports whether a non-empty range is selected.
func (e *Editor) HasSelection() bool {
	return e.SelectionBegin != e.SelectionEnd
}

// ClearSelection collapses the selection at the caret.
func (e *Editor) ClearSelection() {
	e.SelectionBegin = e.cursor
	e.SelectionEnd = e.cursor
	e.SelectionPoint = e.cursor
}

// SelectionRange returns the selected range in reading order, clamped to the
// buffer bounds.
func (e *Editor) SelectionRange() (begin, end int) {
	begin, end = e.SelectionBegin, e.SelectionEnd
	if end < begin {
		begin, end = end, begin
	}
	if begin < 0 {
		begin = 0
	}
	if end >= e.Buff.Len() {
		end = e.Buff.Len() - 1
	}
	return begin, end
}

// DeleteSelection removes the selected range and collapses the caret at its
// start.
func (e *Editor) DeleteSelection() {
	if !e.HasSelection() || e.Buff.Len() == 0 {
		return
	}
	begin, end := e.SelectionRange()
	if begin > end {
		return
	}
	e.Buff.Data = append(e.Buff.Data[:begin], e.Buff.Data[end+1:]...)
	e.cursor = begin
	e.ClearSelection()
	e.retokenize()
}

// SetCursorAt places the caret at the character under the point (x, y),
// relative to the text origin.
func (e *Editor) SetCursorAt(x, y float32) {
	e.SetCursor(e.IndexAt(x, y))
}

// CursorPos returns the caret rectangle relative to the text origin.
func (e *Editor) CursorPos() (x, y, w, h float32) {
	if len(e.CharsInfo) == 0 || len(e.Lines) == 0 {
		return 0, 0, 1.5, 0
	}
	line := e.Lines[e.cursorRow()]
	h = line.Height
	w = 1.5

	if e.cursor >= len(e.CharsInfo) {
		last := e.CharsInfo[len(e.CharsInfo)-1]
		return last.PenX + last.Width, last.absoluteYpos, w, h
	}
	char := e.CharsInfo[e.cursor]
	return char.PenX, char.absoluteYpos, w, h
}

func (e *Editor) retokenize() {
	e.linesCount = 1

	fontSize := e.font.XHeight() * e.Scale
	var line Line
	line.Begin = 0
	lines := e.Lines[:0]
	var boundWidth, boundHeight float32
	var maxDescend, baseline, maxWidth float32
	baseline = fontSize
	boundHeight = fontSize
	var dx, ypos float32 = 0, 0
	{
		line.Xpos = 0
		line.Ypos = ypos
		line.Height = fontSize
	}
	chars := e.CharsInfo[:0]
	var char Character

	srcString := e.Buff.Data

	prevR := rune(-1)
	for i, r := range srcString {
		var charWidth float32 = 0
		if r == '\n' {
			// Newline occupies an index in CharsInfo (cursor/selection are
			// index-based) but has no glyph; selection text uses Rune.
			chars = append(chars, Character{
				Rune:         '\n',
				Xpos:         dx,
				PenX:         dx,
				Ypos:         line.Ypos,
				absoluteYpos: line.Ypos,
			})
			e.linesCount++
			line.End = i
			line.Width = dx
			lines = append(lines, line)
			dx = 0
			line.Xpos = 0
			line.Ypos = baseline
			baseline += fontSize * e.Scale
			line.Width = 0
			boundHeight += fontSize
			line.Begin = i + 1

			prevR = rune(-1)
			continue
		}

		char.PenX = dx
		if prevR >= 0 {
			kern := e.font.Face.Kern(prevR, r).Ceil()
			dx += float32(kern)
			charWidth += float32(kern)
		}

		char.Rune = r
		char.Info = e.font.GetCharacter(r)

		//if r != ' ' {
		dx += float32(char.Info.LeftBearing)
		charWidth += float32(char.Info.LeftBearing)
		//}

		yPos := baseline
		xPos := dx
		if char.Info.Descend != 0 {
			d := float32(char.Info.Descend) * e.Scale
			yPos += d
			if d > maxDescend {
				maxDescend = d
			}
		}

		char.Xpos = xPos
		char.Ypos = yPos
		char.absoluteYpos = line.Ypos
		char.Width = charWidth + float32(char.Info.Width)*e.Scale + float32(char.Info.RightBearing)

		chars = append(chars, char)
		dx += float32(char.Info.Width) * e.Scale
		//if r != ' ' {
		dx += float32(char.Info.RightBearing)
		//}

		prevR = r
		boundWidth = dx
		line.Width = boundWidth
		if e.linesCount > 1 {
			if boundWidth > maxWidth {
				maxWidth = boundWidth
			}
		} else {
			maxWidth = boundWidth
		}

	}
	line.End = e.Buff.Len()
	lines = append(lines, line)
	e.Lines = lines
	//boundHeight += maxDescend
	e.TextWidth = maxWidth
	e.TextHeight = boundHeight + maxDescend
	e.CharsInfo = chars
}

func (e *Editor) cursorRow() int {
	for row := 0; row < e.linesCount; row++ {
		line := e.Lines[row]

		if line.Begin <= e.cursor && e.cursor <= line.End {
			return row
		}
	}
	return e.linesCount - 1
}
func (e *Editor) MoveLineUp() {
	cursorRow := e.cursorRow()
	cursorCol := e.cursor - e.Lines[cursorRow].Begin

	if cursorRow > 0 {
		nextLine := e.Lines[cursorRow-1]
		nextLineSize := nextLine.End - nextLine.Begin

		if cursorCol > nextLineSize {
			cursorCol = nextLineSize
		}
		e.cursor = nextLine.Begin + cursorCol
	}
}
func (e *Editor) MoveLineDown() {
	cursorRow := e.cursorRow()
	cursorCol := e.cursor - e.Lines[cursorRow].Begin

	if cursorRow < e.linesCount-1 {
		nextLine := e.Lines[cursorRow+1]
		nextLineSize := nextLine.End - nextLine.Begin

		if cursorCol > nextLineSize {
			cursorCol = nextLineSize
		}
		e.cursor = nextLine.Begin + cursorCol
	}
}
