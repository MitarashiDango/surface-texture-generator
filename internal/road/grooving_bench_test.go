package road_test

import (
	"testing"

	"github.com/MitarashiDango/surface-texture-generator/internal/road"
	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
)

func BenchmarkGroovedRoad(b *testing.B) {
	shared := surface.GrooveVariation{AmplitudeMillimeters: 12, WavelengthMeters: 0.5}
	individual := surface.GrooveVariation{AmplitudeMillimeters: 1.5, WavelengthMeters: 0.2}
	short := surface.GrooveWaviness{Shared: surface.GrooveVariation{AmplitudeMillimeters: 12, WavelengthMeters: 0.0029}, Individual: individual}
	for _, tc := range []struct {
		name    string
		waves   *surface.GrooveWaviness
		wetness float64
	}{
		{"none", nil, 0},
		{"straight", &surface.GrooveWaviness{}, 0},
		{"shared", &surface.GrooveWaviness{Shared: shared}, 0},
		{"individual", &surface.GrooveWaviness{Individual: individual}, 0},
		{"both", &surface.GrooveWaviness{Shared: shared, Individual: individual}, 0},
		{"wet", &surface.GrooveWaviness{Shared: shared, Individual: individual}, 0.3},
		{"short", &short, 0},
		{"shortWet", &short, 0.3},
		{"nearLimit10.4", &surface.GrooveWaviness{Individual: surface.GrooveVariation{AmplitudeMillimeters: 10.4, WavelengthMeters: 0.2}}, 0},
		{"nearLimit10.499", &surface.GrooveWaviness{Individual: surface.GrooveVariation{AmplitudeMillimeters: 10.499, WavelengthMeters: 0.2}}, 0},
	} {
		b.Run(tc.name, func(b *testing.B) {
			config := flatGrayLaneWithLeftLine(1, road.Line{})
			if tc.waves != nil {
				config.Surface.Grooving = &surface.Grooving{Direction: surface.Longitudinal, WidthMillimeters: 4, DepthMillimeters: 4, PitchMillimeters: 25, Waviness: *tc.waves}
			}
			config.Weathering.Wetness = tc.wetness
			layout := road.ResolveLayout(config)
			for b.Loop() {
				if _, err := road.Render(config, layout, 1024, 1024); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
