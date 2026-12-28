package surface_test

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/MitarashiDango/surface-texture-generator/internal/configjson"
	"github.com/MitarashiDango/surface-texture-generator/internal/imageio"
	"github.com/MitarashiDango/surface-texture-generator/internal/srgb"
	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
)

func parseSurface(t *testing.T, baseDir, surfaceJSON string) (surface.Config, []string) {
	t.Helper()
	doc, root := configjson.Parse([]byte(`{"surface": ` + surfaceJSON + `}`))
	if root == nil {
		t.Fatalf("the test input is not valid JSON: %v", doc.Finish())
	}
	config := surface.Parse(root.Object("surface"), baseDir)
	var paths []string
	for _, problem := range doc.Finish() {
		paths = append(paths, problem.Path)
	}
	return config, paths
}

func assertConfig(t *testing.T, got, want surface.Config, problems []string) {
	t.Helper()
	if len(problems) != 0 {
		t.Fatalf("problems = %v; want none", problems)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("config =\n%+v\nwant\n%+v", got, want)
	}
}

func TestParseWithoutSurfaceGeneratesEveryChannel(t *testing.T) {
	doc, root := configjson.Parse([]byte(`{}`))
	config := surface.Parse(root.Object("surface"), t.TempDir())

	want := surface.Config{
		GrainMillimeters: surface.DefaultGrainMillimeters,
		Color: surface.Color{
			Source:            surface.ColorProcedural,
			BaseColor:         srgb.Color{R: 0x4A, G: 0x48, B: 0x44},
			BrightSpeckAmount: 0.015,
			DarkSpeckAmount:   0.008,
		},
		Height:     surface.Height{Source: surface.HeightNoise, Style: surface.NoiseStandard, Interpolation: surface.InterpolationLinear, Intensity: 1.0},
		Smoothness: surface.Scalar{Source: surface.ScalarProcedural},
		AO:         surface.Scalar{Source: surface.ScalarProcedural},
	}
	if problems := doc.Finish(); len(problems) != 0 {
		t.Fatalf("problems = %v; want none", problems)
	}
	if !reflect.DeepEqual(config, want) {
		t.Errorf("config =\n%+v\nwant\n%+v", config, want)
	}
	if config.UsesImage() {
		t.Errorf("UsesImage() = true; want false")
	}
}

func TestParseProceduralChannelsWithExplicitValues(t *testing.T) {
	config, problems := parseSurface(t, t.TempDir(), `{
		"grainMillimeters": 2.5,
		"color": {"source": "procedural", "baseColor": "#102030", "brightSpeckAmount": 0.4, "darkSpeckAmount": 0.6, "speckHueVariation": 5},
		"height": {"source": "noise", "style": "concrete", "interpolation": "cubic", "intensity": 0},
		"smoothness": {"source": "procedural"},
		"ao": {"source": "procedural"}
	}`)

	assertConfig(t, config, surface.Config{
		GrainMillimeters: 2.5,
		Color: surface.Color{
			Source:            surface.ColorProcedural,
			BaseColor:         srgb.Color{R: 0x10, G: 0x20, B: 0x30},
			BrightSpeckAmount: 0.4,
			DarkSpeckAmount:   0.6,
			SpeckHueVariation: 5,
		},
		Height:     surface.Height{Source: surface.HeightNoise, Style: surface.NoiseConcrete, Interpolation: surface.InterpolationCubic, Intensity: 0},
		Smoothness: surface.Scalar{Source: surface.ScalarProcedural},
		AO:         surface.Scalar{Source: surface.ScalarProcedural},
	}, problems)
}

func TestParseTreatsLinearInterpolationAndNoHueVariationAsTheDefaults(t *testing.T) {
	omitted, _ := parseSurface(t, t.TempDir(), `{}`)

	config, problems := parseSurface(t, t.TempDir(), `{
		"color": {"source": "procedural", "speckHueVariation": 0},
		"height": {"source": "noise", "interpolation": "linear"}
	}`)

	assertConfig(t, config, omitted, problems)
}

