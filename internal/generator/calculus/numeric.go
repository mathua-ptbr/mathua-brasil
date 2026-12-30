package calculus

// The numeric calculus concepts: the limit of a rational sequence, a recursive sequence's term,
// the sum of an arithmetic sequence, the mass of a lamina with uniform density, a definite integral
// by substitution, the mass from a linear density and a higher-order derivative at a point.
//
// Converted to parametric generators scaling with ctx.Difficulty using mathutil primitives
// and structured three-subgoal cognitive derivations in explanations.

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/mathutil"
)

func registerNumeric(reg *generator.Registry) {
	reg.Register("calc.seq.limit_value", &sequenceLimitGen{})
	reg.Register("calc.seq.recursive_value", &recursiveValueGen{})
	reg.Register("calc.seq.arithmetic_sum", &arithmeticSumGen{})
	reg.Register("calc.multi.mass_lamina", &massLaminaGen{})
	reg.Register("calc.integral.substitution_value", &substitutionValueGen{})
	reg.Register("calc.integral.mass_density", &massDensityGen{})
	reg.Register("calc.deriv.higher_order_value", &higherOrderValueGen{})
}

// sequenceLimitGen compares the leading coefficients of a rational sequence.
type sequenceLimitGen struct{}

// squaredPoly writes q n^2 + l n + c without the leading 1 or a zero term, so a
// denominator of 1n^2 + 2n + 6 reads as n^2 + 2n + 6.
func squaredPoly(q, l, c int) string {
	out := fmt.Sprintf("%dn^2", q)
	if q == 1 {
		out = "n^2"
	}
	switch {
	case l == 1:
		out += " + n"
	case l == -1:
		out += " - n"
	case l > 1:
		out += fmt.Sprintf(" + %dn", l)
	case l < -1:
		out += fmt.Sprintf(" - %dn", -l)
	}
	if c > 0 {
		out += fmt.Sprintf(" + %d", c)
	} else if c < 0 {
		out += fmt.Sprintf(" - %d", -c)
	}
	return out
}

func (g *sequenceLimitGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	maxRatio := mathutil.ScaleInt(ctx.Difficulty, 3, 10)
	ratio := 1 + rand.Intn(maxRatio)
	maxD := mathutil.ScaleInt(ctx.Difficulty, 2, 6)
	d := 1 + rand.Intn(maxD)
	for (ratio*d)%10 == 1 && ratio*d > 1 {
		ratio++
	}
	a := ratio * d
	b, c := rand.Intn(10), rand.Intn(10)
	e, f := rand.Intn(10), rand.Intn(10)
	ans := strconv.Itoa(ratio)

	q := fmt.Sprintf("Encontre \\(\\lim_{n \\to \\infty} \\frac{%s}{%s}\\).", squaredPoly(a, b, c), squaredPoly(d, e, f))
	exp := fmt.Sprintf("Meta 1: Enunciar a fórmula que rege o problema. Para uma sequência racional a_n = P(n)/Q(n) em que numerador e denominador têm o mesmo grau 2, o limite quando n tende ao infinito é igual à razão dos coeficientes líderes: lim_{n → ∞} a_n = a_2 / b_2.\n\nMeta 2: Substituir os parâmetros. Identifique os coeficientes líderes quadráticos: o numerador %s tem coeficiente líder %d e o denominador %s tem coeficiente líder %d.\n\nMeta 3: Calcular e simplificar. Divida os coeficientes líderes: lim_{n → ∞} a_n = %d / %d = %d.",
		squaredPoly(a, b, c), a, squaredPoly(d, e, f), d, a, d, ratio)

	return generator.Problem{
		Question:    q,
		Answer:      ans,
		Explanation: exp,
		Facts: map[string]string{
			"answer": ans,
		},
	}
}

// recursiveValueGen iterates an affine recurrence relation.
type recursiveValueGen struct{}

func (g *recursiveValueGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	maxStart := mathutil.ScaleInt(ctx.Difficulty, 4, 12)
	start := 1 + rand.Intn(maxStart)
	maxR := mathutil.ScaleInt(ctx.Difficulty, 2, 4)
	r := 2 + rand.Intn(maxR)
	maxC := mathutil.ScaleInt(ctx.Difficulty, 3, 10)
	c := 1 + rand.Intn(maxC)
	maxSteps := mathutil.ScaleInt(ctx.Difficulty, 3, 7)
	steps := 2 + rand.Intn(maxSteps)
	target := steps + 1

	v := start
	for i := 0; i < steps; i++ {
		v = r*v + c
	}
	ans := strconv.Itoa(v)

	q := fmt.Sprintf("Uma sequência é definida por \\(a_1 = %d\\) e \\(a_{n+1} = %da_n %+d\\). Encontre \\(a_{%d}\\).", start, r, c, target)
	exp := fmt.Sprintf("Meta 1: Enunciar a fórmula que rege o problema. Uma relação de recorrência afim a_{n+1} = r·a_n + c é resolvida gerando iterativamente os termos a partir do termo inicial a_1.\n\nMeta 2: Substituir os parâmetros. Comece com a_1 = %d e aplique o passo recursivo a_{n+1} = %da_n %+d ao longo de %d iterações para chegar ao índice de termo %d.\n\nMeta 3: Calcular e simplificar. Avaliar a recorrência sucessivas vezes resulta em a_%d = %d.",
		start, r, c, steps, target, target, v)

	return generator.Problem{
		Question:    q,
		Answer:      ans,
		Explanation: exp,
		Facts: map[string]string{
			"start":  strconv.Itoa(start),
			"r":      strconv.Itoa(r),
			"target": strconv.Itoa(target),
			"answer": ans,
		},
	}
}

