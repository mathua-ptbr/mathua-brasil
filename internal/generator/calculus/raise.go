package calculus

// The 2026-10-19 calculus raise: thirty concepts that take the domain from 175
// to the target of 205.
//
// The survey found the domain dense in one-variable technique, so the batch
// deepens the edges of each subdomain instead of repeating it. Limits gain the
// intermediate value theorem as a computation, limit superior and inferior, and
// oscillation as the measure of discontinuity. Derivatives gain the inverse
// hyperbolic rules, the mean value theorem as a physical statement, Newton's
// iteration as a convergence question, convexity and Jensen's inequality,
// marginal analysis for economics, and the epsilon-delta definition of the
// derivative. Series gain operations, the binomial series, the Cauchy product,
// the p-series threshold, Dirichlet's test and the gamma function. Integrals
// gain the numerical error bound, the double integral in polar coordinates, a
// scalar surface integral, the beta function, consumer surplus and Fourier
// coefficients. Multivariable calculus gains Lagrange multipliers with two
// constraints, the implicit and inverse function theorems, iterated limits and
// Euler's homogeneous function theorem. Vector calculus gains the scalar line
// integral, the parametric surface area, a general flux integral and the vector
// identities.
//
// Nineteen concepts are numeric and eleven are multiple choice. Every numeric
// generator publishes the facts its answer follows from, and the tests recompute
// the answer from those facts rather than trusting the author's arithmetic.

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerRaise(reg *generator.Registry) {
	reg.Register("calc.limit.intermediate_value", &ivtValueGen{})
	reg.Register("calc.limit.limsup", &calcCountGen{build: limsupStatementsProblem})
	reg.Register("calc.limit.oscillation", &calcCountGen{build: oscillationStatementsProblem})

	reg.Register("calc.deriv.inverse_hyperbolic", &calcCountGen{build: inverseHyperbolicStatementsProblem})
	reg.Register("calc.deriv.mvt_applications", &mvtApplicationsGen{})
	reg.Register("calc.deriv.newton_convergence", &newtonConvergenceGen{})
	reg.Register("calc.deriv.convex_jensen", &calcCountGen{build: convexJensenStatementsProblem})
	reg.Register("calc.deriv.marginal_analysis", &marginalAnalysisGen{})
	reg.Register("calc.deriv.epsilon_delta_deriv", &calcCountGen{build: epsilonDeltaStatementsProblem})

	reg.Register("calc.series.operations", &seriesOperationsGen{})
	reg.Register("calc.series.binomial", &binomialSeriesGen{})
	reg.Register("calc.series.cauchy_product", &cauchyProductGen{})
	reg.Register("calc.series.p_series", &pSeriesGen{})
	reg.Register("calc.series.dirichlet_test", &dirichletTestGen{})
	reg.Register("calc.series.gamma", &gammaFunctionGen{})

	reg.Register("calc.integral.numerical_error", &numericalErrorGen{})
	reg.Register("calc.integral.double_polar", &doublePolarGen{})
	reg.Register("calc.integral.surface_scalar", &surfaceScalarGen{})
	reg.Register("calc.integral.beta", &betaFunctionGen{})
	reg.Register("calc.integral.consumer_surplus", &consumerSurplusGen{})
	reg.Register("calc.integral.fourier_coefficients", &fourierCoefficientsGen{})

	reg.Register("calc.multi.lagrange_two", &calcCountGen{build: lagrangeStatementsProblem})
	reg.Register("calc.multi.implicit_function", &implicitFunctionGen{})
	reg.Register("calc.multi.inverse_function", &inverseFunctionGen{})
	reg.Register("calc.multi.iterated_limits", &iteratedLimitsGen{})
	reg.Register("calc.multi.euler_homogeneous", &eulerHomogeneousGen{})

	reg.Register("calc.vec.line_scalar", &lineScalarGen{})
	reg.Register("calc.vec.parametric_surface", &parametricSurfaceGen{})
	reg.Register("calc.vec.flux_general", &fluxGeneralGen{})
	reg.Register("calc.vec.identities", &vectorIdentitiesGen{})
}

// calcDec formats a number with up to six decimal places and no trailing zeros.
func calcDec(v float64) string {
	s := strconv.FormatFloat(v, 'f', 6, 64)
	if strings.Contains(s, ".") {
		s = strings.TrimRight(s, "0")
		s = strings.TrimRight(s, ".")
	}
	if s == "" || s == "-0" {
		s = "0"
	}
	return s
}

func calcGCD(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	if a < 0 {
		return -a
	}
	return a
}

// calcFraction writes num/den in lowest terms, as a whole number when it divides.
func calcFraction(num, den int) string {
	if den < 0 {
		num, den = -num, -den
	}
	g := calcGCD(num, den)
	if g != 0 {
		num, den = num/g, den/g
	}
	if den == 1 {
		return strconv.Itoa(num)
	}
	return strconv.Itoa(num) + "/" + strconv.Itoa(den)
}

func calcFact(n int) int {
	out := 1
	for i := 2; i <= n; i++ {
		out *= i
	}
	return out
}

func calcBinom(n, k int) int {
	if k < 0 || k > n {
		return 0
	}
	return calcFact(n) / (calcFact(k) * calcFact(n-k))
}

type calcMCClaim struct {
	q           string
	correct     string
	distractors []string
	reason      string
}

func calcPickMC(claims []calcMCClaim) generator.Problem {
	c := claims[rand.Intn(len(claims))]
	p := generator.MultipleChoice(c.q, c.correct, c.distractors...)
	p.Explanation = c.reason
	return p
}

// ---------------------------------------------------------------------------
// Limits: the intermediate value theorem as a computation (numeric)
// ---------------------------------------------------------------------------

type ivtValueGen struct{}

