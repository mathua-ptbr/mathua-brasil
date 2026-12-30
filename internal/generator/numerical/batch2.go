package numerical

// The second numerical-analysis batch: the twenty concepts that close the
// domain with the rest of interpolation and approximation, numerical
// integration, and numerical linear algebra.
//
// The first batch measured error, found roots and started interpolating. This
// batch finishes the reconstruction of a function from data (least squares, the
// normal equations, orthogonal polynomials and the dangers of extrapolation),
// replaces the exact integral with a weighted sum of function values
// (trapezoid, midpoint, Simpson, composite rules, Romberg, Gaussian and
// adaptive quadrature, and improper integrals), and solves the linear system
// (Gaussian elimination, pivoting, LU, Jacobi, Gauss-Seidel, the power method
// and least squares by QR).
//
// Nine concepts are multiple choice and eleven are numeric. Every numeric
// generator publishes the parameters its answer follows from, so the tests
// recompute the answer rather than trusting the author's arithmetic.

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/mathutil"
)

// ---------------------------------------------------------------------------
// Least squares (numeric)
// ---------------------------------------------------------------------------

type leastSquaresGen struct{}

func (g *leastSquaresGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	var xs, ys []int
	var bVal float64
	var answer string
	var xbar, ybar, sxx, sxy float64

	collision := true
	for iter := 0; iter < 100; iter++ {
		numPoints := 3
		if tier == 2 {
			numPoints = 4
		}
		xStart := rand.Intn(3)
		step := 1
		if tier > 0 && rand.Float64() < 0.4 {
			step = 2
		}
		xs = make([]int, numPoints)
		for i := 0; i < numPoints; i++ {
			xs[i] = xStart + i*step
		}

		slopeBase := 1 + rand.Intn(2+tier*2)
		intercept := rand.Intn(4 + tier*3)
		ys = make([]int, numPoints)
		for i := 0; i < numPoints; i++ {
			noise := rand.Intn(3) - 1 // -1, 0 or 1
			ys[i] = intercept + slopeBase*xs[i] + noise
			if ys[i] < 0 {
				ys[i] = 0
			}
		}

		n := float64(len(xs))
		var sx, sy float64
		for i := range xs {
			sx += float64(xs[i])
			sy += float64(ys[i])
		}
		xbar = sx / n
		ybar = sy / n
		sxx, sxy = 0, 0
		for i := range xs {
			dx := float64(xs[i]) - xbar
			sxx += dx * dx
			sxy += dx * (float64(ys[i]) - ybar)
		}
		if sxx == 0 {
			continue
		}
		bVal = sxy / sxx
		answer = decimal6(bVal)

		// Avoid read-off: answer should not match any x or y
		collision = false
		for _, x := range xs {
			if strconv.Itoa(x) == answer {
				collision = true
				break
			}
		}
		for _, y := range ys {
			if strconv.Itoa(y) == answer {
				collision = true
				break
			}
		}
		if !collision {
			break
		}
	}

	if collision {
		xs = []int{1, 3, 5}
		ys = []int{3, 6, 12}
		xbar, ybar, sxx, sxy = 3, 7, 8, 18
		bVal = 2.25
		answer = "2.25"
	}

	xsStrs := make([]string, len(xs))
	ysStrs := make([]string, len(ys))
	for i := range xs {
		xsStrs[i] = strconv.Itoa(xs[i])
		ysStrs[i] = strconv.Itoa(ys[i])
	}

	subgoal1 := "Subobjetivo 1: Enunciar a fórmula que rege o cálculo. O coeficiente angular b da reta de regressão por mínimos quadrados y = a + b x é dado por b = s_xy / s_xx, onde s_xy = \\sum (x_i - \\bar{x})(y_i - \\bar{y}) e s_xx = \\sum (x_i - \\bar{x})^2."
	subgoal2 := fmt.Sprintf("Subobjetivo 2: Substituir os parâmetros. Para os pontos dados, as médias amostrais são \\bar{x} = %s e \\bar{y} = %s. A soma cruzada centrada é s_xy = %s e a soma de quadrados centrada é s_xx = %s.",
		decimal6(xbar), decimal6(ybar), decimal6(sxy), decimal6(sxx))
	subgoal3 := fmt.Sprintf("Subobjetivo 3: Calcular e simplificar. A divisão resulta no coeficiente angular b = %s / %s = %s.",
		decimal6(sxy), decimal6(sxx), answer)

	return generator.Problem{
		Question: "A reta de mínimos quadrados y = a + b x pelos pontos com valores de x " + strings.Join(xsStrs, ", ") +
			" e valores de y " + strings.Join(ysStrs, ", ") + " tem coeficiente angular b igual à soma centrada de x vezes y dividida pela soma centrada de x ao quadrado. Qual é b? (insira um decimal)",
		Answer:      answer,
		Explanation: strings.Join([]string{subgoal1, subgoal2, subgoal3}, " "),
		Facts: map[string]string{
			"xs": strings.Join(xsStrs, ","), "ys": strings.Join(ysStrs, ","), "answer": answer,
		},
	}
}

