package server

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base32"
	"encoding/hex"
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// The empty key identifies the single household. Old profile keys may still
// contain a pending one-time code from before account-level pairing.
const householdDevices = ""

func (st *state) UnmarshalJSON(b []byte) error {
	type stored state
	var next stored
	if err := json.Unmarshal(b, &next); err != nil {
		return err
	}
	*st = state(next)
	for id, old := range st.Devices {
		if id == householdDevices {
			continue
		}
		account := st.Devices[householdDevices]
		for _, screen := range old.Screens {
			screen.Profile = id
			account.Screens = append(account.Screens, screen)
		}
		st.Devices[householdDevices] = account
		old.Screens = nil
		if old.Challenge == "" {
			delete(st.Devices, id)
		} else {
			st.Devices[id] = old
		}
	}
	return nil
}

type DevicePairing struct {
	PendingName string         `json:"pending_name,omitempty"`
	AllowStart  bool           `json:"allow_start,omitempty"`
	Challenge   string         `json:"challenge,omitempty"`
	Until       int64          `json:"until,omitempty"`
	Screens     []pairedScreen `json:"screens,omitempty"`
}
type pairedScreen struct {
	Name       string `json:"name,omitempty"`
	AllowStart bool   `json:"allow_start,omitempty"`
	Profile    string `json:"profile,omitempty"`
	Hash       string `json:"hash"`
	Until      int64  `json:"until"`
}

func newPairingCode(w http.ResponseWriter) (string, bool) {
	var raw [8]byte
	if _, err := rand.Read(raw[:]); err != nil {
		write(w, 500, map[string]string{"error": "Pairing unavailable."})
		return "", false
	}
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(raw[:])[:6], true
}

