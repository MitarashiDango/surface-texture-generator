package roadcli

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/MitarashiDango/surface-texture-generator/internal/road"
)

const minimalConfig = `{"schemaVersion": 1, "lanes": [{}], "lines": [{}, {}]}`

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

	want := decodeJSON(t, `["mountain-no-overtaking", "mountain-passing-ok", "four-lane-double-yellow", "narrow-15-lane", "single-lane", "no-lane-markings"]`)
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
		{
			"generate with an invalid size",
			[]string{"generate", "--config", "road.json", "--out-dir", "out", "--width", "15", "--height", "8193"},
			[]string{"--height", "--width"},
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

func TestGenerateStopsAfterValidationUntilMapGenerationIsImplemented(t *testing.T) {
	configPath := writeConfig(t, minimalConfig)

	t.Run("output directory does not exist", func(t *testing.T) {
		outDir := filepath.Join(t.TempDir(), "new", "out")

		got := run("", "generate", "--config", configPath, "--out-dir", outDir)

		assertFailure(t, "valid input", got, 1, "generate")
	})

	t.Run("existing file of a map that is not requested", func(t *testing.T) {
		outDir := t.TempDir()
		writeFile(t, filepath.Join(outDir, "road_occlusionRoughnessMetallic.png"), "not requested")

		got := run("", "generate", "--config", configPath, "--out-dir", outDir)

		assertFailure(t, "valid input", got, 1, "generate")
	})

	t.Run("name prefix that equals a help flag, given in the = form", func(t *testing.T) {
		got := run("", "generate", "--config", configPath, "--out-dir", t.TempDir(), "--name-prefix=--help")

		assertFailure(t, "valid input", got, 1, "generate")
	})

	t.Run("existing files with overwrite", func(t *testing.T) {
		outDir := t.TempDir()
		albedoPath := filepath.Join(outDir, "road_albedo.png")
		writeFile(t, albedoPath, "existing albedo")

		got := run("", "generate", "--config", configPath, "--out-dir", outDir, "--overwrite")

		assertFailure(t, "valid input", got, 1, "generate")
		if content, err := os.ReadFile(albedoPath); err != nil || string(content) != "existing albedo" {
			t.Errorf("the existing file was changed: %q, %v", content, err)
		}
	})
}
