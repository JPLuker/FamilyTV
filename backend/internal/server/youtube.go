package server

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// Videos a parent adds from YouTube live in their own writable folder.
// Library paths that start with this prefix are read from MONTESSORI_DOWNLOAD_DIR
// instead of the read-only media folder.
const downloadPrefix = "@youtube/"

const (
	maxPlaylistVideos = 25
	maxDownloadJobs   = 20
	// maxPastedLinks is only a guard against a runaway paste. Every link in
	// a list waits its turn; one video downloads at a time.
	maxPastedLinks  = 1000
	downloadTimeout = 3 * time.Hour
)

var (
	youtubeVideoID    = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)
	youtubePlaylistID = regexp.MustCompile(`^[A-Za-z0-9_-]{10,64}$`)
)

type downloadJob struct {
	ID       string   `json:"id"`
	Link     string   `json:"link"`
	Kind     string   `json:"kind"`
	State    string   `json:"state"`
	Imported int      `json:"imported"`
	Skipped  int      `json:"skipped"`
	Failed   int      `json:"failed"`
	Titles   []string `json:"titles,omitempty"`
	Error    string   `json:"error,omitempty"`
	Started  int64    `json:"started,omitempty"`
	Finished int64    `json:"finished,omitempty"`
	// What the parent sees while it runs: the video's name, how far along it is,
	// and for a playlist which video of how many.
	Title   string  `json:"title,omitempty"`
	Percent float64 `json:"percent"`
	ETA     int     `json:"eta,omitempty"`
	Index   int     `json:"index,omitempty"`
	Count   int     `json:"count,omitempty"`
	Saving  bool    `json:"saving,omitempty"`
	// Children the parent approved these videos for when adding the link.
	Profiles []string `json:"profiles,omitempty"`
	source   string
}

type Downloader struct {
	ctx    context.Context
	insert func(context.Context, Media, bool) (int, error)
	mu     sync.Mutex
	jobs   []*downloadJob
	// Links wait here in the order they were added. wake says one was added.
	waiting []*downloadJob
	wake    chan struct{}
	// The links added since the queue was last empty, counted for one
	// progress bar.
	batch downloadBatch
}

type downloadBatch struct {
	Total    int `json:"total"`
	Finished int `json:"finished"`
	Failed   int `json:"failed"`
	// Videos added to the library, and ones that were already there.
	Added    int               `json:"added"`
	Skipped  int               `json:"skipped"`
	Problems []downloadProblem `json:"problems,omitempty"`
}

type downloadProblem struct {
	Link   string `json:"link"`
	Reason string `json:"reason"`
}

const maxBatchProblems = 100

func newDownloader(ctx context.Context, insert func(context.Context, Media, bool) (int, error)) *Downloader {
	d := &Downloader{ctx: ctx, insert: insert, wake: make(chan struct{}, 1)}
	go d.work()
	return d
}

func downloadDir() string { return os.Getenv("MONTESSORI_DOWNLOAD_DIR") }

func ytdlpPath() string {
	if p := os.Getenv("MONTESSORI_YTDLP"); p != "" {
		return p
	}
	return "yt-dlp"
}

// Why downloads are off, in words a parent can act on, or "" when they work.
func downloadsOff() string {
	dir := downloadDir()
	if dir == "" {
		return "YouTube downloads are off on this server. Set MONTESSORI_DOWNLOAD_DIR to a writable folder."
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return "The downloads folder is missing. Check MONTESSORI_DOWNLOAD_DIR."
	}
	if _, err := exec.LookPath(ytdlpPath()); err != nil {
		return "Adding videos from YouTube needs a free tool called yt-dlp, and it isn’t on this computer yet. You can turn YouTube off under Setup choices."
	}
	return ""
}

// Rebuild the link from its video or playlist id, so nothing else the parent
// pasted reaches yt-dlp.
func youtubeLink(raw string) (string, string, error) {
	bad := errors.New("Paste a YouTube link to one video or a playlist.")
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || u.Port() != "" {
		return "", "", bad
	}
	host := strings.ToLower(u.Hostname())
	q := u.Query()
	video := ""
	switch host {
	case "youtu.be":
		video = strings.Trim(u.Path, "/")
	case "youtube.com", "www.youtube.com", "m.youtube.com", "music.youtube.com":
		switch {
		case u.Path == "/watch":
			video = q.Get("v")
		case u.Path == "/playlist":
			list := q.Get("list")
			if !youtubePlaylistID.MatchString(list) {
				return "", "", bad
			}
			return "https://www.youtube.com/playlist?list=" + list, "playlist", nil
		case strings.HasPrefix(u.Path, "/shorts/"), strings.HasPrefix(u.Path, "/live/"), strings.HasPrefix(u.Path, "/embed/"):
			parts := strings.Split(strings.Trim(u.Path, "/"), "/")
			if len(parts) == 2 {
				video = parts[1]
			}
		}
	default:
		return "", "", bad
	}
	if !youtubeVideoID.MatchString(video) {
		return "", "", bad
	}
	return "https://www.youtube.com/watch?v=" + video, "video", nil
}

