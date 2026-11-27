package e2e

import (
	"os/exec"
	"strings"
	"testing"
)

// The world layer (ADR-0001) sits above the domain and below the
// presentation. Its dependencies are fixed by what it is:
//
//   - it reads and writes the store — the world it works on;
//   - it knows the core — the events it applies are the core's records;
//   - it knows the capability registry — the curator's authority lives there.
//
// What it must NOT know: the presentation. The worker has no business
// rendering anything, and a dependency on cli or tui would put the terminal
// and the phone in the middle of a layer that lives between turns.
//
// The direction is also fixed the other way: nothing in the domain may
// depend on the worker. The core records the event and stops there; if the
// core knew the worker, the layer between turns would be reachable from a
// turn, and the whole point is that it is not.
func TestWorldLayerDependsOnTheDomainAndNotTheOtherWay(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", "../world").Output()
	if err != nil {
		t.Fatalf("go list ../world: %v", err)
	}
	deps := string(out)

	// The world layer needs the domain.
	for _, need := range []string{"github.com/kliuchnikovv/dnd/store",
		"github.com/kliuchnikovv/dnd/core"} {
		if !strings.Contains(deps, need) {
			t.Errorf("world не тянет %q — слой без домена не с чем работать", need)
		}
	}
	// It must not reach the presentation.
	for _, forbidden := range []string{
		"github.com/kliuchnikovv/dnd/cli",
		"github.com/kliuchnikovv/dnd/tui",
		"github.com/kliuchnikovv/dnd/view",
	} {
		if strings.Contains(deps, forbidden) {
			t.Errorf("world тянет %q — слой между ходами не рисует ничего", forbidden)
		}
	}
}

// The reverse direction: the domain must not know the worker. The core
// records a world event and stops there. If the core could call the worker,
// the layer between turns would be reachable from inside a turn, and the
// race ADR-0001 names — "the player changed what the worker rewrote" — would
// become a race inside a single turn.
func TestTheDomainDoesNotDependOnTheWorldLayer(t *testing.T) {
	for _, layer := range []string{"../core", "../store", "../rules/threshold"} {
		out, err := exec.Command("go", "list", "-deps", layer).Output()
		if err != nil {
			t.Fatalf("go list %s: %v", layer, err)
		}
		if strings.Contains(string(out), "github.com/kliuchnikovv/dnd/world") {
			t.Errorf("%s тянет world — слой между ходами не должен быть достижим из хода", layer)
		}
	}
}
