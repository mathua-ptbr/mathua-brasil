package algebra

// Wave 2 algebra: eighteen concepts. Every family publishes the values its
// answer follows from, and the tests in wave3_test.go recompute each answer
// from those facts. The three families of a concept share the facts the
// authored solution schema references, so one schema covers all three.

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

// ---------------------------------------------------------------------------
// Shared helpers
// ---------------------------------------------------------------------------

// w3SignChanges counts sign changes in a coefficient sequence, ignoring zeros.
func w3SignChanges(coefs []int) int {
	changes := 0
	prev := 0
	for _, c := range coefs {
		if c == 0 {
			continue
		}
		if prev != 0 && (c > 0) != (prev > 0) {
			changes++
		}
		prev = c
	}
	return changes
}

// w3PolyFromCoefs renders coefficients indexed by degree into a polynomial.
func w3PolyFromCoefs(coefs []int) string {
	terms := make([]polyTerm, 0, len(coefs))
	for d := len(coefs) - 1; d >= 0; d-- {
		terms = append(terms, polyTerm{coefs[d], d})
	}
	return formatPoly(terms...)
}

func w3Abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func w3DivisorCount(n int) int {
	n = w3Abs(n)
	if n == 0 {
		return 0
	}
	count := 0
	for d := 1; d <= n; d++ {
		if n%d == 0 {
			count++
		}
	}
	return count
}

func w3Fib(n int) int {
	a, b := 0, 1
	for i := 0; i < n; i++ {
		a, b = b, a+b
	}
	return a
}

func w3Ordinal(n int) string {
	switch n {
	case 1:
		return "first"
	case 2:
		return "second"
	case 3:
		return "third"
	default:
		return fmt.Sprintf("%dº", n)
	}
}

// w3SignedTerm renders a signed term with a space after the sign and no unit
// coefficient, so a cross term reads "+ 2xy" or "- xy" rather than "+2xy".
func w3SignedTerm(coef int, body string) string {
	mag := w3Abs(coef)
	core := body
	if mag != 1 {
		core = fmt.Sprintf("%d%s", mag, body)
	}
	if coef < 0 {
		return "- " + core
	}
	return "+ " + core
}

// w3RootName names the root that undoes a small integer exponent.
func w3RootName(n int) string {
	switch n {
	case 2:
		return "square"
	case 3:
		return "cube"
	default:
		return fmt.Sprintf("%d-ésimo", n)
	}
}

// ---------------------------------------------------------------------------
// Reciprocal polynomials
// ---------------------------------------------------------------------------

type w3ReciprocalGen struct{}

func (g *w3ReciprocalGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := waveKP(ctx)
	const degree = 4
	coefs := make([]int, degree+1)
	for d := degree; d >= 0; d-- {
		c := rand.Intn(7) - 3
		for c == 0 {
			c = rand.Intn(7) - 3
		}
		coefs[d] = c
	}
	// The leading coefficient is a nonzero multiple of the constant term, so
	// the product of the reciprocal roots is an integer. The first-degree
	// coefficient fixes the sum of the reciprocal roots by Vieta.
	k := rand.Intn(3) + 2 // 2..4
	coefs[degree] = coefs[0] * k
	sum := rand.Intn(7) - 3
	for sum == 0 {
		sum = rand.Intn(7) - 3
	}
	coefs[1] = -sum * coefs[0]
	poly := w3PolyFromCoefs(coefs)

	var question, explanation, answer string
	switch kp {
	case 1:
		answer = strconv.Itoa(coefs[degree])
		question = fmt.Sprintf("O polinômio recíproco de \\(P(x) = %s\\) é \\(Q(x) = x^{4}P(1/x)\\). Qual é o termo constante de \\(Q\\)? (digite um número)", poly)
		explanation = fmt.Sprintf("Multiplicar \\(P(1/x)\\) por \\(x^{4}\\) inverte os coeficientes. O termo constante de \\(Q\\) é o coeficiente líder de \\(P\\), que é %d.", coefs[degree])
	case 2:
		answer = strconv.Itoa(sum)
		question = fmt.Sprintf("Para \\(P(x) = %s\\), qual é a soma dos recíprocos de suas quatro raízes? (digite um número)", poly)
		explanation = fmt.Sprintf("Pelas relações de Girard, o produto das raízes é \\(a_0/a_4\\) porque o grau é par, e a soma dos recíprocos das raízes é \\(-a_1/a_0\\). Aqui isso é \\(-(%d)/%d = %d\\).", coefs[1], coefs[0], sum)
	default:
		answer = strconv.Itoa(k)
		question = fmt.Sprintf("Para \\(P(x) = %s\\), qual é o produto dos recíprocos de suas quatro raízes? (digite um número)", poly)
		explanation = fmt.Sprintf("O produto das quatro raízes é \\(a_0/a_4 = %d/%d\\), porque o grau é par. O produto dos recíprocos é o seu recíproco, \\(%d/%d = %d\\).", coefs[0], coefs[degree], coefs[degree], coefs[0], k)
	}

	return generator.Problem{
		Question:    question,
		Answer:      answer,
		Explanation: explanation,
		Facts: map[string]string{
			"poly":                poly,
			"a0":                  strconv.Itoa(coefs[0]),
			"a1":                  strconv.Itoa(coefs[1]),
			"a4":                  strconv.Itoa(coefs[degree]),
			"sum_reciprocals":     strconv.Itoa(sum),
			"product_reciprocals": strconv.Itoa(k),
		},
		KPOrdinal: kp,
	}
}

// ---------------------------------------------------------------------------
// Upper and lower bounds for roots
// ---------------------------------------------------------------------------

type w3PolyBoundsGen struct{}