func (d *Downloader) add(link, kind string, profiles []string) (downloadJob, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, j := range d.jobs {
		if j.source == link && (j.State == "waiting" || j.State == "downloading") {
			return downloadJob{}, errors.New("That link is already downloading.")
		}
	}
	if !slices.ContainsFunc(d.jobs, func(j *downloadJob) bool { return j.State == "waiting" || j.State == "downloading" }) {
		d.batch = downloadBatch{}
	}
	d.batch.Total++
	job := &downloadJob{ID: token()[:12], Link: link, Kind: kind, State: "waiting", Percent: -1, Profiles: profiles, source: link}
	d.jobs = append([]*downloadJob{job}, d.jobs...)
	if len(d.jobs) > maxDownloadJobs {
		kept := d.jobs[:0]
		for i, j := range d.jobs {
			if i < maxDownloadJobs || j.State == "waiting" || j.State == "downloading" {
				kept = append(kept, j)
			}
		}
		d.jobs = kept
	}
	d.waiting = append(d.waiting, job)
	select {
	case d.wake <- struct{}{}:
	default:
	}
	return *job, nil
}

func (d *Downloader) progress() downloadBatch {
	d.mu.Lock()
	defer d.mu.Unlock()
	b := d.batch
	b.Problems = slices.Clone(d.batch.Problems)
	return b
}

func (d *Downloader) list() []downloadJob {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := make([]downloadJob, 0, len(d.jobs))
	for _, j := range d.jobs {
		c := *j
		c.Titles = append([]string(nil), j.Titles...)
		c.Profiles = append([]string(nil), j.Profiles...)
		out = append(out, c)
	}
	return out
}

func (d *Downloader) work() {
	for {
		d.mu.Lock()
		var job *downloadJob
		if len(d.waiting) > 0 {
			job, d.waiting = d.waiting[0], d.waiting[1:]
		}
		d.mu.Unlock()
		if job != nil {
			d.run(job)
			continue
		}
		select {
		case <-d.ctx.Done():
			return
		case <-d.wake:
		}
	}
}

func (d *Downloader) update(job *downloadJob, change func(*downloadJob)) {
	d.mu.Lock()
	defer d.mu.Unlock()
	change(job)
}

func (d *Downloader) run(job *downloadJob) {
	d.update(job, func(j *downloadJob) { j.State = "downloading"; j.Started = time.Now().UnixMilli() })
	err := d.download(job)
	d.update(job, func(j *downloadJob) {
		j.Finished = time.Now().UnixMilli()
		j.State = "done"
		j.Saving = false
		j.ETA = 0
		if err != nil {
			j.State = "failed"
			j.Error = err.Error()
		} else if j.Imported+j.Skipped == 0 {
			j.State = "failed"
			if j.Error == "" {
				j.Error = "YouTube sent no video for that link."
			}
		}
		d.batch.Finished++
		d.batch.Added += j.Imported
		d.batch.Skipped += j.Skipped
		if j.State == "failed" {
			d.batch.Failed++
			if len(d.batch.Problems) < maxBatchProblems {
				d.batch.Problems = append(d.batch.Problems, downloadProblem{j.Link, j.Error})
			}
		}
	})
}

