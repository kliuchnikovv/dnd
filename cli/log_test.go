package cli

import (
	"errors"
	"os"
	"strings"
	"testing"
)

// All five emission points go through one funnel. The test is on text, not on
// behavior, deliberately: a direct s.sink.Emit that bypasses the funnel does
// not break anything visible — it silently falls out of the game recording, and
// that is only noticeable by reading a recording that is missing something.
func TestEveryEmissionGoesThroughOneFunnel(t *testing.T) {
	body, err := os.ReadFile("repl.go")
	if err != nil {
		t.Fatal(err)
	}
	// The only legitimate mention is inside the funnel itself.
	if n := strings.Count(string(body), "s.sink.Emit("); n != 1 {
		t.Errorf("s.sink.Emit called %d times — part of the output bypasses the game recording", n)
	}
}

// The recording answers one question: what the player wrote and what the game
// replied. So it must contain both.
func TestLogHoldsBothInputAndAnswers(t *testing.T) {
	g := renderGame(t)
	var file, screen strings.Builder
	s := NewSession(g, strings.NewReader("survey\nquit\n"), &screen).
		WithLog(NewGameLog(&file, "== тест =="))
	if err := s.Run(); err != nil {
		t.Fatal(err)
	}
	got := file.String()
	if !strings.Contains(got, "You: survey") {
		t.Errorf("player input not in recording:\n%s", got)
	}
	if !strings.Contains(got, "Пристань") {
		t.Errorf("game response not in recording:\n%s", got)
	}
	if !strings.Contains(got, "== тест ==") {
		t.Errorf("header not in recording:\n%s", got)
	}
}

// The screen is not changed by the recording by even one byte. That is the
// main risk of this feature: input written as an EVENT would have been printed
// to the screen as a second echo.
func TestLogDoesNotTouchTheScreen(t *testing.T) {
	script := "survey\nexamine e_body\nquit\n"

	var plain strings.Builder
	if err := NewSession(renderGame(t), strings.NewReader(script), &plain).Run(); err != nil {
		t.Fatal(err)
	}

	var logged, file strings.Builder
	s := NewSession(renderGame(t), strings.NewReader(script), &logged).
		WithLog(NewGameLog(&file, "== тест =="))
	if err := s.Run(); err != nil {
		t.Fatal(err)
	}

	if plain.String() != logged.String() {
		t.Errorf("recording changed the screen output:\nwithout:\n%s\nwith:\n%s",
			plain.String(), logged.String())
	}
}

// Turns are numbered: the number reconciles the recording with the command log,
// and analysis goes from a readable line to a machine one.
func TestLogNumbersTurns(t *testing.T) {
	g := renderGame(t)
	var file strings.Builder
	s := NewSession(g, strings.NewReader("survey\nsurvey\nquit\n"), &strings.Builder{}).
		WithLog(NewGameLog(&file, ""))
	if err := s.Run(); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"[turn 1]", "[turn 2]"} {
		if !strings.Contains(file.String(), want) {
			t.Errorf("recording missing %q:\n%s", want, file.String())
		}
	}
}

// The attribution label is written on a speaker change: a label above every line
// of the same speaker is noise.
func TestLogSignsOnlyOnSpeakerChange(t *testing.T) {
	var file strings.Builder
	l := NewGameLog(&file, "")
	l.event(Event{Kind: EventProse, Text: "первая\n"})
	l.event(Event{Kind: EventProse, Text: "вторая\n"})
	if n := strings.Count(file.String(), MasterName+":"); n != 1 {
		t.Errorf("Master label appears %d times on two consecutive lines:\n%s",
			n, file.String())
	}
}

// System output between two Master lines must not inherit the Master's label:
// SpeakerOf for EventSystem is empty, and that means RESET of attribution, not
// "same speaker as before". A wrong label is worse than a missing one — it does
// not lose information, it fabricates the source.
//
// Resetting attribution AFTER the block is not enough: it does not undo what was
// already printed UNDER the label in the previous step. The format must mark the
// system block itself as belonging to no one — by indentation (or rather its
// absence) and blank-line separators on both sides, not only by a state flag that
// will affect only the next event.
func TestLogResetsAttributionAfterSystemOutput(t *testing.T) {
	var file strings.Builder
	l := NewGameLog(&file, "")
	l.event(Event{Kind: EventProse, Text: "первая\n"})
	l.event(Event{Kind: EventSystem, Text: "What is known:\n  · факт\n"})
	l.event(Event{Kind: EventProse, Text: "вторая\n"})

	want := MasterName + ":\n" +
		"  первая\n" +
		"\n" +
		"What is known:\n" +
		"  · факт\n" +
		"\n" +
		MasterName + ":\n" +
		"  вторая\n"
	if got := file.String(); got != want {
		t.Errorf("system block recorded incorrectly:\nwant:\n%s\ngot:\n%s", want, got)
	}
}

// Two consecutive system events (e.g. "What is known" and "Carried") are one
// semantic block, not two. No separator between them: a separator appears only
// at the boundary with a line that speaks in someone's name.
func TestLogDoesNotSplitConsecutiveSystemBlocks(t *testing.T) {
	var file strings.Builder
	l := NewGameLog(&file, "")
	l.event(Event{Kind: EventSystem, Text: "What is known:\n  · факт\n"})
	l.event(Event{Kind: EventSystem, Text: "Carried:\n  · вещь\n"})

	want := "What is known:\n" +
		"  · факт\n" +
		"Carried:\n" +
		"  · вещь\n"
	if got := file.String(); got != want {
		t.Errorf("two consecutive system blocks split with extra blank line:\nwant:\n%s\ngot:\n%s", want, got)
	}
}

// The options panel does not go into the recording: it is a panel that replaces
// itself every turn, and in a stream it would accumulate in dozens of stale copies.
func TestLogSkipsTheOptionsPanel(t *testing.T) {
	var file strings.Builder
	l := NewGameLog(&file, "")
	l.event(Event{Kind: EventOptions, Text: "Что можно:\n  1. осмотреть\n"})
	if strings.Contains(file.String(), "Что можно") {
		t.Errorf("options panel reached the recording:\n%s", file.String())
	}
}

// A broken recording does not kill the turn and does not stay silent about it.
// A game that crashes because of a superstructure is worse than a game without
// one; a game that silently writes to nowhere is worse than both.
func TestBrokenLogDoesNotKillTheRun(t *testing.T) {
	g := renderGame(t)
	var screen strings.Builder
	s := NewSession(g, strings.NewReader("survey\nquit\n"), &screen).
		WithLog(NewGameLog(failWriter{}, ""))
	if err := s.Run(); err != nil {
		t.Fatalf("broken recording killed the run: %v", err)
	}
	if !strings.Contains(screen.String(), "Пристань") {
		t.Errorf("broken recording ate the game output:\n%s", screen.String())
	}
	if !strings.Contains(screen.String(), "game log") {
		t.Errorf("recording failure not reported:\n%s", screen.String())
	}
}

type failWriter struct{}

func (failWriter) Write([]byte) (int, error) { return 0, errors.New("disk full") }

// Without the flag no recording is kept at all, and a nil log does not panic:
// a game without the superstructure must work as it did before.
func TestNilLogIsSilent(t *testing.T) {
	var l *GameLog
	l.event(Event{Kind: EventProse, Text: "проза\n"})
	l.turn(1)
	l.input("осмотреться")
}
