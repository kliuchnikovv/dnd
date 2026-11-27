package threshold

import "github.com/kliuchnikovv/dnd/core"

// Difficulty — a closed set of three steps. More steps are not needed:
// the threshold sets the CLASS of the task, while the situational term does
// the fine tuning of the position.
const (
	DifficultyEasy   = "easy"
	DifficultyNormal = "normal"
	DifficultyHard   = "hard"
)

// DifficultyFor assigns a difficulty to an action. The function is pure: the
// same position always gives the same threshold.
//
// It exists for the unrolled action. It used to have a single threshold —
// "Normal" — and the position entered the roll only as a term: a strike at
// a target's open flank and the same attempt against a resisting opponent
// got one and the same base difficulty. A live Game Master closed that hole
// by eye, that is, by moving the roll expectation in prose — exactly what
// ADR-0001 forbids.
//
// The intent is in the signature, but NOT ONE of its fields takes part here,
// and that is not an unfinished job but the rule itself: however the action
// is phrased and whatever class the parser proposes from free text, the
// position decides the threshold. A hint of shape above the die has no
// authority — otherwise free-form input would become a way to bargain over
// the difficulty.
func DifficultyFor(_ core.Intent, view core.SceneView) string {
	// The author's gate is stronger than the formula. The case author knows
	// their business better than a closed list of signals, and this is the
	// divergence preserved from M1a, not a temporary crutch.
	if view.GateThreshold != "" {
		return view.GateThreshold
	}

	// Среда порог НЕ двигает, хотя дизайн допускал и такую ступень. Она уже
	// оплачена ситуативным слагаемым (-2 за adverse-тег), и вторая цена за тот
	// же факт дала бы -6 — те самые две ступени, которые здесь запрещены,
	// только размазанные по двум механизмам. Измерение это подтвердило:
	// adverse-теги стоят в половине узлов дела, и ступень от них срабатывала в
	// 50.9% несудимых бросков — по инвариану 5 дизайна это неверно назначенный
	// порог, а не суждение о позиции. Кроме того, среда — свойство МЕСТА, а эта
	// функция судит позицию цели.
	harder := view.Opposed
	easier := view.Exposed

	// Ступень ровно одна и никогда больше: две вниз сделали бы попадание
	// автоматическим, две вверх — невозможным. Встречные сигналы (связанный, но
	// злой противник) друг друга гасят: ни один не отбрасывается молча, просто
	// ступени нет.
	switch {
	case harder == easier:
		return DifficultyNormal
	case harder:
		return DifficultyHard
	default:
		return DifficultyEasy
	}
}
