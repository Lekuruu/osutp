package straingraphs

import (
	"image/color"

	osu "github.com/Lekuruu/osutp/pkg/osu"
	"github.com/Lekuruu/osutp/pkg/tp"
	"golang.org/x/image/font"
)

const (
	defaultWidth  = 780
	defaultHeight = 120

	defaultPlotLeft   = 25
	defaultPlotRight  = 725
	defaultPlotTop    = 30
	defaultPlotBottom = 99

	speedDecayBase     = 0.3
	aimDecayBase       = 0.15
	breakGapThreshold  = 1.0
	breakDecayStep     = 0.1
	breakDecayDuration = 2.0
	breakTailPadding   = 0.05
)

var (
	axisColor       = color.RGBA{R: 70, G: 70, B: 70, A: 255}
	speedLineColor  = color.RGBA{R: 220, G: 220, B: 0, A: 255}
	aimLineColor    = color.RGBA{R: 150, G: 150, B: 255, A: 255}
	speedGuideColor = color.RGBA{R: 155, G: 155, B: 0, A: 215}
	aimGuideColor   = color.RGBA{R: 50, G: 50, B: 255, A: 155}
	timeLabelColor  = color.RGBA{R: 0, G: 0, B: 40, A: 255}
)

// Point is one strain sample positioned on the beatmap timeline.
type Point struct {
	Time  float64
	Value float64
}

// Data contains the calculated factors used to render a straingraph.
type Data struct {
	Speed       []Point
	Aim         []Point
	MaxSpeed    float64
	MaxAim      float64
	Duration    float64
	TimeRate    float64
	ObjectCount int
}

// Options controls straingraph rendering.
type Options struct {
	Width      int
	Height     int
	PlotLeft   int
	PlotRight  int
	PlotTop    int
	PlotBottom int
	FontFace   font.Face
}

// Option applies changes to Options.
type Option func(*Options)

// WithSize changes the output PNG dimensions while keeping the original
// osu!tp plot proportions unless explicit plot bounds are also supplied.
func WithSize(width, height int) Option {
	return func(options *Options) {
		options.Width = width
		options.Height = height
		if options.PlotLeft == defaultPlotLeft && options.PlotRight == defaultPlotRight {
			options.PlotRight = width - (defaultWidth - defaultPlotRight)
		}
		if options.PlotTop == defaultPlotTop && options.PlotBottom == defaultPlotBottom {
			options.PlotBottom = height - (defaultHeight - defaultPlotBottom)
		}
	}
}

// WithPlotBounds changes the graph viewport inside the image.
func WithPlotBounds(left, top, right, bottom int) Option {
	return func(options *Options) {
		options.PlotLeft = left
		options.PlotTop = top
		options.PlotRight = right
		options.PlotBottom = bottom
	}
}

// WithFontFace changes the font used for labels.
func WithFontFace(face font.Face) Option {
	return func(options *Options) {
		options.FontFace = face
	}
}

// Calculate builds the speed and aim factor timeline used by the renderer.
func Calculate(beatmap *osu.Beatmap, mods uint32) (*Data, error) {
	strainData, err := tp.CalculateStrainData(beatmap, mods)
	if err != nil {
		return nil, err
	}

	data := &Data{
		Speed:       make([]Point, 0, len(strainData.Points)),
		Aim:         make([]Point, 0, len(strainData.Points)),
		MaxSpeed:    strainData.MaxSpeed,
		MaxAim:      strainData.MaxAim,
		Duration:    strainData.Duration,
		TimeRate:    strainData.TimeRate,
		ObjectCount: strainData.ObjectCount,
	}

	for _, point := range strainData.Points {
		data.Speed = appendStrainPoint(data.Speed, Point{Time: point.Time, Value: point.Speed}, speedDecayBase)
		data.Aim = appendStrainPoint(data.Aim, Point{Time: point.Time, Value: point.Aim}, aimDecayBase)
	}

	return data, nil
}

func defaultOptions() Options {
	return Options{
		Width:      defaultWidth,
		Height:     defaultHeight,
		PlotLeft:   defaultPlotLeft,
		PlotRight:  defaultPlotRight,
		PlotTop:    defaultPlotTop,
		PlotBottom: defaultPlotBottom,
	}
}
