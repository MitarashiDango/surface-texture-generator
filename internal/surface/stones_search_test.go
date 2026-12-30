package surface

import (
	"cmp"
	"math"
	"slices"
	"testing"

	"github.com/MitarashiDango/surface-texture-generator/internal/srgb"
)

type placedStone struct {
	hash                     uint64
	fromCenterU, fromCenterV float64
	distance, radius         float64
}

func stonesInSurroundingCells(layer *stoneLayer, u, v, stoneMeters float64) []placedStone {
	lattice := layer.lattice
	centerCol, centerRow := int(math.Floor(u/lattice.cellU)), int(math.Floor(v/lattice.cellV))
	var stones []placedStone
	for row := centerRow - 2; row <= centerRow+2; row++ {
		for col := centerCol - 2; col <= centerCol+2; col++ {
			hash := layer.source.hash(lattice.wrap(col, row))
			offsetU, offsetV, presence, radius := fourFractions(hash)
			if presence >= layer.share {
				continue
			}
			fromCenterU := (u - (float64(col)+0.5+signed(offsetU)*largestCenterOffset)*lattice.cellU) / stoneMeters
			fromCenterV := (v - (float64(row)+0.5+signed(offsetV)*largestCenterOffset)*lattice.cellV) / stoneMeters
			stones = append(stones, placedStone{
				hash:        hash,
				fromCenterU: fromCenterU,
				fromCenterV: fromCenterV,
				distance:    math.Hypot(fromCenterU, fromCenterV),
				radius:      smallestRadius + (largestRadius-smallestRadius)*radius,
			})
		}
	}
	return stones
}

func nearestOf(stones []placedStone) nearestStone {
	byDistance := slices.SortedFunc(slices.Values(stones), func(a, b placedStone) int { return cmp.Compare(a.distance, b.distance) })
	nearest, second := byDistance[0], byDistance[1]
	return nearestStone{
		hash:           nearest.hash,
		distanceInside: min((second.distance-nearest.distance)/2, nearest.radius-nearest.distance) - halfGapWidth,
		fromCenterU:    nearest.fromCenterU,
		fromCenterV:    nearest.fromCenterV,
	}
}

func sameNearestStone(a, b nearestStone) bool {
	const tolerance = 1e-9
	return a.hash == b.hash &&
		math.Abs(a.distanceInside-b.distanceInside) <= tolerance &&
		math.Abs(a.fromCenterU-b.fromCenterU) <= tolerance &&
		math.Abs(a.fromCenterV-b.fromCenterV) <= tolerance
}

func TestNearestStoneIsTheNearestOfAllStonesInTheSurroundingCells(t *testing.T) {
	const grainMillimeters, stoneMeters = 8, 0.008
	const pointsPerSide = 100
	tests := []struct {
		name  string
		grid  Grid
		share float64
	}{
		{"surface with a left and a right edge", Grid{SizeU: 0.1, SizeV: 0.08}, coarseStoneShare},
		{"surface tileable along U", Grid{SizeU: 0.1, SizeV: 0.08, TileableU: true}, coarseStoneShare},
		{"tile of a single cell", Grid{SizeU: 0.008, SizeV: 0.008, TileableU: true}, 1},
		{"tile of two by three cells", Grid{SizeU: 0.016, SizeV: 0.024, TileableU: true}, 1},
		{"cells wider than high", Grid{SizeU: 0.0198, SizeV: 0.1, TileableU: true}, coarseStoneShare},
		{"cells higher than wide", Grid{SizeU: 0.1, SizeV: 0.0198, TileableU: true}, coarseStoneShare},
	}
	for _, test := range tests {
		layer := stoneLayer{
			lattice: newGrainLattice(test.grid, grainMillimeters),
			source:  newRandomSource(42, streamCoarseStones),
			share:   test.share,
		}
		for i := range pointsPerSide {
			for j := range pointsPerSide {
				u := (1.5*float64(i)/pointsPerSide - 0.25) * test.grid.SizeU
				v := (1.5*float64(j)/pointsPerSide - 0.25) * test.grid.SizeV

				got := layer.nearestStone(u, v, stoneMeters)

				want := nearestOf(stonesInSurroundingCells(&layer, u, v, stoneMeters))
				if !sameNearestStone(got, want) {
					t.Fatalf("%s: the nearest stone at (%v, %v) is %+v; want %+v", test.name, u, v, got, want)
				}
			}
		}
	}
}

