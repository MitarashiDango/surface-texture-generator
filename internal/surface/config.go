// Package surface - 道路以外の地面のテクスチャーにも使う下地の処理。internal/road には依存させない。
package surface

import (
	"github.com/MitarashiDango/surface-texture-generator/internal/configjson"
	"github.com/MitarashiDango/surface-texture-generator/internal/imageio"
	"github.com/MitarashiDango/surface-texture-generator/internal/srgb"
)

type ColorSource string

const (
	ColorProcedural ColorSource = "procedural"
	ColorImage      ColorSource = "image"
)

type HeightSource string

const (
	HeightNoise     HeightSource = "noise"
	HeightImage     HeightSource = "image"
	HeightLuminance HeightSource = "luminance"
	HeightStones    HeightSource = "stones"
	HeightNone      HeightSource = "none"
)

type ScalarSource string

const (
	ScalarProcedural ScalarSource = "procedural"
	ScalarImage      ScalarSource = "image"
)

type NoiseStyle string

const (
	NoiseSmooth    NoiseStyle = "smooth"
	NoiseStandard  NoiseStyle = "standard"
	NoiseAggregate NoiseStyle = "aggregate"
	NoiseCoarse    NoiseStyle = "coarse"
	NoiseWorn      NoiseStyle = "worn"
	NoiseConcrete  NoiseStyle = "concrete"
)

type Interpolation string

const (
	InterpolationLinear Interpolation = "linear"
	InterpolationCubic  Interpolation = "cubic"
)

const (
	DefaultGrainMillimeters = 8.0
	minGrainMillimeters     = 1.0
	maxGrainMillimeters     = 50.0

	// minVariationSizeMeters - ムラ生成用格子のセルはムラの大きさの約 11 分の 1 になる。
	// 0.1 m 未満を許容するとセルが 8 mm の粒より細かくなり、面積の上限で抑えているメモリー使用量を超える。
	minVariationSizeMeters = 0.1
)

type Config struct {
	GrainMillimeters float64
	ImageSizeMeters  SizeUV
	SeamBlend        SeamBlend
	Color            Color
	Height           Height
	Smoothness       Scalar
	AO               Scalar
	Grooving         *Grooving
	Variations       []Variation
}

type Variation struct {
	SizeMeters         SizeUV
	ColorStrength      float64
	SmoothnessStrength float64
}

type SizeUV struct {
	U, V float64
}

type SeamBlend struct {
	U, V         bool
	OverlapRatio float64
}

type Color struct {
	Source ColorSource

	BaseColor         srgb.Color
	BrightSpeckAmount float64
	DarkSpeckAmount   float64
	SpeckHueVariation float64

	Image   imageio.File
	Flatten Flatten
}

type Flatten struct {
	Strength    float64
	RadiusRatio float64
}

type Height struct {
	Source HeightSource

	Style         NoiseStyle
	Interpolation Interpolation
	Intensity     float64
	Exposure      float64

	Image            imageio.Ref
	RangeMillimeters float64
	Invert           bool
}

type Scalar struct {
	Source ScalarSource
	Image  imageio.Ref
}

func (c Config) UsesImage() bool {
	return c.Color.Source == ColorImage ||
		c.Height.Source == HeightImage ||
		c.Smoothness.Source == ScalarImage ||
		c.AO.Source == ScalarImage
}

func Parse(object *configjson.Object, baseDir string) Config {
	var config Config
	config.GrainMillimeters = object.Number("grainMillimeters", DefaultGrainMillimeters, configjson.Between(minGrainMillimeters, maxGrainMillimeters))
	config.Color = parseColor(object.Object("color"), baseDir)
	config.Height = parseHeight(object.Object("height"), config.Color.Source, baseDir)
	config.Smoothness = parseScalar(object.Object("smoothness"), baseDir)
	config.AO = parseScalar(object.Object("ao"), baseDir)
	config.Grooving = parseGrooving(object.Object("grooving"))
	config.Variations = parseVariations(object.Array("variations"))

	if !config.UsesImage() {
		object.Ignore("imageSizeMeters", "seamBlend")
		return config
	}
	size := object.RequiredObject("imageSizeMeters")
	config.ImageSizeMeters = SizeUV{
		U: size.RequiredNumber("u", configjson.Positive),
		V: size.RequiredNumber("v", configjson.Positive),
	}
	seamBlend := object.Object("seamBlend")
	config.SeamBlend = SeamBlend{
		U:            seamBlend.Bool("u", true),
		V:            seamBlend.Bool("v", true),
		OverlapRatio: seamBlend.Number("overlapRatio", 0.15, configjson.AboveUpTo(0, 0.5)),
	}
	return config
}

func readSource(channel *configjson.Object, sourceOfOmittedChannel string, allowed ...string) (source string, valid bool) {
	if channel == nil {
		return sourceOfOmittedChannel, true
	}
	return channel.RequiredEnum("source", allowed...)
}

