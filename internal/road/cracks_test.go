package road_test

import (
	"reflect"
	"slices"
	"testing"

	"github.com/MitarashiDango/surface-texture-generator/internal/road"
	"github.com/MitarashiDango/surface-texture-generator/internal/srgb"
	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
)

const crackDepthMillimeters = 4

var colorThatChangesWhenConvertedToLinearAndBack = srgb.Color{R: 0x10, G: 0x10, B: 0x10}

func withCracksWiderThanAPixel(config road.Config, amount float64) road.Config {
	config.Weathering.Cracks = &road.Cracks{Amount: amount, SizeMeters: 0.2, WidthMillimeters: 30, DepthMillimeters: crackDepthMillimeters}
	return config
}

func coverageOfCracksWiderThanAPixel(config road.Config, amount float64, grid surface.Grid) []float32 {
	return surface.CrackCoverage(config.Seed, surface.CrackShape{Amount: amount, SizeMeters: 0.2, WidthMeters: 0.03}, grid)
}

func assertCarved(t *testing.T, name string, channels, uncracked surface.Channels, coverage []float32, depthMillimeters float32) {
	t.Helper()
	for pixel, share := range coverage {
		assertHeightAt(t, name, channels, pixel, uncracked.HeightMillimeters[pixel]-depthMillimeters*share)
		assertColorAt(t, name, channels, pixel, uncracked.Color[pixel].Linear().Scale(1-0.8*share).SRGB())
		assertAOAt(t, name, channels, pixel, uncracked.AO[pixel]*(1-0.7*share))
	}
	if !slices.Equal(channels.Smoothness, uncracked.Smoothness) {
		t.Errorf("%s: the cracks changed the smoothness", name)
	}
}

func valuesWithoutCracks[T any](values []T, coverage []float32) []T {
	var selected []T
	for i, share := range coverage {
		if share == 0 {
			selected = append(selected, values[i])
		}
	}
	return selected
}

func TestCracksLowerDarkenAndOccludeEverythingTheyCover(t *testing.T) {
	const halfOfTheRoad = 0.5
	ground := flatGrayLaneWithLeftLine(4, road.Line{})
	ground.TileLengthMeters = 4
	paint := roadAlmostCoveredByAPeelingStroke(0)
	everything := withRelief(withEveryChangeOfTheGround(roadAlmostCoveredByAPeelingStroke(0.5)))
	everything.Weathering.TireTrackWear = 1
	everything.Weathering.TireTrack.WidthMeters = 1
	everything.Weathering.TireTrack.SpacingMeters = 1.7
	everything.Weathering.PaintLeveling = 1
	everything.Weathering.Puddles = &road.Puddles{LevelMillimeters: -100, UndulationMillimeters: 1}
	tests := []struct {
		name   string
		config road.Config
	}{
		{"ground", ground},
		{"paint", paint},
		{"peeling and leveled paint on worn ground", everything},
	}
	for _, test := range tests {
		uncracked := renderCentimeterPixels(t, test.config)
		coverage := coverageOfCracksWiderThanAPixel(test.config, halfOfTheRoad, uncracked.Grid)

		channels := renderCentimeterPixels(t, withCracksWiderThanAPixel(test.config, halfOfTheRoad))

		assertCarved(t, test.name, channels, uncracked, coverage, crackDepthMillimeters)
	}
}

func TestCracksDoNotChangeThePixelsBesideThem(t *testing.T) {
	config := withRelief(roadAlmostCoveredByAPeelingStroke(0.5))
	config.Surface.Color.BaseColor = colorThatChangesWhenConvertedToLinearAndBack
	uncracked := renderCentimeterPixels(t, config)
	coverage := coverageOfCracksWiderThanAPixel(config, 1, uncracked.Grid)

	channels := renderCentimeterPixels(t, withCracksWiderThanAPixel(config, 1))

	if !slices.Equal(valuesWithoutCracks(channels.HeightMillimeters, coverage), valuesWithoutCracks(uncracked.HeightMillimeters, coverage)) {
		t.Error("the cracks changed the height beside them")
	}
	if !slices.Equal(valuesWithoutCracks(channels.Color, coverage), valuesWithoutCracks(uncracked.Color, coverage)) {
		t.Error("the cracks changed the color beside them")
	}
	if !slices.Equal(valuesWithoutCracks(channels.AO, coverage), valuesWithoutCracks(uncracked.AO, coverage)) {
		t.Error("the cracks changed the AO beside them")
	}
}

