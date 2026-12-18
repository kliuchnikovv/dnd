// Package master даёт игре Мастера — единственную власть над миром.
//
// Две работы, и обе про мир, а не про дело:
//
//  1. Нарратор. Описывает сцену и исход прозой. Авторская затравка не
//     заменяется, а служит рамкой: Мастер её оживляет, не противореча.
//     Механические строки (бросок, «узнали», цена) остаются как есть — они
//     печатаются кодом и Мастеру не принадлежат.
//
//  2. Голос отказа. Мир не принял того, что попробовал игрок, — Мастер
//     говорит об этом языком мира. Решение он не принимает и не оспаривает:
//     текст отказа приходит из ядра, ему передаётся только он и сцена.
//
//  3. Власть над каноном. Персонаж, у которого спросили о том, чего у него
//     нет, не выдумывает, а запрашивает. Отвечает Мастер: решает
//     ambient-деталь и помечает её каноном, чтобы второй вопрос вернул то же,
//     а не новую выдумку.
//
// Границы дела Мастер не переступает: имя, улика, событие вокруг преступления
// и число — территория автора дела, а не импровизации. Containment живёт
// здесь, на ОДНОЙ границе, а не размазан по каждой реплике персонажа.
//
// Пакет лежит над доменом и необязателен: без него игра работает как раньше,
// авторской прозой.
package master

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/kliuchnikovv/dnd/guard"
	"github.com/kliuchnikovv/dnd/llm"
	"github.com/kliuchnikovv/dnd/scope"
	"github.com/kliuchnikovv/dnd/store"
)

// Grant — ambient-деталь, которую Мастер решил в ответ на запрос.
type Grant struct {
	// Topic — о чём деталь. Ключ канона: по нему второй вопрос узнаётся.
	Topic string `json:"topic"`
	// Answer — что в мире на этот счёт есть.
	Answer string `json:"answer"`
	// Canon — устойчивая деталь мира, которую надо запомнить. Мимолётное
	// (настроение, кто сейчас прошёл мимо) каноном не становится.
	Canon bool `json:"canon"`
	// Shared — деталь значима для ОБЩЕГО мира: она касается других партий и
	// должна стать событием мира, а не только каноном этой сессии.
	//
	// Отдельный флаг, а не следствие Canon: канон живёт в сессии, а событие
	// мира — в общем слое, и у них разные адресаты. Деталь может быть
	// устойчивой и при этом частной.
	Shared bool `json:"shared"`
}

// World — мир, в котором Мастер решает. Setting — авторская сеттинг-библия
// дела, Scene — что видно сейчас. Мир задаёт дело, а не промпт: посёлок,
// вписанный в промпт константой, был бы вторым местом правды о мире.
//
// Speaker — карточка отвечающего NPC, читается только под KindReply. Живёт
// здесь, а не отдельным аргументом, чтобы не разгонять сигнатуру Narrate до
// девяти позиционных полей; для остальных видов прозы поле nil и молчит.
type World struct {
	Setting      string
	Scene        []string
	Speaker      *Speaker
	PlayerAction string
	History      []string
}

// render — сцена, сеттинг и недавний контекст хода, если роль их читает.
//
// Скоупы берутся из реестра: роль, которой не полагается сеттинг или ввод игрока,
// не получает их. Раньше это было дисциплиной — «сеттинг читают Мастер и
// актёр», записанной в комментарии, а не в коде.
func (w World) render(b *strings.Builder, role llm.Role) {
	if scope.Has(role, llm.ReadAuthoredFlavour) && strings.TrimSpace(w.Setting) != "" {
		b.WriteString("\nThe world in which this happens:\n" + w.Setting + "\n")
	}
	if scope.Has(role, llm.ReadScenePublic) && len(w.Scene) > 0 {
		b.WriteString("\nScene:\n")
		for _, s := range w.Scene {
			b.WriteString("  " + s + "\n")
		}
	}
	if scope.Has(role, llm.ReadPlayerInput) && len(w.History) > 0 {
		b.WriteString("\nThe course of the game so far (oldest first, do not repeat it):\n")
		for _, h := range w.History {
			b.WriteString("  " + h + "\n")
		}
	}
	if scope.Has(role, llm.ReadPlayerInput) && strings.TrimSpace(w.PlayerAction) != "" {
		b.WriteString("\nWhat the player just did or said — answer exactly this:\n  " + strings.TrimSpace(w.PlayerAction) + "\n")
	}
}