// ---------------------------------------------------------------------------
// The normal equations (numeric)
// ---------------------------------------------------------------------------

type normalEquationsGen struct{}

func (g *normalEquationsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	var xs, ys []int
	var aVal, bVal float64
	var answer string
	var xbar, ybar, sxx, sxy float64

	collision := true
	for iter := 0; iter < 100; iter++ {
		numPoints := 3
		if tier == 2 {
			numPoints = 4
		}
		xStart := rand.Intn(3)
		step := 1
		if tier > 0 && rand.Float64() < 0.4 {
			step = 2
		}
		xs = make([]int, numPoints)
		for i := 0; i < numPoints; i++ {
			xs[i] = xStart + i*step
		}

		slopeBase := 1 + rand.Intn(2+tier*2)
		intercept := 1 + rand.Intn(3+tier*3)
		ys = make([]int, numPoints)
		for i := 0; i < numPoints; i++ {
			noise := rand.Intn(3) - 1
			ys[i] = intercept + slopeBase*xs[i] + noise
			if ys[i] < 0 {
				ys[i] = 0
			}
		}

		n := float64(len(xs))
		var sx, sy float64
		for i := range xs {
			sx += float64(xs[i])
			sy += float64(ys[i])
		}
		xbar = sx / n
		ybar = sy / n
		sxx, sxy = 0, 0
		for i := range xs {
			dx := float64(xs[i]) - xbar
			sxx += dx * dx
			sxy += dx * (float64(ys[i]) - ybar)
		}
		if sxx == 0 {
			continue
		}
		bVal = sxy / sxx
		aVal = ybar - bVal*xbar
		answer = decimal6(aVal)

		// Avoid read-off: answer should not match any x or y
		collision = false
		for _, x := range xs {
			if strconv.Itoa(x) == answer {
				collision = true
				break
			}
		}
		for _, y := range ys {
			if strconv.Itoa(y) == answer {
				collision = true
				break
			}
		}
		if !collision {
			break
		}
	}

	if collision {
		xs = []int{1, 3, 5}
		ys = []int{3, 6, 12}
		xbar, ybar, sxx, sxy = 3, 7, 8, 18
		bVal = 2.25
		aVal = 0.25
		answer = "0.25"
	}

	xsStrs := make([]string, len(xs))
	ysStrs := make([]string, len(ys))
	for i := range xs {
		xsStrs[i] = strconv.Itoa(xs[i])
		ysStrs[i] = strconv.Itoa(ys[i])
	}

	subgoal1 := "Subobjetivo 1: Enunciar a fórmula que rege o cálculo. As equações normais para mínimos quadrados determinam que a reta de regressão passa pelo centroide dos dados, dando o intercepto a = \\bar{y} - b \\bar{x}, onde b = s_xy / s_xx."
	subgoal2 := fmt.Sprintf("Subobjetivo 2: Substituir os parâmetros. Para os dados amostrais, as médias amostrais são \\bar{x} = %s e \\bar{y} = %s com coeficiente angular b = %s.",
		decimal6(xbar), decimal6(ybar), decimal6(bVal))
	subgoal3 := fmt.Sprintf("Subobjetivo 3: Calcular e simplificar. Calcular o intercepto dá a = %s - (%s * %s) = %s.",
		decimal6(ybar), decimal6(bVal), decimal6(xbar), answer)

	return generator.Problem{
		Question: "As equações normais para a reta de mínimos quadrados y = a + b x pelos pontos com valores de x " + strings.Join(xsStrs, ", ") +
			" e valores de y " + strings.Join(ysStrs, ", ") + " dão o intercepto a = média(y) − b·média(x). Qual é a? (insira um decimal)",
		Answer:      answer,
		Explanation: strings.Join([]string{subgoal1, subgoal2, subgoal3}, " "),
		Facts: map[string]string{
			"xs": strings.Join(xsStrs, ","), "ys": strings.Join(ysStrs, ","), "answer": answer,
		},
	}
}

