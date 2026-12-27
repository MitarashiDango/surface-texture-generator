package road_test

import (
	"slices"
	"testing"

	"github.com/MitarashiDango/surface-texture-generator/internal/road"
)

func TestPaintLevelingBringsThePaintedReliefTowardTheMeanHeightOfTheSurface(t *testing.T) {
	config := oneMeterLaneWithQuarterMeterLine(solidStroke(white, 0.25))
	grounds := []struct {
		name   string
		config road.Config
	}{
		{"noise", withRelief(config)},
		{"stones", withCoarseStones(config)},
	}
	tests := []struct {
		name                            string
		paintLeveling, lineWear         float64
		remainingRelief, remainingPaint float32
	}{
		{"full leveling by unworn paint", 1, 0, 0, 1},
		{"half leveling by unworn paint", 0.5, 0, 0.5, 1},
		{"full leveling by half worn paint", 1, 0.5, 0.5, 0.5},
		{"half leveling by half worn paint", 0.5, 0.5, 0.75, 0.5},
		{"full leveling by paint that is worn away", 1, 1, 1, 0},
	}
	for _, ground := range grounds {
		ground.config.Weathering.LineWear = 1
		bare := render(t, ground.config, widthOfSixteenthMeterPixels)
		meanHeight, _ := meanAndDeviationOf(bare.HeightMillimeters)
		mean := float32(meanHeight)
		for _, test := range tests {
			name := test.name + " on " + ground.name
			ground.config.Weathering.LineWear = test.lineWear
			ground.config.Weathering.PaintLeveling = test.paintLeveling

			channels := render(t, ground.config, widthOfSixteenthMeterPixels)

			for _, pixel := range []int{0, 5*widthOfSixteenthMeterPixels + 1, 15*widthOfSixteenthMeterPixels + lastColumnOfStroke} {
				relief := bare.HeightMillimeters[pixel] - mean
				assertHeightAt(t, name, channels, pixel, mean+relief*test.remainingRelief+paintMillimeters*test.remainingPaint)
				assertAOAt(t, name, channels, pixel, towardOne(bare.AO[pixel], 1-test.remainingRelief))
			}
			assertHeightAt(t, name+", beside the stroke", channels, firstColumnBesideStroke, bare.HeightMillimeters[firstColumnBesideStroke])
			assertAOAt(t, name+", beside the stroke", channels, firstColumnBesideStroke, bare.AO[firstColumnBesideStroke])
		}
	}
}

func TestFullPaintLevelingMakesUnwornPaintPerfectlyLevel(t *testing.T) {
	config := withRelief(roadAlmostCoveredByAPeelingStroke(0))
	config.Weathering.PaintLeveling = 1

	heights := insideTheStroke(renderCentimeterPixels(t, config).HeightMillimeters)

	if lowest, highest := slices.Min(heights), slices.Max(heights); lowest != highest {
		t.Errorf("the height of the paint ranges from %v to %v mm; want the same height everywhere", lowest, highest)
	}
}

func TestPaintLevelingIsProportionalToTheShareOfThePixelThatPaintCovers(t *testing.T) {
	const widthOfEighthMeterPixels = 8
	tests := []struct {
		name                            string
		config                          road.Config
		widthPixels, pixel              int
		remainingRelief, remainingPaint float32
	}{
		{
			"column half covered by a stroke",
			flatGrayLaneWithLeftLine(0.8125, road.Line{Strokes: []road.Stroke{solidStroke(white, 0.1875)}}),
			widthOfEighthMeterPixels, 3*widthOfEighthMeterPixels + 1, 0.5, 0.5,
		},
		{
			"row half covered by a dash",
			oneMeterLaneWithQuarterMeterLine(quarterMeterDashes(0.25, 0.25, 0.15625)),
			widthOfSixteenthMeterPixels, 2 * widthOfSixteenthMeterPixels, 0.5, 0.5,
		},
		{
			"two half worn strokes on top of each other",
			whiteStrokeUnderNarrowerYellowStroke(0.5, 0.5),
			widthOfSixteenthMeterPixels, 5*widthOfSixteenthMeterPixels + 1, 0.25, 1,
		},
	}
	for _, test := range tests {
		config := withRelief(test.config)
		config.Lines = []road.Line{{}, {}}
		config.Lanes = []road.Lane{{WidthMeters: road.ResolveLayout(test.config).RoadWidthMeters}}
		bare := render(t, config, test.widthPixels)
		meanHeight, _ := meanAndDeviationOf(bare.HeightMillimeters)
		mean := float32(meanHeight)
		config = withRelief(test.config)
		config.Weathering.PaintLeveling = 1

		channels := render(t, config, test.widthPixels)

		relief := bare.HeightMillimeters[test.pixel] - mean
		assertHeightAt(t, test.name, channels, test.pixel, mean+relief*test.remainingRelief+paintMillimeters*test.remainingPaint)
		assertAOAt(t, test.name, channels, test.pixel, towardOne(bare.AO[test.pixel], 1-test.remainingRelief))
	}
}

