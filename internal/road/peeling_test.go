package road_test

import (
	"cmp"
	"reflect"
	"runtime"
	"slices"
	"testing"

	"github.com/MitarashiDango/surface-texture-generator/internal/imageio"
	"github.com/MitarashiDango/surface-texture-generator/internal/imageio/imagetest"
	"github.com/MitarashiDango/surface-texture-generator/internal/road"
	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
)

const (
	metersOfCentimeterPixel         = 0.01
	centimeterPixelsAcrossTheRoad   = 400
	centimeterPixelsAcrossTheStroke = 396
	centimeterPixelsAlongTheTile    = 400
)

func roadAlmostCoveredByAPeelingStroke(lineWear float64) road.Config {
	config := flatGrayLaneWithLeftLine(0.04, road.Line{Strokes: []road.Stroke{solidStroke(white, 3.96)}})
	config.TileLengthMeters = 4
	config.Weathering.LineWear = lineWear
	config.Weathering.LinePeeling = 1
	return config
}

func renderCentimeterPixels(t *testing.T, config road.Config) surface.Channels {
	t.Helper()
	return renderRows(t, config, centimeterPixelsAcrossTheRoad, centimeterPixelsAlongTheTile)
}

func paintAndGroundOf(t *testing.T, config road.Config) (paint []float32, ground surface.Channels) {
	t.Helper()
	painted := renderCentimeterPixels(t, config)
	config.Weathering.LineWear = 1
	ground = renderCentimeterPixels(t, config)
	return paintOn(ground, painted), ground
}

func paintOn(ground, painted surface.Channels) []float32 {
	paint := make([]float32, len(painted.HeightMillimeters))
	for i, height := range painted.HeightMillimeters {
		paint[i] = height - ground.HeightMillimeters[i]
	}
	return paint
}

func insideTheStroke[T any](values []T) []T {
	var inside []T
	for row := range slices.Chunk(values, centimeterPixelsAcrossTheRoad) {
		inside = append(inside, row[:centimeterPixelsAcrossTheStroke]...)
	}
	return inside
}

func paintedAndBarePixelsOfTheFirstRow(channels surface.Channels) (painted, bare int) {
	paint := channels.HeightMillimeters[:centimeterPixelsAcrossTheStroke]
	return slices.Index(paint, slices.Max(paint)), slices.Index(paint, slices.Min(paint))
}

func valuesWherePaintIsBetween(values, paint []float32, thinnest, thickest float32) []float32 {
	var selected []float32
	for i, millimeters := range paint {
		if thinnest <= millimeters && millimeters <= thickest {
			selected = append(selected, values[i])
		}
	}
	return selected
}

func withCoarseStones(config road.Config) road.Config {
	config.Surface.GrainMillimeters = 50
	config.Surface.Height = surface.Height{Source: surface.HeightStones, Intensity: 1, Exposure: 0.7}
	return config
}

func withUniformHeightImage(t *testing.T, config road.Config) road.Config {
	t.Helper()
	config.Surface.ImageSizeMeters = surface.SizeUV{U: 1, V: 1}
	config.Surface.SeamBlend = surface.SeamBlend{U: true, V: true, OverlapRatio: 0.15}
	config.Surface.Height = surface.Height{
		Source:           surface.HeightImage,
		Image:            imageio.Ref{File: imageio.File{Path: imagetest.Gray(t, slices.Repeat([][]uint8{slices.Repeat([]uint8{77}, 64)}, 64)...)}, Channel: imageio.ChannelLuminance},
		RangeMillimeters: 3,
	}
	return config
}

func peelabilitiesOf(config road.Config, ground surface.Channels) []float64 {
	grid := ground.Grid
	eightCentimeterPatches := surface.NewPeelingNoise(config.Seed, 0, surface.SizeUV{U: 0.08, V: 0.08}, grid.SizeV)
	threeCentimeterPatches := surface.NewPeelingNoise(config.Seed, 1, surface.SizeUV{U: 0.03, V: 0.03}, grid.SizeV)
	mean, deviation := meanAndDeviationOf(ground.HeightMillimeters)
	peelabilities := make([]float64, len(ground.HeightMillimeters))
	for i, height := range ground.HeightMillimeters {
		u, v := (float64(i%grid.Width)+0.5)*grid.PixelU(), (float64(i/grid.Width)+0.5)*grid.PixelV()
		relief := (float64(height) - mean) / deviation
		peelabilities[i] = relief + 4.2*eightCentimeterPatches.At(u, v) + 2.8*threeCentimeterPatches.At(u, v)
	}
	return peelabilities
}