func (g *ivtValueGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	root := 2 + rand.Intn(6) // 2..7
	k := root * root
	n := root + 1 + rand.Intn(2)
	answer := strconv.Itoa(root)
	return generator.Problem{
		Question: fmt.Sprintf("A função \\(f(x) = x^{2} - %d\\) é contínua, e \\(f(0) < 0 < f(%d)\\). Pelo teorema do valor intermediário, ela tem uma raiz entre 0 e %d. Qual é essa raiz? (digite um número)", k, n, n),
		Answer:   answer,
		Explanation: fmt.Sprintf("A raiz resolve \\(x^{2} = %d\\), então \\(x = %d\\); ela está entre 0 e %d, então o teorema do valor intermediário a identifica.",
			k, root, n),
		Facts: map[string]string{"k": strconv.Itoa(k), "n": strconv.Itoa(n), "answer": answer},
	}
}

// ---------------------------------------------------------------------------
// Limits: limit superior and inferior (multiple choice)
// ---------------------------------------------------------------------------

type limsupGen struct{}

func (g *limsupGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	claims := []calcMCClaim{
		{
			q:           "O limite superior de uma sequência limitada é...",
			correct:     "o ínfimo sobre n do supremo dos termos a partir de n",
			distractors: []string{"o supremo de toda a sequência", "o maior termo da sequência", "o limite da maior subsequência"},
			reason:      "É o envelope superior eventual: o menor número do qual o supremo da cauda se aproxima conforme n cresce.",
		},
		{
			q:           "Para a sequência que alterna entre -1 e 1, o limite superior e o limite inferior são...",
			correct:     "1 e -1",
			distractors: []string{"ambos 1", "ambos 0", "1 e 0"},
			reason:      "Toda cauda tem supremo 1 e ínfimo -1, então os limites decrescentes são 1 e -1.",
		},
		{
			q:           "Uma sequência limitada converge exatamente quando...",
			correct:     "seu limite superior é igual ao seu limite inferior",
			distractors: []string{"seu limite superior é finito", "ela tem uma subsequência convergente", "ela é monótona"},
			reason:      "A igualdade dos dois limites decrescentes é o mesmo que a cauda da sequência se aproximar de um único valor.",
		},
	}
	return calcPickMC(append(claims, computedThinClaims("calc.limit.limsup")...))
}

// ---------------------------------------------------------------------------
// Limits: oscillation (multiple choice)
// ---------------------------------------------------------------------------

type oscillationGen struct{}

func (g *oscillationGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	claims := []calcMCClaim{
		{
			q:           "A oscilação de uma função em um conjunto é...",
			correct:     "o supremo da função no conjunto menos seu ínfimo no conjunto",
			distractors: []string{"o maior valor da função no conjunto", "o número de saltos no conjunto", "o maior módulo da derivada"},
			reason:      "A oscilação mede a dispersão dos valores, então é a diferença entre os extremos.",
		},
		{
			q:           "Uma função é contínua em um ponto exatamente quando...",
			correct:     "sua oscilação em intervalos que se encolhem até o ponto tende a zero",
			distractors: []string{"ela é limitada perto do ponto", "ela tem um limite lateral nesse ponto", "seus valores perto do ponto são positivos"},
			reason:      "A oscilação é pequena exatamente quando valores próximos estão perto do valor no ponto, o que é a continuidade.",
		},
		{
			q:           "A função \\(\\sin(1/x)\\) perto de 0 tem...",
			correct:     "oscilação 2 em todo intervalo que contém 0",
			distractors: []string{"oscilação 0 em todo intervalo desse tipo", "oscilação 1 em todo intervalo desse tipo", "oscilação finita apenas em intervalos pequenos"},
			reason:      "O seno assume valores arbitrariamente próximos de 1 e de -1 em qualquer vizinhança de 0, então a amplitude é 2.",
		},
	}
	return calcPickMC(append(claims, computedThinClaims("calc.limit.oscillation")...))
}

// ---------------------------------------------------------------------------
// Derivatives: the inverse hyperbolic rules (multiple choice)
// ---------------------------------------------------------------------------

type inverseHyperbolicGen struct{}

func (g *inverseHyperbolicGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	claims := []calcMCClaim{
		{
			q:           "A derivada de \\(\\operatorname{arsinh}(x)\\) é...",
			correct:     "1/√(1+x²)",
			distractors: []string{"1/√(x²−1)", "1/(1−x²)", "1/(1+x²)"},
			reason:      "Invertendo \\(x=\\sinh y\\), obtém-se \\(dx/dy=\\cosh y\\) e \\(\\cosh^{2}y-\\sinh^{2}y=1\\), logo \\(dy/dx=1/\\sqrt{1+x^{2}}\\).",
		},
		{
			q:           "A derivada de \\(\\operatorname{artanh}(x)\\) para \\(|x|<1\\) é...",
			correct:     "1/(1−x²)",
			distractors: []string{"1/(x²−1)", "1/√(1+x²)", "1/(1+x²)"},
			reason:      "\\(dx/dy=\\cosh^{2}y\\) e \\(\\cosh^{2}y=1/(1-\\tanh^{2}y)\\), logo \\(dy/dx=1/(1-x^{2})\\).",
		},
		{
			q:           "A derivada de \\(\\operatorname{arcosh}(x)\\) para \\(x>1\\) é...",
			correct:     "1/√(x²−1)",
			distractors: []string{"1/√(1+x²)", "1/√(1−x²)", "1/(1−x²)"},
			reason:      "De \\(x=\\cosh y\\), \\(dx/dy=\\sinh y\\) com \\(\\sinh y=\\sqrt{x^{2}-1}\\) para y positivo.",
		},
	}
	return calcPickMC(append(claims, computedThinClaims("calc.deriv.inverse_hyperbolic")...))
}

// ---------------------------------------------------------------------------
// Derivatives: the mean value theorem as a physical statement (numeric)
// ---------------------------------------------------------------------------

type mvtApplicationsGen struct{}

