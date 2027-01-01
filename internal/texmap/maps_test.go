package texmap_test

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/MitarashiDango/surface-texture-generator/internal/srgb"
	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
	"github.com/MitarashiDango/surface-texture-generator/internal/texmap"
)

const flatNormal = 128

func TestNormalOfDeepGrooveHasOpposingEdges(t *testing.T) {
	grid := surface.Grid{Width: 4000, Height: 16, SizeU: 1, SizeV: 1, TileableU: true}
	g := surface.Grooving{Direction: surface.Longitudinal, WidthMillimeters: 4, DepthMillimeters: 3e38, PitchMillimeters: 25}
	profile := g.Profile(grid, 42)
	c := surface.Channels{Grid: grid, HeightMillimeters: make([]float32, grid.Width*grid.Height)}
	for i := range c.HeightMillimeters {
		c.HeightMillimeters[i] = -profile.At(i%grid.Width, i/grid.Width).DepthMillimeters
	}
	m := texmap.Normal(c, texmap.NormalOpenGL)
	assertPixel(t, "left", m, 42, 0, color.NRGBA{255, 128, 128, 255})
	assertPixel(t, "right", m, 57, 0, color.NRGBA{0, 128, 128, 255})
}

func TestNormalAcrossExtremeHeightDifference(t *testing.T) {
	c := surface.Channels{
		Grid:              gridOfMillimeterPixels(1, 4),
		HeightMillimeters: []float32{2e38, -2e38, -2e38, 2e38},
	}
	positive := color.NRGBA{128, 255, 128, 255}
	negative := color.NRGBA{128, 0, 128, 255}
	gl := texmap.Normal(c, texmap.NormalOpenGL)
	dx := texmap.Normal(c, texmap.NormalDirectX)
	const yOfRow1, yOfRow2 = 2, 1
	assertPixel(t, "OpenGL falling", gl, 0, yOfRow1, positive)
	assertPixel(t, "OpenGL rising", gl, 0, yOfRow2, negative)
	assertPixel(t, "DirectX falling", dx, 0, yOfRow1, negative)
	assertPixel(t, "DirectX rising", dx, 0, yOfRow2, positive)
}

func gridOfMillimeterPixels(width, height int) surface.Grid {
	return surface.Grid{Width: width, Height: height, SizeU: float64(width) * 0.001, SizeV: float64(height) * 0.001}
}

func assertPixel(t *testing.T, name string, m image.Image, x, y int, want color.NRGBA) {
	t.Helper()
	if got := color.NRGBAModel.Convert(m.At(x, y)); got != want {
		t.Errorf("%s: pixel (%d, %d) = %v; want %v", name, x, y, got, want)
	}
}

func TestAlbedoRoundsEachComponentTo8BitsAndClampsIt(t *testing.T) {
	channels := surface.Channels{
		Grid: gridOfMillimeterPixels(2, 1),
		Color: []srgb.RGB{
			{R: 0, G: 1, B: 0.5},
			{R: 0.2, G: -0.1, B: 1.2},
		},
	}

	m := texmap.Albedo(channels)

	assertPixel(t, "components inside the range", m, 0, 0, color.NRGBA{R: 0, G: 255, B: 128, A: 255})
	assertPixel(t, "components outside the range", m, 1, 0, color.NRGBA{R: 51, G: 0, B: 255, A: 255})
}

func TestDetailAlbedoIsTheLinearRatioToTheMeanOfEachComponent(t *testing.T) {
	const neutral = 128
	channels := surface.Channels{
		Grid:  gridOfMillimeterPixels(2, 1),
		Color: []srgb.RGB{{R: 0.2, G: 0.8, B: 0}, {R: 0.6, G: 0.4, B: 0}},
	}

	m := texmap.DetailAlbedo(channels)

	assertPixel(t, "left", m, 0, 0, color.NRGBA{R: 57, G: 161, B: neutral, A: 255})
	assertPixel(t, "right", m, 1, 0, color.NRGBA{R: 169, G: 79, B: neutral, A: 255})
}

