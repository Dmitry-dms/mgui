package styles

type Style struct {

	//misc
	TransparentColor [4]float32

	// widget space
	Margin                float32
	AllPadding            float32
	TopMargin, BotMargin  float32
	LeftMargin            float32
	WidgSpaceDividerColor [4]float32

	//btn
	BtnColor        [4]float32
	BtnHoveredColor [4]float32
	BtnActiveColor  [4]float32

	//tab
	TabBtnColor       [4]float32
	TabBtnActiveColor [4]float32

	//text
	TextColor   [4]float32
	TextSize    int
	TextPadding int
	// FontScale is deprecated: atlases are rasterized at the target size.
	FontScale float32

	// Font roles. Families are resolved by UiContext's fonts.Manager.
	FontFamily      string
	MonoFontFamily  string
	FontSize        int
	MonoFontSize    int
	HeadingFontSize int
	HeadingFontBold bool

	// ControlPadding is the inner padding of buttons and single-line fields.
	// Control heights are derived from the font line height plus Top+Bottom.
	ControlPadding Padding
	// VerticalSpacing is the gap between stacked widgets and rows.
	VerticalSpacing float32

	//slider
	SliderColor    [4]float32
	SliderBtnColor [4]float32
	SliderHeight   float32
	SliderBtnWidth float32

	Padding Padding
}

type Padding struct {
	Left, Top, Right, Bottom float32
}

func (p Padding) WidthSum() float32 {
	return p.Left + p.Right
}
func (p Padding) HeightSum() float32 {
	return p.Top + p.Bottom
}

var (
	DefaultStyle = Style{
		TransparentColor: [4]float32{0, 0, 0, 0},
		Margin:           10,
		AllPadding:       10,
		TopMargin:        10,
		BotMargin:        10,
		LeftMargin:       10,
		BtnColor:         [4]float32{52, 59, 72, 1},
		BtnHoveredColor:  [4]float32{70, 80, 97, 1},
		BtnActiveColor:   [4]float32{58, 118, 186, 1},
		TextColor:        [4]float32{221, 228, 238, 1},
		TextSize:         20,
		//TextPadding:      10,
		FontFamily:      "sans",
		MonoFontFamily:  "mono",
		FontSize:        16,
		MonoFontSize:    16,
		HeadingFontSize: 20,
		HeadingFontBold: true,
		ControlPadding: Padding{
			Left:   10,
			Top:    3,
			Right:  10,
			Bottom: 3,
		},
		VerticalSpacing:       4,
		SliderColor:           [4]float32{231, 240, 162, 0.8},
		SliderBtnColor:        [4]float32{0, 0, 0, 1},
		SliderHeight:          10,
		SliderBtnWidth:        20,
		FontScale:             1,
		TabBtnColor:           [4]float32{52, 59, 72, 1},
		TabBtnActiveColor:     [4]float32{58, 118, 186, 1},
		WidgSpaceDividerColor: [4]float32{70, 70, 79, 1},
		Padding: Padding{
			Left:   10,
			Top:    10,
			Right:  10,
			Bottom: 10,
		},
	}
)
