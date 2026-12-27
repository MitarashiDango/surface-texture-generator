package surface

import (
	"slices"
	"testing"
)

func TestCutFollowsThePathOfTheLeastErrorBetweenTheCentersOfTheFirstAndTheLastLine(t *testing.T) {
	tests := []struct {
		name        string
		overlap     int
		differences []float32
		wantPath    cutPath
	}{
		{
			"narrow channel without differences", 6,
			[]float32{
				1, 1, 0, 0, 1, 1,
				1, 0, 0, 1, 1, 1,
				0, 0, 1, 1, 1, 1,
				0, 0, 1, 1, 1, 1,
				1, 0, 0, 1, 1, 1,
				1, 1, 0, 0, 1, 1,
			},
			cutPath{3.0 / 6, 2.0 / 6, 1.0 / 6, 1.0 / 6, 2.0 / 6, 3.0 / 6},
		},
		{
			"channel that is two pixels away from the previous line", 6,
			[]float32{
				1, 1, 0, 0, 1, 1,
				1, 1, 1, 1, 0, 0,
				1, 1, 1, 1, 0, 0,
				1, 1, 1, 1, 0, 0,
				1, 1, 0, 0, 1, 1,
			},
			cutPath{3.0 / 6, 4.0 / 6, 5.0 / 6, 4.0 / 6, 3.0 / 6},
		},
		{
			"channel away from the center of the first and the last line", 6,
			[]float32{
				0, 0, 1, 1, 1, 1,
				0, 0, 1, 1, 1, 1,
				0, 0, 1, 1, 1, 1,
				0, 0, 1, 1, 1, 1,
				0, 0, 1, 1, 1, 1,
			},
			cutPath{3.0 / 6, 2.0 / 6, 1.0 / 6, 2.0 / 6, 3.0 / 6},
		},
		{
			"least sum of the squares on both sides of the cut", 5,
			[]float32{
				0, 0, 0, 0, 0,
				0, 3, 2, -2, 9,
				0, 0, 0, 0, 0,
			},
			cutPath{2.0 / 5, 3.0 / 5, 2.0 / 5},
		},
		{
			"same error everywhere", 6,
			[]float32{
				1, 1, 1, 1, 1, 1,
				1, 1, 1, 1, 1, 1,
				1, 1, 1, 1, 1, 1,
				1, 1, 1, 1, 1, 1,
			},
			cutPath{3.0 / 6, 3.0 / 6, 3.0 / 6, 3.0 / 6},
		},
		{
			"narrowest band in which the cut moves", 3,
			[]float32{
				0, 0, 0,
				1, 0, 0,
				0, 0, 0,
			},
			cutPath{1.0 / 3, 2.0 / 3, 1.0 / 3},
		},
	}
	for _, test := range tests {
		if path := pathOfLeastError(test.differences, test.overlap); !slices.Equal(path, test.wantPath) {
			t.Errorf("%s: path = %v; want %v", test.name, path, test.wantPath)
		}
	}
}

func TestCutPathAppliesInProportionToImagesOfOtherResolutions(t *testing.T) {
	path := cutPath{1.0 / 3, 2.0 / 3, 1.0 / 3}
	tests := []struct {
		name                       string
		line, lines, overlap, want int
	}{
		{"line of the same image", 1, 3, 3, 2},
		{"last line of the first third of a finer image", 3, 12, 6, 2},
		{"first line of the second third of a finer image", 4, 12, 6, 4},
		{"last line of a finer image", 11, 12, 6, 2},
		{"second line of a coarser image", 1, 2, 3, 2},
		{"band of 4 pixels rounded down", 0, 3, 4, 1},
		{"band of 4 pixels rounded up", 1, 3, 4, 3},
	}
	for _, test := range tests {
		if cut := path.cutAt(test.line, test.lines, test.overlap); cut != test.want {
			t.Errorf("%s: cut = %d; want %d", test.name, cut, test.want)
		}
	}
}