// Speaker — карточка NPC для реплики: голос, быт, отношение к парти,
// незакрытое, желания, память разговора. Заземляет реплику на характер и
// положение персонажа, а не на одну авторскую строку small-talk (талк_ту),
// из-за которой все NPC начинают говорить одним голосом про погоду.
//
// Правды дела здесь нет и быть не может: KnowsAbout/TalksAbout остаются на
// стороне ядра и вплывают в реплику только через авторскую рамку (question.*,
// persuade.* и т.п.). Карточка — про человека, рамка — про дело.
type Speaker struct {
	// Name — как его зовут; Kind — кто он (стражник, писарь, кузнец).
	Name string
	Kind string
	// Voice — авторская затравка речи из дневника.
	Voice string
	// Life — быт: смена, привычки, о чём ворчит. Точки, за которые разговор
	// цепляется, не выдумывая.
	Life string
	// Disposition — расположение к парти. Печатается словом, не числом:
	// «настороженно», «ровно», «тепло» — модели проще одеть в интонацию.
	Disposition int
	// OpenThreads — незакрытое с парти: обещания, долги, угрозы.
	OpenThreads []string
	// Wants — чего персонаж хочет от парти. Разговор — это ещё и его повод
	// попросить, а не только ответить.
	Wants []string
	// TalksAbout — безобидные темы, которые персонаж поднимает сам: авторское
	// топливо светского разговора. Без него на short-talk-рамке про «поговорить
	// без нажима» у него нет тем, кроме той единственной, что в самой рамке —
	// и все реплики сваливаются в неё (у моряка — в погоду, у писаря — в
	// бумаги). Правды дела здесь нет: это авторская проза, не FactID.
	TalksAbout []string
	// Recent — последние круги разговора с этой парти, в порядке произнесения.
	// Против повторов темы («опять о погоде») и против амнезии между ходами.
	Recent []store.Exchange
	// Summary — свёрнутые впечатления от прошлых встреч. Проза, не истина.
	Summary string
}

// render печатает карточку в промпт KindReply. Пустая (nil Speaker или все
// поля пусты) молча пропускает секцию — правило проверяется на месте вызова,
// не тут.
func (s *Speaker) render(b *strings.Builder) {
	if s == nil {
		return
	}
	b.WriteString("You are ")
	if strings.TrimSpace(s.Name) != "" {
		b.WriteString(s.Name)
	} else {
		b.WriteString("character")
	}
	if k := strings.TrimSpace(s.Kind); k != "" {
		b.WriteString(", " + k)
	}
	b.WriteString(".\n")
	if v := strings.TrimSpace(s.Voice); v != "" {
		b.WriteString("Voice: " + v + "\n")
	}
	if l := strings.TrimSpace(s.Life); l != "" {
		b.WriteString("Daily life: " + l + "\n")
	}
	b.WriteString("Disposition towards the interlocutors: " + dispositionWord(s.Disposition) + ".\n")
	if len(s.OpenThreads) > 0 {
		b.WriteString("What is unfinished between you (this is BACKGROUND of the character, not the agenda of every line — do not drag it into the answer unless the player touches it):\n")
		for _, t := range s.OpenThreads {
			b.WriteString("  — " + t + "\n")
		}
	}
	if len(s.Wants) > 0 {
		b.WriteString("What they want from them (the same background — do not substitute it for an answer):\n")
		for _, w := range s.Wants {
			b.WriteString("  — " + w + "\n")
		}
	}
	if len(s.TalksAbout) > 0 {
		b.WriteString("Spare topics (use them only if the player asked nothing specific and the conversation needs filling; do not raise the same topic twice):\n")
		for _, t := range s.TalksAbout {
			b.WriteString("  — " + t + "\n")
		}
	}
	if len(s.Recent) > 0 {
		b.WriteString("The last turns of the conversation (do not repeat yourself verbatim and do not dwell on the same topic):\n")
		for _, e := range s.Recent {
			p := strings.TrimSpace(e.Player)
			r := strings.TrimSpace(e.Reply)
			switch {
			case p != "" && r != "":
				b.WriteString("  — they: «" + p + "» — you: «" + r + "»\n")
			case r != "":
				b.WriteString("  — you: «" + r + "»\n")
			case p != "":
				b.WriteString("  — they: «" + p + "»\n")
			}
		}
	}
	if sm := strings.TrimSpace(s.Summary); sm != "" {
		b.WriteString("Impressions from past meetings: " + sm + "\n")
	}
}

