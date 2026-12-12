package databaseicons

import (
	"embed"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

//go:embed assets/*.svg
var assets embed.FS

var icons = map[string]*ui.SVG{
	"sqlite":     parse("sqlite"),
	"postgresql": parse("postgresql"),
	"mysql":      parse("mysql"),
	"redis":      parse("redis"),
	"mongodb":    parse("mongodb"),
	"etcd":       parse("etcd"),
}

var colors = map[string]s.Color{
	"sqlite":     s.Hex("#003B57"),
	"postgresql": s.Hex("#4169E1"),
	"mysql":      s.Hex("#4479A1"),
	"redis":      s.Hex("#FF4438"),
	"mongodb":    s.Hex("#00A35C"),
	"etcd":       s.Hex("#419EDA"),
}

func parse(name string) *ui.SVG {
	data, err := assets.ReadFile("assets/" + name + ".svg")
	if err != nil {
		panic(err)
	}
	return ui.MustParseSVG(data)
}

// Icon returns the compact brand mark and its brand color for a database driver.
func Icon(driver string) (*ui.SVG, s.Color, bool) {
	icon, ok := icons[driver]
	return icon, colors[driver], ok
}
