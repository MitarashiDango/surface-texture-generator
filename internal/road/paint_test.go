package road_test

import (
	"reflect"
	"runtime"
	"testing"

	"github.com/MitarashiDango/surface-texture-generator/internal/road"
	"github.com/MitarashiDango/surface-texture-generator/internal/srgb"
	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
)

const (
	paintMillimeters = 3.5
	paintSmoothness  = 110.0 / 255

	widthOfSixteenthMeterPixels = 20
	lastColumnOfStroke          = 3
	firstColumnBesideStroke     = 4
)

var (
	yellow     = srgb.Color{R: 0xE8, G: 0xA8, B: 0x20}
	middleGray = srgb.RGB{R: 0.5, G: 0.5, B: 0.5}
)

func solidStroke(color srgb.Color, widthMeters float64) road.Stroke {
	return road.Stroke{Type: road.StrokeSolid, Color: color, WidthMeters: widthMeters, PaintThicknessFactor: 1}
}

func quarterMeterDashes(lengthMeters, gapMeters, offsetMeters float64) road.Stroke {
	return road.Stroke{
		Type: road.StrokeDashed, Color: white, WidthMeters: 0.25, PaintThicknessFactor: 1,
		DashLengthMeters: lengthMeters, DashGapMeters: gapMeters, DashOffsetMeters: offsetMeters,
	}
}

func flatGrayLaneWithLeftLine(laneWidthMeters float64, line road.Line) road.Config {
	return road.Config{
		TileLengthMeters: 1,
		Seed:             42,
		Surface: surface.Config{
			GrainMillimeters: surface.DefaultGrainMillimeters,
			Color:            surface.Color{Source: surface.ColorProcedural, BaseColor: gray},
			Height:           surface.Height{Source: surface.HeightNone},
			Smoothness:       surface.Scalar{Source: surface.ScalarProcedural},
			AO:               surface.Scalar{Source: surface.ScalarProcedural},
		},
		Lanes:      []road.Lane{{WidthMeters: laneWidthMeters}},
		Lines:      []road.Line{line, {}},
		Weathering: road.Weathering{PaintThicknessMillimeters: paintMillimeters},
	}
}

func oneMeterLaneWithQuarterMeterLine(stroke road.Stroke) road.Config {
	return flatGrayLaneWithLeftLine(1, road.Line{Strokes: []road.Stroke{stroke}})
}

func withWear(stroke road.Stroke, wear float64) road.Stroke {
	stroke.WeatheringOverride = &road.WeatheringOverride{Wear: wear}
	return stroke
}

func grainNoiseOf(config road.Config, widthPixels int) []float32 {
	return surface.UniformGrainNoise(config.Seed, surface.Grid{
		Width:  widthPixels,
		Height: heightPixels,
		SizeU:  road.ResolveLayout(config).RoadWidthMeters,
		SizeV:  config.TileLengthMeters,
	})
}

func unevenlyDarkened(paint srgb.RGB, wear, grainNoise float32) srgb.RGB {
	return paint.Scale(1 - wear*0.5*grainNoise)
}

func assertColorAt(t *testing.T, name string, channels surface.Channels, pixel int, want srgb.RGB) {
	t.Helper()
	color := channels.Color[pixel]
	if !closeTo(color.R, want.R) || !closeTo(color.G, want.G) || !closeTo(color.B, want.B) {
		t.Errorf("%s: color of pixel %d = %v; want %v", name, pixel, color, want)
	}
}

func assertSmoothnessAt(t *testing.T, name string, channels surface.Channels, pixel int, want float32) {
	t.Helper()
	if smoothness := channels.Smoothness[pixel]; !closeTo(smoothness, want) {
		t.Errorf("%s: smoothness of pixel %d = %v; want %v", name, pixel, smoothness, want)
	}
}

func TestRenderPaintsASolidStrokeAlongTheWholeTile(t *testing.T) {
	config := oneMeterLaneWithQuarterMeterLine(solidStroke(white, 0.25))

	channels := render(t, config, widthOfSixteenthMeterPixels)

	assertColumn(t, "first column of the stroke", channels, 0, white.RGB())
	assertColumn(t, "last column of the stroke", channels, lastColumnOfStroke, white.RGB())
	assertColumn(t, "first column of the lane", channels, firstColumnBesideStroke, gray.RGB())
	assertColumnHeight(t, "first column of the stroke", channels, 0, paintMillimeters)
	assertColumnHeight(t, "last column of the stroke", channels, lastColumnOfStroke, paintMillimeters)
	assertColumnHeight(t, "first column of the lane", channels, firstColumnBesideStroke, 0)
	assertColumnSmoothness(t, "first column of the stroke", channels, 0, paintSmoothness)
	assertColumnSmoothness(t, "last column of the stroke", channels, lastColumnOfStroke, paintSmoothness)
}

