package road_test

import (
	"math"
	"reflect"
	"runtime"
	"slices"
	"testing"

	"github.com/MitarashiDango/surface-texture-generator/internal/road"
	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
)

func flatGroundWithPuddles(levelMillimeters, undulationMillimeters float64) road.Config {
	config := flatGrayLaneWithLeftLine(2, road.Line{})
	config.Weathering.Puddles = &road.Puddles{LevelMillimeters: levelMillimeters, UndulationMillimeters: undulationMillimeters}
	return config
}

func withRelief(config road.Config) road.Config {
	config.Surface.Height = surface.Height{Source: surface.HeightNoise, Style: surface.NoiseStandard, Intensity: 1}
	return config
}

func towardOne(value, share float32) float32 {
	return value + (1-value)*share
}

func assertSameHeightEverywhere(t *testing.T, name string, channels surface.Channels, wantMillimeters float32) {
	t.Helper()
	lowest, highest := slices.Min(channels.HeightMillimeters), slices.Max(channels.HeightMillimeters)
	if lowest != highest || !closeTo(lowest, wantMillimeters) {
		t.Errorf("%s: the height ranges from %v to %v mm; want %v everywhere", name, lowest, highest, wantMillimeters)
	}
}

func meanAndDeviationOf(values []float32) (mean, deviation float64) {
	for _, value := range values {
		mean += float64(value) / float64(len(values))
	}
	for _, value := range values {
		deviation += (float64(value) - mean) * (float64(value) - mean) / float64(len(values))
	}
	return mean, math.Sqrt(deviation)
}

func metersBetweenCrossings(values []float32, level float32, width, stepX, stepY int, metersPerStep float64) float64 {
	pairs, crossings := 0, 0
	for y := range len(values)/width - stepY {
		for x := range width - stepX {
			pairs++
			if (values[y*width+x] > level) != (values[(y+stepY)*width+x+stepX] > level) {
				crossings++
			}
		}
	}
	return float64(pairs) * metersPerStep / float64(crossings)
}

func shareOfRaisedPixels(before, after surface.Channels) float64 {
	raised := 0
	for i, height := range before.HeightMillimeters {
		if after.HeightMillimeters[i] > height {
			raised++
		}
	}
	return float64(raised) / float64(len(before.HeightMillimeters))
}

func TestWetnessDarkensTheGroundAndRaisesItsSmoothness(t *testing.T) {
	tests := []struct {
		name                       string
		wetness                    float64
		brightness, smoothnessGain float32
	}{
		{"half wet", 0.5, 0.9, 0.325},
		{"fully wet", 1, 0.8, 0.65},
	}
	for _, test := range tests {
		config := withRelief(flatGrayLaneWithLeftLine(2, road.Line{}))
		dry := render(t, config, widthOfEighthMeterPixelsForTwoMeters)
		config.Weathering.Wetness = test.wetness

		wet := render(t, config, widthOfEighthMeterPixelsForTwoMeters)

		assertColorAt(t, test.name, wet, startOfTheSixthRow, dry.Color[startOfTheSixthRow].Scale(test.brightness))
		assertSmoothnessAt(t, test.name, wet, startOfTheSixthRow, towardOne(dry.Smoothness[startOfTheSixthRow], test.smoothnessGain))
		if !reflect.DeepEqual(wet.HeightMillimeters, dry.HeightMillimeters) || !reflect.DeepEqual(wet.AO, dry.AO) {
			t.Errorf("%s: the wetness changed the height or the AO", test.name)
		}
	}
}

func TestWetnessRaisesTheSmoothnessOfThePaintWithoutChangingItsColor(t *testing.T) {
	config := oneMeterLaneWithQuarterMeterLine(solidStroke(yellow, 0.25))
	config.Weathering.Wetness = 1

	channels := render(t, config, widthOfSixteenthMeterPixels)

	assertColumn(t, "column of the stroke", channels, 0, yellow.RGB())
	assertColumnSmoothness(t, "column of the stroke", channels, 0, towardOne(paintSmoothness, 0.65))
	assertColumn(t, "column beside the stroke", channels, firstColumnBesideStroke, gray.RGB().Scale(0.8))
}

