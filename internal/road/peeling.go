package road

import (
	"math"
	"slices"

	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
)

const (
	widePatchMeters = 0.08
	finePatchMeters = 0.03
	widePatchWeight = 4.2
	finePatchWeight = 2.8

	rankWidthOfPaintEdge  = 0.1
	mostSamplesForRanking = 1 << 16
)

// smallestDeviationOfReliefMillimeters - 一様な高さ画像の高さは、float32 の丸め誤差によってわずかにばらつく。0 と比較すると、このばらつきを下地の凹凸として扱い、剥がれる場所が画像の境界に沿って途切れる。
const smallestDeviationOfReliefMillimeters = 1e-4

type peeling struct {
	strength            float32
	grid                surface.Grid
	heightWeight        float64
	widePatches         surface.GradientNoise
	finePatches         surface.GradientNoise
	sortedPeelabilities []float64
}

func newPeeling(config Config, grid surface.Grid, surfaceHeightMillimeters []float32) *peeling {
	if config.Weathering.LinePeeling == 0 {
		return nil
	}
	patches := func(index int, meters float64) surface.GradientNoise {
		return surface.NewPeelingNoise(config.Seed, index, surface.SizeUV{U: meters, V: meters}, grid.SizeV)
	}
	p := &peeling{
		strength:    float32(config.Weathering.LinePeeling),
		grid:        grid,
		widePatches: patches(0, widePatchMeters),
		finePatches: patches(1, finePatchMeters),
	}
	if deviation := deviationOf(surfaceHeightMillimeters); deviation > smallestDeviationOfReliefMillimeters {
		p.heightWeight = 1 / deviation
	}
	p.sortedPeelabilities = p.samplePeelabilities(surfaceHeightMillimeters)
	slices.Sort(p.sortedPeelabilities)
	return p
}

func deviationOf(values []float32) float64 {
	mean, sum := float64(meanOf(values)), 0.0
	for _, value := range values {
		distance := float64(value) - mean
		sum += distance * distance
	}
	return math.Sqrt(sum / float64(len(values)))
}

func (p *peeling) samplePeelabilities(surfaceHeightMillimeters []float32) []float64 {
	pixelsPerSample := float64(len(surfaceHeightMillimeters)) / mostSamplesForRanking
	// 標本がすべての列と行を均等に通らないと、ノイズの格子と標本の間隔が揃う解像度で順位が偏り、平均の被覆率が `1 − 摩耗` からずれる。
	stride := smallestCoprime(p.grid.Width, int(math.Ceil(pixelsPerSample)))
	var samples []float64
	for i := 0; i < len(surfaceHeightMillimeters); i += stride {
		samples = append(samples, p.peelabilityAt(i%p.grid.Width, i/p.grid.Width, surfaceHeightMillimeters[i]))
	}
	return samples
}

func smallestCoprime(number, atLeast int) int {
	candidate := atLeast
	for greatestCommonDivisor(number, candidate) > 1 {
		candidate++
	}
	return candidate
}

func greatestCommonDivisor(a, b int) int {
	for b > 0 {
		a, b = b, a%b
	}
	return a
}

func (p *peeling) peelabilityAt(x, y int, surfaceHeightMillimeters float32) float64 {
	u, v := (float64(x)+0.5)*p.grid.PixelU(), (float64(y)+0.5)*p.grid.PixelV()
	return p.heightWeight*float64(surfaceHeightMillimeters) +
		widePatchWeight*p.widePatches.At(u, v) +
		finePatchWeight*p.finePatches.At(u, v)
}

func (p *peeling) at(x, y int, surfaceHeightMillimeters float32) localPeeling {
	lower, _ := slices.BinarySearch(p.sortedPeelabilities, p.peelabilityAt(x, y, surfaceHeightMillimeters))
	return localPeeling{
		strength: p.strength,
		rank:     (float32(lower) + 0.5) / float32(len(p.sortedPeelabilities)+1),
	}
}

type localPeeling struct {
	strength float32
	rank     float32
}

func (p localPeeling) localWear(meanWear float32) float32 {
	if p.strength == 0 {
		return meanWear
	}
	peeledWear := 1 - paintCoverageAtRank(p.rank, 1-meanWear)
	return meanWear + p.strength*(peeledWear-meanWear)
}

func paintCoverageAtRank(rank, meanCoverage float32) float32 {
	const halfEdge = rankWidthOfPaintEdge / 2
	rankOfHalfCoverage := meanCoverage
	// 塗膜の縁の傾斜が順位の 0〜1 の範囲からはみ出す場合、meanCoverage のままでは平均の被覆率が meanCoverage と一致しない。
	switch {
	case meanCoverage < halfEdge:
		rankOfHalfCoverage = squareRoot(2*rankWidthOfPaintEdge*meanCoverage) - halfEdge
	case meanCoverage > 1-halfEdge:
		rankOfHalfCoverage = 1 + halfEdge - squareRoot(2*rankWidthOfPaintEdge*(1-meanCoverage))
	}
	return min(max((rankOfHalfCoverage-rank)/rankWidthOfPaintEdge+0.5, 0), 1)
}

func squareRoot(value float32) float32 {
	return float32(math.Sqrt(float64(value)))
}
