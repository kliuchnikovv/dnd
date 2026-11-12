package cli

import (
	"strings"
	"testing"

	"github.com/kliuchnikovv/dnd/view"
)

// TestTokenInputResolvesLikeNumber — an option token and its number are one
// application path: the session expands the token into the same intent as the
// number and drives it through the same applyIntent. A divergence in output
// would mean a second path to the same turn — exactly what a single apply
// avoids.
func TestTokenInputResolvesLikeNumber(t *testing.T) {
	var outNum strings.Builder
	sNum := NewSession(renderGame(t), strings.NewReader(""), &outNum).WithAffordances()
	sNum.Start()

	var outTok strings.Builder
	sTok := NewSession(renderGame(t), strings.NewReader(""), &outTok).WithAffordances()
	sTok.Start()

	offered := sTok.Offered()
	if len(offered) == 0 {
		t.Fatal("no options at start")
	}
	token := view.OptionToken(offered[0])

	sNum.Feed("1")
	sTok.Feed(token)

	if outNum.String() != outTok.String() {
		t.Errorf("token and number diverged:\n num=%q\n tok=%q", outNum.String(), outTok.String())
	}
}
