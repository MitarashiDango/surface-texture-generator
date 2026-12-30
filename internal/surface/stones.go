package surface

import (
	"math"

	"github.com/MitarashiDango/surface-texture-generator/internal/parallel"
	"github.com/MitarashiDango/surface-texture-generator/internal/resample"
	"github.com/MitarashiDango/surface-texture-generator/internal/srgb"
)

const (
	samplesPerStone    = 4
	minSamplesPerPixel = 2
	stoneCacheSide     = 8

	fineStoneSize = 1 / 2.6
	outlineSize   = 0.6
	driftSize     = 8.0
	sandSize      = 1 / 3.5
	dustSize      = 1 / 7.0

	coarseStoneShare           = 0.78
	fineStoneShare             = 0.9
	coarseStoneRiseMillimeters = 0.9
	fineStoneRiseMillimeters   = 0.42

	largestOutlineShift = 0.14
	largestDrift        = 0.5
	largestCenterOffset = 0.5
	smallestRadius      = 0.42
	largestRadius       = 0.84
	halfGapWidth        = 0.04
	edgeBlendWidth      = 0.05
	edgeRoundingWidth   = 0.16
	occlusionWidth      = 0.30

	largestRiseOffsetMillimeters = 0.22
	largestSlope                 = 0.07
	unwornRiseRatio              = 1.05
	wornRiseRatioPerExposure     = 0.28
	reliefLeftByWear             = 0.3
	exposureStart                = 0.15
	exposureEnd                  = 0.75
	smallestExposureGain         = 0.7
	largestExposureGain          = 1.3

	sandInBinderMillimeters = 0.16
	dustInBinderMillimeters = 0.07
	sandInBinderTone        = 0.15
	dustInBinderTone        = 0.30
	dustOnStoneRise         = 0.04
	dustOnStoneTone         = 0.08

	binderTone       = 0.62
	filmTone         = 0.55
	stoneTone        = 1.22
	toneSpread       = 0.33
	brightStoneGain  = 2.0
	darkStoneGain    = 0.55
	redShiftOfHue    = 0.05
	blueShiftOfHue   = -0.07
	gapDarkening     = 0.25
	gapOcclusion     = 0.5
	binderSmoothness = 0.10
	filmSmoothness   = 0.24
	stoneSmoothness  = 0.19
)

var closestCellsFirst = [...]int{0, -1, 1, -2, 2}

type stoneModel struct {
	grainMeters                float64
	outline, drift, sand, dust valueNoise
	coarseStones, fineStones   stoneLayer
	brightShare, darkShare     float64
}

// stoneLayer - 面積の上限 (2000 平方メートル) では石が 2 億個を超えるため、全セルの情報を保持するとメモリー使用量が GB 単位で増える。
type stoneLayer struct {
	lattice         grainLattice
	source          randomSource
	size            float64
	share           float64
	riseMillimeters float64
	cells           [stoneCacheSide][stoneCacheSide]stoneCell
}

type stoneCell struct {
	col, row         int
	valid, present   bool
	hash             uint64
	offsetU, offsetV float64
	radius           float64
}

type stoneSample struct {
	heightMillimeters float32
	tone              srgb.LinearRGB
	smoothness        float32
	ao                float32
}

type stoneChannels struct {
	tones             []srgb.LinearRGB
	heightMillimeters []float32
	smoothness        []float32
	ao                []float32
}

