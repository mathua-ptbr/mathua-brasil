package abstract

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

// groupChoice builds a multiple choice problem with an explanation. The
// generator package's helper returns no explanation, and a batch test fails on
// an empty one.
func groupChoice(question, correct, explanation string, distractors ...string) generator.Problem {
	p := generator.MultipleChoice(question, correct, distractors...)
	p.Explanation = explanation
	return p
}

// otherAnswer flips a yes/no answer so a pool always contains both.
func otherAnswer(a string) string {
	if a == "yes" {
		return "não"
	}
	return "sim"
}

// choicesFor builds plausible distractors for an answer that may be numeric or
// a word. A numeric answer needs numeric neighbours rather than a yes/no
// alternative, which would make the question impossible to answer sensibly.
func choicesFor(answer string) []string {
	if n, err := strconv.Atoi(answer); err == nil {
		return []string{strconv.Itoa(n - 1), strconv.Itoa(n + 1), strconv.Itoa(n + 2)}
	}
	return []string{otherAnswer(answer)}
}

// groupYesNo turns a yes/no row into a multiple choice question. The concept is
// graded multiple_choice, so a bare "yes" with no options cannot be answered in
// the client.
func groupYesNo(question, answer, explanation string) generator.Problem {
	clean := strings.ReplaceAll(question, " (sim/não)", "")
	clean = strings.ReplaceAll(clean, "(sim/não)", "")
	return groupChoice(clean, answer, explanation, otherAnswer(answer))
}

// ----- p-groups -----

type pGroupGen struct{}

// The concrete branch names groups whose centers are independently tabulated in
// the package test, so the generator cannot grade itself into being right. The
// least branch is the general fact: for a group of order p^k the center is a
// positive multiple of p, and the least such multiple p is attained.
func (g *pGroupGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type concrete struct {
		group, question, reason string
		prime, center           int
	}
	concretes := []concrete{
		{"Q_8", "O grupo dos quatérnios Q_8 tem ordem 8. Qual é a ordem do seu centro? (digite um número)", "O centro de Q_8 é {1, -1}, de ordem 2.", 2, 2},
		{"D_4", "O grupo diedral D_4 tem ordem 8. Qual é a ordem do seu centro? (digite um número)", "Apenas a identidade e a meia-volta comutam com tudo, então o centro tem ordem 2.", 2, 2},
		{"D_8", "O grupo diedral D_8 de ordem 16 tem qual ordem de centro? (digite um número)", "Um grupo diedral de ordem 2n tem centro de ordem 2 quando n é par, o que inclui D_8.", 2, 2},
		{"Z_9", "O grupo cíclico Z_9 é abeliano. Qual é a ordem do seu centro? (digite um número)", "Todo elemento de um grupo abeliano é central, então o centro é o grupo inteiro.", 3, 9},
		{"V_4", "O grupo de Klein V_4 tem qual ordem de centro? (digite um número)", "V_4 é abeliano, então seu centro é todos os quatro elementos.", 2, 4},
		{"Heisenberg(3)", "O grupo de Heisenberg sobre F_3 tem ordem 27. Qual é a ordem do seu centro? (digite um número)", "O centro é formado pelas matrizes escalares, três delas.", 3, 3},
	}
	if rand.Intn(3) == 0 {
		c := concretes[rand.Intn(len(concretes))]
		return generator.Problem{
			Question:    c.question,
			Answer:      strconv.Itoa(c.center),
			Explanation: c.reason,
			Facts: map[string]string{
				"kind": "concrete", "group": c.group,
				"prime": strconv.Itoa(c.prime), "answer": strconv.Itoa(c.center),
			},
		}
	}

	primes := []int{2, 3, 5, 7, 11, 13}
	p := primes[rand.Intn(len(primes))]
	k := 3 + rand.Intn(2)
	order := 1
	for i := 0; i < k; i++ {
		order *= p
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Um grupo finito G tem ordem %d = %d^%d. Seu centro é não trivial e |Z(G)| é divisível por %d. Qual é o menor valor possível de |Z(G)|? (digite um número)", order, p, k, p),
		Answer:      strconv.Itoa(p),
		Explanation: fmt.Sprintf("A equação de classes força |Z(G)| a ser um múltiplo positivo de %d, e existe um grupo de ordem %d com centro de ordem %d, então o menor valor é %d.", p, order, p, p),
		Facts: map[string]string{
			"kind": "least", "prime": strconv.Itoa(p),
			"order": strconv.Itoa(order), "answer": strconv.Itoa(p),
		},
	}
}