func TestDarkenedGroundShowsThroughWornPaint(t *testing.T) {
	const pixelOfStroke = 5 * widthOfSixteenthMeterPixels
	config := oneMeterLaneWithQuarterMeterLine(solidStroke(white, 0.25))
	config.Weathering.LineWear = 0.4
	config.Weathering.Wetness = 1
	grainNoise := grainNoiseOf(config, widthOfSixteenthMeterPixels)[pixelOfStroke]

	channels := render(t, config, widthOfSixteenthMeterPixels)

	assertColorAt(t, "pixel of the stroke", channels, pixelOfStroke,
		gray.RGB().Scale(0.8).Lerp(unevenlyDarkened(white.RGB(), 0.4, grainNoise), 0.6))
}

func TestWetnessDarkensTheTintsTheTireTracksAndTheOilOfTheGround(t *testing.T) {
	config := twoMeterLaneWithTracksOneMeterApart(1, pureRed, 1)
	config.Lanes[0].SurfaceTint = &road.SurfaceTint{Color: yellow, Strength: 0.5}
	config.Weathering.OilStain = 1
	dry := render(t, config, widthOfEighthMeterPixelsForTwoMeters)
	config.Weathering.Wetness = 1

	wet := render(t, config, widthOfEighthMeterPixelsForTwoMeters)

	for pixel, color := range dry.Color {
		assertColorAt(t, "wet ground", wet, pixel, color.Scale(0.8))
	}
}

func TestFullWetnessIsAsSmoothAsTheWetSurface(t *testing.T) {
	config := oneMeterLaneWithQuarterMeterLine(solidStroke(white, 0.25))
	config.Weathering.Wetness = 1
	fullyWet := render(t, config, widthOfSixteenthMeterPixels)
	config.Weathering.Wetness = 0
	config.Weathering.WetSurface = true

	wetSurface := render(t, config, widthOfSixteenthMeterPixels)

	if !slices.Equal(fullyWet.Smoothness, wetSurface.Smoothness) {
		t.Error("the smoothness differs between a wetness of 1 and the wet surface")
	}
}

func TestWetnessDarkensTheWetSurfaceWithoutRaisingItsSmoothnessFurther(t *testing.T) {
	config := flatGrayLaneWithLeftLine(2, road.Line{})
	config.Weathering.WetSurface = true
	wetSurface := render(t, config, widthOfEighthMeterPixelsForTwoMeters)
	config.Weathering.Wetness = 0.5

	both := render(t, config, widthOfEighthMeterPixelsForTwoMeters)

	assertColumn(t, "left edge of the lane", both, 0, gray.RGB().Scale(0.9))
	if !slices.Equal(both.Smoothness, wetSurface.Smoothness) {
		t.Error("the wetness changed the smoothness of the wet surface")
	}
}

func TestDepthOfThePuddleDecidesTheDampnessAndTheFilmOfWater(t *testing.T) {
	dry := render(t, flatGrayLaneWithLeftLine(2, road.Line{}), widthOfEighthMeterPixelsForTwoMeters)
	drySmoothness, dryAO := dry.Smoothness[startOfTheSixthRow], dry.AO[startOfTheSixthRow]
	tests := []struct {
		name                       string
		levelMillimeters           float64
		brightness, smoothnessGain float32
		film, wantHeight           float32
	}{
		{"1.9 mm below the ground", -1.9, 0.99, 0.0325, 0, 0},
		{"1 mm below the ground", -1, 0.9, 0.325, 0, 0},
		{"level with the ground", 0, 0.8, 0.65, 0, 0},
		{"0.25 mm above the ground", 0.25, 0.8, 0.65, 0.5, 0.125},
		{"0.45 mm above the ground", 0.45, 0.8, 0.65, 0.9, 0.405},
		{"0.5 mm above the ground", 0.5, 0.8, 0.65, 1, 0.5},
		{"0.6 mm above the ground", 0.6, 0.8, 0.65, 1, 0.6},
		{"3 mm above the ground", 3, 0.8, 0.65, 1, 3},
	}
	for _, test := range tests {
		channels := render(t, flatGroundWithPuddles(test.levelMillimeters, 0), widthOfEighthMeterPixelsForTwoMeters)

		damp := towardOne(drySmoothness, test.smoothnessGain)
		assertColorAt(t, test.name, channels, startOfTheSixthRow, gray.RGB().Scale(test.brightness))
		assertSmoothnessAt(t, test.name, channels, startOfTheSixthRow, damp+(0.95-damp)*test.film)
		assertAOAt(t, test.name, channels, startOfTheSixthRow, towardOne(dryAO, test.film))
		assertSameHeightEverywhere(t, test.name, channels, test.wantHeight)
	}
}

