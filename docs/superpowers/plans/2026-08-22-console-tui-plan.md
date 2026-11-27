# Console chat: full-screen mode. Implementation plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** give the game a full-screen console chat: line editing, input
history, transcript scrolling, speaker labels and a debug pane.

**Architecture:** the loop is inverted — `Session.Feed(line)` executes one
input, `Run()` stays the line-by-line driver for scripts and tests, the new
package `tui/` becomes the second driver of the same `Feed`. The output of the
session turns from bytes into events `Event{Kind, Speaker, Text}`; `TextSink`
prints them byte-for-byte the same as today, and the TUI draws the labels and
the separators by `Kind`.

**Tech Stack:** Go 1.26, `charmbracelet/bubbletea`, `charmbracelet/bubbles`,
`charmbracelet/lipgloss`.

**Spec:** `docs/superpowers/specs/2026-08-22-console-tui-design.md`

## Global constraints

- The domain is not touched: `core`, `rules`, `store`, `cases`, `dice` get not
  a single edit and do not learn about `tui`. This is checked by
  `e2e/architecture_test.go` — it must stay green.
- `cli` does NOT import `tui`. The dependency is one-way only: `tui` → `cli`.
- The output of the line-by-line mode stays **byte-for-byte** the same. The
  existing `cli` tests are the specification of the format; their expectations
  must not be changed.
- Reproducibility for the pair `(seed, script)` is not touched: the
  non-terminal path goes through `Run()`, as before.
- `go test ./...` and `go vet ./...` are green after each task. A red commit is
  not allowed.
- Comments in Russian, explaining WHY and not WHAT — like in the rest of the
  repository.

---

### Task 1: Output events and `TextSink`

**Files:**
- Create: `cli/event.go`
- Modify: `cli/repl.go` (field `Out` → `sink`, all `fmt.Fprint*(s.Out, …)`), `cli/interpret.go`, `cli/voice.go`
- Test: `cli/event_test.go`

**Interfaces:**
- Produces: `cli.EventKind`, the constants `cli.EventScene|EventProse|EventSpeech|EventSystem|EventRefusal|EventPrompt|EventNote`, `cli.Event{Kind, Speaker, Text string}`, `cli.Sink` with the method `Emit(Event)`, `cli.TextSink{W io.Writer}`, `(*Session).WithSink(Sink) *Session`, the internal `(*Session).emit(EventKind, string, ...any)` and `(*Session).emitText(EventKind, string)`.

- [ ] **Step 1: Write the failing test**

Create `cli/event_test.go`:

```go
package cli

import (
	"strings"
	"testing"
)

// TextSink печатает событие дословно: построчный вывод обязан остаться
// побайтово тем же, иначе скрипты и тесты начнут расходиться с игрой.
func TestTextSinkPrintsTextVerbatim(t *testing.T) {
	var out strings.Builder
	sink := TextSink{W: &out}
	sink.Emit(Event{Kind: EventSystem, Text: "== Пристань ==\n"})
	sink.Emit(Event{Kind: EventSpeech, Speaker: "Берн", Text: "— Добрый день.\n"})

	want := "== Пристань ==\n— Добрый день.\n"
	if got := out.String(); got != want {
		t.Errorf("напечатано %q, ждали %q", got, want)
	}
}

// Сессия пишет в приёмник, а не в io.Writer: без этого «кто говорит» можно
// узнать только разбором собственного напечатанного текста.
func TestSessionEmitsToSink(t *testing.T) {
	g := renderGame(t)
	rec := &recordSink{}
	s := NewSession(g, strings.NewReader("quit\n"), &strings.Builder{}).WithSink(rec)
	if err := s.Run(); err != nil {
		t.Fatal(err)
	}
	if len(rec.events) == 0 {
		t.Fatal("сессия не отдала ни одного события")
	}
	if rec.events[0].Kind != EventScene {
		t.Errorf("первое событие %q, ждали сцену", rec.events[0].Kind)
	}
}

type recordSink struct{ events []Event }

func (r *recordSink) Emit(e Event) { r.events = append(r.events, e) }
```

- [ ] **Step 2: Make sure the test fails**

Run: `go test ./cli/ -run 'TextSink|SessionEmits'`
Expected: FAIL — `undefined: TextSink`, `undefined: Event`.

- [ ] **Step 3: Introduce the event types**

Create `cli/event.go`:

```go
package cli

import (
	"fmt"
	"io"
)

// EventKind — что это за строка вывода. Без вида и автора метку говорящего
// пришлось бы восстанавливать разбором напечатанного текста, то есть парсить
// собственный вывод.
type EventKind string

const (
	EventScene   EventKind = "scene"   // описание места
	EventProse   EventKind = "prose"   // проза Мастера об исходе хода
	EventSpeech  EventKind = "speech"  // прямая речь: NPC или игрок
	EventSystem  EventKind = "system"  // справка, факты, часы, состояние
	EventRefusal EventKind = "refusal" // «нельзя: …»
	EventPrompt  EventKind = "prompt"  // игра спросила: слот обвинения, уточнение
	EventNote    EventKind = "note"    // поломка надстройки: «Мастер промолчал»
)

// Event — единица вывода. Text уже отрендерен: приёмник его не собирает и не
// разбирает, а показывает. Так построчный режим остаётся побайтово прежним.
type Event struct {
	Kind    EventKind
	Speaker string // «Берн, стражник» либо «Вы»; только у EventSpeech
	Text    string
}

// Sink — куда уходит вывод сессии. Интерфейс нужен, чтобы полноэкранный режим
// был вторым приёмником, а не вторым форматом вывода.
type Sink interface{ Emit(Event) }

// TextSink печатает событие как есть. Это сегодняшнее поведение игры целиком:
// вид и автор ему не нужны, потому что текст уже собран.
type TextSink struct{ W io.Writer }

func (t TextSink) Emit(e Event) { fmt.Fprint(t.W, e.Text) }
```

- [ ] **Step 4: Move the session onto the sink**

In `cli/repl.go` add a field and a method to the `Session` struct:

```go
	// sink — куда уходит вывод. Сессия печатает только через него: иначе
	// полноэкранный режим пришлось бы делать вторым форматом вывода, а не
	// вторым приёмником.
	sink Sink
```

In `NewSession` wrap the writer:

