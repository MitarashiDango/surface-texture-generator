package road_test

import (
	"math"
	"reflect"
	"runtime"
	"slices"
	"testing"

	"github.com/MitarashiDango/surface-texture-generator/internal/road"
	"github.com/MitarashiDango/surface-texture-generator/internal/srgb"
	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
)

const (
	startOfTheSixthRow  = 5 * widthOfEighthMeterPixelsForTwoMeters
	pixelBesideATrack   = startOfTheSixthRow + lastColumnLeftOfLeftTrack
	densityBesideATrack = meanDensityFromTheCenterTo2Point5Deviations

	columnsPerLaneOfFinePixels = 128

	widthOfEighthMeterPixelsForTwoThreeMeterLanes = 48
	columnBesideTheCenterOfTheLeftLane            = 11
	columnBesideTheCenterOfTheRightLane           = 35
	columnBesideTheLaneBoundary                   = 23
)

var oilColor = srgb.Color{R: 0x0E, G: 0x0C, B: 0x0A}

func laneWithTracksOnATenMeterTile() road.Config {
	config := twoMeterLaneWithTracksOneMeterApart(1, black, 1)
	config.TileLengthMeters = 10
	return config
}

func laneWithWanderingRuts(wanderMeters float64) road.Config {
	config := laneWithTracksOnATenMeterTile()
	config.Weathering.TireTrack.WanderMeters = wanderMeters
	config.Weathering.TireTrack.RutDepthMillimeters = 10
	return config
}

func centersOfTheRut(t *testing.T, channels surface.Channels, firstColumn, columns int) []float64 {
	t.Helper()
	grid := channels.Grid
	centers := make([]float64, grid.Height)
	for y := range centers {
		var sum, moment float64
		for x := firstColumn; x < firstColumn+columns; x++ {
			height := float64(channels.HeightMillimeters[y*grid.Width+x])
			sum += height
			moment += height * (float64(x) + 0.5) * grid.PixelU()
		}
		if !(sum < 0) {
			t.Fatalf("the heights of row %d add up to %v mm; want a rut below 0", y, sum)
		}
		centers[y] = moment / sum
	}
	return centers
}

func sumsOfRows(values []float32, width, firstColumn, columns int) []float64 {
	sums := make([]float64, len(values)/width)
	for y := range sums {
		for _, value := range values[y*width+firstColumn:][:columns] {
			sums[y] += float64(value)
		}
	}
	return sums
}

func variationOf(values []float64) float64 {
	return slices.Max(values) - slices.Min(values)
}

func distances(from, to []float64) []float64 {
	result := make([]float64, len(from))
	for i := range from {
		result[i] = to[i] - from[i]
	}
	return result
}

func blendToward(target srgb.Color, color srgb.RGB) float32 {
	return (gray.RGB().R - color.R) / (gray.RGB().R - target.RGB().R)
}

func rootMeanSquareDifferenceOfRows(values []float32, width, rowA, rowB int) float64 {
	sum := 0.0
	for x := range width {
		difference := float64(values[rowA*width+x]) - float64(values[rowB*width+x])
		sum += difference * difference
	}
	return math.Sqrt(sum / float64(width))
}

func redOf(channels surface.Channels) []float32 {
	values := make([]float32, len(channels.Color))
	for i, color := range channels.Color {
		values[i] = color.R
	}
	return values
}

func assertAOAt(t *testing.T, name string, channels surface.Channels, pixel int, want float32) {
	t.Helper()
	if ao := channels.AO[pixel]; !closeTo(ao, want) {
		t.Errorf("%s: AO of pixel %d = %v; want %v", name, pixel, ao, want)
	}
}

func assertHeightAt(t *testing.T, name string, channels surface.Channels, pixel int, wantMillimeters float32) {
	t.Helper()
	if height := channels.HeightMillimeters[pixel]; !closeTo(height, wantMillimeters) {
		t.Errorf("%s: height of pixel %d = %v mm; want %v", name, pixel, height, wantMillimeters)
	}
}

