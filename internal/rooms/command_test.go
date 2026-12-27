//go:build (linux && !android) || windows

package rooms

import (
	"os"
	"strings"
	"testing"

	"github.com/bumaruf/discord-go-vpn/internal/errorreport"
)

func TestACommandThatFailsKeepsItsExitCode(t *testing.T) {
	err := run(os.Args[0], "-no-such-flag")
	if got := errorreport.Cause(err); got != "exit 2" {
		t.Errorf("cause = %q of %v", got, err)
	}
	if !strings.Contains(err.Error(), "no-such-flag") {
		t.Errorf("%v doesn't say what the command answered", err)
	}
}