func newStoneChannels(config Config, seed int32, grid Grid, change ExposureChange) stoneChannels {
	model := newStoneModel(config, seed, grid)
	samplesU := samplesPerPixel(grid.PixelU(), model.coarseStones.lattice.cellU)
	samplesV := samplesPerPixel(grid.PixelV(), model.coarseStones.lattice.cellV)
	weight := 1 / float32(samplesU*samplesV)
	columns := precomputeStoneAxis(grid.Width, samplesU, grid.PixelU(), model.column)
	rows := precomputeStoneAxis(grid.Height, samplesV, grid.PixelV(), model.row)

	pixels := grid.Width * grid.Height
	height, smoothness, ao := make([]float32, pixels), make([]float32, pixels), make([]float32, pixels)
	tones := make([]srgb.LinearRGB, pixels)
	parallel.Rows(grid.Height, func(y int) {
		rowModel := model
		for x := range grid.Width {
			exposure := config.Height.Exposure
			if change != nil {
				exposure = min(max(exposure+change(x, y), 0), 1)
			}
			var sum stoneSample
			for j := range samplesV {
				var row *stoneRow
				if rows != nil {
					row = &rows[y*samplesV+j]
				} else {
					value := rowModel.row(samplePosition(y, j, samplesV, grid.PixelV()))
					row = &value
				}
				for i := range samplesU {
					var col *stoneColumn
					if columns != nil {
						col = &columns[x*samplesU+i]
					} else {
						value := rowModel.column(samplePosition(x, i, samplesU, grid.PixelU()))
						col = &value
					}
					sample := rowModel.sampleAt(col, row, exposure)
					sum.heightMillimeters += sample.heightMillimeters
					sum.tone = sum.tone.Add(sample.tone)
					sum.smoothness += sample.smoothness
					sum.ao += sample.ao
				}
			}
			i := y*grid.Width + x
			height[i] = sum.heightMillimeters * weight
			tones[i] = sum.tone.Scale(weight)
			smoothness[i] = sum.smoothness * weight
			ao[i] = sum.ao * weight
		}
	})
	return stoneChannels{
		tones:             tones,
		heightMillimeters: scaled(height, config.Height.Intensity*config.GrainMillimeters/DefaultGrainMillimeters),
		smoothness:        smoothnessWithMean(proceduralSmoothness, smoothness),
		ao:                ao,
	}
}

func samplesPerPixel(pixelMeters, stoneMeters float64) int {
	return max(minSamplesPerPixel, int(math.Ceil(pixelMeters/stoneMeters*samplesPerStone-floatingPointErrorMargin)))
}

func samplePosition(pixel, sample, samples int, pixelMeters float64) float64 {
	return (float64(pixel) + (float64(sample)+0.5)/float64(samples)) * pixelMeters
}

func precomputeStoneAxis[T any](pixels, samples int, pixelMeters float64, at func(float64) T) []T {
	// 面積の上限だけでは細長いタイルのサンプル数を制限できないため、事前計算用の配列を軸ごとに最大 6.5 MiB に抑える。
	const maxSamples = 65536
	if samples > maxSamples/pixels {
		return nil
	}
	values := make([]T, pixels*samples)
	for i := range values {
		values[i] = at(samplePosition(i/samples, i%samples, samples, pixelMeters))
	}
	return values
}

func colorsWithMean(target srgb.LinearRGB, tones []srgb.LinearRGB, grid Grid) []srgb.RGB {
	var r, g, b float64
	for _, tone := range tones {
		r, g, b = r+float64(tone.R), g+float64(tone.G), b+float64(tone.B)
	}
	count := float64(len(tones))
	gainR, gainG, gainB := float32(float64(target.R)*count/r), float32(float64(target.G)*count/g), float32(float64(target.B)*count/b)

	colors := make([]srgb.RGB, len(tones))
	parallel.Rows(grid.Height, func(y int) {
		for i := y * grid.Width; i < (y+1)*grid.Width; i++ {
			colors[i] = srgb.LinearRGB{R: tones[i].R * gainR, G: tones[i].G * gainG, B: tones[i].B * gainB}.SRGB()
		}
	})
	return colors
}

func smoothnessWithMean(target float32, smoothness []float32) []float32 {
	offset := target - mean(smoothness)
	for i, value := range smoothness {
		smoothness[i] = min(max(value+offset, 0), 1)
	}
	return smoothness
}

