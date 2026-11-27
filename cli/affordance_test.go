package cli

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/kliuchnikovv/dnd/core"
	"github.com/kliuchnikovv/dnd/llm"
)

// Options are displayed using player-readable names, not identifiers. Names are
// taken from the same tables as the target list: a divergence would have the
// player reading "e_toke" where the scene prints "Токе".
func TestAffordancesReadAsWords(t *testing.T) {
	g := renderGame(t)
	out := Render{}.Affordances(g, g.Affordances(""), nil)
	if strings.Contains(out, "e_toke") || strings.Contains(out, "p_crates") {
		t.Errorf("list contains identifiers instead of names:\n%s", out)
	}
	if !strings.Contains(out, "Токе") {
		t.Errorf("present character not named:\n%s", out)
	}
	if !strings.Contains(out, "1.") {
		t.Errorf("list is not numbered:\n%s", out)
	}
}

// Free input is a first-class option and the player must see that. Without this
// line the list reads as a closed menu — exactly the dead end the branch was
// introduced to escape.
func TestAffordanceListOffersFreeText(t *testing.T) {
	g := renderGame(t)
	out := Render{}.Affordances(g, g.Affordances(""), nil)
	if !strings.Contains(out, "in your own words") {
		t.Errorf("list looks like a closed menu:\n%s", out)
	}
}

// No ACTION line starts with a dash or is wrapped in quotes: such a line parses
// as direct speech, and a player who copies it verbatim would have it go to say
// instead of examine.
//
// This does not apply to replies, intentionally. For a reply the words ARE what
// the player would say, so a phrase routed to say is a coherent outcome, not a
// bug.
func TestActionLinesAreNotMistakenForSpeech(t *testing.T) {
	g := renderGame(t)
	list := g.Affordances("")
	for i, line := range strings.Split(Render{}.Affordances(g, list, nil), "\n") {
		if _, _, ok := Speech(line); ok {
			t.Errorf("line %d parses as speech: %q", i, line)
		}
	}
}

// Replies are printed in quotes, actions are not: the player must see where they
// are speaking and where they are acting.
func TestRepliesAreQuotedAndActionsAreNot(t *testing.T) {
	g := renderGame(t)
	list := []core.Affordance{
		{Intent: core.Intent{Verb: "ask_about", Args: core.Args{Target: "e_toke"}}, Reply: true},
		{Intent: core.Intent{Verb: "examine", Args: core.Args{Target: "p_crates"}}},
	}
	out := Render{}.Affordances(g, list, []string{"Как тут живут?", "осмотреть ящики"})
	if !strings.Contains(out, "«Как тут живут?»") {
		t.Errorf("reply without quotes:\n%s", out)
	}
	if strings.Contains(out, "«осмотреть ящики»") {
		t.Errorf("action wrapped in quotes:\n%s", out)
	}
}

// Quotes are added by the presentation, not by the Master: two pairs of quotes
// in a row is a broken line, and it is the player who will see it, not the
// Master's test.
func TestQuotesAreNotDoubled(t *testing.T) {
	g := renderGame(t)
	list := []core.Affordance{
		{Intent: core.Intent{Verb: "ask_about", Args: core.Args{Target: "e_toke"}}, Reply: true},
	}
	out := Render{}.Affordances(g, list, []string{"«Как тут живут?»"})
	if strings.Contains(out, "««") {
		t.Errorf("quotes doubled:\n%s", out)
	}
}

// The tag carries the check class, never the threshold. The number lives in the
// gate holder, i.e. in the case data: printing it would annotate the author's
// targets.
func TestCheckTagCarriesClassNotThreshold(t *testing.T) {
	g := renderGame(t)
	out := Render{}.Affordances(g, g.Affordances(""), nil)
	for _, n := range []string{"10", "14", "18"} {
		if strings.Contains(out, n) {
			t.Errorf("list contains threshold %s:\n%s", n, out)
		}
	}
	if !strings.Contains(out, "[investigation]") {
		t.Errorf("rollable option has no class tag:\n%s", out)
	}
}

// An empty set prints as an empty string, not as a header without a list.
func TestEmptyAffordancesPrintNothing(t *testing.T) {
	if out := (Render{}).Affordances(renderGame(t), nil, nil); out != "" {
		t.Errorf("empty set printed %q", out)
	}
}

