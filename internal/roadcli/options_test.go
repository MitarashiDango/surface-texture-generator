package roadcli

import (
	"image/png"
	"reflect"
	"slices"
	"testing"
)

func sortedProblemLocations(problems []argumentProblem) []string {
	var locations []string
	for _, problem := range problems {
		locations = append(locations, problem.location)
	}
	slices.Sort(locations)
	return locations
}

func TestParseOptionsOfGenerateAppliesDefaults(t *testing.T) {
	options, problems := generateRoad.parseOptions([]string{"--config", "road.json", "--out-dir", "out"})

	want := generateOptions{
		configPath:     "road.json",
		outDir:         "out",
		namePrefix:     "road",
		width:          1024,
		height:         1024,
		maps:           []mapKind{mapAlbedo, mapNormal, mapMetallicSmoothness, mapAO},
		pngWorkers:     2,
		pngCompression: png.DefaultCompression,
		normalFormat:   "opengl",
		overwrite:      false,
	}
	if len(problems) != 0 {
		t.Fatalf("problems = %v; want none", problems)
	}
	if !reflect.DeepEqual(options, want) {
		t.Errorf("options = %+v; want %+v", options, want)
	}
}

func TestParseOptionsOfGenerateReadsEveryOption(t *testing.T) {
	options, problems := generateRoad.parseOptions([]string{
		"--config", "-",
		"--out-dir", "out",
		"--name-prefix", "asphalt_01",
		"--width", "16",
		"--height", "8192",
		"--maps", "occlusion-roughness-metallic,albedo",
		"--png-workers", "1",
		"--png-compression", "fast",
		"--normal-format", "directx",
		"--overwrite",
	})

	want := generateOptions{
		configPath:     "-",
		outDir:         "out",
		namePrefix:     "asphalt_01",
		width:          16,
		height:         8192,
		maps:           []mapKind{mapAlbedo, mapORM},
		pngWorkers:     1,
		pngCompression: png.BestSpeed,
		normalFormat:   "directx",
		overwrite:      true,
	}
	if len(problems) != 0 {
		t.Fatalf("problems = %v; want none", problems)
	}
	if !reflect.DeepEqual(options, want) {
		t.Errorf("options = %+v; want %+v", options, want)
	}
}

func TestParseOptionsOfGenerateAcceptsEveryMapAndRemovesDuplicates(t *testing.T) {
	options, problems := generateRoad.parseOptions([]string{
		"--config", "road.json", "--out-dir", "out",
		"--maps", "ao,normal,ao,occlusion-roughness-metallic,metallic-smoothness,albedo",
	})

	want := []mapKind{mapAlbedo, mapNormal, mapMetallicSmoothness, mapAO, mapORM}
	if len(problems) != 0 || !reflect.DeepEqual(options.maps, want) {
		t.Errorf("maps = %v, problems = %v; want %v without problems", options.maps, problems, want)
	}
}

