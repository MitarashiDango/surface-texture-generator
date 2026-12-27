package surface_test

import (
	"image/color"
	"slices"
	"testing"

	"github.com/MitarashiDango/surface-texture-generator/internal/imageio/imagetest"
	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
)

var (
	halfOverlappingAlongU = surface.SeamBlend{U: true, OverlapRatio: 0.5}
	halfOverlappingAlongV = surface.SeamBlend{V: true, OverlapRatio: 0.5}

	endsThatDifferEverywhere      = []uint8{51, 153, 51, 153, 153, 51, 153, 51}
	endsThatDifferLeastAtTheLeft  = []uint8{102, 102, 51, 153, 102, 102, 153, 51}
	endsThatDifferLeastAtTheRight = []uint8{51, 153, 102, 102, 153, 51, 102, 102}

	cutAtTheLeft   = []float32{0.6, 0.6, 0.2, 0.6}
	cutAtTheCenter = []float32{0.6, 0.2, 0.2, 0.6}
	cutAtTheRight  = []float32{0.6, 0.2, 0.6, 0.6}
)

func scalarImage(path string) surface.Scalar {
	return surface.Scalar{Source: surface.ScalarImage, Image: luminanceOf(path)}
}

func TestSeamTakesEachPixelOfTheDetailsFromOneEndOfTheImage(t *testing.T) {
	const dark, light = 51, 204
	config := flatSurfaceWithImages(8, 1, halfOverlappingAlongU)
	config.Height = heightOfOneMillimeterFromBlackToWhite(imagetest.Gray(t, []uint8{
		light, dark, light, light, light, light, dark, light,
		light, light, dark, light, light, dark, light, light,
	}))

	channels := generate(t, config, seed, oneMeterPixels(8, 1))

	assertValues(t, "height", channels.HeightMillimeters, 0.8, 0.8, 0.2, 0.8, 0.8, 0.8, 0.2, 0.8)
}

func TestSeamTurnsAGradientBackWithoutAStep(t *testing.T) {
	const grayLevelsPerMillimeter = 10
	config := flatSurfaceWithImages(9, 1, surface.SeamBlend{U: true, OverlapRatio: 0.25})
	config.Height = heightOfOneMillimeterFromBlackToWhite(imagetest.Gray(t, []uint8{0, 10, 20, 30, 40, 50, 60, 70, 80, 90, 100, 110}))
	config.Height.RangeMillimeters = 255.0 / grayLevelsPerMillimeter

	channels := generate(t, config, seed, oneMeterPixels(9, 1))

	assertValues(t, "height", channels.HeightMillimeters, 7.5, 5.5, 3.5, 3, 4, 5, 6, 7, 8)
}

func TestSeamCutsEveryImageWhereTheEndsOfTheColorsDifferLeast(t *testing.T) {
	tests := []struct {
		name          string
		config        surface.Config
		grid          surface.Grid
		colors, other string
		want          []float32
	}{
		{
			"seam along U", flatSurfaceWithImages(4, 5, halfOverlappingAlongU), oneMeterPixels(4, 5),
			imagetest.Gray(t, endsThatDifferEverywhere, endsThatDifferLeastAtTheRight, endsThatDifferEverywhere, endsThatDifferLeastAtTheLeft, endsThatDifferEverywhere),
			imagetest.Gray(t, endsThatDifferEverywhere, endsThatDifferEverywhere, endsThatDifferEverywhere, endsThatDifferEverywhere, endsThatDifferEverywhere),
			slices.Concat(cutAtTheCenter, cutAtTheLeft, cutAtTheCenter, cutAtTheRight, cutAtTheCenter),
		},
		{
			"seam along V", flatSurfaceWithImages(5, 4, halfOverlappingAlongV), oneMeterPixels(5, 4),
			imagetest.Gray(t,
				[]uint8{51, 102, 51, 51, 51},
				[]uint8{153, 102, 153, 153, 153},
				[]uint8{51, 51, 51, 102, 51},
				[]uint8{153, 153, 153, 102, 153},
				[]uint8{153, 102, 153, 153, 153},
				[]uint8{51, 102, 51, 51, 51},
				[]uint8{153, 153, 153, 102, 153},
				[]uint8{51, 51, 51, 102, 51},
			),
			imagetest.Gray(t,
				[]uint8{51, 51, 51, 51, 51},
				[]uint8{153, 153, 153, 153, 153},
				[]uint8{51, 51, 51, 51, 51},
				[]uint8{153, 153, 153, 153, 153},
				[]uint8{153, 153, 153, 153, 153},
				[]uint8{51, 51, 51, 51, 51},
				[]uint8{153, 153, 153, 153, 153},
				[]uint8{51, 51, 51, 51, 51},
			),
			[]float32{
				0.6, 0.6, 0.6, 0.6, 0.6,
				0.2, 0.2, 0.2, 0.6, 0.2,
				0.2, 0.6, 0.2, 0.2, 0.2,
				0.6, 0.6, 0.6, 0.6, 0.6,
			},
		},
	}
	for _, test := range tests {
		test.config.Color = colorImage(test.colors)
		test.config.Height = heightOfOneMillimeterFromBlackToWhite(test.other)
		test.config.Smoothness, test.config.AO = scalarImage(test.other), scalarImage(test.other)

		channels := generate(t, test.config, seed, test.grid)

		assertValues(t, test.name+": height", channels.HeightMillimeters, test.want...)
		assertValues(t, test.name+": smoothness", channels.Smoothness, test.want...)
		assertValues(t, test.name+": AO", channels.AO, test.want...)
	}
}

