package surface_test

import (
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/MitarashiDango/surface-texture-generator/internal/imageio/imagetest"
	"github.com/MitarashiDango/surface-texture-generator/internal/srgb"
	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
)

const (
	largestSizePerTile  = 2.46
	tooLargeSizePerTile = 2.48
)

var (
	sixteenthMeterPixels = surface.Grid{Width: 512, Height: 512, SizeU: 32, SizeV: 32}

	colorThatChangesWhenConvertedToLinearAndBack = srgb.Color{R: 0x10, G: 0x10, B: 0x10}
)

func variation(sizeU, sizeV, colorStrength, smoothnessStrength float64) surface.Variation {
	return surface.Variation{
		SizeMeters:         surface.SizeUV{U: sizeU, V: sizeV},
		ColorStrength:      colorStrength,
		SmoothnessStrength: smoothnessStrength,
	}
}

func flatSurfaceWithVariations(variations ...surface.Variation) surface.Config {
	config := flatSurface(0, 0)
	config.Variations = variations
	return config
}

func brightnessChange(channels surface.Channels) []float32 {
	return scaled(linearRed(channels.Color), -1, 1/float64(baseColor.RGB().Linear().R))
}

func difference(a, b []float32) []float32 {
	result := make([]float32, len(a))
	for i := range a {
		result[i] = a[i] - b[i]
	}
	return result
}

func signChangesBetweenPixels(values []float32, width, stepX, stepY int) int {
	height := len(values) / width
	changes := 0
	for y := range height - stepY {
		for x := range width - stepX {
			if (values[y*width+x] > 0) != (values[(y+stepY)*width+x+stepX] > 0) {
				changes++
			}
		}
	}
	return changes
}

func TestVariationSpreadsTheBrightnessAndTheSmoothnessAroundTheirMeansByItsStrengths(t *testing.T) {
	plain := generate(t, flatSurface(0, 0), seed, sixteenthMeterPixels)

	varied := generate(t, flatSurfaceWithVariations(variation(1, 1, 0.05, 0.02)), seed, sixteenthMeterPixels)

	brightness := brightnessChange(varied)
	if deviation := standardDeviationOf(brightness); !withinRatio(deviation, 0.05, 0.001) {
		t.Errorf("the brightness deviates by %v of the base color; want 0.05", deviation)
	}
	if mean := meanOf(brightness); math.Abs(mean) > 1e-5 {
		t.Errorf("the mean brightness changes by %v of the base color; want 0", mean)
	}
	smoothness := difference(varied.Smoothness, plain.Smoothness)
	if deviation := standardDeviationOf(smoothness); !withinRatio(deviation, 0.02, 0.001) {
		t.Errorf("the smoothness deviates by %v; want 0.02", deviation)
	}
	if mean := meanOf(smoothness); math.Abs(mean) > 1e-5 {
		t.Errorf("the mean smoothness changes by %v; want 0", mean)
	}
}

func TestVariationChangesTheSmoothnessInProportionToTheBrightness(t *testing.T) {
	plain := generate(t, flatSurface(0, 0), seed, tenMillimeterPixels)
	tests := []struct {
		name               string
		smoothnessStrength float64
		wantRatio          float64
	}{
		{"positive strength makes bright areas smooth", 0.02, 0.4},
		{"negative strength makes bright areas rough", -0.02, -0.4},
	}
	for _, test := range tests {
		varied := generate(t, flatSurfaceWithVariations(variation(0.2, 0.2, 0.05, test.smoothnessStrength)), seed, tenMillimeterPixels)

		smoothness := difference(varied.Smoothness, plain.Smoothness)
		if lowest, highest := rangeOf(smoothness); highest-lowest < 0.02 {
			t.Errorf("%s: the smoothness changes by %v to %v; want a visible change", test.name, lowest, highest)
		}
		if difference := largestDifference(smoothness, scaled(brightnessChange(varied), 0, test.wantRatio)); difference > 1e-5 {
			t.Errorf("%s: the change of the smoothness differs from %v times the change of the brightness by %v", test.name, test.wantRatio, difference)
		}
	}
}