// ---------------------------------------------------------------------------
// Orthogonal polynomials (multiple choice)
// ---------------------------------------------------------------------------

type orthogonalGen struct{}

func (g *orthogonalGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return orthogonalProblem()
}

// ---------------------------------------------------------------------------
// Extrapolation (multiple choice)
// ---------------------------------------------------------------------------

type extrapolationGen struct{}

func (g *extrapolationGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return extrapolationProblem()
}

// ---------------------------------------------------------------------------
// The trapezoid rule (numeric)
// ---------------------------------------------------------------------------

type trapezoidGen struct{}

func (g *trapezoidGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	var a, b int
	var answer string
	var est float64

	for iter := 0; iter < 10; iter++ {
		a = rand.Intn(3 + tier*2)
		width := 1 + rand.Intn(3+tier*2)
		b = a + width

		fA := a * a
		fB := b * b
		est = float64(b-a) * float64(fA+fB) / 2.0
		answer = decimal6(est)

		if answer != strconv.Itoa(a) && answer != strconv.Itoa(b) {
			break
		}
	}

	subgoal1 := "Subobjetivo 1: Enunciar a fórmula que rege o cálculo. A regra do trapézio de intervalo único aproxima a integral definida por T = (b - a)(f(a) + f(b)) / 2."
	subgoal2 := fmt.Sprintf("Subobjetivo 2: Substituir os parâmetros. Para f(x) = x² no intervalo [%d, %d], a largura é b - a = %d, com f(%d) = %d e f(%d) = %d.",
		a, b, b-a, a, a*a, b, b*b)
	subgoal3 := fmt.Sprintf("Subobjetivo 3: Avaliar e simplificar. Avaliar a soma do trapézio dá (%d)(%d + %d) / 2 = %s.",
		b-a, a*a, b*b, answer)

	return generator.Problem{
		Question: "A regra do trapézio estima a integral de f no intervalo de a até b por (b − a)(f(a) + f(b))/2. Para f(x) = x², a = " +
			strconv.Itoa(a) + " e b = " + strconv.Itoa(b) + ", qual é a estimativa? (insira um decimal)",
		Answer:      answer,
		Explanation: strings.Join([]string{subgoal1, subgoal2, subgoal3}, " "),
		Facts: map[string]string{
			"a": strconv.Itoa(a), "b": strconv.Itoa(b), "answer": answer,
		},
	}
}

// ---------------------------------------------------------------------------
// The midpoint rule (numeric)
// ---------------------------------------------------------------------------

type midpointGen struct{}

