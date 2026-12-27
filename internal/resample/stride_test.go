package resample_test

import (
	"testing"

	"github.com/MitarashiDango/surface-texture-generator/internal/resample"
)

func TestStrideForRankingIsTheShortestThatPassesThroughEveryColumnWithAtMost65536Samples(t *testing.T) {
	tests := []struct {
		name          string
		width, height int
		want          int
	}{
		{"as many pixels as samples", 256, 256, 1},
		{"one pixel more than samples", 1, 65537, 2},
		{"23 pixels per sample share no divisor with the width", 1000, 1500, 23},
		{"16 pixels per sample divide the width", 1024, 1024, 17},
		{"9 and 10 pixels per sample share a divisor with the width", 768, 700, 11},
	}
	for _, test := range tests {
		if got := resample.StrideForRanking(test.width, test.height); got != test.want {
			t.Errorf("%s: the stride is %d; want %d", test.name, got, test.want)
		}
	}
}