func TestPuddlesTwoMillimetersBelowTheGroundLeaveItDry(t *testing.T) {
	dry := render(t, flatGrayLaneWithLeftLine(2, road.Line{}), widthOfEighthMeterPixelsForTwoMeters)

	for _, levelMillimeters := range []float64{-2, -10} {
		channels := render(t, flatGroundWithPuddles(levelMillimeters, 0), widthOfEighthMeterPixelsForTwoMeters)

		if !reflect.DeepEqual(channels, dry) {
			t.Errorf("a water level of %v mm changed the channels", levelMillimeters)
		}
	}
}

func TestGroundNearAPuddleIsDamperThanTheWetness(t *testing.T) {
	drySmoothness := render(t, flatGrayLaneWithLeftLine(2, road.Line{}), widthOfEighthMeterPixelsForTwoMeters).Smoothness[startOfTheSixthRow]
	tests := []struct {
		name                       string
		levelMillimeters, wetness  float64
		wetSurface                 bool
		brightness, smoothnessGain float32
	}{
		{"half wet, out of reach of the water", -2, 0.5, false, 0.9, 0.325},
		{"half wet, 1 mm above the water", -1, 0.5, false, 0.85, 0.4875},
		{"half wet, level with the water", 0, 0.5, false, 0.8, 0.65},
		{"wet surface, 1 mm above the water", -1, 0, true, 0.9, 0.65},
	}
	for _, test := range tests {
		config := flatGroundWithPuddles(test.levelMillimeters, 0)
		config.Weathering.Wetness = test.wetness
		config.Weathering.WetSurface = test.wetSurface

		channels := render(t, config, widthOfEighthMeterPixelsForTwoMeters)

		assertColorAt(t, test.name, channels, startOfTheSixthRow, gray.RGB().Scale(test.brightness))
		assertSmoothnessAt(t, test.name, channels, startOfTheSixthRow, towardOne(drySmoothness, test.smoothnessGain))
	}
}

func TestWetSurfaceDoesNotChangeTheSmoothnessOfTheWater(t *testing.T) {
	config := flatGroundWithPuddles(1, 0)
	config.Weathering.WetSurface = true

	channels := render(t, config, widthOfEighthMeterPixelsForTwoMeters)

	assertColumnSmoothness(t, "left edge of the lane", channels, 0, 0.95)
}

func TestPuddlesFillTheRutsAndLeaveTheRestOfTheLaneDry(t *testing.T) {
	config := twoMeterLaneWithTracksOneMeterApart(1, black, 0)
	config.Weathering.TireTrack.RutDepthMillimeters = 10
	dry := render(t, config, widthOfEighthMeterPixelsForTwoMeters)
	config.Weathering.Puddles = &road.Puddles{LevelMillimeters: -3}

	channels := render(t, config, widthOfEighthMeterPixelsForTwoMeters)

	assertColumn(t, "left of the left track", channels, lastColumnLeftOfLeftTrack, gray.RGB().Scale(0.8))
	assertColumnHeight(t, "left of the left track", channels, lastColumnLeftOfLeftTrack, -3)
	assertColumnSmoothness(t, "left of the left track", channels, lastColumnLeftOfLeftTrack, 0.95)
	assertAOAt(t, "left of the left track", channels, pixelBesideATrack, 1)
	for _, x := range []int{0, lastColumnLeftOfLaneCenter} {
		pixel := startOfTheSixthRow + x
		assertColorAt(t, "away from the tracks", channels, pixel, dry.Color[pixel])
		assertSmoothnessAt(t, "away from the tracks", channels, pixel, dry.Smoothness[pixel])
		assertHeightAt(t, "away from the tracks", channels, pixel, dry.HeightMillimeters[pixel])
		assertAOAt(t, "away from the tracks", channels, pixel, dry.AO[pixel])
	}
}

