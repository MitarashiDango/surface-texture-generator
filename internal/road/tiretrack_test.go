package road_test

import (
	"testing"

	"github.com/MitarashiDango/surface-texture-generator/internal/road"
	"github.com/MitarashiDango/surface-texture-generator/internal/srgb"
)

const (
	widthOfEighthMeterPixelsForTwoMeters = 16

	trackWidthWithTwentiethMeterDeviation       = 0.3
	trackWidthWithHalfMeterDeviation            = 3
	meanDensityFromTheCenterTo2Point5Deviations = 0.4950995
	meanDensityFrom2Point5To5Deviations         = 0.0062258

	lastColumnLeftOfLeftTrack    = 3
	firstColumnRightOfLeftTrack  = 4
	lastColumnLeftOfRightTrack   = 11
	firstColumnRightOfRightTrack = 12
	lastColumnLeftOfLaneCenter   = 7
	firstColumnRightOfLaneCenter = 8
)

var (
	black    = srgb.Color{R: 0x00, G: 0x00, B: 0x00}
	pureRed  = srgb.Color{R: 0xFF, G: 0x00, B: 0x00}
	pureBlue = srgb.Color{R: 0x00, G: 0x00, B: 0xFF}
)

func twoMeterLaneWithTracksOneMeterApart(tireTrackWear float64, color srgb.Color, opacity float64) road.Config {
	config := flatGrayLaneWithLeftLine(2, road.Line{})
	config.Weathering.TireTrackWear = tireTrackWear
	config.Weathering.TireTrack = road.TireTrack{
		WidthMeters:   trackWidthWithTwentiethMeterDeviation,
		SpacingMeters: 1,
		Color:         color,
		Opacity:       opacity,
	}
	return config
}

func TestTireTracksDarkenTheGroundAroundBothWheelPathsOfALane(t *testing.T) {
	config := twoMeterLaneWithTracksOneMeterApart(1, black, 0.5)

	channels := render(t, config, widthOfEighthMeterPixelsForTwoMeters)

	besideATrackCenter := gray.RGB().Lerp(black.RGB(), 0.5*meanDensityFromTheCenterTo2Point5Deviations)
	assertColumn(t, "left of the left track", channels, lastColumnLeftOfLeftTrack, besideATrackCenter)
	assertColumn(t, "right of the left track", channels, firstColumnRightOfLeftTrack, besideATrackCenter)
	assertColumn(t, "left of the right track", channels, lastColumnLeftOfRightTrack, besideATrackCenter)
	assertColumn(t, "right of the right track", channels, firstColumnRightOfRightTrack, besideATrackCenter)
	besideThoseColumns := gray.RGB().Lerp(black.RGB(), 0.5*meanDensityFrom2Point5To5Deviations)
	assertColumn(t, "second column left of the left track", channels, lastColumnLeftOfLeftTrack-1, besideThoseColumns)
	assertColumn(t, "second column right of the left track", channels, firstColumnRightOfLeftTrack+1, besideThoseColumns)
	assertColumn(t, "left edge of the lane", channels, 0, gray.RGB())
	assertColumn(t, "left of the lane center", channels, lastColumnLeftOfLaneCenter, gray.RGB())
	assertColumn(t, "right of the lane center", channels, firstColumnRightOfLaneCenter, gray.RGB())
	assertColumn(t, "right edge of the lane", channels, 15, gray.RGB())
	assertColumnHeight(t, "left of the left track", channels, lastColumnLeftOfLeftTrack, 0)
}

func TestTireTrackStrengthIsTheGlobalWearPlusTheBoostOfTheLaneLimitedToOne(t *testing.T) {
	tests := []struct {
		name         string
		wear, boost  float64
		wantStrength float32
	}{
		{"no wear and no boost", 0, 0, 0},
		{"wear only", 0.25, 0, 0.25},
		{"boost only", 0, 0.25, 0.25},
		{"wear and boost", 0.25, 0.5, 0.75},
		{"sum above one", 0.75, 0.75, 1},
	}
	for _, test := range tests {
		config := twoMeterLaneWithTracksOneMeterApart(test.wear, black, 1)
		config.Lanes[0].TireTrackWearBoost = test.boost

		channels := render(t, config, widthOfEighthMeterPixelsForTwoMeters)

		want := gray.RGB().Lerp(black.RGB(), test.wantStrength*meanDensityFromTheCenterTo2Point5Deviations)
		assertColumn(t, test.name, channels, lastColumnLeftOfLeftTrack, want)
	}
}