```go
func NewSession(g *core.Game, in io.Reader, out io.Writer) *Session {
	return &Session{Game: g, In: in, Out: out, sink: TextSink{W: out}}
}

// WithSink подменяет приёмник вывода.
func (s *Session) WithSink(k Sink) *Session {
	s.sink = k
	return s
}

// emit — форматированное событие. Обёртка нужна, чтобы места печати меняли
// только вид события, а не способ вывода.
func (s *Session) emit(kind EventKind, format string, args ...any) {
	s.sink.Emit(Event{Kind: kind, Text: fmt.Sprintf(format, args...)})
}

func (s *Session) emitText(kind EventKind, text string) {
	s.sink.Emit(Event{Kind: kind, Text: text})
}
```

- [ ] **Step 5: Move all the print sites**

In `cli/repl.go`, `cli/interpret.go`, `cli/voice.go` replace every
`fmt.Fprint*(s.Out, …)` with `s.emit(...)`/`s.emitText(...)` with the kind
according to the table:

| Was | Became |
|---|---|
| `fmt.Fprint(s.Out, s.r.Scene(s.Game))` | `s.emitText(EventScene, s.r.Scene(s.Game))` |
| `fmt.Fprint(s.Out, r.Help()/Survey/Facts/State/Clocks)` | `s.emitText(EventSystem, …)` |
| `fmt.Fprint(s.Out, r.Turn(…))` | `s.emitText(EventProse, …)` |
| `fmt.Fprintf(s.Out, "нельзя: %v\n", …)` | `s.emit(EventRefusal, "нельзя: %v\n", …)` |
| `fmt.Fprintf(s.Out, "%s: %s\n> ", …)` (accusation) | `s.emit(EventPrompt, "%s: %s\n> ", …)` |
| `fmt.Fprintf(s.Out, "%s\n", question)` (clarification) | `s.emit(EventPrompt, "%s\n", question)` |
| `fmt.Fprintf(s.Out, "(персонаж промолчал: %v)\n", err)` | `s.emit(EventNote, "(персонаж промолчал: %v)\n", err)` |
| `fmt.Fprintf(s.Out, "(%s)\n", text)` in `noteOnce` | `s.emit(EventNote, "(%s)\n", text)` |

The remaining sites of `repl.go` one by one, so that not a single `s.Out` is
left:

