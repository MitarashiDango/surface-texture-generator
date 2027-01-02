package surface_test

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
)

func TestGrooveRoundingAndLimits(t *testing.T) {
	for _, tc := range []struct {
		length, pitch, width, amplitude float64
		count                           int
		problem                         string
	}{
		{1.005, 30, 4, 0, 34, ""},
		{1.004999999, 30, 4, 0, 33, ""},
		{1.015, 10, 4, 0, 102, ""},
		{1.001, 22, 4, 0, 46, ""},
		{1.005, 30, 29.9, 0, 0, "widthMillimeters"},
		{1.005, 30, 4, 13, 0, "waviness.individual.amplitudeMillimeters"},
		{4.025, 25, 4, 10.5, 0, "waviness.individual.amplitudeMillimeters"},
		{1, 25, 16.4, 4.3, 0, "waviness.individual.amplitudeMillimeters"},
		{1, 25, 4, 10.499, 40, ""},
	} {
		g := surface.Grooving{Direction: surface.Longitudinal, PitchMillimeters: tc.pitch, WidthMillimeters: tc.width, DepthMillimeters: 4}
		g.Waviness.Individual = surface.GrooveVariation{AmplitudeMillimeters: tc.amplitude, WavelengthMeters: 1}
		grid := surface.Grid{TileableU: true, SizeU: tc.length, SizeV: 1, Width: 2000, Height: 512}
		problems := g.Problems(grid)
		if tc.problem != "" {
			if len(problems) != 1 || problems[0].Path != "surface.grooving."+tc.problem {
				t.Errorf("%+v: %v", tc, problems)
			}
			continue
		}
		if len(problems) > 0 {
			t.Fatal(problems)
		}
		profile := g.Profile(grid, 42)
		sum := 0.0
		for x := range grid.Width {
			sum += float64(profile.At(x, 0).DepthMillimeters)
		}
		count := sum * tc.length * 1000 / float64(grid.Width) / (g.WidthMillimeters * g.DepthMillimeters)
		if math.Abs(count-float64(tc.count)) > 1e-5 {
			t.Errorf("length %g: got %g grooves, want %d", tc.length, count, tc.count)
		}
	}
}

func TestUnrepresentableGrooveSettings(t *testing.T) {
	for _, tc := range []struct{ settings, path string }{
		{`"depthMillimeters":1e39`, "depthMillimeters"},
		{`"depthMillimeters":1e308`, "depthMillimeters"},
		{`"depthMillimeters":4,"waviness":{"shared":{"amplitudeMillimeters":12,"wavelengthMeters":1e-40}}`, "waviness.shared.wavelengthMeters"},
	} {
		input := fmt.Sprintf(`{"schemaVersion":1,"surface":{"grooving":{"direction":"longitudinal","widthMillimeters":4,"pitchMillimeters":25,%s}}}`, tc.settings)
		_, paths := parseTile(t, "", input)
		if len(paths) != 1 || paths[0] != "surface.grooving."+tc.path {
			t.Errorf("%s: %v", tc.settings, paths)
		}
	}
}

func TestWavyGroovePixelAverage(t *testing.T) {
	g := surface.Grooving{Direction: surface.Longitudinal, WidthMillimeters: 4, DepthMillimeters: 4, PitchMillimeters: 25}
	g.Waviness.Shared = surface.GrooveVariation{AmplitudeMillimeters: 12, WavelengthMeters: 0.2}
	grid := surface.Grid{SizeU: 1, SizeV: 10, Width: 1000, Height: 128, TileableU: true}
	low := g.Profile(grid, 42)
	warnings := g.Warnings(grid)
	if len(warnings) != 1 || warnings[0].Code != "grooving-waviness-undersampled" || !strings.Contains(warnings[0].Message, "--height") {
		t.Errorf("warnings: %v", warnings)
	}
	grid.Height *= 64
	if warnings := g.Warnings(grid); len(warnings) != 0 {
		t.Fatal(warnings)
	}
	high := g.Profile(grid, 42)
	maxDepth, maxAO := 0.0, 0.0
	for y := range 128 {
		for x := range 25 {
			depth, ao := 0.0, 0.0
			for j := range 64 {
				v := high.At(x, y*64+j)
				depth += float64(v.DepthMillimeters) / 64
				ao += float64(v.Occlusion) / 64
			}
			got := low.At(x, y)
			maxDepth = max(maxDepth, math.Abs(float64(got.DepthMillimeters)-depth))
			maxAO = max(maxAO, math.Abs(float64(got.Occlusion)-ao))
		}
	}
	t.Logf("max depth error %.6f mm, AO error %.6f", maxDepth, maxAO)
	if maxDepth > 0.1 || maxAO > 0.01 {
		t.Error("insufficient averaging along groove")
	}
}

func TestTransverseGrooveSamplingUsesWidth(t *testing.T) {
	g := surface.Grooving{Direction: surface.Transverse, WidthMillimeters: 4, DepthMillimeters: 4, PitchMillimeters: 25}
	g.Waviness.Individual = surface.GrooveVariation{AmplitudeMillimeters: 8, WavelengthMeters: 0.1}
	grid := surface.Grid{SizeU: 10, SizeV: 1, Width: 128, Height: 1000, TileableU: true}
	if warnings := g.Warnings(grid); len(warnings) != 1 || !strings.Contains(warnings[0].Message, "--width") {
		t.Fatal(warnings)
	}
	grid.Width = 1024
	if warnings := g.Warnings(grid); len(warnings) != 0 {
		t.Fatal(warnings)
	}
}

