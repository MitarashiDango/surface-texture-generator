package surface_test

import (
	"math"
	"reflect"
	"runtime"
	"testing"

	"github.com/MitarashiDango/surface-texture-generator/internal/srgb"
	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
)

const seed = 42

var (
	baseColor = srgb.Color{R: 0x4A, G: 0x48, B: 0x44}

	tenMillimeterPixels = surface.Grid{Width: 64, Height: 48, SizeU: 0.64, SizeV: 0.48}
	oneMillimeterPixels = surface.Grid{Width: 96, Height: 96, SizeU: 0.096, SizeV: 0.096}
)

func proceduralSurface() surface.Config {
	return surface.Config{
		GrainMillimeters: surface.DefaultGrainMillimeters,
		Color:            surface.Color{Source: surface.ColorProcedural, BaseColor: baseColor},
		Height:           surface.Height{Source: surface.HeightNoise, Style: surface.NoiseStandard, Intensity: 1},
		Smoothness:       surface.Scalar{Source: surface.ScalarProcedural},
		AO:               surface.Scalar{Source: surface.ScalarProcedural},
	}
}

func flatSurface(brightSpeckAmount, darkSpeckAmount float64) surface.Config {
	config := proceduralSurface()
	config.Height = surface.Height{Source: surface.HeightNone}
	config.Color.BrightSpeckAmount = brightSpeckAmount
	config.Color.DarkSpeckAmount = darkSpeckAmount
	return config
}

func cubicSurface() surface.Config {
	config := proceduralSurface()
	config.Height.Interpolation = surface.InterpolationCubic
	return config
}

func tintedSpecks(brightSpeckAmount, darkSpeckAmount, hueVariation float64) surface.Config {
	config := flatSurface(brightSpeckAmount, darkSpeckAmount)
	config.Color.SpeckHueVariation = hueVariation
	return config
}

func relativeChange(values, original []float32) []float32 {
	change := make([]float32, len(values))
	for i, value := range values {
		change[i] = value/original[i] - 1
	}
	return change
}

func generate(t *testing.T, config surface.Config, seed int32, grid surface.Grid) surface.Channels {
	t.Helper()
	channels, failure := surface.Generate(config, seed, grid)
	if failure != nil {
		t.Fatalf("Generate failed at %s: %v", failure.ConfigPath, failure.Cause)
	}
	return channels
}

func red(colors []srgb.RGB) []float32 {
	values := make([]float32, len(colors))
	for i, color := range colors {
		values[i] = color.R
	}
	return values
}

func linearRed(colors []srgb.RGB) []float32 {
	values := make([]float32, len(colors))
	for i, color := range colors {
		values[i] = color.Linear().R
	}
	return values
}

func green(colors []srgb.RGB) []float32 {
	values := make([]float32, len(colors))
	for i, color := range colors {
		values[i] = color.G
	}
	return values
}

func blue(colors []srgb.RGB) []float32 {
	values := make([]float32, len(colors))
	for i, color := range colors {
		values[i] = color.B
	}
	return values
}

func meanOf(values []float32) float64 {
	sum := 0.0
	for _, value := range values {
		sum += float64(value)
	}
	return sum / float64(len(values))
}

func standardDeviationOf(values []float32) float64 {
	mean := meanOf(values)
	sumOfSquares := 0.0
	for _, value := range values {
		sumOfSquares += (float64(value) - mean) * (float64(value) - mean)
	}
	return math.Sqrt(sumOfSquares / float64(len(values)))
}

func withinRatio(got, want, ratio float64) bool {
	return math.Abs(got-want) <= want*ratio
}

func rangeOf(values []float32) (lowest, highest float64) {
	lowest, highest = math.Inf(1), math.Inf(-1)
	for _, value := range values {
		lowest, highest = min(lowest, float64(value)), max(highest, float64(value))
	}
	return lowest, highest
}

func largestDifference(a, b []float32) float64 {
	largest := 0.0
	for i := range a {
		largest = max(largest, math.Abs(float64(a[i])-float64(b[i])))
	}
	return largest
}

func rootMeanSquareDifference(a, b []float32) float64 {
	sum := 0.0
	for i := range a {
		difference := float64(a[i]) - float64(b[i])
		sum += difference * difference
	}
	return math.Sqrt(sum / float64(len(a)))
}