func (g *w3PolyBoundsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := waveKP(ctx)
	degree := rand.Intn(2) + 3 // 3..4
	coefs := make([]int, degree+1)
	for d := degree; d >= 0; d-- {
		c := rand.Intn(9) - 4 // -4..4
		if c == 0 {
			c = 1 + rand.Intn(4)
		}
		coefs[d] = c
	}
	if kp == 3 {
		coefs[degree] = rand.Intn(4) + 2 // 2..5
	} else {
		coefs[degree] = 1
	}
	poly := w3PolyFromCoefs(coefs)
	leading := coefs[degree]
	constant := coefs[0]
	positiveDivisors := w3DivisorCount(constant)
	candidateTotal := 2 * positiveDivisors * w3DivisorCount(leading)

	maxAbs := 0
	for d := 0; d < degree; d++ {
		if w3Abs(coefs[d]) > maxAbs {
			maxAbs = w3Abs(coefs[d])
		}
	}
	cauchy := fracOrInt(leading+maxAbs, leading)

	var question, explanation, answer string
	switch kp {
	case 1:
		answer = strconv.Itoa(positiveDivisors)
		question = fmt.Sprintf("Para \\(P(x) = %s\\), quantos divisores positivos tem o termo constante? Cada um é um candidato a raiz inteira positiva. (digite um número)", poly)
		explanation = fmt.Sprintf("O termo constante é %d. Seus divisores positivos são %d, e toda raiz inteira de um polinômio mônico deve dividir o termo constante.", constant, positiveDivisors)
	case 2:
		answer = cauchy
		question = fmt.Sprintf("Para \\(P(x) = %s\\), o limite de Cauchy diz que toda raiz real satisfaz \\(|x| < 1 + \\max |a_i|/|a_n|\\). Qual é esse limite? (digite um número)", poly)
		explanation = fmt.Sprintf("O maior coeficiente abaixo do termo líder tem módulo %d, e o coeficiente líder é %d. O limite de Cauchy é \\(1 + %d/%d = %s\\), então toda raiz real é menor que %s em valor absoluto.", maxAbs, leading, maxAbs, leading, cauchy, cauchy)
	case 3:
		answer = strconv.Itoa(candidateTotal)
		question = fmt.Sprintf("Para \\(P(x) = %s\\), quantos pares com sinal de numerador e denominador \\(p/q\\) o teorema das raízes racionais produz antes de simplificar? (digite um número)", poly)
		explanation = fmt.Sprintf("O termo constante %d tem %d divisores positivos e o coeficiente líder %d tem %d. Cada par gera um candidato com sinal, então há \\(2 \\times %d \\times %d = %d\\) candidatos.", constant, positiveDivisors, leading, w3DivisorCount(leading), positiveDivisors, w3DivisorCount(leading), candidateTotal)
	}

	return generator.Problem{
		Question:    question,
		Answer:      answer,
		Explanation: explanation,
		Facts: map[string]string{
			"poly":              poly,
			"leading":           strconv.Itoa(leading),
			"constant":          strconv.Itoa(constant),
			"max_coefficient":   strconv.Itoa(maxAbs),
			"positive_divisors": strconv.Itoa(positiveDivisors),
			"cauchy_bound":      cauchy,
			"candidate_total":   strconv.Itoa(candidateTotal),
		},
		KPOrdinal: kp,
	}
}

// ---------------------------------------------------------------------------
// Combining functions
// ---------------------------------------------------------------------------

type w3FuncOperationsGen struct{}

func (g *w3FuncOperationsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := waveKP(ctx)
	a := rand.Intn(5) + 1
	if rand.Intn(2) == 0 {
		a = -a
	}
	c := rand.Intn(5) + 1
	if rand.Intn(2) == 0 {
		c = -c
	}
	b := rand.Intn(9) - 4
	d := rand.Intn(9) - 4
	x := rand.Intn(8) - 3
	fText := formatLine(a, b)
	gText := formatLine(c, d)
	fv := a*x + b
	gv := c*x + d
	sum := fv + gv
	difference := fv - gv
	product := fv * gv

	var question, explanation, answer string
	switch kp {
	case 1:
		answer = strconv.Itoa(sum)
		question = fmt.Sprintf("Sejam \\(f(x) = %s\\) e \\(g(x) = %s\\). Qual é \\((f+g)(%d)\\)? (digite um número)", fText, gText, x)
		explanation = fmt.Sprintf("\\(f(%d) = %d\\) e \\(g(%d) = %d\\), então \\((f+g)(%d) = %d + (%d) = %d\\).", x, fv, x, gv, x, fv, gv, sum)
	case 2:
		answer = strconv.Itoa(difference)
		question = fmt.Sprintf("Sejam \\(f(x) = %s\\) e \\(g(x) = %s\\). Qual é \\((f-g)(%d)\\)? (digite um número)", fText, gText, x)
		explanation = fmt.Sprintf("\\(f(%d) = %d\\) e \\(g(%d) = %d\\), então \\((f-g)(%d) = %d - (%d) = %d\\).", x, fv, x, gv, x, fv, gv, difference)
	default:
		answer = strconv.Itoa(product)
		question = fmt.Sprintf("Sejam \\(f(x) = %s\\) e \\(g(x) = %s\\). Qual é \\((f \\cdot g)(%d)\\)? (digite um número)", fText, gText, x)
		explanation = fmt.Sprintf("\\(f(%d) = %d\\) e \\(g(%d) = %d\\), então \\((f \\cdot g)(%d) = (%d) \\times (%d) = %d\\).", x, fv, x, gv, x, fv, gv, product)
	}

	return generator.Problem{
		Question:    question,
		Answer:      answer,
		Explanation: explanation,
		Facts: map[string]string{
			"f": fText, "g": gText, "x": strconv.Itoa(x),
			"f_value": strconv.Itoa(fv), "g_value": strconv.Itoa(gv),
			"sum": strconv.Itoa(sum), "difference": strconv.Itoa(difference), "product": strconv.Itoa(product),
		},
		KPOrdinal: kp,
	}
}

// ---------------------------------------------------------------------------
// Graphs of inverse functions
// ---------------------------------------------------------------------------

type w3InverseGraphGen struct{}

func (g *w3InverseGraphGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := waveKP(ctx)
	x0 := rand.Intn(9) - 4
	y0 := rand.Intn(9) - 4
	for y0 == x0 {
		y0 = rand.Intn(9) - 4
	}
	shift := y0 - x0
	inverseIntercept := x0 - y0

	var question, explanation, answer string
	switch kp {
	case 1:
		answer = strconv.Itoa(x0)
		question = fmt.Sprintf("O gráfico de \\(f\\) contém o ponto \\((%d, %d)\\). Qual é \\(f^{-1}(%d)\\)? (digite um número)", x0, y0, y0)
		explanation = fmt.Sprintf("O gráfico da inversa troca as coordenadas, então ele contém \\((%d, %d)\\). Portanto \\(f^{-1}(%d) = %d\\).", y0, x0, y0, x0)
	case 2:
		answer = strconv.Itoa(y0)
		question = fmt.Sprintf("O gráfico de \\(f^{-1}\\) contém o ponto \\((%d, %d)\\). Qual é \\(f(%d)\\)? (digite um número)", y0, x0, x0)
		explanation = fmt.Sprintf("Trocar as coordenadas de volta coloca \\((%d, %d)\\) no gráfico de \\(f\\), então \\(f(%d) = %d\\).", x0, y0, x0, y0)
	default:
		answer = strconv.Itoa(inverseIntercept)
		question = fmt.Sprintf("O gráfico de \\(f\\) é a reta de coeficiente angular 1 que passa por \\((%d, %d)\\). Qual é a interseção com o eixo y do gráfico de \\(f^{-1}\\)? (digite um número)", x0, y0)
		explanation = fmt.Sprintf("A reta é \\(f(x) = %s\\), porque \\(%d - (%d) = %d\\). Sua inversa é \\(f^{-1}(x) = %s\\), cuja interseção com o eixo y é %d.", formatLine(1, shift), y0, x0, shift, formatLine(1, -shift), inverseIntercept)
	}

	return generator.Problem{
		Question:    question,
		Answer:      answer,
		Explanation: explanation,
		Facts: map[string]string{
			"point_x":           strconv.Itoa(x0),
			"point_y":           strconv.Itoa(y0),
			"inverse_value":     strconv.Itoa(x0),
			"original_value":    strconv.Itoa(y0),
			"shift":             strconv.Itoa(shift),
			"inverse_intercept": strconv.Itoa(inverseIntercept),
		},
		KPOrdinal: kp,
	}
}

