package road_test

import (
	"math"
	"testing"

	"github.com/MitarashiDango/surface-texture-generator/internal/road"
)

func solid(widthMeters float64) road.Stroke {
	return road.Stroke{Type: road.StrokeSolid, WidthMeters: widthMeters}
}

func roadWithLineAt1Meter(line road.Line) road.Config {
	return road.Config{
		LeftShoulder:  road.Shoulder{WidthMeters: 1.0},
		RightShoulder: road.Shoulder{WidthMeters: 0.5},
		Lanes:         []road.Lane{{WidthMeters: 3.0}},
		Lines:         []road.Line{line, {}},
	}
}

func assertMeters(t *testing.T, name string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-9 {
		t.Errorf("%s = %v; want %v", name, got, want)
	}
}

func assertSpan(t *testing.T, name string, got road.Span, wantStart, wantEnd float64) {
	t.Helper()
	if math.Abs(got.StartMeters-wantStart) > 1e-9 || math.Abs(got.EndMeters-wantEnd) > 1e-9 {
		t.Errorf("%s = %v to %v; want %v to %v", name, got.StartMeters, got.EndMeters, wantStart, wantEnd)
	}
}

func TestResolveLayoutPlacesShouldersLinesAndLanesFromTheLeft(t *testing.T) {
	layout := road.ResolveLayout(road.Config{
		LeftShoulder:  road.Shoulder{WidthMeters: 0.75},
		RightShoulder: road.Shoulder{WidthMeters: 0.75},
		Lanes:         []road.Lane{{WidthMeters: 3.0}, {WidthMeters: 3.0}},
		Lines: []road.Line{
			{Strokes: []road.Stroke{solid(0.15)}},
			{Strokes: []road.Stroke{solid(0.15)}},
			{Strokes: []road.Stroke{solid(0.15)}},
		},
	})

	assertMeters(t, "road width", layout.RoadWidthMeters, 7.95)
	assertSpan(t, "left shoulder", layout.LeftShoulder, 0.00, 0.75)
	assertSpan(t, "lines[0] slot", layout.Lines[0].Slot, 0.75, 0.90)
	assertSpan(t, "lines[0].strokes[0]", layout.Lines[0].Strokes[0], 0.75, 0.90)
	assertSpan(t, "lanes[0]", layout.Lanes[0], 0.90, 3.90)
	assertSpan(t, "lines[1] slot", layout.Lines[1].Slot, 3.90, 4.05)
	assertSpan(t, "lines[1].strokes[0]", layout.Lines[1].Strokes[0], 3.90, 4.05)
	assertSpan(t, "lanes[1]", layout.Lanes[1], 4.05, 7.05)
	assertSpan(t, "lines[2] slot", layout.Lines[2].Slot, 7.05, 7.20)
	assertSpan(t, "lines[2].strokes[0]", layout.Lines[2].Strokes[0], 7.05, 7.20)
	assertSpan(t, "right shoulder", layout.RightShoulder, 7.20, 7.95)
}

func TestResolveLayoutWithoutShouldersAndStrokes(t *testing.T) {
	layout := road.ResolveLayout(road.Config{
		Lanes: []road.Lane{{WidthMeters: 4.0}},
		Lines: []road.Line{{}, {}},
	})

	assertMeters(t, "road width", layout.RoadWidthMeters, 4.0)
	assertSpan(t, "left shoulder", layout.LeftShoulder, 0, 0)
	assertSpan(t, "lines[0] slot", layout.Lines[0].Slot, 0, 0)
	assertSpan(t, "lanes[0]", layout.Lanes[0], 0, 4.0)
	assertSpan(t, "lines[1] slot", layout.Lines[1].Slot, 4.0, 4.0)
	assertSpan(t, "right shoulder", layout.RightShoulder, 4.0, 4.0)
	if len(layout.Lines[0].Strokes) != 0 {
		t.Errorf("lines[0] has %d strokes; want 0", len(layout.Lines[0].Strokes))
	}
}

