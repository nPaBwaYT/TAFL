package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// ─── LL(1)-анализатор, управляемый таблицей M ─────────────────────────────────

// Config — конфигурация анализатора (x, Xα, π): непрочитанная часть входа,
// магазин (вершина — первый элемент, последний — ⊥) и выход — номера
// применённых правил.
type Config struct {
	Input  []string
	Stack  []string
	Output []int
}

func (c Config) String() string {
	in := strings.Join(c.Input, "")
	if in == "" {
		in = Eps
	}
	return fmt.Sprintf("(%s, %s, %s)", in, strings.Join(c.Stack, ""), FormatOutput(c.Output))
}

// FormatOutput — выходная лента π. Номера разделяются пробелами, потому что
// среди них есть двузначный (10).
func FormatOutput(out []int) string {
	if len(out) == 0 {
		return Eps
	}
	parts := make([]string, len(out))
	for i, n := range out {
		parts[i] = strconv.Itoa(n)
	}
	return strings.Join(parts, " ")
}

// Step — такт анализатора: конфигурация и элемент таблицы M(X, a), который
// определил действие в ней.
type Step struct {
	Config
	X, A  string // верхний символ магазина и текущий входной символ (ε — конец)
	Entry Entry
}

// Result — итог разбора.
type Result struct {
	Steps    []Step
	Accepted bool
}

// Parse разбирает цепочку. Каждый символ входа — отдельный терминал.
// Начальная конфигурация — (w, S⊥, ε); на каждом такте по верхнему символу
// магазина X и текущему символу a выбирается действие M(X, a):
//   - (β, i): X заменяется на β, к выходу дописывается i, вход не сдвигается;
//   - ВЫБРОС: X = a снимается с магазина, головка сдвигается вправо;
//   - ДОПУСК: (ε, ⊥, π) — цепочка принадлежит языку, π — её левый разбор;
//   - ОШИБКА: разбор прекращается.
//
// Анализатор детерминирован, и каждый такт либо читает символ, либо
// раскрывает нетерминал; в LL(1)-грамматике без левой рекурсии число
// раскрытий подряд ограничено, поэтому разбор всегда завершается.
func (t *Table) Parse(w string) Result {
	input := strings.Split(w, "")
	cfg := Config{Input: input, Stack: []string{t.G.Start, Bottom}}
	var res Result
	for {
		a := Eps
		if len(cfg.Input) > 0 {
			a = cfg.Input[0]
		}
		x := cfg.Stack[0]
		e := t.Get(x, a)
		res.Steps = append(res.Steps, Step{Config: cfg, X: x, A: a, Entry: e})

		next := Config{Input: cfg.Input, Stack: cfg.Stack[1:], Output: cfg.Output}
		switch e.Kind {
		case Expand:
			next.Stack = append(slices.Clone(t.G.Rules[e.Rule-1].Right), next.Stack...)
			next.Output = append(slices.Clone(cfg.Output), e.Rule)
		case Pop:
			next.Input = cfg.Input[1:]
		case Accept:
			res.Accepted = true
			return res
		case Error:
			return res
		}
		cfg = next
	}
}

// Accepts сообщает, принадлежит ли цепочка языку.
func (t *Table) Accepts(w string) bool { return t.Parse(w).Accepted }

// FormatStep — строка вида «(abdf, S⊥, ε) ⊢ M(S, a) = (aAB, 1)».
func (t *Table) FormatStep(s Step) string {
	return fmt.Sprintf("%s ⊢ M(%s, %s) = %s", s.Config, s.X, s.A, t.Format(s.Entry))
}

// LeftDerivation восстанавливает по левому разбору π левый вывод:
// S ⇒1 aAB ⇒3 abCB ⇒ … Каждое правило применяется к самому левому
// нетерминалу сентенциальной формы.
func (g *Grammar) LeftDerivation(pi []int) (string, error) {
	form := []string{g.Start}
	var b strings.Builder
	b.WriteString(g.Start)
	for _, n := range pi {
		if n < 1 || n > len(g.Rules) {
			return "", fmt.Errorf("нет правила %d", n)
		}
		r := g.Rules[n-1]
		i := slices.IndexFunc(form, g.IsNonterminal)
		if i < 0 || form[i] != r.Left {
			return "", fmt.Errorf("правило %d (%s) неприменимо к %s", n, r, strings.Join(form, ""))
		}
		form = slices.Concat(form[:i], r.Right, form[i+1:])
		s := strings.Join(form, "")
		if s == "" {
			s = Eps
		}
		fmt.Fprintf(&b, " ⇒%d %s", n, s)
	}
	return b.String(), nil
}
