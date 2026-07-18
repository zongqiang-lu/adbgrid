package grid

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"strconv"

	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

// Params holds all grid rendering parameters.
type Params struct {
	DensityX       float64 `json:"density_x"`      // Horizontal grid line spacing (percent)
	DensityY       float64 `json:"density_y"`      // Vertical grid line spacing (percent)
	GridOpacity    int     `json:"opacity"`        // Grid line opacity 0-100
	GridColor      string  `json:"color"`          // Grid line hex color #RRGGBB
	NumberDensity  int     `json:"number_density"` // Label every N grid lines
	NumberDecimal  int     `json:"number_decimal"` // Decimal places for coordinate values
	NumberSize     int     `json:"number_size"`    // Font size in points
	NumberColor    string  `json:"number_color"`   // Text hex color #RRGGBB
	NumberOpacity  int     `json:"number_opacity"` // Text opacity 0-100
	StrokeWidth    int     `json:"stroke_width"`   // Text outline width (pixels)
	StrokeColor    string  `json:"stroke_color"`   // Text outline hex color #RRGGBB
	ColorMode      string  `json:"color_mode"`     // "grayscale" or "color"
	AdaptiveDensity bool   `json:"-"`              // Whether to auto-calculate density
}

// Marker defines a circular marker to draw at a percentage coordinate.
type Marker struct {
	X, Y              float64 `json:"x"`                 // 0-100 percent
	RingRadius        int     `json:"ring_radius"`       // Outer ring radius in px
	RingLineWidth     int     `json:"ring_line_width"`   // Outer ring line width in px
	RingColor         string  `json:"ring_color"`        // Outer ring hex color
	DotRadius         int     `json:"dot_radius"`        // Center dot radius in px
	DotColor          string  `json:"dot_color"`         // Center dot hex color
}

// DefaultParams returns sensible default grid parameters.
func DefaultParams() Params {
	return Params{
		DensityX:      5.0,
		DensityY:      5.0,
		GridOpacity:   50,
		GridColor:     "#ff0000",
		NumberDensity: 2,
		NumberDecimal: 1,
		NumberSize:    12,
		NumberColor:   "#ff0000",
		NumberOpacity: 100,
		StrokeWidth:   1,
		StrokeColor:   "#ffffff",
		ColorMode:     "grayscale",
		AdaptiveDensity: false,
	}
}

// DefaultMarker returns sensible default marker parameters.
func DefaultMarker() Marker {
	return Marker{
		RingRadius:    12,
		RingLineWidth: 2,
		RingColor:     "#FF0000",
		DotRadius:     3,
		DotColor:      "#FF0000",
	}
}

// AdaptiveParams calculates grid density targeting ~50px spacing.
func AdaptiveParams(width, height int, params Params) (float64, float64) {
	const targetStepPx = 50.0

	dx := params.DensityX
	dy := params.DensityY

	if dx <= 0 {
		dx = math.Round(clampFloat(targetStepPx/float64(width)*100, 1.0, 12.0)*10) / 10
	}
	if dy <= 0 {
		dy = math.Round(clampFloat(targetStepPx/float64(height)*100, 1.0, 12.0)*10) / 10
	}

	return dx, dy
}

// Renderer draws a percentage-based grid overlay on images.
type Renderer struct {
	params Params
	marker *Marker
}

// NewRenderer creates a new grid renderer with the given parameters.
func NewRenderer(params Params, marker *Marker) *Renderer {
	return &Renderer{params: params, marker: marker}
}

