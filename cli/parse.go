// Package cli — structured input and rendering. No natural language:
// "question ivar ledger", not "I'll ask the blacksmith about the book".
package cli

import (
	"errors"
	"strings"

	"github.com/kliuchnikovv/dnd/core"
	"github.com/kliuchnikovv/dnd/store"
)

type CommandKind int

const (
	CmdNone CommandKind = iota
	CmdAction
	CmdCompare
	CmdAccuse
	CmdFacts
	CmdState
	CmdClocks
	CmdItems
	CmdHelp
	CmdQuit
	CmdRest
	CmdSurvey
)

type Command struct {
	Kind   CommandKind
	Intent core.Intent
	Facts  []store.FactID
	// Text — the remainder of the line outside quotes, or the argument of
	// unstructured commands. For speech it holds the addressee hint.
	Text string
}

var ErrUnknownVerb = errors.New("unknown action")

// speechPairs — paired speech delimiters. The player marks themselves that
// they are playing a character, and no model call is spent parsing such a line.
var speechPairs = [][2]string{{`"`, `"`}, {"«", "»"}, {"'", "'"}, {""", """}}

// speechDashes — speech via dash: the whole line is treated as direct speech
// in this form.
var speechDashes = []string{"—", "–", "-"}

// Speech extracts direct speech and the remainder of the line.
//
// Quotes are searched ANYWHERE, not only at the start: "Addressing Nils —
// 'did you see anything?'" is a normal input, and the remainder is needed to
// know who is being addressed.
func Speech(line string) (said, rest string, ok bool) {
	line = strings.TrimSpace(line)
	for _, pair := range speechPairs {
		open := strings.Index(line, pair[0])
		if open < 0 {
			continue
		}
		tail := line[open+len(pair[0]):]
		close := strings.Index(tail, pair[1])
		if close < 0 {
			continue
		}
		said = strings.TrimSpace(tail[:close])
		if said == "" {
			continue
		}
		rest = strings.Join(strings.Fields(line[:open]+" "+tail[close+len(pair[1]):]), " ")
		return said, rest, true
	}
	for _, dash := range speechDashes {
		if !strings.HasPrefix(line, dash) {
			continue
		}
		if said = strings.TrimSpace(strings.TrimPrefix(line, dash)); said != "" {
			return said, "", true
		}
	}
	return "", "", false
}

