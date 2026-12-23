package mice

import (
	"testing"
	"time"
)

func TestBuilds(t *testing.T) {
	got, err := builds([]byte("zlib 1-4 x86_64-linux-musl m1-cc 90 236080 5\nzlib 1-4 aarch64-linux-musl - - 1 1\n"))
	if err != nil {
		t.Fatal(err)
	}
	b := got["zlib"]
	if len(b) != 2 || b[0].Duration != 90*time.Second || b[0].Builder != "m1-cc" || b[0].Files != 5 {
		t.Fatalf("builds: %+v", b)
	}
	if b[1].Duration != 0 || b[1].Builder != "" {
		t.Fatalf("an untimed build: %+v", b[1])
	}
	if _, err := builds([]byte("short line\n")); err == nil {
		t.Fatal("a short line was taken")
	}
}

func TestTarget(t *testing.T) {
	if label, from := target("x86_64-linux-musl"); label != "x86_64 linux" || from[0] != "x86_64-mice" {
		t.Fatalf("native: %q %v", label, from)
	}
	if label, from := target("aarch64-mice"); label != "aarch64 fat" || from[0] != "all" {
		t.Fatalf("fat: %q %v", label, from)
	}
}
