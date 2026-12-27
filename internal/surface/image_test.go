package surface_test

import (
	"image/color"
	"path/filepath"
	"slices"
	"testing"

	"github.com/MitarashiDango/surface-texture-generator/internal/imageio"
	"github.com/MitarashiDango/surface-texture-generator/internal/imageio/imagetest"
	"github.com/MitarashiDango/surface-texture-generator/internal/srgb"
	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
)

const (
	firstOfTheBand  = 0.25*0.3 + 0.75*0.5 + (1 - 0.5)
	secondOfTheBand = 0.75*0.3 + 0.25*0.5 + (0.4 - 0.3)
)

var (
	withoutSeamBlend = surface.SeamBlend{}

	shadeOfOneMillimeter = srgb.RGB{R: 0.0278, G: 0.0264, B: 0.0244}
)

func opaque(r, g, b uint8) color.NRGBA {
	return color.NRGBA{R: r, G: g, B: b, A: 255}
}

func grayOf(value uint8) color.NRGBA {
	return opaque(value, value, value)
}

func luminanceOf(path string) imageio.Ref {
	return imageio.Ref{File: imageio.File{Path: path}, Channel: imageio.ChannelLuminance}
}

func oneMeterPixels(width, height int) surface.Grid {
	return surface.Grid{Width: width, Height: height, SizeU: float64(width), SizeV: float64(height)}
}

func flatSurfaceWithImages(sizeU, sizeV float64, seamBlend surface.SeamBlend) surface.Config {
	config := flatSurface(0, 0)
	config.ImageSizeMeters = surface.SizeUV{U: sizeU, V: sizeV}
	config.SeamBlend = seamBlend
	return config
}

func heightOfOneMillimeterFromBlackToWhite(path string) surface.Height {
	return surface.Height{Source: surface.HeightImage, Image: luminanceOf(path), RangeMillimeters: 1}
}

func colorImage(path string) surface.Color {
	return surface.Color{Source: surface.ColorImage, Image: imageio.File{Path: path}}
}

func assertValues(t *testing.T, name string, got []float32, want ...float32) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s = %v; want %v", name, got, want)
	}
	for i, value := range got {
		if isClose := value-want[i] < 1e-5 && want[i]-value < 1e-5; !isClose {
			t.Errorf("%s = %v; want %v", name, got, want)
			return
		}
	}
}

func assertColors(t *testing.T, got []srgb.RGB, want ...srgb.RGB) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("colors = %v; want %v", got, want)
	}
	for i, color := range got {
		assertValues(t, "color", []float32{color.R, color.G, color.B}, want[i].R, want[i].G, want[i].B)
	}
}

func gray(value float32) srgb.RGB {
	return srgb.RGB{R: value, G: value, B: value}
}

func TestImagePutsItsBottomLeftCornerAtTheOrigin(t *testing.T) {
	config := flatSurfaceWithImages(2, 2, withoutSeamBlend)
	config.Height = heightOfOneMillimeterFromBlackToWhite(imagetest.Gray(t,
		[]uint8{0, 51},
		[]uint8{102, 255},
	))

	channels := generate(t, config, seed, oneMeterPixels(2, 2))

	assertValues(t, "height", channels.HeightMillimeters,
		0.4, 1,
		0, 0.2)
}

func TestImageRepeatsAtItsSizeInMetersAndIsCutOffAtTheRightEdge(t *testing.T) {
	config := flatSurfaceWithImages(2, 2, withoutSeamBlend)
	config.Height = heightOfOneMillimeterFromBlackToWhite(imagetest.Gray(t,
		[]uint8{0, 51},
		[]uint8{102, 255},
	))

	channels := generate(t, config, seed, oneMeterPixels(3, 4))

	assertValues(t, "height", channels.HeightMillimeters,
		0.4, 1, 0.4,
		0, 0.2, 0,
		0.4, 1, 0.4,
		0, 0.2, 0)
}

func TestImageIsAveragedOverEachPixelWhenItIsFinerThanTheOutput(t *testing.T) {
	config := flatSurfaceWithImages(2, 1, withoutSeamBlend)
	config.Height = heightOfOneMillimeterFromBlackToWhite(imagetest.Gray(t,
		[]uint8{0, 255, 51, 51},
		[]uint8{255, 255, 51, 51},
	))

	channels := generate(t, config, seed, oneMeterPixels(2, 1))

	assertValues(t, "height", channels.HeightMillimeters, 0.75, 0.2)
}