func (g *mvtApplicationsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	hours := 2 + rand.Intn(4) // 2..5
	speed := 20 + 5*rand.Intn(8)
	distance := speed * hours
	answer := strconv.Itoa(speed)
	return generator.Problem{
		Question: fmt.Sprintf("Um carro percorre %d km em %d horas, sendo sua posição uma função diferenciável do tempo. O teorema do valor médio garante algum instante em que sua velocidade instantânea é igual à sua velocidade média. Qual é essa velocidade, em km/h? (insira um número)", distance, hours),
		Answer:   answer,
		Explanation: fmt.Sprintf("A velocidade média é a distância pelo tempo, %d/%d = %d km/h, e o teorema diz que a velocidade instantânea é igual a ela em algum momento.",
			distance, hours, speed),
		Facts: map[string]string{"distance": strconv.Itoa(distance), "hours": strconv.Itoa(hours), "speed": answer},
	}
}

// ---------------------------------------------------------------------------
// Derivatives: Newton's method as a convergence question (numeric)
// ---------------------------------------------------------------------------

type newtonConvergenceGen struct{}

func (g *newtonConvergenceGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	roots := []int{2, 3, 5, 7, 11}
	k := roots[rand.Intn(len(roots))]
	starts := []int{1, 2, 3}
	x0 := starts[rand.Intn(len(starts))]
	next := (float64(x0) + float64(k)/float64(x0)) / 2
	answer := calcDec(next)
	return generator.Problem{
		Question: fmt.Sprintf("O método de Newton para \\(f(x)=x^{2}-%d\\) usa \\(x_{n+1} = x_n - f(x_n)/f'(x_n)\\). Partindo de \\(x_0 = %d\\), qual é \\(x_1\\)? (insira um decimal)", k, x0),
		Answer:   answer,
		Explanation: fmt.Sprintf("Aqui \\(f'(x)=2x\\), logo \\(x_1 = x_0 - (x_0^{2}-%d)/(2x_0) = (x_0 + %d/x_0)/2 = %s\\) quando arredondado para seis casas.",
			k, k, answer),
		Facts: map[string]string{"k": strconv.Itoa(k), "x0": strconv.Itoa(x0), "answer": answer},
	}
}

// ---------------------------------------------------------------------------
// Derivatives: convexity and Jensen's inequality (multiple choice)
// ---------------------------------------------------------------------------

type convexJensenGen struct{}

func (g *convexJensenGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	claims := []calcMCClaim{
		{
			q:           "Uma função duas vezes diferenciável em um intervalo é convexa exatamente quando...",
			correct:     "sua segunda derivada é não negativa em todo o intervalo",
			distractors: []string{"sua primeira derivada é não negativa", "ela é crescente", "sua segunda derivada muda de sinal uma vez"},
			reason:      "A curvatura para cima que a convexidade descreve é exatamente a segunda derivada não negativa.",
		},
		{
			q:           "A desigualdade de Jensen para uma função convexa f e pesos que somam um diz...",
			correct:     "o valor na média ponderada é no máximo a média ponderada dos valores",
			distractors: []string{"o valor na média ponderada é no mínimo a média ponderada dos valores", "a média ponderada dos valores é igual ao valor na média", "a função é crescente"},
			reason:      "A convexidade coloca o gráfico abaixo de suas cordas, o que é exatamente a desigualdade de Jensen.",
		},
		{
			q:           "Uma função convexa em um intervalo aberto...",
			correct:     "é contínua ali e fica abaixo de toda corda entre dois de seus pontos",
			distractors: []string{"deve ser diferenciável em todos os pontos", "deve ser limitada", "deve ser crescente"},
			reason:      "A convexidade força a continuidade no intervalo aberto, mas não a diferenciabilidade nem a monotonicidade; a condição da corda é a face geométrica da definição.",
		},
	}
	return calcPickMC(append(claims, computedThinClaims("calc.deriv.convex_jensen")...))
}

// ---------------------------------------------------------------------------
// Derivatives: marginal analysis (numeric)
// ---------------------------------------------------------------------------

type marginalAnalysisGen struct{}

func (g *marginalAnalysisGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := 1 + rand.Intn(3)
	b := 1 + rand.Intn(5)
	c := 1 + rand.Intn(9)
	x0 := 1 + rand.Intn(5)
	marginal := 2*a*x0 + b
	answer := strconv.Itoa(marginal)
	return generator.Problem{
		Question: fmt.Sprintf("O custo de uma empresa para produzir \\(x\\) unidades é \\(C(x) = %dx^{2} + %dx + %d\\). O custo marginal é \\(C'(x)\\). Qual é o custo marginal em \\(x = %d\\)? (insira um número)", a, b, c, x0),
		Answer:   answer,
		Explanation: fmt.Sprintf("Derivando, obtém-se \\(C'(x) = %dx + %d\\), então em \\(x = %d\\) o custo marginal é %d.",
			2*a, b, x0, marginal),
		Facts: map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "x0": strconv.Itoa(x0), "marginal": answer},
	}
}

// ---------------------------------------------------------------------------
// Derivatives: the epsilon-delta definition (multiple choice)
// ---------------------------------------------------------------------------

type epsilonDeltaDerivGen struct{}

func (g *epsilonDeltaDerivGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	claims := []calcMCClaim{
		{
			q:           "A afirmação de que \\(f'(a) = L\\) significa...",
			correct:     "para todo ε > 0 existe δ > 0 tal que 0 < |x−a| < δ faz o quociente de diferenças ficar a menos de ε de L",
			distractors: []string{"para todo ε > 0 existe δ > 0 com |f(x)−f(a)| < ε sempre que |x−a| < δ", "f é contínua em a", "as derivadas laterais existem"},
			reason:      "O limite que define a derivada é a condição épsilon-delta sobre o quociente de diferenças, não sobre os valores da função.",
		},
		{
			q:           "A diferenciabilidade de f em um ponto implica...",
			correct:     "continuidade ali",
			distractors: []string{"que a derivada é contínua ali", "que f é crescente perto do ponto", "que a segunda derivada existe ali"},
			reason:      "O quociente de diferenças tendendo a um limite finito força a variação de f a tender a zero, o que é a continuidade.",
		},
		{
			q:           "Como a definição da derivada usa um limite bilateral,...",
			correct:     "a derivada pode não existir em um bico mesmo que ambas as derivadas laterais existam",
			distractors: []string{"a derivada existe onde ambas as derivadas laterais existem", "a derivada é sempre linear", "a função deve ser convexa"},
			reason:      "O valor absoluto tem inclinações laterais -1 e 1 em 0; o limite bilateral percebe a discordância e não existe.",
		},
	}
	return calcPickMC(append(claims, computedThinClaims("calc.deriv.epsilon_delta_deriv")...))
}

