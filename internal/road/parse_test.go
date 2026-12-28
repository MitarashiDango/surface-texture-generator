package road_test

import (
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/MitarashiDango/surface-texture-generator/internal/imageio"
	"github.com/MitarashiDango/surface-texture-generator/internal/road"
	"github.com/MitarashiDango/surface-texture-generator/internal/srgb"
	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
)

var (
	white = srgb.Color{R: 0xFF, G: 0xFF, B: 0xFF}

	defaultSurface = surface.Config{
		GrainMillimeters: surface.DefaultGrainMillimeters,
		Color: surface.Color{
			Source:            surface.ColorProcedural,
			BaseColor:         srgb.Color{R: 0x4A, G: 0x48, B: 0x44},
			BrightSpeckAmount: 0.015,
			DarkSpeckAmount:   0.008,
		},
		Height:     surface.Height{Source: surface.HeightNoise, Style: surface.NoiseStandard, Interpolation: surface.InterpolationLinear, Intensity: 1.0},
		Smoothness: surface.Scalar{Source: surface.ScalarProcedural},
		AO:         surface.Scalar{Source: surface.ScalarProcedural},
	}

	defaultWeathering = road.Weathering{
		LineWear:                     0.15,
		LineFade:                     0.08,
		LineEdgeFade:                 0.08,
		LineEdgeFadeWidthMillimeters: 8.0,
		TireTrackWear:                0,
		TireTrackMarkingWearStrength: 0.5,
		TireTrack: road.TireTrack{
			WidthMeters:   1.08,
			SpacingMeters: 1.70,
			Color:         srgb.Color{R: 0x0D, G: 0x0D, B: 0x0F},
			Opacity:       0.30,
		},
		WetSurface:                false,
		PaintThicknessMillimeters: 3.5,
	}
)

func sortedProblemPaths(t *testing.T, configJSON string) []string {
	t.Helper()
	_, problems := road.Parse([]byte(configJSON), t.TempDir())
	var paths []string
	for _, problem := range problems {
		paths = append(paths, problem.Path)
	}
	slices.Sort(paths)
	return paths
}

func parseValid(t *testing.T, baseDir, configJSON string) road.Config {
	t.Helper()
	config, problems := road.Parse([]byte(configJSON), baseDir)
	if len(problems) != 0 {
		t.Fatalf("problems = %v; want none", problems)
	}
	return config
}

func TestParseFillsOmittedFieldsWithDefaults(t *testing.T) {
	config := parseValid(t, t.TempDir(), `{"schemaVersion": 1, "lanes": [{}], "lines": [{}, {"strokes": [{}]}]}`)

	want := road.Config{
		TileLengthMeters: 10.0,
		Seed:             42,
		Surface:          defaultSurface,
		LeftShoulder:     road.Shoulder{WidthMeters: 0.75, Tint: 0.04},
		RightShoulder:    road.Shoulder{WidthMeters: 0.75, Tint: 0.04},
		Lanes:            []road.Lane{{WidthMeters: 3.0}},
		Lines: []road.Line{
			{},
			{Strokes: []road.Stroke{{Type: road.StrokeSolid, Color: white, WidthMeters: 0.15, PaintThicknessFactor: 1.0}}},
		},
		Weathering: defaultWeathering,
	}
	if !reflect.DeepEqual(config, want) {
		t.Errorf("config =\n%+v\nwant\n%+v", config, want)
	}
}