// dispositionWord — расположение словом. Число сюда просачивалось бы служебной
// пометкой, а промпт про интонацию, не про баланс.
func dispositionWord(d int) string {
	switch {
	case d <= -3:
		return "hostile"
	case d <= -1:
		return "wary"
	case d == 0:
		return "evenly, without warmth"
	case d <= 2:
		return "friendly"
	default:
		return "warmly, in their own way"
	}
}

// CanonFact — уже решённое. Мастер обязан это видеть: иначе он решит тот же
// вопрос второй раз и по-другому.
type CanonFact struct {
	Topic string
	Text  string
}

// Checker — проверка прозы на два вектора газлайтинга. Мастер не вправе соврать
// про состояние так же, как персонаж: «ты уже в кузнице», «получилось», «ключ у
// тебя» — вопреки стору. Интерфейс здесь, реализация — пакет guard, тот же, что
// у актёра: «как ловится противоречие» одно на всю игру.
type Checker interface {
	Check(ctx context.Context, line string, material, state []string,
		req llm.Request) (guard.Verdict, error)
}

type Master struct {
	gw     *llm.Gateway
	schema string
	// guard — проверка прозы против дайджеста состояния. Необязательна: без неё
	// проза печатается как прежде, надеясь на промпт и read-scope Мастера.
	guard Checker
}

func New(gw *llm.Gateway) *Master {
	return &Master{gw: gw, schema: grantSchema()}
}

// WithGuard включает проверку прозы на противоречие состоянию и утечку дела.
func (m *Master) WithGuard(g Checker) *Master {
	m.guard = g
	return m
}

const grantSystem = `You are the Master of a tabletop game and the only authority over its world.

A character was asked about something, found no answer in themselves, and passed
the question to you. Your job is to decide what the world has on that account.

The world is described below: keep to its layout, its weather, its crafts and its
orders. Answer briefly and concretely, in one phrase: not "maybe someone locks it"
but "the keys are with the weighmaster, he locks it at night". Keep to what has
already been decided (the list below) and to what is visible in the scene: you may
not contradict either.

canon=true — if this is a stable detail of the world: an order, a post, a custom,
the layout of a place. Such a detail is remembered, and the second time it comes
back the same.
canon=false — if this is fleeting: someone's mood, who just walked past.

REFUSE (write the request into refuse) if the question is the territory of the
CASE: who is guilty, what happened on the night of the crime, where the evidence
is, what is written in other people's papers, who saw whom and when. The case is
written by the author, not by you. A refusal is a lawful outcome: the character
will honestly say they do not know.

Do not introduce names of people who are not in the scene, numbers around the
crime, or institutions the world does not suppose.`

const briefingSystem = `You are the Master of a tabletop game. You tell the player what they were sent for:
who they are here, what happened, and what is expected of them.

You are given an authored frame — it is the MAIN thing and it is about the CASE.
This is the only place in the game where the player must get the case facts
exactly, so:

  - ADD nothing in substance: no names, no posts, no institutions, no numbers, no
    times, no places that are not in the frame. Not one new piece of evidence, not
    one guess about the culprit;
  - do not remove or soften what the frame has: the name of the dead, where they
    were found, who sent the player;
  - do not build theories and do not hint where to start. That is the player's job.

Only the tone and the weather may be brought to life: two or three sentences,
addressing the player as "you" — that is how all the authored prose is written.
No questions and no address by name.

Answer in the language of the frame.`