| Line | Became |
|---|---|
| `"\n%s\n", cold` (hangover in `ended`) | `s.emit(EventSystem, "\n%s\n", cold)` |
| `"длинный отдых продвинет часы: %v\n", clocks` | `s.emit(EventSystem, …)` |
| `"%s: %s\n", e.Name, line` (a companion's hint) | `s.sink.Emit(Event{Kind: EventSpeech, Speaker: e.Name, Text: fmt.Sprintf("%s: %s\n", e.Name, line)})` |
| `s.r.Scene(s.Game)` after the move | `s.emitText(EventScene, s.r.Scene(s.Game))` |
| `"к кому ты обращаешься? здесь %s\n", …` | `s.emit(EventPrompt, …)` |
| `Spoken(said)` (the player's speech) | for now `s.emit(EventSystem, "%s\n", Spoken(said))`, the author appears in task 2 |
| the lines inside `accuse()` | do not touch: `accuse()` moves entirely in task 3 |

After the edit check that `s.Out` is not left anywhere except in `NewSession`:

```bash
grep -n "s.Out" cli/*.go | grep -v _test
```

Expected: not a single line.

- [ ] **Step 6: Run the whole suite**

Run: `go test ./... && go vet ./...`
Expected: PASS. The existing `cli` tests compare what is printed — if even one
fails, the format has changed, and that is a translation error, not a test.

- [ ] **Step 7: Commit**

```bash
git add cli/event.go cli/event_test.go cli/repl.go cli/interpret.go cli/voice.go
git commit -m "feat(cli): вывод становится событиями, а не байтами"
```

---

### Task 2: The speaker's label for direct speech

**Files:**
- Modify: `cli/voice.go` (`speak`), `cli/repl.go` (`act`, where the player's speech is printed)
- Test: `cli/event_test.go`

**Interfaces:**
- Consumes: `cli.Event`, `cli.Sink`, `(*Session).sink` from Task 1.
- Produces: `EventSpeech` events with a filled `Speaker`; the constant `cli.PlayerName = "Вы"`.

- [ ] **Step 1: Write the failing test**

Add to `cli/event_test.go`:

```go
// Метка говорящего берётся из данных, а не из тире в начале строки: разбирать
// собственный вывод, чтобы понять, кто сказал, — та же ошибка, что читать
// канон из прозы.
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
		t.Fatalf("событий речи %d, ждали одно", len(speech))
	}
	if !strings.Contains(speech[0].Speaker, "Токе") {
		t.Errorf("говорящий %q", speech[0].Speaker)
	}
	if !strings.Contains(speech[0].Text, "Мокро сегодня.") {
		t.Errorf("реплика %q", speech[0].Text)
	}
}

// Речь игрока — тоже речь, и у неё тоже есть автор.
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
	t.Errorf("речь игрока не помечена автором: %+v", rec.events)
}
```

`fakeVoicer` is already declared in `cli/repl_test.go:224` — it is in the same
package, there is no need to declare it again.

- [ ] **Step 2: Make sure the test fails**

Run: `go test ./cli/ -run 'Speech'`
Expected: FAIL — `undefined: PlayerName`, zero speech events.

- [ ] **Step 3: Implement**

In `cli/voice.go`:

```go
// PlayerName — как подписана речь игрока. Одно место на всю игру: подпись
// участвует в раскладке полноэкранного режима, и расхождение подписей там
// видно сразу.
const PlayerName = "Вы"
```

In `speak` instead of printing:

```go
	if line != "" {
		s.sink.Emit(Event{Kind: EventSpeech,
			Speaker: s.speakerName(in.Args.Target), Text: Spoken(line) + "\n"})
	}
```

Introduce next to it:

```go
// speakerName — имя сущности для подписи реплики. Пустое имя означает, что
// говорит не человек, и подпись тогда не нужна.
func (s *Session) speakerName(id store.EntityID) string {
	return s.Game.DB.Entities[id].Name
}
```

In `cli/repl.go` in `act`, where what the player said aloud is printed:

```go
	if said := spokenAloud(in); said != "" && !res.Refused {
		s.sink.Emit(Event{Kind: EventSpeech, Speaker: PlayerName, Text: Spoken(said) + "\n"})
	} else {
		s.emitText(EventProse, s.r.Turn(s.Game, in, res))
	}
```

- [ ] **Step 4: Run the tests**

Run: `go test ./... && go vet ./...`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add cli/voice.go cli/repl.go cli/event_test.go
git commit -m "feat(cli): у прямой речи есть автор"
```

---

### Task 3: The accusation as an automaton of states

**Files:**
- Create: `cli/accuse.go` (the transfer of `accuse()` from `cli/repl.go`)
- Modify: `cli/repl.go` (remove `accuse()`, add the state and the branch in the loop)
- Test: `cli/accuse_test.go`

**Interfaces:**
- Consumes: `(*Session).emit`, `EventPrompt`, `EventSystem` from Task 1.
- Produces: `(*Session).startAccusation()`, `(*Session).feedAccusation(line string)`, `(*Session).awaitingAccusation() bool`, the field `accusing *accusation4`.

- [ ] **Step 1: Write the failing test**

Create `cli/accuse_test.go`:

```go
package cli

import (
	"strings"
	"testing"

	"github.com/kliuchnikovv/dnd/core"
	"github.com/kliuchnikovv/dnd/store"
)

// Обвинение читало четыре строки вложенным циклом. Полноэкранный режим отдаёт
// ввод по одной строке и заблокироваться не может, поэтому набор слотов —
// состояние сессии, а не вложенный цикл.
func TestAccusationFillsSlotsOneFeedAtATime(t *testing.T) {
	g := renderGame(t)
	rec := &recordSink{}
	s := NewSession(g, strings.NewReader(""), &strings.Builder{}).WithSink(rec)

	s.startAccusation()
	if !s.awaitingAccusation() {
		t.Fatal("после начала обвинения сессия не ждёт токен")
	}
	for i, tok := range []string{"toke", "cord", "night", "audit"} {
		if !s.awaitingAccusation() {
			t.Fatalf("на слоте %d сессия перестала ждать ввод", i)
		}
		s.feedAccusation(tok)
	}
	if s.awaitingAccusation() {
		t.Error("после четырёх токенов обвинение всё ещё ждёт ввод")
	}
	if !s.Game.Solved() {
		t.Error("верное обвинение не закрыло дело")
	}
}

// Пустой слот прекращает набор, а не вешает сессию в ожидании ввода, которого
// игрок дать не может.
func TestEmptySlotEndsAccusation(t *testing.T) {
	// Игра без токенов вовсе: фикстура minimal.json отдаёт слот who сразу, и
	// на ней пустой слот не воспроизвести.
	g := core.NewGame(core.Config{DB: store.NewDB()})
	rec := &recordSink{}
	s := NewSession(g, strings.NewReader(""), &strings.Builder{}).WithSink(rec)
	s.startAccusation()
	if s.awaitingAccusation() {
		t.Error("сессия ждёт токен, которого взять негде")
	}
	var said string
	for _, e := range rec.events {
		said += e.Text
	}
	if !strings.Contains(said, "пуст") {
		t.Errorf("игроку не сказано, что слот пуст: %q", said)
	}
}
```

The tokens `toke/cord/night/audit` are the same as in the existing test
`cli/repl_test.go:68`, which drives `accuse` through the real loop; the fixture
`renderGame` loads `cases/testdata/minimal.json`, where these tokens are
available right away. That is exactly why the empty-slot test builds a game
with an empty base: on `minimal.json` an empty slot cannot be reproduced.

- [ ] **Step 2: Make sure the test fails**

Run: `go test ./cli/ -run Accusation`
Expected: FAIL — `undefined: startAccusation`.

- [ ] **Step 3: Implement the automaton**

Create `cli/accuse.go`, moving the body of the old `accuse()` there:

```go
package cli

import (
	"strings"

	"github.com/kliuchnikovv/dnd/core/accusation"
	"github.com/kliuchnikovv/dnd/store"
)

// accusation4 — набор четырёх слотов обвинения. Состояние, а не вложенный
// цикл ввода: драйвер отдаёт по одной строке и ждать следующую внутри хода не
// может, а обвинение — единственный способ закончить дело.
type accusation4 struct {
	form accusation.Form
	idx  int
}

var accusationSlots = []struct {
	name string
	dst  func(*accusation.Form) *store.Token
}{
	{"who", func(f *accusation.Form) *store.Token { return &f.Who }},
	{"how", func(f *accusation.Form) *store.Token { return &f.How }},
	{"when", func(f *accusation.Form) *store.Token { return &f.When }},
	{"why", func(f *accusation.Form) *store.Token { return &f.Why }},
}

func (s *Session) awaitingAccusation() bool { return s.accusing != nil }

// startAccusation открывает набор и печатает приглашение первого слота.
func (s *Session) startAccusation() {
	s.accusing = &accusation4{}
	s.promptSlot()
}

// promptSlot печатает приглашение текущего слота либо закрывает набор, если
// слот пуст: подсказывать нечего, а ждать ввод, которого игрок дать не может,
// значит подвесить игру.
func (s *Session) promptSlot() {
	slot := accusationSlots[s.accusing.idx]
	avail := s.Game.AvailableTokens(slot.name)
	if len(avail) == 0 {
		s.emit(EventSystem, "слот %s пуст: нужных фактов ещё нет\n", slot.name)
		s.accusing = nil
		return
	}
	parts := make([]string, len(avail))
	for i, a := range avail {
		parts[i] = string(a)
	}
	s.emit(EventPrompt, "%s: %s\n> ", slot.name, strings.Join(parts, " | "))
}

// feedAccusation заполняет текущий слот и двигает набор дальше.
func (s *Session) feedAccusation(line string) {
	slot := accusationSlots[s.accusing.idx]
	*slot.dst(&s.accusing.form) = store.Token(strings.TrimSpace(line))
	s.accusing.idx++
	if s.accusing.idx < len(accusationSlots) {
		s.promptSlot()
		return
	}
	form := s.accusing.form
	s.accusing = nil
	s.resolveAccusation(form)
}

// resolveAccusation — исход обвинения. Ошибочная форма не сообщает, какой слот
// неверен: иначе слоты брутфорсятся по одному.
func (s *Session) resolveAccusation(form accusation.Form) {
	g := s.Game
	res := g.Accuse(form)
	switch {
	case res.Refused:
		s.emit(EventRefusal, "нельзя: %s\n", res.Refusal)
	case res.Correct:
		s.emit(EventSystem, "Обвинение верно. Попыток: %d.\n\n", res.Attempt)
		for _, clause := range res.Summation {
			s.emit(EventSpeech, "  — %s\n", clause)
		}
		if after := g.Aftermath(); after != "" {
			s.emit(EventSystem, "\n%s\n", after)
		}
	default:
		s.emit(EventSystem, "В обвинении есть ошибки. Попыток: %d.\n", res.Attempt)
	}
	for _, c := range res.Fired {
		s.emit(EventSystem, "  ⏱ %s\n", g.Flavour(c.FlavourKey))
	}
}
```

In `cli/repl.go`: remove the old `accuse()`, add the field
`accusing *accusation4` to `Session`, replace `case CmdAccuse: s.accuse()` with
`case CmdAccuse: s.startAccusation()`, and in the body of the loop `Run` before the
parsing of the command put the branch:

```go
		if s.awaitingAccusation() {
			s.feedAccusation(line)
			if s.ended() {
				return nil
			}
			continue
		}
```

- [ ] **Step 4: Run the tests**

Run: `go test ./... && go vet ./...`
Expected: PASS. Especially important is the existing `cli/repl_test.go`, which
drives `accuse\ntoke\ncord\nnight\naudit\nquit` through the real loop: it is
precisely the check that the automaton behaves like the previous nested loop.

- [ ] **Step 5: Commit**

```bash
git add cli/accuse.go cli/accuse_test.go cli/repl.go
git commit -m "refactor(cli): обвинение — автомат состояний, а не вложенный цикл ввода"
```

---

### Task 4: `Feed` and `Start` instead of the body of the loop

**Files:**
- Modify: `cli/repl.go`
- Test: `cli/feed_test.go`

**Interfaces:**
- Consumes: `awaitingAccusation`, `feedAccusation` from Task 3.
- Produces: `(*Session).Start()`, `(*Session).Feed(line string) (done bool)`; `Run()` keeps the previous signature `() error`.

- [ ] **Step 1: Write the failing test**

Create `cli/feed_test.go`:

```go
package cli

import (
	"strings"
	"testing"
)

// Полноэкранному режиму нужен ход по одной строке: циклом владеет он, а не
// сессия. Логика при этом та же самая, и оба драйвера обязаны давать
// одинаковый результат.
func TestFeedRunsOneTurn(t *testing.T) {
	g := renderGame(t)
	var out strings.Builder
	s := NewSession(g, strings.NewReader(""), &out)

	s.Start()
	if !strings.Contains(out.String(), "==") {
		t.Error("Start не напечатал стартовую сцену")
	}
	if done := s.Feed("look"); done {
		t.Error("осмотр закончил игру")
	}
	if done := s.Feed("quit"); !done {
		t.Error("quit не закончил игру")
	}
}

// Ход считается один раз на ввод: по нему считается потолок вызовов модели, и
// сбитый счёт означает сбитый лимит.
func TestFeedCountsTurns(t *testing.T) {
	g := renderGame(t)
	s := NewSession(g, strings.NewReader(""), &strings.Builder{})
	s.Start()
	s.Feed("look")
	s.Feed("look")
	if got := s.Turn(); got != 2 {
		t.Errorf("ходов %d, ждали 2", got)
	}
}

// Run — тот же Feed в цикле: построчный режим обязан остаться побайтово тем
// же, иначе скрипты и тесты разойдутся с игрой.
func TestRunAndFeedAgree(t *testing.T) {
	script := "look\nfacts\nquit\n"

	var viaRun strings.Builder
	if err := NewSession(renderGame(t), strings.NewReader(script), &viaRun).Run(); err != nil {
		t.Fatal(err)
	}

	var viaFeed strings.Builder
	s := NewSession(renderGame(t), strings.NewReader(""), &viaFeed)
	s.Start()
	for _, line := range []string{"look", "facts", "quit"} {
		if s.Feed(line) {
			break
		}
	}

	if viaRun.String() != viaFeed.String() {
		t.Errorf("драйверы разошлись:\n--- Run ---\n%s\n--- Feed ---\n%s",
			viaRun.String(), viaFeed.String())
	}
}
```

- [ ] **Step 2: Make sure the test fails**

Run: `go test ./cli/ -run 'Feed|RunAndFeed'`
Expected: FAIL — `undefined: (*Session).Start`.

- [ ] **Step 3: Implement**

In `cli/repl.go`:

```go
// Start печатает стартовую сцену. Отдельно от Run, потому что драйверов два:
// построчный читает stdin сам, полноэкранный владеет своим циклом.
func (s *Session) Start() {
	s.emitText(EventScene, s.r.Scene(s.Game))
}

// Feed исполняет ОДИН ввод и сообщает, пора ли заканчивать. Здесь живёт всё,
// что раньше было телом цикла Run: разбор, перевод свободного текста,
// исполнение и проверка развязки.
func (s *Session) Feed(line string) bool {
	s.turn++
	if s.awaitingAccusation() {
		s.feedAccusation(line)
		return s.ended()
	}
	cmd, err := Parse(line)
	if err != nil {
		s.interpret(line, err)
	} else if done := s.dispatch(cmd); done {
		return true
	}
	return s.ended()
}

func (s *Session) Run() error {
	s.Start()
	s.sc = bufio.NewScanner(s.In)
	if s.ended() {
		return nil
	}
	for s.sc.Scan() {
		if s.Feed(s.sc.Text()) {
			return nil
		}
	}
	return s.sc.Err()
}
```

- [ ] **Step 4: Run the tests**

Run: `go test ./... && go vet ./...`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add cli/repl.go cli/feed_test.go
git commit -m "refactor(cli): Feed исполняет один ввод, Run остаётся драйвером"
```

---

### Task 5: The ring of the input history

**Files:**
- Create: `tui/history.go`, `tui/history_test.go`

**Interfaces:**
- Produces: `tui.History`, `(*History).Add(string)`, `(*History).Prev() (string, bool)`, `(*History).Next() (string, bool)`, `(*History).Reset()`.

- [ ] **Step 1: Write the failing test**

Create `tui/history_test.go`:

```go
package tui

import "testing"

// Стрелка вверх поднимает последнее введённое, вниз возвращает обратно.
func TestHistoryWalksBackAndForth(t *testing.T) {
	var h History
	h.Add("осмотреться")
	h.Add("поговорить с Берном")

	if got, ok := h.Prev(); !ok || got != "поговорить с Берном" {
		t.Fatalf("первый шаг назад дал %q (%v)", got, ok)
	}
	if got, ok := h.Prev(); !ok || got != "осмотреться" {
		t.Fatalf("второй шаг назад дал %q (%v)", got, ok)
	}
	if _, ok := h.Prev(); ok {
		t.Error("шаг назад за начало истории удался")
	}
	if got, ok := h.Next(); !ok || got != "поговорить с Берном" {
		t.Errorf("шаг вперёд дал %q (%v)", got, ok)
	}
}

// Пустой ввод и повтор подряд историю не засоряют: иначе стрелка вверх
// перелистывает одно и то же.
func TestHistorySkipsEmptyAndRepeats(t *testing.T) {
	var h History
	h.Add("look")
	h.Add("look")
	h.Add("   ")
	h.Add("")

	if got, _ := h.Prev(); got != "look" {
		t.Errorf("последнее в истории %q", got)
	}
	if _, ok := h.Prev(); ok {
		t.Error("в истории больше одной записи — повторы и пустое не отсеяны")
	}
}

// После отправки история читается с конца: игрок ждёт последнюю фразу первым
// же нажатием, а не продолжения прошлой прогулки по списку.
func TestHistoryResetsPositionAfterAdd(t *testing.T) {
	var h History
	h.Add("first")
	h.Add("second")
	h.Prev()
	h.Prev()
	h.Add("third")
	if got, _ := h.Prev(); got != "third" {
		t.Errorf("после ввода стрелка вверх дала %q", got)
	}
}
```

- [ ] **Step 2: Make sure the test fails**

Run: `go test ./tui/`
Expected: FAIL — there is no package.

- [ ] **Step 3: Implement**

Create `tui/history.go`:

```go
// Package tui — полноэкранный консольный режим. Лежит НАД cli и необязателен:
// без него игра работает построчно, как раньше.
package tui

import "strings"

// History — кольцо введённых фраз. Своё, потому что у поля ввода библиотеки
// истории нет, а разговор на сорок ходов без повтора прошлой фразы не ведут.
type History struct {
	items []string
	// pos — куда смотрит игрок. Равен len(items), когда он не листает.
	pos int
}

// Add кладёт фразу и возвращает курсор в конец: после отправки стрелка вверх
// обязана дать последнее сказанное, а не продолжить прошлую прогулку.
func (h *History) Add(line string) {
	line = strings.TrimSpace(line)
	if line == "" {
		h.pos = len(h.items)
		return
	}
	if n := len(h.items); n > 0 && h.items[n-1] == line {
		h.pos = len(h.items)
		return
	}
	h.items = append(h.items, line)
	h.pos = len(h.items)
}

// Prev — шаг назад по истории. false означает, что дальше некуда.
func (h *History) Prev() (string, bool) {
	if h.pos == 0 {
		return "", false
	}
	h.pos--
	return h.items[h.pos], true
}

// Next — шаг вперёд. false на выходе за конец: там пустая строка ввода.
func (h *History) Next() (string, bool) {
	if h.pos+1 >= len(h.items) {
		h.pos = len(h.items)
		return "", false
	}
	h.pos++
	return h.items[h.pos], true
}

// Reset возвращает курсор в конец, не трогая записи.
func (h *History) Reset() { h.pos = len(h.items) }
```

- [ ] **Step 4: Run the tests**

Run: `go test ./tui/ && go vet ./tui/`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add tui/history.go tui/history_test.go
git commit -m "feat(tui): кольцо истории ввода"
```

---

### Task 6: The ring buffer of debugging

**Files:**
- Create: `tui/ring.go`, `tui/ring_test.go`

**Interfaces:**
- Produces: `tui.Ring`, `tui.NewRing(limit int) *Ring`, `(*Ring).Write([]byte) (int, error)` (implements `io.Writer`), `(*Ring).Text() string`, `(*Ring).Dropped() int`.

- [ ] **Step 1: Write the failing test**

Create `tui/ring_test.go`:

```go
package tui

import (
	"fmt"
	"strings"
	"testing"
)

// Дамп обмена за сессию — мегабайты. Буфер ограничен, но вытесненное
// считается: молча обрезанный лог выглядит как пропавшие вызовы.
func TestRingKeepsLastRecordsAndCountsDropped(t *testing.T) {
	r := NewRing(3)
	for i := 1; i <= 5; i++ {
		fmt.Fprintf(r, "запись %d\n", i)
	}

	text := r.Text()
	if strings.Contains(text, "запись 1") || strings.Contains(text, "запись 2") {
		t.Errorf("старое не вытеснено:\n%s", text)
	}
	if !strings.Contains(text, "запись 5") {
		t.Errorf("свежее потеряно:\n%s", text)
	}
	if got := r.Dropped(); got != 2 {
		t.Errorf("вытеснено %d записей, ждали 2", got)
	}
}

// Пустой буфер — не ошибка: с -debug-llm без вызовов модели показывать нечего.
func TestEmptyRingIsEmpty(t *testing.T) {
	r := NewRing(2)
	if r.Text() != "" || r.Dropped() != 0 {
		t.Errorf("пустой буфер не пуст: %q, вытеснено %d", r.Text(), r.Dropped())
	}
}
```

- [ ] **Step 2: Make sure the test fails**

Run: `go test ./tui/ -run Ring`
Expected: FAIL — `undefined: NewRing`.

- [ ] **Step 3: Implement**

Create `tui/ring.go`:

```go
package tui

import (
	"strings"
	"sync"
)

// Ring — кольцевой буфер записей отладки. Шлюз пишет в io.Writer, поэтому
// панель отладки — это просто другой writer, а не другой формат дампа.
//
// Ограничение обязательно: одна сессия с -debug-llm даёт мегабайты, и держать
// их целиком ради прокрутки незачем. Вытесненное считается — молча обрезанный
// лог читается как пропавшие вызовы.
type Ring struct {
	mu      sync.Mutex
	limit   int
	items   []string
	dropped int
}

func NewRing(limit int) *Ring {
	if limit < 1 {
		limit = 1
	}
	return &Ring{limit: limit}
}

// Write принимает одну запись дампа. Шлюз пишет её одним вызовом, поэтому
// делить поток на строки не нужно.
func (r *Ring) Write(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items = append(r.items, string(p))
	if len(r.items) > r.limit {
		r.dropped += len(r.items) - r.limit
		r.items = append([]string(nil), r.items[len(r.items)-r.limit:]...)
	}
	return len(p), nil
}

// Text — содержимое буфера от старого к новому.
func (r *Ring) Text() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return strings.Join(r.items, "")
}

// Dropped — сколько записей вытеснено.
func (r *Ring) Dropped() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.dropped
}
```

- [ ] **Step 4: Run the tests**

Run: `go test ./tui/ && go vet ./tui/`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add tui/ring.go tui/ring_test.go
git commit -m "feat(tui): кольцевой буфер отладки со счётчиком вытесненного"
```

---

### Task 7: The transcript: an event into the lines of the screen

**Files:**
- Create: `tui/transcript.go`, `tui/transcript_test.go`

**Interfaces:**
- Consumes: `cli.Event`, `cli.EventKind`, `cli.PlayerName` from Task 1–2.
- Produces: `tui.Transcript`, `(*Transcript).Append(cli.Event)`, `(*Transcript).Render(width int) string`.

- [ ] **Step 1: Write the failing test**

Create `tui/transcript_test.go`:

```go
package tui

import (
	"strings"
	"testing"

	"github.com/kliuchnikovv/dnd/cli"
)

// Метка ставится при СМЕНЕ говорящего: подпись над каждой строкой подряд
// идущих реплик одного человека — шум, из которого не видно границ реплики.
func TestTranscriptLabelsOnSpeakerChange(t *testing.T) {
	var tr Transcript
	tr.Append(cli.Event{Kind: cli.EventSpeech, Speaker: "Берн", Text: "— Первое.\n"})
	tr.Append(cli.Event{Kind: cli.EventSpeech, Speaker: "Берн", Text: "— Второе.\n"})
	tr.Append(cli.Event{Kind: cli.EventSpeech, Speaker: cli.PlayerName, Text: "— Третье.\n"})

	out := tr.Render(60)
	if got := strings.Count(out, "Берн"); got != 1 {
		t.Errorf("метка «Берн» встречается %d раз, ждали одну", got)
	}
	if !strings.Contains(out, cli.PlayerName) {
		t.Errorf("смена говорящего не отмечена:\n%s", out)
	}
}

// Проза Мастера подписана Мастером: игрок должен видеть, что это не персонаж.
func TestTranscriptLabelsMaster(t *testing.T) {
	var tr Transcript
	tr.Append(cli.Event{Kind: cli.EventProse, Text: "Дождь бьёт по доскам.\n"})
	if !strings.Contains(tr.Render(60), "Мастер") {
		t.Errorf("проза не подписана Мастером:\n%s", tr.Render(60))
	}
}

// Справка и служебные строки подписи не получают: подписывать «Мастером»
// список команд — враньё об авторстве.
func TestTranscriptLeavesSystemUnsigned(t *testing.T) {
	var tr Transcript
	tr.Append(cli.Event{Kind: cli.EventSystem, Text: "команды: look, facts\n"})
	if strings.Contains(tr.Render(60), "Мастер") {
		t.Errorf("служебный вывод подписан автором:\n%s", tr.Render(60))
	}
}
```

- [ ] **Step 2: Make sure the test fails**

Run: `go test ./tui/ -run Transcript`
Expected: FAIL — `undefined: Transcript`.

- [ ] **Step 3: Implement**

Create `tui/transcript.go`:

```go
package tui

import (
	"strings"

	"github.com/kliuchnikovv/dnd/cli"
)

// MasterName — подпись прозы. Мастер такой же голос, как персонаж, и игрок
// обязан видеть, кто именно с ним говорит.
const MasterName = "Мастер"

// Transcript — что уже сказано, в виде, готовом к показу. Копит события, а не
// строки: подпись и разделитель зависят от автора, а не от текста.
type Transcript struct {
	events []cli.Event
}

func (t *Transcript) Append(e cli.Event) { t.events = append(t.events, e) }

// Render собирает транскрипт под ширину экрана. Метка ставится при смене
// говорящего: подпись над каждой строкой одного и того же человека — шум.
func (t *Transcript) Render(width int) string {
	var b strings.Builder
	prev := ""
	for _, e := range t.events {
		who := speakerOf(e)
		if who != "" && who != prev {
			if b.Len() > 0 {
				b.WriteString(separator(width) + "\n")
			}
			b.WriteString(who + "\n")
		}
		for _, line := range strings.Split(strings.TrimRight(e.Text, "\n"), "\n") {
			b.WriteString("  " + line + "\n")
		}
		prev = who
	}
	return b.String()
}

// speakerOf — кто автор события. Пусто у служебного вывода: подписывать
// список команд чьим-то именем значит врать об авторстве.
func speakerOf(e cli.Event) string {
	switch e.Kind {
	case cli.EventSpeech:
		return e.Speaker
	case cli.EventProse, cli.EventScene:
		return MasterName
	default:
		return ""
	}
}

func separator(width int) string {
	if width < 8 {
		width = 8
	}
	return strings.Repeat("─", width-2)
}
```

- [ ] **Step 4: Run the tests**

Run: `go test ./tui/ && go vet ./tui/`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add tui/transcript.go tui/transcript_test.go
git commit -m "feat(tui): транскрипт с метками говорящего и разделителями"
```

---

### Task 8: The bubbletea screen

**Files:**
- Create: `tui/model.go`, `tui/run.go`
- Modify: `go.mod`, `go.sum`
- Test: `tui/model_test.go`

**Interfaces:**
- Consumes: `tui.History` (Task 5), `tui.Ring` (Task 6), `tui.Transcript` (Task 7), `(*cli.Session).Start/Feed` (Task 4), `cli.Sink` (Task 1).
- Produces: `tui.Options{Title string, Status func() string, Debug *Ring}`, `tui.Run(s *cli.Session, opts Options) error`.

- [ ] **Step 1: Add the dependencies**

```bash
go get github.com/charmbracelet/bubbletea@latest
go get github.com/charmbracelet/bubbles@latest
go get github.com/charmbracelet/lipgloss@latest
go mod tidy
```

- [ ] **Step 2: Write the failing test**

Create `tui/model_test.go`:

```go
package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/kliuchnikovv/dnd/cli"
)