func TestRenderMixesPaintAndGroundByCoveredAreaInLinearSpace(t *testing.T) {
	const widthOfEighthMeterPixels, columnHalfCoveredByStroke = 8, 1
	config := flatGrayLaneWithLeftLine(0.8125, road.Line{Strokes: []road.Stroke{solidStroke(white, 0.1875)}})

	channels := render(t, config, widthOfEighthMeterPixels)

	halfPaintHalfGround := white.RGB().Linear().Scale(0.5).Add(gray.RGB().Linear().Scale(0.5)).SRGB()
	assertColumn(t, "column inside the stroke", channels, 0, white.RGB())
	assertColumn(t, "column half covered by the stroke", channels, columnHalfCoveredByStroke, halfPaintHalfGround)
	assertColumnHeight(t, "column half covered by the stroke", channels, columnHalfCoveredByStroke, paintMillimeters/2)
	assertColumn(t, "column beside the stroke", channels, 2, gray.RGB())
}

func TestPaintThicknessFactorMultipliesTheThicknessOfAStroke(t *testing.T) {
	stroke := solidStroke(white, 0.25)
	stroke.PaintThicknessFactor = 2
	config := oneMeterLaneWithQuarterMeterLine(stroke)

	channels := render(t, config, widthOfSixteenthMeterPixels)

	assertColumnHeight(t, "column of the stroke", channels, 0, 2*paintMillimeters)
}

func TestLineWearThinsThePaintAndBringsItsSmoothnessTowardTheGround(t *testing.T) {
	const pixelOfStroke = 5 * widthOfSixteenthMeterPixels
	config := oneMeterLaneWithQuarterMeterLine(solidStroke(white, 0.25))
	config.Weathering.LineWear = 1
	ground := render(t, config, widthOfSixteenthMeterPixels).Smoothness[pixelOfStroke]
	config.Weathering.LineWear = 0.4

	channels := render(t, config, widthOfSixteenthMeterPixels)

	assertColumnHeight(t, "column of the stroke", channels, 0, paintMillimeters*0.6)
	assertSmoothnessAt(t, "pixel of the stroke", channels, pixelOfStroke, paintSmoothness+(ground-paintSmoothness)*0.4)
}

func TestLineWearDarkensThePaintByTheGrainNoiseAndShowsTheGroundThroughIt(t *testing.T) {
	const widthOfTwoMillimeterPixels = 32
	config := flatGrayLaneWithLeftLine(0.056, road.Line{Strokes: []road.Stroke{solidStroke(white, 0.008)}})
	config.TileLengthMeters = 0.064
	config.Weathering.LineWear = 0.4
	grainNoise := grainNoiseOf(config, widthOfTwoMillimeterPixels)

	channels := render(t, config, widthOfTwoMillimeterPixels)

	for _, pixelOfStroke := range []int{0, 5*widthOfTwoMillimeterPixels + 2, 15*widthOfTwoMillimeterPixels + lastColumnOfStroke} {
		want := gray.RGB().Lerp(unevenlyDarkened(white.RGB(), 0.4, grainNoise[pixelOfStroke]), 0.6)
		assertColorAt(t, "pixel of the stroke", channels, pixelOfStroke, want)
	}
}

func TestLineFadeIsAppliedAfterTheUnevenDarkening(t *testing.T) {
	const pixelOfStroke = 5 * widthOfSixteenthMeterPixels
	config := oneMeterLaneWithQuarterMeterLine(solidStroke(yellow, 0.25))
	config.Weathering.LineWear = 0.4
	config.Weathering.LineFade = 0.5
	grainNoise := grainNoiseOf(config, widthOfSixteenthMeterPixels)[pixelOfStroke]

	channels := render(t, config, widthOfSixteenthMeterPixels)

	darkenedThenFaded := unevenlyDarkened(yellow.RGB(), 0.4, grainNoise).Lerp(middleGray, 0.2)
	assertColorAt(t, "pixel of the stroke", channels, pixelOfStroke, gray.RGB().Lerp(darkenedThenFaded, 0.6))
}

