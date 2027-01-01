package surface_test

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
)

const flatGroovedTile = `{"schemaVersion":1,"surface":{"height":{"source":"none"},"grooving":{"direction":"longitudinal","widthMillimeters":4,"depthMillimeters":4,"pitchMillimeters":25}}}`

func TestGrooveValidation(t *testing.T) {
	for _, test := range []struct{ from, to, key string }{
		{"longitudinal", "diagonal", "direction"},
		{`"depthMillimeters":4,`, "", "depthMillimeters"},
		{":4,", ":0,", "widthMillimeters"},
		{":4,", ":25,", "widthMillimeters"},
		{":25", ":1001", "pitchMillimeters"},
		{":25", ":-1", "pitchMillimeters"},
		{`"widthMillimeters":4,"depthMillimeters":4,"pitchMillimeters":25`, `"widthMillimeters":510,"depthMillimeters":4,"pitchMillimeters":550`, "widthMillimeters"},
	} {
		_, paths := parseTile(t, "", strings.Replace(flatGroovedTile, test.from, test.to, 1))
		if !slices.Equal(paths, []string{"surface.grooving." + test.key}) {
			t.Errorf("%s: %v", test.to, paths)
		}
	}
}

func TestGroovesAverageDepthAndOcclusionAcrossPixels(t *testing.T) {
	tile, paths := parseTile(t, "", flatGroovedTile)
	if len(paths) != 0 {
		t.Fatal(paths)
	}
	grooved, err := tile.Render(1000, 16)
	if err != nil {
		t.Fatal(err)
	}
	tile.Surface.Grooving = nil
	flat, err := tile.Render(1000, 16)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		x         int
		depth, ao float32
	}{
		{9, 0, 1}, {10, 2, 5.0 / 6}, {11, 4, 2.0 / 3}, {14, 2, 5.0 / 6}, {15, 0, 1}, {36, 4, 2.0 / 3},
	} {
		i := test.x
		if grooved.HeightMillimeters[i] != -test.depth || math.Abs(float64(grooved.AO[i]/flat.AO[i]-test.ao)) > 1e-6 {
			t.Errorf("column %d: height %g, AO ratio %g", i, grooved.HeightMillimeters[i], grooved.AO[i]/flat.AO[i])
		}
	}
}

func TestGroovePeriodAndDirection(t *testing.T) {
	tile, paths := parseTile(t, "", flatGroovedTile)
	if len(paths) != 0 {
		t.Fatal(paths)
	}
	render := func(w, h int) []float32 {
		t.Helper()
		c, err := tile.Render(w, h)
		if err != nil {
			t.Fatal(err)
		}
		return c.HeightMillimeters
	}
	single := render(1024, 16)
	tile.SizeMeters.U = 2
	double := render(2048, 16)
	if !slices.Equal(slices.Repeat(single[:1024], 2), double[:2048]) {
		t.Fatal("groove profile changed at tile boundary")
	}
	tile.Surface.Grooving.Direction = surface.Transverse
	rows := render(16, 1000)
	if rows[11*16] != -4 || rows[11*16+15] != -4 || rows[15*16] != 0 {
		t.Fatal("expected transverse groove")
	}
	if got := render(16, 20)[0]; got != -0.64 {
		t.Fatalf("two periods per pixel: %g", got)
	}
}

func TestGroovingWarnings(t *testing.T) {
	tile, paths := parseTile(t, "", flatGroovedTile)
	if len(paths) != 0 {
		t.Fatal(paths)
	}
	g := tile.Surface.Grooving
	g.Direction = surface.Transverse
	if got := tile.CheckWarnings(16, 500); len(got) != 0 {
		t.Fatal(got)
	}
	if got := tile.CheckWarnings(1024, 499); len(got) != 1 || got[0].Code != "grooving-width-too-thin" || !strings.Contains(got[0].Message, "--height 500") {
		t.Fatal(got)
	}
	g.PitchMillimeters = 30
	g.WidthMillimeters = 29
	if got := tile.CheckWarnings(1024, 1000); len(got) != 2 || got[0].Code != "grooving-pitch-adjusted" || got[1].Code != "grooving-gap-too-thin" {
		t.Fatal(got)
	}
}
