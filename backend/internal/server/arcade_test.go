package server

import (
	"math/rand/v2"
	"slices"
	"testing"
)

func TestArcadeIsOffUntilAParentTurnsItOn(t *testing.T) {
	f := newFactHarness(t)
	var p ChildProfile
	f.ok(f.call("POST", "/api/profiles", map[string]any{"name": "Ava", "grade": "2"}, f.admin), 201, &p)
	viewer := f.join(p.ID)
	var catalog struct{ Arcade map[string]any }
	f.ok(f.call("GET", "/api/watch", nil, viewer), 200, &catalog)
	if catalog.Arcade != nil {
		t.Fatal("games shown before a parent turned them on", catalog.Arcade)
	}
	f.ok(f.call("GET", "/api/watch/arcade/quiz", nil, viewer), 404, nil)

	bad := map[string]any{"name": "Ava", "grade": "2", "arcade": map[string]any{"enabled": true, "off": []string{"slots"}}}
	f.ok(f.call("PUT", "/api/profiles/"+p.ID, bad, f.admin), 400, nil)
	on := map[string]any{"name": "Ava", "grade": "2", "arcade": map[string]any{"enabled": true, "off": []string{"truefalse"}, "easy": true}}
	f.ok(f.call("PUT", "/api/profiles/"+p.ID, on, f.admin), 200, nil)

	var menu struct {
		Arcade struct{ Formats []arcadeFormat }
	}
	f.ok(f.call("GET", "/api/watch", nil, viewer), 200, &menu)
	if len(menu.Arcade.Formats) != 1 || menu.Arcade.Formats[0].ID != "quiz" {
		t.Fatal("true or false should be off", menu.Arcade.Formats)
	}
	f.ok(f.call("GET", "/api/watch/arcade/truefalse", nil, viewer), 404, nil)
	// The child can't start a game: it plays only what a parent sends.
	f.ok(f.call("GET", "/api/watch/arcade/quiz", nil, viewer), 404, nil)
	session := "/api/profiles/" + p.ID + "/session"
	var status struct {
		Game  string
		Games []arcadeFormat
	}
	f.ok(f.call("GET", session, nil, f.admin), 200, &status)
	if len(status.Games) != 1 || status.Games[0].ID != "quiz" || status.Game != "" {
		t.Fatal("parent sees the games it can send", status)
	}
	f.ok(f.call("POST", session+"/game", map[string]any{"format": "truefalse"}, f.admin), 400, nil)
	f.ok(f.call("POST", session+"/game", map[string]any{"format": "quiz"}, nil), 401, nil)
	f.ok(f.call("POST", session+"/game", map[string]any{"format": "quiz"}, f.admin), 200, nil)
	var sent struct{ Game map[string]string }
	f.ok(f.call("GET", "/api/watch", nil, viewer), 200, &sent)
	if sent.Game["format"] != "quiz" || sent.Game["id"] == "" {
		t.Fatal("the child's screen should see the sent game", sent.Game)
	}
	var round struct{ Questions []arcadeQuestion }
	f.ok(f.call("GET", "/api/watch/arcade/quiz", nil, viewer), 200, &round)
	if len(round.Questions) != arcadeRoundLength {
		t.Fatal(len(round.Questions))
	}
	for _, q := range round.Questions {
		if len(q.Choices) != 2 || q.Answer < 0 || q.Source == "" {
			t.Fatal("easy rounds have two choices and a source", q)
		}
	}
	// Without a viewer session there is no game.
	f.ok(f.call("GET", "/api/watch/arcade/quiz", nil, nil), 403, nil)
	// Closing the game clears it, so it doesn't come back.
	f.ok(f.call("POST", "/api/watch/arcade/done", map[string]any{"id": "stale"}, viewer), 200, nil)
	f.ok(f.call("GET", "/api/watch/arcade/quiz", nil, viewer), 200, nil)
	f.ok(f.call("POST", "/api/watch/arcade/done", map[string]any{"id": sent.Game["id"]}, viewer), 200, nil)
	sent.Game = nil
	f.ok(f.call("GET", "/api/watch", nil, viewer), 200, &sent)
	if sent.Game != nil {
		t.Fatal("a finished game should be cleared", sent.Game)
	}
	f.ok(f.call("GET", "/api/watch/arcade/quiz", nil, viewer), 404, nil)
	// A parent can also take a sent game back, and ending the session clears it.
	f.ok(f.call("POST", session+"/game", map[string]any{"format": "quiz"}, f.admin), 200, nil)
	f.ok(f.call("DELETE", session+"/game", nil, f.admin), 200, nil)
	f.ok(f.call("GET", "/api/watch/arcade/quiz", nil, viewer), 404, nil)
	f.ok(f.call("DELETE", session, nil, f.admin), 200, nil)
	f.ok(f.call("POST", session+"/game", map[string]any{"format": "quiz"}, f.admin), 409, nil)
}

