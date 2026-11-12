package cases

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/kliuchnikovv/dnd/store"
)

func decodeFile(t *testing.T, raw []byte) File {
	t.Helper()
	var f File
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatalf("parsing reference case: %v", err)
	}
	return f
}

func mutate(t *testing.T, edit func(*File)) error {
	t.Helper()
	raw, err := os.ReadFile("testdata/minimal.json")
	if err != nil {
		t.Fatal(err)
	}
	f := decodeFile(t, raw)
	edit(&f)
	return validateFile(f)
}

func TestMinimalCaseIsValid(t *testing.T) {
	if _, err := Load("testdata/minimal.json"); err != nil {
		t.Fatalf("reference case failed validation: %v", err)
	}
}

func TestFactWithoutMandatoryHolderIsRejected(t *testing.T) {
	err := mutate(t, func(f *File) { f.FactHolders[0].Mandatory = false })
	if err == nil || !strings.Contains(err.Error(), "mandatory") {
		t.Fatalf("fact without mandatory holder was accepted: %v", err)
	}
}

func TestDanglingHolderReferenceIsRejected(t *testing.T) {
	err := mutate(t, func(f *File) { f.FactHolders[0].HolderID = "e_nobody" })
	if err == nil || !strings.Contains(err.Error(), "e_nobody") {
		t.Fatalf("ghost holder was accepted: %v", err)
	}
}

func TestAsymmetricAdjacencyIsRejected(t *testing.T) {
	err := mutate(t, func(f *File) { f.Locations[1].Adjacent = nil })
	if err == nil || !strings.Contains(err.Error(), "adjacency") {
		t.Fatalf("one-way passage was accepted: %v", err)
	}
}

func TestMissingFlavourKeyIsRejected(t *testing.T) {
	err := mutate(t, func(f *File) { delete(f.Flavour, "clock.suspicion.filled") })
	if err == nil || !strings.Contains(err.Error(), "clock.suspicion.filled") {
		t.Fatalf("missing flavour key was accepted: %v", err)
	}
}

func TestTruthSlotWithoutTokenIsRejected(t *testing.T) {
	err := mutate(t, func(f *File) { f.Truth.Why = "нет_такого_токена" })
	if err == nil || !strings.Contains(err.Error(), "why") {
		t.Fatalf("correct answer unreachable by any token was accepted: %v", err)
	}
}

func TestUnknownVerbInGateIsRejected(t *testing.T) {
	err := mutate(t, func(f *File) { f.FactHolders[0].Gate.Verbs = []string{"hack"} })
	if err == nil || !strings.Contains(err.Error(), "hack") {
		t.Fatalf("non-existent verb in gate was accepted: %v", err)
	}
}

func TestValidatorReportsEveryViolationAtOnce(t *testing.T) {
	err := mutate(t, func(f *File) {
		f.FactHolders[0].Mandatory = false
		f.FactHolders[0].HolderID = "e_nobody"
	})
	if err == nil {
		t.Fatal("violations not detected")
	}
	if !strings.Contains(err.Error(), "mandatory") || !strings.Contains(err.Error(), "e_nobody") {
		t.Errorf("not all violations reported: %v", err)
	}
}

func TestDanglingRequirementReferenceIsRejected(t *testing.T) {
	err := mutate(t, func(f *File) {
		f.FactHolders[0].Gate.Requires = store.RequireAll("f_nonexistent")
	})
	if err == nil || !strings.Contains(err.Error(), "f_nonexistent") {
		t.Fatalf("dangling reference in prerequisites was accepted: %v", err)
	}
}

func TestRequirementThresholdOutOfRangeIsRejected(t *testing.T) {
	err := mutate(t, func(f *File) {
		f.FactHolders[0].Gate.Requires = store.RequireN(5, "f_ligature")
	})
	if err == nil || !strings.Contains(err.Error(), "threshold") {
		t.Fatalf("threshold exceeding prerequisite count was accepted: %v", err)
	}
}

