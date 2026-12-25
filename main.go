// ports.mice.nein.ar builds the site of the MICE ports tree
package main

import (
	"github.com/nein-ar/ports.mice.nein.ar/mice"
	"github.com/nein-ar/portsMaster/core"
)

func main() {
	core.Main(mice.Distro())
}
