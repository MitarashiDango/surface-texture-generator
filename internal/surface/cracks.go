package surface

import (
	"math"
	"slices"

	"github.com/MitarashiDango/surface-texture-generator/internal/parallel"
	"github.com/MitarashiDango/surface-texture-generator/internal/resample"
)

const (
	largestCrackPointOffset = 0.4

	wideBendRatio             = 0.2
	middleBendCellMillimeters = 35.0
	middleBendMillimeters     = 5.0
	fineBendCellMillimeters   = 10.0
	fineBendMillimeters       = 1.2

	crackWidthCellMillimeters = 60.0
	crackWidthVariation       = 0.5

	taperOfCrackedArea = 0.5
)

var crackedAreaMeters = SizeUV{U: 1.2, V: 1.92}

type CrackShape struct {
	Amount      float64
	SizeMeters  float64
	WidthMeters float64
}

func CrackCoverage(seed int32, shape CrackShape, grid Grid) []float32 {
	net := newCrackNet(seed, shape.SizeMeters, grid)
	pixelMeters := math.Sqrt(grid.PixelU() * grid.PixelV())

	// 被覆率の配列を別に確保すると 4096 × 4096 で 64 MB 余分に使用するため、細まり係数の配列に上書きする。
	coverage := taperOfCracks(seed, shape.Amount, grid)
	parallel.Rows(grid.Height, func(y int) {
		v := (float64(y) + 0.5) * grid.PixelV()
		for x := range grid.Width {
			i := y*grid.Width + x
			taper := float64(coverage[i])
			if taper == 0 {
				continue
			}
			u := (float64(x) + 0.5) * grid.PixelU()
			variation, _ := net.widthNoise.at(u, v)
			width := shape.WidthMeters * taper * (1 + crackWidthVariation*variation)
			bentU, bentV := net.bent(u, v)
			distance := net.distanceToBorder(bentU, bentV, (width+pixelMeters)/2)
			coverage[i] = float32(overlap(distance-pixelMeters/2, distance+pixelMeters/2, -width/2, width/2) / pixelMeters)
		}
	})
	return coverage
}

func taperOfCracks(seed int32, amount float64, grid Grid) []float32 {
	if amount == 1 {
		return slices.Repeat([]float32{1}, grid.Width*grid.Height)
	}
	pattern := variationPattern(newRandomSource(seed, streamCracks+5), crackedAreaMeters, grid)
	threshold := thresholdExceededBy(amount, pattern, grid)
	for i, value := range pattern {
		pattern[i] = float32(smoothstep(0, taperOfCrackedArea, float64(value-threshold)))
	}
	return pattern
}

func thresholdExceededBy(share float64, values []float32, grid Grid) float32 {
	stride := resample.StrideForRanking(grid.Width, grid.Height)
	var samples []float32
	for i := 0; i < len(values); i += stride {
		samples = append(samples, values[i])
	}
	slices.Sort(samples)
	return samples[int((1-share)*float64(len(samples)-1))]
}

type crackNet struct {
	lattice    grainLattice
	source     randomSource
	bends      [3]crackBend
	widthNoise valueNoise
}

type crackBend struct {
	noise  valueNoise
	meters float64
}

func newCrackNet(seed int32, sizeMeters float64, grid Grid) crackNet {
	noise := func(index int, cellMillimeters float64) valueNoise {
		return valueNoise{lattice: newGrainLattice(grid, cellMillimeters), source: newRandomSource(seed, streamCracks+randomStream(index))}
	}
	sizeMillimeters := sizeMeters * 1000
	return crackNet{
		lattice: newGrainLattice(grid, sizeMillimeters),
		source:  newRandomSource(seed, streamCracks),
		bends: [3]crackBend{
			{noise(1, sizeMillimeters), wideBendRatio * sizeMeters},
			{noise(2, middleBendCellMillimeters), middleBendMillimeters / 1000},
			{noise(3, fineBendCellMillimeters), fineBendMillimeters / 1000},
		},
		widthNoise: noise(4, crackWidthCellMillimeters),
	}
}

func (n *crackNet) bent(u, v float64) (bentU, bentV float64) {
	bentU, bentV = u, v
	for i := range n.bends {
		bendU, bendV := n.bends[i].noise.at(u, v)
		bentU += bendU * n.bends[i].meters
		bentV += bendV * n.bends[i].meters
	}
	return bentU, bentV
}

type crackPoint struct {
	awayU, awayV float64
	squared      float64
}

// distanceToBorder - 最も近い 2 点との距離差の半分を境界までの距離とすると、ひび割れの幅が区画辺の中央と端で変わるため、垂直二等分線までの距離を求める。
// 境界が reach より遠い場合は不要な点の計算を省くため、戻り値が reach より大きいことのみを保証する。
func (n *crackNet) distanceToBorder(u, v, reach float64) float64 {
	cellU, cellV := n.lattice.cellU, n.lattice.cellV
	centerCol, centerRow := int(math.Floor(u/cellU)), int(math.Floor(v/cellV))

	var found [len(closestCellsFirst) * len(closestCellsFirst)]crackPoint
	points := found[:0]
	nearest, farthestSquared := crackPoint{squared: math.MaxFloat64}, math.MaxFloat64
	for _, stepCol := range closestCellsFirst {
		col := centerCol + stepCol
		cellCenterU := (float64(col)+0.5)*cellU - u
		leastDistanceU := max(math.Abs(cellCenterU)-largestCrackPointOffset*cellU, 0)
		if leastDistanceU*leastDistanceU > farthestSquared {
			continue
		}
		for _, stepRow := range closestCellsFirst {
			row := centerRow + stepRow
			cellCenterV := (float64(row)+0.5)*cellV - v
			leastDistanceV := max(math.Abs(cellCenterV)-largestCrackPointOffset*cellV, 0)
			if leastDistanceU*leastDistanceU+leastDistanceV*leastDistanceV > farthestSquared {
				continue
			}
			offsetU, offsetV, _, _ := fourFractions(n.source.hash(n.lattice.wrap(col, row)))
			awayU := cellCenterU + signed(offsetU)*largestCrackPointOffset*cellU
			awayV := cellCenterV + signed(offsetV)*largestCrackPointOffset*cellV
			point := crackPoint{awayU: awayU, awayV: awayV, squared: awayU*awayU + awayV*awayV}
			points = append(points, point)
			if point.squared < nearest.squared {
				nearest = point
				farthest := math.Sqrt(nearest.squared) + 2*reach
				farthestSquared = farthest * farthest
			}
		}
	}

	distance := math.MaxFloat64
	for _, point := range points {
		if point == nearest {
			continue
		}
		betweenU, betweenV := point.awayU-nearest.awayU, point.awayV-nearest.awayV
		between := math.Sqrt(betweenU*betweenU + betweenV*betweenV)
		distance = min(distance, (point.squared-nearest.squared)/(2*between))
	}
	return distance
}