func TestVariationSizeIsTheMeanDistanceBetweenBrightAndDarkAreas(t *testing.T) {
	const pixelMeters = 0.0625
	const pairsOfNeighbors = 512 * 511

	varied := generate(t, flatSurfaceWithVariations(variation(0.5, 2, 0.05, 0)), seed, sixteenthMeterPixels)

	brightness := brightnessChange(varied)
	alongU := pairsOfNeighbors * pixelMeters / float64(signChangesBetweenPixels(brightness, 512, 1, 0))
	if !withinRatio(alongU, 0.5, 0.1) {
		t.Errorf("bright and dark areas alternate every %v m along U; want 0.5", alongU)
	}
	alongV := pairsOfNeighbors * pixelMeters / float64(signChangesBetweenPixels(brightness, 512, 0, 1))
	if !withinRatio(alongV, 2, 0.1) {
		t.Errorf("bright and dark areas alternate every %v m along V; want 2", alongV)
	}
}

func TestVariationsAddUpWithPatternsOfTheirOwn(t *testing.T) {
	sameTwice := flatSurfaceWithVariations(variation(1, 1, 0.05, 0), variation(1, 1, 0.05, 0))

	varied := generate(t, sameTwice, seed, sixteenthMeterPixels)

	want := 0.05 * math.Sqrt2
	if deviation := standardDeviationOf(brightnessChange(varied)); !withinRatio(deviation, want, 0.05) {
		t.Errorf("the brightness of two variations of strength 0.05 deviates by %v; want %v", deviation, want)
	}
}

func TestSeedChangesTheVariation(t *testing.T) {
	config := flatSurfaceWithVariations(variation(0.2, 0.2, 0.05, 0))

	first := generate(t, config, 1, tenMillimeterPixels)
	second := generate(t, config, 2, tenMillimeterPixels)

	if reflect.DeepEqual(first.Color, second.Color) {
		t.Error("the color is the same for different seeds")
	}
}

func TestVariationChangesOnlyTheChannelsItHasAStrengthFor(t *testing.T) {
	config := proceduralSurface()
	config.Color.BaseColor = colorThatChangesWhenConvertedToLinearAndBack
	plain := generate(t, config, seed, tenMillimeterPixels)
	tests := []struct {
		name                                    string
		colorStrength, smoothnessStrength       float64
		wantColorChanged, wantSmoothnessChanged bool
	}{
		{"color strength only", 0.05, 0, true, false},
		{"smoothness strength only", 0, 0.02, false, true},
		{"no strength", 0, 0, false, false},
	}
	for _, test := range tests {
		config.Variations = []surface.Variation{variation(0.2, 0.2, test.colorStrength, test.smoothnessStrength)}

		varied := generate(t, config, seed, tenMillimeterPixels)

		if changed := !reflect.DeepEqual(varied.Color, plain.Color); changed != test.wantColorChanged {
			t.Errorf("%s: the color changed = %v; want %v", test.name, changed, test.wantColorChanged)
		}
		if changed := !reflect.DeepEqual(varied.Smoothness, plain.Smoothness); changed != test.wantSmoothnessChanged {
			t.Errorf("%s: the smoothness changed = %v; want %v", test.name, changed, test.wantSmoothnessChanged)
		}
		if !reflect.DeepEqual(varied.HeightMillimeters, plain.HeightMillimeters) {
			t.Errorf("%s: the height differs from the height without variations", test.name)
		}
		if !reflect.DeepEqual(varied.AO, plain.AO) {
			t.Errorf("%s: the AO differs from the AO without variations", test.name)
		}
	}
}

