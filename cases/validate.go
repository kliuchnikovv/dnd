package cases

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/kliuchnikovv/dnd/core"
	"github.com/kliuchnikovv/dnd/naming"
	"github.com/kliuchnikovv/dnd/store"
)

// validateFile checks the invariants of a hand-authored case. Fails at load
// time, not 40 minutes into a run. Returns all violations at once: fixing a
// case one message per launch takes hours instead of minutes.
// namedIn — which people from the case are named in the text. Case-insensitive
// matching is handled by naming: a second copy here would drift from the first.
//
// Only DISTINCTIVE words of a name are compared. naming.Mentions is generous
// by design — "Toke, guild scribe" is found by the word "guild", and that's
// correct for player input: ambiguity is resolved further down the chain. Here
// there is no way to resolve it, and a false alarm aborts the case launch, so
// a word that also appears in a location name or another entity's name is not
// counted as a name. Without this, a valid hint "the guild office keeps
// records" read as a mention of the scribe.
func namedIn(text string, f File) map[store.EntityID]bool {
	lower := strings.ToLower(text)
	out := map[store.EntityID]bool{}
	for _, e := range f.Entities {
		if e.Kind != store.EntityNPC {
			continue
		}
		for _, w := range distinctiveWords(e, f) {
			if naming.Mentions(lower, w) {
				out[e.ID] = true
				break
			}
		}
	}
	return out
}

// distinctiveWords — words in the name that point to this specific person.
func distinctiveWords(who store.Entity, f File) []string {
	var out []string
	for _, w := range strings.Fields(strings.ToLower(who.Name)) {
		w = strings.Trim(w, ",.;:!?«»\"'()")
		if len([]rune(w)) < 4 || sharedWord(w, who.ID, f) {
			continue
		}
		out = append(out, w)
	}
	return out
}

// sharedWord — this word appears elsewhere: in a location name or another
// entity's name. Such a word does not uniquely identify a person.
func sharedWord(word string, self store.EntityID, f File) bool {
	for _, l := range f.Locations {
		if naming.Mentions(strings.ToLower(l.Name), word) {
			return true
		}
	}
	for _, e := range f.Entities {
		if e.ID != self && naming.Mentions(strings.ToLower(e.Name), word) {
			return true
		}
	}
	return false
}

