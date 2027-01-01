package road

import (
	"fmt"

	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
)

const (
	WarningDashPeriodMismatch     = "dash-period-mismatch"
	WarningWearMaskLengthMismatch = "wear-mask-length-mismatch"
	WarningStrokeTooThin          = "stroke-too-thin"
	WarningStrokeGapTooThin       = "stroke-gap-too-thin"
)

const (
	minVisiblePixels         = 2.0
	floatingPointErrorMargin = 1e-9
)

func CheckWarnings(config Config, layout Layout, widthPixels, heightPixels int) []surface.Warning {
	tile := config.TileLengthMeters
	warnings := append([]surface.Warning{}, config.Surface.CheckImageLength(tile)...)
	pixelsPerMeter := float64(widthPixels) / layout.RoadWidthMeters
	tooThin := func(meters float64) bool {
		return meters*pixelsPerMeter < minVisiblePixels-floatingPointErrorMargin
	}

	for i, line := range config.Lines {
		previous := -1
		for j, stroke := range line.Strokes {
			if !stroke.Drawn() {
				continue
			}
			path := fmt.Sprintf("lines[%d].strokes[%d]", i, j)

			if stroke.Type == StrokeDashed {
				period := stroke.DashLengthMeters + stroke.DashGapMeters
				if _, ok := surface.FitToTile(period, tile); !ok {
					warnings = append(warnings, surface.Warning{
						Code:    WarningDashPeriodMismatch,
						Path:    path,
						Message: fmt.Sprintf("dash period %g m does not divide the tile length %g m", period, tile),
					})
				}
			}
			if stroke.WearMask != nil {
				if _, ok := surface.FitToTile(stroke.WearMask.LengthMeters, tile); !ok {
					warnings = append(warnings, surface.Warning{
						Code:    WarningWearMaskLengthMismatch,
						Path:    path + ".wearMask.lengthMeters",
						Message: fmt.Sprintf("wear mask length %g m does not divide the tile length %g m", stroke.WearMask.LengthMeters, tile),
					})
				}
			}
			if tooThin(stroke.WidthMeters) {
				warnings = append(warnings, surface.Warning{
					Code:    WarningStrokeTooThin,
					Path:    path,
					Message: fmt.Sprintf("stroke width %g m is %.2f px, less than %g px", stroke.WidthMeters, stroke.WidthMeters*pixelsPerMeter, minVisiblePixels),
				})
			}
			if previous >= 0 {
				gap := layout.Lines[i].Strokes[j].StartMeters - layout.Lines[i].Strokes[previous].EndMeters
				if gap > floatingPointErrorMargin && tooThin(gap) {
					warnings = append(warnings, surface.Warning{
						Code:    WarningStrokeGapTooThin,
						Path:    path,
						Message: fmt.Sprintf("gap of %g m to strokes[%d] is %.2f px, less than %g px", gap, previous, gap*pixelsPerMeter, minVisiblePixels),
					})
				}
			}
			previous = j
		}
	}
	return append(warnings, config.Surface.Grooving.Warnings(surface.Grid{SizeU: layout.RoadWidthMeters, SizeV: tile, Width: widthPixels, Height: heightPixels})...)
}