func TestParseOptionsOfGenerateReportsProblems(t *testing.T) {
	required := func(extra ...string) []string {
		return append([]string{"--config", "road.json", "--out-dir", "out"}, extra...)
	}
	tests := []struct {
		name string
		args []string
		want []string
	}{
		{"no arguments", []string{}, []string{"--config", "--out-dir"}},
		{"config is missing", []string{"--out-dir", "out"}, []string{"--config"}},
		{"out-dir is missing", []string{"--config", "road.json"}, []string{"--out-dir"}},
		{"unknown option", required("--quality", "high"), []string{"arguments"}},
		{"option without a value", required("--width"), []string{"arguments"}},
		{"positional argument after the options", required("extra"), []string{"arguments"}},
		{"positional argument before the options", []string{"extra", "--config", "road.json", "--out-dir", "out"}, []string{"arguments"}},
		{"positional argument between the options", []string{"--config", "road.json", "extra", "--out-dir", "out"}, []string{"arguments"}},
		{"overwrite with a value that is not a boolean", required("--overwrite=maybe"), []string{"arguments"}},
		{"empty name prefix", required("--name-prefix", ""), []string{"--name-prefix"}},
		{"name prefix with a slash", required("--name-prefix", "sub/road"), []string{"--name-prefix"}},
		{"name prefix with a backslash", required("--name-prefix", `sub\road`), []string{"--name-prefix"}},
		{"name prefix with a colon", required("--name-prefix", "road:1"), []string{"--name-prefix"}},
		{"width below the range", required("--width", "15"), []string{"--width"}},
		{"width above the range", required("--width", "8193"), []string{"--width"}},
		{"width is not an integer", required("--width", "512.5"), []string{"--width"}},
		{"width is not a number", required("--width", "large"), []string{"--width"}},
		{"height below the range", required("--height", "15"), []string{"--height"}},
		{"height above the range", required("--height", "8193"), []string{"--height"}},
		{"empty maps", required("--maps", ""), []string{"--maps"}},
		{"unknown map", required("--maps", "albedo,height"), []string{"--maps"}},
		{"map of generate-surface", required("--maps", "detail-albedo"), []string{"--maps"}},
		{"maps with an empty item", required("--maps", "albedo,"), []string{"--maps"}},
		{"maps with a space", required("--maps", "albedo, normal"), []string{"--maps"}},
		{"zero PNG workers", required("--png-workers", "0"), []string{"--png-workers"}},
		{"negative PNG workers", required("--png-workers", "-1"), []string{"--png-workers"}},
		{"fractional PNG workers", required("--png-workers", "1.5"), []string{"--png-workers"}},
		{"empty PNG compression", required("--png-compression", ""), []string{"--png-compression"}},
		{"numeric PNG compression", required("--png-compression", "9"), []string{"--png-compression"}},
		{"unknown PNG compression", required("--png-compression", "quick"), []string{"--png-compression"}},
		{"uppercase PNG compression", required("--png-compression", "FAST"), []string{"--png-compression"}},
		{"PNG compression with a leading space", required("--png-compression", " fast"), []string{"--png-compression"}},
		{"PNG compression with a trailing space", required("--png-compression", "fast "), []string{"--png-compression"}},
		{"unknown normal format", required("--normal-format", "unity"), []string{"--normal-format"}},
		{"unknown normal format without a normal map", required("--maps", "albedo", "--normal-format", "unity"), []string{"--normal-format"}},
		{
			"every problem is reported",
			[]string{"--name-prefix", "", "--width", "0", "--height", "0", "--maps", "x", "--png-workers", "x", "--png-compression", "x", "--normal-format", "x"},
			[]string{"--config", "--height", "--maps", "--name-prefix", "--normal-format", "--out-dir", "--png-compression", "--png-workers", "--width"},
		},
	}
	for _, test := range tests {
		_, problems := generateRoad.parseOptions(test.args)
		if got := sortedProblemLocations(problems); !reflect.DeepEqual(got, test.want) {
			t.Errorf("%s: problems = %v; want %v", test.name, got, test.want)
		}
	}
}

func TestParseOptionsOfGenerateAcceptsTheFormsOfTheFlagPackage(t *testing.T) {
	options, problems := generateRoad.parseOptions([]string{
		"-config", "road.json", "--out-dir=out", "--width", "64", "--width=32", "--overwrite=true",
	})

	if len(problems) != 0 {
		t.Fatalf("problems = %v; want none", problems)
	}
	if options.configPath != "road.json" || options.outDir != "out" || options.width != 32 || !options.overwrite {
		t.Errorf("options = %+v; want config road.json, out-dir out, width 32, overwrite", options)
	}
}

func TestParseOptionsOfGenerateSurface(t *testing.T) {
	byDefault, defaultProblems := generateSurface.parseOptions([]string{"--config", "-", "--out-dir", "out"})
	explicit, explicitProblems := generateSurface.parseOptions([]string{
		"--config", "-", "--out-dir", "out", "--name-prefix", "asphalt", "--maps", "detail-albedo,normal",
	})

	wantDefaultMaps := []mapKind{mapAlbedo, mapNormal, mapMetallicSmoothness, mapAO}
	if len(defaultProblems) != 0 || byDefault.namePrefix != "surface" || !reflect.DeepEqual(byDefault.maps, wantDefaultMaps) {
		t.Errorf("default options = %+v, problems = %v; want the prefix surface and %v", byDefault, defaultProblems, wantDefaultMaps)
	}
	wantMaps := []mapKind{mapNormal, mapDetailAlbedo}
	if len(explicitProblems) != 0 || explicit.namePrefix != "asphalt" || !reflect.DeepEqual(explicit.maps, wantMaps) {
		t.Errorf("explicit options = %+v, problems = %v; want the prefix asphalt and %v", explicit, explicitProblems, wantMaps)
	}
}
