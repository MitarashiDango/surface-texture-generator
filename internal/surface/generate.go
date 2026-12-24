package surface

import (
	"errors"
	"math"

	"github.com/MitarashiDango/surface-texture-generator/internal/parallel"
	"github.com/MitarashiDango/surface-texture-generator/internal/srgb"
)

const (
	brightSpeckOffset      = 0.12
	darkSpeckOffset        = -0.09
	minSpeckRowHeightRatio = 0.5

	proceduralSmoothness     = 40.0 / 255
	smoothnessNoiseAmplitude = 14.0 / 255
	smoothnessNoiseSigma     = 2.0

	proceduralAO     = 248.0 / 255
	aoNoiseAmplitude = 5.0 / 255
	aoNoiseSigma     = 4.0
)

var shadePerMillimeter = srgb.RGB{R: 0.0278, G: 0.0264, B: 0.0244}

type Channels struct {
	Grid              Grid
	Color             []srgb.RGB
	HeightMillimeters []float32
	Smoothness        []float32
	AO                []float32
}

func Generate(config Config, seed int32, grid Grid) (Channels, error) {
	if config.UsesImage() {
		return Channels{}, errors.New("surface images are not implemented yet")
	}
	lattice := newGrainLattice(grid)
	height := proceduralHeight(config.Height, seed, lattice, grid)
	return Channels{
		Grid:              grid,
		Color:             proceduralColor(config.Color, seed, lattice, grid, height),
		HeightMillimeters: height,
		Smoothness:        constantWithNoise(proceduralSmoothness, smoothnessNoiseAmplitude, smoothnessNoiseSigma, newRandomSource(seed, streamSmoothness), lattice, grid),
		AO:                constantWithNoise(proceduralAO, aoNoiseAmplitude, aoNoiseSigma, newRandomSource(seed, streamAO), lattice, grid),
	}, nil
}

func proceduralHeight(config Height, seed int32, lattice grainLattice, grid Grid) []float32 {
	if config.Source == HeightNone {
		return make([]float32, grid.Width*grid.Height)
	}
	noise := heightNoiseMillimeters(seed, config.Style, config.Intensity, lattice.cols, lattice.rows)
	return lattice.averageOverPixels(noise, grid)
}

func constantWithNoise(constant, amplitude float32, sigmaCells float64, source randomSource, lattice grainLattice, grid Grid) []float32 {
	noise := blurredNoise(source, lattice.cols, lattice.rows, sigmaCells)
	values := lattice.averageOverPixels(noise, grid)
	for i, value := range values {
		values[i] = constant + value*amplitude
	}
	return values
}

func proceduralColor(config Color, seed int32, lattice grainLattice, grid Grid, heightMillimeters []float32) []srgb.RGB {
	base := config.BaseColor.RGB()
	linearBase := base.Linear()
	linearBright := base.Add(srgb.RGB{R: brightSpeckOffset, G: brightSpeckOffset, B: brightSpeckOffset}).Linear()
	linearDark := base.Add(srgb.RGB{R: darkSpeckOffset, G: darkSpeckOffset, B: darkSpeckOffset}).Linear()
	bright, dark := speckCoverage(seed, lattice, grid, config.BrightSpeckAmount, config.DarkSpeckAmount)
	meanHeight := mean(heightMillimeters)

	colors := make([]srgb.RGB, grid.Width*grid.Height)
	parallel.Rows(grid.Height, func(y int) {
		for i := y * grid.Width; i < (y+1)*grid.Width; i++ {
			color := base
			if bright[i] > 0 || dark[i] > 0 {
				color = linearBase.Scale(1 - bright[i] - dark[i]).
					Add(linearBright.Scale(bright[i])).
					Add(linearDark.Scale(dark[i])).
					SRGB()
			}
			colors[i] = color.Add(shadePerMillimeter.Scale(heightMillimeters[i] - meanHeight))
		}
	})
	return colors
}

func mean(values []float32) float32 {
	sum := 0.0
	for _, value := range values {
		sum += float64(value)
	}
	return float32(sum / float64(len(values)))
}

func speckCoverage(seed int32, lattice grainLattice, grid Grid, brightAmount, darkAmount float64) (bright, dark []float32) {
	bright = make([]float32, grid.Width*grid.Height)
	dark = make([]float32, grid.Width*grid.Height)
	kind := newRandomSource(seed, streamSpeckKind)
	shiftOfRow := newRandomSource(seed, streamSpeckRowShift)
	rowStarts := speckRowStarts(newRandomSource(seed, streamSpeckRowHeight), lattice.rows, grid.SizeV)

	colsReachingTheRightEdgeAfterTheShift := lattice.cols + 1
	for row := range lattice.rows {
		shift := shiftOfRow.uniform(0, row) * grainMeters
		for col := range colsReachingTheRightEdgeAfterTheShift {
			var coverage []float32
			switch selector := kind.uniform(col, row); {
			case selector < brightAmount:
				coverage = bright
			case selector < brightAmount+darkAmount:
				coverage = dark
			default:
				continue
			}
			startU := float64(col)*grainMeters - shift
			addCoverage(coverage, grid, startU, startU+grainMeters, rowStarts[row], rowStarts[row+1])
		}
	}
	return bright, dark
}

func speckRowStarts(source randomSource, rows int, sizeV float64) []float64 {
	starts := make([]float64, rows+1)
	for row := range rows {
		starts[row+1] = starts[row] + minSpeckRowHeightRatio + source.uniform(0, row)
	}
	scale := sizeV / starts[rows]
	for row := range starts {
		starts[row] *= scale
	}
	return starts
}

func addCoverage(coverage []float32, grid Grid, startU, endU, startV, endV float64) {
	pixelU, pixelV := grid.PixelU(), grid.PixelV()
	firstX := max(0, int(math.Floor(startU/pixelU)))
	lastX := min(grid.Width-1, int(math.Floor(endU/pixelU)))
	firstY := max(0, int(math.Floor(startV/pixelV)))
	lastY := min(grid.Height-1, int(math.Floor(endV/pixelV)))
	for y := firstY; y <= lastY; y++ {
		ratioV := overlap(startV, endV, float64(y)*pixelV, float64(y+1)*pixelV) / pixelV
		for x := firstX; x <= lastX; x++ {
			ratioU := overlap(startU, endU, float64(x)*pixelU, float64(x+1)*pixelU) / pixelU
			coverage[y*grid.Width+x] += float32(ratioU * ratioV)
		}
	}
}

func overlap(start, end, otherStart, otherEnd float64) float64 {
	return max(0, min(end, otherEnd)-max(start, otherStart))
}