func TestTireTracksWanderUpToTheGivenDistanceFromTheWheelPath(t *testing.T) {
	const wanderMeters, manyChangesOfDirection, rows = 0.2, 330, 1000
	config := laneWithWanderingRuts(wanderMeters)
	config.TileLengthMeters = manyChangesOfDirection
	config.Surface.GrainMillimeters = 50

	centers := centersOfTheRut(t, renderRows(t, config, columnsPerLaneOfFinePixels, rows), 0, columnsPerLaneOfFinePixels/2)

	const wheelPathMeters = 0.5
	leftmost, rightmost := slices.Min(centers)-wheelPathMeters, slices.Max(centers)-wheelPathMeters
	if leftmost < -wanderMeters || leftmost > -0.9*wanderMeters {
		t.Errorf("the track wanders %v m to the left; want nearly %v m", -leftmost, wanderMeters)
	}
	if rightmost > wanderMeters || rightmost < 0.9*wanderMeters {
		t.Errorf("the track wanders %v m to the right; want nearly %v m", rightmost, wanderMeters)
	}
}

func TestWanderKeepsTheAmountOfTheRut(t *testing.T) {
	straightConfig, wanderingConfig := laneWithWanderingRuts(0), laneWithWanderingRuts(0.1)
	straightConfig.Weathering.TireTrackWear = 0.5
	wanderingConfig.Weathering.TireTrackWear = 0.5

	straight := render(t, straightConfig, columnsPerLaneOfFinePixels)
	wandering := render(t, wanderingConfig, columnsPerLaneOfFinePixels)

	got := sumsOfRows(wandering.HeightMillimeters, columnsPerLaneOfFinePixels, 0, columnsPerLaneOfFinePixels)
	want := sumsOfRows(straight.HeightMillimeters, columnsPerLaneOfFinePixels, 0, columnsPerLaneOfFinePixels)
	if difference := distances(want, got); !(slices.Min(difference) > -0.001 && slices.Max(difference) < 0.001) {
		t.Errorf("the heights of the rows add up to %v mm; want %v", got, want)
	}
}

func TestTireTracksThatWanderFarBeyondTheRoadLeaveTheGroundUnchanged(t *testing.T) {
	channels := render(t, laneWithWanderingRuts(1e16), widthOfEighthMeterPixelsForTwoMeters)

	assertColumn(t, "left of the left track", channels, lastColumnLeftOfLeftTrack, gray.RGB())
	assertColumnHeight(t, "left of the left track", channels, lastColumnLeftOfLeftTrack, 0)
}

func TestBothTireTracksOfALaneWanderTogether(t *testing.T) {
	const halfOfTheLane = columnsPerLaneOfFinePixels / 2
	channels := render(t, laneWithWanderingRuts(0.1), columnsPerLaneOfFinePixels)

	spacings := distances(centersOfTheRut(t, channels, 0, halfOfTheLane), centersOfTheRut(t, channels, halfOfTheLane, halfOfTheLane))

	if slices.Min(spacings) < 0.9999 || slices.Max(spacings) > 1.0001 {
		t.Errorf("the tracks are %v to %v m apart; want 1", slices.Min(spacings), slices.Max(spacings))
	}
}

func TestTireTracksOfDifferentLanesWanderIndependently(t *testing.T) {
	config := laneWithWanderingRuts(0.1)
	config.Lanes = []road.Lane{{WidthMeters: 2}, {WidthMeters: 2}}
	config.Lines = []road.Line{{}, {}, {}}
	channels := render(t, config, 2*columnsPerLaneOfFinePixels)

	spacings := distances(
		centersOfTheRut(t, channels, 0, columnsPerLaneOfFinePixels/2),
		centersOfTheRut(t, channels, columnsPerLaneOfFinePixels, columnsPerLaneOfFinePixels/2))

	if slices.Max(spacings)-slices.Min(spacings) < 0.05 {
		t.Errorf("the left tracks of two lanes stay %v to %v m apart; want the distance to change along the road", slices.Min(spacings), slices.Max(spacings))
	}
}

