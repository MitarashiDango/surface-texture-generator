package roadcli

import (
	"fmt"
	"testing"

	"github.com/MitarashiDango/surface-texture-generator/internal/road/preset"
)

func BenchmarkWriteMaps(b *testing.B) {
	const name = "mountain-no-overtaking"
	data, ok := preset.Get(name)
	if !ok {
		b.Fatalf("unknown preset %q", name)
	}
	road, problems := generateRoad.parseConfig(data, "")
	if len(problems) != 0 {
		b.Fatal(problems)
	}
	for _, size := range []int{1024, 2048, 4096} {
		b.Run(fmt.Sprintf("%dx%d", size, size), func(b *testing.B) {
			channels, failure := road.render(size, size)
			if failure != nil {
				b.Fatal(failure.Cause)
			}
			for _, workers := range []int{1, 2, 4} {
				b.Run(fmt.Sprintf("workers=%d", workers), func(b *testing.B) {
					dir := b.TempDir()
					options := generateOptions{
						namePrefix:   "road",
						maps:         []mapKind{mapAlbedo, mapNormal, mapMetallicSmoothness, mapAO},
						pngWorkers:   workers,
						normalFormat: normalFormatOpenGL,
					}
					files := outputFiles(options, dir)
					b.ReportAllocs()
					for b.Loop() {
						if err := writeMaps(channels, options, dir, files); err != nil {
							b.Fatal(err)
						}
					}
				})
			}
		})
	}
}