func TestImageIsInterpolatedWhenItIsCoarserThanTheOutput(t *testing.T) {
	alongU := flatSurfaceWithImages(2, 1, withoutSeamBlend)
	alongU.Height = heightOfOneMillimeterFromBlackToWhite(imagetest.Gray(t, []uint8{0, 255}))
	alongV := flatSurfaceWithImages(1, 2, withoutSeamBlend)
	alongV.Height = heightOfOneMillimeterFromBlackToWhite(imagetest.Gray(t, []uint8{255}, []uint8{0}))

	twoImagesAlongU := generate(t, alongU, seed, surface.Grid{Width: 8, Height: 1, SizeU: 4, SizeV: 1})
	oneImageAlongV := generate(t, alongV, seed, surface.Grid{Width: 1, Height: 4, SizeU: 1, SizeV: 2})

	assertValues(t, "height along U, which does not continue beyond the edges of the surface",
		twoImagesAlongU.HeightMillimeters, 0, 0.25, 0.75, 0.75, 0.25, 0.25, 0.75, 1)
	assertValues(t, "height along V, which continues into the next tile",
		oneImageAlongV.HeightMillimeters, 0.25, 0.25, 0.75, 0.75)
}

func TestImageContinuesIntoTheNextTileAlongUOnATileableSurface(t *testing.T) {
	config := flatSurfaceWithImages(2, 1, withoutSeamBlend)
	config.Height = heightOfOneMillimeterFromBlackToWhite(imagetest.Gray(t, []uint8{0, 255}))

	channels := generate(t, config, seed, surface.Grid{Width: 8, Height: 1, SizeU: 4, SizeV: 1, TileableU: true})

	assertValues(t, "height", channels.HeightMillimeters, 0.25, 0.25, 0.75, 0.75, 0.25, 0.25, 0.75, 0.75)
}

func TestImageAcrossTheWholeSurfaceDoesNotContinueBeyondTheRightEdgeWhenTheDivisionIsInexact(t *testing.T) {
	const widthOfThreeImagesThatDoesNotDivideExactly, widthOfOneImage = 2.7, 0.9
	config := flatSurfaceWithImages(widthOfOneImage, 1, withoutSeamBlend)
	config.Height = heightOfOneMillimeterFromBlackToWhite(imagetest.Gray(t, []uint8{0, 255}))

	channels := generate(t, config, seed, surface.Grid{Width: 12, Height: 1, SizeU: widthOfThreeImagesThatDoesNotDivideExactly, SizeV: 1})

	assertValues(t, "height", channels.HeightMillimeters, 0, 0.25, 0.75, 0.75, 0.25, 0.25, 0.75, 0.75, 0.25, 0.25, 0.75, 1)
}

func TestColorImageKeepsItsColorsAtTheSameResolution(t *testing.T) {
	config := flatSurfaceWithImages(2, 1, withoutSeamBlend)
	config.Color = colorImage(imagetest.Color(t, []color.NRGBA{opaque(51, 102, 153), opaque(255, 0, 204)}))

	channels := generate(t, config, seed, oneMeterPixels(2, 1))

	assertColors(t, channels.Color, srgb.RGB{R: 0.2, G: 0.4, B: 0.6}, srgb.RGB{R: 1, G: 0, B: 0.8})
}

func TestColorImageIsAveragedInLinearSpace(t *testing.T) {
	const srgbOfLinearOneHalf = 0.7353570
	config := flatSurfaceWithImages(1, 1, withoutSeamBlend)
	config.Color = colorImage(imagetest.Color(t, []color.NRGBA{grayOf(0), grayOf(255)}))

	channels := generate(t, config, seed, oneMeterPixels(1, 1))

	assertColors(t, channels.Color, gray(srgbOfLinearOneHalf))
}

func TestColorImageIgnoresItsAlpha(t *testing.T) {
	config := flatSurfaceWithImages(1, 1, withoutSeamBlend)
	config.Color = colorImage(imagetest.Color(t, []color.NRGBA{{R: 255, G: 51, B: 0, A: 0}}))

	channels := generate(t, config, seed, oneMeterPixels(1, 1))

	assertColors(t, channels.Color, srgb.RGB{R: 1, G: 0.2, B: 0})
}

