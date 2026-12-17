package server

import (
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

func TestDriveNamesAParentRecognizes(t *testing.T) {
	cases := map[[2]string]string{
		{"wwn-0x5000cca271cba677", ""}:      "Drive without a name",
		{"usb-SanDisk_Ultra-0:0", ""}:       "Drive without a name",
		{"1a2b3c4d-5e6f", ""}:               "Drive without a name",
		{"Movies", ""}:                      "Movies",
		{"wwn-0x5000cca271cba677", "Media"}: "Media",
	}
	for in, want := range cases {
		if got := driveName(in[0], in[1]); got != want {
			t.Errorf("driveName(%q, %q) = %q, want %q", in[0], in[1], got, want)
		}
	}
	if got := unescapeMount(`My\040Drive\x21`); got != "My Drive!" {
		t.Fatal(got)
	}
	if got := unescapeMount(`plain`); got != "plain" {
		t.Fatal(got)
	}
}

func TestBrowseCountsVideosInEachFolder(t *testing.T) {
	root := t.TempDir()
	write := func(path string) {
		full := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("Cartoons/one.mp4")
	write("Cartoons/Season 2/two.mkv")
	write("Cartoons/notes.txt")
	write("Empty/readme.txt")
	write(".hidden/three.mp4")
	f := newFactHarness(t)
	t.Setenv("MONTESSORI_MEDIA_DIR", root)
	f.s.EnableDesktop(DesktopOptions{})
	f.h = f.s.Routes()
	type listing struct {
		Path    string
		Folders []struct {
			Name   string
			Videos int
		}
		Videos int
	}
	query := func(path string) string {
		return "/api/media/browse?" + url.Values{"place": {root}, "path": {path}}.Encode()
	}
	f.ok(f.call("GET", query("."), nil, nil), 401, nil)
	var top listing
	f.ok(f.call("GET", query("."), nil, f.admin), 200, &top)
	if len(top.Folders) != 2 || top.Folders[0].Name != "Cartoons" || top.Folders[0].Videos != 2 || top.Folders[1].Videos != 0 || top.Videos != 2 {
		t.Fatalf("%+v", top)
	}
	var inside listing
	f.ok(f.call("GET", query("Cartoons"), nil, f.admin), 200, &inside)
	if len(inside.Folders) != 1 || inside.Folders[0].Videos != 1 || inside.Videos != 2 {
		t.Fatalf("%+v", inside)
	}
	f.ok(f.call("GET", query("../"), nil, f.admin), 400, nil)
	f.ok(f.call("GET", "/api/media/browse?"+url.Values{"place": {t.TempDir()}, "path": {"."}}.Encode(), nil, f.admin), 400, nil)
}