func TestDetailAlbedoClampsPixelsFarAboveTheMean(t *testing.T) {
	channels := surface.Channels{Grid: gridOfMillimeterPixels(8, 1), Color: make([]srgb.RGB, 8)}
	channels.Color[3] = srgb.RGB{R: 0.5, G: 0.5, B: 0.5}

	m := texmap.DetailAlbedo(channels)

	assertPixel(t, "8 times the mean", m, 3, 0, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
	assertPixel(t, "black", m, 0, 0, color.NRGBA{A: 255})
}

func TestMapsPutTheRowOfTheLargestVAtTheTop(t *testing.T) {
	channels := surface.Channels{
		Grid: gridOfMillimeterPixels(2, 2),
		Smoothness: []float32{
			0.2, 0.4,
			0.6, 0.8,
		},
	}

	m := texmap.MetallicSmoothness(channels)

	assertPixel(t, "top left", m, 0, 0, color.NRGBA{A: 153})
	assertPixel(t, "top right", m, 1, 0, color.NRGBA{A: 204})
	assertPixel(t, "bottom left", m, 0, 1, color.NRGBA{A: 51})
	assertPixel(t, "bottom right", m, 1, 1, color.NRGBA{A: 102})
}

func TestAOStoresTheSameValueInRedGreenAndBlue(t *testing.T) {
	channels := surface.Channels{
		Grid:       gridOfMillimeterPixels(2, 1),
		AO:         []float32{0.6, 1},
		Smoothness: []float32{0.2, 0.2},
	}

	m := texmap.AO(channels)

	assertPixel(t, "partly occluded", m, 0, 0, color.NRGBA{R: 153, G: 153, B: 153, A: 255})
	assertPixel(t, "not occluded", m, 1, 0, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
}

func TestOcclusionRoughnessMetallicStoresAOAndTheInverseOfSmoothness(t *testing.T) {
	channels := surface.Channels{
		Grid:       gridOfMillimeterPixels(2, 1),
		AO:         []float32{0.6, 1},
		Smoothness: []float32{0.2, 1},
	}

	m := texmap.OcclusionRoughnessMetallic(channels)

	assertPixel(t, "rough surface", m, 0, 0, color.NRGBA{R: 153, G: 204, B: 0, A: 255})
	assertPixel(t, "mirror surface", m, 1, 0, color.NRGBA{R: 255, G: 0, B: 0, A: 255})
}

func TestNormalOfAFlatSurfacePointsStraightUp(t *testing.T) {
	channels := surface.Channels{Grid: gridOfMillimeterPixels(3, 3), HeightMillimeters: make([]float32, 3*3)}

	for _, format := range []texmap.NormalFormat{texmap.NormalOpenGL, texmap.NormalDirectX} {
		m := texmap.Normal(channels, format)

		assertPixel(t, "center", m, 1, 1, color.NRGBA{R: flatNormal, G: flatNormal, B: 255, A: 255})
	}
}

func TestNormalLeansAwayFromTheRisingSideAlongU(t *testing.T) {
	channels := surface.Channels{
		Grid: gridOfMillimeterPixels(4, 2),
		HeightMillimeters: []float32{
			0, 1, 2, 3,
			0, 1, 2, 3,
		},
	}

	for _, format := range []texmap.NormalFormat{texmap.NormalOpenGL, texmap.NormalDirectX} {
		m := texmap.Normal(channels, format)

		assertPixel(t, "45 degree slope", m, 1, 0, color.NRGBA{R: 37, G: flatNormal, B: 218, A: 255})
		assertPixel(t, "left edge, where the edge height is extended outward", m, 0, 0, color.NRGBA{R: 70, G: flatNormal, B: 242, A: 255})
		assertPixel(t, "right edge, where the edge height is extended outward", m, 3, 0, color.NRGBA{R: 70, G: flatNormal, B: 242, A: 255})
	}
}

func TestNormalWrapsAlongUOnATileableGrid(t *testing.T) {
	grid := gridOfMillimeterPixels(4, 1)
	grid.TileableU = true
	channels := surface.Channels{Grid: grid, HeightMillimeters: []float32{0, 1, 2, 3}}

	m := texmap.Normal(channels, texmap.NormalOpenGL)

	assertPixel(t, "45 degree slope", m, 1, 0, color.NRGBA{R: 37, G: flatNormal, B: 218, A: 255})
	assertPixel(t, "left edge, falling from the last column to the first", m, 0, 0, color.NRGBA{R: 218, G: flatNormal, B: 218, A: 255})
	assertPixel(t, "right edge, falling from the last column to the first", m, 3, 0, color.NRGBA{R: 218, G: flatNormal, B: 218, A: 255})
}

func TestNormalGreenDependsOnTheFormatAndWrapsAlongV(t *testing.T) {
	channels := surface.Channels{
		Grid: gridOfMillimeterPixels(2, 4),
		HeightMillimeters: []float32{
			0, 0,
			1, 1,
			2, 2,
			3, 3,
		},
	}
	const yOfRow0, yOfRow1 = 3, 2

	openGL := texmap.Normal(channels, texmap.NormalOpenGL)
	directX := texmap.Normal(channels, texmap.NormalDirectX)

	assertPixel(t, "OpenGL, rising toward larger V", openGL, 0, yOfRow1, color.NRGBA{R: flatNormal, G: 37, B: 218, A: 255})
	assertPixel(t, "DirectX, rising toward larger V", directX, 0, yOfRow1, color.NRGBA{R: flatNormal, G: 218, B: 218, A: 255})
	assertPixel(t, "OpenGL, falling from the last row to the first across the tile boundary", openGL, 0, yOfRow0, color.NRGBA{R: flatNormal, G: 218, B: 218, A: 255})
	assertPixel(t, "DirectX, falling from the last row to the first across the tile boundary", directX, 0, yOfRow0, color.NRGBA{R: flatNormal, G: 37, B: 218, A: 255})
}

func TestNormalMeasuresEachSlopeInTheRealSizeOfThePixelAlongItsAxis(t *testing.T) {
	channels := surface.Channels{
		Grid: surface.Grid{Width: 3, Height: 3, SizeU: 0.003, SizeV: 0.012},
		HeightMillimeters: []float32{
			0, 1, 2,
			1, 2, 3,
			2, 3, 4,
		},
	}

	m := texmap.Normal(channels, texmap.NormalOpenGL)

	assertPixel(t, "1 mm per 1 mm along U and 1 mm per 4 mm along V", m, 1, 1, color.NRGBA{R: 39, G: 105, B: 216, A: 255})
}

func TestWritePNGKeepsTheColorOfPixelsWithZeroAlpha(t *testing.T) {
	transparent := color.NRGBA{R: 10, G: 20, B: 30, A: 0}
	translucent := color.NRGBA{R: 40, G: 50, B: 60, A: 128}
	for _, test := range []struct {
		name        string
		compression png.CompressionLevel
	}{
		{"default", png.DefaultCompression},
		{"fast", png.BestSpeed},
		{"best", png.BestCompression},
		{"none", png.NoCompression},
	} {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "map.png")
			written := image.NewNRGBA(image.Rect(0, 0, 2, 1))
			written.SetNRGBA(0, 0, transparent)
			written.SetNRGBA(1, 0, translucent)
			if err := texmap.WritePNG(path, written, test.compression); err != nil {
				t.Fatal(err)
			}

			file, err := os.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()
			read, err := png.Decode(file)
			if err != nil {
				t.Fatal(err)
			}
			if read.Bounds() != written.Bounds() {
				t.Fatalf("bounds = %v; want %v", read.Bounds(), written.Bounds())
			}
			assertPixel(t, "transparent", read, 0, 0, transparent)
			assertPixel(t, "translucent", read, 1, 0, translucent)
		})
	}
}

func TestWritePNGFailsWhenTheDirectoryDoesNotExist(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "map.png")

	err := texmap.WritePNG(path, image.NewNRGBA(image.Rect(0, 0, 1, 1)), png.DefaultCompression)

	if err == nil {
		t.Error("WritePNG succeeded; want an error")
	}
}
