package main

import (
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// Язык варианта: L = {abdfcbdf} ∪ {t·mⁿ | n ≥ 1}.
var language = regexp.MustCompile(`^(abdfcbdf|tm+)$`)

// Промежуточные грамматики из отчёта.
func stepGrammar(name string, nonterminals []string, rules ...string) *Grammar {
	return &Grammar{
		Name:         name,
		Terminals:    []string{"a", "b", "c", "d", "f", "h", "m", "t"},
		Nonterminals: nonterminals,
		Rules:        parseRules(rules...),
		Start:        "S",
	}
}

var (
	// G1 — без непроизводящих символов (раздел 7.2).
	g1 = stepGrammar("G1", strings.Fields("S A B C D G W R"),
		"S → a A B | t R", "A → b C", "C → d D", "D → G", "G → f", "B → c A W", "W → ε", "R → R m | m")
	// G2 — без недостижимых символов (раздел 7.3): правила те же, из T ушёл h.
	// G3 — без ε-правил (раздел 7.4).
	g3 = stepGrammar("G3", strings.Fields("S A B C D G R"),
		"S → a A B | t R", "A → b C", "C → d D", "D → G", "G → f", "B → c A", "R → R m | m")
	// G4 — без цепных правил (раздел 8.1).
	g4 = stepGrammar("G4", strings.Fields("S A B C D R"),
		"S → a A B | t R", "A → b C", "C → d D", "D → f", "B → c A", "R → R m | m")
)

func sets(steps []Set) [][]string {
	out := make([][]string, len(steps))
	for i, s := range steps {
		out[i] = s.Sorted()
	}
	return out
}

// TestReductionSteps сверяет промежуточные множества с отчётом.
func TestReductionSteps(t *testing.T) {
	check := func(what string, got, want [][]string) {
		t.Helper()
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s:\n got  %v\n want %v", what, got, want)
		}
	}
	check("Vp", sets(SourceGrammar().ProductiveSteps()), [][]string{
		{"G", "R", "W"},
		{"D", "G", "R", "S", "W"},
		{"C", "D", "G", "R", "S", "W"},
		{"A", "C", "D", "G", "R", "S", "W"},
		{"A", "B", "C", "D", "G", "R", "S", "W"},
	})
	check("Vr", sets(g1.ReachableSteps()), [][]string{
		{"S"},
		{"A", "B", "R", "S", "a", "t"},
		{"A", "B", "C", "R", "S", "W", "a", "b", "c", "m", "t"},
		{"A", "B", "C", "D", "R", "S", "W", "a", "b", "c", "d", "m", "t"},
		{"A", "B", "C", "D", "G", "R", "S", "W", "a", "b", "c", "d", "m", "t"},
		{"A", "B", "C", "D", "G", "R", "S", "W", "a", "b", "c", "d", "f", "m", "t"},
	})
	check("Vε", sets(g1.NullableSteps()), [][]string{{"W"}})
	if got := g3.ChainPairs(); !reflect.DeepEqual(got, [][2]string{{"D", "G"}}) {
		t.Errorf("цепные пары G3: %v", got)
	}
	if got := g4.ChainPairs(); len(got) != 0 {
		t.Errorf("в G4 остались цепные пары: %v", got)
	}
}

// TestEquivalence проверяет, что все преобразования сохранили язык:
// цепочки длины ≤ 14 у всех грамматик совпадают с L.
func TestEquivalence(t *testing.T) {
	const maxLen = 14
	var want []string
	want = append(want, "abdfcbdf")
	for n := 1; n < maxLen; n++ {
		want = append(want, "t"+strings.Repeat("m", n))
	}
	for _, g := range []*Grammar{SourceGrammar(), g1, g3, g4, ReducedGrammar(), ChomskyGrammar(), GreibachGrammar()} {
		got := g.Language(maxLen)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("L(%s) ≠ L: %v", g.Name, got)
		}
	}
}

// TestNormalForms проверяет выводы раздела 9 о форме грамматик.
func TestNormalForms(t *testing.T) {
	cases := []struct {
		g                 *Grammar
		chomsky, greibach bool
	}{
		{SourceGrammar(), false, false},
		{g4, false, false},
		{ReducedGrammar(), false, true},
		{ChomskyGrammar(), true, false},
		{GreibachGrammar(), false, true},
	}
	for _, c := range cases {
		if c.g.IsChomsky() != c.chomsky || c.g.IsGreibach() != c.greibach {
			t.Errorf("%s: НФХ=%v НФГ=%v, ожидалось %v %v",
				c.g.Name, c.g.IsChomsky(), c.g.IsGreibach(), c.chomsky, c.greibach)
		}
	}
}

// TestPDAExhaustive перебирает ВСЕ цепочки длины 0…8 над алфавитом
// {a, b, c, d, f, m, t} (≈ 6,7 млн) и сравнивает ответы обоих автоматов с L.
func TestPDAExhaustive(t *testing.T) {
	g := ReducedGrammar()
	m1 := FromGrammar(g)
	m2, err := FromGreibach(g)
	if err != nil {
		t.Fatal(err)
	}
	maxLen := 8
	if testing.Short() {
		maxLen = 6
	}
	alpha := []byte("abcdfmt")
	buf := make([]byte, 0, maxLen)
	count := 0
	var rec func()
	rec = func() {
		s := string(buf)
		count++
		want := language.MatchString(s)
		if m1.Accepts(s) != want || m2.Accepts(s) != want {
			t.Fatalf("расхождение на %q: M1=%v M2=%v, L=%v", s, m1.Accepts(s), m2.Accepts(s), want)
		}
		if len(buf) == maxLen {
			return
		}
		for _, c := range alpha {
			buf = append(buf, c)
			rec()
			buf = buf[:len(buf)-1]
		}
	}
	rec()
	t.Logf("проверено цепочек: %d", count)

	for _, s := range []string{"t" + strings.Repeat("m", 200), "abdfcbdfm", "tmmmmmmmmmmmmmmmmmmmmmmmmmmmmmma"} {
		if m1.Accepts(s) != language.MatchString(s) || m2.Accepts(s) != language.MatchString(s) {
			t.Errorf("расхождение на %q", s)
		}
	}
}

// TestTraces фиксирует последовательности тактов, приведённые в отчёте.
func TestTraces(t *testing.T) {
	g := ReducedGrammar()
	m1 := FromGrammar(g)
	m2, _ := FromGreibach(g)
	cases := []struct {
		m     *PDA
		input string
		moves []int
	}{
		{m1, "abdfcbdf", []int{1, 11, 3, 12, 5, 14, 6, 15, 4, 13, 3, 12, 5, 14, 6, 15}},
		{m1, "tmm", []int{2, 17, 8, 16, 9, 16}},
		{m2, "abdfcbdf", []int{1, 3, 5, 6, 4, 3, 5, 6}},
		{m2, "tmm", []int{2, 8, 9}},
	}
	for _, c := range cases {
		steps, ok := c.m.Run(c.input)
		if !ok {
			t.Fatalf("%s не допустил %q", c.m.Name, c.input)
		}
		var moves []int
		for _, s := range steps[1:] {
			moves = append(moves, s.N)
		}
		if !reflect.DeepEqual(moves, c.moves) {
			t.Errorf("%s на %q: такты %v, ожидалось %v", c.m.Name, c.input, moves, c.moves)
		}
	}
}
