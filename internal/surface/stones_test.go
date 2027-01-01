package surface_test

import (
	"math"
	"reflect"
	"runtime"
	"slices"
	"testing"

	"github.com/MitarashiDango/surface-texture-generator/internal/imageio/imagetest"
	"github.com/MitarashiDango/surface-texture-generator/internal/srgb"
	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
)

var quarterMeterOfOneMillimeterPixels = surface.Grid{Width: 256, Height: 256, SizeU: 0.256, SizeV: 0.256}

func stoneSurface() surface.Config {
	config := proceduralSurface()
	config.Height = surface.Height{Source: surface.HeightStones, Intensity: 1, Exposure: 0.7}
	config.Color.BrightSpeckAmount = 0.05
	config.Color.DarkSpeckAmount = 0.04
	return config
}

func BenchmarkGenerateStones(b *testing.B) {
	config := stoneSurface()
	for _, test := range []struct {
		name string
		grid surface.Grid
	}{
		{"road/1024x1024", surface.Grid{Width: 1024, Height: 1024, SizeU: 7.95, SizeV: 10}},
		{"road/2048x2048", surface.Grid{Width: 2048, Height: 2048, SizeU: 7.95, SizeV: 10}},
		{"tile/1024x1024", surface.Grid{Width: 1024, Height: 1024, SizeU: 1, SizeV: 1, TileableU: true}},
	} {
		b.Run(test.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, failure := surface.Generate(config, seed, test.grid); failure != nil {
					b.Fatal(failure.Cause)
				}
			}
		})
	}
}

func ratioOf(a, b []float32) []float32 {
	result := make([]float32, len(a))
	for i := range a {
		result[i] = a[i] / b[i]
	}
	return result
}

func linearBlue(colors []srgb.RGB) []float32 {
	values := make([]float32, len(colors))
	for i, color := range colors {
		values[i] = color.Linear().B
	}
	return values
}

func linearGreen(colors []srgb.RGB) []float32 {
	values := make([]float32, len(colors))
	for i, color := range colors {
		values[i] = color.Linear().G
	}
	return values
}

// correlationBetween - いずれかのスライスの値がすべて等しい場合は NaN を返す。NaN との比較は常に偽になるため、
// 呼び出し側では、期待する範囲にあることを条件とし、その否定で失敗させる。
func correlationBetween(a, b []float32) float64 {
	meanA, meanB := meanOf(a), meanOf(b)
	covariance := 0.0
	for i := range a {
		covariance += (float64(a[i]) - meanA) * (float64(b[i]) - meanB) / float64(len(a))
	}
	return covariance / (standardDeviationOf(a) * standardDeviationOf(b))
}

func shareBetween(values []float32, low, high float64) float64 {
	count := 0
	for _, value := range values {
		if float64(value) >= low && float64(value) <= high {
			count++
		}
	}
	return float64(count) / float64(len(values))
}

func valuesOnFlatTops(values, ao []float32) []float32 {
	var onTops []float32
	for i, value := range values {
		if ao[i] > 0.999 {
			onTops = append(onTops, value)
		}
	}
	return onTops
}

func relativeToMedian(values []float32) []float32 {
	median := slices.Sorted(slices.Values(values))[len(values)/2]
	return scaled(values, 0, 1/float64(median))
}

func meansOfColumns(values []float32, width int) []float32 {
	rows := len(values) / width
	means := make([]float32, width)
	for i, value := range values {
		means[i%width] += value / float32(rows)
	}
	return means
}

func meansOfRows(values []float32, width int) []float32 {
	means := make([]float32, len(values)/width)
	for i, value := range values {
		means[i/width] += value / float32(width)
	}
	return means
}

func leftHalfOf(values []float32, width int) []float32 {
	var result []float32
	for start := 0; start < len(values); start += width {
		result = append(result, values[start:start+width/2]...)
	}
	return result
}

func rightHalfOf(values []float32, width int) []float32 {
	var result []float32
	for start := 0; start < len(values); start += width {
		result = append(result, values[start+width/2:start+width]...)
	}
	return result
}