func newStoneModel(config Config, seed int32, grid Grid) stoneModel {
	noise := func(stream randomStream, size float64) valueNoise {
		return valueNoise{lattice: newGrainLattice(grid, config.GrainMillimeters*size), source: newRandomSource(seed, stream)}
	}
	layer := func(stream randomStream, size, share, riseMillimeters float64) stoneLayer {
		return stoneLayer{
			lattice:         newGrainLattice(grid, config.GrainMillimeters*size),
			source:          newRandomSource(seed, stream),
			size:            size,
			share:           share,
			riseMillimeters: riseMillimeters,
		}
	}
	return stoneModel{
		grainMeters:  config.GrainMillimeters / 1000,
		outline:      noise(streamStoneOutline, outlineSize),
		drift:        noise(streamStoneDrift, driftSize),
		sand:         noise(streamSand, sandSize),
		dust:         noise(streamDust, dustSize),
		coarseStones: layer(streamCoarseStones, 1, coarseStoneShare, coarseStoneRiseMillimeters),
		fineStones:   layer(streamFineStones, fineStoneSize, fineStoneShare, fineStoneRiseMillimeters),
		brightShare:  config.Color.BrightSpeckAmount,
		darkShare:    config.Color.DarkSpeckAmount,
	}
}

type stoneColumn struct {
	u                          float64
	sand, dust, outline, drift noiseColumn
}

type stoneRow struct {
	v                          float64
	sand, dust, outline, drift noiseRow
}

func (m *stoneModel) column(u float64) stoneColumn {
	return stoneColumn{u, m.sand.column(u), m.dust.column(u), m.outline.column(u), m.drift.column(u)}
}

func (m *stoneModel) row(v float64) stoneRow {
	return stoneRow{v, m.sand.row(v), m.dust.row(v), m.outline.row(v), m.drift.row(v)}
}

func (m *stoneModel) sampleAt(col *stoneColumn, row *stoneRow, exposure float64) stoneSample {
	sand, _ := interpolateNoise(col.sand, row.sand)
	dust, _ := interpolateNoise(col.dust, row.dust)
	tone := float32(binderTone * (1 + sandInBinderTone*sand + dustInBinderTone*dust))
	binder := stoneSample{
		heightMillimeters: float32(sandInBinderMillimeters*sand + dustInBinderMillimeters*dust),
		tone:              srgb.LinearRGB{R: tone, G: tone, B: tone},
		smoothness:        binderSmoothness,
		ao:                1,
	}

	shiftU, shiftV := interpolateNoise(col.outline, row.outline)
	driftU, driftV := interpolateNoise(col.drift, row.drift)
	shiftedU := col.u + (shiftU*largestOutlineShift+driftU*largestDrift)*m.grainMeters
	shiftedV := row.v + (shiftV*largestOutlineShift+driftV*largestDrift)*m.grainMeters
	sample, covered := m.cover(binder, &m.coarseStones, shiftedU, shiftedV, dust, exposure)
	if !covered {
		sample, _ = m.cover(sample, &m.fineStones, shiftedU, shiftedV, dust, exposure)
	}
	return sample
}

func (m *stoneModel) cover(below stoneSample, layer *stoneLayer, u, v, dust, exposure float64) (sample stoneSample, covered bool) {
	nearest := layer.nearestStone(u, v, m.grainMeters*layer.size)
	if nearest.distanceInside <= 0 {
		occlusion := float32(math.Exp(nearest.distanceInside / occlusionWidth))
		below.ao *= 1 - gapOcclusion*occlusion
		below.tone = below.tone.Scale(1 - gapDarkening*occlusion)
		return below, false
	}

	stone := m.stoneOf(nearest.hash)
	fromEdge := min(nearest.distanceInside/edgeRoundingWidth, 1)
	profile := float32(1 - (1-fromEdge)*(1-fromEdge))

	tilt := (stone.slopeU*nearest.fromCenterU + stone.slopeV*nearest.fromCenterV) * DefaultGrainMillimeters
	rise := layer.riseMillimeters*(1+dustOnStoneRise*dust) + layer.size*(stone.riseOffsetMillimeters+tilt)
	if wornRise := layer.riseMillimeters * (unwornRiseRatio - wornRiseRatioPerExposure*exposure); rise > wornRise {
		rise = wornRise + (rise-wornRise)*reliefLeftByWear
	}

	exposed := float32(smoothstep(exposureStart, exposureEnd, fromEdge) * min(exposure*stone.exposureGain, 1))
	film := srgb.LinearRGB{R: filmTone, G: filmTone, B: filmTone}
	top := film.Scale(1 - exposed).Add(stone.tone.Scale(exposed * float32(1+dustOnStoneTone*dust)))

	blend := float32(smoothstep(0, edgeBlendWidth, nearest.distanceInside))
	return stoneSample{
		heightMillimeters: lerp(below.heightMillimeters, float32(rise), profile),
		tone:              below.tone.Scale((1 - gapDarkening) * (1 - blend)).Add(top.Scale(blend)),
		smoothness:        lerp(below.smoothness, lerp(filmSmoothness, stoneSmoothness, exposed), blend),
		ao:                below.ao * (1 - gapOcclusion*(1-profile)),
	}, true
}

