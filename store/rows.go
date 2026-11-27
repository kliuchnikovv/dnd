package store

import "encoding/json"

type FactKind string

const (
	FactConcept    FactKind = "concept"
	FactTransition FactKind = "transition"
)

type EntityKind string

const (
	EntityNPC    EntityKind = "npc"
	EntityRecord EntityKind = "record"
	EntityThing  EntityKind = "thing"
)

type Fact struct {
	ID     FactID   `json:"id"`
	CaseID CaseID   `json:"case_id"`
	Key    string   `json:"key"`
	Kind   FactKind `json:"kind"`
	// GrantsItem — the item the party receives along with this fact. Found a
	// knife — got the evidence and the knowledge at once: otherwise the case
	// author would have to hand out items through a mechanic that does not
	// exist.
	//
	// omitempty is deliberate: without it every existing case would grow a
	// "grants_item":"" field, and the JSON tags here are a contract with the
	// case file.
	GrantsItem ItemID `json:"grants_item,omitempty"`
	// SummationClause — one authorial line of the resolution. The engine
	// assembles the player's speech from such lines: it sets the composition
	// and the order itself by putting the tokens into the slots. The M2
	// narrator gets a ready set of clauses and the right to rhythm only — it
	// cannot introduce a new message, because it knows none.
	SummationClause string `json:"summation_clause"`
}

// Gate — the condition under which a holder hands a fact over. Threshold is
// one of "easy" | "normal" | "hard"; it is the rules system that interprets
// it, not the core.
type Gate struct {
	Verbs     []string     `json:"verbs"`
	Threshold string       `json:"threshold"`
	Requires  *Requirement `json:"requires"`
	// RequiresItems — the items the party must PRESENT to this holder. Not
	// "carry": showing is a visible action with a reaction, while a paper
	// lying in a pocket would be a passive skip.
	RequiresItems []ItemID `json:"requires_items,omitempty"`
}

type FactHolder struct {
	FactID   FactID   `json:"fact_id"`
	HolderID EntityID `json:"holder_id"`
	// HolderKind — what the holder is. A holder can be a document, an item
	// or a place, not only an NPC. Not read in M1a: laid down because adding
	// this field later is expensive.
	HolderKind string `json:"holder_kind"`
	Gate       Gate   `json:"gate"`
	Mandatory  bool   `json:"mandatory"`
	Latent     bool   `json:"latent"`
}

type FactUnlock struct {
	FactID      FactID `json:"fact_id"`
	UnlocksKind string `json:"unlocks_kind"` // "topic" | "node" | "entity"
	UnlocksID   string `json:"unlocks_id"`
}

type Entity struct {
	ID    EntityID   `json:"id"`
	Name  string     `json:"name"`
	Kind  EntityKind `json:"kind"`
	Voice string     `json:"voice"`
	Node  NodeID     `json:"node"`

	// HP/MaxHP — health in the D&D mechanic. Zero for an entity that does
	// not take part in the HP model (detective NPCs). The difference between
	// HP and MaxHP is needed for rest_short/long and for healing; storing
	// only the current value would be one source of truth fewer.
	HP    int `json:"hp,omitempty"`
	MaxHP int `json:"max_hp,omitempty"`
	// AC — armor in D&D. Zero means "cannot be attacked" (detective NPCs).
	AC int `json:"ac,omitempty"`
}

type Location struct {
	ID       NodeID   `json:"id"`
	Name     string   `json:"name"`
	Adjacent []NodeID `json:"adjacent"`
	Tags     []string `json:"tags"` // dark, rain, crowd, indoors — read by the rules
}

type Relation struct {
	From EntityID `json:"from_entity"`
	To   EntityID `json:"to_entity"`
	Kind string   `json:"kind"`
	// Strength — the strength of the link. Source independence in M1a is
	// counted from the edge itself; a threshold on the strength will appear
	// when the graph of relations has more than one application.
	Strength int `json:"strength"`
}

type Knowledge struct {
	FactID      FactID   `json:"fact_id"`
	LearnedFrom EntityID `json:"learned_from_entity"`
	Confidence  float64  `json:"confidence"`
	LearnedAt   int      `json:"learned_at"`
}

// Key — the composite key of the party_knowledge table.
func (k Knowledge) Key() [2]string { return [2]string{string(k.FactID), string(k.LearnedFrom)} }

type Clock struct {
	ID         ClockID `json:"id"`
	Name       string  `json:"name"`
	Segments   int     `json:"segments"`
	Filled     int     `json:"filled"`
	TickPolicy string  `json:"tick_policy"`
	// OnFill — the key of the flavour and of the world mutation on fill. A
	// clock does not kill the run, it changes the world.
	OnFill Consequence `json:"on_fill"`
}

type Consequence struct {
	FlavourKey    string     `json:"flavour_key"`
	RemoveHolders []FactID   `json:"remove_holders"`
	HostileTo     []EntityID `json:"hostile_to"`
}

type Character struct {
	ID    CharacterID     `json:"id"`
	Sheet json.RawMessage `json:"sheet"` // opaque to the core
	Harm  int             `json:"harm"`
	Grit  int             `json:"grit"`
	// Ruleset — the rules the hero was created under ("threshold" | "dnd5e").
	// An empty string is read as "threshold" on load — backward compatibility
	// with the runs from before character-owned rulesets.
	Ruleset string `json:"ruleset,omitempty"`
}

// Contradiction — a pair of facts whose comparison opens a third fact. The
// relation is symmetric: the order of the compare arguments plays no role.
type Contradiction struct {
	A          FactID `json:"a"`
	B          FactID `json:"b"`
	Reveals    FactID `json:"reveals"`
	FlavourKey string `json:"flavour_key"`
}