func (g *midpointGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	var a, b int
	var m float64
	var answer string
	var est float64

	for iter := 0; iter < 10; iter++ {
		a = rand.Intn(3 + tier*2)
		width := 1 + rand.Intn(3+tier*2)
		b = a + width
		if a == 0 && b == 2 {
			b = 3
		}

		m = float64(a+b) / 2.0
		est = float64(b-a) * m * m
		answer = decimal6(est)

		if answer != strconv.Itoa(a) && answer != strconv.Itoa(b) {
			break
		}
	}

	subgoal1 := "Subobjetivo 1: Enunciar a fórmula que rege. A regra do ponto médio aproxima a integral de f em [a, b] por M = (b - a) * f((a + b)/2)."
	subgoal2 := fmt.Sprintf("Subobjetivo 2: Substituir os parâmetros. Para f(x) = x² em [%d, %d], a largura é b - a = %d e o ponto médio é m = %s com f(m) = %s.",
		a, b, b-a, decimal6(m), decimal6(m*m))
	subgoal3 := fmt.Sprintf("Subobjetivo 3: Avaliar e simplificar. Avaliar o produto do ponto médio dá (%d) * %s = %s.",
		b-a, decimal6(m*m), answer)

	return generator.Problem{
		Question: "A regra do ponto médio estima a integral de f no intervalo de a até b por (b − a)·f((a + b)/2). Para f(x) = x², a = " +
			strconv.Itoa(a) + " e b = " + strconv.Itoa(b) + ", qual é a estimativa? (insira um decimal)",
		Answer:      answer,
		Explanation: strings.Join([]string{subgoal1, subgoal2, subgoal3}, " "),
		Facts: map[string]string{
			"a": strconv.Itoa(a), "b": strconv.Itoa(b), "answer": answer,
		},
	}
}

// ---------------------------------------------------------------------------
// Simpson's rule (numeric)
// ---------------------------------------------------------------------------

type simpsonGen struct{}

func (g *simpsonGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	var a, b int
	var m float64
	var answer string
	var est float64

	for iter := 0; iter < 10; iter++ {
		a = rand.Intn(3 + tier*2)
		width := 1 + rand.Intn(3+tier*2)
		b = a + width

		m = float64(a+b) / 2.0
		fA := float64(a * a)
		fB := float64(b * b)
		fM := m * m
		est = (float64(b-a) / 6.0) * (fA + 4.0*fM + fB)
		answer = decimal6(est)

		if answer != strconv.Itoa(a) && answer != strconv.Itoa(b) {
			break
		}
	}

	subgoal1 := "Subobjetivo 1: Enunciar a fórmula que rege. A regra de Simpson aproxima a integral de f em [a, b] por S = ((b - a)/6) * (f(a) + 4 f(mid) + f(b))."
	subgoal2 := fmt.Sprintf("Subobjetivo 2: Substituir os parâmetros. Para f(x) = x² em [%d, %d], a largura é %d, o ponto médio é %s, f(%d) = %d, f(%d) = %d e f(mid) = %s.",
		a, b, b-a, decimal6(m), a, a*a, b, b*b, decimal6(m*m))
	subgoal3 := fmt.Sprintf("Subobjetivo 3: Avaliar e simplificar. Avaliar dá (%d/6) * (%d + 4 * %s + %d) = %s.",
		b-a, a*a, decimal6(m*m), b*b, answer)

	return generator.Problem{
		Question: "A regra de Simpson estima a integral de f no intervalo de a até b por (b − a)(f(a) + 4 f(mid) + f(b))/6. Para f(x) = x², a = " +
			strconv.Itoa(a) + " e b = " + strconv.Itoa(b) + ", qual é a estimativa? (insira um decimal)",
		Answer:      answer,
		Explanation: strings.Join([]string{subgoal1, subgoal2, subgoal3}, " "),
		Facts: map[string]string{
			"a": strconv.Itoa(a), "b": strconv.Itoa(b), "answer": answer,
		},
	}
}

// ---------------------------------------------------------------------------
// Composite rules (numeric)
// ---------------------------------------------------------------------------

type compositeGen struct{}

