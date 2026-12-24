package road_test

import (
	"reflect"
	"testing"

	"github.com/MitarashiDango/surface-texture-generator/internal/road"
	"github.com/MitarashiDango/surface-texture-generator/internal/srgb"
	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
)

const (
	heightPixels = 16

	widthWithPixelsOnTheBoundaries = 24
	lastColumnOfLeftShoulder       = 3
	firstColumnOfLane              = 4
	lastColumnOfLane               = 19
	firstColumnOfRightShoulder     = 20

	widthWithPixelsAcrossTheBoundaries = 16
	columnAcrossTheLeftBoundary        = 2
	columnAcrossTheRightBoundary       = 13
	shoulderShareOfTheColumn           = 2.0 / 3
	laneShareOfTheColumn               = 1.0 / 3
)

var (
	gray = srgb.Color{R: 0x80, G: 0x80, B: 0x80}
	red  = srgb.Color{R: 0x8C, G: 0x33, B: 0x2E}
)

func flatGrayRoadWithQuarterMeterShoulders() road.Config {
	return road.Config{
		TileLengthMeters: 0.5,
		Seed:             42,
		Surface: surface.Config{
			Color:      surface.Color{Source: surface.ColorProcedural, BaseColor: gray},
			Height:     surface.Height{Source: surface.HeightNone},
			Smoothness: surface.Scalar{Source: surface.ScalarProcedural},
			AO:         surface.Scalar{Source: surface.ScalarProcedural},
		},
		LeftShoulder:  road.Shoulder{WidthMeters: 0.25},
		RightShoulder: road.Shoulder{WidthMeters: 0.25},
		Lanes:         []road.Lane{{WidthMeters: 1.0}},
		Lines:         []road.Line{{}, {}},
	}
}

func render(t *testing.T, config road.Config, widthPixels int) surface.Channels {
	t.Helper()
	channels, err := road.Render(config, road.ResolveLayout(config), widthPixels, heightPixels)
	if err != nil {
		t.Fatal(err)
	}
	return channels
}

func assertColumn(t *testing.T, name string, channels surface.Channels, x int, want srgb.RGB) {
	t.Helper()
	for y := range heightPixels {
		color := channels.Color[y*channels.Grid.Width+x]
		if !closeTo(color.R, want.R) || !closeTo(color.G, want.G) || !closeTo(color.B, want.B) {
			t.Errorf("%s: color at (%d, %d) = %v; want %v", name, x, y, color, want)
			return
		}
	}
}

func assertColumnHeight(t *testing.T, name string, channels surface.Channels, x int, wantMillimeters float32) {
	t.Helper()
	for y := range heightPixels {
		if height := channels.HeightMillimeters[y*channels.Grid.Width+x]; !closeTo(height, wantMillimeters) {
			t.Errorf("%s: height at (%d, %d) = %v mm; want %v", name, x, y, height, wantMillimeters)
			return
		}
	}
}

func assertColumnSmoothness(t *testing.T, name string, channels surface.Channels, x int, want float32) {
	t.Helper()
	for y := range heightPixels {
		if smoothness := channels.Smoothness[y*channels.Grid.Width+x]; !closeTo(smoothness, want) {
			t.Errorf("%s: smoothness at (%d, %d) = %v; want %v", name, x, y, smoothness, want)
			return
		}
	}
}

func assertPixel(t *testing.T, name string, channels surface.Channels, x, row int, wantColor srgb.RGB, wantMillimeters float32) {
	t.Helper()
	i := row*channels.Grid.Width + x
	color, height := channels.Color[i], channels.HeightMillimeters[i]
	if !closeTo(color.R, wantColor.R) || !closeTo(color.G, wantColor.G) || !closeTo(color.B, wantColor.B) {
		t.Errorf("%s: color at (%d, row %d) = %v; want %v", name, x, row, color, wantColor)
	}
	if !closeTo(height, wantMillimeters) {
		t.Errorf("%s: height at (%d, row %d) = %v mm; want %v", name, x, row, height, wantMillimeters)
	}
}

func closeTo(got, want float32) bool {
	return got-want < 1e-5 && want-got < 1e-5
}

func TestRenderCoversTheRoadWidthAndTheTileLength(t *testing.T) {
	channels := render(t, flatGrayRoadWithQuarterMeterShoulders(), widthWithPixelsOnTheBoundaries)

	want := surface.Grid{Width: widthWithPixelsOnTheBoundaries, Height: heightPixels, SizeU: 1.5, SizeV: 0.5}
	if channels.Grid != want {
		t.Errorf("grid = %+v; want %+v", channels.Grid, want)
	}
}

func TestRenderAddsTheShoulderTintToTheColorOfEachShoulder(t *testing.T) {
	config := flatGrayRoadWithQuarterMeterShoulders()
	config.LeftShoulder.Tint = 0.04
	config.RightShoulder.Tint = -0.1

	channels := render(t, config, widthWithPixelsOnTheBoundaries)

	brightened := gray.RGB().Add(srgb.RGB{R: 0.04, G: 0.04, B: 0.028})
	darkened := gray.RGB().Add(srgb.RGB{R: -0.1, G: -0.1, B: -0.07})
	assertColumn(t, "left edge", channels, 0, brightened)
	assertColumn(t, "last column of the left shoulder", channels, lastColumnOfLeftShoulder, brightened)
	assertColumn(t, "first column of the lane", channels, firstColumnOfLane, gray.RGB())
	assertColumn(t, "last column of the lane", channels, lastColumnOfLane, gray.RGB())
	assertColumn(t, "first column of the right shoulder", channels, firstColumnOfRightShoulder, darkened)
	assertColumn(t, "right edge", channels, widthWithPixelsOnTheBoundaries-1, darkened)
}