func TestStonesDoNotDependOnTheNumberOfWorkers(t *testing.T) {
	previous := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(previous)

	withOneWorker := generate(t, stoneSurface(), seed, tenMillimeterPixels)
	runtime.GOMAXPROCS(3)
	withThreeWorkers := generate(t, stoneSurface(), seed, tenMillimeterPixels)

	if !reflect.DeepEqual(withOneWorker, withThreeWorkers) {
		t.Error("the channels differ between 1 worker and 3 workers")
	}
}

func TestSeedRearrangesTheStonesInEveryChannel(t *testing.T) {
	first := generate(t, stoneSurface(), 1, quarterMeterOfOneMillimeterPixels)
	second := generate(t, stoneSurface(), 2, quarterMeterOfOneMillimeterPixels)

	tests := []struct {
		name          string
		first, second []float32
	}{
		{"height", first.HeightMillimeters, second.HeightMillimeters},
		{"red", red(first.Color), red(second.Color)},
		{"smoothness", first.Smoothness, second.Smoothness},
		{"AO", first.AO, second.AO},
	}
	for _, test := range tests {
		if correlation := correlationBetween(test.first, test.second); !(math.Abs(correlation) <= 0.2) {
			t.Errorf("the correlation between the %s of two seeds is %v; want about 0", test.name, correlation)
		}
	}
}

func TestStonesContinueAcrossTheTileBoundaries(t *testing.T) {
	alongV := func(values []float32, width int) (acrossBoundary, betweenNeighbors float64) {
		firstRow, secondRow, lastRow := values[:width], values[width:2*width], values[len(values)-width:]
		return rootMeanSquareDifference(lastRow, firstRow), rootMeanSquareDifference(firstRow, secondRow)
	}
	alongU := func(values []float32, width int) (acrossBoundary, betweenNeighbors float64) {
		return rootMeanSquareDifferenceOfColumns(values, width, width-1, 0), rootMeanSquareDifferenceOfColumns(values, width, 0, 1)
	}
	tests := []struct {
		name    string
		grid    surface.Grid
		changes func(values []float32, width int) (acrossBoundary, betweenNeighbors float64)
	}{
		{"along V", surface.Grid{Width: 2048, Height: 200, SizeU: 1.024, SizeV: 0.1}, alongV},
		{"along V of a tile of three stones", surface.Grid{Width: 2048, Height: 40, SizeU: 1.024, SizeV: 0.02}, alongV},
		{"along U", surface.Grid{Width: 200, Height: 2048, SizeU: 0.1, SizeV: 1.024, TileableU: true}, alongU},
		{"along U of a tile of three stones", surface.Grid{Width: 40, Height: 2048, SizeU: 0.02, SizeV: 1.024, TileableU: true}, alongU},
	}
	for _, test := range tests {
		generated := generate(t, stoneSurface(), seed, test.grid)

		channels := []struct {
			name   string
			values []float32
		}{
			{"height", generated.HeightMillimeters},
			{"red", red(generated.Color)},
			{"smoothness", generated.Smoothness},
			{"AO", generated.AO},
		}
		for _, channel := range channels {
			acrossBoundary, betweenNeighbors := test.changes(channel.values, test.grid.Width)
			if acrossBoundary == 0 || acrossBoundary > 1.5*betweenNeighbors {
				t.Errorf("%s: %s changes by %v across the tile boundary, but by %v between neighboring pixels", test.name, channel.name, acrossBoundary, betweenNeighbors)
			}
		}
	}
}

