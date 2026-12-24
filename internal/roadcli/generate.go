package roadcli

import (
	"fmt"
	"image"
	"io"
	"os"
	"path/filepath"

	"github.com/MitarashiDango/surface-texture-generator/internal/road"
	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
	"github.com/MitarashiDango/surface-texture-generator/internal/texmap"
)

func runGenerate(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	options, argumentProblems := parseGenerateOptions(args)
	if len(argumentProblems) > 0 {
		for _, problem := range argumentProblems {
			reportError(stderr, problem.location, problem.message)
		}
		return exitUsage
	}

	data, baseDir, err := readConfig(options.configPath, stdin)
	if err != nil {
		reportError(stderr, "--config", err.Error())
		return exitRuntime
	}
	config, configProblems := road.Parse(data, baseDir)
	if len(configProblems) > 0 {
		for _, problem := range configProblems {
			location := problem.Path
			if location == "" {
				location = "--config"
			}
			reportError(stderr, location, problem.Message)
		}
		return exitUsage
	}

	outDir, err := filepath.Abs(options.outDir)
	if err != nil {
		reportError(stderr, "--out-dir", err.Error())
		return exitRuntime
	}
	files := outputFiles(options, outDir)
	if !options.overwrite {
		conflict := false
		for _, kind := range options.maps {
			if _, err := os.Stat(files[kind.resultKey]); err == nil {
				reportError(stderr, "--out-dir", fmt.Sprintf("%s already exists (use --overwrite to replace it)", files[kind.resultKey]))
				conflict = true
			}
		}
		if conflict {
			return exitRuntime
		}
	}

	layout := road.ResolveLayout(config)
	channels, unreadable := road.Render(config, layout, options.width, options.height)
	if unreadable != nil {
		reportError(stderr, unreadable.ConfigPath, unreadable.Cause.Error())
		return exitRuntime
	}
	if err := writeMaps(channels, options, outDir, files); err != nil {
		reportError(stderr, "--out-dir", err.Error())
		return exitRuntime
	}
	return writeJSON(stdout, stderr, newResult(config, layout, options, files))
}

func writeMaps(channels surface.Channels, options generateOptions, outDir string, files map[string]string) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	for _, kind := range options.maps {
		if err := texmap.WritePNG(files[kind.resultKey], buildMap(kind, channels, options.normalFormat)); err != nil {
			return err
		}
	}
	return nil
}

func buildMap(kind mapKind, channels surface.Channels, normalFormat string) *image.NRGBA {
	switch kind {
	case mapAlbedo:
		return texmap.Albedo(channels)
	case mapNormal:
		if normalFormat == normalFormatDirectX {
			return texmap.Normal(channels, texmap.NormalDirectX)
		}
		return texmap.Normal(channels, texmap.NormalOpenGL)
	case mapMetallicSmoothness:
		return texmap.MetallicSmoothness(channels)
	case mapAO:
		return texmap.AO(channels)
	case mapORM:
		return texmap.OcclusionRoughnessMetallic(channels)
	}
	panic("no builder for the map " + kind.name)
}

func readConfig(path string, stdin io.Reader) (data []byte, baseDir string, err error) {
	if path == "-" {
		if data, err = io.ReadAll(stdin); err != nil {
			return nil, "", err
		}
		baseDir, err = os.Getwd()
		return data, baseDir, err
	}
	if data, err = os.ReadFile(path); err != nil {
		return nil, "", err
	}
	absolute, err := filepath.Abs(path)
	return data, filepath.Dir(absolute), err
}

func outputFiles(options generateOptions, outDir string) map[string]string {
	files := map[string]string{}
	for _, kind := range options.maps {
		files[kind.resultKey] = filepath.ToSlash(filepath.Join(outDir, options.namePrefix+kind.fileSuffix))
	}
	return files
}
