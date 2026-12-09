package main

import (
	"sort"
	"strings"
)

// ─── КС-грамматика ────────────────────────────────────────────────────────────

// Eps — запись пустой цепочки ε в правых частях правил и в выводе программы.
const Eps = "ε"

// Rule — правило A → α. Символы правой части хранятся по отдельности,
// потому что нетерминалы бывают многосимвольными (R', S1, Ua).
// Пустая правая часть означает ε-правило.
type Rule struct {
	Left  string
	Right []string
}

func (r Rule) String() string {
	if len(r.Right) == 0 {
		return r.Left + " → " + Eps
	}
	return r.Left + " → " + strings.Join(r.Right, "")
}

// Grammar — КС-грамматика G = (T, N, P, S).
type Grammar struct {
	Name         string
	Terminals    []string
	Nonterminals []string
	Rules        []Rule
	Start        string
}

// IsTerminal сообщает, является ли символ терминалом грамматики.
func (g *Grammar) IsTerminal(x string) bool {
	for _, t := range g.Terminals {
		if t == x {
			return true
		}
	}
	return false
}

// parseRules разбирает запись вида "S → a A B | t R". Символы правой части
// разделяются пробелами, альтернативы — «|», пустая цепочка — «ε».
func parseRules(lines ...string) []Rule {
	var rules []Rule
	for _, line := range lines {
		left, right, ok := strings.Cut(line, "→")
		if !ok {
			panic("нет стрелки в правиле: " + line)
		}
		for _, alt := range strings.Split(right, "|") {
			syms := strings.Fields(alt)
			if len(syms) == 1 && syms[0] == Eps {
				syms = nil
			}
			rules = append(rules, Rule{Left: strings.TrimSpace(left), Right: syms})
		}
	}
	return rules
}

// ─── Грамматики из отчёта ─────────────────────────────────────────────────────

// SourceGrammar — исходная грамматика варианта. ε в списке терминалов
// задания — это пустая цепочка, а не символ, поэтому в T её нет.
func SourceGrammar() *Grammar {
	return &Grammar{
		Name:         "G",
		Terminals:    []string{"a", "b", "c", "d", "f", "h", "m", "t"},
		Nonterminals: []string{"S", "A", "B", "C", "D", "G", "W", "L", "J", "Z", "I", "R"},
		Rules: parseRules(
			"S → a A B", "A → b C", "C → d D", "D → G", "G → f", "B → c A W",
			"W → ε", "L → a J", "Z → h I", "S → t R", "R → R m", "R → m",
		),
		Start: "S",
	}
}

// ReducedGrammar — грамматика после устранения бесполезных символов,
// ε-правил, цепных правил и левой рекурсии (раздел 8.3 отчёта, правила p1–p10).
// Она же находится в нормальной форме Грейбах.
func ReducedGrammar() *Grammar {
	return &Grammar{
		Name:         "G5",
		Terminals:    []string{"a", "b", "c", "d", "f", "m", "t"},
		Nonterminals: []string{"S", "A", "B", "C", "D", "R", "R'"},
		Rules: parseRules(
			"S → a A B", "S → t R", "A → b C", "B → c A", "C → d D",
			"D → f", "R → m", "R → m R'", "R' → m", "R' → m R'",
		),
		Start: "S",
	}
}

// ChomskyGrammar — нормальная форма Хомского (раздел 9.2 отчёта).
func ChomskyGrammar() *Grammar {
	return &Grammar{
		Name:      "GХ",
		Terminals: []string{"a", "b", "c", "d", "f", "m", "t"},
		Nonterminals: []string{"S", "S1", "A", "B", "C", "D", "R", "R'",
			"Ua", "Ub", "Uc", "Ud", "Um", "Ut"},
		Rules: parseRules(
			"S → Ua S1 | Ut R", "S1 → A B", "A → Ub C", "B → Uc A", "C → Ud D",
			"D → f", "R → m | Um R'", "R' → m | Um R'",
			"Ua → a", "Ub → b", "Uc → c", "Ud → d", "Um → m", "Ut → t",
		),
		Start: "S",
	}
}