// ---------------------------------------------------------------------------
// Series: operations on series (multiple choice)
// ---------------------------------------------------------------------------

type seriesOperationsGen struct{}

func (g *seriesOperationsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return seriesOperationsProblem()
}

// ---------------------------------------------------------------------------
// Series: the binomial series (numeric)
// ---------------------------------------------------------------------------

type binomialSeriesGen struct{}

func (g *binomialSeriesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	n := 4 + rand.Intn(5) // 4..8
	k := 1 + rand.Intn(n)
	coeff := calcBinom(n, k)
	answer := strconv.Itoa(coeff)
	return generator.Problem{
		Question:    fmt.Sprintf("Na expansão binomial de \\((1+x)^{%d}\\), qual é o coeficiente de \\(x^{%d}\\)? (insira um número)", n, k),
		Answer:      answer,
		Explanation: fmt.Sprintf("O coeficiente é o coeficiente binomial C(%d, %d) = %d.", n, k, coeff),
		Facts:       map[string]string{"n": strconv.Itoa(n), "k": strconv.Itoa(k), "coeff": answer},
	}
}

// ---------------------------------------------------------------------------
// Series: the Cauchy product (numeric)
// ---------------------------------------------------------------------------

type cauchyProductGen struct{}

func (g *cauchyProductGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	n := 2 + rand.Intn(7) // 2..8
	switch rand.Intn(3) {
	case 0:
		coeff := n + 1
		return generator.Problem{
			Question: fmt.Sprintf("Multiplique as duas séries geométricas \\(1+x+x^{2}+\\cdots\\) e \\(1+x+x^{2}+\\cdots\\) como um produto de Cauchy. Qual é o coeficiente de \\(x^{%d}\\) no produto? (insira um número)", n),
			Answer:   strconv.Itoa(coeff),
			Explanation: fmt.Sprintf("O coeficiente de \\(x^{%d}\\) é o número de pares de índices que somam esse valor, de 0+%d até %d+0, que é %d.",
				n, n, n, coeff),
			Facts: map[string]string{"n": strconv.Itoa(n), "shape": "unit", "coeff": strconv.Itoa(coeff)},
		}
	case 1:
		a := 2 + rand.Intn(3) // 2..4
		coeff := 0
		for k := 0; k <= n; k++ {
			coeff = coeff*a + 1
		}
		return generator.Problem{
			Question: fmt.Sprintf("Multiplique \\(1+x+x^{2}+\\cdots\\) e \\(1+%dx+%d^{2}x^{2}+\\cdots\\) como um produto de Cauchy. Qual é o coeficiente de \\(x^{%d}\\)? (insira um número)", a, a, n),
			Answer:   strconv.Itoa(coeff),
			Explanation: fmt.Sprintf("O coeficiente é \\(1+%d+%d^{2}+\\cdots+%d^{%d} = %d\\).",
				a, a, a, n, coeff),
			Facts: map[string]string{"n": strconv.Itoa(n), "shape": "geometric", "a": strconv.Itoa(a), "coeff": strconv.Itoa(coeff)},
		}
	default:
		coeff := n/2 + 1
		return generator.Problem{
			Question: fmt.Sprintf("Multiplique \\(1+x+x^{2}+\\cdots\\) e \\(1+x^{2}+x^{4}+\\cdots\\) como um produto de Cauchy. Qual é o coeficiente de \\(x^{%d}\\)? (insira um número)", n),
			Answer:   strconv.Itoa(coeff),
			Explanation: fmt.Sprintf("Apenas as potências pares da segunda série contribuem, então o coeficiente é o número de inteiros pares de 0 a %d, que é %d.",
				n, coeff),
			Facts: map[string]string{"n": strconv.Itoa(n), "shape": "even", "coeff": strconv.Itoa(coeff)},
		}
	}
}

// ---------------------------------------------------------------------------
// Series: the p-series (multiple choice)
// ---------------------------------------------------------------------------

type pSeriesGen struct{}

func (g *pSeriesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return pSeriesProblem()
}

// ---------------------------------------------------------------------------
// Series: Dirichlet's test (multiple choice)
// ---------------------------------------------------------------------------

type dirichletTestGen struct{}

func (g *dirichletTestGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return dirichletTestProblem()
}

// ---------------------------------------------------------------------------
// Series: the gamma function (numeric)
// ---------------------------------------------------------------------------

type gammaFunctionGen struct{}