func TestColorImageIsNotShadedByTheHeight(t *testing.T) {
	config := flatSurfaceWithImages(2, 1, withoutSeamBlend)
	config.Color = colorImage(imagetest.Color(t, []color.NRGBA{grayOf(102), grayOf(102)}))
	config.Height = heightOfOneMillimeterFromBlackToWhite(imagetest.Gray(t, []uint8{0, 255}))

	channels := generate(t, config, seed, oneMeterPixels(2, 1))

	assertColors(t, channels.Color, gray(0.4), gray(0.4))
}

func TestProceduralColorIsShadedByTheHeightOfAnImageAboveItsMeanAtAnyGrainSize(t *testing.T) {
	config := flatSurfaceWithImages(2, 1, withoutSeamBlend)
	config.Height = surface.Height{
		Source:           surface.HeightImage,
		Image:            luminanceOf(imagetest.Gray(t, []uint8{0, 255})),
		RangeMillimeters: 2,
	}
	config.GrainMillimeters = 50

	channels := generate(t, config, seed, oneMeterPixels(2, 1))

	assertValues(t, "height", channels.HeightMillimeters, 0, 2)
	assertColors(t, channels.Color,
		baseColor.RGB().Add(shadeOfOneMillimeter.Scale(-1)),
		baseColor.RGB().Add(shadeOfOneMillimeter))
}

func TestHeightImageSpansItsRangeFromBlackToWhite(t *testing.T) {
	config := flatSurfaceWithImages(3, 1, withoutSeamBlend)
	config.Height = surface.Height{
		Source:           surface.HeightImage,
		Image:            luminanceOf(imagetest.Gray(t, []uint8{0, 51, 255})),
		RangeMillimeters: 2.5,
	}

	channels := generate(t, config, seed, oneMeterPixels(3, 1))

	assertValues(t, "height", channels.HeightMillimeters, 0, 0.5, 2.5)
}

func TestHeightFromLuminanceSpansItsRangeFromTheDarkestToTheBrightestColor(t *testing.T) {
	const luminanceOfRed, luminanceOfGreen, luminanceOfBlue = 0.299, 0.587, 0.114
	const lowest, highest = luminanceOfBlue, luminanceOfGreen
	config := flatSurfaceWithImages(3, 1, withoutSeamBlend)
	config.Color = colorImage(imagetest.Color(t, []color.NRGBA{opaque(255, 0, 0), opaque(0, 255, 0), opaque(0, 0, 255)}))
	config.Height = surface.Height{Source: surface.HeightLuminance, RangeMillimeters: 2}
	inverted := config
	inverted.Height.Invert = true

	brightIsHigh := generate(t, config, seed, oneMeterPixels(3, 1))
	darkIsHigh := generate(t, inverted, seed, oneMeterPixels(3, 1))

	redAboveBlue := float32(2 * (luminanceOfRed - lowest) / (highest - lowest))
	assertValues(t, "height", brightIsHigh.HeightMillimeters, redAboveBlue, 2, 0)
	assertValues(t, "inverted height", darkIsHigh.HeightMillimeters, 2-redAboveBlue, 0, 2)
}

func TestHeightFromLuminanceOfAUniformColorIsFlat(t *testing.T) {
	config := flatSurfaceWithImages(2, 1, withoutSeamBlend)
	config.Color = colorImage(imagetest.Color(t, []color.NRGBA{opaque(51, 102, 153), opaque(51, 102, 153)}))
	config.Height = surface.Height{Source: surface.HeightLuminance, RangeMillimeters: 2}

	channels := generate(t, config, seed, oneMeterPixels(2, 1))

	assertValues(t, "height", channels.HeightMillimeters, 0, 0)
}

func TestHeightFromLuminanceUsesTheFlattenedColor(t *testing.T) {
	const middleGrayAboveDarkGrayAfterFlatteningByHalf = 0.3673902
	config := flatSurfaceWithImages(3, 1, withoutSeamBlend)
	config.Color = colorImage(imagetest.Color(t, []color.NRGBA{grayOf(51), grayOf(153), grayOf(255)}))
	config.Color.Flatten = surface.Flatten{Strength: 0.5, RadiusRatio: 0.25}
	config.Height = surface.Height{Source: surface.HeightLuminance, RangeMillimeters: 1}

	channels := generate(t, config, seed, oneMeterPixels(3, 1))

	assertValues(t, "height", channels.HeightMillimeters, 0, middleGrayAboveDarkGrayAfterFlatteningByHalf, 1)
}

