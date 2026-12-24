package roadcli

import (
	"flag"
	"fmt"
	"io"
	"strconv"
	"strings"
)

const (
	minOutputPixels = 16
	maxOutputPixels = 8192

	normalFormatOpenGL  = "opengl"
	normalFormatDirectX = "directx"
)

type mapKind struct {
	name       string
	fileSuffix string
	resultKey  string
}

var (
	mapAlbedo             = mapKind{"albedo", "_albedo.png", "albedo"}
	mapNormal             = mapKind{"normal", "_normal.png", "normal"}
	mapMetallicSmoothness = mapKind{"metallic-smoothness", "_metallicSmoothness.png", "metallicSmoothness"}
	mapAO                 = mapKind{"ao", "_ao.png", "ao"}
	mapORM                = mapKind{"occlusion-roughness-metallic", "_occlusionRoughnessMetallic.png", "occlusionRoughnessMetallic"}

	allMaps = []mapKind{mapAlbedo, mapNormal, mapMetallicSmoothness, mapAO, mapORM}
)

type generateOptions struct {
	configPath   string
	outDir       string
	namePrefix   string
	width        int
	height       int
	maps         []mapKind
	normalFormat string
	overwrite    bool
}

func (o generateOptions) generates(kind mapKind) bool {
	for _, selected := range o.maps {
		if selected == kind {
			return true
		}
	}
	return false
}

type argumentProblem struct {
	location string
	message  string
}

func parseGenerateOptions(args []string) (options generateOptions, problems []argumentProblem) {
	flags := flag.NewFlagSet("generate", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&options.configPath, "config", "", "")
	flags.StringVar(&options.outDir, "out-dir", "", "")
	flags.StringVar(&options.namePrefix, "name-prefix", "road", "")
	width := flags.String("width", "1024", "")
	height := flags.String("height", "1024", "")
	maps := flags.String("maps", "albedo,normal,metallic-smoothness,ao", "")
	flags.StringVar(&options.normalFormat, "normal-format", normalFormatOpenGL, "")
	flags.BoolVar(&options.overwrite, "overwrite", false, "")

	if err := flags.Parse(args); err != nil {
		return options, []argumentProblem{{"arguments", err.Error()}}
	}
	if flags.NArg() > 0 {
		// flag パッケージは引数でない語で解釈を打ち切るため、その後ろの引数は options に入っていない。
		// 検証を続けると、指定されている引数を「指定がない」と報告する。
		return options, []argumentProblem{{"arguments", fmt.Sprintf("unexpected argument %q", flags.Arg(0))}}
	}
	add := func(location, message string) {
		problems = append(problems, argumentProblem{location, message})
	}
	if options.configPath == "" {
		add("--config", "is required")
	}
	if options.outDir == "" {
		add("--out-dir", "is required")
	}
	if options.namePrefix == "" || strings.ContainsAny(options.namePrefix, `/\:`) {
		add("--name-prefix", `must not be empty and must not contain "/", "\" or ":"`)
	}

	var ok bool
	if options.width, ok = parsePixels(*width); !ok {
		add("--width", fmt.Sprintf("must be an integer from %d to %d", minOutputPixels, maxOutputPixels))
	}
	if options.height, ok = parsePixels(*height); !ok {
		add("--height", fmt.Sprintf("must be an integer from %d to %d", minOutputPixels, maxOutputPixels))
	}
	if options.maps, ok = parseMaps(*maps); !ok {
		names := make([]string, len(allMaps))
		for i, kind := range allMaps {
			names[i] = kind.name
		}
		add("--maps", "must be a comma-separated list of one or more of: "+strings.Join(names, ", "))
	}
	if options.normalFormat != normalFormatOpenGL && options.normalFormat != normalFormatDirectX {
		add("--normal-format", fmt.Sprintf("must be %q or %q", normalFormatOpenGL, normalFormatDirectX))
	}
	return options, problems
}

func parsePixels(text string) (int, bool) {
	value, err := strconv.Atoi(text)
	if err != nil || value < minOutputPixels || value > maxOutputPixels {
		return 0, false
	}
	return value, true
}

func parseMaps(list string) ([]mapKind, bool) {
	requested := map[string]bool{}
	for _, name := range strings.Split(list, ",") {
		requested[name] = true
	}
	var selected []mapKind
	for _, kind := range allMaps {
		if requested[kind.name] {
			selected = append(selected, kind)
			delete(requested, kind.name)
		}
	}
	if len(requested) > 0 || len(selected) == 0 {
		return nil, false
	}
	return selected, true
}
