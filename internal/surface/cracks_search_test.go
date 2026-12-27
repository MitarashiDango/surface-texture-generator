package surface

import (
	"math"
	"slices"
	"testing"
)

type placedCrackPoint struct {
	u, v, distance float64
}

func crackPointsInSurroundingCells(net *crackNet, u, v float64) []placedCrackPoint {
	const cellsAround = 5
	lattice := net.lattice
	centerCol, centerRow := int(math.Floor(u/lattice.cellU)), int(math.Floor(v/lattice.cellV))
	var points []placedCrackPoint
	for row := centerRow - cellsAround; row <= centerRow+cellsAround; row++ {
		for col := centerCol - cellsAround; col <= centerCol+cellsAround; col++ {
			offsetU, offsetV, _, _ := fourFractions(net.source.hash(lattice.wrap(col, row)))
			pointU := (float64(col) + 0.5 + 0.4*signed(offsetU)) * lattice.cellU
			pointV := (float64(row) + 0.5 + 0.4*signed(offsetV)) * lattice.cellV
			points = append(points, placedCrackPoint{pointU, pointV, math.Hypot(pointU-u, pointV-v)})
		}
	}
	return points
}

func distanceToTheNearestBisector(points []placedCrackPoint, u, v float64) float64 {
	nearest := points[0]
	for _, point := range points {
		if point.distance < nearest.distance {
			nearest = point
		}
	}
	distance := math.Inf(1)
	for _, point := range points {
		if point == nearest {
			continue
		}
		betweenU, betweenV := point.u-nearest.u, point.v-nearest.v
		fromMiddleU, fromMiddleV := (nearest.u+point.u)/2-u, (nearest.v+point.v)/2-v
		distance = min(distance, (fromMiddleU*betweenU+fromMiddleV*betweenV)/math.Hypot(betweenU, betweenV))
	}
	return distance
}

func pixelsWithABorderWithin(net *crackNet, meters float64, grid Grid) []bool {
	near := make([]bool, grid.Width*grid.Height)
	for i := range near {
		u, v := net.bent((float64(i%grid.Width)+0.5)*grid.PixelU(), (float64(i/grid.Width)+0.5)*grid.PixelV())
		near[i] = distanceToTheNearestBisector(crackPointsInSurroundingCells(net, u, v), u, v) < meters
	}
	return near
}

func pixelsWithCracks(coverage []float32) []bool {
	cracked := make([]bool, len(coverage))
	for i, share := range coverage {
		cracked[i] = share > 0
	}
	return cracked
}

type bendingNoise struct {
	cellMeters, largestBendMeters float64
}

func rootMeanSquareOfIndependentBends(noises []bendingNoise, metersApart float64) float64 {
	const directions = 2
	sum := 0.0
	for _, noise := range noises {
		change := noise.largestBendMeters * rootMeanSquareChangeOfNoise(metersApart/noise.cellMeters)
		sum += directions * change * change
	}
	return math.Sqrt(sum)
}

func rootMeanSquareChangeOfNoise(cellsApart float64) float64 {
	const pointsPerSide, cellsBetweenPointsOutOfStepWithTheLattice = 500, 1.237
	noise := NewSmoothNoise(1, 0, SizeUV{U: 1, V: 1}, pointsPerSide*cellsBetweenPointsOutOfStepWithTheLattice)
	sum := 0.0
	for i := range pointsPerSide * pointsPerSide {
		u, v := float64(i%pointsPerSide)*cellsBetweenPointsOutOfStepWithTheLattice, float64(i/pointsPerSide)*cellsBetweenPointsOutOfStepWithTheLattice
		change := noise.At(u+cellsApart, v) - noise.At(u, v)
		sum += change * change
	}
	return math.Sqrt(sum / (pointsPerSide * pointsPerSide))
}

