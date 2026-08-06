package banners

import (
	"os"
	"time"

	"github.com/Lekuruu/osutp/internal/caching"
	"github.com/golang/freetype/truetype"
	"golang.org/x/image/font"
)

var TahomaFontPath = "../web/static/fonts/tahoma.ttf"
var TahomaBoldFontPath = "../web/static/fonts/tahoma-bold.ttf"

var fontCache = caching.New[string, *truetype.Font](time.Hour)

func LoadDefaultFont(size float64) (font.Face, error) {
	return LoadTrueTypeFont(TahomaFontPath, defaultFontOptions(size))
}

func LoadDefaultFontBold(size float64) (font.Face, error) {
	return LoadTrueTypeFont(TahomaBoldFontPath, defaultFontOptions(size))
}

func LoadTrueTypeFont(path string, options *truetype.Options) (font.Face, error) {
	fnt, err := loadParsedFont(path)
	if err != nil {
		return nil, err
	}
	return truetype.NewFace(fnt, options), nil
}

func loadParsedFont(path string) (*truetype.Font, error) {
	return fontCache.GetOrLoad(path, func() (*truetype.Font, error) {
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		return truetype.Parse(b)
	})
}

func defaultFontOptions(size float64) *truetype.Options {
	return &truetype.Options{
		Size:              size,
		DPI:               72,
		Hinting:           font.HintingFull,
		GlyphCacheEntries: 1024,
	}
}
