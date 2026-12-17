package main

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/JPLuker/Montessori/backend/internal/mdns"
	"github.com/JPLuker/Montessori/backend/internal/server"
	"github.com/JPLuker/Montessori/backend/internal/webui"
)

// serve runs Montessori itself: the dashboard and phone pages over plain HTTP,
// and the same pages over HTTPS for TVs, which check the certificate with the
// pairing code. It also tells TVs on the Wi-Fi where to find it.
func serve(foreground bool) error {
	p, err := locate()
	if err != nil {
		return err
	}
	if !foreground {
		logToFile(p.log)
	}
	saved := p.load()
	if saved.Port != 0 && isMontessori(saved.Port) {
		if foreground {
			return fmt.Errorf("Montessori is already running at http://localhost:%d", saved.Port)
		}
		return nil // started twice, for example by start-up and a double-click
	}

	ports, tlsPorts := []int{8080, 8095, 18080, 18081, 18082, 18083}, []int{8443, 8444, 18443, 18444, 18445}
	if packaged != "" {
		// Only the ports the installer opened in the firewall.
		ports, tlsPorts = packagedPorts, packagedTLSPorts
		if !contains(ports, saved.Port) {
			saved.Port = 0
		}
		if !contains(tlsPorts, saved.TLSPort) {
			saved.TLSPort = 0
		}
	}
	listener, port, err := listen(saved.Port, ports)
	if err != nil {
		return err
	}
	tlsListener, tlsPort, err := listen(saved.TLSPort, tlsPorts)
	if err != nil {
		return err
	}
	if saved.Port != port || saved.TLSPort != tlsPort {
		saved.Port, saved.TLSPort = port, tlsPort
	}
	saved.Version = version

	os.Setenv("MONTESSORI_STATE_PATH", filepath.Join(p.data, "montessori.json"))
	if os.Getenv("MONTESSORI_DOWNLOAD_DIR") == "" {
		os.Setenv("MONTESSORI_DOWNLOAD_DIR", filepath.Join(p.data, "downloads"))
	}
	if saved.MediaDir != "" && os.Getenv("MONTESSORI_MEDIA_DIR") == "" {
		os.Setenv("MONTESSORI_MEDIA_DIR", saved.MediaDir)
	}
	videoTools := filepath.Join(p.app, "ffmpeg")
	if os.Getenv("MONTESSORI_FFMPEG_DIR") == "" {
		os.Setenv("MONTESSORI_FFMPEG_DIR", videoTools)
	}
	_ = os.MkdirAll(os.Getenv("MONTESSORI_DOWNLOAD_DIR"), 0o700)

	cert, fingerprint, err := server.LoadOrCreateCertificate(p.data)
	if err != nil {
		return fmt.Errorf("Montessori couldn't make its certificate: %w", err)
	}
	token := make([]byte, 32)
	if _, err := rand.Read(token); err != nil {
		return err
	}
	controlToken := hex.EncodeToString(token)
	if err := os.WriteFile(p.token, []byte(controlToken), 0o600); err != nil {
		return err
	}

	s, err := server.New(os.Getenv("MONTESSORI_STATE_PATH"), false)
	if err != nil {
		return fmt.Errorf("Montessori couldn't read its saved data: %w", err)
	}
	if files := webui.Files(); files != nil {
		s.SetWebFiles(files)
	} else if os.Getenv("MONTESSORI_WEB_DIR") == "" {
		return errors.New("this copy of Montessori is missing its pages. Download it again.")
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	stop := make(chan struct{}, 1)
	ip := func() net.IP { return lanAddress() }
	phone := func() string {
		if a := ip(); a != nil {
			return "http://" + a.String() + ":" + strconv.Itoa(port)
		}
		return ""
	}
	tools := &server.VideoTools{Dir: os.Getenv("MONTESSORI_FFMPEG_DIR"), Done: s.ScanSoon}
	s.EnableDesktop(server.DesktopOptions{
		SaveMediaDir:    func(path string) error { saved.MediaDir = path; return p.save(saved) },
		PhoneAddress:    phone,
		CertFingerprint: fingerprint,
		VideoTools:      tools,
		Autostart:       func() bool { return autostartOn(p.program) },
		SetAutostart: func(on bool) error {
			if err := setAutostart(p.program, on); err != nil {
				return err
			}
			saved.NoAutostart = !on
			return p.save(saved)
		},
		Stop:         func() { stop <- struct{}{} },
		Remove:       func(deleteData bool) error { return remove(p, deleteData) },
		ControlToken: controlToken,
		Packaged:     packaged,
		Firewall:     firewallCheck(port, tlsPort),
	})
	if err := p.save(saved); err != nil {
		return fmt.Errorf("Montessori couldn't save its settings: %w", err)
	}
	s.StartLibraryScanner(ctx)
	// FFmpeg downloads only after the parent confirms it in the dashboard.

	host, _ := os.Hostname()
	if i := strings.IndexByte(host, '.'); i > 0 {
		host = host[:i]
	}
	if host == "" {
		host = "this computer"
	}
	go func() {
		err := mdns.Serve(ctx, mdns.Service{
			Instance: "Montessori on " + host,
			Type:     "_montessori._tcp",
			Host:     "montessori-" + fingerprint[:6],
			Port:     tlsPort,
			IP:       ip,
			TXT: func() []string {
				txt := []string{"fp=" + fingerprint}
				if a := ip(); a != nil {
					// origin is for TVs; web is the plain address a phone opens.
					txt = append(txt, "origin=https://"+a.String()+":"+strconv.Itoa(tlsPort), "web=http://"+a.String()+":"+strconv.Itoa(port))
				}
				return txt
			},
		})
		if err != nil {
			log.Println("TVs can't find Montessori on the Wi-Fi by themselves:", err)
		}
	}()

	handler := s.Routes()
	plain := &http.Server{Handler: handler, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second, ReadTimeout: 30 * time.Second}
	secure := &http.Server{Handler: handler, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second, ReadTimeout: 30 * time.Second,
		TLSConfig: &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12}}
	failed := make(chan error, 2)
	go func() { failed <- plain.Serve(listener) }()
	go func() { failed <- secure.ServeTLS(tlsListener, "", "") }()

	local := "http://localhost:" + strconv.Itoa(port)
	log.Println("Montessori", version, "is running at", local, "and https://localhost:"+strconv.Itoa(tlsPort))
	if a := phone(); a != "" {
		log.Println("On a phone on the same Wi-Fi:", a)
	}
	log.Println("Certificate fingerprint:", fingerprint)
	log.Println("Settings and the family's data are kept in", p.data)

	select {
	case <-stop:
		log.Println("Stopping, as asked from the dashboard.")
	case err = <-failed:
		log.Println("Montessori stopped:", err)
	}
	cancel()
	done, finish := context.WithTimeout(context.Background(), 3*time.Second)
	defer finish()
	_ = plain.Shutdown(done)
	_ = secure.Shutdown(done)
	if current, readErr := os.ReadFile(p.token); readErr == nil && string(current) == controlToken {
		os.Remove(p.token)
	}
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// listen keeps the port Montessori used last time so phones' bookmarks and TVs
// keep working, or takes the first free one from a short list.
func listen(previous int, candidates []int) (net.Listener, int, error) {
	if previous != 0 {
		candidates = append([]int{previous}, candidates...)
	}
	for _, port := range candidates {
		l, err := net.Listen("tcp", "0.0.0.0:"+strconv.Itoa(port))
		if err == nil {
			return l, port, nil
		}
	}
	return nil, 0, errors.New("every port Montessori tries is in use. Close other server programs and try again.")
}

// logToFile sends everything Montessori prints to its log file, starting a
// fresh one when the old one gets big.
func logToFile(path string) {
	if info, err := os.Stat(path); err == nil && info.Size() > 2<<20 {
		_ = os.Rename(path, path+".old")
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	log.SetOutput(f)
	os.Stdout, os.Stderr = f, f
}

// remove takes Montessori off this computer: no more starting with it, and the
// program and FFmpeg deleted. The family's data stays unless they ask.
func remove(p places, deleteData bool) error {
	if err := setAutostart(p.program, false); err != nil {
		return err
	}
	if packaged != "" {
		// The package manager owns the program and the menu entry.
		folders := []string{p.app}
		if deleteData {
			folders = append(folders, p.data)
		}
		return deleteAfterExit(folders)
	}
	if err := setShortcut(p.program, false); err != nil {
		return err
	}
	folders := []string{p.app}
	if deleteData {
		folders = append(folders, p.data)
	}
	return deleteAfterExit(folders)
}