func TestWanderAndUnevennessOfALaneDoNotReachTheOtherLane(t *testing.T) {
	const leftLane, rightLane = 0, columnsPerLaneOfFinePixels
	steady := laneWithWanderingRuts(0).Weathering.TireTrack
	changing := steady
	changing.WanderMeters = 0.1
	changing.Unevenness = 1
	tests := []struct {
		name                     string
		leftTrack, rightTrack    road.TireTrack
		steadyLane, changingLane int
	}{
		{"only the right lane changes", steady, changing, leftLane, rightLane},
		{"only the left lane changes", changing, steady, rightLane, leftLane},
	}
	for _, test := range tests {
		config := laneWithTracksOnATenMeterTile()
		config.Lanes = []road.Lane{{WidthMeters: 2, TireTrack: &test.leftTrack}, {WidthMeters: 2, TireTrack: &test.rightTrack}}
		config.Lines = []road.Line{{}, {}, {}}

		channels := render(t, config, 2*columnsPerLaneOfFinePixels)

		wanderOf := func(lane int) float64 {
			return variationOf(centersOfTheRut(t, channels, lane, columnsPerLaneOfFinePixels/2))
		}
		unevennessOf := func(lane int) float64 {
			return variationOf(sumsOfRows(redOf(channels), 2*columnsPerLaneOfFinePixels, lane, columnsPerLaneOfFinePixels))
		}
		if wander, unevenness := wanderOf(test.steadyLane), unevennessOf(test.steadyLane); wander > 1e-5 || unevenness > 1e-4 {
			t.Errorf("%s: the center of the rut varies by %v m and the brightness of the rows by %v in the steady lane; want 0", test.name, wander, unevenness)
		}
		if wander, unevenness := wanderOf(test.changingLane), unevennessOf(test.changingLane); wander < 0.02 || unevenness < 0.5 {
			t.Errorf("%s: the center of the rut varies by %v m and the brightness of the rows by %v in the other lane; want at least 0.02 and 0.5", test.name, wander, unevenness)
		}
	}
}

func TestWanderOfALaneDoesNotDependOnTheStrengthOfTheTireTracksOfOtherLanes(t *testing.T) {
	config := laneWithWanderingRuts(0.1)
	config.Weathering.TireTrackWear = 0
	config.Lanes = []road.Lane{{WidthMeters: 2}, {WidthMeters: 2, TireTrackWearBoost: 1}}
	config.Lines = []road.Line{{}, {}, {}}
	besideALaneWithoutTracks := render(t, config, 2*columnsPerLaneOfFinePixels)
	config.Lanes[0].TireTrackWearBoost = 1

	besideALaneWithTracks := render(t, config, 2*columnsPerLaneOfFinePixels)

	difference := distances(
		centersOfTheRut(t, besideALaneWithoutTracks, columnsPerLaneOfFinePixels, columnsPerLaneOfFinePixels),
		centersOfTheRut(t, besideALaneWithTracks, columnsPerLaneOfFinePixels, columnsPerLaneOfFinePixels))
	if slices.Min(difference) < -1e-5 || slices.Max(difference) > 1e-5 {
		t.Errorf("the tracks of the right lane move by %v to %v m when the left lane has tracks; want 0", slices.Min(difference), slices.Max(difference))
	}
}

func TestEveryChangeOfTheGroundWandersWithTheColorOfTheTireTracks(t *testing.T) {
	config := laneWithTracksOnATenMeterTile()
	config.Weathering.TireTrackWear = 0
	ground := render(t, config, widthOfEighthMeterPixelsForTwoMeters)
	config.Weathering.TireTrackWear = 1
	config.Weathering.TireTrack.WanderMeters = 0.2
	config.Weathering.TireTrack.SmoothnessBoost = 0.4
	config.Weathering.TireTrack.Flattening = 0.5
	config.Weathering.TireTrack.RutDepthMillimeters = 3

	channels := render(t, config, widthOfEighthMeterPixelsForTwoMeters)

	for pixel, color := range channels.Color {
		density := blendToward(black, color)
		assertSmoothnessAt(t, "smoothness", channels, pixel, ground.Smoothness[pixel]+0.4*density)
		assertAOAt(t, "AO", channels, pixel, ground.AO[pixel]+(1-ground.AO[pixel])*0.5*density)
		assertHeightAt(t, "height", channels, pixel, -3*density)
	}
}

