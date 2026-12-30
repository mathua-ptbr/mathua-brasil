package numerical

// The first numerical-analysis batch: twenty concepts that open the domain with
// error and conditioning, root finding and the first half of interpolation.
//
// The domain is about the gap between an exact mathematical object and the
// finitely many digits a machine can hold and the finitely many steps a method
// can afford. This batch measures that gap (absolute and relative error,
// roundoff, cancellation, conditioning, stability, truncation), closes it by
// iteration (bisection, fixed-point, Newton, secant, false position and the
// orders those methods achieve) and starts reconstructing a function from
// samples (Lagrange interpolation, divided differences, the error formula,
// Chebyshev nodes and splines).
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

func decimal6(v float64) string {
	s := strconv.FormatFloat(v, 'f', 6, 64)
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	if s == "" || s == "-0" {
		s = "0"
	}
	return s
}

// ---------------------------------------------------------------------------
// Absolute and relative error (numeric)
// ---------------------------------------------------------------------------

type absRelErrorGen struct{}

func (g *absRelErrorGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	maxTrue := mathutil.ScaleInt(ctx.Difficulty, 500, 4000)
	tVal := (1 + rand.Intn(maxTrue/100)) * 100
	maxDelta := mathutil.ScaleInt(ctx.Difficulty, 4, 25)
	delta := 1 + rand.Intn(maxDelta)
	approx := tVal + delta
	if rand.Intn(2) == 1 {
		approx = tVal - delta
	}

	relErr := float64(delta) / float64(tVal)
	ans := decimal6(relErr)

	q := fmt.Sprintf("Uma quantidade tem valor verdadeiro %d e é aproximada por %d. Qual é o erro relativo |aprox − verdadeiro|/|verdadeiro|? O valor absoluto torna o resultado não negativo. (insira um decimal com ponto decimal, arredondado para 6 casas decimais)", tVal, approx)
	exp := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula que rege o cálculo. O erro relativo mede a magnitude do erro de aproximação em relação à quantidade verdadeira: \\(\\text{RelErr} = \\frac{|\\text{aprox} - \\text{verdadeiro}|}{|\\text{verdadeiro}|}\\).\n\nSubobjetivo 2: Substituir os parâmetros. Dado o valor verdadeiro %d e a aproximação %d, substitua na fórmula: \\(\\text{RelErr} = \\frac{|%d - %d|}{|%d|}\\).\n\nSubobjetivo 3: Calcular e simplificar. Calcule a diferença absoluta \\(|%d - %d| = %d\\) e divida por %d: \\(\\text{RelErr} = \\frac{%d}{%d} = %s\\).",
		tVal, approx, approx, tVal, tVal,
		approx, tVal, delta, tVal, delta, tVal, ans)

	return generator.Problem{
		Question:    q,
		Answer:      ans,
		Explanation: exp,
		Facts: map[string]string{
			"true":   strconv.Itoa(tVal),
			"approx": strconv.Itoa(approx),
			"answer": ans,
		},
	}
}

// ---------------------------------------------------------------------------
// Floating-point roundoff and machine epsilon (multiple choice)
// ---------------------------------------------------------------------------

type roundoffGen struct{}

func (g *roundoffGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return roundoffProblem()
}

// ---------------------------------------------------------------------------
// Catastrophic cancellation (numeric)
// ---------------------------------------------------------------------------

type cancellationGen struct{}

