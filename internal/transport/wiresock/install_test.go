package wiresock

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/bumaruf/discord-go-vpn/internal/errorreport"
)

func serve(t *testing.T, status int, body string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func sum(body string) string {
	s := sha256.Sum256([]byte(body))
	return hex.EncodeToString(s[:])
}

func TestDownloadKeepsAnInstallerWithThePinnedSum(t *testing.T) {
	srv := serve(t, http.StatusOK, "installer")
	path, err := download(t.Context(), installer{url: srv.URL, sha256: sum("installer")}, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(path); string(data) != "installer" {
		t.Errorf("downloaded %q", data)
	}
	if !strings.HasSuffix(path, ".exe") {
		t.Errorf("%s isn't something Windows runs", path)
	}
}

func TestDownloadRefusesAnyOtherFile(t *testing.T) {
	for name, c := range map[string]struct {
		status int
		body   string
		cause  string
	}{
		"changed":        {http.StatusOK, "something else", "wiresock checksum"},
		"cut short":      {http.StatusOK, "instal", "wiresock checksum"},
		"gone":           {http.StatusNotFound, "installer", "wiresock download: http 404"},
		"server failing": {http.StatusBadGateway, "", "wiresock download: http 502"},
	} {
		t.Run(name, func(t *testing.T) {
			srv, dir := serve(t, c.status, c.body), t.TempDir()
			path, err := download(t.Context(), installer{url: srv.URL, sha256: sum("installer")}, dir)
			if err == nil {
				t.Fatalf("kept %s", path)
			}
			if got := errorreport.Cause(err); got != c.cause {
				t.Errorf("cause = %q, want %q", got, c.cause)
			}
			if left, _ := os.ReadDir(dir); len(left) != 0 {
				t.Errorf("left %v behind", left)
			}
		})
	}
}

func TestEveryWindowsBuildHasItsInstaller(t *testing.T) {
	for _, arch := range []string{"amd64", "arm64"} {
		in, ok := installers[arch]
		if !ok || !strings.HasPrefix(in.url, "https://") || len(in.sha256) != 64 {
			t.Errorf("%s: %+v", arch, in)
		}
	}
}
