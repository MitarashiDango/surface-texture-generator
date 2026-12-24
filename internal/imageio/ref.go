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

type Ref struct {
	Path    string
	Channel Channel
	Invert  bool
}

func ParseRef(object *configjson.Object, baseDir string) Ref {
	channel, _ := object.Enum("channel", string(ChannelLuminance),
		string(ChannelR), string(ChannelG), string(ChannelB), string(ChannelA), string(ChannelLuminance))
	return Ref{
		Path:    ParsePath(object, baseDir),
		Channel: Channel(channel),
		Invert:  object.Bool("invert", false),
	}
}

func ParsePath(object *configjson.Object, baseDir string) string {
	text, ok := object.RequiredString("path")
	if !ok {
		return ""
	}
	if text == "" {
		object.Problem("path", "must not be empty")
		return ""
	}
	path := filepath.FromSlash(text)
	if !filepath.IsAbs(path) {
		path = filepath.Join(baseDir, path)
	}
	return path
}
