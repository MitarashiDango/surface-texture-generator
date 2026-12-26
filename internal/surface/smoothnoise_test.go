package surface_test

import (
	"math"
	"slices"
	"testing"

	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
)

var halfMeterByThreeMeterCells = surface.SizeUV{U: 0.5, V: 3}

func smoothNoiseEveryTenCentimeters(seed int32, index int, startV, tileLengthMeters float64) []float64 {
	noise := surface.NewSmoothNoise(seed, index, halfMeterByThreeMeterCells, tileLengthMeters)
	var values []float64
	for row := range 100 {
		for col := range 100 {
			values = append(values, noise.At(float64(col)*0.1, startV+float64(row)*0.1))
		}
	}
	return values
}

func largestDistance(a, b []float64) float64 {
	largest := 0.0
	for i := range a {
		largest = max(largest, math.Abs(a[i]-b[i]))
	}
	return largest
}

func TestSmoothNoiseSpreadsBetweenMinusOneAndOne(t *testing.T) {
	values := smoothNoiseEveryTenCentimeters(seed, 0, 0, 10)

	lowest, highest := slices.Min(values), slices.Max(values)
	if lowest < -1 || lowest > -0.9 || highest > 1 || highest < 0.9 {
		t.Errorf("the noise ranges from %v to %v; want nearly -1 to 1", lowest, highest)
	}
}

func TestSmoothNoiseRepeatsAtTheTileLength(t *testing.T) {
	tests := []struct {
		name             string
		tileLengthMeters float64
	}{
		{"tile length that the cells divide", 9},
		{"tile length that the cells do not divide", 10},
		{"tile shorter than half a cell", 1},
	}
	for _, test := range tests {
		firstTile := smoothNoiseEveryTenCentimeters(seed, 0, 0, test.tileLengthMeters)
		secondTile := smoothNoiseEveryTenCentimeters(seed, 0, test.tileLengthMeters, test.tileLengthMeters)

		if distance := largestDistance(firstTile, secondTile); distance > 1e-9 {
			t.Errorf("%s: the noise differs by up to %v from the noise one tile further", test.name, distance)
		}
	}
}

func TestSmoothNoiseChangesGraduallyAlongV(t *testing.T) {
	const pointsPerRow = 100
	values := smoothNoiseEveryTenCentimeters(seed, 0, 0, 9)

	steepest := largestDistance(values[pointsPerRow:], values[:len(values)-pointsPerRow])

	const steepestBetweenOppositeExtremes = 0.125
	if steepest < 0.5*steepestBetweenOppositeExtremes || steepest > steepestBetweenOppositeExtremes {
		t.Errorf("the noise of 3 m cells changes by up to %v within 10 cm; want %v to %v", steepest, 0.5*steepestBetweenOppositeExtremes, steepestBetweenOppositeExtremes)
	}
}

func TestSmoothNoiseIsDeterminedByTheSeedAndTheIndex(t *testing.T) {
	first := smoothNoiseEveryTenCentimeters(1, 0, 0, 10)
	tests := []struct {
		name     string
		seed     int32
		index    int
		wantSame bool
	}{
		{"same seed and index", 1, 0, true},
		{"different index", 1, 1, false},
		{"different seed", 2, 0, false},
	}
	for _, test := range tests {
		second := smoothNoiseEveryTenCentimeters(test.seed, test.index, 0, 10)

		if same := slices.Equal(first, second); same != test.wantSame {
			t.Errorf("%s: the noise is the same: %v; want %v", test.name, same, test.wantSame)
		}
	}
}
