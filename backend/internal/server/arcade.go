package server

import (
	"math/rand/v2"
	"net/http"
	"slices"
	"strings"
	"time"
)

// Arcade holds a profile's game settings. Games are off until a parent turns
// them on. Off lists formats the parent switched off, so a new format starts on.
type Arcade struct {
	Enabled   bool     `json:"enabled,omitempty"`
	Off       []string `json:"off,omitempty"`
	Easy      bool     `json:"easy,omitempty"`
	Sound     bool     `json:"sound,omitempty"`
	ReadAloud bool     `json:"read_aloud,omitempty"`
	Teams     bool     `json:"teams,omitempty"`
}

type arcadeFormat struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

var arcadeFormats = []arcadeFormat{{"quiz", "Quiz"}, {"truefalse", "True or false"}, {"picture", "Picture Detective"}, {"memory", "Memory Match"}}

// A round is short and finite. Nothing starts another one by itself.
const arcadeRoundLength = 5

func (a Arcade) valid() bool {
	if len(a.Off) > len(arcadeFormats) {
		return false
	}
	for _, id := range a.Off {
		if !slices.ContainsFunc(arcadeFormats, func(f arcadeFormat) bool { return f.ID == id }) {
			return false
		}
	}
	return true
}

type arcadeQuestion struct {
	Prompt  string   `json:"prompt"`
	Fact    string   `json:"fact,omitempty"`
	Learn   string   `json:"learn,omitempty"`
	Choices []string `json:"choices"`
	Answer  int      `json:"answer"`
	Source  string   `json:"source"`
	Picture string   `json:"picture,omitempty"`
	Credit  string   `json:"credit,omitempty"`
}

func choiceCount(easy bool) int {
	if easy {
		return 2
	}
	return 3
}

// quizRound asks prepared questions first. A fact without one becomes
// "Which topic is this about?", answered by the fact's own subject.
func quizRound(facts []Fact, easy bool, rng *rand.Rand) []arcadeQuestion {
	n := choiceCount(easy)
	subjects := []string{}
	for _, f := range facts {
		if !slices.ContainsFunc(subjects, func(s string) bool { return strings.EqualFold(s, f.Subject) }) {
			subjects = append(subjects, f.Subject)
		}
	}
	pool := slices.Clone(facts)
	rng.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	slices.SortStableFunc(pool, func(a, b Fact) int {
		return boolRank(a.Quiz == nil || a.Quiz.Question == "") - boolRank(b.Quiz == nil || b.Quiz.Question == "")
	})
	out := []arcadeQuestion{}
	for _, f := range pool {
		if len(out) == arcadeRoundLength {
			break
		}
		var q arcadeQuestion
		if f.Quiz != nil && f.Quiz.Question != "" {
			wrong := slices.Clone(f.Quiz.Wrong)
			rng.Shuffle(len(wrong), func(i, j int) { wrong[i], wrong[j] = wrong[j], wrong[i] })
			q = arcadeQuestion{Prompt: f.Quiz.Question, Choices: append([]string{f.Quiz.Answer}, wrong[:min(n-1, len(wrong))]...)}
		} else {
			others := slices.DeleteFunc(slices.Clone(subjects), func(s string) bool { return strings.EqualFold(s, f.Subject) })
			if len(others) < n-1 {
				continue
			}
			rng.Shuffle(len(others), func(i, j int) { others[i], others[j] = others[j], others[i] })
			q = arcadeQuestion{Prompt: "Which topic is this fact about?", Fact: f.Text, Choices: append([]string{f.Subject}, others[:n-1]...)}
		}
		q.Source, q.Learn = f.Source, f.Text
		rng.Shuffle(len(q.Choices), func(i, j int) { q.Choices[i], q.Choices[j] = q.Choices[j], q.Choices[i] })
		q.Answer = slices.Index(q.Choices, choiceAnswer(f))
		out = append(out, q)
	}
	return out
}