// Requirement — the preconditions of a threshold gate: at least N facts out
// of Of are needed. A single primitive covers three forms: all (N ==
// len(Of)), any (N == 1) and "any K out of M". Separate OR gates are
// therefore not required.
type Requirement struct {
	Of []FactID `json:"of"`
	N  int      `json:"n"`
}

// RequireAll — the preconditions that are all needed. For building from Go.
func RequireAll(ids ...FactID) *Requirement {
	return &Requirement{Of: ids, N: len(ids)}
}

// RequireN — at least n preconditions out of the listed ones are needed.
func RequireN(n int, ids ...FactID) *Requirement {
	return &Requirement{Of: ids, N: n}
}

// UnmarshalJSON accepts two shapes. A flat array is the historical form, it
// means "all are needed"; the cases already written keep being read that
// way. The object {"of": [...], "n": k} sets a threshold; without "n" the
// threshold equals the length of the list.
func (r *Requirement) UnmarshalJSON(data []byte) error {
	var flat []FactID
	if err := json.Unmarshal(data, &flat); err == nil {
		r.Of, r.N = flat, len(flat)
		return nil
	}
	var obj struct {
		Of []FactID `json:"of"`
		N  *int     `json:"n"`
	}
	if err := json.Unmarshal(data, &obj); err != nil {
		return err
	}
	r.Of = obj.Of
	if obj.N == nil {
		r.N = len(obj.Of)
	} else {
		r.N = *obj.N
	}
	return nil
}

// Satisfied reports whether the preconditions are met. Knowledge of the facts
// is passed in as a predicate: store stays free of dependencies on the game
// logic.
func (r *Requirement) Satisfied(knows func(FactID) bool) bool {
	if r == nil || len(r.Of) == 0 {
		return true
	}
	got := 0
	for _, f := range r.Of {
		if knows(f) {
			got++
		}
	}
	return got >= r.N
}

// Item — a carryable item. Not a new mechanic, but a key to the old ones: an
// item carries one of the abilities the game already has as primitives, and
// so the inventory transfers — it works in a detective game and in an
// ordinary campaign alike.
//
// The effect of an item is AUTHORIAL and deterministic: which gate it opens
// and how much it shifts the disposition is set by the case author in the
// data. The model does not decide the effect, it only voices it — otherwise a
// paper would open doors "at the GM's discretion", and the decidability of
// the case would hang on luck.
type Item struct {
	ID     ItemID `json:"id"`
	CaseID CaseID `json:"case_id"`
	// Kind — the kind of item: credential (authority), evidence (clue),
	// tool (cancels the environment penalty), key, consumable.
	Kind string `json:"kind"`
	Name string `json:"name"`
	// Text — what is visible when the item is examined or presented.
	Text string `json:"text"`
	// DispositionDelta — how much warmer the disposition of the person the
	// item was presented to gets. The amount is authorial: the authority of
	// the paper is set by the case author, not by the code. Zero is an
	// authorial choice too: a paper that bothers nobody.
	DispositionDelta int      `json:"disposition_delta"`
	Tags             []string `json:"tags"`
}

// InventoryKey — a row of the "the party carries the item" table. A flat
// set, like a join table in a database: there are no pointers between
// entities in this package.
//
// The PARTY carries it, not the character. In a solo game the two are the
// same, but keying by the party from day one is cheaper than migrating to
// co-op later.
type InventoryKey struct {
	PartyID string
	ItemID  ItemID
}

// SceneProp — an interactive detail of a node. A prop is inert: it never
// holds a fact, and that is not an agreement but different tables. The point
// of a prop is camouflage: without it the list of a node's goals consists of
// holders only and gives away the graph of the case.
type SceneProp struct {
	ID   PropID   `json:"id"`
	Node NodeID   `json:"node_id"`
	Name string   `json:"name"`
	Kind string   `json:"kind"`
	Tags []string `json:"tags"`
	// Text — the prose of the probe. One text for all the verbs: different
	// prose on look and on examine would hint that there is something in the
	// prop.
	Text string `json:"text"`
}

// ToolKind — the kind of a thing that cancels the environment penalty. One
// word in one field for two tables: both the node prop and the carryable
// item keep their instrumentality in Kind.
//
// Until now it lived in two ways at once — as a tag on the prop and as a
// kind on the item — and the two had already started to diverge: the wash
// basin in "Forte Merlo" was listed as furniture and carried a tool tag at
// the same time.
//
// A tool grants no bonus on its own: it opens a move that cancels the
// environment penalty, and it costs the player an action. A positive tag
// could have set the narrator rolling, and the narrator has no right to move
// the expectation of the roll.
const ToolKind = "tool"

// ItemKinds — the closed dictionary of item kinds. The kind describes WHAT a
// thing gives: credential — authority, evidence — a clue, tool — a cancelled
// environment penalty. key and consumable are declared by the design and are
// not read by the core yet.
var ItemKinds = []string{"credential", "evidence", ToolKind, "key", "consumable"}

func KnownItemKind(kind string) bool {
	for _, k := range ItemKinds {
		if k == kind {
			return true
		}
	}
	return false
}

// PropTags — the closed dictionary of prop tags. Right now it is EMPTY, and
// that is not an oversight: instrumentality moved into Kind (see ToolKind),
// the negative tags (dark, crowd, noise, rain) live on the NODE, because the
// environment is a property of the place, while cover, elevation and narrow
// wait for M1b: without a "covered" flag and a positional model they never
// fire.
//
// An empty dictionary means that any tag on a prop is an author's typo, and
// the validator will say so on load.
var PropTags = []string{}

func KnownPropTag(tag string) bool {
	for _, t := range PropTags {
		if t == tag {
			return true
		}
	}
	return false
}
