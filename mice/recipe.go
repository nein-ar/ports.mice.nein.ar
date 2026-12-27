// Package mice reads the ports of MICE: ndmake.sh and the appma manifest
package mice

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/nein-ar/portsMaster/core/model"
	"github.com/nein-ar/portsMaster/core/scan"
)

const (
	recipeFile = "ndmake.sh"
	manifest   = "appma"
	// ports no longer built are kept here
	archived = "old"
	// the sources of some ports are submodules, not part of the recipe
	sources = "src"
	useDir  = "use"
)

// subdirectories whose files belong to the recipe
var recipeDirs = []string{"patches", "files", useDir}

type reader struct{}

func (reader) Skip(rel string) bool {
	parts := strings.Split(rel, "/")
	return rel == archived || (len(parts) == 3 && parts[2] == sources)
}

func (reader) Lists(dir string) bool {
	top, _, _ := strings.Cut(dir, "/")
	return slices.Contains(recipeDirs, top)
}

func (reader) Read(p *model.Port) error {
	recipe, decl := scan.Content(p, recipeFile), scan.Content(p, manifest)
	if recipe == nil && decl == nil {
		return scan.ErrNotPort
	}
	vars := shellVars(string(recipe))
	p.Version = vars["VERSION"]
	p.Release = vars["RELEASE"]
	p.RecipeLines = scan.Lines(p, recipeFile)

	if decl != nil {
		statements, err := parseDecl(string(decl), manifest)
		if err != nil {
			return fmt.Errorf("%s: %w", manifest, err)
		}
		// a manifest names the variables of its recipe, in upstream above all
		for i := range statements {
			statements[i].value = expand(statements[i].value, vars)
		}
		describe(p, statements)
	}

	fact := func(name, value string) {
		if value != "" {
			p.Facts = append(p.Facts, model.Fact{Name: name, Value: value})
		}
	}
	fact("build style", vars["BUILD_STYLE"])
	fact("kernel specific", vars["KERNEL_SPECIFIC"])
	fact("use flags", strings.Join(flags(p.Files), ", "))
	fact("source", strings.Join(remote(vars["SOURCE"]), " "))
	return nil
}

// describe takes what the manifest says
func describe(p *model.Port, statements []statement) {
	// a dependency is said by its name, and more by name.something
	deps := make(map[string]int)
	for _, s := range statements {
		switch {
		case len(s.path) == 1:
			switch s.path[0] {
			case "name":
				if s.value != p.Name {
					p.Title = s.value
				}
			case "comment":
				p.Summary = s.value
			case "license":
				p.License = s.value
			case "upstream":
				p.Homepage = s.value
			case "maintainer":
				p.Maintainer = s.value
			}
		case s.path[0] == "provides" && len(s.path) == 2:
			p.Provides = append(p.Provides, s.path[1])
		case s.path[0] == "deps" && len(s.path) >= 3:
			kind, name := model.DepKind(s.path[1]), s.path[2]
			key := s.path[1] + "." + name
			i, ok := deps[key]
			if !ok {
				i = len(p.Deps)
				deps[key] = i
				p.Deps = append(p.Deps, model.Dependency{Name: name, Kind: kind})
			}
			if len(s.path) == 3 {
				p.Deps[i].What = s.value
			} else if s.path[3] == useDir {
				p.Deps[i].Use = s.value
			}
		}
	}
}

var assignment = regexp.MustCompile(`^([A-Z_]+)=(.*)$`)

// shellVars reads the plain assignments at the top level of a recipe, which is
// all a listing needs: the recipe is never run
func shellVars(text string) map[string]string {
	vars := make(map[string]string)
	lines := strings.Split(text, "\n")
	for i := 0; i < len(lines); i++ {
		m := assignment.FindStringSubmatch(lines[i])
		if m == nil {
			continue
		}
		name, value := m[1], strings.TrimSpace(m[2])
		if quote := value[:min(1, len(value))]; quote == `"` || quote == `'` {
			value = value[1:]
			for !strings.Contains(value, quote) && i+1 < len(lines) {
				i++
				value += "\n" + lines[i]
			}
			value, _, _ = strings.Cut(value, quote)
		} else {
			value, _, _ = strings.Cut(value, " #")
		}
		vars[name] = expand(strings.TrimSpace(value), vars)
	}
	return vars
}

// $NAME, ${NAME} and ${NAME/a/b} or ${NAME//a/b} with a and b as written
var reference = regexp.MustCompile(`\$(?:([A-Z_]+)|\{([A-Z_]+)(?:(//?)([^/}]*)/([^}]*))?\})`)

// expand puts in the variables already set and leaves the others as written
func expand(value string, vars map[string]string) string {
	return reference.ReplaceAllStringFunc(value, func(ref string) string {
		m := reference.FindStringSubmatch(ref)
		v, ok := vars[m[1]+m[2]]
		switch {
		case !ok:
			return ref
		case m[3] == "//":
			return strings.ReplaceAll(v, m[4], m[5])
		case m[3] == "/":
			return strings.Replace(v, m[4], m[5], 1)
		}
		return v
	})
}

// remote are the sources fetched from elsewhere
func remote(source string) []string {
	var out []string
	for _, entry := range strings.Fields(source) {
		entry, _, _ = strings.Cut(entry, "::")
		if strings.HasPrefix(entry, "https://") || strings.HasPrefix(entry, "http://") {
			out = append(out, entry)
		}
	}
	return out
}

// flags are the use flags of a port, one directory each
func flags(files []model.File) []string {
	var out []string
	for _, f := range files {
		rest, ok := strings.CutPrefix(f.Name, useDir+"/")
		if !ok {
			continue
		}
		if flag := path.Dir(rest); flag != "." && !slices.Contains(out, flag) {
			out = append(out, flag)
		}
	}
	return out
}