func TestVariationStaysInPlaceAndKeepsItsStrengthAtEveryResolution(t *testing.T) {
	fineGrid := surface.Grid{Width: 256, Height: 192, SizeU: 0.64, SizeV: 0.48}
	const blockSize, strength = 4, 0.05
	config := flatSurfaceWithVariations(variation(0.15, 0.2, strength, 0))

	coarse := brightnessChange(generate(t, config, seed, tenMillimeterPixels))
	fine := brightnessChange(generate(t, config, seed, fineGrid))

	averaged := averagedOverBlocks(fine, fineGrid.Width, fineGrid.Height, blockSize, blockSize)
	if difference := largestDifference(coarse, averaged); difference > 0.01*strength {
		t.Errorf("a coarse pixel differs from the average of its fine pixels by %v; want less than 1%% of the strength", difference)
	}
	for _, brightness := range [][]float32{coarse, fine} {
		if deviation := standardDeviationOf(brightness); !withinRatio(deviation, strength, 0.001) {
			t.Errorf("the brightness deviates by %v of the base color; want %v", deviation, strength)
		}
	}
}

func TestVariationContinuesAcrossTheTileBoundaries(t *testing.T) {
	const width = 64
	grid := surface.Grid{Width: width, Height: 64, SizeU: 4, SizeV: 4, TileableU: true}
	tests := []struct {
		name       string
		sizeMeters float64
	}{
		{"size that does not divide the tile", 0.7},
		{"size more than twice as large as the tile", 9},
	}
	for _, test := range tests {
		config := flatSurfaceWithVariations(variation(test.sizeMeters, test.sizeMeters, 0.05, 0))

		brightness := brightnessChange(generate(t, config, seed, grid))

		firstRow, secondRow, lastRow := brightness[:width], brightness[width:2*width], brightness[len(brightness)-width:]
		acrossBoundaryAlongV := rootMeanSquareDifference(lastRow, firstRow)
		if acrossBoundaryAlongV == 0 || acrossBoundaryAlongV > 1.5*rootMeanSquareDifference(firstRow, secondRow) {
			t.Errorf("%s: the brightness changes by %v across the tile boundary along V, but by %v between neighboring rows",
				test.name, acrossBoundaryAlongV, rootMeanSquareDifference(firstRow, secondRow))
		}
		acrossBoundaryAlongU := rootMeanSquareDifferenceOfColumns(brightness, width, width-1, 0)
		if acrossBoundaryAlongU == 0 || acrossBoundaryAlongU > 1.5*rootMeanSquareDifferenceOfColumns(brightness, width, 0, 1) {
			t.Errorf("%s: the brightness changes by %v across the tile boundary along U, but by %v between neighboring columns",
				test.name, acrossBoundaryAlongU, rootMeanSquareDifferenceOfColumns(brightness, width, 0, 1))
		}
	}
}

func TestVariationLargerThanTheSurfaceInOneDirectionSpreadsTheBrightnessByItsStrength(t *testing.T) {
	longTile := surface.Grid{Width: 8192, Height: 8, SizeU: 512, SizeV: 0.5, TileableU: true}
	narrowTile := surface.Grid{Width: 8, Height: 8192, SizeU: 0.5, SizeV: 512, TileableU: true}
	narrowSurfaceWithEdges := surface.Grid{Width: 8, Height: 8192, SizeU: 0.5, SizeV: 512}
	tests := []struct {
		name      string
		grid      surface.Grid
		variation surface.Variation
	}{
		{"2.4 times as long as the tile", longTile, variation(1, 1.2, 0.05, 0)},
		{"twenty times as long as the tile", longTile, variation(1, 10, 0.05, 0)},
		{"twenty times as wide as the tile", narrowTile, variation(10, 1, 0.05, 0)},
		{"twenty times as wide as a surface that is not tileable along U", narrowSurfaceWithEdges, variation(10, 1, 0.05, 0)},
	}
	for _, test := range tests {
		varied := generate(t, flatSurfaceWithVariations(test.variation), seed, test.grid)

		if deviation := standardDeviationOf(brightnessChange(varied)); !withinRatio(deviation, 0.05, 0.001) {
			t.Errorf("%s: the brightness deviates by %v of the base color; want 0.05", test.name, deviation)
		}
	}
}

