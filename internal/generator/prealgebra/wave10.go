package prealgebra

// Wave 10 prealgebra: three-term ratios, part-to-whole ratios, recovery of an
// original amount after a percent change, and literal equations. Every branch
// publishes the same fact keys so one authored schema resolves for all three
// knowledge points.

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
)

func registerWave10(reg *generator.Registry) {
	reg.Register("prealg.ratio.three_term", &w10ThreeTermRatioGen{})
	reg.Register("prealg.ratio.part_whole", &w10PartWholeGen{})
	reg.Register("pct.ops.original", &w10OriginalAmountGen{})
	reg.Register("prealg.eq.literal", &w10LiteralEquationGen{})
	registerWave10Rest(reg)
}

func w10P(o int, q, a, ex string, facts map[string]string) generator.Problem {
	if facts == nil {
		facts = map[string]string{}
	}
	facts["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: facts, KPOrdinal: o}
}

func w10I(m map[string]string, k string, v int) {
	m[k] = strconv.Itoa(v)
}

func w10Ord(ctx generator.GeneratorContext) int {
	o := ctx.KPOrdinal
	if o < 1 || o > 3 {
		o = 1 + rand.Intn(3)
	}
	return o
}

func w10GCD(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	if a < 0 {
		return -a
	}
	return a
}

func w10PartWord(n int) string {
	if n == 1 {
		return "part"
	}
	return "parts"
}

func w10NormaliseTriple(s string) (int, int, int, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, " to ", ":")
	s = strings.ReplaceAll(s, "/", ":")
	s = strings.ReplaceAll(s, "÷", ":")
	parts := strings.Split(s, ":")
	if len(parts) != 3 {
		return 0, 0, 0, false
	}
	a, errA := strconv.Atoi(strings.TrimSpace(parts[0]))
	b, errB := strconv.Atoi(strings.TrimSpace(parts[1]))
	c, errC := strconv.Atoi(strings.TrimSpace(parts[2]))
	if errA != nil || errB != nil || errC != nil || b == 0 || c == 0 {
		return 0, 0, 0, false
	}
	return a, b, c, true
}

func w10NumericEqual(expected, answer string) bool {
	e, errE := strconv.ParseFloat(strings.TrimSpace(expected), 64)
	a, errA := strconv.ParseFloat(strings.TrimSpace(answer), 64)
	return errE == nil && errA == nil && e == a
}

// ---------------------------------------------------------------------------
// 1. Three-term ratios
// ---------------------------------------------------------------------------

type w10ThreeTermRatioGen struct{}

func (g *w10ThreeTermRatioGen) AnswerFormat() generator.AnswerFormat {
	return generator.AnswerFormat{Hint: "Razão como a:b:c, por exemplo 2:3:4", InputMode: "text"}
}

func (g *w10ThreeTermRatioGen) Grade(expected, userAnswer string) grader.Result {
	if strings.Contains(expected, ":") {
		e1, e2, e3, eOK := w10NormaliseTriple(expected)
		a1, a2, a3, aOK := w10NormaliseTriple(userAnswer)
		if !eOK || !aOK {
			return grader.Result{Correct: false, Score: 0, Feedback: "Digite a razão como a:b:c"}
		}
		if e1 == a1 && e2 == a2 && e3 == a3 {
			return grader.Result{Correct: true, Score: 1}
		}
		return grader.Result{Correct: false, Score: 0, Feedback: "Razão incorreta"}
	}
	if w10NumericEqual(expected, userAnswer) {
		return grader.Result{Correct: true, Score: 1}
	}
	return grader.Result{Correct: false, Score: 0}
}

