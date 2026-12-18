package core

import (
	"sort"

	"github.com/kliuchnikovv/dnd/store"
)

// Affordances are 2–4 move options the game offers the player each turn.
//
// The purpose is not convenience but showing what is appropriate here at all.
// Free input remains a first-class option: these are shortcuts, not a menu.
//
// The set is built by CODE, not by a model, and that is a security decision,
// not a cost one. The leak in hints lives not in the wording but in the set
// itself: a list where one option leads to the solution spoils with perfect
// words. Here the generator never reads the holder graph at all — so a
// "solution-leading option" cannot appear in the set by construction, not by
// carefulness (ADR-0003, T2).
//
// It is also deterministic: the set is part of the same truth as (seed, script).

// Affordance — a proposed move option.
//
// No words here: wording is provided by the presentation layer, and that is
// not pedantry. The core says WHAT can be done; how to phrase it is a question
// for the layer that prints. The wording can be enriched by a model later
// without touching the set.
type Affordance struct {
	Intent Intent
	// Check — check class; empty if no roll will occur.
	//
	// A class, not a threshold. The threshold lives in the holder's gate, i.e.
	// in the case data: printing a number would mark which targets have authored
	// content. The class is derived from the verb registry and knows nothing about
	// the case.
	Check VerbClass
	// Reply means this is a line of dialogue, not an action: what the player SAYS.
	// A separate field, not derived from verb class: "question" is an investigation
	// class, and examining a prop on exiting a conversation will never become social.
	// The presentation uses this field to decide whether to put the string in quotes.
	Reply bool
}

// affordanceLimit — how many options are shown. Four, because a longer list
// reads as a menu and displaces the very thing it is there for — the thought
// that you can type in your own words.
const affordanceLimit = 4

// Affordances — the set of options from read scope.
//
// with — the conversation partner, if a conversation is ongoing. Passed as a
// parameter, not derived internally: conversation memory is written by the actor,
// and without models it is empty — the reply set would not appear in a modelless
// run at all. Determinism is preserved: the partner is restored by replay because
// replay follows the same application path.
func (g *Game) Affordances(with store.EntityID) []Affordance {
	if g.talkingTo(with) {
		return g.replies(with)
	}
	return g.actions()
}

// talkingTo — whether a conversation is in progress. A partner who has left
// does not count: there is nothing to say to someone who is not here.
func (g *Game) talkingTo(with store.EntityID) bool {
	if with == "" || g.IsActor(with) {
		return false
	}
	e, ok := g.DB.Entities[with]
	return ok && e.Kind == store.EntityNPC && e.Node == g.Node
}

// replyLimit — how many replies are shown. Three, because the fourth slot is
// reserved for exit: there must be a one-action way out of a conversation,
// not only through words.
const replyLimit = 3

// replies — what can be said to this person.
//
// Candidates in fixed priority; the first three matching ones are taken.
//
// Exactly three replies come out, and that is not a coincidence: the first
// slot is always filled (there is a topic — ask about it, no topic — ask
// openly), and asking about the world and pressing are valid with any partner.
// Presenting is therefore second — otherwise it would be displaced by what is
// always available.
func (g *Game) replies(with store.EntityID) []Affordance {
	var out []Affordance
	add := func(in Intent, ok bool) {
		if !ok || len(out) >= replyLimit {
			return
		}
		in.Actor = g.Actor
		out = append(out, Affordance{Intent: in, Check: checkOf(in.Verb), Reply: true})
	}

	// Ask about a topic. Which one — see weakestTopic. Zero topics known —
	// open question: the person will tell what they are willing to tell.
	topic, hasTopic := g.weakestTopic()
	add(Intent{Verb: "question", Args: Args{Target: with, Topic: topic}}, hasTopic)
	add(Intent{Verb: "question", Args: Args{Target: with}}, !hasTopic)

	// Present — once per person. Showing the same paper a second time is not
	// a move but a repeat: the disposition shift the core gives is one-time anyway.
	item, hasItem := g.unshownItem(with)
	add(Intent{Verb: "present", Args: Args{Item: item, Target: with}}, hasItem)

	// Ask about the world. Always valid; reveals nothing about the case — this
	// is the reply that keeps a conversation going when there is nothing case-related
	// to ask.
	add(Intent{Verb: "ask_about", Args: Args{Target: with}}, true)

	// Press. Last among candidates: the previous ones fill up to three, and
	// this is only reached in a conversation where there is nothing to present.
	add(Intent{Verb: "threaten_verbally", Args: Args{Target: with}}, true)

	if exit, ok := g.exit(); ok {
		out = append(out, exit)
	}
	return out
}

// exit — the option used to leave a conversation.
//
// Examine before transition: it leaves the player in place, and exiting a
// conversation need not mean leaving the scene.
func (g *Game) exit() (Affordance, bool) {
	if prop, ok := g.firstProp(); ok {
		return Affordance{Intent: Intent{Verb: "examine", Actor: g.Actor,
			Args: Args{Target: prop}}, Check: checkOf("examine")}, true
	}
	if node, ok := g.firstKnownPlace(); ok {
		return Affordance{Intent: Intent{Verb: "move_zone", Actor: g.Actor,
			Args: Args{Node: node}}, Check: checkOf("move_zone")}, true
	}
	return Affordance{}, false
}