func (g *gammaFunctionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	n := randRange(ctx.Difficulty, 3, 13)
	switch rand.Intn(3) {
	case 0:
		// The recurrence is the idea; the factorial is the computation.
		return generator.Problem{
			Question:    fmt.Sprintf("Use \\(\\Gamma(n+1)=n\\Gamma(n)\\). Qual é \\(\\Gamma(%d)/\\Gamma(%d)\\)?", n+1, n),
			Answer:      strconv.Itoa(n),
			Explanation: fmt.Sprintf("\\(\\Gamma(%d)=%d\\,\\Gamma(%d)\\), então a razão é %d.", n+1, n, n, n),
			Facts:       map[string]string{"n": strconv.Itoa(n), "shape": "ratio1"},
		}
	case 1:
		return generator.Problem{
			Question:    fmt.Sprintf("Use \\(\\Gamma(n+1)=n\\Gamma(n)\\) duas vezes. Quanto é \\(\\Gamma(%d)/\\Gamma(%d)\\)?", n+2, n),
			Answer:      strconv.Itoa(n * (n + 1)),
			Explanation: fmt.Sprintf("\\(\\Gamma(%d)=(%d)(%d)\\Gamma(%d)\\), então a razão é %d × %d = %d.", n+2, n+1, n, n, n+1, n, n*(n+1)),
			Facts:       map[string]string{"n": strconv.Itoa(n), "shape": "ratio2"},
		}
	}
	value := calcFact(n - 1)
	answer := strconv.Itoa(value)
	return generator.Problem{
		Question:    fmt.Sprintf("A função gama satisfaz \\(\\Gamma(n) = (n-1)!\\) para inteiros positivos. Quanto é \\(\\Gamma(%d)\\)?", n),
		Answer:      answer,
		Explanation: fmt.Sprintf("\\(\\Gamma(%d) = %d! = %d\\).", n, n-1, value),
		Facts:       map[string]string{"n": strconv.Itoa(n), "value": answer, "shape": "factorial"},
	}
}

// ---------------------------------------------------------------------------
// Integrals: the numerical error bound (numeric)
// ---------------------------------------------------------------------------

type numericalErrorGen struct{}

func (g *numericalErrorGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	m := 12 * (1 + rand.Intn(3)) // 12, 24, 36
	width := 1 + rand.Intn(3)    // 1..3
	n := 2 * (1 + rand.Intn(2))  // 2 or 4
	bound := float64(m*width*width*width) / (12 * float64(n*n))
	answer := calcDec(bound)
	return generator.Problem{
		Question:    fmt.Sprintf("A regra do trapézio em n subintervalos tem erro no máximo \\(M(b-a)^{3}/(12n^{2})\\), em que \\(M\\) limita \\(|f''|\\). Para \\(M = %d\\), \\(b-a = %d\\) e \\(n = %d\\), qual é esse limite? (insira um decimal)", m, width, n),
		Answer:      answer,
		Explanation: fmt.Sprintf("Substituindo, obtém-se \\(%d \\cdot %d^{3}/(12 \\cdot %d^{2}) = %s\\).", m, width, n, answer),
		Facts:       map[string]string{"m": strconv.Itoa(m), "width": strconv.Itoa(width), "n": strconv.Itoa(n), "bound": answer},
	}
}

// ---------------------------------------------------------------------------
// Integrals: the double integral in polar coordinates (numeric)
// ---------------------------------------------------------------------------

type doublePolarGen struct{}

func (g *doublePolarGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// The radius alone gave six situations, so the region now varies: a disk, an
	// annulus and a semicircle all have areas that are integer multiples of pi,
	// which keeps the answer typeable as a number.
	r := 2 + rand.Intn(5)
	shape := "disk"
	var multiple int
	switch rand.Intn(3) {
	case 1:
		shape = "annulus"
		multiple = r*r - 1
	case 2:
		shape = "semicircle"
		multiple = r * r
	default:
		multiple = r * r
	}
	answer := strconv.Itoa(multiple)
	var question, explanation string
	switch shape {
	case "annulus":
		question = fmt.Sprintf("Seja \\(D\\) a coroa circular \\(1 \\le r \\le %d\\) centrada na origem. A área de \\(D\\) é um múltiplo de \\(\\pi\\). Qual é esse múltiplo, ou seja, \\(\\iint_D dA\\) dividido por \\(\\pi\\)? (insira um número)", r)
		explanation = fmt.Sprintf("Em coordenadas polares o elemento de área é \\(r\\,dr\\,d\\theta\\), então a área é \\(\\int_0^{2\\pi}\\int_1^{%d} r\\,dr\\,d\\theta = \\pi \\cdot (%d - 1)\\), e o múltiplo é %d.", r, r*r, multiple)
	case "semicircle":
		if r%2 == 0 {
			answer = strconv.Itoa(multiple / 2)
		} else {
			answer = fmt.Sprintf("%d/2", multiple)
		}
		question = fmt.Sprintf("Seja \\(D\\) a metade superior do disco de raio %d centrado na origem, de modo que \\(0 \\le \\theta \\le \\pi\\). A área de \\(D\\) é um múltiplo de \\(\\pi\\). Qual é esse múltiplo? (insira um número ou fração)", r)
		explanation = fmt.Sprintf("O elemento de área é \\(r\\,dr\\,d\\theta\\), e o ângulo agora percorre meia volta, então a área é \\(\\pi \\cdot %d^2 / 2 = \\pi \\cdot %s\\), o que dá %s.", r, answer, answer)
	default:
		question = fmt.Sprintf("Seja \\(D\\) o disco de raio %d centrado na origem. A área de \\(D\\) é um múltiplo de \\(\\pi\\). Qual é esse múltiplo, ou seja, \\(\\iint_D dA\\) dividido por \\(\\pi\\)? (insira um número)", r)
		explanation = fmt.Sprintf("Em coordenadas polares o elemento de área é \\(r\\,dr\\,d\\theta\\), então a área é \\(\\int_0^{2\\pi}\\int_0^{%d} r\\,dr\\,d\\theta = \\pi \\cdot %d\\), e o múltiplo é %d.", r, r*r, multiple)
	}
	return generator.Problem{
		Question:    question,
		Answer:      answer,
		Explanation: explanation,
		Facts:       map[string]string{"r": strconv.Itoa(r), "shape": shape, "answer": answer},
	}
}

// ---------------------------------------------------------------------------
// Integrals: a scalar surface integral (numeric)
// ---------------------------------------------------------------------------

type surfaceScalarGen struct{}

