package server

import (
	_ "embed"
	"encoding/json"
	"io"
	"maps"
	"math/rand"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

// Fact is one short, sourced statement. Starter facts ship with Montessori;
// parents add their own or import a library file. Children never edit facts.
type Fact struct {
	ID       string       `json:"id"`
	Text     string       `json:"text"`
	Subject  string       `json:"subject"`
	GradeMin int          `json:"grade_min"`
	GradeMax int          `json:"grade_max"`
	Source   string       `json:"source"`
	URL      string       `json:"url,omitempty"`
	Custom   bool         `json:"custom,omitempty"`
	Quiz     *Quiz        `json:"quiz,omitempty"`
	Picture  *pictureView `json:"picture,omitempty"`
}

// Quiz holds a fact's prepared game content. Answer comes from the fact itself;
// Wrong lists plainly wrong choices; False is a false version for True or false.
type Quiz struct {
	Question string   `json:"question,omitempty"`
	Answer   string   `json:"answer,omitempty"`
	Wrong    []string `json:"wrong,omitempty"`
	False    string   `json:"false,omitempty"`
}

// LessonStep points at an approved video or a fact. Video steps still pass the
// normal approval, accessibility and deadline checks when a child plays them.
type LessonStep struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
}
type Lesson struct {
	ID      string       `json:"id"`
	Profile string       `json:"profile"`
	Title   string       `json:"title"`
	Steps   []LessonStep `json:"steps"`
}

const (
	maxCustomFacts = 10000
	maxLessons     = 100
	maxLessonSteps = 40
	maxChildFacts  = 300
	maxEndingFacts = 60
)

//go:embed facts.json
var starterFactsJSON []byte

//go:embed quiz.json
var starterQuizJSON []byte

// library_facts.json is the checked part of the fun-fact library, written by
// scripts/import-fact-library.py. It ships with Montessori like the starter facts:
// parents can hide these facts but not edit or delete them.
//
//go:embed library_facts.json
var libraryFactsJSON []byte
var starterFacts = func() []Fact {
	var facts, library []Fact
	var quizzes map[string]*Quiz
	if err := json.Unmarshal(starterFactsJSON, &facts); err != nil {
		panic(err)
	}
	if err := json.Unmarshal(libraryFactsJSON, &library); err != nil {
		panic(err)
	}
	if err := json.Unmarshal(starterQuizJSON, &quizzes); err != nil {
		panic(err)
	}
	for i := range facts {
		facts[i].Quiz = quizzes[facts[i].ID]
	}
	return append(facts, library...)
}()

func (s *Server) factLibrary() []Fact {
	return s.pictured(append(slices.Clone(starterFacts), s.data.CustomFacts...))
}
func (s *Server) findFact(id string) (Fact, bool) {
	for _, f := range s.factLibrary() {
		if f.ID == id {
			return f, true
		}
	}
	return Fact{}, false
}
func (s *Server) factSubjects() []string {
	seen := map[string]bool{}
	subjects := []string{}
	for _, f := range s.factLibrary() {
		if key := strings.ToLower(f.Subject); !seen[key] {
			seen[key] = true
			subjects = append(subjects, f.Subject)
		}
	}
	slices.SortFunc(subjects, func(a, b string) int { return strings.Compare(strings.ToLower(a), strings.ToLower(b)) })
	return subjects
}

// gradeNumber maps "K" to 0 and "1".."12" to their numbers. No grade is -1.
// Toddlers ("T"), preschool ("PS") and Pre-K ("PK") get the facts made for
// Kindergarten, the youngest the fact library goes.
func gradeNumber(grade string) (int, bool) {
	switch grade {
	case "":
		return -1, true
	case "K", "PK", "PS", "T":
		return 0, true
	}
	n, err := strconv.Atoi(grade)
	return n, err == nil && n >= 1 && n <= 12 && strconv.Itoa(n) == grade
}
func splitList(value string) []string {
	out := []string{}
	for _, part := range strings.FieldsFunc(value, func(r rune) bool { return r == ',' || r == '\n' }) {
		if part = strings.ToLower(strings.TrimSpace(part)); part != "" {
			out = append(out, part)
		}
	}
	return out
}

