package srgb

import (
	"encoding/hex"
	"math"
)

type Color struct {
	R, G, B uint8
}

func ParseHex(text string) (Color, bool) {
	if len(text) != 7 || text[0] != '#' {
		return Color{}, false
	}
	var rgb [3]byte
	if _, err := hex.Decode(rgb[:], []byte(text[1:])); err != nil {
		return Color{}, false
	}
	return Color{R: rgb[0], G: rgb[1], B: rgb[2]}, true
}

func (c Color) RGB() RGB {
	return RGB{R: float32(c.R) / 255, G: float32(c.G) / 255, B: float32(c.B) / 255}
}

type RGB struct {
	R, G, B float32
}

func (c RGB) Add(other RGB) RGB {
	return RGB{R: c.R + other.R, G: c.G + other.G, B: c.B + other.B}
}

func (c RGB) Scale(factor float32) RGB {
	return RGB{R: c.R * factor, G: c.G * factor, B: c.B * factor}
}

func (c RGB) Lerp(target RGB, ratio float32) RGB {
	return RGB{
		R: c.R + (target.R-c.R)*ratio,
		G: c.G + (target.G-c.G)*ratio,
		B: c.B + (target.B-c.B)*ratio,
	}
}

func (c RGB) Linear() LinearRGB {
	return LinearRGB{R: toLinear(c.R), G: toLinear(c.G), B: toLinear(c.B)}
}

type LinearRGB struct {
	R, G, B float32
}

func (c LinearRGB) Add(other LinearRGB) LinearRGB {
	return LinearRGB{R: c.R + other.R, G: c.G + other.G, B: c.B + other.B}
}

func (c LinearRGB) Scale(factor float32) LinearRGB {
	return LinearRGB{R: c.R * factor, G: c.G * factor, B: c.B * factor}
}

func (c LinearRGB) SRGB() RGB {
	return RGB{R: fromLinear(c.R), G: fromLinear(c.G), B: fromLinear(c.B)}
}

func toLinear(encoded float32) float32 {
	value := float64(min(max(encoded, 0), 1))
	if value <= 0.04045 {
		return float32(value / 12.92)
	}
	return float32(math.Pow((value+0.055)/1.055, 2.4))
}

func fromLinear(linear float32) float32 {
	value := float64(min(max(linear, 0), 1))
	if value <= 0.0031308 {
		return float32(value * 12.92)
	}
	return float32(1.055*math.Pow(value, 1/2.4) - 0.055)
}
