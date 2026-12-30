package surface

import (
	"math"
	"testing"
)

func TestRandomSourcePreservesCoordinateHashes(t *testing.T) {
	source := newRandomSource(-37, streamStoneOutline)
	for _, test := range []struct {
		col, row int
		want     uint64
	}{
		{-1, 3, 0x5874ca7ed3dda1fc},
		{3, -1, 0xee1bc338c1befcc5},
		{1 << 30, 7, 0x17f8dda93ec92af8},
		{0, 0, 0x16246955c8c61c33},
	} {
		if got := source.hash(test.col, test.row); got != test.want {
			t.Errorf("hash(%d, %d) = %#x; want %#x", test.col, test.row, got, test.want)
		}
	}
}

func TestValueNoiseInterpolatesBothComponentsAcrossCellBoundaries(t *testing.T) {
	for _, tileable := range []bool{false, true} {
		grid := Grid{SizeU: 0.125, SizeV: 0.0625, TileableU: tileable}
		n := valueNoise{lattice: newGrainLattice(grid, 15.625), source: newRandomSource(-37, streamStoneOutline)}
		for _, col := range []int{-1, 0, 7} {
			u := (float64(col) + 0.25) * n.lattice.cellU
			v := 3.75 * n.lattice.cellV
			first, second := n.at(u, v)

			_, ratioU := cellAndEasedRatio(0.25)
			_, ratioV := cellAndEasedRatio(0.75)
			var wantFirst, wantSecond float64
			for _, corner := range []struct {
				col, row int
				weight   float64
			}{
				{col, 3, (1 - ratioU) * (1 - ratioV)},
				{col + 1, 3, ratioU * (1 - ratioV)},
				{col, 4, (1 - ratioU) * ratioV},
				{col + 1, 4, ratioU * ratioV},
			} {
				hash := n.source.hash(n.lattice.wrap(corner.col, corner.row))
				wantFirst += float64(uint32(hash)) * corner.weight
				wantSecond += float64(hash>>32) * corner.weight
			}
			wantFirst = wantFirst/(1<<31) - 1
			wantSecond = wantSecond/(1<<31) - 1
			if first != wantFirst || second != wantSecond {
				t.Errorf("tileable U = %t, column %d: got (%v, %v), want (%v, %v)", tileable, col, first, second, wantFirst, wantSecond)
			}
		}
	}
}

func TestStoneAxisPrecomputesAtMost65536Samples(t *testing.T) {
	for _, test := range []struct {
		pixels, samples, want int
	}{
		{255, 257, 65535},
		{256, 256, 65536},
		{1, 65537, 0},
		{8192, 9, 0},
	} {
		calls := 0
		values := precomputeStoneAxis(test.pixels, test.samples, 1, func(float64) struct{} {
			calls++
			return struct{}{}
		})
		if len(values) != test.want || calls != test.want || (test.want == 0 && values != nil) {
			t.Errorf("%d × %d: got %d values (nil=%t) and %d calls; want %d of each", test.pixels, test.samples, len(values), values == nil, calls, test.want)
		}
	}
}

func TestPrecomputedStoneNoiseMatchesDirectSampling(t *testing.T) {
	grid := Grid{Width: 7, Height: 5, SizeU: 0.041, SizeV: 0.047, TileableU: true}
	model := newStoneModel(Config{GrainMillimeters: 8}, 42, grid)
	columns := precomputeStoneAxis(grid.Width, 3, grid.PixelU(), model.column)
	rows := precomputeStoneAxis(grid.Height, 5, grid.PixelV(), model.row)
	col, row := columns[5*3+1], rows[4*5+3]
	u := (5 + 1.5/3) * grid.PixelU()
	v := (4 + 3.5/5) * grid.PixelV()
	for _, test := range []struct {
		name  string
		noise valueNoise
		col   noiseColumn
		row   noiseRow
	}{
		{"sand", model.sand, col.sand, row.sand},
		{"dust", model.dust, col.dust, row.dust},
		{"outline", model.outline, col.outline, row.outline},
		{"drift", model.drift, col.drift, row.drift},
	} {
		a, b := interpolateNoise(test.col, test.row)
		wantA, wantB := test.noise.at(u, v)
		if a != wantA || b != wantB {
			t.Errorf("%s: got (%v, %v), want (%v, %v)", test.name, a, b, wantA, wantB)
		}
	}
}