func (g *compositeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	var b, n int
	var answer string
	var h float64

	for iter := 0; iter < 10; iter++ {
		n = 2 + rand.Intn(2+tier*2) // 2 to 6
		b = 1 + rand.Intn(2+tier*3) // 1 to 8

		h = float64(b) / float64(n)
		sum := 0.0
		for i := 0; i <= n; i++ {
			x := float64(i) * h
			w := 1.0
			if i == 0 || i == n {
				w = 0.5
			}
			sum += w * x * x
		}
		est := h * sum
		answer = decimal6(est)

		if answer != strconv.Itoa(b) && answer != strconv.Itoa(n) {
			break
		}
	}

	subgoal1 := "Subobjetivo 1: Enunciar a fórmula que rege. A regra do trapézio composta em [0, b] com n subintervalos iguais é T_n = h (f_0/2 + f_1 + ... + f_{n-1} + f_n/2), onde h = b/n."
	subgoal2 := fmt.Sprintf("Subobjetivo 2: Substituir os parâmetros. Para f(x) = x² em [0, %d] com n = %d subintervalos, a largura é h = %s e os extremos recebem peso meio.",
		b, n, decimal6(h))
	subgoal3 := fmt.Sprintf("Subobjetivo 3: Avaliar e simplificar. Somar os valores ponderados da função e multiplicar por h resulta em T_n = %s.",
		answer)

	return generator.Problem{
		Question: "A regra do trapézio composta com n subintervalos iguais de largura h no intervalo de 0 até b é h(f_0/2 + f_1 + ... + f_{n−1} + f_n/2). Para f(x) = x², b = " +
			strconv.Itoa(b) + " e n = " + strconv.Itoa(n) + ", qual é a estimativa? (insira um decimal)",
		Answer:      answer,
		Explanation: strings.Join([]string{subgoal1, subgoal2, subgoal3}, " "),
		Facts: map[string]string{
			"b": strconv.Itoa(b), "n": strconv.Itoa(n), "answer": answer,
		},
	}
}

// ---------------------------------------------------------------------------
// Error bounds for quadrature (multiple choice)
// ---------------------------------------------------------------------------

type quadErrorGen struct{}

func (g *quadErrorGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return integrationErrorProblem()
}

// ---------------------------------------------------------------------------
// Romberg integration (multiple choice)
// ---------------------------------------------------------------------------

type rombergGen struct{}

func (g *rombergGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return rombergProblem()
}

// ---------------------------------------------------------------------------
// Gaussian quadrature (numeric)
// ---------------------------------------------------------------------------

type gaussGen struct{}

func (g *gaussGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	k := 1 + rand.Intn(4+tier*2) // 1 to 8

	est := 2.0 * math.Pow(1.0/3.0, float64(k))
	answer := decimal6(est)

	subgoal1 := "Subobjetivo 1: Enunciar a fórmula que rege. A quadratura de Gauss de dois pontos em [-1, 1] usa nós simétricos em \\pm 1/\\sqrt{3} com pesos unitários, estimando a integral de f por f(-1/\\sqrt{3}) + f(1/\\sqrt{3})."
	subgoal2 := fmt.Sprintf("Subobjetivo 2: Substituir os parâmetros. Para f(x) = x^{2k} com k = %d (grau 2k = %d), cada nó contribui com (\\pm 1/\\sqrt{3})^{%d} = (1/3)^%d = %s.",
		k, 2*k, 2*k, k, decimal6(math.Pow(1.0/3.0, float64(k))))
	subgoal3 := fmt.Sprintf("Subobjetivo 3: Avaliar e simplificar. Somar as contribuições dos dois nós dá 2 * (1/3)^%d = %s.",
		k, answer)

	return generator.Problem{
		Question: "A quadratura de Gauss de dois pontos no intervalo de menos um até um usa os nós em mais e menos um sobre a raiz quadrada de três, com pesos iguais, então estima a integral de f por f(nó) + f(−nó). Para f(x) = x elevado à potência 2k com k = " +
			strconv.Itoa(k) + " (potência " + strconv.Itoa(2*k) + "), qual é a estimativa? (insira um decimal)",
		Answer:      answer,
		Explanation: strings.Join([]string{subgoal1, subgoal2, subgoal3}, " "),
		Facts: map[string]string{
			"k": strconv.Itoa(k), "answer": answer,
		},
	}
}

// ---------------------------------------------------------------------------
// Adaptive quadrature (multiple choice)
// ---------------------------------------------------------------------------

type adaptiveGen struct{}

func (g *adaptiveGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return adaptiveProblem()
}