func (g *cancellationGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	maxK := mathutil.ScaleInt(ctx.Difficulty, 10, 200)
	k := 5 + rand.Intn(maxK-4)
	d := 2 + rand.Intn(10)
	if ((k+1)*d)%2 != 0 {
		d = 2 * d
	}
	x := (k + 1) * d / 2
	y := x - d

	for iter := 0; iter < 5 && (k == x || k == y); iter++ {
		k += 10
		x = (k + 1) * d / 2
		y = x - d
	}

	ans := decimal6(float64(x+y) / float64(d))
	q := fmt.Sprintf("A subtração x − y perde precisão quando x e y são próximos: o erro relativo da diferença é amplificado por (|x| + |y|)/|x − y| em relação às entradas. Para x = %d e y = %d, qual é esse fator de amplificação? (insira um decimal)", x, y)
	exp := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula que rege o cálculo. A subtração de quantidades próximas sofre de cancelamento catastrófico, amplificando os erros de entrada pelo fator \\(\\kappa = \\frac{|x| + |y|}{|x - y|}\\).\n\nSubobjetivo 2: Substituir os parâmetros. Substitua \\(x = %d\\) e \\(y = %d\\) na razão de amplificação: \\(\\kappa = \\frac{|%d| + |%d|}{|%d - %d|}\\).\n\nSubobjetivo 3: Calcular e simplificar. Calcule o numerador \\(%d + %d = %d\\) e o denominador \\(|%d| = %d\\), depois divida: \\(\\kappa = \\frac{%d}{%d} = %s\\).",
		x, y, x, y, x, y,
		x, y, x+y, x-y, d, x+y, d, ans)

	return generator.Problem{
		Question:    q,
		Answer:      ans,
		Explanation: exp,
		Facts: map[string]string{
			"x":      strconv.Itoa(x),
			"y":      strconv.Itoa(y),
			"answer": ans,
		},
	}
}

// ---------------------------------------------------------------------------
// The condition number of a problem (numeric)
// ---------------------------------------------------------------------------

type conditioningGen struct{}

func (g *conditioningGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	maxN := mathutil.ScaleInt(ctx.Difficulty, 6, 25)
	n := 2 + rand.Intn(maxN-1)
	ans := decimal6(float64(n))

	q := fmt.Sprintf("O número de condição relativo da função x elevado à potência n em um ponto x é |x·f'(x)|/|f(x)|. Para f(x) = x^%d, qual é esse número de condição? (insira um decimal)", n)
	exp := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula que rege o cálculo. O número de condição relativo de uma função diferenciável \\(f(x)\\) mede a sensibilidade da saída a perturbações na entrada: \\(\\kappa(x) = \\frac{|x f'(x)|}{|f(x)|}\\).\n\nSubobjetivo 2: Substituir os parâmetros. Para o monômio \\(f(x) = x^{%d}\\), calcule a derivada \\(f'(x) = %d x^{%d}\\) e substitua: \\(\\kappa(x) = \\frac{|x \\cdot %d x^{%d}|}{|x^{%d}|}\\).\n\nSubobjetivo 3: Calcular e simplificar. Multiplique no numerador para obter \\(%d |x^{%d}|\\) e divida por \\(|x^{%d}|\\): \\(\\kappa(x) = %d\\).",
		n, n, n-1, n, n-1, n,
		n, n, n, n)

	return generator.Problem{
		Question:    q,
		Answer:      ans,
		Explanation: exp,
		Facts: map[string]string{
			"n":      strconv.Itoa(n),
			"answer": ans,
		},
	}
}

// ---------------------------------------------------------------------------
// Stability of an algorithm (multiple choice)
// ---------------------------------------------------------------------------

type stabilityGen struct{}

func (g *stabilityGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return stabilityProblem()
}

// ---------------------------------------------------------------------------
// Taylor truncation error (multiple choice)
// ---------------------------------------------------------------------------

type taylorErrorGen struct{}

func (g *taylorErrorGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return taylorErrorProblem()
}

// ---------------------------------------------------------------------------
// The bisection method (numeric)
// ---------------------------------------------------------------------------

type bisectionGen struct{}