// ---------------------------------------------------------------------------
// Composition from graphs
// ---------------------------------------------------------------------------

type w3CompositionGraphGen struct{}

func (g *w3CompositionGraphGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := waveKP(ctx)
	a := rand.Intn(3) + 1
	if rand.Intn(2) == 0 {
		a = -a
	}
	c := rand.Intn(3) + 1
	if rand.Intn(2) == 0 {
		c = -c
	}
	b := rand.Intn(7) - 3
	d := rand.Intn(7) - 3
	x := rand.Intn(7) - 3
	fText := formatLine(a, b)
	gText := formatLine(c, d)
	fv := a*x + b
	gv := c*x + d
	fOfG := a*gv + b
	gOfF := c*fv + d
	fOfF := a*fv + b

	var question, explanation, answer string
	switch kp {
	case 1:
		answer = strconv.Itoa(fOfG)
		question = fmt.Sprintf("As funções são \\(f(x) = %s\\) e \\(g(x) = %s\\). Qual é \\((f \\circ g)(%d)\\)? (digite um número)", fText, gText, x)
		explanation = fmt.Sprintf("Leia primeiro a função interna: \\(g(%d) = %d\\). Depois \\(f(%d) = %d\\), então \\((f \\circ g)(%d) = %d\\).", x, gv, gv, fOfG, x, fOfG)
	case 2:
		answer = strconv.Itoa(gOfF)
		question = fmt.Sprintf("As funções são \\(f(x) = %s\\) e \\(g(x) = %s\\). Qual é \\((g \\circ f)(%d)\\)? (digite um número)", fText, gText, x)
		explanation = fmt.Sprintf("Aqui \\(g\\) é a função externa. Primeiro \\(f(%d) = %d\\), depois \\(g(%d) = %d\\), então \\((g \\circ f)(%d) = %d\\).", x, fv, fv, gOfF, x, gOfF)
	default:
		answer = strconv.Itoa(fOfF)
		question = fmt.Sprintf("A função é \\(f(x) = %s\\). Qual é \\((f \\circ f)(%d)\\)? (digite um número)", fText, x)
		explanation = fmt.Sprintf("Aplique \\(f\\) duas vezes: \\(f(%d) = %d\\), depois \\(f(%d) = %d\\), então \\((f \\circ f)(%d) = %d\\).", x, fv, fv, fOfF, x, fOfF)
	}

	return generator.Problem{
		Question:    question,
		Answer:      answer,
		Explanation: explanation,
		Facts: map[string]string{
			"f": fText, "g": gText, "x": strconv.Itoa(x),
			"f_value": strconv.Itoa(fv), "g_value": strconv.Itoa(gv),
			"f_of_g": strconv.Itoa(fOfG), "g_of_f": strconv.Itoa(gOfF), "f_of_f": strconv.Itoa(fOfF),
		},
		KPOrdinal: kp,
	}
}

// ---------------------------------------------------------------------------
// Exponential regression
// ---------------------------------------------------------------------------

type w3ExpRegressionGen struct{}

func (g *w3ExpRegressionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := waveKP(ctx)
	a := rand.Intn(8) + 2 // 2..9
	b := rand.Intn(2) + 2 // 2..3
	y0 := a
	y1 := a * b
	y2 := a * b * b
	y3 := y2 * b
	y4 := y3 * b
	points := fmt.Sprintf("\\((0, %d)\\), \\((1, %d)\\), \\((2, %d)\\) e \\((3, %d)\\)", y0, y1, y2, y3)

	var question, explanation, answer string
	switch kp {
	case 1:
		answer = strconv.Itoa(b)
		question = fmt.Sprintf("Uma regressão exponencial ajusta \\(y = a b^{x}\\) aos pontos %s. Qual é o fator de crescimento \\(b\\)? (digite um número)", points)
		explanation = fmt.Sprintf("Divida valores consecutivos: \\(%d/%d = %d\\) e \\(%d/%d = %d\\). A razão constante é o fator de crescimento, então \\(b = %d\\).", y1, y0, b, y2, y1, b, b)
	case 2:
		answer = strconv.Itoa(a)
		question = fmt.Sprintf("Uma regressão exponencial ajusta \\(y = a b^{x}\\) aos pontos %s. Qual é o valor inicial \\(a\\)? (insira um número)", points)
		explanation = fmt.Sprintf("Em \\(x = 0\\) o modelo dá \\(y = a b^{0} = a\\), e o ponto em \\(x = 0\\) tem \\(y = %d\\). Então \\(a = %d\\), e o fator de crescimento é \\(b = %d\\).", y0, a, b)
	default:
		answer = strconv.Itoa(y4)
		question = fmt.Sprintf("Uma regressão exponencial ajusta \\(y = a b^{x}\\) aos pontos %s. Qual valor ela prevê em \\(x = 4\\)? (insira um número)", points)
		explanation = fmt.Sprintf("O ajuste tem \\(a = %d\\) e \\(b = %d\\), então em \\(x = 4\\) ele prevê \\(%d \\times %d^{4} = %d\\).", a, b, a, b, y4)
	}

	return generator.Problem{
		Question:    question,
		Answer:      answer,
		Explanation: explanation,
		Facts: map[string]string{
			"a": strconv.Itoa(a), "b": strconv.Itoa(b),
			"y0": strconv.Itoa(y0), "y1": strconv.Itoa(y1), "y2": strconv.Itoa(y2),
			"y3": strconv.Itoa(y3), "y4": strconv.Itoa(y4),
		},
		KPOrdinal: kp,
	}
}

// ---------------------------------------------------------------------------
// Domain of logarithmic functions
// ---------------------------------------------------------------------------

type w3LogDomainGen struct{}

