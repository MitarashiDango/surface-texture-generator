package preset_test

import (
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/MitarashiDango/surface-texture-generator/internal/road"
	"github.com/MitarashiDango/surface-texture-generator/internal/road/preset"
	"github.com/MitarashiDango/surface-texture-generator/internal/srgb"
	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
)

var (
	white  = srgb.Color{R: 0xFF, G: 0xFF, B: 0xFF}
	yellow = srgb.Color{R: 0xE8, G: 0xA8, B: 0x20}
)

func solidStroke(color srgb.Color) road.Stroke {
	return road.Stroke{Type: road.StrokeSolid, Color: color, WidthMeters: 0.15, PaintThicknessFactor: 1.0}
}

func solidLine(label string, color srgb.Color) road.Line {
	return road.Line{Label: label, Strokes: []road.Stroke{solidStroke(color)}}
}

func whiteDashedLine(label string) road.Line {
	return road.Line{Label: label, Strokes: []road.Stroke{{
		Type:                 road.StrokeDashed,
		Color:                white,
		WidthMeters:          0.15,
		DashLengthMeters:     5.0,
		DashGapMeters:        5.0,
		DashOffsetMeters:     2.5,
		PaintThicknessFactor: 1.0,
	}}}
}

func noLine(label string) road.Line {
	return road.Line{Label: label, Strokes: []road.Stroke{{Type: road.StrokeNone}}}
}

func parse(t *testing.T, configJSON []byte) road.Config {
	t.Helper()
	config, problems := road.Parse(configJSON, t.TempDir())
	if len(problems) != 0 {
		t.Fatalf("problems = %v; want none", problems)
	}
	return config
}

func load(t *testing.T, name string) road.Config {
	t.Helper()
	content, ok := preset.Get(name)
	if !ok {
		t.Fatalf("preset %q does not exist", name)
	}
	return parse(t, content)
}

func TestNamesListsThePresetsInTheDocumentedOrder(t *testing.T) {
	want := []string{
		"mountain-no-overtaking",
		"mountain-passing-ok",
		"four-lane-double-yellow",
		"narrow-15-lane",
		"single-lane",
		"no-lane-markings",
		"mountain-no-overtaking-varied",
		"mountain-no-overtaking-stones",
		"mountain-no-overtaking-tire-tracks",
		"mountain-no-overtaking-puddles",
		"mountain-no-overtaking-peeling",
		"mountain-no-overtaking-cracks",
		"mountain-no-overtaking-speck-hue",
	}
	if got := preset.Names(); !reflect.DeepEqual(got, want) {
		t.Errorf("Names() = %v; want %v", got, want)
	}
}

func TestGetRejectsUnknownNames(t *testing.T) {
	for _, name := range []string{"", "mountain", "Mountain-No-Overtaking", "../preset"} {
		if _, ok := preset.Get(name); ok {
			t.Errorf("Get(%q) succeeded; want it to fail", name)
		}
	}
}