func (g *bisectionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	widths := []float64{1, 2, 4, 8, 16, 32}
	w := widths[rand.Intn(len(widths))]
	wStr := strconv.Itoa(int(w))

	maxK := mathutil.ScaleInt(ctx.Difficulty, 6, 16)
	k := 4 + rand.Intn(maxK-3)
	tol := w / math.Pow(2, float64(k))
	tolStr := strconv.FormatFloat(tol, 'f', -1, 64)

	steps := int(math.Ceil(math.Log2(w / tol)))
	ans := strconv.Itoa(steps)

	for iter := 0; iter < 5 && ans == wStr; iter++ {
		k++
		tol = w / math.Pow(2, float64(k))
		tolStr = strconv.FormatFloat(tol, 'f', -1, 64)
		steps = int(math.Ceil(math.Log2(w / tol)))
		ans = strconv.Itoa(steps)
	}

	q := fmt.Sprintf("A bissecção divide o intervalo pela metade a cada passo. Partindo de um intervalo de largura %s, quantos passos são necessários para que a largura seja no máximo %s? (insira um número inteiro)", wStr, tolStr)
	exp := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula que rege o cálculo. O método da bissecção divide o intervalo de busca pela metade a cada iteração, resultando na largura \\(W_k = \\frac{W_0}{2^k}\\) após k passos. Exigir \\(W_k \\le \\epsilon\\) implica \\(2^k \\ge \\frac{W_0}{\\epsilon}\\), logo \\(k = \\lceil \\log_2(W_0 / \\epsilon) \\rceil\\).\n\nSubobjetivo 2: Substituir os parâmetros. Substitua a largura inicial \\(W_0 = %s\\) e a tolerância \\(\\epsilon = %s\\): \\(\\frac{W_0}{\\epsilon} = \\frac{%s}{%s} = %s\\).\n\nSubobjetivo 3: Calcular e simplificar. Calcule o logaritmo na base dois \\(\\log_2(%s) = %d\\), o que estabelece que exatamente %d passos são necessários.",
		wStr, tolStr, wStr, tolStr, strconv.FormatFloat(w/tol, 'f', -1, 64),
		strconv.FormatFloat(w/tol, 'f', -1, 64), steps, steps)

	return generator.Problem{
		Question:    q,
		Answer:      ans,
		Explanation: exp,
		Facts: map[string]string{
			"width":  wStr,
			"tol":    tolStr,
			"answer": ans,
		},
	}
}

// ---------------------------------------------------------------------------
// Fixed-point iteration (numeric)
// ---------------------------------------------------------------------------

type fixedPointGen struct{}

func (g *fixedPointGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	maxA := mathutil.ScaleInt(ctx.Difficulty, 3, 10)
	a := 1 + rand.Intn(maxA)
	bd := 2 + rand.Intn(3)
	bn := 1
	if bd > 2 && rand.Intn(2) == 1 {
		bn = bd - 1
	}
	x0 := rand.Intn(4)
	n := 2
	if ctx.Difficulty >= 0.5 {
		n = 3
	}

	x := float64(x0)
	b := float64(bn) / float64(bd)
	var steps []string
	cur := x
	for i := 0; i < n; i++ {
		cur = float64(a) + b*cur
		steps = append(steps, fmt.Sprintf("x_%d = %d + (%d/%d)(%s) = %s", i+1, a, bn, bd, decimal6(x), decimal6(cur)))
		x = cur
	}
	ans := decimal6(x)

	q := fmt.Sprintf("A iteração de ponto fixo aplica x_{k+1} = a + b·x_k com a = %d, b = %d/%d, partindo de x_0 = %d. Qual é x_%d após %d passos? (insira um decimal)",
		a, bn, bd, x0, n, n)
	exp := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula que rege o cálculo. A iteração de ponto fixo gera estimativas sequenciais por meio do mapa \\(x_{k+1} = g(x_k)\\), onde \\(g(x) = a + b x\\).\n\nSubobjetivo 2: Substituir os parâmetros. Dado o mapa afim \\(g(x) = %d + \\frac{%d}{%d} x\\) e a estimativa inicial \\(x_0 = %d\\), calcule as iteradas sucessivamente.\n\nSubobjetivo 3: Calcular e simplificar. %s, concluindo com \\(x_%d = %s\\).",
		a, bn, bd, x0, strings.Join(steps, ", "), n, ans)

	return generator.Problem{
		Question:    q,
		Answer:      ans,
		Explanation: exp,
		Facts: map[string]string{
			"a":      strconv.Itoa(a),
			"bn":     strconv.Itoa(bn),
			"bd":     strconv.Itoa(bd),
			"x0":     strconv.Itoa(x0),
			"n":      strconv.Itoa(n),
			"answer": ans,
		},
	}
}

// ---------------------------------------------------------------------------
// Newton's method (numeric)
// ---------------------------------------------------------------------------

type newtonGen struct{}

