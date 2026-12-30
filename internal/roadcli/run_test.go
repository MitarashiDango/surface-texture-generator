package roadcli

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/MitarashiDango/surface-texture-generator/internal/road"
	"github.com/MitarashiDango/surface-texture-generator/internal/road/preset"
)

const minimalConfig = `{"schemaVersion": 1, "lanes": [{}], "lines": [{}, {}]}`

const smallRoadConfig = `{"schemaVersion": 1, "tileLengthMeters": 0.5, "lanes": [{"widthMeters": 0.5}], "lines": [{}, {}]}`

type outcome struct {
	exitCode int
	stdout   string
	stderr   string
}

func run(stdin string, args ...string) outcome {
	var stdout, stderr bytes.Buffer
	exitCode := Run(args, strings.NewReader(stdin), &stdout, &stderr, "1.2.3")
	return outcome{exitCode, stdout.String(), stderr.String()}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func writeConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "road.json")
	writeFile(t, path, content)
	return path
}

func sortedErrorLocations(t *testing.T, stderr string) []string {
	t.Helper()
	var locations []string
	for _, line := range strings.Split(strings.TrimSuffix(stderr, "\n"), "\n") {
		rest, isError := strings.CutPrefix(line, "error: ")
		location, _, hasMessage := strings.Cut(rest, ": ")
		if !isError || !hasMessage {
			t.Fatalf("stderr line %q is not in the form \"error: <location>: <message>\"", line)
		}
		locations = append(locations, location)
	}
	slices.Sort(locations)
	return locations
}

func assertFailure(t *testing.T, name string, got outcome, wantExitCode int, wantLocations ...string) {
	t.Helper()
	locations := sortedErrorLocations(t, got.stderr)
	if got.exitCode != wantExitCode || got.stdout != "" || !reflect.DeepEqual(locations, wantLocations) {
		t.Errorf("%s: exit code %d, stdout %q, errors at %v; want exit code %d, empty stdout, errors at %v\nstderr:\n%s",
			name, got.exitCode, got.stdout, locations, wantExitCode, wantLocations, got.stderr)
	}
}

func TestVersionPrintsTheVersionAndTheSchemaVersion(t *testing.T) {
	got := run("", "version")

	want := decodeJSON(t, `{"version": "1.2.3", "schemaVersion": 1}`)
	if got.exitCode != 0 || got.stderr != "" || !reflect.DeepEqual(decodeJSON(t, got.stdout), want) {
		t.Errorf("exit code %d, stdout %q, stderr %q", got.exitCode, got.stdout, got.stderr)
	}
}

func TestPresetListPrintsTheNames(t *testing.T) {
	got := run("", "preset", "list")

	want := decodeJSON(t, `["mountain-no-overtaking", "mountain-passing-ok", "four-lane-double-yellow", "narrow-15-lane", "single-lane", "no-lane-markings", "mountain-no-overtaking-varied", "mountain-no-overtaking-stones", "mountain-no-overtaking-tire-tracks", "mountain-no-overtaking-puddles", "mountain-no-overtaking-peeling", "mountain-no-overtaking-cracks", "mountain-no-overtaking-speck-hue"]`)
	if got.exitCode != 0 || got.stderr != "" || !reflect.DeepEqual(decodeJSON(t, got.stdout), want) {
		t.Errorf("exit code %d, stdout %q, stderr %q", got.exitCode, got.stdout, got.stderr)
	}
}

func TestPresetShowPrintsAConfigThatGenerateAccepts(t *testing.T) {
	got := run("", "preset", "show", "four-lane-double-yellow")

	if got.exitCode != 0 || got.stderr != "" {
		t.Fatalf("exit code %d, stderr %q; want success", got.exitCode, got.stderr)
	}
	config, problems := road.Parse([]byte(got.stdout), t.TempDir())
	if len(problems) != 0 || len(config.Lanes) != 4 {
		t.Errorf("problems = %v, %d lanes; want a valid config with 4 lanes", problems, len(config.Lanes))
	}
}

func TestHelpPrintsTheUsageToStdout(t *testing.T) {
	tests := [][]string{
		{"--help"},
		{"-h"},
		{"-help"},
		{"generate", "--help"},
		{"generate", "--config", "road.json", "-h"},
		{"generate-surface", "--help"},
		{"generate", "--config", "road.json", "--out-dir", "out", "--name-prefix", "--help"},
		{"preset", "--help"},
		{"version", "--help"},
	}
	for _, args := range tests {
		got := run("", args...)
		if got.exitCode != 0 || got.stdout != usage || got.stderr != "" {
			t.Errorf("%v: exit code %d, stdout %q, stderr %q; want exit code 0 and the usage on stdout", args, got.exitCode, got.stdout, got.stderr)
		}
	}
}