func TestUnevennessVariesTheDensityOfTheTireTracksBetweenZeroAndTwice(t *testing.T) {
	const evenDensity, manyPatches, rows = 0.5 * densityBesideATrack, 330, 1000
	config := laneWithTracksOnATenMeterTile()
	config.TileLengthMeters = manyPatches
	config.Surface.GrainMillimeters = 50
	config.Weathering.TireTrackWear = 0.5
	config.Weathering.TireTrack.Unevenness = 1

	channels := renderRows(t, config, widthOfEighthMeterPixelsForTwoMeters, rows)

	var ratios []float32
	for y := range rows {
		color := channels.Color[y*widthOfEighthMeterPixelsForTwoMeters+lastColumnLeftOfLeftTrack]
		ratios = append(ratios, blendToward(black, color)/evenDensity)
	}
	lowest, highest := slices.Min(ratios), slices.Max(ratios)
	if lowest < 0 || lowest > 0.4 || highest < 1.6 || highest > 2 {
		t.Errorf("the density varies between %v and %v times the even density; want nearly 0 to 2", lowest, highest)
	}
	assertColumn(t, "left edge of the lane", channels, 0, gray.RGB())
	assertColumn(t, "left of the lane center", channels, lastColumnLeftOfLaneCenter, gray.RGB())
}

func TestUnevennessScalesTheVariationOfTheDensity(t *testing.T) {
	config := laneWithTracksOnATenMeterTile()
	even := render(t, config, widthOfEighthMeterPixelsForTwoMeters)
	config.Weathering.TireTrack.Unevenness = 1
	uneven := render(t, config, widthOfEighthMeterPixelsForTwoMeters)
	config.Weathering.TireTrack.Unevenness = 0.5

	halfUneven := render(t, config, widthOfEighthMeterPixelsForTwoMeters)

	assertColorAt(t, "pixel beside a track center", halfUneven, pixelBesideATrack,
		even.Color[pixelBesideATrack].Lerp(uneven.Color[pixelBesideATrack], 0.5))
}

func TestUnevennessChangesTheSmoothnessAndTheReliefButNotTheRut(t *testing.T) {
	config := laneWithTracksOnATenMeterTile()
	config.Weathering.TireTrackWear = 0
	ground := render(t, config, widthOfEighthMeterPixelsForTwoMeters)
	config.Weathering.TireTrackWear = 1
	config.Weathering.TireTrack.Unevenness = 1
	config.Weathering.TireTrack.SmoothnessBoost = 0.4
	config.Weathering.TireTrack.Flattening = 0.5
	config.Weathering.TireTrack.RutDepthMillimeters = 3

	channels := render(t, config, widthOfEighthMeterPixelsForTwoMeters)

	density := blendToward(black, channels.Color[pixelBesideATrack])
	if closeTo(density, densityBesideATrack) {
		t.Fatalf("the density of the pixel is %v, the same as without unevenness", density)
	}
	assertSmoothnessAt(t, "pixel beside a track center", channels, pixelBesideATrack, ground.Smoothness[pixelBesideATrack]+0.4*density)
	assertAOAt(t, "pixel beside a track center", channels, pixelBesideATrack, ground.AO[pixelBesideATrack]+(1-ground.AO[pixelBesideATrack])*0.5*density)
	assertColumnHeight(t, "column beside a track center", channels, lastColumnLeftOfLeftTrack, -3*densityBesideATrack)
}

func TestChangesOfTheGroundAreProportionalToTheStrengthOfTheTireTracks(t *testing.T) {
	const strength = 0.5 * densityBesideATrack
	config := twoMeterLaneWithTracksOneMeterApart(0, black, 0)
	config.Surface.Height = surface.Height{Source: surface.HeightNoise, Style: surface.NoiseStandard, Intensity: 1}
	ground := render(t, config, widthOfEighthMeterPixelsForTwoMeters)
	groundSmoothness, groundHeight, groundAO := ground.Smoothness[pixelBesideATrack], ground.HeightMillimeters[pixelBesideATrack], ground.AO[pixelBesideATrack]
	tests := []struct {
		name                               string
		change                             func(*road.TireTrack)
		wantSmoothness, wantHeight, wantAO float32
	}{
		{
			"smoothness boost", func(track *road.TireTrack) { track.SmoothnessBoost = 0.4 },
			groundSmoothness + 0.4*strength, groundHeight, groundAO,
		},
		{
			"flattening", func(track *road.TireTrack) { track.Flattening = 0.4 },
			groundSmoothness, groundHeight * (1 - 0.4*strength), groundAO + (1-groundAO)*0.4*strength,
		},
		{
			"rut", func(track *road.TireTrack) { track.RutDepthMillimeters = 4 },
			groundSmoothness, groundHeight - 4*strength, groundAO,
		},
	}
	for _, test := range tests {
		config := config
		config.Weathering.TireTrackWear = 0.5
		test.change(&config.Weathering.TireTrack)

		channels := render(t, config, widthOfEighthMeterPixelsForTwoMeters)

		assertSmoothnessAt(t, test.name, channels, pixelBesideATrack, test.wantSmoothness)
		assertHeightAt(t, test.name, channels, pixelBesideATrack, test.wantHeight)
		assertAOAt(t, test.name, channels, pixelBesideATrack, test.wantAO)
		assertColorAt(t, test.name, channels, pixelBesideATrack, ground.Color[pixelBesideATrack])
		assertSmoothnessAt(t, test.name+", left edge", channels, startOfTheSixthRow, ground.Smoothness[startOfTheSixthRow])
		assertHeightAt(t, test.name+", left edge", channels, startOfTheSixthRow, ground.HeightMillimeters[startOfTheSixthRow])
		assertAOAt(t, test.name+", left edge", channels, startOfTheSixthRow, ground.AO[startOfTheSixthRow])
	}
}