func rootMeanSquareOfBendsBetweenPoints(net *crackNet, metersApart float64) float64 {
	const pointsPerSide, metersBetweenPointsOutOfStepWithTheLattices = 500, 0.1937
	sum := 0.0
	for i := range pointsPerSide * pointsPerSide {
		u, v := float64(i%pointsPerSide)*metersBetweenPointsOutOfStepWithTheLattices, float64(i/pointsPerSide)*metersBetweenPointsOutOfStepWithTheLattices
		bentU, bentV := net.bent(u, v)
		otherU, otherV := net.bent(u+metersApart, v)
		differenceU, differenceV := otherU-bentU-metersApart, otherV-bentV
		sum += differenceU*differenceU + differenceV*differenceV
	}
	return math.Sqrt(sum / (pointsPerSide * pointsPerSide))
}

func TestDistanceToTheBorderIsTheDistanceToTheNearestBisectorOfAllPointsInTheSurroundingCells(t *testing.T) {
	const sizeMeters, pointsPerSide = 0.15, 100
	tiles := []struct {
		name string
		seed int32
		grid Grid
	}{
		{"cells as high as wide", 42, Grid{SizeU: 3, SizeV: 3}},
		{"cells higher than wide, with bisectors of points two cells away", 9, Grid{SizeU: 3, SizeV: 0.224}},
		{"cells wider than high, with bisectors of points two cells away", 21, Grid{SizeU: 3, SizeV: 0.24}},
		{"tile much shorter than the cells", 42, Grid{SizeU: 3, SizeV: 0.03}},
	}
	for _, tile := range tiles {
		net := newCrackNet(tile.seed, sizeMeters, tile.grid)
		for _, reach := range []float64{0.001, 0.01, 1} {
			for i := range pointsPerSide * pointsPerSide {
				u := (float64(i%pointsPerSide) + 0.5) / pointsPerSide * tile.grid.SizeU
				v := (float64(i/pointsPerSide) + 0.5) / pointsPerSide * tile.grid.SizeV

				got := min(net.distanceToBorder(u, v, reach), reach)

				want := min(distanceToTheNearestBisector(crackPointsInSurroundingCells(&net, u, v), u, v), reach)
				if math.Abs(got-want) > 1e-12 {
					t.Fatalf("%s: the border within %v m of (%v, %v) is %v m away; want %v", tile.name, reach, u, v, got, want)
				}
			}
		}
	}
}

func TestThinCracksAppearInEveryPixelWithABorderWithinHalfOfItsSide(t *testing.T) {
	const sizeMeters, widthOfOneNanometer, halfOfAPixelMeters = 0.15, 1e-9, 0.02
	grid := Grid{Width: 100, Height: 100, SizeU: 4, SizeV: 4}
	net := newCrackNet(42, sizeMeters, grid)

	coverage := CrackCoverage(42, CrackShape{Amount: 1, SizeMeters: sizeMeters, WidthMeters: widthOfOneNanometer}, grid)

	if !slices.Equal(pixelsWithCracks(coverage), pixelsWithABorderWithin(&net, halfOfAPixelMeters, grid)) {
		t.Error("the cracks do not appear in the same pixels as the borders")
	}
}

func TestCracksBendByTheSumOfThreeIndependentNoises(t *testing.T) {
	tests := []struct {
		name                    string
		sizeMeters, metersApart float64
	}{
		{"half a cell of the fine noise", 0.15, 0.005},
		{"half a cell of the middle noise", 0.15, 0.0175},
		{"a cell of the wide noise", 0.15, 0.15},
		{"a cell of the wide noise of larger blocks", 0.3, 0.3},
	}
	for _, test := range tests {
		wide := bendingNoise{cellMeters: test.sizeMeters, largestBendMeters: 0.2 * test.sizeMeters}
		middle := bendingNoise{cellMeters: 0.035, largestBendMeters: 0.005}
		fine := bendingNoise{cellMeters: 0.01, largestBendMeters: 0.0012}
		net := newCrackNet(42, test.sizeMeters, Grid{SizeU: 100, SizeV: 100})

		bend := rootMeanSquareOfBendsBetweenPoints(&net, test.metersApart)

		if want := rootMeanSquareOfIndependentBends([]bendingNoise{wide, middle, fine}, test.metersApart); math.Abs(bend-want) > 0.01*want {
			t.Errorf("points apart by %s move by %v m relative to each other; want %v", test.name, bend, want)
		}
	}
}