func inAscendingOrderOf(keys []float64, values []float32) []float32 {
	indexes := make([]int, len(keys))
	for i := range indexes {
		indexes[i] = i
	}
	slices.SortFunc(indexes, func(a, b int) int { return cmp.Compare(keys[a], keys[b]) })
	ordered := make([]float32, len(values))
	for i, index := range indexes {
		ordered[i] = values[index]
	}
	return ordered
}

func TestLinePeelingDoesNotChangeUnwornPaintAndPaintThatIsWornAway(t *testing.T) {
	for _, lineWear := range []float64{0, 1} {
		config := withRelief(roadAlmostCoveredByAPeelingStroke(lineWear))
		peeling := renderCentimeterPixels(t, config)
		config.Weathering.LinePeeling = 0

		wornEvenly := renderCentimeterPixels(t, config)

		if !reflect.DeepEqual(peeling, wornEvenly) {
			t.Errorf("line wear %v: the channels differ between peeling paint and evenly worn paint", lineWear)
		}
	}
}

func TestLinePeelingKeepsTheMeanCoverageOfThePaint(t *testing.T) {
	config := roadAlmostCoveredByAPeelingStroke(1)
	grounds := []struct {
		name   string
		config road.Config
	}{
		{"flat ground", config},
		{"noise", withRelief(config)},
		{"stones", withCoarseStones(config)},
	}
	tests := []struct {
		name                   string
		lineWear, wantCoverage float64
	}{
		{"slightly worn", 0.01, 0.99},
		{"half worn", 0.5, 0.5},
		{"almost worn away", 0.99, 0.01},
	}
	for _, ground := range grounds {
		bare := renderCentimeterPixels(t, ground.config)
		for _, test := range tests {
			ground.config.Weathering.LineWear = test.lineWear

			paint := insideTheStroke(paintOn(bare, renderCentimeterPixels(t, ground.config)))

			mean, _ := meanAndDeviationOf(paint)
			if coverage := mean / paintMillimeters; coverage < test.wantCoverage-0.004 || coverage > test.wantCoverage+0.004 {
				t.Errorf("%s on %s: the paint covers %v of the stroke; want %v", test.name, ground.name, coverage, test.wantCoverage)
			}
		}
	}
}

func TestMeanCoverageOfPeelingPaintDoesNotDependOnTheResolution(t *testing.T) {
	const laneMetersTooNarrowToMatter = 0.001
	tests := []struct {
		name              string
		strokeMeters      float64
		tileMeters        float64
		widthPixels, rows int
	}{
		{"pixels that divide the wide patches evenly", 20.479, 20.48, 768, 768},
		{"fewer pixels than samples", 0.999, 1, 64, 32},
		{"pixels longer than the patches", 3.999, 40, 1024, 128},
	}
	for _, test := range tests {
		config := flatGrayLaneWithLeftLine(laneMetersTooNarrowToMatter, road.Line{Strokes: []road.Stroke{solidStroke(white, test.strokeMeters)}})
		config.TileLengthMeters = test.tileMeters
		config.Weathering.LineWear = 0.15
		config.Weathering.LinePeeling = 1

		channels := renderRows(t, config, test.widthPixels, test.rows)

		mean, _ := meanAndDeviationOf(channels.HeightMillimeters)
		if coverage := mean / paintMillimeters; coverage < 0.846 || coverage > 0.854 {
			t.Errorf("%s: the paint covers %v of the stroke; want 0.85", test.name, coverage)
		}
	}
}

func TestPeelingPaintIsWholeOrGoneExceptOnItsEdges(t *testing.T) {
	paint := insideTheStroke(renderCentimeterPixels(t, roadAlmostCoveredByAPeelingStroke(0.4)).HeightMillimeters)

	partlyWorn := valuesWherePaintIsBetween(paint, paint, 0.001, paintMillimeters-0.001)

	if share := float64(len(partlyWorn)) / float64(len(paint)); share < 0.095 || share > 0.105 {
		t.Errorf("%v of the paint is partly worn; want about 0.1", share)
	}
}

