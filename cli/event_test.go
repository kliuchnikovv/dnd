package cli

import (
	"strings"
	"testing"

	"github.com/kliuchnikovv/dnd/core"
)

// TextSink prints events verbatim: line-by-line output must remain byte-identical,
// otherwise scripts and tests will start diverging from the game.
func TestTextSinkPrintsTextVerbatim(t *testing.T) {
	var out strings.Builder
	sink := TextSink{W: &out}
	sink.Emit(Event{Kind: EventSystem, Text: "== Пристань ==\n"})
	sink.Emit(Event{Kind: EventSpeech, Speaker: "Берн", Text: "— Добрый день.\n"})

	want := "== Пристань ==\n— Добрый день.\n"
	if got := out.String(); got != want {
		t.Errorf("printed %q, want %q", got, want)
	}
}

// The session emits to a sink, not to an io.Writer: without this, knowing "who
// spoke" would require parsing the printed text.
func TestSessionEmitsToSink(t *testing.T) {
	g := renderGame(t)
	rec := &recordSink{}
	s := NewSession(g, strings.NewReader("quit\n"), &strings.Builder{}).WithSink(rec)
	if err := s.Run(); err != nil {
		t.Fatal(err)
	}
	if len(rec.events) == 0 {
		t.Fatal("session emitted no events")
	}
	// Start order: briefing (Master's prose), known (code output), scene.
	// The player must learn why they are there before seeing where they are.
	var order []EventKind
	for _, e := range rec.events {
		order = append(order, e.Kind)
	}
	want := []EventKind{EventProse, EventSystem, EventScene}
	for i, k := range want {
		if i >= len(order) || order[i] != k {
			t.Fatalf("start order %v, want %v", order, want)
		}
	}
}

type recordSink struct{ events []Event }

func (r *recordSink) Emit(e Event) { r.events = append(r.events, e) }

// The speaker label comes from data, not from a leading dash in the line:
// parsing your own output to know who spoke is the same mistake as reading
// canon from prose.
func TestSpeechCarriesSpeaker(t *testing.T) {
	g := renderGame(t)
	rec := &recordSink{}
	fv := &fakeVoicer{line: "Мокро сегодня."}
	s := NewSession(g, strings.NewReader("talk_to toke\nquit\n"), &strings.Builder{}).
		WithSink(rec).WithVoicer(fv)
	if err := s.Run(); err != nil {
		t.Fatal(err)
	}

	var speech []Event
	for _, e := range rec.events {
		if e.Kind == EventSpeech {
			speech = append(speech, e)
		}
	}
	if len(speech) != 1 {
		t.Fatalf("speech events: %d, want 1", len(speech))
	}
	if !strings.Contains(speech[0].Speaker, "Токе") {
		t.Errorf("speaker %q", speech[0].Speaker)
	}
	if !strings.Contains(speech[0].Text, "Мокро сегодня.") {
		t.Errorf("line %q", speech[0].Text)
	}
}

// Player speech is also speech, and it also has an author.
func TestPlayerSpeechIsMarkedAsPlayers(t *testing.T) {
	g := renderGame(t)
	rec := &recordSink{}
	fi := &fakeInterp{intent: &core.Intent{Verb: "say",
		Args: core.Args{Target: "e_toke", Text: "здравствуйте"}}}
	s := NewSession(g, strings.NewReader("здравствуйте\nquit\n"), &strings.Builder{}).
		WithSink(rec).WithInterpreter(fi)
	if err := s.Run(); err != nil {
		t.Fatal(err)
	}
	for _, e := range rec.events {
		if e.Kind == EventSpeech && e.Speaker == PlayerName {
			return
		}
	}
	t.Errorf("player speech not marked with an author: %+v", rec.events)
}