func (g *w3LogDomainGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := waveKP(ctx)
	base := rand.Intn(4) + 2 // 2..5
	threshold := rand.Intn(30) + 1

	var question, explanation, answer string
	var endpoint int
	switch kp {
	case 1:
		endpoint = threshold + 1
		answer = strconv.Itoa(endpoint)
		question = fmt.Sprintf("Qual é o menor inteiro no domínio de \\(f(x) = \\log_{%d}(x - %d)\\)? (insira um número)", base, threshold)
		explanation = fmt.Sprintf("O argumento deve ser positivo: \\(x - %d > 0\\), então \\(x > %d\\). O menor inteiro maior que %d é %d.", threshold, threshold, threshold, endpoint)
	case 2:
		endpoint = threshold - 1
		answer = strconv.Itoa(endpoint)
		question = fmt.Sprintf("Qual é o maior inteiro no domínio de \\(f(x) = \\log_{%d}(%d - x)\\)? (insira um número)", base, threshold)
		explanation = fmt.Sprintf("O argumento deve ser positivo: \\(%d - x > 0\\), então \\(x < %d\\). O maior inteiro menor que %d é %d.", threshold, threshold, threshold, endpoint)
	default:
		root := int(math.Floor(math.Sqrt(float64(threshold))))
		endpoint = root + 1
		answer = strconv.Itoa(endpoint)
		question = fmt.Sprintf("Qual é o menor inteiro positivo no domínio de \\(f(x) = \\log_{%d}(x^{2} - %d)\\)? (insira um número)", base, threshold)
		explanation = fmt.Sprintf("O argumento deve ser positivo: \\(x^{2} > %d\\). Como \\(%d^{2} = %d\\) é o maior quadrado que não excede %d, o domínio exige \\(x \\ge %d\\), e o menor inteiro positivo é %d.", threshold, root, root*root, threshold, endpoint, endpoint)
	}

	return generator.Problem{
		Question:    question,
		Answer:      answer,
		Explanation: explanation,
		Facts: map[string]string{
			"base": strconv.Itoa(base), "threshold": strconv.Itoa(threshold), "endpoint": strconv.Itoa(endpoint),
		},
		KPOrdinal: kp,
	}
}

// ---------------------------------------------------------------------------
// Solving for a logarithm's base
// ---------------------------------------------------------------------------

type w3LogBaseEquationGen struct{}

func (g *w3LogBaseEquationGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := waveKP(ctx)
	var base, argumentInt int
	var argument, exponent, question, explanation, answer string

	switch kp {
	case 1:
		base = rand.Intn(5) + 2 // 2..6
		e := rand.Intn(2) + 2   // 2..3
		argumentInt = powInt(base, e)
		argument = strconv.Itoa(argumentInt)
		exponent = strconv.Itoa(e)
		question = fmt.Sprintf("Resolva \\(\\log_{b}(%d) = %d\\) para a base \\(b\\). (insira um número)", argumentInt, e)
		explanation = fmt.Sprintf("Reescreva o logaritmo como uma potência: \\(b^{%d} = %d\\). Extraindo a raiz %s, obtemos \\(b = %d\\).", e, argumentInt, w3RootName(e), base)
	case 2:
		base = rand.Intn(4) + 2 // 2..5
		e := rand.Intn(2) + 2   // 2..3
		denom := powInt(base, e)
		argument = fmt.Sprintf("1/%d", denom)
		exponent = fmt.Sprintf("-%d", e)
		question = fmt.Sprintf("Resolva \\(\\log_{b}(1/%d) = -%d\\) para a base \\(b\\). (insira um número)", denom, e)
		explanation = fmt.Sprintf("Reescreva o logaritmo como uma potência: \\(b^{-%d} = 1/%d\\). Tomando os recíprocos, obtemos \\(b^{%d} = %d\\), então \\(b = %d\\).", e, denom, e, denom, base)
	default:
		argumentInt = rand.Intn(8) + 2 // 2..9
		base = argumentInt * argumentInt
		argument = strconv.Itoa(argumentInt)
		exponent = "1/2"
		question = fmt.Sprintf("Resolva \\(\\log_{b}(%d) = 1/2\\) para a base \\(b\\). (insira um número)", argumentInt)
		explanation = fmt.Sprintf("Um logaritmo de \\(1/2\\) significa \\(b^{1/2} = %d\\). Elevando ambos os lados ao quadrado, obtemos \\(b = %d^{2} = %d\\).", argumentInt, argumentInt, base)
	}
	answer = strconv.Itoa(base)

	return generator.Problem{
		Question:    question,
		Answer:      answer,
		Explanation: explanation,
		Facts: map[string]string{
			"base": strconv.Itoa(base), "argument": argument, "exponent": exponent,
		},
		KPOrdinal: kp,
	}
}

// ---------------------------------------------------------------------------
// Arithmetic means between terms
// ---------------------------------------------------------------------------

type w3ArithmeticMeanGen struct{}

func (g *w3ArithmeticMeanGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := waveKP(ctx)
	first := rand.Intn(11) - 5
	difference := rand.Intn(6) + 1

	count, position, answer := 1, 1, 0
	switch kp {
	case 1:
		count = 1
		position = 1
		answer = first + difference
	case 2:
		count = rand.Intn(4) + 1
		position = 1
		answer = difference
	default:
		count = rand.Intn(3) + 2
		position = rand.Intn(count) + 1
		answer = first + position*difference
	}
	last := first + (count+1)*difference
	gap := last - first
	meanValue := first + position*difference
	terms := pluralWord(count, "mean", "means")

	var question, explanation string
	switch kp {
	case 1:
		question = fmt.Sprintf("Insira uma média aritmética entre %d e %d. Qual é essa média? (insira um número)", first, last)
		explanation = fmt.Sprintf("Uma média cria dois intervalos iguais ao longo de um intervalo de %d, então a razão é \\(%d/2 = %d\\). A média é \\(%d + %d = %d\\).", gap, gap, difference, first, difference, answer)
	case 2:
		question = fmt.Sprintf("Insira %d %s aritméticas entre %d e %d. Qual é a razão? (insira um número)", count, terms, first, last)
		explanation = fmt.Sprintf("Há \\(%d + 1 = %d\\) intervalos iguais ao longo de um intervalo de %d, então a razão é \\(%d/%d = %d\\).", count, count+1, gap, gap, count+1, difference)
	default:
		question = fmt.Sprintf("Insira %d %s aritméticas entre %d e %d. Qual é a %s média? (insira um número)", count, terms, first, last, w3Ordinal(position))
		explanation = fmt.Sprintf("O intervalo é %d ao longo de \\(%d + 1 = %d\\) intervalos iguais, então a razão é \\(%d/%d = %d\\). A %s média é \\(%d + %d \\times %d = %d\\).", gap, count, count+1, gap, count+1, difference, w3Ordinal(position), first, position, difference, answer)
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts: map[string]string{
			"first": strconv.Itoa(first), "last": strconv.Itoa(last), "count": strconv.Itoa(count),
			"difference": strconv.Itoa(difference), "position": strconv.Itoa(position), "mean_value": strconv.Itoa(meanValue),
		},
		KPOrdinal: kp,
	}
}