type nearestStone struct {
	hash                     uint64
	distanceInside           float64
	fromCenterU, fromCenterV float64
}

func (l *stoneLayer) cellAt(col, row int) *stoneCell {
	cell := &l.cells[uint(col)%stoneCacheSide][uint(row)%stoneCacheSide]
	if cell.valid && cell.col == col && cell.row == row {
		return cell
	}
	hash := l.source.hash(l.lattice.wrap(col, row))
	offsetU, offsetV, presence, radius := fourFractions(hash)
	*cell = stoneCell{
		col:     col,
		row:     row,
		valid:   true,
		present: presence < l.share,
		hash:    hash,
		offsetU: signed(offsetU) * largestCenterOffset,
		offsetV: signed(offsetV) * largestCenterOffset,
		radius:  smallestRadius + (largestRadius-smallestRadius)*radius,
	}
	return cell
}

func (l *stoneLayer) nearestStone(u, v, stoneMeters float64) nearestStone {
	u, v = u/stoneMeters, v/stoneMeters
	cellU, cellV := l.lattice.cellU/stoneMeters, l.lattice.cellV/stoneMeters
	centerCol, centerRow := int(math.Floor(u/cellU)), int(math.Floor(v/cellV))

	var fromCellCenterV, leastDistanceV [len(closestCellsFirst)]float64
	for i, stepRow := range closestCellsFirst {
		row := centerRow + stepRow
		fromCellCenterV[i] = v - (float64(row)+0.5)*cellV
		leastDistanceV[i] = max(math.Abs(fromCellCenterV[i])-largestCenterOffset*cellV, 0)
	}

	var nearest nearestStone
	var nearestRadius float64
	nearestSquared, secondSquared := math.MaxFloat64, math.MaxFloat64
	for _, stepCol := range closestCellsFirst {
		col := centerCol + stepCol
		fromCellCenterU := u - (float64(col)+0.5)*cellU
		leastDistanceU := max(math.Abs(fromCellCenterU)-largestCenterOffset*cellU, 0)
		if leastDistanceU*leastDistanceU >= secondSquared {
			continue
		}
		for i, stepRow := range closestCellsFirst {
			if leastDistanceU*leastDistanceU+leastDistanceV[i]*leastDistanceV[i] >= secondSquared {
				continue
			}
			cell := l.cellAt(col, centerRow+stepRow)
			if !cell.present {
				continue
			}
			fromCenterU := fromCellCenterU - cell.offsetU*cellU
			fromCenterV := fromCellCenterV[i] - cell.offsetV*cellV
			squared := fromCenterU*fromCenterU + fromCenterV*fromCenterV
			if squared < nearestSquared {
				nearestSquared, secondSquared = squared, nearestSquared
				nearest = nearestStone{hash: cell.hash, fromCenterU: fromCenterU, fromCenterV: fromCenterV}
				nearestRadius = cell.radius
			} else if squared < secondSquared {
				secondSquared = squared
			}
		}
	}
	distance := math.Sqrt(nearestSquared)
	nearest.distanceInside = min((math.Sqrt(secondSquared)-distance)/2, nearestRadius-distance) - halfGapWidth
	return nearest
}