func scaled(values []float32, offset, factor float64) []float32 {
	result := make([]float32, len(values))
	for i, value := range values {
		result[i] = float32(offset + float64(value)*factor)
	}
	return result
}

func averagedOverBlocks(values []float32, width, height, blockWidth, blockHeight int) []float32 {
	averaged := make([]float32, (width/blockWidth)*(height/blockHeight))
	for y := range height {
		for x := range width {
			averaged[(y/blockHeight)*(width/blockWidth)+x/blockWidth] += values[y*width+x] / float32(blockWidth*blockHeight)
		}
	}
	return averaged
}

func TestGenerateReturnsTheSameChannelsForTheSameInput(t *testing.T) {
	config := proceduralSurface()
	config.Color.BrightSpeckAmount = 0.05

	first := generate(t, config, seed, tenMillimeterPixels)
	second := generate(t, config, seed, tenMillimeterPixels)

	if !reflect.DeepEqual(first, second) {
		t.Error("two runs with the same input returned different channels")
	}
}

func TestGenerateDoesNotDependOnTheNumberOfWorkers(t *testing.T) {
	config := proceduralSurface()
	config.Color.BrightSpeckAmount = 0.05
	previous := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(previous)

	withOneWorker := generate(t, config, seed, tenMillimeterPixels)
	runtime.GOMAXPROCS(3)
	withThreeWorkers := generate(t, config, seed, tenMillimeterPixels)

	if !reflect.DeepEqual(withOneWorker, withThreeWorkers) {
		t.Error("the channels differ between 1 worker and 3 workers")
	}
}

func TestSeedChangesEveryChannel(t *testing.T) {
	config := proceduralSurface()
	config.Color.BrightSpeckAmount = 0.05

	first := generate(t, config, 1, tenMillimeterPixels)
	second := generate(t, config, 2, tenMillimeterPixels)

	if reflect.DeepEqual(first.Color, second.Color) {
		t.Error("the color is the same for different seeds")
	}
	if reflect.DeepEqual(first.HeightMillimeters, second.HeightMillimeters) {
		t.Error("the height is the same for different seeds")
	}
	if reflect.DeepEqual(first.Smoothness, second.Smoothness) {
		t.Error("the smoothness is the same for different seeds")
	}
	if reflect.DeepEqual(first.AO, second.AO) {
		t.Error("the AO is the same for different seeds")
	}
}

func TestNoiseIntensityMultipliesTheHeight(t *testing.T) {
	config := proceduralSurface()
	unit := generate(t, config, seed, tenMillimeterPixels).HeightMillimeters

	config.Height.Intensity = 2.5
	amplified := generate(t, config, seed, tenMillimeterPixels).HeightMillimeters
	config.Height.Intensity = 0
	flat := generate(t, config, seed, tenMillimeterPixels).HeightMillimeters

	if lowest, highest := rangeOf(unit); highest-lowest < 0.5 {
		t.Errorf("the height at intensity 1 spans %v mm; want visible relief", highest-lowest)
	}
	if difference := largestDifference(amplified, scaled(unit, 0, 2.5)); difference > 1e-5 {
		t.Errorf("the height at intensity 2.5 differs from 2.5 times the height at intensity 1 by %v mm", difference)
	}
	if lowest, highest := rangeOf(flat); lowest != 0 || highest != 0 {
		t.Errorf("the height at intensity 0 ranges from %v to %v mm; want 0", lowest, highest)
	}
}

func TestNoiseStyleSetsTheStrengthOfTheReliefAtFineAndCoarseScales(t *testing.T) {
	grainSizedPixels := surface.Grid{Width: 512, Height: 512, SizeU: 4.096, SizeV: 4.096}
	pixelsOfSixteenGrains := surface.Grid{Width: 32, Height: 32, SizeU: 4.096, SizeV: 4.096}
	tests := []struct {
		style                          surface.NoiseStyle
		wantFineDeviationMillimeters   float64
		wantCoarseDeviationMillimeters float64
	}{
		{surface.NoiseSmooth, 0.1100, 0.0615},
		{surface.NoiseStandard, 0.6963, 0.1605},
		{surface.NoiseAggregate, 0.8464, 0.1952},
		{surface.NoiseCoarse, 0.6180, 0.1851},
		{surface.NoiseWorn, 0.8980, 0.2130},
		{surface.NoiseConcrete, 0.5303, 0.0995},
	}
	for _, test := range tests {
		config := proceduralSurface()
		config.Height.Style = test.style

		fine := standardDeviationOf(generate(t, config, seed, grainSizedPixels).HeightMillimeters)
		coarse := standardDeviationOf(generate(t, config, seed, pixelsOfSixteenGrains).HeightMillimeters)

		if !withinRatio(fine, test.wantFineDeviationMillimeters, 0.01) {
			t.Errorf("%s: the height deviates by %.4f mm at grain-sized pixels; want %.4f", test.style, fine, test.wantFineDeviationMillimeters)
		}
		if !withinRatio(coarse, test.wantCoarseDeviationMillimeters, 0.01) {
			t.Errorf("%s: the height deviates by %.4f mm at pixels of 16 grains; want %.4f", test.style, coarse, test.wantCoarseDeviationMillimeters)
		}
	}
}