func TestSeamIsCutAtTheCenterOfABandOfTwoPixels(t *testing.T) {
	config := flatSurfaceWithImages(2, 3, halfOverlappingAlongU)
	config.Height = heightOfOneMillimeterFromBlackToWhite(imagetest.Gray(t,
		[]uint8{51, 153, 153, 51},
		[]uint8{153, 51, 51, 153},
		[]uint8{51, 153, 153, 51},
	))

	channels := generate(t, config, seed, oneMeterPixels(2, 3))

	assertValues(t, "height", channels.HeightMillimeters, 0.6, 0.6, 0.2, 0.2, 0.6, 0.6)
}

func TestSeamIsCutByTheFirstImageOfColorHeightSmoothnessAndAO(t *testing.T) {
	imageOf := func(middleRow []uint8) string {
		return imagetest.Gray(t, endsThatDifferEverywhere, middleRow, endsThatDifferEverywhere)
	}
	left, right := imageOf(endsThatDifferLeastAtTheLeft), imageOf(endsThatDifferLeastAtTheRight)
	withAO := func(path string) surface.Config {
		config := flatSurfaceWithImages(4, 3, halfOverlappingAlongU)
		config.AO = scalarImage(path)
		return config
	}
	color, height, smoothness := withAO(left), withAO(left), withAO(left)
	color.Color = colorImage(right)
	color.Height, height.Height = heightOfOneMillimeterFromBlackToWhite(left), heightOfOneMillimeterFromBlackToWhite(right)
	color.Smoothness, height.Smoothness, smoothness.Smoothness = scalarImage(left), scalarImage(left), scalarImage(right)
	leftEndsCutAtTheRight, leftEndsCutAtTheLeft := []float32{0.4, 0.4, 0.6, 0.6}, []float32{0.4, 0.4, 0.2, 0.6}
	tests := []struct {
		name          string
		config        surface.Config
		wantMiddleRow []float32
	}{
		{"color before the others", color, leftEndsCutAtTheRight},
		{"height before the smoothness and the AO", height, leftEndsCutAtTheRight},
		{"smoothness before the AO", smoothness, leftEndsCutAtTheRight},
		{"AO alone", withAO(left), leftEndsCutAtTheLeft},
	}
	for _, test := range tests {
		channels := generate(t, test.config, seed, oneMeterPixels(4, 3))

		assertValues(t, test.name+": AO", channels.AO, slices.Concat(cutAtTheCenter, test.wantMiddleRow, cutAtTheCenter)...)
	}
}

func TestSeamIsCutByTheLinearLuminanceOfTheColors(t *testing.T) {
	bright, brighter, dark, black := grayOf(204), grayOf(255), grayOf(51), grayOf(0)
	medium, red, purple, green := grayOf(149), opaque(188, 149, 149), opaque(210, 89, 249), opaque(149, 179, 63)
	centerRow := []color.NRGBA{dark, bright, dark, bright, bright, dark, bright, dark}
	tests := []struct {
		name      string
		middleRow []color.NRGBA
	}{
		{"dark colors differ less than bright colors in linear space", []color.NRGBA{bright, brighter, black, dark, brighter, bright, dark, black}},
		{"red, green and blue each differ least at the left, but the luminance at the right", []color.NRGBA{medium, red, purple, green, red, medium, green, purple}},
	}
	for _, test := range tests {
		config := flatSurfaceWithImages(4, 3, halfOverlappingAlongU)
		config.Color = colorImage(imagetest.Color(t, centerRow, test.middleRow, centerRow))
		config.Height = heightOfOneMillimeterFromBlackToWhite(imagetest.Gray(t, endsThatDifferEverywhere, endsThatDifferEverywhere, endsThatDifferEverywhere))

		channels := generate(t, config, seed, oneMeterPixels(4, 3))

		assertValues(t, test.name+": height", channels.HeightMillimeters, slices.Concat(cutAtTheCenter, cutAtTheRight, cutAtTheCenter)...)
	}
}