func TestLinePeelingMixesEvenWearAndPeeling(t *testing.T) {
	config := roadAlmostCoveredByAPeelingStroke(0.4)
	config.Weathering.LinePeeling = 0.5

	paint := insideTheStroke(renderCentimeterPixels(t, config).HeightMillimeters)

	const evenShare, peelingShare = 0.5 * 0.6, 0.5
	thinnest, thickest := slices.Min(paint), slices.Max(paint)
	if !closeTo(thinnest, paintMillimeters*evenShare) || !closeTo(thickest, paintMillimeters*(evenShare+peelingShare)) {
		t.Errorf("the paint is %v to %v mm thick; want %v to %v", thinnest, thickest, paintMillimeters*evenShare, paintMillimeters*(evenShare+peelingShare))
	}
	if mean, _ := meanAndDeviationOf(paint); mean < paintMillimeters*0.598 || mean > paintMillimeters*0.602 {
		t.Errorf("the paint is %v mm thick on average; want %v", mean, paintMillimeters*0.6)
	}
}

func TestPaintPeelsOffTheHighGroundFirst(t *testing.T) {
	config := withRelief(roadAlmostCoveredByAPeelingStroke(0.5))

	paint, ground := paintAndGroundOf(t, config)

	stroke, relief := insideTheStroke(paint), insideTheStroke(ground.HeightMillimeters)
	_, deviation := meanAndDeviationOf(relief)
	underPaint, _ := meanAndDeviationOf(valuesWherePaintIsBetween(relief, stroke, paintMillimeters-0.001, paintMillimeters+0.001))
	bare, _ := meanAndDeviationOf(valuesWherePaintIsBetween(relief, stroke, 0, 0.001))
	if difference := (bare - underPaint) / deviation; difference < 0.5 {
		t.Errorf("the bare ground is %v standard deviations higher than the ground under the paint; want at least 0.5", difference)
	}
}

func TestPaintPeelsInTheSamePlacesOnAUniformHeightImageAsOnFlatGround(t *testing.T) {
	config := roadAlmostCoveredByAPeelingStroke(0.4)
	onFlatGround := renderCentimeterPixels(t, config)

	onUniformImage := renderCentimeterPixels(t, withUniformHeightImage(t, config))

	if !slices.Equal(onUniformImage.Color, onFlatGround.Color) {
		t.Error("the paint peels in other places on a uniform height image than on flat ground")
	}
}

func TestPaintPeelsInTheOrderOfTheReliefAndTwoSizesOfPatches(t *testing.T) {
	const rowsOfTwoCentimeterPixels = 200
	config := withRelief(roadAlmostCoveredByAPeelingStroke(0.5))

	painted := renderRows(t, config, centimeterPixelsAcrossTheRoad, rowsOfTwoCentimeterPixels)

	config.Weathering.LineWear = 1
	ground := renderRows(t, config, centimeterPixelsAcrossTheRoad, rowsOfTwoCentimeterPixels)
	peelabilities := insideTheStroke(peelabilitiesOf(config, ground))
	paint := inAscendingOrderOf(peelabilities, insideTheStroke(paintOn(ground, painted)))
	for i, next := range paint[1:] {
		if thickening := next - paint[i]; thickening > 0.01 {
			t.Fatalf("the paint is %v mm thicker where it peels earlier; want it to thin out in the order of peeling", thickening)
		}
	}
}

func TestPaintPeelsInPatchesOfTheSameSizeInBothDirections(t *testing.T) {
	paint := insideTheStroke(renderCentimeterPixels(t, roadAlmostCoveredByAPeelingStroke(0.5)).HeightMillimeters)

	acrossTheRoad := metersBetweenCrossings(paint, paintMillimeters/2, centimeterPixelsAcrossTheStroke, 1, 0, metersOfCentimeterPixel)
	alongTheRoad := metersBetweenCrossings(paint, paintMillimeters/2, centimeterPixelsAcrossTheStroke, 0, 1, metersOfCentimeterPixel)

	if ratio := acrossTheRoad / alongTheRoad; ratio < 0.9 || ratio > 1.1 {
		t.Errorf("paint and bare ground alternate every %v m across the road and every %v m along it; want about the same", acrossTheRoad, alongTheRoad)
	}
}

