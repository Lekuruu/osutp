package straingraphs

import (
	"image"
	"image/color"

	"golang.org/x/image/font"
)

// i was really desperate to get a similar font style ...

var bitmapGlyphs = map[rune][]string{
	'0': {
		".##.",
		"#..#",
		"#..#",
		"#..#",
		".##.",
	},
	'1': {
		"#.",
		"##",
		".#",
		".#",
		".#",
	},
	'2': {
		"###.",
		"...#",
		".##.",
		"#...",
		"####",
	},
	'3': {
		"###.",
		"...#",
		"###.",
		"...#",
		"###.",
	},
	'4': {
		"#..#",
		"#..#",
		"####",
		"...#",
		"...#",
	},
	'5': {
		"####",
		"#...",
		"###.",
		"...#",
		"###.",
	},
	'6': {
		".###",
		"#...",
		"###.",
		"#..#",
		".##.",
	},
	'7': {
		"####",
		"...#",
		"..#.",
		".#..",
		"#...",
	},
	'8': {
		".##.",
		"#..#",
		".##.",
		"#..#",
		".##.",
	},
	'9': {
		".##.",
		"#..#",
		".###",
		"...#",
		"###.",
	},
	':': {
		".",
		"#",
		".",
		"#",
		".",
	},
	'.': {
		".",
		".",
		".",
		".",
		"#",
	},
	'-': {
		"....",
		"....",
		"####",
		"....",
		"....",
	},
}

const bitmapFontHeight = 5

func drawBitmapLabel(img *image.RGBA, text string, c color.RGBA, x, baseline int) {
	cursor := x
	top := baseline - bitmapFontHeight + 1

	for _, r := range text {
		glyph, ok := bitmapGlyphs[r]
		if !ok {
			continue
		}
		if cursor > x {
			cursor++
		}
		drawBitmapGlyph(img, glyph, c, cursor, top)
		cursor += len(glyph[0])
	}
}

func drawBitmapGlyph(img *image.RGBA, glyph []string, c color.RGBA, x, y int) {
	for row, line := range glyph {
		for col, pixel := range line {
			if pixel != '#' {
				continue
			}
			point := image.Point{X: x + col, Y: y + row}
			if point.In(img.Bounds()) {
				blend(img, point.X, point.Y, c)
			}
		}
	}
}

func measureLabel(face font.Face, text string) int {
	if face != nil {
		return font.MeasureString(face, text).Ceil()
	}

	width := 0
	for _, r := range text {
		glyph, ok := bitmapGlyphs[r]
		if !ok {
			continue
		}
		if width > 0 {
			width++
		}
		width += len(glyph[0])
	}
	return width
}