func (g *w10ThreeTermRatioGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10Ord(ctx)
	for {
		r1 := 1 + rand.Intn(5)
		r2 := 1 + rand.Intn(5)
		r3 := 1 + rand.Intn(5)
		if r1 == r2 && r2 == r3 {
			continue
		}
		if w10GCD(w10GCD(r1, r2), r3) != 1 {
			continue
		}
		scale := 2 + rand.Intn(5)
		a, b, c := r1*scale, r2*scale, r3*scale
		total := a + b + c
		facts := map[string]string{}
		w10I(facts, "r1", r1)
		w10I(facts, "r2", r2)
		w10I(facts, "r3", r3)
		w10I(facts, "scale", scale)
		w10I(facts, "total", total)
		switch o {
		case 1:
			ans := fmt.Sprintf("%d:%d:%d", r1, r2, r3)
			return w10P(o,
				fmt.Sprintf("Um saco tem %d fichas vermelhas, %d azuis e %d verdes. Escreva a razão vermelho:azul:verde na forma mais simples.", a, b, c),
				ans,
				fmt.Sprintf("O fator comum é %d, então divida cada quantidade por %d: %d:%d:%d.", scale, scale, r1, r2, r3),
				facts)
		case 2:
			ans := fmt.Sprintf("%d:%d:%d", r1, r2, r3)
			return w10P(o,
				fmt.Sprintf("Simplifique a razão de três termos %d:%d:%d.", a, b, c),
				ans,
				fmt.Sprintf("Divida os três termos pelo fator comum %d para obter %d:%d:%d.", scale, r1, r2, r3),
				facts)
		default:
			unit := 1 + rand.Intn(10)
			total = (r1 + r2 + r3) * unit
			largest := r3
			if r1 > largest {
				largest = r1
			}
			if r2 > largest {
				largest = r2
			}
			ans := largest * unit
			w10I(facts, "scale", unit)
			w10I(facts, "total", total)
			return w10P(o,
				fmt.Sprintf("Três quantidades estão na razão %d:%d:%d e o total delas é %d. Qual é a maior quantidade?", r1, r2, r3, total),
				strconv.Itoa(ans),
				fmt.Sprintf("Uma parte é %d / (%d+%d+%d) = %d. A maior parte é %d partes, ou %d.", total, r1, r2, r3, unit, largest, ans),
				facts)
		}
	}
}

// ---------------------------------------------------------------------------
// 2. Part-to-whole ratios
// ---------------------------------------------------------------------------

type w10PartWholeGen struct{}

func (g *w10PartWholeGen) AnswerFormat() generator.AnswerFormat {
	return generator.AnswerFormat{Hint: "Razão como a:b, ou um número quando solicitado", InputMode: "text"}
}

func (g *w10PartWholeGen) Grade(expected, userAnswer string) grader.Result {
	if strings.Contains(expected, ":") {
		e1, e2, eOK := w10NormalisePair(expected)
		a1, a2, aOK := w10NormalisePair(userAnswer)
		if !eOK || !aOK {
			return grader.Result{Correct: false, Score: 0, Feedback: "Digite a razão como a:b"}
		}
		if e1 == a1 && e2 == a2 {
			return grader.Result{Correct: true, Score: 1}
		}
		return grader.Result{Correct: false, Score: 0, Feedback: "Razão incorreta"}
	}
	if w10NumericEqual(expected, userAnswer) {
		return grader.Result{Correct: true, Score: 1}
	}
	return grader.Result{Correct: false, Score: 0}
}

func w10NormalisePair(s string) (int, int, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, " to ", ":")
	s = strings.ReplaceAll(s, "/", ":")
	s = strings.ReplaceAll(s, "÷", ":")
	parts := strings.Split(s, ":")
	if len(parts) != 2 {
		return 0, 0, false
	}
	a, errA := strconv.Atoi(strings.TrimSpace(parts[0]))
	b, errB := strconv.Atoi(strings.TrimSpace(parts[1]))
	if errA != nil || errB != nil || b == 0 {
		return 0, 0, false
	}
	return a, b, true
}

func (g *w10PartWholeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10Ord(ctx)
	for {
		p := 1 + rand.Intn(5)
		q := 1 + rand.Intn(5)
		if p == q || w10GCD(p, q) != 1 {
			continue
		}
		partRatio, wholeRatio := p, p+q
		if w10GCD(partRatio, wholeRatio) != 1 {
			continue
		}
		scale := 2 + rand.Intn(5)
		part := partRatio * scale
		whole := wholeRatio * scale
		other := q * scale
		facts := map[string]string{}
		w10I(facts, "ratio_part", partRatio)
		w10I(facts, "ratio_whole", wholeRatio)
		w10I(facts, "part", part)
		w10I(facts, "whole", whole)
		w10I(facts, "scale", scale)
		switch o {
		case 1:
			ans := fmt.Sprintf("%d:%d", partRatio, wholeRatio)
			return w10P(o,
				fmt.Sprintf("Uma turma tem %d meninos e %d meninas. Escreva a razão de meninos para o total de alunos na forma mais simples.", part, other),
				ans,
				fmt.Sprintf("Há %d + %d = %d alunos. A razão %d:%d simplifica por %d para %d:%d.", part, other, whole, part, whole, scale, partRatio, wholeRatio),
				facts)
		case 2:
			return w10P(o,
				fmt.Sprintf("A razão de uma parte para o todo é %d:%d. A parte é %d. Qual é o todo?", partRatio, wholeRatio, part),
				strconv.Itoa(whole),
				fmt.Sprintf("O fator de escala é %d / %d = %d, então o todo é %d x %d = %d.", part, partRatio, scale, wholeRatio, scale, whole),
				facts)
		default:
			return w10P(o,
				fmt.Sprintf("A razão entre fichas vermelhas e todas as fichas é %d:%d. Há %d fichas azuis e nenhuma outra cor. Quantas fichas vermelhas há?", partRatio, wholeRatio, other),
				strconv.Itoa(part),
				fmt.Sprintf("Azul é %d - %d = %d %s, então uma parte da razão é %d / %d = %d fichas. Vermelho é %d %s, ou %d.", wholeRatio, partRatio, q, w10PartWord(q), other, q, scale, partRatio, w10PartWord(partRatio), part),
				facts)
		}
	}
}