const narrateSystem = `You are the Master of a tabletop game. You describe to the player what they see and
what just happened. Which of the two it is, is said in the first line of the
input: a scene description shows the surroundings, an outcome description shows
the event. Do not mix them up: in a scene the player looks around, in an outcome
they learn how the action ended.

You are given an authored frame — it is the MAIN thing. You do not replace it and
you do not contradict it: you bring it to life, adding movement, sound, weather,
the behaviour of those nearby. Nothing new in substance.

Two or three phrases, addressing the player as "you" — that is how all the
authored prose is written, and "you" in the middle of it reads like a different
voice. No address by name and no questions.
No numbers, no rolls, no service marks: you do not print the mechanics.

Add nothing about the CASE: no names of suspects, no evidence, nothing about who
was where. What was learned is already said in the outcome, and repeating it in
your own words is not needed. The case is led by the author.

Answer in the language of the frame.`

const replySystem = `You voice a character of the game: you speak their direct speech, from the first
person, in answer to the player. You are that character, not a narrator.

You are given an authored frame — it is the MAIN thing: it sets what the character
is saying in substance. You dress it in their living speech without changing the
substance. If a character card is given nearby (voice, daily life, disposition,
unfinished business, wants, memory of the conversation) — speak FROM IT: it is
about the person, not about the case.

  - ANSWER WHAT THE PLAYER ASKED. If they asked about the world (its layout, the
    weather, the work, the daily life, rumours) — speak about the world. If they
    merely chatted — keep the conversation going. Do not turn every line into the
    case, into papers, into unkept promises: the player must be allowed to "just
    talk". The unfinished business from the card is BACKGROUND of the character,
    not the agenda of every line; it surfaces on its own, only if the player
    touches it directly, or rarely — as one short aside at the end, not as a
    counter-question;
  - raise the spare topics from the card (talks_about) only if the player asked
    nothing specific and the conversation needs filling. If the player asked a
    direct question — answer first, the card's topics are not instead of an answer;
  - in ONE paragraph, without blank lines and without line breaks between an aside
    and speech: your line is one short line, not a scene;
  - the character's words. One bodily touch is allowed — a short dash inside the
    speech, from the first person ("— The weather, what can you say, — I pulled my
    cloak tighter, — it has been raining for a third week"). Not a separate
    descriptive paragraph ("The gaze slides over the shoulder…"), not "he
    smirked" in the third person, not a retelling of the inner world. Do not
    describe the surroundings: the outcome already showed them, and on a
    conversational turn there is no Master's frame — everything you output goes
    into the character's bubble;
  - one or two phrases, in their character and in their position;
  - address the player as "you" in the language of the frame;
  - nothing about the CASE beyond the frame: no names, no evidence, no
    confessions that are not in the frame. The character may dodge the answer, but
    may not hand out new facts;
  - do NOT repeat the topic of the last turn and do not start your line with the
    same words as before: the card has a memory of the conversation — check
    against it. If there is nothing more to say, the character may turn the
    conversation aside or joke briefly;
  - no numbers, no rolls, no service marks.

Answer in the language of the frame.`

const refuseSystem = `You are the Master of a tabletop game. The world has just NOT ACCEPTED what
the player tried, and you tell him about it.

The refusal is already decided — not by you, and it cannot be disputed. Your only
job: say the same thing in the language of the world. Not "there is no target in
the current location", but "that is not here".

One phrase, two at most. Address as "you" — that is how all the authored prose is
written. Invent nothing on top: no new people, no items, no causes that are not
in the refusal.

What you must NOT do:
  - hint at what would open a path: neither conditions, nor an item, nor the name
    of the person to ask. The player has to work it out himself, that is the rule
    of the game;
  - promise that it will work later, or hint that the attempt was close;
  - name numbers, rolls and service marks: you do not print the mechanics;
  - apologise and explain why the player is wrong.

Answer in the language of the refusal.`

