package surface

import (
	"math"

	"github.com/MitarashiDango/surface-texture-generator/internal/resample"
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

func (l grainLattice) averageOverPixels(values []float32, grid Grid) []float32 {
	tapsU := resample.LatticeTaps(grid.Width, grid.PixelU()/grainMeters, func(cell int) int { return resample.Clamp(cell, l.cols) })
	tapsV := resample.LatticeTaps(grid.Height, grid.PixelV()/l.cellV, func(cell int) int { return resample.Wrap(cell, l.rows) })
	return resample.Rows(values, l.cols, tapsU, tapsV)
}