func parseColor(object *configjson.Object, baseDir string) Color {
	source, ok := readSource(object, string(ColorProcedural), string(ColorProcedural), string(ColorImage))
	if !ok {
		object.IgnoreRest()
		return Color{Source: ColorProcedural}
	}
	if ColorSource(source) == ColorImage {
		object.Ignore("baseColor", "brightSpeckAmount", "darkSpeckAmount", "speckHueVariation")
		flatten := object.Object("flatten")
		return Color{
			Source: ColorImage,
			Image:  imageio.ParseFile(object.RequiredObject("image"), baseDir),
			Flatten: Flatten{
				Strength:    flatten.Number("strength", 0, configjson.Between(0, 1)),
				RadiusRatio: flatten.Number("radiusRatio", 0.25, configjson.AboveUpTo(0, 0.5)),
			},
		}
	}
	object.Ignore("image", "flatten")
	color := Color{
		Source:            ColorProcedural,
		BaseColor:         object.Color("baseColor", srgb.Color{R: 0x4A, G: 0x48, B: 0x44}),
		BrightSpeckAmount: object.Number("brightSpeckAmount", 0.015, configjson.Between(0, 1)),
		DarkSpeckAmount:   object.Number("darkSpeckAmount", 0.008, configjson.Between(0, 1)),
		SpeckHueVariation: object.Number("speckHueVariation", 0, configjson.Between(0, 5)),
	}
	if color.BrightSpeckAmount+color.DarkSpeckAmount > 1 {
		object.Problem("darkSpeckAmount", "brightSpeckAmount + darkSpeckAmount must be 1 or less")
	}
	return color
}

func parseHeight(object *configjson.Object, colorSource ColorSource, baseDir string) Height {
	fallback := HeightNoise
	if colorSource == ColorImage {
		fallback = HeightLuminance
	}
	source, ok := readSource(object, string(fallback),
		string(HeightNoise), string(HeightImage), string(HeightLuminance), string(HeightStones), string(HeightNone))
	if !ok {
		object.IgnoreRest()
		return Height{Source: HeightNone}
	}
	switch HeightSource(source) {
	case HeightImage:
		object.Ignore("style", "interpolation", "intensity", "exposure", "invert")
		return Height{
			Source:           HeightImage,
			Image:            imageio.ParseRef(object.RequiredObject("image"), baseDir),
			RangeMillimeters: object.Number("rangeMillimeters", 2.0, configjson.NonNegative),
		}
	case HeightLuminance:
		object.Ignore("style", "interpolation", "intensity", "exposure", "image")
		if colorSource != ColorImage {
			object.Problem("source", `"luminance" requires color.source to be "image"`)
		}
		return Height{
			Source:           HeightLuminance,
			RangeMillimeters: object.Number("rangeMillimeters", 2.0, configjson.NonNegative),
			Invert:           object.Bool("invert", false),
		}
	case HeightStones:
		object.Ignore("style", "interpolation", "image", "rangeMillimeters", "invert")
		return Height{
			Source:    HeightStones,
			Intensity: object.Number("intensity", 1.0, configjson.NonNegative),
			Exposure:  object.Number("exposure", 0.7, configjson.Between(0, 1)),
		}
	case HeightNone:
		object.Ignore("style", "interpolation", "intensity", "exposure", "image", "rangeMillimeters", "invert")
		return Height{Source: HeightNone}
	}
	object.Ignore("exposure", "image", "rangeMillimeters", "invert")
	style, _ := object.Enum("style", string(NoiseStandard),
		string(NoiseSmooth), string(NoiseStandard), string(NoiseAggregate),
		string(NoiseCoarse), string(NoiseWorn), string(NoiseConcrete))
	interpolation, _ := object.Enum("interpolation", string(InterpolationLinear), string(InterpolationLinear), string(InterpolationCubic))
	return Height{
		Source:        HeightNoise,
		Style:         NoiseStyle(style),
		Interpolation: Interpolation(interpolation),
		Intensity:     object.Number("intensity", 1.0, configjson.NonNegative),
	}
}

func parseScalar(object *configjson.Object, baseDir string) Scalar {
	source, ok := readSource(object, string(ScalarProcedural), string(ScalarProcedural), string(ScalarImage))
	if !ok {
		object.IgnoreRest()
		return Scalar{Source: ScalarProcedural}
	}
	if ScalarSource(source) == ScalarImage {
		return Scalar{
			Source: ScalarImage,
			Image:  imageio.ParseRef(object.RequiredObject("image"), baseDir),
		}
	}
	object.Ignore("image")
	return Scalar{Source: ScalarProcedural}
}

func parseVariations(array *configjson.Array) []Variation {
	var variations []Variation
	for i := range array.Len() {
		object := array.Object(i)
		size := object.RequiredObject("sizeMeters")
		variations = append(variations, Variation{
			SizeMeters: SizeUV{
				U: size.RequiredNumber("u", configjson.AtLeast(minVariationSizeMeters)),
				V: size.RequiredNumber("v", configjson.AtLeast(minVariationSizeMeters)),
			},
			ColorStrength:      object.Number("colorStrength", 0, configjson.Between(0, 1)),
			SmoothnessStrength: object.Number("smoothnessStrength", 0, configjson.Between(-1, 1)),
		})
	}
	return variations
}