// ---------------------------------------------------------------------------
// Integrating to infinity (multiple choice)
// ---------------------------------------------------------------------------

type improperGen struct{}

func (g *improperGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return improperProblem()
}

// ---------------------------------------------------------------------------
// Gaussian elimination (numeric)
// ---------------------------------------------------------------------------

type eliminationGen struct{}

func (g *eliminationGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	var a, b, c, d, e, f int
	var answer string

	for iter := 0; iter < 25; iter++ {
		a = 1 + rand.Intn(3+tier*2)
		b = 1 + rand.Intn(3+tier*2)
		c = 1 + rand.Intn(3+tier*2)
		d = 1 + rand.Intn(3+tier*2)
		det := a*d - b*c
		if det == 0 {
			continue
		}

		x := 2 + rand.Intn(4+tier*3)
		y := 5 + rand.Intn(4+tier*3)
		if rand.Float64() < 0.3 && tier > 0 {
			x = -x
		}
		if rand.Float64() < 0.3 && tier > 0 {
			y = -y
		}
		for y == a || y == b || y == c || y == d {
			y += 2
		}

		e = a*x + b*y
		f = c*x + d*y
		if y == e || y == f {
			continue
		}

		yVal := float64(a*f-c*e) / float64(det)
		answer = decimal6(yVal)

		// Read-off avoidance: answer must not equal a, b, c, d, e or f
		collision := false
		for _, v := range []int{a, b, c, d, e, f} {
			if answer == strconv.Itoa(v) {
				collision = true
				break
			}
		}
		if !collision {
			break
		}
	}

	det := a*d - b*c
	num := a*f - c*e

	subgoal1 := "Subobjetivo 1: Enunciar a fórmula que rege. A eliminação de Gauss elimina x subtraindo (c/a) vezes a primeira linha da segunda, dando y = (a f - c e) / (a d - b c)."
	subgoal2 := fmt.Sprintf("Subobjetivo 2: Substituir os parâmetros. Para a = %d, b = %d, c = %d, d = %d, e = %d e f = %d, o numerador é a f - c e = (%d)(%d) - (%d)(%d) = %d e o determinante pivô é a d - b c = (%d)(%d) - (%d)(%d) = %d.",
		a, b, c, d, e, f, a, f, c, e, num, a, d, b, c, det)
	subgoal3 := fmt.Sprintf("Subobjetivo 3: Avaliar e simplificar. Dividir dá y = %d / %d = %s.",
		num, det, answer)

	return generator.Problem{
		Question: "Resolva o sistema linear a x + b y = e e c x + d y = f por eliminação de Gauss. Para a = " +
			strconv.Itoa(a) + ", b = " + strconv.Itoa(b) + ", c = " + strconv.Itoa(c) + ", d = " + strconv.Itoa(d) +
			", e = " + strconv.Itoa(e) + " e f = " + strconv.Itoa(f) + ", qual é y? (insira um decimal)",
		Answer:      answer,
		Explanation: strings.Join([]string{subgoal1, subgoal2, subgoal3}, " "),
		Facts: map[string]string{
			"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "d": strconv.Itoa(d),
			"e": strconv.Itoa(e), "f": strconv.Itoa(f), "answer": answer,
		},
	}
}

// ---------------------------------------------------------------------------
// Partial pivoting (multiple choice)
// ---------------------------------------------------------------------------

type pivotingGen struct{}

func (g *pivotingGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return pivotingProblem()
}

// ---------------------------------------------------------------------------
// LU factorization (numeric)
// ---------------------------------------------------------------------------

type luGen struct{}