// Ввод уходит в игру по Enter и попадает в историю: без этого стрелка вверх
// пуста, а ради неё всё и затевалось.
func TestEnterSendsInputAndRemembersIt(t *testing.T) {
	m := newModel(nil, Options{})
	m.input.SetValue("осмотреться")
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(model)

	if m.input.Value() != "" {
		t.Errorf("строка ввода не очищена: %q", m.input.Value())
	}
	if got, ok := m.history.Prev(); !ok || got != "осмотреться" {
		t.Errorf("ввод не попал в историю: %q (%v)", got, ok)
	}
}

// Пока ход идёт, ввод заблокирован: два хода одновременно ядро не переживёт.
func TestInputIsBlockedWhileTurnRuns(t *testing.T) {
	m := newModel(nil, Options{})
	m.busy = true
	m.input.SetValue("второй ход")
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(model)

	if m.input.Value() != "второй ход" {
		t.Error("ввод принят во время хода")
	}
}

// События игры попадают в транскрипт с автором.
func TestEventGoesToTranscript(t *testing.T) {
	m := newModel(nil, Options{})
	next, _ := m.Update(eventMsg{cli.Event{
		Kind: cli.EventSpeech, Speaker: "Берн", Text: "— Добрый день.\n"}})
	m = next.(model)

	if !strings.Contains(m.transcript.Render(60), "Берн") {
		t.Error("событие не доехало до транскрипта")
	}
}

