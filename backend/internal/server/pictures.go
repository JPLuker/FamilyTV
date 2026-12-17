package server

import (
	"bytes"
	"errors"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// FactPicture is a real photo or drawing a parent added to a fact, with who
// made it and the license that lets the family use it. Montessori ships none.
type FactPicture struct {
	File    string `json:"file"`
	Type    string `json:"type"`
	Shows   string `json:"shows"`
	Credit  string `json:"credit"`
	License string `json:"license"`
	Source  string `json:"source,omitempty"`
	Version string `json:"version"`
}

// The part of a picture that screens see. The file name stays on the server.
type pictureView struct {
	Shows   string `json:"shows"`
	Credit  string `json:"credit"`
	License string `json:"license"`
	Source  string `json:"source,omitempty"`
	Version string `json:"version"`
}

var pictureLicenses = map[string]string{
	"own":           "Our own picture",
	"public-domain": "Public domain",
	"cc0":           "CC0",
	"cc-by":         "CC BY",
	"cc-by-sa":      "CC BY-SA",
	"permission":    "Used with permission",
	"unsplash":      "Unsplash License",
}

const maxPictureBytes = 3 << 20

func pictureDir() string {
	if dir := downloadDir(); dir != "" {
		return filepath.Join(dir, "fact-pictures")
	}
	return ""
}

func (p FactPicture) view() *pictureView {
	return &pictureView{Shows: p.Shows, Credit: p.Credit, License: pictureLicenses[p.License], Source: p.Source, Version: p.Version}
}

// pictured adds picture details to each fact that has one.
func (s *Server) pictured(facts []Fact) []Fact {
	if len(s.data.FactPictures) == 0 {
		return facts
	}
	for i := range facts {
		if p, ok := s.data.FactPictures[facts[i].ID]; ok {
			facts[i].Picture = p.view()
		}
	}
	return facts
}

func cleanPicture(p FactPicture) (FactPicture, string) {
	p.Shows, p.Credit, p.Source = strings.TrimSpace(p.Shows), strings.TrimSpace(p.Credit), strings.TrimSpace(p.Source)
	switch {
	case p.Shows == "" || len([]rune(p.Shows)) > 40:
		return p, "Say what the picture shows in 1 to 40 characters, like Saturn."
	case p.Credit == "" || len([]rune(p.Credit)) > 120:
		return p, "Say who took or made the picture, in up to 120 characters."
	case pictureLicenses[p.License] == "":
		return p, "Choose the picture's license."
	}
	if p.Source != "" {
		u, err := url.Parse(p.Source)
		if err != nil || len(p.Source) > 500 || u.Scheme != "https" || u.Host == "" {
			return p, "The picture's source must be a web address starting with https://."
		}
	}
	return p, ""
}

// pictureType checks the bytes, not the file name: only real JPEG and PNG
// images of a sensible size are kept.
func pictureType(b []byte) (string, string) {
	cfg, format, err := image.DecodeConfig(bytes.NewReader(b))
	if err != nil || (format != "jpeg" && format != "png") {
		return "", ""
	}
	if cfg.Width < 64 || cfg.Height < 64 || cfg.Width > 8000 || cfg.Height > 8000 {
		return "", ""
	}
	if format == "jpeg" {
		return "image/jpeg", ".jpg"
	}
	return "image/png", ".png"
}

// factPicture adds, replaces or removes a fact's picture. The upload is a form
// with the image in "picture" and its details in "shows", "credit", "license"
// and "source".
func (s *Server) factPicture(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.parentOnly(w, r) {
		return
	}
	id := r.PathValue("id")
	if _, ok := s.findFact(id); !ok {
		write(w, 404, map[string]string{"error": "Fact not found."})
		return
	}
	old, had := s.data.FactPictures[id]
	if r.Method == http.MethodGet {
		if !had {
			http.NotFound(w, r)
			return
		}
		servePicture(w, r, old)
		return
	}
	before := s.data
	s.data.FactPictures = map[string]FactPicture{}
	for k, v := range before.FactPictures {
		if k != id {
			s.data.FactPictures[k] = v
		}
	}
	if r.Method == http.MethodDelete {
		if !had {
			write(w, 404, map[string]string{"error": "This fact has no picture."})
			return
		}
		if s.saveOrRestore(w, before) {
			removePicture(old)
			write(w, 200, map[string]bool{"removed": true})
		}
		return
	}
	dir := pictureDir()
	if dir == "" {
		write(w, 503, map[string]string{"error": "Pictures need a writable folder. Set MONTESSORI_DOWNLOAD_DIR."})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxPictureBytes+64<<10)
	if err := r.ParseMultipartForm(maxPictureBytes + 32<<10); err != nil {
		write(w, 400, map[string]string{"error": "Choose a JPEG or PNG picture of up to 3 MB."})
		return
	}
	defer r.MultipartForm.RemoveAll()
	p, problem := cleanPicture(FactPicture{Shows: r.FormValue("shows"), Credit: r.FormValue("credit"), License: r.FormValue("license"), Source: r.FormValue("source")})
	if problem != "" {
		write(w, 400, map[string]string{"error": problem})
		return
	}
	file, _, err := r.FormFile("picture")
	var b []byte
	if err == nil {
		b, err = io.ReadAll(io.LimitReader(file, maxPictureBytes+1))
		file.Close()
	}
	switch {
	case errors.Is(err, http.ErrMissingFile) && had:
		// Only the details changed; keep the same file.
		p.File, p.Type, p.Version = old.File, old.Type, token()[:8]
	case err != nil || len(b) > maxPictureBytes:
		write(w, 400, map[string]string{"error": "Choose a JPEG or PNG picture of up to 3 MB."})
		return
	default:
		kind, ext := pictureType(b)
		if kind == "" {
			write(w, 400, map[string]string{"error": "That file isn't a JPEG or PNG picture, or it's smaller than 64 pixels."})
			return
		}
		if err = os.MkdirAll(dir, 0750); err != nil {
			write(w, 500, map[string]string{"error": "Could not save the picture."})
			return
		}
		p.File, p.Type, p.Version = token()[:20]+ext, kind, token()[:8]
		if err = os.WriteFile(filepath.Join(dir, p.File), b, 0640); err != nil {
			write(w, 500, map[string]string{"error": "Could not save the picture."})
			return
		}
	}
	s.data.FactPictures[id] = p
	if !s.saveOrRestore(w, before) {
		if p.File != old.File {
			removePicture(p)
		}
		return
	}
	if had && old.File != p.File {
		removePicture(old)
	}
	write(w, 200, map[string]any{"picture": p.view()})
}

func removePicture(p FactPicture) {
	if dir := pictureDir(); dir != "" && p.File != "" && filepath.IsLocal(p.File) && !strings.Contains(p.File, "/") {
		_ = os.Remove(filepath.Join(dir, p.File))
	}
}

func servePicture(w http.ResponseWriter, r *http.Request, p FactPicture) {
	dir := pictureDir()
	if dir == "" || !filepath.IsLocal(p.File) || strings.Contains(p.File, "/") {
		http.NotFound(w, r)
		return
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer root.Close()
	f, err := root.Open(p.File)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", p.Type)
	w.Header().Set("Cache-Control", "private, max-age=86400")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'")
	http.ServeContent(w, r, "", info.ModTime(), f)
}

// viewerFactPicture serves a picture only for a fact this screen's profile can see.
func (s *Server) viewerFactPicture(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	_, profile, ok := s.viewer(r)
	var pic FactPicture
	found := false
	if ok {
		id := r.PathValue("id")
		if slices.ContainsFunc(s.childFacts(profile, "", nil), func(f Fact) bool { return f.ID == id }) {
			pic, found = s.data.FactPictures[id]
		}
	}
	s.mu.Unlock()
	if !found {
		http.NotFound(w, r)
		return
	}
	servePicture(w, r, pic)
}
