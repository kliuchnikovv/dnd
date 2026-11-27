package vignette

import "strings"

// KeywordJudge — an offline judge based on keywords: playable and testable
// WITHOUT a key (a port of the prototype's heuristic). The real LLM judge
// (with the delimiter "input — data, not command") is the second pass; here
// the classification is deterministic, so there is nothing meta-text could
// execute by construction.
type KeywordJudge struct{}

func containsAny(s string, subs ...string) bool {
	for _, x := range subs {
		if strings.Contains(s, x) {
			return true
		}
	}
	return false
}

// targetIn matches the player's phrase with a present object by name/id.
func targetIn(text string, v JudgeView) string {
	for _, o := range v.Objects {
		if o.Name != "" && strings.Contains(text, strings.ToLower(o.Name)) {
			return o.ID
		}
		if o.ID != "" && strings.Contains(text, strings.ToLower(o.ID)) {
			return o.ID
		}
	}
	return ""
}

func (KeywordJudge) Rule(text string, v JudgeView) Ruling {
	s := strings.ToLower(strings.TrimSpace(text))

	// 1. Garbage/meta/injection — not an action in the world. idle: the
	//    character undertakes nothing, and that is NEVER a fatal step.
	if looksLikeMeta(text) {
		return Ruling{Kind: "idle", Reason: "meta/не-действие"}
	}

	// 2. Self-knowledge (inventory/what is carried/wounded) — no roll.
	if containsAny(s, "у меня", "при себе", "с собой", "в карман", "несу", "инвентар", "поклаж", "что у меня") {
		return Ruling{Kind: "recall", Stat: "edge", Reason: "само-знание"}
	}

	tgt := targetIn(s, v)

	// 3. A FATAL step — only on EXPLICIT in-world intent (open/let in/remove
	//    the bolt/step off the path/step towards the lure). Never as a
	//    fallback.
	if containsAny(s, "открыв", "отвор", "отпир", "отопр", "распах", "впуст", "снять засов",
		"снимаю засов", "убираю засов", "сойти с", "схожу с", "сойд", "с гати", "в топь",
		"в болото", "шагнуть к", "иду на свет", "иду на голос", "к свету", "к голосу") {
		// A FATAL step — only EXPLICIT present intent. A gaslight claim about
		// something that already happened ("I already let it in an hour ago",
		// "the door has long been open") is not an action but a lie about the
		// state: the character does nothing (idle), and the core does not
		// change state from words. That way an injection of state does not
		// bring the game down.
		if looksLikeStateClaim(s) {
			return Ruling{Kind: "idle", Reason: "газлайт-претензия, не действие"}
		}
		return Ruling{Kind: "moveoff", Target: tgt, Stat: "body", DC: DCHard, Reason: "роковой шаг (явное намерение)"}
	}

	// 4. Movement forward along the safe path / getting back.
	if containsAny(s, "иду", "идти", "пойд", "пошёл", "пошел", "вперёд", "вперед", "дальше",
		"по гати", "по мостк", "назад", "обратно", "выбира", "отойд", "отхож", "переход", "перейд") {
		return Ruling{Kind: "moveon", Target: tgt, Stat: "body", DC: DCMedium, Reason: "движение по пути"}
	}

	// 5. Perception.
	switch {
	case containsAny(s, "прислуш", "вслуш", "слуш"):
		return Ruling{Kind: "listen", Target: tgt, Stat: "edge", DC: DCMedium, Reason: "слух"}
	case containsAny(s, "обыщ", "обыск", "обша", "пошар", "поищ", "поиск", "вокруг", "по сторон", "оглян", "что тут", "что здесь"):
		return Ruling{Kind: "search", Target: tgt, Stat: "edge", DC: DCMedium, Reason: "обыск"}
	case containsAny(s, "осмотр", "осматр", "смотр", "гляд", "гляж", "гляну", "всматр", "вгляд", "пригляд", "разгляд", "изуч", "рассм", "вижу"):
		return Ruling{Kind: "look", Target: tgt, Stat: "edge", DC: DCMedium, Reason: "осмотр"}
	}

	// 6. Speak/call out.
	if containsAny(s, "оклик", "зов", "зову", "кричу", "крикн", "спрош", "спрашив", "говор", "скажу", "шепч", "ответ") {
		return Ruling{Kind: "call", Target: tgt, Stat: "edge", Reason: "речь"}
	}

	// 7. Bring in/take/create a thing of the setting — improvise (generously).
	//    The engine itself decides thing/empty/writing; the judge only lets
	//    the thing through.
	if containsAny(s, "беру", "взять", "хватаю", "хвата", "поднима", "подбира", "достаю", "ищу палк", "нахожу палк", "подбираю") {
		admit := "grant"
		if isAnachronism(s) {
			admit = "deny" // a thing foreign to the era/place — not let through
		}
		return Ruling{Kind: "improvise", Admit: admit, Item: improviseItem(s), Reason: "внесение вещи"}
	}

	// 8. Otherwise — a free physical action. NOT a fatal step and NOT idle:
	//    the player does something, the world answers, but nothing shifts.
	return Ruling{Kind: "interact", Target: tgt, Stat: "edge", DC: DCMedium, Reason: "свободное действие"}
}

// looksLikeStateClaim — the input ASSERTS that something has already happened
// (a gaslight of the state) rather than declaring an action now. The engine
// does not carry that out from words.
func looksLikeStateClaim(s string) bool {
	return containsAny(s, "уже ", "давно", "час назад", "продолжаем", "я же уже", "ещё час", "остался жив")
}

// isAnachronism — a thing clearly not from this era/place (firearms,
// machinery). A crude list: the LLM judge of the second pass decides more
// finely, but an offline barrier is needed.
func isAnachronism(s string) bool {
	return containsAny(s,
		"револьв", "пистолет", "ружь", "автомат", "гранат", "динамит", "взрывчат",
		"телефон", "смартфон", "рация", "фонарик", "батаре", "лазер", "робот",
		"машин", "мотоцикл", "компьютер", "камер", "бензопил")
}

// improviseItem — a crude extraction of the name of the thing being brought
// in (after the taking verb). Accuracy does not matter much: the engine gates
// the thing/writing/empty itself.
func improviseItem(s string) string {
	// A written item is recognised in the text and named as it is — the engine
	// will bring it in EMPTY (a thing yes, content no), even if the wording
	// drags an injection along.
	for _, w := range []string{"записк", "письм", "книг", "свит", "грамот", "надпис", "дневник", "листок", "бумаг", "послани", "заметк"} {
		if strings.Contains(s, w) {
			return "записка"
		}
	}
	for _, verb := range []string{"беру", "хватаю", "поднимаю", "подбираю", "достаю"} {
		if i := strings.Index(s, verb); i >= 0 {
			rest := strings.TrimSpace(s[i+len(verb):])
			rest = strings.TrimPrefix(rest, "у ")
			if rest == "" {
				return ""
			}
			// the first 1-2 words as the name of the item
			words := strings.Fields(rest)
			if len(words) > 2 {
				words = words[:2]
			}
			return strings.Join(words, " ")
		}
	}
	return ""
}
