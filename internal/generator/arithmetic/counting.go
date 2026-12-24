package arithmetic

import (
	"fmt"
	"math/rand"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

// arithVerdict is one statement or number in a count question. The point of
// these questions is that the learner produces the count instead of picking a
// yes/no option, so the pool always holds both true and false cases.
type arithVerdict struct {
	label string
	yes   bool
	note  string
}

const arithDraw = 8

// countArithVerdicts draws the answer first, then builds a list with exactly
// that many true cases and the rest false. Drawing the answer first keeps all
// nine counts equally likely; sampling eight from a balanced pool would make
// zero and eight vanishingly rare.
func countArithVerdicts(lead string, pool []arithVerdict) generator.Problem {
	var yes, no []arithVerdict
	for _, v := range pool {
		if v.yes {
			yes = append(yes, v)
		} else {
			no = append(no, v)
		}
	}
	var count int
	var chosen []arithVerdict
	var question string
	for attempt := 0; attempt < 40; attempt++ {
		// A draw of every true item or every false item is the same set each
		// time the pool has exactly arithDraw entries, which a learner read as
		// repeated questions (report 501). Keep both groups represented
		// whenever the pool allows it.
		lo, hi := 0, arithDraw
		if len(yes) > 0 {
			lo = 1
		}
		if len(no) > 0 {
			hi = arithDraw - 1
		}
		count = lo + rand.Intn(hi-lo+1)
		if count > len(yes) {
			count = len(yes)
		}
		if arithDraw-count > len(no) {
			count = arithDraw - len(no)
		}
		rand.Shuffle(len(yes), func(i, j int) { yes[i], yes[j] = yes[j], yes[i] })
		rand.Shuffle(len(no), func(i, j int) { no[i], no[j] = no[j], no[i] })
		chosen = append(append([]arithVerdict{}, yes[:count]...), no[:arithDraw-count]...)
		rand.Shuffle(len(chosen), func(i, j int) { chosen[i], chosen[j] = chosen[j], chosen[i] })
		parts := make([]string, len(chosen))
		for i, v := range chosen {
			parts[i] = fmt.Sprintf("(%c) %s", 'a'+i, v.label)
		}
		question = fmt.Sprintf("%s %s (digite um número)", lead, strings.Join(parts, "\n"))
		if !strings.Contains(question, fmt.Sprint(count)) {
			break
		}
	}
	notes := make([]string, len(chosen))
	for i, v := range chosen {
		verdict := "falso"
		if v.yes {
			verdict = "verdadeiro"
		}
		notes[i] = fmt.Sprintf("%s: %s. %s", v.label, verdict, v.note)
	}
	return generator.Problem{
		Question:    question,
		Answer:      fmt.Sprint(count),
		Explanation: fmt.Sprintf("Exatamente %d das %d afirmações são verdadeiras. %s", count, arithDraw, strings.Join(notes, " ")),
		Facts:       map[string]string{"count": fmt.Sprint(count)},
	}
}

// primeAndCompositeDefinition opens both count explanations. The question asks
// for a count, so without the definition a learner has to infer the terms from
// the per-number notes alone.
const primeAndCompositeDefinition = "Um número primo tem exatamente dois divisores, 1 e ele mesmo. Um número composto tem mais de dois divisores, então pode ser escrito como um produto de dois inteiros maiores que 1. "

func primeProblem() generator.Problem {
	pool := []arithVerdict{
		{label: "2", yes: true, note: "2 não tem divisores além de 1 e ele mesmo."},
		{label: "3", yes: true, note: "3 não tem divisores além de 1 e ele mesmo."},
		{label: "5", yes: true, note: "5 não tem divisores além de 1 e ele mesmo."},
		{label: "7", yes: true, note: "7 não tem divisores além de 1 e ele mesmo."},
		{label: "11", yes: true, note: "11 não tem divisores além de 1 e ele mesmo."},
		{label: "13", yes: true, note: "13 não tem divisores além de 1 e ele mesmo."},
		{label: "17", yes: true, note: "17 não tem divisores além de 1 e ele mesmo."},
		{label: "19", yes: true, note: "19 não tem divisores além de 1 e ele mesmo."},
		{label: "4", yes: false, note: "4 = 2 x 2, então é composto."},
		{label: "6", yes: false, note: "6 = 2 x 3, então é composto."},
		{label: "8", yes: false, note: "8 = 2 x 4, então é composto."},
		{label: "9", yes: false, note: "9 = 3 x 3, então é composto."},
		{label: "10", yes: false, note: "10 = 2 x 5, então é composto."},
		{label: "12", yes: false, note: "12 = 3 x 4, então é composto."},
		{label: "14", yes: false, note: "14 = 2 x 7, então é composto."},
		{label: "15", yes: false, note: "15 = 3 x 5, então é composto."},
	}
	p := countArithVerdicts("Quantos desses números são primos?", pool)
	p.Explanation = primeAndCompositeDefinition + p.Explanation
	return p
}

func compositeProblem() generator.Problem {
	pool := []arithVerdict{
		{label: "23", yes: false, note: "23 = 2 x 6 + 1 e não tem divisor até 4, então é primo."},
		{label: "29", yes: false, note: "29 não tem divisor até 5, então é primo."},
		{label: "31", yes: false, note: "31 não tem divisor até 5, então é primo."},
		{label: "37", yes: false, note: "37 não tem divisor até 6, então é primo."},
		{label: "41", yes: false, note: "41 não tem divisor até 6, então é primo."},
		{label: "43", yes: false, note: "43 não tem divisor até 6, então é primo."},
		{label: "47", yes: false, note: "47 não tem divisor até 6, então é primo."},
		{label: "53", yes: false, note: "53 não tem divisor até 7, então é primo."},
		{label: "16", yes: true, note: "16 = 2 x 8, então é composto."},
		{label: "18", yes: true, note: "18 = 2 x 9, então é composto."},
		{label: "20", yes: true, note: "20 = 4 x 5, então é composto."},
		{label: "21", yes: true, note: "21 = 3 x 7, então é composto."},
		{label: "22", yes: true, note: "22 = 2 x 11, então é composto."},
		{label: "24", yes: true, note: "24 = 4 x 6, então é composto."},
		{label: "25", yes: true, note: "25 = 5 x 5, então é composto."},
		{label: "26", yes: true, note: "26 = 2 x 13, então é composto."},
	}
	p := countArithVerdicts("Quantos desses números são compostos?", pool)
	p.Explanation = primeAndCompositeDefinition + p.Explanation
	return p
}

func divisionByZeroProblem() generator.Problem {
	pool := []arithVerdict{
		{label: "A divisão por zero é indefinida.", yes: true, note: "Nenhum número real multiplicado por zero dá um dividendo diferente de zero."},
		{label: "0 dividido por 5 é 0.", yes: true, note: "5 x 0 = 0, então o quociente é 0."},
		{label: "Nenhum número multiplicado por 0 é 7.", yes: true, note: "Todo produto com 0 é 0, nunca 7."},
		{label: "7 dividido por 0 é indefinido.", yes: true, note: "A equação 0 x q = 7 não tem solução."},
		{label: "0 dividido por 0 é indefinido.", yes: true, note: "Todo q resolve 0 x q = 0, então nenhum quociente único é determinado."},
		{label: "Para a diferente de zero, 0/a = 0.", yes: true, note: "a x 0 = 0, então o quociente é 0."},
		{label: "0*q = 9 não tem solução.", yes: true, note: "O lado esquerdo é sempre 0, nunca 9."},
		{label: "0*q = 0 tem todas as soluções.", yes: true, note: "Todo q real satisfaz isso."},
		{label: "5 dividido por 0 é 0.", yes: false, note: "0 x 0 = 0, não 5, então o quociente não pode ser 0."},
		{label: "0 dividido por 0 é 0.", yes: false, note: "Todo número resolve 0 x q = 0, então o quociente não é determinado."},
		{label: "0 dividido por 7 é indefinido.", yes: false, note: "7 x 0 = 0, então 0 dividido por 7 é igual a 0."},
		{label: "A divisão por zero é infinito.", yes: false, note: "Infinito não é um número real, então a expressão permanece indefinida."},
		{label: "Todo x/0 é 0.", yes: false, note: "Um dividendo não nulo dividido por zero não tem valor."},
		{label: "0 dividido por 5 é indefinido.", yes: false, note: "5 x 0 = 0, então 0 dividido por 5 é igual a 0."},
		{label: "8 dividido por 0 é 8.", yes: false, note: "0 x 8 = 0, não 8, então o quociente não pode ser 8."},
		{label: "0*q = 0 não tem solução.", yes: false, note: "Todo q real resolve isso."},
	}
	return countArithVerdicts("Quantas sentenças de divisão são verdadeiras?", pool)
}
