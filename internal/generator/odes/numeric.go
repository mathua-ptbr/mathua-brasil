package odes

// The numeric differential-equations concepts: an initial value problem
// evaluated at a point, the sum of a characteristic equation's roots, a non-zero equilibrium,
// the Wronskian of two powers, the number of Euler steps between two points, the Laplace transform
// of a power evaluated at a point and the discriminant that classifies a second-order PDE.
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
	reg.Register("ode.ivp.evaluate", &ivpEvaluateGen{})
	reg.Register("ode.characteristic.sum", &characteristicSumGen{})
	reg.Register("ode.equilibrium.nonzero", &equilibriumGen{})
	reg.Register("ode.wronskian", &wronskianGen{})
	reg.Register("ode.numerical.steps", &eulerStepsGen{})
	reg.Register("ode.laplace.value", &laplaceValueGen{})
	reg.Register("ode.pde.discriminant", &pdeDiscriminantGen{})
}

// ivpEvaluateGen integrates a linear forcing and evaluates the solution at a point.
type ivpEvaluateGen struct{}

func (g *ivpEvaluateGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	maxA := mathutil.ScaleInt(ctx.Difficulty, 3, 8)
	aHalf := 1 + rand.Intn(maxA)
	a := 2 * aHalf // even so a/2 is whole
	maxB := mathutil.ScaleInt(ctx.Difficulty, 4, 12)
	b := rand.Intn(2*maxB+1) - maxB
	if b == 0 {
		b = 1
	}
	maxC := mathutil.ScaleInt(ctx.Difficulty, 5, 15)
	c := rand.Intn(2*maxC+1) - maxC
	if c == 0 {
		c = 2
	}
	maxT := mathutil.ScaleInt(ctx.Difficulty, 2, 6)
	t := 1 + rand.Intn(maxT)

	v := aHalf*t*t + b*t + c
	ans := strconv.Itoa(v)
	q := fmt.Sprintf("Resolva \\(y' = %dx %+d\\) com \\(y(0) = %d\\) e encontre \\(y(%d)\\).", a, b, c, t)
	exp := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula governante. A solução de uma equação diferencial linear de primeira ordem y' = f(x) é obtida por integração indefinida y(x) = ∫ f(x) dx + C, com a constante de integração C determinada pela condição inicial y(0).\n\nSubobjetivo 2: Substituir os parâmetros. Integre o lado direito para obter y(x) = (%d/2)x^2 %+dx + C = %dx^2 %+dx + C. Aplicando a condição inicial y(0) = %d, obtém-se C = %d, então a solução particular é y(x) = %dx^2 %+dx %+d.\n\nSubobjetivo 3: Avaliar e simplificar. Substitua x = %d na solução particular: y(%d) = %d(%d)^2 %+d(%d) %+d = %d.",
		a, b, aHalf, b, c, c, aHalf, b, c, t, t, aHalf, t, b, t, c, v)

	return generator.Problem{
		Question:    q,
		Answer:      ans,
		Explanation: exp,
		Facts: map[string]string{
			"a":      strconv.Itoa(a),
			"b":      strconv.Itoa(b),
			"c":      strconv.Itoa(c),
			"t":      strconv.Itoa(t),
			"answer": ans,
		},
	}
}

// characteristicSumGen uses Vieta's formulas to compute the sum of roots.
type characteristicSumGen struct{}

