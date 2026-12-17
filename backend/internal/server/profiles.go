package server

import (
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"slices"
	"strings"
)

type ChildProfile struct {
	// Kind is "" for a family profile, "classroom" for teacher-led viewing or
	// "together" for children watching at once. A together profile has no
	// approvals of its own: it uses its members' approvals, as Mix says.
	Kind              string   `json:"kind,omitempty"`
	Members           []string `json:"members,omitempty"`
	Mix               string   `json:"mix,omitempty"`
	members           []ChildProfile
	Grade             string        `json:"grade,omitempty"`
	Subjects          string        `json:"subjects,omitempty"`
	EndingTopic       string        `json:"ending_topic,omitempty"`
	Policy            ViewingPolicy `json:"viewing_policy,omitempty"`
	ResumeVideos      bool          `json:"resume_videos,omitempty"`
	QuietEnding       bool          `json:"quiet_ending,omitempty"`
	BlockedSeries     string        `json:"blocked_series,omitempty"`
	BlockedCreators   string        `json:"blocked_creators,omitempty"`
	BlockedCategories string        `json:"blocked_categories,omitempty"`
	Avatar            string        `json:"avatar,omitempty"`
	MaxVideoMinutes   int           `json:"max_video_minutes,omitempty"`
	Discovery         Discovery     `json:"discovery"`
	LargeText         bool          `json:"large_text"`
	HighContrast      bool          `json:"high_contrast"`
	EndingMusic       bool          `json:"ending_music"`
	ID                string        `json:"id"`
	Name              string        `json:"name"`
	Captions          bool          `json:"captions"`
	ReducedMotion     bool          `json:"reduced_motion"`
	AudioDescription  bool          `json:"audio_description"`
	Navigation        string        `json:"navigation"`
	Arcade            Arcade        `json:"arcade,omitzero"`
}

func (s *Server) listProfiles(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.authorized(r) {
		write(w, 401, map[string]string{"error": "authentication required"})
		return
	}
	profiles := append([]ChildProfile{}, s.data.Profiles...)
	write(w, 200, map[string]any{"profiles": profiles})
}
func (s *Server) createProfile(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.authorized(r) {
		write(w, 401, map[string]string{"error": "authentication required"})
		return
	}
	p, ok := readProfile(w, r)
	if !ok {
		return
	}
	if p.Kind == "together" && !s.features().Together {
		write(w, 400, map[string]string{"error": "Watch together is turned off. You can turn it on under Setup choices."})
		return
	}
	if !s.knownTopic(w, p) {
		return
	}
	if len(s.data.Profiles) >= 20 {
		write(w, 400, map[string]string{"error": "household profile limit reached"})
		return
	}
	p.ID = token()
	before := s.data.Media
	s.data.Profiles = append(s.data.Profiles, p)
	if p.Kind != "together" {
		// A new child can watch the videos already added from YouTube.
		s.approveDownloadsFor([]string{p.ID})
	}
	if err := s.persist(); err != nil {
		s.data.Media = before
		s.data.Profiles = s.data.Profiles[:len(s.data.Profiles)-1]
		write(w, 500, map[string]string{"error": "storage failure"})
		return
	}
	write(w, 201, p)
}
func (s *Server) deleteProfile(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.authorized(r) {
		write(w, 401, map[string]string{"error": "authentication required"})
		return
	}
	id := r.PathValue("id")
	for _, group := range s.data.Profiles {
		if slices.Contains(group.Members, id) {
			write(w, 409, map[string]string{"error": "Remove this child from " + group.Name + " first."})
			return
		}
	}
	for i, p := range s.data.Profiles {
		if p.ID == id {
			before := s.data
			s.data.Profiles = slices.Delete(slices.Clone(before.Profiles), i, i+1)
			s.data.Bookmarks = maps.Clone(before.Bookmarks)
			delete(s.data.Bookmarks, id)
			s.data.Usage = maps.Clone(before.Usage)
			delete(s.data.Usage, id)
			s.data.Viewing = maps.Clone(before.Viewing)
			delete(s.data.Viewing, id)
			s.data.Devices = maps.Clone(before.Devices)
			delete(s.data.Devices, id)
			if account, ok := s.data.Devices[householdDevices]; ok {
				account.Screens = slices.Clone(account.Screens)
				for i := range account.Screens {
					if account.Screens[i].Profile == id {
						account.Screens[i].Profile = ""
					}
				}
				s.data.Devices[householdDevices] = account
			}
			s.data.Lessons = slices.DeleteFunc(slices.Clone(before.Lessons), func(l Lesson) bool { return l.Profile == id })
			s.data.Media = slices.Clone(before.Media)
			for j, m := range s.data.Media {
				if slices.Contains(m.Review.Profiles, id) {
					s.data.Media[j].ReviewVersion++
					s.data.Media[j].Review.Profiles = slices.DeleteFunc(slices.Clone(m.Review.Profiles), func(value string) bool { return value == id })
				}
			}
			if err := s.persist(); err != nil {
				s.data = before
				write(w, 500, map[string]string{"error": "storage failure"})
				return
			}
			write(w, 200, map[string]bool{"deleted": true})
			return
		}
	}
	write(w, 404, map[string]string{"error": "profile not found"})
}

