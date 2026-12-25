package surface

import (
	"math"

	"github.com/MitarashiDango/surface-texture-generator/internal/resample"
)

type Grid struct {
	Width, Height int
	SizeU, SizeV  float64
	TileableU     bool
}

func (g Grid) PixelU() float64 {
	return g.SizeU / float64(g.Width)
}

func (g Grid) PixelV() float64 {
	return g.SizeV / float64(g.Height)
}

type cellGrid struct {
	cols, rows int
	tileableU  bool
}

type grainLattice struct {
	cellGrid
	cellU, cellV float64
}

func newGrainLattice(grid Grid, grainMillimeters float64) grainLattice {
	grainMeters := grainMillimeters / 1000
	rows := max(1, int(math.Round(grid.SizeV/grainMeters)))
	lattice := grainLattice{
		cellGrid: cellGrid{cols: int(math.Ceil(grid.SizeU / grainMeters)), rows: rows},
		cellU:    grainMeters,
		cellV:    grid.SizeV / float64(rows),
	}
	if grid.TileableU {
		lattice.tileableU = true
		lattice.cols = max(1, int(math.Round(grid.SizeU/grainMeters)))
		lattice.cellU = grid.SizeU / float64(lattice.cols)
	}
	return lattice
}

func (l grainLattice) averageOverPixels(values []float32, grid Grid) []float32 {
	tapsU := resample.LatticeTaps(grid.Width, grid.PixelU()/l.cellU, func(cell int) int {
		if l.tileableU {
			return resample.Wrap(cell, l.cols)
		}
		return resample.Clamp(cell, l.cols)
	})
	tapsV := resample.LatticeTaps(grid.Height, grid.PixelV()/l.cellV, func(cell int) int { return resample.Wrap(cell, l.rows) })
	return resample.Rows(values, l.cols, tapsU, tapsV)
}
