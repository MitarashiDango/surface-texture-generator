package road

import (
	"slices"

	"github.com/MitarashiDango/surface-texture-generator/internal/srgb"
	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
)

const (
	noiseOfBlotches = iota
	noiseOfStreaks
	noiseOfOil
	noiseOfFirstLaneWander
)

const (
	blotchShare = 0.6
	streakShare = 0.4

	oilDeviationMeters = 0.26
	oilCoverage        = 0.55
	oilCoverageSpread  = 0.6
	oilOpacity         = 0.16
	oilSmoothnessBoost = 0.08
	oilExposureLoss    = 0.35
)

var (
	blotchCellMeters = surface.SizeUV{U: 0.5, V: 3.0}
	streakCellMeters = surface.SizeUV{U: 0.06, V: 2.5}
	oilCellMeters    = surface.SizeUV{U: 0.45, V: 2.5}

	oilColor = srgb.Color{R: 0x0E, G: 0x0C, B: 0x0A}.RGB()
)

type traffic struct {
	grid                     surface.Grid
	tracks                   []tireTrack
	hasUnevenTracks          bool
	blotchNoise, streakNoise surface.SmoothNoise
	oilOfColumns             []float64
	oilNoise                 surface.SmoothNoise
	changeOfColumns          []groundChange
}

func newTraffic(config Config, layout Layout, grid surface.Grid, tracks []tireTrack) *traffic {
	noise := func(index int, cellMeters surface.SizeUV) surface.SmoothNoise {
		return surface.NewSmoothNoise(config.Seed, index, cellMeters, grid.SizeV)
	}
	t := &traffic{
		grid:            grid,
		tracks:          tracks,
		hasUnevenTracks: slices.ContainsFunc(tracks, func(track tireTrack) bool { return track.look.Unevenness > 0 }),
		blotchNoise:     noise(noiseOfBlotches, blotchCellMeters),
		streakNoise:     noise(noiseOfStreaks, streakCellMeters),
		oilOfColumns:    oilOfColumns(config, layout, grid),
		oilNoise:        noise(noiseOfOil, oilCellMeters),
	}
	if !t.variesAlongV() {
		t.changeOfColumns = make([]groundChange, grid.Width)
		for x := range t.changeOfColumns {
			t.changeOfColumns[x] = t.calculateChange(x, 0)
		}
	}
	return t
}

func oilOfColumns(config Config, layout Layout, grid surface.Grid) []float64 {
	if config.Weathering.OilStain == 0 {
		return nil
	}
	oil := make([]float64, grid.Width)
	for _, lane := range layout.Lanes {
		band := gaussianBand{centerMeters: lane.center(), deviationMeters: oilDeviationMeters}
		for x, density := range band.meanDensityOfColumns(grid) {
			oil[x] += config.Weathering.OilStain * density
		}
	}
	return oil
}

func (t *traffic) variesAlongV() bool {
	return t.hasUnevenTracks || t.oilOfColumns != nil ||
		slices.ContainsFunc(t.tracks, func(track tireTrack) bool { return track.shiftMetersOfRows != nil })
}

func (t *traffic) changesExposure() bool {
	return t.oilOfColumns != nil ||
		slices.ContainsFunc(t.tracks, func(track tireTrack) bool { return track.look.ExposureBoost > 0 })
}

type groundChange struct {
	stain           stain
	smoothnessBoost float64
	flattening      float64
	rutMillimeters  float64
	exposure        float64
}

func (t *traffic) changeAt(x, y int) groundChange {
	if t.changeOfColumns != nil {
		return t.changeOfColumns[x]
	}
	return t.calculateChange(x, y)
}

func (t *traffic) calculateChange(x, y int) groundChange {
	u, v := columnSpan(t.grid, x).center(), (float64(y)+0.5)*t.grid.PixelV()

	noise := 0.0
	if t.hasUnevenTracks {
		noise = blotchShare*t.blotchNoise.At(u, v) + streakShare*t.streakNoise.At(u, v)
	}

	var change groundChange
	var colors weightedColors
	for i := range t.tracks {
		track := &t.tracks[i]
		strength := track.strengthAt(t.grid, x, y)
		unevenStrength := strength * (1 + track.look.Unevenness*noise)
		colors.add(track.color, unevenStrength*track.look.Opacity)
		change.smoothnessBoost += unevenStrength * track.look.SmoothnessBoost
		change.flattening += unevenStrength * track.look.Flattening
		change.exposure += unevenStrength * track.look.ExposureBoost
		change.rutMillimeters += strength * track.look.RutDepthMillimeters
	}
	if t.oilOfColumns != nil {
		coverage := min(max(oilCoverage+oilCoverageSpread*t.oilNoise.At(u, v), 0), 1)
		oil := min(t.oilOfColumns[x]*coverage, 1)
		colors.add(oilColor, oil*oilOpacity)
		change.smoothnessBoost += oil * oilSmoothnessBoost
		change.exposure -= oil * oilExposureLoss
	}
	change.stain = colors.stain()
	change.flattening = min(change.flattening, 1)
	return change
}

type weightedColors struct {
	weight, red, green, blue float64
}

func (c *weightedColors) add(color srgb.RGB, weight float64) {
	c.weight += weight
	c.red += weight * float64(color.R)
	c.green += weight * float64(color.G)
	c.blue += weight * float64(color.B)
}

func (c weightedColors) stain() stain {
	if c.weight == 0 {
		return stain{}
	}
	return stain{
		blend: float32(min(c.weight, 1)),
		color: srgb.RGB{R: float32(c.red / c.weight), G: float32(c.green / c.weight), B: float32(c.blue / c.weight)},
	}
}

type stain struct {
	blend float32
	color srgb.RGB
}

func (s stain) darken(color srgb.RGB) srgb.RGB {
	if s.blend == 0 {
		return color
	}
	return color.Lerp(s.color, s.blend)
}
