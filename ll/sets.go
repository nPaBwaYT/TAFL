package main

import (
	"slices"
	"strings"
)

// ─── Множества FIRST и FOLLOW ─────────────────────────────────────────────────

// Set — множество символов.
type Set map[string]bool

// Add добавляет элементы и сообщает, изменилось ли множество.
func (s Set) Add(xs ...string) bool {
	changed := false
	for _, x := range xs {
		if !s[x] {
			s[x] = true
			changed = true
		}
	}
	return changed
}

// Sorted возвращает элементы в порядке order; ε — в конце.
func (s Set) Sorted(order []string) []string {
	var out []string
	for _, x := range order {
		if s[x] {
			out = append(out, x)
		}
	}
	if s[Eps] {
		out = append(out, Eps)
	}
	return out
}

// Sets — множества FIRST и FOLLOW для всех нетерминалов грамматики.
type Sets struct {
	g      *Grammar
	First  map[string]Set
	Follow map[string]Set
}

// ComputeSets строит FIRST и FOLLOW итерационно до неподвижной точки.
//
// FIRST(A) — терминалы, с которых начинаются цепочки, выводимые из A,
// и ε, если A ⇒* ε. FOLLOW(A) — терминалы, которые могут стоять
// непосредственно справа от A в сентенциальной форме, и ε, если A может
// оказаться в конце сентенциальной формы (справа от A — конец цепочки).
func ComputeSets(g *Grammar) *Sets {
	s := &Sets{g: g, First: map[string]Set{}, Follow: map[string]Set{}}
	for _, a := range g.Nonterminals {
		s.First[a], s.Follow[a] = Set{}, Set{}
	}

	for changed := true; changed; {
		changed = false
		for _, r := range g.Rules {
			if s.First[r.Left].Add(s.FirstOf(r.Right).Sorted(g.Terminals)...) {
				changed = true
			}
		}
	}

	s.Follow[g.Start].Add(Eps)
	for changed := true; changed; {
		changed = false
		for _, r := range g.Rules {
			for i, x := range r.Right {
				if !g.IsNonterminal(x) {
					continue
				}
				rest := s.FirstOf(r.Right[i+1:])
				for y := range rest {
					if y != Eps && s.Follow[x].Add(y) {
						changed = true
					}
				}
				// β ⇒* ε: за X может идти то же, что за A
				if rest[Eps] && s.Follow[x].Add(s.Follow[r.Left].Sorted(g.Terminals)...) {
					changed = true
				}
			}
		}
	}
	return s
}

// FirstOf — FIRST цепочки α: FIRST первого символа без ε, затем, пока
// символы могут порождать ε, — FIRST следующих. ε ∈ FIRST(α), если
// все символы α порождают ε (в частности, при α = ε).
func (s *Sets) FirstOf(alpha []string) Set {
	out := Set{}
	for _, x := range alpha {
		if s.g.IsTerminal(x) {
			out.Add(x)
			return out
		}
		for y := range s.First[x] {
			if y != Eps {
				out.Add(y)
			}
		}
		if !s.First[x][Eps] {
			return out
		}
	}
	out.Add(Eps)
	return out
}

// FormatSet печатает множество в виде {a, b, ε}.
func (s *Sets) FormatSet(set Set) string {
	return "{" + strings.Join(set.Sorted(s.g.Terminals), ", ") + "}"
}

// ─── Условие LL(1) ────────────────────────────────────────────────────────────

// LL1Violation — нарушение условия LL(1) для пары альтернатив нетерминала.
type LL1Violation struct {
	Left         string
	Rule1, Rule2 int // номера правил с единицы
	Common       []string
}

// CheckLL1 проверяет условие LL(1) для каждой пары альтернатив A → α | β:
// FIRST(α) ∩ FIRST(β) = ∅, а если β ⇒* ε, то и FIRST(α) ∩ FOLLOW(A) = ∅.
func (s *Sets) CheckLL1() []LL1Violation {
	var out []LL1Violation
	for i, r1 := range s.g.Rules {
		for j := i + 1; j < len(s.g.Rules); j++ {
			r2 := s.g.Rules[j]
			if r2.Left != r1.Left {
				continue
			}
			f1, f2 := s.predict(r1), s.predict(r2)
			var common []string
			for _, x := range f1.Sorted(s.g.Terminals) {
				if f2[x] {
					common = append(common, x)
				}
			}
			if len(common) > 0 {
				out = append(out, LL1Violation{Left: r1.Left, Rule1: i + 1, Rule2: j + 1, Common: common})
			}
		}
	}
	return out
}

// predict — символы входа (ε — конец цепочки), при которых анализатор
// выбирает правило: FIRST(α) без ε, а если α ⇒* ε, то ещё и FOLLOW(A).
func (s *Sets) predict(r Rule) Set {
	first := s.FirstOf(r.Right)
	out := Set{}
	for x := range first {
		if x != Eps {
			out.Add(x)
		}
	}
	if first[Eps] {
		for x := range s.Follow[r.Left] {
			out.Add(x)
		}
	}
	return out
}

// Columns — столбцы таблицы M: терминалы и ε (конец цепочки).
func (g *Grammar) Columns() []string { return append(slices.Clone(g.Terminals), Eps) }