// Tab переключает панель отладки и обратно.
func TestTabTogglesDebugPane(t *testing.T) {
	m := newModel(nil, Options{Debug: NewRing(4)})
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if !next.(model).debugOpen {
		t.Fatal("Tab не открыл панель отладки")
	}
	next, _ = next.(model).Update(tea.KeyMsg{Type: tea.KeyTab})
	if next.(model).debugOpen {
		t.Error("Tab не закрыл панель отладки")
	}
}
```

- [ ] **Step 3: Make sure the test fails**

Run: `go test ./tui/ -run 'Enter|Blocked|Transcript|Tab'`
Expected: FAIL — `undefined: newModel`.

- [ ] **Step 4: Implement the model**

Create `tui/model.go`:

```go
package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/kliuchnikovv/dnd/cli"
)

// Options — что полноэкранному режиму нужно знать о запуске. Status отдаёт
// строку шапки (расход, ход): собирать её здесь значило бы тянуть в интерфейс
// слой моделей, который к экрану отношения не имеет.
type Options struct {
	Title  string
	Status func() string
	Debug  *Ring
}

// eventMsg — событие игры, дошедшее до интерфейса.
type eventMsg struct{ event cli.Event }

// doneMsg — ход закончился; true означает, что игра закончена.
type doneMsg struct{ quit bool }