func TestParseColorImageDerivesHeightFromLuminanceByDefault(t *testing.T) {
	baseDir := t.TempDir()
	config, problems := parseSurface(t, baseDir, `{
		"imageSizeMeters": {"u": 4, "v": 5},
		"color": {"source": "image", "image": {"path": "textures/asphalt.png"}}
	}`)

	assertConfig(t, config, surface.Config{
		GrainMillimeters: surface.DefaultGrainMillimeters,
		ImageSizeMeters:  surface.SizeUV{U: 4, V: 5},
		SeamBlend:        surface.SeamBlend{U: true, V: true, OverlapRatio: 0.15},
		Color: surface.Color{
			Source:  surface.ColorImage,
			Image:   imageio.File{Path: filepath.Join(baseDir, "textures", "asphalt.png"), ConfigPath: "surface.color.image.path"},
			Flatten: surface.Flatten{Strength: 0, RadiusRatio: 0.25},
		},
		Height:     surface.Height{Source: surface.HeightLuminance, RangeMillimeters: 2.0},
		Smoothness: surface.Scalar{Source: surface.ScalarProcedural},
		AO:         surface.Scalar{Source: surface.ScalarProcedural},
	}, problems)
	if !config.UsesImage() {
		t.Errorf("UsesImage() = false; want true")
	}
}

func TestParseEveryChannelFromImages(t *testing.T) {
	baseDir := t.TempDir()
	absolute := filepath.Join(t.TempDir(), "ao.tga")
	config, problems := parseSurface(t, baseDir, `{
		"imageSizeMeters": {"u": 2.5, "v": 10},
		"seamBlend": {"u": false, "v": true, "overlapRatio": 0.5},
		"color": {"source": "image", "image": {"path": "color.jpg"}, "flatten": {"strength": 1, "radiusRatio": 0.5}},
		"height": {"source": "image", "image": {"path": "height.png", "channel": "r", "invert": true}, "rangeMillimeters": 0},
		"smoothness": {"source": "image", "image": {"path": "roughness.png", "channel": "g", "invert": true}},
		"ao": {"source": "image", "image": {"path": "`+filepath.ToSlash(absolute)+`", "channel": "a"}}
	}`)

	assertConfig(t, config, surface.Config{
		GrainMillimeters: surface.DefaultGrainMillimeters,
		ImageSizeMeters:  surface.SizeUV{U: 2.5, V: 10},
		SeamBlend:        surface.SeamBlend{U: false, V: true, OverlapRatio: 0.5},
		Color: surface.Color{
			Source:  surface.ColorImage,
			Image:   imageio.File{Path: filepath.Join(baseDir, "color.jpg"), ConfigPath: "surface.color.image.path"},
			Flatten: surface.Flatten{Strength: 1, RadiusRatio: 0.5},
		},
		Height: surface.Height{
			Source: surface.HeightImage,
			Image: imageio.Ref{
				File:    imageio.File{Path: filepath.Join(baseDir, "height.png"), ConfigPath: "surface.height.image.path"},
				Channel: imageio.ChannelR,
				Invert:  true,
			},
			RangeMillimeters: 0,
		},
		Smoothness: surface.Scalar{
			Source: surface.ScalarImage,
			Image: imageio.Ref{
				File:    imageio.File{Path: filepath.Join(baseDir, "roughness.png"), ConfigPath: "surface.smoothness.image.path"},
				Channel: imageio.ChannelG,
				Invert:  true,
			},
		},
		AO: surface.Scalar{
			Source: surface.ScalarImage,
			Image: imageio.Ref{
				File:    imageio.File{Path: absolute, ConfigPath: "surface.ao.image.path"},
				Channel: imageio.ChannelA,
			},
		},
	}, problems)
}

func TestParseHeightSources(t *testing.T) {
	baseDir := t.TempDir()
	tests := []struct {
		name        string
		surfaceJSON string
		want        surface.Height
	}{
		{
			"luminance with explicit values",
			`{"imageSizeMeters": {"u": 1, "v": 1}, "color": {"source": "image", "image": {"path": "c.png"}}, "height": {"source": "luminance", "rangeMillimeters": 3.5, "invert": true}}`,
			surface.Height{Source: surface.HeightLuminance, RangeMillimeters: 3.5, Invert: true},
		},
		{
			"noise on top of a color image",
			`{"imageSizeMeters": {"u": 1, "v": 1}, "color": {"source": "image", "image": {"path": "c.png"}}, "height": {"source": "noise"}}`,
			surface.Height{Source: surface.HeightNoise, Style: surface.NoiseStandard, Interpolation: surface.InterpolationLinear, Intensity: 1.0},
		},
		{
			"stones with default values",
			`{"height": {"source": "stones"}}`,
			surface.Height{Source: surface.HeightStones, Intensity: 1.0, Exposure: 0.7},
		},
		{
			"stones with the smallest values on top of a color image",
			`{"imageSizeMeters": {"u": 1, "v": 1}, "color": {"source": "image", "image": {"path": "c.png"}}, "height": {"source": "stones", "intensity": 0, "exposure": 0}}`,
			surface.Height{Source: surface.HeightStones, Intensity: 0, Exposure: 0},
		},
		{
			"stones with the largest exposure",
			`{"height": {"source": "stones", "intensity": 2.5, "exposure": 1}}`,
			surface.Height{Source: surface.HeightStones, Intensity: 2.5, Exposure: 1},
		},
		{
			"none",
			`{"height": {"source": "none"}}`,
			surface.Height{Source: surface.HeightNone},
		},
		{
			"image with default channel and range",
			`{"imageSizeMeters": {"u": 1, "v": 1}, "height": {"source": "image", "image": {"path": "h.png"}}}`,
			surface.Height{
				Source: surface.HeightImage,
				Image: imageio.Ref{
					File:    imageio.File{Path: filepath.Join(baseDir, "h.png"), ConfigPath: "surface.height.image.path"},
					Channel: imageio.ChannelLuminance,
				},
				RangeMillimeters: 2.0,
			},
		},
	}
	for _, test := range tests {
		config, problems := parseSurface(t, baseDir, test.surfaceJSON)
		if len(problems) != 0 || !reflect.DeepEqual(config.Height, test.want) {
			t.Errorf("%s: height = %+v, problems = %v; want %+v without problems", test.name, config.Height, problems, test.want)
		}
	}
}

