package fonts

import (
	"encoding/json"
	"fmt"
	"github.com/Dmitry-dms/mgui/render"
	"github.com/Dmitry-dms/mgui/utils"
	"golang.org/x/image/font/gofont/goregular"
	"image"
	"image/color"
	"image/draw"
	"io"
	// "image/png"
	"io/ioutil"
	// "os"

	"log"

	"golang.org/x/image/font"
	"golang.org/x/text/encoding/charmap"

	// "golang.org/x/image/font/gofont/goitalic"

	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

type Font struct {
	Filepath  string
	FontSize  int
	CharMap   map[int]*CharInfo
	CharSlice []*CharInfo
	Texture   render.Texture
	Face      font.Face
	Image     *image.RGBA
	Type      string

	// MSDF metadata (from the atlas JSON).
	DistanceRange float32
	AtlasEmSize   float32
}

func NewFont(filepath string, fontSize int, dpi float32, from, to int) *Font {
	return NewFontWithRunes(filepath, fontSize, dpi, windows1251Runes(from, to))
}

// NewFontWithRunes builds a bitmap atlas for an explicit set of runes.
func NewFontWithRunes(filepath string, fontSize int, dpi float32, runes []rune) *Font {
	f := &Font{
		Filepath: filepath,
		FontSize: fontSize,
		CharMap:  make(map[int]*CharInfo, len(runes)),
	}
	ttfBytes, err := ioutil.ReadFile(f.Filepath)
	if err != nil {
		panic(err)
	}
	f.Image = f.generateBitmap(ttfBytes, dpi, runes)
	return f
}

func NewEmpty(dpi float32, fontSize, from, to int) *Font {
	return NewEmptyWithRunes(dpi, fontSize, windows1251Runes(from, to))
}

// NewEmptyWithRunes is NewFontWithRunes using the built-in Go font.
func NewEmptyWithRunes(dpi float32, fontSize int, runes []rune) *Font {
	f := &Font{
		FontSize: fontSize,
		CharMap:  make(map[int]*CharInfo, len(runes)),
	}
	f.Image = f.generateBitmap(goregular.TTF, dpi, runes)
	return f
}

func windows1251Runes(from, to int) []rune {
	cp := charmap.Windows1251
	runes := make([]rune, 0, to-from)
	for i := from; i < to; i++ {
		runes = append(runes, cp.DecodeByte(byte(i)))
	}
	return runes
}

// DefaultRunes returns a compact Unicode set: printable ASCII, Latin-1,
// Cyrillic and common typographic punctuation.
func DefaultRunes() []rune {
	runes := make([]rune, 0, 512)
	for r := rune(0x20); r <= 0x7e; r++ {
		runes = append(runes, r)
	}
	for r := rune(0xa0); r <= 0xff; r++ {
		runes = append(runes, r)
	}
	for r := rune(0x0400); r <= 0x04ff; r++ {
		runes = append(runes, r)
	}
	runes = append(runes, '«', '»', '„', '“', '”', '‘', '’', '–', '—', '…', '№')
	return runes
}

// TODO(@Dmitry-dms): Is ptrToStruct can map to JSON? add a check method via reflecton
func (f *Font) ReadInfoJson(filepath io.Reader, ptrToStruct any) error {
	//fil, err := os.OpenFile(filepath, os.O_RDONLY, 0664)
	//if err != nil {
	//	return err
	//}
	//defer fil.Close()

	dec := json.NewDecoder(filepath)
	err := dec.Decode(&ptrToStruct)
	if err != nil {
		return err
	}

	return nil
}

var AtlasWidth = 1024

func (f *Font) XHeight() float32 {
	c := f.GetCharacter('X')
	return float32(c.Height)
}
func (f *Font) XCharAdvance() float32 {
	c := f.GetCharacter('X')
	if c == nil {
		return 0
	}
	return float32(c.Advance)
}

// ScreenPxRange returns the MSDF screen-space range for the current font size.
// It is 0 when the font has no MSDF metadata.
func (f *Font) ScreenPxRange() float32 {
	if f.DistanceRange <= 0 || f.AtlasEmSize <= 0 {
		return 0
	}
	return f.DistanceRange * float32(f.FontSize) / f.AtlasEmSize
}

// Measure returns the width and height of text in pixels at the font's size.
// An empty string measures as zero. Lines are separated by '\n'.
func (f *Font) Measure(text string) (width, height float32) {
	if text == "" {
		return 0, 0
	}

	lineHeight := float32(f.FontSize)
	if lineHeight <= 0 {
		lineHeight = float32(f.XHeight())
	}

	lines := 1
	var lineWidth float32
	for _, r := range text {
		if r == '\n' {
			if lineWidth > width {
				width = lineWidth
			}
			lineWidth = 0
			lines++
			continue
		}
		c := f.GetCharacter(r)
		if c == nil {
			continue
		}
		lineWidth += float32(c.Advance)
	}
	if lineWidth > width {
		width = lineWidth
	}
	return width, float32(lines) * lineHeight
}

type CombinedCharInfo struct {
	Char  CharInfo
	Pos   utils.Vec2
	Width float32
}

type TextLine struct {
	Text                          []CombinedCharInfo
	StartX, Height, StartY, Width float32
	Msg                           string
}

type Text struct {
	Data          string
	Lines         []TextLine
	Width, Height float32
}

// CalculateTextBounds is only optimized when you draw text top to down.
// TODO: Create font interface and add it to mGUI
//func (f *Font) CalculateTextBounds(text string, scale float32) (width, height float32, lines []TextLine, chars []CombinedCharInfo) {
//	prevR := rune(-1)
//
//	fontSize := f.XHeight() + 2
//	height = scale * float32(fontSize)
//	tmp := []rune(text)
//	lines = make([]TextLine, 0)
//	chars = make([]CombinedCharInfo, len(tmp))
//
//	var maxDescend, baseline, maxWidth float32
//	linesCounter := 1
//	baseline = scale * fontSize
//	var dx float32 = 0
//	currentLine := TextLine{}
//	currentLine.Text = []CombinedCharInfo{}
//	currentLine.StartX = dx
//	currentLine.StartY = 0
//	currentLine.Height = float32(f.Face.Metrics().Height.Ceil())
//	currentLine.Width = 0
//	var charInfo CombinedCharInfo
//	for i, r := range tmp {
//		info := f.GetCharacter(r)
//		if info.Width == 0 {
//			//fmt.Println("unknown char")
//			continue
//		}
//		if prevR >= 0 {
//			kern := f.Face.Kern(prevR, r).Ceil()
//			dx += float32(kern)
//		}
//		if r != ' ' {
//			dx += float32(info.LeftBearing)
//		}
//		if r == '\n' {
//			linesCounter++
//			lines = append(lines, currentLine)
//			dx = 0
//			currentLine.StartY = baseline
//
//			baseline += fontSize + maxDescend
//			height += fontSize + maxDescend
//
//			currentLine.Text = []CombinedCharInfo{}
//			currentLine.StartX = 0
//			currentLine.Width = 0
//			currentLine.Msg = ""
//			prevR = rune(-1)
//			continue
//		}
//		xPos := dx
//		yPos := baseline
//		if info.Descend != 0 {
//			d := float32(info.Descend) * scale
//			yPos += d
//			if d > maxDescend {
//				maxDescend = d
//			}
//		}
//
//		if info.Rune == ' ' {
//			charInfo = CombinedCharInfo{
//				Char:  *info,
//				Pos:   utils.Vec2{X: xPos, Y: yPos},
//				Width: float32(info.Width),
//			}
//		} else {
//			charInfo = CombinedCharInfo{
//				Char:  *info,
//				Pos:   utils.Vec2{X: xPos, Y: yPos},
//				Width: float32(info.LeftBearing + info.Width + info.RightBearing),
//			}
//		}
//		chars[i] = charInfo
//		currentLine.Text = append(currentLine.Text, charInfo)
//		currentLine.Msg += string(r)
//
//		dx += float32(info.Width) * scale
//		if r != ' ' {
//			dx += float32(info.RightBearing)
//		}
//
//		prevR = r
//		width = dx
//		currentLine.Width = width
//		if linesCounter > 1 {
//			if width > maxWidth {
//				maxWidth = width
//			}
//		} else {
//			maxWidth = width
//		}
//	}
//	lines = append(lines, currentLine)
//	height += maxDescend
//	width = maxWidth
//	return
//}

func (f *Font) generateBitmap(fontBytes []byte, dpi float32, letters []rune) *image.RGBA {
	f.CharSlice = make([]*CharInfo, len(letters))
	var (
		DPI          = dpi
		startingDotX = 0
		startingDotY = 0
	)
	var face font.Face
	{

		parsed, err := opentype.Parse(fontBytes)
		if err != nil {
			log.Fatalf("Parse: %v", err)
		}
		face, err = opentype.NewFace(parsed, &opentype.FaceOptions{
			Size:    float64(f.FontSize),
			DPI:     float64(DPI),
			Hinting: font.HintingNone,
		})

		if err != nil {
			log.Fatalf("NewFace: %v", err)
		}
	}
	f.Face = face
	defer face.Close()

	dst := image.NewRGBA(image.Rect(0, 0, AtlasWidth, AtlasWidth))
	d := font.Drawer{
		Dst:  dst,
		Src:  image.White,
		Face: face,
		Dot:  fixed.P(startingDotX, startingDotY),
	}
	fontSize := d.Face.Metrics().Height
	f.FontSize = fontSize.Ceil()
	d.Dot = fixed.P(startingDotX, d.Face.Metrics().Ascent.Floor())

	dx := startingDotX
	for i, c := range letters {
		b, a, _ := d.Face.GlyphBounds(c)
		if d.Dot.X.Ceil()+a.Ceil() >= AtlasWidth {
			dx = 0
			d.Dot.X = 0
			d.Dot.Y += d.Face.Metrics().Height
		}
		dr, mask, maskp, _, ok := d.Face.Glyph(d.Dot, c)
		if !ok {
			fmt.Println("error")
			continue
		}
		ch := CharInfo{
			Rune:         c,
			SrcX:         dr.Min.X,
			SrcY:         dr.Max.Y,
			Width:        dr.Dx(),
			Height:       dr.Dy(),
			Ascend:       -b.Min.Y.Floor(),
			Descend:      b.Max.Y.Floor(),
			LeftBearing:  b.Min.X.Floor(),
			RightBearing: a.Floor() - b.Max.X.Floor(),
			TexCoords:    [2]utils.Vec2{},
			Advance:      a.Floor(),
		}
		ch.calcTexCoords(AtlasWidth, AtlasWidth)
		f.CharSlice[i] = &ch
		//printBorder(dst, dr.Min.X, dr.Max.Y, dr.Dx(), dr.Dy(), colornames.Red)
		draw.DrawMask(d.Dst, dr, d.Src, image.Point{}, mask, maskp, draw.Over)
		d.Dot.X += fixed.I(a.Ceil() + 2)
		dx += a.Ceil()
		if c == ' ' {
			ch.Width = f.FontSize / 3
			ch.RightBearing = 0
			ch.LeftBearing = 0
		}
		if c == '\u007f' {
			f.CharMap[CharNotFound] = &ch
		} else {
			f.CharMap[int(c)] = &ch
		}
	}
	return dst
}
func printBorder(m *image.RGBA, x, y, w, h int, clr color.Color) {

	for i := y; i >= y-h; i-- {
		m.Set(x, i, clr)
	}
	for i := x; i <= x+w; i++ {
		m.Set(i, y-h, clr)
	}
	for i := y; i >= y-h; i-- {
		m.Set(x+w, i, clr)
	}
	for i := x + w; x <= i; i-- {
		m.Set(i, y, clr)
	}

}
