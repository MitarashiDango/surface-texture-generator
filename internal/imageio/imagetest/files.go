package imagetest

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func Gray(t *testing.T, rowsFromTheTop ...[]uint8) string {
	t.Helper()
	img := image.NewGray(image.Rect(0, 0, len(rowsFromTheTop[0]), len(rowsFromTheTop)))
	for y, row := range rowsFromTheTop {
		for x, value := range row {
			img.SetGray(x, y, color.Gray{Y: value})
		}
	}
	return WritePNG(t, img)
}

func Color(t *testing.T, rowsFromTheTop ...[]color.NRGBA) string {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, len(rowsFromTheTop[0]), len(rowsFromTheTop)))
	for y, row := range rowsFromTheTop {
		for x, value := range row {
			img.SetNRGBA(x, y, value)
		}
	}
	return WritePNG(t, img)
}

func WritePNG(t *testing.T, img image.Image) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "image.png")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err := png.Encode(file, img); err != nil {
		t.Fatal(err)
	}
	return path
}

func WriteFile(t *testing.T, name string, data []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}
