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

// smallestDeviationOfPattern - セルが 1 個のみのタイルでも、パターンは float32 の丸め誤差によってわずかにばらつく。0 と比較すると、このばらつきがムラとして強められる。
const smallestDeviationOfPattern = 1e-6

// mostCellsWithoutVariation - 4 個以下のセルを折り返してぼかすと、残る変化が、ぼかしの範囲を打ち切ったことによる誤差と同程度まで小さくなる。
// この変化を標準化すると、誤差が模様として強められる。そのため、セル数がこの値以下の方向にはムラを変化させない。
const mostCellsWithoutVariation = 4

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

	cells := cellGrid{rows: cellsWrappingAround(cellsAlongV), tileableU: grid.TileableU}
	tapsV := resample.LatticeTaps(grid.Height, float64(cells.rows)/float64(grid.Height), func(cell int) int {
		return resample.Wrap(cell, cells.rows)
	})
	var tapsU [][]resample.Tap
	if grid.TileableU {
		cells.cols = cellsWrappingAround(cellsAlongU)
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
	standardize(pattern)
	return pattern
}

func cellsWrappingAround(cellsOfTile float64) int {
	cells := int(math.Round(cellsOfTile))
	if cells <= mostCellsWithoutVariation {
		return 1
	}
	return cells
}

func standardize(values []float32) {
	sum, sumOfSquares := 0.0, 0.0
	for _, value := range values {
		sum += float64(value)
	}
	average := sum / float64(len(values))
	for _, value := range values {
		distance := float64(value) - average
		sumOfSquares += distance * distance
	}
	deviation := math.Sqrt(sumOfSquares / float64(len(values)))
	if deviation < smallestDeviationOfPattern {
		clear(values)
		return
	}
	for i, value := range values {
		values[i] = float32((float64(value) - average) / deviation)
	}
}

func UndulationPattern(seed int32, index int, sizeMeters SizeUV, grid Grid) []float32 {
	return variationPattern(newRandomSource(seed, streamUndulation+randomStream(index)), sizeMeters, grid)
}
