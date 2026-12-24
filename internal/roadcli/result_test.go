package roadcli

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/MitarashiDango/surface-texture-generator/internal/road"
)

func resultJSON(t *testing.T, config road.Config, options generateOptions, files map[string]string) any {
	t.Helper()
	encoded, err := json.Marshal(newResult(config, road.ResolveLayout(config), options, files))
	if err != nil {
		t.Fatal(err)
	}
	return decodeJSON(t, string(encoded))
}

func decodeJSON(t *testing.T, text string) any {
	t.Helper()
	var value any
	if err := json.Unmarshal([]byte(text), &value); err != nil {
		t.Fatalf("not valid JSON: %v\n%s", err, text)
	}
	return value
}

func twoLaneRoad(centerStroke road.Stroke) road.Config {
	edge := road.Stroke{Type: road.StrokeSolid, WidthMeters: 0.125}
	return road.Config{
		TileLengthMeters: 10.0,
		LeftShoulder:     road.Shoulder{WidthMeters: 0.5},
		RightShoulder:    road.Shoulder{WidthMeters: 0.5},
		Lanes:            []road.Lane{{WidthMeters: 3.0}, {WidthMeters: 3.25}},
		Lines: []road.Line{
			{Strokes: []road.Stroke{edge}},
			{Strokes: []road.Stroke{centerStroke, {Type: road.StrokeNone}}, SpacingsMeters: []float64{0.5}},
			{},
		},
	}
}

func TestNewResultDescribesTheGeneratedMapsAndTheLayout(t *testing.T) {
	config := twoLaneRoad(road.Stroke{Type: road.StrokeSolid, WidthMeters: 0.25})
	options := generateOptions{width: 2048, height: 512, maps: []mapKind{mapAlbedo, mapNormal}, normalFormat: "directx"}
	files := map[string]string{"albedo": "C:/out/road_albedo.png", "normal": "C:/out/road_normal.png"}

	got := resultJSON(t, config, options, files)

	want := decodeJSON(t, `{
		"schemaVersion": 1,
		"width": 2048,
		"height": 512,
		"roadWidthMeters": 7.625,
		"tileLengthMeters": 10,
		"files": {"albedo": "C:/out/road_albedo.png", "normal": "C:/out/road_normal.png"},
		"normalFormat": "directx",
		"layout": {
			"lanes": [
				{"uStartMeters": 0.625, "uEndMeters": 3.625},
				{"uStartMeters": 3.875, "uEndMeters": 7.125}
			],
			"lines": [
				{"strokes": [{"uStartMeters": 0.5, "uEndMeters": 0.625}]},
				{"strokes": [{"uStartMeters": 3.625, "uEndMeters": 3.875}, {"uStartMeters": 3.875, "uEndMeters": 3.875}]},
				{"strokes": []}
			]
		},
		"warnings": []
	}`)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("result =\n%v\nwant\n%v", got, want)
	}
}

func TestNewResultRemovesFloatingPointErrorFromPositions(t *testing.T) {
	edge := road.Stroke{Type: road.StrokeSolid, WidthMeters: 0.15}
	config := road.Config{
		TileLengthMeters: 10.0,
		LeftShoulder:     road.Shoulder{WidthMeters: 0.25},
		RightShoulder:    road.Shoulder{WidthMeters: 0.25},
		Lanes:            []road.Lane{{WidthMeters: 4.0}},
		Lines:            []road.Line{{Strokes: []road.Stroke{edge}}, {Strokes: []road.Stroke{edge}}},
	}
	options := generateOptions{width: 1024, height: 1024, maps: []mapKind{mapAlbedo}}

	got := resultJSON(t, config, options, map[string]string{}).(map[string]any)

	wantLayout := decodeJSON(t, `{
		"lanes": [{"uStartMeters": 0.4, "uEndMeters": 4.4}],
		"lines": [
			{"strokes": [{"uStartMeters": 0.25, "uEndMeters": 0.4}]},
			{"strokes": [{"uStartMeters": 4.4, "uEndMeters": 4.55}]}
		]
	}`)
	if got["roadWidthMeters"] != 4.8 || !reflect.DeepEqual(got["layout"], wantLayout) {
		t.Errorf("roadWidthMeters = %v, layout = %v; want 4.8 and %v", got["roadWidthMeters"], got["layout"], wantLayout)
	}
}

func TestNewResultOmitsNormalFormatWithoutANormalMap(t *testing.T) {
	config := twoLaneRoad(road.Stroke{Type: road.StrokeSolid, WidthMeters: 0.25})
	options := generateOptions{width: 2048, height: 512, maps: []mapKind{mapAlbedo, mapAO}, normalFormat: "opengl"}

	got := resultJSON(t, config, options, map[string]string{}).(map[string]any)

	if value, present := got["normalFormat"]; present {
		t.Errorf("normalFormat = %v; want the field to be absent", value)
	}
}

func TestNewResultListsWarnings(t *testing.T) {
	config := twoLaneRoad(road.Stroke{Type: road.StrokeDashed, WidthMeters: 0.25, DashLengthMeters: 5.0, DashGapMeters: 2.5})
	options := generateOptions{width: 2048, height: 512, maps: []mapKind{mapAlbedo}}

	got := resultJSON(t, config, options, map[string]string{}).(map[string]any)

	want := decodeJSON(t, `[{
		"code": "dash-period-mismatch",
		"path": "lines[1].strokes[0]",
		"message": "dash period 7.5 m does not divide the tile length 10 m"
	}]`)
	if !reflect.DeepEqual(got["warnings"], want) {
		t.Errorf("warnings = %v; want %v", got["warnings"], want)
	}
}