func (g *luGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	var a, b, c, d int
	var answer string
	var m float64

	for iter := 0; iter < 15; iter++ {
		a = 2 + rand.Intn(3+tier*2) // 2 to 6
		b = 1 + rand.Intn(3)        // 1 to 3
		d = 1 + rand.Intn(3)        // 1 to 3

		mult := 7 + rand.Intn(6+tier*5) // 7 to 17
		rem := 0
		if tier > 0 && rand.Float64() < 0.5 {
			rem = 1 + rand.Intn(a-1)
		}
		c = a*mult + rem

		m = float64(c) / float64(a)
		answer = decimal6(m)

		// Read-off avoidance: answer must not match a, b, c or d
		collision := false
		for _, v := range []int{a, b, c, d} {
			if answer == strconv.Itoa(v) {
				collision = true
				break
			}
		}
		if !collision {
			break
		}
	}

	subgoal1 := "Subobjetivo 1: Enunciar a fórmula que rege. Na decomposição LU A = L U de uma matriz 2x2 sem pivoteamento, o multiplicador de eliminação em L é l_21 = a_21 / a_11 = c / a."
	subgoal2 := fmt.Sprintf("Subobjetivo 2: Substituir os parâmetros. Da matriz dada, a entrada pivô é a_11 = a = %d e a entrada abaixo do pivô é a_21 = c = %d.",
		a, c)
	subgoal3 := fmt.Sprintf("Subobjetivo 3: Avaliar e simplificar. Dividir dá o multiplicador l_21 = %d / %d = %s.",
		c, a, answer)

	return generator.Problem{
		Question: "Para a matriz cuja primeira linha é a e b e a segunda linha é c e d, o multiplicador de eliminação na decomposição LU é c dividido por a. Para a = " +
			strconv.Itoa(a) + ", b = " + strconv.Itoa(b) + ", c = " + strconv.Itoa(c) + " e d = " + strconv.Itoa(d) +
			", qual é o multiplicador? (insira um decimal)",
		Answer:      answer,
		Explanation: strings.Join([]string{subgoal1, subgoal2, subgoal3}, " "),
		Facts: map[string]string{
			"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "d": strconv.Itoa(d), "answer": answer,
		},
	}
}

// ---------------------------------------------------------------------------
// The Jacobi method (numeric)
// ---------------------------------------------------------------------------

type jacobiGen struct{}

func (g *jacobiGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	var a, b, e, y0 int
	var answer string
	var nextX float64

	for iter := 0; iter < 15; iter++ {
		a = 2 + rand.Intn(3)  // 2 to 4
		b = 1 + rand.Intn(3)  // 1 to 3
		y0 = 1 + rand.Intn(3) // 1 to 3

		targetX := 7 + rand.Intn(6+tier*5) // 7 to 17
		rem := 0
		if tier > 0 && rand.Float64() < 0.5 {
			rem = 1 + rand.Intn(a-1)
		}
		e = a*targetX + b*y0 + rem

		nextX = float64(e-b*y0) / float64(a)
		answer = decimal6(nextX)

		// Read-off avoidance: answer must not match a, b, e or y0
		collision := false
		for _, v := range []int{a, b, e, y0} {
			if answer == strconv.Itoa(v) {
				collision = true
				break
			}
		}
		if !collision {
			break
		}
	}

	subgoal1 := "Subobjetivo 1: Enunciar a fórmula que rege o método. Um passo do método de Jacobi resolve a linha 1 para x usando o valor da iteração anterior: x^{(k+1)} = (e - b y^{(k)}) / a."
	subgoal2 := fmt.Sprintf("Subobjetivo 2: Substituir os parâmetros. Para a equação %d x + %d y = %d com a iteração anterior y = %d, o termo restante é b y = (%d)(%d) = %d.",
		a, b, e, y0, b, y0, b*y0)
	subgoal3 := fmt.Sprintf("Subobjetivo 3: Calcular e simplificar. Calculando, obtém-se x = (%d - %d) / %d = %s.",
		e, b*y0, a, answer)

	return generator.Problem{
		Question: "Um passo da iteração de Jacobi resolve cada equação para sua própria incógnita usando os valores anteriores. Para a equação " +
			strconv.Itoa(a) + " x + " + strconv.Itoa(b) + " y = " + strconv.Itoa(e) + " com o valor anterior y = " +
			strconv.Itoa(y0) + ", qual é o novo x? (digite um decimal)",
		Answer:      answer,
		Explanation: strings.Join([]string{subgoal1, subgoal2, subgoal3}, " "),
		Facts: map[string]string{
			"a": strconv.Itoa(a), "b": strconv.Itoa(b), "e": strconv.Itoa(e),
			"y0": strconv.Itoa(y0), "answer": answer,
		},
	}
}

