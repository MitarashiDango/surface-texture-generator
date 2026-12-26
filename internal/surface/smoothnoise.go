package surface

import "math"

type SmoothNoise struct {
	values valueNoise
}

func NewSmoothNoise(seed int32, index int, cellMeters SizeUV, tileLengthMeters float64) SmoothNoise {
	rows := max(1, int(math.Round(tileLengthMeters/cellMeters.V)))
	return SmoothNoise{values: valueNoise{
		lattice: grainLattice{
			cellGrid: cellGrid{rows: rows},
			cellU:    cellMeters.U,
			cellV:    tileLengthMeters / float64(rows),
		},
		source: newRandomSource(seed, streamSmoothNoise+randomStream(index)),
	}}
}

func (n *SmoothNoise) At(u, v float64) float64 {
	value, _ := n.values.at(u, v)
	return value
}