// GreibachGrammar — нормальная форма Грейбах, полученная из GХ
// обратной подстановкой (раздел 9.3 отчёта).
func GreibachGrammar() *Grammar {
	return &Grammar{
		Name:         "GГ",
		Terminals:    []string{"a", "b", "c", "d", "f", "m", "t"},
		Nonterminals: []string{"S", "S1", "A", "B", "C", "D", "R", "R'"},
		Rules: parseRules(
			"S → a S1 | t R", "S1 → b C B", "A → b C", "B → c A", "C → d D",
			"D → f", "R → m | m R'", "R' → m | m R'",
		),
		Start: "S",
	}
}

// ─── Проверки формы ───────────────────────────────────────────────────────────

// IsChomsky проверяет нормальную форму Хомского: A → BC или A → a
// (S → ε не нужно — пустая цепочка языку не принадлежит).
func (g *Grammar) IsChomsky() bool {
	for _, r := range g.Rules {
		switch {
		case len(r.Right) == 1 && g.IsTerminal(r.Right[0]):
		case len(r.Right) == 2 && !g.IsTerminal(r.Right[0]) && !g.IsTerminal(r.Right[1]):
		default:
			return false
		}
	}
	return true
}

// IsGreibach проверяет нормальную форму Грейбах: A → aα, α ∈ N*.
func (g *Grammar) IsGreibach() bool {
	for _, r := range g.Rules {
		if len(r.Right) == 0 || !g.IsTerminal(r.Right[0]) {
			return false
		}
		for _, x := range r.Right[1:] {
			if g.IsTerminal(x) {
				return false
			}
		}
	}
	return true
}

// ─── Порождение языка ─────────────────────────────────────────────────────────

// Language возвращает все цепочки языка L(G) длины не больше maxLen.
// Перебираются левые выводы; сентенциальная форма отбрасывается, если даже
// при кратчайших выводах из её нетерминалов цепочка получится длиннее maxLen
// (или если в ней есть непроизводящий нетерминал).
func (g *Grammar) Language(maxLen int) []string {
	minLen := g.minYield()
	cost := func(form []string) int {
		n := 0
		for _, x := range form {
			if g.IsTerminal(x) {
				n++
			} else if m, ok := minLen[x]; ok {
				n += m
			} else {
				return maxLen + 1 // непроизводящий символ
			}
		}
		return n
	}

	words := map[string]bool{}
	seen := map[string]bool{}
	stack := [][]string{{g.Start}}
	for len(stack) > 0 {
		form := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		key := strings.Join(form, " ")
		if seen[key] || cost(form) > maxLen {
			continue
		}
		seen[key] = true

		i := 0
		for i < len(form) && g.IsTerminal(form[i]) {
			i++
		}
		if i == len(form) {
			words[strings.Join(form, "")] = true
			continue
		}
		for _, r := range g.Rules {
			if r.Left != form[i] {
				continue
			}
			next := append(append(append([]string{}, form[:i]...), r.Right...), form[i+1:]...)
			stack = append(stack, next)
		}
	}

	out := make([]string, 0, len(words))
	for w := range words {
		out = append(out, w)
	}
	sort.Strings(out)
	return out
}

// minYield вычисляет для каждого производящего нетерминала длину кратчайшей
// выводимой из него терминальной цепочки. Непроизводящих нетерминалов в
// результате нет — это тот же итерационный алгоритм, что и поиск множества Vp.
func (g *Grammar) minYield() map[string]int {
	minLen := map[string]int{}
	for changed := true; changed; {
		changed = false
		for _, r := range g.Rules {
			n, ok := 0, true
			for _, x := range r.Right {
				if g.IsTerminal(x) {
					n++
				} else if m, found := minLen[x]; found {
					n += m
				} else {
					ok = false
					break
				}
			}
			if old, found := minLen[r.Left]; ok && (!found || n < old) {
				minLen[r.Left] = n
				changed = true
			}
		}
	}
	return minLen
}