func TestParseReadsEveryField(t *testing.T) {
	baseDir := t.TempDir()
	config := parseValid(t, baseDir, `{
		"schemaVersion": 1,
		"tileLengthMeters": 12.5,
		"seed": -2147483648,
		"surface": {"grainMillimeters": 4, "height": {"source": "none"}},
		"leftShoulder": {"widthMeters": 0, "tint": -0.5},
		"rightShoulder": {"widthMeters": 1.25, "tint": 0.5},
		"lanes": [
			{
				"label": "Bus lane",
				"widthMeters": 3.5,
				"surfaceTint": {"color": "#803020", "strength": 1},
				"tireTrackWearBoost": 1,
				"tireTrack": {
					"widthMeters": 0.9, "spacingMeters": 0, "color": "#101010", "opacity": 1,
					"wanderMeters": 0.05, "unevenness": 1, "smoothnessBoost": 0.1, "flattening": 1, "rutDepthMillimeters": 3, "exposureBoost": 0.3
				}
			},
			{"surfaceTint": {"color": "#204080"}}
		],
		"lines": [
			{"label": "Left Edge", "strokes": [{"type": "none"}]},
			{
				"label": "Center",
				"strokes": [
					{
						"type": "dashed",
						"color": "#E8A820",
						"widthMeters": 0.2,
						"dashLengthMeters": 6,
						"dashGapMeters": 9,
						"dashOffsetMeters": -1.5,
						"paintThicknessFactor": 0,
						"weatheringOverride": {"wear": 1, "fade": 0},
						"wearMask": {"image": {"path": "masks/wear.png", "channel": "a", "invert": true}, "strength": 0.25, "lengthMeters": 2.5}
					},
					{"type": "dashed"},
					{"type": "solid", "widthMeters": 0, "wearMask": {"image": {"path": "masks/wear.png"}}}
				],
				"spacingsMeters": [0.3, 0]
			},
			{}
		],
		"weathering": {
			"lineWear": 1,
			"lineFade": 0,
			"lineEdgeFade": 0.5,
			"lineEdgeFadeWidthMillimeters": 0,
			"tireTrackWear": 0.6,
			"tireTrackMarkingWearStrength": 1,
			"tireTrack": {
				"widthMeters": 0.8, "spacingMeters": 1.5, "color": "#202020", "opacity": 0,
				"wanderMeters": 0.02, "unevenness": 0.8, "smoothnessBoost": 1, "flattening": 0.4, "rutDepthMillimeters": 4.5, "exposureBoost": 1
			},
			"oilStain": 1,
			"wetSurface": true,
			"wetness": 0.25,
			"puddles": {"levelMillimeters": -2.5, "undulationMillimeters": 0},
			"linePeeling": 0.75,
			"paintLeveling": 1,
			"paintThicknessMillimeters": 0,
			"cracks": {"amount": 1, "sizeMeters": 0.3, "widthMillimeters": 5, "depthMillimeters": 0}
		}
	}`)

	wantSurface := defaultSurface
	wantSurface.GrainMillimeters = 4
	wantSurface.Height = surface.Height{Source: surface.HeightNone}
	maskPath := filepath.Join(baseDir, "masks", "wear.png")
	want := road.Config{
		TileLengthMeters: 12.5,
		Seed:             -2147483648,
		Surface:          wantSurface,
		LeftShoulder:     road.Shoulder{WidthMeters: 0, Tint: -0.5},
		RightShoulder:    road.Shoulder{WidthMeters: 1.25, Tint: 0.5},
		Lanes: []road.Lane{
			{
				Label:              "Bus lane",
				WidthMeters:        3.5,
				SurfaceTint:        &road.SurfaceTint{Color: srgb.Color{R: 0x80, G: 0x30, B: 0x20}, Strength: 1},
				TireTrackWearBoost: 1,
				TireTrack: &road.TireTrack{
					WidthMeters: 0.9, SpacingMeters: 0, Color: srgb.Color{R: 0x10, G: 0x10, B: 0x10}, Opacity: 1,
					WanderMeters: 0.05, Unevenness: 1, SmoothnessBoost: 0.1, Flattening: 1, RutDepthMillimeters: 3, ExposureBoost: 0.3,
				},
			},
			{
				WidthMeters: 3.0,
				SurfaceTint: &road.SurfaceTint{Color: srgb.Color{R: 0x20, G: 0x40, B: 0x80}, Strength: 0.7},
			},
		},
		Lines: []road.Line{
			{Label: "Left Edge", Strokes: []road.Stroke{{Type: road.StrokeNone}}},
			{
				Label: "Center",
				Strokes: []road.Stroke{
					{
						Type:                 road.StrokeDashed,
						Color:                srgb.Color{R: 0xE8, G: 0xA8, B: 0x20},
						WidthMeters:          0.2,
						DashLengthMeters:     6,
						DashGapMeters:        9,
						DashOffsetMeters:     -1.5,
						PaintThicknessFactor: 0,
						WeatheringOverride:   &road.WeatheringOverride{Wear: 1, Fade: 0},
						WearMask: &road.WearMask{
							Image: imageio.Ref{
								File:    imageio.File{Path: maskPath, ConfigPath: "lines[1].strokes[0].wearMask.image.path"},
								Channel: imageio.ChannelA,
								Invert:  true,
							},
							Strength:     0.25,
							LengthMeters: 2.5,
						},
					},
					{
						Type:                 road.StrokeDashed,
						Color:                white,
						WidthMeters:          0.15,
						DashLengthMeters:     5.0,
						DashGapMeters:        5.0,
						DashOffsetMeters:     2.5,
						PaintThicknessFactor: 1.0,
					},
					{
						Type:                 road.StrokeSolid,
						Color:                white,
						WidthMeters:          0,
						PaintThicknessFactor: 1.0,
						WearMask: &road.WearMask{
							Image: imageio.Ref{
								File:    imageio.File{Path: maskPath, ConfigPath: "lines[1].strokes[2].wearMask.image.path"},
								Channel: imageio.ChannelLuminance,
							},
							Strength:     1.0,
							LengthMeters: 12.5,
						},
					},
				},
				SpacingsMeters: []float64{0.3, 0},
			},
			{},
		},
		Weathering: road.Weathering{
			LineWear:                     1,
			LineFade:                     0,
			LineEdgeFade:                 0.5,
			LineEdgeFadeWidthMillimeters: 0,
			TireTrackWear:                0.6,
			TireTrackMarkingWearStrength: 1,
			TireTrack: road.TireTrack{
				WidthMeters: 0.8, SpacingMeters: 1.5, Color: srgb.Color{R: 0x20, G: 0x20, B: 0x20}, Opacity: 0,
				WanderMeters: 0.02, Unevenness: 0.8, SmoothnessBoost: 1, Flattening: 0.4, RutDepthMillimeters: 4.5, ExposureBoost: 1,
			},
			OilStain:                  1,
			WetSurface:                true,
			Wetness:                   0.25,
			Puddles:                   &road.Puddles{LevelMillimeters: -2.5, UndulationMillimeters: 0},
			LinePeeling:               0.75,
			PaintLeveling:             1,
			PaintThicknessMillimeters: 0,
			Cracks:                    &road.Cracks{Amount: 1, SizeMeters: 0.3, WidthMillimeters: 5, DepthMillimeters: 0},
		},
	}
	if !reflect.DeepEqual(config, want) {
		t.Errorf("config =\n%+v\nwant\n%+v", config, want)
	}
}

