package road

import (
	"github.com/MitarashiDango/surface-texture-generator/internal/imageio"
	"github.com/MitarashiDango/surface-texture-generator/internal/resample"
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
	wearMask             *wearMask
	thicknessMillimeters float32
}

func paintedStrokes(config Config, layout Layout, grid surface.Grid) ([]paintedStroke, *imageio.LoadFailure) {
	weathering := config.Weathering
	files := imageio.NewFiles()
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
				period, _ := surface.FitToTile(stroke.DashLengthMeters+stroke.DashGapMeters, config.TileLengthMeters)
				if gapRemainsAfterFitting := period > stroke.DashLengthMeters; gapRemainsAfterFitting {
					dashes := dashPattern{periodMeters: period, lengthMeters: stroke.DashLengthMeters, offsetMeters: stroke.DashOffsetMeters}
					paint.rows = dashes.rows(grid, paint.edgeMeters)
				}
			}
			if stroke.WearMask != nil {
				raster, failure := files.Scalar(stroke.WearMask.Image)
				if failure != nil {
					return nil, failure
				}
				paint.wearMask = newWearMask(raster, *stroke.WearMask, paint.span, config.TileLengthMeters, grid)
			}
			painted = append(painted, paint)
		}
	}
	return painted, nil
}

type wearMask struct {
	raster        imageio.Raster
	strength      float32
	strokeStart   float64
	cellsPerMeter float64
	tapsOfRows    [][]resample.Tap
}

func newWearMask(raster imageio.Raster, config WearMask, stroke Span, tileLengthMeters float64, grid surface.Grid) *wearMask {
	lengthMeters, _ := surface.FitToTile(config.LengthMeters, tileLengthMeters)
	rowsPerPixel := grid.PixelV() / lengthMeters * float64(raster.Height)
	return &wearMask{
		raster:        raster,
		strength:      float32(config.Strength),
		strokeStart:   stroke.StartMeters,
		cellsPerMeter: float64(raster.Width) / (stroke.EndMeters - stroke.StartMeters),
		tapsOfRows: resample.ImageTaps(grid.Height, rowsPerPixel, func(row int) int {
			return resample.Wrap(row, raster.Height)
		}),
	}
}

func (m *wearMask) wearOfRowsBetween(startMeters, endMeters float64) []float32 {
	tapsOfTheSegment := resample.ImageTapsBetween(
		(startMeters-m.strokeStart)*m.cellsPerMeter,
		(endMeters-m.strokeStart)*m.cellsPerMeter,
		func(cell int) int { return resample.Clamp(cell, m.raster.Width) })
	wear := resample.Rows(m.raster.Values, m.raster.Width, [][]resample.Tap{tapsOfTheSegment}, m.tapsOfRows)
	for row := range wear {
		wear[row] *= m.strength
	}
	return wear
}

func (s paintedStroke) onEdgeAlongU(meters float64) bool {
	return meters < s.span.StartMeters+s.edgeMeters || meters > s.span.EndMeters-s.edgeMeters
}

type layer struct {
	stroke           *paintedStroke
	onEdgeAlongU     bool
	wearWithoutMask  float32
	maskedWearOfRows []float32
}

func (l layer) wearAt(row int) float32 {
	if l.maskedWearOfRows == nil {
		return min(l.wearWithoutMask, 1)
	}
	return min(l.wearWithoutMask+l.maskedWearOfRows[row], 1)
}

type sample struct {
	color            srgb.RGB
	smoothness       float32
	paintMillimeters float32
	paintCoverage    float32
}

type pixelContext struct {
	row               int
	stain             stain
	dampness          float32
	surfaceSmoothness float32
	grainNoise        float32
	peeling           localPeeling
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

	wear := l.wearAt(pixel.row)
	localWear := pixel.peeling.localWear(wear)
	remaining := 1 - localWear
	paintColor := l.stroke.color.
		Scale(1-wear*maxDarkeningPerWear*pixel.grainNoise).
		Lerp(fadedPaintGray, l.stroke.fadeTowardGray)
	interiorColor := below.color.Lerp(paintColor, remaining)
	edgeColor := below.color.Lerp(paintColor, remaining*(1-l.stroke.edgeFade))
	mixed := below.color.Linear().Scale(1 - coverage.total).
		Add(interiorColor.Linear().Scale(interior)).
		Add(edgeColor.Linear().Scale(edge))

	wornPaintSmoothness := paintSmoothness + (pixel.surfaceSmoothness-paintSmoothness)*localWear
	return sample{
		color:            mixed.SRGB(),
		smoothness:       below.smoothness + (wornPaintSmoothness-below.smoothness)*coverage.total,
		paintMillimeters: below.paintMillimeters + l.stroke.thicknessMillimeters*remaining*coverage.total,
		paintCoverage:    below.paintCoverage + (1-below.paintCoverage)*remaining*coverage.total,
	}
}
