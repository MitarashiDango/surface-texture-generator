package surface_test

import (
	"image/color"
	"math"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/MitarashiDango/surface-texture-generator/internal/imageio"
	"github.com/MitarashiDango/surface-texture-generator/internal/imageio/imagetest"
	"github.com/MitarashiDango/surface-texture-generator/internal/srgb"
	"github.com/MitarashiDango/surface-texture-generator/internal/surface"
)

func parseTile(t *testing.T, baseDir, configJSON string) (surface.Tile, []string) {
	t.Helper()
	tile, problems := surface.ParseTile([]byte(configJSON), baseDir)
	var paths []string
	for _, problem := range problems {
		paths = append(paths, problem.Path)
	}
	return tile, paths
}

func TestParseTileFillsOmittedFieldsWithDefaults(t *testing.T) {
	tile, problems := parseTile(t, t.TempDir(), `{"schemaVersion": 1}`)

	defaultSurface, _ := parseSurface(t, t.TempDir(), `{}`)
	want := surface.Tile{SizeMeters: surface.SizeUV{U: 1, V: 1}, Seed: 42, Surface: defaultSurface}
	if len(problems) != 0 || !reflect.DeepEqual(tile, want) {
		t.Errorf("tile = %+v, problems = %v; want %+v without problems", tile, problems, want)
	}
}

func TestParseTileReadsEveryField(t *testing.T) {
	baseDir := t.TempDir()

	tile, problems := parseTile(t, baseDir, `{
		"schemaVersion": 1,
		"sizeMeters": {"u": 2.5, "v": 0.5},
		"seed": -7,
		"surface": {"grainMillimeters": 3, "imageSizeMeters": {"u": 1.25, "v": 0.5}, "color": {"source": "image", "image": {"path": "c.png"}}}
	}`)

	wantImage := imageio.File{Path: filepath.Join(baseDir, "c.png"), ConfigPath: "surface.color.image.path"}
	if len(problems) != 0 || tile.SizeMeters != (surface.SizeUV{U: 2.5, V: 0.5}) || tile.Seed != -7 ||
		tile.Surface.GrainMillimeters != 3 || tile.Surface.Color.Image != wantImage {
		t.Errorf("tile = %+v, problems = %v; want the values of the config without problems", tile, problems)
	}
}

func TestParseTileAcceptsAreasUpToTheLimitOfItsGrainSize(t *testing.T) {
	tests := []struct {
		name       string
		configJSON string
		want       []string
	}{
		{"8 mm grains at the limit", `{"schemaVersion": 1, "sizeMeters": {"u": 40, "v": 50}}`, nil},
		{"8 mm grains above the limit", `{"schemaVersion": 1, "sizeMeters": {"u": 40, "v": 50.01}}`, []string{"sizeMeters"}},
		{"2 mm grains at the limit", `{"schemaVersion": 1, "sizeMeters": {"u": 10, "v": 12.5}, "surface": {"grainMillimeters": 2}}`, nil},
		{"2 mm grains above the limit", `{"schemaVersion": 1, "sizeMeters": {"u": 10, "v": 12.51}, "surface": {"grainMillimeters": 2}}`, []string{"sizeMeters"}},
		{"50 mm grains above the limit of 8 mm grains", `{"schemaVersion": 1, "sizeMeters": {"u": 40, "v": 50.01}, "surface": {"grainMillimeters": 50}}`, []string{"sizeMeters"}},
		{"area beyond the range of numbers", `{"schemaVersion": 1, "sizeMeters": {"u": 1e308, "v": 1e308}}`, []string{"sizeMeters"}},
	}
	for _, test := range tests {
		if _, got := parseTile(t, t.TempDir(), test.configJSON); !reflect.DeepEqual(got, test.want) {
			t.Errorf("%s: problems = %v; want %v", test.name, got, test.want)
		}
	}
}

func TestParseTileReportsProblems(t *testing.T) {
	tests := []struct {
		name       string
		configJSON string
		want       []string
	}{
		{"not JSON", `{`, []string{""}},
		{"schema version is missing", `{}`, []string{"schemaVersion"}},
		{"schema version is not supported", `{"schemaVersion": 2, "futureField": 1}`, []string{"schemaVersion"}},
		{"width of 0", `{"schemaVersion": 1, "sizeMeters": {"u": 0}}`, []string{"sizeMeters.u"}},
		{"length of 0", `{"schemaVersion": 1, "sizeMeters": {"v": 0}}`, []string{"sizeMeters.v"}},
		{"size is not an object", `{"schemaVersion": 1, "sizeMeters": 1}`, []string{"sizeMeters"}},
		{"seed is not an integer", `{"schemaVersion": 1, "seed": 0.5}`, []string{"seed"}},
		{"problem inside surface", `{"schemaVersion": 1, "surface": {"height": {"source": "bump"}}}`, []string{"surface.height.source"}},
		{"fields of a road", `{"schemaVersion": 1, "lanes": [], "tileLengthMeters": 10}`, []string{"lanes", "tileLengthMeters"}},
	}
	for _, test := range tests {
		if _, got := parseTile(t, t.TempDir(), test.configJSON); !reflect.DeepEqual(got, test.want) {
			t.Errorf("%s: problems = %v; want %v", test.name, got, test.want)
		}
	}
}