func TestPresetsDefineTheDocumentedRoads(t *testing.T) {
	tests := []struct {
		name                string
		shoulderWidthMeters float64
		lanes               []road.Lane
		lines               []road.Line
	}{
		{
			"mountain-no-overtaking", 0.75,
			[]road.Lane{{Label: "Lane (forward)", WidthMeters: 3.0}, {Label: "Lane (oncoming)", WidthMeters: 3.0}},
			[]road.Line{
				solidLine("Left Edge", white),
				solidLine("Center (Yellow Solid)", yellow),
				solidLine("Right Edge", white),
			},
		},
		{
			"mountain-passing-ok", 0.75,
			[]road.Lane{{Label: "Lane (forward)", WidthMeters: 3.0}, {Label: "Lane (oncoming)", WidthMeters: 3.0}},
			[]road.Line{
				solidLine("Left Edge", white),
				whiteDashedLine("Center (White Dashed)"),
				solidLine("Right Edge", white),
			},
		},
		{
			"four-lane-double-yellow", 1.0,
			[]road.Lane{
				{Label: "Lane 1", WidthMeters: 3.25},
				{Label: "Lane 2", WidthMeters: 3.25},
				{Label: "Lane 3", WidthMeters: 3.25},
				{Label: "Lane 4", WidthMeters: 3.25},
			},
			[]road.Line{
				solidLine("Left Edge", white),
				whiteDashedLine("Lane Divider"),
				{
					Label:          "Center (Double Yellow)",
					Strokes:        []road.Stroke{solidStroke(yellow), solidStroke(yellow)},
					SpacingsMeters: []float64{0.30},
				},
				whiteDashedLine("Lane Divider"),
				solidLine("Right Edge", white),
			},
		},
		{
			"narrow-15-lane", 0.25,
			[]road.Lane{{Label: "Single Lane", WidthMeters: 4.0}},
			[]road.Line{solidLine("Left Edge", white), solidLine("Right Edge", white)},
		},
		{
			"single-lane", 0.5,
			[]road.Lane{{Label: "Lane", WidthMeters: 3.0}},
			[]road.Line{solidLine("Left Edge", white), solidLine("Right Edge", white)},
		},
		{
			"no-lane-markings", 0.25,
			[]road.Lane{{Label: "Lane", WidthMeters: 4.0}},
			[]road.Line{noLine("Left Edge"), noLine("Right Edge")},
		},
	}
	defaults := parse(t, []byte(`{"schemaVersion": 1, "lanes": [{}], "lines": [{}, {}]}`))
	for _, test := range tests {
		want := road.Config{
			TileLengthMeters: 10.0,
			Seed:             42,
			Surface:          defaults.Surface,
			LeftShoulder:     road.Shoulder{WidthMeters: test.shoulderWidthMeters, Tint: 0.04},
			RightShoulder:    road.Shoulder{WidthMeters: test.shoulderWidthMeters, Tint: 0.04},
			Lanes:            test.lanes,
			Lines:            test.lines,
			Weathering:       defaults.Weathering,
		}
		if got := load(t, test.name); !reflect.DeepEqual(got, want) {
			t.Errorf("%s:\ngot  %+v\nwant %+v", test.name, got, want)
		}
	}
}

