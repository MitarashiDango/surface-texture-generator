package road_test

import (
	"path/filepath"
	"testing"

	"github.com/MitarashiDango/surface-texture-generator/internal/imageio"
	"github.com/MitarashiDango/surface-texture-generator/internal/imageio/imagetest"
	"github.com/MitarashiDango/surface-texture-generator/internal/road"
	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
)

func wearMask(path string, strength, lengthMeters float64) *road.WearMask {
	return &road.WearMask{
		Image:        imageio.Ref{File: imageio.File{Path: path}, Channel: imageio.ChannelLuminance},
		Strength:     strength,
		LengthMeters: lengthMeters,
	}
}

func quarterMeterStrokeWithWearMask(mask *road.WearMask) road.Stroke {
	stroke := solidStroke(white, 0.25)
	stroke.WearMask = mask
	return stroke
}

func renderRows(t *testing.T, config road.Config, widthPixels, rows int) surface.Channels {
	t.Helper()
	channels, failure := road.Render(config, road.ResolveLayout(config), widthPixels, rows)
	if failure != nil {
		t.Fatalf("Render failed at %s: %v", failure.ConfigPath, failure.Cause)
	}
	return channels
}

func assertMillimeters(t *testing.T, name string, got []float32, want ...float32) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: height = %v mm; want %v", name, got, want)
	}
	for i, millimeters := range got {
		if !closeTo(millimeters, want[i]) {
			t.Errorf("%s: height = %v mm; want %v", name, got, want)
			return
		}
	}
}

func assertSamePaint(t *testing.T, got, want surface.Channels) {
	t.Helper()
	for pixel := range want.Color {
		assertColorAt(t, "color", got, pixel, want.Color[pixel])
		assertSmoothnessAt(t, "smoothness", got, pixel, want.Smoothness[pixel])
	}
	assertMillimeters(t, "height", got.HeightMillimeters, want.HeightMillimeters...)
}

func TestWearMaskWearsThePaintAwayWhereItIsWhite(t *testing.T) {
	const blackRow, whiteRow = 0, 1
	mask := imagetest.Gray(t, []uint8{255}, []uint8{0})
	config := oneMeterLaneWithQuarterMeterLine(quarterMeterStrokeWithWearMask(wearMask(mask, 1, 1)))

	channels := renderRows(t, config, widthOfSixteenthMeterPixels, 2)

	assertPixel(t, "stroke under the black half of the mask", channels, lastColumnOfStroke, blackRow, white.RGB(), paintMillimeters)
	assertPixel(t, "stroke under the white half of the mask", channels, lastColumnOfStroke, whiteRow, gray.RGB(), 0)
	assertPixel(t, "lane beside the stroke", channels, firstColumnBesideStroke, whiteRow, gray.RGB(), 0)
}

func TestWearMaskStrengthScalesTheWearOfTheMask(t *testing.T) {
	mask := imagetest.Gray(t, []uint8{255})
	config := oneMeterLaneWithQuarterMeterLine(quarterMeterStrokeWithWearMask(wearMask(mask, 0.25, 1)))

	channels := renderRows(t, config, widthOfSixteenthMeterPixels, 1)

	assertMillimeters(t, "paint of the stroke", channels.HeightMillimeters[:lastColumnOfStroke+1],
		paintMillimeters*0.75, paintMillimeters*0.75, paintMillimeters*0.75, paintMillimeters*0.75)
}

func TestWearMaskAddsToTheWearOfTheStrokeUpToOne(t *testing.T) {
	const oneFifthRow, whiteRow = 0, 1
	mask := imagetest.Gray(t, []uint8{255}, []uint8{51})
	config := oneMeterLaneWithQuarterMeterLine(withWear(quarterMeterStrokeWithWearMask(wearMask(mask, 1, 1)), 0.5))

	channels := renderRows(t, config, widthOfSixteenthMeterPixels, 2)

	width := channels.Grid.Width
	assertMillimeters(t, "paint at wear 0.5 + mask 0.2", channels.HeightMillimeters[oneFifthRow*width:][:1], paintMillimeters*0.3)
	assertMillimeters(t, "paint at wear 0.5 + mask 1", channels.HeightMillimeters[whiteRow*width:][:1], 0)
}

