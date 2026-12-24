package road

import (
	"math"

	"github.com/MitarashiDango/surface-texture-generator/internal/srgb"
)

const tireTrackWidthInDeviations = 6

type tireTrack struct {
	centerMeters    float64
	deviationMeters float64
	strength        float64
	color           srgb.RGB
	opacity         float64
}

func tireTracks(config Config, layout Layout) []tireTrack {
	var tracks []tireTrack
	for i, lane := range config.Lanes {
		strength := min(config.Weathering.TireTrackWear+lane.TireTrackWearBoost, 1)
		if strength <= 0 {
			continue
		}
		look := config.Weathering.TireTrack
		if lane.TireTrack != nil {
			look = *lane.TireTrack
		}
		laneCenter := (layout.Lanes[i].StartMeters + layout.Lanes[i].EndMeters) / 2
		for _, side := range []float64{-1, 1} {
			tracks = append(tracks, tireTrack{
				centerMeters:    laneCenter + side*look.SpacingMeters/2,
				deviationMeters: look.WidthMeters / tireTrackWidthInDeviations,
				strength:        strength,
				color:           look.Color.RGB(),
				opacity:         look.Opacity,
			})
		}
	}
	return tracks
}

func (t tireTrack) meanDensity(startMeters, endMeters float64) float64 {
	scale := t.deviationMeters * math.Sqrt2
	area := t.deviationMeters * math.Sqrt(math.Pi/2) *
		(math.Erf((endMeters-t.centerMeters)/scale) - math.Erf((startMeters-t.centerMeters)/scale))
	return area / (endMeters - startMeters)
}

type tireTrackEffect struct {
	strength float64
	blend    float32
	color    srgb.RGB
}

func tireTrackEffectBetween(tracks []tireTrack, startMeters, endMeters float64) tireTrackEffect {
	var strength, blend, red, green, blue float64
	for _, track := range tracks {
		density := track.strength * track.meanDensity(startMeters, endMeters)
		weight := density * track.opacity
		strength += density
		blend += weight
		red += weight * float64(track.color.R)
		green += weight * float64(track.color.G)
		blue += weight * float64(track.color.B)
	}
	effect := tireTrackEffect{strength: min(strength, 1), blend: float32(min(blend, 1))}
	if blend > 0 {
		effect.color = srgb.RGB{R: float32(red / blend), G: float32(green / blend), B: float32(blue / blend)}
	}
	return effect
}

func (e tireTrackEffect) darken(color srgb.RGB) srgb.RGB {
	if e.blend == 0 {
		return color
	}
	return color.Lerp(e.color, e.blend)
}
