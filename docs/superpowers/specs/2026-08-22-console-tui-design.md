# Console chat: full-screen mode. Design

Date: 2026-08-22
Module: `github.com/kliuchnikovv/dnd`
Status: agreed in chat, ready for the implementation plan
Predecessors: `2026-08-21-dialogue-actor-master-authority-design.md`

## 1. Why and what changes

The game became a conversation, but the input stayed what it was on the first
day: `bufio.Scanner` over stdin. The cursor does not move along the line, a
typo in a long phrase can only be erased entirely, you cannot repeat the
previous input, and who exactly is speaking the player determines by the dash
at the beginning of the line. A conversation forty turns long is not held that
way.

Three things change, and all three are above the domain:

1. **Input.** A full-screen mode with line editing and input history.
2. **Output.** Lines become events with an author, and therefore a line has a
   speaker's label, and a turn has a separator.
3. **Debugging.** The dump of the exchange with the model moves from stderr to
   its own pane: in full-screen mode stderr wipes the screen.

What the design does NOT change: the core, the rules, the cases, the model
layer. Not a single line below touches `core`, `rules`, `store`, `cases`,
`dice` — the domain boundary stays the same, and the architecture test holds
it.

## 2. Inversion of the loop: `Feed` instead of `Run`

Today the loop belongs to `Session.Run()`: it scans the input and prints. The
full-screen library must own the loop itself, so the session is split in two.

- **`Session.Feed(line string) (done bool)`** — execute ONE input. Everything
  that currently happens inside the body of the loop moves here: `Parse`,
  `dispatch`, `interpret`, `applyIntent`, `speak`, the check of the resolution.
  The logic does not change, its wrapper does.
- **`Session.Run()`** stays and works as before: the same `bufio.Scanner`, in a
  loop calling `Feed`. Scripts, pipes and all existing tests go this way — and
  they go **byte-for-byte the same** as today.
- **TUI** — a second driver of the same `Feed`.

The reproducibility invariant for the pair `(seed, script)` holds precisely
because of this: the path without a terminal does not know the TUI exists and
does not change at all.

### 2.1. The accusation as a state, not a nested loop

`Session.accuse()` today prints a prompt and reads FOUR lines in a row from the
same scanner — a nested input loop inside a turn. With `Feed` this is
impossible: the driver hands over one line at a time and cannot block waiting
for the next one.

The accusation becomes a small automaton on the session: `Feed` fills one slot
and leaves the session in the state "waiting for a token for how". The next
`Feed` fills the next one. The prompt leaves as an event marked `prompt`, and
the full-screen mode shows it as a hint by the input line, and the line-by-line
mode — as today, `«who: a | b\n> »`.

This is not a refactoring for beauty's sake: without it the full-screen mode
would not be able to accept an accusation at all, and the accusation is the
only way to finish a case.

## 3. Output as events

Today the output is bytes in an `io.Writer`, and you can find out "who said
that" only by parsing what was printed. The speaker's label out of text markup
is parsing your own output, that is, the same mistake as reading canon out of
prose.

```go
type EventKind string

const (
    EventScene   EventKind = "scene"   // описание места
    EventProse   EventKind = "prose"   // проза Мастера об исходе
    EventSpeech  EventKind = "speech"  // прямая речь: NPC или игрок
    EventSystem  EventKind = "system"  // справка, факты, часы, состояние
    EventRefusal EventKind = "refusal" // «нельзя: …»
    EventPrompt  EventKind = "prompt"  // игру спросили: слот обвинения, уточнение
    EventNote    EventKind = "note"    // поломка надстройки: «Мастер промолчал»
)

type Event struct {
    Kind    EventKind
    Speaker string // «Берн, стражник» либо «Вы» — только у EventSpeech
    Text    string // ровно то, что печатается сегодня
}

type Sink interface{ Emit(Event) }
```

`Text` carries an ALREADY rendered string or block. That way `TextSink` prints
the event verbatim and stays byte-for-byte compatible with today's output —
the existing `cli` tests are its specification. The full-screen mode draws the
label and the separator by `Kind` and `Speaker`, and shows `Text` as it is.

The reference screens (`help`, `facts`, `state`, `clocks`, `survey`) stay a
single block under `EventSystem`: there is no need to split them into events,
they are read as a whole anyway.

The session stops writing directly to `io.Writer` and writes to `Sink`. The
field `Out` remains the constructor of `TextSink`, so that
`NewSession(g, in, out)` keeps working as before.

## 4. The screen

```
┌─ Гавань · Пристань ──────────────────── ход 3 · $0.06 ─┐
│ Мастер                                                 │
│   Дождь бьёт по доскам, вода стекает к самому краю…    │
│ ─────────────────────────────────────────────────────  │
│ Берн, стражник                                         │
│   — Добрый день. Чем помочь?                           │
│ ─────────────────────────────────────────────────────  │
│ Вы                                                     │
│   есть ли какие-нибудь слухи?                          │
├────────────────────────────────────────────────────────┤
│ ›  что за история с ночной сменой?▌                    │
└─ ↑↓ история · PgUp/PgDn прокрутка · Tab отладка · ^C ──┘
```