func TestWearMaskActsOnThePaintLikeTheSameAmountOfLineWear(t *testing.T) {
	const lineWear, twoFifthsGray, strength = 0.25, 102, 0.5
	wornStrokeWithEdgeBandsUnderATireTrack := func(lineWear float64) road.Config {
		config := quarterMeterStrokeUnderTheLeftTrack(lineWear, 0.5)
		config.Weathering.LineEdgeFade = 0.5
		config.Weathering.LineEdgeFadeWidthMillimeters = 62.5
		return config
	}
	masked := wornStrokeWithEdgeBandsUnderATireTrack(lineWear)
	masked.Lines[0].Strokes[0].WearMask = wearMask(imagetest.Gray(t, []uint8{twoFifthsGray}), strength, 1)
	withTheSameWear := wornStrokeWithEdgeBandsUnderATireTrack(lineWear + 0.4*strength)

	got := render(t, masked, widthOfEighthMeterPixelsForTwoAndAQuarterMeters)
	want := render(t, withTheSameWear, widthOfEighthMeterPixelsForTwoAndAQuarterMeters)

	assertSamePaint(t, got, want)
}

func TestEachStrokeOfALineIsWornByItsOwnWearMask(t *testing.T) {
	const widthOfSixteenthMeterPixelsWithTwoStrokes, firstColumnOfSecondStroke = 24, 4
	keepingThePaint := wearMask(imagetest.Gray(t, []uint8{0}), 1, 1)
	removingThePaint := wearMask(imagetest.Gray(t, []uint8{255}), 1, 1)
	config := flatGrayLaneWithLeftLine(1, road.Line{
		Strokes:        []road.Stroke{quarterMeterStrokeWithWearMask(keepingThePaint), quarterMeterStrokeWithWearMask(removingThePaint)},
		SpacingsMeters: []float64{0.25},
	})

	channels := renderRows(t, config, widthOfSixteenthMeterPixelsWithTwoStrokes, 1)

	assertMillimeters(t, "paint on both sides of the boundary between the strokes",
		channels.HeightMillimeters[firstColumnOfSecondStroke-1:][:2], paintMillimeters, 0)
}

func TestWearMaskStretchesFromTheLeftEdgeToTheRightEdgeOfTheStroke(t *testing.T) {
	const remainingUnderOneThird, remainingUnderSevenFifteenths = 2.0 / 3, 8.0 / 15
	coarse := imagetest.Gray(t, []uint8{0, 255})
	fine := imagetest.Gray(t, []uint8{0, 0, 255, 255, 0, 0, 51, 51, 255, 0, 0, 0})
	coarseConfig := oneMeterLaneWithQuarterMeterLine(quarterMeterStrokeWithWearMask(wearMask(coarse, 1, 1)))
	fineConfig := oneMeterLaneWithQuarterMeterLine(quarterMeterStrokeWithWearMask(wearMask(fine, 1, 1)))

	interpolated := renderRows(t, coarseConfig, widthOfSixteenthMeterPixels, 1)
	averaged := renderRows(t, fineConfig, widthOfSixteenthMeterPixels, 1)

	assertMillimeters(t, "paint under a mask of two pixels across four columns", interpolated.HeightMillimeters[:firstColumnBesideStroke+1],
		paintMillimeters, paintMillimeters*0.75, paintMillimeters*0.25, 0, 0)
	assertMillimeters(t, "paint under a mask of twelve pixels across four columns", averaged.HeightMillimeters[:firstColumnBesideStroke+1],
		paintMillimeters*remainingUnderOneThird, paintMillimeters*remainingUnderOneThird, paintMillimeters*remainingUnderSevenFifteenths, paintMillimeters, 0)
}

func TestWearMaskStartsAtTheLeftEdgeOfAStrokeAwayFromTheEdgeOfTheRoad(t *testing.T) {
	const widthOfSixteenthMeterPixelsWithShoulders, firstColumnOfStroke = 28, 4
	config := flatGrayRoadWithQuarterMeterShoulders()
	config.Weathering.PaintThicknessMillimeters = paintMillimeters
	config.Lines[0].Strokes = []road.Stroke{quarterMeterStrokeWithWearMask(wearMask(imagetest.Gray(t, []uint8{0, 255}), 1, 0.5))}

	channels := renderRows(t, config, widthOfSixteenthMeterPixelsWithShoulders, 1)

	assertMillimeters(t, "paint from the last column of the shoulder", channels.HeightMillimeters[firstColumnOfStroke-1:][:6],
		0, paintMillimeters, paintMillimeters*0.75, paintMillimeters*0.25, 0, 0)
}

