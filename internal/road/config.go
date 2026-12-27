package road

import (
	"github.com/MitarashiDango/surface-texture-generator/internal/imageio"
	"github.com/MitarashiDango/surface-texture-generator/internal/srgb"
	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
)

type Config struct {
	TileLengthMeters float64
	Seed             int32
	Surface          surface.Config
	LeftShoulder     Shoulder
	RightShoulder    Shoulder
	Lanes            []Lane
	Lines            []Line
	Weathering       Weathering
}

type Shoulder struct {
	WidthMeters float64
	Tint        float64
}

type Lane struct {
	Label              string
	WidthMeters        float64
	SurfaceTint        *SurfaceTint
	TireTrackWearBoost float64
	TireTrack          *TireTrack
}

type SurfaceTint struct {
	Color    srgb.Color
	Strength float64
}

type TireTrack struct {
	WidthMeters         float64
	SpacingMeters       float64
	Color               srgb.Color
	Opacity             float64
	WanderMeters        float64
	Unevenness          float64
	SmoothnessBoost     float64
	Flattening          float64
	RutDepthMillimeters float64
	ExposureBoost       float64
}

type Line struct {
	Label          string
	Strokes        []Stroke
	SpacingsMeters []float64
}

type StrokeType string

const (
	StrokeNone   StrokeType = "none"
	StrokeSolid  StrokeType = "solid"
	StrokeDashed StrokeType = "dashed"
)

type Stroke struct {
	Type                 StrokeType
	Color                srgb.Color
	WidthMeters          float64
	DashLengthMeters     float64
	DashGapMeters        float64
	DashOffsetMeters     float64
	PaintThicknessFactor float64
	WeatheringOverride   *WeatheringOverride
	WearMask             *WearMask
}

func (s Stroke) Drawn() bool {
	return s.Type != StrokeNone && s.WidthMeters > 0
}

type WeatheringOverride struct {
	Wear float64
	Fade float64
}

type WearMask struct {
	Image        imageio.Ref
	Strength     float64
	LengthMeters float64
}

type Weathering struct {
	LineWear                     float64
	LineFade                     float64
	LineEdgeFade                 float64
	LineEdgeFadeWidthMillimeters float64
	TireTrackWear                float64
	TireTrackMarkingWearStrength float64
	TireTrack                    TireTrack
	OilStain                     float64
	WetSurface                   bool
	Wetness                      float64
	Puddles                      *Puddles
	LinePeeling                  float64
	PaintLeveling                float64
	PaintThicknessMillimeters    float64
	Cracks                       *Cracks
}

type Puddles struct {
	LevelMillimeters      float64
	UndulationMillimeters float64
}

type Cracks struct {
	Amount           float64
	SizeMeters       float64
	WidthMillimeters float64
	DepthMillimeters float64
}