func TestUsageErrorsExitWithCode2(t *testing.T) {
	tests := []struct {
		name          string
		args          []string
		wantLocations []string
	}{
		{"no command", []string{}, []string{"arguments"}},
		{"unknown command", []string{"render"}, []string{"arguments"}},
		{"version with an argument", []string{"version", "--json"}, []string{"arguments"}},
		{"preset without a subcommand", []string{"preset"}, []string{"arguments"}},
		{"preset show without a name", []string{"preset", "show"}, []string{"arguments"}},
		{"preset list with an argument", []string{"preset", "list", "all"}, []string{"arguments"}},
		{"unknown preset", []string{"preset", "show", "highway"}, []string{"arguments"}},
		{"generate without required options", []string{"generate"}, []string{"--config", "--out-dir"}},
		{"generate-surface without required options", []string{"generate-surface"}, []string{"--config", "--out-dir"}},
		{
			"generate with an invalid size",
			[]string{"generate", "--config", "road.json", "--out-dir", "out", "--width", "15", "--height", "8193"},
			[]string{"--height", "--width"},
		},
		{
			"generate-surface with zero PNG workers",
			[]string{"generate-surface", "--config", "-", "--out-dir", "out", "--png-workers", "0"},
			[]string{"--png-workers"},
		},
		{
			"generate-surface with invalid PNG compression",
			[]string{"generate-surface", "--config", "-", "--out-dir", "out", "--png-compression", "invalid"},
			[]string{"--png-compression"},
		},
		{
			"generate with a positional argument before the options",
			[]string{"generate", "extra", "--config", "road.json", "--out-dir", "out"},
			[]string{"arguments"},
		},
	}
	for _, test := range tests {
		assertFailure(t, test.name, run("", test.args...), 2, test.wantLocations...)
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("the pipe is closed")
}

func TestCommandsFailWithCode1WhenStdoutCannotBeWritten(t *testing.T) {
	tests := [][]string{
		{"version"},
		{"preset", "list"},
		{"preset", "show", "single-lane"},
	}
	for _, args := range tests {
		var stderr bytes.Buffer
		exitCode := Run(args, strings.NewReader(""), failingWriter{}, &stderr, "1.2.3")

		locations := sortedErrorLocations(t, stderr.String())
		if exitCode != 1 || !reflect.DeepEqual(locations, []string{"stdout"}) {
			t.Errorf("%v: exit code %d, errors at %v; want exit code 1 and an error at stdout", args, exitCode, locations)
		}
	}
}

func TestGenerateReportsEveryConfigProblemAndExitsWithCode2(t *testing.T) {
	configPath := writeConfig(t, `{"schemaVersion": 1, "tileLengthMeters": 0, "lanes": [{"widthMeters": -1}], "lines": [{}, {}], "extra": true}`)

	got := run("", "generate", "--config", configPath, "--out-dir", t.TempDir())

	assertFailure(t, "config with 3 problems", got, 2, "extra", "lanes[0].widthMeters", "tileLengthMeters")
}

func TestGenerateReportsUnreadableJSONAtTheConfigOption(t *testing.T) {
	configPath := writeConfig(t, `[]`)

	got := run("", "generate", "--config", configPath, "--out-dir", t.TempDir())

	assertFailure(t, "config that is an array", got, 2, "--config")
}

func TestGenerateReadsTheConfigFromStdin(t *testing.T) {
	got := run(`{"schemaVersion": 1, "lanes": [], "lines": [{}]}`, "generate", "--config", "-", "--out-dir", t.TempDir())

	assertFailure(t, "config without lanes on stdin", got, 2, "lanes")
}

func TestGenerateFailsWithCode1WhenTheConfigFileCannotBeRead(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing.json")

	got := run("", "generate", "--config", missing, "--out-dir", t.TempDir())

	assertFailure(t, "missing config file", got, 1, "--config")
}

func TestReadConfigUsesTheDirectoryOfTheConfigFileAsTheBaseOfImagePaths(t *testing.T) {
	configPath := writeConfig(t, minimalConfig)

	data, baseDir, err := readConfig(configPath, strings.NewReader(""))

	if err != nil || string(data) != minimalConfig || baseDir != filepath.Dir(configPath) {
		t.Errorf("data %q, base directory %q, error %v; want the file content and %q", data, baseDir, err, filepath.Dir(configPath))
	}
}

func TestReadConfigUsesTheWorkingDirectoryAsTheBaseOfImagePathsForStdin(t *testing.T) {
	workingDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	data, baseDir, err := readConfig("-", strings.NewReader(minimalConfig))

	if err != nil || string(data) != minimalConfig || baseDir != workingDir {
		t.Errorf("data %q, base directory %q, error %v; want the stdin content and %q", data, baseDir, err, workingDir)
	}
}

func TestGenerateRefusesToReplaceExistingFilesWithoutOverwrite(t *testing.T) {
	configPath := writeConfig(t, minimalConfig)
	outDir := t.TempDir()
	existing := []string{
		filepath.Join(outDir, "tile_albedo.png"),
		filepath.Join(outDir, "tile_normal.png"),
		filepath.Join(outDir, "tile_metallicSmoothness.png"),
		filepath.Join(outDir, "tile_ao.png"),
		filepath.Join(outDir, "tile_occlusionRoughnessMetallic.png"),
	}
	for _, path := range existing {
		writeFile(t, path, "existing")
	}

	got := run("", "generate", "--config", configPath, "--out-dir", outDir, "--name-prefix", "tile",
		"--maps", "albedo,normal,metallic-smoothness,ao,occlusion-roughness-metallic")

	assertFailure(t, "5 existing files", got, 1, "--out-dir", "--out-dir", "--out-dir", "--out-dir", "--out-dir")
	for _, path := range existing {
		if !strings.Contains(got.stderr, filepath.ToSlash(path)) {
			t.Errorf("stderr does not name %s:\n%s", filepath.ToSlash(path), got.stderr)
		}
	}
}

func TestGenerateChecksTheConfigBeforeExistingFiles(t *testing.T) {
	configPath := writeConfig(t, `{"schemaVersion": 2}`)
	outDir := t.TempDir()
	writeFile(t, filepath.Join(outDir, "road_albedo.png"), "existing albedo")

	got := run("", "generate", "--config", configPath, "--out-dir", outDir)

	assertFailure(t, "unsupported schema version with an existing file", got, 2, "schemaVersion")
}

const (
	rgb8Bit  = "8-bit RGB"
	rgba8Bit = "8-bit RGBA"
)

func readPNG(t *testing.T, path string) image.Image {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoded, err := png.Decode(file)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return decoded
}

func formatOf(m image.Image) string {
	names := map[color.Model]string{color.RGBAModel: rgb8Bit, color.NRGBAModel: rgba8Bit}
	return fmt.Sprintf("%d x %d, %s", m.Bounds().Dx(), m.Bounds().Dy(), names[m.ColorModel()])
}

func fileNames(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, len(entries))
	for i, entry := range entries {
		names[i] = entry.Name()
	}
	return names
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func TestGenerateWritesTheDefaultMapsAndPrintsTheResult(t *testing.T) {
	configPath := writeConfig(t, smallRoadConfig)
	outDir := filepath.Join(t.TempDir(), "new", "out")

	got := run("", "generate", "--config", configPath, "--out-dir", outDir, "--width", "48", "--height", "20")

	if got.exitCode != 0 || got.stderr != "" {
		t.Fatalf("exit code %d, stderr %q; want success", got.exitCode, got.stderr)
	}
	pathOf := func(name string) string { return filepath.ToSlash(filepath.Join(outDir, name)) }
	result := decodeJSON(t, got.stdout).(map[string]any)
	wantFiles := map[string]any{
		"albedo":             pathOf("road_albedo.png"),
		"normal":             pathOf("road_normal.png"),
		"metallicSmoothness": pathOf("road_metallicSmoothness.png"),
		"ao":                 pathOf("road_ao.png"),
	}
	if !reflect.DeepEqual(result["files"], wantFiles) || result["width"] != 48.0 || result["height"] != 20.0 ||
		result["roadWidthMeters"] != 2.0 || result["normalFormat"] != "opengl" {
		t.Errorf("result = %v; want 48 x 20 maps of a 2 m wide road in the OpenGL format at %v", result, wantFiles)
	}

	wantFormats := map[string]string{
		"road_albedo.png":             "48 x 20, " + rgb8Bit,
		"road_normal.png":             "48 x 20, " + rgb8Bit,
		"road_metallicSmoothness.png": "48 x 20, " + rgba8Bit,
		"road_ao.png":                 "48 x 20, " + rgb8Bit,
	}
	if names := fileNames(t, outDir); len(names) != len(wantFormats) {
		t.Errorf("files in the output directory = %v; want the 4 default maps", names)
	}
	for name, want := range wantFormats {
		if format := formatOf(readPNG(t, filepath.Join(outDir, name))); format != want {
			t.Errorf("%s: %s; want %s", name, format, want)
		}
	}
}

func TestGenerateStoresTheChannelsOfEachMapInItsFile(t *testing.T) {
	configPath := writeConfig(t, smallRoadConfig)
	outDir := t.TempDir()

	got := run("", "generate", "--config", configPath, "--out-dir", outDir, "--width", "16", "--height", "16",
		"--maps", "albedo,normal,metallic-smoothness,ao,occlusion-roughness-metallic")

	if got.exitCode != 0 || got.stderr != "" {
		t.Fatalf("exit code %d, stderr %q; want success", got.exitCode, got.stderr)
	}
	tests := []struct {
		file            string
		lowest, highest color.NRGBA
	}{
		{"road_albedo.png", color.NRGBA{R: 30, G: 28, B: 24, A: 255}, color.NRGBA{R: 120, G: 118, B: 114, A: 255}},
		{"road_normal.png", color.NRGBA{R: 60, G: 60, B: 200, A: 255}, color.NRGBA{R: 195, G: 195, B: 255, A: 255}},
		{"road_metallicSmoothness.png", color.NRGBA{R: 0, G: 0, B: 0, A: 33}, color.NRGBA{R: 0, G: 0, B: 0, A: 47}},
		{"road_ao.png", color.NRGBA{R: 246, G: 246, B: 246, A: 255}, color.NRGBA{R: 250, G: 250, B: 250, A: 255}},
		{"road_occlusionRoughnessMetallic.png", color.NRGBA{R: 246, G: 208, B: 0, A: 255}, color.NRGBA{R: 250, G: 222, B: 0, A: 255}},
	}
	for _, test := range tests {
		const insideTheLane = 8
		pixel := color.NRGBAModel.Convert(readPNG(t, filepath.Join(outDir, test.file)).At(insideTheLane, insideTheLane)).(color.NRGBA)

		if !componentsBetween(pixel, test.lowest, test.highest) {
			t.Errorf("%s: pixel in the lane = %v; want every component from %v to %v", test.file, pixel, test.lowest, test.highest)
		}
	}
}

func componentsBetween(pixel, lowest, highest color.NRGBA) bool {
	return lowest.R <= pixel.R && pixel.R <= highest.R &&
		lowest.G <= pixel.G && pixel.G <= highest.G &&
		lowest.B <= pixel.B && pixel.B <= highest.B &&
		lowest.A <= pixel.A && pixel.A <= highest.A
}

func TestGenerateWritesOnlyTheRequestedMaps(t *testing.T) {
	configPath := writeConfig(t, smallRoadConfig)
	outDir := t.TempDir()

	got := run("", "generate", "--config", configPath, "--out-dir", outDir, "--width", "16", "--height", "16",
		"--maps", "occlusion-roughness-metallic")

	if got.exitCode != 0 || got.stderr != "" {
		t.Fatalf("exit code %d, stderr %q; want success", got.exitCode, got.stderr)
	}
	result := decodeJSON(t, got.stdout).(map[string]any)
	wantFiles := map[string]any{
		"occlusionRoughnessMetallic": filepath.ToSlash(filepath.Join(outDir, "road_occlusionRoughnessMetallic.png")),
	}
	if _, hasNormalFormat := result["normalFormat"]; hasNormalFormat || !reflect.DeepEqual(result["files"], wantFiles) {
		t.Errorf("result = %v; want only %v and no normalFormat", result, wantFiles)
	}
	if names := fileNames(t, outDir); !reflect.DeepEqual(names, []string{"road_occlusionRoughnessMetallic.png"}) {
		t.Errorf("files in the output directory = %v; want only the requested map", names)
	}
	want := "16 x 16, " + rgb8Bit
	if format := formatOf(readPNG(t, filepath.Join(outDir, "road_occlusionRoughnessMetallic.png"))); format != want {
		t.Errorf("%s; want %s", format, want)
	}
}

func TestGenerateNamesTheFilesWithTheNamePrefix(t *testing.T) {
	configPath := writeConfig(t, smallRoadConfig)
	tests := []struct {
		name     string
		argument []string
		wantFile string
	}{
		{"prefix as a separate argument", []string{"--name-prefix", "asphalt_01"}, "asphalt_01_albedo.png"},
		{"prefix that equals a help flag, given in the = form", []string{"--name-prefix=--help"}, "--help_albedo.png"},
	}
	for _, test := range tests {
		outDir := t.TempDir()
		args := append([]string{"generate", "--config", configPath, "--out-dir", outDir, "--width", "16", "--height", "16", "--maps", "albedo"}, test.argument...)

		got := run("", args...)

		if names := fileNames(t, outDir); got.exitCode != 0 || !reflect.DeepEqual(names, []string{test.wantFile}) {
			t.Errorf("%s: exit code %d, files %v, stderr %q; want success and %s", test.name, got.exitCode, names, got.stderr, test.wantFile)
		}
	}
}

func TestGenerateReplacesExistingFilesWithOverwrite(t *testing.T) {
	configPath := writeConfig(t, smallRoadConfig)
	outDir := t.TempDir()
	albedoPath := filepath.Join(outDir, "road_albedo.png")
	writeFile(t, albedoPath, "existing albedo")

	got := run("", "generate", "--config", configPath, "--out-dir", outDir, "--width", "16", "--height", "16", "--maps", "albedo", "--overwrite")

	if got.exitCode != 0 || got.stderr != "" {
		t.Fatalf("exit code %d, stderr %q; want success", got.exitCode, got.stderr)
	}
	want := "16 x 16, " + rgb8Bit
	if format := formatOf(readPNG(t, albedoPath)); format != want {
		t.Errorf("%s; want %s", format, want)
	}
}

func TestGenerateKeepsAnExistingFileOfAMapThatIsNotRequested(t *testing.T) {
	configPath := writeConfig(t, smallRoadConfig)
	outDir := t.TempDir()
	aoPath := filepath.Join(outDir, "road_ao.png")
	writeFile(t, aoPath, "existing AO")

	got := run("", "generate", "--config", configPath, "--out-dir", outDir, "--width", "16", "--height", "16", "--maps", "albedo")

	if content := readFile(t, aoPath); got.exitCode != 0 || content != "existing AO" {
		t.Errorf("exit code %d, stderr %q, AO file %q; want success and an unchanged AO file", got.exitCode, got.stderr, content)
	}
}

func TestSerialAndParallelOutputProduceIdenticalPNGs(t *testing.T) {
	const roadMaps = "albedo,normal,metallic-smoothness,ao,occlusion-roughness-metallic"
	tests := []struct {
		command, config, maps, workers string
		wantFiles                      int
	}{
		{"generate", smallRoadConfig, roadMaps, "2", 5},
		{"generate-surface", `{"schemaVersion": 1}`, roadMaps + ",detail-albedo", "8", 6},
	}
	for _, test := range tests {
		generate := func(workers string) string {
			dir := t.TempDir()
			got := run(test.config, test.command, "--config", "-", "--out-dir", dir, "--width", "32", "--height", "32",
				"--maps", test.maps, "--png-workers", workers)
			if got.exitCode != 0 || got.stderr != "" {
				t.Fatalf("%s with %s PNG workers: exit code %d, stderr %q", test.command, workers, got.exitCode, got.stderr)
			}
			return dir
		}
		serial, parallel := generate("1"), generate(test.workers)
		names := fileNames(t, serial)
		if got := fileNames(t, parallel); len(names) != test.wantFiles || !slices.Equal(names, got) {
			t.Fatalf("%s: serial files %v, parallel files %v; want the same %d files", test.command, names, got, test.wantFiles)
		}
		for _, name := range names {
			if readFile(t, filepath.Join(serial, name)) != readFile(t, filepath.Join(parallel, name)) {
				t.Errorf("%s differs between serial and parallel output", name)
			}
		}
	}
}

func TestPNGCompressionAppliesToEveryMapWithoutChangingPixels(t *testing.T) {
	const maps = "albedo,normal,metallic-smoothness,ao,occlusion-roughness-metallic"
	for _, test := range []struct {
		command, config, maps, workers string
	}{
		{"generate", smallRoadConfig, maps, "1"},
		{"generate-surface", `{"schemaVersion": 1}`, maps + ",detail-albedo", "2"},
	} {
		dir := t.TempDir()
		args := []string{test.command, "--config", "-", "--out-dir", dir, "--width", "64", "--height", "48",
			"--maps", test.maps, "--png-workers", test.workers, "--overwrite"}
		original := run(test.config, args...)
		if original.exitCode != 0 || original.stderr != "" {
			t.Fatalf("%s: %+v", test.command, original)
		}
		images := make(map[string]image.Image)
		for _, name := range fileNames(t, dir) {
			path := filepath.Join(dir, name)
			images[path] = readPNG(t, path)
			var want bytes.Buffer
			if err := png.Encode(&want, images[path]); err != nil {
				t.Fatal(err)
			}
			if readFile(t, path) != want.String() {
				t.Errorf("%s differs from png.Encode when compression is omitted", path)
			}
		}
		if want := len(strings.Split(test.maps, ",")); len(images) != want {
			t.Fatalf("%s wrote %d maps; want %d", test.command, len(images), want)
		}
		for _, level := range []struct {
			name        string
			compression png.CompressionLevel
		}{
			{"fast", png.BestSpeed},
			{"best", png.BestCompression},
			{"none", png.NoCompression},
			{"default", png.DefaultCompression},
		} {
			got := run(test.config, append(args, "--png-compression", level.name)...)
			if got != original {
				t.Fatalf("%s with %s compression: %+v; want %+v", test.command, level.name, got, original)
			}
			encoder := png.Encoder{CompressionLevel: level.compression}
			for path, img := range images {
				var want bytes.Buffer
				if err := encoder.Encode(&want, img); err != nil {
					t.Fatal(err)
				}
				if readFile(t, path) != want.String() {
					t.Errorf("%s differs from the original pixels encoded with %s compression", path, level.name)
				}
			}
		}
	}
}

func TestGenerateChangesThePatternWithTheSeed(t *testing.T) {
	firstDir, secondDir := t.TempDir(), t.TempDir()
	const firstSeed = `{"schemaVersion": 1, "seed": 1, "tileLengthMeters": 0.5, "lanes": [{"widthMeters": 0.5}], "lines": [{}, {}]}`
	const secondSeed = `{"schemaVersion": 1, "seed": 2, "tileLengthMeters": 0.5, "lanes": [{"widthMeters": 0.5}], "lines": [{}, {}]}`

	first := run(firstSeed, "generate", "--config", "-", "--out-dir", firstDir, "--width", "32", "--height", "32")
	second := run(secondSeed, "generate", "--config", "-", "--out-dir", secondDir, "--width", "32", "--height", "32")

	if first.exitCode != 0 || second.exitCode != 0 {
		t.Fatalf("exit codes %d and %d, stderr %q and %q; want success", first.exitCode, second.exitCode, first.stderr, second.stderr)
	}
	for _, name := range fileNames(t, firstDir) {
		if readFile(t, filepath.Join(firstDir, name)) == readFile(t, filepath.Join(secondDir, name)) {
			t.Errorf("%s is the same for two seeds", name)
		}
	}
}

func TestGenerateWritesTheNormalMapInTheRequestedFormat(t *testing.T) {
	configPath := writeConfig(t, smallRoadConfig)
	openGLDir, directXDir := t.TempDir(), t.TempDir()

	openGL := run("", "generate", "--config", configPath, "--out-dir", openGLDir, "--width", "32", "--height", "32", "--maps", "normal")
	directX := run("", "generate", "--config", configPath, "--out-dir", directXDir, "--width", "32", "--height", "32", "--maps", "normal",
		"--normal-format", "directx")

	if openGL.exitCode != 0 || directX.exitCode != 0 {
		t.Fatalf("exit codes %d and %d, stderr %q and %q; want success", openGL.exitCode, directX.exitCode, openGL.stderr, directX.stderr)
	}
	if format := decodeJSON(t, directX.stdout).(map[string]any)["normalFormat"]; format != "directx" {
		t.Errorf("normalFormat = %v; want directx", format)
	}
	if readFile(t, filepath.Join(openGLDir, "road_normal.png")) == readFile(t, filepath.Join(directXDir, "road_normal.png")) {
		t.Error("the normal map is the same in both formats")
	}
}

func writePNG(t *testing.T, path string, pixel color.NRGBA) {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = pixel.R, pixel.G, pixel.B, pixel.A
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, img); err != nil {
		t.Fatal(err)
	}
	writeFile(t, path, encoded.String())
}

