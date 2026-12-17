package server

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"
)

// The Android app checks it computes the same proof (PairingTrustTest.java).
func TestPairingProofMatchesTheTVApp(t *testing.T) {
	nonce := bytes.Repeat([]byte{7}, 32)
	got := hex.EncodeToString(PairingProof(secretHash("ABCDEF"), nonce, "00ff", "tv"))
	if got != "3aa88e65631cd429076da237cd02131cc1ae45a9ca03e66649cddcbf12ad51cd" {
		t.Fatal(got)
	}
	if server := hex.EncodeToString(PairingProof(secretHash("ABCDEF"), nonce, "00ff", "server")); server != "c447bbbda5e30fc8e287ea39a200903e21a522d72f0c5006cd82b4058629ca15" {
		t.Fatal(server)
	}
}

func TestTheComputerKeepsOneCertificate(t *testing.T) {
	dir := t.TempDir()
	cert, fp, err := LoadOrCreateCertificate(dir)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := x509.ParseCertificate(cert.Certificate[0])
	if err != nil || parsed.NotAfter.Before(time.Now().AddDate(10, 0, 0)) {
		t.Fatal("certificate should last for years", err)
	}
	_, again, err := LoadOrCreateCertificate(dir)
	if err != nil || again != fp || len(fp) != 64 {
		t.Fatal("the certificate changed between starts", fp, again, err)
	}
}

func TestTVProvesTheCodeBeforeTrustingTheComputer(t *testing.T) {
	s, err := New(filepath.Join(t.TempDir(), "state.json"), false)
	if err != nil {
		t.Fatal(err)
	}
	const fp = "aa11"
	routes := s.Routes()
	check := func(proof []byte, nonce []byte, secure bool) *httptest.ResponseRecorder {
		body, _ := json.Marshal(map[string]string{"nonce": hex.EncodeToString(nonce), "proof": hex.EncodeToString(proof)})
		req := httptest.NewRequest("POST", "/api/pairing/check", bytes.NewReader(body))
		if secure {
			req.TLS = &tls.ConnectionState{}
		}
		rec := httptest.NewRecorder()
		routes.ServeHTTP(rec, req)
		return rec
	}
	nonce := bytes.Repeat([]byte{1}, 32)
	if rec := check(PairingProof(secretHash("ABCDEF"), nonce, fp, "tv"), nonce, true); rec.Code != http.StatusNotFound {
		t.Fatal("only the computer app answers", rec.Code)
	}
	s.EnableDesktop(DesktopOptions{CertFingerprint: fp})
	s.mu.Lock()
	s.data.Devices = map[string]DevicePairing{householdDevices: {Challenge: secretHash("ABCDEF"), Until: time.Now().Add(time.Minute).Unix()}}
	s.mu.Unlock()
	if rec := check(PairingProof(secretHash("ABCDEF"), nonce, fp, "tv"), nonce, false); rec.Code != http.StatusNotFound {
		t.Fatal("the check only counts over the computer's own certificate", rec.Code)
	}
	// Someone in the middle shows the TV another certificate, so the TV's proof names that one.
	if rec := check(PairingProof(secretHash("ABCDEF"), nonce, "bb22", "tv"), nonce, true); rec.Code != http.StatusForbidden {
		t.Fatal("a proof for another certificate must fail", rec.Code)
	}
	if rec := check(PairingProof(secretHash("ZZZZZZ"), nonce, fp, "tv"), nonce, true); rec.Code != http.StatusForbidden {
		t.Fatal("a wrong code must fail", rec.Code)
	}
	rec := check(PairingProof(secretHash("ABCDEF"), nonce, fp, "tv"), nonce, true)
	var answer struct{ Proof string }
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &answer) != nil || answer.Proof != hex.EncodeToString(PairingProof(secretHash("ABCDEF"), nonce, fp, "server")) {
		t.Fatal("the computer should prove the code back", rec.Code, rec.Body.String())
	}
	// Expired codes no longer count.
	s.mu.Lock()
	s.data.Devices = map[string]DevicePairing{householdDevices: {Challenge: secretHash("ABCDEF"), Until: time.Now().Add(-time.Second).Unix()}}
	s.mu.Unlock()
	if rec := check(PairingProof(secretHash("ABCDEF"), nonce, fp, "tv"), nonce, true); rec.Code != http.StatusForbidden {
		t.Fatal("an expired code must fail", rec.Code)
	}
	for i := 0; i < 30; i++ {
		rec = check(PairingProof(secretHash("ZZZZZZ"), nonce, fp, "tv"), nonce, true)
	}
	if rec.Code != http.StatusTooManyRequests {
		t.Fatal("guessing should be slowed down", rec.Code)
	}
}
