package straingraphs

import (
	"image"
	"image/png"
	"io"
	"math"

	osu "github.com/Lekuruu/osutp/pkg/osu"
)

// Render calculates and draws a straingraph for a beatmap.
func Render(beatmap *osu.Beatmap, mods uint32, opts ...Option) (*image.RGBA, error) {
	data, err := Calculate(beatmap, mods)
	if err != nil {
		return nil, err
	}
	return RenderData(data, opts...), nil
}

// EncodePNG writes a rendered straingraph as PNG.
func EncodePNG(w io.Writer, beatmap *osu.Beatmap, mods uint32, opts ...Option) error {
	img, err := Render(beatmap, mods, opts...)
	if err != nil {
		return err
	}
	return png.Encode(w, img)
}

// RenderData draws pre-calculated straingraph data.
func RenderData(data *Data, opts ...Option) *image.RGBA {
	options := defaultOptions()
	for _, opt := range opts {
		opt(&options)
	}
	img := image.NewRGBA(image.Rect(0, 0, options.Width, options.Height))
	if data == nil {
		data = &Data{Duration: 1}
	}
	maxValue := math.Max(data.MaxSpeed, data.MaxAim)
	if maxValue <= 0 {
		maxValue = 1
	}

	speedY := yForValue(data.MaxSpeed, maxValue, options)
	aimY := yForValue(data.MaxAim, maxValue, options)

	drawHorizontalLine(img, options.PlotLeft+1, options.PlotRight, speedY, speedGuideColor)
	drawHorizontalLine(img, options.PlotLeft+1, options.PlotRight, aimY, aimGuideColor)
	drawAxis(img, options)
	drawTimeline(img, data.Duration, options)
	drawSeries(img, data.Aim, data.Duration, maxValue, options, aimLineColor)
	drawSeries(img, data.Speed, data.Duration, maxValue, options, speedLineColor)

	drawLabel(img, options.FontFace, formatFactor(data.MaxSpeed), speedGuideColor, options.PlotRight+5, speedY+3)
	drawLabel(img, options.FontFace, formatFactor(data.MaxAim), aimGuideColor, options.PlotRight+5, aimY+3)

	return img
}