const roadWithSurfaceImagesAndAWearMask = `{
	"schemaVersion": 1,
	"tileLengthMeters": 0.5,
	"surface": {
		"imageSizeMeters": {"u": 0.25, "v": 0.25},
		"seamBlend": {"u": false, "v": false},
		"color": {"source": "image", "image": {"path": "textures/color.png"}},
		"smoothness": {"source": "image", "image": {"path": "textures/packed.png", "channel": "a"}},
		"ao": {"source": "image", "image": {"path": "textures/packed.png", "channel": "g", "invert": true}}
	},
	"leftShoulder": {"widthMeters": 0},
	"rightShoulder": {"widthMeters": 0},
	"lanes": [{"widthMeters": 0.5}],
	"lines": [{"strokes": [{"widthMeters": 0.25, "wearMask": {"image": {"path": "textures/wear.png"}}}]}, {}]
}`

func TestGenerateReadsTheImagesOfTheSurfaceAndOfWearMasks(t *testing.T) {
	configDir, outDir := t.TempDir(), t.TempDir()
	if err := os.Mkdir(filepath.Join(configDir, "textures"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(configDir, "road.json"), roadWithSurfaceImagesAndAWearMask)
	writePNG(t, filepath.Join(configDir, "textures", "color.png"), color.NRGBA{R: 51, G: 102, B: 153, A: 255})
	writePNG(t, filepath.Join(configDir, "textures", "packed.png"), color.NRGBA{R: 0, G: 51, B: 0, A: 204})
	writePNG(t, filepath.Join(configDir, "textures", "wear.png"), color.NRGBA{R: 255, G: 255, B: 255, A: 255})

	got := run("", "generate", "--config", filepath.Join(configDir, "road.json"), "--out-dir", outDir, "--width", "24", "--height", "16")

	if got.exitCode != 0 || got.stderr != "" {
		t.Fatalf("exit code %d, stderr %q; want success", got.exitCode, got.stderr)
	}
	const columnOfTheWornStroke, columnOfTheLane, row = 1, 16, 3
	pixelOf := func(file string, x int) color.NRGBA {
		return color.NRGBAModel.Convert(readPNG(t, filepath.Join(outDir, file)).At(x, row)).(color.NRGBA)
	}
	colorOfTheImage := color.NRGBA{R: 51, G: 102, B: 153, A: 255}
	if stroke, lane := pixelOf("road_albedo.png", columnOfTheWornStroke), pixelOf("road_albedo.png", columnOfTheLane); stroke != colorOfTheImage || lane != colorOfTheImage {
		t.Errorf("albedo = %v under the worn stroke and %v on the lane; want %v", stroke, lane, colorOfTheImage)
	}
	if smoothness := pixelOf("road_metallicSmoothness.png", columnOfTheLane); smoothness != (color.NRGBA{A: 204}) {
		t.Errorf("metallic smoothness = %v; want smoothness 204 in the alpha", smoothness)
	}
	if ao := pixelOf("road_ao.png", columnOfTheLane); ao != (color.NRGBA{R: 204, G: 204, B: 204, A: 255}) {
		t.Errorf("AO = %v; want 204", ao)
	}
}

func TestGenerateFailsWithCode1AtTheSettingOfAnImageThatCannotBeRead(t *testing.T) {
	const (
		strokeWithWearMask = `{"schemaVersion": 1, "tileLengthMeters": 0.5, "lanes": [{"widthMeters": 0.5}],
			"lines": [{"strokes": [{"wearMask": {"image": {"path": "wear.png"}}}]}, {}]}`
		surfaceWithColorImage = `{"schemaVersion": 1, "tileLengthMeters": 0.5, "lanes": [{"widthMeters": 0.5}], "lines": [{}, {}],
			"surface": {"imageSizeMeters": {"u": 1, "v": 0.5}, "color": {"source": "image", "image": {"path": "color.png"}}}}`
	)
	tests := []struct {
		name         string
		config       string
		writeImage   func(t *testing.T, dir string)
		wantLocation string
		wantImage    string
	}{
		{"missing wear mask", strokeWithWearMask, func(*testing.T, string) {}, "lines[0].strokes[0].wearMask.image.path", "wear.png"},
		{"missing color image", surfaceWithColorImage, func(*testing.T, string) {}, "surface.color.image.path", "color.png"},
		{"color image that is not an image", surfaceWithColorImage, func(t *testing.T, dir string) {
			writeFile(t, filepath.Join(dir, "color.png"), "this is not an image")
		}, "surface.color.image.path", "color.png"},
	}
	for _, test := range tests {
		configDir := t.TempDir()
		writeFile(t, filepath.Join(configDir, "road.json"), test.config)
		test.writeImage(t, configDir)
		outDir := filepath.Join(t.TempDir(), "out")

		got := run("", "generate", "--config", filepath.Join(configDir, "road.json"), "--out-dir", outDir)

		assertFailure(t, test.name, got, 1, test.wantLocation)
		if image := filepath.Join(configDir, test.wantImage); !strings.Contains(got.stderr, image) {
			t.Errorf("%s: stderr %q does not name the image %s", test.name, got.stderr, image)
		}
		if _, err := os.Stat(outDir); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s: the output directory was created: %v", test.name, err)
		}
	}
}

