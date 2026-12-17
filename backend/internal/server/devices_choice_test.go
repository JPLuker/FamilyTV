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

func TestScreenCanStartAnyChildWithPIN(t *testing.T) {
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
	if err := json.Unmarshal(call("POST", "/api/devices", "", parent, 201).Body.Bytes(), &issued); err != nil {
		t.Fatal(err)
	}
	screen := call("POST", "/api/watch/join", `{"code":"`+issued.Code+`"}`, nil, 200).Result().Cookies()[0]
	s.data.Profiles = []ChildProfile{{ID: "ana", Name: "Ana"}, {ID: "ben", Name: "Ben"}}
	s.data.Account = &account{Salt: "test", PINHash: digest("654321", "pin:test")}
	var list struct{ Devices []struct{ ID string } }
	if err := json.Unmarshal(call("GET", "/api/devices", "", parent, 200).Body.Bytes(), &list); err != nil || len(list.Devices) != 1 {
		t.Fatal("expected one device", err)
	}
	call("PATCH", "/api/devices", `{"device":"`+list.Devices[0].ID+`","profile":"ana","allow_start":true}`, parent, 200)

	var status struct {
		Screen     string
		Profile    string
		AllowStart bool `json:"allow_start"`
		Profiles   []struct{ ID, Name string }
	}
	if err := json.Unmarshal(call("GET", "/api/watch/device", "", screen, 200).Body.Bytes(), &status); err != nil {
		t.Fatal(err)
	}
	if !status.AllowStart || status.Profile != "ana" || len(status.Profiles) != 2 {
		t.Fatalf("screen should offer both children: %+v", status)
	}
	// Without the PIN nothing changes; with it, Ben can watch here.
	call("POST", "/api/watch/device/start", `{"pin":"000000","profile":"ben"}`, screen, 403)
	if got, _ := s.findScreen(secretHash(screen.Value)); got.Profile != "ana" {
		t.Fatal("a wrong PIN must not move the screen")
	}
	call("POST", "/api/watch/device/start", `{"pin":"654321","profile":"nobody"}`, screen, 400)
	call("POST", "/api/watch/device/start", `{"pin":"654321","profile":"ben"}`, screen, 201)
	if got, _ := s.findScreen(secretHash(screen.Value)); got.Profile != "ben" {
		t.Fatal("the screen should now show Ben")
	}
	if !s.data.Viewing["ben"].Last || active(s.data.Viewing["ana"], time.Now()) {
		t.Fatal("expected a one-video session for Ben only")
	}
	// The choice survives a restart.
	if s, err = New(s.path, false); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.findScreen(secretHash(screen.Value)); got.Profile != "ben" {
		t.Fatal("screen choice was not saved")
	}
}