type stone struct {
	riseOffsetMillimeters float64
	slopeU, slopeV        float64
	exposureGain          float64
	tone                  srgb.LinearRGB
}

func (m *stoneModel) stoneOf(hash uint64) stone {
	shapeHash := mix64(hash)
	toneHash := mix64(shapeHash)
	kindHash := mix64(toneHash)
	riseOffset, slopeU, slopeV, exposure := fourFractions(shapeHash)
	a, b, c, d := fourFractions(toneHash)
	kind, hue, _, _ := fourFractions(kindHash)

	tone := stoneTone * math.Exp(toneSpread*(a+b+c+d-2))
	switch {
	case kind < m.brightShare:
		tone *= brightStoneGain
	case kind < m.brightShare+m.darkShare:
		tone *= darkStoneGain
	}
	return stone{
		riseOffsetMillimeters: signed(riseOffset) * largestRiseOffsetMillimeters,
		slopeU:                signed(slopeU) * largestSlope,
		slopeV:                signed(slopeV) * largestSlope,
		exposureGain:          smallestExposureGain + (largestExposureGain-smallestExposureGain)*exposure,
		tone: srgb.LinearRGB{
			R: float32(tone * (1 + redShiftOfHue*signed(hue))),
			G: float32(tone),
			B: float32(tone * (1 + blueShiftOfHue*signed(hue))),
		},
	}
}

func fourFractions(hash uint64) (a, b, c, d float64) {
	const unit = 1.0 / (1 << 16)
	return float64(hash&0xFFFF) * unit, float64(hash>>16&0xFFFF) * unit, float64(hash>>32&0xFFFF) * unit, float64(hash>>48) * unit
}

func signed(fraction float64) float64 {
	return 2*fraction - 1
}

func smoothstep(start, end, value float64) float64 {
	ratio := min(max((value-start)/(end-start), 0), 1)
	return ratio * ratio * (3 - 2*ratio)
}

type valueNoise struct {
	lattice grainLattice
	source  randomSource
}

func (n *valueNoise) at(u, v float64) (first, second float64) {
	return interpolateNoise(n.column(u), n.row(v))
}

type noiseColumn struct {
	left, right columnHash
	ratio       float64
}

type noiseRow struct {
	lower, upper int
	ratio        float64
}

func (n *valueNoise) column(u float64) noiseColumn {
	col, ratio := cellAndEasedRatio(u / n.lattice.cellU)
	next := col + 1
	if n.lattice.tileableU {
		col = resample.Wrap(col, n.lattice.cols)
		next = resample.Wrap(next, n.lattice.cols)
	}
	return noiseColumn{n.source.columnHash(col), n.source.columnHash(next), ratio}
}

func (n *valueNoise) row(v float64) noiseRow {
	row, ratio := cellAndEasedRatio(v / n.lattice.cellV)
	return noiseRow{resample.Wrap(row, n.lattice.rows), resample.Wrap(row+1, n.lattice.rows), ratio}
}

func interpolateNoise(col noiseColumn, row noiseRow) (first, second float64) {
	addCorner := func(column columnHash, row int, weight float64) {
		hash := column.atRow(row)
		first += float64(uint32(hash)) * weight
		second += float64(hash>>32) * weight
	}
	addCorner(col.left, row.lower, (1-col.ratio)*(1-row.ratio))
	addCorner(col.right, row.lower, col.ratio*(1-row.ratio))
	addCorner(col.left, row.upper, (1-col.ratio)*row.ratio)
	addCorner(col.right, row.upper, col.ratio*row.ratio)
	return first/(1<<31) - 1, second/(1<<31) - 1
}

func cellAndEasedRatio(position float64) (cell int, ratio float64) {
	start := math.Floor(position)
	t := position - start
	return int(start), t * t * t * (t*(t*6-15) + 10)
}

func (l grainLattice) wrap(col, row int) (wrappedCol, wrappedRow int) {
	if l.tileableU {
		col = resample.Wrap(col, l.cols)
	}
	return col, resample.Wrap(row, l.rows)
}