func TestGenerateSucceedsForEveryPreset(t *testing.T) {
	for _, name := range preset.Names() {
		config, _ := preset.Get(name)

		got := run(string(config), "generate", "--config", "-", "--out-dir", t.TempDir(), "--width", "256", "--height", "256")

		if got.exitCode != 0 || got.stderr != "" {
			t.Errorf("%s: exit code %d, stderr %q; want success", name, got.exitCode, got.stderr)
		}
	}
}

const (
	flatNormalComponent = 128

	columnInsideTheDash            = 1
	columnAtTheRightEdgeOfTheDash  = 3
	imageRowAtTheUpperEndOfTheDash = 4
	imageRowInTheMiddleOfTheDash   = 8
	imageRowAtTheLowerEndOfTheDash = 11
)

const flatRoadWithOneDashInTheMiddleOfTheTile = `{
	"schemaVersion": 1,
	"tileLengthMeters": 1,
	"surface": {"height": {"source": "none"}},
	"leftShoulder": {"widthMeters": 0},
	"rightShoulder": {"widthMeters": 0},
	"lanes": [{"widthMeters": 0.75}],
	"lines": [
		{"strokes": [{"type": "dashed", "widthMeters": 0.25, "dashLengthMeters": 0.5, "dashGapMeters": 0.5, "dashOffsetMeters": 0.25}]},
		{}
	]
}`

