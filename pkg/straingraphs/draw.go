package straingraphs

import (
	"image"
	"image/color"
	"math"

	"github.com/golang/freetype/raster"
	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

func drawTimeline(img *image.RGBA, duration float64, options Options) {
	if duration <= 0 {
		return
	}

	for second := 60.0; second < duration; second += 60 {
		x := xForTime(second, duration, options)
		drawVerticalLine(img, x, options.PlotBottom-2, options.PlotBottom+2, axisColor)

		label := formatTimeline(second)
		width := measureLabel(options.FontFace, label)
		drawLabel(img, options.FontFace, label, timeLabelColor, x-width/2, options.PlotBottom+9)
	}
}

func drawSeries(img *image.RGBA, series []Point, duration, maxValue float64, options Options, c color.RGBA) {
	if len(series) == 0 {
		return
	}

	var path raster.Path
	path.Start(fixedPoint(xForTimeFloat(series[0].Time, duration, options), yForValueFloat(series[0].Value, maxValue, options)))
	for _, point := range series[1:] {
		path.Add1(fixedPoint(xForTimeFloat(point.Time, duration, options), yForValueFloat(point.Value, maxValue, options)))
	}

	r := raster.NewRasterizer(options.Width, options.Height)
	r.AddStroke(path, fixed.I(1), raster.ButtCapper, raster.BevelJoiner)
	painter := raster.NewRGBAPainter(img)
	painter.SetColor(c)
	r.Rasterize(painter)
}

func drawAxis(img *image.RGBA, options Options) {
	for y := options.PlotTop - 13; y < options.PlotTop-5; y++ {
		alpha := uint8(math.Round(float64(y-(options.PlotTop-13)+1) * 255.0 / 9.0))
		blend(img, options.PlotLeft, y, color.RGBA{R: axisColor.R, G: axisColor.G, B: axisColor.B, A: alpha})
	}
	drawVerticalLine(img, options.PlotLeft, options.PlotTop-5, options.PlotBottom, axisColor)
	drawHorizontalLine(img, options.PlotLeft, options.PlotRight+9, options.PlotBottom, axisColor)
}

func xForTime(seconds, duration float64, options Options) int {
	return int(math.Round(xForTimeFloat(seconds, duration, options)))
}

func xForTimeFloat(seconds, duration float64, options Options) float64 {
	if seconds < 0 {
		seconds = 0
	}
	if seconds > duration {
		seconds = duration
	}
	width := float64(options.PlotRight - options.PlotLeft)
	return float64(options.PlotLeft) + seconds/duration*width
}

func yForValue(value, maxValue float64, options Options) int {
	return int(math.Round(yForValueFloat(value, maxValue, options)))
}

func yForValueFloat(value, maxValue float64, options Options) float64 {
	if value < 0 {
		value = 0
	}
	height := float64(options.PlotBottom - options.PlotTop)
	return float64(options.PlotBottom) - value/maxValue*height
}

func drawHorizontalLine(img *image.RGBA, x1, x2, y int, c color.RGBA) {
	if x2 < x1 {
		x1, x2 = x2, x1
	}
	for x := x1; x <= x2; x++ {
		blend(img, x, y, c)
	}
}

func drawVerticalLine(img *image.RGBA, x, y1, y2 int, c color.RGBA) {
	if y2 < y1 {
		y1, y2 = y2, y1
	}
	for y := y1; y <= y2; y++ {
		blend(img, x, y, c)
	}
}

func drawLabel(img *image.RGBA, face font.Face, text string, c color.RGBA, x, baseline int) {
	if face == nil {
		drawBitmapLabel(img, text, c, x, baseline)
		return
	}

	drawer := font.Drawer{
		Dst:  img,
		Src:  image.NewUniform(c),
		Face: face,
		Dot:  fixed.P(x, baseline),
	}
	drawer.DrawString(text)
}

func fixedPoint(x, y float64) fixed.Point26_6 {
	return fixed.Point26_6{
		X: fixed.Int26_6(math.Round(x * 64)),
		Y: fixed.Int26_6(math.Round(y * 64)),
	}
}

func blend(img *image.RGBA, x, y int, c color.RGBA) {
	if !(image.Point{X: x, Y: y}.In(img.Bounds())) || c.A == 0 {
		return
	}

	dst := img.RGBAAt(x, y)
	srcA := float64(c.A) / 255.0
	dstA := float64(dst.A) / 255.0
	outA := srcA + dstA*(1-srcA)
	if outA <= 0 {
		return
	}

	outR := (float64(c.R)*srcA + float64(dst.R)*dstA*(1-srcA)) / outA
	outG := (float64(c.G)*srcA + float64(dst.G)*dstA*(1-srcA)) / outA
	outB := (float64(c.B)*srcA + float64(dst.B)*dstA*(1-srcA)) / outA

	img.SetRGBA(x, y, color.RGBA{
		R: uint8(math.Round(outR)),
		G: uint8(math.Round(outG)),
		B: uint8(math.Round(outB)),
		A: uint8(math.Round(outA * 255)),
	})
}
