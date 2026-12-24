package main

import (
	"os"

	"github.com/MitarashiDango/surface-texture-generator/internal/roadcli"
)

// version - ソフトウェアのバージョン。リリース時にリンカーの -X オプションでバージョン番号に置き換える。
var version = "dev"

func main() {
	os.Exit(roadcli.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, version))
}