func (g *newtonGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	maxC := mathutil.ScaleInt(ctx.Difficulty, 8, 40)
	c := 2 + rand.Intn(maxC-1)
	maxX0 := mathutil.ScaleInt(ctx.Difficulty, 3, 10)
	x0 := 1 + rand.Intn(maxX0)

	for x0*x0 == c {
		c++
	}

	cStr := strconv.Itoa(c)
	x0Str := strconv.Itoa(x0)
	x1 := (float64(x0) + float64(c)/float64(x0)) / 2
	ans := decimal6(x1)

	for iter := 0; iter < 5 && (ans == cStr || ans == x0Str); iter++ {
		c += 3
		cStr = strconv.Itoa(c)
		x1 = (float64(x0) + float64(c)/float64(x0)) / 2
		ans = decimal6(x1)
	}

	q := fmt.Sprintf("Um passo de Newton para f(x) = x² − c é x_1 = (x_0 + c/x_0)/2. Para c = %s e x_0 = %s, qual é x_1? (insira um decimal)", cStr, x0Str)
	exp := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula que rege o cálculo. O método de Newton para \\(f(x) = x^2 - c\\) simplifica-se para a recorrência babilônica de média \\(x_1 = \\frac{1}{2} \\left(x_0 + \\frac{c}{x_0}\\right)\\).\n\nSubobjetivo 2: Substituir os parâmetros. Substitua o parâmetro \\(c = %s\\) e o palpite inicial \\(x_0 = %s\\): \\(x_1 = \\frac{1}{2} \\left(%s + \\frac{%s}{%s}\\right)\\).\n\nSubobjetivo 3: Calcular e simplificar. Calcule o quociente \\(\\frac{%s}{%s} = %s\\), some %s e divida por 2: \\(x_1 = %s\\).",
		cStr, x0Str, x0Str, cStr, x0Str,
		cStr, x0Str, decimal6(float64(c)/float64(x0)), x0Str, ans)

	return generator.Problem{
		Question:    q,
		Answer:      ans,
		Explanation: exp,
		Facts: map[string]string{
			"c":      cStr,
			"x0":     x0Str,
			"answer": ans,
		},
	}
}

// ---------------------------------------------------------------------------
// The secant method (numeric)
// ---------------------------------------------------------------------------

type secantGen struct{}

func (g *secantGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	maxC := mathutil.ScaleInt(ctx.Difficulty, 6, 30)
	c := float64(2 + rand.Intn(maxC-1))
	x0 := float64(1 + rand.Intn(4))
	x1 := x0 + float64(1+rand.Intn(3))

	f := func(x float64) float64 { return x*x - c }
	for f(x1) == f(x0) {
		x1++
	}
	x2 := x1 - f(x1)*(x1-x0)/(f(x1)-f(x0))
	ans := decimal6(x2)

	for iter := 0; iter < 5 && (ans == decimal6(c) || ans == decimal6(x0) || ans == decimal6(x1)); iter++ {
		c += 2
		x2 = x1 - f(x1)*(x1-x0)/(f(x1)-f(x0))
		ans = decimal6(x2)
	}

	q := fmt.Sprintf("Um passo do método da secante para f(x) = x² − c usa x_2 = x_1 − f(x_1)(x_1 − x_0)/(f(x_1) − f(x_0)). Para c = %s, x_0 = %s e x_1 = %s, qual é x_2? (insira um decimal)",
		decimal6(c), decimal6(x0), decimal6(x1))
	exp := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula que rege o cálculo. O método da secante substitui a derivada analítica pelo quociente de diferenças entre os dois pontos anteriores: \\(x_2 = x_1 - f(x_1) \\frac{x_1 - x_0}{f(x_1) - f(x_0)}\\).\n\nSubobjetivo 2: Substituir os parâmetros. Para \\(f(x) = x^2 - %s\\), calcule \\(f(x_0) = f(%s) = %s\\) e \\(f(x_1) = f(%s) = %s\\). Substitua na recorrência da secante: \\(x_2 = %s - (%s) \\frac{%s - %s}{(%s) - (%s)}\\).\n\nSubobjetivo 3: Calcular e simplificar. Calcule o quociente de diferenças finitas e subtraia para obter \\(x_2 = %s\\).",
		decimal6(c), decimal6(x0), decimal6(f(x0)), decimal6(x1), decimal6(f(x1)),
		decimal6(x1), decimal6(f(x1)), decimal6(x1), decimal6(x0), decimal6(f(x1)), decimal6(f(x0)),
		ans)

	return generator.Problem{
		Question:    q,
		Answer:      ans,
		Explanation: exp,
		Facts: map[string]string{
			"c":      decimal6(c),
			"x0":     decimal6(x0),
			"x1":     decimal6(x1),
			"answer": ans,
		},
	}
}