func TestWearMaskFollowsAStrokeThatEndsInTheMiddleOfAPixel(t *testing.T) {
	const widthOfEighthMeterPixels = 8
	mask := imagetest.Gray(t, []uint8{0, 255, 51})
	stroke := solidStroke(white, 0.1875)
	stroke.WearMask = wearMask(mask, 1, 1)
	config := flatGrayLaneWithLeftLine(0.8125, road.Line{Strokes: []road.Stroke{stroke}})

	channels := renderRows(t, config, widthOfEighthMeterPixels, 1)

	const halfOfTheColumn = 0.5
	assertMillimeters(t, "paint of the columns", channels.HeightMillimeters[:3],
		paintMillimeters*0.5, paintMillimeters*0.8*halfOfTheColumn, 0)
}

func TestWearMaskRepeatsAtItsLengthFromTheBottomOfTheTile(t *testing.T) {
	mask := imagetest.Gray(t, []uint8{255}, []uint8{0})
	config := oneMeterLaneWithQuarterMeterLine(quarterMeterStrokeWithWearMask(wearMask(mask, 1, 0.5)))

	channels := renderRows(t, config, widthOfSixteenthMeterPixels, 4)

	width := channels.Grid.Width
	firstColumn := []float32{
		channels.HeightMillimeters[0*width], channels.HeightMillimeters[1*width],
		channels.HeightMillimeters[2*width], channels.HeightMillimeters[3*width],
	}
	assertMillimeters(t, "paint of the rows from the bottom", firstColumn, paintMillimeters, 0, paintMillimeters, 0)
}

func TestWearMaskLengthWithinOneMillimeterOfDividingTheTileIsFittedToTheTile(t *testing.T) {
	mask := imagetest.Gray(t, []uint8{255}, []uint8{0})
	config := oneMeterLaneWithQuarterMeterLine(quarterMeterStrokeWithWearMask(wearMask(mask, 1, 0.5005)))

	channels := renderRows(t, config, widthOfSixteenthMeterPixels, 4)

	width := channels.Grid.Width
	firstColumn := []float32{
		channels.HeightMillimeters[0*width], channels.HeightMillimeters[1*width],
		channels.HeightMillimeters[2*width], channels.HeightMillimeters[3*width],
	}
	assertMillimeters(t, "paint of the rows from the bottom", firstColumn, paintMillimeters, 0, paintMillimeters, 0)
}

func TestRenderFailsAtTheSettingOfAWearMaskThatCannotBeRead(t *testing.T) {
	mask := wearMask(filepath.Join(t.TempDir(), "missing.png"), 1, 1)
	mask.Image.File.ConfigPath = "lines[0].strokes[0].wearMask.image.path"
	config := oneMeterLaneWithQuarterMeterLine(quarterMeterStrokeWithWearMask(mask))

	_, failure := road.Render(config, road.ResolveLayout(config), widthOfSixteenthMeterPixels, heightPixels)

	if failure == nil || failure.ConfigPath != "lines[0].strokes[0].wearMask.image.path" {
		t.Errorf("failure = %+v; want one at lines[0].strokes[0].wearMask.image.path", failure)
	}
}

func TestRenderFailsAtTheSettingOfASurfaceImageThatCannotBeRead(t *testing.T) {
	config := oneMeterLaneWithQuarterMeterLine(solidStroke(white, 0.25))
	config.Surface.ImageSizeMeters = surface.SizeUV{U: 1, V: 1}
	config.Surface.AO = surface.Scalar{
		Source: surface.ScalarImage,
		Image:  imageio.Ref{File: imageio.File{Path: filepath.Join(t.TempDir(), "missing.png"), ConfigPath: "surface.ao.image.path"}},
	}

	_, failure := road.Render(config, road.ResolveLayout(config), widthOfSixteenthMeterPixels, heightPixels)

	if failure == nil || failure.ConfigPath != "surface.ao.image.path" {
		t.Errorf("failure = %+v; want one at surface.ao.image.path", failure)
	}
}

func TestSurfaceImageLengthWithinOneMillimeterOfDividingTheTileIsFittedToTheTile(t *testing.T) {
	config := flatGrayLaneWithLeftLine(1, road.Line{})
	config.Surface.ImageSizeMeters = surface.SizeUV{U: 1, V: 0.5005}
	config.Surface.Height = surface.Height{
		Source:           surface.HeightImage,
		Image:            imageio.Ref{File: imageio.File{Path: imagetest.Gray(t, []uint8{255}, []uint8{0})}, Channel: imageio.ChannelLuminance},
		RangeMillimeters: 2,
	}

	channels := renderRows(t, config, 1, 4)

	assertMillimeters(t, "rows from the bottom", channels.HeightMillimeters, 0, 2, 0, 2)
}
