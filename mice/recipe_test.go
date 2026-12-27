package mice

import (
	"testing"

	"github.com/nein-ar/portsMaster/core/model"
)

func TestRead(t *testing.T) {
	p := &model.Port{Name: "mesa", Category: "graphic", Files: []model.File{
		{Name: "appma", Content: []byte(`appma 1
id = mesa
comment = "statically \"linked\"" # a comment
license = MIT
upstream = "https://x.org/v${VERSION}/m-$VERSION-${VERSION//./_}-${UNSET}.tar.xz"
deps {
    link {
        llvm = library
        libudev-zero = library
        libudev-zero.use = gl
    }
}
provides.gl = "/lib/libGL.a"
wayland.old = -
`)},
		{Name: "ndmake.sh", Content: []byte("#!/bin/sh\nNAME=mesa\nVERSION=26.1\nRELEASE=3\nSOURCE=\"\n  https://x.org/$NAME-${VERSION}.tar.xz::m.tar.xz\n  files/a\n\"\nbuild() {\n\tVERSION=2\n}\n")},
		{Name: "use/gl/vars", Content: []byte("x")},
	}}
	if err := (reader{}).Read(p); err != nil {
		t.Fatal(err)
	}
	if p.Version != "26.1" || p.Release != "3" || p.Summary != `statically "linked"` || p.Title != "" {
		t.Fatalf("port: %+v", p)
	}
	if p.Homepage != "https://x.org/v26.1/m-26.1-26_1-${UNSET}.tar.xz" {
		t.Fatalf("upstream: %s", p.Homepage)
	}
	want := []model.Dependency{{Name: "llvm", Kind: model.DepLink, What: "library"}, {Name: "libudev-zero", Kind: model.DepLink, What: "library", Use: "gl"}}
	if len(p.Deps) != 2 || p.Deps[0] != want[0] || p.Deps[1] != want[1] {
		t.Fatalf("deps: %+v", p.Deps)
	}
	facts := map[string]string{}
	for _, f := range p.Facts {
		facts[f.Name] = f.Value
	}
	if facts["source"] != "https://x.org/mesa-26.1.tar.xz" || facts["use flags"] != "gl" || len(p.Provides) != 1 {
		t.Fatalf("facts: %v %v", facts, p.Provides)
	}
	for _, bad := range []string{"deps 1", "appma 1\na {", "appma 1\n}", "appma 1\na b"} {
		if _, err := parseDecl(bad, "appma"); err == nil {
			t.Errorf("%q was read", bad)
		}
	}
}
