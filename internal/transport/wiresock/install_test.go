package wiresock

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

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

func TestAnInstallThatCantWorkIsNotRepeatedAtEachTry(t *testing.T) {
	for name, c := range map[string]struct {
		err       error
		soon, all int // installs run right after, and after the hold
	}{
		"installer failing": {fmt.Errorf("x: %w", errInstaller), 1, 2},
		"file changed":      {errorreport.In("wiresock checksum", errChecksum), 1, 2},
		"no network":        {errorreport.In("wiresock download", errors.New("x")), 2, 3},
		"installed":         {nil, 2, 3},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var h holdOff
				runs := 0
				try := func() {
					if err := h.do(func() error { runs++; return c.err }); !errors.Is(err, c.err) {
						t.Errorf("answered %v, want %v", err, c.err)
					}
				}
				try()
				time.Sleep(30 * time.Second)
				try()
				if runs != c.soon {
					t.Errorf("%d installs in 30s, want %d", runs, c.soon)
				}
				time.Sleep(holdFor)
				try()
				if runs != c.all {
					t.Errorf("%d installs after the hold, want %d", runs, c.all)
				}
			})
		})
	}
}

func TestTheSilentInstallNeverRestartsTheComputer(t *testing.T) {
	if !slices.Contains(silentInstall, "/norestart") {
		t.Errorf("switches = %q", silentInstall)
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
