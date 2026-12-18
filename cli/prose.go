package cli

import (
	"github.com/kliuchnikovv/dnd/core"
	"github.com/kliuchnikovv/dnd/master"
	"github.com/kliuchnikovv/dnd/store"
)

// Exported prose builders: the server builds the Master's arguments with the
// SAME helpers the terminal uses to print (Render.Turn/Scene/Briefing). One
// source of truth for the frame, scene, and digest sent to the Master —
// otherwise the server's prose and the CLI's would diverge silently.

// OutcomeProse — prose for a turn outcome. The second result is false when
// there is nothing to describe: the turn was refused or the outcome has no
// authored frame (FlavourKey is empty).
func OutcomeProse(g *core.Game, in core.Intent, t core.TurnResult) (Prose, bool) {
	if t.Refused || t.FlavourKey == "" {
		return Prose{}, false
	}
	return Prose{
		Kind:     ProseOutcome,
		Frame:    g.Flavour(t.FlavourKey),
		Scene:    sceneOf(g),
		Outcome:  outcomeOf(g, t),
		Speaking: speakerName(g, in, t),
		State:    core.StateDigest(g, t).Lines(),
	}, true
}

// ReplyProse — an NPC's direct speech in response to the player's turn. The
// second result is false when there is nobody to reply (not a conversational
// turn) or when there is no authored outcome frame to ground the reply on.
// Grounded on the same frame as the outcome: the character's words must not
// contradict the authored beat.
func ReplyProse(g *core.Game, in core.Intent, t core.TurnResult) (Prose, bool) {
	if t.Refused || t.FlavourKey == "" {
		return Prose{}, false
	}
	id := speakerID(g, in, t)
	if id == "" {
		return Prose{}, false
	}
	return Prose{
		Kind:      ProseReply,
		Frame:     g.Flavour(t.FlavourKey),
		Scene:     sceneOf(g),
		Outcome:   outcomeOf(g, t),
		Speaking:  g.DB.Entities[id].Name,
		SpeakerID: id,
		Speaker:   speakerCard(g, id),
		State:     core.StateDigest(g, t).Lines(),
	}, true
}

// speakerCard — the NPC's card for KindReply. Lives here, not in core, because
// the core is about the domain and the card is about what the Master reads in
// the prompt; assembled from existing Dossiers getters.
//
// No case truth goes into the card: KnowsAbout/TalksAbout stay in the core and
// surface in the reply only through the authored frame. Here: only the person
// — voice, background, disposition, open business, desires, conversation memory.
func speakerCard(g *core.Game, id store.EntityID) *master.Speaker {
	if g == nil || g.D == nil || id == "" {
		return nil
	}
	e := g.DB.Entities[id]
	return &master.Speaker{
		Name:        e.Name,
		Kind:        entityKindWord(g, id),
		Voice:       g.D.Voice(id),
		Life:        g.D.Life(id),
		Disposition: g.D.Disposition(id),
		OpenThreads: g.D.OpenThreads(id),
		Wants:       g.D.Wants(id),
		TalksAbout:  g.D.TalksAbout(id),
		Recent:      g.D.Recent(id),
		Summary:     g.D.View(id).Summary,
	}
}

// entityKindWord — the NPC's role for the card. Taken from the authored Voice
// if the author put it there (a first line "guard at the gate" is enough for
// the prompt); otherwise empty — lying about the role is worse than saying
// nothing.
func entityKindWord(g *core.Game, id store.EntityID) string {
	// Entity has no explicit role field: kind is only npc/location/character.
	// Leave empty; when needed the case author puts the role in Voice as the
	// first phrase, and the Master reads it in full.
	_ = g
	_ = id
	return ""
}

// ProbeProse — the world's response to a free probe (input the vocabulary
// could not express and that did not hit an authored target). A probe does not
// spend a turn or change canon — pure narration. The probe text goes to the
// Master in the outcome slot "Player tries: …" (same as cmd/dnd); the frame is
// code (no authored frame exists for probes).
func ProbeProse(g *core.Game, probe core.Probe) Prose {
	return Prose{
		Kind:    ProseProbe,
		Frame:   probeFallback,
		Probe:   probe.Text,
		Outcome: []string{"The player tries: " + probe.Text},
		Scene:   sceneOf(g),
		State:   core.StateDigest(g, core.TurnResult{}).Lines(),
	}
}

// clarifyFallback — the response to an unclear address when there is no
// Master: a game without models works as before, and silence reads as a crash.
const clarifyFallback = "Your words hang unanswered — it is not clear whom you are addressing."

// ClarifyProse — a diegetic response to an unclear address: the world did not
// understand the player and waits for them to speak more clearly. The frame is
// code (no authored frame for this), nothing to guard — state did not change.
func ClarifyProse(g *core.Game) Prose {
	return Prose{
		Kind:  ProseClarify,
		Frame: clarifyFallback,
		Scene: sceneOf(g),
	}
}

// PlaceProse — prose for a location description (like Render.Scene).
func PlaceProse(g *core.Game) Prose {
	return Prose{
		Kind:  ProsePlace,
		Frame: g.Flavour("look." + string(g.Node)),
		Scene: sceneOf(g),
		State: core.StateDigest(g, core.TurnResult{}).Lines(),
	}
}

// BriefingProse — the authored case introduction. State is intentionally
// empty: this is the one place where the player may legitimately be told case
// facts, and guarding it with state is wrong.
func BriefingProse(g *core.Game) Prose {
	return Prose{Kind: ProseBriefing, Frame: g.Briefing}
}
