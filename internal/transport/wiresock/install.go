package wiresock

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/bumaruf/discord-go-vpn/internal/errorreport"
)

// installer is one of WireSock's own installers. The service downloads it itself because winget
// belongs to a person's account, and the service runs as SYSTEM.
type installer struct{ url, sha256 string }

const (
	installerVersion = "3.10.1.0"
	installerURL     = "https://wiresock.net/_api/download-release.php?product=wiresock-secure-connect-sdk&channel=winget&version=" +
		installerVersion + "&platform="

	maxInstallerSize = 64 << 20
)

// installers, by GOARCH, are those of the NTKERNEL.WireSockVPNClientCLI manifest in
// microsoft/winget-pkgs, whose sums change with installerVersion.
var installers = map[string]installer{
	"amd64": {installerURL + "x64", "24544fc90e7518bdc42d80a50764f726093bc1d215df9b99a42d014d97a88432"},
	"arm64": {installerURL + "ARM64", "1cbe8a3b5210822d8ded336422095f4694c1d8a7ec527a8886fb5f34403c5559"},
}

type statusError int

func (e statusError) Error() string       { return fmt.Sprintf("o site do WireSock respondeu %d", int(e)) }
func (e statusError) ReportCause() string { return fmt.Sprintf("http %d", int(e)) }

var errChecksum = errors.New("o instalador do WireSock baixado não confere com o esperado")

// download puts in's file in dir and returns its path, once its sum matches.
func download(ctx context.Context, in installer, dir string) (path string, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, in.url, nil)
	if err != nil {
		return "", err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", errorreport.In("wiresock download", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", errorreport.In("wiresock download", statusError(res.StatusCode))
	}

	f, err := os.CreateTemp(dir, "wiresock-*.exe")
	if err != nil {
		return "", err
	}
	defer func() {
		if err != nil {
			_ = os.Remove(f.Name())
		}
	}()
	hash := sha256.New()
	_, err = io.Copy(io.MultiWriter(f, hash), io.LimitReader(res.Body, maxInstallerSize))
	if err = errors.Join(err, f.Close()); err != nil {
		return "", errorreport.In("wiresock download", err)
	}
	if !strings.EqualFold(hex.EncodeToString(hash.Sum(nil)), in.sha256) {
		return "", errorreport.In("wiresock checksum", errChecksum)
	}
	return f.Name(), nil
}
