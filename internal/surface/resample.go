package surface

import (
	"math"

	"github.com/MitarashiDango/surface-texture-generator/internal/parallel"
)

const MaxAreaSquareMeters = 2000

type Grid struct {
	Width, Height int
	SizeU, SizeV  float64
}

func (g Grid) PixelU() float64 {
	return g.SizeU / float64(g.Width)
}

func (g Grid) PixelV() float64 {
	return g.SizeV / float64(g.Height)
}

type grainLattice struct {
	cols, rows int
	cellV      float64
}

func newGrainLattice(grid Grid) grainLattice {
	rows := max(1, int(math.Round(grid.SizeV/grainMeters)))
	return grainLattice{
		cols:  int(math.Ceil(grid.SizeU / grainMeters)),
		rows:  rows,
		cellV: grid.SizeV / float64(rows),
	}
}

type tap struct {
	cell   int
	weight float32
}

func (l grainLattice) averageOverPixels(values []float32, grid Grid) []float32 {
	tapsU := pixelAverageTaps(grid.Width, grid.PixelU()/grainMeters, func(cell int) int { return min(max(cell, 0), l.cols-1) })
	tapsV := pixelAverageTaps(grid.Height, grid.PixelV()/l.cellV, func(cell int) int { return wrap(cell, l.rows) })

	averagedAlongU := make([]float32, l.rows*grid.Width)
	parallel.Rows(l.rows, func(row int) {
		source := values[row*l.cols:][:l.cols]
		for x, taps := range tapsU {
			var sum float32
			for _, tap := range taps {
				sum += source[tap.cell] * tap.weight
			}
			averagedAlongU[row*grid.Width+x] = sum
		}
	})

	averaged := make([]float32, grid.Width*grid.Height)
	parallel.Rows(grid.Height, func(y int) {
		target := averaged[y*grid.Width:][:grid.Width]
		for _, tap := range tapsV[y] {
			for x, value := range averagedAlongU[tap.cell*grid.Width:][:grid.Width] {
				target[x] += value * tap.weight
			}
		}
	})
	return averaged
}

func pixelAverageTaps(pixels int, cellsPerPixel float64, cellAt func(cell int) int) [][]tap {
	const centerOfFirstCell = 0.5
	taps := make([][]tap, pixels)
	for pixel := range taps {
		start := float64(pixel)*cellsPerPixel - centerOfFirstCell
		end := float64(pixel+1)*cellsPerPixel - centerOfFirstCell
		for cell := int(math.Floor(start)); cell <= int(math.Ceil(end)); cell++ {
			center := float64(cell)
			weight := (integralOfInterpolationWeight(end-center) - integralOfInterpolationWeight(start-center)) / (end - start)
			taps[pixel] = append(taps[pixel], tap{cell: cellAt(cell), weight: float32(weight)})
		}
	}
	return taps
}

func integralOfInterpolationWeight(offsetCells float64) float64 {
	switch {
	case offsetCells <= -1:
		return 0
	case offsetCells <= 0:
		return (offsetCells + 1) * (offsetCells + 1) / 2
	case offsetCells < 1:
		return 1 - (1-offsetCells)*(1-offsetCells)/2
	}
	return 1
}