type model struct {
	session *cli.Session
	opts    Options

	transcript Transcript
	view       viewport.Model
	input      textinput.Model
	history    History

	events chan cli.Event
	// busy — ход исполняется. Ввод в это время заблокирован: два хода
	// одновременно ядро не переживёт, а очередь фраз перепутает ответы.
	busy      bool
	debugOpen bool
	quitting  bool
	width     int
	height    int
}

func newModel(s *cli.Session, opts Options) model {
	in := textinput.New()
	in.Prompt = "› "
	in.Focus()
	return model{
		session: s, opts: opts,
		input:  in,
		view:   viewport.New(80, 20),
		events: make(chan cli.Event, 64),
	}
}

func (m model) Init() tea.Cmd { return tea.Batch(textinput.Blink, m.start()) }

// start печатает стартовую сцену через тот же приёмник, что и ходы.
func (m model) start() tea.Cmd {
	return func() tea.Msg {
		if m.session != nil {
			m.session.Start()
		}
		return waitEvent(m.events)()
	}
}

// waitEvent подписывается на следующее событие. Ход идёт в своей горутине и
// шлёт события по мере готовности — реплика появляется, когда готова, а не
// пачкой в конце.
func waitEvent(ch chan cli.Event) tea.Cmd {
	return func() tea.Msg { return eventMsg{<-ch} }
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.view.Width = msg.Width
		m.view.Height = msg.Height - 4
		m.input.Width = msg.Width - 4
		m.refresh()
		return m, nil

	case eventMsg:
		m.transcript.Append(msg.event)
		m.refresh()
		m.view.GotoBottom()
		return m, waitEvent(m.events)

	case doneMsg:
		m.busy = false
		if msg.quit {
			m.quitting = true
			return m, tea.Quit
		}
		return m, nil

	case tea.KeyMsg:
		return m.key(msg)
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m model) key(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyCtrlC:
		m.quitting = true
		return m, tea.Quit
	case tea.KeyTab:
		m.debugOpen = !m.debugOpen
		m.refresh()
		return m, nil
	case tea.KeyPgUp, tea.KeyCtrlB:
		m.view.HalfViewUp()
		return m, nil
	case tea.KeyPgDown, tea.KeyCtrlF:
		m.view.HalfViewDown()
		return m, nil
	case tea.KeyUp:
		if line, ok := m.history.Prev(); ok {
			m.input.SetValue(line)
			m.input.CursorEnd()
		}
		return m, nil
	case tea.KeyDown:
		line, _ := m.history.Next()
		m.input.SetValue(line)
		m.input.CursorEnd()
		return m, nil
	case tea.KeyEnter:
		if m.busy {
			return m, nil
		}
		line := strings.TrimSpace(m.input.Value())
		if line == "" {
			return m, nil
		}
		m.history.Add(line)
		m.input.SetValue("")
		m.busy = true
		return m, m.feed(line)
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

// feed исполняет ход в своей горутине: вызовы моделей идут секундами, и
// держать на них цикл отрисовки значит морозить экран.
func (m model) feed(line string) tea.Cmd {
	s := m.session
	return func() tea.Msg {
		if s == nil {
			return doneMsg{}
		}
		// События хода уходят в канал сами: приёмник сессии подменён в Run.
		return doneMsg{quit: s.Feed(line)}
	}
}

func (m *model) refresh() {
	if m.debugOpen {
		m.view.SetContent(m.debugText())
		return
	}
	m.view.SetContent(m.transcript.Render(m.width))
}

func (m model) debugText() string {
	if m.opts.Debug == nil {
		return "отладка выключена: запустите с -debug-llm"
	}
	text := m.opts.Debug.Text()
	if n := m.opts.Debug.Dropped(); n > 0 {
		text = fmt.Sprintf("(сброшено записей: %d)\n\n%s", n, text)
	}
	return text
}

func (m model) View() string {
	if m.quitting {
		return ""
	}
	head := m.opts.Title
	if m.opts.Status != nil {
		head += " · " + m.opts.Status()
	}
	foot := "↑↓ история · PgUp/PgDn прокрутка · Tab отладка · ^C выход"
	if m.busy {
		foot = "ход идёт…  " + foot
	}
	frame := lipgloss.NewStyle().Faint(true)
	return strings.Join([]string{
		frame.Render(head),
		m.view.View(),
		m.input.View(),
		frame.Render(foot),
	}, "\n")
}
```

Create `tui/run.go`:

```go
package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/kliuchnikovv/dnd/cli"
)