func TestParseAcceptsZeroForTheChangesOfTheGround(t *testing.T) {
	config := parseValid(t, t.TempDir(), `{
		"schemaVersion": 1,
		"lanes": [{}],
		"lines": [{}, {}],
		"weathering": {
			"tireTrack": {"wanderMeters": 0, "unevenness": 0, "smoothnessBoost": 0, "flattening": 0, "rutDepthMillimeters": 0, "exposureBoost": 0},
			"oilStain": 0
		}
	}`)

	if !reflect.DeepEqual(config.Weathering, defaultWeathering) {
		t.Errorf("weathering =\n%+v\nwant\n%+v", config.Weathering, defaultWeathering)
	}
}

func TestParseAcceptsZeroForThePeelingAndTheLevelingOfThePaint(t *testing.T) {
	config := parseValid(t, t.TempDir(), `{"schemaVersion": 1, "lanes": [{}], "lines": [{}, {}], "weathering": {"linePeeling": 0, "paintLeveling": 0}}`)

	if !reflect.DeepEqual(config.Weathering, defaultWeathering) {
		t.Errorf("weathering =\n%+v\nwant\n%+v", config.Weathering, defaultWeathering)
	}
}

func TestParseFillsTheOmittedUndulationOfPuddlesWithItsDefault(t *testing.T) {
	config := parseValid(t, t.TempDir(), `{"schemaVersion": 1, "lanes": [{}], "lines": [{}, {}], "weathering": {"puddles": {"levelMillimeters": 0}}}`)

	want := road.Puddles{LevelMillimeters: 0, UndulationMillimeters: 0.9}
	if got := *config.Weathering.Puddles; got != want {
		t.Errorf("puddles = %+v; want %+v", got, want)
	}
}

func TestParseFillsTheOmittedFieldsOfTheCracksWithDefaults(t *testing.T) {
	config := parseValid(t, t.TempDir(), `{"schemaVersion": 1, "lanes": [{}], "lines": [{}, {}], "weathering": {"cracks": {"amount": 0}}}`)

	want := road.Cracks{Amount: 0, SizeMeters: 0.15, WidthMillimeters: 2.0, DepthMillimeters: 4.0}
	if got := *config.Weathering.Cracks; got != want {
		t.Errorf("cracks = %+v; want %+v", got, want)
	}
}

