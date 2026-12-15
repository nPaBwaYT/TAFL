package main

import (
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// Язык варианта: L = {abdfcbdf} ∪ {t·mⁿ | n ≥ 1} (раздел 7.1 сводного отчёта).
var language = regexp.MustCompile(`^(abdfcbdf|tm+)$`)

func factored(t *testing.T) *Table {
	t.Helper()
	gl, _ := LeftFactor(ReducedGrammar(), "GL")
	tab := BuildTable(gl)
	if c := tab.Conflicts(); len(c) > 0 {
		t.Fatalf("GL не LL(1): %v", c)
	}
	return tab
}

// TestG5NotLL1: у G5 ровно два конфликта — правила R и R' начинаются с m.
func TestG5NotLL1(t *testing.T) {
	got := BuildTable(ReducedGrammar()).Conflicts()
	want := []Conflict{{"R", "m", []int{7, 8}}, {"R'", "m", []int{9, 10}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("конфликты G5:\n got  %v\n want %v", got, want)
	}
	v := ComputeSets(ReducedGrammar()).CheckLL1()
	if len(v) != 2 || v[0].Rule1 != 7 || v[0].Rule2 != 8 || v[1].Rule1 != 9 || v[1].Rule2 != 10 {
		t.Errorf("нарушения условия LL(1): %v", v)
	}
}

// TestFactoring сверяет грамматику GL с отчётом.
func TestFactoring(t *testing.T) {
	gl, steps := LeftFactor(ReducedGrammar(), "GL")
	var got []string
	for _, r := range gl.Rules {
		got = append(got, r.String())
	}
	want := []string{
		"S → aAB", "S → tR", "A → bC", "B → cA", "C → dD", "D → f",
		"R → mK", "R' → mK", "K → R'", "K → ε",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("правила GL:\n got  %v\n want %v", got, want)
	}
	if strings.Join(gl.Nonterminals, " ") != "S A B C D R R' K" {
		t.Errorf("нетерминалы GL: %v", gl.Nonterminals)
	}
	if len(steps) != 2 || steps[0].Left != "R" || steps[0].Reused || steps[1].Left != "R'" || !steps[1].Reused {
		t.Errorf("шаги факторизации: %+v", steps)
	}
	if v := ComputeSets(gl).CheckLL1(); len(v) > 0 {
		t.Errorf("GL нарушает условие LL(1): %v", v)
	}
}

// TestFirstFollow сверяет множества с таблицей отчёта.
func TestFirstFollow(t *testing.T) {
	s := factored(t).Sets
	want := map[string][2]string{
		"S": {"{a, t}", "{ε}"}, "A": {"{b}", "{c, ε}"}, "B": {"{c}", "{ε}"},
		"C": {"{d}", "{c, ε}"}, "D": {"{f}", "{c, ε}"}, "R": {"{m}", "{ε}"},
		"R'": {"{m}", "{ε}"}, "K": {"{m, ε}", "{ε}"},
	}
	for a, w := range want {
		if f, fo := s.FormatSet(s.First[a]), s.FormatSet(s.Follow[a]); f != w[0] || fo != w[1] {
			t.Errorf("%s: FIRST=%s FOLLOW=%s, ожидалось %s %s", a, f, fo, w[0], w[1])
		}
	}
}

// TestTable сверяет все клетки таблицы M с отчётом; остальные — ОШИБКА.
func TestTable(t *testing.T) {
	tab := factored(t)
	want := map[[2]string]string{
		{"S", "a"}: "(aAB, 1)", {"S", "t"}: "(tR, 2)", {"A", "b"}: "(bC, 3)",
		{"B", "c"}: "(cA, 4)", {"C", "d"}: "(dD, 5)", {"D", "f"}: "(f, 6)",
		{"R", "m"}: "(mK, 7)", {"R'", "m"}: "(mK, 8)", {"K", "m"}: "(R', 9)",
		{"K", "ε"}: "(ε, 10)", {"⊥", "ε"}: "ДОПУСК",
	}
	for _, x := range tab.G.Terminals {
		want[[2]string{x, x}] = "ВЫБРОС"
	}
	filled := 0
	for _, x := range tab.Rows() {
		for _, a := range tab.G.Columns() {
			got := tab.Format(tab.Get(x, a))
			w, ok := want[[2]string{x, a}]
			if !ok {
				w = "ОШИБКА"
			} else {
				filled++
			}
			if got != w {
				t.Errorf("M(%s, %s) = %s, ожидалось %s", x, a, got, w)
			}
		}
	}
	if filled != len(want) {
		t.Errorf("заполнено %d клеток из %d", filled, len(want))
	}
}

// TestExhaustive перебирает ВСЕ цепочки длины 0…8 над алфавитом
// {a, b, c, d, f, m, t} (≈ 6,7 млн) и сравнивает ответ анализатора с L.
func TestExhaustive(t *testing.T) {
	tab := factored(t)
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
		if got, want := tab.Accepts(s), language.MatchString(s); got != want {
			t.Fatalf("расхождение на %q: анализатор %v, L %v", s, got, want)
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

	for _, s := range []string{"t" + strings.Repeat("m", 1000), "abdfcbdfm", "tmmmmmmmmmmmmmmmma", "abdfcbdx", "x"} {
		if tab.Accepts(s) != language.MatchString(s) {
			t.Errorf("расхождение на %q", s)
		}
	}
}

// TestTraces фиксирует такты разбора, приведённые в отчёте, и проверяет,
// что выход анализатора — левый разбор: по нему восстанавливается вывод
// исходной цепочки.
func TestTraces(t *testing.T) {
	tab := factored(t)
	cases := []struct {
		w        string
		accepted bool
		configs  []string
		deriv    string
	}{
		{"abdfcbdf", true, []string{
			"(abdfcbdf, S⊥, ε)", "(abdfcbdf, aAB⊥, 1)", "(bdfcbdf, AB⊥, 1)",
			"(bdfcbdf, bCB⊥, 1 3)", "(dfcbdf, CB⊥, 1 3)", "(dfcbdf, dDB⊥, 1 3 5)",
			"(fcbdf, DB⊥, 1 3 5)", "(fcbdf, fB⊥, 1 3 5 6)", "(cbdf, B⊥, 1 3 5 6)",
			"(cbdf, cA⊥, 1 3 5 6 4)", "(bdf, A⊥, 1 3 5 6 4)", "(bdf, bC⊥, 1 3 5 6 4 3)",
			"(df, C⊥, 1 3 5 6 4 3)", "(df, dD⊥, 1 3 5 6 4 3 5)", "(f, D⊥, 1 3 5 6 4 3 5)",
			"(f, f⊥, 1 3 5 6 4 3 5 6)", "(ε, ⊥, 1 3 5 6 4 3 5 6)",
		}, "S ⇒1 aAB ⇒3 abCB ⇒5 abdDB ⇒6 abdfB ⇒4 abdfcA ⇒3 abdfcbC ⇒5 abdfcbdD ⇒6 abdfcbdf"},
		{"tmm", true, []string{
			"(tmm, S⊥, ε)", "(tmm, tR⊥, 2)", "(mm, R⊥, 2)", "(mm, mK⊥, 2 7)",
			"(m, K⊥, 2 7)", "(m, R'⊥, 2 7 9)", "(m, mK⊥, 2 7 9 8)", "(ε, K⊥, 2 7 9 8)",
			"(ε, ⊥, 2 7 9 8 10)",
		}, "S ⇒2 tR ⇒7 tmK ⇒9 tmR' ⇒8 tmmK ⇒10 tmm"},
		{"abdf", false, []string{
			"(abdf, S⊥, ε)", "(abdf, aAB⊥, 1)", "(bdf, AB⊥, 1)", "(bdf, bCB⊥, 1 3)",
			"(df, CB⊥, 1 3)", "(df, dDB⊥, 1 3 5)", "(f, DB⊥, 1 3 5)", "(f, fB⊥, 1 3 5 6)",
			"(ε, B⊥, 1 3 5 6)",
		}, ""},
		{"tmt", false, []string{
			"(tmt, S⊥, ε)", "(tmt, tR⊥, 2)", "(mt, R⊥, 2)", "(mt, mK⊥, 2 7)", "(t, K⊥, 2 7)",
		}, ""},
	}
	for _, c := range cases {
		res := tab.Parse(c.w)
		var got []string
		for _, s := range res.Steps {
			got = append(got, s.String())
		}
		if res.Accepted != c.accepted || !reflect.DeepEqual(got, c.configs) {
			t.Errorf("%s: допуск %v, конфигурации\n got  %v\n want %v", c.w, res.Accepted, got, c.configs)
			continue
		}
		if !c.accepted {
			continue
		}
		pi := res.Steps[len(res.Steps)-1].Output
		d, err := tab.G.LeftDerivation(pi)
		if err != nil || d != c.deriv || !strings.HasSuffix(d, " "+c.w) {
			t.Errorf("%s: левый вывод %q (%v), ожидался %q", c.w, d, err, c.deriv)
		}
	}
}