func TestParseVariationsWithStrengthsThatDefaultToZero(t *testing.T) {
	config, problems := parseSurface(t, t.TempDir(), `{
		"variations": [
			{"sizeMeters": {"u": 0.1, "v": 2.5}, "colorStrength": 1, "smoothnessStrength": -1},
			{"sizeMeters": {"u": 3, "v": 0.1}, "colorStrength": 0, "smoothnessStrength": 1},
			{"sizeMeters": {"u": 0.3, "v": 0.3}}
		]
	}`)

	want := []surface.Variation{
		{SizeMeters: surface.SizeUV{U: 0.1, V: 2.5}, ColorStrength: 1, SmoothnessStrength: -1},
		{SizeMeters: surface.SizeUV{U: 3, V: 0.1}, ColorStrength: 0, SmoothnessStrength: 1},
		{SizeMeters: surface.SizeUV{U: 0.3, V: 0.3}},
	}
	if len(problems) != 0 || !reflect.DeepEqual(config.Variations, want) {
		t.Errorf("variations = %+v, problems = %v; want %+v without problems", config.Variations, problems, want)
	}
}

func TestParseIgnoresFieldsOfSourcesThatAreNotSelected(t *testing.T) {
	_, problems := parseSurface(t, t.TempDir(), `{
		"imageSizeMeters": {"u": -1},
		"seamBlend": {"overlapRatio": 9},
		"color": {"source": "procedural", "image": {"path": ""}, "flatten": {"strength": 9}},
		"height": {"source": "noise", "exposure": 9, "image": 5, "rangeMillimeters": -1, "invert": "yes"},
		"smoothness": {"source": "procedural", "image": null},
		"ao": {"source": "procedural", "image": {"channel": "x"}}
	}`)
	if len(problems) != 0 {
		t.Errorf("problems = %v; want none", problems)
	}

	_, problems = parseSurface(t, t.TempDir(), `{
		"imageSizeMeters": {"u": 1, "v": 1},
		"color": {"source": "image", "image": {"path": "c.png"}, "baseColor": 5, "brightSpeckAmount": 9, "darkSpeckAmount": 9, "speckHueVariation": 9},
		"height": {"source": "luminance", "style": "unknown", "interpolation": "unknown", "intensity": -1, "exposure": 9, "image": 5}
	}`)
	if len(problems) != 0 {
		t.Errorf("problems = %v; want none", problems)
	}

	_, problems = parseSurface(t, t.TempDir(), `{"height": {"source": "none", "style": 5, "interpolation": 5, "exposure": 9, "rangeMillimeters": -1}}`)
	if len(problems) != 0 {
		t.Errorf("problems = %v; want none", problems)
	}

	_, problems = parseSurface(t, t.TempDir(), `{
		"imageSizeMeters": {"u": 1, "v": 1},
		"height": {"source": "image", "image": {"path": "h.png"}, "interpolation": "unknown", "exposure": 9}
	}`)
	if len(problems) != 0 {
		t.Errorf("problems = %v; want none", problems)
	}

	_, problems = parseSurface(t, t.TempDir(), `{"height": {"source": "stones", "style": "unknown", "interpolation": "unknown", "image": 5, "rangeMillimeters": -1, "invert": "yes"}}`)
	if len(problems) != 0 {
		t.Errorf("problems = %v; want none", problems)
	}
}