// Read scope Мастера — llm.Capabilities[llm.RoleNarrator].Reads: авторская
// рамка, сцена, канон мира и механический исход от ядра. Ни знания парти, ни
// правды дела в этом списке нет, и Refuse — самый узкий его случай.
//
// Refuse произносит отказ мира языком мира. Формулировку решает не Мастер:
// текст отказа приходит из ядра, и Мастер только одевает его в речь — иначе
// у «можно» появилось бы второе место правды.
//
// Мастеру передаётся ТОЛЬКО текст отказа и сцена. Требований гейта ядро
// наружу не отдаёт вовсе, поэтому подсказать, чем открыть путь, Мастеру
// структурно нечем — постановление «отказ гейта не подсказывает» держится
// границей данных, а не обещанием в промпте.
//
// Пустой отказ модель не беспокоит: вызов без нужды это деньги за шум.
func (m *Master) Refuse(ctx context.Context, refusal string, w World,
	req llm.Request) (string, error) {
	refusal = strings.TrimSpace(refusal)
	if refusal == "" {
		return "", nil
	}

	req.Role = llm.RoleNarrator
	// Одна строка не стоит дорогой модели — ровно та же причина, что у Grant.
	req.Tier = llm.TierCheap
	req.Schema = ""
	req.System = refuseSystem
	if req.MaxTokens == 0 {
		req.MaxTokens = 400
	}

	var b strings.Builder
	b.WriteString("The world did not accept this, and here is why — say the same in your own words:\n  " +
		refusal + "\n")
	w.render(&b, llm.RoleNarrator)
	req.Input = b.String()

	resp, err := m.gw.Do(ctx, req)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(resp.Text), nil
}

// Kind — что именно описывает Мастер. Выводить это из пустого исхода нельзя:
// у социального хода механики нет вовсе, и он выглядел как описание места —
// на «поздороваться» игрок получал прозу про погоду вместо разговора.
type Kind string

const (
	KindPlace   Kind = "place"   // обстановка: игрок озирается
	KindOutcome Kind = "outcome" // исход: игрок узнаёт, чем кончилось действие
	// KindBriefing — с чем игрока прислали. Ни место, ни исход: он ещё ничего
	// не видел и ничего не сделал, и путать это с обстановкой значит начинать
	// игру описанием погоды вместо дела.
	KindBriefing Kind = "briefing"
	// KindProbe — отклик на свободную пробу: игрок попробовал то, чего словарь
	// не выражает. Не исход — исхода не было: ядро хода не считало, кость не
	// трогало, канон не менялось. Свой вид, потому что инструкция здесь
	// обратная той, что у исхода: там надо показать, чем кончилось, здесь —
	// показать отклик и НИЧЕМ не кончить.
	KindProbe Kind = "probe"
	// KindReply — прямая речь NPC в ответ на обращение игрока. Отдельно от
	// исхода: исход рисует обрамление (обстановку, что сделал игрок) и НЕ
	// озвучивает персонажа, а реплика — это сами слова персонажа от первого
	// лица. Две части одного разговорного хода: сперва обрамление, затем ответ.
	KindReply Kind = "reply"
	// KindClarify — неясное обращение: из слов игрока непонятно, к кому он или
	// что именно делает. Вместо служебного «уточни» мир отвечает диегетически:
	// слова повисли, на игрока смотрят непонимающе. Ход не состоялся, ничего не
	// разрешается — только просьба сказать яснее, вплетённая в сцену.
	KindClarify Kind = "clarify"
)

// Grant решает запросы персонажа. Пустой запрос модель не беспокоит: вызов
// без нужды это деньги за шум.
func (m *Master) Grant(ctx context.Context, needs []string, canon []CanonFact,
	w World, req llm.Request) ([]Grant, []string, error) {
	needs = nonEmpty(needs)
	if len(needs) == 0 {
		return nil, nil, nil
	}

	req.Role = llm.RoleNarrator
	// Решение ambient-детали — это «да/нет и одна строка». За него платится в
	// каждом разговоре, и дорогая модель ему не нужна.
	req.Tier = llm.TierCheap
	req.Schema = m.schema
	req.System = grantSystem
	req.MaxTokens = 900

	var b strings.Builder
	b.WriteString("They ask:\n")
	for _, n := range needs {
		b.WriteString("  - " + n + "\n")
	}
	if len(canon) > 0 {
		b.WriteString("\nAlready decided — it cannot be contradicted:\n")
		for _, c := range canon {
			b.WriteString("  - " + c.Topic + ": " + c.Text + "\n")
		}
	}
	w.render(&b, llm.RoleNarrator)
	req.Input = b.String()

	resp, err := m.gw.Do(ctx, req)
	if err != nil {
		return nil, nil, err
	}
	var out struct {
		Grants []Grant  `json:"grants"`
		Refuse []string `json:"refuse"`
	}
	if err := json.Unmarshal([]byte(resp.Text), &out); err != nil {
		return nil, nil, fmt.Errorf("master: the answer did not parse: %w", err)
	}
	var grants []Grant
	for _, g := range out.Grants {
		g.Topic, g.Answer = strings.TrimSpace(g.Topic), strings.TrimSpace(g.Answer)
		if g.Topic != "" && g.Answer != "" {
			grants = append(grants, g)
		}
	}
	return grants, nonEmpty(out.Refuse), nil
}