func TestCubicInterpolationChangesTheHeightButNotTheSmoothnessAndTheAO(t *testing.T) {
	linear := generate(t, proceduralSurface(), seed, oneMillimeterPixels)
	cubic := generate(t, cubicSurface(), seed, oneMillimeterPixels)

	if difference := rootMeanSquareDifference(cubic.HeightMillimeters, linear.HeightMillimeters); difference < 0.01 {
		t.Errorf("the height differs from linear interpolation by %v mm; want at least 0.01", difference)
	}
	if !reflect.DeepEqual(cubic.Smoothness, linear.Smoothness) {
		t.Error("the smoothness changes with the interpolation of the height")
	}
	if !reflect.DeepEqual(cubic.AO, linear.AO) {
		t.Error("the AO changes with the interpolation of the height")
	}
}

func largestBend(values []float32, width, firstPixel, pixelsPerGrain int) float64 {
	largest := 0.0
	for rowStart := 0; rowStart < len(values); rowStart += width {
		for start := firstPixel; start+pixelsPerGrain <= width; start += pixelsPerGrain {
			span := values[rowStart+start:][:pixelsPerGrain]
			middle := float64(span[pixelsPerGrain/2-1]) + float64(span[pixelsPerGrain/2])
			ends := float64(span[0]) + float64(span[pixelsPerGrain-1])
			largest = max(largest, math.Abs(middle-ends)/2)
		}
	}
	return largest
}

func TestSmoothnessAndAOBendOnlyAtTheCentersOfTheGrains(t *testing.T) {
	const pixelsPerGrain = 32
	grid := surface.Grid{Width: 256, Height: 256, SizeU: 0.064, SizeV: 0.064}

	generated := generate(t, proceduralSurface(), seed, grid)

	channels := []struct {
		name   string
		values []float32
	}{
		{"smoothness", generated.Smoothness},
		{"AO", generated.AO},
	}
	for _, channel := range channels {
		atCenters := largestBend(channel.values, grid.Width, 0, pixelsPerGrain)
		betweenCenters := largestBend(channel.values, grid.Width, pixelsPerGrain/2, pixelsPerGrain)
		if betweenCenters > atCenters/10 {
			t.Errorf("%s bends by up to %v between the centers of the grains and by up to %v at the centers; want a straight line between the centers", channel.name, betweenCenters, atCenters)
		}
	}
}

func largestChangeOfSlope(values []float32, width, height, stepX, stepY int) float64 {
	step := stepY*width + stepX
	largest := 0.0
	for y := stepY; y < height-stepY; y++ {
		for x := stepX; x < width-stepX; x++ {
			i := y*width + x
			largest = max(largest, math.Abs(float64(values[i+step]-values[i])-float64(values[i]-values[i-step])))
		}
	}
	return largest
}

func TestCubicInterpolationSpreadsTheChangeOfSlopeOverThePixelsOfAGrain(t *testing.T) {
	grid := surface.Grid{Width: 256, Height: 256, SizeU: 0.064, SizeV: 0.064}
	linear := generate(t, proceduralSurface(), seed, grid).HeightMillimeters
	cubic := generate(t, cubicSurface(), seed, grid).HeightMillimeters
	tests := []struct {
		direction    string
		stepX, stepY int
	}{
		{"U", 1, 0},
		{"V", 0, 1},
	}
	for _, test := range tests {
		atOnce := largestChangeOfSlope(linear, grid.Width, grid.Height, test.stepX, test.stepY)
		spread := largestChangeOfSlope(cubic, grid.Width, grid.Height, test.stepX, test.stepY)
		if spread > atOnce/3 {
			t.Errorf("along %s, the slope changes by up to %v mm between pixels with cubic interpolation and %v mm with linear interpolation; want at most a third", test.direction, spread, atOnce)
		}
	}
}

