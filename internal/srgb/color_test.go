package srgb_test

import (
	"testing"

	"github.com/MitarashiDango/surface-texture-generator/internal/srgb"
)

func TestParseHex(t *testing.T) {
	tests := []struct {
		text      string
		want      srgb.Color
		wantValid bool
	}{
		{"#4A4844", srgb.Color{R: 0x4A, G: 0x48, B: 0x44}, true},
		{"#e8a820", srgb.Color{R: 0xE8, G: 0xA8, B: 0x20}, true},
		{"#000000", srgb.Color{}, true},
		{"#FFFFFF", srgb.Color{R: 0xFF, G: 0xFF, B: 0xFF}, true},
		{"4A4844", srgb.Color{}, false},
		{"#4A484", srgb.Color{}, false},
		{"#4A48444", srgb.Color{}, false},
		{"#4A48GG", srgb.Color{}, false},
		{"", srgb.Color{}, false},
	}
	for _, test := range tests {
		got, valid := srgb.ParseHex(test.text)
		if got != test.want || valid != test.wantValid {
			t.Errorf("ParseHex(%q) = %v, %v; want %v, %v", test.text, got, valid, test.want, test.wantValid)
		}
	}
}

func assertClose(t *testing.T, name string, got, want float32) {
	t.Helper()
	if diff := got - want; diff < -1e-5 || diff > 1e-5 {
		t.Errorf("%s = %v; want %v", name, got, want)
	}
}

func TestColorRGBDividesEachComponentBy255(t *testing.T) {
	got := srgb.Color{R: 0xFF, G: 0x33, B: 0x00}.RGB()

	if want := (srgb.RGB{R: 1, G: 0.2, B: 0}); got != want {
		t.Errorf("RGB() = %v; want %v", got, want)
	}
}

func TestLinearConvertsWithTheSRGBTransferFunction(t *testing.T) {
	tests := []struct {
		name    string
		encoded float32
		want    float32
	}{
		{"black", 0, 0},
		{"end of the linear segment", 0.04045, 0.0031308},
		{"middle gray", 0.5, 0.2140411},
		{"white", 1, 1},
		{"below the range", -0.25, 0},
		{"above the range", 1.25, 1},
	}
	for _, test := range tests {
		got := srgb.RGB{R: test.encoded, G: test.encoded, B: test.encoded}.Linear()

		assertClose(t, test.name+": R", got.R, test.want)
		assertClose(t, test.name+": G", got.G, test.want)
		assertClose(t, test.name+": B", got.B, test.want)
	}
}

func TestSRGBIsTheInverseOfLinear(t *testing.T) {
	color := srgb.RGB{R: 0.02, G: 0.29, B: 0.91}

	got := color.Linear().SRGB()

	assertClose(t, "R", got.R, color.R)
	assertClose(t, "G", got.G, color.G)
	assertClose(t, "B", got.B, color.B)
}

func TestLerpMovesEachComponentTowardTheTargetByTheRatio(t *testing.T) {
	got := srgb.RGB{R: 0.2, G: 0.4, B: 1}.Lerp(srgb.RGB{R: 1, G: 0.4, B: 0}, 0.25)

	assertClose(t, "R", got.R, 0.4)
	assertClose(t, "G", got.G, 0.4)
	assertClose(t, "B", got.B, 0.75)
}