// Narrate описывает сцену и исход прозой. Пустая рамка означает, что автор
// текста не написал: тогда описывать нечего и придумывать нечего.
//
// state — доверенный дайджест состояния (core.StateDigest). Пуст — проза не
// проверяется (брифинг: единственное место, где игроку легально сообщают факты
// дела, гвардить его состоянием нельзя). Непуст и гвард включён — проза
// сверяется с состоянием: соврать про владение, место, исход или знание Мастеру
// не вправе, как и персонажу.
func (m *Master) Narrate(ctx context.Context, kind Kind, frame string, w World,
	outcome []string, speaking string, state []string, req llm.Request) (string, error) {
	text, err := m.narrateOnce(ctx, kind, frame, w, outcome, speaking, "", req)
	if err != nil || text == "" {
		return text, err
	}
	if m.guard == nil || len(state) == 0 {
		return text, nil
	}
	return m.checked(ctx, kind, frame, w, outcome, speaking, state, text, req)
}

// narrateOnce — один вызов Мастера. avoid, если задан, называет утверждение,
// которого в прозе быть не должно: ремонт переспрашивает то же без него.
func (m *Master) narrateOnce(ctx context.Context, kind Kind, frame string, w World,
	outcome []string, speaking, avoid string, req llm.Request) (string, error) {
	req, ok := m.narrateRequest(kind, frame, w, outcome, speaking, avoid, req)
	if !ok {
		return "", nil
	}
	resp, err := m.gw.Do(ctx, req)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(resp.Text), nil
}

// narrateRequest собирает запрос прозы — общий путь для Do (narrateOnce) и
// Stream (NarrateStream). Второй результат ложен, если описывать нечего: пустая
// рамка у Мастера означает молчание.
func (m *Master) narrateRequest(kind Kind, frame string, w World,
	outcome []string, speaking, avoid string, req llm.Request) (llm.Request, bool) {
	if strings.TrimSpace(frame) == "" {
		return req, false
	}

	req.Role = llm.RoleNarrator
	req.Schema = ""
	req.System = narrateSystem
	switch kind {
	case KindBriefing:
		req.System = briefingSystem
	case KindReply:
		req.System = replySystem
	}
	if req.MaxTokens == 0 {
		// Проза плюс запас на рассуждение: обрезка здесь означает пустое
		// описание сцены, то есть игру без Мастера.
		req.MaxTokens = 1500
	}

	var b strings.Builder
	switch {
	case kind == KindBriefing:
		b.WriteString("This is a BRIEFING: tell what the player was sent for. " +
			"He has not seen anything yet and has done nothing yet.\n\n")
	case kind == KindPlace:
		b.WriteString("This is a DESCRIPTION OF THE PLACE: show what the player sees around. Briefly — " +
			"two or three phrases, one paragraph. Highlight what can be picked up on: who is here, " +
			"what is in sight, where one can go. The weather and the mood — in a single touch, not " +
			"a list; do not spread out into atmosphere.\n\n")
	case kind == KindProbe:
		b.WriteString("This is a FREE PROBE: the player tried something the game has no " +
			"verb for. Describe the response of the surroundings — what he saw, heard, " +
			"felt.\n" +
			"End with NOTHING: nothing was found, nobody said anything, nothing " +
			"opened up and did not change. Report nothing new about the case — neither evidence nor " +
			"guesses, not a hint of where to look. The world simply answered a touch " +
			"and stayed the same.\n\n")
	case kind == KindReply:
		who := strings.TrimSpace(speaking)
		if who == "" {
			who = "character"
		}
		b.WriteString("This is a REPLY: answer the player in direct speech — you " + who + ". " +
			"Words from the first person; do not describe the surroundings (the outcome already showed them). " +
			"One short bodily touch (a glance, a gesture) is allowed — no more.\n\n")
		if w.Speaker != nil {
			w.Speaker.render(&b)
			b.WriteString("\n")
		}
	case kind == KindClarify:
		b.WriteString("This is an UNCLEAR ADDRESS: from the player's words it is not clear whom he " +
			"is addressing or what exactly he does. Show it in the world — his words hung " +
			"unanswered, they look at him blankly and wait until he says it more clearly " +
			"(whom and what). Do NOT allow anything, do not open and do not move anything; say nothing about the case. " +
			"One or two phrases.\n\n")
	default:
		b.WriteString("This is the OUTCOME of what was just done: show how it ended. " +
			"Do not retell the surroundings — the player has already seen them.\n\n")
	}
	if kind != KindReply && strings.TrimSpace(speaking) != "" {
		b.WriteString("YOU ANSWER NOW " + speaking + " — with their own line, on the next line.\n" +
			"Do not speak for him and do not describe how he behaved: neither his words nor his tone, " +
			"neither that he softened or grew wary. Describe only what is visible around and what " +
			"the player themselves did.\n\n")
	}
	b.WriteString("The author's frame — it is the main thing, do not contradict it:\n" + frame + "\n")
	w.render(&b, llm.RoleNarrator)
	if len(outcome) > 0 {
		b.WriteString("\nWhat just happened:\n")
		for _, o := range outcome {
			b.WriteString("  " + o + "\n")
		}
	}
	if strings.TrimSpace(avoid) != "" {
		b.WriteString("\nIMPORTANT: this is not in the state of the game — do not assert it, describe the same " +
			"without this: " + avoid + "\n")
	}
	req.Input = b.String()
	return req, true
}

