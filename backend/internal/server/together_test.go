package server

import "testing"

func TestWatchTogetherUsesChildrenApprovals(t *testing.T) {
	f := newFactHarness(t)
	var ana, ben ChildProfile
	f.ok(f.call("POST", "/api/profiles", map[string]any{"name": "Ana"}, f.admin), 201, &ana)
	f.ok(f.call("POST", "/api/profiles", map[string]any{"name": "Ben"}, f.admin), 201, &ben)
	// Space is for both children, Seeds only for Ana.
	f.s.data.Media[0].Review.Profiles = []string{ana.ID, ben.ID}
	f.s.data.Media[1].Review.Profiles = []string{ana.ID}

	for _, bad := range []map[string]any{
		{"name": "One", "kind": "together", "members": []string{ana.ID}},
		{"name": "Twice", "kind": "together", "members": []string{ana.ID, ana.ID}},
		{"name": "Ghost", "kind": "together", "members": []string{ana.ID, "nobody"}},
		{"name": "Odd", "kind": "together", "members": []string{ana.ID, ben.ID}, "mix": "most"},
		{"name": "Stray", "members": []string{ana.ID, ben.ID}},
	} {
		if w := f.call("POST", "/api/profiles", bad, f.admin); w.Code != 400 {
			t.Fatal("accepted", bad["name"], w.Code)
		}
	}
	var both ChildProfile
	f.ok(f.call("POST", "/api/profiles", map[string]any{"name": "Ana and Ben", "kind": "together", "members": []string{ana.ID, ben.ID}}, f.admin), 201, &both)
	if w := f.call("POST", "/api/profiles", map[string]any{"name": "Nested", "kind": "together", "members": []string{both.ID, ana.ID}}, f.admin); w.Code != 400 {
		t.Fatal("a group inside a group", w.Code)
	}
	// A group has no approvals of its own.
	if w := f.call("POST", "/api/approvals", map[string]any{"ids": []string{"other"}, "profile": both.ID, "action": "approve"}, f.admin); w.Code != 400 {
		t.Fatal("approved for a group", w.Code)
	}
	// Children in a group can't be deleted or turned into another kind.
	if w := f.call("DELETE", "/api/profiles/"+ana.ID, nil, f.admin); w.Code != 409 {
		t.Fatal("deleted a group member", w.Code)
	}
	if w := f.call("PUT", "/api/profiles/"+ben.ID, map[string]any{"name": "Ben", "kind": "classroom"}, f.admin); w.Code != 409 {
		t.Fatal("changed a member's type", w.Code)
	}

	catalog := func() []string {
		var c struct{ Items []WatchItem }
		f.ok(f.call("GET", "/api/watch", nil, f.join(both.ID)), 200, &c)
		ids := []string{}
		for _, item := range c.Items {
			ids = append(ids, item.ID)
		}
		f.ok(f.call("DELETE", "/api/profiles/"+both.ID+"/session", nil, f.admin), 200, nil)
		return ids
	}
	if got := catalog(); len(got) != 1 || got[0] != "space" {
		t.Fatal("shared mix should show only what both may watch", got)
	}
	f.ok(f.call("PUT", "/api/profiles/"+both.ID, map[string]any{"name": "Ana and Ben", "kind": "together", "members": []string{ana.ID, ben.ID}, "mix": "any"}, f.admin), 200, nil)
	if got := catalog(); len(got) != 2 {
		t.Fatal("any mix should show both children's videos", got)
	}
	// The group's own limits still apply on top.
	f.ok(f.call("PUT", "/api/profiles/"+both.ID, map[string]any{"name": "Ana and Ben", "kind": "together", "members": []string{ana.ID, ben.ID}, "mix": "any", "blocked_categories": "Science"}, f.admin), 200, nil)
	f.s.data.Media[1].Review.Category = "Science"
	if got := catalog(); len(got) != 1 || got[0] != "space" {
		t.Fatal("group block ignored", got)
	}
	f.ok(f.call("DELETE", "/api/profiles/"+both.ID, nil, f.admin), 200, nil)
	f.ok(f.call("DELETE", "/api/profiles/"+ana.ID, nil, f.admin), 200, nil)
}
