package road

import "math"

type Span struct {
	StartMeters float64
	EndMeters   float64
}

func (s Span) center() float64 {
	return (s.StartMeters + s.EndMeters) / 2
}

type LineLayout struct {
	Slot    Span
	Strokes []Span
}

type Layout struct {
	RoadWidthMeters float64
	LeftShoulder    Span
	RightShoulder   Span
	Lanes           []Span
	Lines           []LineLayout
}

func ResolveLayout(config Config) Layout {
	layout := Layout{
		Lanes: make([]Span, 0, len(config.Lanes)),
		Lines: make([]LineLayout, 0, len(config.Lines)),
	}
	position := 0.0
	advance := func(widthMeters float64) Span {
		span := Span{StartMeters: position, EndMeters: position + widthMeters}
		position = span.EndMeters
		return span
	}

	layout.LeftShoulder = advance(config.LeftShoulder.WidthMeters)
	for i, line := range config.Lines {
		placed := placeLine(line, position)
		position = placed.Slot.EndMeters
		layout.Lines = append(layout.Lines, placed)
		if i < len(config.Lanes) {
			layout.Lanes = append(layout.Lanes, advance(config.Lanes[i].WidthMeters))
		}
	}
	layout.RightShoulder = advance(config.RightShoulder.WidthMeters)
	layout.RoadWidthMeters = position
	return layout
}

func placeLine(line Line, slotStart float64) LineLayout {
	centers := make([]float64, len(line.Strokes))
	for i := 1; i < len(centers); i++ {
		centers[i] = centers[i-1] + line.SpacingsMeters[i-1]
	}

	left, right := math.Inf(1), math.Inf(-1)
	for i, stroke := range line.Strokes {
		if stroke.Drawn() {
			left = min(left, centers[i]-stroke.WidthMeters/2)
			right = max(right, centers[i]+stroke.WidthMeters/2)
		}
	}

	placed := LineLayout{
		Slot:    Span{StartMeters: slotStart, EndMeters: slotStart},
		Strokes: make([]Span, len(line.Strokes)),
	}
	if left > right {
		for i := range placed.Strokes {
			placed.Strokes[i] = placed.Slot
		}
		return placed
	}

	placed.Slot.EndMeters = slotStart + (right - left)
	for i, stroke := range line.Strokes {
		if stroke.Drawn() {
			start := slotStart + (centers[i] - stroke.WidthMeters/2 - left)
			placed.Strokes[i] = Span{StartMeters: start, EndMeters: start + stroke.WidthMeters}
			continue
		}
		center := slotStart + (centers[i] - left)
		center = min(max(center, placed.Slot.StartMeters), placed.Slot.EndMeters)
		placed.Strokes[i] = Span{StartMeters: center, EndMeters: center}
	}
	return placed
}