// ---------------------------------------------------------------------------
// Geometric means between terms
// ---------------------------------------------------------------------------

type w3GeometricMeanGen struct{}

func (g *w3GeometricMeanGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := waveKP(ctx)
	first := rand.Intn(4) + 1
	ratio := rand.Intn(2) + 2

	count, position, answer := 1, 1, 0
	switch kp {
	case 1:
		count = 1
		position = 1
		answer = first * ratio
	case 2:
		count = rand.Intn(3) + 1
		position = 1
		answer = ratio
	default:
		count = rand.Intn(3) + 2
		position = rand.Intn(count) + 1
		answer = first * powInt(ratio, position)
	}
	last := first * powInt(ratio, count+1)
	meanValue := first * powInt(ratio, position)
	terms := pluralWord(count, "mean", "means")

	var question, explanation string
	switch kp {
	case 1:
		question = fmt.Sprintf("Insira uma média geométrica entre %d e %d. Qual é essa média? (insira um número)", first, last)
		explanation = fmt.Sprintf("Uma média cria duas razões iguais, então a razão é \\(\\sqrt{%d/%d} = %d\\). A média é \\(%d \\times %d = %d\\).", last, first, ratio, first, ratio, answer)
	case 2:
		question = fmt.Sprintf("Insira %d %s geométricas entre %d e %d. Qual é a razão? (insira um número)", count, terms, first, last)
		explanation = fmt.Sprintf("Há \\(%d + 1 = %d\\) razões iguais entre %d e %d, então a razão é \\((%d/%d)^{1/%d} = %d\\).", count, count+1, first, last, last, first, count+1, ratio)
	default:
		question = fmt.Sprintf("Insira %d %s geométricas entre %d e %d. Qual é a %s média? (insira um número)", count, terms, first, last, w3Ordinal(position))
		explanation = fmt.Sprintf("A razão é \\((%d/%d)^{1/%d} = %d\\). A %s média é \\(%d \\times %d^{%d} = %d\\).", last, first, count+1, ratio, w3Ordinal(position), first, ratio, position, answer)
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts: map[string]string{
			"first": strconv.Itoa(first), "last": strconv.Itoa(last), "count": strconv.Itoa(count),
			"ratio": strconv.Itoa(ratio), "position": strconv.Itoa(position), "mean_value": strconv.Itoa(meanValue),
		},
		KPOrdinal: kp,
	}
}

// ---------------------------------------------------------------------------
// Fibonacci and Binet's formula
// ---------------------------------------------------------------------------

type w3FibonacciGen struct{}

func (g *w3FibonacciGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := waveKP(ctx)
	n := rand.Intn(10) + 6 // 6..15
	if kp == 3 {
		n = rand.Intn(9) + 5 // 5..13
	}
	fn := w3Fib(n)
	fNext := w3Fib(n + 1)
	fNextNext := w3Fib(n + 2)
	sum := fNextNext - 1

	var question, explanation, answer string
	switch kp {
	case 1:
		answer = strconv.Itoa(fn)
		question = fmt.Sprintf("Usando a recorrência de Fibonacci \\(F_1 = F_2 = 1\\) e \\(F_k = F_{k-1} + F_{k-2}\\), qual é \\(F_{%d}\\)? (insira um número)", n)
		explanation = fmt.Sprintf("Aplicando a recorrência a partir de \\(F_1 = 1\\) e \\(F_2 = 1\\), obtemos \\(F_{%d} = %d\\). A fórmula de Binet produz o mesmo inteiro.", n, fn)
	case 2:
		answer = strconv.Itoa(fNextNext)
		question = fmt.Sprintf("Dois números de Fibonacci consecutivos são \\(F_{%d} = %d\\) e \\(F_{%d} = %d\\). Qual é \\(F_{%d}\\)? (insira um número)", n, fn, n+1, fNext, n+2)
		explanation = fmt.Sprintf("A recorrência soma os dois termos anteriores: \\(F_{%d} = F_{%d} + F_{%d} = %d + %d = %d\\).", n+2, n+1, n, fNext, fn, fNextNext)
	default:
		answer = strconv.Itoa(sum)
		question = fmt.Sprintf("Qual é a soma \\(F_1 + F_2 + \\cdots + F_{%d}\\) dos primeiros %d números de Fibonacci? (insira um número)", n, n)
		explanation = fmt.Sprintf("Use \\(F_1 + F_2 + \\cdots + F_n = F_{n+2} - 1\\). Com \\(n = %d\\), \\(F_{%d} = %d\\), então a soma é \\(%d - 1 = %d\\).", n, n+2, fNextNext, fNextNext, sum)
	}

	return generator.Problem{
		Question:    question,
		Answer:      answer,
		Explanation: explanation,
		Facts: map[string]string{
			"n": strconv.Itoa(n), "f_n": strconv.Itoa(fn), "f_next": strconv.Itoa(fNext), "sum": strconv.Itoa(sum),
		},
		KPOrdinal: kp,
	}
}

// ---------------------------------------------------------------------------
// Line and conic intersections
// ---------------------------------------------------------------------------

type w3ConicIntersectionGen struct{}