func TestLineWearOfOneRemovesThePaint(t *testing.T) {
	config := oneMeterLaneWithQuarterMeterLine(solidStroke(white, 0.25))
	config.Weathering.LineWear = 1

	channels := render(t, config, widthOfSixteenthMeterPixels)

	assertColumn(t, "column of the stroke", channels, 0, gray.RGB())
	assertColumnHeight(t, "column of the stroke", channels, 0, 0)
}

func TestLineFadeMovesThePaintTowardMiddleGray(t *testing.T) {
	config := oneMeterLaneWithQuarterMeterLine(solidStroke(yellow, 0.25))
	config.Weathering.LineFade = 0.5

	channels := render(t, config, widthOfSixteenthMeterPixels)

	assertColumn(t, "column of the stroke", channels, 0, yellow.RGB().Lerp(middleGray, 0.2))
	assertColumnHeight(t, "column of the stroke", channels, 0, paintMillimeters)
}

func TestWeatheringOverrideReplacesLineWearAndLineFadeForItsStroke(t *testing.T) {
	stroke := solidStroke(yellow, 0.25)
	stroke.WeatheringOverride = &road.WeatheringOverride{Wear: 0, Fade: 0.5}
	config := oneMeterLaneWithQuarterMeterLine(stroke)
	config.Weathering.LineWear = 1
	config.Weathering.LineFade = 1

	channels := render(t, config, widthOfSixteenthMeterPixels)

	assertColumn(t, "column of the stroke", channels, 0, yellow.RGB().Lerp(middleGray, 0.2))
	assertColumnHeight(t, "column of the stroke", channels, 0, paintMillimeters)
}

func TestLineEdgeFadeBlendsTheOuterBandOfAStrokeWithTheGround(t *testing.T) {
	config := oneMeterLaneWithQuarterMeterLine(solidStroke(white, 0.25))
	config.Weathering.LineEdgeFade = 0.5
	config.Weathering.LineEdgeFadeWidthMillimeters = 62.5

	channels := render(t, config, widthOfSixteenthMeterPixels)

	halfwayToGround := gray.RGB().Lerp(white.RGB(), 0.5)
	assertColumn(t, "left band", channels, 0, halfwayToGround)
	assertColumn(t, "left column inside the bands", channels, 1, white.RGB())
	assertColumn(t, "right column inside the bands", channels, 2, white.RGB())
	assertColumn(t, "right band", channels, lastColumnOfStroke, halfwayToGround)
	assertColumnHeight(t, "left band", channels, 0, paintMillimeters)
}

func TestLineEdgeFadeBandMixesWithItsNeighborsByCoveredAreaWhereItEndsInsideAPixel(t *testing.T) {
	const widthOfEighthMeterPixels = 8
	config := flatGrayLaneWithLeftLine(0.8125, road.Line{Strokes: []road.Stroke{solidStroke(white, 0.1875)}})
	config.Weathering.LineEdgeFade = 0.5
	config.Weathering.LineEdgeFadeWidthMillimeters = 62.5

	channels := render(t, config, widthOfEighthMeterPixels)

	band := gray.RGB().Lerp(white.RGB(), 0.5).Linear()
	halfBandHalfInterior := band.Scale(0.5).Add(white.RGB().Linear().Scale(0.5)).SRGB()
	halfBandHalfGround := band.Scale(0.5).Add(gray.RGB().Linear().Scale(0.5)).SRGB()
	assertColumn(t, "column with the left band and the interior", channels, 0, halfBandHalfInterior)
	assertColumn(t, "column with the right band and the ground", channels, 1, halfBandHalfGround)
}

func TestLineEdgeFadeIsAppliedToThePaintThatLineWearLeaves(t *testing.T) {
	const pixelOfLeftBand = 5 * widthOfSixteenthMeterPixels
	config := oneMeterLaneWithQuarterMeterLine(solidStroke(white, 0.25))
	config.Weathering.LineWear = 0.4
	config.Weathering.LineEdgeFade = 0.5
	config.Weathering.LineEdgeFadeWidthMillimeters = 62.5
	grainNoise := grainNoiseOf(config, widthOfSixteenthMeterPixels)[pixelOfLeftBand]

	channels := render(t, config, widthOfSixteenthMeterPixels)

	want := gray.RGB().Lerp(unevenlyDarkened(white.RGB(), 0.4, grainNoise), 0.6*0.5)
	assertColorAt(t, "pixel of the left band", channels, pixelOfLeftBand, want)
}