// picturedFacts keeps one fact for each different thing a picture shows,
// so no two cards or choices look the same.
func picturedFacts(facts []Fact, rng *rand.Rand) []Fact {
	pool := slices.DeleteFunc(slices.Clone(facts), func(f Fact) bool { return f.Picture == nil })
	rng.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	seen := map[string]bool{}
	return slices.DeleteFunc(pool, func(f Fact) bool {
		key := strings.ToLower(f.Picture.Shows)
		if seen[key] {
			return true
		}
		seen[key] = true
		return false
	})
}
func pictureQuestion(f Fact) arcadeQuestion {
	return arcadeQuestion{
		Picture: "facts/" + f.ID + "/picture?v=" + f.Picture.Version,
		Credit:  f.Picture.Credit + " · " + f.Picture.License,
		Source:  f.Source, Learn: f.Text,
	}
}

// pictureRound shows a parent-added picture and asks what it shows. The wrong
// choices are what other pictures show.
func pictureRound(facts []Fact, easy bool, rng *rand.Rand) []arcadeQuestion {
	n := choiceCount(easy)
	pool := picturedFacts(facts, rng)
	if len(pool) < n {
		return nil
	}
	out := []arcadeQuestion{}
	for i, f := range pool[:min(arcadeRoundLength, len(pool))] {
		others := []string{}
		for j, o := range pool {
			if j != i {
				others = append(others, o.Picture.Shows)
			}
		}
		rng.Shuffle(len(others), func(a, b int) { others[a], others[b] = others[b], others[a] })
		q := pictureQuestion(f)
		q.Prompt = "What is in this picture?"
		q.Choices = append([]string{f.Picture.Shows}, others[:n-1]...)
		rng.Shuffle(len(q.Choices), func(a, b int) { q.Choices[a], q.Choices[b] = q.Choices[b], q.Choices[a] })
		q.Answer = slices.Index(q.Choices, f.Picture.Shows)
		out = append(out, q)
	}
	return out
}

// memoryRound deals pairs: each picture matches the card with its name.
func memoryRound(facts []Fact, easy bool, rng *rand.Rand) []arcadeQuestion {
	pairs := 4
	if easy {
		pairs = 3
	}
	pool := picturedFacts(facts, rng)
	out := []arcadeQuestion{}
	for _, f := range pool[:min(pairs, len(pool))] {
		q := pictureQuestion(f)
		q.Prompt, q.Choices = f.Picture.Shows, []string{}
		out = append(out, q)
	}
	return out
}

func choiceAnswer(f Fact) string {
	if f.Quiz != nil && f.Quiz.Question != "" {
		return f.Quiz.Answer
	}
	return f.Subject
}
func boolRank(b bool) int {
	if b {
		return 1
	}
	return 0
}

// trueFalseRound mixes true facts with prepared false versions. False
// statements only ever come from a parent's or the starter library's
// written false version, never from changing a fact automatically.
func trueFalseRound(facts []Fact, rng *rand.Rand) []arcadeQuestion {
	pool := slices.Clone(facts)
	rng.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	falses := slices.DeleteFunc(slices.Clone(pool), func(f Fact) bool { return f.Quiz == nil || f.Quiz.False == "" })
	if len(falses) < 2 || len(pool) < arcadeRoundLength {
		return nil
	}
	wantFalse := 2 + rng.IntN(2)
	used := map[string]bool{}
	out := []arcadeQuestion{}
	for _, f := range falses[:min(wantFalse, len(falses))] {
		used[f.ID] = true
		out = append(out, arcadeQuestion{Prompt: f.Quiz.False, Fact: f.Text, Learn: f.Text, Choices: []string{"True", "False"}, Answer: 1, Source: f.Source})
	}
	for _, f := range pool {
		if len(out) == arcadeRoundLength {
			break
		}
		if !used[f.ID] {
			out = append(out, arcadeQuestion{Prompt: f.Text, Choices: []string{"True", "False"}, Answer: 0, Source: f.Source})
		}
	}
	rng.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	return out
}

func (s *Server) arcadeFacts(p ChildProfile) []Fact {
	subjects := []string{}
	if p.Kind == "classroom" {
		subjects = splitList(p.Subjects)
	}
	return s.childFacts(p, "", subjects)
}

