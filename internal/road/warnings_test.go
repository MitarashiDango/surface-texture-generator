package road_test

import (
	"reflect"
	"testing"

	"github.com/MitarashiDango/surface-texture-generator/internal/road"
	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
)

func TestFitToTile(t *testing.T) {
	tests := []struct {
		name       string
		length     float64
		tile       float64
		wantFitted float64
		wantOK     bool
	}{
		{"half of the tile", 5.0, 10.0, 5.0, true},
		{"the whole tile", 10.0, 10.0, 10.0, true},
		{"a third of the tile, rounded to 4 digits", 3.3333, 10.0, 10.0 / 3.0, true},
		{"two repeats that are 1 mm too long", 5.0005, 10.0, 5.0, true},
		{"two repeats that are 1 mm too short", 4.9995, 10.0, 5.0, true},
		{"two repeats that are 1.2 mm too long", 5.0006, 10.0, 5.0006, false},
		{"two repeats that are 1.2 mm too short", 4.9994, 10.0, 4.9994, false},
		{"three quarters of the tile", 7.5, 10.0, 7.5, false},
		{"longer than the tile", 15.0, 10.0, 15.0, false},
		{"twice the tile", 20.0, 10.0, 20.0, false},
	}
	for _, test := range tests {
		fitted, ok := road.FitToTile(test.length, test.tile)
		if ok != test.wantOK {
			t.Errorf("%s: ok = %v; want %v", test.name, ok, test.wantOK)
		}
		assertMeters(t, test.name+": fitted length", fitted, test.wantFitted)
	}
}

func warningsOf(config road.Config, widthPixels int) []road.Warning {
	return road.CheckWarnings(config, road.ResolveLayout(config), widthPixels)
}

func codesAndPaths(warnings []road.Warning) [][2]string {
	result := [][2]string{}
	for _, warning := range warnings {
		result = append(result, [2]string{warning.Code, warning.Path})
	}
	return result
}

const pixelsAcrossTenMeters = 1000

func tenMeterRoad(laneWidthMeters float64, line road.Line) road.Config {
	return road.Config{
		TileLengthMeters: 10.0,
		Lanes:            []road.Lane{{WidthMeters: laneWidthMeters}},
		Lines:            []road.Line{{}, line},
	}
}

func TestCheckWarningsReturnsAnEmptyListForAConsistentRoad(t *testing.T) {
	config := tenMeterRoad(9.9, road.Line{Strokes: []road.Stroke{
		{Type: road.StrokeDashed, WidthMeters: 0.1, DashLengthMeters: 5.0, DashGapMeters: 5.0},
	}})

	warnings := warningsOf(config, pixelsAcrossTenMeters)

	if warnings == nil || len(warnings) != 0 {
		t.Errorf("warnings = %#v; want an empty, non-nil list", warnings)
	}
}

func TestCheckWarningsReportsDashPeriodsThatDoNotDivideTheTile(t *testing.T) {
	config := tenMeterRoad(9.9, road.Line{Strokes: []road.Stroke{
		{Type: road.StrokeDashed, WidthMeters: 0.1, DashLengthMeters: 5.0, DashGapMeters: 2.5},
	}})

	warnings := warningsOf(config, pixelsAcrossTenMeters)

	want := []road.Warning{{
		Code:    road.WarningDashPeriodMismatch,
		Path:    "lines[1].strokes[0]",
		Message: "dash period 7.5 m does not divide the tile length 10 m",
	}}
	if !reflect.DeepEqual(warnings, want) {
		t.Errorf("warnings = %v; want %v", warnings, want)
	}
}

func TestCheckWarningsIgnoresDashFieldsOfStrokesThatAreNotDashedOrNotDrawn(t *testing.T) {
	config := tenMeterRoad(9.9, road.Line{
		Strokes: []road.Stroke{
			{Type: road.StrokeSolid, WidthMeters: 0.1, DashLengthMeters: 5.0, DashGapMeters: 2.5},
			{Type: road.StrokeDashed, WidthMeters: 0, DashLengthMeters: 5.0, DashGapMeters: 2.5},
		},
		SpacingsMeters: []float64{0},
	})

	if got := codesAndPaths(warningsOf(config, pixelsAcrossTenMeters)); len(got) != 0 {
		t.Errorf("warnings = %v; want none", got)
	}
}

