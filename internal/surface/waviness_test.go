package surface_test

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
)

func TestWavinessValidation(t *testing.T) {
	for _, test := range []struct{ wave, path string }{
		{`"individual":{"amplitudeMillimeters":10.5,"wavelengthMeters":1}`, "individual.amplitudeMillimeters"},
		{`"shared":{"amplitudeMillimeters":-1,"wavelengthMeters":1}`, "shared.amplitudeMillimeters"},
		{`"shared":{"amplitudeMillimeters":12,"wavelengthMeters":0}`, "shared.wavelengthMeters"},
		{`"individual":{"amplitudeMillimeters":1}`, "individual.wavelengthMeters"},
	} {
		input := strings.Replace(flatGroovedTile, `"direction"`, `"waviness":{`+test.wave+`},"direction"`, 1)
		_, paths := parseTile(t, "", input)
		if !slices.Equal(paths, []string{"surface.grooving.waviness." + test.path}) {
			t.Errorf("%s: %v", test.wave, paths)
		}
	}
}

func TestSharedDisplacementPreservesSpacingAndIndividualDisplacementChangesIt(t *testing.T) {
	tile, paths := parseTile(t, "", flatGroovedTile)
	if len(paths) != 0 {
		t.Fatal(paths)
	}
	tile.SizeMeters.U = 0.1
	g := tile.Surface.Grooving
	heights := func() []float32 {
		t.Helper()
		c, err := tile.Render(100, 128)
		if err != nil {
			t.Fatal(err)
		}
		return c.HeightMillimeters
	}
	straight := heights()
	g.Waviness.Shared = surface.GrooveVariation{AmplitudeMillimeters: 20, WavelengthMeters: 0.5}
	shared := heights()
	if slices.Equal(straight, shared) {
		t.Fatal("missing shared displacement")
	}
	for y := range 128 {
		row := shared[y*100 : (y+1)*100]
		if !slices.Equal(row[:75], row[25:]) {
			t.Fatalf("spacing changed in row %d", y)
		}
	}
	g.Waviness.Individual = surface.GrooveVariation{AmplitudeMillimeters: 2, WavelengthMeters: 0.2}
	both := heights()
	if slices.Equal(both[:25], both[25:50]) || !slices.Equal(both, heights()) {
		t.Fatal("expected distinct, reproducible grooves")
	}
	for y := range 128 {
		sum := 0.0
		for _, v := range both[y*100 : (y+1)*100] {
			sum += float64(v)
		}
		if math.Abs(sum+64) > 1e-5 {
			t.Fatalf("row %d: integrated height %g, want -64", y, sum)
		}
	}
	tile.Seed++
	if slices.Equal(both, heights()) {
		t.Fatal("seed did not change grooves")
	}
	g.Waviness.Shared = surface.GrooveVariation{}
	if slices.Equal(straight, heights()) {
		t.Fatal("missing individual displacement")
	}
	g.Waviness.Individual.AmplitudeMillimeters = 0
	if !slices.Equal(straight, heights()) {
		t.Fatal("zero displacement changed straight grooves")
	}
}

func TestWavyGroovesTransposeAndJoinAcrossTiles(t *testing.T) {
	input := strings.Replace(flatGroovedTile, `"direction"`, `"waviness":{"shared":{"amplitudeMillimeters":15,"wavelengthMeters":0.5},"individual":{"amplitudeMillimeters":1,"wavelengthMeters":0.2}},"direction"`, 1)
	tile, paths := parseTile(t, "", input)
	if len(paths) != 0 {
		t.Fatal(paths)
	}
	g := tile.Surface.Grooving
	grid := surface.Grid{SizeU: 0.1, SizeV: 1, Width: 100, Height: 4096, TileableU: true}
	vertical := g.Profile(grid, 42)
	g.Direction = surface.Transverse
	horizontal := g.Profile(surface.Grid{SizeU: 1, SizeV: 0.1, Width: 4096, Height: 100, TileableU: true}, 42)
	for x := range 100 {
		a, b := vertical.At(x, 0), vertical.At(x, 4095)
		if math.Abs(float64(a.DepthMillimeters-b.DepthMillimeters)) > 0.3 {
			t.Fatalf("seam at %d: %v %v", x, a, b)
		}
		if vertical.At(x, 1337) != horizontal.At(1337, x) {
			t.Fatalf("orientation mismatch at %d", x)
		}
	}
}
