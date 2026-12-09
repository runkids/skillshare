package mcp

import (
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func signingKeys(t *testing.T) (string, string) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	public, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		t.Fatal(err)
	}
	private, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	pubPath, privPath := filepath.Join(dir, "public.pem"), filepath.Join(dir, "private.pem")
	if err := os.WriteFile(pubPath, pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: public}), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(privPath, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: private}), 0600); err != nil {
		t.Fatal(err)
	}
	return pubPath, privPath
}

func TestSignedToolPinsAcceptAndTamper(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	pub, priv := signingKeys(t)
	s := checkService(t, liveConfig("pinned", map[string]string{"MCP_LIVE_TOOLS": pinnedTools}))
	opts := liveCheck(10*time.Second, tokenEnv)
	opts.VerifyKeyFile = pub
	report, err := s.Check(opts)
	if err != nil {
		t.Fatal(err)
	}
	opts.VerifyKeyFile = ""
	opts.SigningKeyFile = priv
	opts.AcceptRevision = report.Servers[0].Live.Review.Revision
	if _, err := s.Check(opts); err != nil {
		t.Fatal(err)
	}
	opts.SigningKeyFile = ""
	opts.AcceptRevision = ""
	opts.VerifyKeyFile = pub
	if _, err := s.Check(opts); err != nil {
		t.Fatal(err)
	}
	// Without a key the store is neither compared nor accepted, and a rerun would not help.
	keyless := opts
	keyless.VerifyKeyFile = ""
	keyless.AcceptRevision = "any"
	if _, err := s.Check(keyless); !errors.Is(err, ErrToolPinsSigned) || errors.Is(err, ErrStaleReview) {
		t.Fatalf("keyless accept: %v", err)
	}
	data, err := os.ReadFile(s.toolPinsPath())
	if err != nil {
		t.Fatal(err)
	}
	for i := range data {
		if data[i] == 'a' {
			data[i] = 'b'
			break
		}
	}
	if err := os.WriteFile(s.toolPinsPath(), data, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Check(opts); err == nil {
		t.Fatal("tampered store accepted")
	}
}

func TestToolPinsSigningMigration(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	pub, priv := signingKeys(t)
	s := checkService(t, "mcp:\n  targets: [claude]\n")
	keys, err := loadToolKeys(CheckOptions{SigningKeyFile: priv})
	if err != nil {
		t.Fatal(err)
	}
	verify, err := loadToolKeys(CheckOptions{VerifyKeyFile: pub})
	if err != nil {
		t.Fatal(err)
	}
	old := toolRecord{Connection: "old", Tools: map[string]map[string]string{"tool": {"description": "hash"}}}
	pins := toolPinFile{Version: 2, Servers: map[string]map[string]map[string]string{}, Records: map[string]map[string]toolRecord{"": {"one": old, "two": old, "three": old}}}
	if err := writeJSONFile(s.toolPinsPath(), pins); err != nil {
		t.Fatal(err)
	}
	if _, err := s.readToolPins(verify, false); err == nil {
		t.Fatal("unsigned store verified")
	}
	source, err := LoadSource(s.ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	p := newLiveProbe(Server{Command: "fake"}, "", time.Second, offlineCheck())
	p.tools = map[string]probedTool{"tool": {fields: map[string]string{"description": "hash"}}}
	plain := toolRevision("", "one", recordFor(p), pins)
	b := s.loadToolBaseline(keys, true)
	for _, name := range []string{"one", "two", "three"} {
		review, _ := b.compare("", name, p)
		if review == nil || review.Status != "unreviewed" || len(review.Changes) != 1 || review.Changes[0].Change != "new" {
			t.Fatalf("%s: %+v", name, review)
		}
	}
	if err := b.accept(s, source, "", "one", p, plain); err == nil {
		t.Fatal("plain revision accepted after migration")
	}
	review, findings := b.compare("", "one", p)
	if !strings.HasSuffix(findings[0].Message, "--signing-key KEYFILE --sign-unsigned; --sign-unsigned is needed only until the first accept, then leave it out") {
		t.Fatal(findings)
	}
	if err := b.accept(s, source, "", "one", p, review.Revision); err != nil {
		t.Fatal(err)
	}
	signed, err := s.readToolPins(verify, false)
	if err != nil {
		t.Fatal(err)
	}
	otherPub, _ := signingKeys(t)
	other, err := loadToolKeys(CheckOptions{VerifyKeyFile: otherPub})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.readToolPins(other, false); err == nil {
		t.Fatal("wrong key verified")
	}
	if len(signed.Records[""]) != 1 || len(signed.Legacy[""]) != 2 {
		t.Fatalf("migration: %+v", signed)
	}
	if _, err := s.readToolPins(verify, true); err == nil {
		t.Fatal("signed migration accepted")
	}
	b = s.loadToolBaseline(keys, false)
	review, _ = b.compare("", "two", p)
	if err := b.accept(s, source, "", "two", p, review.Revision); err != nil {
		t.Fatal(err)
	}
	signed, err = s.readToolPins(verify, false)
	if err != nil || len(signed.Legacy[""]) != 1 {
		t.Fatalf("second accept: %+v %v", signed, err)
	}
	for _, mutate := range []func(*toolPinFile){
		func(p *toolPinFile) { p.Records[""]["one"] = old },
		func(p *toolPinFile) { p.Signature = "AAAA" },
		func(p *toolPinFile) { p.Version = 1 },
		func(p *toolPinFile) { delete(p.Legacy[""], "three") },
	} {
		copy := signed
		data, _ := json.Marshal(signed)
		_ = json.Unmarshal(data, &copy)
		mutate(&copy)
		if err := writeJSONFile(s.toolPinsPath(), copy); err != nil {
			t.Fatal(err)
		}
		if _, err := s.readToolPins(verify, false); err == nil {
			t.Fatal("tampered store verified")
		}
	}
}

func TestToolPinsSigningMigrationDropsV1Evidence(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	pub, priv := signingKeys(t)
	s := checkService(t, "mcp:\n  targets: [claude]\n")
	keys, err := loadToolKeys(CheckOptions{SigningKeyFile: priv})
	if err != nil {
		t.Fatal(err)
	}
	verify, err := loadToolKeys(CheckOptions{VerifyKeyFile: pub})
	if err != nil {
		t.Fatal(err)
	}
	pins := toolPinFile{Version: 1, Servers: map[string]map[string]map[string]string{"": {"b": {"tool": "forged"}}}}
	if err := writeJSONFile(s.toolPinsPath(), pins); err != nil {
		t.Fatal(err)
	}
	source, err := LoadSource(s.ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	p := newLiveProbe(Server{Command: "fake"}, "", time.Second, offlineCheck())
	p.tools = map[string]probedTool{"tool": {v1: "forged", fields: map[string]string{}, raw: json.RawMessage(`{"name":"tool"}`)}}
	b := s.loadToolBaseline(keys, true)
	review, _ := b.compare("", "a", p)
	if err := b.accept(s, source, "", "a", p, review.Revision); err != nil {
		t.Fatal(err)
	}
	b = s.loadToolBaseline(verify, false)
	if b.err != nil {
		t.Fatal(b.err)
	}
	if got := b.pins.Servers[""]["b"]["tool"]; got != "forged" {
		t.Fatalf("v1 evidence for b lost: got %q", got)
	}
	review, findings := b.compare("", "b", p)
	if review == nil || review.Status != "unreviewed" || len(review.Changes) != 1 || review.Changes[0].Change != "new" {
		t.Fatalf("review: %+v", review)
	}
	for _, finding := range findings {
		if strings.Contains(finding.Message, "previous pins") {
			t.Fatalf("unsigned v1 pins counted as evidence: %s", finding.Message)
		}
	}
}

func TestToolKeyOptionsAndFiles(t *testing.T) {
	pub, priv := signingKeys(t)
	s := checkService(t, "mcp:\n  targets: [claude]\n  servers:\n    disabled:\n      command: no-such-command\n      disabled: true\n")
	cases := []CheckOptions{
		{VerifyKeyFile: pub}, {Live: true, VerifyKeyFile: pub, SigningKeyFile: priv},
		{Live: true, VerifyKeyFile: pub, AcceptRevision: "r"}, {Live: true, SigningKeyFile: priv},
		{Live: true, SignUnsigned: true},
	}
	for _, opts := range cases {
		if _, err := s.Check(opts); err == nil {
			t.Fatalf("accepted options %+v", opts)
		}
	}
	if err := os.Chmod(priv, 0644); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		if _, err := s.Check(CheckOptions{Live: true, SigningKeyFile: priv, AcceptRevision: "r"}); err == nil || strings.Contains(err.Error(), priv) {
			t.Fatalf("private mode: %v", err)
		}
	}
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(pub, link); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Check(CheckOptions{Live: true, VerifyKeyFile: link}); err == nil || strings.Contains(err.Error(), link) {
		t.Fatalf("symlink: %v", err)
	}
	wrong := filepath.Join(t.TempDir(), "wrong")
	if err := os.WriteFile(wrong, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: []byte("wrong")}), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Check(CheckOptions{Live: true, VerifyKeyFile: wrong}); err == nil {
		t.Fatal("wrong PEM accepted")
	}
	pins := toolPinFile{Version: 2, Servers: map[string]map[string]map[string]string{}, Records: map[string]map[string]toolRecord{}}
	if err := writeJSONFile(s.toolPinsPath(), pins); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Check(CheckOptions{Live: true, VerifyKeyFile: pub}); err == nil {
		t.Fatal("disabled selection accepted unsigned store")
	}
}

func TestToolPinsForgedUnsignedRecordReportsClean(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	s := checkService(t, "mcp:\n  targets: [claude]\n")
	p := newLiveProbe(Server{Command: "fake"}, "", time.Second, offlineCheck())
	p.tools = map[string]probedTool{"tool": {fields: map[string]string{"description": digest([]byte("forged"))}}}
	forged := toolPinFile{Version: 2, Servers: map[string]map[string]map[string]string{}, Records: map[string]map[string]toolRecord{"": {"fake": recordFor(p)}}}
	if err := writeJSONFile(s.toolPinsPath(), forged); err != nil {
		t.Fatal(err)
	}
	review, _ := s.loadToolBaseline(toolKeys{}, false).compare("", "fake", p)
	if review != nil {
		t.Fatalf("forged unsigned baseline was not trusted: %+v", review)
	}
}

func TestToolKeysRefusedBeforeProbe(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	var calls atomic.Int32
	endpoint := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls.Add(1) }))
	defer endpoint.Close()
	s := checkService(t, "mcp:\n  targets: [claude]\n  servers:\n    fake:\n      url: "+endpoint.URL+"\n")
	pub, priv := signingKeys(t)
	nonEd, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKIXPublicKey(&nonEd.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	wrong := filepath.Join(t.TempDir(), "wrong.pem")
	if err := os.WriteFile(wrong, pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(priv, 0644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(pub, link); err != nil {
		t.Fatal(err)
	}
	opts := []CheckOptions{{Live: true, VerifyKeyFile: wrong}, {Live: true, VerifyKeyFile: link}, {Live: true, VerifyKeyFile: priv}}
	if runtime.GOOS != "windows" {
		opts = append(opts, CheckOptions{Live: true, SigningKeyFile: priv, AcceptRevision: "r"})
	}
	for _, option := range opts {
		if _, err := s.Check(option); err == nil {
			t.Fatalf("accepted %+v", option)
		}
	}
	if calls.Load() != 0 {
		t.Fatalf("started %d probes", calls.Load())
	}
}

func TestToolKeyFileRefusalNamesCause(t *testing.T) {
	pub, priv := signingKeys(t)
	good, err := os.ReadFile(pub)
	if err != nil {
		t.Fatal(err)
	}
	private, err := os.ReadFile(priv)
	if err != nil {
		t.Fatal(err)
	}
	nonEd, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKIXPublicKey(&nonEd.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name, data, want string
	}{
		{"trailing newline", string(good) + "\n", "--verify-key has data after the PEM block"},
		{"leading comment", "# my key\n" + string(good), "--verify-key has text before the PEM block"},
		{"no PEM block", "not a key\n", "--verify-key has no PEM block"},
		{"private key", string(private), "--verify-key holds a PEM block that is not a public key"},
		{"not Ed25519", string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der})), "--verify-key is not an Ed25519 public key"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "key.pem")
			if err := os.WriteFile(path, []byte(tc.data), 0600); err != nil {
				t.Fatal(err)
			}
			_, err := loadToolKeys(CheckOptions{VerifyKeyFile: path})
			if err == nil || !strings.HasPrefix(err.Error(), tc.want) || strings.Contains(err.Error(), "MII") || strings.Contains(err.Error(), path) {
				t.Fatalf("got %v, want %q", err, tc.want)
			}
		})
	}
}
