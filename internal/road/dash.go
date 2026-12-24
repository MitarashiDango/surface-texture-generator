package road

import (
	"math"

	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
)

type dashPattern struct {
	periodMeters float64
	lengthMeters float64
	offsetMeters float64
}

func (p dashPattern) shortenedAtBothEnds(meters float64) dashPattern {
	return dashPattern{
		periodMeters: p.periodMeters,
		lengthMeters: max(p.lengthMeters-2*meters, 0),
		offsetMeters: p.offsetMeters + meters,
	}
}

func (p dashPattern) coveredMeters(fromMeters, toMeters float64) float64 {
	return p.coveredMetersUpTo(toMeters) - p.coveredMetersUpTo(fromMeters)
}

func (p dashPattern) coveredMetersUpTo(meters float64) float64 {
	fromFirstDash := meters - p.offsetMeters
	periods := math.Floor(fromFirstDash / p.periodMeters)
	intoPeriod := fromFirstDash - periods*p.periodMeters
	return periods*p.lengthMeters + min(intoPeriod, p.lengthMeters)
}

type rowCoverage struct {
	total    float32
	interior float32
}

func rowsOfSolidStroke(grid surface.Grid) []rowCoverage {
	coverage := make([]rowCoverage, grid.Height)
	for y := range coverage {
		coverage[y] = rowCoverage{total: 1, interior: 1}
	}
	return coverage
}

func (p dashPattern) rows(grid surface.Grid, edgeMeters float64) []rowCoverage {
	coverage := make([]rowCoverage, grid.Height)
	pixelV := grid.PixelV()
	interior := p.shortenedAtBothEnds(edgeMeters)
	for y := range coverage {
		from, to := float64(y)*pixelV, float64(y+1)*pixelV
		coverage[y] = rowCoverage{
			total:    float32(p.coveredMeters(from, to) / pixelV),
			interior: float32(interior.coveredMeters(from, to) / pixelV),
		}
	}
	return coverage
}