func TestParseReportsProblems(t *testing.T) {
	const imageColor = `"color": {"source": "image", "image": {"path": "c.png"}}`
	const size = `"imageSizeMeters": {"u": 1, "v": 1}`
	tests := []struct {
		name        string
		surfaceJSON string
		want        []string
	}{
		{"unknown field", `{"extra": 1}`, []string{"surface.extra"}},
		{"unknown field in a channel", `{"ao": {"source": "procedural", "extra": 1}}`, []string{"surface.ao.extra"}},
		{"grain size below 1 mm", `{"grainMillimeters": 0.999}`, []string{"surface.grainMillimeters"}},
		{"grain size above 50 mm", `{"grainMillimeters": 50.001}`, []string{"surface.grainMillimeters"}},
		{"unknown color source", `{"color": {"source": "photo", "baseColor": 5}}`, []string{"surface.color.source"}},
		{"unknown height source", `{"height": {"source": "bump", "intensity": -1}}`, []string{"surface.height.source"}},
		{"unknown smoothness source", `{"smoothness": {"source": "noise"}}`, []string{"surface.smoothness.source"}},
		{"color without source", `{"color": {"baseColor": "#102030"}}`, []string{"surface.color.source"}},
		{"color with an image but without source", `{"color": {"image": {"path": "c.png"}}}`, []string{"surface.color.source"}},
		{"height without source", `{"height": {"style": "worn"}}`, []string{"surface.height.source"}},
		{"smoothness with an image but without source", `{"smoothness": {"image": {"path": "s.png"}}}`, []string{"surface.smoothness.source"}},
		{"ao without source", `{"ao": {}}`, []string{"surface.ao.source"}},
		{"unknown field next to a height source of none", `{"height": {"source": "none", "bogus": 1}}`, []string{"surface.height.bogus"}},
		{"base color is not a color", `{"color": {"source": "procedural", "baseColor": "gray"}}`, []string{"surface.color.baseColor"}},
		{"bright speck amount above 1", `{"color": {"source": "procedural", "brightSpeckAmount": 1.001, "darkSpeckAmount": 0}}`, []string{"surface.color.brightSpeckAmount"}},
		{"dark speck amount below 0", `{"color": {"source": "procedural", "darkSpeckAmount": -0.001}}`, []string{"surface.color.darkSpeckAmount"}},
		{"speck amounts add up to more than 1", `{"color": {"source": "procedural", "brightSpeckAmount": 0.5, "darkSpeckAmount": 0.501}}`, []string{"surface.color.darkSpeckAmount"}},
		{"speck hue variation below 0", `{"color": {"source": "procedural", "speckHueVariation": -0.001}}`, []string{"surface.color.speckHueVariation"}},
		{"speck hue variation above 5", `{"color": {"source": "procedural", "speckHueVariation": 5.001}}`, []string{"surface.color.speckHueVariation"}},
		{"unknown interpolation", `{"height": {"source": "noise", "interpolation": "bspline"}}`, []string{"surface.height.interpolation"}},
		{"unknown noise style", `{"height": {"source": "noise", "style": "gravel"}}`, []string{"surface.height.style"}},
		{"negative noise intensity", `{"height": {"source": "noise", "intensity": -0.001}}`, []string{"surface.height.intensity"}},
		{"negative intensity of stones", `{"height": {"source": "stones", "intensity": -0.001}}`, []string{"surface.height.intensity"}},
		{"negative exposure", `{"height": {"source": "stones", "exposure": -0.001}}`, []string{"surface.height.exposure"}},
		{"exposure above 1", `{"height": {"source": "stones", "exposure": 1.001}}`, []string{"surface.height.exposure"}},
		{"luminance height without a color image", `{"height": {"source": "luminance"}}`, []string{"surface.height.source"}},
		{"color image without image", `{` + size + `, "color": {"source": "image"}}`, []string{"surface.color.image"}},
		{"color image without path", `{` + size + `, "color": {"source": "image", "image": {}}}`, []string{"surface.color.image.path"}},
		{"color image with an empty path", `{` + size + `, "color": {"source": "image", "image": {"path": ""}}}`, []string{"surface.color.image.path"}},
		{"color image with a channel", `{` + size + `, "color": {"source": "image", "image": {"path": "c.png", "channel": "r"}}}`, []string{"surface.color.image.channel"}},
		{"flatten strength above 1", `{` + size + `, "color": {"source": "image", "image": {"path": "c.png"}, "flatten": {"strength": 1.001}}}`, []string{"surface.color.flatten.strength"}},
		{"flatten radius ratio of 0", `{` + size + `, "color": {"source": "image", "image": {"path": "c.png"}, "flatten": {"radiusRatio": 0}}}`, []string{"surface.color.flatten.radiusRatio"}},
		{"flatten radius ratio above 0.5", `{` + size + `, "color": {"source": "image", "image": {"path": "c.png"}, "flatten": {"radiusRatio": 0.501}}}`, []string{"surface.color.flatten.radiusRatio"}},
		{"image without image size", `{` + imageColor + `}`, []string{"surface.imageSizeMeters"}},
		{"smoothness image without image size", `{"smoothness": {"source": "image", "image": {"path": "s.png"}}}`, []string{"surface.imageSizeMeters"}},
		{"image size without v", `{"imageSizeMeters": {"u": 1}, ` + imageColor + `}`, []string{"surface.imageSizeMeters.v"}},
		{"image size u of 0", `{"imageSizeMeters": {"u": 0, "v": 1}, ` + imageColor + `}`, []string{"surface.imageSizeMeters.u"}},
		{"overlap ratio of 0", `{` + size + `, "seamBlend": {"overlapRatio": 0}, ` + imageColor + `}`, []string{"surface.seamBlend.overlapRatio"}},
		{"overlap ratio above 0.5", `{` + size + `, "seamBlend": {"overlapRatio": 0.501}, ` + imageColor + `}`, []string{"surface.seamBlend.overlapRatio"}},
		{"seam blend flag is not a boolean", `{` + size + `, "seamBlend": {"u": 1}, ` + imageColor + `}`, []string{"surface.seamBlend.u"}},
		{"height image without image", `{` + size + `, "height": {"source": "image"}}`, []string{"surface.height.image"}},
		{"height image with an unknown channel", `{` + size + `, "height": {"source": "image", "image": {"path": "h.png", "channel": "x"}}}`, []string{"surface.height.image.channel"}},
		{"height image with a negative range", `{` + size + `, "height": {"source": "image", "image": {"path": "h.png"}, "rangeMillimeters": -0.001}}`, []string{"surface.height.rangeMillimeters"}},
		{"luminance height with a negative range", `{` + size + `, ` + imageColor + `, "height": {"source": "luminance", "rangeMillimeters": -0.001}}`, []string{"surface.height.rangeMillimeters"}},
		{"ao image with invert that is not a boolean", `{` + size + `, "ao": {"source": "image", "image": {"path": "a.png", "invert": 1}}}`, []string{"surface.ao.image.invert"}},
		{"variations is not an array", `{"variations": {}}`, []string{"surface.variations"}},
		{"variation is not an object", `{"variations": [5]}`, []string{"surface.variations[0]"}},
		{"variation without size", `{"variations": [{"colorStrength": 0.1}]}`, []string{"surface.variations[0].sizeMeters"}},
		{"variation size without v", `{"variations": [{"sizeMeters": {"u": 1}}]}`, []string{"surface.variations[0].sizeMeters.v"}},
		{"variation width below 0.1 m", `{"variations": [{"sizeMeters": {"u": 0.099, "v": 1}}]}`, []string{"surface.variations[0].sizeMeters.u"}},
		{"length of the second variation below 0.1 m", `{"variations": [{"sizeMeters": {"u": 1, "v": 1}}, {"sizeMeters": {"u": 1, "v": 0.099}}]}`, []string{"surface.variations[1].sizeMeters.v"}},
		{"negative color strength of a variation", `{"variations": [{"sizeMeters": {"u": 1, "v": 1}, "colorStrength": -0.001}]}`, []string{"surface.variations[0].colorStrength"}},
		{"color strength of a variation above 1", `{"variations": [{"sizeMeters": {"u": 1, "v": 1}, "colorStrength": 1.001}]}`, []string{"surface.variations[0].colorStrength"}},
		{"smoothness strength of a variation below -1", `{"variations": [{"sizeMeters": {"u": 1, "v": 1}, "smoothnessStrength": -1.001}]}`, []string{"surface.variations[0].smoothnessStrength"}},
		{"smoothness strength of a variation above 1", `{"variations": [{"sizeMeters": {"u": 1, "v": 1}, "smoothnessStrength": 1.001}]}`, []string{"surface.variations[0].smoothnessStrength"}},
		{"unknown field in a variation", `{"variations": [{"sizeMeters": {"u": 1, "v": 1}, "extra": 1}]}`, []string{"surface.variations[0].extra"}},
	}
	for _, test := range tests {
		_, problems := parseSurface(t, t.TempDir(), test.surfaceJSON)
		if !reflect.DeepEqual(problems, test.want) {
			t.Errorf("%s: problems = %v; want %v", test.name, problems, test.want)
		}
	}
}
