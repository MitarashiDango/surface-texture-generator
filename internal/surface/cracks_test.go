package surface_test

import (
	"math"
	"runtime"
	"slices"
	"testing"

	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
)

const (
	metersWiderThanAnyBlock = 100
	edgesPerCrack           = 2
)

var (
	fiveMillimeterPixels = surface.Grid{Width: 800, Height: 800, SizeU: 4, SizeV: 4}

	cracksOfTwoMillimeters = surface.CrackShape{Amount: 1, SizeMeters: 0.15, WidthMeters: 0.002}
)

func crackedArea(seed int32, amount float64, grid surface.Grid) []float32 {
	return surface.CrackCoverage(seed, surface.CrackShape{Amount: amount, SizeMeters: 0.15, WidthMeters: metersWiderThanAnyBlock}, grid)
}

func shareOfCracksLeftBetween(cracks, cracksEverywhere []float32, low, high float32) float64 {
	left, all := 0, 0
	for i, everywhere := range cracksEverywhere {
		if everywhere == 0 {
			continue
		}
		all++
		if ratio := cracks[i] / everywhere; low <= ratio && ratio <= high {
			left++
		}
	}
	return float64(left) / float64(all)
}

func metersBetweenEdges(coverage []float32, grid surface.Grid, stepX, stepY int) float64 {
	pairs := (grid.Width - stepX) * (grid.Height - stepY)
	metersPerStep := float64(stepX)*grid.PixelU() + float64(stepY)*grid.PixelV()
	return float64(pairs) * metersPerStep / float64(signChangesBetweenPixels(coverage, grid.Width, stepX, stepY))
}

func largestOfBlocks(values []float32, width, blockPixels int) []float32 {
	blocksPerRow := width / blockPixels
	largest := make([]float32, len(values)/(blockPixels*blockPixels))
	for i, value := range values {
		block := i/width/blockPixels*blocksPerRow + i%width/blockPixels
		largest[block] = max(largest[block], value)
	}
	return largest
}

func pixelsSurroundedByFullCracks(coverage []float32, width int) int {
	const almostFull = 0.9
	surrounded := 0
	for i := width + 1; i < len(coverage)-width-1; i++ {
		if min(coverage[i], coverage[i-1], coverage[i+1], coverage[i-width], coverage[i+width]) > almostFull {
			surrounded++
		}
	}
	return surrounded
}

func TestCracksCoverTheSameShareOfTheSurfaceAtEveryResolution(t *testing.T) {
	tests := []struct {
		name string
		grid surface.Grid
	}{
		{"pixels as wide as the cracks", surface.Grid{Width: 2000, Height: 2000, SizeU: 4, SizeV: 4}},
		{"pixels wider than the cracks", surface.Grid{Width: 800, Height: 800, SizeU: 4, SizeV: 4}},
		{"pixels much wider than the cracks", surface.Grid{Width: 300, Height: 300, SizeU: 4, SizeV: 4}},
		{"pixels wider than high", surface.Grid{Width: 400, Height: 2000, SizeU: 4, SizeV: 4}},
		{"pixels higher than wide", surface.Grid{Width: 2000, Height: 400, SizeU: 4, SizeV: 4}},
	}
	for _, test := range tests {
		share := meanOf(surface.CrackCoverage(seed, cracksOfTwoMillimeters, test.grid))

		if !withinRatio(share, 0.0255, 0.05) {
			t.Errorf("%s: the cracks cover %v of the surface; want 0.0255", test.name, share)
		}
	}
}

func TestCracksCoverAShareInProportionToTheirWidth(t *testing.T) {
	single := meanOf(surface.CrackCoverage(seed, cracksOfTwoMillimeters, fiveMillimeterPixels))
	wider := cracksOfTwoMillimeters
	wider.WidthMeters *= 2

	double := meanOf(surface.CrackCoverage(seed, wider, fiveMillimeterPixels))

	if !withinRatio(double, 2*single, 0.01) {
		t.Errorf("cracks of twice the width cover %v of the surface; want twice %v", double, single)
	}
}

func TestWidthOfTheCracksVariesByUpToHalfOfTheGivenWidthInEverySquareOfHalfAMeter(t *testing.T) {
	const width, pixelMillimeters, pixelsOfHalfAMeter = 800, 5, 100

	coverage := surface.CrackCoverage(seed, cracksOfTwoMillimeters, fiveMillimeterPixels)

	widest := largestOfBlocks(coverage, width, pixelsOfHalfAMeter)
	if least, most := slices.Min(widest)*pixelMillimeters, slices.Max(widest)*pixelMillimeters; least < 2.7 || most > 3 {
		t.Errorf("the widest crack of each square is %v to %v mm wide; want nearly 3", least, most)
	}
}