func TestStonesReachTheRightEdgeAsIfTheSurfaceWereWider(t *testing.T) {
	surfaceThatStonesDoNotDivide := surface.Grid{Width: 100, Height: 128, SizeU: 0.1, SizeV: 0.128}
	twiceAsWide := surface.Grid{Width: 200, Height: 128, SizeU: 0.2, SizeV: 0.128}

	narrow := generate(t, stoneSurface(), seed, surfaceThatStonesDoNotDivide)
	wide := generate(t, stoneSurface(), seed, twiceAsWide)

	if difference := largestDifference(narrow.HeightMillimeters, leftHalfOf(wide.HeightMillimeters, twiceAsWide.Width)); difference > 1e-5 {
		t.Errorf("the height differs from the same part of a wider surface by up to %v mm", difference)
	}
	if difference := largestDifference(narrow.AO, leftHalfOf(wide.AO, twiceAsWide.Width)); difference > 1e-5 {
		t.Errorf("the AO differs from the same part of a wider surface by up to %v", difference)
	}
}

func TestStonesLeaveTheSameGapsAtTheLeftEdgeAsInside(t *testing.T) {
	const columnsPerStone = 4
	fourStonesWide := surface.Grid{Width: 4 * columnsPerStone, Height: 32768, SizeU: 0.032, SizeV: 65.536}

	ao := generate(t, stoneSurface(), seed, fourStonesWide).AO

	means := meansOfColumns(ao, fourStonesWide.Width)
	atEdge, inside := meanOf(means[:columnsPerStone]), meanOf(means[columnsPerStone:])
	if math.Abs(atEdge-inside) > 0.005 {
		t.Errorf("the mean AO is %v within one stone of the left edge, but %v further inside", atEdge, inside)
	}
}

func TestStonePitchDoesNotShowInTheMeansOfColumnsAndRows(t *testing.T) {
	const pixelsPerStone = 4
	grid := surface.Grid{Width: 1024, Height: 1024, SizeU: 2.048, SizeV: 2.048}

	ao := generate(t, stoneSurface(), seed, grid).AO

	tests := []struct {
		name  string
		means []float32
	}{
		{"columns", meansOfColumns(ao, grid.Width)},
		{"rows", meansOfRows(ao, grid.Width)},
	}
	for _, test := range tests {
		oneStoneApart := correlationBetween(test.means[pixelsPerStone:], test.means[:len(test.means)-pixelsPerStone])
		if !(oneStoneApart <= 0.35) {
			t.Errorf("the correlation between the mean AO of %s one stone apart is %v; want at most 0.35", test.name, oneStoneApart)
		}
	}
}

func TestStoneColorAveragesToTheBaseColor(t *testing.T) {
	tests := []struct {
		name      string
		baseColor srgb.Color
	}{
		{"gray", baseColor},
		{"no green", srgb.Color{R: 0x4A, G: 0, B: 0x20}},
		{"black", srgb.Color{}},
	}
	for _, test := range tests {
		config := stoneSurface()
		config.Color.BaseColor = test.baseColor

		colors := generate(t, config, seed, quarterMeterOfOneMillimeterPixels).Color

		want := test.baseColor.RGB().Linear()
		assertValues(t, test.name+": mean linear color",
			[]float32{float32(meanOf(linearRed(colors))), float32(meanOf(linearGreen(colors))), float32(meanOf(linearBlue(colors)))},
			want.R, want.G, want.B)
	}
}

func TestStoneSmoothnessAveragesToTheProceduralSmoothness(t *testing.T) {
	smoothness := generate(t, stoneSurface(), seed, quarterMeterOfOneMillimeterPixels).Smoothness

	const want = 40.0 / 255
	if mean := meanOf(smoothness); math.Abs(mean-want) > 1e-5 {
		t.Errorf("the mean smoothness is %v; want %v", mean, want)
	}
}

func TestAOAndSmoothnessOfTheStonesFollowTheHeight(t *testing.T) {
	channels := generate(t, stoneSurface(), seed, quarterMeterOfOneMillimeterPixels)

	if correlation := correlationBetween(channels.HeightMillimeters, channels.AO); !(correlation >= 0.85) {
		t.Errorf("the correlation between the height and the AO is %v; want at least 0.85", correlation)
	}
	if correlation := correlationBetween(channels.HeightMillimeters, channels.Smoothness); !(correlation >= 0.65) {
		t.Errorf("the correlation between the height and the smoothness is %v; want at least 0.65", correlation)
	}
}

