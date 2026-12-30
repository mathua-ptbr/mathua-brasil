package machinelearning

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// mlChoice builds a multiple choice problem with an explanation. Two of these
// concepts are graded multiple_choice, and the other two are numeric, so every
// classification shape here answers in options rather than in prose.

func mlChoice(question, answer, explanation string, distractors ...string) generator.Problem {
	p := generator.MultipleChoice(question, answer, distractors...)
	p.Explanation = explanation
	return p
}

type confusionMatrixGen struct{}

func (g *confusionMatrixGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	tp := rand.Intn(18) + 2
	fp := rand.Intn(9) + 1
	fn := rand.Intn(9) + 1
	tn := rand.Intn(18) + 2
	type ask struct {
		question string
		answer   int
		reason   string
		key      string
	}
	asks := []ask{
		{
			question: "Quantos casos existem no total?",
			key:      "total",
			answer:   tp + fp + fn + tn,
			reason:   fmt.Sprintf("Cada caso é uma das quatro células: %d + %d + %d + %d = %d.", tp, fp, fn, tn, tp+fp+fn+tn),
		},
		{
			question: "Quantos positivos reais existem?",
			key:      "actual_pos",
			answer:   tp + fn,
			reason:   fmt.Sprintf("Os positivos reais são os verdadeiros positivos mais os falsos negativos: %d + %d = %d.", tp, fn, tp+fn),
		},
		{
			question: "Quantos casos o classificador previu como positivos?",
			key:      "predicted_pos",
			answer:   tp + fp,
			reason:   fmt.Sprintf("As previsões positivas são os verdadeiros positivos mais os falsos positivos: %d + %d = %d.", tp, fp, tp+fp),
		},
		{
			question: "Quantas previsões estavam corretas?",
			key:      "correct",
			answer:   tp + tn,
			reason:   fmt.Sprintf("As previsões corretas são os verdadeiros positivos mais os verdadeiros negativos: %d + %d = %d.", tp, tn, tp+tn),
		},
		{
			question: "Quantos negativos reais existem?",
			key:      "actual_neg",
			answer:   fp + tn,
			reason:   fmt.Sprintf("Os negativos reais são os falsos positivos mais os verdadeiros negativos: %d + %d = %d.", fp, tn, fp+tn),
		},
	}
	a := asks[rand.Intn(len(asks))]
	return generator.Problem{
		Question: fmt.Sprintf(
			"Um classificador apresenta VP = %d, FP = %d, FN = %d e VN = %d. %s (digite um número)",
			tp, fp, fn, tn, a.question),
		Answer:      strconv.Itoa(a.answer),
		Explanation: a.reason,
		Facts:       map[string]string{"tp": strconv.Itoa(tp), "fp": strconv.Itoa(fp), "fn": strconv.Itoa(fn), "tn": strconv.Itoa(tn), "ask": a.key},
	}
}

type scalingGen struct{}

func (g *scalingGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	sd := rand.Intn(5) + 1
	mean := rand.Intn(11)
	z := rand.Intn(9) - 4
	if z == 0 {
		z = -3
	}
	x := mean + z*sd
	return generator.Problem{
		Question: fmt.Sprintf(
			"Um valor de atributo é %d, a média de treino é %d e o desvio padrão de treino é %d. Qual é o valor padronizado (x - média) / dp? (digite um número)",
			x, mean, sd),
		Answer:      strconv.Itoa(z),
		Explanation: fmt.Sprintf("(%d - %d)/%d = %d/%d = %d.", x, mean, sd, x-mean, sd, z),
		Facts:       map[string]string{"x": strconv.Itoa(x), "mean": strconv.Itoa(mean), "sd": strconv.Itoa(sd)},
	}
}

type crossEntropyGen struct{}

func (g *crossEntropyGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return crossEntropyProblem()
}

type overfittingGen struct{}

func (g *overfittingGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return overfittingProblem()
}