func normalMapOf(t *testing.T, config, normalFormat string) image.Image {
	t.Helper()
	outDir := t.TempDir()
	got := run(config, "generate", "--config", "-", "--out-dir", outDir, "--width", "16", "--height", "16", "--maps", "normal",
		"--normal-format", normalFormat)
	if got.exitCode != 0 {
		t.Fatalf("exit code %d, stderr %q; want success", got.exitCode, got.stderr)
	}
	return readPNG(t, filepath.Join(outDir, "road_normal.png"))
}

func normalAt(normalMap image.Image, x, imageRow int) color.NRGBA {
	return color.NRGBAModel.Convert(normalMap.At(x, imageRow)).(color.NRGBA)
}

func TestGenerateTiltsTheGreenChannelAtTheEndsOfADashByTheNormalFormat(t *testing.T) {
	openGL := normalMapOf(t, flatRoadWithOneDashInTheMiddleOfTheTile, "opengl")
	directX := normalMapOf(t, flatRoadWithOneDashInTheMiddleOfTheTile, "directx")

	openGLUpper := normalAt(openGL, columnInsideTheDash, imageRowAtTheUpperEndOfTheDash).G
	openGLLower := normalAt(openGL, columnInsideTheDash, imageRowAtTheLowerEndOfTheDash).G
	directXUpper := normalAt(directX, columnInsideTheDash, imageRowAtTheUpperEndOfTheDash).G
	directXLower := normalAt(directX, columnInsideTheDash, imageRowAtTheLowerEndOfTheDash).G

	if openGLUpper <= flatNormalComponent || openGLLower >= flatNormalComponent {
		t.Errorf("opengl: G = %d at the upper end and %d at the lower end of the dash; want more than %d and less than %d",
			openGLUpper, openGLLower, flatNormalComponent, flatNormalComponent)
	}
	if directXUpper >= flatNormalComponent || directXLower <= flatNormalComponent {
		t.Errorf("directx: G = %d at the upper end and %d at the lower end of the dash; want less than %d and more than %d",
			directXUpper, directXLower, flatNormalComponent, flatNormalComponent)
	}
}

