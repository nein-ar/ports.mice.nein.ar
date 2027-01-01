package mice

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestReleases(t *testing.T) {
	top, dir := t.TempDir(), t.TempDir()
	write := func(path, text string) {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git := func(args ...string) string {
		cmd := exec.Command("git", append([]string{"-C", top, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
		return strings.TrimSpace(string(out))
	}
	write(filepath.Join(top, "ports/base/aruu/ndmake.sh"), "x")
	write(filepath.Join(top, "ports/base/aruu/appma"), "x")
	write(filepath.Join(top, "ports/base/aruu-other/ndmake.sh"), "x")
	write(filepath.Join(top, "kernel/linux/ports/base/aruu/vars"), "x")
	git("init", "-q")
	git("add", "-A")
	git("commit", "-q", "-m", "one")
	commit := git("rev-parse", "HEAD")
	// what the tree has since is not what the release was made of
	write(filepath.Join(top, "ports/base/aruu/later"), "x")
	git("add", "-A")
	git("commit", "-q", "-m", "two")

	for _, tag := range []string{"2026.1.1.9", "2026.1.1.10"} {
		write(filepath.Join(dir, tag, releaseFile), "release "+tag+`
commit = "`+commit+`"
source = "https://h/r/blob/`+commit+`"
download = "https://h/r/releases/download/`+tag+`"
image."a+0.iso" {
	kernel = "linux"
	sha256 = "ab"
	packages."aruu".version = "1-2"
	packages."aruu".archive = "aruu+1-2@x86_64-unknown-freebsd-0123.spc.c99dfs"
	packages."aruu".port = "ports/base/aruu"
	packages."aruu".layer = "kernel/linux/ports/base/aruu"
	packages."aruu".installed = 1
}
`)
	}
	got, err := releases(dir, filepath.Join(top, "ports"))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Tag != "2026.1.1.10" || got[0].URL != "https://h/r/releases/tag/2026.1.1.10" {
		t.Fatalf("releases: %+v", got)
	}
	img := got[0].Images[0]
	if img.Sha256 != "ab" || img.URL != "https://h/r/releases/download/2026.1.1.10/a+0.iso" || len(img.Facts) != 1 {
		t.Fatalf("image: %+v", img)
	}
	p := img.Packages[0]
	if p.Port != "base/aruu" || !p.Installed || p.Version != "1-2" || p.Recipe != "https://h/r/tree/"+commit+"/ports/base/aruu" {
		t.Fatalf("package: %+v", p)
	}
	if p.Target != "x86_64-freebsd-musl" || archiveTarget("f+1@all-01.spc.c99dfs") != "all" ||
		archiveTarget("f+1@x86_64-pc-linux-musl-01.spc.c99dfs") != "x86_64-linux-musl" {
		t.Fatalf("target: %q", p.Target)
	}
	var names []string
	for _, f := range p.Files {
		names = append(names, f.Name)
	}
	if strings.Join(names, " ") != "kernel/linux/ports/base/aruu/vars appma ndmake.sh" {
		t.Fatalf("files: %v", names)
	}
}