func TestPaintLevelingLeavesTheReliefWhereThePaintHasPeeledOff(t *testing.T) {
	config := withRelief(roadAlmostCoveredByAPeelingStroke(0.5))
	paint, ground := paintAndGroundOf(t, config)
	meanHeight, _ := meanAndDeviationOf(ground.HeightMillimeters)
	painted, bare := slices.Index(paint, slices.Max(paint)), slices.Index(paint, slices.Min(paint))
	config.Weathering.PaintLeveling = 1

	channels := renderCentimeterPixels(t, config)

	assertHeightAt(t, "remaining paint", channels, painted, float32(meanHeight)+paintMillimeters)
	assertAOAt(t, "remaining paint", channels, painted, 1)
	assertHeightAt(t, "bare ground", channels, bare, ground.HeightMillimeters[bare])
	assertAOAt(t, "bare ground", channels, bare, ground.AO[bare])
}

func TestPaintLevelsTheReliefThatTheTireTracksLeave(t *testing.T) {
	const pixelOfStroke, flattening = 5 * widthOfEighthMeterPixelsForTwoAndAQuarterMeters, 0.5 * densityBesideATrack
	config := withRelief(quarterMeterStrokeUnderTheLeftTrack(1, 0))
	bare := render(t, config, widthOfEighthMeterPixelsForTwoAndAQuarterMeters)
	meanHeight, _ := meanAndDeviationOf(bare.HeightMillimeters)
	mean := float32(meanHeight)
	config.Weathering.LineWear = 0
	config.Weathering.TireTrackMarkingWearStrength = 0
	config.Weathering.TireTrack.Flattening = 0.5
	config.Weathering.PaintLeveling = 0.5

	channels := render(t, config, widthOfEighthMeterPixelsForTwoAndAQuarterMeters)

	relief := bare.HeightMillimeters[pixelOfStroke] - mean
	assertHeightAt(t, "pixel of the stroke", channels, pixelOfStroke, mean*(1-flattening)+relief*(1-flattening)*0.5+paintMillimeters)
	assertAOAt(t, "pixel of the stroke", channels, pixelOfStroke, towardOne(towardOne(bare.AO[pixelOfStroke], flattening), 0.5))
}

func TestPaintLevelingKeepsTheRutsAndTheUndulation(t *testing.T) {
	config := quarterMeterStrokeUnderTheLeftTrack(0, 0)
	config.Weathering.TireTrackMarkingWearStrength = 0
	config.Weathering.TireTrack.RutDepthMillimeters = 10
	config.Weathering.Puddles = &road.Puddles{LevelMillimeters: -100, UndulationMillimeters: 5}
	withoutLeveling := render(t, config, widthOfEighthMeterPixelsForTwoAndAQuarterMeters)
	config.Weathering.PaintLeveling = 1

	channels := render(t, config, widthOfEighthMeterPixelsForTwoAndAQuarterMeters)

	if !slices.Equal(channels.HeightMillimeters, withoutLeveling.HeightMillimeters) {
		t.Error("the leveling changed the height of paint on a ground that has ruts and undulation but no relief")
	}
}

func TestPuddlesMeetThePaintAtItsLeveledHeight(t *testing.T) {
	config := withRelief(oneMeterLaneWithQuarterMeterLine(solidStroke(white, 0.25)))
	config.Weathering.LineWear = 1
	meanHeight, _ := meanAndDeviationOf(render(t, config, widthOfSixteenthMeterPixels).HeightMillimeters)
	config.Weathering.LineWear = 0
	config.Weathering.PaintLeveling = 1
	tests := []struct {
		name             string
		levelMillimeters float64
		wantSmoothness   float32
		wantHeight       float32
	}{
		{"water 1 mm below the top of the paint", 2.5, towardOne(paintSmoothness, 0.325), paintMillimeters},
		{"water 0.5 mm above the top of the paint", 4, 0.95, 4},
	}
	for _, test := range tests {
		config.Weathering.Puddles = &road.Puddles{LevelMillimeters: test.levelMillimeters}

		channels := render(t, config, widthOfSixteenthMeterPixels)

		for _, x := range []int{0, lastColumnOfStroke} {
			assertColumnSmoothness(t, test.name, channels, x, test.wantSmoothness)
			assertColumnHeight(t, test.name, channels, x, float32(meanHeight)+test.wantHeight)
		}
	}
}

func TestPaintLevelingDoesNotChangeTheDampnessOfTheGroundUnderThePaint(t *testing.T) {
	config := withRelief(roadAlmostCoveredByAPeelingStroke(0.5))
	config.Weathering.LinePeeling = 0
	config.Weathering.Puddles = &road.Puddles{LevelMillimeters: 0}
	withoutLeveling := renderCentimeterPixels(t, config)
	config.Weathering.PaintLeveling = 1

	channels := renderCentimeterPixels(t, config)

	if !slices.Equal(channels.Color, withoutLeveling.Color) {
		t.Error("the leveling changed the color of the damp ground that shows through the worn paint")
	}
}
