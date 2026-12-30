package calculus

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// ---------------------------------------------------------------------------
// Limits of piecewise functions
// ---------------------------------------------------------------------------

type limitPiecewiseGen struct{}

func (g *limitPiecewiseGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = rand.Intn(3) + 1
	}

	boundary := rand.Intn(5) + 1
	m1 := rand.Intn(4) + 1
	m2 := rand.Intn(4) + 1
	b1 := rand.Intn(11) - 5
	leftValue := m1*boundary + b1

	var question string
	var answer int
	var explanation string
	switch kp {
	case 1:
		answer = leftValue
		question = fmt.Sprintf("Para f(x) = %s quando x < %d, e f(x) = %s quando x ≥ %d, qual é o limite à esquerda quando x tende a %d? (digite um número)",
			formatCalcLine(m1, b1), boundary, formatCalcLine(m2, b1+3), boundary, boundary)
		explanation = fmt.Sprintf("Abaixo de x = %d a regra é %s, então o limite à esquerda é %d.", boundary, formatCalcLine(m1, b1), leftValue)
	case 2:
		answer = m2*boundary + b1 + 3
		question = fmt.Sprintf("Para f(x) = %s quando x < %d, e f(x) = %s quando x ≥ %d, qual é o limite à direita quando x tende a %d? (digite um número)",
			formatCalcLine(m1, b1), boundary, formatCalcLine(m2, b1+3), boundary, boundary)
		explanation = fmt.Sprintf("Acima de x = %d a regra é %s, então o limite à direita é %d.", boundary, formatCalcLine(m2, b1+3), answer)
	default:
		answer = leftValue - m2*boundary
		question = fmt.Sprintf("Para f(x) = %s quando x < %d, e f(x) = %s + c quando x ≥ %d, qual valor de c torna f contínua em x = %d? (digite um número)",
			formatCalcLine(m1, b1), boundary, formatCalcLine(m2, 0), boundary, boundary)
		explanation = fmt.Sprintf("O limite à esquerda é %d. O ramo da direita é %s + c, então a continuidade exige c = %d - %d = %d.",
			leftValue, formatCalcLine(m2, 0), leftValue, m2*boundary, answer)
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts: map[string]string{
			"boundary": strconv.Itoa(boundary), "left": strconv.Itoa(leftValue),
			"right": strconv.Itoa(m2*boundary + b1 + 3), "answer": strconv.Itoa(answer),
		},
		KPOrdinal: kp,
	}
}

func formatCalcLine(m, b int) string {
	var coef string
	switch m {
	case 1:
		coef = "x"
	case -1:
		coef = "-x"
	default:
		coef = fmt.Sprintf("%dx", m)
	}
	if b == 0 {
		return coef
	}
	if b < 0 {
		return fmt.Sprintf("%s - %d", coef, -b)
	}
	return fmt.Sprintf("%s + %d", coef, b)
}

// ---------------------------------------------------------------------------
// Intervals of continuity
// ---------------------------------------------------------------------------

type continuityIntervalGen struct{}

func (g *continuityIntervalGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = rand.Intn(3) + 1
	}

	var question, explanation string
	var answer int
	switch kp {
	case 1:
		a := rand.Intn(9) + 1
		answer = a
		question = fmt.Sprintf("A função f(x) = 1/(x - %d) é contínua em todos os pontos, exceto em um. Em qual x ela é descontínua? (digite um número)", a)
		explanation = fmt.Sprintf("O denominador x - %d é zero em x = %d, então a função é indefinida e descontínua nesse ponto.", a, a)

	case 2:
		a := rand.Intn(9) + 1
		answer = -a
		question = fmt.Sprintf("A função f(x) = √(x + %d) é contínua em um intervalo [c, ∞). Qual é o extremo esquerdo c? (digite um número)", a)
		explanation = fmt.Sprintf("O radicando x + %d é não negativo quando x ≥ %d, então o intervalo começa em %d.", a, answer, answer)

	default:
		a := rand.Intn(5) + 1
		b := a + rand.Intn(5) + 1
		answer = b
		question = fmt.Sprintf("A função f(x) = 1/((x - %d)(x - %d)) tem dois pontos de descontinuidade. Qual é o maior x? (digite um número)", a, b)
		explanation = fmt.Sprintf("O denominador é zero em x = %d e x = %d, então o maior ponto de descontinuidade é %d.", a, b, b)
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       map[string]string{"answer": strconv.Itoa(answer)},
		KPOrdinal:   kp,
	}
}
