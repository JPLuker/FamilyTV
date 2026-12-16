// The FamilyTV computer app: double-click it and FamilyTV runs on this
// computer, opens in the browser, and shows the address for a phone. No
// Docker, database or terminal needed. Everything is kept in the user's
// own app-data folder.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/JPLuker/FamilyTV/backend/internal/server"
	"github.com/JPLuker/FamilyTV/backend/internal/webui"
)

type settings struct {
	MediaDir string `json:"media_dir,omitempty"`
	Port     int    `json:"port,omitempty"`
}

func main() {
	if err := run(); err != nil {
		fmt.Println()
		fmt.Println("FamilyTV couldn't start:", err)
		pause()
		os.Exit(1)
	}
}

func run() error {
	base, err := os.UserConfigDir()
	if err != nil {
		return errors.New("couldn't find a folder to keep FamilyTV's settings in")
	}
	dir := filepath.Join(base, "FamilyTV")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("couldn't make %s: %w", dir, err)
	}
	settingsPath := filepath.Join(dir, "settings.json")
	var saved settings
	if b, err := os.ReadFile(settingsPath); err == nil {
		_ = json.Unmarshal(b, &saved)
	}
	save := func() error {
		b, _ := json.MarshalIndent(saved, "", "  ")
		return os.WriteFile(settingsPath, b, 0o600)
	}

	// FamilyTV already open? Show it instead of starting a second copy.
	if saved.Port != 0 && isFamilyTV(saved.Port) {
		url := "http://localhost:" + strconv.Itoa(saved.Port)
		fmt.Println("FamilyTV is already running. Opening", url)
		openBrowser(url)
		return nil
	}

	listener, port, err := listen(saved.Port)
	if err != nil {
		return err
	}
	if saved.Port != port {
		saved.Port = port
		_ = save()
	}

	os.Setenv("FAMILYTV_STATE_PATH", filepath.Join(dir, "familytv.json"))
	if os.Getenv("FAMILYTV_DOWNLOAD_DIR") == "" {
		os.Setenv("FAMILYTV_DOWNLOAD_DIR", filepath.Join(dir, "downloads"))
	}
	if saved.MediaDir != "" && os.Getenv("FAMILYTV_MEDIA_DIR") == "" {
		os.Setenv("FAMILYTV_MEDIA_DIR", saved.MediaDir)
	}
	_ = os.MkdirAll(os.Getenv("FAMILYTV_DOWNLOAD_DIR"), 0o700)

	s, err := server.New(os.Getenv("FAMILYTV_STATE_PATH"), false)
	if err != nil {
		return fmt.Errorf("couldn't read FamilyTV's saved data: %w", err)
	}
	if files := webui.Files(); files != nil {
		s.SetWebFiles(files)
	} else if os.Getenv("FAMILYTV_WEB_DIR") == "" {
		return errors.New("this copy of FamilyTV is missing its pages; download it again")
	}
	phone := func() string {
		if ip := lanAddress(); ip != "" {
			return "http://" + ip + ":" + strconv.Itoa(port)
		}
		return ""
	}
	s.EnableDesktop(server.DesktopOptions{
		SaveMediaDir: func(path string) error { saved.MediaDir = path; return save() },
		PhoneAddress: phone,
	})
	s.StartLibraryScanner(context.Background())

	local := "http://localhost:" + strconv.Itoa(port)
	fmt.Println("FamilyTV is running.")
	fmt.Println()
	fmt.Println("  On this computer:  ", local)
	if p := phone(); p != "" {
		fmt.Println("  On your phone:     ", p, "(same Wi-Fi)")
	}
	fmt.Println()
	fmt.Println("Keep this window open while your family watches. Closing it stops FamilyTV.")
	if runtime.GOOS == "windows" {
		fmt.Println("If Windows asks whether FamilyTV may use the network, choose Allow so your phone and TV can reach it.")
	}
	fmt.Println("Your settings and family's data are kept in", dir)
	go func() {
		time.Sleep(700 * time.Millisecond)
		openBrowser(local)
	}()

	srv := http.Server{Handler: s.Routes(), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second, ReadTimeout: 30 * time.Second}
	return srv.Serve(listener)
}

// listen keeps the port FamilyTV used last time so phones' bookmarks keep
// working, or takes the first free one from a short list.
func listen(previous int) (net.Listener, int, error) {
	candidates := []int{8080, 8095, 18080, 18081, 18082, 18083}
	if previous != 0 {
		candidates = append([]int{previous}, candidates...)
	}
	for _, port := range candidates {
		l, err := net.Listen("tcp", "0.0.0.0:"+strconv.Itoa(port))
		if err == nil {
			return l, port, nil
		}
	}
	return nil, 0, errors.New("every port FamilyTV tries is in use; close other server programs and try again")
}

func isFamilyTV(port int) bool {
	client := http.Client{Timeout: time.Second}
	res, err := client.Get("http://127.0.0.1:" + strconv.Itoa(port) + "/api/health")
	if err != nil {
		return false
	}
	defer res.Body.Close()
	var body struct {
		Service string `json:"service"`
	}
	return json.NewDecoder(res.Body).Decode(&body) == nil && body.Service == "FamilyTV"
}

// lanAddress is this computer's address on the home network, found by asking
// the system which interface it would use for the internet. Nothing is sent.
func lanAddress() string {
	conn, err := net.Dial("udp", "192.0.2.1:9")
	if err != nil {
		return ""
	}
	defer conn.Close()
	ip := conn.LocalAddr().(*net.UDPAddr).IP
	if ip.IsLoopback() || !ip.IsPrivate() {
		return ""
	}
	return ip.String()
}

func openBrowser(url string) {
	if os.Getenv("FAMILYTV_NO_BROWSER") != "" {
		return
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	if err := cmd.Start(); err != nil {
		fmt.Println("Open", url, "in your browser.")
		return
	}
	go cmd.Wait()
}

// pause keeps the window open after an error so the message can be read.
func pause() {
	if runtime.GOOS != "windows" && os.Getenv("TERM") != "" {
		return
	}
	fmt.Println("Press Enter to close this window.")
	var line string
	_, _ = fmt.Scanln(&line)
	_ = strings.TrimSpace(line)
}

func init() { log.SetFlags(0) }