func (d *Downloader) download(job *downloadJob) error {
	if off := downloadsOff(); off != "" {
		return errors.New(off)
	}
	dir := downloadDir()
	ctx, cancel := context.WithTimeout(d.ctx, downloadTimeout)
	defer cancel()
	args := []string{
		"--ignore-config", "--no-overwrites", "--no-mtime", "--no-simulate",
		"--progress", "--newline", "--progress-template", "download:" + progressTemplate,
		"--restrict-filenames", "--match-filter", "!is_live",
		"--max-filesize", "4G",
		"-f", "bv*[vcodec^=avc1][height<=1080]+ba[acodec^=mp4a]/b[ext=mp4][height<=1080]/bv*[height<=1080]+ba/b",
		"--merge-output-format", "mp4",
		"--write-subs", "--sub-langs", "en,en-US,en-GB", "--sub-format", "vtt",
		"--write-info-json", "--no-write-playlist-metafiles",
		"-P", dir, "-P", "temp:" + filepath.Join(dir, ".partial"),
		"-o", "%(id)s.%(ext)s",
		"--print", "video:" + titleMark + "%(id)s %(playlist_index|0)s %(n_entries|0)s %(title)s",
		"--print", "after_move:%(id)s",
	}
	if job.Kind == "playlist" {
		args = append(args, "--yes-playlist", "--playlist-end", strconv.Itoa(maxPlaylistVideos))
	} else {
		args = append(args, "--no-playlist")
	}
	args = append(args, "--", job.source)
	cmd := exec.CommandContext(ctx, ytdlpPath(), args...)
	cmd.Dir = dir
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + filepath.Join(dir, ".partial"), "LANG=C.UTF-8"}
	var stderr strings.Builder
	log := &limitedWriter{w: &stderr, left: 16 << 10}
	errPipe, err := cmd.StderrPipe()
	if err != nil {
		return errors.New("Could not start yt-dlp.")
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return errors.New("Could not start yt-dlp.")
	}
	if err = cmd.Start(); err != nil {
		return errors.New("Could not start yt-dlp.")
	}
	// Progress lines go to standard error when yt-dlp is quiet, and to standard
	// output otherwise, so both are read the same way.
	readDone := make(chan struct{})
	go func() {
		defer close(readDone)
		lines := bufio.NewScanner(errPipe)
		lines.Buffer(make([]byte, 0, 4096), 64<<10)
		for lines.Scan() {
			if !d.progressLine(job, lines.Text()) {
				_, _ = log.Write(append(lines.Bytes(), '\n'))
			}
		}
		_, _ = io.Copy(io.Discard, errPipe)
	}()
	lines := bufio.NewScanner(out)
	lines.Buffer(make([]byte, 0, 4096), 64<<10)
	for lines.Scan() {
		line := lines.Text()
		if d.progressLine(job, line) {
			continue
		}
		id := strings.TrimSpace(line)
		if !youtubeVideoID.MatchString(id) {
			continue
		}
		d.update(job, func(j *downloadJob) { j.Saving = true; j.Percent = 100; j.ETA = 0 })
		d.importVideo(ctx, job, dir, id)
		d.update(job, func(j *downloadJob) { j.Saving = false })
	}
	_, _ = io.Copy(io.Discard, out)
	<-readDone
	err = cmd.Wait()
	d.mu.Lock()
	got := job.Imported + job.Skipped
	d.mu.Unlock()
	if ctx.Err() == context.DeadlineExceeded {
		return errors.New("The download took over 3 hours and was stopped.")
	}
	if err != nil && got == 0 {
		return errors.New(ytdlpProblem(stderr.String()))
	}
	if err != nil {
		d.update(job, func(j *downloadJob) { j.Error = "Some videos in the playlist could not be downloaded." })
	}
	return nil
}

const (
	progressMark     = "MONTESSORI-PROGRESS "
	titleMark        = "MONTESSORI-TITLE "
	progressTemplate = progressMark + "%(progress.downloaded_bytes)s %(progress.total_bytes)s %(progress.total_bytes_estimate)s %(progress.eta)s"
)

// Reads one of the lines Montessori asked yt-dlp to print. It reports whether
// the line was one of them, so other lines can still explain a failure.
func (d *Downloader) progressLine(job *downloadJob, line string) bool {
	line = strings.TrimSpace(line)
	if rest, ok := strings.CutPrefix(line, titleMark); ok {
		parts := strings.SplitN(rest, " ", 4)
		if len(parts) < 4 || !youtubeVideoID.MatchString(parts[0]) {
			return true
		}
		index, _ := strconv.Atoi(parts[1])
		count, _ := strconv.Atoi(parts[2])
		title := strings.TrimSpace(parts[3])
		if len([]rune(title)) > 200 {
			title = string([]rune(title)[:200])
		}
		d.update(job, func(j *downloadJob) {
			j.Title, j.Percent, j.ETA, j.Saving = title, 0, 0, false
			if index > 0 && count >= index {
				j.Index, j.Count = index, min(count, maxPlaylistVideos)
			}
		})
		return true
	}
	rest, ok := strings.CutPrefix(line, progressMark)
	if !ok {
		return false
	}
	f := strings.Fields(rest)
	if len(f) < 4 {
		return true
	}
	number := func(s string) float64 {
		v, err := strconv.ParseFloat(s, 64)
		if err != nil || v < 0 {
			return -1
		}
		return v
	}
	done, total := number(f[0]), number(f[1])
	if total <= 0 {
		total = number(f[2])
	}
	eta := number(f[3])
	d.update(job, func(j *downloadJob) {
		if done >= 0 && total > 0 {
			j.Percent = min(100, float64(int(done/total*1000))/10)
		}
		j.ETA = 0
		if eta >= 0 && eta < 24*3600 {
			j.ETA = int(eta)
		}
	})
	return true
}

