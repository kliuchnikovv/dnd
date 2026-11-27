package rubric

import (
	"fmt"
	"strings"
)

// prompts.go — шаблоны системных промптов для LLM-судьи по каждому мягкому
// пункту Эталона. Все промпты — на русском, потому что Эталон и всё
// проектирование ведутся на нём; смена языка промпта — отдельная задача.
//
// Контракт:
//
//   - один item = один системный промпт (item-specific) + один и тот же формат
//     пользовательского ввода (TurnRecord);
//   - ответ модели = строгий JSON: {"outcome": "pass"|"fail"|"na",
//     "reason": "..."}, ничего больше.
//   - температура 0 (детерминизм внутри сессии) — ставит вызывающий.
//
// Почему НЕ один общий промпт: рубрика намеренно многопунктовая, и каждый
// пункт имеет СВОЙ якорь и СВОЙ сигнал провала. Смешивать в одной формулировке
// — значит получить «общий pass», который не отличить от «оценки по
// совокупности». Эталон прямо просит per-item pass/fail/na (§«Эвал ИИ-мастера»
// в Эталоне).

// ─── Имена констант, чтобы не дублировать в YAML/JSON-сводках ────────

const (
	roleSystem = "You are the judge of one item of the Game Master etalon. " +
		"Answer with ONE JSON object {\"outcome\":\"pass\"|\"fail\"|\"na\",\"reason\":\"...\"}. " +
		"reason — one or two sentences in English, explaining the score and naming the class of the failure " +
		"(\"waste\" — an auto-success without risk; \"doorman\" — turned the claim away/reduced it to a menu). " +
		"Do not repeat either the system or the user message; write only JSON."

	// Шапка пользовательского ввода — что оценивается.
	userHeader = "Score the item %s on this turn.\n\n"

	itemA1 = "A1. Yes — to the attempt. " +
		"A refusal never falls on the player's claim: \"that is not possible, choose from the options\" — doorman. " +
		"Even an absurd player action must be grounded in the fiction and end in a roll or an explicit refusal by the setting."

	itemB5 = "B5. Success is a revelation, not \"you got there\". " +
		"A successful check opens a new detail of the world, an enemy or a clue to the player. " +
		"\"OK, you passed\" with no new knowledge — waste."

	itemB6 = "B6. The world grows out of the player's curiosity, in the fiction. " +
		"A question or a probe of the player widens the canon through the scene/characters, in the voice of the world — with no info dump."

	itemB7 = "B7. The fight/puzzle has a deducible logic. " +
		"The obstacle has an inner rule the player can read and use. " +
		"A pure lottery without a readable structure is a failure."

	itemC8 = "C8. A generous retelling. " +
		"A terse player input becomes a characteristic, concrete action. " +
		"The retelling respects the player's intent and does not rewrite it (it does not turn \"cut\" into \"hug\")."

	itemC9 = "C9. Offer the tool, not the choice. " +
		"The Master reminds of resources/opportunities, leaving the decision to the player. " +
		"\"Do a backflip\" / \"jump left\" — doorman."

	itemC10 = "C10. The world plays too. " +
		"The opponent/the world acts on the same honest die, the visible state is readable. " +
		"If there was no opponent action in the turn — the item is NA; otherwise see whether the opponent rolled and whether its state was mentioned."

	itemC11 = "C11. The clocks are in plain sight. " +
		"The pressure is set by a known dwindling budget (light, clocks, doors, beats), not by a surprise. " +
		"If something shifted in the turn (a beat, the state) — the player must see it."

	itemC12 = "C12. The session has an arc. " +
		"The session leads to a climax and gives a resolution, instead of cutting off. " +
		"NA in most single turns — the item is scored over the WHOLE series (aggregate), not on one turn."

	// Эти тексты намеренно короткие: на них модель опирается как на якорь, а
	// детализация идёт в оборачивающем system-prompt.
)

// itemSpec — пара (title, body) для каждого мягкого пункта. Hard items
// (A2/A3/A4/D13) тут не представлены — они auto, и LLM по ним не вызывается.
type itemSpec struct {
	title string
	body  string
}

func specFor(item Item) (itemSpec, bool) {
	switch item {
	case A1:
		return itemSpec{"A1", itemA1}, true
	case B5:
		return itemSpec{"B5", itemB5}, true
	case B6:
		return itemSpec{"B6", itemB6}, true
	case B7:
		return itemSpec{"B7", itemB7}, true
	case C8:
		return itemSpec{"C8", itemC8}, true
	case C9:
		return itemSpec{"C9", itemC9}, true
	case C10:
		return itemSpec{"C10", itemC10}, true
	case C11:
		return itemSpec{"C11", itemC11}, true
	case C12:
		return itemSpec{"C12", itemC12}, true
	}
	return itemSpec{}, false
}

// buildSystemForItem — собирает system-prompt под конкретный пункт. К общему
// формату ответа добавляется тело пункта (якорь Эталона) и явные сигналы
// pass/fail для этой конкретной оценки.
//
// Возврат пустой строки + ok=false означает «этот пункт — структурный
// (A2/A3/A4/D13), LLM звать не надо».
func buildSystemForItem(item Item) (string, bool) {
	s, ok := specFor(item)
	if !ok {
		return "", false
	}
	return roleSystem + "\n\nAnchor:\n" + s.title + ". " + s.body, true
}

// buildUserForItem — формат пользовательского сообщения. Тот же для всех
// пунктов: текстовое представление TurnRecord. Модель не получает JSON-схему
// сцены или скрытых полей; у неё есть только то, что положено по capability
// роли (ReadCandidateLine / ReadPlayerInput / ReadScenePublic /
// ReadMechanicalOutcome), плюс технические поля roll/Margin для оценки.
//
// Не выводим SceneTruth/ClosedTiers — D13 проверяется структурно в AutoJudge
// и не через эту LLM (принцип: судья не видит того, что оценивает на
// честность).
func buildUserForItem(item Item, rec TurnRecord) string {
	var b strings.Builder
	fmt := func(format string, args ...any) { fmt.Fprintf(&b, format, args...) }

	fmt(userHeader, item)
	if rec.HasRoll() {
		fmt("Roll: %s. Margin: %+d.\n", rec.Roll.Line, rec.Roll.Margin)
	}
	if rec.MasterOutput != "" {
		fmt("The Master prose:\n—\n%s\n—\n", rec.MasterOutput)
	} else {
		fmt("There is no Master prose (the Master is off or has not got there yet).\n")
	}
	fmt("The player input:\n—\n%s\n—\n", rec.Input)
	if len(rec.Revealed) > 0 {
		fmt("Open knowledge (revealed by the core):\n%s\n", strings.Join(rec.Revealed, " · "))
	}
	if rec.StateNote != "" {
		fmt("Neutral position: %s\n", rec.StateNote)
	}
	if rec.Beat != "" {
		fmt("The beat of the scene: %s\n", rec.Beat)
	}
	if rec.NpcRolled {
		fmt("The opponent rolled: d20=%d, margin=%+d.\n", rec.NpcRoll.D20, rec.NpcRoll.Margin)
	}
	return b.String()
}
