package preset

import "embed"

//go:embed data/*.json
var data embed.FS

var names = []string{
	"mountain-no-overtaking",
	"mountain-passing-ok",
	"four-lane-double-yellow",
	"narrow-15-lane",
	"single-lane",
	"no-lane-markings",
	"mountain-no-overtaking-varied",
	"mountain-no-overtaking-stones",
	"mountain-no-overtaking-tire-tracks",
	"mountain-no-overtaking-puddles",
	"mountain-no-overtaking-peeling",
	"mountain-no-overtaking-cracks",
	"mountain-no-overtaking-speck-hue",
}

func Names() []string {
	return append([]string(nil), names...)
}

func Get(name string) ([]byte, bool) {
	for _, known := range names {
		if known == name {
			content, err := data.ReadFile("data/" + name + ".json")
			if err != nil {
				panic(err)
			}
			return content, true
		}
	}
	return nil, false
}