// NarrateStream — потоковая проза. Неохраняемая (пустой state или без гварда)
// идёт настоящим токен-стримом через шлюз. Охраняемая генерится целиком,
// проверяется гвардом и отдаётся косметической нарезкой уже ПРОВЕРЕННОГО текста
// — утечки в дельтах не бывает по построению (инвариант «нет утечки в кадр»).
// Пустой результат заменяется авторской рамкой: молчание Мастера игрок читает
// как поломку.
func (m *Master) NarrateStream(ctx context.Context, kind Kind, frame string, w World,
	outcome []string, speaking string, state []string, req llm.Request) (llm.Stream, error) {
	if m.guard != nil && len(state) > 0 {
		text, err := m.Narrate(ctx, kind, frame, w, outcome, speaking, state, req)
		if err != nil {
			return nil, err
		}
		if text == "" {
			text = strings.TrimSpace(frame)
		}
		return llm.NewTextStream(text), nil
	}
	r, ok := m.narrateRequest(kind, frame, w, outcome, speaking, "", req)
	if !ok {
		return llm.NewTextStream(strings.TrimSpace(frame)), nil
	}
	return m.gw.Stream(ctx, r)
}

// checked проводит прозу через гвард. Противоречие состоянию (или утечка) —
// один переспрос «то же, без утверждения Х», перепроверка; при повторе или сбое
// возвращается пусто, и презентация печатает авторскую рамку. Рамка — доверенный
// текст автора: она про состояние не врёт, и нейтралью служит именно она, а не
// канцелярская заглушка.
func (m *Master) checked(ctx context.Context, kind Kind, frame string, w World,
	outcome []string, speaking string, state []string, text string,
	req llm.Request) (string, error) {
	material := proseMaterial(frame, w, outcome)
	v, err := m.guard.Check(ctx, text, material, state, req)
	if err != nil {
		// Сбой проверки — как у актёра: лучше доверенная рамка, чем непроверенная
		// проза. Рамку печатает презентация, получив пусто.
		return "", nil
	}
	if v.OK {
		return text, nil
	}
	fixed, err := m.narrateOnce(ctx, kind, frame, w, outcome, speaking, v.What, req)
	if err != nil || fixed == "" {
		return "", nil
	}
	// Отремонтированное проверяется снова: переспрос вправе подставить второе
	// противоречие вместо первого, и один круг здесь тоже один.
	if v2, err := m.guard.Check(ctx, fixed, material, state, req); err != nil || !v2.OK {
		return "", nil
	}
	return fixed, nil
}

