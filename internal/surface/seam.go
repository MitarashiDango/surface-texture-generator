package surface

import (
	"math"

	"github.com/MitarashiDango/surface-texture-generator/internal/imageio"
	"github.com/MitarashiDango/surface-texture-generator/internal/parallel"
)

const (
	fewestPixelsToChooseTheCut = 3
	centerOfTheBand            = 0.5
)

// seamCuts - 画像ごとに境界線を選ぶと色と法線の模様が帯の中でずれるため、1 枚のガイド画像から選んだ境界線をすべての画像で共有する。
type seamCuts struct {
	alongU, alongV cutPath
}

// guideOfColors - imageio.Luminance を使用すると、FMA が有効なビルドでは積と和が融合されて輝度の丸め結果が変わり、選ばれる境界線も変化する場合がある。
func guideOfColors(linear imageio.ColorRaster) imageio.Raster {
	guide := imageio.Raster{Width: linear.R.Width, Height: linear.R.Height, Values: make([]float32, len(linear.R.Values))}
	parallel.Rows(guide.Height, func(row int) {
		for i := row * guide.Width; i < (row+1)*guide.Width; i++ {
			guide.Values[i] = float32(0.299*linear.R.Values[i]) + float32(0.587*linear.G.Values[i]) + float32(0.114*linear.B.Values[i])
		}
	})
	return guide
}

func newSeamCuts(guide imageio.Raster, blend SeamBlend) *seamCuts {
	cuts := &seamCuts{}
	if blend.U {
		overlap := overlapPixels(guide.Width, blend.OverlapRatio)
		cuts.alongU = pathOfLeastError(detailDifferencesAlongU(guide, overlap), overlap)
		guide = joinedAlongU(guide, overlap, cuts.alongU)
	}
	if blend.V {
		overlap := overlapPixels(guide.Height, blend.OverlapRatio)
		cuts.alongV = pathOfLeastError(detailDifferencesAlongV(guide, overlap), overlap)
	}
	return cuts
}

func tileable(raster imageio.Raster, blend SeamBlend, cuts *seamCuts) imageio.Raster {
	if blend.U {
		raster = joinedAlongU(raster, overlapPixels(raster.Width, blend.OverlapRatio), cuts.alongU)
	}
	if blend.V {
		raster = joinedAlongV(raster, overlapPixels(raster.Height, blend.OverlapRatio), cuts.alongV)
	}
	return raster
}

func overlapPixels(side int, ratio float64) int {
	return min(int(math.Round(float64(side)*ratio)), side/2)
}

// cutPath - 解像度の異なる画像でも同じ場所で切るため、境界の位置を帯の幅に対する割合で保持する。
type cutPath []float64

func (p cutPath) cutAt(line, lines, overlap int) int {
	return int(math.Round(p[line*len(p)/lines] * float64(overlap)))
}

func detailDifferencesAlongU(raster imageio.Raster, overlap int) []float32 {
	differences := make([]float32, raster.Height*overlap)
	parallel.Rows(raster.Height, func(row int) {
		source := raster.Values[row*raster.Width:][:raster.Width]
		writeDetailDifferences(differences[row*overlap:][:overlap], source[:overlap], source[raster.Width-overlap:])
	})
	return differences
}

func detailDifferencesAlongV(raster imageio.Raster, overlap int) []float32 {
	width, firstRowOfTheEnd := raster.Width, raster.Height-overlap
	differences := make([]float32, width*overlap)
	parallel.Rows(width, func(column int) {
		start, end := make([]float32, overlap), make([]float32, overlap)
		for row := range overlap {
			start[row] = raster.Values[row*width+column]
			end[row] = raster.Values[(firstRowOfTheEnd+row)*width+column]
		}
		writeDetailDifferences(differences[column*overlap:][:overlap], start, end)
	})
	return differences
}

func writeDetailDifferences(target, start, end []float32) {
	startMean, endMean := mean(start), mean(end)
	for i := range target {
		target[i] = (end[i] - endMean) - (start[i] - startMean)
	}
}