func (g *w3ConicIntersectionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := waveKP(ctx)
	m := rand.Intn(9) - 4
	for m == 0 {
		m = rand.Intn(9) - 4
	}
	b := rand.Intn(9) - 4
	switch kp {
	case 1:
		if rand.Intn(3) == 0 {
			m = 2 * (rand.Intn(3) - 1) // -2, 0 or 2
			if m == 0 {
				m = 2
			}
			b = -m * m / 4 // tangent, so the discriminant is zero
		}
	case 3:
		for m*m+4*b <= 0 {
			b++
		}
	}
	d := m*m + 4*b
	count := 0
	if d > 0 {
		count = 2
	} else if d == 0 {
		count = 1
	}
	line := formatLinear(m, b)

	var question, explanation, answer string
	switch kp {
	case 1:
		answer = strconv.Itoa(count)
		question = fmt.Sprintf("Quantos pontos a parábola \\(y = x^{2}\\) e a reta \\(%s\\) têm em comum? (insira um número)", line)
		switch count {
		case 0:
			explanation = fmt.Sprintf("Substitua \\(y = %s\\) em \\(y = x^{2}\\) para obter \\(%s = 0\\). Seu discriminante é \\((%d)^{2} + 4(%d) = %d < 0\\), então há 0 pontos de interseção reais.", line[4:], formatQuadratic(-m, -b), m, b, d)
		case 1:
			explanation = fmt.Sprintf("Substitua \\(y = %s\\) em \\(y = x^{2}\\) para obter \\(%s = 0\\). Seu discriminante é \\((%d)^{2} + 4(%d) = 0\\), então a reta é tangente e há 1 ponto de interseção.", line[4:], formatQuadratic(-m, -b), m, b)
		default:
			explanation = fmt.Sprintf("Substitua \\(y = %s\\) em \\(y = x^{2}\\) para obter \\(%s = 0\\). Seu discriminante é \\((%d)^{2} + 4(%d) = %d > 0\\), então há 2 pontos de interseção.", line[4:], formatQuadratic(-m, -b), m, b, d)
		}
	case 2:
		answer = strconv.Itoa(d)
		question = fmt.Sprintf("A reta \\(%s\\) encontra a parábola \\(y = x^{2}\\) onde \\(%s = 0\\). Qual é o discriminante dessa equação do 2º grau? (insira um número)", line, formatQuadratic(-m, -b))
		explanation = fmt.Sprintf("A equação do 2º grau é \\(%s\\). Seu discriminante é \\(m^{2} + 4b = (%d)^{2} + 4(%d) = %d\\).", formatQuadratic(-m, -b), m, b, d)
	default:
		answer = strconv.Itoa(m)
		question = fmt.Sprintf("A reta \\(%s\\) intersecta a parábola \\(y = x^{2}\\) em dois pontos. Qual é a soma de suas coordenadas \\(x\\)? (insira um número)", line)
		explanation = fmt.Sprintf("As coordenadas \\(x\\) satisfazem \\(%s = 0\\). Pelas relações de Girard, a soma delas é o coeficiente de \\(x\\) com o sinal oposto, que é %d.", formatQuadratic(-m, -b), m)
	}

	return generator.Problem{
		Question:    question,
		Answer:      answer,
		Explanation: explanation,
		Facts: map[string]string{
			"m": strconv.Itoa(m), "b": strconv.Itoa(b),
			"discriminant": strconv.Itoa(d), "count": strconv.Itoa(count), "sum_x": strconv.Itoa(m),
		},
		KPOrdinal: kp,
	}
}

// ---------------------------------------------------------------------------
// Translated conic equations
// ---------------------------------------------------------------------------

func w3ShiftedSquare(variable string, shift int) string {
	if shift > 0 {
		return fmt.Sprintf("(%s - %d)^{2}", variable, shift)
	}
	return fmt.Sprintf("(%s + %d)^{2}", variable, -shift)
}

type w3ConicTranslationGen struct{}

func (g *w3ConicTranslationGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := waveKP(ctx)
	h := rand.Intn(11) - 5
	for h == 0 {
		h = rand.Intn(11) - 5
	}
	k := rand.Intn(11) - 5
	for k == 0 {
		k = rand.Intn(11) - 5
	}
	a := rand.Intn(5) + 2 // 2..6
	b := rand.Intn(5) + 2
	equation := fmt.Sprintf("\\frac{%s}{%d} + \\frac{%s}{%d} = 1", w3ShiftedSquare("x", h), a*a, w3ShiftedSquare("y", k), b*b)

	var question, explanation, answer string
	switch kp {
	case 1:
		answer = strconv.Itoa(h)
		question = fmt.Sprintf("A elipse \\(%s\\) tem centro \\((h, k)\\). Qual é o valor de \\(h\\)? (insira um número)", equation)
		explanation = fmt.Sprintf("O termo \\((x - h)^{2}\\) se anula quando \\(x = h\\). A equação mostra \\(%s\\), então \\(h = %d\\).", w3ShiftedSquare("x", h), h)
	case 2:
		answer = strconv.Itoa(k)
		question = fmt.Sprintf("A elipse \\(%s\\) tem centro \\((h, k)\\). Qual é o valor de \\(k\\)? (insira um número)", equation)
		explanation = fmt.Sprintf("O termo \\((y - k)^{2}\\) se anula quando \\(y = k\\). A equação mostra \\(%s\\), então \\(k = %d\\).", w3ShiftedSquare("y", k), k)
	default:
		answer = strconv.Itoa(h + k)
		question = fmt.Sprintf("A elipse \\(%s\\) tem centro \\((h, k)\\). Qual é o valor de \\(h + k\\)? (insira um número)", equation)
		explanation = fmt.Sprintf("O centro é \\((%d, %d)\\), então \\(h + k = (%d) + (%d) = %d\\).", h, k, h, k, h+k)
	}

	return generator.Problem{
		Question:    question,
		Answer:      answer,
		Explanation: explanation,
		Facts: map[string]string{
			"h": strconv.Itoa(h), "k": strconv.Itoa(k),
			"a": strconv.Itoa(a), "b": strconv.Itoa(b), "equation": equation,
		},
		KPOrdinal: kp,
	}
}

// ---------------------------------------------------------------------------
// Tangent lines to conics
// ---------------------------------------------------------------------------

type w3ConicTangentGen struct{}

