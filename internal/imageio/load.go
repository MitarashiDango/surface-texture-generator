package imageio

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg"
	_ "image/png"
	"os"

	"github.com/MitarashiDango/surface-texture-generator/internal/parallel"
)

// Raster - 行 0 は画像の下端 (V = 0 の側)。
type Raster struct {
	Width, Height int
	Values        []float32
}

type ColorRaster struct {
	R, G, B Raster
}

type LoadFailure struct {
	ConfigPath string
	Cause      error
}

type Files struct {
	decoded map[string]image.Image
}

func NewFiles() *Files {
	return &Files{decoded: map[string]image.Image{}}
}

func (f *Files) Scalar(ref Ref) (Raster, *LoadFailure) {
	img, failure := f.image(ref.File)
	if failure != nil {
		return Raster{}, failure
	}
	raster := newRaster(img)
	eachPixel(img, func(index int, p pixel) {
		value := p.value(ref.Channel)
		if ref.Invert {
			value = 1 - value
		}
		raster.Values[index] = value
	})
	return raster, nil
}

func (f *Files) Color(file File) (ColorRaster, *LoadFailure) {
	img, failure := f.image(file)
	if failure != nil {
		return ColorRaster{}, failure
	}
	raster := ColorRaster{R: newRaster(img), G: newRaster(img), B: newRaster(img)}
	eachPixel(img, func(index int, p pixel) {
		raster.R.Values[index], raster.G.Values[index], raster.B.Values[index] = p.r, p.g, p.b
	})
	return raster, nil
}

func (f *Files) image(file File) (image.Image, *LoadFailure) {
	if img, ok := f.decoded[file.Path]; ok {
		return img, nil
	}
	img, err := decode(file.Path)
	if err != nil {
		return nil, &LoadFailure{ConfigPath: file.ConfigPath, Cause: err}
	}
	f.decoded[file.Path] = img
	return img, nil
}

func decode(path string) (image.Image, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if errors.Is(err, image.ErrFormat) {
		img, err = decodeTGA(data)
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return img, nil
}

func newRaster(img image.Image) Raster {
	width, height := img.Bounds().Dx(), img.Bounds().Dy()
	return Raster{Width: width, Height: height, Values: make([]float32, width*height)}
}

func eachPixel(img image.Image, visit func(index int, p pixel)) {
	bounds := img.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	parallel.Rows(height, func(row int) {
		y := bounds.Max.Y - 1 - row
		for x := range width {
			visit(row*width+x, pixelOf(img.At(bounds.Min.X+x, y)))
		}
	})
}

type pixel struct {
	r, g, b, a float32
}

// pixelOf - アルファを持つ画像の色 (NRGBA、NRGBA64) は、color.Color の RGBA メソッドを使わずに読む。
// RGBA メソッドはアルファを乗算した値を返すため、アルファが 0 の画素では RGB の値が失われる。
func pixelOf(c color.Color) pixel {
	const max8Bit, max16Bit = 0xFF, 0xFFFF
	switch c := c.(type) {
	case color.NRGBA:
		return pixel{float32(c.R) / max8Bit, float32(c.G) / max8Bit, float32(c.B) / max8Bit, float32(c.A) / max8Bit}
	case color.NRGBA64:
		return pixel{float32(c.R) / max16Bit, float32(c.G) / max16Bit, float32(c.B) / max16Bit, float32(c.A) / max16Bit}
	}
	r, g, b, a := c.RGBA()
	return pixel{float32(r) / max16Bit, float32(g) / max16Bit, float32(b) / max16Bit, float32(a) / max16Bit}
}

func (p pixel) value(channel Channel) float32 {
	switch channel {
	case ChannelR:
		return p.r
	case ChannelG:
		return p.g
	case ChannelB:
		return p.b
	case ChannelA:
		return p.a
	}
	return Luminance(p.r, p.g, p.b)
}

func Luminance(r, g, b float32) float32 {
	return 0.299*r + 0.587*g + 0.114*b
}
