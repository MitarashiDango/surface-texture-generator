package surface

import (
	"math"

	"github.com/MitarashiDango/surface-texture-generator/internal/parallel"
	"github.com/MitarashiDango/surface-texture-generator/internal/resample"
)

const (
	heightUnitMillimeters = 0.141

	directBlurMaxSigma = 4.0
	coarseBlurSigma    = 2.5
)

type randomStream uint64

const (
	streamHeightBands      randomStream = 100
	streamSpeckKind        randomStream = 200
	streamSpeckRowShift    randomStream = 201
	streamSpeckRowHeight   randomStream = 202
	streamSpeckHue         randomStream = 203
	streamCoarseStones     randomStream = 300
	streamFineStones       randomStream = 301
	streamUniformGrains    randomStream = 400
	streamStoneOutline     randomStream = 500
	streamSand             randomStream = 501
	streamDust             randomStream = 502
	streamStoneDrift       randomStream = 503
	streamSmoothness       randomStream = 600
	streamAO               randomStream = 700
	streamVariations       randomStream = 800
	streamSmoothNoise      randomStream = 900
	streamUndulation       randomStream = 1000
	streamPeeling          randomStream = 1100
	streamCracks           randomStream = 1200
	streamGrooveShared     randomStream = 1300
	streamGrooveIndividual randomStream = 1301
)

type randomSource struct {
	key uint64
}

func newRandomSource(seed int32, stream randomStream) randomSource {
	return randomSource{key: mix64(uint64(uint32(seed))<<32 | uint64(stream))}
}

func (s randomSource) uniform(col, row int) float64 {
	return float64(s.hash(col, row)>>11) / (1 << 53)
}

func (s randomSource) hash(col, row int) uint64 {
	return s.columnHash(col).atRow(row)
}

type columnHash uint64

func (s randomSource) columnHash(col int) columnHash {
	return columnHash(mix64(s.key + uint64(uint32(int32(col)))))
}

func (h columnHash) atRow(row int) uint64 {
	return mix64(uint64(h) + uint64(uint32(int32(row))))
}

func mix64(value uint64) uint64 {
	value += 0x9E3779B97F4A7C15
	value ^= value >> 30
	value *= 0xBF58476D1CE4E5B9
	value ^= value >> 27
	value *= 0x94D049BB133111EB
	value ^= value >> 31
	return value
}

type noiseBand struct {
	sigmaCells  float64
	weightUnits float64
}

var noiseBandsOfStyle = map[NoiseStyle][]noiseBand{
	NoiseSmooth:    {{1.5, 6}, {4, 8}, {12, 5}},
	NoiseStandard:  {{0.6, 22}, {2.5, 14}, {10, 10}, {40, 7}},
	NoiseAggregate: {{0.6, 26}, {1.5, 16}, {3, 13}, {10, 10}, {40, 7}},
	NoiseCoarse:    {{0.8, 24}, {3, 18}, {12, 12}, {50, 8}},
	NoiseWorn:      {{0.6, 28}, {2, 18}, {8, 14}, {40, 12}},
	NoiseConcrete:  {{0.5, 14}, {1.5, 10}, {6, 6}, {30, 4}},
}

func heightNoiseMillimeters(seed int32, style NoiseStyle, intensity float64, cells cellGrid) []float32 {
	height := make([]float32, cells.cols*cells.rows)
	for index, band := range noiseBandsOfStyle[style] {
		source := newRandomSource(seed, streamHeightBands+randomStream(index))
		amplitude := float32(band.weightUnits * intensity * heightUnitMillimeters)
		for cell, value := range bandNoise(source, cells, band.sigmaCells) {
			height[cell] += value * amplitude
		}
	}
	return height
}