func (g *characteristicSumGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	maxA := mathutil.ScaleInt(ctx.Difficulty, 2, 6)
	a := 2 + rand.Intn(maxA)
	maxK := mathutil.ScaleInt(ctx.Difficulty, 3, 8)
	k := rand.Intn(2*maxK+1) - maxK
	if k == 0 {
		k = 2
	}
	b := a * k
	maxC := mathutil.ScaleInt(ctx.Difficulty, 5, 20)
	c := 1 + rand.Intn(maxC)
	sum := -b / a
	ans := strconv.Itoa(sum)

	q := fmt.Sprintf("Para a equação \\(%dy'' %+dy' %+dy = 0\\), qual é a soma das raízes da equação característica?", a, b, c)
	exp := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula governante. Para uma equação diferencial linear homogênea de segunda ordem com coeficientes constantes ar^2 + br + c = 0, as fórmulas de Vieta afirmam que a soma das raízes características satisfaz r₁ + r₂ = -b/a.\n\nSubobjetivo 2: Substituir os parâmetros. O polinômio característico para a equação diferencial é %dr^2 %+dr %+d = 0 com coeficiente líder a = %d e coeficiente linear b = %d.\n\nSubobjetivo 3: Avaliar e simplificar. Calcule a soma das raízes: r₁ + r₂ = -(%d)/%d = %d.",
		a, b, c, a, b, b, a, sum)

	return generator.Problem{
		Question:    q,
		Answer:      ans,
		Explanation: exp,
		Facts: map[string]string{
			"a":      strconv.Itoa(a),
			"b":      strconv.Itoa(b),
			"c":      strconv.Itoa(c),
			"answer": ans,
		},
	}
}

// equilibriumGen asks for the non-zero equilibrium of a logistic form whose
// capacity is not printed as the answer.
//
// It used to draw the capacity a and ask for it, so every one of 500 sampled
// draws printed its own answer in the stem: the question tested copying, not
// solving. Writing the model as y' = a y - b y^2 keeps the same equilibrium set
// and makes the non-zero one a/b, a division the learner has to perform.
type equilibriumGen struct{}

func (g *equilibriumGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	maxB := mathutil.ScaleInt(ctx.Difficulty, 4, 12)
	b := 2 + rand.Intn(maxB)
	maxQ := mathutil.ScaleInt(ctx.Difficulty, 8, 30)
	q := 1 + rand.Intn(maxQ)
	a := b * q
	ans := strconv.Itoa(q)

	question := fmt.Sprintf("O modelo populacional \\(y' = %dy - %dy^{2}\\) tem dois equilíbrios. Qual é o não nulo?", a, b)
	exp := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula governante. Um ponto de equilíbrio y* de uma equação diferencial autônoma y' = f(y) satisfaz f(y*) = 0.\n\nSubobjetivo 2: Substituir os parâmetros. Fatore o lado direito: %dy - %dy^2 = y(%d - %dy). O produto se anula em y = 0 e onde %d - %dy = 0.\n\nSubobjetivo 3: Avaliar e simplificar. Resolva %d - %dy = 0 para obter y = %d/%d = %d, o equilíbrio não nulo.",
		a, b, a, b, a, b, a, b, a, b, q)

	return generator.Problem{
		Question:    question,
		Answer:      ans,
		Explanation: exp,
		Facts: map[string]string{
			"a":      strconv.Itoa(a),
			"b":      strconv.Itoa(b),
			"answer": ans,
		},
	}
}

// wronskianGen evaluates the Wronskian of two power functions at a point.
type wronskianGen struct{}

func (g *wronskianGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	maxM := mathutil.ScaleInt(ctx.Difficulty, 2, 4)
	m := rand.Intn(maxM)
	maxDelta := mathutil.ScaleInt(ctx.Difficulty, 3, 5)
	delta := 1 + rand.Intn(maxDelta)
	n := m + delta
	// The evaluation point starts at two: at x = 1 the answer is just n - m,
	// which throws away the exponent and collapses distinct pairs onto one value.
	maxX := mathutil.ScaleInt(ctx.Difficulty, 2, 3)
	x := 2 + rand.Intn(maxX)
	expVal := m + n - 1
	v := delta * powInt(x, expVal)
	ans := strconv.Itoa(v)

	q := fmt.Sprintf("Encontre o wronskiano \\(W(x^{%d}, x^{%d})\\) avaliado em \\(x = %d\\).", m, n, x)
	exp := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula governante. O wronskiano de duas funções diferenciáveis f(x) e g(x) é definido pelo determinante W(f, g)(x) = f(x)g'(x) - f'(x)g(x).\n\nSubobjetivo 2: Substituir os parâmetros. Diferenciando f(x) = x^{%d}, obtém-se f'(x) = %d x^{%d}. Diferenciando g(x) = x^{%d}, obtém-se g'(x) = %d x^{%d}. O wronskiano é W(x) = x^{%d}(%d x^{%d}) - (%d x^{%d})x^{%d} = (%d - %d)x^{%d} = %d x^{%d}.\n\nSubobjetivo 3: Avaliar e simplificar. Avalie a expressão em x = %d: W(%d) = %d(%d)^{%d} = %d.",
		m, m, m-1, n, n, n-1, m, n, n-1, m, m-1, n, n, m, expVal, delta, expVal, x, x, delta, x, expVal, v)

	return generator.Problem{
		Question:    q,
		Answer:      ans,
		Explanation: exp,
		Facts: map[string]string{
			"m":      strconv.Itoa(m),
			"n":      strconv.Itoa(n),
			"x":      strconv.Itoa(x),
			"answer": ans,
		},
	}
}

