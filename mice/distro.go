package mice

import (
	"io/fs"
	"strings"

	"github.com/nein-ar/portsMaster/core"
	"github.com/nein-ar/portsMaster/core/config"
)

const themeName = "mice"

// Distro describes MICE. The program carries its look.
func Distro(theme fs.FS) *core.Distro {
	return &core.Distro{
		Reader: reader{},
		Builds: builds,
		// dtr times only the builds that went well
		SuccessOnly: true,
		Target:      target,
		Themes:      map[string]fs.FS{themeName: theme},
		Defaults: func(c *config.Config) {
			c.Theme = themeName
		},
	}
}

// target names a column of the matrix as docs/TARGETS.txt of MICE has it. a fat
// archive, the triple of the machine and the word mice, holds one static file for
// every kernel, and a root takes its own build first, then that, then one for all
func target(name string) (string, []string) {
	arch, system, _ := strings.Cut(name, "-")
	if system == "mice" {
		return arch + " fat", []string{"all"}
	}
	// the libc is musl everywhere and says nothing
	return arch + " " + strings.TrimSuffix(system, "-musl"), []string{arch + "-mice", "all"}
}
