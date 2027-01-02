package surface

import (
	"fmt"
	"math"

	"github.com/MitarashiDango/surface-texture-generator/internal/configjson"
	"github.com/MitarashiDango/surface-texture-generator/internal/resample"
)

const (
	maxGrooveSamples = 32
	Longitudinal     = "longitudinal"
	Transverse       = "transverse"
)

type Grooving struct {
	Direction        string
	WidthMillimeters float64
	DepthMillimeters float64
	PitchMillimeters float64
	Waviness         GrooveWaviness
}

type GrooveWaviness struct {
	Shared, Individual GrooveVariation
}

type GrooveVariation struct {
	AmplitudeMillimeters, WavelengthMeters float64
}

func parseGrooveVariation(o *configjson.Object) GrooveVariation {
	if o == nil {
		return GrooveVariation{}
	}
	return GrooveVariation{
		AmplitudeMillimeters: o.RequiredNumber("amplitudeMillimeters", configjson.NonNegative),
		WavelengthMeters:     o.RequiredNumber("wavelengthMeters", configjson.Positive),
	}
}

func parseGrooving(o *configjson.Object) *Grooving {
	if o == nil {
		return nil
	}
	direction, _ := o.RequiredEnum("direction", Longitudinal, Transverse)
	g := &Grooving{
		Direction:        direction,
		WidthMillimeters: o.RequiredNumber("widthMillimeters", configjson.Positive),
		DepthMillimeters: o.RequiredNumber("depthMillimeters", configjson.AboveUpTo(0, math.MaxFloat32)),
		PitchMillimeters: o.RequiredNumber("pitchMillimeters", configjson.Positive),
	}
	if waves := o.Object("waviness"); waves != nil {
		g.Waviness.Shared = parseGrooveVariation(waves.Object("shared"))
		g.Waviness.Individual = parseGrooveVariation(waves.Object("individual"))
	}
	if g.PitchMillimeters > 0 && g.WidthMillimeters >= g.PitchMillimeters {
		o.Problem("widthMillimeters", "must be less than pitchMillimeters")
	}
	return g
}

type grooveLayout struct {
	alongMeters                  float64
	alongPixels                  int
	length, pitch, count, margin float64
	pixels                       int
	adjusted                     bool
}

func grooveTolerance(value float64) float64 {
	return 4 * (math.Nextafter(value, math.Inf(1)) - value)
}

func grooveCeil(length, step, stepTolerance float64) float64 {
	value := length / step
	nearest := math.Round(value)
	if math.Abs(value-nearest) <= grooveTolerance(value) {
		return nearest
	}
	// 狭い隙間では減算の誤差が商で拡大するため、中心間隔の精度で長さも比較する。
	if stepTolerance > 0 && nearest > 0 && math.Abs(length/nearest-step) <= stepTolerance {
		return nearest
	}
	return math.Ceil(value)
}

func (g *Grooving) layout(grid Grid) grooveLayout {
	length, pixels, repeat := grid.SizeU*1000, grid.Width, grid.TileableU
	alongMeters, alongPixels := grid.SizeV, grid.Height
	if g.Direction == Transverse {
		length, pixels, repeat = grid.SizeV*1000, grid.Height, true
		alongMeters, alongPixels = grid.SizeU, grid.Width
	}
	p := g.PitchMillimeters
	l := grooveLayout{length: length, pitch: p, pixels: pixels, alongMeters: alongMeters, alongPixels: alongPixels}
	ratio := length / p
	if repeat {
		l.count = math.Max(1, math.Round(ratio+grooveTolerance(ratio)))
		l.pitch = length / l.count
		l.adjusted = math.Abs(l.count*p-length) > 1000*(tileFitToleranceMeters+floatingPointErrorMargin)
	} else {
		l.count = math.Floor(ratio + floatingPointErrorMargin)
		l.margin = math.Max(0, (length-l.count*p)/2)
	}
	return l
}