func TestTireTrackOfALaneReplacesTheGlobalLookForThatLane(t *testing.T) {
	const firstColumnRightOfGlobalLeftTrack = 6
	config := twoMeterLaneWithTracksOneMeterApart(1, black, 0.5)
	config.Weathering.TireTrack.SpacingMeters = 0.5
	config.Lanes[0].TireTrack = &road.TireTrack{
		WidthMeters:   trackWidthWithTwentiethMeterDeviation,
		SpacingMeters: 1,
		Color:         pureRed,
		Opacity:       1,
	}

	channels := render(t, config, widthOfEighthMeterPixelsForTwoMeters)

	besideATrackCenter := gray.RGB().Lerp(pureRed.RGB(), meanDensityFromTheCenterTo2Point5Deviations)
	assertColumn(t, "left of the left track of the lane", channels, lastColumnLeftOfLeftTrack, besideATrackCenter)
	assertColumn(t, "right of the right track of the lane", channels, firstColumnRightOfRightTrack, besideATrackCenter)
	assertColumn(t, "right of the left track of the global look", channels, firstColumnRightOfGlobalLeftTrack, gray.RGB())
}

func TestTireTracksAtTheSamePositionAddTheirStrengths(t *testing.T) {
	config := twoMeterLaneWithTracksOneMeterApart(0.5, black, 0.5)
	config.Weathering.TireTrack.SpacingMeters = 0

	channels := render(t, config, widthOfEighthMeterPixelsForTwoMeters)

	twoTracksOfHalfStrength := gray.RGB().Lerp(black.RGB(), 2*0.5*0.5*meanDensityFromTheCenterTo2Point5Deviations)
	assertColumn(t, "left of the lane center", channels, lastColumnLeftOfLaneCenter, twoTracksOfHalfStrength)
	assertColumn(t, "right of the lane center", channels, firstColumnRightOfLaneCenter, twoTracksOfHalfStrength)
}

func TestOverlappingTireTracksNeverGoBeyondTheTrackColor(t *testing.T) {
	config := twoMeterLaneWithTracksOneMeterApart(1, pureRed, 1)
	config.Weathering.TireTrack.SpacingMeters = 0
	config.Weathering.TireTrack.WidthMeters = trackWidthWithHalfMeterDeviation

	channels := render(t, config, widthOfEighthMeterPixelsForTwoMeters)

	assertColumn(t, "left of the lane center", channels, lastColumnLeftOfLaneCenter, pureRed.RGB())
	assertColumn(t, "right of the lane center", channels, firstColumnRightOfLaneCenter, pureRed.RGB())
}

func TestOverlappingTireTracksOfDifferentColorsBlendTowardTheAverageColor(t *testing.T) {
	trackOf := func(color srgb.Color) *road.TireTrack {
		return &road.TireTrack{WidthMeters: trackWidthWithTwentiethMeterDeviation, SpacingMeters: 1, Color: color, Opacity: 1}
	}
	config := flatGrayLaneWithLeftLine(1, road.Line{})
	config.Lanes = []road.Lane{
		{WidthMeters: 1, TireTrack: trackOf(pureRed)},
		{WidthMeters: 1, TireTrack: trackOf(pureBlue)},
	}
	config.Lines = []road.Line{{}, {}, {}}
	config.Weathering.TireTrackWear = 0.5

	channels := render(t, config, widthOfEighthMeterPixelsForTwoMeters)

	halfRedHalfBlue := srgb.RGB{R: 0.5, G: 0, B: 0.5}
	whereBothTracksOverlap := gray.RGB().Lerp(halfRedHalfBlue, 2*0.5*meanDensityFromTheCenterTo2Point5Deviations)
	assertColumn(t, "left of the lane boundary", channels, lastColumnLeftOfLaneCenter, whereBothTracksOverlap)
	assertColumn(t, "right of the lane boundary", channels, firstColumnRightOfLaneCenter, whereBothTracksOverlap)
}

const (
	widthOfEighthMeterPixelsForTwoAndAQuarterMeters = 18
	spacingThatCentersTheLeftTrackOnTheStroke       = 2.25
)

func quarterMeterStrokeUnderTheLeftTrack(lineWear, opacity float64) road.Config {
	config := flatGrayLaneWithLeftLine(2, road.Line{Strokes: []road.Stroke{solidStroke(white, 0.25)}})
	config.Weathering.LineWear = lineWear
	config.Weathering.TireTrackWear = 1
	config.Weathering.TireTrackMarkingWearStrength = 0.5
	config.Weathering.TireTrack = road.TireTrack{
		WidthMeters:   trackWidthWithTwentiethMeterDeviation,
		SpacingMeters: spacingThatCentersTheLeftTrackOnTheStroke,
		Color:         black,
		Opacity:       opacity,
	}
	return config
}

func TestTireTrackWearActsOnTheColorAndTheSmoothnessOfThePaint(t *testing.T) {
	const pixelOfStroke = 5 * widthOfEighthMeterPixelsForTwoAndAQuarterMeters
	const wear = 0.5 * meanDensityFromTheCenterTo2Point5Deviations
	ground := render(t, quarterMeterStrokeUnderTheLeftTrack(1, 0), widthOfEighthMeterPixelsForTwoAndAQuarterMeters).Smoothness[pixelOfStroke]
	config := quarterMeterStrokeUnderTheLeftTrack(0, 0)
	grainNoise := grainNoiseOf(config, widthOfEighthMeterPixelsForTwoAndAQuarterMeters)[pixelOfStroke]

	channels := render(t, config, widthOfEighthMeterPixelsForTwoAndAQuarterMeters)

	assertColorAt(t, "pixel of the stroke", channels, pixelOfStroke, gray.RGB().Lerp(unevenlyDarkened(white.RGB(), wear, grainNoise), 1-wear))
	assertSmoothnessAt(t, "pixel of the stroke", channels, pixelOfStroke, paintSmoothness+(ground-paintSmoothness)*wear)
}