func TestCubicInterpolationAtTheLeftEdgeDoesNotDependOnTheRightEdge(t *testing.T) {
	narrow := surface.Grid{Width: 128, Height: 128, SizeU: 0.128, SizeV: 0.128}
	wide := surface.Grid{Width: 256, Height: 128, SizeU: 0.256, SizeV: 0.128}

	heightOfNarrow := generate(t, cubicSurface(), seed, narrow).HeightMillimeters
	heightOfWide := generate(t, cubicSurface(), seed, wide).HeightMillimeters

	samePartOfWide := leftHalfOf(leftHalfOf(heightOfWide, wide.Width), narrow.Width)
	if difference := largestDifference(leftHalfOf(heightOfNarrow, narrow.Width), samePartOfWide); difference > 1e-5 {
		t.Errorf("the height of the left half differs from the same part of a wider surface by up to %v mm", difference)
	}
}

func TestColorIsTheBaseColorShadedByTheHeightAboveItsMean(t *testing.T) {
	channels := generate(t, proceduralSurface(), seed, tenMillimeterPixels)

	base := baseColor.RGB()
	meanHeight := meanOf(channels.HeightMillimeters)
	if difference := largestDifference(red(channels.Color), scaled(channels.HeightMillimeters, float64(base.R)-0.0278*meanHeight, 0.0278)); difference > 1e-5 {
		t.Errorf("red differs from base + 0.0278 per mm above the mean height by %v", difference)
	}
	if difference := largestDifference(green(channels.Color), scaled(channels.HeightMillimeters, float64(base.G)-0.0264*meanHeight, 0.0264)); difference > 1e-5 {
		t.Errorf("green differs from base + 0.0264 per mm above the mean height by %v", difference)
	}
	if difference := largestDifference(blue(channels.Color), scaled(channels.HeightMillimeters, float64(base.B)-0.0244*meanHeight, 0.0244)); difference > 1e-5 {
		t.Errorf("blue differs from base + 0.0244 per mm above the mean height by %v", difference)
	}
}

func TestHeightSourceNoneGivesAFlatSurfaceWithoutShading(t *testing.T) {
	channels := generate(t, flatSurface(0, 0), seed, tenMillimeterPixels)

	if lowest, highest := rangeOf(channels.HeightMillimeters); lowest != 0 || highest != 0 {
		t.Errorf("the height ranges from %v to %v mm; want 0", lowest, highest)
	}
	for i, color := range channels.Color {
		if color != baseColor.RGB() {
			t.Fatalf("color[%d] = %v; want the base color %v", i, color, baseColor.RGB())
		}
	}
}

func TestSpecksChangeTheBrightnessOfTheGrainsTheyCover(t *testing.T) {
	base := float64(baseColor.RGB().R)
	tests := []struct {
		name                     string
		brightAmount, darkAmount float64
		wantLowest, wantHighest  float64
	}{
		{"bright specks only", 0.05, 0, base, base + 0.12},
		{"dark specks only", 0, 0.05, base - 0.09, base},
		{"both", 0.05, 0.05, base - 0.09, base + 0.12},
	}
	for _, test := range tests {
		channels := generate(t, flatSurface(test.brightAmount, test.darkAmount), seed, oneMillimeterPixels)

		lowest, highest := rangeOf(red(channels.Color))
		if math.Abs(lowest-test.wantLowest) > 1e-5 || math.Abs(highest-test.wantHighest) > 1e-5 {
			t.Errorf("%s: red ranges from %v to %v; want %v to %v", test.name, lowest, highest, test.wantLowest, test.wantHighest)
		}
	}
}

