package surface

import (
	"math"

	"github.com/MitarashiDango/surface-texture-generator/internal/imageio"
	"github.com/MitarashiDango/surface-texture-generator/internal/parallel"
	"github.com/MitarashiDango/surface-texture-generator/internal/resample"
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

type ExposureChange func(x, y int) float64

func Generate(config Config, seed int32, grid Grid) (Channels, *imageio.LoadFailure) {
	channels, failure := GenerateBaseWithExposureChange(config, seed, grid, nil)
	if failure != nil || config.Grooving == nil {
		return channels, failure
	}
	profile := config.Grooving.Profile(grid, seed)
	parallel.Rows(grid.Height, func(y int) {
		for x := range grid.Width {
			i := y*grid.Width + x
			groove := profile.At(x, y)
			channels.HeightMillimeters[i] -= groove.DepthMillimeters
			channels.AO[i] *= 1 - groove.Occlusion
		}
	})
	return channels, nil
}

func GenerateBaseWithExposureChange(config Config, seed int32, grid Grid, change ExposureChange) (Channels, *imageio.LoadFailure) {
	lattice := newGrainLattice(grid, config.GrainMillimeters)
	files := imageio.NewFiles()
	placement := &imagePlacement{seamBlend: config.SeamBlend, sizeMeters: config.ImageSizeMeters, grid: grid}
	channels := Channels{Grid: grid}
	shadeGain := float32(1)
	var stones stoneChannels

	var colorImage imageio.ColorRaster
	if config.Color.Source == ColorImage {
		var failure *imageio.LoadFailure
		colorImage, failure = files.Color(config.Color.Image)
		if failure != nil {
			return Channels{}, failure
		}
		linearize(colorImage)
		if config.Color.Flatten.Strength > 0 {
			flatten(colorImage, config.Color.Flatten)
		}
		if config.SeamBlend.U || config.SeamBlend.V {
			placement.seamCuts = newSeamCuts(guideOfColors(colorImage), config.SeamBlend)
		}
	}

	switch config.Height.Source {
	case HeightNone:
		channels.HeightMillimeters = make([]float32, grid.Width*grid.Height)
	case HeightNoise:
		noise := heightNoiseMillimeters(seed, config.Height.Style, config.Height.Intensity, lattice.cellGrid)
		heightScale := config.GrainMillimeters / DefaultGrainMillimeters
		averageOverPixels := lattice.averageOverPixels
		if config.Height.Interpolation == InterpolationCubic {
			averageOverPixels = lattice.averageCubicOverPixels
		}
		channels.HeightMillimeters = scaled(averageOverPixels(noise, grid), heightScale)
		shadeGain = float32(1 / heightScale)
	case HeightStones:
		stones = newStoneChannels(config, seed, grid, change)
		channels.HeightMillimeters = stones.heightMillimeters
	case HeightLuminance:
		relief := placement.place(heightFromLuminance(colorImage, config.Height.Invert))
		channels.HeightMillimeters = scaled(relief, config.Height.RangeMillimeters)
	case HeightImage:
		raster, failure := files.Scalar(config.Height.Image)
		if failure != nil {
			return Channels{}, failure
		}
		channels.HeightMillimeters = scaled(placement.place(raster), config.Height.RangeMillimeters)
	}

	switch {
	case config.Color.Source == ColorImage:
		channels.Color = placement.placeColor(colorImage)
	case config.Height.Source == HeightStones:
		channels.Color = colorsWithMean(config.Color.BaseColor.RGB().Linear(), stones.tones, grid)
	default:
		channels.Color = proceduralColor(config.Color, seed, lattice, grid, channels.HeightMillimeters, shadeGain)
	}

	var failure *imageio.LoadFailure
	channels.Smoothness, failure = scalarChannel(config.Smoothness, files, placement, func() []float32 {
		if config.Height.Source == HeightStones {
			return stones.smoothness
		}
		return constantWithNoise(proceduralSmoothness, smoothnessNoiseAmplitude, smoothnessNoiseSigma, newRandomSource(seed, streamSmoothness), lattice, grid)
	})
	if failure != nil {
		return Channels{}, failure
	}
	channels.AO, failure = scalarChannel(config.AO, files, placement, func() []float32 {
		if config.Height.Source == HeightStones {
			return stones.ao
		}
		return constantWithNoise(proceduralAO, aoNoiseAmplitude, aoNoiseSigma, newRandomSource(seed, streamAO), lattice, grid)
	})
	if failure != nil {
		return Channels{}, failure
	}
	applyVariations(config.Variations, seed, channels)
	return channels, nil
}

func scalarChannel(config Scalar, files *imageio.Files, placement *imagePlacement, procedural func() []float32) ([]float32, *imageio.LoadFailure) {
	if config.Source == ScalarProcedural {
		return procedural(), nil
	}
	raster, failure := files.Scalar(config.Image)
	if failure != nil {
		return nil, failure
	}
	values := placement.place(raster)
	for i, value := range values {
		values[i] = min(max(value, 0), 1)
	}
	return values, nil
}

func scaled(values []float32, factor float64) []float32 {
	for i := range values {
		values[i] *= float32(factor)
	}
	return values
}

func constantWithNoise(constant, amplitude float32, sigmaCells float64, source randomSource, lattice grainLattice, grid Grid) []float32 {
	noise := blurredNoise(source, lattice.cellGrid, sigmaCells)
	values := lattice.averageOverPixels(noise, grid)
	for i, value := range values {
		values[i] = constant + value*amplitude
	}
	return values
}

func proceduralColor(config Color, seed int32, lattice grainLattice, grid Grid, heightMillimeters []float32, shadeGain float32) []srgb.RGB {
	base := config.BaseColor.RGB()
	linearBase := base.Linear()
	linearBright := base.Add(srgb.RGB{R: brightSpeckOffset, G: brightSpeckOffset, B: brightSpeckOffset}).Linear()
	linearDark := base.Add(srgb.RGB{R: darkSpeckOffset, G: darkSpeckOffset, B: darkSpeckOffset}).Linear()
	bright, dark := speckLayers(config, seed, lattice, grid)
	redShift := float32(redShiftOfHue * config.SpeckHueVariation)
	blueShift := float32(blueShiftOfHue * config.SpeckHueVariation)
	meanHeight := mean(heightMillimeters)

	colors := make([]srgb.RGB, grid.Width*grid.Height)
	parallel.Rows(grid.Height, func(y int) {
		for i := y * grid.Width; i < (y+1)*grid.Width; i++ {
			color := base
			if bright.coverage[i] > 0 || dark.coverage[i] > 0 {
				mixed := linearBase.Scale(1 - bright.coverage[i] - dark.coverage[i]).
					Add(linearBright.Scale(bright.coverage[i])).
					Add(linearDark.Scale(dark.coverage[i]))
				if config.SpeckHueVariation > 0 {
					mixed.R += redShift * (linearBright.R*bright.hueTimesCoverage[i] + linearDark.R*dark.hueTimesCoverage[i])
					mixed.B += blueShift * (linearBright.B*bright.hueTimesCoverage[i] + linearDark.B*dark.hueTimesCoverage[i])
				}
				color = mixed.SRGB()
			}
			colors[i] = color.Add(shadePerMillimeter.Scale((heightMillimeters[i] - meanHeight) * shadeGain))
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

type speckLayer struct {
	coverage         []float32
	hueTimesCoverage []float32
}

func newSpeckLayer(pixels int, withHue bool) speckLayer {
	layer := speckLayer{coverage: make([]float32, pixels)}
	if withHue {
		layer.hueTimesCoverage = make([]float32, pixels)
	}
	return layer
}

func speckLayers(config Color, seed int32, lattice grainLattice, grid Grid) (bright, dark speckLayer) {
	withHue := config.SpeckHueVariation > 0
	bright = newSpeckLayer(grid.Width*grid.Height, withHue)
	dark = newSpeckLayer(grid.Width*grid.Height, withHue)
	kind := newRandomSource(seed, streamSpeckKind)
	hue := newRandomSource(seed, streamSpeckHue)
	shiftOfRow := newRandomSource(seed, streamSpeckRowShift)
	rowStarts := speckRowStarts(newRandomSource(seed, streamSpeckRowHeight), lattice.rows, grid.SizeV)

	colsReachingTheRightEdgeAfterTheShift := lattice.cols + 1
	for row := range lattice.rows {
		shift := shiftOfRow.uniform(0, row) * lattice.cellU
		for col := range colsReachingTheRightEdgeAfterTheShift {
			speckCol := col
			if lattice.tileableU {
				speckCol = resample.Wrap(col, lattice.cols)
			}
			var layer speckLayer
			switch selector := kind.uniform(speckCol, row); {
			case selector < config.BrightSpeckAmount:
				layer = bright
			case selector < config.BrightSpeckAmount+config.DarkSpeckAmount:
				layer = dark
			default:
				continue
			}
			startU := float64(col)*lattice.cellU - shift
			layer.addSpeck(signed(hue.uniform(speckCol, row)), grid, startU, startU+lattice.cellU, rowStarts[row], rowStarts[row+1])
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

func (l speckLayer) addSpeck(hue float64, grid Grid, startU, endU, startV, endV float64) {
	pixelU, pixelV := grid.PixelU(), grid.PixelV()
	firstX := max(0, int(math.Floor(startU/pixelU)))
	lastX := min(grid.Width-1, int(math.Floor(endU/pixelU)))
	firstY := max(0, int(math.Floor(startV/pixelV)))
	lastY := min(grid.Height-1, int(math.Floor(endV/pixelV)))
	for y := firstY; y <= lastY; y++ {
		ratioV := overlap(startV, endV, float64(y)*pixelV, float64(y+1)*pixelV) / pixelV
		for x := firstX; x <= lastX; x++ {
			ratioU := overlap(startU, endU, float64(x)*pixelU, float64(x+1)*pixelU) / pixelU
			l.coverage[y*grid.Width+x] += float32(ratioU * ratioV)
			if l.hueTimesCoverage != nil {
				l.hueTimesCoverage[y*grid.Width+x] += float32(ratioU * ratioV * hue)
			}
		}
	}
}

func overlap(start, end, otherStart, otherEnd float64) float64 {
	return max(0, min(end, otherEnd)-max(start, otherStart))
}
