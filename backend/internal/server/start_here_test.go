package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// With no parent PIN, the parent password starts a session on a linked
// screen, for one video or for a set time.
func TestScreenStartsWithPasswordWhenNoPIN(t *testing.T) {
	s, err := New(filepath.Join(t.TempDir(), "state.json"), false)
	if err != nil {
		t.Fatal(err)
	}
	s.data.Sessions["parent"] = time.Now().Add(time.Hour).Unix()
	parent := &http.Cookie{Name: "montessori_admin", Value: "parent"}
	call := func(method, path, body string, c *http.Cookie, want int) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		if c != nil {
			r.AddCookie(c)
		}
		w := httptest.NewRecorder()
		s.Routes().ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s: %d %s", method, path, w.Code, w.Body.String())
		}
		return w
	}
	var issued struct{ Code string }
	if err := json.Unmarshal(call("POST", "/api/devices", `{"allow_start":true}`, parent, 201).Body.Bytes(), &issued); err != nil {
		t.Fatal(err)
	}
	screen := call("POST", "/api/watch/join", `{"code":"`+issued.Code+`"}`, nil, 200).Result().Cookies()[0]
	s.data.Profiles = []ChildProfile{{ID: "ana", Name: "Ana"}}
	s.data.Account = &account{Salt: "salt", Hash: digest("correct horse", "salt")}

	var status struct {
		AllowStart bool   `json:"allow_start"`
		Credential string `json:"credential"`
	}
	if err := json.Unmarshal(call("GET", "/api/watch/device", "", screen, 200).Body.Bytes(), &status); err != nil {
		t.Fatal(err)
	}
	if !status.AllowStart || status.Credential != "password" {
		t.Fatalf("a linked screen should offer to start with the password: %+v", status)
	}
	const start = "/api/watch/device/start"
	call("POST", start, `{"password":"wrong","profile":"ana","mode":"duration","minutes":30}`, screen, 403)
	call("POST", start, `{"password":"correct horse","profile":"ana","mode":"duration","minutes":2}`, screen, 400)
	call("POST", start, `{"password":"correct horse","profile":"ana","mode":"manual"}`, screen, 400)
	call("POST", start, `{"password":"correct horse","profile":"ana","mode":"duration","minutes":30}`, screen, 201)
	v := s.data.Viewing["ana"]
	left := time.Until(time.UnixMilli(v.Deadline))
	if v.Last || left < 29*time.Minute || left > 31*time.Minute {
		t.Fatalf("expected a 30-minute session: %+v", v)
	}

	// Once a PIN is set, the PIN is what starts it.
	call("DELETE", "/api/profiles/ana/session", "", parent, 200)
	s.data.Account.PINHash = digest("654321", "pin:salt")
	if err := json.Unmarshal(call("GET", "/api/watch/device", "", screen, 200).Body.Bytes(), &status); err != nil || status.Credential != "pin" {
		t.Fatalf("expected the PIN: %+v %v", status, err)
	}
	call("POST", start, `{"password":"correct horse","profile":"ana"}`, screen, 403)
	call("POST", start, `{"pin":"654321","profile":"ana"}`, screen, 201)
	if !s.data.Viewing["ana"].Last {
		t.Fatal("no mode means one video")
	}
}

func TestDownloadProgressLines(t *testing.T) {
	d := &Downloader{}
	job := &downloadJob{Percent: -1}
	if d.progressLine(job, "[download] Destination: x.mp4") {
		t.Fatal("other lines are left for error messages")
	}
	d.progressLine(job, titleMark+"dQw4w9WgXcQ 2 30 Cooking with Julia Child | Mister Rogers' Neighborhood")
	if job.Title != "Cooking with Julia Child | Mister Rogers' Neighborhood" || job.Index != 2 || job.Count != 25 || job.Percent != 0 {
		t.Fatalf("%+v", job)
	}
	d.progressLine(job, "  "+progressMark+"52428800 104857600 NA 42.0")
	if job.Percent != 50 || job.ETA != 42 {
		t.Fatalf("%+v", job)
	}
	d.progressLine(job, progressMark+"1000 NA 4000 NA")
	if job.Percent != 25 || job.ETA != 0 {
		t.Fatalf("estimated size should count: %+v", job)
	}
	d.progressLine(job, progressMark+"1000 NA NA NA")
	if job.Percent != 25 {
		t.Fatalf("unknown size keeps the last value: %+v", job)
	}
	d.progressLine(job, titleMark+"dQw4w9WgXcQ NA NA Single")
	if job.Title != "Single" || job.Percent != 0 {
		t.Fatalf("%+v", job)
	}
}

func TestSubjectGuessFromTitle(t *testing.T) {
	for title, want := range map[string]string{
		"Cooking with Julia Child | Mister Rogers' Neighborhood": "Cooking",
		"Mister Rogers' Neighborhood":                            "Feelings",
		"All About Dinosaurs for Kids":                           "Dinosaurs",
		"Learn Spanish Colors":                                   "Languages",
		"Big Trucks at Work":                                     "Machines",
		"Counting Shapes with Numberblocks":                      "Mathematics",
		"Sesame Street: Learn Kindness":                          "Feelings",
	} {
		if got := suggestCategory(Metadata{Title: title, Category: "Education"}); got != want {
			t.Errorf("%q: got %q, want %q", title, got, want)
		}
	}
	// One word with another meaning isn't enough on its own.
	if got := suggestCategory(Metadata{Title: "How Sesame Street Shapes Generations—Then, Now, and Always", Category: "Education"}); got != "Education" {
		t.Errorf("a lone weak word shouldn't pick a subject, got %q", got)
	}
	if got := suggestCategory(Metadata{Title: "Holiday video", Category: "Education"}); got != "Education" {
		t.Errorf("no match keeps the publisher's category, got %q", got)
	}
}
