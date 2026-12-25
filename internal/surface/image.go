package surface

import (
	"math"

	"github.com/MitarashiDango/surface-texture-generator/internal/imageio"
	"github.com/MitarashiDango/surface-texture-generator/internal/parallel"
	"github.com/MitarashiDango/surface-texture-generator/internal/resample"
	"github.com/MitarashiDango/surface-texture-generator/internal/srgb"
)

const (
	// flattenBlurPasses - 範囲の平均を 3 回適用すると、ぼかしの標準偏差が、平均する範囲の半幅とほぼ等しくなる。
	// 回数を変える場合は、標準偏差から半幅を求める式も変える必要がある。
	flattenBlurPasses          = 3
	deviationsPerFlattenRadius = 3

	floatingPointErrorMargin = 1e-9
)

type imagePlacement struct {
	seamBlend  SeamBlend
	sizeMeters SizeUV
	grid       Grid
}

func (p imagePlacement) place(raster imageio.Raster) []float32 {
	tile := tileable(raster, p.seamBlend)
	cellsPerMeterU := float64(tile.Width) / p.sizeMeters.U
	cellsPerMeterV := float64(tile.Height) / p.sizeMeters.V

	lastCellOnTheRoad := int(math.Ceil(p.grid.SizeU*cellsPerMeterU-floatingPointErrorMargin)) - 1
	tapsU := resample.ImageTaps(p.grid.Width, p.grid.PixelU()*cellsPerMeterU, func(cell int) int {
		if !p.grid.TileableU {
			cell = min(max(cell, 0), lastCellOnTheRoad)
		}
		return resample.Wrap(cell, tile.Width)
	})
	tapsV := resample.ImageTaps(p.grid.Height, p.grid.PixelV()*cellsPerMeterV, func(cell int) int {
		return resample.Wrap(cell, tile.Height)
	})
	return resample.Rows(tile.Values, tile.Width, tapsU, tapsV)
}

func (p imagePlacement) placeColor(linear imageio.ColorRaster) []srgb.RGB {
	r, g, b := p.place(linear.R), p.place(linear.G), p.place(linear.B)
	colors := make([]srgb.RGB, len(r))
	parallel.Rows(p.grid.Height, func(y int) {
		for i := y * p.grid.Width; i < (y+1)*p.grid.Width; i++ {
			colors[i] = srgb.LinearRGB{R: r[i], G: g[i], B: b[i]}.SRGB()
		}
	})
	return colors
}

func linearize(color imageio.ColorRaster) {
	parallel.Rows(color.R.Height, func(row int) {
		for i := row * color.R.Width; i < (row+1)*color.R.Width; i++ {
			linear := srgb.RGB{R: color.R.Values[i], G: color.G.Values[i], B: color.B.Values[i]}.Linear()
			color.R.Values[i], color.G.Values[i], color.B.Values[i] = linear.R, linear.G, linear.B
		}
	})
}

func flatten(linear imageio.ColorRaster, config Flatten) {
	width, height := linear.R.Width, linear.R.Height
	luminance := make([]float32, width*height)
	for i := range luminance {
		luminance[i] = imageio.Luminance(linear.R.Values[i], linear.G.Values[i], linear.B.Values[i])
	}
	meanLuminance := mean(luminance)
	halfWidthU := int(math.Round(config.RadiusRatio * float64(width) / deviationsPerFlattenRadius))
	halfWidthV := int(math.Round(config.RadiusRatio * float64(height) / deviationsPerFlattenRadius))
	unevenness := luminance
	blurWithinTheImage(unevenness, width, height, halfWidthU, halfWidthV)

	strength := float32(config.Strength)
	parallel.Rows(height, func(row int) {
		for i := row * width; i < (row+1)*width; i++ {
			if unevenness[i] == 0 {
				continue
			}
			gain := 1 + (meanLuminance/unevenness[i]-1)*strength
			linear.R.Values[i] *= gain
			linear.G.Values[i] *= gain
			linear.B.Values[i] *= gain
		}
	})
}

func blurWithinTheImage(values []float32, width, height, halfWidthU, halfWidthV int) {
	sumUpToRow := make([]float64, (height+1)*width)
	for range flattenBlurPasses {
		boxBlurAlongU(values, width, height, halfWidthU)
		boxBlurAlongV(values, sumUpToRow, width, height, halfWidthV)
	}
}

func boxBlurAlongU(values []float32, width, height, halfWidth int) {
	parallel.Rows(height, func(row int) {
		line := values[row*width:][:width]
		sumUpTo := make([]float64, width+1)
		for x, value := range line {
			sumUpTo[x+1] = sumUpTo[x] + float64(value)
		}
		for x := range line {
			first, end := max(x-halfWidth, 0), min(x+halfWidth+1, width)
			line[x] = float32((sumUpTo[end] - sumUpTo[first]) / float64(end-first))
		}
	})
}

