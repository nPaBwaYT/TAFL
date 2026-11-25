// Курсовой проект по ТАФЯ, часть 2: МП-автомат для приведённой КС-грамматики.
//
// Программа печатает приведённую грамматику, два МП-автомата для неё
// (M1 — стандартное построение с ε-тактами, M2 — по нормальной форме Грейбах,
// без ε-тактов) и затем проверяет вводимые цепочки, печатая такты обоих автоматов.
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	g := ReducedGrammar()
	m1 := FromGrammar(g)
	m2, err := FromGreibach(g)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("Приведённая грамматика %s (НФГ: %v, НФХ: %v):\n", g.Name, g.IsGreibach(), g.IsChomsky())
	for i, r := range g.Rules {
		fmt.Printf("  p%-2d %s\n", i+1, r)
	}
	for _, m := range []*PDA{m1, m2} {
		fmt.Println()
		fmt.Println(m.Definition())
		for _, line := range m.Transitions() {
			fmt.Println("  " + line)
		}
	}

	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println()
	fmt.Println("Проверка цепочек МП-автоматами. Для выхода введите exit.")
	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}
		input := strings.TrimSpace(scanner.Text())
		if input == "exit" {
			break
		}
		for _, m := range []*PDA{m1, m2} {
			steps, ok := m.Run(input)
			verdict := fmt.Sprintf("цепочка допущена (тактов: %d)", len(steps)-1)
			if !ok {
				verdict = fmt.Sprintf("цепочка отвергнута; самая длинная из испробованных последовательностей (тактов: %d)", len(steps)-1)
			}
			fmt.Printf("%s: %s:\n  %s\n", m.Name, verdict, FormatTrace(steps))
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка чтения ввода: %v\n", err)
		os.Exit(1)
	}
}
