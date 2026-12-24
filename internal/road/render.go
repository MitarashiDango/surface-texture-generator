package road

import (
	"errors"

	"github.com/MitarashiDango/surface-texture-generator/internal/parallel"
	"github.com/MitarashiDango/surface-texture-generator/internal/srgb"
	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
)

const wetSmoothnessGain = 0.65

func Render(config Config, layout Layout, widthPixels, heightPixels int) (surface.Channels, error) {
	if err := checkImplemented(config); err != nil {
		return surface.Channels{}, err
	}
	grid := surface.Grid{
		Width:  widthPixels,
		Height: heightPixels,
		SizeU:  layout.RoadWidthMeters,
		SizeV:  config.TileLengthMeters,
	}
	channels, err := surface.Generate(config.Surface, config.Seed, grid)
	if err != nil {
		return surface.Channels{}, err
	}

	section := newCrossSection(config, layout, grid)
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

func checkImplemented(config Config) error {
	for _, line := range config.Lines {
		for _, stroke := range line.Strokes {
			if stroke.Drawn() && stroke.WearMask != nil {
				return errors.New("wear masks are not implemented yet")
			}
		}
	}
	return nil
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