func TestStonesHaveFlatTopsAndNarrowGaps(t *testing.T) {
	height := generate(t, stoneSurface(), seed, quarterMeterOfOneMillimeterPixels).HeightMillimeters

	lowest, highest := rangeOf(height)
	fifthOfTheRange := (highest - lowest) / 5
	if share := shareBetween(height, highest-fifthOfTheRange, highest); share < 0.2 {
		t.Errorf("%v of the surface lies in the highest fifth of the height range; want at least 0.2", share)
	}
	if share := shareBetween(height, lowest, lowest+fifthOfTheRange); share > 0.1 {
		t.Errorf("%v of the surface lies in the lowest fifth of the height range; want at most 0.1", share)
	}
}

func TestExposureRevealsTheHueOfEachStone(t *testing.T) {
	deviationOfHue := func(exposure float64) float64 {
		config := stoneSurface()
		config.Height.Exposure = exposure
		colors := generate(t, config, seed, quarterMeterOfOneMillimeterPixels).Color
		return standardDeviationOf(ratioOf(linearBlue(colors), linearRed(colors)))
	}

	covered, partlyExposed, exposed := deviationOfHue(0), deviationOfHue(0.3), deviationOfHue(1)

	if covered > 1e-5 {
		t.Errorf("the ratio of blue to red deviates by %v at exposure 0; want 0", covered)
	}
	if partlyExposed < 0.01 || exposed < 1.5*partlyExposed {
		t.Errorf("the ratio of blue to red deviates by %v at exposure 0.3 and by %v at exposure 1; want at least 0.01 and 1.5 times as much", partlyExposed, exposed)
	}
}

func TestExposureWearsDownTheHighestStones(t *testing.T) {
	highestAt := func(exposure float64) float64 {
		config := stoneSurface()
		config.Height.Exposure = exposure
		_, highest := rangeOf(generate(t, config, seed, quarterMeterOfOneMillimeterPixels).HeightMillimeters)
		return highest
	}

	covered, partlyExposed, exposed := highestAt(0), highestAt(0.5), highestAt(1)

	if covered-partlyExposed < 0.05 || partlyExposed-exposed < 0.05 {
		t.Errorf("the highest stone rises to %v, %v and %v mm at exposure 0, 0.5 and 1; want each at least 0.05 mm lower than the one before", covered, partlyExposed, exposed)
	}
}

func generateWithExposureChange(t *testing.T, config surface.Config, grid surface.Grid, change surface.ExposureChange) surface.Channels {
	t.Helper()
	channels, failure := surface.GenerateBaseWithExposureChange(config, seed, grid, change)
	if failure != nil {
		t.Fatalf("GenerateBaseWithExposureChange failed at %s: %v", failure.ConfigPath, failure.Cause)
	}
	return channels
}

func onTheRightHalf(width int, change float64) surface.ExposureChange {
	return func(x, _ int) float64 {
		if x < width/2 {
			return 0
		}
		return change
	}
}

func TestExposureChangeAddsToTheExposureOfEachPixel(t *testing.T) {
	tests := []struct {
		name                   string
		change, wantOnTheRight float64
	}{
		{"raised", 0.2, 0.9},
		{"lowered", -0.3, 0.4},
		{"raised beyond 1", 0.5, 1},
		{"lowered below 0", -0.9, 0},
	}
	grid := quarterMeterOfOneMillimeterPixels
	unchanged := generate(t, stoneSurface(), seed, grid)
	for _, test := range tests {
		evenlyExposed := stoneSurface()
		evenlyExposed.Height.Exposure = test.wantOnTheRight
		wantOnTheRight := generate(t, evenlyExposed, seed, grid)

		channels := generateWithExposureChange(t, stoneSurface(), grid, onTheRightHalf(grid.Width, test.change))

		if difference := largestDifference(leftHalfOf(channels.HeightMillimeters, grid.Width), leftHalfOf(unchanged.HeightMillimeters, grid.Width)); difference != 0 {
			t.Errorf("%s: the height of the pixels without a change differs by up to %v mm", test.name, difference)
		}
		if difference := largestDifference(rightHalfOf(channels.HeightMillimeters, grid.Width), rightHalfOf(wantOnTheRight.HeightMillimeters, grid.Width)); difference > 1e-5 {
			t.Errorf("%s: the height differs from that at exposure %v by up to %v mm", test.name, test.wantOnTheRight, difference)
		}
	}
}

