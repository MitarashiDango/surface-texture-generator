package road

import (
	"slices"

	"github.com/MitarashiDango/surface-texture-generator/internal/imageio"
	"github.com/MitarashiDango/surface-texture-generator/internal/srgb"
	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
)

const shoulderTintBlueRatio = 0.7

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

func untinted(color srgb.RGB) srgb.RGB {
	return color
}

type segment struct {
	share  float32
	tint   func(srgb.RGB) srgb.RGB
	layers []layer
}

type column struct {
	segments []segment
	painted  bool
}

type crossSection struct {
	areas                         []tintedArea
	strokes                       []paintedStroke
	tireTracks                    []tireTrack
	paintWearPerTireTrackStrength float64
}

func newCrossSection(config Config, layout Layout, grid surface.Grid, tracks []tireTrack) (crossSection, *imageio.LoadFailure) {
	strokes, failure := paintedStrokes(config, layout, grid)
	if failure != nil {
		return crossSection{}, failure
	}
	return crossSection{
		areas:                         tintedAreas(config, layout),
		strokes:                       strokes,
		tireTracks:                    tracks,
		paintWearPerTireTrackStrength: config.Weathering.TireTrackMarkingWearStrength,
	}, nil
}

func (c crossSection) boundaries() []float64 {
	var boundaries []float64
	for _, area := range c.areas {
		boundaries = append(boundaries, area.span.StartMeters, area.span.EndMeters)
	}
	for _, stroke := range c.strokes {
		boundaries = append(boundaries,
			stroke.span.StartMeters, stroke.span.StartMeters+stroke.edgeMeters,
			stroke.span.EndMeters-stroke.edgeMeters, stroke.span.EndMeters)
	}
	slices.Sort(boundaries)
	return boundaries
}

func (c crossSection) columns(grid surface.Grid) []column {
	boundaries := c.boundaries()
	pixelU := grid.PixelU()
	columns := make([]column, grid.Width)
	for x := range columns {
		start, end := float64(x)*pixelU, float64(x+1)*pixelU
		tireTrackStrength := strengthWithoutWander(c.tireTracks, x)

		from := start
		for _, to := range append(boundariesInside(boundaries, start, end), end) {
			layers := c.layersBetween(from, to, tireTrackStrength)
			columns[x].segments = append(columns[x].segments, segment{
				share:  float32((to - from) / pixelU),
				tint:   c.tintAt((from + to) / 2),
				layers: layers,
			})
			columns[x].painted = columns[x].painted || len(layers) > 0
			from = to
		}
	}
	return columns
}

func boundariesInside(sorted []float64, start, end float64) []float64 {
	var inside []float64
	previous := start
	for _, boundary := range sorted {
		if boundary-previous > floatingPointErrorMargin && end-boundary > floatingPointErrorMargin {
			inside = append(inside, boundary)
			previous = boundary
		}
	}
	return inside
}

func (c crossSection) tintAt(meters float64) func(srgb.RGB) srgb.RGB {
	for _, area := range c.areas {
		if area.span.StartMeters < meters && meters < area.span.EndMeters {
			return area.tint
		}
	}
	return untinted
}

func (c crossSection) layersBetween(startMeters, endMeters, tireTrackStrength float64) []layer {
	middle := (startMeters + endMeters) / 2
	var layers []layer
	for i := range c.strokes {
		stroke := &c.strokes[i]
		if stroke.span.StartMeters < middle && middle < stroke.span.EndMeters {
			covering := layer{
				stroke:          stroke,
				onEdgeAlongU:    stroke.onEdgeAlongU(middle),
				wearWithoutMask: float32(stroke.wear + tireTrackStrength*c.paintWearPerTireTrackStrength),
			}
			if stroke.wearMask != nil {
				covering.maskedWearOfRows = stroke.wearMask.wearOfRowsBetween(startMeters, endMeters)
			}
			layers = append(layers, covering)
		}
	}
	return layers
}
