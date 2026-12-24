package srgb

import "encoding/hex"

type Color struct {
	R, G, B uint8
}

func ParseHex(text string) (Color, bool) {
	if len(text) != 7 || text[0] != '#' {
		return Color{}, false
	}
	var rgb [3]byte
	if _, err := hex.Decode(rgb[:], []byte(text[1:])); err != nil {
		return Color{}, false
	}
	return Color{R: rgb[0], G: rgb[1], B: rgb[2]}, true
}