func TestCheckWarningsReportsWearMaskLengthsThatDoNotDivideTheTile(t *testing.T) {
	tests := []struct {
		lengthMeters float64
		want         [][2]string
	}{
		{2.5, [][2]string{}},
		{3.0, [][2]string{{road.WarningWearMaskLengthMismatch, "lines[1].strokes[0].wearMask.lengthMeters"}}},
	}
	for _, test := range tests {
		config := tenMeterRoad(9.9, road.Line{Strokes: []road.Stroke{
			{Type: road.StrokeSolid, WidthMeters: 0.1, WearMask: &road.WearMask{LengthMeters: test.lengthMeters}},
		}})

		if got := codesAndPaths(warningsOf(config, pixelsAcrossTenMeters)); !reflect.DeepEqual(got, test.want) {
			t.Errorf("wear mask length %v m: warnings = %v; want %v", test.lengthMeters, got, test.want)
		}
	}
}

func TestCheckWarningsReportsSurfaceImageLengthsThatDoNotDivideTheTile(t *testing.T) {
	tests := []struct {
		name    string
		surface surface.Config
		want    [][2]string
	}{
		{
			"image length divides the tile",
			surface.Config{ImageSizeMeters: surface.SizeUV{U: 3, V: 2.5}, Color: surface.Color{Source: surface.ColorImage}},
			[][2]string{},
		},
		{
			"image length does not divide the tile",
			surface.Config{ImageSizeMeters: surface.SizeUV{U: 3, V: 3}, Color: surface.Color{Source: surface.ColorImage}},
			[][2]string{{road.WarningSurfaceImageLengthMismatch, "surface.imageSizeMeters.v"}},
		},
		{
			"image size is not used without an image",
			surface.Config{ImageSizeMeters: surface.SizeUV{U: 3, V: 3}, Color: surface.Color{Source: surface.ColorProcedural}},
			[][2]string{},
		},
	}
	for _, test := range tests {
		config := tenMeterRoad(10.0, road.Line{})
		config.Surface = test.surface

		if got := codesAndPaths(warningsOf(config, pixelsAcrossTenMeters)); !reflect.DeepEqual(got, test.want) {
			t.Errorf("%s: warnings = %v; want %v", test.name, got, test.want)
		}
	}
}

func TestCheckWarningsReportsStrokesNarrowerThanTwoPixels(t *testing.T) {
	tests := []struct {
		name        string
		laneMeters  float64
		widthMeters float64
		want        [][2]string
	}{
		{"exactly 2 pixels", 9.98, 0.02, [][2]string{}},
		{"1.9 pixels", 9.981, 0.019, [][2]string{{road.WarningStrokeTooThin, "lines[1].strokes[0]"}}},
	}
	for _, test := range tests {
		config := tenMeterRoad(test.laneMeters, road.Line{Strokes: []road.Stroke{solid(test.widthMeters)}})

		if got := codesAndPaths(warningsOf(config, pixelsAcrossTenMeters)); !reflect.DeepEqual(got, test.want) {
			t.Errorf("%s: warnings = %v; want %v", test.name, got, test.want)
		}
	}
}

func TestCheckWarningsReportsGapsNarrowerThanTwoPixels(t *testing.T) {
	gapTooThin := [][2]string{{road.WarningStrokeGapTooThin, "lines[1].strokes[1]"}}
	tests := []struct {
		name          string
		laneMeters    float64
		spacingMeters float64
		want          [][2]string
	}{
		{"gap of exactly 2 pixels", 9.78, 0.12, [][2]string{}},
		{"gap of 1.9 pixels", 9.781, 0.119, gapTooThin},
		{"gap of 0.1 pixels", 9.799, 0.101, gapTooThin},
		{"strokes that touch", 9.8, 0.1, [][2]string{}},
		{"strokes that overlap", 9.85, 0.05, [][2]string{}},
	}
	for _, test := range tests {
		config := tenMeterRoad(test.laneMeters, road.Line{
			Strokes:        []road.Stroke{solid(0.1), solid(0.1)},
			SpacingsMeters: []float64{test.spacingMeters},
		})

		if got := codesAndPaths(warningsOf(config, pixelsAcrossTenMeters)); !reflect.DeepEqual(got, test.want) {
			t.Errorf("%s: warnings = %v; want %v", test.name, got, test.want)
		}
	}
}

func TestCheckWarningsMeasuresGapsBetweenDrawnStrokesOnly(t *testing.T) {
	config := tenMeterRoad(9.781, road.Line{
		Strokes:        []road.Stroke{solid(0.1), {Type: road.StrokeNone}, solid(0.1)},
		SpacingsMeters: []float64{0.06, 0.059},
	})

	want := [][2]string{{road.WarningStrokeGapTooThin, "lines[1].strokes[2]"}}
	if got := codesAndPaths(warningsOf(config, pixelsAcrossTenMeters)); !reflect.DeepEqual(got, want) {
		t.Errorf("warnings = %v; want %v", got, want)
	}
}