func TestPaintStandsOutOfPuddlesShallowerThanItsThickness(t *testing.T) {
	const pixelOfStroke = 5 * widthOfSixteenthMeterPixels
	config := oneMeterLaneWithQuarterMeterLine(solidStroke(white, 0.25))
	dry := render(t, config, widthOfSixteenthMeterPixels)
	dampPaint := towardOne(paintSmoothness, 0.65)
	tests := []struct {
		name                               string
		levelMillimeters                   float64
		wantSmoothness, wantHeight, wantAO float32
	}{
		{"water level with the ground", 0, paintSmoothness, paintMillimeters, dry.AO[pixelOfStroke]},
		{"water 2 mm below the top of the paint", 1.5, paintSmoothness, paintMillimeters, dry.AO[pixelOfStroke]},
		{"water 1 mm below the top of the paint", 2.5, towardOne(paintSmoothness, 0.325), paintMillimeters, dry.AO[pixelOfStroke]},
		{"water level with the top of the paint", 3.5, dampPaint, paintMillimeters, dry.AO[pixelOfStroke]},
		{"water 0.25 mm above the top of the paint", 3.75, (dampPaint + 0.95) / 2, 3.625, towardOne(dry.AO[pixelOfStroke], 0.5)},
		{"water 0.5 mm above the top of the paint", 4, 0.95, 4, 1},
	}
	for _, test := range tests {
		config.Weathering.Puddles = &road.Puddles{LevelMillimeters: test.levelMillimeters}

		channels := render(t, config, widthOfSixteenthMeterPixels)

		assertColorAt(t, test.name, channels, pixelOfStroke, white.RGB())
		assertSmoothnessAt(t, test.name, channels, pixelOfStroke, test.wantSmoothness)
		assertHeightAt(t, test.name, channels, pixelOfStroke, test.wantHeight)
		assertAOAt(t, test.name, channels, pixelOfStroke, test.wantAO)
	}
}

func TestPuddlesReachTheEdgeOfThePaint(t *testing.T) {
	config := oneMeterLaneWithQuarterMeterLine(solidStroke(white, 0.25))
	config.Weathering.Puddles = &road.Puddles{LevelMillimeters: 1}

	channels := render(t, config, widthOfSixteenthMeterPixels)

	assertColumnSmoothness(t, "last column of the stroke", channels, lastColumnOfStroke, paintSmoothness)
	assertColumnHeight(t, "last column of the stroke", channels, lastColumnOfStroke, paintMillimeters)
	assertColumnSmoothness(t, "column beside the stroke", channels, firstColumnBesideStroke, 0.95)
	assertColumnHeight(t, "column beside the stroke", channels, firstColumnBesideStroke, 1)
}

func TestReliefHiddenUnderThePaintDoesNotChangeTheSmoothnessOfThePaintAboveTheWater(t *testing.T) {
	config := withRelief(oneMeterLaneWithQuarterMeterLine(solidStroke(white, 0.25)))
	config.Weathering.Wetness = 0.3
	config.Weathering.Puddles = &road.Puddles{LevelMillimeters: -1}

	channels := render(t, config, widthOfSixteenthMeterPixels)

	assertColumnSmoothness(t, "first column of the stroke", channels, 0, towardOne(paintSmoothness, 0.195))
	assertColumnSmoothness(t, "last column of the stroke", channels, lastColumnOfStroke, towardOne(paintSmoothness, 0.195))
}

func TestWornPaintIsSmoothedByTheHeightOfItsSurfaceAndDarkenedByTheHeightOfTheGroundBelow(t *testing.T) {
	const pixelOfStroke = 5 * widthOfSixteenthMeterPixels
	const levelOneMillimeterBelowTheWornPaint = 0.6*paintMillimeters - 1
	config := oneMeterLaneWithQuarterMeterLine(solidStroke(white, 0.25))
	config.Weathering.LineWear = 0.4
	drySmoothness := render(t, config, widthOfSixteenthMeterPixels).Smoothness[pixelOfStroke]
	grainNoise := grainNoiseOf(config, widthOfSixteenthMeterPixels)[pixelOfStroke]
	config.Weathering.Puddles = &road.Puddles{LevelMillimeters: levelOneMillimeterBelowTheWornPaint}

	channels := render(t, config, widthOfSixteenthMeterPixels)

	assertSmoothnessAt(t, "pixel of the stroke", channels, pixelOfStroke, towardOne(drySmoothness, 0.325))
	assertColorAt(t, "pixel of the stroke", channels, pixelOfStroke,
		gray.RGB().Scale(0.8).Lerp(unevenlyDarkened(white.RGB(), 0.4, grainNoise), 0.6))
}

func TestDeepWaterIsPerfectlyLevelAboveTheMeanHeightOfTheSurface(t *testing.T) {
	tests := []struct {
		name                  string
		config                road.Config
		undulationMillimeters float64
	}{
		{"noise", withRelief(twoMeterLaneWithTracksOneMeterApart(1, black, 0)), 0},
		{"undulating noise", withRelief(twoMeterLaneWithTracksOneMeterApart(1, black, 0)), 5},
		{"undulating stones", laneOfCoarseStones(0.5), 5},
	}
	for _, test := range tests {
		meanMillimeters, _ := meanAndDeviationOf(render(t, test.config, widthOfEighthMeterPixelsForTwoMeters).HeightMillimeters)
		test.config.Weathering.TireTrack.RutDepthMillimeters = 10
		test.config.Weathering.TireTrack.Flattening = 0.5
		test.config.Weathering.Puddles = &road.Puddles{LevelMillimeters: 50, UndulationMillimeters: test.undulationMillimeters}

		channels := render(t, test.config, widthOfEighthMeterPixelsForTwoMeters)

		assertSameHeightEverywhere(t, test.name, channels, float32(meanMillimeters+50))
	}
}