func TestParseDoesNotApplyTheGlobalTireTrackToTheOmittedFieldsOfALane(t *testing.T) {
	config := parseValid(t, t.TempDir(), `{
		"schemaVersion": 1,
		"lanes": [{"tireTrack": {"widthMeters": 0.9, "spacingMeters": 1.5, "color": "#101010", "opacity": 0.5}}],
		"lines": [{}, {}],
		"weathering": {
			"tireTrack": {"wanderMeters": 0.05, "unevenness": 0.8, "smoothnessBoost": 0.1, "flattening": 0.3, "rutDepthMillimeters": 3, "exposureBoost": 0.3}
		}
	}`)

	want := road.TireTrack{WidthMeters: 0.9, SpacingMeters: 1.5, Color: srgb.Color{R: 0x10, G: 0x10, B: 0x10}, Opacity: 0.5}
	if got := *config.Lanes[0].TireTrack; got != want {
		t.Errorf("tire track of the lane = %+v; want %+v", got, want)
	}
}

func TestParseAcceptsSeedAtTheUpperBound(t *testing.T) {
	config := parseValid(t, t.TempDir(), `{"schemaVersion": 1, "seed": 2147483647, "lanes": [{}], "lines": [{}, {}]}`)
	if config.Seed != 2147483647 {
		t.Errorf("seed = %d; want 2147483647", config.Seed)
	}
}

func TestParseAcceptsRoadAreaAtTheUpperBound(t *testing.T) {
	const fourMetersByFiveHundredMeters = `{"schemaVersion": 1, "tileLengthMeters": 500, "leftShoulder": {"widthMeters": 0}, "rightShoulder": {"widthMeters": 0}, "lanes": [{"widthMeters": 4}], "lines": [{}, {}]}`

	config := parseValid(t, t.TempDir(), fourMetersByFiveHundredMeters)

	if area := road.ResolveLayout(config).RoadWidthMeters * config.TileLengthMeters; area != 2000 {
		t.Errorf("road area = %v m2; want 2000", area)
	}
}

func TestParseIgnoresFieldsThatTheStrokeTypeDoesNotUse(t *testing.T) {
	config := parseValid(t, t.TempDir(), `{
		"schemaVersion": 1,
		"lanes": [{}],
		"lines": [
			{"strokes": [{"type": "none", "color": 5, "widthMeters": -1, "wearMask": {}}]},
			{"strokes": [{"type": "solid", "dashLengthMeters": 0, "dashGapMeters": -1, "dashOffsetMeters": "x"}]}
		]
	}`)

	wantNone := road.Stroke{Type: road.StrokeNone}
	wantSolid := road.Stroke{Type: road.StrokeSolid, Color: white, WidthMeters: 0.15, PaintThicknessFactor: 1.0}
	if got := config.Lines[0].Strokes[0]; !reflect.DeepEqual(got, wantNone) {
		t.Errorf("stroke of type none = %+v; want %+v", got, wantNone)
	}
	if got := config.Lines[1].Strokes[0]; !reflect.DeepEqual(got, wantSolid) {
		t.Errorf("stroke of type solid = %+v; want %+v", got, wantSolid)
	}
}

func TestParseKeepsAbsoluteImagePaths(t *testing.T) {
	absolute := filepath.Join(t.TempDir(), "wear.png")
	config := parseValid(t, t.TempDir(), `{
		"schemaVersion": 1,
		"lanes": [{}],
		"lines": [{"strokes": [{"wearMask": {"image": {"path": "`+filepath.ToSlash(absolute)+`"}}}]}, {}]
	}`)

	if got := config.Lines[0].Strokes[0].WearMask.Image.File.Path; got != absolute {
		t.Errorf("path = %q; want %q", got, absolute)
	}
}