func TestVariedPresetDiffersFromItsPlainPresetOnlyByTheVariations(t *testing.T) {
	want := load(t, "mountain-no-overtaking")
	want.Surface.Variations = []surface.Variation{
		{SizeMeters: surface.SizeUV{U: 0.3, V: 0.3}, ColorStrength: 0.03, SmoothnessStrength: 0.012},
		{SizeMeters: surface.SizeUV{U: 2.0, V: 2.5}, ColorStrength: 0.025, SmoothnessStrength: 0.01},
		{SizeMeters: surface.SizeUV{U: 0.1, V: 2.5}, ColorStrength: 0.02},
	}

	if got := load(t, "mountain-no-overtaking-varied"); !reflect.DeepEqual(got, want) {
		t.Errorf("mountain-no-overtaking-varied:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestStonesPresetDiffersFromItsPlainPresetOnlyByTheHeightAndTheSpeckAmounts(t *testing.T) {
	want := load(t, "mountain-no-overtaking")
	want.Surface.Height = surface.Height{Source: surface.HeightStones, Intensity: 1.0, Exposure: 0.7}
	want.Surface.Color.BrightSpeckAmount = 0.05
	want.Surface.Color.DarkSpeckAmount = 0.04

	if got := load(t, "mountain-no-overtaking-stones"); !reflect.DeepEqual(got, want) {
		t.Errorf("mountain-no-overtaking-stones:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestTireTracksPresetDiffersFromItsPlainPresetOnlyByTheTireTracksAndTheOil(t *testing.T) {
	want := load(t, "mountain-no-overtaking")
	want.Weathering.TireTrackWear = 0.6
	want.Weathering.TireTrack.WanderMeters = 0.15
	want.Weathering.TireTrack.Unevenness = 0.8
	want.Weathering.TireTrack.SmoothnessBoost = 0.10
	want.Weathering.TireTrack.Flattening = 0.3
	want.Weathering.TireTrack.RutDepthMillimeters = 10.0
	want.Weathering.OilStain = 0.6

	if got := load(t, "mountain-no-overtaking-tire-tracks"); !reflect.DeepEqual(got, want) {
		t.Errorf("mountain-no-overtaking-tire-tracks:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestPuddlesPresetDiffersFromTheTireTracksPresetOnlyByTheWetnessAndThePuddles(t *testing.T) {
	want := load(t, "mountain-no-overtaking-tire-tracks")
	want.Weathering.Wetness = 0.3
	want.Weathering.Puddles = &road.Puddles{LevelMillimeters: -2.5, UndulationMillimeters: 0.9}

	if got := load(t, "mountain-no-overtaking-puddles"); !reflect.DeepEqual(got, want) {
		t.Errorf("mountain-no-overtaking-puddles:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestPeelingPresetDiffersFromTheTireTracksPresetOnlyByTheWearThePeelingAndTheLevelingOfThePaint(t *testing.T) {
	want := load(t, "mountain-no-overtaking-tire-tracks")
	want.Weathering.LineWear = 0.4
	want.Weathering.LinePeeling = 1.0
	want.Weathering.PaintLeveling = 0.8

	if got := load(t, "mountain-no-overtaking-peeling"); !reflect.DeepEqual(got, want) {
		t.Errorf("mountain-no-overtaking-peeling:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestCracksPresetDiffersFromTheTireTracksPresetOnlyByTheCracks(t *testing.T) {
	want := load(t, "mountain-no-overtaking-tire-tracks")
	want.Weathering.Cracks = &road.Cracks{Amount: 0.5, SizeMeters: 0.15, WidthMillimeters: 3.0, DepthMillimeters: 4.0}

	if got := load(t, "mountain-no-overtaking-cracks"); !reflect.DeepEqual(got, want) {
		t.Errorf("mountain-no-overtaking-cracks:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestSpeckHuePresetDiffersFromItsPlainPresetOnlyByTheHueVariation(t *testing.T) {
	want := load(t, "mountain-no-overtaking")
	want.Surface.Color.SpeckHueVariation = 3.0

	if got := load(t, "mountain-no-overtaking-speck-hue"); !reflect.DeepEqual(got, want) {
		t.Errorf("mountain-no-overtaking-speck-hue:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestPresetsHaveTheDocumentedRoadWidthAndNoWarnings(t *testing.T) {
	tests := []struct {
		name            string
		roadWidthMeters float64
	}{
		{"mountain-no-overtaking", 7.95},
		{"mountain-passing-ok", 7.95},
		{"four-lane-double-yellow", 16.05},
		{"narrow-15-lane", 4.80},
		{"single-lane", 4.30},
		{"no-lane-markings", 4.50},
		{"mountain-no-overtaking-varied", 7.95},
		{"mountain-no-overtaking-stones", 7.95},
		{"mountain-no-overtaking-tire-tracks", 7.95},
		{"mountain-no-overtaking-puddles", 7.95},
		{"mountain-no-overtaking-peeling", 7.95},
		{"mountain-no-overtaking-cracks", 7.95},
		{"mountain-no-overtaking-speck-hue", 7.95},
	}
	for _, test := range tests {
		config := load(t, test.name)
		layout := road.ResolveLayout(config)

		if math.Abs(layout.RoadWidthMeters-test.roadWidthMeters) > 1e-9 {
			t.Errorf("%s: road width = %v m; want %v m", test.name, layout.RoadWidthMeters, test.roadWidthMeters)
		}
		if warnings := road.CheckWarnings(config, layout, 1024, 1024); len(warnings) != 0 {
			t.Errorf("%s: warnings at 1024 px = %v; want none", test.name, warnings)
		}
	}
}

func TestFourLanePresetDrawsTheCenterLineAsTwoSeparateStrokes(t *testing.T) {
	layout := road.ResolveLayout(load(t, "four-lane-double-yellow"))

	center := layout.Lines[2]
	gap := center.Strokes[1].StartMeters - center.Strokes[0].EndMeters
	if math.Abs(gap-0.15) > 1e-9 {
		t.Errorf("gap between the center strokes = %v m; want 0.15 m", gap)
	}
}

func sortedWarningKeys(warnings []surface.Warning) []string {
	keys := []string{}
	for _, warning := range warnings {
		keys = append(keys, warning.Code+" "+warning.Path)
	}
	slices.Sort(keys)
	return keys
}

func TestFourLanePresetNeedsAtLeast214PixelsToKeepItsStrokesTwoPixelsWide(t *testing.T) {
	config := load(t, "four-lane-double-yellow")
	layout := road.ResolveLayout(config)

	if got := sortedWarningKeys(road.CheckWarnings(config, layout, 214, 1024)); len(got) != 0 {
		t.Errorf("warnings at 214 px = %v; want none", got)
	}

	want := []string{
		"stroke-gap-too-thin lines[2].strokes[1]",
		"stroke-too-thin lines[0].strokes[0]",
		"stroke-too-thin lines[1].strokes[0]",
		"stroke-too-thin lines[2].strokes[0]",
		"stroke-too-thin lines[2].strokes[1]",
		"stroke-too-thin lines[3].strokes[0]",
		"stroke-too-thin lines[4].strokes[0]",
	}
	if got := sortedWarningKeys(road.CheckWarnings(config, layout, 213, 1024)); !reflect.DeepEqual(got, want) {
		t.Errorf("warnings at 213 px = %v; want %v", got, want)
	}
}