func TestRemainingPaintIsDarkenedByTheWearAndBareGroundLooksLikeTheGround(t *testing.T) {
	config := roadAlmostCoveredByAPeelingStroke(0.4)
	grainNoise := grainNoiseOf(config, centimeterPixelsAcrossTheRoad)

	channels := render(t, config, centimeterPixelsAcrossTheRoad)

	config.Weathering.LineWear = 1
	ground := render(t, config, centimeterPixelsAcrossTheRoad)
	painted, bare := paintedAndBarePixelsOfTheFirstRow(channels)
	assertHeightAt(t, "remaining paint", channels, painted, paintMillimeters)
	assertColorAt(t, "remaining paint", channels, painted, unevenlyDarkened(white.RGB(), 0.4, grainNoise[painted]))
	assertSmoothnessAt(t, "remaining paint", channels, painted, paintSmoothness)
	assertHeightAt(t, "bare ground", channels, bare, 0)
	assertColorAt(t, "bare ground", channels, bare, gray.RGB())
	assertSmoothnessAt(t, "bare ground", channels, bare, ground.Smoothness[bare])
}

func TestSmoothnessFollowsThePaintThatEvenWearAndPeelingLeave(t *testing.T) {
	config := roadAlmostCoveredByAPeelingStroke(0.4)
	config.Weathering.LinePeeling = 0.5

	channels := render(t, config, centimeterPixelsAcrossTheRoad)

	config.Weathering.LineWear = 1
	ground := render(t, config, centimeterPixelsAcrossTheRoad)
	painted, bare := paintedAndBarePixelsOfTheFirstRow(channels)
	assertSmoothnessAt(t, "thickest paint", channels, painted, ground.Smoothness[painted]*0.2+paintSmoothness*0.8)
	assertSmoothnessAt(t, "thinnest paint", channels, bare, ground.Smoothness[bare]*0.7+paintSmoothness*0.3)
}

func TestLineEdgeFadeIsAppliedToThePaintThatPeelingLeaves(t *testing.T) {
	const halfOfTheStrokeMillimeters = 1980
	config := roadAlmostCoveredByAPeelingStroke(0.4)
	config.Weathering.LineEdgeFade = 0.5
	config.Weathering.LineEdgeFadeWidthMillimeters = halfOfTheStrokeMillimeters
	grainNoise := grainNoiseOf(config, centimeterPixelsAcrossTheRoad)

	channels := render(t, config, centimeterPixelsAcrossTheRoad)

	painted, bare := paintedAndBarePixelsOfTheFirstRow(channels)
	assertColorAt(t, "remaining paint of the edge", channels, painted, gray.RGB().Lerp(unevenlyDarkened(white.RGB(), 0.4, grainNoise[painted]), 0.5))
	assertColorAt(t, "bare ground of the edge", channels, bare, gray.RGB())
}

func TestWearMaskPeelsThePaintLikeTheSameAmountOfLineWear(t *testing.T) {
	const twoFifthsGray, strength = 102, 0.5
	masked := roadAlmostCoveredByAPeelingStroke(0.25)
	masked.Lines[0].Strokes[0].WearMask = wearMask(imagetest.Gray(t, []uint8{twoFifthsGray}), strength, 4)

	got := render(t, masked, centimeterPixelsAcrossTheRoad)
	want := render(t, roadAlmostCoveredByAPeelingStroke(0.25+0.4*strength), centimeterPixelsAcrossTheRoad)

	assertSamePaint(t, got, want)
}

func TestTireTracksPeelThePaintLikeTheSameAmountOfLineWear(t *testing.T) {
	underATrack := quarterMeterStrokeUnderTheLeftTrack(0.25, 0)
	underATrack.Weathering.LinePeeling = 1
	besideTheTracks := underATrack
	besideTheTracks.Weathering.LineWear = 0.25 + 0.5*densityBesideATrack
	besideTheTracks.Weathering.TireTrackMarkingWearStrength = 0

	got := render(t, underATrack, widthOfEighthMeterPixelsForTwoAndAQuarterMeters)
	want := render(t, besideTheTracks, widthOfEighthMeterPixelsForTwoAndAQuarterMeters)

	assertSamePaint(t, got, want)
}

func TestTireTracksAndUndulationDoNotMoveThePlacesWhereThePaintPeels(t *testing.T) {
	config := withRelief(quarterMeterStrokeUnderTheLeftTrack(0.5, 0))
	config.Weathering.LinePeeling = 1
	config.Weathering.TireTrackMarkingWearStrength = 0
	onUntouchedGround := render(t, config, widthOfEighthMeterPixelsForTwoAndAQuarterMeters)
	config.Weathering.TireTrack.Flattening = 1
	config.Weathering.TireTrack.RutDepthMillimeters = 10
	config.Weathering.Puddles = &road.Puddles{LevelMillimeters: -100, UndulationMillimeters: 5}

	channels := render(t, config, widthOfEighthMeterPixelsForTwoAndAQuarterMeters)

	if !slices.Equal(channels.Color, onUntouchedGround.Color) {
		t.Error("the paint peels in other places on a ground with ruts and undulation")
	}
}