func pathOfLeastError(detailDifferences []float32, overlap int) cutPath {
	if overlap < fewestPixelsToChooseTheCut {
		return cutPath{centerOfTheBand}
	}
	lines, center := len(detailDifferences)/overlap, overlap/2
	steps := make([]int8, len(detailDifferences))
	errors, nextErrors := make([]float64, overlap+1), make([]float64, overlap+1)
	for cut := range errors {
		errors[cut], nextErrors[cut] = math.Inf(1), math.Inf(1)
	}
	errors[center] = 0
	for line := 1; line < lines; line++ {
		differences, stepsOfLine := detailDifferences[line*overlap:][:overlap], steps[line*overlap:][:overlap]
		for cut := 1; cut < overlap; cut++ {
			least, step := errors[cut], int8(0)
			if errors[cut-1] < least {
				least, step = errors[cut-1], -1
			}
			if errors[cut+1] < least {
				least, step = errors[cut+1], 1
			}
			before, after := float64(differences[cut-1]), float64(differences[cut])
			// 積を型変換しないと、FMA が有効なビルドでは積と和が融合されて誤差の丸め結果が変わり、選ばれる経路も変化する場合がある。
			nextErrors[cut] = least + float64(before*before) + float64(after*after)
			stepsOfLine[cut] = step
		}
		errors, nextErrors = nextErrors, errors
	}

	path := make(cutPath, lines)
	cut := center
	for line := lines - 1; line >= 0; line-- {
		path[line] = float64(cut) / float64(overlap)
		cut += int(steps[line*overlap+cut])
	}
	return path
}

func joinedAlongU(raster imageio.Raster, overlap int, path cutPath) imageio.Raster {
	tile := imageio.Raster{Width: raster.Width - overlap, Height: raster.Height}
	tile.Values = make([]float32, tile.Width*tile.Height)
	parallel.Rows(tile.Height, func(row int) {
		source := raster.Values[row*raster.Width:][:raster.Width]
		target := tile.Values[row*tile.Width:][:tile.Width]
		copy(target, source)
		start, end := source[:overlap], source[tile.Width:]
		band := bandAcrossTheSeam{overlap: overlap, cut: path.cutAt(row, tile.Height, overlap), startMean: mean(start), endMean: mean(end)}
		for x := range overlap {
			target[x] = band.join(x, start[x], end[x])
		}
	})
	return tile
}

func joinedAlongV(raster imageio.Raster, overlap int, path cutPath) imageio.Raster {
	width := raster.Width
	tile := imageio.Raster{Width: width, Height: raster.Height - overlap}
	tile.Values = make([]float32, tile.Width*tile.Height)
	copy(tile.Values, raster.Values)
	start, end := raster.Values[:overlap*width], raster.Values[tile.Height*width:]
	startMeans, endMeans := meansOfColumns(start, width), meansOfColumns(end, width)
	bands := make([]bandAcrossTheSeam, width)
	for x := range bands {
		bands[x] = bandAcrossTheSeam{overlap: overlap, cut: path.cutAt(x, width, overlap), startMean: startMeans[x], endMean: endMeans[x]}
	}
	parallel.Rows(overlap, func(row int) {
		target := tile.Values[row*width:][:width]
		for x := range target {
			target[x] = bands[x].join(row, start[row*width+x], end[row*width+x])
		}
	})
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

type bandAcrossTheSeam struct {
	overlap, cut       int
	startMean, endMean float32
}

// join - 両端の模様を混ぜると、ひび割れなどの線が二重に写り、帯がぼやけて見える。そのため、混ぜるのは帯の平均のみとし、細かい模様は片方の端から取る。
func (b *bandAcrossTheSeam) join(position int, start, end float32) float32 {
	startShare := (float32(position) + 0.5) / float32(b.overlap)
	// 積を型変換しないと、FMA が有効なビルドでは積と和が融合されてつないだ値の丸め結果が変わる。V 方向の境界線は U 方向をつないだ値から選ばれるため、境界線も変化する場合がある。
	if position < b.cut {
		return end + float32((b.startMean-b.endMean)*startShare)
	}
	return start + float32((b.endMean-b.startMean)*(1-startShare))
}
