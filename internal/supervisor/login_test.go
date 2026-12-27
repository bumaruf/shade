package supervisor

import (
	"net/http"
	"testing"

	"github.com/bumaruf/discord-go-vpn/internal/errorreport"
	"github.com/bumaruf/discord-go-vpn/internal/transport"
	"github.com/bumaruf/discord-go-vpn/internal/wg"
)

func TestDiscordOpensOnceSomeoneLogsIn(t *testing.T) {
	h := newHarness(t, Options{DiscordPath: discordPath}, step{loggedOut: 3, drop: true}, fail)
	h.run()
	open := "open-discord#1 " + discordPath
	h.wantEvents("start#1", open, open, open, open, "close#1", "wait 3s", "restart-discord "+discordPath)

	waiting, opened := h.probes[0], h.probes[len(h.probes)-1]
	if waiting.State != StateHealthy || waiting.DiscordTunneled || waiting.Warning != loginWarning {
		t.Errorf("while nobody is logged in: %+v", waiting)
	}
	if !opened.DiscordTunneled || opened.Warning != "" {
		t.Errorf("after the login: %+v", opened)
	}
}

func TestATunnelThatDropsBeforeTheLoginWaitsAgainInTheNext(t *testing.T) {
	h := newHarness(t, Options{DiscordPath: discordPath}, step{loggedOut: 1, drop: true, dropsWaiting: true}, step{loggedOut: 1, dropsWaiting: true, drop: true}, fail)
	h.run()
	if len(h.probes) != 2 {
		t.Fatalf("probes = %+v, want one in each tunnel", h.probes)
	}
	if again := h.probes[1]; again.OpeningDiscord || again.Warning != loginWarning {
		t.Errorf("in the second tunnel: %+v", again)
	}
}

func TestADiscordOpenedAfterTheLoginStaysOutsideOnceHandedBack(t *testing.T) {
	h := newHarness(t, Options{DiscordPath: discordPath}, step{loggedOut: 1, drop: true}, fail, fail, fail)
	h.run()
	restarts := 0
	for _, e := range h.events {
		if e == "restart-discord "+discordPath {
			restarts++
		}
	}
	if restarts != 1 {
		t.Errorf("Discord reopened outside %d times, want only the hand-back: %q", restarts, h.events)
	}
}

func TestNobodyLoggedInIsNotReported(t *testing.T) {
	if got := reported(t, errorreport.DiscordNotOpened, 0, http.StatusOK, step{loggedOut: 2}); len(got) != 0 {
		t.Errorf("received %+v", got)
	}
}

func TestADiscordThatFailsAfterTheLoginIsReported(t *testing.T) {
	if got := reported(t, errorreport.DiscordNotOpened, 1, http.StatusOK, step{loggedOut: 1, openErr: errStart}); len(got) != 1 {
		t.Errorf("received %+v, want one", got)
	}
}

type vacantTransport struct{ transport.Transport }

func (vacantTransport) Empty() bool                  { return true }
func (vacantTransport) Traffic() (wg.Traffic, error) { return wg.Traffic{}, nil }

func TestATunnelWaitingForALoginIsNotOneThePersonQuit(t *testing.T) {
	s := New(Options{})
	s.useMeter(vacantTransport{})
	if !s.Empty() {
		t.Fatal("an empty tunnel says it isn't")
	}
	s.awaitingLogin.Store(true)
	if s.Empty() {
		t.Error("the wait passes for a Discord the person quit, which an update leaves closed")
	}
}