func TestAmountIsTheShareOfTheSurfaceWithCracks(t *testing.T) {
	grids := []struct {
		name string
		grid surface.Grid
	}{
		{"every pixel ranked", surface.Grid{Width: 200, Height: 200, SizeU: 8, SizeV: 10}},
		{"one of 32 pixels ranked", surface.Grid{Width: 512, Height: 4096, SizeU: 8, SizeV: 10}},
	}
	for _, test := range grids {
		for _, amount := range []float64{0.01, 0.25, 0.5, 0.99} {
			if share := meanOf(crackedArea(seed, amount, test.grid)); share < amount-0.005 || share > amount+0.005 {
				t.Errorf("%s: cracks appear on %v of the surface; want %v", test.name, share, amount)
			}
		}
	}
}

func TestCracksReachEveryPartOfTheSurfaceWithAnAmountOfOne(t *testing.T) {
	const width, pixelsOfAQuarterMeter = 800, 50

	coverage := surface.CrackCoverage(seed, cracksOfTwoMillimeters, fiveMillimeterPixels)

	if least := slices.Min(averagedOverBlocks(coverage, width, width, pixelsOfAQuarterMeter, pixelsOfAQuarterMeter)); least < 0.01 {
		t.Errorf("the cracks cover only %v of a square of 0.25 m; want at least 0.01", least)
	}
}

func TestCrackedAreasAreLongerAlongVThanAlongU(t *testing.T) {
	grid := surface.Grid{Width: 800, Height: 800, SizeU: 60, SizeV: 96}

	area := crackedArea(seed, 0.5, grid)

	if meters := metersBetweenEdges(area, grid, 1, 0); !withinRatio(meters, 1.2, 0.05) {
		t.Errorf("cracked and intact areas alternate every %v m along U; want about 1.2", meters)
	}
	if meters := metersBetweenEdges(area, grid, 0, 1); !withinRatio(meters, 1.92, 0.05) {
		t.Errorf("cracked and intact areas alternate every %v m along V; want about 1.92", meters)
	}
}

func TestCracksTaperTowardTheEdgeOfTheCrackedArea(t *testing.T) {
	everywhere := surface.CrackCoverage(seed, cracksOfTwoMillimeters, fiveMillimeterPixels)
	onHalfOfTheSurface := cracksOfTwoMillimeters
	onHalfOfTheSurface.Amount = 0.5

	cracks := surface.CrackCoverage(seed, onHalfOfTheSurface, fiveMillimeterPixels)

	if share := shareOfCracksLeftBetween(cracks, everywhere, 1, 1); share < 0.31 || share > 0.36 {
		t.Errorf("%v of the cracks keep their width; want about a third", share)
	}
	if share := shareOfCracksLeftBetween(cracks, everywhere, 0.0001, 0.9999); share < 0.12 || share > 0.16 {
		t.Errorf("%v of the cracks are narrower than on a surface with cracks everywhere; want about 0.14", share)
	}
}

func TestCracksDivideTheSurfaceIntoBlocksOfTheGivenSize(t *testing.T) {
	const meanChordOfASquareWithSidesOfOne = math.Pi / 4
	grid := surface.Grid{Width: 2000, Height: 2000, SizeU: 6, SizeV: 6}
	for _, sizeMeters := range []float64{0.15, 0.3, 0.6} {
		coverage := surface.CrackCoverage(seed, surface.CrackShape{Amount: 1, SizeMeters: sizeMeters, WidthMeters: 0.002}, grid)

		alongU := edgesPerCrack * metersBetweenEdges(coverage, grid, 1, 0)
		alongV := edgesPerCrack * metersBetweenEdges(coverage, grid, 0, 1)

		want := meanChordOfASquareWithSidesOfOne * sizeMeters
		if !withinRatio(alongU, want, 0.08) || !withinRatio(alongV, want, 0.08) {
			t.Errorf("blocks of %v m: a crack follows every %v m along U and every %v m along V; want about %v", sizeMeters, alongU, alongV, want)
		}
	}
}

func TestCracksDoNotRunTogetherIntoPatches(t *testing.T) {
	grid := surface.Grid{Width: 2500, Height: 2500, SizeU: 5, SizeV: 5}

	coverage := surface.CrackCoverage(seed, cracksOfTwoMillimeters, grid)

	if pixels := pixelsSurroundedByFullCracks(coverage, grid.Width); pixels > 2 {
		t.Errorf("%d pixels lie in cracks at least three pixels wide; want at most 2", pixels)
	}
}