func TestGrooveWarningsNearIndividualLimit(t *testing.T) {
	g := surface.Grooving{Direction: surface.Longitudinal, WidthMillimeters: 4, DepthMillimeters: 4, PitchMillimeters: 25}
	g.Waviness.Individual = surface.GrooveVariation{AmplitudeMillimeters: 10.499, WavelengthMeters: 0.2}
	grid := surface.Grid{SizeU: 0.025, SizeV: 1, Width: 100, Height: 1024, TileableU: true}
	if warnings := g.Warnings(grid); len(warnings) != 0 {
		t.Error(warnings)
	}
	grid.SizeU, grid.Width = 1, 1024
	if warnings := g.Warnings(grid); len(warnings) != 0 {
		t.Error(warnings)
	}
	low := g.Profile(grid, 42)
	grid.Height *= 8
	high := g.Profile(grid, 42)
	maxError := 0.0
	for y := range 1024 {
		for x := range 1024 {
			mean := 0.0
			for j := range 8 {
				mean += float64(high.At(x, y*8+j).DepthMillimeters) / 8
			}
			maxError = max(maxError, math.Abs(mean-float64(low.At(x, y).DepthMillimeters)))
		}
	}
	t.Logf("maximum depth difference %.6f mm", maxError)
	if maxError > 0.1 {
		t.Fatal("insufficient averaging near amplitude limit")
	}
}

func TestGrooveWarningThresholds(t *testing.T) {
	g := surface.Grooving{Direction: surface.Longitudinal, WidthMillimeters: 2, DepthMillimeters: 4, PitchMillimeters: 25}
	grid := surface.Grid{SizeU: 4.025, SizeV: 1, Width: 4024, Height: 210, TileableU: true}
	if w := g.Warnings(grid); len(w) != 1 || !strings.Contains(w[0].Message, "--width 4025 ") {
		t.Error(w)
	}
	grid.Width++
	if w := g.Warnings(grid); len(w) != 0 {
		t.Error(w)
	}
	grid.SizeU, grid.Width = 1, 1000
	g.WidthMillimeters = 4
	for _, tc := range []struct {
		amplitude float64
		warn      bool
	}{{8.68, false}, {8.96, false}, {8.960001, true}, {9.24, true}} {
		g.Waviness.Shared = surface.GrooveVariation{AmplitudeMillimeters: tc.amplitude, WavelengthMeters: 0.01}
		w := g.Warnings(grid)
		if (len(w) > 0) != tc.warn {
			t.Errorf("amplitude %g: %v", tc.amplitude, w)
		}
	}
}

func TestGrooveWarningsJustBelowTwoPixels(t *testing.T) {
	grid := surface.Grid{SizeU: 1.005, SizeV: 1.005, Width: 2010, Height: 2010, TileableU: true}
	for _, tc := range []struct {
		direction string
		width     float64
		want      string
	}{
		{surface.Longitudinal, 4.000001, "groove gap is less than 2 px; need --width 2011 "},
		{surface.Transverse, 0.999999, "groove width is less than 2 px; need --height 2011 "},
		{surface.Longitudinal, 0.75, "groove width is 1.5 px; need --width 2680 "},
	} {
		g := surface.Grooving{Direction: tc.direction, WidthMillimeters: tc.width, DepthMillimeters: 4, PitchMillimeters: 5}
		if w := g.Warnings(grid); len(w) != 1 || !strings.HasPrefix(w[0].Message, tc.want) {
			t.Errorf("%+v: %v", tc, w)
		}
	}
}

func TestGrooveGapResolutionBoundary(t *testing.T) {
	for _, tc := range []struct {
		length, pitch, width float64
		required             int
	}{
		{1.005, 5, 4, 2010},
		{1.2288, 9.6, 9.3, 8192},
		{1.005, 5, 4.000001, 2011},
	} {
		g := surface.Grooving{Direction: surface.Longitudinal, WidthMillimeters: tc.width, DepthMillimeters: 4, PitchMillimeters: tc.pitch}
		grid := surface.Grid{SizeU: tc.length, SizeV: 1, Width: tc.required - 1, Height: 16, TileableU: true}
		w := g.Warnings(grid)
		if len(w) != 1 || w[0].Code != "grooving-gap-too-thin" || !strings.Contains(w[0].Message, fmt.Sprintf("--width %d ", tc.required)) {
			t.Errorf("%+v: %v", tc, w)
		}
		for grid.Width = tc.required; grid.Width <= min(tc.required+1, 8192); grid.Width++ {
			if w := g.Warnings(grid); len(w) != 0 {
				t.Errorf("%+v at %d px: %v", tc, grid.Width, w)
			}
		}
	}
}

func TestGrooveSharedDisplacementOutOfRange(t *testing.T) {
	for _, tc := range []struct{ width, pitch, amplitude float64 }{{0.001, 0.01, 1e308}, {4, 25, 1e25}} {
		g := surface.Grooving{Direction: surface.Longitudinal, WidthMillimeters: tc.width, DepthMillimeters: 4, PitchMillimeters: tc.pitch}
		g.Waviness.Shared = surface.GrooveVariation{AmplitudeMillimeters: tc.amplitude, WavelengthMeters: 0.5}
		problems := g.Problems(surface.Grid{SizeU: 1, SizeV: 1, TileableU: true})
		if len(problems) != 1 || problems[0].Path != "surface.grooving.waviness.shared.amplitudeMillimeters" {
			t.Errorf("%g: %v", tc.amplitude, problems)
		}
	}
}