func TestOverlappingTireTracksRaiseTheSmoothnessToAtMostOneAndNeverInvertTheRelief(t *testing.T) {
	const pixelBesideTheLaneCenter = startOfTheSixthRow + lastColumnLeftOfLaneCenter
	config := twoMeterLaneWithTracksOneMeterApart(1, black, 0)
	config.Surface.Height = surface.Height{Source: surface.HeightNoise, Style: surface.NoiseStandard, Intensity: 1}
	config.Weathering.TireTrack.SpacingMeters = 0
	config.Weathering.TireTrack.WidthMeters = trackWidthWithHalfMeterDeviation
	config.Weathering.TireTrack.SmoothnessBoost = 1
	config.Weathering.TireTrack.Flattening = 1

	channels := render(t, config, widthOfEighthMeterPixelsForTwoMeters)

	assertSmoothnessAt(t, "left of the lane center", channels, pixelBesideTheLaneCenter, 1)
	assertHeightAt(t, "left of the lane center", channels, pixelBesideTheLaneCenter, 0)
	assertAOAt(t, "left of the lane center", channels, pixelBesideTheLaneCenter, 1)
}

func TestTireTrackOfALaneDoesNotTakeOverTheChangesOfTheGlobalLook(t *testing.T) {
	config := twoMeterLaneWithTracksOneMeterApart(1, black, 0.5)
	config.Weathering.TireTrack.RutDepthMillimeters = 3
	config.Lanes[0].TireTrack = &road.TireTrack{WidthMeters: trackWidthWithTwentiethMeterDeviation, SpacingMeters: 1, Color: black, Opacity: 0.5}

	channels := render(t, config, widthOfEighthMeterPixelsForTwoMeters)

	assertColumnHeight(t, "left of the left track", channels, lastColumnLeftOfLeftTrack, 0)
}

func laneOfCoarseStones(exposure float64) road.Config {
	config := twoMeterLaneWithTracksOneMeterApart(1, black, 0)
	config.Surface.GrainMillimeters = 50
	config.Surface.Height = surface.Height{Source: surface.HeightStones, Intensity: 1, Exposure: exposure}
	return config
}

func TestExposureBoostExposesTheStonesUnderTheTireTracks(t *testing.T) {
	tests := []struct {
		name                          string
		exposure, boost, wantExposure float64
	}{
		{"boost in proportion to the density", 0.5, 0.4, 0.5 + 0.4*densityBesideATrack},
		{"sum above one", 0.9, 1, 1},
	}
	for _, test := range tests {
		config := laneOfCoarseStones(test.exposure)
		withoutBoost := render(t, config, widthOfEighthMeterPixelsForTwoMeters).HeightMillimeters
		evenlyExposed := render(t, laneOfCoarseStones(test.wantExposure), widthOfEighthMeterPixelsForTwoMeters).HeightMillimeters
		config.Weathering.TireTrack.ExposureBoost = test.boost

		channels := render(t, config, widthOfEighthMeterPixelsForTwoMeters)

		assertHeightAt(t, test.name+", beside a track center", channels, pixelBesideATrack, evenlyExposed[pixelBesideATrack])
		assertHeightAt(t, test.name+", left edge", channels, startOfTheSixthRow, withoutBoost[startOfTheSixthRow])
	}
}