func TestHeightFromLuminanceIsMadeTileableLikeTheOtherChannels(t *testing.T) {
	config := flatSurfaceWithImages(6, 1, surface.SeamBlend{U: true, OverlapRatio: 0.25})
	config.Color = colorImage(imagetest.Color(t, []color.NRGBA{
		grayOf(51), grayOf(102), grayOf(153), grayOf(204), grayOf(153), grayOf(102), grayOf(255), grayOf(0),
	}))
	config.Height = surface.Height{Source: surface.HeightLuminance, RangeMillimeters: 1}

	channels := generate(t, config, seed, oneMeterPixels(6, 1))

	assertValues(t, "height", channels.HeightMillimeters, firstOfTheBand, secondOfTheBand, 0.6, 0.8, 0.6, 0.4)
}

func TestSmoothnessAndAOComeFromTheirImages(t *testing.T) {
	packed := imagetest.Color(t, []color.NRGBA{{R: 0, G: 51, B: 0, A: 102}, {R: 0, G: 255, B: 0, A: 204}})
	config := flatSurfaceWithImages(2, 1, withoutSeamBlend)
	config.Smoothness = surface.Scalar{Source: surface.ScalarImage, Image: imageio.Ref{File: imageio.File{Path: packed}, Channel: imageio.ChannelA}}
	config.AO = surface.Scalar{Source: surface.ScalarImage, Image: imageio.Ref{File: imageio.File{Path: packed}, Channel: imageio.ChannelG}}

	channels := generate(t, config, seed, oneMeterPixels(2, 1))

	assertValues(t, "smoothness", channels.Smoothness, 0.4, 0.8)
	assertValues(t, "AO", channels.AO, 0.2, 1)
}

func TestSeamBlendOverlapsTheEndOfTheImageOntoItsStartAlongU(t *testing.T) {
	config := flatSurfaceWithImages(6, 1, surface.SeamBlend{U: true, OverlapRatio: 0.25})
	config.Height = heightOfOneMillimeterFromBlackToWhite(imagetest.Gray(t, []uint8{51, 102, 153, 204, 153, 102, 255, 0}))

	channels := generate(t, config, seed, oneMeterPixels(12, 1))

	assertValues(t, "height of two tiles", channels.HeightMillimeters,
		firstOfTheBand, secondOfTheBand, 0.6, 0.8, 0.6, 0.4,
		firstOfTheBand, secondOfTheBand, 0.6, 0.8, 0.6, 0.4)
}

func TestSeamBlendOverlapsTheEndOfTheImageOntoItsStartAlongV(t *testing.T) {
	config := flatSurfaceWithImages(1, 6, surface.SeamBlend{V: true, OverlapRatio: 0.25})
	config.Height = heightOfOneMillimeterFromBlackToWhite(imagetest.Gray(t,
		[]uint8{0}, []uint8{255}, []uint8{102}, []uint8{153}, []uint8{204}, []uint8{153}, []uint8{102}, []uint8{51}))

	channels := generate(t, config, seed, oneMeterPixels(1, 12))

	assertValues(t, "height of two tiles from the bottom row", channels.HeightMillimeters,
		firstOfTheBand, secondOfTheBand, 0.6, 0.8, 0.6, 0.4,
		firstOfTheBand, secondOfTheBand, 0.6, 0.8, 0.6, 0.4)
}

