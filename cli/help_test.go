package cli

import (
	"regexp"
	"strings"
	"testing"
)

// The help text is the player's only teacher: they have no other instructions.
// A help line whose form the parser does not accept is not merely useless — it
// leads to a dead end and looks like a game malfunction.
//
// A playtest confirmed this: the player tried the documented forms `search
// <локация>` and `stake_out <локация>` three times, got "no such entity in the
// case", and concluded the mechanic was unavailable.
//
// This test holds the help text to a contract: every placeholder has a sample
// value, and the form from the help must parse into an intent with THAT value in
// THAT field.
var placeholders = map[string]struct {
	sample string
	field  func(Command) string
}{
	"<цель>":        {"e_toke", func(c Command) string { return string(c.Intent.Args.Target) }},
	"<вещь>":        {"i_writ", func(c Command) string { return c.Intent.Args.Item }},
	"<источник>":    {"e_toke", func(c Command) string { return string(c.Intent.Args.Target) }},
	"<предмет>":     {"e_body", func(c Command) string { return string(c.Intent.Args.Target) }},
	"<запись>":      {"e_ledger", func(c Command) string { return string(c.Intent.Args.Target) }},
	"<тема>":        {"f_x", func(c Command) string { return string(c.Intent.Args.Topic) }},
	"[тема]":        {"f_x", func(c Command) string { return string(c.Intent.Args.Topic) }},
	"<факт>":        {"f_x", func(c Command) string { return string(c.Intent.Args.Topic) }},
	"<узел>":        {"n_quay", func(c Command) string { return string(c.Intent.Args.Node) }},
	"<текст>":       {"догадка", func(c Command) string { return c.Intent.Args.Text }},
	"<способность>": {"a_x", func(c Command) string { return c.Intent.Args.Ability }},
	"[кому]":        {"e_toke", func(c Command) string { return string(c.Intent.Args.Target) }},
}

// exempt — forms this test cannot verify. Each has a reason:
// push is a prefix for another action, not a command with its own argument.
var exempt = map[string]bool{"push": true}

// factPairs — verbs whose "facts" land in a fact pair rather than in a topic.
var factPairs = map[string]bool{"compare": true}

var helpLine = regexp.MustCompile(`^([a-z_]+)((?:\s+[<\[][^>\]]+[>\]])*)`)

func TestHelpFormsActuallyParse(t *testing.T) {
	for _, line := range strings.Split(Render{}.Help(), "\n") {
		m := helpLine.FindStringSubmatch(strings.TrimSpace(line))
		if m == nil {
			continue // "реплика", rest short|long and other special forms
		}
		verb, args := m[1], strings.Fields(m[2])
		if len(args) == 0 || exempt[verb] {
			continue // no way to verify argumentless commands or prefixes
		}
		if factPairs[verb] {
			// A fact pair lands in Facts, not in a topic: verify the pair's contents.
			cmd, err := Parse(verb + " f_a f_b")
			if err != nil {
				t.Errorf("help promises %q %s, but the parser rejects it: %v",
					verb, strings.Join(args, " "), err)
				continue
			}
			if len(cmd.Facts) != 2 || cmd.Facts[0] != "f_a" || cmd.Facts[1] != "f_b" {
				t.Errorf("help promises %q %s, but facts parsed as %v",
					verb, strings.Join(args, " "), cmd.Facts)
			}
			continue
		}

		var parts []string
		var checks []func(Command) string
		var names []string
		for _, a := range args {
			ph, ok := placeholders[a]
			if !ok {
				t.Errorf("%s: placeholder %s not described in the test — add a sample", verb, a)
				continue
			}
			parts = append(parts, ph.sample)
			checks = append(checks, ph.field)
			names = append(names, a)
		}
		if len(parts) != len(args) {
			continue
		}

		cmd, err := Parse(verb + " " + strings.Join(parts, " "))
		if err != nil {
			t.Errorf("help promises %q %s, but the parser rejects it: %v",
				verb, strings.Join(args, " "), err)
			continue
		}
		for i, check := range checks {
			if got := check(cmd); got != parts[i] {
				t.Errorf("help promises %q %s: %s should land in its field, but the field contains %q",
					verb, strings.Join(args, " "), names[i], got)
			}
		}
	}
}