func (g *w3ConicTangentGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := waveKP(ctx)
	var curve string
	var px, py int
	var slope, intercept, answer string
	param, pval := 0, 0

	switch kp {
	case 1:
		type point struct{ x, y int }
		bases := []point{{3, 4}, {4, 3}, {5, 12}, {12, 5}, {8, 15}, {15, 8}, {7, 24}, {24, 7}}
		p := bases[rand.Intn(len(bases))]
		sx, sy := 1, 1
		if rand.Intn(2) == 0 {
			sx = -1
		}
		if rand.Intn(2) == 0 {
			sy = -1
		}
		px, py = sx*p.x, sy*p.y
		curve = "circle"
		slope = fracOrInt(-px, py)
		intercept = fracOrInt(px*px+py*py, px)
		answer = slope
	case 2:
		a := rand.Intn(8) - 4
		if a == 0 {
			a = 1
		}
		px, py = a, a*a
		curve = "parabola"
		slope = strconv.Itoa(2 * a)
		intercept = strconv.Itoa(-a * a)
		answer = slope
	default:
		p := rand.Intn(3) + 1
		t := rand.Intn(4) + 1
		pval, param = p, t
		px, py = p*t*t, 2*p*t
		curve = "parabola"
		slope = fracOrInt(1, t)
		intercept = strconv.Itoa(-p * t * t)
		answer = intercept
	}

	var question, explanation string
	switch kp {
	case 1:
		question = fmt.Sprintf("A circunferência \\(x^{2} + y^{2} = %d\\) contém o ponto \\((%d, %d)\\). Qual é o coeficiente angular da reta tangente nesse ponto? (insira um número ou fração)", px*px+py*py, px, py)
		explanation = fmt.Sprintf("A tangente a \\(x^{2} + y^{2} = r^{2}\\) em \\((x_0, y_0)\\) tem coeficiente angular \\(-x_0/y_0\\). Aqui o coeficiente angular é %s. A reta tangente é \\(%s\\).", slope, formatEquation(px, "x", py, "y", px*px+py*py))
	case 2:
		question = fmt.Sprintf("A parábola \\(y = x^{2}\\) contém o ponto \\((%d, %d)\\). Qual é o coeficiente angular da reta tangente nesse ponto? (insira um número)", px, py)
		explanation = fmt.Sprintf("Para \\(y = x^{2}\\), a derivada é \\(2x\\). Em \\(x = %d\\) o coeficiente angular é \\(2 \\times %d = %s\\), e a tangente é \\(y = %s\\).", px, px, slope, formatLine(2*px, -px*px))
	default:
		question = fmt.Sprintf("A parábola \\(y^{2} = 4px\\) contém o ponto \\((%d, %d)\\). Qual é a interseção com o eixo x da reta tangente nesse ponto? (insira um número)", px, py)
		explanation = fmt.Sprintf("No parâmetro \\(t\\) o ponto é \\((pt^{2}, 2pt)\\), então aqui \\(t = %d\\) e \\(p = %d\\). A tangente \\(ty = x + pt^{2}\\) intersecta o eixo x em \\(x = -pt^{2} = %s\\).", param, pval, intercept)
	}

	return generator.Problem{
		Question:    question,
		Answer:      answer,
		Explanation: explanation,
		Facts: map[string]string{
			"curve": curve, "point_x": strconv.Itoa(px), "point_y": strconv.Itoa(py),
			"slope": slope, "intercept": intercept,
		},
		KPOrdinal: kp,
	}
}

// ---------------------------------------------------------------------------
// Solving systems with inverse matrices
// ---------------------------------------------------------------------------

type w3MatrixInverseGen struct{}

func (g *w3MatrixInverseGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := waveKP(ctx)
	var a, b, c, d int
	for {
		a = rand.Intn(7) - 3
		b = rand.Intn(7) - 3
		c = rand.Intn(7) - 3
		d = rand.Intn(7) - 3
		if a*d-b*c != 0 && a != 0 && c != 0 {
			break
		}
	}
	x0 := rand.Intn(9) - 4
	y0 := rand.Intn(9) - 4
	e := a*x0 + b*y0
	f := c*x0 + d*y0
	det := a*d - b*c

	var question, explanation, answer string
	switch kp {
	case 1:
		answer = strconv.Itoa(det)
		question = fmt.Sprintf("O sistema é \\(%s\\) e \\(%s\\). Qual é o determinante de sua matriz de coeficientes? (insira um número)", formatEquation(a, "x", b, "y", e), formatEquation(c, "x", d, "y", f))
		explanation = fmt.Sprintf("A matriz de coeficientes é \\(\\begin{pmatrix}%d & %d\\\\ %d & %d\\end{pmatrix}\\), então seu determinante é \\(( %d )( %d ) - ( %d )( %d ) = %d\\).", a, b, c, d, a, d, b, c, det)
	case 2:
		answer = strconv.Itoa(x0)
		question = fmt.Sprintf("O sistema é \\(%s\\) e \\(%s\\). Usando a matriz inversa, qual é o valor de \\(x\\)? (insira um número)", formatEquation(a, "x", b, "y", e), formatEquation(c, "x", d, "y", f))
		explanation = fmt.Sprintf("O determinante é %d, então \\(A^{-1} = \\frac{1}{%d}\\begin{pmatrix}%d & %d\\\\ %d & %d\\end{pmatrix}\\). Então \\(x = ( %d )( %d ) - ( %d )( %d )\\) dividido por %d, o que dá %d.", det, det, d, -b, -c, a, d, e, b, f, det, x0)
	default:
		answer = strconv.Itoa(y0)
		question = fmt.Sprintf("O sistema é \\(%s\\) e \\(%s\\). Usando a matriz inversa, qual é o valor de \\(y\\)? (insira um número)", formatEquation(a, "x", b, "y", e), formatEquation(c, "x", d, "y", f))
		explanation = fmt.Sprintf("O determinante é %d, então \\(A^{-1} = \\frac{1}{%d}\\begin{pmatrix}%d & %d\\\\ %d & %d\\end{pmatrix}\\). Então \\(y = ( %d )( %d ) - ( %d )( %d )\\) dividido por %d, o que dá %d.", det, det, d, -b, -c, a, a, f, c, e, det, y0)
	}

	return generator.Problem{
		Question:    question,
		Answer:      answer,
		Explanation: explanation,
		Facts: map[string]string{
			"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "d": strconv.Itoa(d),
			"e": strconv.Itoa(e), "f": strconv.Itoa(f), "det": strconv.Itoa(det),
			"x": strconv.Itoa(x0), "y": strconv.Itoa(y0),
		},
		KPOrdinal: kp,
	}
}

// ---------------------------------------------------------------------------
// Quadratic regression
// ---------------------------------------------------------------------------

type w3QuadraticRegressionGen struct{}

func (g *w3QuadraticRegressionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := waveKP(ctx)
	a := rand.Intn(3) + 1 // 1..3
	b := rand.Intn(5) - 2 // -2..2
	c := rand.Intn(7) - 3 // -3..3
	xs := []int{-2, -1, 0, 1, 2}
	ys := make([]int, len(xs))
	for i, x := range xs {
		ys[i] = a*x*x + b*x + c
	}
	var pointsBuilder strings.Builder
	for i := range xs {
		if i > 0 {
			pointsBuilder.WriteString(", ")
		}
		fmt.Fprintf(&pointsBuilder, "\\((%d, %d)\\)", xs[i], ys[i])
	}
	points := pointsBuilder.String()
	prediction := 9*a + 3*b + c
	fit := formatPoly(polyTerm{a, 2}, polyTerm{b, 1}, polyTerm{c, 0})

	var question, explanation, answer string
	switch kp {
	case 1:
		answer = strconv.Itoa(a)
		question = fmt.Sprintf("Uma regressão quadrática ajusta \\(y = ax^{2} + bx + c\\) aos pontos %s. Qual é o valor de \\(a\\)? (insira um número)", points)
		explanation = fmt.Sprintf("Os pontos estão exatamente sobre \\(y = %s\\). Substituindo-os nas equações normais, obtém-se \\(a = %d\\), \\(b = %d\\) e \\(c = %d\\).", fit, a, b, c)
	case 2:
		answer = strconv.Itoa(c)
		question = fmt.Sprintf("Uma regressão quadrática ajusta \\(y = ax^{2} + bx + c\\) aos pontos %s. Qual é o valor de \\(c\\)? (insira um número)", points)
		explanation = fmt.Sprintf("O ponto em \\(x = 0\\) é \\((0, %d)\\), então o termo constante é \\(c = %d\\). O ajuste completo é \\(y = %s\\).", ys[2], c, fit)
	default:
		answer = strconv.Itoa(prediction)
		question = fmt.Sprintf("Uma regressão quadrática ajusta \\(y = ax^{2} + bx + c\\) aos pontos %s. Qual é o valor ajustado em \\(x = 3\\)? (insira um número)", points)
		explanation = fmt.Sprintf("O ajuste é \\(y = %s\\). Em \\(x = 3\\) ele dá \\(%d \\times 9 + (%d) \\times 3 + (%d) = %d\\).", fit, a, b, c, prediction)
	}

	return generator.Problem{
		Question:    question,
		Answer:      answer,
		Explanation: explanation,
		Facts: map[string]string{
			"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c),
			"prediction": strconv.Itoa(prediction), "points": points,
		},
		KPOrdinal: kp,
	}
}