func readProfile(w http.ResponseWriter, r *http.Request) (ChildProfile, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, 16384)
	var p ChildProfile
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil || dec.Decode(&struct{}{}) != io.EOF {
		write(w, 400, map[string]string{"error": "invalid profile"})
		return p, false
	}
	p.Name = strings.TrimSpace(p.Name)
	if p.Name == "" || len([]rune(p.Name)) > 50 || p.ID != "" {
		write(w, 400, map[string]string{"error": "enter a profile name of 1 to 50 characters"})
		return p, false
	}
	if p.Navigation == "" {
		p.Navigation = "visual"
	}
	if p.Navigation != "visual" && p.Navigation != "visual-text" && p.Navigation != "text" {
		write(w, 400, map[string]string{"error": "invalid navigation mode"})
		return p, false
	}
	if _, ok := gradeNumber(p.Grade); !ok || !slices.Contains([]string{"", "classroom", "together"}, p.Kind) || len(p.Subjects) > 512 {
		write(w, 400, map[string]string{"error": "Check the profile type, grade and subjects."})
		return p, false
	}
	if p.Kind != "together" && (len(p.Members) > 0 || p.Mix != "") || p.Kind == "together" && (len(p.Members) < 2 || len(p.Members) > 6 || (p.Mix != "" && p.Mix != "any")) {
		write(w, 400, map[string]string{"error": "Choose two to six children for a watch-together profile."})
		return p, false
	}
	if !p.Policy.valid() {
		write(w, 400, map[string]string{"error": "Check the time zone, viewing window and allowances."})
		return p, false
	}
	if !slices.Contains([]string{"", "sun", "moon", "star", "leaf", "fish"}, p.Avatar) || p.MaxVideoMinutes < 0 || p.MaxVideoMinutes > 1440 {
		write(w, 400, map[string]string{"error": "Invalid avatar or maximum video length."})
		return p, false
	}
	if !p.Arcade.valid() {
		write(w, 400, map[string]string{"error": "Invalid game settings."})
		return p, false
	}
	if len(p.BlockedSeries) > 2048 || len(p.BlockedCreators) > 2048 || len(p.BlockedCategories) > 2048 || !p.Discovery.valid() {
		write(w, 400, map[string]string{"error": "Invalid discovery settings."})
		return p, false
	}
	return p, true
}
func (s *Server) updateProfile(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.authorized(r) {
		write(w, 401, map[string]string{"error": "authentication required"})
		return
	}
	p, ok := readProfile(w, r)
	if !ok {
		return
	}
	p.ID = r.PathValue("id")
	if !s.knownTopic(w, p) {
		return
	}
	for _, group := range s.data.Profiles {
		if p.Kind != "" && slices.Contains(group.Members, p.ID) {
			write(w, 409, map[string]string{"error": "Remove this child from " + group.Name + " before changing the profile type."})
			return
		}
	}
	for i, old := range s.data.Profiles {
		if old.ID == p.ID {
			p.ID = old.ID
			s.data.Profiles[i] = p
			if err := s.persist(); err != nil {
				s.data.Profiles[i] = old
				write(w, 500, map[string]string{"error": "storage failure"})
				return
			}
			write(w, 200, p)
			return
		}
	}
	write(w, 404, map[string]string{"error": "profile not found"})
}
func (s *Server) exportProfiles(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.authorized(r) {
		write(w, 401, map[string]string{"error": "authentication required"})
		return
	}
	w.Header().Set("Content-Disposition", `attachment; filename="montessori-profiles.json"`)
	write(w, 200, map[string]any{"version": 1, "profiles": append([]ChildProfile{}, s.data.Profiles...)})
}

func (s *Server) knownTopic(w http.ResponseWriter, p ChildProfile) bool {
	return s.knownMembers(w, p) && s.knownEndingTopic(w, p)
}

// Members of a watch-together profile must be different family profiles.
func (s *Server) knownMembers(w http.ResponseWriter, p ChildProfile) bool {
	seen := map[string]bool{}
	for _, id := range p.Members {
		member, ok := s.profile(id)
		if !ok || seen[id] || member.Kind != "" || (p.ID != "" && id == p.ID) {
			write(w, 400, map[string]string{"error": "A watch-together profile can only include different family profiles."})
			return false
		}
		seen[id] = true
	}
	return true
}

func (s *Server) knownEndingTopic(w http.ResponseWriter, p ChildProfile) bool {
	if p.EndingTopic == "" || slices.ContainsFunc(s.factSubjects(), func(t string) bool { return strings.EqualFold(t, p.EndingTopic) }) {
		return true
	}
	write(w, 400, map[string]string{"error": "Unknown ending topic."})
	return false
}
