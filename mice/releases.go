package mice

import (
	"cmp"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/nein-ar/portsMaster/core/model"
)

// the file scripts/release.sh of MICE publishes with its images, and its kind
const (
	releaseFile = "PACKAGES"
	releaseKind = "release"
	portsDir    = "ports/"
)

// archiveTarget names what NAME+VERSION@TRIPLE-HASH was built for, as the matrix does. the triple of an archive has
// a vendor and no version of its system, and the libc is musl everywhere
func archiveTarget(archive string) string {
	_, rest, ok := strings.Cut(archive, "@")
	hash := strings.LastIndexByte(rest, '-')
	if !ok || hash < 0 {
		return ""
	}
	f := strings.Split(rest[:hash], "-")
	if len(f) < 3 {
		return rest[:hash]
	}
	return f[0] + "-" + f[2] + "-musl"
}

// releases reads DIR/TAG/PACKAGES for every release, newest first. the files of
// each recipe are those the commit of the release had, which the checkout the
// ports are read from knows
func releases(dir, ports string) ([]*model.Release, error) {
	found, err := filepath.Glob(filepath.Join(dir, "*", releaseFile))
	if err != nil {
		return nil, err
	}
	out := make([]*model.Release, 0, len(found))
	trees := map[string][]string{}
	for _, file := range found {
		r, err := release(file, ports, trees)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		out = append(out, r)
	}
	slices.SortFunc(out, func(a, b *model.Release) int { return compareTags(b.Tag, a.Tag) })
	return out, nil
}

// compareTags orders dates with a number after them, 2026.12.27.10 after .9
func compareTags(a, b string) int {
	x, y := strings.Split(a, "."), strings.Split(b, ".")
	for i := range min(len(x), len(y)) {
		n, err := strconv.Atoi(x[i])
		m, err2 := strconv.Atoi(y[i])
		order := cmp.Compare(n, m)
		if err != nil || err2 != nil {
			order = cmp.Compare(x[i], y[i])
		}
		if order != 0 {
			return order
		}
	}
	return cmp.Compare(len(x), len(y))
}

// tree lists the files the commit had, asked for once a commit
func tree(ports, commit string, trees map[string][]string) ([]string, error) {
	if files, ok := trees[commit]; ok {
		return files, nil
	}
	list, err := exec.Command("git", "-C", ports, "ls-tree", "-r", "--full-tree", "--", commit).Output()
	if err != nil {
		return nil, fmt.Errorf("git ls-tree %s: %w", commit, err)
	}
	var files []string
	for line := range strings.Lines(string(list)) {
		// mode, type and hash, a tab, the path. a submodule is not a file
		meta, path, ok := strings.Cut(strings.TrimSuffix(line, "\n"), "\t")
		if ok && strings.Contains(meta, " blob ") {
			files = append(files, path)
		}
	}
	trees[commit] = files
	return files, nil
}

func release(file, ports string, trees map[string][]string) (*model.Release, error) {
	text, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	statements, err := parseDecl(string(text), releaseKind)
	if err != nil {
		return nil, err
	}

	r := &model.Release{Tag: filepath.Base(filepath.Dir(file))}
	var source, download string
	images := map[string]*model.Image{}
	// where each package of an image is in its list, and the layer it has
	at := map[[2]string]int{}
	layers := map[[2]string]string{}
	for _, s := range statements {
		switch {
		case len(s.path) == 1 && s.path[0] == "commit":
			r.Commit = s.value
		case len(s.path) == 1 && s.path[0] == "source":
			source = s.value
		case len(s.path) == 1 && s.path[0] == "download":
			download = s.value
		case len(s.path) >= 3 && s.path[0] == "image":
			img := images[s.path[1]]
			if img == nil {
				img = &model.Image{Name: s.path[1]}
				images[img.Name] = img
				r.Images = append(r.Images, img)
			}
			if len(s.path) == 3 && s.path[2] == "sha256" {
				img.Sha256 = s.value
			} else if len(s.path) == 3 {
				img.Facts = append(img.Facts, model.Fact{Name: s.path[2], Value: s.value})
			} else if len(s.path) == 5 && s.path[2] == "packages" {
				key := [2]string{img.Name, s.path[3]}
				i, ok := at[key]
				if !ok {
					i = len(img.Packages)
					at[key] = i
					img.Packages = append(img.Packages, model.Shipped{Name: s.path[3]})
				}
				p := &img.Packages[i]
				switch s.path[4] {
				case "version":
					p.Version = s.value
				case "archive":
					p.Archive, p.Target = s.value, archiveTarget(s.value)
				case "port":
					p.Port = s.value
				case "layer":
					layers[key] = s.value
				case "installed":
					p.Installed = true
				}
			}
		}
	}
	if r.Commit == "" || source == "" || download == "" || len(r.Images) == 0 {
		return nil, fmt.Errorf("no commit, source, download or image")
	}
	r.URL = strings.Replace(download, "/releases/download/", "/releases/tag/", 1)

	files, err := tree(ports, r.Commit, trees)
	if err != nil {
		return nil, err
	}
	folders := strings.Replace(source, "/blob/", "/tree/", 1)
	for _, img := range r.Images {
		img.URL = download + "/" + img.Name
		for i := range img.Packages {
			p := &img.Packages[i]
			folder, layer := p.Port, layers[[2]string{img.Name, p.Name}]
			p.Recipe = folders + "/" + folder
			p.Port = strings.TrimPrefix(folder, portsDir)
			for _, f := range files {
				// a file of the layer is named from the top, to tell it from the port it changes
				if name, ok := strings.CutPrefix(f, folder+"/"); ok {
					p.Files = append(p.Files, model.Source{Name: name, URL: source + "/" + f})
				} else if layer != "" && strings.HasPrefix(f, layer+"/") {
					p.Files = append(p.Files, model.Source{Name: f, URL: source + "/" + f})
				}
			}
		}
	}
	return r, nil
}