func TestNearestStonePrefersTheLowerRowWhenAdjacentRowsAreEquidistant(t *testing.T) {
	const grainMillimeters = 7.8125
	const stoneMeters = grainMillimeters / 1000
	const u, v = 0.003420114517211914, 0.003446638584136963
	layer := stoneLayer{
		lattice: newGrainLattice(Grid{SizeU: 0.125, SizeV: 0.125, TileableU: true}, grainMillimeters),
		source:  newRandomSource(160, streamCoarseStones),
		share:   coarseStoneShare,
	}
	lower := layer.source.hash(layer.lattice.wrap(0, -1))
	upper := layer.source.hash(layer.lattice.wrap(0, 1))
	stones := stonesInSurroundingCells(&layer, u, v, stoneMeters)
	slices.SortStableFunc(stones, func(a, b placedStone) int { return cmp.Compare(a.distance, b.distance) })
	if len(stones) < 2 || stones[0].distance != stones[1].distance || stones[0].hash != lower || stones[1].hash != upper {
		t.Fatal("expected the stones in (0, -1) and (0, 1) to tie for nearest")
	}

	got := layer.nearestStone(u, v, stoneMeters)
	if got.hash != lower {
		t.Fatalf("nearest stone hash = %d; want %d from (0, -1)", got.hash, lower)
	}
}

func TestNearestStoneWhenRevisitingCellsAcrossTileBoundaries(t *testing.T) {
	const stoneMeters = 0.008
	layer := stoneLayer{
		lattice: newGrainLattice(Grid{SizeU: 0.136, SizeV: 0.152, TileableU: true}, 8),
		source:  newRandomSource(42, streamFineStones),
		share:   fineStoneShare,
	}
	for _, cell := range []struct{ col, row int }{
		{0, 0}, {0, -1}, {0, 0},
		{8, 0}, {0, 0}, {0, -8}, {0, 0}, {-8, 8}, {0, 0},
	} {
		u := (float64(cell.col) + 0.5) * stoneMeters
		v := (float64(cell.row) + 0.5) * stoneMeters

		got := layer.nearestStone(u, v, stoneMeters)

		want := nearestOf(stonesInSurroundingCells(&layer, u, v, stoneMeters))
		if !sameNearestStone(got, want) {
			t.Fatalf("cell (%d, %d): nearest stone = %+v; want %+v", cell.col, cell.row, got, want)
		}
	}
}

func TestLayerWithoutStonesLeavesTheSurfaceBelowUnchanged(t *testing.T) {
	model := stoneModel{grainMeters: 0.008}
	withoutStones := stoneLayer{
		lattice:         newGrainLattice(Grid{SizeU: 0.1, SizeV: 0.08}, 8),
		source:          newRandomSource(42, streamCoarseStones),
		size:            1,
		share:           0,
		riseMillimeters: coarseStoneRiseMillimeters,
	}
	below := stoneSample{
		heightMillimeters: 0.1,
		tone:              srgb.LinearRGB{R: 0.6, G: 0.5, B: 0.4},
		smoothness:        0.2,
		ao:                0.9,
	}

	sample, covered := model.cover(below, &withoutStones, 0.05, 0.04, 0, 0)

	if covered || sample != below {
		t.Errorf("the layer covers the surface: %v, and changes it from %+v to %+v; want it uncovered and unchanged", covered, below, sample)
	}
}
