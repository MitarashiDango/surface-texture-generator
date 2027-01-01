package roadcli

import (
	"math"

	"github.com/MitarashiDango/surface-texture-generator/internal/configjson"
	"github.com/MitarashiDango/surface-texture-generator/internal/road"
	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
)

type result struct {
	SchemaVersion    int               `json:"schemaVersion"`
	Width            int               `json:"width"`
	Height           int               `json:"height"`
	RoadWidthMeters  float64           `json:"roadWidthMeters"`
	TileLengthMeters float64           `json:"tileLengthMeters"`
	Files            map[string]string `json:"files"`
	NormalFormat     string            `json:"normalFormat,omitempty"`
	Layout           resultLayout      `json:"layout"`
	Warnings         []surface.Warning `json:"warnings"`
}

type resultLayout struct {
	Lanes []resultSpan `json:"lanes"`
	Lines []resultLine `json:"lines"`
}

type resultLine struct {
	Strokes []resultSpan `json:"strokes"`
}

type resultSpan struct {
	UStartMeters float64 `json:"uStartMeters"`
	UEndMeters   float64 `json:"uEndMeters"`
}

func newResult(config road.Config, layout road.Layout, options generateOptions, files map[string]string) result {
	out := result{
		SchemaVersion:    configjson.SchemaVersion,
		Width:            options.width,
		Height:           options.height,
		RoadWidthMeters:  withoutFloatingPointError(layout.RoadWidthMeters),
		TileLengthMeters: config.TileLengthMeters,
		Files:            files,
		Layout: resultLayout{
			Lanes: toResultSpans(layout.Lanes),
			Lines: make([]resultLine, len(layout.Lines)),
		},
		Warnings: road.CheckWarnings(config, layout, options.width, options.height),
	}
	if options.generates(mapNormal) {
		out.NormalFormat = options.normalFormat
	}
	for i, line := range layout.Lines {
		out.Layout.Lines[i] = resultLine{Strokes: toResultSpans(line.Strokes)}
	}
	return out
}

type surfaceResult struct {
	SchemaVersion int               `json:"schemaVersion"`
	Width         int               `json:"width"`
	Height        int               `json:"height"`
	SizeMeters    resultSize        `json:"sizeMeters"`
	Files         map[string]string `json:"files"`
	NormalFormat  string            `json:"normalFormat,omitempty"`
	Warnings      []surface.Warning `json:"warnings"`
}

type resultSize struct {
	U float64 `json:"u"`
	V float64 `json:"v"`
}

func newSurfaceResult(tile surface.Tile, options generateOptions, files map[string]string) surfaceResult {
	out := surfaceResult{
		SchemaVersion: configjson.SchemaVersion,
		Width:         options.width,
		Height:        options.height,
		SizeMeters:    resultSize{U: tile.SizeMeters.U, V: tile.SizeMeters.V},
		Files:         files,
		Warnings:      tile.CheckWarnings(options.width, options.height),
	}
	if options.generates(mapNormal) {
		out.NormalFormat = options.normalFormat
	}
	return out
}

func toResultSpans(spans []road.Span) []resultSpan {
	converted := make([]resultSpan, len(spans))
	for i, span := range spans {
		converted[i] = resultSpan{UStartMeters: withoutFloatingPointError(span.StartMeters), UEndMeters: withoutFloatingPointError(span.EndMeters)}
	}
	return converted
}

func withoutFloatingPointError(meters float64) float64 {
	return math.Round(meters*1e9) / 1e9
}