func (g *Grooving) Problems(grid Grid) []configjson.Problem {
	if g == nil {
		return nil
	}
	l := g.layout(grid)
	if g.PitchMillimeters > l.length+floatingPointErrorMargin {
		return []configjson.Problem{{Path: "surface.grooving.pitchMillimeters", Message: fmt.Sprintf("must not exceed the available length of %g mm", l.length)}}
	}
	if !(l.count >= 1 && l.count <= math.MaxInt32) {
		return []configjson.Problem{{Path: "surface.grooving.pitchMillimeters", Message: "pitch produces too many grooves"}}
	}
	if g.Waviness.Shared.AmplitudeMillimeters/l.pitch > math.MaxInt32-l.count {
		return []configjson.Problem{{Path: "surface.grooving.waviness.shared.amplitudeMillimeters", Message: "displacement exceeds the groove index range; reduce amplitude or increase pitch"}}
	}
	if l.pitch-g.WidthMillimeters <= grooveTolerance(l.pitch) {
		return []configjson.Problem{{Path: "surface.grooving.widthMillimeters", Message: fmt.Sprintf("must be less than the fitted pitch of %.15g mm", l.pitch)}}
	}
	if g.minimumGap(l) <= grooveTolerance(l.pitch) {
		return []configjson.Problem{{Path: "surface.grooving.waviness.individual.amplitudeMillimeters", Message: fmt.Sprintf("must be less than %.15g mm to keep grooves separate", (l.pitch-g.WidthMillimeters)/2)}}
	}
	for _, v := range []struct {
		name string
		wave GrooveVariation
	}{{"shared", g.Waviness.Shared}, {"individual", g.Waviness.Individual}} {
		if v.wave.cellCount(l.alongMeters) > math.MaxInt32 {
			return []configjson.Problem{{Path: "surface.grooving.waviness." + v.name + ".wavelengthMeters", Message: "wavelength produces too many noise intervals"}}
		}
	}
	return nil
}

func (g *Grooving) minimumGap(l grooveLayout) float64 {
	return l.pitch - g.WidthMillimeters - 2*g.Waviness.Individual.AmplitudeMillimeters
}

func (w GrooveVariation) cellCount(length float64) float64 {
	if w.AmplitudeMillimeters == 0 {
		return 0
	}
	return math.Max(2, math.Round(2*length/w.WavelengthMeters))
}

func (g *Grooving) samplesPerPixel(l grooveLayout) float64 {
	shared, individual := g.Waviness.Shared, g.Waviness.Individual
	// 5 次補間の最大傾きは 15/8 で、隣接する制御点の変位差は振幅の 2 倍以下。
	travel := 3.75 * (shared.AmplitudeMillimeters*shared.cellCount(l.alongMeters) + individual.AmplitudeMillimeters*individual.cellCount(l.alongMeters))
	pixel := l.length / float64(l.pixels)
	gap := l.pitch - g.WidthMillimeters
	if l.count > 1 {
		gap = min(gap, max(g.minimumGap(l), pixel/4))
	}
	step := min(pixel, g.WidthMillimeters)
	tolerance := 0.0
	if gap < step {
		step, tolerance = gap, grooveTolerance(l.pitch)
	}
	return math.Max(1, grooveCeil(travel/float64(l.alongPixels), step, tolerance))
}

func (g *Grooving) Warnings(grid Grid) []Warning {
	if g == nil {
		return nil
	}
	l := g.layout(grid)
	var warnings []Warning
	if l.adjusted {
		warnings = append(warnings, Warning{"grooving-pitch-adjusted", "surface.grooving.pitchMillimeters", fmt.Sprintf("pitch adjusted from %g to %.6g mm for %.0f grooves", g.PitchMillimeters, l.pitch, l.count)})
	}
	flag := "--width"
	if g.Direction == Transverse {
		flag = "--height"
	}
	check := func(width, tolerance float64, kind, path string) {
		required := grooveCeil(2*l.length, width, tolerance)
		if float64(l.pixels) >= required {
			return
		}
		pixels := fmt.Sprintf("%.5g", width*float64(l.pixels)/l.length)
		if pixels == "2" {
			pixels = "less than 2"
		}
		message := fmt.Sprintf("groove %s is %s px; need %s %.0f or more for 2 px", kind, pixels, flag, required)
		if required > 8192 {
			message = fmt.Sprintf("groove %s is less than 2 px even at %s 8192; use a smaller generate-surface tile for a detail normal map", kind, flag)
		}
		warnings = append(warnings, Warning{"grooving-" + kind + "-too-thin", "surface.grooving." + path, message})
	}
	check(g.WidthMillimeters, 0, "width", "widthMillimeters")
	check(l.pitch-g.WidthMillimeters, grooveTolerance(l.pitch), "gap", "pitchMillimeters")
	if g.samplesPerPixel(l) > maxGrooveSamples {
		alongFlag := "--height"
		if g.Direction == Transverse {
			alongFlag = "--width"
		}
		warnings = append(warnings, Warning{"grooving-waviness-undersampled", "surface.grooving.waviness", fmt.Sprintf("groove displacement may be undersampled; increase %s or reduce waviness", alongFlag)})
	}
	return warnings
}