// childFacts returns the visible facts that suit a profile's grade. A non-empty
// subject list narrows the result; topic narrows it to one subject.
func (s *Server) childFacts(p ChildProfile, topic string, subjects []string) []Fact {
	grade, _ := gradeNumber(p.Grade)
	hidden := map[string]bool{}
	for _, id := range s.data.HiddenFacts {
		hidden[id] = true
	}
	out := []Fact{}
	for _, f := range s.factLibrary() {
		subject := strings.ToLower(f.Subject)
		if hidden[f.ID] || grade >= 0 && (grade < f.GradeMin || grade > f.GradeMax) {
			continue
		}
		if topic != "" && subject != strings.ToLower(topic) || len(subjects) > 0 && !slices.Contains(subjects, subject) {
			continue
		}
		f.Custom = false
		out = append(out, f)
	}
	return out
}

// sampleFacts picks up to limit facts, taking turns between subjects so a large
// subject (hundreds of country facts) can't crowd out the small ones.
func sampleFacts(facts []Fact, limit int) []Fact {
	if len(facts) <= limit {
		return facts
	}
	groups := map[string][]Fact{}
	order := []string{}
	for _, f := range facts {
		key := strings.ToLower(f.Subject)
		if _, ok := groups[key]; !ok {
			order = append(order, key)
		}
		groups[key] = append(groups[key], f)
	}
	for _, key := range order {
		g := slices.Clone(groups[key])
		rand.Shuffle(len(g), func(i, j int) { g[i], g[j] = g[j], g[i] })
		groups[key] = g
	}
	rand.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
	out := make([]Fact, 0, limit)
	for round := 0; len(out) < limit; round++ {
		for _, key := range order {
			if round < len(groups[key]) && len(out) < limit {
				out = append(out, groups[key][round])
			}
		}
	}
	rand.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	return out
}

func cleanFact(f Fact) (Fact, string) {
	f.Picture = nil // Pictures are uploaded separately, with their own credit.
	f.Text = strings.TrimSpace(f.Text)
	f.Subject = strings.TrimSpace(f.Subject)
	f.Source = strings.TrimSpace(f.Source)
	f.URL = strings.TrimSpace(f.URL)
	switch {
	case f.Text == "" || len([]rune(f.Text)) > 280:
		return f, "Write the fact in 1 to 280 characters."
	case f.Subject == "" || len([]rune(f.Subject)) > 40 || strings.Contains(f.Subject, ","):
		return f, "Give the fact a subject of 1 to 40 characters, without commas."
	case f.GradeMin < 0 || f.GradeMax > 12 || f.GradeMin > f.GradeMax:
		return f, "Grades run from K (0) to 12, lowest first."
	case f.Source == "" || len([]rune(f.Source)) > 120:
		return f, "Name the source in 1 to 120 characters."
	}
	if problem := cleanQuiz(f.Quiz); problem != "" {
		return f, problem
	}
	if f.Quiz != nil && f.Quiz.Question == "" && f.Quiz.False == "" {
		f.Quiz = nil
	}
	if f.URL != "" {
		u, err := url.Parse(f.URL)
		if err != nil || len(f.URL) > 500 || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
			return f, "The source link must be a web address starting with https://."
		}
	}
	return f, ""
}

// cleanQuiz trims a fact's game content in place. A question needs its answer
// and one to three different wrong choices.
func cleanQuiz(q *Quiz) string {
	if q == nil {
		return ""
	}
	q.Question, q.Answer, q.False = strings.TrimSpace(q.Question), strings.TrimSpace(q.Answer), strings.TrimSpace(q.False)
	wrong := []string{}
	for _, w := range q.Wrong {
		if w = strings.TrimSpace(w); w != "" {
			wrong = append(wrong, w)
		}
	}
	q.Wrong = wrong
	seen := map[string]bool{strings.ToLower(q.Answer): true}
	for _, w := range wrong {
		if seen[strings.ToLower(w)] || len([]rune(w)) > 60 {
			return "Make each quiz choice different and up to 60 characters."
		}
		seen[strings.ToLower(w)] = true
	}
	switch {
	case len([]rune(q.Question)) > 160 || len([]rune(q.Answer)) > 60 || len([]rune(q.False)) > 280:
		return "Keep the quiz question to 160 characters, choices to 60 and the false version to 280."
	case q.Question != "" && (q.Answer == "" || len(wrong) == 0 || len(wrong) > 3):
		return "A quiz question needs its answer and one to three wrong choices."
	case q.Question == "" && (q.Answer != "" || len(wrong) > 0):
		return "Write the quiz question for this answer."
	}
	return ""
}