func (g *surfaceScalarGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	r := 1 + rand.Intn(5)
	// Four shapes rather than one, because the radius alone gave five
	// situations: the question never changed, only the number in it.
	switch rand.Intn(4) {
	case 0:
		return generator.Problem{
			Question:    fmt.Sprintf("Seja \\(S\\) o hemisfério superior de raio %d centrado na origem, com \\(z \\ge 0\\). Calcule \\(\\iint_S z\\,dS\\) e divida por \\(\\pi\\). Qual é esse número? (insira um número)", r),
			Answer:      strconv.Itoa(r * r * r),
			Explanation: fmt.Sprintf("No hemisfério \\(z = %d\\cos\\varphi\\) e \\(dS = %d^{2}\\sin\\varphi\\,d\\varphi\\,d\\theta\\), então a integral é \\(2\\pi \\cdot %d^{3} \\cdot \\tfrac{1}{2} = \\pi \\cdot %d\\) e o múltiplo é %d.", r, r, r, r*r*r, r*r*r),
			Facts:       map[string]string{"shape": "hemisphere", "r": strconv.Itoa(r), "answer": strconv.Itoa(r * r * r)},
		}
	case 1:
		return generator.Problem{
			Question:    fmt.Sprintf("Uma esfera tem raio %d. Qual é a sua área de superfície dividida por \\(\\pi\\)? (insira um número)", r),
			Answer:      strconv.Itoa(4 * r * r),
			Explanation: fmt.Sprintf("A área de superfície de uma esfera é \\(4\\pi r^{2}\\), então com \\(r = %d\\) a área dividida por \\(\\pi\\) é \\(4 \\cdot %d = %d\\).", r, r*r, 4*r*r),
			Facts:       map[string]string{"shape": "sphere", "r": strconv.Itoa(r), "answer": strconv.Itoa(4 * r * r)},
		}
	case 2:
		return generator.Problem{
			Question:    fmt.Sprintf("Um disco tem raio %d. Qual é a sua área dividida por \\(\\pi\\)? (insira um número)", r),
			Answer:      strconv.Itoa(r * r),
			Explanation: fmt.Sprintf("A área de um disco é \\(\\pi r^{2}\\), então com \\(r = %d\\) a área dividida por \\(\\pi\\) é %d.", r, r*r),
			Facts:       map[string]string{"shape": "disk", "r": strconv.Itoa(r), "answer": strconv.Itoa(r * r)},
		}
	default:
		return generator.Problem{
			Question:    fmt.Sprintf("Um cilindro circular reto tem raio %d e altura %d. Qual é a sua área lateral dividida por \\(\\pi\\)? (insira um número)", r, r),
			Answer:      strconv.Itoa(2 * r * r),
			Explanation: fmt.Sprintf("A área lateral é \\(2\\pi r h\\), e com \\(r = h = %d\\) isso é \\(2\\pi \\cdot %d\\), então o múltiplo de \\(\\pi\\) é %d.", r, r*r, 2*r*r),
			Facts:       map[string]string{"shape": "cylinder", "r": strconv.Itoa(r), "answer": strconv.Itoa(2 * r * r)},
		}
	}
}

// ---------------------------------------------------------------------------
// Integrals: the beta function (numeric)
// ---------------------------------------------------------------------------

type betaFunctionGen struct{}

func (g *betaFunctionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	m := 2 + rand.Intn(4) // 2..5
	n := 2 + rand.Intn(4) // 2..5
	num := calcFact(m-1) * calcFact(n-1)
	den := calcFact(m + n - 1)
	answer := calcFraction(num, den)
	return generator.Problem{
		Question: fmt.Sprintf("A função beta é \\(B(m,n) = (m-1)!(n-1)!/(m+n-1)!\\). Quanto é \\(B(%d,%d)\\)? (insira uma fração ou um número inteiro)", m, n),
		Answer:   answer,
		Explanation: fmt.Sprintf("\\(B(%d,%d) = %d!\\cdot%d!/(%d-1)! = %d/%d = %s\\) na forma irredutível.",
			m, n, m-1, n-1, m+n, num, den, answer),
		Facts: map[string]string{"m": strconv.Itoa(m), "n": strconv.Itoa(n), "answer": answer},
	}
}

// ---------------------------------------------------------------------------
// Integrals: consumer surplus (numeric)
// ---------------------------------------------------------------------------

type consumerSurplusGen struct{}

func (g *consumerSurplusGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	qStar := 2 * (1 + rand.Intn(3)) // 2, 4, 6
	p := 1 + rand.Intn(4)
	a := qStar + p
	surplus := qStar * qStar / 2
	answer := strconv.Itoa(surplus)
	return generator.Problem{
		Question: fmt.Sprintf("A demanda é \\(D(q) = %d - q\\) e o preço de mercado é \\(p = %d\\), então a quantidade vendida é onde \\(D(q) = p\\). O excedente do consumidor é a área entre a curva de demanda e a reta de preço. Qual é? (insira um número)", a, p),
		Answer:   answer,
		Explanation: fmt.Sprintf("A quantidade é \\(q^{*} = %d\\), e o excedente do consumidor é \\(\\int_0^{%d}(%d-q)\\,dq - %d\\cdot%d = %d\\).",
			qStar, qStar, a, p, qStar, surplus),
		Facts: map[string]string{"a": strconv.Itoa(a), "p": strconv.Itoa(p), "qstar": strconv.Itoa(qStar), "surplus": answer},
	}
}

// ---------------------------------------------------------------------------
// Integrals: Fourier coefficients (numeric)
// ---------------------------------------------------------------------------

type fourierCoefficientsGen struct{}

func (g *fourierCoefficientsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	n := randRange(ctx.Difficulty, 1, 2+int(ctx.Difficulty*18)) // 1..20 at full difficulty
	sign := 1.0
	if n%2 == 0 {
		sign = -1.0
	}
	value := sign * 2.0 / float64(n)
	answer := calcDec(value)
	return generator.Problem{
		Question:    fmt.Sprintf("Para \\(f(x) = x\\) em \\([-\\pi,\\pi]\\), o coeficiente do seno é \\(b_n = 2(-1)^{n+1}/n\\). Quanto é \\(b_{%d}\\)? (insira um decimal)", n),
		Answer:      answer,
		Explanation: fmt.Sprintf("Com \\(n = %d\\), \\(b_{%d} = 2(-1)^{%d}/%d = %s\\) com seis casas decimais.", n, n, n+1, n, answer),
		Facts:       map[string]string{"n": strconv.Itoa(n), "b": answer},
	}
}

