package server

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestYouTubeLinksAreRebuiltFromTheirIDs(t *testing.T) {
	good := map[string]string{
		"https://www.youtube.com/watch?v=dQw4w9WgXcQ&t=10s":           "https://www.youtube.com/watch?v=dQw4w9WgXcQ",
		"https://youtu.be/dQw4w9WgXcQ?si=abc":                         "https://www.youtube.com/watch?v=dQw4w9WgXcQ",
		"https://m.youtube.com/shorts/dQw4w9WgXcQ":                    "https://www.youtube.com/watch?v=dQw4w9WgXcQ",
		" http://youtube.com/watch?v=dQw4w9WgXcQ ":                    "https://www.youtube.com/watch?v=dQw4w9WgXcQ",
		"https://www.youtube.com/playlist?list=PLabcdefghij_KLMN-123": "https://www.youtube.com/playlist?list=PLabcdefghij_KLMN-123",
	}
	for in, want := range good {
		if got, _, err := youtubeLink(in); err != nil || got != want {
			t.Error(in, got, err)
		}
	}
	for _, bad := range []string{
		"", "dQw4w9WgXcQ", "ftp://youtube.com/watch?v=dQw4w9WgXcQ",
		"https://youtube.com.example.com/watch?v=dQw4w9WgXcQ",
		"https://user@youtube.com/watch?v=dQw4w9WgXcQ",
		"https://youtube.com:8443/watch?v=dQw4w9WgXcQ",
		"https://www.youtube.com/watch?v=--exec=x",
		"https://www.youtube.com/@channel/videos",
		"https://www.youtube.com/playlist?list=--exec",
		"https://vimeo.com/123456",
		"http://169.254.169.254/latest",
	} {
		if _, _, err := youtubeLink(bad); err == nil {
			t.Error("accepted", bad)
		}
	}
}

// A stand-in for yt-dlp: it writes the files yt-dlp would and prints each id.
const fakeYtdlp = `#!/bin/sh
echo "$@" >> "$FAKE_LOG"
dir=""; link=""; next=""; after=""
for a in "$@"; do
  if [ -n "$after" ]; then link="$a"; fi
  if [ "$a" = "--" ]; then after=1; fi
  if [ "$next" = "P" ] && [ -z "$dir" ]; then case "$a" in temp:*) ;; *) dir="$a";; esac; fi
  next=""; [ "$a" = "-P" ] && next=P
done
case "$link" in
  *v=sign_in_vid) echo "ERROR: [youtube] sign_in_vid: Private video. Sign in if you've been granted access" >&2; exit 1;;
  *playlist*) ids="playlistA01 playlistB02";;
  *) ids="${link##*v=}";;
esac
for id in $ids; do
  echo "MONTESSORI-TITLE $id NA NA Fake title $id"
  echo "MONTESSORI-PROGRESS 5 10 NA 1" >&2
  cat "$FAKE_VIDEO" > "$dir/$id.mp4"; printf '%s' "$id" >> "$dir/$id.mp4"
  printf '{"id":"%s","title":"Fake %s","channel":"Fake Channel","playlist_title":"Fake Playlist","formats":[{"url":"https://example.invalid/x"}]}' "$id" "$id" > "$dir/$id.info.json"
  printf 'WEBVTT\n\n00:00.000 --> 00:01.000\nhello\n' > "$dir/$id.en.vtt"
  echo "$id"
done
`