func TestParseReportsProblems(t *testing.T) {
	stroke := func(fields string) string {
		return `{"schemaVersion": 1, "lanes": [{}], "lines": [{"strokes": [{` + fields + `}]}, {}]}`
	}
	lane := func(fields string) string {
		return `{"schemaVersion": 1, "lanes": [{` + fields + `}], "lines": [{}, {}]}`
	}
	top := func(fields string) string {
		return `{"schemaVersion": 1, "lanes": [{}], "lines": [{}, {}], ` + fields + `}`
	}
	tests := []struct {
		name       string
		configJSON string
		want       []string
	}{
		{"not JSON", `{"schemaVersion": 1,`, []string{""}},
		{"top level is an array", `[]`, []string{""}},

		{"schema version is missing", `{"lanes": [{}], "lines": [{}, {}]}`, []string{"schemaVersion"}},
		{"schema version is a string", `{"schemaVersion": "1", "lanes": [{}], "lines": [{}, {}]}`, []string{"schemaVersion"}},
		{"schema version is not an integer", `{"schemaVersion": 1.5, "lanes": [], "futureField": 1}`, []string{"schemaVersion"}},
		{"schema version is null", `{"schemaVersion": null, "lanes": [{}], "lines": [{}, {}]}`, []string{"schemaVersion"}},
		{"schema version is not supported", `{"schemaVersion": 2, "lanes": [], "futureField": 1}`, []string{"schemaVersion"}},
		{"schema version 0", `{"schemaVersion": 0, "lanes": [{}], "lines": [{}, {}]}`, []string{"schemaVersion"}},
		{"schema version beyond the 32-bit range", `{"schemaVersion": 3000000000, "futureField": 1}`, []string{"schemaVersion"}},

		{"unknown top-level field", top(`"extra": 1`), []string{"extra"}},
		{"tile length of 0", top(`"tileLengthMeters": 0`), []string{"tileLengthMeters"}},
		{"tile length is a string", top(`"tileLengthMeters": "10"`), []string{"tileLengthMeters"}},
		{"road area just above the limit", `{"schemaVersion": 1, "tileLengthMeters": 500.1, "leftShoulder": {"widthMeters": 0}, "rightShoulder": {"widthMeters": 0}, "lanes": [{"widthMeters": 4}], "lines": [{}, {}]}`, []string{"tileLengthMeters"}},
		{"road area just above the limit of 2 mm grains", `{"schemaVersion": 1, "tileLengthMeters": 31.26, "surface": {"grainMillimeters": 2}, "leftShoulder": {"widthMeters": 0}, "rightShoulder": {"widthMeters": 0}, "lanes": [{"widthMeters": 4}], "lines": [{}, {}]}`, []string{"tileLengthMeters"}},
		{"road width beyond the range of numbers", `{"schemaVersion": 1, "lanes": [{"widthMeters": 1e308}, {"widthMeters": 1e308}], "lines": [{}, {}, {}]}`, []string{"tileLengthMeters"}},
		{"seed above the 32-bit range", top(`"seed": 2147483648`), []string{"seed"}},
		{"seed below the 32-bit range", top(`"seed": -2147483649`), []string{"seed"}},
		{"seed is not an integer", top(`"seed": 1.5`), []string{"seed"}},
		{"seed is null", top(`"seed": null`), []string{"seed"}},
		{"surface is not an object", top(`"surface": []`), []string{"surface"}},
		{"problem inside surface", top(`"surface": {"height": {"source": "noise", "style": "gravel"}}`), []string{"surface.height.style"}},

		{"negative shoulder width", top(`"leftShoulder": {"widthMeters": -0.001}`), []string{"leftShoulder.widthMeters"}},
		{"shoulder tint above 0.5", top(`"rightShoulder": {"tint": 0.501}`), []string{"rightShoulder.tint"}},
		{"shoulder tint below -0.5", top(`"rightShoulder": {"tint": -0.501}`), []string{"rightShoulder.tint"}},
		{"unknown shoulder field", top(`"leftShoulder": {"colorTint": 0.04}`), []string{"leftShoulder.colorTint"}},

		{"lanes is missing", `{"schemaVersion": 1, "lines": [{}]}`, []string{"lanes"}},
		{"lanes is empty", `{"schemaVersion": 1, "lanes": [], "lines": [{}]}`, []string{"lanes"}},
		{"lanes is not an array", `{"schemaVersion": 1, "lanes": {}, "lines": [{}]}`, []string{"lanes"}},
		{"lane is not an object", `{"schemaVersion": 1, "lanes": [3.0], "lines": [{}, {}]}`, []string{"lanes[0]"}},
		{"lane width of 0", lane(`"widthMeters": 0`), []string{"lanes[0].widthMeters"}},
		{"lane label is not a string", lane(`"label": 1`), []string{"lanes[0].label"}},
		{"tire track wear boost above 1", lane(`"tireTrackWearBoost": 1.001`), []string{"lanes[0].tireTrackWearBoost"}},
		{"surface tint without color", lane(`"surfaceTint": {}`), []string{"lanes[0].surfaceTint.color"}},
		{"surface tint color is not a color", lane(`"surfaceTint": {"color": "red"}`), []string{"lanes[0].surfaceTint.color"}},
		{"surface tint strength above 1", lane(`"surfaceTint": {"color": "#FFFFFF", "strength": 1.001}`), []string{"lanes[0].surfaceTint.strength"}},
		{
			"lane tire track without its fields", lane(`"tireTrack": {}`),
			[]string{"lanes[0].tireTrack.color", "lanes[0].tireTrack.opacity", "lanes[0].tireTrack.spacingMeters", "lanes[0].tireTrack.widthMeters"},
		},
		{
			"lane tire track with values out of range", lane(`"tireTrack": {"widthMeters": 0, "spacingMeters": -0.001, "color": "#000000", "opacity": 1.001}`),
			[]string{"lanes[0].tireTrack.opacity", "lanes[0].tireTrack.spacingMeters", "lanes[0].tireTrack.widthMeters"},
		},
		{
			"changes of the ground by a lane tire track out of range",
			lane(`"tireTrack": {"widthMeters": 1, "spacingMeters": 1, "color": "#000000", "opacity": 1, "wanderMeters": -0.001, "unevenness": 1.001, "smoothnessBoost": 1.001, "flattening": 1.001, "rutDepthMillimeters": -0.001, "exposureBoost": 1.001}`),
			[]string{"lanes[0].tireTrack.exposureBoost", "lanes[0].tireTrack.flattening", "lanes[0].tireTrack.rutDepthMillimeters", "lanes[0].tireTrack.smoothnessBoost", "lanes[0].tireTrack.unevenness", "lanes[0].tireTrack.wanderMeters"},
		},

		{"lines is missing", `{"schemaVersion": 1, "lanes": [{}]}`, []string{"lines"}},
		{"one line fewer than lanes + 1", `{"schemaVersion": 1, "lanes": [{}, {}], "lines": [{}, {}]}`, []string{"lines"}},
		{"one line more than lanes + 1", `{"schemaVersion": 1, "lanes": [{}], "lines": [{}, {}, {}]}`, []string{"lines"}},
		{"line is not an object", `{"schemaVersion": 1, "lanes": [{}], "lines": [{}, "solid"]}`, []string{"lines[1]"}},
		{"strokes is not an array", `{"schemaVersion": 1, "lanes": [{}], "lines": [{"strokes": {}}, {}]}`, []string{"lines[0].strokes"}},
		{"stroke is not an object", `{"schemaVersion": 1, "lanes": [{}], "lines": [{"strokes": ["solid"]}, {}]}`, []string{"lines[0].strokes[0]"}},
		{
			"two strokes without a spacing", `{"schemaVersion": 1, "lanes": [{}], "lines": [{"strokes": [{}, {}]}, {}]}`,
			[]string{"lines[0].spacingsMeters"},
		},
		{
			"one stroke with a spacing", `{"schemaVersion": 1, "lanes": [{}], "lines": [{}, {"strokes": [{}], "spacingsMeters": [0.3]}]}`,
			[]string{"lines[1].spacingsMeters"},
		},
		{
			"no strokes with a spacing", `{"schemaVersion": 1, "lanes": [{}], "lines": [{"spacingsMeters": [0.3]}, {}]}`,
			[]string{"lines[0].spacingsMeters"},
		},
		{
			"negative spacing", `{"schemaVersion": 1, "lanes": [{}], "lines": [{"strokes": [{}, {}], "spacingsMeters": [-0.001]}, {}]}`,
			[]string{"lines[0].spacingsMeters[0]"},
		},
		{
			"spacing is not a number", `{"schemaVersion": 1, "lanes": [{}], "lines": [{"strokes": [{}, {}], "spacingsMeters": ["0.3"]}, {}]}`,
			[]string{"lines[0].spacingsMeters[0]"},
		},

		{"unknown stroke type", stroke(`"type": "dotted", "widthMeters": -1`), []string{"lines[0].strokes[0].type"}},
		{"unknown stroke field", stroke(`"spacing": 0.15`), []string{"lines[0].strokes[0].spacing"}},
		{"unknown field in a stroke of type none", stroke(`"type": "none", "spacing": 0.15`), []string{"lines[0].strokes[0].spacing"}},
		{"stroke color is not a color", stroke(`"color": "#FFF"`), []string{"lines[0].strokes[0].color"}},
		{"negative stroke width", stroke(`"widthMeters": -0.001`), []string{"lines[0].strokes[0].widthMeters"}},
		{"dash length of 0", stroke(`"type": "dashed", "dashLengthMeters": 0`), []string{"lines[0].strokes[0].dashLengthMeters"}},
		{"dash gap of 0", stroke(`"type": "dashed", "dashGapMeters": 0`), []string{"lines[0].strokes[0].dashGapMeters"}},
		{"dash offset is not a number", stroke(`"type": "dashed", "dashOffsetMeters": "2.5"`), []string{"lines[0].strokes[0].dashOffsetMeters"}},
		{"negative paint thickness factor", stroke(`"paintThicknessFactor": -0.001`), []string{"lines[0].strokes[0].paintThicknessFactor"}},
		{"weathering override without fade", stroke(`"weatheringOverride": {"wear": 0.5}`), []string{"lines[0].strokes[0].weatheringOverride.fade"}},
		{"weathering override without wear", stroke(`"weatheringOverride": {"fade": 0.5}`), []string{"lines[0].strokes[0].weatheringOverride.wear"}},
		{"weathering override wear above 1", stroke(`"weatheringOverride": {"wear": 1.001, "fade": 0}`), []string{"lines[0].strokes[0].weatheringOverride.wear"}},
		{"wear mask without image", stroke(`"wearMask": {}`), []string{"lines[0].strokes[0].wearMask.image"}},
		{"wear mask image without path", stroke(`"wearMask": {"image": {}}`), []string{"lines[0].strokes[0].wearMask.image.path"}},
		{"wear mask strength above 1", stroke(`"wearMask": {"image": {"path": "m.png"}, "strength": 1.001}`), []string{"lines[0].strokes[0].wearMask.strength"}},
		{"wear mask length of 0", stroke(`"wearMask": {"image": {"path": "m.png"}, "lengthMeters": 0}`), []string{"lines[0].strokes[0].wearMask.lengthMeters"}},

		{"line wear above 1", top(`"weathering": {"lineWear": 1.001}`), []string{"weathering.lineWear"}},
		{"line fade below 0", top(`"weathering": {"lineFade": -0.001}`), []string{"weathering.lineFade"}},
		{"line edge fade above 1", top(`"weathering": {"lineEdgeFade": 1.001}`), []string{"weathering.lineEdgeFade"}},
		{"negative line edge fade width", top(`"weathering": {"lineEdgeFadeWidthMillimeters": -0.001}`), []string{"weathering.lineEdgeFadeWidthMillimeters"}},
		{"tire track wear above 1", top(`"weathering": {"tireTrackWear": 1.001}`), []string{"weathering.tireTrackWear"}},
		{"tire track marking wear strength above 1", top(`"weathering": {"tireTrackMarkingWearStrength": 1.001}`), []string{"weathering.tireTrackMarkingWearStrength"}},
		{"tire track width of 0", top(`"weathering": {"tireTrack": {"widthMeters": 0}}`), []string{"weathering.tireTrack.widthMeters"}},
		{"negative tire track spacing", top(`"weathering": {"tireTrack": {"spacingMeters": -0.001}}`), []string{"weathering.tireTrack.spacingMeters"}},
		{"tire track opacity below 0", top(`"weathering": {"tireTrack": {"opacity": -0.001}}`), []string{"weathering.tireTrack.opacity"}},
		{
			"negative changes of the ground by the tire tracks",
			top(`"weathering": {"tireTrack": {"wanderMeters": -0.001, "unevenness": -0.001, "smoothnessBoost": -0.001, "flattening": -0.001, "rutDepthMillimeters": -0.001, "exposureBoost": -0.001}}`),
			[]string{"weathering.tireTrack.exposureBoost", "weathering.tireTrack.flattening", "weathering.tireTrack.rutDepthMillimeters", "weathering.tireTrack.smoothnessBoost", "weathering.tireTrack.unevenness", "weathering.tireTrack.wanderMeters"},
		},
		{"oil stain above 1", top(`"weathering": {"oilStain": 1.001}`), []string{"weathering.oilStain"}},
		{"oil stain below 0", top(`"weathering": {"oilStain": -0.001}`), []string{"weathering.oilStain"}},
		{"wet surface is not a boolean", top(`"weathering": {"wetSurface": "yes"}`), []string{"weathering.wetSurface"}},
		{"wetness above 1", top(`"weathering": {"wetness": 1.001}`), []string{"weathering.wetness"}},
		{"wetness below 0", top(`"weathering": {"wetness": -0.001}`), []string{"weathering.wetness"}},
		{"wetness is a boolean", top(`"weathering": {"wetness": true}`), []string{"weathering.wetness"}},
		{"puddles is not an object", top(`"weathering": {"puddles": -2.5}`), []string{"weathering.puddles"}},
		{"puddles without a level", top(`"weathering": {"puddles": {"undulationMillimeters": 1}}`), []string{"weathering.puddles.levelMillimeters"}},
		{"level of the puddles is not a number", top(`"weathering": {"puddles": {"levelMillimeters": "-2.5"}}`), []string{"weathering.puddles.levelMillimeters"}},
		{"negative undulation of the puddles", top(`"weathering": {"puddles": {"levelMillimeters": 0, "undulationMillimeters": -0.001}}`), []string{"weathering.puddles.undulationMillimeters"}},
		{"unknown puddle field", top(`"weathering": {"puddles": {"levelMillimeters": 0, "depthMillimeters": 1}}`), []string{"weathering.puddles.depthMillimeters"}},
		{"line peeling above 1", top(`"weathering": {"linePeeling": 1.001}`), []string{"weathering.linePeeling"}},
		{"line peeling below 0", top(`"weathering": {"linePeeling": -0.001}`), []string{"weathering.linePeeling"}},
		{"line peeling is a boolean", top(`"weathering": {"linePeeling": true}`), []string{"weathering.linePeeling"}},
		{"paint leveling above 1", top(`"weathering": {"paintLeveling": 1.001}`), []string{"weathering.paintLeveling"}},
		{"paint leveling below 0", top(`"weathering": {"paintLeveling": -0.001}`), []string{"weathering.paintLeveling"}},
		{"paint leveling is a string", top(`"weathering": {"paintLeveling": "0.8"}`), []string{"weathering.paintLeveling"}},
		{"negative paint thickness", top(`"weathering": {"paintThicknessMillimeters": -0.001}`), []string{"weathering.paintThicknessMillimeters"}},
		{"cracks is not an object", top(`"weathering": {"cracks": 0.5}`), []string{"weathering.cracks"}},
		{"cracks without an amount", top(`"weathering": {"cracks": {"widthMillimeters": 2}}`), []string{"weathering.cracks.amount"}},
		{"amount of the cracks above 1", top(`"weathering": {"cracks": {"amount": 1.001}}`), []string{"weathering.cracks.amount"}},
		{"amount of the cracks below 0", top(`"weathering": {"cracks": {"amount": -0.001}}`), []string{"weathering.cracks.amount"}},
		{"size and width of the cracks of 0", top(`"weathering": {"cracks": {"amount": 1, "sizeMeters": 0, "widthMillimeters": 0}}`), []string{"weathering.cracks.sizeMeters", "weathering.cracks.widthMillimeters"}},
		{"negative depth of the cracks", top(`"weathering": {"cracks": {"amount": 1, "depthMillimeters": -0.001}}`), []string{"weathering.cracks.depthMillimeters"}},
		{"unknown crack field", top(`"weathering": {"cracks": {"amount": 1, "lengthMeters": 1}}`), []string{"weathering.cracks.lengthMeters"}},
		{"unknown weathering field", top(`"weathering": {"paintHeightStrength": 1.0}`), []string{"weathering.paintHeightStrength"}},

		{
			"every problem is reported",
			`{"schemaVersion": 1, "tileLengthMeters": 0, "extra": 1, "lanes": [{"widthMeters": 0}], "lines": [{"strokes": [{"widthMeters": -1}]}], "weathering": {"lineWear": 2}}`,
			[]string{"extra", "lanes[0].widthMeters", "lines", "lines[0].strokes[0].widthMeters", "tileLengthMeters", "weathering.lineWear"},
		},
	}
	for _, test := range tests {
		if got := sortedProblemPaths(t, test.configJSON); !reflect.DeepEqual(got, test.want) {
			t.Errorf("%s: problems = %v; want %v", test.name, got, test.want)
		}
	}
}