// arcadeRound builds one round, or nil when the format is off or there isn't
// enough verified content for it.
func (s *Server) arcadeRound(p ChildProfile, format string, rng *rand.Rand) []arcadeQuestion {
	if !p.Arcade.Enabled || slices.Contains(p.Arcade.Off, format) {
		return nil
	}
	facts := s.arcadeFacts(p)
	var round []arcadeQuestion
	switch format {
	case "quiz":
		round = quizRound(facts, p.Arcade.Easy, rng)
	case "truefalse":
		round = trueFalseRound(facts, rng)
	case "picture":
		round = pictureRound(facts, p.Arcade.Easy, rng)
	case "memory":
		round = memoryRound(facts, p.Arcade.Easy, rng)
	}
	if len(round) < 3 {
		return nil
	}
	return round
}

// arcadeMenu lists the formats this profile can play right now.
// arcadeFormatsFor lists the games this profile has turned on and has enough content for.
func (s *Server) arcadeFormatsFor(p ChildProfile) []arcadeFormat {
	formats := []arcadeFormat{}
	// Every game is built from fun facts, so games need both turned on.
	if on := s.features(); !p.Arcade.Enabled || !on.Games || !on.Facts {
		return formats
	}
	rng := rand.New(rand.NewPCG(1, 2))
	for _, f := range arcadeFormats {
		if s.arcadeRound(p, f.ID, rng) != nil {
			formats = append(formats, f)
		}
	}
	return formats
}

func (s *Server) arcadeMenu(p ChildProfile) map[string]any {
	formats := s.arcadeFormatsFor(p)
	if len(formats) == 0 {
		return nil
	}
	return map[string]any{"formats": formats, "sound": p.Arcade.Sound, "read_aloud": p.Arcade.ReadAloud, "teams": p.Arcade.Teams && p.Kind == "classroom"}
}

func (s *Server) arcadeGame(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, p, ok := s.viewer(r)
	if !ok {
		write(w, 403, map[string]string{"error": "Session ended."})
		return
	}
	// The child never chooses a game: only the one a parent sent can be played.
	if v.Game == "" || v.Game != r.PathValue("format") {
		write(w, 404, map[string]string{"error": "No game was sent to this screen."})
		return
	}
	round := s.arcadeRound(p, r.PathValue("format"), rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())))
	if round == nil {
		write(w, 404, map[string]string{"error": "This game is off."})
		return
	}
	write(w, 200, map[string]any{"questions": round})
}

// sentGame is what the child's screen sees of a game a parent sent: nothing, or its id and format.
func sentGame(v Viewing) map[string]string {
	if v.Game == "" {
		return nil
	}
	return map[string]string{"id": v.GameID, "format": v.Game}
}

// sendGame lets a parent send a game to the screen of an active session, or take it back.
func (s *Server) sendGame(w http.ResponseWriter, r *http.Request, p ChildProfile, v Viewing, now time.Time) {
	if !active(v, now) {
		write(w, 409, map[string]string{"error": "Start a viewing session first."})
		return
	}
	if r.Method == "DELETE" {
		v.Game, v.GameID = "", ""
		if s.setViewing(w, p.ID, &v) {
			write(w, 200, map[string]any{"game": ""})
		}
		return
	}
	var input struct {
		Format string `json:"format"`
	}
	if !readInput(w, r, &input) {
		return
	}
	if !slices.ContainsFunc(s.arcadeFormatsFor(p), func(f arcadeFormat) bool { return f.ID == input.Format }) {
		write(w, 400, map[string]string{"error": "That game is off for this profile or doesn't have enough questions yet."})
		return
	}
	v.Game, v.GameID = input.Format, token()[:12]
	if s.setViewing(w, p.ID, &v) {
		write(w, 200, map[string]any{"game": v.Game})
	}
}

// arcadeDone clears a sent game once the child's screen closes it, so it isn't shown again.
func (s *Server) arcadeDone(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, p, ok := s.viewer(r)
	if !ok {
		write(w, 403, map[string]string{"error": "Session ended."})
		return
	}
	var input struct {
		ID string `json:"id"`
	}
	if !readInput(w, r, &input) {
		return
	}
	if v.GameID != "" && v.GameID == input.ID {
		v.Game, v.GameID = "", ""
		if !s.setViewing(w, p.ID, &v) {
			return
		}
	}
	write(w, 200, map[string]bool{"done": true})
}
