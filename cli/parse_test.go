package cli

import (
	"strings"
	"testing"
)

func TestParseStructuredAction(t *testing.T) {
	cmd, err := Parse("question ivar ledger")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if cmd.Kind != CmdAction {
		t.Fatalf("command kind %v", cmd.Kind)
	}
	if cmd.Intent.Verb != "question" {
		t.Errorf("verb %q", cmd.Intent.Verb)
	}
	if cmd.Intent.Args.Target != "e_ivar" {
		t.Errorf("target %q, expected e_ivar", cmd.Intent.Args.Target)
	}
	if cmd.Intent.Args.Topic != "f_ledger" {
		t.Errorf("topic %q, expected f_ledger", cmd.Intent.Args.Topic)
	}
}

func TestParseAcceptsFullIdentifiers(t *testing.T) {
	// The player may enter a short name or a full id from the facts output.
	cmd, _ := Parse("question e_ivar f_ledger")
	if cmd.Intent.Args.Target != "e_ivar" || cmd.Intent.Args.Topic != "f_ledger" {
		t.Errorf("full identifiers distorted: %+v", cmd.Intent.Args)
	}
}

func TestParseSingleArgVerbs(t *testing.T) {
	cases := map[string]struct{ verb, target string }{
		"examine body":     {"examine", "e_body"},
		"search warehouse": {"search", "e_warehouse"},
		"stake_out quay":   {"stake_out", "e_quay"},
	}
	for line, want := range cases {
		cmd, err := Parse(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if string(cmd.Intent.Verb) != want.verb || string(cmd.Intent.Args.Target) != want.target {
			t.Errorf("%q -> %q %q", line, cmd.Intent.Verb, cmd.Intent.Args.Target)
		}
	}
}

func TestParseCompareTakesTwoFacts(t *testing.T) {
	cmd, err := Parse("compare alibi seen_at_quay")
	if err != nil {
		t.Fatal(err)
	}
	if cmd.Kind != CmdCompare {
		t.Fatalf("command kind %v", cmd.Kind)
	}
	if len(cmd.Facts) != 2 || cmd.Facts[0] != "f_alibi" || cmd.Facts[1] != "f_seen_at_quay" {
		t.Errorf("facts = %v", cmd.Facts)
	}
}

func TestParseBareCommands(t *testing.T) {
	cases := map[string]CommandKind{
		"facts": CmdFacts, "state": CmdState, "clocks": CmdClocks,
		"help": CmdHelp, "accuse": CmdAccuse, "quit": CmdQuit,
	}
	for line, want := range cases {
		cmd, err := Parse(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if cmd.Kind != want {
			t.Errorf("%q -> %v, expected %v", line, cmd.Kind, want)
		}
	}
}

func TestParseTheorizeKeepsFreeText(t *testing.T) {
	cmd, err := Parse("theorize токе подменил запись в гроссбухе")
	if err != nil {
		t.Fatal(err)
	}
	if cmd.Intent.Args.Text != "токе подменил запись в гроссбухе" {
		t.Errorf("hypothesis text distorted: %q", cmd.Intent.Args.Text)
	}
}

func TestParseRejectsUnknownVerb(t *testing.T) {
	if _, err := Parse("interrogate ivar"); err == nil {
		t.Error("unknown verb accepted")
	}
}

func TestParseIgnoresBlankAndComments(t *testing.T) {
	// Script mode reads files with comments — they must not become turns.
	for _, line := range []string{"", "   ", "# это комментарий"} {
		cmd, err := Parse(line)
		if err != nil {
			t.Fatalf("%q produced an error: %v", line, err)
		}
		if cmd.Kind != CmdNone {
			t.Errorf("%q parsed as command %v", line, cmd.Kind)
		}
	}
}

func TestParseRejectsWrongArity(t *testing.T) {
	// question without a topic is a valid open question (see TestParseOpenQuestion);
	// arity catches something else: a question with no addressee at all, or extra arguments.
	if _, err := Parse("question"); err == nil {
		t.Error("question without an addressee accepted")
	}
	if _, err := Parse("question ivar f_x f_y"); err == nil {
		t.Error("question with an extra argument accepted")
	}
	if _, err := Parse("compare alibi"); err == nil {
		t.Error("compare with one fact accepted")
	}
}

// --- direct speech ---

// "Что нового?" used to parse as look, even though the player was speaking aloud.
// Quotes resolve the ambiguity and cost zero model calls.
func TestSpeechRecognisedByMarker(t *testing.T) {
	cases := map[string]string{
		`"Что нового?"`:       "Что нового?",
		`«Что нового?»`:       "Что нового?",
		`— Что нового?`:       "Что нового?",
		`- Что нового?`:       "Что нового?",
		`'Что нового?'`:       "Что нового?",
		`«Берн, что слышно?»`: "Берн, что слышно?",
	}
	for line, want := range cases {
		cmd, err := Parse(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if cmd.Kind != CmdAction || cmd.Intent.Verb != "say" {
			t.Errorf("%q -> kind %v verb %q, expected action say", line, cmd.Kind, cmd.Intent.Verb)
			continue
		}
		if cmd.Intent.Args.Text != want {
			t.Errorf("%q -> said %q, expected %q", line, cmd.Intent.Args.Text, want)
		}
	}
}

func TestCommandsAreNotMistakenForSpeech(t *testing.T) {
	for _, line := range []string{"look", "question ivar ledger", "facts", "quit"} {
		cmd, err := Parse(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if cmd.Intent.Verb == "say" {
			t.Errorf("command %q accepted as direct speech", line)
		}
	}
}

func TestEmptySpeechIsNotSpeech(t *testing.T) {
	for _, line := range []string{`""`, `«»`, `—`, `- `} {
		if said, _, ok := Speech(line); ok {
			t.Errorf("%q accepted as speech: %q", line, said)
		}
	}
}

// Quotes need not be at the start: «Обращаясь к Нильсу — "а ты ничего не
// видел?"» is ordinary notation, and the rest of the line carries the addressee.
func TestSpeechFoundInsideLineWithRemainder(t *testing.T) {
	cases := []struct{ line, said, rest string }{
		{`Обращаясь к Нильсу - "А ты ничего не видел?"`, "А ты ничего не видел?", "Обращаясь к Нильсу -"},
		{`Берну: «что слышно?»`, "что слышно?", "Берну:"},
		{`говорю "привет" и жду`, "привет", "говорю и жду"},
	}
	for _, c := range cases {
		said, rest, ok := Speech(c.line)
		if !ok {
			t.Errorf("%q not recognised as speech", c.line)
			continue
		}
		if said != c.said {
			t.Errorf("%q -> said %q, expected %q", c.line, said, c.said)
		}
		if strings.TrimSpace(rest) != strings.TrimSpace(c.rest) {
			t.Errorf("%q -> remainder %q, expected %q", c.line, rest, c.rest)
		}
	}
}

// A prop is addressed by its own identifier. Prepending "e_" would send the
// player to a non-existent entity — and the refusal would reveal that the target
// was a prop.
func TestPropIdentifierKeepsItsPrefix(t *testing.T) {
	cmd, err := Parse("look p_crates")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if cmd.Intent.Args.Target != "p_crates" {
		t.Errorf("target %q, expected p_crates", cmd.Intent.Args.Target)
	}
}

// push is a prefix for any hard action. It cannot be a command on its own: the
// decision is about a specific roll, not in general.
func TestPushIsAPrefixToAnyHardAction(t *testing.T) {
	cmd, err := Parse("push examine e_body")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if !cmd.Intent.Push {
		t.Error("push flag lost")
	}
	if cmd.Intent.Verb != "examine" || cmd.Intent.Args.Target != "e_body" {
		t.Errorf("action under prefix parsed incorrectly: %+v", cmd.Intent)
	}
}

func TestPushWithoutActionIsAnError(t *testing.T) {
	if _, err := Parse("push"); err == nil {
		t.Error("push without action accepted")
	}
}

// Present as a structured command: an item is required, an addressee is not.
// Prefixes may be omitted, as with entities and facts.
func TestParsePresent(t *testing.T) {
	cmd, err := Parse("present writ bern")
	if err != nil {
		t.Fatal(err)
	}
	if cmd.Intent.Verb != "present" {
		t.Fatalf("verb %q", cmd.Intent.Verb)
	}
	if cmd.Intent.Args.Item != "i_writ" {
		t.Errorf("item %q — prefix not appended", cmd.Intent.Args.Item)
	}
	if cmd.Intent.Args.Target != "e_bern" {
		t.Errorf("addressee %q", cmd.Intent.Args.Target)
	}

	// Full identifiers from output are inserted as-is.
	full, err := Parse("present i_writ e_bern")
	if err != nil || full.Intent.Args.Item != "i_writ" || full.Intent.Args.Target != "e_bern" {
		t.Errorf("full identifiers parsed as %+v (%v)", full.Intent.Args, err)
	}
}

// Present without an item is not a command: something must be presented.
func TestParsePresentNeedsItem(t *testing.T) {
	if _, err := Parse("present"); err == nil {
		t.Error("present without an item was accepted")
	}
}

func TestParseItemsCommand(t *testing.T) {
	cmd, err := Parse("items")
	if err != nil {
		t.Fatal(err)
	}
	if cmd.Kind != CmdItems {
		t.Errorf("command parsed as %v", cmd.Kind)
	}
}

// Prefixes are appended to all verbs except one: use_item was not appending
// them, and "use_item hammers" was going to a roll on a prop that does not exist.
// The object for this verb lives in two tables, so a bare name means a prop and
// a carried item is named explicitly.
func TestParseUseItemAddsPrefix(t *testing.T) {
	bare, err := Parse("use_item hammers")
	if err != nil {
		t.Fatal(err)
	}
	if bare.Intent.Args.Item != "p_hammers" {
		t.Errorf("bare name parsed as %q", bare.Intent.Args.Item)
	}
	carried, err := Parse("use_item i_lantern")
	if err != nil {
		t.Fatal(err)
	}
	if carried.Intent.Args.Item != "i_lantern" {
		t.Errorf("carried item renamed to %q", carried.Intent.Args.Item)
	}
}

// Ask a person without naming a topic: the player does not know fact identifiers
// and has no way to learn them. Three consecutive playtests ran into exactly this
// — people were mute because there was no way to ask them anything.
func TestParseOpenQuestion(t *testing.T) {
	open, err := Parse("question sigrid")
	if err != nil {
		t.Fatalf("open question did not parse: %v", err)
	}
	if open.Intent.Args.Target != "e_sigrid" || open.Intent.Args.Topic != "" {
		t.Errorf("parsed as %+v", open.Intent.Args)
	}

	named, err := Parse("question sigrid f_ivar_debt")
	if err != nil || named.Intent.Args.Topic != "f_ivar_debt" {
		t.Errorf("question with topic broke: %+v (%v)", named.Intent.Args, err)
	}
}

// A question with no target at all is meaningless: someone must be asked.
func TestParseQuestionStillNeedsSomeone(t *testing.T) {
	if _, err := Parse("question"); err == nil {
		t.Error("question into the void was accepted")
	}
}
