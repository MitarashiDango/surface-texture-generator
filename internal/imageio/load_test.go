package imageio_test

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MitarashiDango/surface-texture-generator/internal/imageio"
	"github.com/MitarashiDango/surface-texture-generator/internal/imageio/imagetest"
)

func scalar(t *testing.T, path string, channel imageio.Channel) imageio.Raster {
	t.Helper()
	raster, failure := imageio.NewFiles().Scalar(imageio.Ref{File: imageio.File{Path: path}, Channel: channel})
	if failure != nil {
		t.Fatalf("Scalar failed: %v", failure.Cause)
	}
	return raster
}

func assertValues(t *testing.T, name string, got imageio.Raster, wantWidth, wantHeight int, want ...float32) {
	t.Helper()
	if got.Width != wantWidth || got.Height != wantHeight || len(got.Values) != len(want) {
		t.Fatalf("%s: raster is %d x %d with %d values; want %d x %d with %d values",
			name, got.Width, got.Height, len(got.Values), wantWidth, wantHeight, len(want))
	}
	for i, value := range got.Values {
		if !closeTo(value, want[i]) {
			t.Errorf("%s: values = %v; want %v", name, got.Values, want)
			return
		}
	}
}

func closeTo(got, want float32) bool {
	return got-want < 1e-6 && want-got < 1e-6
}

func TestScalarReadsTheChosenChannelAsAValueBetweenZeroAndOne(t *testing.T) {
	path := imagetest.Color(t, []color.NRGBA{{R: 51, G: 102, B: 153, A: 204}})

	assertValues(t, "r", scalar(t, path, imageio.ChannelR), 1, 1, 0.2)
	assertValues(t, "g", scalar(t, path, imageio.ChannelG), 1, 1, 0.4)
	assertValues(t, "b", scalar(t, path, imageio.ChannelB), 1, 1, 0.6)
	assertValues(t, "a", scalar(t, path, imageio.ChannelA), 1, 1, 0.8)
}

func TestLuminanceWeighsRedGreenAndBlue(t *testing.T) {
	const red, green, blue, white = 0.299, 0.587, 0.114, 1.0
	path := imagetest.Color(t, []color.NRGBA{
		{R: 255, A: 255}, {G: 255, A: 255}, {B: 255, A: 255}, {R: 255, G: 255, B: 255, A: 255},
	})

	assertValues(t, "luminance", scalar(t, path, imageio.ChannelLuminance), 4, 1, red, green, blue, white)
}

func TestScalarInvertsTheValue(t *testing.T) {
	path := imagetest.Gray(t, []uint8{0, 51, 255})

	inverted, failure := imageio.NewFiles().Scalar(imageio.Ref{File: imageio.File{Path: path}, Channel: imageio.ChannelLuminance, Invert: true})

	if failure != nil {
		t.Fatalf("Scalar failed: %v", failure.Cause)
	}
	assertValues(t, "inverted", inverted, 3, 1, 1, 0.8, 0)
}

func TestRasterStartsAtTheBottomRowOfTheImage(t *testing.T) {
	path := imagetest.Gray(t,
		[]uint8{0, 51},
		[]uint8{102, 153},
		[]uint8{204, 255},
	)

	assertValues(t, "values", scalar(t, path, imageio.ChannelLuminance), 2, 3,
		0.8, 1,
		0.4, 0.6,
		0, 0.2)
}

func TestScalarKeepsTheColorOfTransparentPixels(t *testing.T) {
	path := imagetest.Color(t, []color.NRGBA{{R: 255, G: 51, B: 0, A: 0}})

	assertValues(t, "r", scalar(t, path, imageio.ChannelR), 1, 1, 1)
	assertValues(t, "g", scalar(t, path, imageio.ChannelG), 1, 1, 0.2)
	assertValues(t, "a", scalar(t, path, imageio.ChannelA), 1, 1, 0)
}

func TestScalarReadsPalettedImagesAndKeepsTheColorOfTransparentEntries(t *testing.T) {
	palette := color.Palette{color.NRGBA{R: 255, G: 51, B: 0, A: 0}, color.NRGBA{R: 0, G: 102, B: 153, A: 255}}
	img := image.NewPaletted(image.Rect(0, 0, 2, 1), palette)
	img.SetColorIndex(1, 0, 1)
	path := imagetest.WritePNG(t, img)

	assertValues(t, "r", scalar(t, path, imageio.ChannelR), 2, 1, 1, 0)
	assertValues(t, "g", scalar(t, path, imageio.ChannelG), 2, 1, 0.2, 0.4)
	assertValues(t, "a", scalar(t, path, imageio.ChannelA), 2, 1, 0, 1)
}

