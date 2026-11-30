package e2e

import (
	"strings"
	"testing"

	"github.com/kliuchnikovv/dnd/actor"
	"github.com/kliuchnikovv/dnd/cases"
	"github.com/kliuchnikovv/dnd/core"
	"github.com/kliuchnikovv/dnd/llm"
	"github.com/kliuchnikovv/dnd/master"
	"github.com/kliuchnikovv/dnd/rules/threshold"
)

// The read scope is enforced by the way the prompt is assembled, not by a
// separate assertion about it.
//
// The test here is the counterfactual: it narrows a role's scope in the
// registry and checks that the material actually shrinks. A check that only
// confirms the current scope is in force proves nothing — the whole point of
// the mechanism is that a role cannot be handed a fact its scope does not
// allow, and only a narrowed scope shows that.

// narrowed — the capability of a role with a scope removed.
func narrowed(role llm.Role, drop llm.ReadScope) llm.Capability {
	c := llm.Capabilities[role]
	out := llm.Capability{}
	for _, s := range c.Reads {
		if s != drop {
			out.Reads = append(out.Reads, s)
		}
	}
	out.Proposes = c.Proposes
	return out
}

// The actor's material follows the registry: drop the party knowledge from
// the actor's scope and the case facts leave its material.
func TestTheActorsMaterialFollowsTheRegistry(t *testing.T) {
	original := llm.Capabilities[llm.RoleActor]
	defer func() { llm.Capabilities[llm.RoleActor] = original }()

	speaker := actor.Speaker{ID: "e_bern", Name: "Берн, стражник", Voice: "сухой"}
	sit := actor.Situation{
		Verb:    "talk_to",
		Setting: "the harbour",
		Known:   []actor.Known{{ID: "f_body_found", Text: "the body was found"}},
		Scene:   []string{"the quay"},
	}

	// With the scope as declared, the fact is in the material.
	withFact := actor.AllowedMaterialFor(speaker, sit)
	if !containsText(withFact, "the body was found") {
		t.Fatalf("the fact is not in the material even with the full scope: %v", withFact)
	}

	// Narrow the scope, and the fact must leave.
	llm.Capabilities[llm.RoleActor] = narrowed(llm.RoleActor, llm.ReadPartyKnowledge)
	withoutFact := actor.AllowedMaterialFor(speaker, sit)
	if containsText(withoutFact, "the body was found") {
		t.Errorf("the fact stayed in the material after the scope was narrowed: %v", withoutFact)
	}
	if !containsText(withoutFact, "the quay") {
		t.Errorf("the scene left the material too: %v", withoutFact)
	}
}

// The narrator's prose material follows the registry the same way.
func TestTheNarratorsMaterialFollowsTheRegistry(t *testing.T) {
	original := llm.Capabilities[llm.RoleNarrator]
	defer func() { llm.Capabilities[llm.RoleNarrator] = original }()

	w := master.World{Setting: "the harbour", Scene: []string{"the quay"}}

	withOutcome := master.ProseMaterialFor("the frame", w, []string{"the roll was 12"})
	if !containsText(withOutcome, "the roll was 12") {
		t.Fatalf("the outcome is not in the material: %v", withOutcome)
	}

	llm.Capabilities[llm.RoleNarrator] = narrowed(llm.RoleNarrator, llm.ReadMechanicalOutcome)
	withoutOutcome := master.ProseMaterialFor("the frame", w, []string{"the roll was 12"})
	if containsText(withoutOutcome, "the roll was 12") {
		t.Errorf("the outcome stayed after the scope was narrowed: %v", withoutOutcome)
	}
}

// A role that reads nothing gets nothing. The registry's silence means
// "reads nothing", and the filter must honour that.
func TestARoleThatReadsNothingGetsNothing(t *testing.T) {
	original := llm.Capabilities[llm.RoleActor]
	defer func() { llm.Capabilities[llm.RoleActor] = original }()

	speaker := actor.Speaker{ID: "e_bern", Name: "Берн, стражник", Voice: "сухой"}
	sit := actor.Situation{
		Verb:  "talk_to",
		Known: []actor.Known{{ID: "f_body_found", Text: "the body was found"}},
		Scene: []string{"the quay"},
	}

	llm.Capabilities[llm.RoleActor] = llm.Capability{}
	got := actor.AllowedMaterialFor(speaker, sit)
	if len(got) != 0 {
		t.Errorf("a role that reads nothing got %v", got)
	}
}

// The material never carries the case truth. There is no scope for it, so
// there is no way to tag it, so it cannot be assembled — but the guarantee
// must also hold at the level of the actual prompt.
func TestNoPromptCarriesTheCaseTruth(t *testing.T) {
	g := harbourGame(t)
	// The truth of the case is not in the scene hint, and the actor's
	// material is built from what the party knows.
	sit := actor.Situation{
		Verb:  "talk_to",
		Known: actor.KnownTopics(g),
		Scene: actor.SceneOf(g, "e_bern"),
	}
	speaker := actor.Speaker{ID: "e_bern", Name: "Берн, стражник", Voice: "сухой"}
	material := actor.AllowedMaterialFor(speaker, sit)
	for _, m := range material {
		if strings.Contains(m, "виновен") || strings.Contains(m, "убийца") {
			t.Errorf("the material carries something like the truth: %q", m)
		}
	}
}

// The role registry is the single truth: a role that is not declared reads
// nothing, and the filter honours that at runtime rather than by test.
func TestAnUndeclaredRoleGetsNoMaterial(t *testing.T) {
	speaker := actor.Speaker{ID: "e_bern", Name: "Берн, стражник", Voice: "сухой"}
	sit := actor.Situation{Verb: "talk_to", Scene: []string{"the quay"}}

	// The role under test is not in the registry at all.
	original := llm.Capabilities[llm.RoleActor]
	delete(llm.Capabilities, llm.RoleActor)
	defer func() { llm.Capabilities[llm.RoleActor] = original }()

	if got := actor.AllowedMaterialFor(speaker, sit); len(got) != 0 {
		t.Errorf("an undeclared role got %v", got)
	}
}

func containsText(xs []string, want string) bool {
	for _, x := range xs {
		if strings.Contains(x, want) {
			return true
		}
	}
	return false
}

// harbourGame — the harbour case, for the material tests.
func harbourGame(t *testing.T) *core.Game {
	t.Helper()
	cfg, err := cases.Load("../cases/harbour/case.json")
	if err != nil {
		t.Fatal(err)
	}
	cfg.Rules = threshold.New()
	return core.NewGame(*cfg)
}