func (s *Server) saveDevices(w http.ResponseWriter, id string, next DevicePairing) bool {
	if s.data.Devices == nil {
		s.data.Devices = map[string]DevicePairing{}
	}
	old, had := s.data.Devices[id]
	s.data.Devices[id] = next
	if err := s.persist(); err != nil {
		if had {
			s.data.Devices[id] = old
		} else {
			delete(s.data.Devices, id)
		}
		write(w, 500, map[string]string{"error": "storage failure"})
		return false
	}
	return true
}
func (s *Server) pendingDeviceChallenge(hash string, now time.Time) bool {
	for _, p := range s.data.Devices {
		if p.Challenge == hash && p.Until > now.Unix() {
			return true
		}
	}
	return false
}
func (s *Server) accountDevices(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.authorized(r) {
		write(w, 401, map[string]string{"error": "authentication required"})
		return
	}
	id := householdDevices
	p := s.data.Devices[id]
	now := time.Now()
	p.Screens = slices.DeleteFunc(slices.Clone(p.Screens), func(d pairedScreen) bool { return d.Until <= now.Unix() })
	switch r.Method {
	case "GET":
		devices := make([]map[string]any, 0, len(p.Screens))
		for _, screen := range p.Screens {
			devices = append(devices, map[string]any{"id": secretHash(screen.Hash)[:16], "name": screen.Name, "profile": screen.Profile, "allow_start": screen.AllowStart})
		}
		write(w, 200, map[string]any{"devices": devices})
		return
	case "PATCH":
		var assignment struct {
			Device        string
			Profile, Name *string
			AllowStart    *bool `json:"allow_start"`
		}
		if !readInput(w, r, &assignment) {
			return
		}
		if assignment.Name != nil && utf8.RuneCountInString(*assignment.Name) > 60 {
			write(w, 400, map[string]string{"error": "Use up to 60 characters for the screen name."})
			return
		}
		if assignment.Profile != nil && *assignment.Profile != "" {
			if _, ok := s.profile(*assignment.Profile); !ok {
				http.NotFound(w, r)
				return
			}
		}
		for i, screen := range p.Screens {
			if secretHash(screen.Hash)[:16] == assignment.Device {
				if assignment.Name != nil {
					p.Screens[i].Name = strings.TrimSpace(*assignment.Name)
				}
				if assignment.Profile != nil {
					p.Screens[i].Profile = *assignment.Profile
				}
				if assignment.AllowStart != nil {
					p.Screens[i].AllowStart = *assignment.AllowStart
				}
				if s.saveDevices(w, id, p) {
					write(w, 200, map[string]bool{"assigned": true})
				}
				return
			}
		}
		http.NotFound(w, r)
		return
	case "DELETE":
		old := s.data.Devices
		s.data.Devices = nil
		if err := s.persist(); err != nil {
			s.data.Devices = old
			write(w, 500, map[string]string{"error": "storage failure"})
			return
		}
		write(w, 200, map[string]bool{"revoked": true})
		return
	}
	var code string
	var input struct {
		Name       string
		Challenge  string
		AllowStart bool `json:"allow_start"`
	}
	if (r.Method == "PUT" || r.ContentLength != 0) && !readInput(w, r, &input) {
		return
	}
	if utf8.RuneCountInString(input.Name) > 60 {
		write(w, 400, map[string]string{"error": "Use up to 60 characters for the screen name."})
		return
	}
	p.PendingName = strings.TrimSpace(input.Name)
	p.AllowStart = input.AllowStart
	if r.Method == "PUT" {
		b, e := hex.DecodeString(input.Challenge)
		if e != nil || len(b) != 32 {
			write(w, 400, map[string]string{"error": "Invalid TV challenge."})
			return
		}
		hash := hex.EncodeToString(b)
		if s.pendingDeviceChallenge(hash, now) {
			write(w, 409, map[string]string{"error": "This screen already has a pending request."})
			return
		}
		for _, v := range s.data.Viewing {
			if v.JoinHash == hash && v.JoinUntil > now.UnixMilli() {
				write(w, 409, map[string]string{"error": "This screen already has a pending request."})
				return
			}
		}
		p.Challenge = hash
	} else {
		var ok bool
		code, ok = newPairingCode(w)
		if !ok {
			return
		}
		p.Challenge = secretHash(code)
	}
	p.Until = now.Add(10 * time.Minute).Unix()
	if s.saveDevices(w, id, p) {
		write(w, 201, map[string]string{"code": code})
	}
}
func (s *Server) joinDevice(w http.ResponseWriter, r *http.Request, hash, normalized string, now time.Time) bool {
	for id, p := range s.data.Devices {
		if (p.Challenge != hash && p.Challenge != normalized) || p.Until <= now.Unix() {
			continue
		}
		if _, ok := s.profile(id); id != householdDevices && !ok {
			continue
		}
		cookie := token()
		const lifetime = 365 * 24 * 60 * 60
		s.finishExchange(w, r, cookie, lifetime, func() bool {
			old := s.data.Devices
			s.data.Devices = maps.Clone(old)
			name := p.PendingName
			p.PendingName = ""
			p.Challenge, p.Until = "", 0
			s.data.Devices[id] = p
			account := s.data.Devices[householdDevices]
			account.Screens = slices.DeleteFunc(slices.Clone(account.Screens), func(d pairedScreen) bool { return d.Until <= now.Unix() })
			account.Screens = append(account.Screens, pairedScreen{Name: name, AllowStart: p.AllowStart, Profile: id, Hash: secretHash(cookie), Until: now.Unix() + lifetime})
			s.data.Devices[householdDevices] = account
			if err := s.persist(); err != nil {
				s.data.Devices = old
				write(w, 500, map[string]string{"error": "storage failure"})
				return false
			}
			return true
		})
		return true
	}
	return false
}
func (s *Server) findScreen(hash string) (pairedScreen, bool) {
	for _, p := range s.data.Devices {
		for _, d := range p.Screens {
			if d.Hash == hash && d.Until > time.Now().Unix() {
				return d, true
			}
		}
	}
	return pairedScreen{}, false
}
func (s *Server) deviceStatus(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var screen pairedScreen
	var paired bool
	if c, err := r.Cookie("montessori_viewer"); err == nil {
		screen, paired = s.findScreen(secretHash(c.Value))
	}
	canStart := paired && screen.AllowStart && len(s.data.Profiles) > 0 && s.data.Account != nil
	credential := ""
	if canStart {
		credential = "password"
		if s.data.Account.PINHash != "" {
			credential = "pin"
		}
	}
	choices := []map[string]string{}
	if canStart {
		for _, p := range s.data.Profiles {
			choices = append(choices, map[string]string{"id": p.ID, "name": p.Name, "avatar": p.Avatar})
		}
	}
	write(w, 200, map[string]any{"screen": screen.Name, "profile": screen.Profile, "profiles": choices, "allow_start": canStart, "credential": credential, "paired": paired, "active": paired && active(s.data.Viewing[screen.Profile], time.Now())})
}

