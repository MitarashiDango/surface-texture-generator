package imageio

import (
	"path/filepath"

	"github.com/MitarashiDango/surface-texture-generator/internal/configjson"
)

type Channel string

const (
	ChannelR         Channel = "r"
	ChannelG         Channel = "g"
	ChannelB         Channel = "b"
	ChannelA         Channel = "a"
	ChannelLuminance Channel = "luminance"
)

type File struct {
	Path       string
	ConfigPath string
}

type Ref struct {
	File    File
	Channel Channel
	Invert  bool
}

func ParseRef(object *configjson.Object, baseDir string) Ref {
	channel, _ := object.Enum("channel", string(ChannelLuminance),
		string(ChannelR), string(ChannelG), string(ChannelB), string(ChannelA), string(ChannelLuminance))
	return Ref{
		File:    ParseFile(object, baseDir),
		Channel: Channel(channel),
		Invert:  object.Bool("invert", false),
	}
}

func ParseFile(object *configjson.Object, baseDir string) File {
	text, ok := object.RequiredString("path")
	if !ok {
		return File{}
	}
	if text == "" {
		object.Problem("path", "must not be empty")
		return File{}
	}
	path := filepath.FromSlash(text)
	if !filepath.IsAbs(path) {
		path = filepath.Join(baseDir, path)
	}
	return File{Path: path, ConfigPath: object.Path("path")}
}
