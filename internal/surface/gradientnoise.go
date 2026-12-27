package surface

import "math"

// GradientNoise - 値をしきい値で区切り、その輪郭をまだらの形として使用するためのノイズ。
// SmoothNoise は格子点の値を補間するため、しきい値で区切ると、輪郭が格子に沿った水平と垂直の直線になる。
type GradientNoise struct {
	lattice grainLattice
	source  randomSource
}

func NewPeelingNoise(seed int32, index int, cellMeters SizeUV, tileLengthMeters float64) GradientNoise {
	rows := max(1, int(math.Round(tileLengthMeters/cellMeters.V)))
	return GradientNoise{
		lattice: grainLattice{
			cellGrid: cellGrid{rows: rows},
			cellU:    cellMeters.U,
			cellV:    tileLengthMeters / float64(rows),
		},
		source: newRandomSource(seed, streamPeeling+randomStream(index)),
	}
}

func (n *GradientNoise) At(u, v float64) float64 {
	x, y := u/n.lattice.cellU, v/n.lattice.cellV
	col, ratioU := cellAndEasedRatio(x)
	row, ratioV := cellAndEasedRatio(y)
	slopeFromCorner := func(col, row int) float64 {
		sin, cos := math.Sincos(2 * math.Pi * n.source.uniform(n.lattice.wrap(col, row)))
		return cos*(x-float64(col)) + sin*(y-float64(row))
	}
	lower := slopeFromCorner(col, row)*(1-ratioU) + slopeFromCorner(col+1, row)*ratioU
	upper := slopeFromCorner(col, row+1)*(1-ratioU) + slopeFromCorner(col+1, row+1)*ratioU
	return lower*(1-ratioV) + upper*ratioV
}
