package tui

import (
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/kliuchnikovv/dnd/cli"
	"github.com/kliuchnikovv/dnd/core"
)

// The options panel: a list next to the input line, selected with the arrows.
//
// A panel, not transcript lines, for the same reason as the prompt
// (EventPrompt): the set REPLACES itself every turn. In a shared stream it
// would pile up dozens of stale copies, and scrolling back to an earlier line
// would pass through four lists, three of them already wrong.
//
// At the bottom, not the top: it is picked with the same gesture it is typed
// with, and the eye needs what is next to the cursor.

// noSelection — the cursor is on nothing. The starting state of every turn:
// the choice is deliberate, and a self-highlighted first line would mean that
// Enter on an empty line runs a turn the player never picked.
const noSelection = -1

// selectionUp moves the cursor to the start of the list. From "nothing
// selected" a step up lands on the last: with four rows the ring is shorter
// than any explanation.
func (m *model) selectionUp() {
	if len(m.offered) == 0 {
		return
	}
	switch m.selected {
	case noSelection:
		m.selected = len(m.offered) - 1
	case 0:
		m.selected = noSelection
	default:
		m.selected--
	}
}

func (m *model) selectionDown() {
	if len(m.offered) == 0 {
		return
	}
	switch m.selected {
	case noSelection:
		m.selected = 0
	case len(m.offered) - 1:
		m.selected = noSelection
	default:
		m.selected++
	}
}

// optionsView — the options panel under the transcript. An empty line means
// there are no options: a heading without a list would read as a failure.
//
// Numbering stays visible even though the selection is by arrow: a number works
// when typed by hand too, and the line-by-line mode knows nothing else.
// Showing one thing by arrow and another by digit would be two different lists.
func (m model) optionsView() string {
	if len(m.offered) == 0 || m.session == nil {
		return ""
	}
	sel := lipgloss.NewStyle().Bold(true).Reverse(true)
	faint := lipgloss.NewStyle().Faint(true)

	words := m.session.OfferedWords()
	var b strings.Builder
	b.WriteString(faint.Render("What you can do:") + "\n")
	for i, a := range m.offered {
		label := cli.AffordanceLabel(m.session.Game, a)
		if len(words) == len(m.offered) {
			label = words[i]
		}
		if a.Reply {
			label = cli.Quoted(label)
		}
		line := "  " + strconv.Itoa(i+1) + ". " + label
		if i == m.selected {
			b.WriteString(sel.Render(line) + "\n")
			continue
		}
		b.WriteString(line + "\n")
	}
	b.WriteString(faint.Render("  ↑↓ select · Enter run · or write in your own words"))
	return b.String()
}

// chosenLine — the input that sends the selected option. A number, not a
// command of its own: both the arrows and a typed digit must go through ONE
// application path via Feed, otherwise full-screen mode would become a second
// input with its own truth about what the player did.
func (m model) chosenLine() (string, bool) {
	if m.selected < 0 || m.selected >= len(m.offered) {
		return "", false
	}
	return strconv.Itoa(m.selected + 1), true
}

// chosenEcho — что показать в транскрипте за выбранный вариант. Слова, а не
// цифра: игрок выбрал ход, а не нажал «3», и в записи разговора цифра означала
// бы, что он её печатал. Сырой ввод для аудита при этом остаётся номером — это
// разные правды, и они не обязаны совпадать (ADR-0002).
func (m model) chosenEcho() string {
	if m.selected < 0 || m.selected >= len(m.offered) || m.session == nil {
		return ""
	}
	words := m.session.OfferedWords()
	label := cli.AffordanceLabel(m.session.Game, m.offered[m.selected])
	if len(words) == len(m.offered) {
		label = words[m.selected]
	}
	if m.offered[m.selected].Reply {
		label = cli.Quoted(label)
	}
	return label
}

// takeOptions забирает набор из сессии. Событие говорит «набор сменился», а
// сам набор берётся структурой: разбирать напечатанные строки значило бы
// парсить собственный вывод.
func (m *model) takeOptions() {
	if m.session == nil {
		m.offered = nil
		m.selected = noSelection
		return
	}
	m.offered = append([]core.Affordance(nil), m.session.Offered()...)
	// Курсор сбрасывается на каждый новый набор: третий вариант прошлого хода
	// и третий этого — разные ходы, и оставленная подсветка исполнила бы не то,
	// что игрок выбирал.
	m.selected = noSelection
}