func TestPaintPeelsInPixelsThatAStrokeCoversOnlyPartly(t *testing.T) {
	const widthOfEighthMeterPixels, columnHalfCoveredByStroke, rows = 8, 1, 400
	config := flatGrayLaneWithLeftLine(0.8125, road.Line{Strokes: []road.Stroke{solidStroke(white, 0.1875)}})
	config.TileLengthMeters = 4
	config.Weathering.LineWear = 0.5
	config.Weathering.LinePeeling = 1

	channels := renderRows(t, config, widthOfEighthMeterPixels, rows)

	var paint []float32
	for row := range slices.Chunk(channels.HeightMillimeters, widthOfEighthMeterPixels) {
		paint = append(paint, row[columnHalfCoveredByStroke])
	}
	if thinnest, thickest := slices.Min(paint), slices.Max(paint); !closeTo(thinnest, 0) || !closeTo(thickest, paintMillimeters/2) {
		t.Errorf("the paint is %v to %v mm thick; want 0 to %v", thinnest, thickest, paintMillimeters/2)
	}
}

func TestLinePeelingLeavesTheGapsBetweenDashesAndTheLaneUnpainted(t *testing.T) {
	config := oneMeterLaneWithQuarterMeterLine(quarterMeterDashes(0.25, 0.25, 0.125))
	config.Weathering.LineWear = 0.1
	config.Weathering.LinePeeling = 1

	channels := render(t, config, widthOfSixteenthMeterPixels)

	assertPixel(t, "gap before the first dash", channels, 0, 0, gray.RGB(), 0)
	assertPixel(t, "gap after the first dash", channels, lastColumnOfStroke, 7, gray.RGB(), 0)
	assertColumn(t, "lane beside the dashes", channels, firstColumnBesideStroke, gray.RGB())
	assertColumnHeight(t, "lane beside the dashes", channels, firstColumnBesideStroke, 0)
}

func TestSeedChangesThePlacesWhereThePaintPeels(t *testing.T) {
	config := roadAlmostCoveredByAPeelingStroke(0.5)
	config.Seed = 1
	first := render(t, config, centimeterPixelsAcrossTheRoad)
	config.Seed = 2

	second := render(t, config, centimeterPixelsAcrossTheRoad)

	if slices.Equal(first.HeightMillimeters, second.HeightMillimeters) {
		t.Error("the paint peels in the same places for two seeds")
	}
}

func TestPeelingContinuesAcrossTheTileBoundary(t *testing.T) {
	const rowsMuchShorterThanThePatches = 400
	config := roadAlmostCoveredByAPeelingStroke(0.5)
	config.TileLengthMeters = 1

	paint := renderRows(t, config, centimeterPixelsAcrossTheRoad, rowsMuchShorterThanThePatches).HeightMillimeters

	acrossBoundary := rootMeanSquareDifferenceOfRows(paint, centimeterPixelsAcrossTheRoad, rowsMuchShorterThanThePatches-1, 0)
	betweenNeighbors := rootMeanSquareDifferenceOfRows(paint, centimeterPixelsAcrossTheRoad, 0, 1)
	if acrossBoundary == 0 || acrossBoundary > 2*betweenNeighbors {
		t.Errorf("the paint changes by %v mm across the tile boundary, but by %v mm between neighboring rows", acrossBoundary, betweenNeighbors)
	}
}

func TestPeelingAndLevelingDoNotDependOnTheNumberOfWorkers(t *testing.T) {
	config := withRelief(roadAlmostCoveredByAPeelingStroke(0.5))
	config.Weathering.PaintLeveling = 0.8
	previous := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(previous)

	withOneWorker := render(t, config, centimeterPixelsAcrossTheRoad)
	runtime.GOMAXPROCS(3)
	withThreeWorkers := render(t, config, centimeterPixelsAcrossTheRoad)

	if !reflect.DeepEqual(withOneWorker, withThreeWorkers) {
		t.Error("the channels differ between 1 worker and 3 workers")
	}
}
