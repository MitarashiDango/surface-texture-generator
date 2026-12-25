package road

import (
	"github.com/MitarashiDango/surface-texture-generator/internal/imageio"
	"github.com/MitarashiDango/surface-texture-generator/internal/parallel"
	"github.com/MitarashiDango/surface-texture-generator/internal/srgb"
	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
)

const wetSmoothnessGain = 0.65

func Render(config Config, layout Layout, widthPixels, heightPixels int) (surface.Channels, *imageio.LoadFailure) {
	grid := surface.Grid{
		Width:  widthPixels,
		Height: heightPixels,
		SizeU:  layout.RoadWidthMeters,
		SizeV:  config.TileLengthMeters,
	}
	channels, failure := surface.Generate(surfaceFittedToTile(config), config.Seed, grid)
	if failure != nil {
		return surface.Channels{}, failure
	}
	section, failure := newCrossSection(config, layout, grid)
	if failure != nil {
		return surface.Channels{}, failure
	}
	var grainNoise []float32
	if len(section.strokes) > 0 {
		grainNoise = surface.UniformGrainNoise(config.Seed, grid)
	}
	columns := section.columns(grid)
	parallel.Rows(grid.Height, func(y int) {
		for x, column := range columns {
			i := y*grid.Width + x
			pixel := pixelContext{row: y, surfaceSmoothness: channels.Smoothness[i]}
			if grainNoise != nil {
				pixel.grainNoise = grainNoise[i]
			}
			covered := column.cover(channels.Color[i], pixel)
			channels.Color[i] = covered.color
			channels.Smoothness[i] = covered.smoothness
			channels.HeightMillimeters[i] += covered.paintMillimeters
		}
	})

	if config.Weathering.WetSurface {
		for i, smoothness := range channels.Smoothness {
			channels.Smoothness[i] = smoothness + (1-smoothness)*wetSmoothnessGain
		}
	}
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
		return c.segments[0].cover(surfaceColor, c.tireTracks, pixel)
	}
	var color srgb.LinearRGB
	var smoothness, paintMillimeters float32
	for _, segment := range c.segments {
		covered := segment.cover(surfaceColor, c.tireTracks, pixel)
		color = color.Add(covered.color.Linear().Scale(segment.share))
		smoothness += covered.smoothness * segment.share
		paintMillimeters += covered.paintMillimeters * segment.share
	}
	return sample{color: color.SRGB(), smoothness: smoothness, paintMillimeters: paintMillimeters}
}

func (s segment) cover(surfaceColor srgb.RGB, tireTracks tireTrackEffect, pixel pixelContext) sample {
	covered := sample{color: tireTracks.darken(s.tint(surfaceColor)), smoothness: pixel.surfaceSmoothness}
	for _, layer := range s.layers {
		covered = layer.over(covered, pixel)
	}
	return covered
}
