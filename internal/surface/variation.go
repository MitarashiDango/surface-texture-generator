package surface

import (
	"math"

	"github.com/MitarashiDango/surface-texture-generator/internal/parallel"
	"github.com/MitarashiDango/surface-texture-generator/internal/resample"
)

// blurDeviationsPerVariation - ガウス関数でぼかしたノイズが平均値をまたぐ間隔は、平均するとぼかしの標準偏差の π√2 倍になる。
// 明るい部分と暗い部分が入れ替わるこの間隔を、ムラの大きさとして扱う。
const blurDeviationsPerVariation = math.Pi * math.Sqrt2

// cellsBeyondEachEdge - ピクセルへの補間は、下地の端から半セル外側のセルまで参照する。
// 端のセルで打ち切ると、端から半セルの範囲でムラが U 方向に変化しなくなる。
const cellsBeyondEachEdge = 1

func applyVariations(variations []Variation, seed int32, channels Channels) {
	grid := channels.Grid
	var colorChange, smoothnessChange []float32
	for index, variation := range variations {
		source := newRandomSource(seed, streamVariations+randomStream(index))
		pattern := variationPattern(source, variation.SizeMeters, grid)
		colorChange = withPatternAdded(colorChange, pattern, variation.ColorStrength)
		smoothnessChange = withPatternAdded(smoothnessChange, pattern, variation.SmoothnessStrength)
	}
	if colorChange != nil {
		parallel.Rows(grid.Height, func(y int) {
			for i := y * grid.Width; i < (y+1)*grid.Width; i++ {
				channels.Color[i] = channels.Color[i].Linear().Scale(1 + colorChange[i]).SRGB()
			}
		})
	}
	if smoothnessChange != nil {
		parallel.Rows(grid.Height, func(y int) {
			for i := y * grid.Width; i < (y+1)*grid.Width; i++ {
				channels.Smoothness[i] = min(max(channels.Smoothness[i]+smoothnessChange[i], 0), 1)
			}
		})
	}
}

func withPatternAdded(change, pattern []float32, strength float64) []float32 {
	if strength == 0 {
		return change
	}
	if change == nil {
		change = make([]float32, len(pattern))
	}
	for i, value := range pattern {
		change[i] += value * float32(strength)
	}
	return change
}

func variationPattern(source randomSource, sizeMeters SizeUV, grid Grid) []float32 {
	cellsPerVariation := coarseBlurSigma * blurDeviationsPerVariation
	cellsAlongU := grid.SizeU / sizeMeters.U * cellsPerVariation
	cellsAlongV := grid.SizeV / sizeMeters.V * cellsPerVariation

	cells := cellGrid{rows: max(1, int(math.Round(cellsAlongV))), tileableU: grid.TileableU}
	tapsV := resample.LatticeTaps(grid.Height, float64(cells.rows)/float64(grid.Height), func(cell int) int {
		return resample.Wrap(cell, cells.rows)
	})
	var tapsU [][]resample.Tap
	if grid.TileableU {
		cells.cols = max(1, int(math.Round(cellsAlongU)))
		tapsU = resample.LatticeTaps(grid.Width, float64(cells.cols)/float64(grid.Width), func(cell int) int {
			return resample.Wrap(cell, cells.cols)
		})
	} else {
		cells.cols = int(math.Ceil(cellsAlongU)) + 2*cellsBeyondEachEdge
		tapsU = resample.LatticeTaps(grid.Width, cellsAlongU/float64(grid.Width), func(cell int) int {
			return cell + cellsBeyondEachEdge
		})
	}

	pattern := resample.Rows(blurredNoise(source, cells, coarseBlurSigma), cells.cols, tapsU, tapsV)
	offset, gain := mean(pattern), float32(1/deviationOfBlurredNoise(cells, coarseBlurSigma))
	for i, value := range pattern {
		pattern[i] = (value - offset) * gain
	}
	return pattern
}

func deviationOfBlurredNoise(cells cellGrid, sigmaCells float64) float64 {
	kernel := gaussianKernel(sigmaCells)
	weightsAlongU := kernel
	if cells.tileableU {
		weightsAlongU = weightsWrappedAround(kernel, cells.cols)
	}
	weightsAlongV := weightsWrappedAround(kernel, cells.rows)

	deviationOfNoiseBetweenMinusOneAndOne := 1 / math.Sqrt(3)
	return deviationOfNoiseBetweenMinusOneAndOne * math.Sqrt(sumOfSquares(weightsAlongU)*sumOfSquares(weightsAlongV))
}

func weightsWrappedAround(kernel []float32, cells int) []float32 {
	wrapped := make([]float32, cells)
	for i, weight := range kernel {
		wrapped[i%cells] += weight
	}
	return wrapped
}

func sumOfSquares(values []float32) float64 {
	sum := 0.0
	for _, value := range values {
		sum += float64(value) * float64(value)
	}
	return sum
}

func UndulationPattern(seed int32, index int, sizeMeters SizeUV, grid Grid) []float32 {
	return variationPattern(newRandomSource(seed, streamUndulation+randomStream(index)), sizeMeters, grid)
}