func TestArcadeRoundsOnlyUseVerifiedAnswers(t *testing.T) {
	facts := slices.Clone(starterFacts)
	for seed := range uint64(50) {
		rng := rand.New(rand.NewPCG(seed, seed))
		for _, q := range quizRound(facts, false, rng) {
			if len(q.Choices) != 3 || q.Answer < 0 || q.Answer >= len(q.Choices) {
				t.Fatal("bad quiz question", q)
			}
			seen := map[string]bool{}
			for _, c := range q.Choices {
				if seen[c] {
					t.Fatal("repeated choice", q)
				}
				seen[c] = true
			}
			fact := facts[slices.IndexFunc(facts, func(f Fact) bool {
				return f.Quiz != nil && f.Quiz.Question == q.Prompt || f.Text == q.Fact && q.Fact != ""
			})]
			if q.Choices[q.Answer] != choiceAnswer(fact) {
				t.Fatal("answer does not match the library", q, fact)
			}
		}
		tf := trueFalseRound(facts, rng)
		falses := 0
		for _, q := range tf {
			truth := slices.ContainsFunc(facts, func(f Fact) bool { return f.Text == q.Prompt })
			lie := slices.ContainsFunc(facts, func(f Fact) bool { return f.Quiz != nil && f.Quiz.False == q.Prompt })
			if truth == lie || (q.Answer == 0) != truth || (!truth && q.Fact == "") {
				t.Fatal("true or false answer does not match the library", q)
			}
			if lie {
				falses++
			}
		}
		if len(tf) != arcadeRoundLength || falses < 2 || falses > 3 {
			t.Fatal("round mix", len(tf), falses)
		}
	}
}

func TestArcadeNeedsEnoughContent(t *testing.T) {
	one := []Fact{{ID: "a", Text: "A seed holds a tiny plant.", Subject: "Plants", Source: "USDA"}}
	if quizRound(one, false, rand.New(rand.NewPCG(1, 1))) != nil && len(quizRound(one, false, rand.New(rand.NewPCG(1, 1)))) != 0 {
		t.Fatal("a topic question needs other topics to choose from")
	}
	if trueFalseRound(one, rand.New(rand.NewPCG(1, 1))) != nil {
		t.Fatal("true or false needs prepared false versions")
	}
}

func TestStarterQuizContentIsValid(t *testing.T) {
	withQuestion, withFalse := 0, 0
	for _, f := range starterFacts {
		if f.Quiz == nil {
			continue
		}
		if f.Quiz.Question != "" {
			withQuestion++
		}
		if f.Quiz.False != "" {
			withFalse++
			if f.Quiz.False == f.Text {
				t.Fatal("false version matches the fact", f.ID)
			}
		}
	}
	if withQuestion < 30 || withFalse < 30 {
		t.Fatal(withQuestion, withFalse)
	}
}
