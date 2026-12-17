package server

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hmac"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"math/big"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"
)

// The computer app has no certificate a TV already trusts, so it makes its
// own. The TV learns to trust it only after both sides prove they know the
// same pairing code, bound to the certificate the TV actually sees. Someone in
// the middle shows a different certificate, so their proof can't match, and
// the slow key derivation stops them guessing the short code in the minutes
// the code is valid.
const (
	pairingIterations = 60000
	pairingLabel      = "montessori-pair-v1|"
)

// PairingProof is what each side sends: role is "tv" or "server", secretHash
// is the SHA-256 hex of the pairing code (or of a phone-pairing secret).
func PairingProof(secretHash string, nonce []byte, fingerprint, role string) []byte {
	key, err := pbkdf2.Key(sha256.New, secretHash, nonce, pairingIterations, 32)
	if err != nil {
		panic(err)
	}
	m := hmac.New(sha256.New, key)
	m.Write([]byte(pairingLabel + role + "|" + fingerprint))
	return m.Sum(nil)
}

// CertificateFingerprint is the SHA-256 of the certificate, as lowercase hex.
func CertificateFingerprint(der []byte) string {
	sum := sha256.Sum256(der)
	return hex.EncodeToString(sum[:])
}

// LoadOrCreateCertificate keeps one certificate for this computer, so TVs
// that trusted it once keep trusting it.
func LoadOrCreateCertificate(dir string) (tls.Certificate, string, error) {
	certPath, keyPath := filepath.Join(dir, "montessori-cert.pem"), filepath.Join(dir, "montessori-key.pem")
	if cert, err := tls.LoadX509KeyPair(certPath, keyPath); err == nil && len(cert.Certificate) > 0 {
		return cert, CertificateFingerprint(cert.Certificate[0]), nil
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, "", err
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 120))
	if err != nil {
		return tls.Certificate{}, "", err
	}
	now := time.Now()
	template := x509.Certificate{
		SerialNumber: serial,
		Subject:      pkix.Name{CommonName: "Montessori on this computer"},
		NotBefore:    now.Add(-time.Hour),
		NotAfter:     now.AddDate(20, 0, 0),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:     []string{"localhost"},
	}
	der, err := x509.CreateCertificate(rand.Reader, &template, &template, &key.PublicKey, key)
	if err != nil {
		return tls.Certificate{}, "", err
	}
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return tls.Certificate{}, "", err
	}
	if err := os.WriteFile(keyPath, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER}), 0o600); err != nil {
		return tls.Certificate{}, "", err
	}
	if err := os.WriteFile(certPath, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o644); err != nil {
		return tls.Certificate{}, "", err
	}
	cert, err := tls.LoadX509KeyPair(certPath, keyPath)
	if err != nil {
		return tls.Certificate{}, "", err
	}
	return cert, CertificateFingerprint(der), nil
}

type pairingLimiter struct {
	mu    sync.Mutex
	tries []time.Time
}

// allow keeps guesses at the code slow: 20 checks a minute for the whole house.
func (l *pairingLimiter) allow(now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.tries = slices.DeleteFunc(l.tries, func(t time.Time) bool { return now.Sub(t) > time.Minute })
	if len(l.tries) >= 20 {
		return false
	}
	l.tries = append(l.tries, now)
	return true
}

// pairingCheck lets a TV confirm it reached this computer before it trusts the
// certificate or sends the pairing code. The TV proves it knows a pending code
// for the certificate it sees; only then does Montessori prove it back.
func (s *Server) pairingCheck(w http.ResponseWriter, r *http.Request) {
	if s.desktop == nil || s.desktop.CertFingerprint == "" || r.TLS == nil {
		http.NotFound(w, r)
		return
	}
	var input struct {
		Nonce string `json:"nonce"`
		Proof string `json:"proof"`
	}
	if !readInput(w, r, &input) {
		return
	}
	nonce, nonceErr := hex.DecodeString(input.Nonce)
	proof, proofErr := hex.DecodeString(input.Proof)
	if nonceErr != nil || proofErr != nil || len(nonce) != 32 || len(proof) != sha256.Size {
		write(w, 400, map[string]string{"error": "Invalid request."})
		return
	}
	now := time.Now()
	if !s.pairingTries.allow(now) {
		write(w, 429, map[string]string{"error": "Too many tries. Wait a minute, then try again."})
		return
	}
	s.mu.Lock()
	pending := s.pendingSecretHashes(now)
	s.mu.Unlock()
	fingerprint := s.desktop.CertFingerprint
	for _, secret := range pending {
		if hmac.Equal(proof, PairingProof(secret, nonce, fingerprint, "tv")) {
			write(w, 200, map[string]string{"proof": hex.EncodeToString(PairingProof(secret, nonce, fingerprint, "server"))})
			return
		}
	}
	write(w, 403, map[string]string{"error": "That code doesn't match this Montessori. Check the code, or get a new one on the dashboard."})
}

// pendingSecretHashes lists the codes a screen could be pairing with now.
func (s *Server) pendingSecretHashes(now time.Time) []string {
	var hashes []string
	for _, p := range s.data.Devices {
		if p.Challenge != "" && p.Until > now.Unix() {
			hashes = append(hashes, p.Challenge)
		}
	}
	for _, v := range s.data.Viewing {
		if v.JoinHash != "" && v.JoinUntil > now.UnixMilli() {
			hashes = append(hashes, v.JoinHash)
		}
	}
	slices.Sort(hashes)
	hashes = slices.Compact(hashes)
	if len(hashes) > 32 {
		hashes = hashes[:32]
	}
	return hashes
}