func TestLineEdgeFadeCoversAStrokeNarrowerThanTwoBands(t *testing.T) {
	config := oneMeterLaneWithQuarterMeterLine(solidStroke(white, 0.25))
	config.Weathering.LineEdgeFade = 0.5
	config.Weathering.LineEdgeFadeWidthMillimeters = 200

	channels := render(t, config, widthOfSixteenthMeterPixels)

	halfwayToGround := gray.RGB().Lerp(white.RGB(), 0.5)
	assertColumn(t, "left column", channels, 0, halfwayToGround)
	assertColumn(t, "column in the middle", channels, 1, halfwayToGround)
	assertColumn(t, "right column", channels, lastColumnOfStroke, halfwayToGround)
}

func TestDashedStrokeRepeatsFromItsOffsetAndContinuesAcrossTheTileBoundary(t *testing.T) {
	tests := []struct {
		name                   string
		offsetMeters           float64
		paintedRows, emptyRows []int
	}{
		{"dashes inside the tile", 0.125, []int{2, 5, 10, 13}, []int{0, 1, 6, 9, 14, 15}},
		{"dash across the tile boundary", 0.875, []int{14, 15, 0, 1, 6, 9}, []int{2, 5, 10, 13}},
		{"negative offset", -0.125, []int{14, 15, 0, 1, 6, 9}, []int{2, 5, 10, 13}},
	}
	for _, test := range tests {
		config := oneMeterLaneWithQuarterMeterLine(quarterMeterDashes(0.25, 0.25, test.offsetMeters))

		channels := render(t, config, widthOfSixteenthMeterPixels)

		for _, row := range test.paintedRows {
			assertPixel(t, test.name+", painted row", channels, 0, row, white.RGB(), paintMillimeters)
		}
		for _, row := range test.emptyRows {
			assertPixel(t, test.name+", empty row", channels, 0, row, gray.RGB(), 0)
		}
	}
}

func TestDashedStrokeCoversPartOfTheRowsAtItsEnds(t *testing.T) {
	const rowHalfCoveredByDashStart, rowHalfCoveredByDashEnd = 2, 6
	config := oneMeterLaneWithQuarterMeterLine(quarterMeterDashes(0.25, 0.25, 0.15625))

	channels := render(t, config, widthOfSixteenthMeterPixels)

	halfPaintHalfGround := white.RGB().Linear().Scale(0.5).Add(gray.RGB().Linear().Scale(0.5)).SRGB()
	assertPixel(t, "row at the start of a dash", channels, 0, rowHalfCoveredByDashStart, halfPaintHalfGround, paintMillimeters/2)
	assertPixel(t, "row inside a dash", channels, 0, 3, white.RGB(), paintMillimeters)
	assertPixel(t, "row at the end of a dash", channels, 0, rowHalfCoveredByDashEnd, halfPaintHalfGround, paintMillimeters/2)
	assertPixel(t, "row in a gap", channels, 0, 7, gray.RGB(), 0)
}

func TestDashedStrokeKeepsItsPeriodAndStopsAtTheTileBoundaryWhenThePeriodDoesNotDivideTheTile(t *testing.T) {
	config := oneMeterLaneWithQuarterMeterLine(quarterMeterDashes(0.3125, 0.3125, 0))

	channels := render(t, config, widthOfSixteenthMeterPixels)

	assertPixel(t, "first row of the first dash", channels, 0, 0, white.RGB(), paintMillimeters)
	assertPixel(t, "last row of the first dash", channels, 0, 4, white.RGB(), paintMillimeters)
	assertPixel(t, "first row of the gap", channels, 0, 5, gray.RGB(), 0)
	assertPixel(t, "last row of the gap", channels, 0, 9, gray.RGB(), 0)
	assertPixel(t, "first row of the second dash", channels, 0, 10, white.RGB(), paintMillimeters)
	assertPixel(t, "last row of the second dash", channels, 0, 14, white.RGB(), paintMillimeters)
	assertPixel(t, "row before the tile boundary", channels, 0, 15, gray.RGB(), 0)
}

