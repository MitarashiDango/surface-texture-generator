package surface_test

import (
	"math"
	"slices"
	"testing"

	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
)

const peelingNoisePointsPerRow = 300

func peelingNoiseOfOneMeterCells(seed int32, index int, startV, tileLengthMeters float64) []float64 {
	const metersBetweenPoints = 0.137
	noise := surface.NewPeelingNoise(seed, index, surface.SizeUV{U: 1, V: 1}, tileLengthMeters)
	var values []float64
	for row := range peelingNoisePointsPerRow {
		for col := range peelingNoisePointsPerRow {
			values = append(values, noise.At(float64(col)*metersBetweenPoints, startV+float64(row)*metersBetweenPoints))
		}
	}
	return values
}

func shareOfSlopesCloserToAnAxisThanToADiagonal(values []float64, pointsPerRow int) float64 {
	const eighthOfAHalfTurn = math.Pi / 8
	slopes, closerToAnAxis := 0, 0
	for i := range len(values) - pointsPerRow {
		if i%pointsPerRow == pointsPerRow-1 {
			continue
		}
		alongU, alongV := math.Abs(values[i+1]-values[i]), math.Abs(values[i+pointsPerRow]-values[i])
		slopes++
		if math.Atan2(min(alongU, alongV), max(alongU, alongV)) < eighthOfAHalfTurn {
			closerToAnAxis++
		}
	}
	return float64(closerToAnAxis) / float64(slopes)
}

func meanAndDeviationOf(values []float64) (mean, deviation float64) {
	for _, value := range values {
		mean += value / float64(len(values))
	}
	for _, value := range values {
		deviation += (value - mean) * (value - mean) / float64(len(values))
	}
	return mean, math.Sqrt(deviation)
}

func TestSlopesOfThePeelingNoiseDoNotFollowTheAxes(t *testing.T) {
	values := peelingNoiseOfOneMeterCells(seed, 0, 0, 40)

	if share := shareOfSlopesCloserToAnAxisThanToADiagonal(values, peelingNoisePointsPerRow); share < 0.42 || share > 0.5 {
		t.Errorf("%v of the slopes are closer to an axis than to a diagonal; want 0.42 to 0.5", share)
	}
}

func TestPeelingNoiseSpreadsAroundZero(t *testing.T) {
	mean, deviation := meanAndDeviationOf(peelingNoiseOfOneMeterCells(seed, 0, 0, 40))

	if mean < -0.02 || mean > 0.02 {
		t.Errorf("the mean of the noise is %v; want about 0", mean)
	}
	if deviation < 0.205 || deviation > 0.225 {
		t.Errorf("the standard deviation of the noise is %v; want about 0.215", deviation)
	}
}

func TestPeelingNoiseRepeatsAtTheTileLength(t *testing.T) {
	tests := []struct {
		name             string
		tileLengthMeters float64
	}{
		{"tile length that the cells divide", 9},
		{"tile length that the cells do not divide", 9.4},
		{"tile shorter than half a cell", 0.4},
	}
	for _, test := range tests {
		firstTile := peelingNoiseOfOneMeterCells(seed, 0, 0, test.tileLengthMeters)
		secondTile := peelingNoiseOfOneMeterCells(seed, 0, test.tileLengthMeters, test.tileLengthMeters)

		if distance := largestDistance(firstTile, secondTile); distance > 1e-9 {
			t.Errorf("%s: the noise differs by up to %v from the noise one tile further", test.name, distance)
		}
	}
}

func TestPeelingNoiseChangesGraduallyWithinCellsOfTheGivenSize(t *testing.T) {
	const points = 20000
	noise := surface.NewPeelingNoise(seed, 0, halfMeterByThreeMeterCells, 600)
	tests := []struct {
		name                       string
		startU, startV             float64
		hundredthOfU, hundredthOfV float64
	}{
		{"across the road", 0, 1, 0.005, 0},
		{"along the road", 0.2, 0, 0, 0.03},
	}
	for _, test := range tests {
		var values []float64
		for i := range points {
			values = append(values, noise.At(test.startU+float64(i)*test.hundredthOfU, test.startV+float64(i)*test.hundredthOfV))
		}

		if steepest := largestDistance(values[1:], values[:points-1]); steepest < 0.012 || steepest > 0.025 {
			t.Errorf("%s: the noise changes by up to %v within a hundredth of a cell; want 0.012 to 0.025", test.name, steepest)
		}
	}
}

func TestPeelingNoiseIsDeterminedByTheSeedAndTheIndex(t *testing.T) {
	first := peelingNoiseOfOneMeterCells(1, 0, 0, 10)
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
		second := peelingNoiseOfOneMeterCells(test.seed, test.index, 0, 10)

		if same := slices.Equal(first, second); same != test.wantSame {
			t.Errorf("%s: the noise is the same: %v; want %v", test.name, same, test.wantSame)
		}
	}
}