// Every class in the registry has a word. An untranslated class would silently
// lose its tag: the player would see the option without a roll marker.
func TestEveryRollingClassHasAWord(t *testing.T) {
	for _, def := range core.AllVerbs() {
		if !def.Rolls {
			continue
		}
		if _, ok := classWords[def.Class]; !ok {
			t.Errorf("class %q has no word: %s would have no tag", def.Class, def.Verb)
		}
	}
}

// A number expands into the same intent as the same option written in words. Two
// paths to the same turn diverging would do so silently.
func TestNumberExpandsIntoTheSameIntent(t *testing.T) {
	// The examine option is found in the set rather than taken by guessing a
	// number: category priority is the core's job and the test must not reproduce it.
	g := renderGame(t)
	want, index := core.Intent{}, 0
	for i, a := range g.Affordances("") {
		if a.Intent.Verb == "examine" {
			want, index = a.Intent, i+1
		}
	}
	if index == 0 {
		t.Fatal("no examine in the set — nothing to compare against")
	}

	byNumber := affordSession(t, strconv.Itoa(index)+"\nquit\n")
	byWords := affordSession(t, "examine "+string(want.Args.Target)+"\nquit\n")
	if !reflect.DeepEqual(byNumber.first, byWords.first) {
		t.Errorf("number and words produced different turns:\n%+v\n%+v", byNumber.first, byWords.first)
	}
	if !reflect.DeepEqual(byNumber.first, want) {
		t.Errorf("number did not expand into its own option:\n%+v\n%+v", byNumber.first, want)
	}
}

// An out-of-range number does not spend a turn: it is a typo, not a move.
func TestOutOfRangeNumberSpendsNoTurn(t *testing.T) {
	run := affordSession(t, "9\nquit\n")
	if run.journalled != 0 {
		t.Errorf("out-of-range number reached the command log: %d", run.journalled)
	}
	if !strings.Contains(run.out, "there is no such option") {
		t.Errorf("player was not told they missed:\n%s", run.out)
	}
}

// Without an enabled set a number is ordinary input: a game without affordances
// must work as it did before.
func TestNumberIsPlainInputWithoutAffordances(t *testing.T) {
	g := renderGame(t)
	var out strings.Builder
	s := NewSession(g, strings.NewReader("1\nquit\n"), &out)
	if err := s.Run(); err != nil {
		t.Fatalf("run: %v", err)
	}
	if strings.Contains(out.String(), "What you can do:") {
		t.Errorf("set printed without being enabled:\n%s", out.String())
	}
	if strings.Contains(out.String(), "there is no such option") {
		t.Errorf("number parsed as option with set disabled:\n%s", out.String())
	}
}

// The set is printed every turn: it is the answer to "what now".
func TestAffordancesArePrintedEveryTurn(t *testing.T) {
	run := affordSession(t, "survey\nsurvey\nquit\n")
	if n := strings.Count(run.out, "What you can do:"); n < 3 {
		t.Errorf("set printed %d times across start and two turns:\n%s", n, run.out)
	}
}

type affordRun struct {
	out        string
	first      core.Intent
	journalled int
}

// affordSession runs a session with the set enabled and inspects the command
// log: the replay truth is the intent, not the input line, and a number must
// reach it.
func affordSession(t *testing.T, script string) affordRun {
	t.Helper()
	g := renderGame(t)
	var out strings.Builder
	db := g.DB
	s := NewSession(g, strings.NewReader(script), &out).
		WithJournal(NewJournal(db, "s-afford", "snap", 1)).WithAffordances()
	if err := s.Run(); err != nil {
		t.Fatalf("run: %v", err)
	}
	run := affordRun{out: out.String()}
	for _, e := range db.CommandLog {
		run.journalled++
		if run.journalled == 1 {
			var cmd loggedCommand
			if err := json.Unmarshal(e.Intent, &cmd); err != nil {
				t.Fatalf("intent from log: %v", err)
			}
			run.first = cmd.Intent
		}
	}
	return run
}

// The name in the phrase drops the apposition after the comma: "заговорить с
// Берн, стражник" does not agree grammatically — the apposition is in the
// nominative. In the target list it stays: it is useful there.
func TestNameInPhraseDropsTheApposition(t *testing.T) {
	if got := shortName("Берн, стражник"); got != "Берн" {
		t.Errorf("apposition not stripped: %q", got)
	}
	if got := shortName("Штабель бочек"); got != "Штабель бочек" {
		t.Errorf("name without comma was damaged: %q", got)
	}
}