// DrawGrid draws the percentage grid overlay on the given image.
// Returns the resulting image with grid rendered.
func (r *Renderer) DrawGrid(img image.Image) (image.Image, error) {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	if width <= 0 || height <= 0 {
		return img, nil
	}

	// Determine effective densities
	dx, dy := r.params.DensityX, r.params.DensityY
	if r.params.AdaptiveDensity || dx <= 0 || dy <= 0 {
		dx, dy = AdaptiveParams(width, height, r.params)
	}

	// Convert to RGBA for processing
	src := image.NewRGBA(bounds)
	draw.Draw(src, bounds, img, image.Point{}, draw.Src)

	// Grayscale preprocessing if requested
	if r.params.ColorMode == "grayscale" {
		gray := image.NewGray(bounds)
		draw.Draw(gray, bounds, src, image.Point{}, draw.Src)
		draw.Draw(src, bounds, gray, image.Point{}, draw.Src)
	}

	// Create transparent overlay
	overlay := image.NewRGBA(bounds)

	// Parse colors
	gridColor := parseHexColor(r.params.GridColor, r.params.GridOpacity)
	textColor := parseHexColor(r.params.NumberColor, r.params.NumberOpacity)
	strokeColor := parseHexColor(r.params.StrokeColor, 100)

	// Calculate pixel step sizes
	stepX := int(float64(width) * dx / 100.0)
	stepY := int(float64(height) * dy / 100.0)

	if stepX <= 0 || stepY <= 0 {
		return src, nil
	}

	// Draw grid lines
	drawGridLines(overlay, width, height, dx, dy, stepX, stepY, gridColor)

	// Draw coordinates
	if r.params.NumberDensity > 0 {
		drawCoordinates(overlay, width, height, dx, dy, stepX, stepY,
			r.params.NumberDensity, r.params.NumberDecimal, r.params.NumberSize,
			textColor, strokeColor, r.params.StrokeWidth)
	}

	// Draw marker
	if r.marker != nil {
		drawMarker(overlay, width, height, r.marker)
	}

	// Composite overlay onto source
	draw.Draw(src, bounds, overlay, image.Point{}, draw.Over)

	return src, nil
}

// drawGridLines draws horizontal and vertical grid lines on the overlay.
func drawGridLines(overlay *image.RGBA, width, height int, dx, dy float64, stepX, stepY int, c color.RGBA) {
	// Vertical lines
	var pct float64
	for pct = 0; pct <= 100.0+1e-9; pct += dx {
		x := int(float64(width) * pct / 100.0)
		if x >= width {
			x = width - 1
		}
		for y := 0; y < height; y++ {
			overlay.Set(x, y, c)
		}
	}
	// Ensure 100% line
	x := width - 1
	for y := 0; y < height; y++ {
		overlay.Set(x, y, c)
	}

	// Horizontal lines
	for pct = 0; pct <= 100.0+1e-9; pct += dy {
		y := int(float64(height) * pct / 100.0)
		if y >= height {
			y = height - 1
		}
		for x := 0; x < width; x++ {
			overlay.Set(x, y, c)
		}
	}
	// Ensure 100% line
	y := height - 1
	for x := 0; x < width; x++ {
		overlay.Set(x, y, c)
	}
}

// drawCoordinates draws percentage coordinate labels at grid intersections.
func drawCoordinates(overlay *image.RGBA, width, height int, dx, dy float64, stepX, stepY int,
	numberDensity, numberDecimal, numberSize int, textColor, strokeColor color.RGBA, strokeWidth int) {

	// Number font
	numFace, err := loadFontFace(float64(numberSize))
	if err != nil {
		return
	}

	// Separator font ("x") at half size
	sepSize := float64(numberSize) * 0.5
	if sepSize < 4 {
		sepSize = 4
	}
	sepFace, err := loadFontFace(sepSize)
	if err != nil {
		sepFace = numFace
	}

	coordStepX := dx * float64(numberDensity)
	coordStepY := dy * float64(numberDensity)

	for pctX := 0.0; pctX <= 100.0+1e-9; pctX += coordStepX {
		for pctY := 0.0; pctY <= 100.0+1e-9; pctY += coordStepY {
			anchorX := int(float64(width) * pctX / 100.0)
			anchorY := int(float64(height) * pctY / 100.0)

			left, sep, right := formatCoordParts(pctX, pctY, numberDecimal)
			drawCoordLabel(overlay, anchorX, anchorY, left, sep, right,
				numFace, sepFace, textColor, strokeColor, strokeWidth)
		}
	}
}