func TestDepthOfTheCracksChangesOnlyTheHeight(t *testing.T) {
	config := flatGrayLaneWithLeftLine(4, road.Line{})
	config.TileLengthMeters = 4
	uncracked := renderCentimeterPixels(t, config)
	coverage := coverageOfCracksWiderThanAPixel(config, 1, uncracked.Grid)
	cracked := withCracksWiderThanAPixel(config, 1)
	for _, depthMillimeters := range []float32{0, 2, 10} {
		cracked.Weathering.Cracks.DepthMillimeters = float64(depthMillimeters)

		channels := renderCentimeterPixels(t, cracked)

		assertCarved(t, "cracks of another depth", channels, uncracked, coverage, depthMillimeters)
	}
}

func TestCracksHaveTheGivenSizeAndWidth(t *testing.T) {
	config := flatGrayLaneWithLeftLine(4, road.Line{})
	config.TileLengthMeters = 4
	uncracked := renderCentimeterPixels(t, config)
	tests := []struct {
		name                         string
		sizeMeters, widthMillimeters float64
	}{
		{"blocks of 0.2 m and cracks of 50 mm", 0.2, 50},
		{"blocks of 0.5 m and cracks of 30 mm", 0.5, 30},
	}
	for _, test := range tests {
		shape := surface.CrackShape{Amount: 1, SizeMeters: test.sizeMeters, WidthMeters: test.widthMillimeters / 1000}
		coverage := surface.CrackCoverage(config.Seed, shape, uncracked.Grid)
		config.Weathering.Cracks = &road.Cracks{
			Amount:           1,
			SizeMeters:       test.sizeMeters,
			WidthMillimeters: test.widthMillimeters,
			DepthMillimeters: crackDepthMillimeters,
		}

		channels := renderCentimeterPixels(t, config)

		assertCarved(t, test.name, channels, uncracked, coverage, crackDepthMillimeters)
	}
}

func TestCracksWithAnAmountOfZeroChangeNothing(t *testing.T) {
	const widthOfOneKilometer, seedOfAPatternWithPixelsAboveTheRankedSamples = 1e6, 27
	config := withRelief(roadAlmostCoveredByAPeelingStroke(0.5))
	config.Seed = seedOfAPatternWithPixelsAboveTheRankedSamples
	uncracked := renderCentimeterPixels(t, config)
	config.Weathering.Cracks = &road.Cracks{Amount: 0, SizeMeters: 0.2, WidthMillimeters: widthOfOneKilometer, DepthMillimeters: crackDepthMillimeters}

	channels := renderCentimeterPixels(t, config)

	if !reflect.DeepEqual(channels, uncracked) {
		t.Error("cracks with an amount of 0 changed the channels")
	}
}

func TestWaterFillsTheCracksBelowItsLevel(t *testing.T) {
	config := flatGroundWithPuddles(-1, 0)
	config.TileLengthMeters = 4
	config.Lanes[0].WidthMeters = 4
	uncracked := renderCentimeterPixels(t, config)
	coverage := coverageOfCracksWiderThanAPixel(config, 1, uncracked.Grid)
	insideACrack, besideTheCracks := slices.Index(coverage, 1), slices.Index(coverage, 0)

	channels := renderCentimeterPixels(t, withCracksWiderThanAPixel(config, 1))

	assertHeightAt(t, "inside a crack", channels, insideACrack, -1)
	assertSmoothnessAt(t, "inside a crack", channels, insideACrack, 0.95)
	assertAOAt(t, "inside a crack", channels, insideACrack, 1)
	assertColorAt(t, "inside a crack", channels, insideACrack, gray.RGB().Scale(0.9).Linear().Scale(0.2).SRGB())
	assertHeightAt(t, "beside the cracks", channels, besideTheCracks, 0)
	assertSmoothnessAt(t, "beside the cracks", channels, besideTheCracks, uncracked.Smoothness[besideTheCracks])
}

func TestCracksDoNotChangeTheLevelOfTheWater(t *testing.T) {
	config := withRelief(flatGroundWithPuddles(50, 0))
	config.TileLengthMeters = 4
	uncracked := renderCentimeterPixels(t, config)

	channels := renderCentimeterPixels(t, withCracksWiderThanAPixel(config, 1))

	if !slices.Equal(channels.HeightMillimeters, uncracked.HeightMillimeters) {
		t.Error("the cracks changed the level of deep water")
	}
}
