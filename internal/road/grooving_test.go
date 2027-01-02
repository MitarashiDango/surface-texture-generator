package road_test

import (
	"testing"

	"github.com/MitarashiDango/surface-texture-generator/internal/road"
	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
)

func TestGroovesUnderPaintAndWater(t *testing.T) {
	config := oneMeterLaneWithQuarterMeterLine(solidStroke(white, 0.25))
	config.Surface.Grooving = &surface.Grooving{Direction: surface.Longitudinal, WidthMillimeters: 4, DepthMillimeters: 4, PitchMillimeters: 25}
	for _, tc := range []struct {
		level float64
		depth float32
	}{{0, 4}, {0.5, 2}, {1, 0}} {
		config.Weathering.PaintLeveling = tc.level
		c := render(t, config, 1250)
		assertHeightAt(t, "painted", c, 12, paintMillimeters-tc.depth)
		assertHeightAt(t, "unpainted", c, 262, -4)
	}
	config.Weathering.Puddles = &road.Puddles{LevelMillimeters: -2}
	c := render(t, config, 1250)
	assertHeightAt(t, "water surface", c, 262, -2)
	assertHeightAt(t, "dry ground", c, 250, 0)
	if c.AO[262] != 1 {
		t.Errorf("water AO = %g", c.AO[262])
	}
}

func TestLongitudinalGroovesAreCenteredAcrossTheWholeRoad(t *testing.T) {
	config := flatGrayLaneWithLeftLine(1.01, road.Line{})
	config.Surface.Grooving = &surface.Grooving{Direction: surface.Longitudinal, WidthMillimeters: 4, DepthMillimeters: 4, PitchMillimeters: 25}
	c := render(t, config, 1010)
	assertHeightAt(t, "left margin", c, 12, 0)
	assertHeightAt(t, "first center", c, 17, -4)
	assertHeightAt(t, "last center", c, 992, -4)
	assertHeightAt(t, "right margin", c, 997, 0)
}