// eulerStepsGen asks how many steps a step size needs to cross an interval.
type eulerStepsGen struct{}

func (g *eulerStepsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	maxH := mathutil.ScaleInt(ctx.Difficulty, 2, 6)
	h := 1 + rand.Intn(maxH)
	maxSteps := mathutil.ScaleInt(ctx.Difficulty, 6, 30)
	steps := 2 + rand.Intn(maxSteps)
	maxA := mathutil.ScaleInt(ctx.Difficulty, 4, 15)
	a := rand.Intn(maxA + 1)
	b := a + h*steps
	ans := strconv.Itoa(steps)

	q := fmt.Sprintf("O método de Euler vai de \\(x = %d\\) a \\(x = %d\\) com passo \\(h = %d\\). Quantos passos ele dá?", a, b, h)
	exp := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula governante. O número de passos de discretização uniforme N em um intervalo [a, b] com passo h é dado por N = (b - a)/h.\n\nSubobjetivo 2: Substituir os parâmetros. Defina o limite inferior a = %d, o limite superior b = %d e o passo h = %d na fórmula da contagem de passos.\n\nSubobjetivo 3: Avaliar e simplificar. Calcule N = (%d - %d)/%d = %d/%d = %d passos.",
		a, b, h, b, a, h, b-a, h, steps)

	return generator.Problem{
		Question:    q,
		Answer:      ans,
		Explanation: exp,
		Facts: map[string]string{
			"a":      strconv.Itoa(a),
			"b":      strconv.Itoa(b),
			"h":      strconv.Itoa(h),
			"answer": ans,
		},
	}
}

// laplaceValueGen evaluates the Laplace transform of a monomial at a point.
//
// The three knowledge points ask three different integer facts about the same
// transform: the value at s = 1, the power of s in the denominator and the
// ratio of two consecutive transforms. Every answer is an integer because the
// concept ships with the numeric grader.
type laplaceValueGen struct{}

func laplaceFactorial(n int) int {
	f := 1
	for i := 2; i <= n; i++ {
		f *= i
	}
	return f
}