func (s *Server) parentOnly(w http.ResponseWriter, r *http.Request) bool {
	if !s.authorized(r) {
		write(w, 401, map[string]string{"error": "authentication required"})
		return false
	}
	return true
}
func (s *Server) saveOrRestore(w http.ResponseWriter, before state) bool {
	if err := s.persist(); err != nil {
		s.data = before
		write(w, 500, map[string]string{"error": "storage failure"})
		return false
	}
	return true
}

type parentFact struct {
	Fact
	Hidden bool `json:"hidden"`
}

func (s *Server) listFacts(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.parentOnly(w, r) {
		return
	}
	facts := []parentFact{}
	for _, f := range s.factLibrary() {
		facts = append(facts, parentFact{f, slices.Contains(s.data.HiddenFacts, f.ID)})
	}
	write(w, 200, map[string]any{"facts": facts, "subjects": s.factSubjects()})
}

func decodeStrict(w http.ResponseWriter, r *http.Request, limit int64, value any) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit))
	d.DisallowUnknownFields()
	if d.Decode(value) != nil || d.Decode(&struct{}{}) != io.EOF {
		write(w, 400, map[string]string{"error": "Invalid request."})
		return false
	}
	return true
}

func (s *Server) saveFact(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.parentOnly(w, r) {
		return
	}
	var input Fact
	if !decodeStrict(w, r, 8192, &input) {
		return
	}
	f, problem := cleanFact(input)
	if problem != "" {
		write(w, 400, map[string]string{"error": problem})
		return
	}
	f.Custom = true
	before := s.data
	s.data.CustomFacts = slices.Clone(before.CustomFacts)
	if id := r.PathValue("id"); id != "" {
		i := slices.IndexFunc(s.data.CustomFacts, func(c Fact) bool { return c.ID == id })
		if i < 0 {
			write(w, 404, map[string]string{"error": "Only facts you added can be edited. Hide a starter fact instead."})
			return
		}
		f.ID = id
		s.data.CustomFacts[i] = f
	} else {
		if len(s.data.CustomFacts) >= maxCustomFacts {
			write(w, 400, map[string]string{"error": "The fact library is full."})
			return
		}
		f.ID = "fact-" + token()[:16]
		s.data.CustomFacts = append(s.data.CustomFacts, f)
	}
	if s.saveOrRestore(w, before) {
		write(w, map[bool]int{true: 200, false: 201}[r.PathValue("id") != ""], f)
	}
}

func (s *Server) deleteFact(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.parentOnly(w, r) {
		return
	}
	id := r.PathValue("id")
	i := slices.IndexFunc(s.data.CustomFacts, func(c Fact) bool { return c.ID == id })
	if i < 0 {
		write(w, 404, map[string]string{"error": "Only facts you added can be deleted. Hide a starter fact instead."})
		return
	}
	before := s.data
	s.data.CustomFacts = slices.Delete(slices.Clone(before.CustomFacts), i, i+1)
	s.data.HiddenFacts = slices.DeleteFunc(slices.Clone(before.HiddenFacts), func(h string) bool { return h == id })
	s.data.Lessons = withoutStep(before.Lessons, LessonStep{"fact", id})
	pic, hadPicture := before.FactPictures[id]
	if hadPicture {
		s.data.FactPictures = maps.Clone(before.FactPictures)
		delete(s.data.FactPictures, id)
	}
	if s.saveOrRestore(w, before) {
		if hadPicture {
			removePicture(pic)
		}
		write(w, 200, map[string]bool{"deleted": true})
	}
}
func withoutStep(lessons []Lesson, step LessonStep) []Lesson {
	out := slices.Clone(lessons)
	for i := range out {
		if slices.Contains(out[i].Steps, step) {
			out[i].Steps = slices.DeleteFunc(slices.Clone(out[i].Steps), func(s LessonStep) bool { return s == step })
		}
	}
	return out
}