func TestSpeckHueVariationChangesOnlyTheRedAndTheBlueOfTheSpecks(t *testing.T) {
	plain := generate(t, tintedSpecks(0.1, 0.1, 0), seed, oneMillimeterPixels)
	tinted := generate(t, tintedSpecks(0.1, 0.1, 5), seed, oneMillimeterPixels)

	if difference := largestDifference(green(tinted.Color), green(plain.Color)); difference != 0 {
		t.Errorf("green changes by up to %v; want no change", difference)
	}
	if difference := largestDifference(red(tinted.Color), red(plain.Color)); difference < 0.01 {
		t.Errorf("red changes by at most %v; want a visible change", difference)
	}
	if difference := largestDifference(blue(tinted.Color), blue(plain.Color)); difference < 0.01 {
		t.Errorf("blue changes by at most %v; want a visible change", difference)
	}
	for i, color := range plain.Color {
		if color == baseColor.RGB() && tinted.Color[i] != color {
			t.Fatalf("color[%d] = %v without a speck; want the base color %v", i, tinted.Color[i], color)
		}
	}
}

func TestSpeckHueVariationShiftsRedAndBlueInOppositeDirectionsUpToTheirLimits(t *testing.T) {
	grid := surface.Grid{Width: 512, Height: 512, SizeU: 0.256, SizeV: 0.256}
	const largestRedShift, largestBlueShift = 0.05, 0.07
	tests := []struct {
		name                     string
		brightAmount, darkAmount float64
	}{
		{"bright specks", 1, 0},
		{"dark specks", 0, 1},
	}
	for _, test := range tests {
		plain := generate(t, tintedSpecks(test.brightAmount, test.darkAmount, 0), seed, grid).Color
		tinted := generate(t, tintedSpecks(test.brightAmount, test.darkAmount, 1), seed, grid).Color

		redShift := relativeChange(linearRed(tinted), linearRed(plain))
		blueShift := relativeChange(linearBlue(tinted), linearBlue(plain))

		if lowest, highest := rangeOf(redShift); math.Abs(lowest+largestRedShift) > 0.001 || math.Abs(highest-largestRedShift) > 0.001 {
			t.Errorf("%s: red shifts by %v to %v; want -0.05 to 0.05", test.name, lowest, highest)
		}
		if difference := largestDifference(blueShift, scaled(redShift, 0, -largestBlueShift/largestRedShift)); difference > 1e-5 {
			t.Errorf("%s: blue differs from -1.4 times the shift of red by up to %v", test.name, difference)
		}
	}
}

func TestSpeckHueVariationMultipliesTheShiftOfEachSpeck(t *testing.T) {
	plain := linearRed(generate(t, tintedSpecks(1, 0, 0), seed, oneMillimeterPixels).Color)
	unit := relativeChange(linearRed(generate(t, tintedSpecks(1, 0, 1), seed, oneMillimeterPixels).Color), plain)
	largest := relativeChange(linearRed(generate(t, tintedSpecks(1, 0, 5), seed, oneMillimeterPixels).Color), plain)

	if difference := largestDifference(largest, scaled(unit, 0, 5)); difference > 1e-5 {
		t.Errorf("the shift of red at a variation of 5 differs from 5 times the shift at 1 by up to %v", difference)
	}
}

func TestSpecksHaveEvenlyDistributedHuesOfTheirOwn(t *testing.T) {
	thousandGrains := surface.Grid{Width: 1024, Height: 1024, SizeU: 0.256, SizeV: 0.256}
	plain := linearRed(generate(t, tintedSpecks(1, 0, 0), seed, thousandGrains).Color)
	tinted := linearRed(generate(t, tintedSpecks(1, 0, 1), seed, thousandGrains).Color)

	deviationOfAnEvenDistribution := 0.05 / math.Sqrt(3)
	if deviation := standardDeviationOf(relativeChange(tinted, plain)); !withinRatio(deviation, deviationOfAnEvenDistribution, 0.05) {
		t.Errorf("the shift of red deviates by %v; want %v", deviation, deviationOfAnEvenDistribution)
	}
}

func TestSpeckHuesCancelOutOnAverage(t *testing.T) {
	thousandGrains := surface.Grid{Width: 256, Height: 256, SizeU: 0.256, SizeV: 0.256}
	tests := []struct {
		name                     string
		brightAmount, darkAmount float64
	}{
		{"bright specks", 0.5, 0},
		{"dark specks", 0, 0.5},
	}
	for _, test := range tests {
		plain := linearRed(generate(t, tintedSpecks(test.brightAmount, test.darkAmount, 0), seed, thousandGrains).Color)
		tinted := linearRed(generate(t, tintedSpecks(test.brightAmount, test.darkAmount, 1), seed, thousandGrains).Color)

		if mean := meanOf(relativeChange(tinted, plain)); math.Abs(mean) > 0.003 {
			t.Errorf("%s: red shifts by %v on average; want about 0", test.name, mean)
		}
	}
}