// drawCoordLabel draws a coordinate label (e.g., "50x50") centered on a grid intersection.
func drawCoordLabel(overlay *image.RGBA, anchorX, anchorY int,
	left, sep, right string,
	numFace, sepFace font.Face,
	textColor, strokeColor color.RGBA, strokeWidth int) {

	textDrawer := &font.Drawer{
		Dst:  overlay,
		Src:  &image.Uniform{textColor},
		Face: numFace,
	}
	strokeDrawer := &font.Drawer{
		Dst:  overlay,
		Src:  &image.Uniform{strokeColor},
		Face: numFace,
	}

	// Measure text
	leftAdv := textDrawer.MeasureString(left)
	rightAdv := textDrawer.MeasureString(right)

	sepDrawer := &font.Drawer{
		Dst:  overlay,
		Face: sepFace,
	}
	sepAdv := sepDrawer.MeasureString(sep)

	// Positioning:
	// - Separator "x" centered on anchor point
	// - Left number to the left of separator
	// - Right number to the right of separator
	// - Baseline 1px above anchorY (so text sits above the horizontal grid line)
	fixedAnchorX := fixed.I(anchorX)
	baseline := fixed.I(anchorY - 1)

	sepHalf := sepAdv / 2
	sepStart := fixedAnchorX - sepHalf
	leftStart := sepStart - leftAdv
	rightStart := sepStart + sepAdv

	// Draw stroke glyphs (outline)
	if strokeWidth > 0 {
		offsets := [][2]int{
			{-1, -1}, {-1, 0}, {-1, 1},
			{0, -1}, {0, 1},
			{1, -1}, {1, 0}, {1, 1},
		}
		for _, off := range offsets {
			offX := fixed.I(off[0])
			offY := fixed.I(off[1])

			// Stroke for left number
			if leftAdv > 0 {
				strokeDrawer.Dot = fixed.Point26_6{X: leftStart + offX, Y: baseline + offY}
				strokeDrawer.DrawString(left)
			}

			// Stroke for right number
			if rightAdv > 0 {
				strokeDrawer.Dot = fixed.Point26_6{X: rightStart + offX, Y: baseline + offY}
				strokeDrawer.DrawString(right)
			}

			// Stroke for separator (using separator face)
			if sepAdv > 0 {
				sepStrokeDrawer := &font.Drawer{
					Dst:  overlay,
					Src:  &image.Uniform{strokeColor},
					Face: sepFace,
				}
				sepStrokeDrawer.Dot = fixed.Point26_6{X: sepStart + offX, Y: baseline + offY}
				sepStrokeDrawer.DrawString(sep)
			}
		}
	}

	// Draw fill text
	if leftAdv > 0 {
		textDrawer.Dot = fixed.Point26_6{X: leftStart, Y: baseline}
		textDrawer.DrawString(left)
	}
	if rightAdv > 0 {
		textDrawer.Dot = fixed.Point26_6{X: rightStart, Y: baseline}
		textDrawer.DrawString(right)
	}
	if sepAdv > 0 {
		sepDrawer.Src = &image.Uniform{textColor}
		sepDrawer.Dot = fixed.Point26_6{X: sepStart, Y: baseline}
		sepDrawer.DrawString(sep)
	}
}

// drawMarker draws a ring-dot marker at the specified percentage coordinate.
func drawMarker(overlay *image.RGBA, width, height int, m *Marker) {
	cx := int(float64(width) * m.X / 100.0)
	cy := int(float64(height) * m.Y / 100.0)

	if cx < 0 || cx >= width || cy < 0 || cy >= height {
		return
	}

	ringColor := parseHexColor(m.RingColor, 100)
	dotColor := parseHexColor(m.DotColor, 100)

	ringR := m.RingRadius
	if ringR <= 0 {
		ringR = 12
	}
	ringW := m.RingLineWidth
	if ringW <= 0 {
		ringW = 2
	}
	dotR := m.DotRadius
	if dotR <= 0 {
		dotR = 3
	}

	// Draw outer ring (multi-pass to simulate line width)
	for w := 0; w < ringW; w++ {
		r := ringR - w
		if r < 0 {
			break
		}
		drawCircleOutline(overlay, cx, cy, r, ringColor)
	}

	// Draw center dot (filled circle)
	drawCircleFilled(overlay, cx, cy, dotR, dotColor)
}

