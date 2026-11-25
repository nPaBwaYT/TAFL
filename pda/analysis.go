package main

import "sort"

// ─── Итерационные алгоритмы части 2 ───────────────────────────────────────────
//
// Функции возвращают все промежуточные множества V1, V2, …, чтобы тест
// сверил их с выкладками в отчёте (разделы 2.2–2.4 и 3.1).

// Set — множество символов, печатается в отсортированном виде.
type Set map[string]bool

func (s Set) Sorted() []string {
	out := make([]string, 0, len(s))
	for x := range s {
		out = append(out, x)
	}
	sort.Strings(out)
	return out
}

func (s Set) clone() Set {
	c := Set{}
	for x := range s {
		c[x] = true
	}
	return c
}

// ProductiveSteps строит множества производящих нетерминалов:
// Vp(i) = Vp(i−1) ∪ {A | A → α ∈ P, α ∈ (T ∪ Vp(i−1))*}.
// Последний элемент — неподвижная точка Vp.
func (g *Grammar) ProductiveSteps() []Set {
	cur := Set{}
	var steps []Set
	for {
		next := cur.clone()
		for _, r := range g.Rules {
			ok := true
			for _, x := range r.Right {
				if !g.IsTerminal(x) && !cur[x] {
					ok = false
					break
				}
			}
			if ok {
				next[r.Left] = true
			}
		}
		if len(next) == len(cur) {
			return steps
		}
		steps = append(steps, next)
		cur = next
	}
}

// ReachableSteps строит множества достижимых символов:
// Vr(0) = {S}, Vr(i) = Vr(i−1) ∪ {X | A → αXβ ∈ P, A ∈ Vr(i−1)}.
func (g *Grammar) ReachableSteps() []Set {
	cur := Set{g.Start: true}
	steps := []Set{cur}
	for {
		next := cur.clone()
		for _, r := range g.Rules {
			if cur[r.Left] {
				for _, x := range r.Right {
					next[x] = true
				}
			}
		}
		if len(next) == len(cur) {
			return steps
		}
		steps = append(steps, next)
		cur = next
	}
}

// NullableSteps строит множества укорачивающих нетерминалов:
// Vε(0) = {A | A → ε}, Vε(i) = Vε(i−1) ∪ {A | A → B1…Bk, все Bj ∈ Vε(i−1)}.
func (g *Grammar) NullableSteps() []Set {
	cur := Set{}
	for _, r := range g.Rules {
		if len(r.Right) == 0 {
			cur[r.Left] = true
		}
	}
	steps := []Set{cur}
	for {
		next := cur.clone()
		for _, r := range g.Rules {
			ok := len(r.Right) > 0
			for _, x := range r.Right {
				if !cur[x] {
					ok = false
					break
				}
			}
			if ok {
				next[r.Left] = true
			}
		}
		if len(next) == len(cur) {
			return steps
		}
		steps = append(steps, next)
		cur = next
	}
}

// ChainPairs находит все цепные пары (A, B), A ≠ B, такие что A ⇒* B
// только по цепным правилам. Пары (A, A) подразумеваются.
func (g *Grammar) ChainPairs() [][2]string {
	pairs := map[[2]string]bool{}
	for _, n := range g.Nonterminals {
		pairs[[2]string{n, n}] = true
	}
	for changed := true; changed; {
		changed = false
		for p := range pairs {
			for _, r := range g.Rules {
				if r.Left == p[1] && len(r.Right) == 1 && !g.IsTerminal(r.Right[0]) {
					q := [2]string{p[0], r.Right[0]}
					if !pairs[q] {
						pairs[q] = true
						changed = true
					}
				}
			}
		}
	}
	var out [][2]string
	for p := range pairs {
		if p[0] != p[1] {
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i][0]+out[i][1] < out[j][0]+out[j][1] })
	return out
}
