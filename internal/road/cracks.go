package road

import "github.com/MitarashiDango/surface-texture-generator/internal/surface"

const (
	crackDarkening = 0.8
	crackOcclusion = 0.7
)

type cracks struct {
	coverage         []float32
	depthMillimeters float32
}

func newCracks(config Config, grid surface.Grid) *cracks {
	settings := config.Weathering.Cracks
	if settings == nil || settings.Amount == 0 {
		return nil
	}
	shape := surface.CrackShape{
		Amount:      settings.Amount,
		SizeMeters:  settings.SizeMeters,
		WidthMeters: settings.WidthMillimeters / 1000,
	}
	return &cracks{
		coverage:         surface.CrackCoverage(config.Seed, shape, grid),
		depthMillimeters: float32(settings.DepthMillimeters),
	}
}

func (c *cracks) carve(channels surface.Channels, i int) {
	coverage := c.coverage[i]
	if coverage == 0 {
		return
	}
	channels.HeightMillimeters[i] -= c.depthMillimeters * coverage
	channels.Color[i] = channels.Color[i].Linear().Scale(1 - crackDarkening*coverage).SRGB()
	channels.AO[i] *= 1 - crackOcclusion*coverage
}
