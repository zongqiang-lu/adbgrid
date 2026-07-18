package coord

// PercentToAbsolute converts percentage coordinates (0-100) to pixel coordinates.
func PercentToAbsolute(xPct, yPct float64, width, height int) (int, int) {
	if width <= 0 || height <= 0 {
		return 0, 0
	}
	x := int(float64(width) * xPct / 100.0)
	y := int(float64(height) * yPct / 100.0)
	if x >= width {
		x = width - 1
	}
	if y >= height {
		y = height - 1
	}
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	return x, y
}

// AbsoluteToPercent converts pixel coordinates to percentage coordinates (0-100).
func AbsoluteToPercent(x, y int, width, height int) (float64, float64) {
	if width <= 0 || height <= 0 {
		return 0, 0
	}
	xPct := float64(x) * 100.0 / float64(width)
	yPct := float64(y) * 100.0 / float64(height)
	if xPct > 100 {
		xPct = 100
	}
	if yPct > 100 {
		yPct = 100
	}
	if xPct < 0 {
		xPct = 0
	}
	if yPct < 0 {
		yPct = 0
	}
	return xPct, yPct
}

// ClampFloat clamps a float64 value between min and max.
func ClampFloat(v, min, max float64) float64 {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

// ClampInt clamps an int value between min and max.
func ClampInt(v, min, max int) int {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}