func TestUnevennessChangesTheExposureOfTheStones(t *testing.T) {
	flat := laneWithTracksOnATenMeterTile()
	flat.Weathering.TireTrack.Unevenness = 1
	density := blendToward(black, render(t, flat, widthOfEighthMeterPixelsForTwoMeters).Color[pixelBesideATrack])
	evenlyExposed := laneOfCoarseStones(0.5 + 0.4*float64(density))
	evenlyExposed.TileLengthMeters = 10
	want := render(t, evenlyExposed, widthOfEighthMeterPixelsForTwoMeters).HeightMillimeters[pixelBesideATrack]
	config := laneOfCoarseStones(0.5)
	config.TileLengthMeters = 10
	config.Weathering.TireTrack.Unevenness = 1
	config.Weathering.TireTrack.ExposureBoost = 0.4

	channels := render(t, config, widthOfEighthMeterPixelsForTwoMeters)

	assertHeightAt(t, "pixel beside a track center", channels, pixelBesideATrack, want)
}

func TestExposureBoostHasNoEffectOnAGroundWithoutStones(t *testing.T) {
	config := twoMeterLaneWithTracksOneMeterApart(1, black, 0.5)
	config.Surface.Height = surface.Height{Source: surface.HeightNoise, Style: surface.NoiseStandard, Intensity: 1}
	withoutBoost := render(t, config, widthOfEighthMeterPixelsForTwoMeters)
	config.Weathering.TireTrack.ExposureBoost = 1

	withBoost := render(t, config, widthOfEighthMeterPixelsForTwoMeters)

	if !reflect.DeepEqual(withBoost, withoutBoost) {
		t.Error("the exposure boost changed the channels of a ground without stones")
	}
}

func withEveryChangeOfTheGround(config road.Config) road.Config {
	track := &config.Weathering.TireTrack
	track.WanderMeters = 0.05
	track.Unevenness = 0.8
	track.SmoothnessBoost = 0.1
	track.Flattening = 0.3
	track.RutDepthMillimeters = 3
	track.ExposureBoost = 0.3
	config.Weathering.OilStain = 1
	return config
}

func TestChangesOfTheGroundDoNotShowThroughThePaint(t *testing.T) {
	config := withEveryChangeOfTheGround(quarterMeterStrokeUnderTheLeftTrack(0, 1))
	config.Weathering.TireTrackMarkingWearStrength = 0

	channels := render(t, config, widthOfEighthMeterPixelsForTwoAndAQuarterMeters)

	assertColumn(t, "left half of the stroke", channels, 0, white.RGB())
	assertColumn(t, "right half of the stroke", channels, 1, white.RGB())
	assertColumnSmoothness(t, "left half of the stroke", channels, 0, paintSmoothness)
	assertColumnSmoothness(t, "right half of the stroke", channels, 1, paintSmoothness)
}

func TestRutLowersThePaintWithoutFlatteningIt(t *testing.T) {
	config := quarterMeterStrokeUnderTheLeftTrack(0, 0)
	config.Weathering.TireTrackMarkingWearStrength = 0
	config.Weathering.TireTrack.Flattening = 1
	config.Weathering.TireTrack.RutDepthMillimeters = 3

	channels := render(t, config, widthOfEighthMeterPixelsForTwoAndAQuarterMeters)

	assertColumnHeight(t, "left half of the stroke", channels, 0, paintMillimeters-3*densityBesideATrack)
	assertColumnHeight(t, "right half of the stroke", channels, 1, paintMillimeters-3*densityBesideATrack)
}

func TestSmoothnessBoostShowsWhereThePaintIsWornAway(t *testing.T) {
	const pixelOfStroke = 5 * widthOfEighthMeterPixelsForTwoAndAQuarterMeters
	config := quarterMeterStrokeUnderTheLeftTrack(1, 0)
	ground := render(t, config, widthOfEighthMeterPixelsForTwoAndAQuarterMeters).Smoothness[pixelOfStroke]
	config.Weathering.TireTrack.SmoothnessBoost = 0.4

	channels := render(t, config, widthOfEighthMeterPixelsForTwoAndAQuarterMeters)

	assertSmoothnessAt(t, "pixel of the stroke", channels, pixelOfStroke, ground+0.4*densityBesideATrack)
}