// A prop is inert: it cannot hold a fact. Type-based checking is impossible
// while props and entities are separate tables, so the loader does it.
func TestPropCannotHoldAFact(t *testing.T) {
	err := mutate(t, func(f *File) {
		f.Props = append(f.Props, store.SceneProp{
			ID: "p_crates", Node: "n_quay", Name: "Ящики в углу", Tags: []string{"cover"},
		})
		f.FactHolders[0].HolderID = "p_crates"
	})
	if err == nil || !strings.Contains(err.Error(), "inert") {
		t.Fatalf("prop accepted as a fact holder: %v", err)
	}
}

// A tag outside the modifier vocabulary is decorative, and decorative tags
// must not exist: a prop must change something in a roll.
func TestPropTagOutsideVocabularyIsRejected(t *testing.T) {
	err := mutate(t, func(f *File) {
		f.Props = append(f.Props, store.SceneProp{
			ID: "p_rug", Node: "n_quay", Name: "Ковёр", Tags: []string{"уютный"},
		})
	})
	if err == nil || !strings.Contains(err.Error(), "уютный") {
		t.Fatalf("decorative tag was accepted: %v", err)
	}
}

func TestPropInUnknownNodeIsRejected(t *testing.T) {
	err := mutate(t, func(f *File) {
		f.Props = append(f.Props, store.SceneProp{
			ID: "p_lamp", Node: "n_nowhere", Name: "Фонарь", Tags: []string{"dark"},
		})
	})
	if err == nil || !strings.Contains(err.Error(), "n_nowhere") {
		t.Fatalf("prop in non-existent node was accepted: %v", err)
	}
}

// A prop without prose prints as "[prop.p_rug]" and thus exposes itself.
func TestPropWithoutTextIsRejected(t *testing.T) {
	err := mutate(t, func(f *File) {
		f.Props = append(f.Props, store.SceneProp{
			ID: "p_rug", Node: "n_quay", Name: "Ковёр", Tags: []string{"narrow"},
		})
	})
	if err == nil || !strings.Contains(err.Error(), "p_rug") {
		t.Fatalf("prop without text was accepted: %v", err)
	}
}

// Without a clause a correct accusation prints nothing: the player reaches the
// end and gets no resolution. This is a hole in the DoD, not cosmetics.
func TestFactBehindTruthTokenNeedsASummationClause(t *testing.T) {
	err := mutate(t, func(f *File) { f.Facts[0].SummationClause = "" })
	if err == nil || !strings.Contains(err.Error(), "clause") {
		t.Fatalf("truth-answer fact without clause was accepted: %v", err)
	}
}

func TestCaseWithoutAftermathIsRejected(t *testing.T) {
	err := mutate(t, func(f *File) { f.Aftermath = "" })
	if err == nil || !strings.Contains(err.Error(), "aftermath") {
		t.Fatalf("case without aftermath was accepted: %v", err)
	}
}

func TestCaseWithoutColdCaseTextIsRejected(t *testing.T) {
	err := mutate(t, func(f *File) { f.ColdCase = "" })
	if err == nil || !strings.Contains(err.Error(), "cold_case") {
		t.Fatalf("case without cold-case text was accepted: %v", err)
	}
}

// Exactly one guarantee is needed. A second holder of the same fact is a
// confirmation, and confirmations must cost a roll: otherwise corroboration
// assembles itself and the die plays no part in the investigation at all.
func TestSecondMandatoryHolderOfTheSameFactIsRejected(t *testing.T) {
	err := mutate(t, func(f *File) {
		second := f.FactHolders[0]
		second.HolderID = "e_toke"
		second.Gate.Verbs = []string{"question"}
		f.FactHolders = append(f.FactHolders, second)
	})
	if err == nil || !strings.Contains(err.Error(), "confirmation") {
		t.Fatalf("second mandatory holder was accepted: %v", err)
	}
}

