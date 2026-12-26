package road

import (
	"math"

	"github.com/MitarashiDango/surface-texture-generator/internal/srgb"
	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
)

const tireTrackWidthInDeviations = 6

// wanderCellMeters - 蛇行のノイズは u = 0 でのみ評価するため、U の値は結果に影響しない。0 にすると評価時に 0/0 になるため、正の値とする。
var wanderCellMeters = surface.SizeUV{U: 1, V: 3.3}

type gaussianBand struct {
	centerMeters    float64
	deviationMeters float64
}

func (b gaussianBand) meanDensity(span Span) float64 {
	scale := b.deviationMeters * math.Sqrt2
	area := b.deviationMeters * math.Sqrt(math.Pi/2) *
		(math.Erf((span.EndMeters-b.centerMeters)/scale) - math.Erf((span.StartMeters-b.centerMeters)/scale))
	return area / (span.EndMeters - span.StartMeters)
}

func (b gaussianBand) meanDensityOfColumns(grid surface.Grid) []float64 {
	densities := make([]float64, grid.Width)
	for x := range densities {
		densities[x] = b.meanDensity(columnSpan(grid, x))
	}
	return densities
}

func columnSpan(grid surface.Grid, x int) Span {
	return Span{StartMeters: float64(x) * grid.PixelU(), EndMeters: float64(x+1) * grid.PixelU()}
}

type tireTrack struct {
	band              gaussianBand
	strength          float64
	look              TireTrack
	color             srgb.RGB
	densityOfColumns  []float64
	shiftMetersOfRows []float64
}

func tireTracks(config Config, layout Layout, grid surface.Grid) []tireTrack {
	var tracks []tireTrack
	for i, lane := range config.Lanes {
		strength := min(config.Weathering.TireTrackWear+lane.TireTrackWearBoost, 1)
		if strength <= 0 {
			continue
		}
		look := config.Weathering.TireTrack
		if lane.TireTrack != nil {
			look = *lane.TireTrack
		}
		var shiftMetersOfRows []float64
		if look.WanderMeters > 0 {
			shiftMetersOfRows = wanderOfLane(i, look.WanderMeters, config.Seed, grid)
		}
		laneCenter := layout.Lanes[i].center()
		for _, side := range []float64{-1, 1} {
			band := gaussianBand{
				centerMeters:    laneCenter + side*look.SpacingMeters/2,
				deviationMeters: look.WidthMeters / tireTrackWidthInDeviations,
			}
			tracks = append(tracks, tireTrack{
				band:              band,
				strength:          strength,
				look:              look,
				color:             look.Color.RGB(),
				densityOfColumns:  band.meanDensityOfColumns(grid),
				shiftMetersOfRows: shiftMetersOfRows,
			})
		}
	}
	return tracks
}

func wanderOfLane(lane int, largestShiftMeters float64, seed int32, grid surface.Grid) []float64 {
	noise := surface.NewSmoothNoise(seed, noiseOfFirstLaneWander+lane, wanderCellMeters, grid.SizeV)
	shifts := make([]float64, grid.Height)
	for y := range shifts {
		shifts[y] = largestShiftMeters * noise.At(0, (float64(y)+0.5)*grid.PixelV())
	}
	return shifts
}

func (t *tireTrack) strengthAt(grid surface.Grid, x, y int) float64 {
	if t.shiftMetersOfRows == nil {
		return t.strength * t.densityOfColumns[x]
	}
	wandering := t.band
	wandering.centerMeters += t.shiftMetersOfRows[y]
	return t.strength * wandering.meanDensity(columnSpan(grid, x))
}

func strengthWithoutWander(tracks []tireTrack, x int) float64 {
	strength := 0.0
	for _, track := range tracks {
		strength += track.strength * track.densityOfColumns[x]
	}
	return min(strength, 1)
}