func TestWanderAndUnevennessDoNotChangeTheWearOfThePaint(t *testing.T) {
	config := quarterMeterStrokeUnderTheLeftTrack(0, 0)
	config.TileLengthMeters = 10
	config.Weathering.TireTrack.WanderMeters = 0.2
	config.Weathering.TireTrack.Unevenness = 1

	channels := render(t, config, widthOfEighthMeterPixelsForTwoAndAQuarterMeters)

	assertColumnHeight(t, "left half of the stroke", channels, 0, paintMillimeters*(1-0.5*densityBesideATrack))
	assertColumnHeight(t, "right half of the stroke", channels, 1, paintMillimeters*(1-0.5*densityBesideATrack))
}

func twoThreeMeterLanesWithOil(oilStain float64) road.Config {
	config := flatGrayLaneWithLeftLine(3, road.Line{})
	config.TileLengthMeters = 10
	config.Lanes = []road.Lane{{WidthMeters: 3}, {WidthMeters: 3}}
	config.Lines = []road.Line{{}, {}, {}}
	config.Weathering.OilStain = oilStain
	return config
}

func TestOilDarkensAndSmoothsTheCenterOfEveryLaneWithoutTireTracks(t *testing.T) {
	const width = widthOfEighthMeterPixelsForTwoThreeMeterLanes
	clean := render(t, twoThreeMeterLanesWithOil(0), width)

	channels := render(t, twoThreeMeterLanesWithOil(1), width)

	for _, x := range []int{columnBesideTheCenterOfTheLeftLane, columnBesideTheCenterOfTheRightLane} {
		pixel := 5*width + x
		blend := blendToward(oilColor, channels.Color[pixel])
		if blend < 0.01 || blend > 0.16 {
			t.Errorf("column %d: the color moves toward the oil by %v; want 0.01 to 0.16", x, blend)
		}
		assertColorAt(t, "beside a lane center", channels, pixel, gray.RGB().Lerp(oilColor.RGB(), blend))
		assertSmoothnessAt(t, "beside a lane center", channels, pixel, clean.Smoothness[pixel]+0.08/0.16*blend)
	}
	for _, x := range []int{0, columnBesideTheLaneBoundary, width - 1} {
		assertColumn(t, "far from the lane centers", channels, x, gray.RGB())
		assertSmoothnessAt(t, "far from the lane centers", channels, 5*width+x, clean.Smoothness[5*width+x])
	}
}

func TestOilStainScalesTheStrengthOfTheOil(t *testing.T) {
	const width = widthOfEighthMeterPixelsForTwoThreeMeterLanes
	const pixel = 5*width + columnBesideTheCenterOfTheLeftLane
	full := render(t, twoThreeMeterLanesWithOil(1), width)

	half := render(t, twoThreeMeterLanesWithOil(0.5), width)

	assertColorAt(t, "beside a lane center", half, pixel, gray.RGB().Lerp(full.Color[pixel], 0.5))
}

func blendsOfColumn(target srgb.Color, channels surface.Channels, x int) []float64 {
	blends := make([]float64, channels.Grid.Height)
	for y := range blends {
		blends[y] = float64(blendToward(target, channels.Color[y*channels.Grid.Width+x]))
	}
	return blends
}

func TestOilComesAndGoesAlongTheRoadAndFadesTowardTheSidesOfTheLane(t *testing.T) {
	const manyPatches, rows = 330, 1000
	const widthOfTwentyMillimeterPixels, columnAtTheCenter, columnBeside27Centimeters = 100, 50, 63
	config := flatGrayLaneWithLeftLine(2, road.Line{})
	config.TileLengthMeters = manyPatches
	config.Surface.GrainMillimeters = 50
	config.Weathering.OilStain = 0.5

	channels := renderRows(t, config, widthOfTwentyMillimeterPixels, rows)

	center := blendsOfColumn(oilColor, channels, columnAtTheCenter)
	if lowest, highest := slices.Min(center), slices.Max(center); lowest < -1e-5 || lowest > 0.01 || highest < 0.0775 || highest > 0.08001 {
		t.Errorf("the color of the lane center moves toward the oil by %v to %v; want nearly 0 to 0.08", lowest, highest)
	}
	beside := blendsOfColumn(oilColor, channels, columnBeside27Centimeters)
	const densityAt27Centimeters = 0.583
	if ratio := slices.Max(beside) / slices.Max(center); ratio < densityAt27Centimeters-0.005 || ratio > densityAt27Centimeters+0.005 {
		t.Errorf("the oil 27 cm beside the lane center is %v times as dense as at the center; want about %v", ratio, densityAt27Centimeters)
	}
}

