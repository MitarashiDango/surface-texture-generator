package road

import (
	"fmt"

	"github.com/MitarashiDango/surface-texture-generator/internal/configjson"
	"github.com/MitarashiDango/surface-texture-generator/internal/imageio"
	"github.com/MitarashiDango/surface-texture-generator/internal/srgb"
	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
)

var unitInterval = configjson.Between(0, 1)

func Parse(data []byte, baseDir string) (Config, []configjson.Problem) {
	doc, root := configjson.Parse(data)
	var config Config
	if root != nil {
		config = parseRoot(root, baseDir)
	}
	problems := doc.Finish()
	if len(problems) == 0 {
		width := ResolveLayout(config).RoadWidthMeters
		area := width * config.TileLengthMeters
		problems = config.Surface.AreaProblems("tileLengthMeters", "the road area (road width x tile length)", area)
		problems = append(problems, config.Surface.Grooving.Problems(surface.Grid{SizeU: width, SizeV: config.TileLengthMeters})...)
	}
	return config, problems
}

func parseRoot(root *configjson.Object, baseDir string) Config {
	if !root.RequireSchemaVersion() {
		return Config{}
	}

	config := Config{
		TileLengthMeters: root.Number("tileLengthMeters", 10.0, configjson.Positive),
		Seed:             root.Seed(),
		Surface:          surface.Parse(root.Object("surface"), baseDir),
		LeftShoulder:     parseShoulder(root.Object("leftShoulder")),
		RightShoulder:    parseShoulder(root.Object("rightShoulder")),
		Weathering:       parseWeathering(root.Object("weathering")),
	}

	lanes := root.RequiredArray("lanes")
	if lanes != nil && lanes.Len() == 0 {
		root.Problem("lanes", "must contain at least 1 lane")
	}
	for i := range lanes.Len() {
		config.Lanes = append(config.Lanes, parseLane(lanes.Object(i)))
	}

	lines := root.RequiredArray("lines")
	for i := range lines.Len() {
		config.Lines = append(config.Lines, parseLine(lines.Object(i), config.TileLengthMeters, baseDir))
	}
	if lanes != nil && lines != nil && lines.Len() != lanes.Len()+1 {
		root.Problem("lines", fmt.Sprintf("must contain %d items (the number of lanes + 1), but contains %d", lanes.Len()+1, lines.Len()))
	}
	return config
}

func parseShoulder(object *configjson.Object) Shoulder {
	return Shoulder{
		WidthMeters: object.Number("widthMeters", 0.75, configjson.NonNegative),
		Tint:        object.Number("tint", 0.04, configjson.Between(-0.5, 0.5)),
	}
}

func parseLane(object *configjson.Object) Lane {
	lane := Lane{
		Label:              object.String("label", ""),
		WidthMeters:        object.Number("widthMeters", 3.0, configjson.Positive),
		TireTrackWearBoost: object.Number("tireTrackWearBoost", 0, unitInterval),
	}
	if tint := object.Object("surfaceTint"); tint != nil {
		lane.SurfaceTint = &SurfaceTint{
			Color:    tint.RequiredColor("color"),
			Strength: tint.Number("strength", 0.7, unitInterval),
		}
	}
	if track := object.Object("tireTrack"); track != nil {
		tireTrack := withTireTrackChanges(track, TireTrack{
			WidthMeters:   track.RequiredNumber("widthMeters", configjson.Positive),
			SpacingMeters: track.RequiredNumber("spacingMeters", configjson.NonNegative),
			Color:         track.RequiredColor("color"),
			Opacity:       track.RequiredNumber("opacity", unitInterval),
		})
		lane.TireTrack = &tireTrack
	}
	return lane
}

func parseLine(object *configjson.Object, tileLengthMeters float64, baseDir string) Line {
	line := Line{Label: object.String("label", "")}

	strokes := object.Array("strokes")
	for i := range strokes.Len() {
		line.Strokes = append(line.Strokes, parseStroke(strokes.Object(i), tileLengthMeters, baseDir))
	}

	spacings := object.Array("spacingsMeters")
	for i := range spacings.Len() {
		line.SpacingsMeters = append(line.SpacingsMeters, spacings.Number(i, configjson.NonNegative))
	}
	if want := max(0, strokes.Len()-1); spacings.Len() != want {
		object.Problem("spacingsMeters", fmt.Sprintf("must contain %d items (the number of strokes - 1), but contains %d", want, spacings.Len()))
	}
	return line
}

