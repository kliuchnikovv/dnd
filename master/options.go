package master

import (
	"context"
	"fmt"
	"strings"

	"github.com/kliuchnikovv/dnd/llm"
)

// Слова для набора вариантов.
//
// Набор выбирает код — детерминированно и из read-scope. Мастер только даёт
// выбранному слова, и вернуть он обязан ровно столько строк, сколько получил
// вариантов: строка, съехавшая на соседний интент, — худший из возможных
// отказов, потому что игрок, выбравший «поблагодарить», угрожает.

// Option — вариант, которому нужны слова.
type Option struct {
	// Text — кодовые слова варианта: то, что напечатается, если озвучки нет.
	Text string
	// Reply — это реплика, а не действие. Реплику Мастер пишет от первого лица
	// словами игрока; действие остаётся действием.
	Reply bool
}

const optionsSystem = `Ты Мастер настольной игры. Тебе дают список вариантов хода,
уже выбранных игрой, и ты называешь каждый словами.

Правила, которые нельзя нарушать:
1. Строк в ответе РОВНО столько, сколько вариантов, и в том же порядке. Одна
   строка на вариант, без нумерации и без пустых строк.
2. Помеченное РЕПЛИКА — это то, что игрок СКАЖЕТ вслух. Пиши от первого лица,
   живой речью, одной фразой. Без кавычек — их поставит игра.
3. Помеченное ДЕЙСТВИЕ — это то, что игрок СДЕЛАЕТ. Короткая фраза в
   неопределённой форме: «осмотреть штабель бочек».
4. Ничего не добавляй от себя: ни исхода, ни догадки о деле, ни намёка на то,
   где искать. Ты называешь уже выбранное, а не советуешь.
5. Языком мира, на «вы». Ни чисел, ни механики, ни служебных пометок.`

// Options даёт словам набора форму реплики. Возвращает ровно столько строк,
// сколько получил вариантов, либо ошибку: частичного результата не бывает.
//
// Пустой набор модель не беспокоит: вызов без нужды это деньги за шум.
func (m *Master) Options(ctx context.Context, w World, opts []Option,
	req llm.Request) ([]string, error) {
	if len(opts) == 0 {
		return nil, nil
	}

	req.Role = llm.RoleOptions
	req.Tier = llm.TierCheap
	req.Schema = ""
	req.System = optionsSystem
	if req.MaxTokens == 0 {
		// Четыре короткие строки плюс запас на рассуждение.
		req.MaxTokens = 400
	}

	var b strings.Builder
	b.WriteString("The options that need words:\n")
	for _, o := range opts {
		kind := "ACTION"
		if o.Reply {
			kind = "REPLY"
		}
		b.WriteString("  " + kind + ": " + o.Text + "\n")
	}
	// Набор вариантов собран ровно из того, что роль озвучки вправе читать
	// (llm.Capabilities[llm.RoleOptions].Reads): сцена, знание парти, носимое.
	// Называть то, чего роль не читает, — значит лить в промпт материал,
	// которого там быть не должно.
	w.render(&b, llm.RoleOptions)
	b.WriteString(fmt.Sprintf("\nReturn EXACTLY %d lines, one per option, in the same order.\n",
		len(opts)))
	req.Input = b.String()

	resp, err := m.gw.Do(ctx, req)
	if err != nil {
		return nil, err
	}

	var lines []string
	for _, line := range strings.Split(resp.Text, "\n") {
		if s := strings.TrimSpace(line); s != "" {
			lines = append(lines, s)
		}
	}
	if len(lines) != len(opts) {
		// Всё или ничего. Приложить что пришло к первым вариантам значило бы
		// подписать одну строку под другой интент, и выбор игрока сделал бы
		// не то, что он прочёл.
		return nil, fmt.Errorf("master: %d lines for %d options", len(lines), len(opts))
	}
	return lines, nil
}
