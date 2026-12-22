package fractions

// Wave 8 fractions: the first three review concepts. Every answer is an
// integer and every operand is published in Facts so wave8_test.go can
// recompute it independently.

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave8(reg *generator.Registry) {
	for id, kind := range map[string]string{
		"frac.basics.set":             "set",
		"frac.compare.same_numerator": "same_numerator",
		"frac.div.common_denominator": "common_denominator",
	} {
		reg.Register(id, &w8FracGen{kind: kind})
	}
}

type w8FracGen struct{ kind string }

func (g *w8FracGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "set":
		return w8FractionSet(kp)
	case "same_numerator":
		return w8SameNumerator(kp)
	case "common_denominator":
		return w8CommonDenominator(kp)
	}
	return generator.Problem{Question: "Quanto é 2 + 2? (digite um número)", Answer: "4", Explanation: "2 + 2 = 4."}
}

func w8F(o int, q, a, ex string, f map[string]string) generator.Problem {
	f["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: f, KPOrdinal: o}
}

func w8FI(f map[string]string, k string, v int) { f[k] = strconv.Itoa(v) }

func w8FR(lo, hi int) int {
	if hi <= lo {
		return lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func w8FGCD(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	if a < 0 {
		return -a
	}
	return a
}

func w8FractionSet(kp int) generator.Problem {
	den := w8FR(3, 8)
	num := w8FR(1, den-1)
	groups := w8FR(2, 9)
	n := den * groups
	f := map[string]string{}
	w8FI(f, "n", n)
	w8FI(f, "num", num)
	w8FI(f, "den", den)
	switch kp {
	case 1:
		ans := groups * num
		return w8F(kp, fmt.Sprintf("Um conjunto tem %d objetos. \\(%d/%d\\) deles são vermelhos. Quantos são vermelhos? (digite um número)", n, num, den), strconv.Itoa(ans),
			fmt.Sprintf("O conjunto se divide em %d grupos de %d. A fração seleciona %d desses grupos, logo %d objetos são vermelhos.", den, groups, num, ans), f)
	case 2:
		red := groups * num
		return w8F(kp, fmt.Sprintf("Um conjunto tem %d objetos e \\(%d/%d\\) são vermelhos. Quantos não são vermelhos? (digite um número)", n, num, den), strconv.Itoa(n-red),
			fmt.Sprintf("A parte vermelha tem %d objetos, logo o restante é \\(%d-%d=%d\\).", red, n, red, n-red), f)
	default:
		return w8F(kp, fmt.Sprintf("Um conjunto de %d objetos é dividido em %d grupos iguais. Quantos objetos há em cada grupo? (digite um número)", n, den), strconv.Itoa(groups),
			fmt.Sprintf("\\(%d/%d=%d\\), logo cada grupo contém %d objetos.", n, den, groups, groups), f)
	}
}

func w8SameNumerator(kp int) generator.Problem {
	a := w8FR(1, 9)
	b := w8FR(2, 12)
	c := w8FR(2, 12)
	for c == b {
		c = w8FR(2, 12)
	}
	larger := b
	if c < b {
		larger = c
	}
	f := map[string]string{}
	w8FI(f, "a", a)
	w8FI(f, "b", b)
	w8FI(f, "c", c)
	switch kp {
	case 1:
		code := 1
		if c < b {
			code = 2
		}
		return w8F(kp, fmt.Sprintf("Qual fração é maior: \\(%d/%d\\) ou \\(%d/%d\\)? Digite 1 para a primeira e 2 para a segunda.", a, b, a, c), strconv.Itoa(code),
			fmt.Sprintf("Com o mesmo numerador, a fração com menor denominador é maior. O menor denominador é %d, portanto a resposta é %d.", larger, code), f)
	case 2:
		return w8F(kp, fmt.Sprintf("Entre \\(%d/%d\\) e \\(%d/%d\\), qual é o denominador da fração maior? (digite um número)", a, b, a, c), strconv.Itoa(larger),
			fmt.Sprintf("Os denominadores são %d e %d. O menor deles, %d, forma a fração maior.", b, c, larger), f)
	default:
		ans := 0
		if a < b {
			ans = 1
		}
		return w8F(kp, fmt.Sprintf("\\(%d/%d\\) é menor que 1? Digite 1 para sim e 0 para não.", a, b), strconv.Itoa(ans),
			fmt.Sprintf("Uma fração é menor que 1 exatamente quando seu numerador é menor que seu denominador. Aqui %d %s %d, portanto a resposta é %d.", a, map[bool]string{true: "é menor que", false: "não é menor que"}[a < b], b, ans), f)
	}
}

func w8CommonDenominator(kp int) generator.Problem {
	a := w8FR(1, 9)
	b := w8FR(1, 9)
	c := w8FR(2, 12)
	g := w8FGCD(a, b)
	f := map[string]string{}
	w8FI(f, "a", a)
	w8FI(f, "b", b)
	w8FI(f, "c", c)
	w8FI(f, "gcd", g)
	simplify := fmt.Sprintf("O quociente é \\(%d/%d\\). Divida ambos os termos por %d para obter \\(%d/%d\\).", a, b, g, a/g, b/g)
	if g == 1 {
		simplify = fmt.Sprintf("O quociente é \\(%d/%d\\), que já está na forma irredutível.", a, b)
	}
	switch kp {
	case 1:
		return w8F(kp, fmt.Sprintf("Calcule \\(( %d/%d ) / ( %d/%d )\\) e simplifique. Qual é o numerador do quociente simplificado? (digite um número)", a, c, b, c), strconv.Itoa(a/g),
			fmt.Sprintf("O denominador comum se cancela. %s O numerador é %d.", simplify, a/g), f)
	case 2:
		return w8F(kp, fmt.Sprintf("Calcule \\(( %d/%d ) / ( %d/%d )\\) e simplifique. Qual é o denominador do quociente simplificado? (digite um número)", a, c, b, c), strconv.Itoa(b/g),
			fmt.Sprintf("O denominador comum se cancela. %s O denominador é %d.", simplify, b/g), f)
	default:
		return w8F(kp, fmt.Sprintf("Qual é o máximo divisor comum de %d e %d? (digite um número)", a, b), strconv.Itoa(g),
			fmt.Sprintf("O maior inteiro que divide %d e %d é %d, logo o quociente simplifica por um fator de %d.", a, b, g, g), f)
	}
}