func TestTireTracksDarkenTheGroundUnderPaintThatIsWornAway(t *testing.T) {
	config := quarterMeterStrokeUnderTheLeftTrack(1, 0.5)

	channels := render(t, config, widthOfEighthMeterPixelsForTwoAndAQuarterMeters)

	assertColumn(t, "left half of the stroke", channels, 0, gray.RGB().Lerp(black.RGB(), 0.5*meanDensityFromTheCenterTo2Point5Deviations))
}

func TestTireTracksWithAnOpacityCloseToZeroLeaveTheGroundUnchanged(t *testing.T) {
	config := twoMeterLaneWithTracksOneMeterApart(1, black, 1e-30)

	channels := render(t, config, widthOfEighthMeterPixelsForTwoMeters)

	assertColumn(t, "left edge of the lane", channels, 0, gray.RGB())
	assertColumn(t, "left of the left track", channels, lastColumnLeftOfLeftTrack, gray.RGB())
	assertColumn(t, "left of the lane center", channels, lastColumnLeftOfLaneCenter, gray.RGB())
}

func TestTireTracksWearThePaintTheyRunOver(t *testing.T) {
	tests := []struct {
		name                           string
		lineWear, wearPerTrackStrength float64
		wantRemainingPaint             float32
	}{
		{"no effect on the paint", 0, 0, 1},
		{"track wear only", 0, 0.5, 1 - 0.5*meanDensityFromTheCenterTo2Point5Deviations},
		{"track wear added to the line wear", 0.25, 0.5, 1 - 0.25 - 0.5*meanDensityFromTheCenterTo2Point5Deviations},
		{"sum above one", 0.75, 1, 0},
	}
	for _, test := range tests {
		config := flatGrayLaneWithLeftLine(2, road.Line{Strokes: []road.Stroke{solidStroke(white, 0.25)}})
		config.Weathering.LineWear = test.lineWear
		config.Weathering.TireTrackWear = 1
		config.Weathering.TireTrackMarkingWearStrength = test.wearPerTrackStrength
		config.Weathering.TireTrack = road.TireTrack{
			WidthMeters:   trackWidthWithTwentiethMeterDeviation,
			SpacingMeters: spacingThatCentersTheLeftTrackOnTheStroke,
			Color:         black,
			Opacity:       0,
		}

		channels := render(t, config, widthOfEighthMeterPixelsForTwoAndAQuarterMeters)

		assertColumnHeight(t, test.name+", left half of the stroke", channels, 0, paintMillimeters*test.wantRemainingPaint)
		assertColumnHeight(t, test.name+", right half of the stroke", channels, 1, paintMillimeters*test.wantRemainingPaint)
	}
}

func TestTireTracksAreDrawnOverTheSurfaceTintOfTheLane(t *testing.T) {
	config := twoMeterLaneWithTracksOneMeterApart(1, black, 1)
	config.Lanes[0].SurfaceTint = &road.SurfaceTint{Color: pureRed, Strength: 0.5}

	channels := render(t, config, widthOfEighthMeterPixelsForTwoMeters)

	tinted := gray.RGB().Lerp(pureRed.RGB(), 0.5)
	assertColumn(t, "left edge of the lane", channels, 0, tinted)
	assertColumn(t, "left of the left track", channels, lastColumnLeftOfLeftTrack,
		tinted.Lerp(black.RGB(), meanDensityFromTheCenterTo2Point5Deviations))
}

func TestTireTrackStrengthOnThePaintIsLimitedToOneWhereTracksOverlap(t *testing.T) {
	const (
		spacingThatCentersATrackOfEachLaneOnTheStroke = 1.25
		leftColumnOfStroke, rightColumnOfStroke       = 8, 9
	)
	config := flatGrayLaneWithLeftLine(1, road.Line{})
	config.Lanes = []road.Lane{{WidthMeters: 1}, {WidthMeters: 1}}
	config.Lines = []road.Line{{}, {Strokes: []road.Stroke{solidStroke(white, 0.25)}}, {}}
	config.Weathering.TireTrackWear = 1
	config.Weathering.TireTrackMarkingWearStrength = 0.5
	config.Weathering.TireTrack = road.TireTrack{
		WidthMeters:   trackWidthWithHalfMeterDeviation,
		SpacingMeters: spacingThatCentersATrackOfEachLaneOnTheStroke,
		Color:         black,
		Opacity:       0.5,
	}

	channels := render(t, config, widthOfEighthMeterPixelsForTwoAndAQuarterMeters)

	assertColumnHeight(t, "left half of the stroke", channels, leftColumnOfStroke, paintMillimeters*0.5)
	assertColumnHeight(t, "right half of the stroke", channels, rightColumnOfStroke, paintMillimeters*0.5)
}
