package odes

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

// odeBridgeOrdinal returns the section the learner is working in, or a random
// section when the engine asks for an unguided practice question.
func odeBridgeOrdinal(ctx generator.GeneratorContext) int {
	if ctx.KPOrdinal >= 1 && ctx.KPOrdinal <= 3 {
		return ctx.KPOrdinal
	}
	return 1 + rand.Intn(3)
}

// odeDecimal keeps computed answers readable: two decimal places at most, and
// no trailing zeros or trailing decimal point.
func odeDecimal(v float64) string {
	s := strconv.FormatFloat(v, 'f', 2, 64)
	s = strings.TrimRight(s, "0")
	return strings.TrimRight(s, ".")
}

func odeBridgeProblem(ordinal int, question, answer, explanation string, facts map[string]string) generator.Problem {
	if facts == nil {
		facts = map[string]string{}
	}
	facts["answer"] = answer
	return generator.Problem{
		Question:    question,
		Answer:      answer,
		Explanation: explanation,
		Facts:       facts,
		KPOrdinal:   ordinal,
	}
}

type slopeFieldGen struct{}

func (g *slopeFieldGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := odeBridgeOrdinal(ctx)
	switch o {
	case 1:
		a := 1 + rand.Intn(4)
		b := -3 + rand.Intn(7)
		x0 := -3 + rand.Intn(7)
		y0 := -3 + rand.Intn(7)
		slope := a*x0 + b*y0
		return odeBridgeProblem(o,
			fmt.Sprintf("Para y' = %d x + (%d) y, qual é a inclinação no ponto (%d, %d)? (digite um número)", a, b, x0, y0),
			strconv.Itoa(slope),
			fmt.Sprintf("Substitua x = %d e y = %d: %d(%d) + (%d)(%d) = %d.", x0, y0, a, x0, b, y0, slope),
			map[string]string{"kind": "slope", "x": strconv.Itoa(x0), "y": strconv.Itoa(y0)})
	case 2:
		switch rand.Intn(3) {
		case 0:
			k := 10 * (2 + rand.Intn(8))
			a := 1 + rand.Intn(4)
			return odeBridgeProblem(o,
				fmt.Sprintf("Para y' = %d y (1 - y/%d), qual é o equilíbrio não nulo? (digite um número)", a, k),
				strconv.Itoa(k),
				fmt.Sprintf("O equilíbrio não nulo é y = %d, onde o fator 1 - y/%d é zero.", k, k),
				map[string]string{"kind": "equilibrium", "K": strconv.Itoa(k)})
		case 1:
			p := -5 + rand.Intn(5)
			q := p + 2 + rand.Intn(5)
			a := 1 + rand.Intn(3)
			return odeBridgeProblem(o,
				fmt.Sprintf("Para y' = %d (y - (%d))(%d - y), qual é o equilíbrio maior? (digite um número)", a, p, q),
				strconv.Itoa(q),
				fmt.Sprintf("Os equilíbrios são y = %d e y = %d, então o maior é %d.", p, q, q),
				map[string]string{"kind": "equilibrium", "p": strconv.Itoa(p), "q": strconv.Itoa(q)})
		default:
			p := -5 + rand.Intn(5)
			q := p + 2 + rand.Intn(5)
			a := 1 + rand.Intn(3)
			return odeBridgeProblem(o,
				fmt.Sprintf("Para y' = %d (y - (%d))(y - (%d)), qual é o equilíbrio menor? (digite um número)", a, p, q),
				strconv.Itoa(p),
				fmt.Sprintf("Os equilíbrios são y = %d e y = %d, então o menor é %d.", p, q, p),
				map[string]string{"kind": "equilibrium", "p": strconv.Itoa(p), "q": strconv.Itoa(q)})
		}
	default:
		a := 1 + rand.Intn(4)
		b := -3 + rand.Intn(7)
		x0 := -2 + rand.Intn(5)
		y0 := -2 + rand.Intn(5)
		slope := a*x0 + b*y0
		second := a + b*slope
		return odeBridgeProblem(o,
			fmt.Sprintf("Para y' = %d x + (%d) y, qual é y'' em (%d, %d)? (digite um número) (dica: y'' = f_x + f_y f)", a, b, x0, y0),
			strconv.Itoa(second),
			fmt.Sprintf("Aqui f_x = %d e f_y = %d, enquanto f(%d, %d) = %d. Então y'' = %d + (%d)(%d) = %d.",
				a, b, x0, y0, slope, a, b, slope, second),
			map[string]string{"kind": "concavity", "x": strconv.Itoa(x0), "y": strconv.Itoa(y0)})
	}
}

type logisticGen struct{}

