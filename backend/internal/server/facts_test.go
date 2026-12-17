package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

type factHarness struct {
	t     *testing.T
	s     *Server
	h     http.Handler
	admin *http.Cookie
}

func newFactHarness(t *testing.T) *factHarness {
	root := t.TempDir()
	t.Setenv("MONTESSORI_MEDIA_DIR", root)
	if err := os.WriteFile(filepath.Join(root, "one.mp4"), []byte("media"), 0600); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Join(root, "one.mp4"))
	if err != nil {
		t.Fatal(err)
	}
	s, err := New(filepath.Join(t.TempDir(), "state.json"), false)
	if err != nil {
		t.Fatal(err)
	}
	s.data.Sessions["admin"] = time.Now().Add(time.Hour).Unix()
	base := Media{Path: "one.mp4", Duration: 60, Size: info.Size(), Modified: info.ModTime().UnixNano()}
	space, plants, other := base, base, base
	space.ID, space.Title, space.Review = "space", "Planets", Review{Profiles: []string{"class"}, Subject: "Space"}
	plants.ID, plants.Title, plants.Review = "plants", "Seeds", Review{Profiles: []string{"class"}, Subject: "Plants"}
	other.ID, other.Title, other.Review = "other", "Not approved", Review{Subject: "Space"}
	s.data.Media = []Media{space, plants, other}
	return &factHarness{t, s, s.Routes(), &http.Cookie{Name: "montessori_admin", Value: "admin"}}
}
func (f *factHarness) call(method, path string, body any, c *http.Cookie) *httptest.ResponseRecorder {
	var b []byte
	if text, ok := body.(string); ok {
		b = []byte(text)
	} else if body != nil {
		var err error
		if b, err = json.Marshal(body); err != nil {
			f.t.Fatal(err)
		}
	}
	r := httptest.NewRequest(method, path, bytes.NewReader(b))
	if c != nil {
		r.AddCookie(c)
	}
	w := httptest.NewRecorder()
	f.h.ServeHTTP(w, r)
	return w
}
func (f *factHarness) ok(w *httptest.ResponseRecorder, code int, into any) {
	f.t.Helper()
	if w.Code != code {
		f.t.Fatal(w.Code, w.Body.String())
	}
	if into != nil {
		if err := json.Unmarshal(w.Body.Bytes(), into); err != nil {
			f.t.Fatal(err)
		}
	}
}
func (f *factHarness) join(profile string) *http.Cookie {
	var started struct{ Code string }
	f.ok(f.call("POST", "/api/profiles/"+profile+"/session", map[string]string{"mode": "manual"}, f.admin), 201, &started)
	w := f.call("POST", "/api/watch/join", map[string]string{"code": started.Code}, nil)
	f.ok(w, 200, nil)
	for _, c := range w.Result().Cookies() {
		if c.Name == "montessori_viewer" {
			return c
		}
	}
	f.t.Fatal("no viewer cookie")
	return nil
}