func TestResolveLayoutSeparatesStrokesBySpacing(t *testing.T) {
	layout := road.ResolveLayout(roadWithLineAt1Meter(road.Line{
		Strokes:        []road.Stroke{solid(0.15), solid(0.15)},
		SpacingsMeters: []float64{0.30},
	}))

	assertSpan(t, "slot", layout.Lines[0].Slot, 1.00, 1.45)
	assertSpan(t, "strokes[0]", layout.Lines[0].Strokes[0], 1.00, 1.15)
	assertSpan(t, "strokes[1]", layout.Lines[0].Strokes[1], 1.30, 1.45)
	assertSpan(t, "lanes[0]", layout.Lanes[0], 1.45, 4.45)
	assertMeters(t, "road width", layout.RoadWidthMeters, 4.95)
}

func TestResolveLayoutKeepsOverlappingStrokesInOneSlot(t *testing.T) {
	layout := road.ResolveLayout(roadWithLineAt1Meter(road.Line{
		Strokes:        []road.Stroke{solid(0.2), solid(0.2)},
		SpacingsMeters: []float64{0.1},
	}))

	assertSpan(t, "slot", layout.Lines[0].Slot, 1.0, 1.3)
	assertSpan(t, "strokes[0]", layout.Lines[0].Strokes[0], 1.0, 1.2)
	assertSpan(t, "strokes[1]", layout.Lines[0].Strokes[1], 1.1, 1.3)
}

func TestResolveLayoutAlignsTheLeftmostEdgeWhenALaterStrokeIsWider(t *testing.T) {
	layout := road.ResolveLayout(roadWithLineAt1Meter(road.Line{
		Strokes:        []road.Stroke{solid(0.1), solid(0.4)},
		SpacingsMeters: []float64{0.1},
	}))

	assertSpan(t, "slot", layout.Lines[0].Slot, 1.00, 1.40)
	assertSpan(t, "strokes[0]", layout.Lines[0].Strokes[0], 1.05, 1.15)
	assertSpan(t, "strokes[1]", layout.Lines[0].Strokes[1], 1.00, 1.40)
}

func TestResolveLayoutGivesNoWidthToStrokesThatAreNotDrawn(t *testing.T) {
	tests := []struct {
		name string
		line road.Line
	}{
		{"type none", road.Line{Strokes: []road.Stroke{{Type: road.StrokeNone, WidthMeters: 0.15}}}},
		{"width of 0", road.Line{Strokes: []road.Stroke{solid(0)}}},
	}
	for _, test := range tests {
		layout := road.ResolveLayout(roadWithLineAt1Meter(test.line))

		assertSpan(t, test.name+": slot", layout.Lines[0].Slot, 1.0, 1.0)
		assertSpan(t, test.name+": strokes[0]", layout.Lines[0].Strokes[0], 1.0, 1.0)
		assertSpan(t, test.name+": lanes[0]", layout.Lanes[0], 1.0, 4.0)
	}
}

func TestResolveLayoutCountsUndrawnStrokesWhenPositioningTheOthers(t *testing.T) {
	layout := road.ResolveLayout(roadWithLineAt1Meter(road.Line{
		Strokes:        []road.Stroke{solid(0.1), {Type: road.StrokeNone}, solid(0.1)},
		SpacingsMeters: []float64{0.2, 0.2},
	}))

	assertSpan(t, "slot", layout.Lines[0].Slot, 1.00, 1.50)
	assertSpan(t, "strokes[0]", layout.Lines[0].Strokes[0], 1.00, 1.10)
	assertSpan(t, "strokes[1]", layout.Lines[0].Strokes[1], 1.25, 1.25)
	assertSpan(t, "strokes[2]", layout.Lines[0].Strokes[2], 1.40, 1.50)
}

func TestResolveLayoutKeepsUndrawnStrokesInsideTheSlot(t *testing.T) {
	layout := road.ResolveLayout(roadWithLineAt1Meter(road.Line{
		Strokes:        []road.Stroke{{Type: road.StrokeNone}, solid(0.1), {Type: road.StrokeNone}},
		SpacingsMeters: []float64{1.0, 1.0},
	}))

	assertSpan(t, "slot", layout.Lines[0].Slot, 1.0, 1.1)
	assertSpan(t, "strokes[0]", layout.Lines[0].Strokes[0], 1.0, 1.0)
	assertSpan(t, "strokes[1]", layout.Lines[0].Strokes[1], 1.0, 1.1)
	assertSpan(t, "strokes[2]", layout.Lines[0].Strokes[2], 1.1, 1.1)
}
