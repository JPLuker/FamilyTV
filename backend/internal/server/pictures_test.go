package server

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testPNG(t *testing.T, size int, shade uint8) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	for i := range img.Pix {
		img.Pix[i] = shade
	}
	img.Set(0, 0, color.RGBA{255, 0, 0, 255})
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func (f *factHarness) upload(id string, file []byte, fields map[string]string) *httptest.ResponseRecorder {
	var body bytes.Buffer
	m := multipart.NewWriter(&body)
	for k, v := range fields {
		_ = m.WriteField(k, v)
	}
	if file != nil {
		w, _ := m.CreateFormFile("picture", "photo.png")
		_, _ = w.Write(file)
	}
	_ = m.Close()
	r := httptest.NewRequest("PUT", "/api/facts/"+id+"/picture", &body)
	r.Header.Set("Content-Type", m.FormDataContentType())
	r.AddCookie(f.admin)
	w := httptest.NewRecorder()
	f.h.ServeHTTP(w, r)
	return w
}

func TestFactPicturesNeedARealImageAndCredit(t *testing.T) {
	f := newFactHarness(t)
	details := map[string]string{"shows": "Saturn", "credit": "Our family", "license": "own"}
	f.ok(f.upload("starter-001", testPNG(t, 80, 90), details), 503, nil)
	dir := t.TempDir()
	t.Setenv("MONTESSORI_DOWNLOAD_DIR", dir)

	f.ok(f.call("PUT", "/api/facts/starter-001/picture", "x", nil), 401, nil)
	f.ok(f.upload("nope", testPNG(t, 80, 90), details), 404, nil)
	f.ok(f.upload("starter-001", []byte("<svg onload=alert(1)>"), details), 400, nil)
	f.ok(f.upload("starter-001", testPNG(t, 20, 90), details), 400, nil)
	f.ok(f.upload("starter-001", nil, details), 400, nil)
	for _, bad := range []map[string]string{
		{"shows": "", "credit": "Us", "license": "own"},
		{"shows": "Saturn", "credit": "", "license": "own"},
		{"shows": "Saturn", "credit": "Us", "license": "made-by-ai"},
		{"shows": "Saturn", "credit": "Us", "license": "cc-by", "source": "javascript:alert(1)"},
	} {
		f.ok(f.upload("starter-001", testPNG(t, 80, 90), bad), 400, nil)
	}

	var saved struct{ Picture pictureView }
	details["source"] = "https://example.org/saturn"
	f.ok(f.upload("starter-001", testPNG(t, 80, 90), details), 200, &saved)
	if saved.Picture.Shows != "Saturn" || saved.Picture.License != "Our own picture" || saved.Picture.Version == "" {
		t.Fatal(saved.Picture)
	}
	files, _ := os.ReadDir(filepath.Join(dir, "fact-pictures"))
	if len(files) != 1 || !strings.HasSuffix(files[0].Name(), ".png") {
		t.Fatal("picture file", files)
	}
	first := files[0].Name()
	w := f.call("GET", "/api/facts/starter-001/picture", nil, f.admin)
	if w.Code != 200 || w.Header().Get("Content-Type") != "image/png" || w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal(w.Code, w.Header())
	}
	var library struct{ Facts []Fact }
	f.ok(f.call("GET", "/api/facts", nil, f.admin), 200, &library)
	for _, fact := range library.Facts {
		if (fact.ID == "starter-001") != (fact.Picture != nil) {
			t.Fatal("picture on the wrong fact", fact)
		}
	}

	// Changing only the details keeps the file; a new file replaces it.
	details["shows"] = "The planet Saturn"
	details["license"] = "unsplash"
	f.ok(f.upload("starter-001", nil, details), 200, &saved)
	if saved.Picture.Shows != "The planet Saturn" || saved.Picture.License != "Unsplash License" {
		t.Fatal(saved.Picture)
	}
	f.ok(f.upload("starter-001", testPNG(t, 96, 40), details), 200, nil)
	files, _ = os.ReadDir(filepath.Join(dir, "fact-pictures"))
	if len(files) != 1 || files[0].Name() == first {
		t.Fatal("the old file should be replaced", files)
	}

	// A screen sees the picture only for a fact its profile can see.
	var p ChildProfile
	f.ok(f.call("POST", "/api/profiles", map[string]any{"name": "Ava"}, f.admin), 201, &p)
	viewer := f.join(p.ID)
	f.ok(f.call("GET", "/api/watch/facts/starter-001/picture", nil, nil), 404, nil)
	if w := f.call("GET", "/api/watch/facts/starter-001/picture", nil, viewer); w.Code != 200 {
		t.Fatal(w.Code)
	}
	f.ok(f.call("PUT", "/api/facts/starter-001/visibility", map[string]bool{"hidden": true}, f.admin), 200, nil)
	f.ok(f.call("GET", "/api/watch/facts/starter-001/picture", nil, viewer), 404, nil)

	f.ok(f.call("DELETE", "/api/facts/starter-001/picture", nil, f.admin), 200, nil)
	f.ok(f.call("DELETE", "/api/facts/starter-001/picture", nil, f.admin), 404, nil)
	files, _ = os.ReadDir(filepath.Join(dir, "fact-pictures"))
	if len(files) != 0 || len(f.s.data.FactPictures) != 0 {
		t.Fatal("removing a picture should delete its file", files)
	}
}