// ---------------------------------------------------------------------------
// 3. Finding the original amount
// ---------------------------------------------------------------------------

type w10OriginalAmountGen struct{}

func (g *w10OriginalAmountGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10Ord(ctx)
	original := (1 + rand.Intn(10)) * 100
	percent := (1 + rand.Intn(10)) * 5
	change := original * percent / 100
	direction := "increase"
	newValue := original + change
	if o == 2 {
		direction = "decrease"
		newValue = original - change
	}
	facts := map[string]string{}
	w10I(facts, "percent", percent)
	w10I(facts, "original", original)
	w10I(facts, "new", newValue)
	w10I(facts, "change", change)
	facts["direction"] = direction
	switch o {
	case 1:
		return w10P(o,
			fmt.Sprintf("Após um aumento de %d%%, um preço é %d. Qual era o preço original?", percent, newValue),
			strconv.Itoa(original),
			fmt.Sprintf("O novo preço é %d%% do original, então o original é %d / 1.%02d = %d.", 100+percent, newValue, percent, original),
			facts)
	case 2:
		return w10P(o,
			fmt.Sprintf("Após uma redução de %d%%, um preço é %d. Qual era o preço original?", percent, newValue),
			strconv.Itoa(original),
			fmt.Sprintf("O novo preço é %d%% do original, então o original é %d / 0.%02d = %d.", 100-percent, newValue, 100-percent, original),
			facts)
	default:
		return w10P(o,
			fmt.Sprintf("Após um aumento de %d%%, um preço é %d. Quanto foi acrescentado ao preço original?", percent, newValue),
			strconv.Itoa(change),
			fmt.Sprintf("O preço original é %d, e o novo preço é %d. O aumento é %d - %d = %d.", original, newValue, newValue, original, change),
			facts)
	}
}

// ---------------------------------------------------------------------------
// 4. Literal equations
// ---------------------------------------------------------------------------

type w10LiteralEquationGen struct{}

func (g *w10LiteralEquationGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10Ord(ctx)
	facts := map[string]string{}
	switch o {
	case 1:
		l := 2 + rand.Intn(11)
		w := 2 + rand.Intn(11)
		perimeter := 2 * (l + w)
		facts["formula"] = "P = 2l + 2w"
		facts["target"] = "w"
		w10I(facts, "value1", perimeter)
		w10I(facts, "value2", l)
		w10I(facts, "value3", 2)
		return w10P(o,
			fmt.Sprintf("O perímetro de um retângulo é P = 2l + 2w. Se P = %d e l = %d, qual é w?", perimeter, l),
			strconv.Itoa(w),
			fmt.Sprintf("Subtraia 2l de P: %d - 2(%d) = %d. Divida por 2: %d / 2 = %d.", perimeter, l, 2*w, 2*w, w),
			facts)
	case 2:
		l := 2 + rand.Intn(9)
		w := 2 + rand.Intn(9)
		h := 2 + rand.Intn(9)
		volume := l * w * h
		facts["formula"] = "V = lwh"
		facts["target"] = "h"
		w10I(facts, "value1", volume)
		w10I(facts, "value2", l)
		w10I(facts, "value3", w)
		return w10P(o,
			fmt.Sprintf("O volume de um prisma retangular é V = lwh. Se V = %d, l = %d e w = %d, qual é h?", volume, l, w),
			strconv.Itoa(h),
			fmt.Sprintf("Divida o volume pelo produto das outras duas dimensões: %d / (%d x %d) = %d.", volume, l, w, h),
			facts)
	default:
		b1 := 2 + rand.Intn(9)
		b2 := 2 + rand.Intn(9)
		h := 2 * (1 + rand.Intn(5))
		area := (b1 + b2) * h / 2
		facts["formula"] = "A = (b1 + b2)h / 2"
		facts["target"] = "h"
		w10I(facts, "value1", area)
		w10I(facts, "value2", b1)
		w10I(facts, "value3", b2)
		return w10P(o,
			fmt.Sprintf("A área de um trapézio é A = (b1 + b2)h / 2. Se A = %d, b1 = %d e b2 = %d, qual é h?", area, b1, b2),
			strconv.Itoa(h),
			fmt.Sprintf("Multiplique a área por 2 e divida pela soma das bases: 2(%d) / (%d + %d) = %d.", area, b1, b2, h),
			facts)
	}
}