// ---------------------------------------------------------------------------
// Multivariable calculus: Lagrange multipliers with two constraints (multiple choice)
// ---------------------------------------------------------------------------

type lagrangeTwoGen struct{}

func (g *lagrangeTwoGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return calcPickMC([]calcMCClaim{
		{
			q:           "Para encontrar os extremos de \\(f\\) sujeitos às duas restrições \\(g = 0\\) e \\(h = 0\\), o método dos multiplicadores de Lagrange resolve...",
			correct:     "grad f = λ grad g + μ grad h junto com as duas equações de restrição",
			distractors: []string{"grad f = λ grad g junto com h = 0", "grad f = λ grad g × grad h", "grad f = 0 junto com as duas restrições"},
			reason:      "Em um extremo com restrições, o gradiente de f está no plano gerado pelos dois gradientes das restrições, com um multiplicador por restrição.",
		},
		{
			q:           "No sistema de Lagrange com duas restrições para três variáveis, o número de incógnitas é...",
			correct:     "cinco: as três coordenadas e os dois multiplicadores",
			distractors: []string{"três: apenas as coordenadas", "quatro: as coordenadas e um multiplicador", "seis: as coordenadas e três multiplicadores"},
			reason:      "Um multiplicador é introduzido por restrição, então três coordenadas mais dois multiplicadores correspondem às cinco equações.",
		},
		{
			q:           "Dizer que \\(\\nabla f\\) está no espaço gerado por \\(\\nabla g\\) e \\(\\nabla h\\) em um extremo com restrições significa que...",
			correct:     "f não pode ser aumentada por nenhum passo pequeno que mantenha ambas as restrições satisfeitas",
			distractors: []string{"f é constante ao longo do conjunto de restrições", "grad f = 0", "as restrições são linearmente dependentes"},
			reason:      "Se o gradiente tivesse uma componente fora desse espaço gerado, um pequeno passo admissível ao longo da interseção das restrições mudaria f, contradizendo o extremo.",
		},
		{
			q:           "Para duas restrições \\(g(x,y,z) = 0\\) e \\(h(x,y,z) = 0\\), a condição de regularidade exigida pelo método dos multiplicadores de Lagrange é que...",
			correct:     "grad g e grad h são linearmente independentes (grad g × grad h ≠ 0)",
			distractors: []string{"grad g e grad h são ortogonais", "grad g e grad h são paralelos", "grad g = 0 e grad h = 0"},
			reason:      "A independência linear dos gradientes das restrições garante que os espaços tangentes se intersectam transversalmente e definem uma curva suave 1D.",
		},
		{
			q:           "Geometricamente, ao otimizar \\(f(x,y,z)\\) sujeita a \\(g(x,y,z) = 0\\) e \\(h(x,y,z) = 0\\), o gradiente \\(\\nabla f\\) em um extremo deve ser...",
			correct:     "ortogonal à reta tangente da curva de interseção das duas superfícies de restrição",
			distractors: []string{"paralelo à reta tangente da curva de interseção", "ortogonal às duas superfícies simultaneamente", "igual ao vetor nulo"},
			reason:      "Qualquer derivada direcional ao longo da curva de interseção deve se anular, então grad f é normal à direção tangente da curva.",
		},
	})
}

// ---------------------------------------------------------------------------
// Multivariable calculus: the implicit function theorem (numeric)
// ---------------------------------------------------------------------------

type implicitFunctionGen struct{}

func (g *implicitFunctionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	x := 1 + 2*rand.Intn(3) // 1, 3, 5
	y := 2 + 2*rand.Intn(4) // 2, 4, 6, 8
	k := x*x + y*y
	slope := calcDec(-float64(x) / float64(y))
	return generator.Problem{
		Question: fmt.Sprintf("A equação \\(x^{2} + y^{2} = %d\\) define \\(y\\) como função de \\(x\\) perto do ponto \\((x,y) = (%d,%d)\\). O teorema da função implícita dá \\(dy/dx = -F_x/F_y\\). Qual é o valor de \\(dy/dx\\) nesse ponto? (insira um decimal)", k, x, y),
		Answer:   slope,
		Explanation: fmt.Sprintf("Com \\(F = x^{2}+y^{2}-%d\\), \\(F_x = 2x = %d\\) e \\(F_y = 2y = %d\\), então \\(dy/dx = -%d/%d = %s\\).",
			k, 2*x, 2*y, 2*x, 2*y, slope),
		Facts: map[string]string{"x": strconv.Itoa(x), "y": strconv.Itoa(y), "k": strconv.Itoa(k), "slope": slope},
	}
}

// ---------------------------------------------------------------------------
// Multivariable calculus: the inverse function theorem (numeric)
// ---------------------------------------------------------------------------

type inverseFunctionGen struct{}

func (g *inverseFunctionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	x := 1 + rand.Intn(5)
	y := 1 + rand.Intn(5)
	det := 4 * (x*x + y*y)
	answer := strconv.Itoa(det)
	return generator.Problem{
		Question:    fmt.Sprintf("A aplicação \\((u,v) = (x^{2}-y^{2},\\, 2xy)\\) tem determinante jacobiano \\(4(x^{2}+y^{2})\\). O teorema da função inversa diz que a aplicação é localmente invertível onde esse determinante é não nulo. Qual é o determinante em \\((x,y) = (%d,%d)\\)? (insira um número)", x, y),
		Answer:      answer,
		Explanation: fmt.Sprintf("\\(4(%d^{2}+%d^{2}) = %d\\), que é positivo, então a aplicação é localmente invertível nesse ponto.", x, y, det),
		Facts:       map[string]string{"x": strconv.Itoa(x), "y": strconv.Itoa(y), "det": answer},
	}
}

