package main

import (
	"fmt"
	"strings"
)

// ─── МП-автомат ───────────────────────────────────────────────────────────────

// Move — элемент множества δ(q, x, Z): новое состояние и цепочка γ,
// которая записывается в магазин вместо Z (первый символ γ — новая вершина).
// N — номер перехода, как в отчёте.
type Move struct {
	N    int
	To   string
	Push []string
}

// key — аргумент функции переходов (q, x, Z); x = "" означает ε-такт.
type key struct {
	State, Input, Top string
}

// PDA — МП-автомат M = (Q, Σ, Γ, δ, q0, Z0, F). Цепочка допускается, если
// автомат прочитал её целиком и пришёл в заключительное состояние с пустым
// магазином: (q0, w, Z0) ⊢* (q, ε, ε), q ∈ F.
type PDA struct {
	Name    string
	States  []string
	Input   []string // Σ
	Stack   []string // Γ
	Start   string   // q0
	Bottom  string   // Z0
	Final   []string // F
	delta   map[key][]Move
	keys    []key // порядок аргументов δ для печати таблицы
	nextNum int
}

func newPDA(name string, g *Grammar, stack []string) *PDA {
	return &PDA{
		Name:   name,
		States: []string{"q"},
		Input:  g.Terminals,
		Stack:  stack,
		Start:  "q",
		Bottom: g.Start,
		Final:  []string{"q"},
		delta:  map[key][]Move{},
	}
}

func (m *PDA) add(k key, to string, push []string) {
	if _, ok := m.delta[k]; !ok {
		m.keys = append(m.keys, k)
	}
	m.nextNum++
	m.delta[k] = append(m.delta[k], Move{N: m.nextNum, To: to, Push: push})
}

// FromGrammar строит МП-автомат по КС-грамматике стандартным способом
// (нисходящий разбор, моделирование левого вывода):
//
//	δ(q, ε, A) ∋ (q, α)  для каждого правила A → α  (переходы 1…|P|);
//	δ(q, a, a) = {(q, ε)} для каждого терминала a   (переходы |P|+1…).
func FromGrammar(g *Grammar) *PDA {
	m := newPDA("M1", g, append(append([]string{}, g.Terminals...), g.Nonterminals...))
	for _, r := range g.Rules {
		m.add(key{"q", "", r.Left}, "q", r.Right)
	}
	for _, a := range g.Terminals {
		m.add(key{"q", a, a}, "q", nil)
	}
	return m
}

// FromGreibach строит МП-автомат без ε-тактов по грамматике в нормальной
// форме Грейбах: для правила A → aα — переход δ(q, a, A) ∋ (q, α).
// Каждый такт читает ровно один входной символ.
func FromGreibach(g *Grammar) (*PDA, error) {
	if !g.IsGreibach() {
		return nil, fmt.Errorf("грамматика %s не в нормальной форме Грейбах", g.Name)
	}
	m := newPDA("M2", g, g.Nonterminals)
	for _, r := range g.Rules {
		m.add(key{"q", r.Right[0], r.Left}, "q", r.Right[1:])
	}
	return m, nil
}

// ─── Работа автомата ──────────────────────────────────────────────────────────

// Config — конфигурация (q, x, γ): состояние, непрочитанная часть входа и
// содержимое магазина (Stack[0] — вершина).
type Config struct {
	State string
	Rest  []string
	Stack []string
}

func (c Config) String() string {
	return fmt.Sprintf("(%s, %s, %s)", c.State, join(c.Rest), join(c.Stack))
}

func join(s []string) string {
	if len(s) == 0 {
		return Eps
	}
	return strings.Join(s, "")
}

// Step — такт: номер применённого перехода и полученная конфигурация.
type Step struct {
	N    int
	Conf Config
}

// Run ищет допускающую последовательность тактов (поиск в глубину с
// возвратом — автомат недетерминированный). Возвращает её начиная с
// начальной конфигурации; если цепочка не допускается — самую длинную из
// просмотренных неудачных последовательностей и false.
//
// Отсечение: автоматы построены по грамматике без ε-правил, поэтому каждый
// символ магазина порождает хотя бы один входной символ. Конфигурацию, где
// в магазине символов больше, чем осталось на входе, развивать бесполезно —
// из неё не прийти к (q, ε, ε). Отсечение же гарантирует остановку поиска.
func (m *PDA) Run(input string) ([]Step, bool) {
	rest := strings.Split(input, "")
	start := Config{State: m.Start, Rest: rest, Stack: []string{m.Bottom}}
	path := []Step{{N: 0, Conf: start}}
	var best []Step

	var dfs func(c Config) bool
	dfs = func(c Config) bool {
		if len(path) > len(best) {
			best = append(best[:0:0], path...)
		}
		if len(c.Rest) == 0 && len(c.Stack) == 0 && m.isFinal(c.State) {
			return true
		}
		if len(c.Stack) == 0 || len(c.Stack) > len(c.Rest) {
			return false
		}
		top := c.Stack[0]
		try := func(x string, rest []string) bool {
			for _, mv := range m.delta[key{c.State, x, top}] {
				stack := append(append([]string{}, mv.Push...), c.Stack[1:]...)
				next := Config{State: mv.To, Rest: rest, Stack: stack}
				path = append(path, Step{N: mv.N, Conf: next})
				if dfs(next) {
					return true
				}
				path = path[:len(path)-1]
			}
			return false
		}
		if try("", c.Rest) {
			return true
		}
		return len(c.Rest) > 0 && try(c.Rest[0], c.Rest[1:])
	}

	if dfs(start) {
		return path, true
	}
	return best, false
}

// Accepts сообщает, допускает ли автомат цепочку.
func (m *PDA) Accepts(input string) bool {
	_, ok := m.Run(input)
	return ok
}

func (m *PDA) isFinal(q string) bool {
	for _, f := range m.Final {
		if f == q {
			return true
		}
	}
	return false
}

// ─── Печать ───────────────────────────────────────────────────────────────────

// Definition печатает семёрку M = (Q, Σ, Γ, δ, q0, Z0, F).
func (m *PDA) Definition() string {
	set := func(s []string) string { return "{" + strings.Join(s, ", ") + "}" }
	return fmt.Sprintf("%s = (%s, %s, %s, δ, %s, %s, %s)",
		m.Name, set(m.States), set(m.Input), set(m.Stack), m.Start, m.Bottom, set(m.Final))
}

// Transitions печатает функцию переходов построчно с номерами переходов.
func (m *PDA) Transitions() []string {
	var lines []string
	for _, k := range m.keys {
		x := k.Input
		if x == "" {
			x = Eps
		}
		var moves []string
		for _, mv := range m.delta[k] {
			moves = append(moves, fmt.Sprintf("(%s, %s)[%d]", mv.To, join(mv.Push), mv.N))
		}
		lines = append(lines, fmt.Sprintf("δ(%s, %s, %s) = {%s}", k.State, x, k.Top, strings.Join(moves, ", ")))
	}
	return lines
}

// FormatTrace печатает последовательность тактов «c0 ⊢1 c1 ⊢3 c2 …».
func FormatTrace(steps []Step) string {
	var b strings.Builder
	for i, s := range steps {
		if i > 0 {
			fmt.Fprintf(&b, "\n  ⊢%-2d ", s.N)
		}
		b.WriteString(s.Conf.String())
	}
	return b.String()
}