func ytdlpProblem(log string) string {
	l := strings.ToLower(log)
	switch {
	case strings.Contains(l, "private video"), strings.Contains(l, "sign in"), strings.Contains(l, "members-only"):
		return "YouTube needs a sign-in for that video, so it can't be downloaded here."
	case strings.Contains(l, "max-filesize"), strings.Contains(l, "larger than max"):
		return "That video is over 4 GB."
	case strings.Contains(l, "no space left"):
		return "The downloads folder is full."
	case strings.Contains(l, "unavailable"), strings.Contains(l, "removed"):
		return "YouTube says that video is unavailable."
	}
	return "yt-dlp could not download that link. If YouTube changed something, rebuilding Montessori gets a newer yt-dlp."
}

type limitedWriter struct {
	w    io.Writer
	left int
}

func (l *limitedWriter) Write(b []byte) (int, error) {
	n := len(b)
	if l.left > 0 {
		k := min(n, l.left)
		_, _ = l.w.Write(b[:k])
		l.left -= k
	}
	return n, nil
}

// Keep only what Montessori reads, so the sidecar stays small and carries no links.
func slimInfo(path string) {
	b, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var full map[string]any
	if json.Unmarshal(b, &full) != nil {
		_ = os.Remove(path)
		return
	}
	keep := map[string]any{}
	for _, k := range []string{"id", "title", "channel", "uploader", "playlist", "playlist_title", "playlist_index", "categories", "language", "license"} {
		if v, ok := full[k]; ok {
			keep[k] = v
		}
	}
	if b, err = json.Marshal(keep); err == nil {
		_ = os.WriteFile(path, b, 0644)
	}
}

func (d *Downloader) importVideo(ctx context.Context, job *downloadJob, dir, id string) {
	var file string
	for _, ext := range []string{".mp4", ".mkv", ".webm"} {
		if info, err := os.Stat(filepath.Join(dir, id+ext)); err == nil && info.Mode().IsRegular() {
			file = id + ext
			break
		}
	}
	failed := func() { d.update(job, func(j *downloadJob) { j.Failed++ }) }
	if file == "" {
		failed()
		return
	}
	slimInfo(filepath.Join(dir, id+".info.json"))
	for _, lang := range []string{"en", "en-US", "en-GB"} {
		if os.Rename(filepath.Join(dir, id+"."+lang+".vtt"), filepath.Join(dir, id+".vtt")) == nil {
			break
		}
	}
	m, status, err := prepareMedia(ctx, downloadPrefix+file, "")
	if err == nil {
		d.mu.Lock()
		m.Review.Profiles = slices.Clone(job.Profiles)
		d.mu.Unlock()
		status, err = d.insert(ctx, m, false)
	}
	d.update(job, func(j *downloadJob) {
		switch {
		case status == 201:
			j.Imported++
			j.Titles = append(j.Titles, m.Title)
		case status == 409:
			j.Skipped++
		default:
			j.Failed++
		}
	})
}

// Remove a downloaded video's files when a parent removes it from the library.
func removeDownload(path string) {
	rest, ok := strings.CutPrefix(path, downloadPrefix)
	dir := downloadDir()
	if !ok || dir == "" || strings.Contains(rest, "/") || !filepath.IsLocal(rest) {
		return
	}
	stem := strings.TrimSuffix(rest, filepath.Ext(rest))
	for _, name := range []string{rest, stem + ".vtt", stem + ".info.json"} {
		_ = os.Remove(filepath.Join(dir, name))
	}
}