func TestExposureChangeRevealsTheHueOfTheStones(t *testing.T) {
	grid := quarterMeterOfOneMillimeterPixels
	covered := stoneSurface()
	covered.Height.Exposure = 0

	colors := generateWithExposureChange(t, covered, grid, onTheRightHalf(grid.Width, 0.3)).Color

	hue := ratioOf(linearBlue(colors), linearRed(colors))
	unchanged, exposed := standardDeviationOf(leftHalfOf(hue, grid.Width)), standardDeviationOf(rightHalfOf(hue, grid.Width))
	if unchanged > 1e-5 || exposed < 0.01 {
		t.Errorf("the ratio of blue to red deviates by %v without a change and by %v where the exposure is raised by 0.3; want 0 and at least 0.01", unchanged, exposed)
	}
}

func TestExposureChangeHasNoEffectWithoutStones(t *testing.T) {
	unchanged := generate(t, proceduralSurface(), seed, tenMillimeterPixels)

	channels := generateWithExposureChange(t, proceduralSurface(), tenMillimeterPixels, func(_, _ int) float64 { return 1 })

	if !reflect.DeepEqual(channels, unchanged) {
		t.Error("the exposure change changed the channels of a surface without stones")
	}
}

func TestSpeckAmountsAreTheSharesOfBrightAndDarkStones(t *testing.T) {
	halfMeterOfOneMillimeterPixels := surface.Grid{Width: 512, Height: 512, SizeU: 0.512, SizeV: 0.512}
	config := stoneSurface()
	config.Height.Exposure = 1
	config.Color.BrightSpeckAmount, config.Color.DarkSpeckAmount = 0, 0
	plain := generate(t, config, seed, halfMeterOfOneMillimeterPixels)
	tests := []struct {
		name                     string
		brightAmount, darkAmount float64
	}{
		{"bright stones only", 0.2, 0},
		{"dark stones only", 0, 0.2},
		{"more dark stones than bright stones", 0.1, 0.3},
	}
	for _, test := range tests {
		config.Color.BrightSpeckAmount, config.Color.DarkSpeckAmount = test.brightAmount, test.darkAmount

		specked := generate(t, config, seed, halfMeterOfOneMillimeterPixels)

		change := relativeToMedian(valuesOnFlatTops(ratioOf(linearRed(specked.Color), linearRed(plain.Color)), plain.AO))
		if share := shareBetween(change, 1.2, math.Inf(1)); math.Abs(share-test.brightAmount) > 0.04 {
			t.Errorf("%s: %v of the stone tops are brighter than without specks; want %v", test.name, share, test.brightAmount)
		}
		if share := shareBetween(change, 0, 0.8); math.Abs(share-test.darkAmount) > 0.04 {
			t.Errorf("%s: %v of the stone tops are darker than without specks; want %v", test.name, share, test.darkAmount)
		}
	}
}

func TestSpeckHueVariationHasNoEffectOnStones(t *testing.T) {
	config := stoneSurface()
	config.Color.SpeckHueVariation = 5

	channels := generate(t, config, seed, tenMillimeterPixels)

	if !reflect.DeepEqual(channels, generate(t, stoneSurface(), seed, tenMillimeterPixels)) {
		t.Error("the hue variation of specks changed the channels of the stones")
	}
}