func (s *Server) factVisibility(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.parentOnly(w, r) {
		return
	}
	var input struct {
		Hidden bool `json:"hidden"`
	}
	if !decodeStrict(w, r, 1024, &input) {
		return
	}
	id := r.PathValue("id")
	if _, ok := s.findFact(id); !ok {
		write(w, 404, map[string]string{"error": "Fact not found."})
		return
	}
	before := s.data
	s.data.HiddenFacts = slices.DeleteFunc(slices.Clone(before.HiddenFacts), func(h string) bool { return h == id })
	if input.Hidden {
		s.data.HiddenFacts = append(s.data.HiddenFacts, id)
	}
	if s.saveOrRestore(w, before) {
		write(w, 200, map[string]bool{"hidden": input.Hidden})
	}
}

// importRow accepts this project's export format and the common
// topic/source_url spellings. Extra fields such as image notes are ignored.
type importRow struct {
	Text      string `json:"text"`
	Subject   string `json:"subject"`
	Topic     string `json:"topic"`
	GradeMin  *int   `json:"grade_min"`
	GradeMax  *int   `json:"grade_max"`
	Source    string `json:"source"`
	URL       string `json:"url"`
	SourceURL string `json:"source_url"`
	Quiz      *Quiz  `json:"quiz"`
}

