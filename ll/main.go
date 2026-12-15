// Курсовой проект по ТАФЯ, часть 3: синтаксический LL(1)-анализатор.
//
// Программа берёт приведённую грамматику G5 из части 2, показывает, что она
// не LL(1) (конфликты в таблице M), выполняет левую факторизацию, вычисляет
// FIRST и FOLLOW, строит управляющую таблицу M и затем разбирает вводимые
// цепочки анализатором, управляемым этой таблицей, печатая конфигурации,
// левый разбор и левый вывод.
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func printGrammar(g *Grammar) {
	fmt.Printf("%s = ({%s}, {%s}, P, %s), P:\n", g.Name,
		strings.Join(g.Terminals, ", "), strings.Join(g.Nonterminals, ", "), g.Start)
	for i, r := range g.Rules {
		fmt.Printf("  p%-2d %s\n", i+1, r)
	}
}

func main() {
	g5 := ReducedGrammar()
	printGrammar(g5)
	fmt.Println("\nКонфликты таблицы M для G5 (грамматика не LL(1)):")
	t5 := BuildTable(g5)
	for _, c := range t5.Conflicts() {
		fmt.Printf("  M(%s, %s): правила %v\n", c.Row, c.Col, c.Rules)
	}

	gl, steps := LeftFactor(g5, "GL")
	fmt.Println("\nЛевая факторизация:")
	for _, s := range steps {
		alts := make([]string, len(s.Suffixes))
		for i, x := range s.Suffixes {
			alts[i] = Rule{Right: x}.RightString()
		}
		note := ""
		if s.Reused {
			note = " (нетерминал уже введён с теми же правилами)"
		}
		fmt.Printf("  %s → %s%s,  %s → %s%s\n", s.Left, strings.Join(s.Prefix, ""), s.New,
			s.New, strings.Join(alts, " | "), note)
	}
	fmt.Println()
	printGrammar(gl)

	t := BuildTable(gl)
	if c := t.Conflicts(); len(c) > 0 {
		fmt.Fprintf(os.Stderr, "грамматика %s не LL(1): %v\n", gl.Name, c)
		os.Exit(1)
	}
	fmt.Println("\nМножества FIRST и FOLLOW:")
	for _, a := range gl.Nonterminals {
		first := fmt.Sprintf("FIRST(%s) = %s,", a, t.Sets.FormatSet(t.Sets.First[a]))
		fmt.Printf("  %-22s FOLLOW(%s) = %s\n", first, a, t.Sets.FormatSet(t.Sets.Follow[a]))
	}
	fmt.Println("\nУправляющая таблица M (пустая клетка — ОШИБКА):")
	fmt.Println(t)

	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("\nРазбор цепочек LL(1)-анализатором. Для выхода введите exit.")
	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}
		input := strings.TrimSpace(scanner.Text())
		if input == "exit" {
			break
		}
		res := t.Parse(input)
		for _, s := range res.Steps {
			fmt.Println("  " + t.FormatStep(s))
		}
		last := res.Steps[len(res.Steps)-1]
		if !res.Accepted {
			fmt.Printf("Цепочка отвергнута: M(%s, %s) = ОШИБКА.\n", last.X, last.A)
			continue
		}
		fmt.Printf("Цепочка допущена, левый разбор π = %s.\n", FormatOutput(last.Output))
		if d, err := gl.LeftDerivation(last.Output); err == nil {
			fmt.Println("Левый вывод: " + d)
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка чтения ввода: %v\n", err)
		os.Exit(1)
	}
}