func TestDashedStrokeThatDoesNotFitTheTileIsDrawnFromTheDashThatStartsBeforeTheTile(t *testing.T) {
	config := oneMeterLaneWithQuarterMeterLine(quarterMeterDashes(0.3125, 0.3125, 0.4375))

	channels := render(t, config, widthOfSixteenthMeterPixels)

	assertPixel(t, "first row of the tile", channels, 0, 0, white.RGB(), paintMillimeters)
	assertPixel(t, "last row of the dash that starts before the tile", channels, 0, 1, white.RGB(), paintMillimeters)
	assertPixel(t, "first row of the gap", channels, 0, 2, gray.RGB(), 0)
	assertPixel(t, "last row of the gap", channels, 0, 6, gray.RGB(), 0)
	assertPixel(t, "first row of the dash at the offset", channels, 0, 7, white.RGB(), paintMillimeters)
	assertPixel(t, "last row of the dash at the offset", channels, 0, 11, white.RGB(), paintMillimeters)
	assertPixel(t, "row after the dash at the offset", channels, 0, 12, gray.RGB(), 0)
	assertPixel(t, "row before the tile boundary", channels, 0, 15, gray.RGB(), 0)
}

func TestDashedStrokeWhoseGapClosesWhenFittedToTheTileIsPaintedAsASolidStroke(t *testing.T) {
	const columnInsideTheBandsAlongU = 1
	config := oneMeterLaneWithQuarterMeterLine(quarterMeterDashes(0.5, 0.0005, 0.125))
	config.Weathering.LineEdgeFade = 1
	config.Weathering.LineEdgeFadeWidthMillimeters = 62.5

	channels := render(t, config, widthOfSixteenthMeterPixels)

	assertColumn(t, "column inside the bands along U", channels, columnInsideTheBandsAlongU, white.RGB())
	assertColumnHeight(t, "column inside the bands along U", channels, columnInsideTheBandsAlongU, paintMillimeters)
}

func TestDashedStrokeAdjustsItsGapWhenThePeriodMissesTheTileByAMillimeter(t *testing.T) {
	config := oneMeterLaneWithQuarterMeterLine(quarterMeterDashes(0.25, 0.2505, 0.125))

	channels := render(t, config, widthOfSixteenthMeterPixels)

	assertPixel(t, "first row of the second dash", channels, 0, 10, white.RGB(), paintMillimeters)
	assertPixel(t, "last row of the second dash", channels, 0, 13, white.RGB(), paintMillimeters)
	assertPixel(t, "row after the second dash", channels, 0, 14, gray.RGB(), 0)
}

func TestLineEdgeFadeBlendsTheEndsOfDashesWithTheGround(t *testing.T) {
	const columnInsideTheBandsAlongU = 1
	config := oneMeterLaneWithQuarterMeterLine(quarterMeterDashes(0.25, 0.25, 0.125))
	config.Weathering.LineEdgeFade = 0.5
	config.Weathering.LineEdgeFadeWidthMillimeters = 62.5

	channels := render(t, config, widthOfSixteenthMeterPixels)

	halfwayToGround := gray.RGB().Lerp(white.RGB(), 0.5)
	assertPixel(t, "first row of a dash", channels, columnInsideTheBandsAlongU, 2, halfwayToGround, paintMillimeters)
	assertPixel(t, "second row of a dash", channels, columnInsideTheBandsAlongU, 3, white.RGB(), paintMillimeters)
	assertPixel(t, "third row of a dash", channels, columnInsideTheBandsAlongU, 4, white.RGB(), paintMillimeters)
	assertPixel(t, "last row of a dash", channels, columnInsideTheBandsAlongU, 5, halfwayToGround, paintMillimeters)
	assertPixel(t, "band along U inside a dash", channels, 0, 3, halfwayToGround, paintMillimeters)
	assertPixel(t, "corner of a dash", channels, 0, 2, halfwayToGround, paintMillimeters)
	assertPixel(t, "first row of the second dash", channels, columnInsideTheBandsAlongU, 10, halfwayToGround, paintMillimeters)
}