func boxBlurAlongV(values []float32, sumUpToRow []float64, width, height, halfWidth int) {
	for row := range height {
		for x, value := range values[row*width:][:width] {
			sumUpToRow[(row+1)*width+x] = sumUpToRow[row*width+x] + float64(value)
		}
	}
	parallel.Rows(height, func(row int) {
		first, end := max(row-halfWidth, 0), min(row+halfWidth+1, height)
		for x := range width {
			values[row*width+x] = float32((sumUpToRow[end*width+x] - sumUpToRow[first*width+x]) / float64(end-first))
		}
	})
}

func heightFromLuminance(linear imageio.ColorRaster, invert bool) imageio.Raster {
	width, height := linear.R.Width, linear.R.Height
	luminance := make([]float32, width*height)
	parallel.Rows(height, func(row int) {
		for i := row * width; i < (row+1)*width; i++ {
			color := srgb.LinearRGB{R: linear.R.Values[i], G: linear.G.Values[i], B: linear.B.Values[i]}.SRGB()
			luminance[i] = imageio.Luminance(color.R, color.G, color.B)
		}
	})
	darkest, brightest := luminance[0], luminance[0]
	for _, value := range luminance {
		darkest, brightest = min(darkest, value), max(brightest, value)
	}
	if brightest == darkest {
		return imageio.Raster{Width: width, Height: height, Values: make([]float32, width*height)}
	}
	for i, value := range luminance {
		luminance[i] = (value - darkest) / (brightest - darkest)
		if invert {
			luminance[i] = 1 - luminance[i]
		}
	}
	return imageio.Raster{Width: width, Height: height, Values: luminance}
}

func tileable(raster imageio.Raster, blend SeamBlend) imageio.Raster {
	if blend.U {
		raster = blendedAcrossTheSeamAlongU(raster, overlapPixels(raster.Width, blend.OverlapRatio))
	}
	if blend.V {
		raster = blendedAcrossTheSeamAlongV(raster, overlapPixels(raster.Height, blend.OverlapRatio))
	}
	return raster
}

func overlapPixels(side int, ratio float64) int {
	return min(int(math.Round(float64(side)*ratio)), side/2)
}

func blendedAcrossTheSeamAlongU(raster imageio.Raster, overlap int) imageio.Raster {
	tile := imageio.Raster{Width: raster.Width - overlap, Height: raster.Height}
	tile.Values = make([]float32, tile.Width*tile.Height)
	weights := seamWeights(overlap)
	parallel.Rows(tile.Height, func(row int) {
		source := raster.Values[row*raster.Width:][:raster.Width]
		target := tile.Values[row*tile.Width:][:tile.Width]
		copy(target, source)
		start, end := source[:overlap], source[tile.Width:]
		startMean, endMean := mean(start), mean(end)
		for x, weight := range weights {
			target[x] = weight.blend(start[x], startMean, end[x], endMean)
		}
	})
	return tile
}

func blendedAcrossTheSeamAlongV(raster imageio.Raster, overlap int) imageio.Raster {
	width := raster.Width
	tile := imageio.Raster{Width: width, Height: raster.Height - overlap}
	tile.Values = make([]float32, tile.Width*tile.Height)
	copy(tile.Values, raster.Values)
	start, end := raster.Values[:overlap*width], raster.Values[tile.Height*width:]
	startMeans, endMeans := meansOfColumns(start, width), meansOfColumns(end, width)
	for row, weight := range seamWeights(overlap) {
		target := tile.Values[row*width:][:width]
		for x := range target {
			target[x] = weight.blend(start[row*width+x], startMeans[x], end[row*width+x], endMeans[x])
		}
	}
	return tile
}

func meansOfColumns(values []float32, width int) []float32 {
	sums := make([]float64, width)
	for i, value := range values {
		sums[i%width] += float64(value)
	}
	rows := len(values) / width
	means := make([]float32, width)
	for x, sum := range sums {
		means[x] = float32(sum / float64(rows))
	}
	return means
}

type seamWeight struct {
	start, end, detailGain float32
}

func seamWeights(overlap int) []seamWeight {
	weights := make([]seamWeight, overlap)
	for i := range weights {
		start := (float64(i) + 0.5) / float64(overlap)
		end := 1 - start
		weights[i] = seamWeight{
			start:      float32(start),
			end:        float32(end),
			detailGain: float32(1 / math.Sqrt(start*start+end*end)),
		}
	}
	return weights
}

// blend - 帯の平均からの差 (細かい模様) だけを、重みの二乗和の平方根で割って強める。
// 重みの和を 1 にするだけでは、互いに無関係な模様を混ぜた帯のコントラストが下がり、帯がぼやけて見える。
// 平均まで強めると、両端に共通する緩やかな明暗 (V 方向に伸びる轍など) が帯の中だけ濃くなる。
func (w seamWeight) blend(start, startMean, end, endMean float32) float32 {
	return startMean*w.start + endMean*w.end + ((start-startMean)*w.start+(end-endMean)*w.end)*w.detailGain
}