// sink переправляет события игры в интерфейс. Канал, а не прямая запись:
// ход идёт в своей горутине, а трогать модель из неё нельзя.
type sink struct{ ch chan cli.Event }

func (s sink) Emit(e cli.Event) { s.ch <- e }

// Run открывает полноэкранный режим и не возвращается до выхода из игры.
func Run(s *cli.Session, opts Options) error {
	m := newModel(s, opts)
	s.WithSink(sink{ch: m.events})
	_, err := tea.NewProgram(m, tea.WithAltScreen()).Run()
	return err
}
```

- [ ] **Step 5: Run the tests**

Run: `go test ./... && go vet ./...`
Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add go.mod go.sum tui/model.go tui/run.go tui/model_test.go
git commit -m "feat(tui): полноэкранный экран на bubbletea"
```

---

### Task 9: The wiring in `cmd/dnd`

**Files:**
- Modify: `cmd/dnd/main.go`
- Test: `cmd/dnd/tui_test.go`

**Interfaces:**
- Consumes: `tui.Run`, `tui.Options`, `tui.NewRing` (Task 6, 8), `(*cli.Session).Run` (Task 4).
- Produces: the flag `-plain`, the function `fullscreen(in *os.File, out *os.File, plain bool) bool`.

- [ ] **Step 1: Write the failing test**