// arithmeticSumGen evaluates the sum of an arithmetic sequence.
type arithmeticSumGen struct{}

func (g *arithmeticSumGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	maxA := mathutil.ScaleInt(ctx.Difficulty, 5, 20)
	a := rand.Intn(2*maxA+1) - maxA
	maxD := mathutil.ScaleInt(ctx.Difficulty, 3, 10)
	d := 1 + rand.Intn(maxD)
	maxNHalf := mathutil.ScaleInt(ctx.Difficulty, 3, 8)
	nHalf := 1 + rand.Intn(maxNHalf)
	n := 2 * nHalf // even so n/2 is whole
	sum := n * (2*a + (n-1)*d) / 2
	ans := strconv.Itoa(sum)

	q := fmt.Sprintf("Encontre a soma da progressão aritmética com primeiro termo %d, razão %d e %d termos.", a, d, n)
	exp := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula que rege o problema. A soma dos primeiros n termos de uma progressão aritmética é dada por S_n = (n/2)·[2a + (n - 1)d].\n\nSubobjetivo 2: Substituir os parâmetros. Substitua o termo inicial a = %d, a razão d = %d e a quantidade de termos n = %d na fórmula do somatório: S_%d = (%d/2)·[2(%d) + (%d - 1)(%d)].\n\nSubobjetivo 3: Calcular e simplificar. Calcule dentro dos colchetes: 2(%d) + (%d)(%d) = %d + %d = %d. Multiplicando por n/2 = %d obtém-se S_%d = %d · %d = %d.",
		a, d, n, n, n, a, n, d, a, n-1, d, 2*a, (n-1)*d, 2*a+(n-1)*d, nHalf, n, nHalf, 2*a+(n-1)*d, sum)

	return generator.Problem{
		Question:    q,
		Answer:      ans,
		Explanation: exp,
		Facts: map[string]string{
			"first_term": strconv.Itoa(a),
			"difference": strconv.Itoa(d),
			"terms":      strconv.Itoa(n),
			"answer":     ans,
		},
	}
}

// massLaminaGen calculates the mass of a rectangular lamina with uniform density.
type massLaminaGen struct{}

func (g *massLaminaGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	maxRho := mathutil.ScaleInt(ctx.Difficulty, 4, 12)
	rho := 1 + rand.Intn(maxRho)
	maxW := mathutil.ScaleInt(ctx.Difficulty, 4, 15)
	w := 2 + rand.Intn(maxW)
	maxH := mathutil.ScaleInt(ctx.Difficulty, 4, 15)
	h := 2 + rand.Intn(maxH)
	mass := rho * w * h
	ans := strconv.Itoa(mass)

	q := fmt.Sprintf("Uma lâmina retangular mede %d unidades por %d unidades e tem densidade uniforme %d por unidade de área. Determine sua massa.", w, h, rho)
	exp := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula que rege o problema. Para uma lâmina plana com densidade superficial uniforme ρ sobre a região R, a massa total é M = ρ · Área(R) = ρ · (largura · altura).\n\nSubobjetivo 2: Substituir os parâmetros. Substitua a largura %d, a altura %d e a densidade %d na fórmula da massa total.\n\nSubobjetivo 3: Calcular e simplificar. Calcule a área %d · %d = %d e multiplique pela densidade: M = %d · %d = %d unidades.",
		w, h, rho, w, h, w*h, rho, w*h, mass)

	return generator.Problem{
		Question:    q,
		Answer:      ans,
		Explanation: exp,
		Facts: map[string]string{
			"width":   strconv.Itoa(w),
			"height":  strconv.Itoa(h),
			"density": strconv.Itoa(rho),
			"answer":  ans,
		},
	}
}

// substitutionValueGen evaluates a definite integral using u-substitution.
type substitutionValueGen struct{}

