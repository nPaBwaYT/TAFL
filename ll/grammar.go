package main

import (
	"slices"
	"strings"
)

// ─── КС-грамматика ────────────────────────────────────────────────────────────

// Eps — запись пустой цепочки ε. В таблице M этим же символом помечен столбец
// «конец входной цепочки», как в методических материалах курса.
const Eps = "ε"

// Bottom — маркер дна магазина.
const Bottom = "⊥"

// Rule — правило A → α. Символы правой части хранятся по отдельности,
// потому что нетерминалы бывают многосимвольными (R'). Пустая правая часть
// означает ε-правило.
type Rule struct {
	Left  string
	Right []string
}

// RightString — правая часть правила одной строкой (ε для пустой).
func (r Rule) RightString() string {
	if len(r.Right) == 0 {
		return Eps
	}
	return strings.Join(r.Right, "")
}

func (r Rule) String() string { return r.Left + " → " + r.RightString() }

// Grammar — КС-грамматика G = (T, N, P, S). Правила нумеруются с единицы
// в порядке среза Rules: правило Rules[i] — это p(i+1).
type Grammar struct {
	Name         string
	Terminals    []string
	Nonterminals []string
	Rules        []Rule
	Start        string
}

// IsTerminal сообщает, является ли символ терминалом грамматики.
func (g *Grammar) IsTerminal(x string) bool { return slices.Contains(g.Terminals, x) }

// IsNonterminal сообщает, является ли символ нетерминалом грамматики.
func (g *Grammar) IsNonterminal(x string) bool { return slices.Contains(g.Nonterminals, x) }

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

// ReducedGrammar — приведённая грамматика G5 из части 2 курсового проекта
// (раздел 8.3 сводного отчёта). С неё начинается часть 3.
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

// ─── Левая факторизация ───────────────────────────────────────────────────────

// FactorStep — одна замена при левой факторизации: альтернативы нетерминала
// Left с общим префиксом Prefix заменены правилом Left → Prefix·New.
type FactorStep struct {
	Left     string
	Prefix   []string
	Suffixes [][]string // остатки альтернатив после префикса; пустой — ε
	New      string     // нетерминал для остатков
	Reused   bool       // New уже был введён на предыдущем шаге с теми же остатками
}

// LeftFactor выполняет левую факторизацию: для нетерминала A находится самый
// длинный префикс α, общий для двух или более альтернатив, и правила
// A → αβ1 | … | αβn заменяются на A → αA', A' → β1 | … | βn. Так повторяется,
// пока никакие две альтернативы одного нетерминала не начинаются одинаково.
//
// Если остатки β1…βn в точности совпадают с правыми частями уже введённого
// нового нетерминала, он используется повторно: у двух нетерминалов были бы
// одинаковые правила, то есть один и тот же язык.
//
// Правило A → αA' встаёт на место первой из заменённых альтернатив, правила
// A' добавляются в конец, ε-альтернатива — последней.
func LeftFactor(g *Grammar, name string) (*Grammar, []FactorStep) {
	out := &Grammar{
		Name:         name,
		Terminals:    slices.Clone(g.Terminals),
		Nonterminals: slices.Clone(g.Nonterminals),
		Rules:        slices.Clone(g.Rules),
		Start:        g.Start,
	}
	var steps []FactorStep
	introduced := map[string]string{} // ключ набора остатков → нетерминал

	for changed := true; changed; {
		changed = false
		for _, a := range out.Nonterminals {
			idx := out.alternatives(a)
			prefix := longestCommonPrefix(out.Rules, idx)
			if prefix == nil {
				continue
			}
			// все альтернативы A с этим префиксом
			var group []int
			for _, k := range idx {
				if hasPrefix(out.Rules[k].Right, prefix) {
					group = append(group, k)
				}
			}
			var suffixes [][]string
			for _, k := range group {
				suffixes = append(suffixes, out.Rules[k].Right[len(prefix):])
			}
			slices.SortStableFunc(suffixes, func(x, y []string) int {
				return boolInt(len(x) == 0) - boolInt(len(y) == 0)
			})
			key := suffixKey(suffixes)
			step := FactorStep{Left: a, Prefix: prefix, Suffixes: suffixes}
			if n, ok := introduced[key]; ok {
				step.New, step.Reused = n, true
			} else {
				step.New = out.freshName()
				introduced[key] = step.New
				out.Nonterminals = append(out.Nonterminals, step.New)
				for _, s := range suffixes {
					out.Rules = append(out.Rules, Rule{Left: step.New, Right: s})
				}
			}
			out.Rules[group[0]] = Rule{Left: a, Right: append(slices.Clone(prefix), step.New)}
			for _, k := range slices.Backward(group[1:]) {
				out.Rules = slices.Delete(out.Rules, k, k+1)
			}
			steps = append(steps, step)
			changed = true
			break
		}
	}
	return out, steps
}

// alternatives возвращает индексы правил нетерминала a.
func (g *Grammar) alternatives(a string) []int {
	var idx []int
	for i, r := range g.Rules {
		if r.Left == a {
			idx = append(idx, i)
		}
	}
	return idx
}

// longestCommonPrefix возвращает самый длинный непустой префикс, общий для
// правых частей хотя бы двух правил из idx (nil, если такого нет).
func longestCommonPrefix(rules []Rule, idx []int) (prefix []string) {
	for x, i := range idx {
		for _, j := range idx[x+1:] {
			if p := commonPrefix(rules[i].Right, rules[j].Right); len(p) > len(prefix) {
				prefix = p
			}
		}
	}
	return prefix
}

func commonPrefix(x, y []string) []string {
	n := 0
	for n < len(x) && n < len(y) && x[n] == y[n] {
		n++
	}
	if n == 0 {
		return nil
	}
	return slices.Clone(x[:n])
}

func hasPrefix(x, p []string) bool { return len(x) >= len(p) && slices.Equal(x[:len(p)], p) }

func suffixKey(suffixes [][]string) string {
	parts := make([]string, len(suffixes))
	for i, s := range suffixes {
		parts[i] = strings.Join(s, " ")
	}
	return strings.Join(parts, " | ")
}

// freshName — первое имя из K, L, M, … не занятое символом грамматики.
func (g *Grammar) freshName() string {
	for c := 'K'; c <= 'Z'; c++ {
		if s := string(c); !g.IsTerminal(s) && !g.IsNonterminal(s) {
			return s
		}
	}
	panic("закончились имена для новых нетерминалов")
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
