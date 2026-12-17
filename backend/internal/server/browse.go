package server

import (
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type browseFolder struct {
	Name   string `json:"name"`
	Videos int    `json:"videos"`
	// More is true when Montessori stopped counting early, so Videos is a floor.
	More bool `json:"more,omitempty"`
}

// videoCounter counts videos under folders for the folder picker, within a
// budget so a huge drive can't hold up the page.
type videoCounter struct {
	fsys     fs.FS
	left     int
	deadline time.Time
}

func (c *videoCounter) count(dir string, nested bool) (int, bool) {
	videos, more := 0, false
	_ = fs.WalkDir(c.fsys, dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		c.left--
		if c.left <= 0 || time.Now().After(c.deadline) {
			more = true
			return fs.SkipAll
		}
		if d.IsDir() {
			if path != dir && (!nested || strings.HasPrefix(d.Name(), ".")) {
				return fs.SkipDir
			}
			return nil
		}
		if d.Type().IsRegular() && contentType(path) != "" {
			videos++
		}
		return nil
	})
	return videos, more
}

// browseMedia lists the folders inside a place with how many videos each
// holds, so a parent can see which folder has their videos before choosing it.
// Looking changes nothing: choosing goes through media/places and library-folder.
func (s *Server) browseMedia(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	ok := s.authorized(r)
	desktop := s.desktop != nil
	s.mu.Unlock()
	if !ok {
		write(w, 401, map[string]string{"error": "Sign in as a parent."})
		return
	}
	current := os.Getenv("MONTESSORI_MEDIA_DIR")
	where := r.URL.Query().Get("place")
	if where == "" || !desktop {
		where = current
	} else {
		where = filepath.Clean(where)
		if where != current && !slices.ContainsFunc(computerPlaces(), func(p place) bool { return p.Path == where }) {
			write(w, 400, map[string]string{"error": "Choose one of the places listed."})
			return
		}
	}
	root, err := os.OpenRoot(where)
	if err != nil {
		write(w, 400, map[string]string{"error": "Montessori can't open that place. Check the drive is plugged in."})
		return
	}
	defer root.Close()
	path := defaultFolder(r.URL.Query().Get("path"))
	if !libraryDirectory(root, path) {
		write(w, 400, map[string]string{"error": "That folder isn't there any more. Choose another."})
		return
	}
	entries, err := fs.ReadDir(root.FS(), path)
	if err != nil {
		write(w, 400, map[string]string{"error": "Montessori can't read this folder. Your computer may not allow it."})
		return
	}
	counter := &videoCounter{fsys: root.FS(), left: 40000, deadline: time.Now().Add(2 * time.Second)}
	here, _ := counter.count(path, false)
	folders := []browseFolder{}
	total, totalMore := here, false
	for _, entry := range entries {
		name := entry.Name()
		if !entry.IsDir() || strings.HasPrefix(name, ".") || strings.Contains(name, "\\") {
			continue
		}
		child := name
		if path != "." {
			child = path + "/" + name
		}
		n, more := counter.count(child, true)
		folders = append(folders, browseFolder{Name: name, Videos: n, More: more})
		total += n
		totalMore = totalMore || more
	}
	slices.SortFunc(folders, func(a, b browseFolder) int {
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	write(w, 200, map[string]any{"place": where, "path": path, "folders": folders, "here": here, "videos": total, "more": totalMore})
}