func TestCracksContinueAcrossTheTileBoundary(t *testing.T) {
	const width, rows = 800, 400
	grid := surface.Grid{Width: width, Height: rows, SizeU: 4, SizeV: 1}

	coverage := surface.CrackCoverage(seed, surface.CrackShape{Amount: 0.5, SizeMeters: 0.15, WidthMeters: 0.03}, grid)

	acrossBoundary := rootMeanSquareDifference(coverage[(rows-1)*width:], coverage[:width])
	betweenNeighbors := rootMeanSquareDifference(coverage[:(rows-1)*width], coverage[width:])
	if acrossBoundary == 0 || acrossBoundary > 1.5*betweenNeighbors {
		t.Errorf("the coverage changes by %v across the tile boundary, but by %v between neighboring rows", acrossBoundary, betweenNeighbors)
	}
}

func TestSeedMovesTheCracks(t *testing.T) {
	first := surface.CrackCoverage(1, cracksOfTwoMillimeters, fiveMillimeterPixels)

	second := surface.CrackCoverage(2, cracksOfTwoMillimeters, fiveMillimeterPixels)

	if share := shareOfCracksLeftBetween(second, first, 0.0001, math.MaxFloat32); share > 0.13 {
		t.Errorf("%v of the cracks lie in the same places for two seeds; want at most the 0.1 that meet by chance", share)
	}
}

func TestSeedMovesTheCrackedArea(t *testing.T) {
	grid := surface.Grid{Width: 800, Height: 800, SizeU: 60, SizeV: 96}
	first := crackedArea(1, 0.5, grid)

	second := crackedArea(2, 0.5, grid)

	if share := shareOfCracksLeftBetween(second, first, 0.0001, math.MaxFloat32); share > 0.55 {
		t.Errorf("%v of the cracked area is the same for two seeds; want at most the half that meets by chance", share)
	}
}

func TestCracksStayInPlaceAtEveryResolution(t *testing.T) {
	const fineWidth, coarseWidth, finePixelsPerCoarsePixel = 1600, 400, 4
	cracks := surface.CrackShape{Amount: 0.5, SizeMeters: 0.15, WidthMeters: 0.03}
	fine := surface.CrackCoverage(seed, cracks, surface.Grid{Width: fineWidth, Height: fineWidth, SizeU: 4, SizeV: 4})

	coarse := surface.CrackCoverage(seed, cracks, surface.Grid{Width: coarseWidth, Height: coarseWidth, SizeU: 4, SizeV: 4})

	averaged := averagedOverBlocks(fine, fineWidth, fineWidth, finePixelsPerCoarsePixel, finePixelsPerCoarsePixel)
	if difference := rootMeanSquareDifference(coarse, averaged); difference > 0.03 {
		t.Errorf("the coverage of coarse pixels differs by %v from the fine pixels in the same place; want at most 0.03", difference)
	}
}

func TestCoverageOfAPixelIsTheWidthOfTheCrackRelativeToASquareOfTheSameArea(t *testing.T) {
	const sideOfTheSquareMillimeters = 5
	tests := []struct {
		name string
		grid surface.Grid
	}{
		{"10 mm x 2.5 mm", surface.Grid{Width: 400, Height: 1600, SizeU: 4, SizeV: 4}},
		{"2.5 mm x 10 mm", surface.Grid{Width: 1600, Height: 400, SizeU: 4, SizeV: 4}},
	}
	for _, test := range tests {
		coverage := surface.CrackCoverage(seed, cracksOfTwoMillimeters, test.grid)

		if widestMillimeters := slices.Max(coverage) * sideOfTheSquareMillimeters; widestMillimeters < 2.9 || widestMillimeters > 3 {
			t.Errorf("pixels of %s: the widest crack is %v mm wide; want nearly 3", test.name, widestMillimeters)
		}
	}
}

func TestCracksDoNotDependOnTheNumberOfWorkers(t *testing.T) {
	cracks := cracksOfTwoMillimeters
	cracks.Amount = 0.5
	previous := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(previous)

	withOneWorker := surface.CrackCoverage(seed, cracks, fiveMillimeterPixels)
	runtime.GOMAXPROCS(3)
	withThreeWorkers := surface.CrackCoverage(seed, cracks, fiveMillimeterPixels)

	if !slices.Equal(withOneWorker, withThreeWorkers) {
		t.Error("the cracks differ between 1 worker and 3 workers")
	}
}