func TestBinderHeightUsesSandAndDust(t *testing.T) {
	const u, v = 0.013, 0.021
	model := newStoneModel(Config{GrainMillimeters: 8}, 42, Grid{SizeU: 0.1, SizeV: 0.1})
	model.coarseStones.share, model.fineStones.share = 0, 0
	col, row := model.column(u), model.row(v)
	got := model.sampleAt(&col, &row, 0)
	sand, _ := model.sand.at(u, v)
	dust, _ := model.dust.at(u, v)
	want := float32(sandInBinderMillimeters*sand + dustInBinderMillimeters*dust)
	if got.heightMillimeters != want {
		t.Errorf("binder height = %v mm; want %v mm", got.heightMillimeters, want)
	}
}

func TestStoneHeightsMatchDirectSamplingInRowOrder(t *testing.T) {
	config := Config{GrainMillimeters: 8, Height: Height{Intensity: 1, Exposure: 0.7}}
	for _, test := range []struct {
		name               string
		grid               Grid
		samplesU, samplesV int
	}{
		{"both axes precomputed", Grid{Width: 7, Height: 5, SizeU: 0.041, SizeV: 0.047, TileableU: true}, 3, 5},
		{"direct U", Grid{Width: 256, Height: 1, SizeU: 131.08, SizeV: 0.008, TileableU: true}, 257, 4},
		{"direct V", Grid{Width: 1, Height: 256, SizeU: 0.008, SizeV: 131.08, TileableU: true}, 4, 257},
	} {
		grid := test.grid
		model := newStoneModel(config, 42, grid)
		got := newStoneChannels(config, 42, grid, nil)
		weight := 1 / float32(test.samplesU*test.samplesV)
		for index, height := range got.heightMillimeters {
			x, y := index%grid.Width, index/grid.Width
			var sum float32
			for j := range test.samplesV {
				row := model.row((float64(y) + (float64(j)+0.5)/float64(test.samplesV)) * grid.PixelV())
				for i := range test.samplesU {
					col := model.column((float64(x) + (float64(i)+0.5)/float64(test.samplesU)) * grid.PixelU())
					sum += model.sampleAt(&col, &row, config.Height.Exposure).heightMillimeters
				}
			}
			if want := sum * weight; math.Float32bits(height) != math.Float32bits(want) {
				t.Fatalf("%s: height at (%d, %d) = %v mm; want %v mm", test.name, x, y, height, want)
			}
		}
	}
}

func rootMeanSquareDifferenceOfRows(noise []float32, cols, rowA, rowB int) float64 {
	sum := 0.0
	for col := range cols {
		difference := float64(noise[rowA*cols+col]) - float64(noise[rowB*cols+col])
		sum += difference * difference
	}
	return math.Sqrt(sum / float64(cols))
}

func rootMeanSquareDifferenceOfColumns(noise []float32, cols, colA, colB int) float64 {
	rows := len(noise) / cols
	sum := 0.0
	for row := range rows {
		difference := float64(noise[row*cols+colA]) - float64(noise[row*cols+colB])
		sum += difference * difference
	}
	return math.Sqrt(sum / float64(rows))
}

func TestBandNoiseContinuesAcrossTheTileBoundaryAlongV(t *testing.T) {
	const cols, rows = 256, 100
	tests := []struct {
		name       string
		sigmaCells float64
	}{
		{"band blurred on the grain lattice", 4},
		{"band interpolated from a coarser lattice", 12},
	}
	for _, test := range tests {
		noise := bandNoise(newRandomSource(42, streamHeightBands), cellGrid{cols: cols, rows: rows}, test.sigmaCells)

		acrossBoundary := rootMeanSquareDifferenceOfRows(noise, cols, rows-1, 0)
		betweenNeighbors := rootMeanSquareDifferenceOfRows(noise, cols, 0, 1)
		if acrossBoundary == 0 || acrossBoundary > 1.5*betweenNeighbors {
			t.Errorf("%s: the noise changes by %v across the tile boundary, but by %v between neighboring rows", test.name, acrossBoundary, betweenNeighbors)
		}
	}
}

func TestBandNoiseOfATileableGridContinuesAcrossTheTileBoundaryAlongU(t *testing.T) {
	const cols, rows = 100, 256
	tests := []struct {
		name       string
		sigmaCells float64
	}{
		{"band blurred on the grain lattice", 4},
		{"band interpolated from a coarser lattice", 12},
	}
	for _, test := range tests {
		noise := bandNoise(newRandomSource(42, streamHeightBands), cellGrid{cols: cols, rows: rows, tileableU: true}, test.sigmaCells)

		acrossBoundary := rootMeanSquareDifferenceOfColumns(noise, cols, cols-1, 0)
		betweenNeighbors := rootMeanSquareDifferenceOfColumns(noise, cols, 0, 1)
		if acrossBoundary == 0 || acrossBoundary > 1.5*betweenNeighbors {
			t.Errorf("%s: the noise changes by %v across the tile boundary, but by %v between neighboring columns", test.name, acrossBoundary, betweenNeighbors)
		}
	}
}