type Groove struct {
	DepthMillimeters, Occlusion float32
}

type GrooveProfile struct {
	transverse bool
	samples    []Groove
	wave       *grooveWave
}

func (g *Grooving) Profile(grid Grid, seed int32) GrooveProfile {
	if g == nil {
		return GrooveProfile{}
	}
	l := g.layout(grid)
	p := GrooveProfile{transverse: g.Direction == Transverse}
	wave := &grooveWave{layout: l, width: g.WidthMillimeters, depth: g.DepthMillimeters, pixel: l.length / float64(l.pixels), repeat: grid.TileableU || p.transverse}
	if g.Waviness.Shared.AmplitudeMillimeters != 0 || g.Waviness.Individual.AmplitudeMillimeters != 0 {
		shared := g.Waviness.Shared.noise(seed, streamGrooveShared, l.alongMeters)
		wave.individual = g.Waviness.Individual.noise(seed, streamGrooveIndividual, l.alongMeters)
		wave.steps = int(min(maxGrooveSamples, g.samplesPerPixel(l)))
		pixels := l.alongPixels * wave.steps
		wave.shifts = make([]float64, pixels)
		for i := range wave.shifts {
			wave.shifts[i] = shared.offset(0, (float64(i)+0.5)/float64(pixels))
		}
		p.wave = wave
	} else {
		p.samples = make([]Groove, l.pixels)
		for i := range p.samples {
			p.samples[i] = wave.groove(wave.coverage(i, 0, 0))
		}
	}
	return p
}

func (p GrooveProfile) At(x, y int) Groove {
	if p.transverse {
		x, y = y, x
	}
	if w := p.wave; w != nil {
		sum := 0.0
		for i := y * w.steps; i < (y+1)*w.steps; i++ {
			sum += w.coverage(x, w.shifts[i], (float64(i)+0.5)/float64(len(w.shifts)))
		}
		return w.groove(sum / float64(w.steps))
	}
	if p.samples == nil {
		return Groove{}
	}
	return p.samples[x]
}

type grooveWave struct {
	steps               int
	layout              grooveLayout
	width, depth, pixel float64
	repeat              bool
	shifts              []float64
	individual          grooveNoise
}

func (w *grooveWave) coverage(i int, shift, along float64) float64 {
	l := w.layout
	cumulativeWidth := func(edge int) float64 {
		t := float64(edge)*w.pixel - shift - l.margin
		if !w.repeat {
			t = min(max(t, 0), l.count*l.pitch)
		}
		k := math.Floor(t / l.pitch)
		id := int(k)
		if w.repeat && w.individual.amplitude != 0 {
			id = resample.Wrap(id, int(l.count))
		}
		start := (l.pitch-w.width)/2 + w.individual.offset(id, along)
		return k*w.width + min(max(t-k*l.pitch-start, 0), w.width)
	}
	return min(max((cumulativeWidth(i+1)-cumulativeWidth(i))/w.pixel, 0), 1)
}

func (w *grooveWave) groove(c float64) Groove {
	return Groove{float32(w.depth * c), float32(c * w.depth / (w.width + 2*w.depth))}
}

type grooveNoise struct {
	source    randomSource
	amplitude float64
	cells     int
}

func (w GrooveVariation) noise(seed int32, stream randomStream, length float64) grooveNoise {
	if w.AmplitudeMillimeters == 0 {
		return grooveNoise{}
	}
	return grooveNoise{newRandomSource(seed, stream), w.AmplitudeMillimeters, int(w.cellCount(length))}
}

func (n grooveNoise) offset(id int, along float64) float64 {
	if n.amplitude == 0 {
		return 0
	}
	phase := n.source.uniform(id, -1)
	cell, t := cellAndEasedRatio(along*float64(n.cells) + phase)
	a := signed(n.source.uniform(id, cell%n.cells))
	b := signed(n.source.uniform(id, (cell+1)%n.cells))
	return n.amplitude * (a + (b-a)*t)
}