// drawCircleOutline draws the outline of a circle.
func drawCircleOutline(img *image.RGBA, cx, cy, r int, c color.RGBA) {
	if r <= 0 {
		img.Set(cx, cy, c)
		return
	}

	x := r
	y := 0
	decision := 1 - x

	for x >= y {
		setPixelSafe(img, cx+x, cy+y, c)
		setPixelSafe(img, cx-x, cy+y, c)
		setPixelSafe(img, cx+x, cy-y, c)
		setPixelSafe(img, cx-x, cy-y, c)
		setPixelSafe(img, cx+y, cy+x, c)
		setPixelSafe(img, cx-y, cy+x, c)
		setPixelSafe(img, cx+y, cy-x, c)
		setPixelSafe(img, cx-y, cy-x, c)

		y++
		if decision <= 0 {
			decision += 2*y + 1
		} else {
			x--
			decision += 2*y - 2*x + 1
		}
	}
}

// drawCircleFilled draws a filled circle.
func drawCircleFilled(img *image.RGBA, cx, cy, r int, c color.RGBA) {
	if r <= 0 {
		img.Set(cx, cy, c)
		return
	}

	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			if dx*dx+dy*dy <= r*r {
				setPixelSafe(img, cx+dx, cy+dy, c)
			}
		}
	}
}

// setPixelSafe sets a pixel if the coordinates are within bounds.
func setPixelSafe(img *image.RGBA, x, y int, c color.Color) {
	b := img.Bounds()
	if x >= b.Min.X && x < b.Max.X && y >= b.Min.Y && y < b.Max.Y {
		img.Set(x, y, c)
	}
}

// formatCoordParts formats percentage coordinates into left, separator, and right parts.
func formatCoordParts(xPct, yPct float64, decimal int) (left, sep, right string) {
	sep = "x"

	xVal := roundPct(xPct, decimal)
	yVal := roundPct(yPct, decimal)

	left = formatFloat(xVal, decimal)
	right = formatFloat(yVal, decimal)
	return
}

// roundPct rounds a percentage value, handling edge cases near 100.
func roundPct(v float64, decimal int) float64 {
	if decimal <= 0 {
		return math.Round(v)
	}
	return v
}

// formatFloat formats a float with the given decimal places.
func formatFloat(v float64, decimal int) string {
	if decimal <= 0 {
		s := strconv.Itoa(int(math.Round(v)))
		return s
	}
	// Round to the specified decimal places
	pow := math.Pow(10, float64(decimal))
	v = math.Round(v*pow) / pow
	return strconv.FormatFloat(v, 'f', decimal, 64)
}

// parseHexColor converts a hex color string (#RRGGBB) and opacity (0-100) to color.RGBA.
func parseHexColor(hex string, opacity int) color.RGBA {
	if len(hex) > 0 && hex[0] == '#' {
		hex = hex[1:]
	}
	if len(hex) != 6 {
		// Fallback to red
		return color.RGBA{R: 255, A: uint8(clamp(opacity*255/100, 0, 255))}
	}

	r := hexPairToByte(hex[0:2])
	g := hexPairToByte(hex[2:4])
	b := hexPairToByte(hex[4:6])
	a := uint8(clamp(opacity*255/100, 0, 255))

	return color.RGBA{R: r, G: g, B: b, A: a}
}

// hexPairToByte converts a 2-character hex string to a byte.
func hexPairToByte(pair string) uint8 {
	var result uint8
	for i := 0; i < 2; i++ {
		var nibble uint8
		c := pair[i]
		switch {
		case c >= '0' && c <= '9':
			nibble = c - '0'
		case c >= 'a' && c <= 'f':
			nibble = c - 'a' + 10
		case c >= 'A' && c <= 'F':
			nibble = c - 'A' + 10
		default:
			return 0
		}
		if i == 0 {
			result = nibble << 4
		} else {
			result |= nibble
		}
	}
	return result
}

// clamp clamps an integer between min and max.
func clamp(v, minVal, maxVal int) int {
	if v < minVal {
		return minVal
	}
	if v > maxVal {
		return maxVal
	}
	return v
}

func clampFloat(v, minVal, maxVal float64) float64 {
	if v < minVal {
		return minVal
	}
	if v > maxVal {
		return maxVal
	}
	return v
}