func (g *laplaceValueGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := odeBridgeOrdinal(ctx)
	switch o {
	case 1:
		n := 1 + rand.Intn(12)
		f := laplaceFactorial(n)
		ans := strconv.Itoa(f)
		q := fmt.Sprintf("Avalie a transformada de Laplace \\(L\\{t^{%d}\\}(s)\\) em \\(s = 1\\).", n)
		exp := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula geral. A transformada de Laplace da função potência t^n para um inteiro não negativo n é L{t^n}(s) = n! / s^{n+1} para s > 0.\n\nSubobjetivo 2: Substituir os parâmetros. Substitua a potência n = %d e o ponto de avaliação s = 1 na transformada: L{t^%d}(1) = %d! / 1^{%d}.\n\nSubobjetivo 3: Calcular e simplificar. Calcule o fatorial %d! = %d e divida por 1: %d / 1 = %d.",
			n, n, n, n+1, n, f, f, f)
		return generator.Problem{
			Question:    q,
			Answer:      ans,
			Explanation: exp,
			Facts:       map[string]string{"n": strconv.Itoa(n), "s": "1", "answer": ans},
			KPOrdinal:   o,
		}
	case 2:
		n := rand.Intn(13)
		ans := strconv.Itoa(n + 1)
		q := fmt.Sprintf("Para a transformada \\(L\\{t^{%d}\\}(s)\\) escrita como n! sobre s elevado a n + 1, insira o expoente de s no denominador.", n)
		exp := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula geral. A transformada de Laplace de t^n é L{t^n}(s) = n! / s^{n+1}, então o denominador contém s elevado à potência n + 1.\n\nSubobjetivo 2: Substituir os parâmetros. A potência na questão é n = %d, então o expoente é n + 1 = %d.\n\nSubobjetivo 3: Calcular e simplificar. O denominador é s elevado à potência %d.",
			n, n+1, n+1)
		return generator.Problem{
			Question:    q,
			Answer:      ans,
			Explanation: exp,
			Facts:       map[string]string{"n": strconv.Itoa(n), "answer": ans},
			KPOrdinal:   o,
		}
	default:
		n := 1 + rand.Intn(12)
		ans := strconv.Itoa(n + 1)
		q := fmt.Sprintf("Em \\(s = 1\\) a transformada de \\(t^{%d}\\) é igual a %d!. Insira a transformada da próxima potência em \\(s = 1\\) dividida pela transformada de \\(t^{%d}\\) em \\(s = 1\\).",
			n, n, n)
		exp := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula geral. Como L{t^n}(1) = n!, a razão das transformadas consecutivas é L{t^(n+1)}(1) / L{t^n}(1) = (n+1)! / n!.\n\nSubobjetivo 2: Substituir os parâmetros. Com n = %d o numerador é %d! e o denominador é %d!.\n\nSubobjetivo 3: Calcular e simplificar. A razão dos fatoriais (n+1)! / n! é igual a n + 1, que é %d.",
			n, n+1, n, n+1)
		return generator.Problem{
			Question:    q,
			Answer:      ans,
			Explanation: exp,
			Facts:       map[string]string{"n": strconv.Itoa(n), "answer": ans},
			KPOrdinal:   o,
		}
	}
}

// pdeDiscriminantGen computes B^2 - 4AC for a second-order linear PDE.
type pdeDiscriminantGen struct{}

func (g *pdeDiscriminantGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	maxA := mathutil.ScaleInt(ctx.Difficulty, 3, 10)
	a := 1 + rand.Intn(maxA)
	maxB := mathutil.ScaleInt(ctx.Difficulty, 4, 12)
	b := rand.Intn(2*maxB+1) - maxB
	maxC := mathutil.ScaleInt(ctx.Difficulty, 3, 10)
	c := 1 + rand.Intn(maxC)
	d := b*b - 4*a*c
	ans := strconv.Itoa(d)

	q := fmt.Sprintf("Para a equação \\(%du_{xx} %+du_{xy} %+du_{yy} = 0\\), encontre o discriminante \\(B^2 - 4AC\\).", a, b, c)
	exp := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula geral. Para uma EDP linear de segunda ordem em duas variáveis A u_{xx} + B u_{xy} + C u_{yy} = 0, o discriminante é definido como Δ = B^2 - 4AC.\n\nSubobjetivo 2: Substituir os parâmetros. Identifique os coeficientes A = %d, B = %d e C = %d na equação.\n\nSubobjetivo 3: Calcular e simplificar. Calcule Δ = (%d)^2 - 4(%d)(%d) = %d - %d = %d.",
		a, b, c, b, a, c, b*b, 4*a*c, d)

	return generator.Problem{
		Question:    q,
		Answer:      ans,
		Explanation: exp,
		Facts: map[string]string{
			"a":      strconv.Itoa(a),
			"b":      strconv.Itoa(b),
			"c":      strconv.Itoa(c),
			"answer": ans,
		},
	}
}

func smallInt(lo, hi int) int {
	if hi < lo {
		hi = lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func powInt(b, e int) int {
	r := 1
	for i := 0; i < e; i++ {
		r *= b
	}
	return r
}