// ---------------------------------------------------------------------------
// The method of false position (multiple choice)
// ---------------------------------------------------------------------------

type falsePositionGen struct{}

func (g *falsePositionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return falsePositionProblem()
}

// ---------------------------------------------------------------------------
// Order of convergence (numeric)
// ---------------------------------------------------------------------------

type orderGen struct{}

func (g *orderGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	maxP := mathutil.ScaleInt(ctx.Difficulty, 3, 5)
	p := 1 + rand.Intn(maxP)
	a := p + 1 + rand.Intn(3)
	diff := 1 + rand.Intn(2)
	b := a + diff
	c := b + p*diff

	ans := decimal6(float64(c-b) / float64(b-a))

	q := fmt.Sprintf("Os erros de um método iterativo satisfazem \\(e_{k+2} \\approx e_{k+1}^{p}/e_k^{p-1}\\). A partir de três erros sucessivos de \\(10^{-%d}\\), \\(10^{-%d}\\) e \\(10^{-%d}\\), estime a ordem \\(p = \\frac{\\log(e_{k+2}/e_{k+1})}{\\log(e_{k+1}/e_k)}\\). (insira um decimal com ponto decimal)",
		a, b, c)
	exp := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula que rege o cálculo. A ordem de convergência p satisfaz \\(p = \\frac{\\log(e_{k+2}/e_{k+1})}{\\log(e_{k+1}/e_k)}\\). Para potências de erro \\(e_i = 10^{-a_i}\\), essa razão logarítmica reduz-se diretamente à razão das diferenças dos expoentes: \\(p = \\frac{c - b}{b - a}\\).\n\nSubobjetivo 2: Substituir os parâmetros. Substitua os expoentes \\(a = %d\\), \\(b = %d\\) e \\(c = %d\\): \\(p = \\frac{%d - %d}{%d - %d}\\).\n\nSubobjetivo 3: Calcular e simplificar. Calcule o numerador \\(%d - %d = %d\\) e o denominador \\(%d - %d = %d\\), depois divida: \\(p = \\frac{%d}{%d} = %s\\).",
		a, b, c, c, b, b, a,
		c, b, c-b, b, a, b-a, c-b, b-a, ans)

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

// ---------------------------------------------------------------------------
// Multiple roots and modified Newton (multiple choice)
// ---------------------------------------------------------------------------

type multipleRootGen struct{}

func (g *multipleRootGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return multipleRootProblem()
}

// ---------------------------------------------------------------------------
// Bracketing versus open methods (multiple choice)
// ---------------------------------------------------------------------------

type bracketingGen struct{}

func (g *bracketingGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return bracketingProblem()
}

// ---------------------------------------------------------------------------
// Horner's method (numeric)
// ---------------------------------------------------------------------------

type hornerGen struct{}