// Parse parses one input line. Empty lines and comment lines return CmdNone:
// a scripted run reads the same files a human writes.
func Parse(line string) (Command, error) {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasPrefix(line, "#") {
		return Command{Kind: CmdNone}, nil
	}
	// Direct speech is recognised before everything else: "What's new?" in
	// quotes is a character's line, not a look-around command.
	if said, rest, ok := Speech(line); ok {
		return Command{Kind: CmdAction, Text: rest, Intent: core.Intent{
			Verb: "say", Args: core.Args{Text: said},
		}}, nil
	}
	fields := strings.Fields(line)
	// push — a prefix, not a command: the risk decision is made about a
	// specific roll. The word alone means nothing.
	push := false
	if fields[0] == "push" {
		if len(fields) == 1 {
			return Command{}, errors.New("push requires an action: push examine e_body")
		}
		push, fields = true, fields[1:]
	}
	head, rest := fields[0], fields[1:]

	switch head {
	case "survey":
		return Command{Kind: CmdSurvey}, nil
	case "facts":
		return Command{Kind: CmdFacts}, nil
	case "state":
		return Command{Kind: CmdState}, nil
	case "clocks":
		return Command{Kind: CmdClocks}, nil
	case "items":
		return Command{Kind: CmdItems}, nil
	case "help":
		return Command{Kind: CmdHelp}, nil
	case "accuse":
		return Command{Kind: CmdAccuse}, nil
	case "quit", "exit":
		return Command{Kind: CmdQuit}, nil
	case "rest":
		if len(rest) != 1 || (rest[0] != "short" && rest[0] != "long") {
			return Command{}, errors.New("rest requires short or long")
		}
		return Command{Kind: CmdRest, Text: rest[0]}, nil
	case "compare":
		if len(rest) != 2 {
			return Command{}, errors.New("compare requires exactly two facts")
		}
		return Command{Kind: CmdCompare, Facts: []store.FactID{
			factID(rest[0]), factID(rest[1]),
		}}, nil
	}

	def, ok := core.LookupVerb(head)
	if !ok {
		return Command{}, ErrUnknownVerb
	}

	cmd := Command{Kind: CmdAction, Intent: core.Intent{Verb: def.Verb, Push: push}}
	switch head {
	case "theorize", "say", "emote":
		cmd.Intent.Args.Text = strings.Join(rest, " ")
		return cmd, nil
	case "move_zone":
		if len(rest) != 1 {
			return Command{}, errors.New("move_zone requires a node")
		}
		cmd.Intent.Args.Node = nodeID(rest[0])
		return cmd, nil
	case "question", "ask_about":
		// The topic is optional: the player has no way to get an unknown fact's
		// identifier, and without an open question people are silent to them. A
		// named topic is a refinement ("ask about this specifically"), not a
		// precondition for the conversation.
		if len(rest) == 0 || len(rest) > 2 {
			return Command{}, errors.New(head + " requires a source and, if needed, a topic")
		}
		cmd.Intent.Args.Target = entityID(rest[0])
		if len(rest) == 2 {
			cmd.Intent.Args.Topic = factID(rest[1])
		}
		return cmd, nil
	case "cross_reference":
		// Cross-referencing without a fact is meaningless: you cross-reference
		// a record WITH something known.
		if len(rest) != 2 {
			return Command{}, errors.New("cross_reference requires a record and a known fact")
		}
		cmd.Intent.Args.Target = entityID(rest[0])
		cmd.Intent.Args.Topic = factID(rest[1])
		return cmd, nil
	case "present":
		// The addressee is optional: the "present to node" form is left for the
		// future by design, and the grammar does not forbid it.
		if len(rest) == 0 || len(rest) > 2 {
			return Command{}, errors.New("present requires an item and, if needed, an addressee")
		}
		cmd.Intent.Args.Item = string(itemID(rest[0]))
		if len(rest) == 2 {
			cmd.Intent.Args.Target = entityID(rest[1])
		}
		return cmd, nil
	case "use_item":
		if len(rest) != 1 {
			return Command{}, errors.New("use_item requires an item")
		}
		// This verb's object lives in two tables: a tool can be a node prop or
		// a carried item. A bare name means a prop (the common case); a carried
		// item is named explicitly with the i_ prefix.
		cmd.Intent.Args.Item = string(propID(rest[0]))
		return cmd, nil
	case "use_ability":
		if len(rest) != 1 {
			return Command{}, errors.New("use_ability requires an ability")
		}
		cmd.Intent.Args.Ability = rest[0]
		return cmd, nil
	case "look":
		// The target is optional: "look" surveys the surroundings, "look p_crates"
		// examines a detail.
		if len(rest) == 1 {
			cmd.Intent.Args.Target = entityID(rest[0])
		}
		return cmd, nil
	}

	if len(rest) != 1 {
		return Command{}, errors.New(head + " requires one target")
	}
	cmd.Intent.Args.Target = entityID(rest[0])
	return cmd, nil
}

// Prefixes can be omitted: "ivar" and "e_ivar" are the same. Identifiers from
// facts output paste as-is; short names are quicker to type.
func entityID(s string) store.EntityID { return store.EntityID(withPrefix(s, "e_")) }
func factID(s string) store.FactID     { return store.FactID(withPrefix(s, "f_")) }
func nodeID(s string) store.NodeID     { return store.NodeID(withPrefix(s, "n_")) }
func itemID(s string) store.ItemID     { return store.ItemID(withPrefix(s, "i_")) }
func propID(s string) store.PropID     { return store.PropID(withPrefix(s, "p_")) }

// knownPrefixes — identifiers that are already typed. Adding "e_" to a prop
// is wrong: the player would address a non-existent entity, and the refusal
// would tell them the target was inert.
var knownPrefixes = []string{"e_", "p_", "f_", "n_", "i_"}

func withPrefix(s, prefix string) string {
	for _, p := range knownPrefixes {
		if strings.HasPrefix(s, p) {
			return s
		}
	}
	return prefix + s
}