func TestSeamBlendKeepsTheBrightnessSharedByBothEnds(t *testing.T) {
	bright, dark := []uint8{255, 255, 255, 255}, []uint8{51, 51, 51, 51}
	brightThenDark := []uint8{255, 51}
	alongU := flatSurfaceWithImages(2, 4, surface.SeamBlend{U: true, OverlapRatio: 0.5})
	alongU.Height = heightOfOneMillimeterFromBlackToWhite(imagetest.Gray(t, bright, bright, dark, dark))
	alongV := flatSurfaceWithImages(2, 2, surface.SeamBlend{V: true, OverlapRatio: 0.5})
	alongV.Height = heightOfOneMillimeterFromBlackToWhite(imagetest.Gray(t, brightThenDark, brightThenDark, brightThenDark, brightThenDark))

	rowsOfTheSameBrightness := generate(t, alongU, seed, oneMeterPixels(2, 4))
	columnsOfTheSameBrightness := generate(t, alongV, seed, oneMeterPixels(2, 2))

	assertValues(t, "height joined along U", rowsOfTheSameBrightness.HeightMillimeters,
		0.2, 0.2,
		0.2, 0.2,
		1, 1,
		1, 1)
	assertValues(t, "height joined along V", columnsOfTheSameBrightness.HeightMillimeters,
		1, 0.2,
		1, 0.2)
}

func TestSeamBlendAlongBothAxesShortensBothSidesAndKeepsThePixelsOutsideTheBands(t *testing.T) {
	config := flatSurfaceWithImages(3, 3, surface.SeamBlend{U: true, V: true, OverlapRatio: 0.25})
	config.Height = heightOfOneMillimeterFromBlackToWhite(imagetest.Gray(t,
		[]uint8{0, 0, 0, 0},
		[]uint8{0, 51, 102, 0},
		[]uint8{0, 153, 204, 0},
		[]uint8{0, 0, 0, 0},
	))

	channels := generate(t, config, seed, oneMeterPixels(6, 6))

	rowsOutsideTheBand := [][]float32{
		channels.HeightMillimeters[1*6:][:6],
		channels.HeightMillimeters[2*6:][:6],
		channels.HeightMillimeters[4*6:][:6],
		channels.HeightMillimeters[5*6:][:6],
	}
	assertValues(t, "columns outside the band in row 1", rowsOutsideTheBand[0][1:3], 0.6, 0.8)
	assertValues(t, "columns outside the band in row 2", rowsOutsideTheBand[1][1:3], 0.2, 0.4)
	assertValues(t, "second tile along U in row 1", rowsOutsideTheBand[0][4:6], 0.6, 0.8)
	assertValues(t, "second tile along V in row 4", rowsOutsideTheBand[2][1:3], 0.6, 0.8)
	assertValues(t, "second tile along V in row 5", rowsOutsideTheBand[3][1:3], 0.2, 0.4)
}

func TestSeamBlendRoundsTheOverlapToWholePixelsUpToHalfOfTheImage(t *testing.T) {
	tests := []struct {
		name                  string
		overlapRatio          float64
		image                 []uint8
		tilePixels            int
		wantOutsideTheBand    []float32
		firstPixelOutsideBand int
	}{
		{"1.5 pixels become 2", 0.25, []uint8{0, 0, 51, 102, 0, 0}, 4, []float32{0.2, 0.4}, 2},
		{"1.25 pixels become 1", 0.25, []uint8{0, 51, 102, 153, 0}, 4, []float32{0.2, 0.4, 0.6}, 1},
		{"half of 3 pixels becomes 1", 0.5, []uint8{51, 102, 51}, 2, []float32{0.4}, 1},
		{"0.45 pixels become 0", 0.15, []uint8{51, 102, 153}, 3, []float32{0.2, 0.4, 0.6}, 0},
	}
	for _, test := range tests {
		config := flatSurfaceWithImages(float64(test.tilePixels), 1, surface.SeamBlend{U: true, OverlapRatio: test.overlapRatio})
		config.Height = heightOfOneMillimeterFromBlackToWhite(imagetest.Gray(t, test.image))

		twoTiles := generate(t, config, seed, oneMeterPixels(2*test.tilePixels, 1))

		firstTile, secondTile := twoTiles.HeightMillimeters[:test.tilePixels], twoTiles.HeightMillimeters[test.tilePixels:]
		assertValues(t, test.name+": first tile outside the band", firstTile[test.firstPixelOutsideBand:], test.wantOutsideTheBand...)
		assertValues(t, test.name+": second tile outside the band", secondTile[test.firstPixelOutsideBand:], test.wantOutsideTheBand...)
	}
}