func TestPictureGamesNeedThreeDifferentPictures(t *testing.T) {
	f := newFactHarness(t)
	t.Setenv("MONTESSORI_DOWNLOAD_DIR", t.TempDir())
	var p ChildProfile
	f.ok(f.call("POST", "/api/profiles", map[string]any{"name": "Ava"}, f.admin), 201, &p)
	f.ok(f.call("PUT", "/api/profiles/"+p.ID, map[string]any{"name": "Ava", "arcade": map[string]any{"enabled": true}}, f.admin), 200, nil)
	session := "/api/profiles/" + p.ID + "/session"
	viewer := f.join(p.ID)
	games := func() []string {
		var status struct{ Games []arcadeFormat }
		f.ok(f.call("GET", session, nil, f.admin), 200, &status)
		ids := []string{}
		for _, g := range status.Games {
			ids = append(ids, g.ID)
		}
		return ids
	}
	if strings.Contains(strings.Join(games(), ","), "picture") {
		t.Fatal("picture games shown with no pictures", games())
	}
	f.ok(f.call("POST", session+"/game", map[string]any{"format": "picture"}, f.admin), 400, nil)

	// Two facts that show the same thing count once.
	for i, shows := range []string{"Saturn", "saturn", "A sunflower", "An octopus"} {
		id := []string{"starter-001", "starter-002", "starter-003", "starter-004"}[i]
		f.ok(f.upload(id, testPNG(t, 80, uint8(40*i)), map[string]string{"shows": shows, "credit": "Our family", "license": "own"}), 200, nil)
	}
	if got := strings.Join(games(), ","); !strings.Contains(got, "picture") || !strings.Contains(got, "memory") {
		t.Fatal("picture games should be ready", got)
	}

	f.ok(f.call("POST", session+"/game", map[string]any{"format": "picture"}, f.admin), 200, nil)
	var round struct{ Questions []arcadeQuestion }
	f.ok(f.call("GET", "/api/watch/arcade/picture", nil, viewer), 200, &round)
	if len(round.Questions) != 3 {
		t.Fatal("one question for each different picture", len(round.Questions))
	}
	for _, q := range round.Questions {
		if q.Picture == "" || len(q.Choices) != 3 || q.Answer < 0 || !strings.Contains(q.Credit, "Our own picture") {
			t.Fatal("bad picture question", q)
		}
		if w := f.call("GET", "/api/watch/"+q.Picture, nil, viewer); w.Code != 200 {
			t.Fatal("the picture should load on the child's screen", q.Picture, w.Code)
		}
	}
	f.ok(f.call("POST", session+"/game", map[string]any{"format": "memory"}, f.admin), 200, nil)
	f.ok(f.call("GET", "/api/watch/arcade/memory", nil, viewer), 200, &round)
	if len(round.Questions) != 3 {
		t.Fatal("memory pairs", len(round.Questions))
	}
	seen := map[string]bool{}
	for _, q := range round.Questions {
		if q.Prompt == "" || q.Picture == "" || seen[strings.ToLower(q.Prompt)] {
			t.Fatal("bad memory pair", q)
		}
		seen[strings.ToLower(q.Prompt)] = true
	}

	// Deleting a fact removes its picture.
	f.s.data.CustomFacts = append(f.s.data.CustomFacts, Fact{ID: "mine", Text: "Octopuses have three hearts.", Subject: "Animals", Source: "NOAA", Custom: true})
	f.ok(f.upload("mine", testPNG(t, 80, 7), map[string]string{"shows": "Octopus heart", "credit": "Us", "license": "own"}), 200, nil)
	f.ok(f.call("DELETE", "/api/facts/mine", nil, f.admin), 200, nil)
	if _, ok := f.s.data.FactPictures["mine"]; ok {
		t.Fatal("the deleted fact's picture stayed")
	}
}