// A world refusal is voiced by the Master: in chat mode an impersonal system
// line next to live speech reads as a game malfunction, not as a reply.
func TestRefusalCarriesMasterAsSpeaker(t *testing.T) {
	g := renderGame(t)
	rec := &recordSink{}
	s := NewSession(g, strings.NewReader("question toke f_нет\nquit\n"), &strings.Builder{}).
		WithSink(rec).
		WithRefusalVoice(func(string) string { return "Токе отводит взгляд: об этом не здесь." })
	if err := s.Run(); err != nil {
		t.Fatal(err)
	}

	for _, e := range rec.events {
		if e.Kind != EventRefusal {
			continue
		}
		if e.Speaker != MasterName {
			t.Errorf("refusal has no author: %+v", e)
		}
		if !strings.Contains(e.Text, "отводит взгляд") {
			t.Errorf("Master's voice did not arrive: %q", e.Text)
		}
		// Mechanics are printed by code, not by the model: "turn not spent" is an
		// engine fact, and delegating it to prose means letting prose lie about it.
		if !strings.Contains(e.Text, "ход не потрачен") {
			t.Errorf("turn-not-spent marker lost: %q", e.Text)
		}
		return
	}
	t.Fatalf("no refusal in events: %+v", rec.events)
}

// Without the Master's voice a refusal prints as before, byte-identically: a
// game without models must work as it did before.
func TestRefusalWithoutVoiceIsUnchanged(t *testing.T) {
	var plain, voiced strings.Builder
	script := "question toke f_нет\nquit\n"
	if err := NewSession(renderGame(t), strings.NewReader(script), &plain).Run(); err != nil {
		t.Fatal(err)
	}
	// A voice that went silent (model failure) must give the same output: falling
	// back to the authored text is not "almost the same", it is exactly the same.
	if err := NewSession(renderGame(t), strings.NewReader(script), &voiced).
		WithRefusalVoice(func(string) string { return "" }).Run(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(plain.String(), "нельзя:") {
		t.Fatalf("refusal not printed: %q", plain.String())
	}
	if plain.String() != voiced.String() {
		t.Errorf("silent voice changed the output:\n without: %q\n with:    %q", plain.String(), voiced.String())
	}
}

// The hunch needs no speaker: it belongs to the player, not to a character.
// It used to arrive as partner speech and required that partner to be in the
// case; now only the hunch itself is required.
func TestHunchIsEmittedWithoutAnySpeakingEntity(t *testing.T) {
	// The Harbour case: in the minimal case the only hunch points to a fact from
	// start_facts — already known — and can never fire.
	g := harbourGame(t)
	rec := &recordSink{}
	// Consecutive refusals are the clearest sign the player is stuck.
	script := strings.Repeat("question bern f_нет\n", core.HintAfter) + "quit\n"
	// The hunch is off by default — the test checks the mechanism itself, so
	// it enables it.
	s := NewSession(g, strings.NewReader(script), &strings.Builder{}).WithSink(rec).WithHunch()
	if err := s.Run(); err != nil {
		t.Fatal(err)
	}

	for _, e := range rec.events {
		if e.Kind != EventHunch {
			continue
		}
		if e.Speaker != HunchName {
			t.Errorf("hunch labelled %q, want %q", e.Speaker, HunchName)
		}
		return
	}
	t.Fatalf("no hunch in events: %+v", rec.events)
}

// The hunch is silent by default. A live playtest showed why: the idle-turn
// counter counts any turn without a find, and an examine without a find is a
// normal examine, not a stuck player. The hunch was reaching a calmly exploring
// player and reading the solution aloud; untimely it is worse than nothing.
func TestHunchIsSilentUnlessAskedFor(t *testing.T) {
	g := harbourGame(t)
	rec := &recordSink{}
	script := strings.Repeat("question bern f_нет\n", core.HintAfter+2) + "quit\n"
	if err := NewSession(g, strings.NewReader(script), &strings.Builder{}).
		WithSink(rec).Run(); err != nil {
		t.Fatal(err)
	}
	for _, e := range rec.events {
		if e.Kind == EventHunch {
			t.Errorf("hunch fired without being asked for: %q", e.Text)
		}
	}
}
