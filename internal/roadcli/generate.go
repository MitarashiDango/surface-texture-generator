package roadcli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/MitarashiDango/surface-texture-generator/internal/road"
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
	if err := renderMaps(config, layout, options, files); err != nil {
		reportError(stderr, "generate", err.Error())
		return exitRuntime
	}
	return writeJSON(stdout, stderr, newResult(config, layout, options, files))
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

func renderMaps(config road.Config, layout road.Layout, options generateOptions, files map[string]string) error {
	return errors.New("map generation is not implemented yet")
}