func TestPuddlesAtTheMeanHeightCoverAboutHalfOfTheSurface(t *testing.T) {
	const widthOfTwentyMillimeterPixels, rows = 100, 100
	stones := laneOfCoarseStones(0.5)
	stones.Weathering.TireTrackWear = 0
	tests := []struct {
		name   string
		config road.Config
	}{
		{"noise", withRelief(flatGrayLaneWithLeftLine(2, road.Line{}))},
		{"stones", stones},
	}
	for _, test := range tests {
		test.config.TileLengthMeters = 2
		dry := renderRows(t, test.config, widthOfTwentyMillimeterPixels, rows)
		test.config.Weathering.Puddles = &road.Puddles{LevelMillimeters: 0}

		wet := renderRows(t, test.config, widthOfTwentyMillimeterPixels, rows)

		if share := shareOfRaisedPixels(dry, wet); share < 0.4 || share > 0.6 {
			t.Errorf("%s: water covers %v of the surface; want about half", test.name, share)
		}
	}
}

const coarseGrainMillimetersThatShortenTheTests = 50

func largeFlatGroundAboveTheWater(undulationMillimeters float64) road.Config {
	config := flatGroundWithPuddles(-50, undulationMillimeters)
	config.TileLengthMeters = 200
	config.Lanes[0].WidthMeters = 20
	config.Surface.GrainMillimeters = coarseGrainMillimetersThatShortenTheTests
	return config
}

func TestUndulationSpreadsTheHeightOfTheGroundAroundItsMean(t *testing.T) {
	const widthOfTenCentimeterPixels, rows = 200, 1000
	const wideMillimeters, narrowMillimeters = 1.5, 0.75

	channels := renderRows(t, largeFlatGroundAboveTheWater(wideMillimeters), widthOfTenCentimeterPixels, rows)

	mean, deviation := meanAndDeviationOf(channels.HeightMillimeters)
	if mean < -0.01 || mean > 0.01 {
		t.Errorf("the mean height of the ground is %v mm; want 0", mean)
	}
	if want := math.Hypot(wideMillimeters, narrowMillimeters); math.Abs(deviation-want) > 0.05*want {
		t.Errorf("the height of the ground deviates by %v mm; want about %v", deviation, want)
	}
}

func TestHeightOfTheGroundVariesInProportionToTheUndulation(t *testing.T) {
	single := render(t, largeFlatGroundAboveTheWater(1), widthOfEighthMeterPixelsForTwoMeters)

	double := render(t, largeFlatGroundAboveTheWater(2), widthOfEighthMeterPixelsForTwoMeters)

	for pixel, height := range single.HeightMillimeters {
		assertHeightAt(t, "double undulation", double, pixel, 2*height)
	}
}

func TestUndulationIsLongerAlongTheRoadThanAcrossIt(t *testing.T) {
	const fiveCentimeterPixels, width, rows = 0.05, 400, 2000
	config := largeFlatGroundAboveTheWater(1)
	config.TileLengthMeters = 100

	heights := renderRows(t, config, width, rows).HeightMillimeters

	if meters := metersBetweenCrossings(heights, 0, width, 1, 0, fiveCentimeterPixels); meters < 0.7 || meters > 0.95 {
		t.Errorf("high and low ground alternate every %v m across the road; want about 0.8", meters)
	}
	if meters := metersBetweenCrossings(heights, 0, width, 0, 1, fiveCentimeterPixels); meters < 1.3 || meters > 1.7 {
		t.Errorf("high and low ground alternate every %v m along the road; want about 1.45", meters)
	}
}

func TestUndulationAddsAWidePatternOfItsMillimetersAndANarrowPatternOfHalfAsMuch(t *testing.T) {
	config := flatGroundWithPuddles(-50, 3)
	config.Seed = 7
	config.TileLengthMeters = 10

	channels := render(t, config, widthOfEighthMeterPixelsForTwoMeters)

	wide := surface.UndulationPattern(config.Seed, 0, surface.SizeUV{U: 1.5, V: 3}, channels.Grid)
	narrow := surface.UndulationPattern(config.Seed, 1, surface.SizeUV{U: 0.4, V: 0.7}, channels.Grid)
	for pixel := range channels.HeightMillimeters {
		assertHeightAt(t, "ground", channels, pixel, 3*wide[pixel]+1.5*narrow[pixel])
	}
}