func (s *Server) importFacts(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.parentOnly(w, r) {
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 8<<20))
	if err != nil {
		write(w, 400, map[string]string{"error": "The file is larger than 8 MB."})
		return
	}
	var rows []importRow
	if json.Unmarshal(body, &rows) != nil {
		var wrapped struct {
			Facts []importRow `json:"facts"`
		}
		if json.Unmarshal(body, &wrapped) != nil || wrapped.Facts == nil {
			write(w, 400, map[string]string{"error": "Choose a JSON file with a list of facts."})
			return
		}
		rows = wrapped.Facts
	}
	seen := map[string]bool{}
	for _, f := range s.factLibrary() {
		seen[strings.ToLower(f.Text)] = true
	}
	type rowError struct {
		Row   int    `json:"row"`
		Error string `json:"error"`
	}
	added, skipped, problems := []Fact{}, 0, []rowError{}
	for i, row := range rows {
		f := Fact{Text: row.Text, Subject: cmp(row.Subject, row.Topic), Source: row.Source, URL: cmp(row.URL, row.SourceURL), GradeMax: 12, Quiz: row.Quiz}
		if row.GradeMin != nil {
			f.GradeMin = *row.GradeMin
		}
		if row.GradeMax != nil {
			f.GradeMax = *row.GradeMax
		}
		f, problem := cleanFact(f)
		if problem != "" {
			if len(problems) < 50 {
				problems = append(problems, rowError{i + 1, problem})
			}
			continue
		}
		if seen[strings.ToLower(f.Text)] {
			skipped++
			continue
		}
		seen[strings.ToLower(f.Text)] = true
		f.ID, f.Custom = "fact-"+token()[:16], true
		added = append(added, f)
	}
	if len(s.data.CustomFacts)+len(added) > maxCustomFacts {
		write(w, 400, map[string]string{"error": "This file would take the library past 10,000 facts."})
		return
	}
	before := s.data
	s.data.CustomFacts = append(slices.Clone(before.CustomFacts), added...)
	if s.saveOrRestore(w, before) {
		write(w, 200, map[string]any{"added": len(added), "duplicates": skipped, "rejected": len(rows) - len(added) - skipped, "problems": problems})
	}
}
func cmp(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func (s *Server) exportFacts(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.parentOnly(w, r) {
		return
	}
	facts := []Fact{}
	for _, f := range s.data.CustomFacts {
		f.ID, f.Custom = "", false
		facts = append(facts, f)
	}
	w.Header().Set("Content-Disposition", `attachment; filename="montessori-facts.json"`)
	write(w, 200, map[string]any{"version": 1, "facts": facts})
}

func (s *Server) listLessons(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.parentOnly(w, r) {
		return
	}
	write(w, 200, map[string]any{"lessons": append([]Lesson{}, s.data.Lessons...)})
}

func (s *Server) saveLesson(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.parentOnly(w, r) {
		return
	}
	var l Lesson
	if !decodeStrict(w, r, 16384, &l) {
		return
	}
	l.Title = strings.TrimSpace(l.Title)
	if l.Title == "" || len([]rune(l.Title)) > 80 {
		write(w, 400, map[string]string{"error": "Give the lesson a title of 1 to 80 characters."})
		return
	}
	if !s.features().Lessons {
		write(w, 400, map[string]string{"error": "Lessons are turned off. You can turn them on under Setup choices."})
		return
	}
	if p, ok := s.profile(l.Profile); !ok || p.Kind != "classroom" {
		write(w, 400, map[string]string{"error": "Choose a classroom profile for this lesson."})
		return
	}
	if len(l.Steps) == 0 || len(l.Steps) > maxLessonSteps {
		write(w, 400, map[string]string{"error": "A lesson has 1 to 40 steps."})
		return
	}
	for _, step := range l.Steps {
		ok := false
		switch step.Kind {
		case "video":
			ok = slices.ContainsFunc(s.data.Media, func(m Media) bool { return m.ID == step.ID })
		case "fact":
			_, ok = s.findFact(step.ID)
		}
		if !ok {
			write(w, 400, map[string]string{"error": "A lesson step points at a video or fact that no longer exists."})
			return
		}
	}
	before := s.data
	s.data.Lessons = slices.Clone(before.Lessons)
	code := 201
	if id := r.PathValue("id"); id != "" {
		i := slices.IndexFunc(s.data.Lessons, func(x Lesson) bool { return x.ID == id })
		if i < 0 {
			write(w, 404, map[string]string{"error": "Lesson not found."})
			return
		}
		l.ID, code = id, 200
		s.data.Lessons[i] = l
	} else {
		if len(s.data.Lessons) >= maxLessons {
			write(w, 400, map[string]string{"error": "The household has 100 lessons already."})
			return
		}
		if l.ID != "" {
			write(w, 400, map[string]string{"error": "Invalid request."})
			return
		}
		l.ID = token()[:16]
		s.data.Lessons = append(s.data.Lessons, l)
	}
	if s.saveOrRestore(w, before) {
		write(w, code, l)
	}
}

func (s *Server) deleteLesson(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.parentOnly(w, r) {
		return
	}
	i := slices.IndexFunc(s.data.Lessons, func(x Lesson) bool { return x.ID == r.PathValue("id") })
	if i < 0 {
		write(w, 404, map[string]string{"error": "Lesson not found."})
		return
	}
	before := s.data
	s.data.Lessons = slices.Delete(slices.Clone(before.Lessons), i, i+1)
	if s.saveOrRestore(w, before) {
		write(w, 200, map[string]bool{"deleted": true})
	}
}

// childStep is what the viewer receives for one lesson step. Steps whose video
// is no longer playable for the profile, or whose fact is hidden, are left out.
type childStep struct {
	Kind  string     `json:"kind"`
	Video *WatchItem `json:"video,omitempty"`
	Fact  *Fact      `json:"fact,omitempty"`
}
type childLesson struct {
	ID    string      `json:"id"`
	Title string      `json:"title"`
	Steps []childStep `json:"steps"`
}

func (s *Server) childLessons(p ChildProfile) []childLesson {
	visible := map[string]Fact{}
	for _, f := range s.childFacts(ChildProfile{}, "", nil) {
		visible[f.ID] = f
	}
	out := []childLesson{}
	for _, l := range s.data.Lessons {
		if l.Profile != p.ID {
			continue
		}
		lesson := childLesson{ID: l.ID, Title: l.Title, Steps: []childStep{}}
		for _, step := range l.Steps {
			switch step.Kind {
			case "video":
				i := slices.IndexFunc(s.data.Media, func(m Media) bool { return m.ID == step.ID })
				if i >= 0 && available(s.data.Media[i], p) {
					item := watchItem(s.data.Media[i])
					lesson.Steps = append(lesson.Steps, childStep{Kind: "video", Video: &item})
				}
			case "fact":
				if f, ok := visible[step.ID]; ok {
					lesson.Steps = append(lesson.Steps, childStep{Kind: "fact", Fact: &f})
				}
			}
		}
		if len(lesson.Steps) > 0 {
			out = append(out, lesson)
		}
	}
	return out
}