func TestSeamBlendOfOnePixelIsTheMeanOfBothEnds(t *testing.T) {
	config := flatSurfaceWithImages(3, 1, surface.SeamBlend{U: true, OverlapRatio: 0.25})
	config.Height = heightOfOneMillimeterFromBlackToWhite(imagetest.Gray(t, []uint8{0, 51, 102, 204}))

	channels := generate(t, config, seed, oneMeterPixels(3, 1))

	assertValues(t, "height", channels.HeightMillimeters, 0.4, 0.2, 0.4)
}

func TestSeamBlendKeepsAUniformColor(t *testing.T) {
	uniform := slices.Repeat([]color.NRGBA{opaque(51, 102, 153)}, 8)
	config := flatSurfaceWithImages(4, 4, surface.SeamBlend{U: true, V: true, OverlapRatio: 0.5})
	config.Color = colorImage(imagetest.Color(t, slices.Repeat([][]color.NRGBA{uniform}, 8)...))

	channels := generate(t, config, seed, oneMeterPixels(4, 4))

	assertColors(t, channels.Color, slices.Repeat([]srgb.RGB{{R: 0.2, G: 0.4, B: 0.6}}, 16)...)
}

func TestSeamBlendMixesTheMeanColorsOfBothEndsInLinearSpace(t *testing.T) {
	const srgbOfLinearOneQuarter, srgbOfLinearThreeQuarters = 0.5370987, 0.8808250
	config := flatSurfaceWithImages(2, 1, surface.SeamBlend{U: true, OverlapRatio: 0.5})
	config.Color = colorImage(imagetest.Color(t, []color.NRGBA{grayOf(255), grayOf(255), grayOf(0), grayOf(0)}))

	channels := generate(t, config, seed, oneMeterPixels(2, 1))

	assertColors(t, channels.Color, gray(srgbOfLinearOneQuarter), gray(srgbOfLinearThreeQuarters))
}

func TestSmoothnessAndAOFromImagesStayBetweenZeroAndOneAfterSeamBlending(t *testing.T) {
	mostlyWhite := imagetest.Gray(t, []uint8{255, 255, 255, 0})
	mostlyBlack := imagetest.Gray(t, []uint8{0, 0, 0, 255})
	config := flatSurfaceWithImages(2, 1, surface.SeamBlend{U: true, OverlapRatio: 0.5})
	config.Height = heightOfOneMillimeterFromBlackToWhite(mostlyWhite)
	config.Smoothness = surface.Scalar{Source: surface.ScalarImage, Image: luminanceOf(mostlyWhite)}
	config.AO = surface.Scalar{Source: surface.ScalarImage, Image: luminanceOf(mostlyBlack)}

	channels := generate(t, config, seed, oneMeterPixels(2, 1))

	const (
		aboveWhite = 0.25*1 + 0.75*0.5 + (1 - 0.5)
		belowWhite = 0.75*1 + 0.25*0.5
		aboveBlack = 0.25 * 0.5
	)
	assertValues(t, "height, which is not limited", channels.HeightMillimeters, aboveWhite, belowWhite)
	assertValues(t, "smoothness", channels.Smoothness, 1, belowWhite)
	assertValues(t, "AO", channels.AO, 0, aboveBlack)
}

func TestFlattenWithZeroStrengthKeepsTheColors(t *testing.T) {
	config := flatSurfaceWithImages(2, 1, withoutSeamBlend)
	config.Color = colorImage(imagetest.Color(t, []color.NRGBA{grayOf(51), grayOf(153)}))
	config.Color.Flatten = surface.Flatten{Strength: 0, RadiusRatio: 0.25}

	channels := generate(t, config, seed, oneMeterPixels(2, 1))

	assertColors(t, channels.Color, gray(0.2), gray(0.6))
}

func TestFlattenMovesTheLuminanceTowardTheMeanOfTheImageInLinearSpace(t *testing.T) {
	const (
		srgbOfTheLinearMean                = 0.4563326
		darkGrayHalfwayToTheLinearMean     = 0.3566146
		brightGrayHalfwayToTheLinearMean   = 0.5343129
		radiusRatioThatBlursLessThanAPixel = 0.25
	)
	image := imagetest.Color(t, []color.NRGBA{grayOf(51), grayOf(153)})
	full := flatSurfaceWithImages(2, 1, withoutSeamBlend)
	full.Color = colorImage(image)
	full.Color.Flatten = surface.Flatten{Strength: 1, RadiusRatio: radiusRatioThatBlursLessThanAPixel}
	half := full
	half.Color.Flatten.Strength = 0.5

	flattened := generate(t, full, seed, oneMeterPixels(2, 1))
	halfFlattened := generate(t, half, seed, oneMeterPixels(2, 1))

	assertColors(t, flattened.Color, gray(srgbOfTheLinearMean), gray(srgbOfTheLinearMean))
	assertColors(t, halfFlattened.Color, gray(darkGrayHalfwayToTheLinearMean), gray(brightGrayHalfwayToTheLinearMean))
}