// proseMaterial — на что прозе разрешено опираться: авторская рамка, сцена,
// сеттинг и механический исход.
//
// Материал собирается С ТЕГОМ СКОУПА и фильтруется реестром: что попадёт в
// промпт, решает llm.Capabilities[llm.RoleNarrator].Reads, а не порядок
// строк здесь. Правды дела в этом списке нет — для неё нет и скоупа, так
// что её нельзя собрать даже случайно.
// ProseMaterialFor — the material of the narrator role, exposed for the tests
// that check the read scope. See actor.AllowedMaterialFor for why this is
// exported.
func ProseMaterialFor(frame string, w World, outcome []string) []string {
	return proseMaterial(frame, w, outcome)
}

func proseMaterial(frame string, w World, outcome []string) []string {
	var m scope.Material
	m.Add(llm.ReadAuthoredFlavour, frame)
	m.AddAll(llm.ReadScenePublic, w.Scene...)
	m.Add(llm.ReadAuthoredFlavour, w.Setting)
	m.AddAll(llm.ReadMechanicalOutcome, outcome...)
	return scope.Select(llm.RoleNarrator, m)
}

func grantSchema() string {
	schema := map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"grants"},
		"properties": map[string]any{
			"grants": map[string]any{
				"type": "array",
				"items": map[string]any{
					"type":                 "object",
					"additionalProperties": false,
					"required":             []string{"topic", "answer", "canon"},
					"properties": map[string]any{
						"topic": map[string]any{"type": "string",
							"description": "about what, briefly: \"the keys of the weighhouse\""},
						"answer": map[string]any{"type": "string",
							"description": "what the world has on that account, in one phrase"},
						"canon": map[string]any{"type": "boolean",
							"description": "a stable detail of the world, it must be remembered"},
						"shared": map[string]any{"type": "boolean",
							"description": "the detail concerns the SHARED world — other parties can see it; true only for what other parties would notice"},
					},
				},
			},
			"refuse": map[string]any{"type": "array", "items": map[string]any{"type": "string"},
				"description": "requests you are not entitled to decide: the territory of the case"},
		},
	}
	raw, err := json.Marshal(schema)
	if err != nil {
		panic(err) // схема статична, ошибка означает битый билд
	}
	return string(raw)
}

// ChatExchange — одна пара реплик свободной беседы с Мастером вне хода.
type ChatExchange struct {
	Player string
	Master string
}

const masterChatSystem = `You are the Master of a tabletop game — the keeper of this world's lore and storyteller.
The player is talking to you directly, outside the game action.

Answer questions about the world: its places, inhabitants, history, customs, rumours.
Speak warmly and with authority, as an old storyteller would.

You may NOT:
- Reveal case facts (who is guilty, where the evidence is, what happened on the night of the crime)
- Make promises about game outcomes or future events
- Break the fiction by speaking as an AI or referring to game mechanics

Answer in the language the player uses. Keep answers to 2-4 sentences.`

// ChatStream — свободная беседа с Мастером вне игрового хода. Игрок
// разговаривает напрямую; Мастер отвечает как хранитель мира.
func (m *Master) ChatStream(ctx context.Context, message string, w World,
	history []ChatExchange, req llm.Request) (llm.Stream, error) {
	if strings.TrimSpace(message) == "" {
		return llm.NewTextStream(""), nil
	}

	req.Role = llm.RoleNarrator
	req.Schema = ""
	req.System = masterChatSystem
	if req.MaxTokens == 0 {
		req.MaxTokens = 600
	}

	var b strings.Builder
	w.render(&b, llm.RoleNarrator)
	if len(history) > 0 {
		b.WriteString("\nPrevious turns of this conversation:\n")
		for _, e := range history {
			if e.Player != "" {
				b.WriteString("  player: " + e.Player + "\n")
			}
			if e.Master != "" {
				b.WriteString("  master: " + e.Master + "\n")
			}
		}
	}
	b.WriteString("\nThe player now says:\n" + message + "\n")
	req.Input = b.String()

	return m.gw.Stream(ctx, req)
}

func nonEmpty(in []string) []string {
	var out []string
	for _, s := range in {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}
