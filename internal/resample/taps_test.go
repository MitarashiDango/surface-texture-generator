package resample_test

import (
	"testing"

	"github.com/MitarashiDango/surface-texture-generator/internal/resample"
)

func unchanged(cell int) int {
	return cell
}

func assertTaps(t *testing.T, name string, got []resample.Tap, want ...resample.Tap) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: taps = %v; want %v", name, got, want)
	}
	for i, tap := range got {
		if sameWeight := tap.Weight-want[i].Weight < 1e-6 && want[i].Weight-tap.Weight < 1e-6; tap.Cell != want[i].Cell || !sameWeight {
			t.Errorf("%s: taps = %v; want %v", name, got, want)
			return
		}
	}
}

func TestImageTapsTakeEachCellAsItIsAtTheSameResolution(t *testing.T) {
	taps := resample.ImageTaps(3, 1, unchanged)

	assertTaps(t, "pixel 0", taps[0], resample.Tap{Cell: 0, Weight: 1})
	assertTaps(t, "pixel 2", taps[2], resample.Tap{Cell: 2, Weight: 1})
}

func TestImageTapsWeighCellsByTheAreaAPixelCoversWhenShrinking(t *testing.T) {
	halved := resample.ImageTaps(2, 2, unchanged)
	shrunkByOneAndAHalf := resample.ImageTaps(2, 1.5, unchanged)

	assertTaps(t, "pixel 1 of the halved image", halved[1], resample.Tap{Cell: 2, Weight: 0.5}, resample.Tap{Cell: 3, Weight: 0.5})
	assertTaps(t, "pixel 0 shrunk by 1.5", shrunkByOneAndAHalf[0], resample.Tap{Cell: 0, Weight: 2.0 / 3}, resample.Tap{Cell: 1, Weight: 1.0 / 3})
	assertTaps(t, "pixel 1 shrunk by 1.5", shrunkByOneAndAHalf[1], resample.Tap{Cell: 1, Weight: 1.0 / 3}, resample.Tap{Cell: 2, Weight: 2.0 / 3})
}

func TestImageTapsInterpolateBetweenTheCentersOfCellsWhenEnlarging(t *testing.T) {
	doubled := resample.ImageTaps(4, 0.5, unchanged)

	assertTaps(t, "pixel 0", doubled[0], resample.Tap{Cell: -1, Weight: 0.25}, resample.Tap{Cell: 0, Weight: 0.75})
	assertTaps(t, "pixel 1", doubled[1], resample.Tap{Cell: 0, Weight: 0.75}, resample.Tap{Cell: 1, Weight: 0.25})
	assertTaps(t, "pixel 2", doubled[2], resample.Tap{Cell: 0, Weight: 0.25}, resample.Tap{Cell: 1, Weight: 0.75})
	assertTaps(t, "pixel 3", doubled[3], resample.Tap{Cell: 1, Weight: 0.75}, resample.Tap{Cell: 2, Weight: 0.25})
}

func TestImageTapsBetweenCoverAnIntervalThatDoesNotFollowThePixels(t *testing.T) {
	wide := resample.ImageTapsBetween(0.5, 2.5, unchanged)
	narrow := resample.ImageTapsBetween(1.25, 1.75, unchanged)

	assertTaps(t, "two cells wide", wide, resample.Tap{Cell: 0, Weight: 0.25}, resample.Tap{Cell: 1, Weight: 0.5}, resample.Tap{Cell: 2, Weight: 0.25})
	assertTaps(t, "half a cell wide around the center of cell 1", narrow, resample.Tap{Cell: 1, Weight: 1})
}

func TestTapsReadTheCellsThatTheCallerMapsTo(t *testing.T) {
	wrapped := resample.ImageTaps(4, 0.5, func(cell int) int { return resample.Wrap(cell, 2) })
	clamped := resample.ImageTaps(4, 0.5, func(cell int) int { return resample.Clamp(cell, 2) })

	assertTaps(t, "first pixel wrapped", wrapped[0], resample.Tap{Cell: 1, Weight: 0.25}, resample.Tap{Cell: 0, Weight: 0.75})
	assertTaps(t, "last pixel wrapped", wrapped[3], resample.Tap{Cell: 1, Weight: 0.75}, resample.Tap{Cell: 0, Weight: 0.25})
	assertTaps(t, "first pixel clamped", clamped[0], resample.Tap{Cell: 0, Weight: 0.25}, resample.Tap{Cell: 0, Weight: 0.75})
	assertTaps(t, "last pixel clamped", clamped[3], resample.Tap{Cell: 1, Weight: 0.75}, resample.Tap{Cell: 1, Weight: 0.25})
}

func TestLatticeTapsAverageTheInterpolationBetweenCellCentersOverEachPixel(t *testing.T) {
	sameResolution := resample.LatticeTaps(2, 1, unchanged)
	halved := resample.LatticeTaps(1, 2, unchanged)

	assertTaps(t, "pixel 1 at the same resolution", sameResolution[1],
		resample.Tap{Cell: 0, Weight: 0.125}, resample.Tap{Cell: 1, Weight: 0.75}, resample.Tap{Cell: 2, Weight: 0.125})
	assertTaps(t, "pixel 0 of the halved lattice", halved[0],
		resample.Tap{Cell: -1, Weight: 0.0625}, resample.Tap{Cell: 0, Weight: 0.4375}, resample.Tap{Cell: 1, Weight: 0.4375}, resample.Tap{Cell: 2, Weight: 0.0625})
}

func TestRowsAppliesTheTapsAlongBothAxes(t *testing.T) {
	values := []float32{
		1, 2, 3,
		4, 5, 6,
	}
	firstAndLastColumn := [][]resample.Tap{{{Cell: 0, Weight: 1}}, {{Cell: 2, Weight: 1}}}
	bothRowsThenTheSecondRow := [][]resample.Tap{
		{{Cell: 0, Weight: 0.5}, {Cell: 1, Weight: 0.5}},
		{{Cell: 1, Weight: 1}},
	}

	got := resample.Rows(values, 3, firstAndLastColumn, bothRowsThenTheSecondRow)

	want := []float32{
		2.5, 4.5,
		4, 6,
	}
	for i := range want {
		if len(got) != len(want) || got[i] != want[i] {
			t.Fatalf("values = %v; want %v", got, want)
		}
	}
}