func TestGenerateTiltsTheRedChannelAtTheSideOfAStrokeInBothNormalFormats(t *testing.T) {
	for _, format := range []string{"opengl", "directx"} {
		normal := normalMapOf(t, flatRoadWithOneDashInTheMiddleOfTheTile, format)

		atTheRightEdge := normalAt(normal, columnAtTheRightEdgeOfTheDash, imageRowInTheMiddleOfTheDash)

		if atTheRightEdge.R <= flatNormalComponent || atTheRightEdge.G != flatNormalComponent {
			t.Errorf("%s: (R, G) = (%d, %d) at the right edge of the dash; want R more than %d and G = %d",
				format, atTheRightEdge.R, atTheRightEdge.G, flatNormalComponent, flatNormalComponent)
		}
	}
}

func TestGenerateFailsWithCode1WhenTheOutputDirectoryCannotBeCreated(t *testing.T) {
	configPath := writeConfig(t, smallRoadConfig)
	notADirectory := filepath.Join(t.TempDir(), "file")
	writeFile(t, notADirectory, "a regular file")

	got := run("", "generate", "--config", configPath, "--out-dir", notADirectory, "--width", "16", "--height", "16")

	assertFailure(t, "output directory that is a file", got, 1, "--out-dir")
}

func TestGenerateReportsTheFailedPNGWithoutPrintingAResult(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "road_normal.png"), 0o755); err != nil {
		t.Fatal(err)
	}

	got := run(smallRoadConfig, "generate", "--config", "-", "--out-dir", dir, "--width", "32", "--height", "32", "--overwrite")

	assertFailure(t, "PNG path that is a directory", got, 1, "--out-dir")
	if !strings.Contains(got.stderr, "road_normal.png") {
		t.Errorf("stderr does not name the failed PNG: %s", got.stderr)
	}
}

