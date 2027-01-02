package resample_test

import (
	"math"
	"testing"

	"github.com/MitarashiDango/surface-texture-generator/internal/resample"
)

func TestWrapLargeCounts(t *testing.T) {
	for _, tc := range []struct{ index, count, want int }{
		{750_000_000, 1_500_000_000, 750_000_000},
		{math.MaxInt - 1, math.MaxInt, math.MaxInt - 1},
		{math.MinInt, math.MaxInt, math.MaxInt - 1},
		{math.MaxInt, math.MaxInt, 0},
	} {
		if got := resample.Wrap(tc.index, tc.count); got != tc.want {
			t.Errorf("Wrap(%d, %d) = %d, want %d", tc.index, tc.count, got, tc.want)
		}
	}
}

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

func TestCubicLatticeTapsAverageTheCubicInterpolationBetweenCellCentersOverEachPixel(t *testing.T) {
	sameResolution := resample.CubicLatticeTaps(2, 1, unchanged)
	halved := resample.CubicLatticeTaps(1, 2, unchanged)

	assertTaps(t, "pixel 1 at the same resolution", sameResolution[1],
		resample.Tap{Cell: -1, Weight: -2.5 / 192}, resample.Tap{Cell: 0, Weight: 18.0 / 192}, resample.Tap{Cell: 1, Weight: 161.0 / 192},
		resample.Tap{Cell: 2, Weight: 18.0 / 192}, resample.Tap{Cell: 3, Weight: -2.5 / 192})
	assertTaps(t, "pixel 0 of the halved lattice", halved[0],
		resample.Tap{Cell: -2, Weight: -2.5 / 384}, resample.Tap{Cell: -1, Weight: 15.5 / 384}, resample.Tap{Cell: 0, Weight: 179.0 / 384},
		resample.Tap{Cell: 1, Weight: 179.0 / 384}, resample.Tap{Cell: 2, Weight: 15.5 / 384}, resample.Tap{Cell: 3, Weight: -2.5 / 384})
}

func TestCubicLatticeTapsReadTheCellsThatTheCallerMapsTo(t *testing.T) {
	wrapped := resample.CubicLatticeTaps(3, 1, func(cell int) int { return resample.Wrap(cell, 3) })
	clamped := resample.CubicLatticeTaps(3, 1, func(cell int) int { return resample.Clamp(cell, 3) })

	assertTaps(t, "first pixel wrapped", wrapped[0],
		resample.Tap{Cell: 1, Weight: -2.5 / 192}, resample.Tap{Cell: 2, Weight: 18.0 / 192}, resample.Tap{Cell: 0, Weight: 161.0 / 192},
		resample.Tap{Cell: 1, Weight: 18.0 / 192}, resample.Tap{Cell: 2, Weight: -2.5 / 192})
	assertTaps(t, "first pixel clamped", clamped[0],
		resample.Tap{Cell: 0, Weight: -2.5 / 192}, resample.Tap{Cell: 0, Weight: 18.0 / 192}, resample.Tap{Cell: 0, Weight: 161.0 / 192},
		resample.Tap{Cell: 1, Weight: 18.0 / 192}, resample.Tap{Cell: 2, Weight: -2.5 / 192})
	assertTaps(t, "last pixel clamped", clamped[2],
		resample.Tap{Cell: 0, Weight: -2.5 / 192}, resample.Tap{Cell: 1, Weight: 18.0 / 192}, resample.Tap{Cell: 2, Weight: 161.0 / 192},
		resample.Tap{Cell: 2, Weight: 18.0 / 192}, resample.Tap{Cell: 2, Weight: -2.5 / 192})
}

type latticeTaps func(pixels int, cellsPerPixel float64, cellAt func(cell int) int) [][]resample.Tap

func resampledRow(cells []float32, pixels int, taps latticeTaps) []float32 {
	cellsPerPixel := float64(len(cells)) / float64(pixels)
	tapsOfColumns := taps(pixels, cellsPerPixel, func(cell int) int { return resample.Wrap(cell, len(cells)) })
	return resample.Rows(cells, len(cells), tapsOfColumns, [][]resample.Tap{{{Cell: 0, Weight: 1}}})
}