func TestFlattenKeepsTheHueByScalingRedGreenAndBlueTogether(t *testing.T) {
	config := flatSurfaceWithImages(2, 1, withoutSeamBlend)
	config.Color = colorImage(imagetest.Color(t, []color.NRGBA{opaque(51, 102, 153), grayOf(153)}))
	config.Color.Flatten = surface.Flatten{Strength: 1, RadiusRatio: 0.25}

	channels := generate(t, config, seed, oneMeterPixels(2, 1))

	assertColors(t, channels.Color,
		srgb.RGB{R: 0.2694281, G: 0.5238815, B: 0.7783349},
		gray(0.5078474))
}

func TestFlattenMeasuresTheUnevennessAroundEachPixelWithoutWrappingAroundTheImage(t *testing.T) {
	const (
		srgbOfTheLinearMean           = 0.5791583
		darkPixelAtTheEdge            = 0.2333642
		firstPixelOutOfReachOfTheDark = 4
	)
	dark, bright := grayOf(51), grayOf(153)
	alongU := flatSurfaceWithImages(12, 1, withoutSeamBlend)
	alongU.Color = colorImage(imagetest.Color(t, []color.NRGBA{dark, bright, bright, bright, bright, bright, bright, bright, bright, bright, bright, bright}))
	alongU.Color.Flatten = surface.Flatten{Strength: 1, RadiusRatio: 0.25}
	alongV := flatSurfaceWithImages(1, 12, withoutSeamBlend)
	alongV.Color = colorImage(imagetest.Color(t,
		[]color.NRGBA{bright}, []color.NRGBA{bright}, []color.NRGBA{bright}, []color.NRGBA{bright},
		[]color.NRGBA{bright}, []color.NRGBA{bright}, []color.NRGBA{bright}, []color.NRGBA{bright},
		[]color.NRGBA{bright}, []color.NRGBA{bright}, []color.NRGBA{bright}, []color.NRGBA{dark}))
	alongV.Color.Flatten = surface.Flatten{Strength: 1, RadiusRatio: 0.25}

	darkAtTheLeft := generate(t, alongU, seed, oneMeterPixels(12, 1))
	darkAtTheBottom := generate(t, alongV, seed, oneMeterPixels(1, 12))

	for _, colors := range [][]srgb.RGB{darkAtTheLeft.Color, darkAtTheBottom.Color} {
		assertColors(t, colors[:1], gray(darkPixelAtTheEdge))
		assertColors(t, colors[firstPixelOutOfReachOfTheDark:],
			gray(srgbOfTheLinearMean), gray(srgbOfTheLinearMean), gray(srgbOfTheLinearMean), gray(srgbOfTheLinearMean),
			gray(srgbOfTheLinearMean), gray(srgbOfTheLinearMean), gray(srgbOfTheLinearMean), gray(srgbOfTheLinearMean))
	}
}