func TestOilOfOverlappingLanesIsLimitedToTheStrengthOfOneLane(t *testing.T) {
	const manyPatches, rows = 330, 1000
	config := flatGrayLaneWithLeftLine(2, road.Line{})
	config.TileLengthMeters = manyPatches
	config.Surface.GrainMillimeters = 50
	config.Lanes = slices.Repeat([]road.Lane{{WidthMeters: 0.1}}, 20)
	config.Lines = make([]road.Line, 21)
	config.Weathering.OilStain = 1

	channels := renderRows(t, config, widthOfEighthMeterPixelsForTwoMeters, rows)

	if highest := slices.Max(blendsOfColumn(oilColor, channels, lastColumnLeftOfLaneCenter)); !closeTo(float32(highest), 0.16) {
		t.Errorf("the color beside the road center moves toward the oil by up to %v; want 0.16", highest)
	}
}

func TestOilCoversTheStones(t *testing.T) {
	const pixelBesideTheLaneCenter = startOfTheSixthRow + lastColumnLeftOfLaneCenter
	config := laneOfCoarseStones(0.7)
	clean := render(t, config, widthOfEighthMeterPixelsForTwoMeters).HeightMillimeters
	config.Weathering.OilStain = 1

	oily := render(t, config, widthOfEighthMeterPixelsForTwoMeters).HeightMillimeters

	if oily[pixelBesideTheLaneCenter]-clean[pixelBesideTheLaneCenter] < 0.001 {
		t.Errorf("the height of the stones changes from %v to %v mm under the oil; want less wear", clean[pixelBesideTheLaneCenter], oily[pixelBesideTheLaneCenter])
	}
}

type changeAlongTheRoad struct {
	name     string
	config   road.Config
	valuesOf func(surface.Channels) []float32
}

func changesAlongTheRoad() []changeAlongTheRoad {
	height := func(channels surface.Channels) []float32 { return channels.HeightMillimeters }
	uneven, oily := laneWithTracksOnATenMeterTile(), laneWithTracksOnATenMeterTile()
	uneven.Weathering.TireTrack.Unevenness = 1
	oily.Weathering.OilStain = 1
	return []changeAlongTheRoad{
		{"wander", laneWithWanderingRuts(0.1), height},
		{"unevenness", uneven, redOf},
		{"oil", oily, redOf},
	}
}

func TestSeedChangesTheWanderTheUnevennessAndTheOil(t *testing.T) {
	for _, test := range changesAlongTheRoad() {
		test.config.Seed = 1
		first := test.valuesOf(render(t, test.config, columnsPerLaneOfFinePixels))
		test.config.Seed = 2

		second := test.valuesOf(render(t, test.config, columnsPerLaneOfFinePixels))

		if slices.Equal(first, second) {
			t.Errorf("%s: the pattern is the same for two seeds", test.name)
		}
	}
}

func TestChangesOfTheGroundContinueAcrossTheTileBoundary(t *testing.T) {
	const width, rows = 64, 100
	for _, test := range changesAlongTheRoad() {
		values := test.valuesOf(renderRows(t, test.config, width, rows))

		acrossBoundary := rootMeanSquareDifferenceOfRows(values, width, rows-1, 0)
		betweenNeighbors := rootMeanSquareDifferenceOfRows(values, width, 0, 1)
		if acrossBoundary == 0 || acrossBoundary > 1.5*betweenNeighbors {
			t.Errorf("%s: the ground changes by %v across the tile boundary, but by %v between neighboring rows", test.name, acrossBoundary, betweenNeighbors)
		}
	}
}

func TestChangesOfTheGroundDoNotDependOnTheNumberOfWorkers(t *testing.T) {
	config := withEveryChangeOfTheGround(laneOfCoarseStones(0.5))
	previous := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(previous)

	withOneWorker := render(t, config, widthOfEighthMeterPixelsForTwoMeters)
	runtime.GOMAXPROCS(3)
	withThreeWorkers := render(t, config, widthOfEighthMeterPixelsForTwoMeters)

	if !reflect.DeepEqual(withOneWorker, withThreeWorkers) {
		t.Error("the channels differ between 1 worker and 3 workers")
	}
}