func waitForJobs(t *testing.T, d *Downloader) []downloadJob {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		jobs := d.list()
		busy := false
		for _, j := range jobs {
			busy = busy || j.State == "waiting" || j.State == "downloading"
		}
		if !busy {
			return jobs
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("downloads did not finish")
	return nil
}

func TestParentAddsYouTubeVideosApprovedForEveryChild(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("requires ffmpeg")
	}
	f := newFactHarness(t)
	work := t.TempDir()
	video := filepath.Join(work, "fixture.mp4")
	if b, err := exec.Command("ffmpeg", "-loglevel", "error", "-f", "lavfi", "-i", "color=c=blue:s=32x32:d=1", "-c:v", "mpeg4", video).CombinedOutput(); err != nil {
		t.Fatal(err, string(b))
	}
	script := filepath.Join(work, "yt-dlp")
	logFile := filepath.Join(work, "log")
	// yt-dlp runs with a bare environment, so the stand-in gets its paths written in.
	body := strings.NewReplacer("$FAKE_VIDEO", video, "$FAKE_LOG", logFile).Replace(fakeYtdlp)
	if err := os.WriteFile(script, []byte(body), 0700); err != nil {
		t.Fatal(err)
	}
	downloads := t.TempDir()
	t.Setenv("MONTESSORI_YTDLP", script)

	// Off until the server has a downloads folder.
	var status struct {
		Available bool
		Reason    string
		Jobs      []downloadJob
	}
	f.ok(f.call("GET", "/api/media/youtube", nil, nil), 401, nil)
	f.ok(f.call("GET", "/api/media/youtube", nil, f.admin), 200, &status)
	if status.Available || !strings.Contains(status.Reason, "MONTESSORI_DOWNLOAD_DIR") {
		t.Fatal("downloads should be off", status)
	}
	f.ok(f.call("POST", "/api/media/youtube", map[string]string{"link": "https://youtu.be/dQw4w9WgXcQ"}, f.admin), 503, nil)

	t.Setenv("MONTESSORI_DOWNLOAD_DIR", downloads)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	f.s.downloads = newDownloader(ctx, func(_ context.Context, m Media, existing bool) (int, error) {
		f.s.mu.Lock()
		defer f.s.mu.Unlock()
		return f.s.storeScanItem(m, existing)
	})
	// The parent ticks a box saying they have the right to keep the videos,
	// once, before the first download.
	var rights struct {
		RightsAccepted bool `json:"rights_accepted"`
		NeedsRights    bool `json:"needs_rights"`
	}
	f.ok(f.call("GET", "/api/media/youtube", nil, f.admin), 200, &rights)
	if rights.RightsAccepted {
		t.Fatal("rights shouldn't be accepted before the parent ticks the box")
	}
	f.ok(f.call("POST", "/api/media/youtube", map[string]string{"link": "https://youtu.be/dQw4w9WgXcQ"}, f.admin), 400, &rights)
	if !rights.NeedsRights || len(f.s.downloads.list()) != 0 {
		t.Fatal("a download started without the tick", rights)
	}
	f.ok(f.call("POST", "/api/media/youtube", map[string]string{"link": "https://example.com/watch?v=dQw4w9WgXcQ"}, f.admin), 400, nil)
	f.ok(f.call("POST", "/api/media/youtube", map[string]string{"link": "https://youtu.be/dQw4w9WgXcQ"}, nil), 401, nil)
	f.ok(f.call("POST", "/api/media/youtube", map[string]any{"link": "https://youtu.be/dQw4w9WgXcQ?si=x", "accept_rights": true}, f.admin), 202, nil)
	f.ok(f.call("GET", "/api/media/youtube", nil, f.admin), 200, &rights)
	if !rights.RightsAccepted || f.s.data.YouTubeRightsAt == 0 {
		t.Fatal("the tick wasn't kept")
	}
	jobs := waitForJobs(t, f.s.downloads)
	if len(jobs) != 1 || jobs[0].State != "done" || jobs[0].Imported != 1 || jobs[0].Titles[0] != "Fake dQw4w9WgXcQ" || jobs[0].Title != "Fake title dQw4w9WgXcQ" || jobs[0].Percent != 100 {
		t.Fatal(jobs)
	}
	args, _ := os.ReadFile(logFile)
	if !strings.Contains(string(args), "--ignore-config") || !strings.Contains(string(args), "--progress-template download:MONTESSORI-PROGRESS") || !strings.Contains(string(args), "--no-playlist -- https://www.youtube.com/watch?v=dQw4w9WgXcQ\n") {
		t.Fatal("yt-dlp should get safe flags and the rebuilt link", string(args))
	}

	var added Media
	for _, m := range f.s.data.Media {
		if m.Path == downloadPrefix+"dQw4w9WgXcQ.mp4" {
			added = m
		}
	}
	if added.ID == "" || added.Metadata.Creator != "Fake Channel" || !added.Captions || len(added.Review.Profiles) != 0 || added.Reviewed {
		t.Fatal("download should be in the library with captions; with no children yet, nobody to approve it for", added)
	}
	info, _ := os.ReadFile(filepath.Join(downloads, "dQw4w9WgXcQ.info.json"))
	if strings.Contains(string(info), "example.invalid") {
		t.Fatal("info sidecar should keep only what Montessori reads", string(info))
	}

	// A playlist adds each video; a second copy of the same link is skipped.
	// Choosing children when adding a link approves the videos for them.
	var child struct{ ID string }
	f.ok(f.call("POST", "/api/profiles", map[string]string{"name": "Robin"}, f.admin), 201, &child)
	// A child added later can watch the YouTube videos already there.
	for _, m := range f.s.data.Media {
		if m.Path == downloadPrefix+"dQw4w9WgXcQ.mp4" && (!m.Reviewed || len(m.Review.Profiles) != 1 || m.Review.Profiles[0] != child.ID) {
			t.Fatal("a new child should be approved for earlier YouTube videos", m.Review)
		}
	}
	f.ok(f.call("POST", "/api/media/youtube", map[string]any{"link": "https://www.youtube.com/playlist?list=PLabcdefghij", "profiles": []string{"nobody"}}, f.admin), 400, nil)
	f.ok(f.call("POST", "/api/media/youtube", map[string]any{"link": "https://www.youtube.com/playlist?list=PLabcdefghij", "profiles": []string{child.ID}}, f.admin), 202, nil)
	waitForJobs(t, f.s.downloads)
	f.ok(f.call("POST", "/api/media/youtube", map[string]string{"link": "https://www.youtube.com/watch?v=dQw4w9WgXcQ"}, f.admin), 202, nil)
	f.ok(f.call("POST", "/api/media/youtube", map[string]string{"link": "https://www.youtube.com/watch?v=sign_in_vid"}, f.admin), 202, nil)
	jobs = waitForJobs(t, f.s.downloads)
	f.ok(f.call("GET", "/api/media/youtube", nil, f.admin), 200, &status)
	if !status.Available || len(status.Jobs) != 4 {
		t.Fatal(status)
	}
	byLink := map[string]downloadJob{}
	for _, j := range jobs {
		byLink[j.Link] = j
	}
	if j := byLink["https://www.youtube.com/playlist?list=PLabcdefghij"]; j.Imported != 2 || !strings.Contains(string(mustRead(t, logFile)), "--playlist-end 25") {
		t.Fatal("playlist", j)
	}
	if j := byLink["https://www.youtube.com/watch?v=sign_in_vid"]; j.State != "failed" || !strings.Contains(j.Error, "sign-in") {
		t.Fatal("private video", j)
	}

	approvedNow := 0
	for _, m := range f.s.data.Media {
		if strings.HasPrefix(m.Path, downloadPrefix+"playlist") && m.Reviewed && len(m.Review.Profiles) == 1 && m.Review.Profiles[0] == child.ID {
			approvedNow++
		}
	}
	if approvedNow != 2 || f.s.data.ApprovalLog[len(f.s.data.ApprovalLog)-1].Target != "Added from YouTube" {
		t.Fatal("playlist videos should be approved for the child chosen when adding the link", approvedNow)
	}
	// Every child is approved, even with nobody chosen: the parent picked the links.
	var sky struct{ ID string }
	f.ok(f.call("POST", "/api/profiles", map[string]string{"name": "Sky"}, f.admin), 201, &sky)
	f.ok(f.call("POST", "/api/media/youtube", map[string]string{"link": "https://youtu.be/ccccccccccc"}, f.admin), 202, nil)
	waitForJobs(t, f.s.downloads)
	for _, m := range f.s.data.Media {
		if isDownload(m) && (!m.Reviewed || len(m.Review.Profiles) != 2) {
			t.Fatal("every YouTube video should be approved for both children", m.Path, m.Review.Profiles)
		}
	}

	// A pasted list adds each YouTube link once and says which lines it skipped.
	var bulk struct {
		Jobs    []downloadJob
		Skipped []struct{ Link, Reason string }
	}
	f.ok(f.call("POST", "/api/media/youtube", map[string]any{"links": []string{
		"https://youtu.be/aaaaaaaaaaa", "", "https://vimeo.com/1", " https://www.youtube.com/watch?v=bbbbbbbbbbb ", "https://youtu.be/aaaaaaaaaaa?si=x",
	}, "profiles": []string{child.ID}}, f.admin), 202, &bulk)
	if len(bulk.Jobs) != 2 || len(bulk.Skipped) != 1 || bulk.Skipped[0].Link != "https://vimeo.com/1" || bulk.Skipped[0].Reason == "" {
		t.Fatal("bulk", bulk)
	}
	waitForJobs(t, f.s.downloads)
	f.ok(f.call("POST", "/api/media/youtube", map[string]any{"links": []string{"https://vimeo.com/1"}}, f.admin), 400, nil)
	f.ok(f.call("POST", "/api/media/youtube", map[string]any{"link": "https://youtu.be/aaaaaaaaaaa", "links": []string{"https://youtu.be/aaaaaaaaaaa"}}, f.admin), 400, nil)
	// A long list all waits its turn: more than the old limit of 50.
	busy := f.s.downloads
	f.s.downloads = &Downloader{ctx: ctx, wake: make(chan struct{}, 1)} // nothing runs, so they all stay waiting
	many := make([]string, 120)
	for i := range many {
		many[i] = fmt.Sprintf("https://youtu.be/v%010d", i)
	}
	var queued struct{ Jobs []downloadJob }
	f.ok(f.call("POST", "/api/media/youtube", map[string]any{"links": many}, f.admin), 202, &queued)
	if len(queued.Jobs) != 120 || len(f.s.downloads.list()) != 120 {
		t.Fatal("every link should wait its turn", len(queued.Jobs))
	}
	var progress struct{ Batch downloadBatch }
	f.ok(f.call("GET", "/api/media/youtube", nil, f.admin), 200, &progress)
	if progress.Batch.Total != 120 || progress.Batch.Finished != 0 {
		t.Fatal("one progress count for the whole list", progress.Batch)
	}
	f.s.downloads = busy
	tooMany := make([]string, maxPastedLinks+1)
	for i := range tooMany {
		tooMany[i] = "https://youtu.be/aaaaaaaaaaa"
	}
	f.ok(f.call("POST", "/api/media/youtube", map[string]any{"links": tooMany}, f.admin), 400, nil)

	// Removing a downloaded video deletes its files.
	f.ok(f.call("DELETE", "/api/media/"+added.ID, nil, f.admin), 200, nil)
	for _, name := range []string{"dQw4w9WgXcQ.mp4", "dQw4w9WgXcQ.vtt", "dQw4w9WgXcQ.info.json"} {
		if _, err := os.Stat(filepath.Join(downloads, name)); !os.IsNotExist(err) {
			t.Fatal(name, "should be removed")
		}
	}
	if _, _, err := openMedia(downloadPrefix + "../one.mp4"); err == nil {
		t.Fatal("download paths stay inside the downloads folder")
	}
}

