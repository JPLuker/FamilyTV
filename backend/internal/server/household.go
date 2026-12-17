package server

import "net/http"

// Features are the parts of Montessori a household chose in setup. A part that
// is off is hidden in the dashboard, and the server keeps it off the child's
// screen too. A household that set up before this choice existed has all on.
type Features struct {
	Facts    bool `json:"facts"`
	Games    bool `json:"games"`
	Together bool `json:"together"`
	Lessons  bool `json:"lessons"`
	YouTube  bool `json:"youtube"`
}

var allFeatures = Features{Facts: true, Games: true, Together: true, Lessons: true, YouTube: true}

// features reads the household's choice. Callers hold s.mu.
func (s *Server) features() Features {
	if s.data.Account == nil || s.data.Account.Features == nil {
		return allFeatures
	}
	return *s.data.Account.Features
}

func (s *Server) saveFeatures(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.authorized(r) {
		write(w, 401, map[string]string{"error": "Sign in again."})
		return
	}
	if s.data.Account == nil {
		write(w, 409, map[string]string{"error": "Create the parent account first."})
		return
	}
	var input Features
	if !decodeStrict(w, r, 1024, &input) {
		return
	}
	before := s.data.Account
	updated := *s.data.Account
	updated.Features = &input
	s.data.Account = &updated
	if err := s.persist(); err != nil {
		s.data.Account = before
		write(w, 500, map[string]string{"error": "Storage failure."})
		return
	}
	write(w, 200, input)
}