func TestLineEdgeFadeBandAtTheEndOfADashMixesWithTheInteriorWhereItEndsInsideARow(t *testing.T) {
	const columnInsideTheBandsAlongU = 1
	config := oneMeterLaneWithQuarterMeterLine(quarterMeterDashes(0.25, 0.25, 0.125))
	config.Weathering.LineEdgeFade = 0.5
	config.Weathering.LineEdgeFadeWidthMillimeters = 31.25

	channels := render(t, config, widthOfSixteenthMeterPixels)

	band := gray.RGB().Lerp(white.RGB(), 0.5).Linear()
	halfBandHalfInterior := band.Scale(0.5).Add(white.RGB().Linear().Scale(0.5)).SRGB()
	assertPixel(t, "first row of a dash", channels, columnInsideTheBandsAlongU, 2, halfBandHalfInterior, paintMillimeters)
	assertPixel(t, "second row of a dash", channels, columnInsideTheBandsAlongU, 3, white.RGB(), paintMillimeters)
	assertPixel(t, "last row of a dash", channels, columnInsideTheBandsAlongU, 5, halfBandHalfInterior, paintMillimeters)
}

func TestLineEdgeFadeCoversADashShorterThanTwoBands(t *testing.T) {
	const columnInsideTheBandsAlongU = 1
	config := oneMeterLaneWithQuarterMeterLine(quarterMeterDashes(0.0625, 0.4375, 0.125))
	config.Weathering.LineEdgeFade = 0.5
	config.Weathering.LineEdgeFadeWidthMillimeters = 62.5

	channels := render(t, config, widthOfSixteenthMeterPixels)

	halfwayToGround := gray.RGB().Lerp(white.RGB(), 0.5)
	assertPixel(t, "row of the first dash", channels, columnInsideTheBandsAlongU, 2, halfwayToGround, paintMillimeters)
	assertPixel(t, "row of the second dash", channels, columnInsideTheBandsAlongU, 10, halfwayToGround, paintMillimeters)
	assertPixel(t, "row after the first dash", channels, columnInsideTheBandsAlongU, 3, gray.RGB(), 0)
}

func whiteStrokeUnderNarrowerYellowStroke(lowerWear, upperWear float64) road.Config {
	line := road.Line{
		Strokes:        []road.Stroke{withWear(solidStroke(white, 0.25), lowerWear), withWear(solidStroke(yellow, 0.125), upperWear)},
		SpacingsMeters: []float64{0},
	}
	return flatGrayLaneWithLeftLine(1, line)
}

func TestWornUpperStrokeShowsTheStrokeBelowAndMovesItsSmoothnessTowardTheGround(t *testing.T) {
	const columnUnderUpperStroke, row = 1, 5
	const pixelUnderUpperStroke = row*widthOfSixteenthMeterPixels + columnUnderUpperStroke
	ground := render(t, whiteStrokeUnderNarrowerYellowStroke(1, 1), widthOfSixteenthMeterPixels).Smoothness[pixelUnderUpperStroke]
	config := whiteStrokeUnderNarrowerYellowStroke(0, 0.5)
	grainNoise := grainNoiseOf(config, widthOfSixteenthMeterPixels)[pixelUnderUpperStroke]

	channels := render(t, config, widthOfSixteenthMeterPixels)

	lowerStrokeThroughUpperStroke := white.RGB().Lerp(unevenlyDarkened(yellow.RGB(), 0.5, grainNoise), 0.5)
	assertPixel(t, "under the upper stroke", channels, columnUnderUpperStroke, row, lowerStrokeThroughUpperStroke, paintMillimeters*1.5)
	assertSmoothnessAt(t, "under the upper stroke", channels, pixelUnderUpperStroke, paintSmoothness+(ground-paintSmoothness)*0.5)
}

func TestLaterStrokeOfALineIsPaintedOverEarlierOnes(t *testing.T) {
	line := road.Line{
		Strokes:        []road.Stroke{solidStroke(white, 0.25), solidStroke(yellow, 0.125)},
		SpacingsMeters: []float64{0},
	}
	config := flatGrayLaneWithLeftLine(1, line)

	channels := render(t, config, widthOfSixteenthMeterPixels)

	assertColumn(t, "left of the upper stroke", channels, 0, white.RGB())
	assertColumn(t, "left column of the upper stroke", channels, 1, yellow.RGB())
	assertColumn(t, "right column of the upper stroke", channels, 2, yellow.RGB())
	assertColumn(t, "right of the upper stroke", channels, lastColumnOfStroke, white.RGB())
	assertColumnHeight(t, "left of the upper stroke", channels, 0, paintMillimeters)
	assertColumnHeight(t, "under the upper stroke", channels, 1, 2*paintMillimeters)
	assertColumnSmoothness(t, "under the upper stroke", channels, 1, paintSmoothness)
}