func TestSeamIsCutByTheFlattenedColors(t *testing.T) {
	const radiusRatioThatBlursOnePixelAlongU = 0.2
	darkStartWithStrongDetailsAtTheLeft := []uint8{90, 40, 60, 70, 65, 65, 65, 65, 200, 200, 200, 200, 200, 200, 180, 220}
	other := []uint8{51, 153, 51, 153, 102, 102, 102, 102, 102, 102, 102, 102, 153, 51, 153, 51}
	betweenTheBands := []float32{0.4, 0.4, 0.4, 0.4, 0.4, 0.4, 0.4, 0.4}
	tests := []struct {
		name     string
		strength float64
		wantBand []float32
	}{
		{"weak details of the dark start without flattening", 0, cutAtTheLeft},
		{"strong details of the brightened start with flattening", 1, cutAtTheRight},
	}
	for _, test := range tests {
		config := flatSurfaceWithImages(12, 3, surface.SeamBlend{U: true, OverlapRatio: 0.25})
		config.Color = colorImage(imagetest.Gray(t, darkStartWithStrongDetailsAtTheLeft, darkStartWithStrongDetailsAtTheLeft, darkStartWithStrongDetailsAtTheLeft))
		config.Color.Flatten = surface.Flatten{Strength: test.strength, RadiusRatio: radiusRatioThatBlursOnePixelAlongU}
		config.Height = heightOfOneMillimeterFromBlackToWhite(imagetest.Gray(t, other, other, other))

		channels := generate(t, config, seed, oneMeterPixels(12, 3))

		assertValues(t, test.name, channels.HeightMillimeters, slices.Concat(
			cutAtTheCenter, betweenTheBands,
			test.wantBand, betweenTheBands,
			cutAtTheCenter, betweenTheBands)...)
	}
}

func TestSeamIsNotDrawnToWhereTheEndsAreEquallyBrightWhenTheirMeansDiffer(t *testing.T) {
	endsThatDifferFromTheirMeansByTheSameAmountEverywhere := []uint8{0, 0, 0, 0, 0, 0, 255, 255}
	config := flatSurfaceWithImages(4, 3, halfOverlappingAlongU)
	config.Height = heightOfOneMillimeterFromBlackToWhite(imagetest.Gray(t,
		endsThatDifferEverywhere, endsThatDifferFromTheirMeansByTheSameAmountEverywhere, endsThatDifferEverywhere))
	config.AO = scalarImage(imagetest.Gray(t, slices.Repeat([][]uint8{endsThatDifferEverywhere}, 3)...))

	channels := generate(t, config, seed, oneMeterPixels(4, 3))

	assertValues(t, "AO", channels.AO, slices.Repeat(cutAtTheCenter, 3)...)
}

func TestSeamCutsImagesOfOtherResolutionsInTheSamePlaces(t *testing.T) {
	config := flatSurfaceWithImages(8, 6, halfOverlappingAlongU)
	config.Color = colorImage(imagetest.Gray(t, endsThatDifferEverywhere, endsThatDifferLeastAtTheRight, endsThatDifferEverywhere))
	twiceAsFine := []uint8{51, 153, 51, 153, 51, 153, 51, 153, 153, 51, 153, 51, 153, 51, 153, 51}
	config.Height = heightOfOneMillimeterFromBlackToWhite(imagetest.Gray(t, slices.Repeat([][]uint8{twiceAsFine}, 6)...))

	channels := generate(t, config, seed, oneMeterPixels(8, 6))

	cutAfterFourPixels := []float32{0.6, 0.2, 0.6, 0.2, 0.2, 0.6, 0.2, 0.6}
	cutAfterSixPixels := []float32{0.6, 0.2, 0.6, 0.2, 0.6, 0.2, 0.2, 0.6}
	assertValues(t, "height", channels.HeightMillimeters, slices.Concat(
		cutAfterFourPixels, cutAfterFourPixels,
		cutAfterSixPixels, cutAfterSixPixels,
		cutAfterFourPixels, cutAfterFourPixels)...)
}

func TestSeamAlongVIsCutAfterTheImageIsJoinedAlongU(t *testing.T) {
	config := flatSurfaceWithImages(3, 4, surface.SeamBlend{U: true, V: true, OverlapRatio: 0.5})
	config.Color = colorImage(imagetest.Gray(t,
		[]uint8{51, 102, 51, 51, 102, 51},
		[]uint8{153, 102, 153, 153, 102, 153},
		[]uint8{51, 51, 102, 51, 51, 102},
		[]uint8{153, 153, 102, 153, 153, 102},
		[]uint8{153, 102, 153, 153, 102, 153},
		[]uint8{51, 102, 51, 51, 102, 51},
		[]uint8{153, 153, 102, 153, 153, 102},
		[]uint8{51, 51, 102, 51, 51, 102},
	))
	config.Height = heightOfOneMillimeterFromBlackToWhite(imagetest.Gray(t,
		[]uint8{51, 51, 51, 51, 51, 51},
		[]uint8{153, 153, 153, 153, 153, 153},
		[]uint8{51, 51, 51, 51, 51, 51},
		[]uint8{153, 153, 153, 153, 153, 153},
		[]uint8{153, 153, 153, 153, 153, 153},
		[]uint8{51, 51, 51, 51, 51, 51},
		[]uint8{153, 153, 153, 153, 153, 153},
		[]uint8{51, 51, 51, 51, 51, 51},
	))

	channels := generate(t, config, seed, oneMeterPixels(3, 4))

	assertValues(t, "height", channels.HeightMillimeters,
		0.6, 0.6, 0.6,
		0.2, 0.2, 0.2,
		0.2, 0.6, 0.2,
		0.6, 0.6, 0.6,
	)
}
