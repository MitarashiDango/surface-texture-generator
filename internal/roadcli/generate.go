package roadcli

import (
	"fmt"
	"image"
	"io"
	"os"
	"path/filepath"
	"sync"

	"github.com/MitarashiDango/surface-texture-generator/internal/configjson"
	"github.com/MitarashiDango/surface-texture-generator/internal/imageio"
	"github.com/MitarashiDango/surface-texture-generator/internal/road"
	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
	"github.com/MitarashiDango/surface-texture-generator/internal/texmap"
)

type generateCommand struct {
	name              string
	defaultNamePrefix string
	maps              []mapKind
	parseConfig       func(data []byte, baseDir string) (texture, []configjson.Problem)
}

type texture interface {
	render(widthPixels, heightPixels int) (surface.Channels, *imageio.LoadFailure)
	result(options generateOptions, files map[string]string) any
}

type roadTexture struct {
	config road.Config
}

type surfaceTexture struct {
	tile surface.Tile
}

var (
	generateRoad = generateCommand{
		name:              "generate",
		defaultNamePrefix: "road",
		maps:              roadMaps,
		parseConfig: func(data []byte, baseDir string) (texture, []configjson.Problem) {
			config, problems := road.Parse(data, baseDir)
			return roadTexture{config}, problems
		},
	}
	generateSurface = generateCommand{
		name:              "generate-surface",
		defaultNamePrefix: "surface",
		maps:              surfaceMaps,
		parseConfig: func(data []byte, baseDir string) (texture, []configjson.Problem) {
			tile, problems := surface.ParseTile(data, baseDir)
			return surfaceTexture{tile}, problems
		},
	}
)

func (t roadTexture) render(widthPixels, heightPixels int) (surface.Channels, *imageio.LoadFailure) {
	return road.Render(t.config, road.ResolveLayout(t.config), widthPixels, heightPixels)
}

func (t roadTexture) result(options generateOptions, files map[string]string) any {
	return newResult(t.config, road.ResolveLayout(t.config), options, files)
}

func (t surfaceTexture) render(widthPixels, heightPixels int) (surface.Channels, *imageio.LoadFailure) {
	return t.tile.Render(widthPixels, heightPixels)
}

func (t surfaceTexture) result(options generateOptions, files map[string]string) any {
	return newSurfaceResult(t.tile, options, files)
}

func (c generateCommand) run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	options, argumentProblems := c.parseOptions(args)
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
	parsed, configProblems := c.parseConfig(data, baseDir)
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

	channels, unreadable := parsed.render(options.width, options.height)
	if unreadable != nil {
		reportError(stderr, unreadable.ConfigPath, unreadable.Cause.Error())
		return exitRuntime
	}
	if err := writeMaps(channels, options, outDir, files); err != nil {
		reportError(stderr, "--out-dir", err.Error())
		return exitRuntime
	}
	return writeJSON(stdout, stderr, parsed.result(options, files))
}

func writeMaps(channels surface.Channels, options generateOptions, outDir string, files map[string]string) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	return writeMapsConcurrently(options.maps, options.pngWorkers, func(kind mapKind) error {
		m := buildMap(kind, channels, options.normalFormat)
		return texmap.WritePNG(files[kind.resultKey], m, options.pngCompression)
	})
}

func writeMapsConcurrently(maps []mapKind, workers int, write func(mapKind) error) error {
	var group sync.WaitGroup
	var mu sync.Mutex
	next, firstFailed := 0, len(maps)
	var firstErr error
	for range min(workers, len(maps)) {
		group.Go(func() {
			for {
				mu.Lock()
				if next == len(maps) || firstErr != nil {
					mu.Unlock()
					return
				}
				i := next
				next++
				mu.Unlock()

				if err := write(maps[i]); err != nil {
					mu.Lock()
					if i < firstFailed {
						firstFailed, firstErr = i, err
					}
					mu.Unlock()
					return
				}
			}
		})
	}
	group.Wait()
	return firstErr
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
	case mapDetailAlbedo:
		return texmap.DetailAlbedo(channels)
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
