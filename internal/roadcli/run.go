package roadcli

import (
	"encoding/json"
	"fmt"
	"io"
	"slices"

	"github.com/MitarashiDango/surface-texture-generator/internal/configjson"
	"github.com/MitarashiDango/surface-texture-generator/internal/road/preset"
)

const (
	exitOK      = 0
	exitRuntime = 1
	exitUsage   = 2
)

const usage = `Usage:
  roadtex generate --config <path|-> --out-dir <dir> [options]
  roadtex generate-surface --config <path|-> --out-dir <dir> [options]
  roadtex preset list
  roadtex preset show <name>
  roadtex version
  roadtex --help

generate draws a road. generate-surface draws only its surface,
which tiles in both directions.

Options for generate and generate-surface:
  --name-prefix <name>      output file name prefix
                            (default "road", or "surface" for generate-surface)
  --width <px>              output width, 16 to 8192 (default 1024)
  --height <px>             output height, 16 to 8192 (default 1024)
  --maps <list>             comma-separated maps to generate
                            (default "albedo,normal,metallic-smoothness,ao")
                            also: occlusion-roughness-metallic,
                            detail-albedo (generate-surface only)
  --png-workers <n>         maximum number of maps to convert and save at once
                            (positive integer, default 2, use 1 for serial output)
  --png-compression <level> default (standard), fast, best or none
  --normal-format <format>  opengl or directx (default "opengl")
  --overwrite               replace existing output files
`

func Run(args []string, stdin io.Reader, stdout, stderr io.Writer, version string) int {
	if slices.ContainsFunc(args, isHelpFlag) {
		fmt.Fprint(stdout, usage)
		return exitOK
	}
	if len(args) == 0 {
		reportError(stderr, "arguments", `a command is required (run "roadtex --help" for usage)`)
		return exitUsage
	}
	switch args[0] {
	case generateRoad.name:
		return generateRoad.run(args[1:], stdin, stdout, stderr)
	case generateSurface.name:
		return generateSurface.run(args[1:], stdin, stdout, stderr)
	case "preset":
		return runPreset(args[1:], stdout, stderr)
	case "version":
		return runVersion(args[1:], stdout, stderr, version)
	}
	reportError(stderr, "arguments", fmt.Sprintf("unknown command %q", args[0]))
	return exitUsage
}

func isHelpFlag(arg string) bool {
	return arg == "-h" || arg == "-help" || arg == "--help"
}

func runVersion(args []string, stdout, stderr io.Writer, version string) int {
	if len(args) != 0 {
		reportError(stderr, "arguments", fmt.Sprintf("unexpected argument %q", args[0]))
		return exitUsage
	}
	return writeJSON(stdout, stderr, struct {
		Version       string `json:"version"`
		SchemaVersion int    `json:"schemaVersion"`
	}{version, configjson.SchemaVersion})
}

func runPreset(args []string, stdout, stderr io.Writer) int {
	switch {
	case len(args) == 1 && args[0] == "list":
		return writeJSON(stdout, stderr, preset.Names())
	case len(args) == 2 && args[0] == "show":
		content, ok := preset.Get(args[1])
		if !ok {
			reportError(stderr, "arguments", fmt.Sprintf("unknown preset %q", args[1]))
			return exitUsage
		}
		if _, err := stdout.Write(content); err != nil {
			reportError(stderr, "stdout", err.Error())
			return exitRuntime
		}
		return exitOK
	}
	reportError(stderr, "arguments", `expected "preset list" or "preset show <name>"`)
	return exitUsage
}

func writeJSON(stdout, stderr io.Writer, value any) int {
	encoder := json.NewEncoder(stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(value); err != nil {
		reportError(stderr, "stdout", err.Error())
		return exitRuntime
	}
	return exitOK
}

func reportError(stderr io.Writer, location, message string) {
	fmt.Fprintf(stderr, "error: %s: %s\n", location, message)
}