func TestGenerateSurfaceWritesTheRequestedMapsAndPrintsTheResult(t *testing.T) {
	configPath := writeConfig(t, `{"schemaVersion": 1, "sizeMeters": {"u": 0.5, "v": 0.25}, "surface": {"grainMillimeters": 4}}`)
	outDir := t.TempDir()

	got := run("", "generate-surface", "--config", configPath, "--out-dir", outDir, "--width", "32", "--height", "16", "--maps", "albedo,normal,detail-albedo")

	if got.exitCode != 0 || got.stderr != "" {
		t.Fatalf("exit code %d, stderr %q; want success", got.exitCode, got.stderr)
	}
	pathOf := func(name string) string { return filepath.ToSlash(filepath.Join(outDir, name)) }
	want := map[string]any{
		"schemaVersion": 1.0,
		"width":         32.0,
		"height":        16.0,
		"sizeMeters":    map[string]any{"u": 0.5, "v": 0.25},
		"files": map[string]any{
			"albedo":       pathOf("surface_albedo.png"),
			"normal":       pathOf("surface_normal.png"),
			"detailAlbedo": pathOf("surface_detailAlbedo.png"),
		},
		"normalFormat": "opengl",
		"warnings":     []any{},
	}
	if result := decodeJSON(t, got.stdout); !reflect.DeepEqual(result, want) {
		t.Errorf("result =\n%v\nwant\n%v", result, want)
	}
	for _, name := range []string{"surface_albedo.png", "surface_normal.png", "surface_detailAlbedo.png"} {
		if format := formatOf(readPNG(t, filepath.Join(outDir, name))); format != "32 x 16, "+rgb8Bit {
			t.Errorf("%s: %s; want 32 x 16, %s", name, format, rgb8Bit)
		}
	}
}

