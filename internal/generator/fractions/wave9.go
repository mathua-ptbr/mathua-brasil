package fractions

// Wave 9 fraction concept: adding mixed numbers with carrying. The generator
// publishes the common denominator and the unregrouped fractional numerator so
// the answer can be recomputed independently.

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave9(reg *generator.Registry) {
	reg.Register("frac.mixed.add_carry", &w9MixedAddCarryGen{})
}

type w9MixedAddCarryGen struct{}

func (g *w9MixedAddCarryGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	b := 2 + rand.Intn(5)
	d := 2 + rand.Intn(5)
	a := 1 + rand.Intn(b-1)
	c := 1 + rand.Intn(d-1)
	w1 := 1 + rand.Intn(5)
	w2 := 1 + rand.Intn(5)
	l := lcm(b, d)
	fracNum := a*l/b + c*l/d
	carry := fracNum / l
	rem := fracNum % l
	whole := w1 + w2 + carry
	f := map[string]string{}
	w9FI(f, "w1", w1)
	w9FI(f, "a", a)
	w9FI(f, "b", b)
	w9FI(f, "w2", w2)
	w9FI(f, "c", c)
	w9FI(f, "d", d)
	w9FI(f, "l", l)
	w9FI(f, "frac_num", fracNum)
	w9FI(f, "carry", carry)
	w9FI(f, "whole", whole)
	w9FI(f, "rem", rem)
	switch kp {
	case 1:
		return w9FP(kp, fmt.Sprintf("Some %d %d/%d + %d %d/%d. As partes fracionárias geram reagrupamento? Digite 1 para sim e 0 para não.", w1, a, b, w2, c, d), strconv.Itoa(carry),
			fmt.Sprintf("No denominador comum %d, as partes fracionárias somam %d/%d. Isso é %s.", l, fracNum, l, map[int]string{0: "menor que 1, portanto não há reagrupamento", 1: "pelo menos 1, portanto há reagrupamento"}[carry]), f)
	case 2:
		return w9FP(kp, fmt.Sprintf("Qual é a parte inteira de %d %d/%d + %d %d/%d? (digite um número)", w1, a, b, w2, c, d), strconv.Itoa(whole),
			fmt.Sprintf("As partes inteiras somam %d. As partes fracionárias somam %d/%d, contribuindo com %d para a parte inteira, que fica %d.", w1+w2, fracNum, l, carry, whole), f)
	default:
		if carry == 0 {
			return w9FP(kp, fmt.Sprintf("Após o reagrupamento, qual é o numerador da parte fracionária de %d %d/%d + %d %d/%d sobre o denominador %d? (digite um número)", w1, a, b, w2, c, d, l), strconv.Itoa(rem),
				fmt.Sprintf("As partes fracionárias somam %d/%d, que é menor que um inteiro, portanto não há reagrupamento. O numerador é %d sobre o denominador %d.", fracNum, l, rem, l), f)
		}
		carryWord := "unidades inteiras"
		if carry == 1 {
			carryWord = "unidade inteira"
		}
		return w9FP(kp, fmt.Sprintf("Após o reagrupamento, qual é o numerador da parte fracionária de %d %d/%d + %d %d/%d sobre o denominador %d? (digite um número)", w1, a, b, w2, c, d, l), strconv.Itoa(rem),
			fmt.Sprintf("As partes fracionárias somam %d/%d. Reagrupar %d %s deixa numerador %d sobre o denominador %d.", fracNum, l, carry, carryWord, rem, l), f)
	}
}

func w9FI(m map[string]string, k string, v int) { m[k] = strconv.Itoa(v) }

func w9FP(o int, q, a, ex string, facts map[string]string) generator.Problem {
	facts["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: facts, KPOrdinal: o}
}