func (g *hornerGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	deg := 2
	if ctx.Difficulty >= 0.5 {
		deg = 3
	}
	maxCoeff := mathutil.ScaleInt(ctx.Difficulty, 3, 10)
	coeffs := make([]int, deg+1)
	for i := range coeffs {
		coeffs[i] = rand.Intn(2*maxCoeff+1) - maxCoeff
	}
	if coeffs[deg] == 0 {
		coeffs[deg] = 1 + rand.Intn(maxCoeff)
	}
	maxX := mathutil.ScaleInt(ctx.Difficulty, 2, 5)
	x := 2 + rand.Intn(maxX-1)

	val := 0
	var stepDesc []string
	for k := len(coeffs) - 1; k >= 0; k-- {
		prev := val
		val = val*x + coeffs[k]
		if k == len(coeffs)-1 {
			stepDesc = append(stepDesc, fmt.Sprintf("b_%d = %d", k, val))
		} else {
			stepDesc = append(stepDesc, fmt.Sprintf("b_%d = (%d)(%d) + (%d) = %d", k, prev, x, coeffs[k], val))
		}
	}
	ans := strconv.Itoa(val)

	parts := make([]string, len(coeffs))
	for i, a := range coeffs {
		parts[i] = strconv.Itoa(a)
	}

	q := fmt.Sprintf("O método de Horner avalia um polinômio por multiplicação encaixada. Para o polinômio com coeficientes (constante primeiro) %s avaliado em x = %d, qual é o valor p(x)? (insira um decimal)",
		strings.Join(parts, ", "), x)
	exp := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula que rege o cálculo. A avaliação encaixada de Horner calcula \\(p(x) = a_n x^n + \\dots + a_1 x + a_0\\) por meio de valores intermediários: \\(b_n = a_n\\) e \\(b_k = b_{k+1} x + a_k\\) para \\(k = n-1, \\dots, 0\\), onde \\(p(x) = b_0\\).\n\nSubobjetivo 2: Substituir os parâmetros. Para os coeficientes \\((%s)\\) e o ponto de avaliação \\(x = %d\\), calcule as operações encaixadas sequencialmente.\n\nSubobjetivo 3: Calcular e simplificar. %s, o que resulta no valor final do polinômio \\(p(%d) = %s\\).",
		strings.Join(parts, ", "), x, strings.Join(stepDesc, ", "), x, ans)

	return generator.Problem{
		Question:    q,
		Answer:      ans,
		Explanation: exp,
		Facts: map[string]string{
			"coeffs": strings.Join(parts, ","),
			"x":      strconv.Itoa(x),
			"answer": ans,
		},
	}
}

// ---------------------------------------------------------------------------
// Lagrange interpolation (numeric)
// ---------------------------------------------------------------------------

type lagrangeGen struct{}

func (g *lagrangeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	maxA := mathutil.ScaleInt(ctx.Difficulty, 2, 5)
	a := 1 + rand.Intn(maxA)
	maxB := mathutil.ScaleInt(ctx.Difficulty, 2, 6)
	b := rand.Intn(2*maxB+1) - maxB
	maxC := mathutil.ScaleInt(ctx.Difficulty, 2, 8)
	c := rand.Intn(2*maxC+1) - maxC
	maxQ := mathutil.ScaleInt(ctx.Difficulty, 3, 6)
	qVal := 3 + rand.Intn(maxQ-2)

	y0 := c
	y1 := a + b + c
	y2 := 4*a + 2*b + c
	val := a*qVal*qVal + b*qVal + c
	ans := strconv.Itoa(val)

	for iter := 0; iter < 5 && (ans == strconv.Itoa(y0) || ans == strconv.Itoa(y1) || ans == strconv.Itoa(y2) || ans == strconv.Itoa(qVal)); iter++ {
		a++
		y1 = a + b + c
		y2 = 4*a + 2*b + c
		val = a*qVal*qVal + b*qVal + c
		ans = strconv.Itoa(val)
	}

	l0 := (qVal - 1) * (qVal - 2) / 2
	l1 := -qVal * (qVal - 2)
	l2 := qVal * (qVal - 1) / 2

	q := fmt.Sprintf("O interpolador de Lagrange pelos três pontos (0, %d), (1, %d) e (2, %d) é a quadrática que passa por eles. Qual é o valor interpolado em x = %d? (insira um decimal)",
		y0, y1, y2, qVal)
	exp := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula que rege o cálculo. O interpolador quadrático de Lagrange pelos nós 0, 1 e 2 é \\(P(x) = y_0 L_0(x) + y_1 L_1(x) + y_2 L_2(x)\\), com polinômios de base cardinais \\(L_0(x) = \\frac{(x-1)(x-2)}{2}\\), \\(L_1(x) = -x(x-2)\\) e \\(L_2(x) = \\frac{x(x-1)}{2}\\).\n\nSubobjetivo 2: Substituir os parâmetros. No ponto de consulta \\(x = %d\\), calcule os pesos da base: \\(L_0(%d) = %d\\), \\(L_1(%d) = %d\\) e \\(L_2(%d) = %d\\).\n\nSubobjetivo 3: Calcular e simplificar. Multiplique cada peso da base pelo seu valor nodal: \\(P(%d) = (%d)(%d) + (%d)(%d) + (%d)(%d) = %s\\).",
		qVal, qVal, l0, qVal, l1, qVal, l2,
		qVal, y0, l0, y1, l1, y2, l2, ans)

	return generator.Problem{
		Question:    q,
		Answer:      ans,
		Explanation: exp,
		Facts: map[string]string{
			"y0":     strconv.Itoa(y0),
			"y1":     strconv.Itoa(y1),
			"y2":     strconv.Itoa(y2),
			"q":      strconv.Itoa(qVal),
			"answer": ans,
		},
	}
}