func TestSpeckHuesAreDecidedByTheSeed(t *testing.T) {
	config := tintedSpecks(1, 0, 1)

	first := generate(t, config, 1, oneMillimeterPixels).Color
	again := generate(t, config, 1, oneMillimeterPixels).Color
	second := generate(t, config, 2, oneMillimeterPixels).Color

	if !reflect.DeepEqual(first, again) {
		t.Error("the color differs between two runs with the same seed")
	}
	if reflect.DeepEqual(first, second) {
		t.Error("the color is the same for different seeds")
	}
}

func TestSpeckAmountIsTheShareOfTheAreaTheSpecksCover(t *testing.T) {
	fourMeterSquare := surface.Grid{Width: 64, Height: 64, SizeU: 4, SizeV: 4}
	tests := []struct {
		name                     string
		brightAmount, darkAmount float64
		speckOffset              float32
	}{
		{"bright specks", 0.05, 0, 0.12},
		{"dark specks", 0, 0.05, -0.09},
	}
	for _, test := range tests {
		channels := generate(t, flatSurface(test.brightAmount, test.darkAmount), seed, fourMeterSquare)

		base := baseColor.RGB()
		speck := base.Add(srgb.RGB{R: test.speckOffset, G: test.speckOffset, B: test.speckOffset})
		coveredShare := (meanOf(linearRed(channels.Color)) - float64(base.Linear().R)) / float64(speck.Linear().R-base.Linear().R)
		if coveredShare < 0.048 || coveredShare > 0.052 {
			t.Errorf("%s cover %.4f of the area; want about 0.05", test.name, coveredShare)
		}
	}
}

func TestSpecksReachEveryEdgeOfTheSurface(t *testing.T) {
	gridThatGrainsDoNotDivide := surface.Grid{Width: 50, Height: 40, SizeU: 0.5, SizeV: 0.3}

	channels := generate(t, flatSurface(1, 0), seed, gridThatGrainsDoNotDivide)

	want := float64(baseColor.RGB().R) + 0.12
	if lowest, highest := rangeOf(red(channels.Color)); math.Abs(lowest-want) > 1e-5 || math.Abs(highest-want) > 1e-5 {
		t.Errorf("red ranges from %v to %v when bright specks cover everything; want %v at every pixel", lowest, highest, want)
	}
}

func TestSmoothnessAndAOAverageToTheirConstantsOverLargePixels(t *testing.T) {
	halfMeterPixels := surface.Grid{Width: 16, Height: 16, SizeU: 8, SizeV: 8}
	const halfAn8BitStep = 0.5 / 255

	channels := generate(t, flatSurface(0, 0), seed, halfMeterPixels)

	const smoothness = 40.0 / 255
	if lowest, highest := rangeOf(channels.Smoothness); lowest < smoothness-halfAn8BitStep || highest > smoothness+halfAn8BitStep {
		t.Errorf("smoothness ranges from %v to %v; want %v within half an 8-bit step", lowest, highest, smoothness)
	}
	const ao = 248.0 / 255
	if lowest, highest := rangeOf(channels.AO); lowest < ao-halfAn8BitStep || highest > ao+halfAn8BitStep {
		t.Errorf("AO ranges from %v to %v; want %v within half an 8-bit step", lowest, highest, ao)
	}
}

func TestSmoothnessAndAOVaryWithTheirOwnStrength(t *testing.T) {
	grid := surface.Grid{Width: 256, Height: 256, SizeU: 2.56, SizeV: 2.56}

	channels := generate(t, flatSurface(0, 0), seed, grid)

	const wantSmoothnessDeviation = 1.087 / 255
	if deviation := standardDeviationOf(channels.Smoothness); !withinRatio(deviation, wantSmoothnessDeviation, 0.02) {
		t.Errorf("smoothness deviates by %v; want %v", deviation, wantSmoothnessDeviation)
	}
	const wantAODeviation = 0.2022 / 255
	if deviation := standardDeviationOf(channels.AO); !withinRatio(deviation, wantAODeviation, 0.02) {
		t.Errorf("AO deviates by %v; want %v", deviation, wantAODeviation)
	}
}