func mustRead(t *testing.T, path string) []byte {
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// Households that added YouTube videos before 0.55.0 have them approved for
// every child once, when Montessori starts.
func TestOldYouTubeVideosAreApprovedOnce(t *testing.T) {
	path := filepath.Join(t.TempDir(), "montessori.json")
	old := `{"profiles":[{"id":"a","name":"A"},{"id":"b","name":"B"},{"id":"ab","name":"Both","kind":"together","members":["a","b"]}],
"media":[{"id":"1","title":"From YouTube","path":"` + downloadPrefix + `x.mp4"},{"id":"2","title":"From a folder","path":"cartoons/y.mp4"}]}`
	if err := os.WriteFile(path, []byte(old), 0600); err != nil {
		t.Fatal(err)
	}
	s, err := New(path, false)
	if err != nil {
		t.Fatal(err)
	}
	if got := s.data.Media[0].Review.Profiles; len(got) != 2 || got[0] != "a" || got[1] != "b" || !s.data.Media[0].Reviewed {
		t.Fatal("the YouTube video should be approved for both children", got)
	}
	if len(s.data.Media[1].Review.Profiles) != 0 || !s.data.YouTubeAllApproved {
		t.Fatal("a folder video still waits for the parent", s.data.Media[1].Review)
	}
	// A parent who later takes a child off a video keeps that choice.
	s.data.Media[0].Review.Profiles = []string{"a"}
	if err := s.persist(); err != nil {
		t.Fatal(err)
	}
	again, err := New(path, false)
	if err != nil {
		t.Fatal(err)
	}
	if got := again.data.Media[0].Review.Profiles; len(got) != 1 {
		t.Fatal("the one-time approval ran again", got)
	}
}

func TestYoungerChildrenGetKindergartenFacts(t *testing.T) {
	for _, g := range []string{"T", "PS", "PK", "K"} {
		if n, ok := gradeNumber(g); !ok || n != 0 {
			t.Error(g, n, ok)
		}
	}
	if _, ok := gradeNumber("P"); ok {
		t.Error("an unknown grade should be refused")
	}
}