func validateFile(f File) error {
	var bad []string
	add := func(format string, args ...any) { bad = append(bad, fmt.Sprintf(format, args...)) }

	entities := map[store.EntityID]bool{}
	for _, e := range f.Entities {
		entities[e.ID] = true
		if e.Node != "" && !hasLocation(f, e.Node) {
			add("entity %s is placed at non-existent node %s", e.ID, e.Node)
		}
	}
	facts := map[store.FactID]bool{}
	for _, fact := range f.Facts {
		facts[fact.ID] = true
	}

	// Adjacency is symmetric: a one-way connection is almost always a typo.
	for _, l := range f.Locations {
		for _, n := range l.Adjacent {
			if !hasLocation(f, n) {
				add("node %s leads to non-existent node %s", l.ID, n)
				continue
			}
			if !adjacent(f, n, l.ID) {
				add("broken adjacency: %s -> %s exists but the reverse does not", l.ID, n)
			}
		}
	}

	mandatory := map[store.FactID]bool{}
	for _, h := range f.FactHolders {
		if !facts[h.FactID] {
			add("fact holder references non-existent fact %s", h.FactID)
		}
		if !entities[h.HolderID] {
			add("fact %s is held by non-existent entity %s", h.FactID, h.HolderID)
		}
		if len(h.Gate.Verbs) == 0 {
			add("fact holder %s has an empty verb list", h.FactID)
		}
		for _, v := range h.Gate.Verbs {
			if _, ok := core.LookupVerb(v); !ok {
				add("gate of fact %s references non-existent verb %q", h.FactID, v)
			}
		}
		if req := h.Gate.Requires; req != nil && len(req.Of) > 0 {
			for _, r := range req.Of {
				if !facts[r] {
					add("gate of fact %s requires non-existent fact %s", h.FactID, r)
				}
			}
			if req.N < 1 || req.N > len(req.Of) {
				add("gate of fact %s sets threshold %d with %d prerequisites",
					h.FactID, req.N, len(req.Of))
			}
		}
		if h.Mandatory {
			if mandatory[h.FactID] {
				add("fact %s has more than one mandatory holder: a second source is "+
					"a confirmation, and it must cost a roll", h.FactID)
			}
			mandatory[h.FactID] = true
		}
	}

	// The only protection against "a die roll killed the case".
	for _, fact := range f.Facts {
		if !mandatory[fact.ID] && !revealedByCompare(f, fact.ID) {
			add("fact %s has no mandatory holder", fact.ID)
		}
	}

	// Props: inert by design, but references and tags still need checking.
	props := map[store.PropID]bool{}
	for _, p := range f.Props {
		props[p.ID] = true
		if !hasLocation(f, p.Node) {
			add("prop %s is placed at non-existent node %s", p.ID, p.Node)
		}
		if entities[store.EntityID(p.ID)] {
			add("identifier %s is used by both a prop and an entity", p.ID)
		}
		if strings.TrimSpace(p.Text) == "" {
			add("prop %s has no text — it will render as a placeholder", p.ID)
		}
		for _, tag := range p.Tags {
			if !store.KnownPropTag(tag) {
				add("prop %s carries tag %q: the tag dictionary is empty, "+
					"instrumentality is set via kind:%q, environment lives on the node",
					p.ID, tag, store.ToolKind)
			}
		}
	}
	for _, h := range f.FactHolders {
		if props[store.PropID(h.HolderID)] {
			add("prop %s cannot hold fact %s: props are inert", h.HolderID, h.FactID)
		}
	}

	// Every slot of the correct answer must be reachable via a token under a fact.
	tokens := map[string]map[store.Token]bool{}
	for _, t := range f.Tokens {
		if !facts[t.Fact] {
			add("token %s references non-existent fact %s", t.Token, t.Fact)
		}
		if tokens[t.Slot] == nil {
			tokens[t.Slot] = map[store.Token]bool{}
		}
		tokens[t.Slot][t.Token] = true
	}
	for slot, want := range map[string]store.Token{
		"who": f.Truth.Who, "how": f.Truth.How, "when": f.Truth.When, "why": f.Truth.Why,
	} {
		if !tokens[slot][want] {
			add("correct answer slot %s is not covered by any token", slot)
		}
	}

	for _, c := range f.Contradictions {
		for _, id := range []store.FactID{c.A, c.B, c.Reveals} {
			if !facts[id] {
				add("contradiction references non-existent fact %s", id)
			}
		}
		if f.Flavour[c.FlavourKey] == "" {
			add("contradiction has no text at key %s", c.FlavourKey)
		}
	}

	for _, cl := range f.Clocks {
		if cl.Segments <= 0 {
			add("clock %s has a non-positive segment count", cl.ID)
		}
		if cl.OnFill.FlavourKey != "" && f.Flavour[cl.OnFill.FlavourKey] == "" {
			add("clock %s has no text at key %s", cl.ID, cl.OnFill.FlavourKey)
		}
	}

	for _, u := range f.FactUnlocks {
		if !facts[u.FactID] {
			add("unlock originates from non-existent fact %s", u.FactID)
		}
		switch u.UnlocksKind {
		case "topic":
			if !facts[store.FactID(u.UnlocksID)] {
				add("unlock opens non-existent topic %s", u.UnlocksID)
			}
		case "node":
			if !hasLocation(f, store.NodeID(u.UnlocksID)) {
				add("unlock opens non-existent node %s", u.UnlocksID)
			}
		case "entity":
			if !entities[store.EntityID(u.UnlocksID)] {
				add("unlock opens non-existent entity %s", u.UnlocksID)
			}
		default:
			add("unknown unlock kind %q", u.UnlocksKind)
		}
	}

	for _, n := range f.StartPlaces {
		if !hasLocation(f, n) {
			add("start place %s does not exist", n)
		}
	}

	for _, d := range f.Dossiers {
		if !entities[d.Entity] {
			add("dossier is for non-existent entity %s", d.Entity)
		}
		for _, k := range d.KnowsAbout {
			if !facts[k] {
				add("dossier %s knows non-existent fact %s", d.Entity, k)
			}
		}
		// A speaking character with no wants is reactive: they only answer, never
		// initiate. A conversation with such a character reads like a lookup, not a person.
		if len(d.TalksAbout) > 0 && len(d.Wants) == 0 {
			add("dossier %s has no wants — the character only responds", d.Entity)
		}
		for _, w := range d.Wants {
			if strings.TrimSpace(w) == "" {
				add("dossier %s has an empty want", d.Entity)
			}
		}
		// Disposition outside a reasonable range is almost always a typo: the scale
		// is read as words, and beyond this range there are no words.
		if d.Disposition < -3 || d.Disposition > 3 {
			add("dossier %s has disposition %d outside range -3..3", d.Entity, d.Disposition)
		}
	}

	// A shared verb key is the last link in the flavour chain. Without it a probe
	// against a target with no remaining facts prints the raw [key].
	usedVerbs := map[string]bool{}
	for _, h := range f.FactHolders {
		for _, v := range h.Gate.Verbs {
			usedVerbs[v] = true
		}
	}
	verbs := make([]string, 0, len(usedVerbs))
	for v := range usedVerbs {
		verbs = append(verbs, v)
	}
	sort.Strings(verbs)
	for _, v := range verbs {
		if strings.TrimSpace(f.Flavour[v]) == "" {
			add("verb %s has no shared text — an empty probe will print [%s.target]", v, v)
		}
	}

	// Resolution: every fact behind a correct-answer token must have a clause,
	// otherwise a correct accusation prints nothing.
	truthTokens := map[string]store.Token{
		"who": f.Truth.Who, "how": f.Truth.How, "when": f.Truth.When, "why": f.Truth.Why,
	}
	clause := map[store.FactID]string{}
	kind := map[store.FactID]store.FactKind{}
	for _, fact := range f.Facts {
		clause[fact.ID] = fact.SummationClause
		kind[fact.ID] = fact.Kind
	}
	for _, t := range f.Tokens {
		if truthTokens[t.Slot] != t.Token {
			continue
		}
		if strings.TrimSpace(clause[t.Fact]) == "" {
			add("fact %s has no resolution clause, but is behind token %s", t.Fact, t.Token)
		}
		// A fact behind a truth token by definition explains what happened.
		if kind[t.Fact] != store.FactConcept {
			add("fact %s is behind a truth token but is marked as %s, should be concept",
				t.Fact, kind[t.Fact])
		}
	}
	// The hunch hint is the only channel of help for a stuck player. Without it
	// a player blocked in the first session quietly closes the console. A hint
	// needs no speaker — it belongs to the player, not to a character.
	//
	// It is required only where there is something to discover. A case where all
	// facts are given at start can only point to known things — and the hunch
	// stays silent for known things by design.
	// The briefing is mandatory. Without it the player does not know why they are
	// here, and everything that relies on the crime scene or a note in their
	// pocket reads as knowledge from nowhere — a live run stalled on exactly this.
	if strings.TrimSpace(f.Briefing) == "" {
		add("case has no briefing — the player will not know why they are here")
	}
	holds := map[store.FactID]map[store.EntityID]bool{}
	for _, h := range f.FactHolders {
		if holds[h.FactID] == nil {
			holds[h.FactID] = map[store.EntityID]bool{}
		}
		holds[h.FactID][h.HolderID] = true
	}
	knownAtStart := map[store.FactID]bool{}
	for _, s := range f.StartFacts {
		knownAtStart[s.Fact] = true
	}
	findable := 0
	for _, fact := range f.Facts {
		if !knownAtStart[fact.ID] {
			findable++
		}
	}
	if findable > 0 && len(f.Hints) == 0 {
		add("case has no hints — a stuck player has nowhere to get help")
	}
	for id, line := range f.Hints {
		if !facts[id] {
			add("hint references non-existent fact %s", id)
		}
		// A hint pointing to a start fact will NEVER fire: Hint skips known facts.
		// Silently this looks like "the hunch is broken" — and once it did look
		// exactly that way, until it turned out that silence was correct.
		if knownAtStart[id] {
			add("hint for %s points to a fact the party knows from the start: "+
				"the hunch skips known facts and will never fire", id)
		}
		if strings.TrimSpace(line) == "" {
			add("hint for %s is empty", id)
		}
		// A person named in a hint must HOLD that fact. Otherwise the hint sends
		// the player to the wrong target while sounding confident: a live run got
		// "Ivar never leaves the bar, ask him about the money", even though the
		// debt fact is held by the widow. The error survived author review and a
		// follow-up edit — it's invisible to the eye.
		for who := range namedIn(line, f) {
			if !holds[id][who] {
				add("hint for %s names %s, who does not hold that fact", id, who)
			}
		}
	}

	if strings.TrimSpace(f.Aftermath) == "" {
		add("case has no aftermath — there is nothing to print after the player's speech")
	}
	if strings.TrimSpace(f.ColdCase) == "" {
		add("case has no cold_case_text — a cold case ends in silence")
	}

	if len(f.StartFacts) == 0 {
		add("case has no start facts — there is nowhere to make the first move")
	}

	// An item referenced by a gate must be OBTAINABLE: either in the start
	// inventory or granted by some fact. Otherwise the case looks completable,
	// but the fact is locked forever — and the player will discover this 40
	// minutes into a run, not the author at load time.
	items := map[store.ItemID]bool{}
	for _, item := range f.Items {
		items[item.ID] = true
		// Item kind is a closed vocabulary: a typo in it silently makes the item
		// useless, and that is only noticeable in-game.
		if !store.KnownItemKind(item.Kind) {
			add("item %s has kind %q outside the vocabulary %v", item.ID, item.Kind, store.ItemKinds)
		}
		if strings.TrimSpace(item.Name) == "" {
			add("item %s has no name — the player cannot refer to it", item.ID)
		}
	}
	obtainable := map[store.ItemID]bool{}
	for _, id := range f.StartInventory {
		obtainable[id] = true
	}
	for _, fact := range f.Facts {
		if fact.GrantsItem == "" {
			continue
		}
		if !items[fact.GrantsItem] {
			add("fact %s grants item %s which is not in items", fact.ID, fact.GrantsItem)
			continue
		}
		obtainable[fact.GrantsItem] = true
	}
	for _, h := range f.FactHolders {
		for _, id := range h.Gate.RequiresItems {
			switch {
			case !items[id]:
				add("gate of fact %s requires item %s which is not in items", h.FactID, id)
			case !obtainable[id]:
				add("item %s is unobtainable: gate of fact %s requires it, "+
					"but it is neither in start_inventory nor granted by any fact", id, h.FactID)
			}
		}
	}

	if len(bad) > 0 {
		return errors.New("case failed validation:\n  - " + strings.Join(bad, "\n  - "))
	}
	return nil
}

func hasLocation(f File, id store.NodeID) bool {
	for _, l := range f.Locations {
		if l.ID == id {
			return true
		}
	}
	return false
}

func adjacent(f File, from, to store.NodeID) bool {
	for _, l := range f.Locations {
		if l.ID != from {
			continue
		}
		for _, n := range l.Adjacent {
			if n == to {
				return true
			}
		}
	}
	return false
}

// revealedByCompare — a derived fact needs no holder: it is revealed by
// comparison, which requires no roll and therefore cannot be blocked by a die.
// A start fact with no holders also needs no mandatory holder — it is already
// known at the start of the investigation. But if a fact already has holders
// (like f_ligature in the reference case), it must remain reachable through
// them: looking in party_knowledge and leaving the holders untouched is the
// easiest way to hide a bug.
func revealedByCompare(f File, id store.FactID) bool {
	for _, c := range f.Contradictions {
		if c.Reveals == id {
			return true
		}
	}
	isStart := false
	for _, s := range f.StartFacts {
		if s.Fact == id {
			isStart = true
			break
		}
	}
	if !isStart {
		return false
	}
	for _, h := range f.FactHolders {
		if h.FactID == id {
			return false
		}
	}
	return true
}