func TestCoarsePixelsAreTheAverageOfTheFinePixelsTheyCover(t *testing.T) {
	fineGrid := surface.Grid{Width: 256, Height: 192, SizeU: 0.64, SizeV: 0.48}
	const blockSize = 4
	shaded := proceduralSurface()
	shaded.Color.BrightSpeckAmount = 0.05
	shaded.Color.DarkSpeckAmount = 0.05
	flat := flatSurface(0.05, 0.05)
	tinted := tintedSpecks(0.05, 0.05, 5)

	coarse := generate(t, shaded, seed, tenMillimeterPixels)
	fine := generate(t, shaded, seed, fineGrid)
	coarseCubic := generate(t, cubicSurface(), seed, tenMillimeterPixels)
	fineCubic := generate(t, cubicSurface(), seed, fineGrid)
	coarseFlat := generate(t, flat, seed, tenMillimeterPixels)
	fineFlat := generate(t, flat, seed, fineGrid)
	coarseTinted := generate(t, tinted, seed, tenMillimeterPixels)
	fineTinted := generate(t, tinted, seed, fineGrid)

	tests := []struct {
		name         string
		coarse, fine []float32
		tolerance    float64
	}{
		{"height", coarse.HeightMillimeters, fine.HeightMillimeters, 1e-4},
		{"height of cubic interpolation", coarseCubic.HeightMillimeters, fineCubic.HeightMillimeters, 1e-4},
		{"smoothness", coarse.Smoothness, fine.Smoothness, 1e-5},
		{"AO", coarse.AO, fine.AO, 1e-5},
		{"linear red of specks", linearRed(coarseFlat.Color), linearRed(fineFlat.Color), 1e-5},
		{"linear red of tinted specks", linearRed(coarseTinted.Color), linearRed(fineTinted.Color), 1e-5},
		{"linear blue of tinted specks", linearBlue(coarseTinted.Color), linearBlue(fineTinted.Color), 1e-5},
		{"linear red of specks with shading", linearRed(coarse.Color), linearRed(fine.Color), 0.004},
	}
	for _, test := range tests {
		averaged := averagedOverBlocks(test.fine, fineGrid.Width, fineGrid.Height, blockSize, blockSize)
		if difference := largestDifference(test.coarse, averaged); difference > test.tolerance {
			t.Errorf("%s: a coarse pixel differs from the average of its fine pixels by %v; want at most %v", test.name, difference, test.tolerance)
		}
	}
}

func TestHeightContinuesAcrossTheTileBoundaryAlongV(t *testing.T) {
	tests := []struct {
		name   string
		config surface.Config
		grid   surface.Grid
	}{
		{"pixels smaller than the grains", proceduralSurface(), surface.Grid{Width: 128, Height: 128, SizeU: 0.256, SizeV: 0.256}},
		{"pixels of the size of the grains", proceduralSurface(), surface.Grid{Width: 128, Height: 64, SizeU: 1.024, SizeV: 0.512}},
		{"cubic interpolation", cubicSurface(), surface.Grid{Width: 128, Height: 128, SizeU: 0.256, SizeV: 0.256}},
	}
	for _, test := range tests {
		test.config.Height.Style = surface.NoiseSmooth
		height := generate(t, test.config, seed, test.grid).HeightMillimeters

		width := test.grid.Width
		firstRow, secondRow, lastRow := height[:width], height[width:2*width], height[len(height)-width:]
		acrossBoundary := rootMeanSquareDifference(lastRow, firstRow)
		betweenNeighbors := rootMeanSquareDifference(firstRow, secondRow)
		if acrossBoundary > 1.5*betweenNeighbors {
			t.Errorf("%s: the height changes by %v mm across the tile boundary, but by %v mm between neighboring rows", test.name, acrossBoundary, betweenNeighbors)
		}
	}
}

func rootMeanSquareDifferenceOfColumns(values []float32, width, columnA, columnB int) float64 {
	var a, b []float32
	for start := 0; start < len(values); start += width {
		a, b = append(a, values[start+columnA]), append(b, values[start+columnB])
	}
	return rootMeanSquareDifference(a, b)
}

