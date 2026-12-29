package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// releaseArchive packs a binary the way release.yml does for this platform.
func releaseArchive(t *testing.T, asset, name string) []byte {
	t.Helper()
	var buf bytes.Buffer
	body := []byte("new binary")
	if strings.HasSuffix(asset, ".zip") {
		zw := zip.NewWriter(&buf)
		w, _ := zw.Create(name)
		_, _ = w.Write(body)
		_ = zw.Close()
		return buf.Bytes()
	}
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	_ = tw.WriteHeader(&tar.Header{Name: name, Mode: 0o755, Size: int64(len(body))})
	_, _ = tw.Write(body)
	_ = tw.Close()
	_ = gz.Close()
	return buf.Bytes()
}

func TestUpdateVerifiesChecksum(t *testing.T) {
	asset, name := assetFor("v9.9.9")
	archive := releaseArchive(t, asset, name)
	good := fmt.Sprintf("%x  %s\n", sha256.Sum256(archive), asset)
	for label, c := range map[string]struct {
		sum string
		ok  bool
	}{
		"match": {good, true}, "mismatch": {strings.Repeat("0", 64) + "  " + asset, false},
		"empty": {"", false}, "missing": {"404", false},
	} {
		t.Run(label, func(t *testing.T) {
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch {
				case r.URL.Path == "/v9.9.9/"+asset:
					_, _ = w.Write(archive)
				case r.URL.Path == "/v9.9.9/"+asset+".sha256" && c.sum != "404":
					_, _ = w.Write([]byte(c.sum))
				default:
					http.NotFound(w, r)
				}
			}))
			defer ts.Close()
			defer func(old string) { releaseBase = old }(releaseBase)
			releaseBase = ts.URL
			bin, err := downloadReleaseBinary("v9.9.9")
			if c.ok && (err != nil || string(bin) != "new binary") {
				t.Fatalf("got %q, %v", bin, err)
			}
			if !c.ok && err == nil {
				t.Fatal("unverified download was accepted")
			}
		})
	}
}

// Homebrew owns the files it installs, so updating has to go through it.
func TestUpdateCommand(t *testing.T) {
	for exe, want := range map[string]string{
		"/opt/homebrew/Cellar/mdserve/0.9.0/bin/mdserve":              "brew upgrade mdserve",
		"/home/linuxbrew/.linuxbrew/Cellar/mdserve/0.9.0/bin/mdserve": "brew upgrade mdserve",
		"/Users/me/.local/bin/mdserve":                                "mdserve update",
	} {
		if got := updateCommand(exe); got != want {
			t.Errorf("updateCommand(%s) = %q, want %q", exe, got, want)
		}
	}
}