// ---------------------------------------------------------------------------
// The Gauss-Seidel method (multiple choice)
// ---------------------------------------------------------------------------

type gaussSeidelGen struct{}

func (g *gaussSeidelGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return gaussSeidelProblem()
}

// ---------------------------------------------------------------------------
// The power method (numeric)
// ---------------------------------------------------------------------------

type powerMethodGen struct{}

func (g *powerMethodGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	var a, b, d int
	var answer string
	var mid, rad, lambda1 float64

	for iter := 0; iter < 10; iter++ {
		if tier == 0 {
			a = 2 + rand.Intn(4)
			d = a
			b = 1 + rand.Intn(3)
		} else if tier == 1 {
			type pyth struct {
				delta, b int
			}
			triples := []pyth{{3, 4}, {4, 3}, {6, 8}, {8, 6}}
			tr := triples[rand.Intn(len(triples))]
			m := 1 + rand.Intn(5)
			a = m + tr.delta
			d = m - tr.delta
			if d <= 0 {
				d = 1
				a = d + 2*tr.delta
			}
			b = tr.b
		} else {
			a = 1 + rand.Intn(6+tier*2)
			d = 1 + rand.Intn(6+tier*2)
			b = 1 + rand.Intn(4+tier*2)
		}

		mid = float64(a+d) / 2.0
		diff := float64(a-d) / 2.0
		rad = math.Sqrt(diff*diff + float64(b*b))
		lambda1 = mid + rad
		answer = decimal6(lambda1)

		// Read-off avoidance: answer must not match a, b or d
		collision := false
		for _, v := range []int{a, b, d} {
			if answer == strconv.Itoa(v) {
				collision = true
				break
			}
		}
		if !collision {
			break
		}
	}

	subgoal1 := "Subobjetivo 1: Enunciar a fórmula que rege o método. O método das potências converge para o autovalor dominante de uma matriz; para uma matriz simétrica 2x2, o maior autovalor é \\lambda_1 = (a + d)/2 + \\sqrt{((a - d)/2)^2 + b^2}."
	subgoal2 := fmt.Sprintf("Subobjetivo 2: Substituir os parâmetros. Para a = %d, d = %d e b = %d, o ponto médio da diagonal é (a + d)/2 = %s e o termo do raio é \\sqrt{((%d - %d)/2)^2 + %d^2} = \\sqrt{%s + %d} = %s.",
		a, d, b, decimal6(mid), a, d, b, decimal6(math.Pow(float64(a-d)/2.0, 2)), b*b, decimal6(rad))
	subgoal3 := fmt.Sprintf("Subobjetivo 3: Calcular e simplificar. Somando o centro e o raio, obtém-se o autovalor dominante \\lambda_1 = %s + %s = %s.",
		decimal6(mid), decimal6(rad), answer)

	return generator.Problem{
		Question: "O método das potências converge para o autovalor dominante de uma matriz. Para a matriz simétrica com entradas da diagonal a = " +
			strconv.Itoa(a) + " e d = " + strconv.Itoa(d) + " e entrada fora da diagonal b = " + strconv.Itoa(b) +
			", o autovalor dominante é (a + d)/2 + sqrt(((a − d)/2)² + b²). Qual é ele? (digite um decimal)",
		Answer:      answer,
		Explanation: strings.Join([]string{subgoal1, subgoal2, subgoal3}, " "),
		Facts: map[string]string{
			"a": strconv.Itoa(a), "b": strconv.Itoa(b), "d": strconv.Itoa(d), "answer": answer,
		},
	}
}

// ---------------------------------------------------------------------------
// Least squares by QR (multiple choice)
// ---------------------------------------------------------------------------

type leastSquaresQRGen struct{}

func (g *leastSquaresQRGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return leastSquaresQRProblem()
}
