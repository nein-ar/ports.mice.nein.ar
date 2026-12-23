// ports.mice.nein.ar builds the site of the MICE ports tree
package main

import (
	"embed"
	"io/fs"
	"log"

	"github.com/nein-ar/ports.mice.nein.ar/mice"
	"github.com/nein-ar/portsMaster/core"
)

//go:embed all:theme
var files embed.FS

func main() {
	theme, err := fs.Sub(files, "theme")
	if err != nil {
		log.Fatal(err)
	}
	core.Main(mice.Distro(theme))
}