func TestStrokesThatTouchInsideAPixelLeaveNoGroundBetweenThem(t *testing.T) {
	const widthOfSixteenthMeterPixelsForOneMeter, columnSharedByBothStrokes = 16, 1
	line := road.Line{
		Strokes:        []road.Stroke{solidStroke(white, 0.09375), solidStroke(yellow, 0.09375)},
		SpacingsMeters: []float64{0.09375},
	}
	config := flatGrayLaneWithLeftLine(0.8125, line)

	channels := render(t, config, widthOfSixteenthMeterPixelsForOneMeter)

	halfWhiteHalfYellow := white.RGB().Linear().Scale(0.5).Add(yellow.RGB().Linear().Scale(0.5)).SRGB()
	assertColumn(t, "column inside the left stroke", channels, 0, white.RGB())
	assertColumn(t, "column shared by both strokes", channels, columnSharedByBothStrokes, halfWhiteHalfYellow)
	assertColumn(t, "column inside the right stroke", channels, 2, yellow.RGB())
	assertColumnHeight(t, "column shared by both strokes", channels, columnSharedByBothStrokes, paintMillimeters)
}

func TestWetSurfaceRaisesTheSmoothnessOfTheGroundAndThePaint(t *testing.T) {
	config := oneMeterLaneWithQuarterMeterLine(solidStroke(white, 0.25))
	dry := render(t, config, widthOfSixteenthMeterPixels)
	config.Weathering.WetSurface = true

	wet := render(t, config, widthOfSixteenthMeterPixels)

	assertColumnSmoothness(t, "column of the stroke", wet, 0, paintSmoothness+(1-paintSmoothness)*0.65)
	for i, smoothness := range dry.Smoothness {
		if want := smoothness + (1-smoothness)*0.65; !closeTo(wet.Smoothness[i], want) {
			t.Fatalf("smoothness[%d] = %v; want %v, 65%% of the way from the dry value %v to 1", i, wet.Smoothness[i], want, smoothness)
		}
	}
	if !reflect.DeepEqual(wet.Color, dry.Color) || !reflect.DeepEqual(wet.HeightMillimeters, dry.HeightMillimeters) || !reflect.DeepEqual(wet.AO, dry.AO) {
		t.Error("the wet surface changed the color, the height or the AO")
	}
}

func TestPaintDoesNotChangeTheAO(t *testing.T) {
	config := oneMeterLaneWithQuarterMeterLine(solidStroke(white, 0.25))
	painted := render(t, config, widthOfSixteenthMeterPixels)
	config.Weathering.LineWear = 1

	withoutPaint := render(t, config, widthOfSixteenthMeterPixels)

	if !reflect.DeepEqual(painted.AO, withoutPaint.AO) {
		t.Error("the AO differs between a painted stroke and a stroke worn away")
	}
}

func wornDashesUnderATireTrack() road.Config {
	config := oneMeterLaneWithQuarterMeterLine(quarterMeterDashes(0.25, 0.25, 0.125))
	config.Weathering.LineWear = 0.4
	config.Weathering.LineEdgeFade = 0.5
	config.Weathering.LineEdgeFadeWidthMillimeters = 62.5
	config.Weathering.TireTrackWear = 1
	config.Weathering.TireTrack = road.TireTrack{WidthMeters: 1, SpacingMeters: 1, Color: black, Opacity: 0.5}
	return config
}

func TestSeedChangesTheUnevenDarkeningOfWornPaint(t *testing.T) {
	config := wornDashesUnderATireTrack()
	config.Seed = 1
	first := render(t, config, widthOfSixteenthMeterPixels)
	config.Seed = 2

	second := render(t, config, widthOfSixteenthMeterPixels)

	if reflect.DeepEqual(first.Color, second.Color) {
		t.Error("the color is the same for two seeds")
	}
}