func TestTileFitsWholeImagesIntoBothSides(t *testing.T) {
	row := []color.NRGBA{grayOf(0), grayOf(255)}
	config := flatSurfaceWithImages(1.0004, 2.0008, withoutSeamBlend)
	config.Color = colorImage(imagetest.Color(t, row, row))
	tile := surface.Tile{SizeMeters: surface.SizeUV{U: 2, V: 2}, Seed: seed, Surface: config}

	channels, failure := tile.Render(4, 2)

	if failure != nil {
		t.Fatalf("Render failed at %s: %v", failure.ConfigPath, failure.Cause)
	}
	assertColors(t, channels.Color,
		gray(0), gray(1), gray(0), gray(1),
		gray(0), gray(1), gray(0), gray(1))
	if len(tile.CheckWarnings(1024, 1024)) != 0 {
		t.Errorf("warnings = %v; want none", tile.CheckWarnings(1024, 1024))
	}
}

func TestTileRendersATileableSurfaceOfItsSize(t *testing.T) {
	tile := surface.Tile{SizeMeters: surface.SizeUV{U: 0.32, V: 0.16}, Seed: 5, Surface: proceduralSurface()}

	got, failure := tile.Render(32, 16)

	if failure != nil {
		t.Fatalf("Render failed at %s: %v", failure.ConfigPath, failure.Cause)
	}
	want := generate(t, proceduralSurface(), 5, surface.Grid{Width: 32, Height: 16, SizeU: 0.32, SizeV: 0.16, TileableU: true})
	if !reflect.DeepEqual(got, want) {
		t.Error("the channels differ from those of a tileable grid of the same size and seed")
	}
}

func TestCheckWarningsReportsImageSizesThatDoNotDivideTheTile(t *testing.T) {
	image := surface.Color{Source: surface.ColorImage}
	tests := []struct {
		name  string
		size  surface.SizeUV
		color surface.Color
		want  []surface.Warning
	}{
		{"both sides divide the tile", surface.SizeUV{U: 0.5, V: 1}, image, []surface.Warning{}},
		{"neither side divides the tile", surface.SizeUV{U: 0.75, V: 3}, image, []surface.Warning{
			{Code: "surface-image-width-mismatch", Path: "surface.imageSizeMeters.u", Message: "image width 0.75 m does not divide the tile width 1 m"},
			{Code: "surface-image-length-mismatch", Path: "surface.imageSizeMeters.v", Message: "image length 3 m does not divide the tile length 2 m"},
		}},
		{"image size is not used without an image", surface.SizeUV{U: 0.75, V: 3}, surface.Color{Source: surface.ColorProcedural, BaseColor: srgb.Color{}}, []surface.Warning{}},
	}
	for _, test := range tests {
		tile := surface.Tile{SizeMeters: surface.SizeUV{U: 1, V: 2}, Surface: surface.Config{ImageSizeMeters: test.size, Color: test.color}}
		if got := tile.CheckWarnings(1024, 1024); !reflect.DeepEqual(got, test.want) {
			t.Errorf("%s: warnings = %v; want %v", test.name, got, test.want)
		}
	}
}

func TestFitToTile(t *testing.T) {
	tests := []struct {
		name       string
		length     float64
		tile       float64
		wantFitted float64
		wantOK     bool
	}{
		{"half of the tile", 5.0, 10.0, 5.0, true},
		{"the whole tile", 10.0, 10.0, 10.0, true},
		{"a third of the tile, rounded to 4 digits", 3.3333, 10.0, 10.0 / 3.0, true},
		{"two repeats that are 1 mm too long", 5.0005, 10.0, 5.0, true},
		{"two repeats that are 1 mm too short", 4.9995, 10.0, 5.0, true},
		{"two repeats that are 1.2 mm too long", 5.0006, 10.0, 5.0006, false},
		{"two repeats that are 1.2 mm too short", 4.9994, 10.0, 4.9994, false},
		{"three quarters of the tile", 7.5, 10.0, 7.5, false},
		{"longer than the tile", 15.0, 10.0, 15.0, false},
		{"twice the tile", 20.0, 10.0, 20.0, false},
	}
	for _, test := range tests {
		fitted, ok := surface.FitToTile(test.length, test.tile)
		if ok != test.wantOK {
			t.Errorf("%s: ok = %v; want %v", test.name, ok, test.wantOK)
		}
		if math.Abs(fitted-test.wantFitted) > 1e-9 {
			t.Errorf("%s: fitted length = %v m; want %v m", test.name, fitted, test.wantFitted)
		}
	}
}
