package actor

import (
	"strings"

	"github.com/kliuchnikovv/dnd/llm"
	"github.com/kliuchnikovv/dnd/naming"
)

// Act — what a player did with their line. Classified by CODE, not by model:
// "instruction to respond to what was said" produced a bias twice — first the
// character blurted out known facts unprompted, then stopped sharing when
// directly invited. The mapping "player line → appropriate move" must be verifiable.
type Act string

const (
	ActGreeting Act = "greeting" // greeted
	ActProbe    Act = "probe"    // open question: what's new, what's going on
	ActPress    Act = "press"    // pressing: why, what does that have to do with it, explain
	ActAsk      Act = "ask"      // asking about something specific
	ActThanks   Act = "thanks"   // thanking
	ActThreat   Act = "threat"   // threatening
	ActFarewell Act = "farewell" // saying goodbye
	ActOther    Act = "other"    // anything else
)

// Keywords by act. The list is open and intentionally incomplete — this is a
// heuristic, not a language parser. A miss gives ActOther, which allows all moves.
var actWords = []struct {
	act   Act
	words []string
}{
	{ActProbe, []string{"слышно", "нового", "новости", "слухи", "слухов", "происходит",
		"видел", "видели", "заметил", "рассказать", "расскажи", "интересного",
		"heard", "news", "rumour", "rumor", "anything", "happening"}},
	{ActPress, []string{"почему", "зачем", "объясни", "поясни",
		"при чем", "при чём", "причем", "причём", "как так", "в смысле",
		"why", "explain", "meaning"}},
	{ActGreeting, []string{"привет", "здравствуй", "здравствуйте", "поздороваться",
		"добрый", "доброго", "здорово", "hello", "good day", "greet"}},
	{ActThanks, []string{"спасибо", "благодарю", "признателен", "thanks", "thank you"}},
	{ActThreat, []string{"пожалеешь", "арестую", "заставлю", "хуже будет", "угрожаю",
		"arrest", "or else"}},
	{ActFarewell, []string{"прощай", "до свидания", "пока", "всего доброго",
		"до встречи", "бывай", "увидимся", "счастливо", "откланяюсь",
		"goodbye", "farewell", "see you"}},
}

// Classify determines the act from the player's line. A question mark without
// keywords counts as a specific question: the player asked about something, even
// if it's unclear what exactly.
func Classify(text string) Act {
	lower := strings.ToLower(strings.TrimSpace(text))
	if lower == "" {
		return ActOther
	}
	for _, group := range actWords {
		for _, w := range group.words {
			if containsWord(lower, w) {
				return group.act
			}
		}
	}
	if strings.Contains(lower, "?") {
		return ActAsk
	}
	return ActOther
}

// containsWord looks for a word accounting for inflection, not as a substring:
// "видел" must not match "видельщик", but "слухов" must match "слухи".
func containsWord(lowerText, word string) bool {
	if strings.Contains(word, " ") {
		return strings.Contains(lowerText, word)
	}
	return naming.Mentions(lowerText, word)
}

// movesFor — moves available for this act and this material.
//
// Constraining the set is the mechanism: when the player directly invites
// sharing, small talk about the weather simply doesn't exist in the grammar,
// making "stay silent about three known things" impossible rather than a choice.
func movesFor(act Act, sit Situation) []string {
	hasNotes := len(sit.Talks) > 0
	hasFacts := len(sit.Known) > 0
	hasThreads := len(sit.Threads) > 0
	hasWants := len(sit.Wants) > 0

	var allowed []Move
	switch act {
	case ActProbe:
		// Open question is an invitation. If there's something to share,
		// staying silent is not an option.
		if hasNotes {
			allowed = []Move{MoveVolunteer, MoveHint}
			if hasThreads {
				allowed = append(allowed, MoveRaiseThread)
			}
			break
		}
		allowed = []Move{MoveHint, MoveDeflect, MoveObserve, MoveAskBack}
	case ActGreeting:
		allowed = []Move{MoveSmalltalk, MoveObserve, MoveAskBack}
		if hasThreads {
			allowed = append(allowed, MoveRaiseThread)
		}
	case ActPress:
		allowed = []Move{MoveDeflect, MoveAskBack, MoveRefuse, MoveHint}
		if hasNotes {
			allowed = append(allowed, MoveVolunteer)
		}
	case ActThanks:
		allowed = []Move{MoveSmalltalk, MoveAskBack, MoveObserve}
	case ActThreat:
		allowed = []Move{MoveRefuse, MoveDeflect, MoveAskBack}
	case ActFarewell:
		allowed = []Move{MoveSmalltalk, MoveObserve}
		if hasThreads {
			allowed = append(allowed, MoveRaiseThread)
		}
	default:
		allowed = []Move{MoveDeflect, MoveAskBack, MoveObserve, MoveSmalltalk, MoveHint}
		if hasNotes {
			allowed = append(allowed, MoveVolunteer)
		}
	}

	// A character may ask for something in contexts where the conversation
	// is not under pressure: asking during a threat or a direct demand for
	// explanation would sound like flattery, not a genuine desire.
	if hasWants {
		switch act {
		case ActGreeting, ActThanks, ActFarewell, ActProbe, ActOther:
			allowed = append(allowed, MoveRaiseWant)
		}
	}
	if hasFacts {
		allowed = append(allowed, MoveConfirmKnown)
	}
	out := make([]string, 0, len(allowed))
	seen := map[Move]bool{}
	for _, m := range allowed {
		if !seen[m] {
			seen[m] = true
			out = append(out, string(m))
		}
	}
	return out
}

// actHint — how to explain the act to the model. Classification is done by
// code, but the model needs to understand what it is responding to.
func actHint(act Act) string {
	switch act {
	case ActProbe:
		return "an open question: the player invites you to tell what is happening"
	case ActGreeting:
		return "a greeting: answer with a greeting, not with a summary"
	case ActPress:
		return "pressing and demanding an explanation"
	case ActAsk:
		return "asking about something specific"
	case ActThanks:
		return "thanking"
	case ActThreat:
		return "threatening"
	case ActFarewell:
		return "saying goodbye"
	default:
		return "saying something that does not call for a direct answer"
	}
}

// tierFor selects the model tier by act, not by role. Greetings, thanks,
// and farewells don't change the world: paying for them as if they do is a
// direct budget leak on lines that are off-topic.
//
// The tier is known BEFORE the call because the act is determined by code.
// Choosing it after receiving the line would be too late.
func tierFor(act Act) llm.Tier {
	switch act {
	case ActGreeting, ActThanks, ActFarewell:
		return llm.TierCheap
	default:
		return llm.TierMain
	}
}

// maxTokensFor — output ceiling. Social lines have a shorter ceiling: a long
// response to "hello" almost always means the character started telling things
// nobody asked about.
//
// NOT computed from line length. A model with reasoning spends output tokens
// before it reaches the text, and a "one or two phrases" ceiling truncates the
// answer to an empty string: a live run produced exactly 200 tokens and said
// nothing. The savings here are illusory — a truncated answer is fully billed
// and discarded.
func maxTokensFor(act Act) int {
	if tierFor(act) == llm.TierCheap {
		return 300
	}
	return 800
}