func TestFlattenRoundsTheReachOfTheBlurToWholePixels(t *testing.T) {
	const grayAtTheLinearMeanOfOneDarkAndThreeBright = 0.5343129
	dark, bright := grayOf(51), grayOf(153)
	twoThirdsOfAPixel := flatSurfaceWithImages(8, 1, withoutSeamBlend)
	twoThirdsOfAPixel.Color = colorImage(imagetest.Color(t, []color.NRGBA{dark, bright, bright, bright, bright, bright, bright, bright}))
	twoThirdsOfAPixel.Color.Flatten = surface.Flatten{Strength: 1, RadiusRatio: 0.25}
	oneThirdOfAPixel := flatSurfaceWithImages(4, 1, withoutSeamBlend)
	oneThirdOfAPixel.Color = colorImage(imagetest.Color(t, []color.NRGBA{dark, bright, bright, bright}))
	oneThirdOfAPixel.Color.Flatten = surface.Flatten{Strength: 1, RadiusRatio: 0.25}

	blurredOverTheNeighbors := generate(t, twoThirdsOfAPixel, seed, oneMeterPixels(8, 1))
	notBlurred := generate(t, oneThirdOfAPixel, seed, oneMeterPixels(4, 1))

	assertColors(t, blurredOverTheNeighbors.Color,
		gray(0.2284578), gray(0.6441201), gray(0.6012792), gray(0.5771968),
		gray(0.5683684), gray(0.5683684), gray(0.5683684), gray(0.5683684))
	assertColors(t, notBlurred.Color,
		gray(grayAtTheLinearMeanOfOneDarkAndThreeBright), gray(grayAtTheLinearMeanOfOneDarkAndThreeBright),
		gray(grayAtTheLinearMeanOfOneDarkAndThreeBright), gray(grayAtTheLinearMeanOfOneDarkAndThreeBright))
}

func TestFlattenEvensOutTheImageBeforeItIsMadeTileable(t *testing.T) {
	const srgbOfTheLinearMeanOfTheWholeImage = 0.4563326
	dark, bright := grayOf(51), grayOf(153)
	config := flatSurfaceWithImages(3, 1, surface.SeamBlend{U: true, OverlapRatio: 0.25})
	config.Color = colorImage(imagetest.Color(t, []color.NRGBA{dark, bright, bright, dark}))
	config.Color.Flatten = surface.Flatten{Strength: 1, RadiusRatio: 0.25}

	channels := generate(t, config, seed, oneMeterPixels(3, 1))

	assertColors(t, channels.Color,
		gray(srgbOfTheLinearMeanOfTheWholeImage), gray(srgbOfTheLinearMeanOfTheWholeImage), gray(srgbOfTheLinearMeanOfTheWholeImage))
}

func TestFlattenKeepsBlackPixelsBlack(t *testing.T) {
	const grayAtTheLinearMeanOfBlackAndGray = 0.4356956
	config := flatSurfaceWithImages(2, 1, withoutSeamBlend)
	config.Color = colorImage(imagetest.Color(t, []color.NRGBA{grayOf(0), grayOf(153)}))
	config.Color.Flatten = surface.Flatten{Strength: 1, RadiusRatio: 0.25}

	channels := generate(t, config, seed, oneMeterPixels(2, 1))

	assertColors(t, channels.Color, gray(0), gray(grayAtTheLinearMeanOfBlackAndGray))
}

func TestGenerateFailsAtTheSettingOfAnImageThatCannotBeRead(t *testing.T) {
	missing := func(configPath string) imageio.File {
		return imageio.File{Path: filepath.Join(t.TempDir(), "missing.png"), ConfigPath: configPath}
	}
	readable := imagetest.Gray(t, []uint8{51})
	tests := []struct {
		configPath string
		change     func(config *surface.Config)
	}{
		{"surface.color.image.path", func(config *surface.Config) {
			config.Color = surface.Color{Source: surface.ColorImage, Image: missing("surface.color.image.path")}
		}},
		{"surface.height.image.path", func(config *surface.Config) {
			config.Height = surface.Height{Source: surface.HeightImage, Image: imageio.Ref{File: missing("surface.height.image.path")}}
		}},
		{"surface.smoothness.image.path", func(config *surface.Config) {
			config.Smoothness = surface.Scalar{Source: surface.ScalarImage, Image: imageio.Ref{File: missing("surface.smoothness.image.path")}}
		}},
		{"surface.ao.image.path", func(config *surface.Config) {
			config.Height = heightOfOneMillimeterFromBlackToWhite(readable)
			config.AO = surface.Scalar{Source: surface.ScalarImage, Image: imageio.Ref{File: missing("surface.ao.image.path")}}
		}},
	}
	for _, test := range tests {
		config := flatSurfaceWithImages(1, 1, withoutSeamBlend)
		test.change(&config)

		_, failure := surface.Generate(config, seed, oneMeterPixels(1, 1))

		if failure == nil || failure.ConfigPath != test.configPath {
			t.Errorf("failure = %+v; want one at %s", failure, test.configPath)
		}
	}
}
