package resample

import (
	"math"

	"github.com/MitarashiDango/surface-texture-generator/internal/parallel"
)

const centerOfFirstCell = 0.5

type Tap struct {
	Cell   int
	Weight float32
}

func LatticeTaps(pixels int, cellsPerPixel float64, cellAt func(cell int) int) [][]Tap {
	taps := make([][]Tap, pixels)
	for pixel := range taps {
		start := float64(pixel)*cellsPerPixel - centerOfFirstCell
		end := float64(pixel+1)*cellsPerPixel - centerOfFirstCell
		for cell := int(math.Floor(start)); cell <= int(math.Ceil(end)); cell++ {
			center := float64(cell)
			weight := (integralOfInterpolationWeight(end-center) - integralOfInterpolationWeight(start-center)) / (end - start)
			taps[pixel] = append(taps[pixel], Tap{Cell: cellAt(cell), Weight: float32(weight)})
		}
	}
	return taps
}

func integralOfInterpolationWeight(offsetCells float64) float64 {
	switch {
	case offsetCells <= -1:
		return 0
	case offsetCells <= 0:
		return (offsetCells + 1) * (offsetCells + 1) / 2
	case offsetCells < 1:
		return 1 - (1-offsetCells)*(1-offsetCells)/2
	}
	return 1
}

func CubicLatticeTaps(pixels int, cellsPerPixel float64, cellAt func(cell int) int) [][]Tap {
	taps := make([][]Tap, pixels)
	for pixel := range taps {
		start := float64(pixel)*cellsPerPixel - centerOfFirstCell
		end := float64(pixel+1)*cellsPerPixel - centerOfFirstCell
		for cell := int(math.Floor(start)) - 1; cell <= int(math.Ceil(end))+1; cell++ {
			center := float64(cell)
			weight := (integralOfCatmullRomWeight(end-center) - integralOfCatmullRomWeight(start-center)) / (end - start)
			taps[pixel] = append(taps[pixel], Tap{Cell: cellAt(cell), Weight: float32(weight)})
		}
	}
	return taps
}

func integralOfCatmullRomWeight(offsetCells float64) float64 {
	switch {
	case offsetCells > 0:
		return 1 - integralOfCatmullRomWeight(-offsetCells)
	case offsetCells <= -2:
		return 0
	case offsetCells <= -1:
		fromEdge := offsetCells + 2
		return fromEdge * fromEdge * fromEdge * (3*fromEdge - 4) / 24
	}
	return 0.5 + offsetCells - offsetCells*offsetCells*offsetCells*(20+9*offsetCells)/24
}

func ImageTaps(pixels int, cellsPerPixel float64, cellAt func(cell int) int) [][]Tap {
	taps := make([][]Tap, pixels)
	for pixel := range taps {
		taps[pixel] = ImageTapsBetween(float64(pixel)*cellsPerPixel, float64(pixel+1)*cellsPerPixel, cellAt)
	}
	return taps
}

// ImageTapsBetween - 区間がセル 1 個より狭い場合は、平均する幅をセル 1 個分に広げる。
// 区間の幅のまま平均すると、画像を拡大したときにセルの境界が階段状に残るため。
func ImageTapsBetween(startCells, endCells float64, cellAt func(cell int) int) []Tap {
	center := (startCells + endCells) / 2
	halfWindow := math.Max(endCells-startCells, 1) / 2
	start, end := center-halfWindow, center+halfWindow

	var taps []Tap
	for cell := int(math.Floor(start)); float64(cell) < end; cell++ {
		covered := math.Min(end, float64(cell+1)) - math.Max(start, float64(cell))
		taps = append(taps, Tap{Cell: cellAt(cell), Weight: float32(covered / (end - start))})
	}
	return taps
}

func Rows(values []float32, cols int, tapsOfColumns, tapsOfRows [][]Tap) []float32 {
	rows := len(values) / cols
	width, height := len(tapsOfColumns), len(tapsOfRows)

	averagedAlongColumns := make([]float32, rows*width)
	parallel.Rows(rows, func(row int) {
		source := values[row*cols:][:cols]
		for x, taps := range tapsOfColumns {
			var sum float32
			for _, tap := range taps {
				sum += source[tap.Cell] * tap.Weight
			}
			averagedAlongColumns[row*width+x] = sum
		}
	})

	averaged := make([]float32, width*height)
	parallel.Rows(height, func(y int) {
		target := averaged[y*width:][:width]
		for _, tap := range tapsOfRows[y] {
			for x, value := range averagedAlongColumns[tap.Cell*width:][:width] {
				target[x] += value * tap.Weight
			}
		}
	})
	return averaged
}

func Wrap(index, count int) int {
	remainder := index % count
	if remainder < 0 {
		remainder += count
	}
	return remainder
}

func Clamp(index, count int) int {
	return min(max(index, 0), count-1)
}