func assertNear(t *testing.T, name string, got, want, tolerance float32) {
	t.Helper()
	if got < want-tolerance || got > want+tolerance {
		t.Errorf("%s = %v; want %v within %v", name, got, want, tolerance)
	}
}

func TestCubicInterpolationPassesThroughTheValueOfEachCellAtItsCenter(t *testing.T) {
	const pixelsPerCell = 1001
	const center = pixelsPerCell / 2

	got := resampledRow([]float32{4, -1, 7, 2}, 4*pixelsPerCell, resample.CubicLatticeTaps)

	assertNear(t, "value at the center of cell 0", got[center], 4, 1e-4)
	assertNear(t, "value at the center of cell 1", got[pixelsPerCell+center], -1, 1e-4)
	assertNear(t, "value at the center of cell 2", got[2*pixelsPerCell+center], 7, 1e-4)
	assertNear(t, "value at the center of cell 3", got[3*pixelsPerCell+center], 2, 1e-4)
}

func TestCubicInterpolationOfEvenlyRisingCellsIsAStraightLine(t *testing.T) {
	const pixelsPerCell = 4

	got := resampledRow([]float32{0, 1, 2, 3, 4, 5, 6}, 7*pixelsPerCell, resample.CubicLatticeTaps)

	pixelsRightOfTheCenterOfCell2 := got[2*pixelsPerCell+pixelsPerCell/2:]
	assertNear(t, "pixel 1/8 of a cell right of the center of cell 2", pixelsRightOfTheCenterOfCell2[0], 2.125, 1e-5)
	assertNear(t, "pixel 3/8 of a cell right of the center of cell 2", pixelsRightOfTheCenterOfCell2[1], 2.375, 1e-5)
	assertNear(t, "pixel 5/8 of a cell right of the center of cell 2", pixelsRightOfTheCenterOfCell2[2], 2.625, 1e-5)
	assertNear(t, "pixel 7/8 of a cell right of the center of cell 2", pixelsRightOfTheCenterOfCell2[3], 2.875, 1e-5)
}

func TestOnlyCubicInterpolationKeepsItsSlopeAcrossTheCenterOfACell(t *testing.T) {
	const pixelsPerCell = 1000
	const firstPixelRightOfTheCenterOfCell2 = 2*pixelsPerCell + pixelsPerCell/2
	slopesAroundTheCenterOfCell2 := func(taps latticeTaps) (left, right float32) {
		row := resampledRow([]float32{0, 1, 3, 2, 0}, 5*pixelsPerCell, taps)[firstPixelRightOfTheCenterOfCell2-2:]
		return (row[1] - row[0]) * pixelsPerCell, (row[3] - row[2]) * pixelsPerCell
	}

	linearLeft, linearRight := slopesAroundTheCenterOfCell2(resample.LatticeTaps)
	cubicLeft, cubicRight := slopesAroundTheCenterOfCell2(resample.CubicLatticeTaps)

	assertNear(t, "slope of the linear interpolation left of the center", linearLeft, 2, 0.01)
	assertNear(t, "slope of the linear interpolation right of the center", linearRight, -1, 0.01)
	const halfOfTheRiseBetweenTheNeighbors = 0.5
	assertNear(t, "slope of the cubic interpolation left of the center", cubicLeft, halfOfTheRiseBetweenTheNeighbors, 0.02)
	assertNear(t, "slope of the cubic interpolation right of the center", cubicRight, halfOfTheRiseBetweenTheNeighbors, 0.02)
}

func TestCubicInterpolationKeepsTheMeanWhenPixelsAreLargerThanTheCells(t *testing.T) {
	got := resampledRow([]float32{8, 0, 0, 0, 0, 0, 0, 0}, 3, resample.CubicLatticeTaps)

	assertNear(t, "mean of the 3 pixels", (got[0]+got[1]+got[2])/3, 1, 1e-6)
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
