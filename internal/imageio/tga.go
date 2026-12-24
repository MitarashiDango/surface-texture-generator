package imageio

import (
	"encoding/binary"
	"errors"
	"image"
)

const (
	tgaHeaderSize = 18

	tgaTrueColor     = 2
	tgaGrayscale     = 3
	tgaRunLengthFlag = 8

	tgaRightToLeft = 0x10
	tgaTopToBottom = 0x20

	tgaRunPacketFlag    = 0x80
	tgaPacketLengthMask = 0x7F
)

var (
	errUnsupportedFormat = errors.New("unsupported image format (PNG, JPEG, and TGA in true color or grayscale are supported)")
	errTruncatedTGA      = errors.New("TGA pixel data ends before the last pixel")
)

func decodeTGA(data []byte) (image.Image, error) {
	if len(data) < tgaHeaderSize {
		return nil, errUnsupportedFormat
	}
	idLength, hasColorMap, imageType := int(data[0]), data[1] != 0, data[2]
	width := int(binary.LittleEndian.Uint16(data[12:]))
	height := int(binary.LittleEndian.Uint16(data[14:]))
	bitsPerPixel, descriptor := data[16], data[17]

	kind := imageType &^ tgaRunLengthFlag
	trueColor := kind == tgaTrueColor && (bitsPerPixel == 24 || bitsPerPixel == 32)
	grayscale := kind == tgaGrayscale && bitsPerPixel == 8
	if hasColorMap || width == 0 || height == 0 || !(trueColor || grayscale) {
		return nil, errUnsupportedFormat
	}

	bytesPerPixel := int(bitsPerPixel) / 8
	size := width * height * bytesPerPixel
	pixels := data[min(tgaHeaderSize+idLength, len(data)):]
	if imageType&tgaRunLengthFlag != 0 {
		pixels = unpackTGARuns(pixels, size, bytesPerPixel)
	}
	if len(pixels) < size {
		return nil, errTruncatedTGA
	}

	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	for row := range height {
		y := height - 1 - row
		if descriptor&tgaTopToBottom != 0 {
			y = row
		}
		for column := range width {
			x := column
			if descriptor&tgaRightToLeft != 0 {
				x = width - 1 - column
			}
			source := pixels[(row*width+column)*bytesPerPixel:][:bytesPerPixel]
			target := img.Pix[img.PixOffset(x, y):][:4]
			switch bytesPerPixel {
			case 1:
				target[0], target[1], target[2], target[3] = source[0], source[0], source[0], 0xFF
			case 3:
				target[0], target[1], target[2], target[3] = source[2], source[1], source[0], 0xFF
			case 4:
				target[0], target[1], target[2], target[3] = source[2], source[1], source[0], source[3]
			}
		}
	}
	return img, nil
}

func unpackTGARuns(packed []byte, size, bytesPerPixel int) []byte {
	var unpacked []byte
	for len(unpacked) < size && len(packed) > 0 {
		count := int(packed[0]&tgaPacketLengthMask) + 1
		isRun := packed[0]&tgaRunPacketFlag != 0
		packed = packed[1:]

		if isRun {
			if len(packed) < bytesPerPixel {
				break
			}
			for range count {
				unpacked = append(unpacked, packed[:bytesPerPixel]...)
			}
			packed = packed[bytesPerPixel:]
			continue
		}
		literal := min(count*bytesPerPixel, len(packed))
		unpacked = append(unpacked, packed[:literal]...)
		packed = packed[literal:]
	}
	return unpacked
}