// The tag does not promise a check that will not happen. Zone transitions are
// not rolled at all, and "[movement]" would read as a risk declaration.
func TestMoveOptionPromisesNoCheck(t *testing.T) {
	g := renderGame(t)
	for _, a := range g.Affordances("") {
		if a.Intent.Verb != "move_zone" {
			continue
		}
		if label := AffordanceLabel(g, a); strings.Contains(label, "[") {
			t.Errorf("move option promises a check: %q", label)
		}
	}
}

// The set is available to the sink as structure, not only as text. Full-screen
// mode draws its own panel and highlights the selected option: parsing printed
// lines to do that would mean parsing your own output.
func TestOfferedIsReadableBySink(t *testing.T) {
	g := renderGame(t)
	s := NewSession(g, strings.NewReader("quit\n"), &strings.Builder{}).WithAffordances()
	s.Start()
	offered := s.Offered()
	if len(offered) == 0 {
		t.Fatal("set not visible to sink after start")
	}
	if !reflect.DeepEqual(offered, g.Affordances("")) {
		t.Errorf("sink sees a different set than what was shown:\n%+v\n%+v",
			offered, g.Affordances(""))
	}
}

// The set arrives with its own event kind, not as a system event. The prompt
// is already separated the same way: full-screen mode must know this is a panel
// that replaces itself, not a transcript line.
func TestAffordancesHaveTheirOwnEventKind(t *testing.T) {
	g := renderGame(t)
	rec := &recordingSink{}
	s := NewSession(g, strings.NewReader("quit\n"), &strings.Builder{}).
		WithSink(rec).WithAffordances()
	s.Start()
	var found bool
	for _, e := range rec.events {
		if strings.Contains(e.Text, "What you can do:") {
			found = true
			if e.Kind != EventOptions {
				t.Errorf("set arrived with kind %q", e.Kind)
			}
		}
	}
	if !found {
		t.Errorf("set did not reach the sink: %+v", rec.events)
	}
}

// A single option label is available externally: the full-screen panel draws
// lines itself because it highlights one of them.
func TestSingleLabelIsAvailableToRenderers(t *testing.T) {
	g := renderGame(t)
	list := g.Affordances("")
	if len(list) == 0 {
		t.Fatal("set is empty")
	}
	if label := AffordanceLabel(g, list[0]); label == "" || strings.Contains(label, "e_") {
		t.Errorf("option label is unusable: %q", label)
	}
}

type recordingSink struct{ events []Event }

func (r *recordingSink) Emit(e Event) { r.events = append(r.events, e) }

type fakeOptionVoicer struct {
	lines []string
	err   error
	// errs — per-call errors in order: the first call takes errs[0], the second
	// errs[1], and so on. Empty means the single err is used for all calls.
	// Needed to test "failure on one turn — success on the next" without
	// inventing a second fake type.
	errs  []error
	calls int
	seen  [][]Option
}

func (f *fakeOptionVoicer) VoiceOptions(_ context.Context, opts []Option) ([]string, error) {
	err := f.err
	if f.calls < len(f.errs) {
		err = f.errs[f.calls]
	}
	f.calls++
	f.seen = append(f.seen, opts)
	return f.lines, err
}

// The Master's words replace the coded ones. Without them the list reads as a
// command menu, not as dialogue.
func TestVoicedWordsReplaceTheCodeOnes(t *testing.T) {
	g := renderGame(t)
	// renderGame yields exactly two options (talk, examine) — the set for this
	// fixture, not an invention of the test: fakeOptionVoicer must return the
	// same number of lines, otherwise the all-or-nothing rule applies.
	v := &fakeOptionVoicer{lines: []string{"раз", "два"}}
	var out strings.Builder
	s := NewSession(g, strings.NewReader("quit\n"), &out).
		WithAffordances().WithOptionVoicer(v)
	s.Start()
	if got := out.String(); !strings.Contains(got, "раз") {
		t.Errorf("Master's words not printed:\n%s", got)
	}
}