func TestGenerateSurfaceReportsProblemsOfItsOwnConfigFormat(t *testing.T) {
	got := run(smallRoadConfig, "generate-surface", "--config", "-", "--out-dir", t.TempDir())

	assertFailure(t, "config of a road", got, 2, "lanes", "lines", "tileLengthMeters")
}

func TestGenerateSurfaceListsWarnings(t *testing.T) {
	configDir := t.TempDir()
	writePNG(t, filepath.Join(configDir, "color.png"), color.NRGBA{R: 51, G: 102, B: 153, A: 255})
	configPath := filepath.Join(configDir, "surface.json")
	writeFile(t, configPath, `{"schemaVersion": 1, "surface": {"imageSizeMeters": {"u": 0.75, "v": 1}, "color": {"source": "image", "image": {"path": "color.png"}}}}`)

	got := run("", "generate-surface", "--config", configPath, "--out-dir", t.TempDir(), "--width", "16", "--height", "16", "--maps", "albedo")

	if got.exitCode != 0 || got.stderr != "" {
		t.Fatalf("exit code %d, stderr %q; want success", got.exitCode, got.stderr)
	}
	want := []any{map[string]any{
		"code":    "surface-image-width-mismatch",
		"path":    "surface.imageSizeMeters.u",
		"message": "image width 0.75 m does not divide the tile width 1 m",
	}}
	if warnings := decodeJSON(t, got.stdout).(map[string]any)["warnings"]; !reflect.DeepEqual(warnings, want) {
		t.Errorf("warnings = %v; want %v", warnings, want)
	}
}
