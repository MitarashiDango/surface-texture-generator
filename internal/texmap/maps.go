package texmap

import (
	"image"
	"image/png"
	"math"
	"os"

	"github.com/MitarashiDango/surface-texture-generator/internal/parallel"
	"github.com/MitarashiDango/surface-texture-generator/internal/srgb"
	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
)

type NormalFormat int

const (
	NormalOpenGL NormalFormat = iota
	NormalDirectX
)

type pixel [4]uint8

const opaque = 255

// detailAlbedoMultiplier - リニアカラースペースにおいて、Unity の Standard シェーダーが Detail Albedo に掛ける係数。
const detailAlbedoMultiplier = 4.59479380

func Albedo(channels surface.Channels) *image.NRGBA {
	return newMap(channels.Grid, func(i int) pixel {
		color := channels.Color[i]
		return pixel{to8Bit(color.R), to8Bit(color.G), to8Bit(color.B), opaque}
	})
}

func DetailAlbedo(channels surface.Channels) *image.NRGBA {
	mean := meanOf(channels.Color)
	return newMap(channels.Grid, func(i int) pixel {
		linear := channels.Color[i].Linear()
		detail := srgb.LinearRGB{
			R: detailComponent(linear.R, mean.R),
			G: detailComponent(linear.G, mean.G),
			B: detailComponent(linear.B, mean.B),
		}.SRGB()
		return pixel{to8Bit(detail.R), to8Bit(detail.G), to8Bit(detail.B), opaque}
	})
}

func meanOf(colors []srgb.RGB) srgb.LinearRGB {
	var r, g, b float64
	for _, color := range colors {
		linear := color.Linear()
		r, g, b = r+float64(linear.R), g+float64(linear.G), b+float64(linear.B)
	}
	count := float64(len(colors))
	return srgb.LinearRGB{R: float32(r / count), G: float32(g / count), B: float32(b / count)}
}

func detailComponent(linear, mean float32) float32 {
	if mean == 0 {
		return 1 / float32(detailAlbedoMultiplier)
	}
	return linear / mean / detailAlbedoMultiplier
}

func normalSlope(positive, negative, scale float32) float64 {
	// 通常の高さでは従来の画素値を保つため、単精度であふれる場合だけ倍精度で計算する。
	slope := float64((positive - negative) * scale)
	if math.IsInf(slope, 0) {
		return (float64(positive) - float64(negative)) * float64(scale)
	}
	return slope
}

func Normal(channels surface.Channels, format NormalFormat) *image.NRGBA {
	width, height := channels.Grid.Width, channels.Grid.Height
	heightMillimeters := channels.HeightMillimeters
	slopePerMillimeterU := float32(1 / (2 * channels.Grid.PixelU() * 1000))
	slopePerMillimeterV := float32(1 / (2 * channels.Grid.PixelV() * 1000))
	return newMap(channels.Grid, func(i int) pixel {
		x, row := i%width, i/width
		left, right := max(x-1, 0), min(x+1, width-1)
		if channels.Grid.TileableU {
			left, right = (x+width-1)%width, (x+1)%width
		}
		below, above := (row+height-1)%height, (row+1)%height
		slopeU := normalSlope(heightMillimeters[row*width+right], heightMillimeters[row*width+left], slopePerMillimeterU)
		slopeV := normalSlope(heightMillimeters[above*width+x], heightMillimeters[below*width+x], slopePerMillimeterV)

		length := math.Sqrt(slopeU*slopeU + slopeV*slopeV + 1)
		normalU, normalV, normalUp := -slopeU/length, -slopeV/length, 1/length
		if format == NormalDirectX {
			normalV = -normalV
		}
		return pixel{signedTo8Bit(normalU), signedTo8Bit(normalV), signedTo8Bit(normalUp), opaque}
	})
}

func MetallicSmoothness(channels surface.Channels) *image.NRGBA {
	return newMap(channels.Grid, func(i int) pixel {
		return pixel{0, 0, 0, to8Bit(channels.Smoothness[i])}
	})
}

func AO(channels surface.Channels) *image.NRGBA {
	return newMap(channels.Grid, func(i int) pixel {
		value := to8Bit(channels.AO[i])
		return pixel{value, value, value, opaque}
	})
}

func OcclusionRoughnessMetallic(channels surface.Channels) *image.NRGBA {
	return newMap(channels.Grid, func(i int) pixel {
		return pixel{to8Bit(channels.AO[i]), to8Bit(1 - channels.Smoothness[i]), 0, opaque}
	})
}

func WritePNG(path string, m *image.NRGBA, compression png.CompressionLevel) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	encoder := png.Encoder{CompressionLevel: compression}
	if err := encoder.Encode(file, m); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}

func newMap(grid surface.Grid, pixelAt func(i int) pixel) *image.NRGBA {
	m := image.NewNRGBA(image.Rect(0, 0, grid.Width, grid.Height))
	parallel.Rows(grid.Height, func(y int) {
		rowFromBottom := grid.Height - 1 - y
		for x := range grid.Width {
			p := pixelAt(rowFromBottom*grid.Width + x)
			copy(m.Pix[m.PixOffset(x, y):], p[:])
		}
	})
	return m
}

func to8Bit(value float32) uint8 {
	return uint8(min(max(math.Round(float64(value)*255), 0), 255))
}

func signedTo8Bit(component float64) uint8 {
	return to8Bit(float32((component + 1) / 2))
}