func (g *logisticGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := odeBridgeOrdinal(ctx)
	k := []int{20, 25, 40, 50, 100}[rand.Intn(5)]
	r := []float64{0.1, 0.2, 0.25, 0.5}[rand.Intn(4)]
	switch o {
	case 1:
		return odeBridgeProblem(o,
			fmt.Sprintf("Para dP/dt = %.2f P (1 - P/%d), qual é a capacidade de suporte? (digite um número)", r, k),
			strconv.Itoa(k),
			fmt.Sprintf("A capacidade de suporte é K = %d, o valor onde o fator de crescimento 1 - P/K se torna zero.", k),
			map[string]string{"kind": "capacity", "K": strconv.Itoa(k)})
	case 2:
		p := (k / 10) * (1 + rand.Intn(9))
		growth := r * float64(p) * (1 - float64(p)/float64(k))
		return odeBridgeProblem(o,
			fmt.Sprintf("Para dP/dt = %.2f P (1 - P/%d), qual é a taxa de crescimento quando P = %d? (digite um decimal)", r, k, p),
			odeDecimal(growth),
			fmt.Sprintf("Substitua P = %d: %.2f(%d)(1 - %d/%d) = %s.", p, r, p, p, k, odeDecimal(growth)),
			map[string]string{"kind": "growth", "P": strconv.Itoa(p), "K": strconv.Itoa(k)})
	default:
		switch rand.Intn(3) {
		case 0:
			return odeBridgeProblem(o,
				fmt.Sprintf("Para dP/dt = %.2f P (1 - P/%d), em qual população a taxa de crescimento é máxima? (digite um número)", r, k),
				strconv.Itoa(k/2),
				fmt.Sprintf("A taxa de crescimento é uma parábola com concavidade para baixo em P com máximo em P = K/2 = %d.", k/2),
				map[string]string{"kind": "max_growth_population", "K": strconv.Itoa(k)})
		case 1:
			rate := r * float64(k) / 4
			return odeBridgeProblem(o,
				fmt.Sprintf("Para dP/dt = %.2f P (1 - P/%d), qual é a taxa de crescimento máxima? (digite um decimal)", r, k),
				odeDecimal(rate),
				fmt.Sprintf("A taxa de crescimento máxima é rK/4 = %.2f x %d / 4 = %s.", r, k, odeDecimal(rate)),
				map[string]string{"kind": "max_growth_rate", "K": strconv.Itoa(k)})
		default:
			return odeBridgeProblem(o,
				fmt.Sprintf("Para dP/dt = %.2f P (1 - P/%d), qual é a população a longo prazo para uma população inicial positiva? (digite um número)", r, k),
				strconv.Itoa(k),
				fmt.Sprintf("Toda solução positiva aumenta ou diminui em direção à capacidade de suporte K = %d.", k),
				map[string]string{"kind": "long_run", "K": strconv.Itoa(k)})
		}
	}
}

type existenceUniquenessGen struct{}

func (g *existenceUniquenessGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := odeBridgeOrdinal(ctx)
	a := rand.Intn(7) - 3
	switch o {
	case 1:
		return odeBridgeProblem(o,
			fmt.Sprintf("Para y' = sqrt(y - (%d)), qual é o menor inteiro y no qual f(x,y) é contínua? (digite um número)", a),
			strconv.Itoa(a),
			fmt.Sprintf("A raiz quadrada sqrt(y - (%d)) é definida e contínua quando y >= %d, então o menor inteiro é %d.", a, a, a),
			map[string]string{"kind": "f_continuity", "a": strconv.Itoa(a)})
	case 2:
		return odeBridgeProblem(o,
			fmt.Sprintf("Para y' = sqrt(y - (%d)), em qual inteiro y a derivada parcial em relação a y é indefinida? (digite um número)", a),
			strconv.Itoa(a),
			fmt.Sprintf("A derivada parcial é 1/(2 sqrt(y - (%d))), que é indefinida em y = %d.", a, a),
			map[string]string{"kind": "fy_continuity", "a": strconv.Itoa(a)})
	default:
		start := -3 + rand.Intn(9)
		values := make([]int, 5)
		for i := range values {
			values[i] = start + i
		}
		count := 0
		var ok []string
		for _, y := range values {
			if y > a {
				count++
				ok = append(ok, strconv.Itoa(y))
			}
		}
		return odeBridgeProblem(o,
			fmt.Sprintf("Para y' = sqrt(y - (%d)), tanto f quanto sua parcial em y são contínuas em quantos de y = %d, %d, %d, %d, %d? (digite um número)",
				a, values[0], values[1], values[2], values[3], values[4]),
			strconv.Itoa(count),
			fmt.Sprintf("Ambas as funções são contínuas exatamente quando y > %d. Isso vale para %d dos cinco valores: %s.",
				a, count, strings.Join(ok, ", ")),
			map[string]string{"kind": "count", "a": strconv.Itoa(a), "count": strconv.Itoa(count)})
	}
}