func (s *Server) youtubeDownloads(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	authorized := s.authorized(r)
	turnedOn := s.features().YouTube
	s.mu.Unlock()
	if !authorized {
		write(w, 401, map[string]string{"error": "authentication required"})
		return
	}
	d := s.downloads
	off := downloadsOff()
	if !turnedOn {
		off = "Adding videos from YouTube is turned off. You can turn it on under Setup choices."
	}
	if d == nil && off == "" {
		off = "YouTube downloads are unavailable."
	}
	if r.Method == http.MethodPost {
		if off != "" {
			write(w, 503, map[string]string{"error": off})
			return
		}
		var input struct {
			Link     string   `json:"link"`
			Links    []string `json:"links"`
			Profiles []string `json:"profiles"`
			// The parent ticked the box saying they have the right to keep these videos.
			AcceptRights bool `json:"accept_rights"`
		}
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
		dec.DisallowUnknownFields()
		if dec.Decode(&input) != nil || (input.Link == "") == (len(input.Links) == 0) {
			write(w, 400, map[string]string{"error": "Paste a YouTube link to one video or a playlist."})
			return
		}
		if msg := s.youtubeRights(input.AcceptRights); msg != "" {
			write(w, 400, map[string]any{"error": msg, "needs_rights": true})
			return
		}
		profiles, bad := s.approvableProfiles(input.Profiles)
		if bad != "" {
			write(w, 400, map[string]string{"error": bad})
			return
		}
		if input.Link != "" {
			link, kind, err := youtubeLink(input.Link)
			if err != nil {
				write(w, 400, map[string]string{"error": err.Error()})
				return
			}
			job, err := d.add(link, kind, profiles)
			if err != nil {
				write(w, 409, map[string]string{"error": err.Error()})
				return
			}
			write(w, 202, map[string]any{"job": job, "playlist_limit": maxPlaylistVideos})
			return
		}
		// A pasted list: add every YouTube link in it, once each, and say
		// which lines were skipped and why.
		if len(input.Links) > maxPastedLinks {
			write(w, 400, map[string]string{"error": fmt.Sprintf("That's more than %d links. Paste them in a few goes.", maxPastedLinks)})
			return
		}
		type skip struct {
			Link   string `json:"link"`
			Reason string `json:"reason"`
		}
		added, skipped, seen := []downloadJob{}, []skip{}, map[string]bool{}
		for _, raw := range input.Links {
			raw = strings.TrimSpace(raw)
			if raw == "" {
				continue
			}
			shown := raw
			if utf8.RuneCountInString(shown) > 120 {
				shown = string([]rune(shown)[:120]) + "…"
			}
			link, kind, err := youtubeLink(raw)
			if err != nil {
				skipped = append(skipped, skip{shown, err.Error()})
				continue
			}
			if seen[link] {
				continue
			}
			seen[link] = true
			job, err := d.add(link, kind, profiles)
			if err != nil {
				skipped = append(skipped, skip{shown, err.Error()})
				continue
			}
			added = append(added, job)
		}
		if len(added) == 0 {
			// Nothing to add: say why in one line, not once per link.
			msg := "None of those lines were YouTube links that could be added."
			if len(skipped) == 0 {
				msg = "Paste at least one YouTube link first."
			} else if !slices.ContainsFunc(skipped, func(k skip) bool { return k.Reason != skipped[0].Reason }) {
				msg = skipped[0].Reason
			}
			write(w, 400, map[string]any{"error": msg, "jobs": added, "skipped": skipped})
			return
		}
		write(w, 202, map[string]any{"jobs": added, "skipped": skipped, "playlist_limit": maxPlaylistVideos})
		return
	}
	jobs := []downloadJob{}
	var batch downloadBatch
	if d != nil {
		jobs = d.list()
		batch = d.progress()
	}
	s.mu.Lock()
	rights := s.data.YouTubeRightsAt != 0
	s.mu.Unlock()
	write(w, 200, map[string]any{"available": off == "", "reason": off, "jobs": jobs, "playlist_limit": maxPlaylistVideos, "rights_accepted": rights, "batch": batch})
}

// youtubeRights records the parent's tick the first time, and says what to
// do when it's needed and missing. It returns "" when downloads may go ahead.
func (s *Server) youtubeRights(accept bool) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.data.YouTubeRightsAt != 0 {
		return ""
	}
	if !accept {
		return "Tick the box to say you have the right to keep these videos."
	}
	s.data.YouTubeRightsAt = time.Now().UnixMilli()
	if err := s.persist(); err != nil {
		s.data.YouTubeRightsAt = 0
		return "Montessori couldn't save that. Try again."
	}
	return ""
}

// The children a parent may approve videos for: real children, not a
// watch-together profile, at most 20, no repeats.
func (s *Server) approvableProfiles(ids []string) ([]string, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(ids) > 20 {
		return nil, "Choose up to 20 children."
	}
	out := []string{}
	for _, id := range ids {
		p, ok := s.profile(id)
		if !ok {
			return nil, "A child you chose no longer exists. Reload the page."
		}
		if p.Kind == "together" {
			return nil, "Approve videos for each child. A watch-together profile uses their approvals."
		}
		if !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	slices.Sort(out)
	return out, ""
}