Create `cmd/dnd/tui_test.go`:

```go
package main

import (
	"os"
	"testing"
)

// Полноэкранный режим включается только на терминале. Пайп, -script и тесты
// идут построчным путём — на нём держится воспроизводимость по (seed, script).
func TestFullscreenOnlyOnTerminal(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()

	if fullscreen(r, w, false) {
		t.Error("полноэкранный режим включился на пайпе")
	}
	if fullscreen(os.Stdin, os.Stdout, true) {
		t.Error("-plain не выключил полноэкранный режим")
	}
}
```

- [ ] **Step 2: Make sure the test fails**

Run: `go test ./cmd/dnd/ -run Fullscreen`
Expected: FAIL — `undefined: fullscreen`.

- [ ] **Step 3: Implement**

In `cmd/dnd/main.go` add a flag next to the others:

```go
	plain := flag.Bool("plain", false,
		"построчный режим на терминале: без полноэкранного окна, как в скрипте")
```

Add the definition of the mode:

```go
// fullscreen сообщает, уместен ли полноэкранный режим. Только когда И ввод, И
// вывод — терминал: пайп, -script и тесты обязаны идти построчным путём,
// иначе воспроизводимость начнёт зависеть от способа запуска.
func fullscreen(in, out *os.File, plain bool) bool {
	if plain {
		return false
	}
	return isTerminal(in) && isTerminal(out)
}

func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}
```

Replace the final launch:

```go
	if fullscreen(in, os.Stdout, *plain) {
		title := *casePath
		if err := tui.Run(session, tui.Options{
			Title:  title,
			Status: statusOf(gw),
			Debug:  debugRing,
		}); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if err := session.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
```

Where `debugRing` and `statusOf` are created in the `-nl` block:

```go
	var debugRing *tui.Ring
	var gw *llm.Gateway
	…
		if *debugLLM {
			if fullscreen(in, os.Stdout, *plain) {
				// В полноэкранном режиме stderr затирает экран, поэтому дамп
				// уходит в буфер, а панель по Tab его показывает.
				debugRing = tui.NewRing(200)
				gw = gw.WithDebug(debugRing)
			} else {
				gw = gw.WithDebug(os.Stderr)
			}
		}
```

```go
// statusOf — строка шапки: ход и расход. Функция, а не строка, потому что
// шапка перерисовывается, а расход растёт.
func statusOf(gw *llm.Gateway) func() string {
	if gw == nil {
		return func() string { return "" }
	}
	return func() string {
		return fmt.Sprintf("$%.4f", float64(gw.Stats().SpentMicro)/1e6)
	}
}
```

`in` in `main` is declared as an `*os.File` (`os.Stdin` or an opened script
file) — the type already fits.

- [ ] **Step 4: Run the tests**

Run: `go test ./... && go vet ./...`
Expected: PASS.

- [ ] **Step 5: Check the line-by-line mode by hand**

```bash
printf 'look\nquit\n' | go run ./cmd/dnd --case cases/harbour/case.json
```

Expected: the output is the same as before all this work (pipe → line-by-line
mode).

- [ ] **Step 6: Commit**

```bash
git add cmd/dnd/main.go cmd/dnd/tui_test.go
git commit -m "feat(cmd): полноэкранный режим на терминале, -plain для построчного"
```

---

### Task 10: Live acceptance and tuning

Not automated — it is played by hand.

- [ ] **Step 1: Run "Harbour" live**

```bash
go run ./cmd/dnd --case cases/harbour/case.json --nl --provider openrouter --model anthropic/claude-sonnet-5 --model-cheap anthropic/claude-haiku-4.5 --price-in 2 --price-out 10 --price-in-cheap 1 --price-out-cheap 5 --cap-day 0.30 --debug-llm
```

Check by the list: the cursor moves along the line (`←/→`, `Home/End`,
`Ctrl-A/E/W/U`); `↑/↓` raise the past phrases; `PgUp/PgDn` scroll the
transcript and it does not jump down while the reading is going; the speaker
labels change together with the author; the separator stands between changes
of speaker; during a turn you can see "the turn is going…" at the bottom and
the input is not accepted; `Tab` shows the dump of the exchange and returns
back; a change of the window size does not break the layout; `Ctrl-C` exits
without rubbish on the screen.

- [ ] **Step 2: Check the accusation entirely**

Bring the case to the accusation and fill the four slots with one input each:
the prompt of the slot is visible, the set reaches the end, the resolution is
printed.

- [ ] **Step 3: Write down what was found**

Everything that comes out — as separate tasks. Commit the fixes of the layout
and the labels one by one.

---

## Order and dependencies

Tasks 1 → 2 → 3 → 4 go strictly in order: each one builds on the previous one.
Tasks 5, 6, 7 are independent of each other and of 1–4 (except that 7 uses the
types from 1–2) — they can be done in parallel. Task 8 requires 5, 6, 7 and 4.
Task 9 requires 8. Task 10 — after all of them.