func TestVariationChangesAlongUAtTheEdgesOfASurfaceThatIsNotTileableAlongU(t *testing.T) {
	const width = 64
	grid := surface.Grid{Width: width, Height: 512, SizeU: 4, SizeV: 32}
	widerThanTheSurface := flatSurfaceWithVariations(variation(8, 0.5, 0.05, 0))

	brightness := brightnessChange(generate(t, widerThanTheSurface, seed, grid))

	atCenter := rootMeanSquareDifferenceOfColumns(brightness, width, width/2-1, width/2)
	tests := []struct {
		name             string
		columnA, columnB int
	}{
		{"left edge", 0, 1},
		{"right edge", width - 2, width - 1},
	}
	for _, test := range tests {
		if atEdge := rootMeanSquareDifferenceOfColumns(brightness, width, test.columnA, test.columnB); !withinRatio(atEdge, atCenter, 0.5) {
			t.Errorf("%s: the brightness changes by %v between neighboring columns, but by %v at the center", test.name, atEdge, atCenter)
		}
	}
}

func TestVariationChangesTheBrightnessOfAColorImage(t *testing.T) {
	config := flatSurfaceWithImages(1, 1, withoutSeamBlend)
	config.Color = colorImage(imagetest.Gray(t, []uint8{128}))
	config.Variations = []surface.Variation{variation(1, 1, 0.05, 0)}

	varied := generate(t, config, seed, sixteenthMeterPixels)

	linearGray := float64(gray(128.0 / 255).Linear().R)
	brightness := scaled(linearRed(varied.Color), -1, 1/linearGray)
	if deviation := standardDeviationOf(brightness); !withinRatio(deviation, 0.05, 0.001) {
		t.Errorf("the brightness deviates by %v of the color of the image; want 0.05", deviation)
	}
}

func TestVariationKeepsTheSmoothnessOfAnImageBetweenZeroAndOne(t *testing.T) {
	config := flatSurfaceWithImages(2, 1, withoutSeamBlend)
	config.Smoothness = surface.Scalar{Source: surface.ScalarImage, Image: luminanceOf(imagetest.Gray(t, []uint8{0, 255}))}
	plain := generate(t, config, seed, oneMeterPixels(32, 32))
	config.Variations = []surface.Variation{variation(4, 4, 0, 0.2)}

	varied := generate(t, config, seed, oneMeterPixels(32, 32))

	if lowest, highest := rangeOf(varied.Smoothness); lowest != 0 || highest != 1 {
		t.Errorf("the smoothness ranges from %v to %v; want 0 to 1", lowest, highest)
	}
	if reflect.DeepEqual(varied.Smoothness, plain.Smoothness) {
		t.Error("the smoothness is the same as the smoothness without variations")
	}
}

func TestUndulationPatternSpreadsAroundZeroWithADeviationOfOne(t *testing.T) {
	tests := []struct {
		name string
		grid surface.Grid
	}{
		{"surface much larger than the pattern", surface.Grid{Width: 64, Height: 64, SizeU: 20, SizeV: 20}},
		{"surface of the size of the pattern", surface.Grid{Width: 64, Height: 64, SizeU: 1, SizeV: 1}},
		{"smallest tile in which the pattern varies", surface.Grid{Width: 64, Height: 64, SizeU: 1 / largestSizePerTile, SizeV: 1 / largestSizePerTile, TileableU: true}},
		{"narrow strip of the pattern", surface.Grid{Width: 4, Height: 64, SizeU: 0.002, SizeV: 20}},
	}
	for _, test := range tests {
		pattern := surface.UndulationPattern(seed, 0, surface.SizeUV{U: 1, V: 1}, test.grid)

		if mean := meanOf(pattern); math.Abs(mean) > 1e-5 {
			t.Errorf("%s: the mean is %v; want 0", test.name, mean)
		}
		if deviation := standardDeviationOf(pattern); !withinRatio(deviation, 1, 1e-3) {
			t.Errorf("%s: the pattern deviates by %v; want 1", test.name, deviation)
		}
	}
}