func TestRenderMovesTheColorOfALaneTowardItsSurfaceTint(t *testing.T) {
	config := flatGrayRoadWithQuarterMeterShoulders()
	config.Lanes[0].SurfaceTint = &road.SurfaceTint{Color: red, Strength: 0.75}

	channels := render(t, config, widthWithPixelsOnTheBoundaries)

	threeQuartersTowardRed := gray.RGB().Lerp(red.RGB(), 0.75)
	assertColumn(t, "last column of the left shoulder", channels, lastColumnOfLeftShoulder, gray.RGB())
	assertColumn(t, "first column of the lane", channels, firstColumnOfLane, threeQuartersTowardRed)
	assertColumn(t, "last column of the lane", channels, lastColumnOfLane, threeQuartersTowardRed)
	assertColumn(t, "first column of the right shoulder", channels, firstColumnOfRightShoulder, gray.RGB())
}

func TestRenderMixesTintsByCoveredAreaInLinearSpaceWhereAPixelCrossesABoundary(t *testing.T) {
	config := flatGrayRoadWithQuarterMeterShoulders()
	config.LeftShoulder.Tint = 0.2
	config.Lanes[0].SurfaceTint = &road.SurfaceTint{Color: red, Strength: 0.75}

	channels := render(t, config, widthWithPixelsAcrossTheBoundaries)

	inTintedShoulder := gray.RGB().Add(srgb.RGB{R: 0.2, G: 0.2, B: 0.14}).Linear()
	inUntintedShoulder := gray.RGB().Linear()
	inLane := gray.RGB().Lerp(red.RGB(), 0.75).Linear()
	assertColumn(t, "two thirds tinted shoulder, one third lane", channels, columnAcrossTheLeftBoundary,
		inTintedShoulder.Scale(shoulderShareOfTheColumn).Add(inLane.Scale(laneShareOfTheColumn)).SRGB())
	assertColumn(t, "one third lane, two thirds untinted shoulder", channels, columnAcrossTheRightBoundary,
		inLane.Scale(laneShareOfTheColumn).Add(inUntintedShoulder.Scale(shoulderShareOfTheColumn)).SRGB())
}

func TestRenderChangesOnlyTheColorWhenTinting(t *testing.T) {
	config := flatGrayRoadWithQuarterMeterShoulders()
	config.Surface.Height = surface.Height{Source: surface.HeightNoise, Style: surface.NoiseStandard, Intensity: 1}
	untinted := render(t, config, widthWithPixelsAcrossTheBoundaries)
	config.LeftShoulder.Tint = 0.2
	config.Lanes[0].SurfaceTint = &road.SurfaceTint{Color: red, Strength: 0.75}

	tinted := render(t, config, widthWithPixelsAcrossTheBoundaries)

	if !reflect.DeepEqual(tinted.HeightMillimeters, untinted.HeightMillimeters) {
		t.Error("tints changed the height")
	}
	if !reflect.DeepEqual(tinted.Smoothness, untinted.Smoothness) {
		t.Error("tints changed the smoothness")
	}
	if !reflect.DeepEqual(tinted.AO, untinted.AO) {
		t.Error("tints changed the AO")
	}
}

func TestRenderRejectsWearMasksUntilTheyAreImplemented(t *testing.T) {
	config := flatGrayRoadWithQuarterMeterShoulders()
	config.Lines[0].Strokes = []road.Stroke{{Type: road.StrokeSolid, WidthMeters: 0.15, WearMask: &road.WearMask{Strength: 1, LengthMeters: 0.5}}}

	_, err := road.Render(config, road.ResolveLayout(config), widthWithPixelsOnTheBoundaries, heightPixels)

	if err == nil {
		t.Error("Render succeeded; want an error")
	}
}

func TestRenderIgnoresTheWearMaskOfAStrokeThatIsNotDrawn(t *testing.T) {
	config := flatGrayRoadWithQuarterMeterShoulders()
	config.Lines[0].Strokes = []road.Stroke{{Type: road.StrokeNone, WidthMeters: 0.15, WearMask: &road.WearMask{Strength: 1, LengthMeters: 0.5}}}

	channels := render(t, config, widthWithPixelsOnTheBoundaries)

	assertColumn(t, "first column of the lane", channels, firstColumnOfLane, gray.RGB())
}

func TestRenderDrawsNothingForStrokesThatAreNotDrawn(t *testing.T) {
	config := flatGrayRoadWithQuarterMeterShoulders()
	config.Weathering.PaintThicknessMillimeters = 3.5
	config.Lines[0].Strokes = []road.Stroke{{Type: road.StrokeNone, Color: red, WidthMeters: 0.15, PaintThicknessFactor: 1}}
	config.Lines[1].Strokes = []road.Stroke{{Type: road.StrokeSolid, Color: red, WidthMeters: 0, PaintThicknessFactor: 1}}

	channels := render(t, config, widthWithPixelsOnTheBoundaries)

	assertColumn(t, "first column of the lane", channels, firstColumnOfLane, gray.RGB())
	assertColumn(t, "last column of the lane", channels, lastColumnOfLane, gray.RGB())
	assertColumnHeight(t, "first column of the lane", channels, firstColumnOfLane, 0)
	assertColumnHeight(t, "last column of the lane", channels, lastColumnOfLane, 0)
}
