package surface

import (
	"math"

	"github.com/MitarashiDango/surface-texture-generator/internal/parallel"
	"github.com/MitarashiDango/surface-texture-generator/internal/resample"
)

const (
	grainMeters           = 0.008
	heightUnitMillimeters = 0.141

	directBlurMaxSigma = 4.0
	coarseBlurSigma    = 2.5
)

type randomStream uint64

const (
	streamHeightBands    randomStream = 100
	streamSpeckKind      randomStream = 200
	streamSpeckRowShift  randomStream = 201
	streamSpeckRowHeight randomStream = 202
	streamUniformGrains  randomStream = 400
	streamSmoothness     randomStream = 600
	streamAO             randomStream = 700
)

type randomSource struct {
	key uint64
}

func newRandomSource(seed int32, stream randomStream) randomSource {
	return randomSource{key: mix64(uint64(uint32(seed))<<32 | uint64(stream))}
}

func (s randomSource) uniform(col, row int) float64 {
	hash := mix64(s.key + uint64(uint32(int32(col))))
	hash = mix64(hash + uint64(uint32(int32(row))))
	return float64(hash>>11) / (1 << 53)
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

func heightNoiseMillimeters(seed int32, style NoiseStyle, intensity float64, cols, rows int) []float32 {
	height := make([]float32, cols*rows)
	for index, band := range noiseBandsOfStyle[style] {
		source := newRandomSource(seed, streamHeightBands+randomStream(index))
		amplitude := float32(band.weightUnits * intensity * heightUnitMillimeters)
		for cell, value := range bandNoise(source, cols, rows, band.sigmaCells) {
			height[cell] += value * amplitude
		}
	}
	return height
}

func bandNoise(source randomSource, cols, rows int, sigmaCells float64) []float32 {
	if sigmaCells <= directBlurMaxSigma {
		return blurredNoise(source, cols, rows, sigmaCells)
	}
	cellsPerCoarseCell := int(math.Round(sigmaCells / coarseBlurSigma))
	rightmostCoarseCol := (cols-1)/cellsPerCoarseCell + 1
	coarseCols := rightmostCoarseCol + 1
	coarseRows := max(1, int(math.Round(float64(rows)/float64(cellsPerCoarseCell))))
	coarse := blurredNoise(source, coarseCols, coarseRows, coarseBlurSigma)

	noise := make([]float32, cols*rows)
	parallel.Rows(rows, func(row int) {
		position := float64(row) * float64(coarseRows) / float64(rows)
		below := int(position)
		above := (below + 1) % coarseRows
		ratioV := float32(position - float64(below))
		for col := range cols {
			left := col / cellsPerCoarseCell
			ratioU := float32(col%cellsPerCoarseCell) / float32(cellsPerCoarseCell)
			lower := lerp(coarse[below*coarseCols+left], coarse[below*coarseCols+left+1], ratioU)
			upper := lerp(coarse[above*coarseCols+left], coarse[above*coarseCols+left+1], ratioU)
			noise[row*cols+col] = lerp(lower, upper, ratioV)
		}
	})
	return noise
}

func UniformGrainNoise(seed int32, grid Grid) []float32 {
	lattice := newGrainLattice(grid)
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

func blurredNoise(source randomSource, cols, rows int, sigmaCells float64) []float32 {
	kernel := gaussianKernel(sigmaCells)
	radius := len(kernel) / 2

	blurredAlongU := make([]float32, cols*rows)
	parallel.Rows(rows, func(row int) {
		white := make([]float32, cols+2*radius)
		for i := range white {
			white[i] = float32(source.uniform(i-radius, row)*2 - 1)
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