func TestTireTracksLowerTheUndulatingGroundWithoutFlatteningTheUndulation(t *testing.T) {
	config := twoMeterLaneWithTracksOneMeterApart(0, black, 0)
	config.Weathering.TireTrack.Flattening = 1
	config.Weathering.TireTrack.RutDepthMillimeters = 3
	config.Weathering.Puddles = &road.Puddles{LevelMillimeters: -50, UndulationMillimeters: 5}
	withoutTracks := render(t, config, widthOfEighthMeterPixelsForTwoMeters)
	config.Weathering.TireTrackWear = 1

	withTracks := render(t, config, widthOfEighthMeterPixelsForTwoMeters)

	assertHeightAt(t, "beside a track center", withTracks, pixelBesideATrack, withoutTracks.HeightMillimeters[pixelBesideATrack]-3*densityBesideATrack)
}

func TestWaterCollectsWhereTheUndulationIsLowAndLeavesTheHighGroundDry(t *testing.T) {
	config := largeFlatGroundAboveTheWater(3)
	dry := render(t, config, widthOfEighthMeterPixelsForTwoMeters)
	lowest := slices.Index(dry.HeightMillimeters, slices.Min(dry.HeightMillimeters))
	highest := slices.Index(dry.HeightMillimeters, slices.Max(dry.HeightMillimeters))
	config.Weathering.Puddles.LevelMillimeters = 0

	channels := render(t, config, widthOfEighthMeterPixelsForTwoMeters)

	assertColorAt(t, "lowest ground", channels, lowest, dry.Color[lowest].Scale(0.8))
	assertHeightAt(t, "lowest ground", channels, lowest, 0)
	assertSmoothnessAt(t, "lowest ground", channels, lowest, 0.95)
	assertAOAt(t, "lowest ground", channels, lowest, 1)
	assertHeightAt(t, "highest ground", channels, highest, dry.HeightMillimeters[highest])
	assertSmoothnessAt(t, "highest ground", channels, highest, dry.Smoothness[highest])
	assertAOAt(t, "highest ground", channels, highest, dry.AO[highest])
	assertColorAt(t, "highest ground", channels, highest, dry.Color[highest])
}

func TestSeedChangesThePuddles(t *testing.T) {
	config := flatGroundWithPuddles(0, 1)
	config.Seed = 1
	first := render(t, config, widthOfEighthMeterPixelsForTwoMeters)
	config.Seed = 2

	second := render(t, config, widthOfEighthMeterPixelsForTwoMeters)

	if slices.Equal(first.HeightMillimeters, second.HeightMillimeters) {
		t.Error("the puddles are the same for two seeds")
	}
}

func TestUndulationContinuesAcrossTheTileBoundary(t *testing.T) {
	const width, rows = 200, 200
	config := largeFlatGroundAboveTheWater(1)
	config.TileLengthMeters = 10

	heights := renderRows(t, config, width, rows).HeightMillimeters

	acrossBoundary := rootMeanSquareDifferenceOfRows(heights, width, rows-1, 0)
	betweenNeighbors := rootMeanSquareDifferenceOfRows(heights, width, 0, 1)
	if acrossBoundary == 0 || acrossBoundary > 1.5*betweenNeighbors {
		t.Errorf("the ground changes by %v mm across the tile boundary, but by %v mm between neighboring rows", acrossBoundary, betweenNeighbors)
	}
}

func TestWaterDoesNotDependOnTheNumberOfWorkers(t *testing.T) {
	config := withEveryChangeOfTheGround(laneOfCoarseStones(0.5))
	config.Weathering.Wetness = 0.3
	config.Weathering.Puddles = &road.Puddles{LevelMillimeters: -1, UndulationMillimeters: 1}
	previous := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(previous)

	withOneWorker := render(t, config, widthOfEighthMeterPixelsForTwoMeters)
	runtime.GOMAXPROCS(3)
	withThreeWorkers := render(t, config, widthOfEighthMeterPixelsForTwoMeters)

	if !reflect.DeepEqual(withOneWorker, withThreeWorkers) {
		t.Error("the channels differ between 1 worker and 3 workers")
	}
}