// ---------------------------------------------------------------------------
// Power regression
// ---------------------------------------------------------------------------

type w3PowerRegressionGen struct{}

func (g *w3PowerRegressionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := waveKP(ctx)
	a := rand.Intn(6) + 2 // 2..7
	b := rand.Intn(2) + 2 // 2..3
	y1 := a
	y2 := a * powInt(2, b)
	y3 := a * powInt(3, b)
	prediction := a * powInt(4, b)
	points := fmt.Sprintf("\\((1, %d)\\), \\((2, %d)\\) e \\((3, %d)\\)", y1, y2, y3)

	var question, explanation, answer string
	switch kp {
	case 1:
		answer = strconv.Itoa(b)
		question = fmt.Sprintf("Uma regressão de potência ajusta \\(y = a x^{b}\\) aos pontos %s. Qual é o expoente \\(b\\)? (insira um número)", points)
		explanation = fmt.Sprintf("Aplicando logaritmos, obtém-se \\(\\ln y = \\ln a + b \\ln x\\). A razão \\(%d/%d = %d\\) é \\(2^{b}\\), e \\(%d/%d = %d\\) é \\(3^{b}\\), então \\(b = %d\\).", y2, y1, y2/y1, y3, y1, y3/y1, b)
	case 2:
		answer = strconv.Itoa(a)
		question = fmt.Sprintf("Uma regressão de potência ajusta \\(y = a x^{b}\\) aos pontos %s. Qual é o coeficiente principal \\(a\\)? (insira um número)", points)
		explanation = fmt.Sprintf("Em \\(x = 1\\) o modelo dá \\(y = a\\), e o primeiro ponto tem \\(y = %d\\). Então \\(a = %d\\), e o expoente é \\(b = %d\\).", y1, a, b)
	default:
		answer = strconv.Itoa(prediction)
		question = fmt.Sprintf("Uma regressão de potência ajusta \\(y = a x^{b}\\) aos pontos %s. Qual é o valor ajustado em \\(x = 4\\)? (insira um número)", points)
		explanation = fmt.Sprintf("O ajuste é \\(y = %d x^{%d}\\). Em \\(x = 4\\) ele dá \\(%d \\times 4^{%d} = %d\\).", a, b, a, b, prediction)
	}

	return generator.Problem{
		Question:    question,
		Answer:      answer,
		Explanation: explanation,
		Facts: map[string]string{
			"a": strconv.Itoa(a), "b": strconv.Itoa(b),
			"y1": strconv.Itoa(y1), "y2": strconv.Itoa(y2), "y3": strconv.Itoa(y3),
			"prediction": strconv.Itoa(prediction), "points": points,
		},
		KPOrdinal: kp,
	}
}

// ---------------------------------------------------------------------------
// Logarithmic regression
// ---------------------------------------------------------------------------

type w3LogarithmicRegressionGen struct{}

func (g *w3LogarithmicRegressionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := waveKP(ctx)
	a := rand.Intn(8) + 1 // 1..8
	b := rand.Intn(5) + 1 // 1..5
	y1 := a
	y2 := a + b
	y3 := a + 2*b
	prediction := a + 3*b
	points := fmt.Sprintf("\\((1, %d)\\), \\((e, %d)\\) e \\((e^{2}, %d)\\)", y1, y2, y3)

	var question, explanation, answer string
	switch kp {
	case 1:
		answer = strconv.Itoa(b)
		question = fmt.Sprintf("Uma regressão logarítmica ajusta \\(y = a + b \\ln x\\) aos pontos %s. Qual é o valor de \\(b\\)? (insira um número)", points)
		explanation = fmt.Sprintf("Como \\(\\ln 1 = 0\\), \\(\\ln e = 1\\) e \\(\\ln e^{2} = 2\\), os valores ajustados aumentam em \\(b\\) para cada unidade de \\(\\ln x\\). De %d para %d o aumento é %d, então \\(b = %d\\).", y1, y2, b, b)
	case 2:
		answer = strconv.Itoa(a)
		question = fmt.Sprintf("Uma regressão logarítmica ajusta \\(y = a + b \\ln x\\) aos pontos %s. Qual é o intercepto \\(a\\)? (insira um número)", points)
		explanation = fmt.Sprintf("Em \\(x = 1\\), \\(\\ln x = 0\\), então o modelo dá \\(y = a\\). O ponto em \\(x = 1\\) tem \\(y = %d\\), então \\(a = %d\\). O coeficiente é \\(b = %d\\).", y1, a, b)
	default:
		answer = strconv.Itoa(prediction)
		question = fmt.Sprintf("Uma regressão logarítmica ajusta \\(y = a + b \\ln x\\) aos pontos %s. Qual é o valor ajustado em \\(x = e^{3}\\)? (insira um número)", points)
		explanation = fmt.Sprintf("O ajuste é \\(y = %d + %d \\ln x\\). Em \\(x = e^{3}\\), \\(\\ln x = 3\\), então a previsão é \\(%d + %d \\times 3 = %d\\).", a, b, a, b, prediction)
	}

	return generator.Problem{
		Question:    question,
		Answer:      answer,
		Explanation: explanation,
		Facts: map[string]string{
			"a": strconv.Itoa(a), "b": strconv.Itoa(b),
			"y1": strconv.Itoa(y1), "y2": strconv.Itoa(y2), "y3": strconv.Itoa(y3),
			"prediction": strconv.Itoa(prediction), "points": points,
		},
		KPOrdinal: kp,
	}
}