// ---------------------------------------------------------------------------
// Newton's divided differences (numeric)
// ---------------------------------------------------------------------------

type dividedDiffGen struct{}

func (g *dividedDiffGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	maxX0 := mathutil.ScaleInt(ctx.Difficulty, 1, 5)
	x0 := rand.Intn(maxX0 + 1)
	maxDx := mathutil.ScaleInt(ctx.Difficulty, 2, 6)
	dx := 1 + rand.Intn(maxDx)
	x1 := x0 + dx

	maxM := mathutil.ScaleInt(ctx.Difficulty, 4, 30)
	m := 2 + rand.Intn(maxM)
	for m == x0 || m == x1 {
		m++
	}
	maxY0 := mathutil.ScaleInt(ctx.Difficulty, 10, 30)
	y0 := 20 + rand.Intn(maxY0)
	for y0 == m {
		y0 += 5
	}
	y1 := y0 + m*dx
	for y1 == m {
		y0 += 5
		y1 = y0 + m*dx
	}
	ans := decimal6(float64(m))

	q := fmt.Sprintf("A primeira diferença dividida dos pontos (%d, %d) e (%d, %d) é (y_1 − y_0)/(x_1 − x_0). Qual é? (insira um decimal)",
		x0, y0, x1, y1)
	exp := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula que rege o cálculo. A primeira diferença dividida entre dois pontos distintos \\((x_0, y_0)\\) e \\((x_1, y_1)\\) mede a taxa média de variação: \\(f[x_0, x_1] = \\frac{y_1 - y_0}{x_1 - x_0}\\).\n\nSubobjetivo 2: Substituir os parâmetros. Substitua as coordenadas \\((%d, %d)\\) e \\((%d, %d)\\): \\(f[x_0, x_1] = \\frac{%d - (%d)}{%d - %d}\\).\n\nSubobjetivo 3: Calcular e simplificar. Calcule o numerador \\(%d - (%d) = %d\\) e o denominador \\(%d - %d = %d\\), depois divida: \\(f[x_0, x_1] = \\frac{%d}{%d} = %s\\).",
		x0, y0, x1, y1, y1, y0, x1, x0,
		y1, y0, y1-y0, x1, x0, dx, y1-y0, dx, ans)

	return generator.Problem{
		Question:    q,
		Answer:      ans,
		Explanation: exp,
		Facts: map[string]string{
			"x0":     strconv.Itoa(x0),
			"y0":     strconv.Itoa(y0),
			"x1":     strconv.Itoa(x1),
			"y1":     strconv.Itoa(y1),
			"answer": ans,
		},
	}
}

// ---------------------------------------------------------------------------
// The interpolation error (multiple choice)
// ---------------------------------------------------------------------------

type interpErrorGen struct{}

func (g *interpErrorGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return interpErrorProblem()
}

// ---------------------------------------------------------------------------
// Chebyshev nodes (multiple choice)
// ---------------------------------------------------------------------------

type chebyshevGen struct{}

func (g *chebyshevGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return chebyshevProblem()
}

// ---------------------------------------------------------------------------
// Cubic splines (multiple choice)
// ---------------------------------------------------------------------------

type splinesGen struct{}

func (g *splinesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return splinesProblem()
}

func absInt(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
