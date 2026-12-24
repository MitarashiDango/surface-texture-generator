package road

import (
	"errors"

	"github.com/MitarashiDango/surface-texture-generator/internal/parallel"
	"github.com/MitarashiDango/surface-texture-generator/internal/srgb"
	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
)

const shoulderTintBlueRatio = 0.7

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
	tintAreas(channels.Color, grid, tintedAreas(config, layout))
	return channels, nil
}

func checkImplemented(config Config) error {
	for _, line := range config.Lines {
		for _, stroke := range line.Strokes {
			if stroke.Drawn() {
				return errors.New("lane lines are not implemented yet")
			}
		}
	}
	for _, lane := range config.Lanes {
		if config.Weathering.TireTrackWear+lane.TireTrackWearBoost > 0 {
			return errors.New("tire tracks are not implemented yet")
		}
	}
	if config.Weathering.WetSurface {
		return errors.New("wet surfaces are not implemented yet")
	}
	return nil
}

type tintedArea struct {
	span Span
	tint func(srgb.RGB) srgb.RGB
}

func tintedAreas(config Config, layout Layout) []tintedArea {
	areas := []tintedArea{
		{layout.LeftShoulder, shoulderTint(config.LeftShoulder)},
		{layout.RightShoulder, shoulderTint(config.RightShoulder)},
	}
	for i, lane := range config.Lanes {
		if lane.SurfaceTint != nil {
			target, strength := lane.SurfaceTint.Color.RGB(), float32(lane.SurfaceTint.Strength)
			areas = append(areas, tintedArea{layout.Lanes[i], func(color srgb.RGB) srgb.RGB {
				return color.Lerp(target, strength)
			}})
		}
	}
	return areas
}

func shoulderTint(shoulder Shoulder) func(srgb.RGB) srgb.RGB {
	tint := float32(shoulder.Tint)
	offset := srgb.RGB{R: tint, G: tint, B: tint * shoulderTintBlueRatio}
	return func(color srgb.RGB) srgb.RGB {
		return color.Add(offset)
	}
}

type coveringTint struct {
	ratio float64
	tint  func(srgb.RGB) srgb.RGB
}

func tintAreas(colors []srgb.RGB, grid surface.Grid, areas []tintedArea) {
	tintsOfColumn := make([][]coveringTint, grid.Width)
	pixelU := grid.PixelU()
	for x := range tintsOfColumn {
		start, end := float64(x)*pixelU, float64(x+1)*pixelU
		for _, area := range areas {
			covered := min(area.span.EndMeters, end) - max(area.span.StartMeters, start)
			if covered > floatingPointErrorMargin {
				tintsOfColumn[x] = append(tintsOfColumn[x], coveringTint{covered / pixelU, area.tint})
			}
		}
	}

	parallel.Rows(grid.Height, func(y int) {
		for x, tints := range tintsOfColumn {
			if len(tints) > 0 {
				colors[y*grid.Width+x] = applyTints(colors[y*grid.Width+x], tints)
			}
		}
	})
}

func applyTints(color srgb.RGB, tints []coveringTint) srgb.RGB {
	if len(tints) == 1 && tints[0].ratio >= 1-floatingPointErrorMargin {
		return tints[0].tint(color)
	}
	untinted := 1.0
	var mixed srgb.LinearRGB
	for _, covering := range tints {
		untinted -= covering.ratio
		mixed = mixed.Add(covering.tint(color).Linear().Scale(float32(covering.ratio)))
	}
	return mixed.Add(color.Linear().Scale(float32(untinted))).SRGB()
}