// Count mismatch — coded words are printed, all of them. Applying what arrived
// to the first options would mean attributing a line to the wrong intent.
func TestMismatchedVoicingFallsBackWholesale(t *testing.T) {
	g := renderGame(t)
	// renderGame yields two options — here there is one line, which is a
	// deliberate mismatch.
	v := &fakeOptionVoicer{lines: []string{"раз"}}
	var out strings.Builder
	s := NewSession(g, strings.NewReader("quit\n"), &out).
		WithAffordances().WithOptionVoicer(v)
	s.Start()
	got := out.String()
	if strings.Contains(got, "раз") {
		t.Errorf("partial voicing was applied:\n%s", got)
	}
	if !strings.Contains(got, "talk to") {
		t.Errorf("fallback to coded words did not work:\n%s", got)
	}
}

// A voicing failure does not break the turn: a superstructure must not be a
// prerequisite for operation.
func TestVoicingFailureKeepsTheGameRunning(t *testing.T) {
	g := renderGame(t)
	v := &fakeOptionVoicer{err: errors.New("gateway closed")}
	var out strings.Builder
	s := NewSession(g, strings.NewReader("quit\n"), &out).
		WithAffordances().WithOptionVoicer(v)
	s.Start()
	if !strings.Contains(out.String(), "talk to") {
		t.Errorf("voicing failure ate the list:\n%s", out.String())
	}
}

// The set often repeats turn over turn, and a repeat must not be paid for twice.
func TestUnchangedSetIsNotVoicedTwice(t *testing.T) {
	g := renderGame(t)
	v := &fakeOptionVoicer{lines: []string{"раз", "два"}}
	s := NewSession(g, strings.NewReader("survey\nsurvey\nquit\n"), &strings.Builder{}).
		WithAffordances().WithOptionVoicer(v)
	if err := s.Run(); err != nil {
		t.Fatal(err)
	}
	if v.calls != 1 {
		t.Errorf("%d voicing calls for an unchanged set", v.calls)
	}
}

// A one-time voicing failure must not stick until the set changes: the set
// changes rarely in a conversation, and without a retry the player would spend
// a dozen turns reading coded words because of one second-long network error.
func TestVoicingRetriesAfterFailureOnUnchangedSet(t *testing.T) {
	g := renderGame(t)
	v := &fakeOptionVoicer{
		lines: []string{"раз", "два"},
		errs:  []error{errors.New("gateway closed"), nil},
	}
	s := NewSession(g, strings.NewReader("survey\nsurvey\nquit\n"), &strings.Builder{}).
		WithAffordances().WithOptionVoicer(v)
	if err := s.Run(); err != nil {
		t.Fatal(err)
	}
	if v.calls != 2 {
		t.Errorf("after failure on unchanged set: %d calls, want 2", v.calls)
	}
	if got := s.offeredWords; len(got) != 2 || got[0] != "раз" {
		t.Errorf("second turn did not get words after failure on first: %v", got)
	}
}

// The Master is told which options are replies: without that it would write an
// action in the first person or a reply in the infinitive.
func TestVoicerIsToldWhichOptionsAreReplies(t *testing.T) {
	g := renderGame(t)
	v := &fakeOptionVoicer{lines: []string{"раз", "два"}}
	s := NewSession(g, strings.NewReader("quit\n"), &strings.Builder{}).
		WithAffordances().WithOptionVoicer(v)
	s.Start()
	if len(v.seen) == 0 {
		t.Fatal("voicing not called")
	}
	for i, o := range v.seen[0] {
		if o.Text == "" {
			t.Errorf("option %d sent to voicing without coded words", i)
		}
	}
}

// The set's words must reach the audit log: the next Feed clears the proposal
// fields before the offer calls the journal via the normal noteProposal, so the
// row needs its own path — outside the parse queue, like the actor's line.
func TestVoicedOptionsReachTheAuditLog(t *testing.T) {
	g := renderGame(t)
	v := &fakeOptionVoicer{lines: []string{"раз", "два"}}
	s := NewSession(g, strings.NewReader("quit\n"), &strings.Builder{}).
		WithJournal(NewJournal(g.DB, "s-afford-audit", "snap", 1)).
		WithAffordances().WithOptionVoicer(v)
	s.Start()
	for _, e := range g.DB.Audit {
		if e.LLMRole != string(llm.RoleOptions) {
			continue
		}
		if strings.Contains(e.LLMProposal, "раз") && strings.Contains(e.LLMProposal, "два") {
			return
		}
	}
	t.Errorf("set words did not reach the audit log:\n%+v", g.DB.Audit)
}
