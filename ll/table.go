package main

import (
	"fmt"
	"slices"
	"strings"
)

// ─── Управляющая таблица M ────────────────────────────────────────────────────

// Kind — вид элемента управляющей таблицы.
type Kind int

const (
	Error  Kind = iota // ОШИБКА
	Expand             // (β, i): заменить верхний символ магазина правой частью правила i
	Pop                // ВЫБРОС
	Accept             // ДОПУСК
)

// Entry — элемент таблицы M(X, a).
type Entry struct {
	Kind Kind
	Rule int // номер правила с единицы для Expand
}

// Table — управляющая таблица M LL(1)-анализатора, заданная на множестве
// (N ∪ T ∪ {⊥}) × (T ∪ {ε}).
type Table struct {
	G    *Grammar
	Sets *Sets
	// cells хранит для каждой клетки (A, a) с нетерминалом A все правила,
	// попавшие в неё по алгоритму. Больше одного правила — конфликт:
	// грамматика не LL(1).
	cells map[[2]string][]int
}

// BuildTable строит таблицу M по алгоритму из методических материалов:
//  1. если A → β — правило с номером i, то M(A, a) = (β, i) для всех
//     a ≠ ε из FIRST(β); если ε ∈ FIRST(β), то M(A, b) = (β, i) для всех
//     b ∈ FOLLOW(A) (b = ε означает конец цепочки);
//  2. M(a, a) = ВЫБРОС для всех a ∈ T;
//  3. M(⊥, ε) = ДОПУСК;
//  4. остальные клетки — ОШИБКА.
//
// Шаги 2–4 не зависят от правил и вычисляются в методе Get. Таблица строится
// и для грамматики, не являющейся LL(1); конфликты возвращает Conflicts.
func BuildTable(g *Grammar) *Table {
	t := &Table{G: g, Sets: ComputeSets(g), cells: map[[2]string][]int{}}
	for i, r := range g.Rules {
		for _, a := range t.Sets.predict(r).Sorted(g.Terminals) {
			key := [2]string{r.Left, a}
			t.cells[key] = append(t.cells[key], i+1)
		}
	}
	return t
}

// Conflict — клетка таблицы, в которую попало несколько правил.
type Conflict struct {
	Row, Col string
	Rules    []int
}

// Conflicts возвращает все кратно определённые клетки в порядке строк и столбцов.
func (t *Table) Conflicts() []Conflict {
	var out []Conflict
	for _, a := range t.G.Nonterminals {
		for _, x := range t.G.Columns() {
			if rules := t.cells[[2]string{a, x}]; len(rules) > 1 {
				out = append(out, Conflict{Row: a, Col: x, Rules: slices.Clone(rules)})
			}
		}
	}
	return out
}

// Get возвращает M(X, a). Для неизвестного символа входа — ОШИБКА.
func (t *Table) Get(x, a string) Entry {
	switch {
	case t.G.IsNonterminal(x):
		if rules := t.cells[[2]string{x, a}]; len(rules) > 0 {
			return Entry{Kind: Expand, Rule: rules[0]}
		}
	case t.G.IsTerminal(x) && x == a:
		return Entry{Kind: Pop}
	case x == Bottom && a == Eps:
		return Entry{Kind: Accept}
	}
	return Entry{Kind: Error}
}

// Rows — строки таблицы: нетерминалы, терминалы, ⊥.
func (t *Table) Rows() []string {
	return append(append(slices.Clone(t.G.Nonterminals), t.G.Terminals...), Bottom)
}

// Format — запись элемента таблицы так, как она приводится в отчёте.
func (t *Table) Format(e Entry) string {
	switch e.Kind {
	case Expand:
		return fmt.Sprintf("(%s, %d)", t.G.Rules[e.Rule-1].RightString(), e.Rule)
	case Pop:
		return "ВЫБРОС"
	case Accept:
		return "ДОПУСК"
	}
	return "ОШИБКА"
}

// String печатает таблицу; пустая клетка означает ОШИБКУ.
func (t *Table) String() string {
	cols := t.G.Columns()
	cell := func(x, a string) string {
		if rules := t.cells[[2]string{x, a}]; len(rules) > 1 {
			parts := make([]string, len(rules))
			for i, n := range rules {
				parts[i] = t.Format(Entry{Kind: Expand, Rule: n})
			}
			return strings.Join(parts, " ")
		}
		if e := t.Get(x, a); e.Kind != Error {
			return t.Format(e)
		}
		return ""
	}
	width := 2
	for _, x := range t.Rows() {
		for _, a := range cols {
			width = max(width, len([]rune(cell(x, a))))
		}
	}
	pad := func(s string, w int) string { return s + strings.Repeat(" ", w-len([]rune(s))) }

	var b strings.Builder
	head := pad("", 4)
	for _, a := range cols {
		head += " " + pad(a, width)
	}
	b.WriteString(strings.TrimRight(head, " ") + "\n")
	for _, x := range t.Rows() {
		line := pad(x, 4)
		for _, a := range cols {
			line += " " + pad(cell(x, a), width)
		}
		b.WriteString(strings.TrimRight(line, " ") + "\n")
	}
	return strings.TrimRight(b.String(), "\n")
}