func TestStoneIntensityMultipliesOnlyTheHeight(t *testing.T) {
	config := stoneSurface()
	unit := generate(t, config, seed, tenMillimeterPixels)

	config.Height.Intensity = 2.5
	amplified := generate(t, config, seed, tenMillimeterPixels)
	config.Height.Intensity = 0
	flat := generate(t, config, seed, tenMillimeterPixels)

	if difference := largestDifference(amplified.HeightMillimeters, scaled(unit.HeightMillimeters, 0, 2.5)); difference > 1e-5 {
		t.Errorf("the height at intensity 2.5 differs from 2.5 times the height at intensity 1 by %v mm", difference)
	}
	if lowest, highest := rangeOf(flat.HeightMillimeters); lowest != 0 || highest != 0 {
		t.Errorf("the height at intensity 0 ranges from %v to %v mm; want 0", lowest, highest)
	}
	if !reflect.DeepEqual(amplified.Color, unit.Color) || !reflect.DeepEqual(flat.Color, unit.Color) {
		t.Error("the color changes with the intensity")
	}
	if !reflect.DeepEqual(amplified.Smoothness, unit.Smoothness) || !reflect.DeepEqual(flat.Smoothness, unit.Smoothness) {
		t.Error("the smoothness changes with the intensity")
	}
	if !reflect.DeepEqual(amplified.AO, unit.AO) || !reflect.DeepEqual(flat.AO, unit.AO) {
		t.Error("the AO changes with the intensity")
	}
}

func TestGrainSizeScalesTheStonesAndTheirHeightWithoutChangingTheOtherChannels(t *testing.T) {
	coarse := stoneSurface()
	fine := stoneSurface()
	fine.GrainMillimeters = 2
	for _, tileable := range []bool{false, true} {
		eightMillimeterStones := generate(t, coarse, seed, surface.Grid{Width: 64, Height: 48, SizeU: 0.64, SizeV: 0.48, TileableU: tileable})
		twoMillimeterStones := generate(t, fine, seed, surface.Grid{Width: 64, Height: 48, SizeU: 0.16, SizeV: 0.12, TileableU: tileable})

		tests := []struct {
			name      string
			got, want []float32
		}{
			{"height", twoMillimeterStones.HeightMillimeters, scaled(eightMillimeterStones.HeightMillimeters, 0, 0.25)},
			{"red", red(twoMillimeterStones.Color), red(eightMillimeterStones.Color)},
			{"smoothness", twoMillimeterStones.Smoothness, eightMillimeterStones.Smoothness},
			{"AO", twoMillimeterStones.AO, eightMillimeterStones.AO},
		}
		for _, test := range tests {
			if difference := largestDifference(test.got, test.want); difference > 1e-5 {
				t.Errorf("tileable %v: %s of 2 mm stones on a quarter of the size differs from the expected value by %v", tileable, test.name, difference)
			}
		}
	}
}