// ---------------------------------------------------------------------------
// Multivariable calculus: iterated limits (multiple choice)
// ---------------------------------------------------------------------------

type iteratedLimitsGen struct{}

func (g *iteratedLimitsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return iteratedLimitsProblem()
}

// ---------------------------------------------------------------------------
// Multivariable calculus: Euler's homogeneous function theorem (numeric)
// ---------------------------------------------------------------------------

type eulerHomogeneousGen struct{}

func (g *eulerHomogeneousGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	x := 1 + rand.Intn(6)
	y := 1 + rand.Intn(6)
	f := x*x*x + 3*x*y*y
	value := 3 * f
	answer := strconv.Itoa(value)
	return generator.Problem{
		Question:    fmt.Sprintf("A função \\(f(x,y) = x^{3} + 3xy^{2}\\) é homogênea de grau 3, então o teorema de Euler dá \\(x f_x + y f_y = 3f\\). Qual é o valor de \\(x f_x + y f_y\\) em \\((x,y) = (%d,%d)\\)? (insira um número)", x, y),
		Answer:      answer,
		Explanation: fmt.Sprintf("\\(f(%d,%d) = %d\\) e a soma é três vezes isso, %d.", x, y, f, value),
		Facts:       map[string]string{"x": strconv.Itoa(x), "y": strconv.Itoa(y), "f": strconv.Itoa(f), "value": answer},
	}
}

// ---------------------------------------------------------------------------
// Vector calculus: the scalar line integral (numeric)
// ---------------------------------------------------------------------------

type lineScalarGen struct{}

func (g *lineScalarGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// Primitive Pythagorean triples from m > n, scaled, so the segment length is a
	// whole number and the integral stays exact.
	m := randRange(ctx.Difficulty, 2, 4+int(ctx.Difficulty*4))
	n := randRange(ctx.Difficulty, 1, m-1)
	a := m*m - n*n
	b := 2 * m * n
	length := m*m + n*n
	k := randRange(ctx.Difficulty, 1, 4)
	a, b, length = k*a, k*b, k*length
	value := float64(a) * float64(length) / 2
	answer := calcDec(value)
	return generator.Problem{
		Question: fmt.Sprintf("Seja \\(C\\) o segmento de reta de \\((0,0)\\) até \\((%d,%d)\\). Calcule a integral de linha escalar \\(\\int_C x\\,ds\\). (insira um decimal)", a, b),
		Answer:   answer,
		Explanation: fmt.Sprintf("O segmento tem comprimento %d, e x tem média %s ao longo dele, então a integral é %d vezes %s = %s.",
			length, decimal(float64(a)/2, 2), length, decimal(float64(a)/2, 2), answer),
		Facts: map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "length": strconv.Itoa(length), "answer": answer},
	}
}

// ---------------------------------------------------------------------------
// Vector calculus: the parametric surface area (numeric)
// ---------------------------------------------------------------------------

type parametricSurfaceGen struct{}

func (g *parametricSurfaceGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type leg struct{ q, r, length int }
	legs := []leg{{3, 4, 5}, {6, 8, 10}, {5, 12, 13}}
	l := legs[rand.Intn(len(legs))]
	p := 1 + rand.Intn(4)
	area := p * l.length
	answer := strconv.Itoa(area)
	return generator.Problem{
		Question: fmt.Sprintf("Uma superfície é parametrizada por \\(\\mathbf{r}(u,v) = u\\,(%d,0,0) + v\\,(0,%d,%d)\\) sobre o quadrado unitário. Sua área é \\(|\\mathbf{r}_u \\times \\mathbf{r}_v|\\). Qual é a área? (insira um número)", p, l.q, l.r),
		Answer:   answer,
		Explanation: fmt.Sprintf("O produto vetorial de \\((%d,0,0)\\) e \\((0,%d,%d)\\) tem comprimento \\(%d\\sqrt{%d^{2}+%d^{2}} = %d \\cdot %d = %d\\).",
			p, l.q, l.r, p, l.q, l.r, p, l.length, area),
		Facts: map[string]string{"p": strconv.Itoa(p), "q": strconv.Itoa(l.q), "r": strconv.Itoa(l.r), "area": answer},
	}
}

// ---------------------------------------------------------------------------
// Vector calculus: a general flux integral (numeric)
// ---------------------------------------------------------------------------

type fluxGeneralGen struct{}

func (g *fluxGeneralGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	s := 1 + rand.Intn(3)
	t := 1 + rand.Intn(4)
	fz := 1 + rand.Intn(5)
	flux := fz * s * t
	answer := strconv.Itoa(flux)
	return generator.Problem{
		Question: fmt.Sprintf("O campo constante \\(\\mathbf{F} = (2,3,%d)\\) atravessa o retângulo \\(0 \\le x \\le %d\\), \\(0 \\le y \\le %d\\) no plano \\(z = 0\\), orientado para cima. Qual é o fluxo \\(\\iint \\mathbf{F}\\cdot\\mathbf{n}\\,dS\\)? (insira um número)", fz, s, t),
		Answer:   answer,
		Explanation: fmt.Sprintf("A normal para cima é \\((0,0,1)\\), então apenas a componente z contribui, e ela é igual a %d vezes a área \\(%d \\cdot %d = %d\\), resultando em %d.",
			fz, s, t, s*t, flux),
		Facts: map[string]string{"s": strconv.Itoa(s), "t": strconv.Itoa(t), "fz": strconv.Itoa(fz), "flux": answer},
	}
}

// ---------------------------------------------------------------------------
// Vector calculus: the vector identities (multiple choice)
// ---------------------------------------------------------------------------

type vectorIdentitiesGen struct{}

func (g *vectorIdentitiesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return vectorIdentitiesProblem()
}
