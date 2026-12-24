package road

import (
	"github.com/MitarashiDango/surface-texture-generator/internal/srgb"
	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
)

const (
	paintSmoothness           = 110.0 / 255
	fadeTowardGrayPerLineFade = 0.4
	maxDarkeningPerWear       = 0.5
)

var fadedPaintGray = srgb.RGB{R: 0.5, G: 0.5, B: 0.5}

type paintedStroke struct {
	span                 Span
	rows                 []rowCoverage
	edgeMeters           float64
	edgeFade             float32
	color                srgb.RGB
	fadeTowardGray       float32
	wear                 float64
	thicknessMillimeters float32
}

func paintedStrokes(config Config, layout Layout, grid surface.Grid) []paintedStroke {
	weathering := config.Weathering
	var painted []paintedStroke
	for i, line := range config.Lines {
		for j, stroke := range line.Strokes {
			if !stroke.Drawn() {
				continue
			}
			wear, fade := weathering.LineWear, weathering.LineFade
			if stroke.WeatheringOverride != nil {
				wear, fade = stroke.WeatheringOverride.Wear, stroke.WeatheringOverride.Fade
			}
			paint := paintedStroke{
				span:                 layout.Lines[i].Strokes[j],
				rows:                 rowsOfSolidStroke(grid),
				edgeMeters:           weathering.LineEdgeFadeWidthMillimeters / 1000,
				edgeFade:             float32(weathering.LineEdgeFade),
				color:                stroke.Color.RGB(),
				fadeTowardGray:       float32(fade * fadeTowardGrayPerLineFade),
				wear:                 wear,
				thicknessMillimeters: float32(weathering.PaintThicknessMillimeters * stroke.PaintThicknessFactor),
			}
			if stroke.Type == StrokeDashed {
				period, _ := FitToTile(stroke.DashLengthMeters+stroke.DashGapMeters, config.TileLengthMeters)
				if gapRemainsAfterFitting := period > stroke.DashLengthMeters; gapRemainsAfterFitting {
					dashes := dashPattern{periodMeters: period, lengthMeters: stroke.DashLengthMeters, offsetMeters: stroke.DashOffsetMeters}
					paint.rows = dashes.rows(grid, paint.edgeMeters)
				}
			}
			painted = append(painted, paint)
		}
	}
	return painted
}

func (s paintedStroke) onEdgeAlongU(meters float64) bool {
	return meters < s.span.StartMeters+s.edgeMeters || meters > s.span.EndMeters-s.edgeMeters
}

type layer struct {
	stroke       *paintedStroke
	onEdgeAlongU bool
	wear         float32
}

type sample struct {
	color            srgb.RGB
	smoothness       float32
	paintMillimeters float32
}

type pixelContext struct {
	row               int
	surfaceSmoothness float32
	grainNoise        float32
}

func (l layer) over(below sample, pixel pixelContext) sample {
	coverage := l.stroke.rows[pixel.row]
	if coverage.total == 0 {
		return below
	}
	interior, edge := coverage.interior, coverage.total-coverage.interior
	if l.onEdgeAlongU {
		interior, edge = 0, coverage.total
	}

	remaining := 1 - l.wear
	paintColor := l.stroke.color.
		Scale(1-l.wear*maxDarkeningPerWear*pixel.grainNoise).
		Lerp(fadedPaintGray, l.stroke.fadeTowardGray)
	interiorColor := below.color.Lerp(paintColor, remaining)
	edgeColor := below.color.Lerp(paintColor, remaining*(1-l.stroke.edgeFade))
	mixed := below.color.Linear().Scale(1 - coverage.total).
		Add(interiorColor.Linear().Scale(interior)).
		Add(edgeColor.Linear().Scale(edge))

	wornPaintSmoothness := paintSmoothness + (pixel.surfaceSmoothness-paintSmoothness)*l.wear
	return sample{
		color:            mixed.SRGB(),
		smoothness:       below.smoothness + (wornPaintSmoothness-below.smoothness)*coverage.total,
		paintMillimeters: below.paintMillimeters + l.stroke.thicknessMillimeters*remaining*coverage.total,
	}
}
