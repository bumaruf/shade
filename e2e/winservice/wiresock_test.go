//go:build e2e && windows

package winservice

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/windows"

	"github.com/bumaruf/discord-go-vpn/internal/transport/wiresock"
)

// asSystemEnv marks the run of this test binary as SYSTEM.
const asSystemEnv = "SHADE_E2E_WIRESOCK"

// TestTheServicesAccountInstallsWireSock runs the install as SYSTEM, as the service does,
// which has no winget. It also tells when the pinned installer is gone from WireSock's site.
func TestTheServicesAccountInstallsWireSock(t *testing.T) {
	if _, err := wiresock.Find(); err == nil {
		t.Skip("WireSock is already installed")
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	log, done := filepath.Join(dir, "log.txt"), filepath.Join(dir, "done.txt")
	script := filepath.Join(dir, "install.cmd")
	lines := fmt.Sprintf("@echo off\r\nset %s=1\r\n\"%s\" -test.v -test.run \"^TestInstallWireSock$\" > \"%s\" 2>&1\r\necho done > \"%s\"\r\n",
		asSystemEnv, exe, log, done)
	if err := os.WriteFile(script, []byte(lines), 0o600); err != nil {
		t.Fatal(err)
	}
	const task = "shade-e2e-wiresock"
	schtasks := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("schtasks", args...).CombinedOutput(); err != nil {
			t.Fatalf("schtasks %v: %v\n%s", args, err, out)
		}
	}
	schtasks("/Create", "/F", "/TN", task, "/RU", "SYSTEM", "/SC", "ONCE", "/ST", "00:00", "/TR", `"`+script+`"`)
	t.Cleanup(func() { _ = exec.Command("schtasks", "/Delete", "/F", "/TN", task).Run() })
	schtasks("/Run", "/TN", task)

	for deadline := time.Now().Add(5 * time.Minute); time.Now().Before(deadline); time.Sleep(time.Second) {
		if _, err := os.Stat(done); err == nil {
			break
		}
	}
	out, _ := os.ReadFile(log)
	t.Logf("as SYSTEM:\n%s", out)
	if path, err := wiresock.Find(); err != nil {
		t.Errorf("WireSock isn't installed: %v", err)
	} else {
		t.Logf("installed at %s", path)
	}
}

// TestInstallWireSock is what the task above runs.
func TestInstallWireSock(t *testing.T) {
	if os.Getenv(asSystemEnv) == "" {
		t.Skip("run by TestTheServicesAccountInstallsWireSock")
	}
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		t.Fatal(err)
	}
	if !user.User.Sid.IsWellKnown(windows.WinLocalSystemSid) {
		t.Fatalf("running as %s, not as SYSTEM", user.User.Sid)
	}
	if err := wiresock.Install(); err != nil {
		t.Fatal(err)
	}
}
