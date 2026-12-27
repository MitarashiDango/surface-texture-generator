package road

import (
	"math"

	"github.com/MitarashiDango/surface-texture-generator/internal/srgb"
	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
)

const (
	dampDarkening        = 0.20
	dampSmoothnessGain   = 0.65
	dampReachMillimeters = 2.0
	fullFilmMillimeters  = 0.5
	waterSmoothness      = 0.95
	wideUndulationWeight = 0.9
)

var (
	fineUndulationWeight = float32(math.Sqrt(1 - wideUndulationWeight*wideUndulationWeight))
	wideUndulationMeters = surface.SizeUV{U: 1.5, V: 3.0}
	fineUndulationMeters = surface.SizeUV{U: 0.4, V: 0.7}
)

// undulationOfGround - 水たまりの輪郭はうねりの形で決まる。surface.SmoothNoise を使用すると、輪郭が格子に沿った矩形になる。
func undulationOfGround(config Config, grid surface.Grid) []float32 {
	puddles := config.Weathering.Puddles
	if puddles == nil || puddles.UndulationMillimeters == 0 {
		return nil
	}
	deviationMillimeters := float32(puddles.UndulationMillimeters)
	undulation := surface.UndulationPattern(config.Seed, 0, wideUndulationMeters, grid)
	fine := surface.UndulationPattern(config.Seed, 1, fineUndulationMeters, grid)
	for i, wide := range undulation {
		undulation[i] = (wide*wideUndulationWeight + fine[i]*fineUndulationWeight) * deviationMillimeters
	}
	return undulation
}

type water struct {
	wetness           float32
	smoothnessWetness float32
	hasPuddles        bool
	levelMillimeters  float32
}

func newWater(weathering Weathering, surfaceHeightMillimeters []float32) *water {
	if !weathering.WetSurface && weathering.Wetness == 0 && weathering.Puddles == nil {
		return nil
	}
	w := &water{wetness: float32(weathering.Wetness), smoothnessWetness: float32(weathering.Wetness)}
	if weathering.WetSurface {
		w.smoothnessWetness = 1
	}
	if weathering.Puddles != nil {
		w.hasPuddles = true
		w.levelMillimeters = meanOf(surfaceHeightMillimeters) + float32(weathering.Puddles.LevelMillimeters)
	}
	return w
}

func meanOf(values []float32) float32 {
	sum := 0.0
	for _, value := range values {
		sum += float64(value)
	}
	return float32(sum / float64(len(values)))
}

func (w *water) dampnessAt(heightMillimeters, wetness float32) float32 {
	if !w.hasPuddles {
		return wetness
	}
	depthMillimeters := w.levelMillimeters - heightMillimeters
	nearWater := min(max(1+depthMillimeters/dampReachMillimeters, 0), 1)
	return wetness + (1-wetness)*nearWater
}

func dampened(groundColor srgb.RGB, dampness float32) srgb.RGB {
	return groundColor.Scale(1 - dampDarkening*dampness)
}

func (w *water) wet(channels surface.Channels, i int) {
	heightMillimeters := channels.HeightMillimeters[i]
	dampness := w.dampnessAt(heightMillimeters, w.smoothnessWetness)
	// 括弧を外すと、FMA を使うビルド (arm64 など) で丸めが変わり、wetSurface のみを指定した設定の出力が以前のバージョンと一致しなくなる。
	channels.Smoothness[i] += (1 - channels.Smoothness[i]) * (dampSmoothnessGain * dampness)
	if !w.hasPuddles {
		return
	}
	film := min(max((w.levelMillimeters-heightMillimeters)/fullFilmMillimeters, 0), 1)
	channels.Smoothness[i] += (waterSmoothness - channels.Smoothness[i]) * film
	channels.HeightMillimeters[i] = heightMillimeters*(1-film) + w.levelMillimeters*film
	channels.AO[i] += (1 - channels.AO[i]) * film
}