func parseStroke(object *configjson.Object, tileLengthMeters float64, baseDir string) Stroke {
	strokeType, ok := object.Enum("type", string(StrokeSolid), string(StrokeNone), string(StrokeSolid), string(StrokeDashed))
	if !ok {
		object.IgnoreRest()
		return Stroke{Type: StrokeNone}
	}
	if StrokeType(strokeType) == StrokeNone {
		object.Ignore("color", "widthMeters", "dashLengthMeters", "dashGapMeters", "dashOffsetMeters",
			"paintThicknessFactor", "weatheringOverride", "wearMask")
		return Stroke{Type: StrokeNone}
	}

	stroke := Stroke{
		Type:                 StrokeType(strokeType),
		Color:                object.Color("color", srgb.Color{R: 0xFF, G: 0xFF, B: 0xFF}),
		WidthMeters:          object.Number("widthMeters", 0.15, configjson.NonNegative),
		PaintThicknessFactor: object.Number("paintThicknessFactor", 1.0, configjson.NonNegative),
	}
	if stroke.Type == StrokeDashed {
		stroke.DashLengthMeters = object.Number("dashLengthMeters", 5.0, configjson.Positive)
		stroke.DashGapMeters = object.Number("dashGapMeters", 5.0, configjson.Positive)
		stroke.DashOffsetMeters = object.Number("dashOffsetMeters", 2.5, configjson.Any)
	} else {
		object.Ignore("dashLengthMeters", "dashGapMeters", "dashOffsetMeters")
	}
	if override := object.Object("weatheringOverride"); override != nil {
		stroke.WeatheringOverride = &WeatheringOverride{
			Wear: override.RequiredNumber("wear", unitInterval),
			Fade: override.RequiredNumber("fade", unitInterval),
		}
	}
	if mask := object.Object("wearMask"); mask != nil {
		stroke.WearMask = &WearMask{
			Image:        imageio.ParseRef(mask.RequiredObject("image"), baseDir),
			Strength:     mask.Number("strength", 1.0, unitInterval),
			LengthMeters: mask.Number("lengthMeters", tileLengthMeters, configjson.Positive),
		}
	}
	return stroke
}

func parseWeathering(object *configjson.Object) Weathering {
	track := object.Object("tireTrack")
	weathering := Weathering{
		LineWear:                     object.Number("lineWear", 0.15, unitInterval),
		LineFade:                     object.Number("lineFade", 0.08, unitInterval),
		LineEdgeFade:                 object.Number("lineEdgeFade", 0.08, unitInterval),
		LineEdgeFadeWidthMillimeters: object.Number("lineEdgeFadeWidthMillimeters", 8.0, configjson.NonNegative),
		TireTrackWear:                object.Number("tireTrackWear", 0, unitInterval),
		TireTrackMarkingWearStrength: object.Number("tireTrackMarkingWearStrength", 0.5, unitInterval),
		TireTrack: withTireTrackChanges(track, TireTrack{
			WidthMeters:   track.Number("widthMeters", 1.08, configjson.Positive),
			SpacingMeters: track.Number("spacingMeters", 1.70, configjson.NonNegative),
			Color:         track.Color("color", srgb.Color{R: 0x0D, G: 0x0D, B: 0x0F}),
			Opacity:       track.Number("opacity", 0.30, unitInterval),
		}),
		OilStain:                  object.Number("oilStain", 0, unitInterval),
		WetSurface:                object.Bool("wetSurface", false),
		Wetness:                   object.Number("wetness", 0, unitInterval),
		LinePeeling:               object.Number("linePeeling", 0, unitInterval),
		PaintLeveling:             object.Number("paintLeveling", 0, unitInterval),
		PaintThicknessMillimeters: object.Number("paintThicknessMillimeters", 3.5, configjson.NonNegative),
	}
	if puddles := object.Object("puddles"); puddles != nil {
		weathering.Puddles = &Puddles{
			LevelMillimeters:      puddles.RequiredNumber("levelMillimeters", configjson.Any),
			UndulationMillimeters: puddles.Number("undulationMillimeters", 0.9, configjson.NonNegative),
		}
	}
	if cracks := object.Object("cracks"); cracks != nil {
		weathering.Cracks = &Cracks{
			Amount:           cracks.RequiredNumber("amount", unitInterval),
			SizeMeters:       cracks.Number("sizeMeters", 0.15, configjson.Positive),
			WidthMillimeters: cracks.Number("widthMillimeters", 2.0, configjson.Positive),
			DepthMillimeters: cracks.Number("depthMillimeters", 4.0, configjson.NonNegative),
		}
	}
	return weathering
}

func withTireTrackChanges(object *configjson.Object, track TireTrack) TireTrack {
	track.WanderMeters = object.Number("wanderMeters", 0, configjson.NonNegative)
	track.Unevenness = object.Number("unevenness", 0, unitInterval)
	track.SmoothnessBoost = object.Number("smoothnessBoost", 0, unitInterval)
	track.Flattening = object.Number("flattening", 0, unitInterval)
	track.RutDepthMillimeters = object.Number("rutDepthMillimeters", 0, configjson.NonNegative)
	track.ExposureBoost = object.Number("exposureBoost", 0, unitInterval)
	return track
}