func TestRenderDoesNotDependOnTheNumberOfWorkers(t *testing.T) {
	config := wornDashesUnderATireTrack()
	previous := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(previous)

	withOneWorker := render(t, config, widthOfSixteenthMeterPixels)
	runtime.GOMAXPROCS(3)
	withThreeWorkers := render(t, config, widthOfSixteenthMeterPixels)

	if !reflect.DeepEqual(withOneWorker, withThreeWorkers) {
		t.Error("the channels differ between 1 worker and 3 workers")
	}
}

func TestPaintThicknessIsAddedToTheHeightOfTheGround(t *testing.T) {
	config := oneMeterLaneWithQuarterMeterLine(solidStroke(white, 0.25))
	config.Surface.Height = surface.Height{Source: surface.HeightNoise, Style: surface.NoiseStandard, Intensity: 1}
	painted := render(t, config, widthOfSixteenthMeterPixels)
	config.Weathering.LineWear = 1

	wornAway := render(t, config, widthOfSixteenthMeterPixels)

	const pixelOfStroke, pixelOfLane = 5*widthOfSixteenthMeterPixels + lastColumnOfStroke, 5*widthOfSixteenthMeterPixels + firstColumnBesideStroke
	if wornAway.HeightMillimeters[pixelOfStroke] == 0 {
		t.Fatal("the ground is flat; want a ground with relief")
	}
	if added := painted.HeightMillimeters[pixelOfStroke] - wornAway.HeightMillimeters[pixelOfStroke]; !closeTo(added, paintMillimeters) {
		t.Errorf("the paint added %v mm to the ground under the stroke; want %v", added, paintMillimeters)
	}
	if painted.HeightMillimeters[pixelOfLane] != wornAway.HeightMillimeters[pixelOfLane] {
		t.Errorf("the height beside the stroke is %v mm with paint and %v mm without it; want the same height",
			painted.HeightMillimeters[pixelOfLane], wornAway.HeightMillimeters[pixelOfLane])
	}
}

func TestSmoothnessOfARowPartlyCoveredByADashMovesTowardThePaintByTheCoveredShare(t *testing.T) {
	const pixelHalfCoveredByDashStart = 2 * widthOfSixteenthMeterPixels
	config := oneMeterLaneWithQuarterMeterLine(quarterMeterDashes(0.25, 0.25, 0.15625))
	painted := render(t, config, widthOfSixteenthMeterPixels)
	config.Weathering.LineWear = 1

	wornAway := render(t, config, widthOfSixteenthMeterPixels)

	ground := wornAway.Smoothness[pixelHalfCoveredByDashStart]
	if got, want := painted.Smoothness[pixelHalfCoveredByDashStart], ground+(paintSmoothness-ground)*0.5; !closeTo(got, want) {
		t.Errorf("smoothness = %v; want %v, halfway from the ground %v to the paint %v", got, want, ground, paintSmoothness)
	}
}

func TestSmoothnessOfAPartlyCoveredPixelMovesTowardThePaintByTheCoveredShare(t *testing.T) {
	const widthOfEighthMeterPixels, pixelHalfCoveredByStroke = 8, 3*8 + 1
	config := flatGrayLaneWithLeftLine(0.8125, road.Line{Strokes: []road.Stroke{solidStroke(white, 0.1875)}})
	painted := render(t, config, widthOfEighthMeterPixels)
	config.Weathering.LineWear = 1

	wornAway := render(t, config, widthOfEighthMeterPixels)

	ground := wornAway.Smoothness[pixelHalfCoveredByStroke]
	if got, want := painted.Smoothness[pixelHalfCoveredByStroke], ground+(paintSmoothness-ground)*0.5; !closeTo(got, want) {
		t.Errorf("smoothness = %v; want %v, halfway from the ground %v to the paint %v", got, want, ground, paintSmoothness)
	}
}

func TestGrainSizeOfTheSurfaceDoesNotChangeTheWearOfThePaint(t *testing.T) {
	defaultGrains := oneMeterLaneWithQuarterMeterLine(withWear(solidStroke(white, 0.25), 0.5))
	fineGrains := defaultGrains
	fineGrains.Surface.GrainMillimeters = 2

	want := render(t, defaultGrains, 32).Color
	got := render(t, fineGrains, 32).Color

	if !reflect.DeepEqual(got, want) {
		t.Error("the color of the worn paint differs between surface grains of 2 mm and 8 mm")
	}
}