func bandNoise(source randomSource, cells cellGrid, sigmaCells float64) []float32 {
	if sigmaCells <= directBlurMaxSigma {
		return blurredNoise(source, cells, sigmaCells)
	}
	cellsPerCoarseCell := int(math.Round(sigmaCells / coarseBlurSigma))
	coarse := cellGrid{rows: coarseCellsOfTile(cells.rows, cellsPerCoarseCell), tileableU: cells.tileableU}
	pointsV := pointsWrappingAround(cells.rows, coarse.rows)
	var pointsU []pointBetweenCells
	if cells.tileableU {
		coarse.cols = coarseCellsOfTile(cells.cols, cellsPerCoarseCell)
		pointsU = pointsWrappingAround(cells.cols, coarse.cols)
	} else {
		rightmostCoarseCol := (cells.cols-1)/cellsPerCoarseCell + 1
		coarse.cols = rightmostCoarseCol + 1
		pointsU = pointsWithoutWrapping(cells.cols, cellsPerCoarseCell)
	}
	coarseNoise := blurredNoise(source, coarse, coarseBlurSigma)

	noise := make([]float32, cells.cols*cells.rows)
	parallel.Rows(cells.rows, func(row int) {
		v := pointsV[row]
		below, above := coarseNoise[v.cell*coarse.cols:], coarseNoise[v.next*coarse.cols:]
		for col, u := range pointsU {
			lower := lerp(below[u.cell], below[u.next], u.ratio)
			upper := lerp(above[u.cell], above[u.next], u.ratio)
			noise[row*cells.cols+col] = lerp(lower, upper, v.ratio)
		}
	})
	return noise
}

func coarseCellsOfTile(cells, cellsPerCoarseCell int) int {
	return max(1, int(math.Round(float64(cells)/float64(cellsPerCoarseCell))))
}

type pointBetweenCells struct {
	cell, next int
	ratio      float32
}

func pointsWrappingAround(points, cells int) []pointBetweenCells {
	wrapping := make([]pointBetweenCells, points)
	for i := range wrapping {
		position := float64(i) * float64(cells) / float64(points)
		cell := int(position)
		wrapping[i] = pointBetweenCells{cell: cell, next: (cell + 1) % cells, ratio: float32(position - float64(cell))}
	}
	return wrapping
}

func pointsWithoutWrapping(points, pointsPerCell int) []pointBetweenCells {
	open := make([]pointBetweenCells, points)
	for i := range open {
		cell := i / pointsPerCell
		open[i] = pointBetweenCells{cell: cell, next: cell + 1, ratio: float32(i%pointsPerCell) / float32(pointsPerCell)}
	}
	return open
}

func UniformGrainNoise(seed int32, grid Grid) []float32 {
	lattice := newGrainLattice(grid, DefaultGrainMillimeters)
	source := newRandomSource(seed, streamUniformGrains)
	grains := make([]float32, lattice.cols*lattice.rows)
	parallel.Rows(lattice.rows, func(row int) {
		for col := range lattice.cols {
			grains[row*lattice.cols+col] = float32(source.uniform(col, row))
		}
	})
	return lattice.averageOverPixels(grains, grid)
}

func lerp(from, to, ratio float32) float32 {
	return from + (to-from)*ratio
}

func blurredNoise(source randomSource, cells cellGrid, sigmaCells float64) []float32 {
	cols, rows := cells.cols, cells.rows
	kernel := gaussianKernel(sigmaCells)
	radius := len(kernel) / 2

	blurredAlongU := make([]float32, cols*rows)
	parallel.Rows(rows, func(row int) {
		white := make([]float32, cols+2*radius)
		for i := range white {
			col := i - radius
			if cells.tileableU {
				col = resample.Wrap(col, cols)
			}
			white[i] = float32(source.uniform(col, row)*2 - 1)
		}
		for col := range cols {
			var sum float32
			for k, weight := range kernel {
				sum += white[col+k] * weight
			}
			blurredAlongU[row*cols+col] = sum
		}
	})

	blurred := make([]float32, cols*rows)
	parallel.Rows(rows, func(row int) {
		target := blurred[row*cols:][:cols]
		for k, weight := range kernel {
			sourceRow := resample.Wrap(row+k-radius, rows)
			for col, value := range blurredAlongU[sourceRow*cols:][:cols] {
				target[col] += value * weight
			}
		}
	})
	return blurred
}

func gaussianKernel(sigma float64) []float32 {
	radius := int(math.Ceil(sigma * 3))
	weights := make([]float64, 2*radius+1)
	sum := 0.0
	for i := range weights {
		distance := float64(i - radius)
		weights[i] = math.Exp(-distance * distance / (2 * sigma * sigma))
		sum += weights[i]
	}
	kernel := make([]float32, len(weights))
	for i, weight := range weights {
		kernel[i] = float32(weight / sum)
	}
	return kernel
}
