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
