package surface

import (
	"math"
	"testing"
)

func rootMeanSquareDifferenceOfRows(noise []float32, cols, rowA, rowB int) float64 {
	sum := 0.0
	for col := range cols {
		difference := float64(noise[rowA*cols+col]) - float64(noise[rowB*cols+col])
		sum += difference * difference
	}
	return math.Sqrt(sum / float64(cols))
}

func rootMeanSquareDifferenceOfColumns(noise []float32, cols, colA, colB int) float64 {
	rows := len(noise) / cols
	sum := 0.0
	for row := range rows {
		difference := float64(noise[row*cols+colA]) - float64(noise[row*cols+colB])
		sum += difference * difference
	}
	return math.Sqrt(sum / float64(rows))
}

func TestBandNoiseContinuesAcrossTheTileBoundaryAlongV(t *testing.T) {
	const cols, rows = 256, 100
	tests := []struct {
		name       string
		sigmaCells float64
	}{
		{"band blurred on the grain lattice", 4},
		{"band interpolated from a coarser lattice", 12},
	}
	for _, test := range tests {
		noise := bandNoise(newRandomSource(42, streamHeightBands), cellGrid{cols: cols, rows: rows}, test.sigmaCells)

		acrossBoundary := rootMeanSquareDifferenceOfRows(noise, cols, rows-1, 0)
		betweenNeighbors := rootMeanSquareDifferenceOfRows(noise, cols, 0, 1)
		if acrossBoundary == 0 || acrossBoundary > 1.5*betweenNeighbors {
			t.Errorf("%s: the noise changes by %v across the tile boundary, but by %v between neighboring rows", test.name, acrossBoundary, betweenNeighbors)
		}
	}
}

func TestBandNoiseOfATileableGridContinuesAcrossTheTileBoundaryAlongU(t *testing.T) {
	const cols, rows = 100, 256
	tests := []struct {
		name       string
		sigmaCells float64
	}{
		{"band blurred on the grain lattice", 4},
		{"band interpolated from a coarser lattice", 12},
	}
	for _, test := range tests {
		noise := bandNoise(newRandomSource(42, streamHeightBands), cellGrid{cols: cols, rows: rows, tileableU: true}, test.sigmaCells)

		acrossBoundary := rootMeanSquareDifferenceOfColumns(noise, cols, cols-1, 0)
		betweenNeighbors := rootMeanSquareDifferenceOfColumns(noise, cols, 0, 1)
		if acrossBoundary == 0 || acrossBoundary > 1.5*betweenNeighbors {
			t.Errorf("%s: the noise changes by %v across the tile boundary, but by %v between neighboring columns", test.name, acrossBoundary, betweenNeighbors)
		}
	}
}