func (g *substitutionValueGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	maxA := mathutil.ScaleInt(ctx.Difficulty, 3, 8)
	aHalf := 1 + rand.Intn(maxA)
	a := 2 * aHalf // even so ((a^2+1)^2 - 1)/2 is whole
	uTop := a*a + 1
	v := (uTop*uTop - 1) / 2
	ans := strconv.Itoa(v)

	q := fmt.Sprintf("Calcule \\(\\int_0^{%d} 2x(x^2 + 1)\\,dx\\).", a)
	exp := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula que rege o problema. Por substituição simples, uma integral ∫_α^β g'(x) f(g(x)) dx transforma-se em ∫_{g(α)}^{g(β)} f(u) du usando a substituição u = g(x) e o diferencial du = g'(x) dx.\n\nSubobjetivo 2: Substituir os parâmetros. Seja u = x^2 + 1, de modo que du = 2x dx. Quando x = 0, u = 0^2 + 1 = 1; quando x = %d, u = (%d)^2 + 1 = %d. A integral torna-se ∫_1^{%d} u du.\n\nSubobjetivo 3: Calcular e simplificar. Integre para obter [u^2 / 2]_1^{%d} = (%d^2 - 1^2) / 2 = (%d - 1) / 2 = %d.",
		a, a, uTop, uTop, uTop, uTop, uTop*uTop, v)

	return generator.Problem{
		Question:    q,
		Answer:      ans,
		Explanation: exp,
		Facts: map[string]string{
			"a":      strconv.Itoa(a),
			"answer": ans,
		},
	}
}

// massDensityGen integrates a linear density function along a one-dimensional rod.
type massDensityGen struct{}

func (g *massDensityGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	maxK := mathutil.ScaleInt(ctx.Difficulty, 3, 10)
	kHalf := 1 + rand.Intn(maxK)
	k := 2 * kHalf // even so k L^2 / 2 is whole
	maxL := mathutil.ScaleInt(ctx.Difficulty, 4, 15)
	l := 1 + rand.Intn(maxL)
	v := kHalf * l * l
	ans := strconv.Itoa(v)

	q := fmt.Sprintf("Uma haste de comprimento %d tem densidade linear \\(\\rho(x) = %dx\\) a uma distância \\(x\\) de uma das extremidades. Determine sua massa.", l, k)
	exp := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula que rege o problema. A massa total de uma haste reta de comprimento L com densidade linear variável ρ(x) é dada por M = ∫_0^L ρ(x) dx.\n\nSubobjetivo 2: Substituir os parâmetros. Insira a função densidade linear ρ(x) = %dx e o limite superior de integração L = %d: M = ∫_0^{%d} %dx dx.\n\nSubobjetivo 3: Calcular e simplificar. Encontre a primitiva e calcule nos limites: M = [%d x^2 / 2]_0^{%d} = %d(%d)^2 = %d(%d) = %d.",
		k, l, l, k, k, l, kHalf, l, kHalf, l*l, v)

	return generator.Problem{
		Question:    q,
		Answer:      ans,
		Explanation: exp,
		Facts: map[string]string{
			"length": strconv.Itoa(l),
			"k":      strconv.Itoa(k),
			"answer": ans,
		},
	}
}

// higherOrderValueGen evaluates a higher-order derivative of a monomial power function at a point.
type higherOrderValueGen struct{}

func (g *higherOrderValueGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	maxN := mathutil.ScaleInt(ctx.Difficulty, 3, 6)
	n := 3 + rand.Intn(maxN-2)
	k := 1 + rand.Intn(n-1)
	maxA := mathutil.ScaleInt(ctx.Difficulty, 2, 4)
	a := 1 + rand.Intn(maxA)

	coef := 1
	for i := 0; i < k; i++ {
		coef *= (n - i)
	}
	pw := 1
	for i := 0; i < n-k; i++ {
		pw *= a
	}
	v := coef * pw
	ans := strconv.Itoa(v)

	q := fmt.Sprintf("Para \\(f(x) = x^{%d}\\), determine \\(f^{(%d)}(%d)\\).", n, k, a)
	exp := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula que rege o problema. A derivação repetida usando a regra da potência fornece a k-ésima derivada de f(x) = x^n como f^{(k)}(x) = [n! / (n - k)!] · x^{n - k} para ordem 1 ≤ k ≤ n.\n\nSubobjetivo 2: Substituir os parâmetros. Para grau n = %d e ordem de derivada k = %d, o coeficiente fatorial decrescente é %d! / (%d - %d)! = %d. A derivada é f^{(%d)}(x) = %d x^{%d}.\n\nSubobjetivo 3: Calcular e simplificar. Calcule a derivada em x = %d: f^{(%d)}(%d) = %d · (%d)^{%d} = %d · %d = %d.",
		n, k, n, n, k, coef, k, coef, n-k, a, k, a, coef, a, n-k, coef, pw, v)

	return generator.Problem{
		Question:    q,
		Answer:      ans,
		Explanation: exp,
		Facts: map[string]string{
			"n":      strconv.Itoa(n),
			"k":      strconv.Itoa(k),
			"a":      strconv.Itoa(a),
			"answer": ans,
		},
	}
}