// A parent at the screen can start a session for any child with the parent
// PIN, or with the parent password when no PIN is set. Choosing a child also
// makes this screen show that child.
func (s *Server) deviceStart(w http.ResponseWriter, r *http.Request) {
	var input struct {
		PIN      string `json:"pin"`
		Password string `json:"password"`
		Profile  string `json:"profile"`
		Mode     string `json:"mode"`
		Minutes  int    `json:"minutes"`
	}
	if !readInput(w, r, &input) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	cookie, err := r.Cookie("montessori_viewer")
	if err != nil {
		write(w, 403, map[string]string{"error": "Pair this screen first."})
		return
	}
	hash := secretHash(cookie.Value)
	screen, ok := s.findScreen(hash)
	if input.Profile == "" {
		input.Profile = screen.Profile
	}
	profile, known := s.profile(input.Profile)
	if !ok || !screen.AllowStart || s.data.Account == nil {
		write(w, 403, map[string]string{"error": "Starting on this screen is turned off. You can turn it on under Screens on the dashboard."})
		return
	}
	if !known {
		write(w, 400, map[string]string{"error": "Choose who is watching."})
		return
	}
	if input.Mode == "" {
		input.Mode = "one_video"
	}
	if !slices.Contains([]string{"one_video", "duration"}, input.Mode) || (input.Mode == "duration" && (input.Minutes < 5 || input.Minutes > 240)) {
		write(w, 400, map[string]string{"error": "Choose one video, or 5 to 240 minutes."})
		return
	}
	if !s.checkStart(w, input.PIN, input.Password) {
		return
	}
	before := s.data
	if profile.ID != screen.Profile {
		s.data.Devices = maps.Clone(before.Devices)
		for key, pairing := range s.data.Devices {
			pairing.Screens = slices.Clone(pairing.Screens)
			for i := range pairing.Screens {
				if pairing.Screens[i].Hash == hash {
					pairing.Screens[i].Profile = profile.ID
				}
			}
			s.data.Devices[key] = pairing
		}
	}
	now := time.Now()
	if active(s.data.Viewing[profile.ID], now) {
		if s.saveOrRestore(w, before) {
			write(w, 200, map[string]bool{"active": true})
		}
		return
	}
	v := Viewing{Profile: profile.ID, Mode: input.Mode, Rotation: token()[:12]}
	if input.Mode == "one_video" {
		v.Last = true
	} else {
		v.Deadline = now.Add(time.Duration(input.Minutes) * time.Minute).UnixMilli()
	}
	if err := s.applyPolicy(&v, profile.Policy, now); err != nil {
		s.data = before
		write(w, 409, map[string]string{"error": err.Error()})
		return
	}
	if !s.setViewing(w, profile.ID, &v) {
		s.data = before
		return
	}
	write(w, 201, map[string]bool{"active": true})
}

// Called with the household lock held. Count attempts across paired screens.
func (s *Server) checkStartPIN(w http.ResponseWriter, pin string) bool {
	return s.checkStart(w, pin, "")
}

// The parent PIN when one is set, otherwise the parent password. Both share
// one attempt limit across paired screens.
func (s *Server) checkStart(w http.ResponseWriter, pin, password string) bool {
	const key = "parent-start-pin"
	now := time.Now()
	attempt := s.data.Attempts[key]
	if attempt.Until <= now.Unix() {
		attempt = loginAttempts{}
	}
	if attempt.Count >= 5 {
		write(w, 429, map[string]string{"error": "Try again in five minutes."})
		return false
	}
	if s.data.Account != nil && s.data.Account.PINHash != "" && pin != "" && validPIN(pin) && subtle.ConstantTimeCompare([]byte(digest(pin, "pin:"+s.data.Account.Salt)), []byte(s.data.Account.PINHash)) == 1 {
		return true
	}
	usePassword := s.data.Account != nil && s.data.Account.PINHash == ""
	if usePassword && password != "" && len(password) <= 1024 && subtle.ConstantTimeCompare([]byte(digest(password, s.data.Account.Salt)), []byte(s.data.Account.Hash)) == 1 {
		return true
	}
	before := s.data.Attempts
	s.data.Attempts = maps.Clone(before)
	if s.data.Attempts == nil {
		s.data.Attempts = map[string]loginAttempts{}
	}
	attempt.Count++
	attempt.Until = now.Add(5 * time.Minute).Unix()
	s.data.Attempts[key] = attempt
	if err := s.persist(); err != nil {
		s.data.Attempts = before
		write(w, 500, map[string]string{"error": "Storage failure."})
		return false
	}
	if usePassword {
		write(w, 403, map[string]string{"error": "That isn’t the parent password."})
	} else {
		write(w, 403, map[string]string{"error": "That isn’t the parent PIN."})
	}
	return false
}