func TestPatternVariesOnlyAlongTheSidesThatAreLongEnoughForItsSize(t *testing.T) {
	const pixels, visible = 64, 0.01
	largest, tooLarge := largestSizePerTile, tooLargeSizePerTile
	tests := []struct {
		name                   string
		sizeMeters             surface.SizeUV
		tileableU              bool
		wantAlongU, wantAlongV bool
	}{
		{"both sides long enough", surface.SizeUV{U: largest, V: largest}, true, true, true},
		{"too short along U", surface.SizeUV{U: tooLarge, V: largest}, true, false, true},
		{"too short along V", surface.SizeUV{U: largest, V: tooLarge}, true, true, false},
		{"too short along V and not tileable along U", surface.SizeUV{U: tooLarge, V: tooLarge}, false, true, false},
		{"twenty times too short along V and not tileable along U", surface.SizeUV{U: 20, V: 20}, false, true, false},
	}
	for _, test := range tests {
		grid := surface.Grid{Width: pixels, Height: pixels, SizeU: 1, SizeV: 1, TileableU: test.tileableU}

		pattern := surface.UndulationPattern(seed, 0, test.sizeMeters, grid)

		if change := rootMeanSquareDifferenceOfColumns(pattern, pixels, 0, pixels/2); (change > visible) != test.wantAlongU {
			t.Errorf("%s: the pattern changes by %v along U; want a change: %v", test.name, change, test.wantAlongU)
		}
		if change := rootMeanSquareDifference(pattern[:pixels], pattern[pixels*pixels/2:][:pixels]); (change > visible) != test.wantAlongV {
			t.Errorf("%s: the pattern changes by %v along V; want a change: %v", test.name, change, test.wantAlongV)
		}
	}
}

func TestPatternTooLargeForBothSidesOfTheTileIsZero(t *testing.T) {
	const pixels = 64
	grid := surface.Grid{Width: pixels, Height: pixels, SizeU: 1, SizeV: 1, TileableU: true}
	for _, sizeMeters := range []float64{tooLargeSizePerTile, 6, 20} {
		pattern := surface.UndulationPattern(seed, 0, surface.SizeUV{U: sizeMeters, V: sizeMeters}, grid)

		if !slices.Equal(pattern, make([]float32, pixels*pixels)) {
			lowest, highest := rangeOf(pattern)
			t.Errorf("size of %v tiles: the pattern ranges from %v to %v; want 0 everywhere", sizeMeters, lowest, highest)
		}
	}
}

func TestUndulationPatternContinuesAcrossTheTileBoundaryAlongV(t *testing.T) {
	const width = 256
	grid := surface.Grid{Width: width, Height: 64, SizeU: 16, SizeV: 4}

	pattern := surface.UndulationPattern(seed, 0, surface.SizeUV{U: 0.7, V: 0.7}, grid)

	firstRow, secondRow, lastRow := pattern[:width], pattern[width:2*width], pattern[len(pattern)-width:]
	acrossBoundary, betweenNeighbors := rootMeanSquareDifference(lastRow, firstRow), rootMeanSquareDifference(firstRow, secondRow)
	if acrossBoundary == 0 || acrossBoundary > 1.5*betweenNeighbors {
		t.Errorf("the pattern changes by %v across the tile boundary, but by %v between neighboring rows", acrossBoundary, betweenNeighbors)
	}
}

func TestUndulationPatternIsDeterminedByTheSeedAndTheIndex(t *testing.T) {
	patternOf := func(seed int32, index int) []float32 {
		return surface.UndulationPattern(seed, index, surface.SizeUV{U: 0.2, V: 0.2}, tenMillimeterPixels)
	}
	first := patternOf(1, 0)
	tests := []struct {
		name     string
		seed     int32
		index    int
		wantSame bool
	}{
		{"same seed and index", 1, 0, true},
		{"different index", 1, 1, false},
		{"different seed", 2, 0, false},
	}
	for _, test := range tests {
		if same := slices.Equal(first, patternOf(test.seed, test.index)); same != test.wantSame {
			t.Errorf("%s: the pattern is the same: %v; want %v", test.name, same, test.wantSame)
		}
	}
}