func TestTileableSurfaceContinuesAcrossTheTileBoundaryAlongU(t *testing.T) {
	const width = 128
	shaded := proceduralSurface()
	shaded.Height.Style = surface.NoiseSmooth
	shadedCubic := cubicSurface()
	shadedCubic.Height.Style = surface.NoiseSmooth
	specks := flatSurface(0.3, 0.3)
	tinted := tintedSpecks(1, 0, 5)
	tests := []struct {
		name  string
		sizeU float64
	}{
		{"grains divide the tile", 0.256},
		{"grains do not divide the tile", 0.068},
		{"tile narrower than the blur of the noise", 0.064},
	}
	for _, test := range tests {
		grid := surface.Grid{Width: width, Height: 512, SizeU: test.sizeU, SizeV: 1.024, TileableU: true}
		relief := generate(t, shaded, seed, grid)
		cubicRelief := generate(t, shadedCubic, seed, grid)
		speckled := generate(t, specks, seed, grid)
		speckledWithHues := generate(t, tinted, seed, grid)

		channels := []struct {
			name   string
			values []float32
		}{
			{"height", relief.HeightMillimeters},
			{"height of cubic interpolation", cubicRelief.HeightMillimeters},
			{"smoothness", relief.Smoothness},
			{"AO", relief.AO},
			{"red of specks", red(speckled.Color)},
			{"red of the hues of specks", red(speckledWithHues.Color)},
		}
		for _, channel := range channels {
			acrossBoundary := rootMeanSquareDifferenceOfColumns(channel.values, width, width-1, 0)
			betweenNeighbors := rootMeanSquareDifferenceOfColumns(channel.values, width, width/2, width/2+1)
			if acrossBoundary == 0 || acrossBoundary > 1.5*betweenNeighbors {
				t.Errorf("%s: %s changes by %v across the tile boundary, but by %v between neighboring columns", test.name, channel.name, acrossBoundary, betweenNeighbors)
			}
		}
	}
}

func TestGrainSizeScalesThePatternAndTheHeightWithoutChangingTheOtherChannels(t *testing.T) {
	coarse := proceduralSurface()
	coarse.Color.BrightSpeckAmount = 0.05
	fine := coarse
	fine.GrainMillimeters = 2
	for _, tileable := range []bool{false, true} {
		eightMillimeterGrains := generate(t, coarse, seed, surface.Grid{Width: 64, Height: 48, SizeU: 0.64, SizeV: 0.48, TileableU: tileable})
		twoMillimeterGrains := generate(t, fine, seed, surface.Grid{Width: 64, Height: 48, SizeU: 0.16, SizeV: 0.12, TileableU: tileable})

		tests := []struct {
			name      string
			got, want []float32
		}{
			{"height", twoMillimeterGrains.HeightMillimeters, scaled(eightMillimeterGrains.HeightMillimeters, 0, 0.25)},
			{"red", red(twoMillimeterGrains.Color), red(eightMillimeterGrains.Color)},
			{"smoothness", twoMillimeterGrains.Smoothness, eightMillimeterGrains.Smoothness},
			{"AO", twoMillimeterGrains.AO, eightMillimeterGrains.AO},
		}
		for _, test := range tests {
			if difference := largestDifference(test.got, test.want); difference > 1e-5 {
				t.Errorf("tileable %v: %s of 2 mm grains on a quarter of the size differs from the expected value by %v", tileable, test.name, difference)
			}
		}
	}
}

func TestUniformGrainNoiseSpreadsAroundOneHalfBetweenZeroAndOne(t *testing.T) {
	grainSizedPixels := surface.Grid{Width: 256, Height: 256, SizeU: 2.048, SizeV: 2.048}

	noise := surface.UniformGrainNoise(seed, grainSizedPixels)

	if lowest, highest := rangeOf(noise); lowest < 0 || highest > 1 {
		t.Errorf("noise ranges from %v to %v; want it between 0 and 1", lowest, highest)
	}
	if mean := meanOf(noise); !withinRatio(mean, 0.5, 0.01) {
		t.Errorf("mean = %v; want 0.5", mean)
	}
	const wantDeviation = 0.1714
	if deviation := standardDeviationOf(noise); !withinRatio(deviation, wantDeviation, 0.02) {
		t.Errorf("noise deviates by %v; want %v", deviation, wantDeviation)
	}
}

func TestUniformGrainNoiseChangesWithTheSeed(t *testing.T) {
	grid := surface.Grid{Width: 32, Height: 32, SizeU: 0.256, SizeV: 0.256}

	first := surface.UniformGrainNoise(1, grid)
	second := surface.UniformGrainNoise(2, grid)

	if reflect.DeepEqual(first, second) {
		t.Error("the noise is the same for two seeds")
	}
}
