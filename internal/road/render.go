package road

import (
	"github.com/MitarashiDango/surface-texture-generator/internal/imageio"
	"github.com/MitarashiDango/surface-texture-generator/internal/parallel"
	"github.com/MitarashiDango/surface-texture-generator/internal/srgb"
	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
)

func Render(config Config, layout Layout, widthPixels, heightPixels int) (surface.Channels, *imageio.LoadFailure) {
	grid := surface.Grid{
		Width:  widthPixels,
		Height: heightPixels,
		SizeU:  layout.RoadWidthMeters,
		SizeV:  config.TileLengthMeters,
	}
	tracks := tireTracks(config, layout, grid)
	traffic := newTraffic(config, layout, grid, tracks)
	var exposureChange surface.ExposureChange
	if traffic.changesExposure() {
		exposureChange = func(x, y int) float64 { return traffic.changeAt(x, y).exposure }
	}
	channels, failure := surface.GenerateBaseWithExposureChange(surfaceFittedToTile(config), config.Seed, grid, exposureChange)
	if failure != nil {
		return surface.Channels{}, failure
	}
	section, failure := newCrossSection(config, layout, grid, tracks)
	if failure != nil {
		return surface.Channels{}, failure
	}
	var grainNoise []float32
	if len(section.strokes) > 0 {
		grainNoise = surface.UniformGrainNoise(config.Seed, grid)
	}
	columns := section.columns(grid)
	undulation := undulationOfGround(config, grid)
	peeling := newPeeling(config, grid, channels.HeightMillimeters)
	leveling := newLeveling(config.Weathering, channels.HeightMillimeters)
	water := newWater(config.Weathering, channels.HeightMillimeters)
	cracks := newCracks(config, grid)
	profile := config.Surface.Grooving.Profile(grid, config.Seed)
	parallel.Rows(grid.Height, func(y int) {
		for x, column := range columns {
			i := y*grid.Width + x
			change := traffic.changeAt(x, y)
			pixel := pixelContext{
				row:               y,
				stain:             change.stain,
				surfaceSmoothness: min(channels.Smoothness[i]+float32(change.smoothnessBoost), 1),
			}
			if grainNoise != nil {
				pixel.grainNoise = grainNoise[i]
			}
			surfaceMillimeters := channels.HeightMillimeters[i]
			if peeling != nil && column.painted {
				pixel.peeling = peeling.at(x, y, surfaceMillimeters)
			}
			groundWithTireTracksAndUndulation := func(heightMillimeters float32) float32 {
				groundMillimeters := heightMillimeters*float32(1-change.flattening) - float32(change.rutMillimeters)
				if undulation != nil {
					groundMillimeters += undulation[i]
				}
				return groundMillimeters
			}
			groundMillimeters := groundWithTireTracksAndUndulation(surfaceMillimeters)
			var groove surface.Groove
			if config.Surface.Grooving != nil {
				groove = profile.At(x, y)
			}
			if water != nil {
				pixel.dampness = water.dampnessAt(groundMillimeters-groove.DepthMillimeters, water.wetness)
			}
			covered := column.cover(channels.Color[i], pixel)
			channels.Color[i] = covered.color
			channels.Smoothness[i] = covered.smoothness
			channels.AO[i] += (1 - channels.AO[i]) * float32(change.flattening)
			if leveling != nil {
				leveledMillimeters, leveledAO := leveling.level(surfaceMillimeters, channels.AO[i], covered.paintCoverage)
				groundMillimeters = groundWithTireTracksAndUndulation(leveledMillimeters)
				channels.AO[i] = leveledAO
			}
			if config.Surface.Grooving != nil {
				remaining := 1 - float32(config.Weathering.PaintLeveling)*covered.paintCoverage
				groundMillimeters -= groove.DepthMillimeters * remaining
				channels.AO[i] *= 1 - groove.Occlusion*remaining
			}
			channels.HeightMillimeters[i] = groundMillimeters + covered.paintMillimeters
			if cracks != nil {
				cracks.carve(channels, i)
			}
			if water != nil {
				water.wet(channels, i)
			}
		}
	})

	return channels, nil
}

func surfaceFittedToTile(config Config) surface.Config {
	fitted := config.Surface
	if fitted.UsesImage() {
		fitted.ImageSizeMeters.V, _ = surface.FitToTile(fitted.ImageSizeMeters.V, config.TileLengthMeters)
	}
	return fitted
}

func (c column) cover(surfaceColor srgb.RGB, pixel pixelContext) sample {
	if len(c.segments) == 1 {
		return c.segments[0].cover(surfaceColor, pixel)
	}
	var color srgb.LinearRGB
	var smoothness, paintMillimeters, paintCoverage float32
	for _, segment := range c.segments {
		covered := segment.cover(surfaceColor, pixel)
		color = color.Add(covered.color.Linear().Scale(segment.share))
		smoothness += covered.smoothness * segment.share
		paintMillimeters += covered.paintMillimeters * segment.share
		paintCoverage += covered.paintCoverage * segment.share
	}
	return sample{color: color.SRGB(), smoothness: smoothness, paintMillimeters: paintMillimeters, paintCoverage: paintCoverage}
}

func (s segment) cover(surfaceColor srgb.RGB, pixel pixelContext) sample {
	covered := sample{
		color:      dampened(pixel.stain.darken(s.tint(surfaceColor)), pixel.dampness),
		smoothness: pixel.surfaceSmoothness,
	}
	for _, layer := range s.layers {
		covered = layer.over(covered, pixel)
	}
	return covered
}