func TestStonesOfCoarsePixelsAreTheAverageOfTheFinePixelsTheyCover(t *testing.T) {
	tests := []struct {
		name                    string
		grainMillimeters        float64
		coarseGrid, fineGrid    surface.Grid
		blockWidth, blockHeight int
	}{
		{
			"pixels as large as the stones", 10,
			surface.Grid{Width: 64, Height: 48, SizeU: 0.64, SizeV: 0.48},
			surface.Grid{Width: 128, Height: 96, SizeU: 0.64, SizeV: 0.48},
			2, 2,
		},
		{
			"pixels whose ratio to the stones is not exact in floating point", 6,
			surface.Grid{Width: 60, Height: 60, SizeU: 0.54, SizeV: 0.54},
			surface.Grid{Width: 120, Height: 120, SizeU: 0.54, SizeV: 0.54},
			2, 2,
		},
		{
			"fine pixels twice as high as wide", 10,
			surface.Grid{Width: 64, Height: 48, SizeU: 0.64, SizeV: 0.48},
			surface.Grid{Width: 128, Height: 48, SizeU: 0.64, SizeV: 0.48},
			2, 1,
		},
		{
			"stones spaced wider along V than along U", 10,
			surface.Grid{Width: 32, Height: 1, SizeU: 0.64, SizeV: 0.012},
			surface.Grid{Width: 64, Height: 2, SizeU: 0.64, SizeV: 0.012},
			2, 2,
		},
	}
	for _, test := range tests {
		config := stoneSurface()
		config.GrainMillimeters = test.grainMillimeters

		coarse := generate(t, config, seed, test.coarseGrid)
		fine := generate(t, config, seed, test.fineGrid)

		channels := []struct {
			name         string
			coarse, fine []float32
		}{
			{"height", coarse.HeightMillimeters, fine.HeightMillimeters},
			{"linear red", linearRed(coarse.Color), linearRed(fine.Color)},
			{"smoothness", coarse.Smoothness, fine.Smoothness},
			{"AO", coarse.AO, fine.AO},
		}
		for _, channel := range channels {
			averaged := averagedOverBlocks(channel.fine, test.fineGrid.Width, test.fineGrid.Height, test.blockWidth, test.blockHeight)
			if difference := largestDifference(channel.coarse, averaged); difference > 1e-5 {
				t.Errorf("%s: %s of a coarse pixel differs from the average of its fine pixels by %v", test.name, channel.name, difference)
			}
		}
	}
}

func TestImagesReplaceTheChannelsOfTheStonesExceptTheHeight(t *testing.T) {
	config := flatSurfaceWithImages(0.32, 0.24, withoutSeamBlend)
	config.Color = colorImage(imagetest.Gray(t, []uint8{40, 200}))
	config.Smoothness = surface.Scalar{Source: surface.ScalarImage, Image: luminanceOf(imagetest.Gray(t, []uint8{0, 102}))}
	config.AO = surface.Scalar{Source: surface.ScalarImage, Image: luminanceOf(imagetest.Gray(t, []uint8{51, 255}))}
	imagesOnly := generate(t, config, seed, tenMillimeterPixels)
	stonesOnly := generate(t, stoneSurface(), seed, tenMillimeterPixels)

	config.Height = stoneSurface().Height
	channels := generate(t, config, seed, tenMillimeterPixels)

	if !reflect.DeepEqual(channels.HeightMillimeters, stonesOnly.HeightMillimeters) {
		t.Error("the height differs from the height of the stones without images")
	}
	if !reflect.DeepEqual(channels.Color, imagesOnly.Color) {
		t.Error("the color differs from the color of the image")
	}
	if !reflect.DeepEqual(channels.Smoothness, imagesOnly.Smoothness) {
		t.Error("the smoothness differs from the smoothness of the image")
	}
	if !reflect.DeepEqual(channels.AO, imagesOnly.AO) {
		t.Error("the AO differs from the AO of the image")
	}
}

func TestVariationChangesTheStonesAsMuchAsAFlatSurface(t *testing.T) {
	overlaid := variation(0.2, 0.2, 0.05, 0.02)
	flat := generate(t, flatSurface(0, 0), seed, tenMillimeterPixels)
	variedFlat := generate(t, flatSurfaceWithVariations(overlaid), seed, tenMillimeterPixels)
	config := stoneSurface()
	stones := generate(t, config, seed, tenMillimeterPixels)

	config.Variations = []surface.Variation{overlaid}
	variedStones := generate(t, config, seed, tenMillimeterPixels)

	brightness := scaled(ratioOf(linearRed(variedStones.Color), linearRed(stones.Color)), -1, 1)
	if difference := largestDifference(brightness, brightnessChange(variedFlat)); difference > 1e-5 {
		t.Errorf("the change of the brightness differs from that of a flat surface by %v", difference)
	}
	smoothness := difference(variedStones.Smoothness, stones.Smoothness)
	if difference := largestDifference(smoothness, difference(variedFlat.Smoothness, flat.Smoothness)); difference > 1e-5 {
		t.Errorf("the change of the smoothness differs from that of a flat surface by %v", difference)
	}
}
