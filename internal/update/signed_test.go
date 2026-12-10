package update

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// signedRelease is a release of version v whose files are signed by a key
// made for the test, which becomes the embedded one.
func signedRelease(t *testing.T, v string, files map[string]string) *Release {
	t.Helper()
	pub, priv, _ := ed25519.GenerateKey(nil)
	old := signingKeys
	signingKeys = []string{base64.StdEncoding.EncodeToString(pub)}
	t.Cleanup(func() { signingKeys = old })
	t.Setenv("MAGPIE_UPDATE_FEED", "")
	var sums strings.Builder
	rel := &Release{Version: v, Assets: map[string]Asset{}}
	for name, body := range files {
		h := sha256.Sum256([]byte(body))
		sums.WriteString(hex.EncodeToString(h[:]) + "  " + name + "\n")
		rel.Assets[name] = Asset{URL: "https://x/" + name, SHA256: hex.EncodeToString(h[:])}
	}
	sig := ed25519.Sign(priv, []byte("magpie release "+v+"\n"+sums.String()))
	rel.Signed = &Signed{Sums: sums.String(), Sig: base64.StdEncoding.EncodeToString(sig)}
	return rel
}

func TestSignedReleaseAccepted(t *testing.T) {
	rel := signedRelease(t, "0.1.4000", map[string]string{"magpie-linux-amd64": "bin", "magpie-darwin-arm64.zip": "zip"})
	if err := rel.verify(); err != nil {
		t.Fatal(err)
	}
	if len(rel.Assets) != 2 {
		t.Fatalf("assets %v", rel.Assets)
	}
}

// A hash the feed gives for itself is replaced by the signed one, and a
// file the signed list doesn't name is dropped.
func TestSignedListGivesTheHash(t *testing.T) {
	rel := signedRelease(t, "0.1.4000", map[string]string{"a": "1"})
	a := rel.Assets["a"]
	a.SHA256 = ""
	rel.Assets["a"] = a
	rel.Assets["extra"] = Asset{URL: "https://evil/extra", SHA256: "00"}
	if err := rel.verify(); err != nil {
		t.Fatal(err)
	}
	h := sha256.Sum256([]byte("1"))
	if rel.Assets["a"].SHA256 != hex.EncodeToString(h[:]) {
		t.Fatalf("hash %q", rel.Assets["a"].SHA256)
	}
	if _, ok := rel.Assets["extra"]; ok {
		t.Fatal("an unsigned file stayed")
	}
}

func TestTamperedReleaseRefused(t *testing.T) {
	cases := map[string]func(*Release){
		"feed hash swapped": func(r *Release) {
			a := r.Assets["a"]
			a.SHA256 = strings.Repeat("ab", 32)
			r.Assets["a"] = a
		},
		"signed list swapped": func(r *Release) {
			r.Signed.Sums = strings.Repeat("ab", 32) + "  a\n"
		},
		"signature flipped": func(r *Release) {
			b, _ := base64.StdEncoding.DecodeString(r.Signed.Sig)
			b[0] ^= 1
			r.Signed.Sig = base64.StdEncoding.EncodeToString(b)
		},
		"signature garbage": func(r *Release) { r.Signed.Sig = "zz" },
		"other version":     func(r *Release) { r.Version = "0.1.4001" },
		"signature dropped": func(r *Release) { r.Signed = nil },
	}
	for name, tamper := range cases {
		t.Run(name, func(t *testing.T) {
			rel := signedRelease(t, "0.1.4000", map[string]string{"a": "1"})
			tamper(rel)
			if err := rel.verify(); err == nil {
				t.Fatal("accepted")
			}
		})
	}
}

// Another key's signature is no signature.
func TestSignedByOtherKeyRefused(t *testing.T) {
	rel := signedRelease(t, "0.1.4000", map[string]string{"a": "1"})
	pub, _, _ := ed25519.GenerateKey(nil)
	signingKeys = []string{base64.StdEncoding.EncodeToString(pub)}
	if rel.verify() == nil {
		t.Fatal("accepted")
	}
}

// A release signed by the offline key, the second one, is trusted as one
// signed by CI's: that is how a new CI key ships.
func TestSignedBySecondKeyAccepted(t *testing.T) {
	rel := signedRelease(t, "0.1.4000", map[string]string{"a": "1"})
	other, _, _ := ed25519.GenerateKey(nil)
	signingKeys = []string{base64.StdEncoding.EncodeToString(other), signingKeys[0]}
	if err := rel.verify(); err != nil {
		t.Fatal(err)
	}
}

// No release, however old its version, passes unsigned.
func TestUnsignedReleaseRefused(t *testing.T) {
	t.Setenv("MAGPIE_UPDATE_FEED", "")
	for _, v := range []string{"0.1.3000", "0.1.6059-ko.1", "0.2.0"} {
		if (&Release{Version: v, Assets: map[string]Asset{"a": {SHA256: "ab"}}}).verify() == nil {
			t.Fatalf("%s passed unsigned", v)
		}
	}
}

// The embedded keys are CI's (UPDATE_SIGNING_KEY) and the offline one: a
// sample signed by each private key with openssl, as the workflow does.
func TestEmbeddedKeysVerifySignatures(t *testing.T) {
	msg, err := os.ReadFile("testdata/signed-sample.msg")
	if err != nil {
		t.Fatal(err)
	}
	for i, file := range []string{"testdata/signed-sample.sig", "testdata/signed-sample-backup.sig"} {
		pub, _ := base64.StdEncoding.DecodeString(signingKeys[i])
		b, _ := os.ReadFile(file)
		sig, _ := base64.StdEncoding.DecodeString(strings.TrimSpace(string(b)))
		if !ed25519.Verify(pub, msg, sig) {
			t.Fatalf("embedded key %d does not verify %s", i, file)
		}
	}
}

// The feed path end to end: a tampered answer is an error, a signed one a release.
func TestLatestVerifiesTheFeed(t *testing.T) {
	rel := signedRelease(t, "0.1.4000", map[string]string{"a": "1"})
	serve := func(r *Release) string {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { json.NewEncoder(w).Encode(r) }))
		t.Cleanup(s.Close)
		return s.URL
	}
	if _, err := latestAt(context.Background(), serve(rel), "", ""); err != nil {
		t.Fatal(err)
	}
	bad := *rel
	bad.Assets = map[string]Asset{"a": {URL: "https://evil/a", SHA256: strings.Repeat("cd", 32)}}
	if _, err := latestAt(context.Background(), serve(&bad), "", ""); err == nil {
		t.Fatal("a swapped hash was taken")
	}
}