// weakestTopic — the known fact with the lowest corroboration.
//
// The rule is not arbitrary: a detective revisiting witnesses for a second
// source on a shaky piece of evidence is doing exactly this. Computed entirely
// from party_knowledge, without the holder graph, and self-rotating — once
// corroborated, another becomes the weakest. Ties are broken by bank order,
// i.e. by identifier.
func (g *Game) weakestTopic() (store.FactID, bool) {
	bank := g.K.TopicBank()
	if len(bank) == 0 {
		return "", false
	}
	weakest := bank[0]
	for _, f := range bank[1:] {
		if g.K.Confidence(f) < g.K.Confidence(weakest) {
			weakest = f
		}
	}
	return weakest, true
}

// unshownItem — the first carried item that has not yet been shown to this person.
func (g *Game) unshownItem(to store.EntityID) (string, bool) {
	for _, item := range g.Carried() {
		if !g.D.Presented(to, item.ID) {
			return string(item.ID), true
		}
	}
	return "", false
}

// actions — what can be done when no conversation is in progress.
func (g *Game) actions() []Affordance {
	var out []Affordance
	add := func(a Affordance, ok bool) {
		if !ok || len(out) >= affordanceLimit {
			return
		}
		a.Check = checkOf(a.Intent.Verb)
		a.Intent.Actor = g.Actor
		out = append(out, a)
	}

	// One option per person, not two for the first one. "Talk to Bern" and
	// "question Bern" side by side read as one move written twice: a live run
	// got them as the first two lines and saw no difference, while a second
	// person present did not appear in the set at all.
	npcs := g.npcsHere()
	for _, id := range npcs {
		add(Affordance{Intent: Intent{Verb: g.socialVerb(id),
			Args: Args{Target: id}}}, true)
	}

	prop, hasProp := g.firstProp()
	add(Affordance{Intent: Intent{Verb: "examine",
		Args: Args{Target: prop}}}, hasProp)

	node, hasNode := g.firstKnownPlace()
	add(Affordance{Intent: Intent{Verb: "move_zone",
		Args: Args{Node: node}}}, hasNode)

	item, hasItem := g.firstCarried()
	add(Affordance{Intent: Intent{Verb: "present",
		Args: Args{Item: item, Target: first(npcs)}}}, hasItem && len(npcs) > 0)

	return out
}

// socialVerb — how to open with this person.
//
// The verb follows the conversation: offering "talk to" to someone you are
// already talking to would restart it, and "question" before an introduction
// is an interrogation from the doorstep. The signal is the party's own
// conversation memory, i.e. what the player was present for.
//
// The question is OPEN, without a topic, and that is a departure from the
// first design revision. A topic in a question is accepted by the core only
// when the target holds that fact: "ask Bern about the rope" would appear
// exactly where Bern knows about the rope — and its very appearance would
// reveal authored content. The alternative is offering a move the core will
// reject, i.e. lying to the menu.
func (g *Game) socialVerb(id store.EntityID) Verb {
	if len(g.D.Recent(id)) > 0 {
		return "question"
	}
	return "talk_to"
}

// npcsHere — NPCs at this node in stable order.
func (g *Game) npcsHere() []store.EntityID {
	var out []store.EntityID
	for _, e := range g.DB.EntitiesAt(g.Node) {
		if e.Kind == store.EntityNPC && !g.IsActor(e.ID) {
			out = append(out, e.ID)
		}
	}
	return out
}

func first(ids []store.EntityID) store.EntityID {
	if len(ids) == 0 {
		return ""
	}
	return ids[0]
}

// rollDecidedElsewhere — verbs where the Rolls field in the registry does not
// have the final say. use_ability and use_item are overridden by case data;
// move_zone does not roll at all — the rule system treats an incomplete
// transition not as a cost but as a fault. A tag on such an option would
// promise a check that will not happen, and a false promise in the menu is
// worse than no tag at all.
//
// The registry/rule-system discrepancy for move_zone is known and intentional;
// here it is simply not surfaced to the player.
var rollDecidedElsewhere = map[Verb]bool{
	"move_zone": true, "use_ability": true, "use_item": true,
}

// checkOf — the check class for an option; empty if no roll will occur.
func checkOf(v Verb) VerbClass {
	def, ok := Verbs[v]
	if !ok || !def.Rolls || rollDecidedElsewhere[v] {
		return ""
	}
	return def.Class
}

// firstProp — the first prop at the node. Holders are NOT consulted here:
// filtering by them would mark where authored content lives.
func (g *Game) firstProp() (store.EntityID, bool) {
	props := g.DB.Props[g.Node]
	if len(props) == 0 {
		return "", false
	}
	ids := make([]store.PropID, 0, len(props))
	for _, p := range props {
		ids = append(ids, p.ID)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return store.EntityID(ids[0]), true
}

// firstKnownPlace — the first known place other than the current one.
// ReachableNodes already gates on knowledge, not adjacency, so there is
// nowhere to apply this gate a second time.
func (g *Game) firstKnownPlace() (store.NodeID, bool) {
	reach := g.ReachableNodes()
	if len(reach) == 0 {
		return "", false
	}
	return reach[0], true
}

// firstCarried — the first carried item.
func (g *Game) firstCarried() (string, bool) {
	carried := g.Carried()
	if len(carried) == 0 {
		return "", false
	}
	return string(carried[0].ID), true
}