// The last link in the flavour chain is the shared verb key. Without it a
// probe against a target with no facts left prints "[examine.e_bern]" — the
// player sees a raw key instead of a world response.
func TestVerbWithoutGenericFlavourIsRejected(t *testing.T) {
	err := mutate(t, func(f *File) { delete(f.Flavour, "examine") })
	if err == nil || !strings.Contains(err.Error(), "examine") {
		t.Fatalf("verb without shared text was accepted: %v", err)
	}
}

// A fact behind a truth-answer token by definition explains what happened —
// so it must be concept. The marking has no effect in M1a, but will be an
// input to the M1b generator validator, and must not arrive there incorrectly.
func TestTruthFactMarkedAsTransitionIsRejected(t *testing.T) {
	err := mutate(t, func(f *File) { f.Facts[0].Kind = store.FactTransition })
	if err == nil || !strings.Contains(err.Error(), "concept") {
		t.Fatalf("truth-answer fact marked as transition was accepted: %v", err)
	}
}

// An item referenced by a gate must be obtainable. Otherwise the case looks
// completable, but the fact is locked forever — visible 40 minutes in, not at load.
func TestGateOnUnobtainableItemIsRejected(t *testing.T) {
	err := mutate(t, func(f *File) {
		f.Items = append(f.Items, store.Item{ID: "i_writ", Kind: "credential", Name: "Предписание"})
		f.FactHolders[0].Gate.RequiresItems = []store.ItemID{"i_writ"}
	})
	if err == nil {
		t.Fatal("gate on unobtainable item passed validation")
	}
	if !strings.Contains(err.Error(), "i_writ") {
		t.Errorf("message does not name the item: %v", err)
	}
}

// An item in the starting inventory is obtainable by definition.
func TestGateOnStartingItemIsAccepted(t *testing.T) {
	err := mutate(t, func(f *File) {
		f.Items = append(f.Items, store.Item{ID: "i_writ", Kind: "credential", Name: "Предписание"})
		f.StartInventory = append(f.StartInventory, "i_writ")
		f.FactHolders[0].Gate.RequiresItems = []store.ItemID{"i_writ"}
	})
	if err != nil {
		t.Errorf("gate on starting item was rejected: %v", err)
	}
}

// An item granted by a fact is also obtainable: there is a path to it, just longer.
func TestGateOnItemGrantedByFactIsAccepted(t *testing.T) {
	err := mutate(t, func(f *File) {
		f.Items = append(f.Items, store.Item{ID: "i_knife", Kind: "evidence", Name: "Нож"})
		f.Facts[0].GrantsItem = "i_knife"
		f.FactHolders[0].Gate.RequiresItems = []store.ItemID{"i_knife"}
	})
	if err != nil {
		t.Errorf("gate on item granted by fact was rejected: %v", err)
	}
}

// A gate on an item that is not in the case at all is an author typo.
func TestGateOnUnknownItemIsRejected(t *testing.T) {
	err := mutate(t, func(f *File) {
		f.FactHolders[0].Gate.RequiresItems = []store.ItemID{"i_нет_такого"}
	})
	if err == nil || !strings.Contains(err.Error(), "i_нет_такого") {
		t.Errorf("gate on non-existent item passed: %v", err)
	}
}

// A fact granting an item that is not in items is the same typo from the other
// side: learning the fact would grant the party nothing.
func TestFactGrantingUnknownItemIsRejected(t *testing.T) {
	err := mutate(t, func(f *File) { f.Facts[0].GrantsItem = "i_нет_такого" })
	if err == nil || !strings.Contains(err.Error(), "i_нет_такого") {
		t.Errorf("granting non-existent item passed: %v", err)
	}
}

// A prop tag is now a typo: instrumentality moved to kind, and the message
// must tell the author that, not just reject the case.
func TestPropToolTagIsRejectedWithAPointer(t *testing.T) {
	err := mutate(t, func(f *File) { f.Props[0].Tags = []string{"tool"} })
	if err == nil {
		t.Fatal("tag outside vocabulary passed")
	}
	if !strings.Contains(err.Error(), "kind") {
		t.Errorf("message does not say where instrumentality moved: %v", err)
	}
}

