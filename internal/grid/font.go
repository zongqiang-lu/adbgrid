package grid

import (
	"os"
	"path/filepath"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
)

// loadFontFace loads a font with the given size (in points).
// Tries system CJK fonts first, falls back to the embedded Go font.
func loadFontFace(size float64) (font.Face, error) {
	// Try system fonts (Windows CJK-friendly)
	candidates := []string{
		filepath.Join(os.Getenv("SystemRoot"), "Fonts", "msyh.ttc"),   // Microsoft YaHei
		filepath.Join(os.Getenv("SystemRoot"), "Fonts", "msyhbd.ttc"), // Microsoft YaHei Bold
		filepath.Join(os.Getenv("SystemRoot"), "Fonts", "simhei.ttf"), // SimHei
		filepath.Join(os.Getenv("SystemRoot"), "Fonts", "arial.ttf"),  // Arial
		filepath.Join(os.Getenv("SystemRoot"), "Fonts", "Arial.ttf"),  // Arial (capital)
	}

	for _, path := range candidates {
		face, err := loadFromPath(path, size)
		if err == nil {
			return face, nil
		}
	}

	// Fall back to embedded Go font (goregular)
	f, err := opentype.Parse(goregular.TTF)
	if err != nil {
		return nil, err
	}
	return opentype.NewFace(f, &opentype.FaceOptions{
		Size:    size,
		DPI:     72,
		Hinting: font.HintingFull,
	})
}

func loadFromPath(path string, size float64) (font.Face, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	// Try parsing as a single font (TTF/OTF)
	f, err := opentype.Parse(data)
	if err == nil {
		return opentype.NewFace(f, &opentype.FaceOptions{
			Size:    size,
			DPI:     72,
			Hinting: font.HintingFull,
		})
	}

	// opentype.Parse may also handle TTC, or we try sfnt.ParseCollection
	// For simplicity, if opentype.Parse fails on TTC, we skip this font
	return nil, err
}