func TestGrayscaleImageGivesItsValueForEveryColorChannelAndOpaqueAlpha(t *testing.T) {
	path := imagetest.Gray(t, []uint8{51})

	assertValues(t, "r", scalar(t, path, imageio.ChannelR), 1, 1, 0.2)
	assertValues(t, "g", scalar(t, path, imageio.ChannelG), 1, 1, 0.2)
	assertValues(t, "b", scalar(t, path, imageio.ChannelB), 1, 1, 0.2)
	assertValues(t, "luminance", scalar(t, path, imageio.ChannelLuminance), 1, 1, 0.2)
	assertValues(t, "a", scalar(t, path, imageio.ChannelA), 1, 1, 1)
}

func TestScalarReadsSixteenBitValues(t *testing.T) {
	const quarter = 0x4000 / 65535.0
	gray := image.NewGray16(image.Rect(0, 0, 1, 1))
	gray.SetGray16(0, 0, color.Gray16{Y: 0x4000})
	withAlpha := image.NewNRGBA64(image.Rect(0, 0, 1, 1))
	withAlpha.SetNRGBA64(0, 0, color.NRGBA64{R: 0x4000, G: 0xFFFF, B: 0, A: 0})

	assertValues(t, "gray", scalar(t, imagetest.WritePNG(t, gray), imageio.ChannelLuminance), 1, 1, quarter)
	assertValues(t, "red of a transparent pixel", scalar(t, imagetest.WritePNG(t, withAlpha), imageio.ChannelR), 1, 1, quarter)
}

func TestScalarReadsJPEG(t *testing.T) {
	const middleGray = 128 / 255.0
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for i := range img.Pix {
		img.Pix[i] = 128
	}
	var encoded bytes.Buffer
	if err := jpeg.Encode(&encoded, img, &jpeg.Options{Quality: 100}); err != nil {
		t.Fatal(err)
	}
	path := imagetest.WriteFile(t, "gray.jpg", encoded.Bytes())

	raster := scalar(t, path, imageio.ChannelG)

	if raster.Width != 8 || raster.Height != 8 {
		t.Fatalf("raster is %d x %d; want 8 x 8", raster.Width, raster.Height)
	}
	for i, value := range raster.Values {
		if !closeTo(value, middleGray) {
			t.Fatalf("value %d = %v; want %v", i, value, middleGray)
		}
	}
}

func TestColorReadsRedGreenAndBlueWithoutTheAlpha(t *testing.T) {
	path := imagetest.Color(t,
		[]color.NRGBA{{R: 255, G: 0, B: 51, A: 0}},
		[]color.NRGBA{{R: 102, G: 153, B: 204, A: 255}},
	)

	raster, failure := imageio.NewFiles().Color(imageio.File{Path: path})

	if failure != nil {
		t.Fatalf("Color failed: %v", failure.Cause)
	}
	assertValues(t, "r", raster.R, 1, 2, 0.4, 1)
	assertValues(t, "g", raster.G, 1, 2, 0.6, 0)
	assertValues(t, "b", raster.B, 1, 2, 0.8, 0.2)
}

func TestFilesReadTheSameFileForSeveralChannels(t *testing.T) {
	path := imagetest.Color(t, []color.NRGBA{{R: 51, G: 102, B: 153, A: 204}})
	files := imageio.NewFiles()

	green, greenFailure := files.Scalar(imageio.Ref{File: imageio.File{Path: path}, Channel: imageio.ChannelG})
	alpha, alphaFailure := files.Scalar(imageio.Ref{File: imageio.File{Path: path}, Channel: imageio.ChannelA})

	if greenFailure != nil || alphaFailure != nil {
		t.Fatalf("failures = %v, %v; want none", greenFailure, alphaFailure)
	}
	assertValues(t, "g", green, 1, 1, 0.4)
	assertValues(t, "a", alpha, 1, 1, 0.8)
}

func TestLoadFailureNamesTheSettingAndTheFile(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing.png")
	tests := []struct {
		name string
		path string
	}{
		{"missing file", missing},
		{"text file", imagetest.WriteFile(t, "notes.png", []byte("this is not an image"))},
		{"PNG cut off in the middle", imagetest.WriteFile(t, "cut.png", []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR"))},
		{"empty file", imagetest.WriteFile(t, "empty.tga", nil)},
	}
	for _, test := range tests {
		file := imageio.File{Path: test.path, ConfigPath: "surface.height.image.path"}

		_, scalarFailure := imageio.NewFiles().Scalar(imageio.Ref{File: file, Channel: imageio.ChannelLuminance})
		_, colorFailure := imageio.NewFiles().Color(file)

		for _, failure := range []*imageio.LoadFailure{scalarFailure, colorFailure} {
			if failure == nil {
				t.Errorf("%s: loading succeeded; want a failure", test.name)
				continue
			}
			if failure.ConfigPath != "surface.height.image.path" {
				t.Errorf("%s: failure is at %q; want surface.height.image.path", test.name, failure.ConfigPath)
			}
			if !strings.Contains(failure.Cause.Error(), test.path) {
				t.Errorf("%s: cause = %q; want it to name the file %s", test.name, failure.Cause, test.path)
			}
		}
	}
}