// Item kind is a closed vocabulary: a typo silently makes the item useless.
func TestUnknownItemKindIsRejected(t *testing.T) {
	err := mutate(t, func(f *File) {
		f.Items = append(f.Items, store.Item{ID: "i_x", Kind: "credentials", Name: "Бумага"})
	})
	if err == nil || !strings.Contains(err.Error(), "credentials") {
		t.Errorf("kind outside vocabulary passed: %v", err)
	}
}

// A hint pointing to a fact the party already knows at the start will NEVER
// fire: Hint skips known facts. The validator used to miss this, and the
// reference case had exactly that — two tests failed on "hunch is silent"
// before it turned out that silence was correct.
func TestHintAtStartFactIsRejected(t *testing.T) {
	err := mutate(t, func(f *File) {
		f.Hints = map[store.FactID]string{"f_ligature": "Посмотрите на шею."}
	})
	if err == nil || !strings.Contains(err.Error(), "f_ligature") {
		t.Errorf("useless hint was accepted: %v", err)
	}
}

// A case with something to discover must be able to help a stuck player:
// otherwise a first-session player quietly closes the console.
func TestCaseWithObtainableFactsNeedsAHint(t *testing.T) {
	err := mutate(t, func(f *File) {
		f.Facts = append(f.Facts, store.Fact{ID: "f_second", Key: "второй"})
		f.Hints = nil
	})
	if err == nil || !strings.Contains(err.Error(), "hint") {
		t.Errorf("case without hints was accepted: %v", err)
	}
}

// But a case where all facts are given at start cannot require hints:
// there is nothing to point to. This is how minimal test cases are structured.
func TestCaseWithNothingToFindNeedsNoHint(t *testing.T) {
	if err := mutate(t, func(f *File) { f.Hints = nil }); err != nil {
		t.Errorf("case with no obtainable facts rejected for missing hints: %v", err)
	}
}

// A hint must not name a person who does NOT hold that fact.
// A live run got "Ivar never leaves the bar, ask him about the money", even
// though f_ivar_debt is held by Sigrid: the hint sent the player to the wrong
// target, and that survived both the author's review and my own.
func TestHintNamingANonHolderIsRejected(t *testing.T) {
	raw, err := os.ReadFile("../cases/harbour/case.json")
	if err != nil {
		t.Fatal(err)
	}
	f := decodeFile(t, raw)
	// Ivar is the blacksmith in the case, but f_ivar_debt is held by the widow, not him.
	f.Hints["f_ivar_debt"] = "Ивар не отходит от стойки. Спросите его про деньги."

	err = validateFile(f)
	if err == nil || !strings.Contains(err.Error(), "f_ivar_debt") {
		t.Errorf("hint pointing to wrong holder was accepted: %v", err)
	}
}

// Naming the actual holder is valid: the hint points directly to them.
func TestHintNamingItsOwnHolderIsAccepted(t *testing.T) {
	raw, err := os.ReadFile("../cases/harbour/case.json")
	if err != nil {
		t.Fatal(err)
	}
	f := decodeFile(t, raw)
	f.Hints["f_ivar_debt"] = "С Сигрид вы так и не поговорили."

	if err := validateFile(f); err != nil {
		t.Errorf("hint naming the correct holder was rejected: %v", err)
	}
}

// Both hand-authored cases must pass this check as-is.
func TestHandwrittenCasesNameNoWrongHolders(t *testing.T) {
	for _, path := range []string{"../cases/harbour/case.json", "../cases/forte_merlo/case.json"} {
		if _, err := Load(path); err != nil {
			t.Errorf("%s: %v", path, err)
		}
	}
}

// A typo in start_places — a place that doesn't exist — must be caught at
// load time, not leave the player with no exit.
func TestValidateRejectsUnknownStartPlace(t *testing.T) {
	err := mutate(t, func(f *File) {
		f.StartPlaces = []store.NodeID{"n_нет"}
	})
	if err == nil {
		t.Error("non-existent start place was accepted")
	}
}
