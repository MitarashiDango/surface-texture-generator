package imageio_test

import (
	"testing"

	"github.com/MitarashiDango/surface-texture-generator/internal/imageio"
	"github.com/MitarashiDango/surface-texture-generator/internal/imageio/imagetest"
)

const (
	tgaColorMapped         = 1
	tgaTrueColor           = 2
	tgaGrayscale           = 3
	tgaTrueColorRunLength  = 10
	tgaGrayscaleRunLength  = 11
	tgaBottomLeftOrigin    = 0x00
	tgaEightAlphaBits      = 0x08
	tgaRightToLeft         = 0x10
	tgaTopToBottom         = 0x20
	tgaRunOf               = 0x80
	tgaLiteralsOf          = 0x00
	tgaWithoutColorMap     = 0
	tgaWithColorMap        = 1
	tgaLengthOfImageIDText = 3
)

func tgaFile(t *testing.T, imageType, width, height, bitsPerPixel, descriptor byte, pixels ...byte) string {
	t.Helper()
	header := []byte{0, tgaWithoutColorMap, imageType, 0, 0, 0, 0, 0, 0, 0, 0, 0, width, 0, height, 0, bitsPerPixel, descriptor}
	return imagetest.WriteFile(t, "image.tga", append(header, pixels...))
}

func TestTGAInTrueColorStoresBlueGreenRedFromTheBottomRow(t *testing.T) {
	path := tgaFile(t, tgaTrueColor, 2, 2, 24, tgaBottomLeftOrigin,
		0, 51, 102, 153, 204, 255,
		255, 0, 0, 0, 0, 255,
	)

	assertValues(t, "r", scalar(t, path, imageio.ChannelR), 2, 2, 0.4, 1, 0, 1)
	assertValues(t, "g", scalar(t, path, imageio.ChannelG), 2, 2, 0.2, 0.8, 0, 0)
	assertValues(t, "b", scalar(t, path, imageio.ChannelB), 2, 2, 0, 0.6, 1, 0)
	assertValues(t, "a", scalar(t, path, imageio.ChannelA), 2, 2, 1, 1, 1, 1)
}

func TestTGAWithThirtyTwoBitsCarriesTheAlpha(t *testing.T) {
	path := tgaFile(t, tgaTrueColor, 2, 1, 32, tgaEightAlphaBits,
		0, 51, 102, 153,
		255, 255, 255, 0,
	)

	assertValues(t, "r", scalar(t, path, imageio.ChannelR), 2, 1, 0.4, 1)
	assertValues(t, "a", scalar(t, path, imageio.ChannelA), 2, 1, 0.6, 0)
}

func TestTGAInGrayscale(t *testing.T) {
	path := tgaFile(t, tgaGrayscale, 3, 1, 8, tgaEightAlphaBits, 0, 51, 255)

	assertValues(t, "luminance", scalar(t, path, imageio.ChannelLuminance), 3, 1, 0, 0.2, 1)
	assertValues(t, "a", scalar(t, path, imageio.ChannelA), 3, 1, 1, 1, 1)
}

func TestTGAFollowsTheOriginInItsHeader(t *testing.T) {
	pixels := []byte{0, 51, 102, 153}
	tests := []struct {
		name       string
		descriptor byte
		want       []float32
	}{
		{"bottom left", tgaBottomLeftOrigin, []float32{0, 0.2, 0.4, 0.6}},
		{"top left", tgaTopToBottom, []float32{0.4, 0.6, 0, 0.2}},
		{"bottom right", tgaRightToLeft, []float32{0.2, 0, 0.6, 0.4}},
		{"top right", tgaTopToBottom | tgaRightToLeft, []float32{0.6, 0.4, 0.2, 0}},
	}
	for _, test := range tests {
		path := tgaFile(t, tgaGrayscale, 2, 2, 8, test.descriptor, pixels...)

		assertValues(t, test.name, scalar(t, path, imageio.ChannelLuminance), 2, 2, test.want...)
	}
}