func TestFactLibraryParentOnlyAndValidation(t *testing.T) {
	f := newFactHarness(t)
	if f.call("GET", "/api/facts", nil, nil).Code != 401 || f.call("POST", "/api/facts/import", "[]", nil).Code != 401 {
		t.Fatal("fact library is open to anonymous callers")
	}
	var list struct {
		Facts    []parentFact
		Subjects []string
	}
	f.ok(f.call("GET", "/api/facts", nil, f.admin), 200, &list)
	subjects := map[string]bool{}
	for _, fact := range starterFacts {
		subjects[strings.ToLower(fact.Subject)] = true
	}
	if len(list.Facts) != len(starterFacts) || len(list.Subjects) != len(subjects) {
		t.Fatal(len(list.Facts), list.Subjects)
	}
	for _, bad := range []map[string]any{
		{"text": "", "subject": "Space", "source": "NASA", "grade_max": 12},
		{"text": "Fine", "subject": "", "source": "NASA", "grade_max": 12},
		{"text": "Fine", "subject": "Space", "source": "", "grade_max": 12},
		{"text": "Fine", "subject": "Space", "source": "NASA", "grade_min": 5, "grade_max": 2},
		{"text": "Fine", "subject": "Space", "source": "NASA", "grade_max": 12, "url": "javascript:alert(1)"},
		{"text": strings.Repeat("a", 281), "subject": "Space", "source": "NASA", "grade_max": 12},
	} {
		if w := f.call("POST", "/api/facts", bad, f.admin); w.Code != 400 {
			t.Fatal(bad, w.Code)
		}
	}
	var fact Fact
	f.ok(f.call("POST", "/api/facts", map[string]any{"text": "Oceans cover most of Earth.", "subject": "Oceans", "source": "NOAA", "grade_min": 2, "grade_max": 5, "url": "https://oceanservice.noaa.gov/"}, f.admin), 201, &fact)
	if !fact.Custom || fact.ID == "" {
		t.Fatal(fact)
	}
	fact.Text = "Oceans cover about 71 percent of Earth."
	f.ok(f.call("PUT", "/api/facts/"+fact.ID, map[string]any{"text": fact.Text, "subject": "Oceans", "source": "NOAA", "grade_min": 2, "grade_max": 5}, f.admin), 200, nil)
	if w := f.call("PUT", "/api/facts/starter-001", map[string]any{"text": "Changed", "subject": "Space", "source": "NASA", "grade_max": 12}, f.admin); w.Code != 404 {
		t.Fatal("starter facts are editable", w.Code)
	}
	if w := f.call("DELETE", "/api/facts/starter-001", nil, f.admin); w.Code != 404 {
		t.Fatal("starter facts are deletable", w.Code)
	}
	// The new subject is accepted as an ending topic; an unknown one is not.
	f.ok(f.call("POST", "/api/profiles", map[string]any{"name": "Ava", "ending_topic": "Oceans"}, f.admin), 201, nil)
	if w := f.call("POST", "/api/profiles", map[string]any{"name": "Ben", "ending_topic": "Volcanoes"}, f.admin); w.Code != 400 {
		t.Fatal(w.Code)
	}
	for _, bad := range []map[string]any{{"name": "C", "kind": "school"}, {"name": "C", "grade": "13"}, {"name": "C", "grade": "01"}} {
		if w := f.call("POST", "/api/profiles", bad, f.admin); w.Code != 400 {
			t.Fatal(bad, w.Code)
		}
	}
	// Persisted across a restart.
	s2, err := New(f.s.path, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(s2.data.CustomFacts) != 1 || s2.data.CustomFacts[0].Text != fact.Text {
		t.Fatal(s2.data.CustomFacts)
	}
	f.ok(f.call("DELETE", "/api/facts/"+fact.ID, nil, f.admin), 200, nil)
	if len(f.s.data.CustomFacts) != 0 {
		t.Fatal("custom fact not deleted")
	}
}

func TestFactImportExportAndDuplicates(t *testing.T) {
	f := newFactHarness(t)
	file := `{"facts":[
	 {"text":"Mercury has no moons.","subject":"Space","source":"NASA"},
	 {"text":"Volcanoes form where magma reaches the surface.","topic":"Earth","source":"USGS","source_url":"https://www.usgs.gov/","grade_min":3,"grade_max":8,"image_subject":"a volcano"},
	 {"text":"Volcanoes form where magma reaches the surface.","topic":"Earth","source":"USGS"},
	 {"text":"No source here.","subject":"Earth"}
	]}`
	var result struct {
		Added, Duplicates, Rejected int
		Problems                    []struct{ Row int }
	}
	f.ok(f.call("POST", "/api/facts/import", file, f.admin), 200, &result)
	if result.Added != 1 || result.Duplicates != 2 || result.Rejected != 1 || len(result.Problems) != 1 || result.Problems[0].Row != 4 {
		t.Fatal(result)
	}
	if f.call("POST", "/api/facts/import", `{"nope":true}`, f.admin).Code != 400 {
		t.Fatal("accepted a file without facts")
	}
	w := f.call("GET", "/api/facts/export", nil, f.admin)
	f.ok(w, 200, nil)
	if !strings.Contains(w.Body.String(), "Volcanoes form") || strings.Contains(w.Body.String(), "Mercury") || strings.Contains(w.Header().Get("Content-Disposition"), "attachment") == false {
		t.Fatal(w.Body.String())
	}
	// A plain list (the export's facts array) imports too, and reimporting adds nothing.
	var exported struct{ Facts []Fact }
	f.ok(w, 200, &exported)
	plain, _ := json.Marshal(exported.Facts)
	f.ok(f.call("POST", "/api/facts/import", string(plain), f.admin), 200, &result)
	if result.Added != 0 || result.Duplicates != 1 {
		t.Fatal(result)
	}
}

func TestClassroomFactsLessonsAndEnding(t *testing.T) {
	f := newFactHarness(t)
	f.s.data.CustomFacts = []Fact{
		{ID: "fact-high", Text: "Light from the Sun takes about eight minutes to reach Earth.", Subject: "Space", GradeMin: 6, GradeMax: 12, Source: "NASA", Custom: true},
		{ID: "fact-seed", Text: "A seed holds a tiny plant.", Subject: "Plants", GradeMin: 0, GradeMax: 3, Source: "USDA", Custom: true},
	}
	var class ChildProfile
	f.ok(f.call("POST", "/api/profiles", map[string]any{"name": "Room 4", "kind": "classroom", "grade": "2", "subjects": "Space"}, f.admin), 201, &class)
	// Rename the profile id so the fixture approvals apply.
	f.s.data.Profiles[0].ID = "class"
	class.ID = "class"
	var family ChildProfile
	f.ok(f.call("POST", "/api/profiles", map[string]any{"name": "Sam", "ending_topic": "Plants"}, f.admin), 201, &family)

	if w := f.call("POST", "/api/lessons", map[string]any{"profile": family.ID, "title": "Not a class", "steps": []LessonStep{{"fact", "starter-001"}}}, f.admin); w.Code != 400 {
		t.Fatal("lesson accepted for a family profile", w.Code)
	}
	if w := f.call("POST", "/api/lessons", map[string]any{"profile": "class", "title": "Missing", "steps": []LessonStep{{"video", "nope"}}}, f.admin); w.Code != 400 {
		t.Fatal("lesson accepted a missing video", w.Code)
	}
	if f.call("POST", "/api/lessons", map[string]any{"profile": "class", "title": "x", "steps": []LessonStep{{"fact", "starter-001"}}}, nil).Code != 401 {
		t.Fatal("anonymous lesson")
	}
	var lesson Lesson
	steps := []LessonStep{{"fact", "starter-001"}, {"video", "space"}, {"video", "other"}, {"fact", "fact-seed"}}
	f.ok(f.call("POST", "/api/lessons", map[string]any{"profile": "class", "title": "The Sun", "steps": steps}, f.admin), 201, &lesson)
	f.ok(f.call("PUT", "/api/facts/fact-seed/visibility", map[string]bool{"hidden": true}, f.admin), 200, nil)

	viewer := f.join("class")
	var catalog struct {
		Kind        string
		Items       []WatchItem
		Facts       []Fact
		EndingFacts []Fact `json:"ending_facts"`
		Lessons     []childLesson
	}
	f.ok(f.call("GET", "/api/watch", nil, viewer), 200, &catalog)
	if catalog.Kind != "classroom" || len(catalog.Items) != 1 || catalog.Items[0].ID != "space" {
		t.Fatal("classroom videos not narrowed to Space", catalog.Items)
	}
	for _, fact := range catalog.Facts {
		if fact.Subject != "Space" || fact.ID == "fact-high" {
			t.Fatal("fact outside grade or subject", fact)
		}
	}
	if want := countFacts("Space", 2); len(catalog.Facts) != want {
		t.Fatal(len(catalog.Facts), want)
	}
	if len(catalog.Lessons) != 1 || len(catalog.Lessons[0].Steps) != 2 || catalog.Lessons[0].Steps[0].Fact.ID != "starter-001" || catalog.Lessons[0].Steps[1].Video.ID != "space" {
		t.Fatal("lesson should drop the unapproved video and the hidden fact", catalog.Lessons)
	}
	// Playing a lesson video still goes through the normal approval check.
	if w := f.call("POST", "/api/watch/play", map[string]string{"id": "other"}, viewer); w.Code < 400 {
		t.Fatal("unapproved lesson video played", w.Code)
	}

	familyViewer := f.join(family.ID)
	f.ok(f.call("GET", "/api/watch", nil, familyViewer), 200, &catalog)
	if catalog.Kind != "" || len(catalog.Facts) != 0 || len(catalog.Lessons) != 0 {
		t.Fatal("family profile received classroom data")
	}
	for _, fact := range catalog.EndingFacts {
		if fact.Subject != "Plants" || fact.ID == "fact-seed" {
			t.Fatal("ending fact outside the topic or hidden", fact)
		}
	}
	if len(catalog.EndingFacts) == 0 {
		t.Fatal("no ending facts")
	}

	// Deleting the classroom profile removes its lessons.
	f.ok(f.call("DELETE", "/api/profiles/class", nil, f.admin), 200, nil)
	if len(f.s.data.Lessons) != 0 {
		t.Fatal("lessons outlived their profile")
	}
}

func TestQuietEndingSendsNoFacts(t *testing.T) {
	f := newFactHarness(t)
	var p ChildProfile
	f.ok(f.call("POST", "/api/profiles", map[string]any{"name": "Quiet", "quiet_ending": true}, f.admin), 201, &p)
	var catalog struct {
		EndingFacts []Fact `json:"ending_facts"`
	}
	f.ok(f.call("GET", "/api/watch", nil, f.join(p.ID)), 200, &catalog)
	if len(catalog.EndingFacts) != 0 {
		t.Fatal(catalog.EndingFacts)
	}
}

func TestStarterFactsAreValid(t *testing.T) {
	seen := map[string]bool{}
	for _, fact := range starterFacts {
		if _, problem := cleanFact(fact); problem != "" || seen[fact.ID] || !strings.HasPrefix(fact.URL, "https://") {
			t.Fatal(fact, problem)
		}
		seen[fact.ID] = true
	}
}

// countFacts counts the built-in facts a profile in this grade sees for a subject.
func countFacts(subject string, grade int) int {
	n := 0
	for _, f := range starterFacts {
		if f.Subject == subject && f.GradeMin <= grade && grade <= f.GradeMax {
			n++
		}
	}
	return n
}

func TestLibraryFactsShipWithStarters(t *testing.T) {
	var library []Fact
	if err := json.Unmarshal(libraryFactsJSON, &library); err != nil {
		t.Fatal(err)
	}
	if len(library) < 1000 || len(starterFacts) != 40+len(library) {
		t.Fatal(len(library), len(starterFacts))
	}
	texts := map[string]bool{}
	for _, f := range starterFacts {
		key := strings.ToLower(f.Text)
		if texts[key] {
			t.Fatal("repeated fact", f.Text)
		}
		texts[key] = true
	}
	for _, f := range library {
		if !strings.HasPrefix(f.ID, "ff-") || f.Quiz != nil || f.Custom {
			t.Fatal("library fact looks wrong", f)
		}
	}
	// Starter facts keep their game questions.
	if i := slices.IndexFunc(starterFacts, func(f Fact) bool { return f.ID == "starter-001" }); i < 0 || starterFacts[i].Quiz == nil {
		t.Fatal("starter-001 lost its quiz")
	}
}

func TestSampleFactsTakesTurnsBetweenSubjects(t *testing.T) {
	facts := []Fact{}
	for i := range 500 {
		facts = append(facts, Fact{ID: "geo-" + strconv.Itoa(i), Subject: "Geography"})
	}
	for i := range 5 {
		facts = append(facts, Fact{ID: "space-" + strconv.Itoa(i), Subject: "Space"})
	}
	for range 20 {
		picked := sampleFacts(facts, 20)
		space, seen := 0, map[string]bool{}
		for _, f := range picked {
			if seen[f.ID] {
				t.Fatal("fact picked twice", f.ID)
			}
			seen[f.ID] = true
			if f.Subject == "Space" {
				space++
			}
		}
		if len(picked) != 20 || space != 5 {
			t.Fatal(len(picked), space)
		}
	}
}

func TestTurningOffFactsHidesFactsAndGames(t *testing.T) {
	f := newFactHarness(t)
	f.ok(f.call("PUT", "/api/admin/features", map[string]any{"facts": true}, f.admin), 409, nil)
	f.s.data.Account = &account{}
	var p ChildProfile
	on := map[string]any{"name": "Ava", "grade": "2", "arcade": map[string]any{"enabled": true}}
	f.ok(f.call("POST", "/api/profiles", on, f.admin), 201, &p)
	viewer := f.join(p.ID)
	var catalog struct {
		EndingFacts []Fact `json:"ending_facts"`
		Arcade      *struct{ Formats []arcadeFormat }
	}
	f.ok(f.call("GET", "/api/watch", nil, viewer), 200, &catalog)
	if len(catalog.EndingFacts) == 0 || catalog.Arcade == nil || len(catalog.Arcade.Formats) == 0 {
		t.Fatal("facts and games should show while they're on", catalog)
	}
	f.ok(f.call("PUT", "/api/admin/features", map[string]any{"facts": true, "games": false}, f.admin), 200, nil)
	catalog.Arcade = nil
	f.ok(f.call("GET", "/api/watch", nil, viewer), 200, &catalog)
	if len(catalog.EndingFacts) == 0 || catalog.Arcade != nil && len(catalog.Arcade.Formats) > 0 {
		t.Fatal("games off should leave facts and hide games", catalog)
	}
	f.ok(f.call("POST", "/api/profiles/"+p.ID+"/session/game", map[string]any{"format": "quiz"}, f.admin), 400, nil)
	f.ok(f.call("PUT", "/api/admin/features", map[string]any{"games": true}, f.admin), 200, nil)
	catalog.EndingFacts, catalog.Arcade = nil, nil
	f.ok(f.call("GET", "/api/watch", nil, viewer), 200, &catalog)
	if len(catalog.EndingFacts) != 0 || catalog.Arcade != nil && len(catalog.Arcade.Formats) > 0 {
		t.Fatal("facts off should hide facts and the games built on them", catalog)
	}
}
