package scope

import (
	"strings"
	"testing"

	"github.com/kliuchnikovv/dnd/llm"
)

// The filter is the registry: a role reads what the registry says, and
// nothing else.
func TestSelectGivesOnlyWhatTheRegistryAllows(t *testing.T) {
	var m Material
	m.Add(llm.ReadScenePublic, "the quay")
	m.Add(llm.ReadPartyKnowledge, "the body was found")
	m.Add(llm.ReadAuthoredFlavour, "the harbour's customs")

	got := Select(llm.RoleActor, m)

	// The actor reads scene, party knowledge and the authored frame.
	if !contains(got, "the quay") {
		t.Errorf("the actor does not get the scene: %v", got)
	}
	if !contains(got, "the body was found") {
		t.Errorf("the actor does not get the party knowledge: %v", got)
	}
	if !contains(got, "the harbour's customs") {
		t.Errorf("the actor does not get the authored frame: %v", got)
	}
}

// A role that may not read a scope does not get it — this is the whole
// point of the package.
func TestSelectDropsWhatTheRoleMayNotRead(t *testing.T) {
	var m Material
	m.Add(llm.ReadScenePublic, "the quay")
	m.Add(llm.ReadMechanicalOutcome, "the roll was 12 against 10")

	// The narrator reads the mechanical outcome; the options role does not.
	got := Select(llm.RoleOptions, m)
	if contains(got, "the roll was 12 against 10") {
		t.Errorf("the options role got the mechanical outcome: %v", got)
	}
	if !contains(got, "the quay") {
		t.Errorf("the options role lost the scene: %v", got)
	}
}

// A role that is not declared reads nothing. The registry's silence means
// "reads nothing", not "may read everything" — the same rule the proposal
// side has always had.
func TestAnUndeclaredRoleReadsNothing(t *testing.T) {
	var m Material
	m.Add(llm.ReadScenePublic, "the quay")

	if got := Select(llm.Role("nobody"), m); len(got) != 0 {
		t.Errorf("an undeclared role reads %v", got)
	}
}

// The order is kept: the prompt reads in a fixed order, and a prompt whose
// order changes between two turns is a prompt whose diff is noise.
func TestSelectKeepsTheMaterialOrder(t *testing.T) {
	var m Material
	m.Add(llm.ReadScenePublic, "first")
	m.Add(llm.ReadPartyKnowledge, "second")
	m.Add(llm.ReadScenePublic, "third")

	got := Select(llm.RoleActor, m)
	want := []string{"first", "second", "third"}
	if len(got) != len(want) {
		t.Fatalf("got %d entries, expected %d: %v", len(got), len(want), got)
	}
	for i, w := range want {
		if got[i] != w {
			t.Errorf("entry %d is %q, expected %q", i, got[i], w)
		}
	}
}

// Empty material is not material: a blank line in the prompt is noise, and
// the filter would have to special-case it everywhere.
func TestEmptyMaterialIsDropped(t *testing.T) {
	var m Material
	m.Add(llm.ReadScenePublic, "   ")
	m.Add(llm.ReadScenePublic, "")
	m.Add(llm.ReadScenePublic, "the quay")

	got := Select(llm.RoleActor, m)
	if len(got) != 1 || got[0] != "the quay" {
		t.Errorf("got %v, expected one entry", got)
	}
}

// Has answers about one scope.
func TestHasAnswersAboutOneScope(t *testing.T) {
	if !Has(llm.RoleActor, llm.ReadOwnDossier) {
		t.Error("the actor does not read its own dossier")
	}
	if Has(llm.RoleOptions, llm.ReadOwnDossier) {
		t.Error("the options role reads a dossier")
	}
}

// Missing reports the gap between what a role may read and what it was
// given. It is a report, not a filter: the filter is Select, and this is
// for the audit and for the tests.
func TestMissingReportsTheGap(t *testing.T) {
	got := Missing(llm.RoleOptions, []llm.ReadScope{
		llm.ReadScenePublic, llm.ReadOwnDossier,
	})
	if len(got) != 1 || got[0] != llm.ReadOwnDossier {
		t.Errorf("got %v, expected the dossier alone", got)
	}
}

// The scope of the case truth is absent by construction: there is no
// ReadScope constant for it, so it cannot be declared for anyone, and
// material of that kind cannot be constructed at all.
//
// The test is here rather than in the llm package because this is the
// consequence that matters: a scope that does not exist is a scope nobody
// can hold.
func TestThereIsNoScopeForTheCaseTruth(t *testing.T) {
	for _, role := range llm.AllRoles() {
		for _, s := range llm.Capabilities[role].Reads {
			lower := strings.ToLower(string(s))
			for _, forbidden := range []string{"truth", "secret", "allholder"} {
				if strings.Contains(lower, forbidden) {
					t.Errorf("the role %q reads %q", role, s)
				}
			}
		}
	}
}

func contains(xs []string, want string) bool {
	for _, x := range xs {
		if x == want {
			return true
		}
	}
	return false
}