func TestTGASkipsTheImageIDBeforeThePixels(t *testing.T) {
	header := []byte{tgaLengthOfImageIDText, tgaWithoutColorMap, tgaGrayscale, 0, 0, 0, 0, 0, 0, 0, 0, 0, 2, 0, 1, 0, 8, 0}
	path := imagetest.WriteFile(t, "image.tga", append(header, 'a', 'b', 'c', 51, 102))

	assertValues(t, "luminance", scalar(t, path, imageio.ChannelLuminance), 2, 1, 0.2, 0.4)
}

func TestTGAWithRunLengthEncodingRepeatsRunsAndCopiesLiterals(t *testing.T) {
	grayscale := tgaFile(t, tgaGrayscaleRunLength, 3, 2, 8, tgaBottomLeftOrigin,
		tgaRunOf|(4-1), 51,
		tgaLiteralsOf|(2-1), 102, 255,
	)
	trueColor := tgaFile(t, tgaTrueColorRunLength, 3, 1, 24, tgaBottomLeftOrigin,
		tgaLiteralsOf|(1-1), 0, 0, 255,
		tgaRunOf|(2-1), 0, 51, 0,
	)

	assertValues(t, "grayscale", scalar(t, grayscale, imageio.ChannelLuminance), 3, 2, 0.2, 0.2, 0.2, 0.2, 0.4, 1)
	assertValues(t, "red", scalar(t, trueColor, imageio.ChannelR), 3, 1, 1, 0, 0)
	assertValues(t, "green", scalar(t, trueColor, imageio.ChannelG), 3, 1, 0, 0.2, 0.2)
}

func TestTGAThatCannotBeReadFails(t *testing.T) {
	colorMapped := []byte{0, tgaWithColorMap, tgaColorMapped, 0, 0, 2, 0, 24, 0, 0, 0, 0, 1, 0, 1, 0, 8, 0, 0, 0, 0, 255, 255, 255, 1}
	trueColorWithColorMap := []byte{0, tgaWithColorMap, tgaTrueColor, 0, 0, 1, 0, 24, 0, 0, 0, 0, 1, 0, 1, 0, 24, 0, 255, 255, 255, 0, 0, 0}
	tests := []struct {
		name string
		path string
	}{
		{"color-mapped", imagetest.WriteFile(t, "image.tga", colorMapped)},
		{"true color with a color map", imagetest.WriteFile(t, "image.tga", trueColorWithColorMap)},
		{"sixteen bits per pixel", tgaFile(t, tgaTrueColor, 1, 1, 16, tgaBottomLeftOrigin, 0, 0)},
		{"grayscale with sixteen bits per pixel", tgaFile(t, tgaGrayscale, 1, 1, 16, tgaEightAlphaBits, 0, 0)},
		{"no pixels", tgaFile(t, tgaGrayscale, 0, 1, 8, tgaBottomLeftOrigin)},
		{"pixels cut off", tgaFile(t, tgaTrueColor, 2, 1, 24, tgaBottomLeftOrigin, 0, 0, 0, 255, 255)},
		{"run cut off before its color", tgaFile(t, tgaTrueColorRunLength, 2, 1, 24, tgaBottomLeftOrigin, tgaRunOf|(2-1), 0, 0)},
		{"literals cut off", tgaFile(t, tgaGrayscaleRunLength, 4, 1, 8, tgaBottomLeftOrigin, tgaLiteralsOf|(4-1), 0, 0)},
		{"packets end before the last pixel", tgaFile(t, tgaGrayscaleRunLength, 4, 1, 8, tgaBottomLeftOrigin, tgaRunOf|(3-1), 0)},
		{"image ID cut off", imagetest.WriteFile(t, "image.tga", []byte{200, tgaWithoutColorMap, tgaGrayscale, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 1, 0, 8, 0, 51})},
	}
	for _, test := range tests {
		_, failure := imageio.NewFiles().Scalar(imageio.Ref{File: imageio.File{Path: test.path}, Channel: imageio.ChannelLuminance})

		if failure == nil {
			t.Errorf("%s: loading succeeded; want a failure", test.name)
		}
	}
}
