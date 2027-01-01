package surface

import (
	"fmt"
	"math"
	"strconv"

	"github.com/MitarashiDango/surface-texture-generator/internal/configjson"
	"github.com/MitarashiDango/surface-texture-generator/internal/imageio"
)

const (
	WarningImageWidthMismatch  = "surface-image-width-mismatch"
	WarningImageLengthMismatch = "surface-image-length-mismatch"
)

const (
	maxAreaSquareMetersOfDefaultGrains = 2000

	tileFitToleranceMeters = 0.001
)

type Warning struct {
	Code    string `json:"code"`
	Path    string `json:"path"`
	Message string `json:"message"`
}

type Tile struct {
	SizeMeters SizeUV
	Seed       int32
	Surface    Config
}

func ParseTile(data []byte, baseDir string) (Tile, []configjson.Problem) {
	doc, root := configjson.Parse(data)
	var tile Tile
	if root != nil && root.RequireSchemaVersion() {
		size := root.Object("sizeMeters")
		tile = Tile{
			SizeMeters: SizeUV{
				U: size.Number("u", 1.0, configjson.Positive),
				V: size.Number("v", 1.0, configjson.Positive),
			},
			Seed:    root.Seed(),
			Surface: Parse(root.Object("surface"), baseDir),
		}
	}
	problems := doc.Finish()
	if len(problems) == 0 {
		problems = tile.Surface.AreaProblems("sizeMeters", "the surface area", tile.SizeMeters.U*tile.SizeMeters.V)
		problems = append(problems, tile.Surface.Grooving.Problems(Grid{SizeU: tile.SizeMeters.U, SizeV: tile.SizeMeters.V, TileableU: true})...)
	}
	return tile, problems
}

func (c Config) AreaProblems(path, areaName string, areaSquareMeters float64) []configjson.Problem {
	grainRatio := c.GrainMillimeters / DefaultGrainMillimeters
	limit := maxAreaSquareMetersOfDefaultGrains * min(1, grainRatio*grainRatio)
	if areaSquareMeters <= limit {
		return nil
	}
	condition := ""
	if grainRatio < 1 {
		condition = fmt.Sprintf(" when surface.grainMillimeters is %g", c.GrainMillimeters)
	}
	return []configjson.Problem{{
		Path: path,
		Message: fmt.Sprintf("%s must be at most %g square meters%s, but is %s",
			areaName, limit, condition, strconv.FormatFloat(areaSquareMeters, 'g', 6, 64)),
	}}
}

func (t Tile) Render(widthPixels, heightPixels int) (Channels, *imageio.LoadFailure) {
	grid := Grid{
		Width:     widthPixels,
		Height:    heightPixels,
		SizeU:     t.SizeMeters.U,
		SizeV:     t.SizeMeters.V,
		TileableU: true,
	}
	fitted := t.Surface
	if fitted.UsesImage() {
		fitted.ImageSizeMeters.U, _ = FitToTile(fitted.ImageSizeMeters.U, t.SizeMeters.U)
		fitted.ImageSizeMeters.V, _ = FitToTile(fitted.ImageSizeMeters.V, t.SizeMeters.V)
	}
	return Generate(fitted, t.Seed, grid)
}

func (t Tile) CheckWarnings(width, height int) []Warning {
	warnings := []Warning{}
	if t.Surface.UsesImage() {
		if _, ok := FitToTile(t.Surface.ImageSizeMeters.U, t.SizeMeters.U); !ok {
			warnings = append(warnings, Warning{
				Code:    WarningImageWidthMismatch,
				Path:    "surface.imageSizeMeters.u",
				Message: fmt.Sprintf("image width %g m does not divide the tile width %g m", t.Surface.ImageSizeMeters.U, t.SizeMeters.U),
			})
		}
	}
	warnings = append(warnings, t.Surface.CheckImageLength(t.SizeMeters.V)...)
	return append(warnings, t.Surface.Grooving.Warnings(Grid{SizeU: t.SizeMeters.U, SizeV: t.SizeMeters.V, TileableU: true, Width: width, Height: height})...)
}

func (c Config) CheckImageLength(tileLengthMeters float64) []Warning {
	if !c.UsesImage() {
		return nil
	}
	if _, ok := FitToTile(c.ImageSizeMeters.V, tileLengthMeters); ok {
		return nil
	}
	return []Warning{{
		Code:    WarningImageLengthMismatch,
		Path:    "surface.imageSizeMeters.v",
		Message: fmt.Sprintf("image length %g m does not divide the tile length %g m", c.ImageSizeMeters.V, tileLengthMeters),
	}}
}

func FitToTile(lengthMeters, tileLengthMeters float64) (fitted float64, ok bool) {
	repeats := math.Max(1, math.Round(tileLengthMeters/lengthMeters))
	if math.Abs(repeats*lengthMeters-tileLengthMeters) > tileFitToleranceMeters+floatingPointErrorMargin {
		return lengthMeters, false
	}
	return tileLengthMeters / repeats, true
}
