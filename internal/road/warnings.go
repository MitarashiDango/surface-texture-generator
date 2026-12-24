package road

import (
	"fmt"
	"math"
)

const (
	WarningDashPeriodMismatch         = "dash-period-mismatch"
	WarningWearMaskLengthMismatch     = "wear-mask-length-mismatch"
	WarningSurfaceImageLengthMismatch = "surface-image-length-mismatch"
	WarningStrokeTooThin              = "stroke-too-thin"
	WarningStrokeGapTooThin           = "stroke-gap-too-thin"
)

const (
	tileFitToleranceMeters   = 0.001
	minVisiblePixels         = 2.0
	floatingPointErrorMargin = 1e-9
)

type Warning struct {
	Code    string `json:"code"`
	Path    string `json:"path"`
	Message string `json:"message"`
}

func FitToTile(lengthMeters, tileLengthMeters float64) (fitted float64, ok bool) {
	repeats := math.Max(1, math.Round(tileLengthMeters/lengthMeters))
	if math.Abs(repeats*lengthMeters-tileLengthMeters) > tileFitToleranceMeters+floatingPointErrorMargin {
		return lengthMeters, false
	}
	return tileLengthMeters / repeats, true
}

func CheckWarnings(config Config, layout Layout, widthPixels int) []Warning {
	warnings := []Warning{}
	tile := config.TileLengthMeters
	pixelsPerMeter := float64(widthPixels) / layout.RoadWidthMeters
	tooThin := func(meters float64) bool {
		return meters*pixelsPerMeter < minVisiblePixels-floatingPointErrorMargin
	}

	if config.Surface.UsesImage() {
		if _, ok := FitToTile(config.Surface.ImageSizeMeters.V, tile); !ok {
			warnings = append(warnings, Warning{
				Code:    WarningSurfaceImageLengthMismatch,
				Path:    "surface.imageSizeMeters.v",
				Message: fmt.Sprintf("image length %g m does not divide the tile length %g m", config.Surface.ImageSizeMeters.V, tile),
			})
		}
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
				if _, ok := FitToTile(period, tile); !ok {
					warnings = append(warnings, Warning{
						Code:    WarningDashPeriodMismatch,
						Path:    path,
						Message: fmt.Sprintf("dash period %g m does not divide the tile length %g m", period, tile),
					})
				}
			}
			if stroke.WearMask != nil {
				if _, ok := FitToTile(stroke.WearMask.LengthMeters, tile); !ok {
					warnings = append(warnings, Warning{
						Code:    WarningWearMaskLengthMismatch,
						Path:    path + ".wearMask.lengthMeters",
						Message: fmt.Sprintf("wear mask length %g m does not divide the tile length %g m", stroke.WearMask.LengthMeters, tile),
					})
				}
			}
			if tooThin(stroke.WidthMeters) {
				warnings = append(warnings, Warning{
					Code:    WarningStrokeTooThin,
					Path:    path,
					Message: fmt.Sprintf("stroke width %g m is %.2f px, less than %g px", stroke.WidthMeters, stroke.WidthMeters*pixelsPerMeter, minVisiblePixels),
				})
			}
			if previous >= 0 {
				gap := layout.Lines[i].Strokes[j].StartMeters - layout.Lines[i].Strokes[previous].EndMeters
				if gap > floatingPointErrorMargin && tooThin(gap) {
					warnings = append(warnings, Warning{
						Code:    WarningStrokeGapTooThin,
						Path:    path,
						Message: fmt.Sprintf("gap of %g m to strokes[%d] is %.2f px, less than %g px", gap, previous, gap*pixelsPerMeter, minVisiblePixels),
					})
				}
			}
			previous = j
		}
	}
	return warnings
}
