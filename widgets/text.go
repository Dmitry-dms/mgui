package widgets

import (
	"github.com/Dmitry-dms/mgui/fonts"
	"github.com/Dmitry-dms/mgui/styles"
)

type Text struct {
	baseWidget
	Message string
	// SourceMessage is the caller's string before wrapping. TextEX uses it to
	// avoid re-wrapping already-laid-out multiline text every frame.
	SourceMessage string
	CurrentColor  [4]float32
	Chars         []fonts.CombinedCharInfo // Slice of all chars. It calculates only when Message changes. Is used in draw package.
	Flag          TextFlag
	Lines         []fonts.TextLine // Lines of text, each Line contains its own Chars. Used when user selects texts.

	Size    int
	Padding int
	Scale   float32
	Font    *fonts.Font

	StartInd, StartLine int
	EndInd, EndLine     int

	//MultiLineTextInput
	LastWidth             float32
	CursorInd, CursorLine int

	// Runs caches the glyph geometry grouped by font. Text that mixes a font
	// with its fallbacks needs one draw batch per atlas.
	Runs []TextRun

	Editor *Editor
}

// TextRun is glyph geometry that shares one font atlas.
type TextRun struct {
	Font     *fonts.Font
	Vertices []float32
	Indices  []int32
}

type TextFlag uint

const (
	Selectable TextFlag = 1 << iota
	SplitWords
	SplitChars
	FitContent
	Editable
	Default

	// Ellipsis truncates single-line text to the widget width with "…".
	Ellipsis

	// MultiLineTextInput flags
	MultiLine
)

func NewText(id, text string, x, y float32, font *fonts.Font, style *styles.Style, flag TextFlag) *Text {
	t := Text{
		Message: text,
		baseWidget: baseWidget{
			id:              id,
			BackgroundColor: style.TransparentColor,
		},
		CurrentColor: style.TextColor,
		Size:         style.TextSize,
		Padding:      style.TextPadding,
		Scale:        1,
		Font:         font,
		Flag:         flag,
		Editor:       NewEditor(font, 1),
	}
	t.Editor.InsertText(text)
	t.SetWH(t.Editor.TextWidth, t.Editor.TextHeight)
	t.boundingBox = [4]float32{x, y, t.Editor.TextWidth, t.Editor.TextHeight + float32(style.TextPadding)}
	t.SourceMessage = text
	return &t
}

// SetFont switches the layout font and re-flows the current message.
func (t *Text) SetFont(f *fonts.Font) {
	if f == nil || t.Font == f {
		return
	}
	t.Font = f
	t.Editor.SetFont(f)
	width, height := t.Editor.ReplaceBuffer(t.Message)
	t.SetWH(width, height)
	t.ToggleUpdate()
}

func (t *Text) UpdatePosition(pos [4]float32) {
	t.updatePosition(pos)
}

func (t *Text) SetWH(width, height float32) {
	t.boundingBox[2] = width
	t.boundingBox[3] = height //+ float32(t.AllPadding)
}
func (t *Text) SetTextColor(clr [4]float32) {
	if clr == t.CurrentColor {
		return
	}
	t.Updated = true
	t.CurrentColor = clr
}
func (t *Text) SetBackGroundColor(clr [4]float32) {
	if clr == t.BackgroundColor {
		return
	}
	t.BackgroundColor = clr
}

func (t *Text) BoundingBox() [4]float32 {
	return t.boundingBox
}
func (t *Text) GetBackgroundColor() [4]float32 {
	return t.BackgroundColor
}
func (t *Text) Color() [4]float32 {
	return t.CurrentColor
}
func (t *Text) Id() string {
	return t.id
}

func (t *Text) Height() float32 {
	return t.height()
}
func (t *Text) Visible() bool {
	return true
}
func (t *Text) Width() float32 {
	return t.width()
}