Three bands: the header (case, place, turn, spend), the transcript, the input
line with a footer-hint. The separator is put between changes of speaker, and
not after every line: a separator on every line is noise, out of which the
boundaries of a reply cannot be seen.

Keys:

| Key | What it does |
|---|---|
| `←` `→` `Home` `End` `Ctrl-A` `Ctrl-E` `Ctrl-W` `Ctrl-U` | the cursor and line editing |
| `↑` `↓` | input history: previously entered phrases |
| `PgUp` `PgDn` `Ctrl-B` `Ctrl-F` | scrolling the transcript |
| `Tab` | switching to the debug pane and back |
| `Enter` | send the input |
| `Ctrl-C` | exit |

Scrolling and line editing share not a single key: `Ctrl-U` erases the line up
to the cursor and scrolls nothing. The focus is always on the input — there is
no separate "focus in the transcript" mode, because switching to it would have
to be done by hand, and one plays in this window, rather than reading.

The input history is its own ring on the game side: the input field of the
library has none. An empty input does not get into the history, and a repeat
in a row is not duplicated.

## 5. A turn does not freeze the screen

Calls to the models take seconds, and sometimes tens of seconds. Therefore
`Feed` is executed not in the drawing loop, but in a separate goroutine, and
the events arrive at the interface through a channel — the replies appear as
they become ready, and not in a batch at the end. While a turn is going, an
indicator spins at the bottom, and the input is blocked: the core will not
survive two turns at once, and "while nobody has answered — don't ask" is
honest, unlike a queue of phrases whose answers will get mixed up.

`Ctrl-C` during a turn ends the game, not the turn: cancelling an already paid
model call is pointless, and cutting a turn in the middle is a state the game
does not recover from.

## 6. The debug pane

The dump of the exchange with the model is printed to stderr today, and in
full-screen mode it wipes the screen. The gateway writes to `io.Writer`, so the
move is simple: in full-screen mode `-debug-llm` is directed into a ring
buffer in memory, and the pane on `Tab` shows it with its own scrolling. The
content of the dump does not change — it is the same text that flies to stderr
now.

The buffer is a ring and is limited: one session with `-debug-llm` gives
megabytes, and keeping them all in memory for the sake of scrolling is
pointless. The ceiling is by the number of records, and the evicted ones are
counted ("dropped N records"), so that the truncation does not look like a
disappearance.

## 7. Packages and dependencies

A new package `tui/` — above `cli`, like `actor` and `master` above the
domain. `cli` does not know about it and does not import it: the full-screen
mode is optional exactly like the models.

Direct dependencies: `charmbracelet/bubbletea` (the loop and the input),
`charmbracelet/bubbles` (the input field and the scrollable pane),
`charmbracelet/lipgloss` (frames and indents). These are the first direct
dependencies of the project; today's ones in `go.mod` came transitively with
the SDK.

The choice is explained like this. Scrolling with wrapping, wide characters,
resize and redrawing without flicker — exactly that small logic where the
library pays for itself: your own implementation is 400–600 lines, which are
hard to cover with tests and easy to break on the very first emoji. The price
is the inversion of the loop, but it is needed for your own implementation
too.

## 8. The flag and the default mode

The full-screen mode turns on by itself when stdin AND stdout are a terminal,
and does not turn on otherwise. The flag `-plain` forces the line-by-line mode
on a terminal: it is needed for comparing outputs and for those who keep a log.

A non-terminal (pipe, `-script`, tests, CI) never becomes the full-screen
mode: that is exactly the guarantee that reproducibility does not depend on how
the game was launched.

## 9. What is NOT done

The mouse, search over the transcript, themes and palettes, copying to the
clipboard, tabs for several cases, saving the transcript from the interface.
Scrolling, selection and copying is still done by the terminal itself; in
full-screen mode part of that is lost — and that is the price the design
accepts consciously, and not a defect.

## 10. What is checked by tests

- `Feed` executes a turn and returns the sign of the end — the existing REPL
  tests are rewritten on it, and they stay green without changes of meaning.
- `TextSink` prints the events exactly the way they are printed today: the
  `cli` tests are the specification of the format.
- The assembly of events: an NPC's reply comes with the speaker's name, the
  player's speech — with the label "Вы", a refusal comes as `EventRefusal`, and
  not as text with a prefix.
- The accusation as an automaton: four consecutive `Feed`s fill four slots, an
  empty slot ends the set, and does not hang the session.
- The ring of the input history: the order, the absence of empty entries and
  of repeats in a row.
- The ring buffer of debugging: the ceiling, the counter of the evicted.

Not checked by automated tests and looked at with the eyes: the drawing
itself, the behaviour on resize, the flicker. A live run of "Harbour" — the
acceptance test.

## 11. Risks

- **The inversion of the loop touches more than it seems.** 44 print sites in
  `cli` move into events; a mistake in any of them breaks the format that the
  tests check today. That is exactly the safeguard: the tests fail at once.
- **The accusation.** An automaton instead of a nested loop — the only place
  where the logic changes, and not the wrapper. It requires its own tests
  before the move.
- **The first direct dependencies.** The build stops being purely standard.
  Mitigation: the TUI is optional, and without it the game works entirely.
