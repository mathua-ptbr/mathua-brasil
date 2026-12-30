package odes

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
)

func Register(reg *generator.Registry) {
	reg.Register("ode.basics.concept", &conceptGen{})
	reg.Register("ode.first_order.separable", &separableGen{})
	reg.Register("ode.first_order.linear", &linearFirstGen{})
	reg.Register("ode.first_order.exact", &exactGen{})
	reg.Register("ode.second_order.homogeneous", &homogeneousGen{})
	reg.Register("ode.second_order.nonhomogeneous", &nonhomogeneousGen{})
	reg.Register("ode.transforms.laplace", &laplaceGen{})
	reg.Register("ode.adv.systems", &systemsGen{})
	reg.Register("ode.second_order.variation_params", &variationParamsGen{})
	reg.Register("ode.transforms.convolution", &convolutionGen{})
	reg.Register("ode.systems.linear_phase", &linearPhaseGen{})
	reg.Register("ode.numerical.euler", &eulerGen{})
	reg.Register("ode.numerical.rk4", &rk4Gen{})
	reg.Register("ode.stability", &stabilityGen{})
	reg.Register("ode.pde.characteristics", &characteristicsGen{})
	reg.Register("ode.transforms.fourier", &fourierGen{})
	reg.Register("ode.nonlinear.bifurcation", &bifurcationGen{})
	reg.Register("ode.pde.wave", &waveGen{})
	reg.Register("ode.pde.heat", &heatGen{})
	reg.Register("ode.green.function", &greenFunctionGen{})
	reg.Register("ode.sturm_liouville", &sturmLiouvilleGen{})
	reg.Register("ode.boundary_value", &boundaryValueGen{})
	reg.Register("ode.nonlinear.lyapunov", &lyapunovGen{})
	reg.Register("ode.pde.laplace_eq", &laplaceEqGen{})
	reg.Register("ode.integral.volterra", &volterraGen{})
	reg.Register("ode.basics.slope_field", &slopeFieldGen{})
	reg.Register("ode.first_order.logistic", &logisticGen{})
	reg.Register("ode.basics.existence_uniqueness", &existenceUniquenessGen{})
	reg.Register("ode.second_order.forced", &forcedOscillationGen{})
	registerNumeric(reg)
	registerBatch(reg)
	registerWave4(reg)
	registerWave15(reg)
	registerWave21(reg)
}

type conceptGen struct{}

func (g *conceptGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := rand.Intn(5)
	switch mode {
	case 0:
		// Order of differential equation y^(n) + a y' + b y = 0
		n := smallInt(1, 5+int(ctx.Difficulty*3))
		a := smallInt(2, 6)
		b := smallInt(1, 9)
		derivStr := "y'"
		switch n {
		case 1:
			derivStr = "y'"
		case 2:
			derivStr = "y''"
		case 3:
			derivStr = "y'''"
		default:
			derivStr = fmt.Sprintf("y^{(%d)}", n)
		}
		return generator.Problem{
			Question: fmt.Sprintf("Qual é a ordem da equação diferencial \\(%s + %dy' + %dy = 0\\)?", derivStr, a, b),
			Answer:   fmt.Sprintf("%d", n),
			Explanation: fmt.Sprintf(
				"A ordem de uma equação diferencial é a ordem da derivada mais alta que aparece na equação. Aqui a derivada mais alta é \\(%s\\), então a ordem é %d.",
				derivStr, n,
			),
		}

	case 1:
		// Degree (exponent of highest derivative)
		n := smallInt(1, 3)
		deg := smallInt(2, 5)
		a := smallInt(2, 6)
		derivStr := "y'"
		if n == 2 {
			derivStr = "y''"
		} else if n == 3 {
			derivStr = "y'''"
		}
		return generator.Problem{
			Question: fmt.Sprintf("Qual é o grau (a potência da derivada de ordem mais alta) da equação diferencial \\((%s)^{%d} + %dy = 0\\)?", derivStr, deg, a),
			Answer:   fmt.Sprintf("%d", deg),
			Explanation: fmt.Sprintf(
				"O grau de uma equação diferencial é o expoente da derivada de ordem mais alta quando escrita na forma polinomial. A derivada de ordem mais alta é \\(%s\\) elevada à potência %d, o que dá grau %d.",
				derivStr, deg, deg,
			),
		}

	case 2:
		// Number of essential arbitrary constants in n-th order ODE general solution
		n := smallInt(1, 6+int(ctx.Difficulty*3))
		return generator.Problem{
			Question: fmt.Sprintf("Quantas constantes arbitrárias essenciais aparecem na solução geral de uma equação diferencial ordinária linear de ordem %d?", n),
			Answer:   fmt.Sprintf("%d", n),
			Explanation: fmt.Sprintf(
				"Uma equação diferencial ordinária de ordem %d exige %d integrações sucessivas para ser resolvida, introduzindo exatamente %d constantes arbitrárias essenciais em sua solução geral.",
				n, n, n,
			),
		}

	case 3:
		// Order in Leibniz notation d^k y / dx^k
		k := smallInt(2, 6)
		c := smallInt(2, 8)
		return generator.Problem{
			Question: fmt.Sprintf("Qual é a ordem da equação diferencial \\(\\frac{d^{%d}y}{dx^{%d}} + %dy = 0\\)?", k, k, c),
			Answer:   fmt.Sprintf("%d", k),
			Explanation: fmt.Sprintf(
				"Na notação de Leibniz, \\(\\frac{d^{%d}y}{dx^{%d}}\\) denota a %d-ésima derivada de \\(y\\) em relação a \\(x\\). Portanto, a equação tem ordem %d.",
				k, k, k, k,
			),
		}

	default:
		// State-space system dimension
		n := smallInt(2, 6)
		a := smallInt(2, 7)
		return generator.Problem{
			Question: fmt.Sprintf("Converter a equação diferencial escalar de ordem %d \\(y^{(%d)} + %dy = 0\\) em um sistema equivalente de equações diferenciais de primeira ordem produz um vetor de estado de qual dimensão?", n, n, a),
			Answer:   fmt.Sprintf("%d", n),
			Explanation: fmt.Sprintf(
				"Definir as variáveis de estado \\(x_1 = y, x_2 = y', \\dots, x_%d = y^{(%d)}\\) converte a EDO escalar de ordem %d em um sistema de primeira ordem com um vetor de estado de dimensão %d.",
				n, n-1, n, n,
			),
		}
	}
}

type separableGen struct{}

func (g *separableGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := rand.Intn(5)
	switch mode {
	case 0:
		// y dy/dx = a x with y(0) = y0, evaluate [y(x1)]^2
		a := smallInt(1, 4)
		y0 := smallInt(1, 5)
		x1 := smallInt(1, 4)
		val := a*x1*x1 + y0*y0
		return generator.Problem{
			Question: fmt.Sprintf("Resolva o problema de valor inicial separável \\(y \\frac{dy}{dx} = %d x\\) com \\(y(0) = %d\\) (para \\(y > 0\\)). Qual é o valor de \\([y(%d)]^2\\)?", a, y0, x1),
			Answer:   fmt.Sprintf("%d", val),
			Explanation: fmt.Sprintf(
				"Separar as variáveis dá \\(y dy = %d x dx\\). Integrar ambos os lados resulta em \\(\\frac{y^2}{2} = \\frac{%d x^2}{2} + C\\), logo \\(y^2 = %d x^2 + 2C\\). Usando a condição inicial \\(y(0) = %d\\), obtém-se \\(2C = (%d)^2 = %d\\). Assim, \\(y(x)^2 = %d x^2 + %d\\). Avaliando em \\(x = %d\\), obtém-se %d.",
				a, a, a, y0, y0, y0*y0, a, y0*y0, x1, val,
			),
		}

	case 1:
		// dy/dx = (2 alpha x + b) y with y(0) = y0 -> y(x) = A exp(alpha x^2 + b x)
		alpha := smallInt(1, 3)
		b := smallInt(1, 4)
		y0 := smallInt(1, 6)
		coeff := 2 * alpha
		return generator.Problem{
			Question: fmt.Sprintf("O problema de valor inicial separável \\(\\frac{dy}{dx} = (%d x + %d) y\\) com \\(y(0) = %d\\) tem solução da forma \\(y(x) = A \\exp(%d x^2 + %d x)\\). Qual é o valor do coeficiente \\(A\\)?", coeff, b, y0, alpha, b),
			Answer:   fmt.Sprintf("%d", y0),
			Explanation: fmt.Sprintf(
				"Separar as variáveis resulta em \\(\\frac{dy}{y} = (%d x + %d) dx\\). Integrar dá \\(\\ln|y| = %d x^2 + %d x + C\\), logo \\(y(x) = A \\exp(%d x^2 + %d x)\\), em que \\(A = e^C\\). Aplicar a condição inicial \\(y(0) = %d\\) dá %d.",
				coeff, b, alpha, b, alpha, b, y0, y0,
			),
		}

	case 2:
		// dy/dx = 3 alpha x^2 + 2 beta x + c with y(0) = y0, evaluate y(x1)
		alpha := smallInt(1, 3)
		beta := smallInt(1, 3)
		c := smallInt(1, 5)
		y0 := smallInt(1, 5)
		x1 := smallInt(1, 3)
		aCoeff := 3 * alpha
		bCoeff := 2 * beta
		val := alpha*x1*x1*x1 + beta*x1*x1 + c*x1 + y0
		return generator.Problem{
			Question: fmt.Sprintf("Resolva o problema de valor inicial separável \\(\\frac{dy}{dx} = %d x^2 + %d x + %d\\) com \\(y(0) = %d\\). Qual é o valor de \\(y(%d)\\)?", aCoeff, bCoeff, c, y0, x1),
			Answer:   fmt.Sprintf("%d", val),
			Explanation: fmt.Sprintf(
				"Separar as variáveis dá \\(dy = (%d x^2 + %d x + %d) dx\\). Integrar ambos os lados resulta em \\(y(x) = %d x^3 + %d x^2 + %d x + C\\). Aplicar \\(y(0) = %d\\) dá \\(C = %d\\). Avaliar em \\(x = %d\\) dá %d.",
				aCoeff, bCoeff, c, alpha, beta, c, y0, y0, x1, val,
			),
		}

	case 3:
		// Autonomous separable logistic/quadratic: dy/dx = a y - b y^2 = 0 non-zero equilibrium
		b := smallInt(2, 5)
		k := smallInt(2, 6+int(ctx.Difficulty*2))
		a := b * k
		return generator.Problem{
			Question: fmt.Sprintf("Para a equação diferencial autônoma separável \\(\\frac{dy}{dx} = %d y - %d y^2\\), qual é a solução de equilíbrio não nula \\(y\\)?", a, b),
			Answer:   fmt.Sprintf("%d", k),
			Explanation: fmt.Sprintf(
				"As soluções de equilíbrio ocorrem onde a derivada se anula: \\(\\frac{dy}{dx} = y(%d - %d y) = 0\\). Igualar o fator não nulo a zero resulta em \\(%d - %d y = 0\\), logo \\(y = \\frac{%d}{%d} = %d\\).",
				a, b, a, b, a, b, k,
			),
		}

	default:
		// y^2 dy/dx = a with y(0) = y0, evaluate [y(x1)]^3
		a := smallInt(1, 4)
		y0 := smallInt(1, 4)
		x1 := smallInt(1, 3)
		val := 3*a*x1 + y0*y0*y0
		return generator.Problem{
			Question: fmt.Sprintf("Resolva a equação diferencial separável \\(y^2 \\frac{dy}{dx} = %d\\) sujeita à condição inicial \\(y(0) = %d\\). Qual é o valor de \\([y(%d)]^3\\)?", a, y0, x1),
			Answer:   fmt.Sprintf("%d", val),
			Explanation: fmt.Sprintf(
				"Separar as variáveis dá \\(y^2 dy = %d dx\\). Integrar ambos os lados dá \\(\\frac{y^3}{3} = %d x + C\\), logo \\(y^3 = %d x + 3C\\). Com \\(y(0) = %d\\), encontramos \\(3C = (%d)^3 = %d\\), resultando em \\(y(x)^3 = %d x + %d\\). Avaliar em \\(x = %d\\) dá %d.",
				a, a, 3*a, y0, y0, y0*y0*y0, 3*a, y0*y0*y0, x1, val,
			),
		}
	}
}

type linearFirstGen struct{}

func (g *linearFirstGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	for {
		mode := rand.Intn(5)
		switch mode {
		case 0:
			// Integrating factor evaluation at x0: y' + (a/x) y = Q(x)
			a := smallInt(2, 4)
			x0 := smallInt(2, 4)
			// I(x) = exp(int a/x dx) = x^a
			val := 1
			for i := 0; i < a; i++ {
				val *= x0
			}
			ansStr := fmt.Sprintf("%d", val)
			q := fmt.Sprintf("Para a equação diferencial linear de primeira ordem \\(y' + \\frac{%d}{x}y = x^2\\) (com \\(x > 0\\)), qual é o valor do fator integrante \\(I(x) = \\exp\\left(\\int P(x)dx\\right)\\) avaliado em \\(x = %d\\)?", a, x0)
			if strings.Contains(q, ansStr) {
				continue
			}
			return generator.Problem{
				Question: q,
				Answer:   ansStr,
				Explanation: fmt.Sprintf(
					"O coeficiente é \\(P(x) = \\frac{%d}{x}\\). O fator integrante é \\(I(x) = \\exp\\left(\\int \\frac{%d}{x} dx\\right) = \\exp(%d \\ln x) = x^{%d}\\). Avaliar em \\(x = %d\\) dá %d.",
					a, a, a, a, x0, val,
				),
			}

		case 1:
			// IVP integration constant C in y' + a y = b with y(0) = y0
			a := smallInt(2, 5)
			k := smallInt(2, 4)
			b := a * k
			y0 := smallInt(1, 8)
			constC := y0 - k
			if constC == 0 {
				continue
			}
			ansStr := fmt.Sprintf("%d", constC)
			q := fmt.Sprintf("Para o problema de valor inicial linear de primeira ordem \\(y' + %d y = %d\\) com \\(y(0) = %d\\), qual é o valor da constante de integração \\(C\\) na solução geral \\(y(x) = y_p + C e^{-%d x}\\)?", a, b, y0, a)
			if strings.Contains(q, ansStr) || strings.Contains(q, strings.TrimPrefix(ansStr, "-")) {
				continue
			}
			return generator.Problem{
				Question: q,
				Answer:   ansStr,
				Explanation: fmt.Sprintf(
					"A equação diferencial tem solução particular \\(y_p = \\frac{%d}{%d} = %d\\) e solução homogênea \\(y_h = C e^{-%d x}\\). Fazer \\(x = 0\\) dá \\(y(0) = %d + C = %d\\), logo \\(C = %d - %d = %d\\).",
					b, a, k, a, k, y0, y0, k, constC,
				),
			}

		case 2:
			// Long-term equilibrium limit lim_{x -> inf} y(x) for y' + a y = b (a > 0)
			a := smallInt(2, 6)
			k := smallInt(1, 8+int(ctx.Difficulty*3))
			b := a * k
			ansStr := fmt.Sprintf("%d", k)
			q := fmt.Sprintf("Para a equação diferencial linear de primeira ordem estável \\(y' + %d y = %d\\), qual é o limite de equilíbrio de longo prazo \\(\\lim_{x \\to \\infty} y(x)\\)?", a, b)
			if strings.Contains(q, ansStr) {
				continue
			}
			return generator.Problem{
				Question: q,
				Answer:   ansStr,
				Explanation: fmt.Sprintf(
					"A solução geral é \\(y(x) = %d + C e^{-%d x}\\). Como o coeficiente de amortecimento %d é positivo, o termo exponencial transiente \\(C e^{-%d x} \\to 0\\) quando \\(x \\to \\infty\\). Assim, o limite de equilíbrio estacionário é %d.",
					k, a, a, a, k,
				),
			}

		case 3:
			// Homogeneous solution evaluation: x y' - k y = 0 with y(1) = y0, evaluate at x1
			k := smallInt(1, 3)
			y0 := smallInt(1, 4)
			x1 := smallInt(2, 3)
			xPow := 1
			for i := 0; i < k; i++ {
				xPow *= x1
			}
			val := y0 * xPow
			ansStr := fmt.Sprintf("%d", val)
			q := fmt.Sprintf("Resolva o problema de valor inicial \\(x y' - %d y = 0\\) com \\(y(1) = %d\\) para \\(x > 0\\). Qual é o valor de \\(y(%d)\\)?", k, y0, x1)
			if strings.Contains(q, ansStr) {
				continue
			}
			return generator.Problem{
				Question: q,
				Answer:   ansStr,
				Explanation: fmt.Sprintf(
					"Separar as variáveis resulta em \\(\\frac{dy}{y} = \\frac{%d}{x} dx\\), dando \\(\\ln|y| = %d \\ln x + C\\) e solução geral \\(y(x) = C x^{%d}\\). Aplicar a condição inicial \\(y(1) = %d\\) resulta em \\(C(1)^{%d} = %d\\), logo \\(y(x) = %d x^{%d}\\). Avaliar em \\(x = %d\\) dá %d.",
					k, k, k, y0, k, y0, y0, k, x1, val,
				),
			}

		default:
			// Particular solution polynomial constant coefficient B in y' + a y = b x + c
			a := smallInt(2, 4)
			k := smallInt(1, 4)
			b := a * k
			m := smallInt(1, 5)
			c := k + a*m
			ansStr := fmt.Sprintf("%d", m)
			q := fmt.Sprintf("A equação diferencial \\(y' + %d y = %d x + %d\\) possui uma solução particular linear da forma \\(y_p(x) = A x + B\\). Qual é o valor do coeficiente constante \\(B\\)?", a, b, c)
			if strings.Contains(q, ansStr) {
				continue
			}
			return generator.Problem{
				Question: q,
				Answer:   ansStr,
				Explanation: fmt.Sprintf(
					"Substituir \\(y_p = A x + B\\) na equação diferencial dá \\(A + %d(A x + B) = %d A x + (A + %d B) = %d x + %d\\). Igualar os coeficientes de \\(x\\) resulta em \\(%d A = %d\\), logo \\(A = %d\\). Igualar os termos constantes dá \\(%d + %d B = %d\\), logo \\(%d B = %d\\), o que resulta em \\(B = %d\\).",
					a, a, a, b, c, a, b, k, k, a, c, a, c-k, m,
				),
			}
		}
	}
}

type exactGen struct{}

func (g *exactGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	for {
		mode := rand.Intn(5)
		switch mode {
		case 0:
			// Exactness condition: partial M / partial y = partial N / partial x
			// M = (k x^2 y + b x) dx, N = (c x^3 + d y) dy
			// dM/dy = k x^2, dN/dx = 3 c x^2 => k = 3 c
			c := smallInt(2, 6+int(ctx.Difficulty*2))
			b := smallInt(1, 8)
			d := smallInt(1, 8)
			kVal := 3 * c
			ansStr := fmt.Sprintf("%d", kVal)
			q := fmt.Sprintf("Qual valor da constante \\(k\\) torna a equação diferencial \\((k x^2 y + %d x) dx + (%d x^3 + %d y) dy = 0\\) exata?", b, c, d)
			if strings.Contains(q, ansStr) {
				continue
			}
			return generator.Problem{
				Question: q,
				Answer:   ansStr,
				Explanation: fmt.Sprintf(
					"Uma equação diferencial de primeira ordem \\(M dx + N dy = 0\\) é exata quando \\(\\frac{\\partial M}{\\partial y} = \\frac{\\partial N}{\\partial x}\\). Aqui \\(\\frac{\\partial M}{\\partial y} = k x^2\\) e \\(\\frac{\\partial N}{\\partial x} = 3(%d) x^2 = %d x^2\\). Igualar as derivadas parciais dá \\(k = %d\\).",
					c, kVal, kVal,
				),
			}

		case 1:
			// Partial derivative evaluation dM/dy at (x0, y0)
			a := smallInt(2, 5)
			b := smallInt(2, 6)
			x0 := smallInt(1, 3)
			y0 := smallInt(1, 3)
			val := 2 * a * x0 * y0
			ansStr := fmt.Sprintf("%d", val)
			q := fmt.Sprintf("Para a equação diferencial \\(M dx + N dy = 0\\) com \\(M(x, y) = %d x y^2 + %d x^2\\), qual é o valor da derivada parcial \\(\\frac{\\partial M}{\\partial y}\\) avaliada no ponto \\((%d, %d)\\)?", a, b, x0, y0)
			if strings.Contains(q, ansStr) {
				continue
			}
			return generator.Problem{
				Question: q,
				Answer:   ansStr,
				Explanation: fmt.Sprintf(
					"Derivar \\(M(x, y) = %d x y^2 + %d x^2\\) em relação a \\(y\\) trata \\(x\\) como constante, dando \\(\\frac{\\partial M}{\\partial y} = 2(%d) x y = %d x y\\). Avaliar em \\((%d, %d)\\) dá \\(%d(%d)(%d) = %d\\).",
					a, b, a, 2*a, x0, y0, 2*a, x0, y0, val,
				),
			}

		case 2:
			// Potential function evaluation Psi(x0, y0) with Psi(0, 0) = 0
			a := smallInt(1, 4)
			b := smallInt(1, 4)
			c := smallInt(1, 4)
			x0 := smallInt(1, 3)
			y0 := smallInt(1, 3)
			val := a*x0*x0*y0 + b*x0*x0 + c*y0*y0
			ansStr := fmt.Sprintf("%d", val)
			q := fmt.Sprintf("A equação diferencial exata \\((%d x y + %d x) dx + (%d x^2 + %d y) dy = 0\\) possui uma função potencial \\(\\Psi(x, y)\\) tal que \\(d\\Psi = M dx + N dy\\) e \\(\\Psi(0, 0) = 0\\). Calcule \\(\\Psi(%d, %d)\\).", 2*a, 2*b, a, 2*c, x0, y0)
			if strings.Contains(q, ansStr) {
				continue
			}
			return generator.Problem{
				Question: q,
				Answer:   ansStr,
				Explanation: fmt.Sprintf(
					"Integrar \\(M(x, y)\\) em relação a \\(x\\) resulta em \\(\\Psi(x, y) = %d x^2 y + %d x^2 + g(y)\\). Derivar em relação a \\(y\\) dá \\(\\frac{\\partial \\Psi}{\\partial y} = %d x^2 + g'(y) = %d x^2 + %d y\\), ou seja, \\(g'(y) = %d y\\) e \\(g(y) = %d y^2\\). Com \\(\\Psi(0,0)=0\\), a função potencial é \\(\\Psi(x, y) = %d x^2 y + %d x^2 + %d y^2\\). Avaliar em \\((%d, %d)\\) dá %d.",
					a, b, a, a, 2*c, 2*c, c, a, b, c, x0, y0, val,
				),
			}

		case 3:
			// Integrating factor exponent p for mu(x) = x^p
			p := smallInt(2, 5+int(ctx.Difficulty*2))
			coeff := p + 1
			ansStr := fmt.Sprintf("%d", p)
			q := fmt.Sprintf("A equação diferencial \\((%d y) dx + x dy = 0\\) não é exata, mas multiplicá-la por um fator integrante da forma \\(\\mu(x) = x^p\\) a transforma em uma equação exata. Qual é o valor do expoente \\(p\\)?", coeff)
			if strings.Contains(q, ansStr) {
				continue
			}
			return generator.Problem{
				Question: q,
				Answer:   ansStr,
				Explanation: fmt.Sprintf(
					"Calcular \\(\\frac{1}{N}\\left(\\frac{\\partial M}{\\partial y} - \\frac{\\partial N}{\\partial x}\\right) = \\frac{%d - 1}{x} = \\frac{%d}{x}\\). O fator integrante é \\(\\mu(x) = \\exp\\left(\\int \\frac{%d}{x} dx\\right) = x^{%d}\\), dando expoente \\(p = %d\\).",
					coeff, p, p, p, p,
				),
			}

		default:
			// First integral IVP constant C
			a := smallInt(1, 3)
			b := smallInt(1, 3)
			c := smallInt(1, 3)
			x0 := smallInt(1, 3)
			y0 := smallInt(1, 3)
			constC := a*x0*x0 + b*x0*y0 + c*y0*y0
			ansStr := fmt.Sprintf("%d", constC)
			q := fmt.Sprintf("A equação diferencial exata \\((%d x + %d y) dx + (%d x + %d y) dy = 0\\) tem primeira integral \\(%d x^2 + %d x y + %d y^2 = C\\). Dada a condição inicial \\(y(%d) = %d\\), qual é o valor da constante \\(C\\)?", 2*a, b, b, 2*c, a, b, c, x0, y0)
			if strings.Contains(q, ansStr) {
				continue
			}
			return generator.Problem{
				Question: q,
				Answer:   ansStr,
				Explanation: fmt.Sprintf(
					"Substituir a condição inicial \\(x = %d\\) e \\(y = %d\\) na primeira integral resulta em \\(C = %d(%d)^2 + %d(%d)(%d) + %d(%d)^2 = %d + %d + %d = %d\\).",
					x0, y0, a, x0, b, x0, y0, c, y0, a*x0*x0, b*x0*y0, c*y0*y0, constC,
				),
			}
		}
	}
}

type homogeneousGen struct{}

func (g *homogeneousGen) AnswerFormat() generator.AnswerFormat {
	return generator.AnswerFormat{
		Hint:      "Selecione a opção ou insira a resposta",
		InputMode: "text",
	}
}

func (g *homogeneousGen) Grade(expected, userAnswer string) grader.Result {
	normExp := strings.TrimSpace(expected)
	normUser := strings.TrimSpace(userAnswer)
	if normExp == normUser {
		return grader.Result{Correct: true, Score: 1}
	}
	r := grader.NewRouter()
	if strings.Contains(expected, "\\(y(x)") {
		return r.Grade(grader.GradingMultipleChoice, expected, userAnswer)
	}
	return r.Grade(grader.GradingNumeric, expected, userAnswer)
}

func (g *homogeneousGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	for {
		mode := rand.Intn(5)
		switch mode {
		case 0:
			// Characteristic equation roots for y'' - (r1+r2) y' + r1*r2 y = 0
			r1 := smallInt(1, 5)
			r2 := r1 + smallInt(1, 5)
			sumR := r1 + r2
			prodR := r1 * r2
			ansStr := fmt.Sprintf("%d", r2)
			q := fmt.Sprintf("Qual é a maior raiz característica \\(r\\) da equação diferencial \\(y'' - %d y' + %d y = 0\\)?", sumR, prodR)
			if strings.Contains(q, ansStr) {
				continue
			}
			ex := fmt.Sprintf(
				"A equação característica é \\(r^2 - %d r + %d = (r - %d)(r - %d) = 0\\). As raízes são \\(r = %d\\) e \\(r = %d\\), logo a maior raiz é %d.",
				sumR, prodR, r1, r2, r1, r2, r2,
			)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"r1":     strconv.Itoa(r1),
					"r2":     strconv.Itoa(r2),
					"answer": ansStr,
				},
			}

		case 1:
			// Repeated root general solution y(x) = (c1 + c2 x) e^{r0 x}
			r0 := smallInt(1, 5)
			bCoeff := 2 * r0
			cSq := r0 * r0

			correct := fmt.Sprintf(`\(y(x) = (c_1 + c_2 x) e^{%d x}\)`, r0)
			dist1 := fmt.Sprintf(`\(y(x) = c_1 e^{%d x} + c_2 e^{-%d x}\)`, r0, r0)
			dist2 := fmt.Sprintf(`\(y(x) = c_1 \cos(%d x) + c_2 \sin(%d x)\)`, r0, r0)
			dist3 := fmt.Sprintf(`\(y(x) = c_1 e^{%d x} + c_2 x^2 e^{%d x}\)`, r0, r0)

			choices := []string{correct, dist1, dist2, dist3}
			rand.Shuffle(len(choices), func(i, j int) { choices[i], choices[j] = choices[j], choices[i] })

			q := fmt.Sprintf("Qual expressão é a solução geral da equação diferencial \\(y'' - %d y' + %d y = 0\\)?\n\nA) %s\n\nB) %s\n\nC) %s\n\nD) %s",
				bCoeff, cSq, choices[0], choices[1], choices[2], choices[3])

			ex := fmt.Sprintf(
				"A equação característica é \\(r^2 - %d r + %d = (r - %d)^2 = 0\\), dando raiz repetida \\(r = %d\\). Para uma raiz real repetida, as soluções linearmente independentes são \\(e^{%d x}\\) e \\(x e^{%d x}\\), resultando na solução geral %s.",
				bCoeff, cSq, r0, r0, r0, r0, correct,
			)
			return generator.Problem{
				Question:    q,
				Answer:      correct,
				Explanation: ex,
				Facts: map[string]string{
					"r0":     strconv.Itoa(r0),
					"answer": correct,
				},
			}

		case 2:
			// Underdamped complex conjugate angular frequency beta for y'' + 2 alpha y' + (alpha^2 + beta^2) y = 0
			alpha := smallInt(1, 4)
			beta := smallInt(2, 7)
			bCoeff := 2 * alpha
			cVal := alpha*alpha + beta*beta
			discNeg := 4 * beta * beta
			ansStr := fmt.Sprintf("%d", beta)
			q := fmt.Sprintf("A equação diferencial subamortecida \\(y'' + %d y' + %d y = 0\\) tem raízes características complexas \\(r = -\\alpha \\pm i \\beta\\). Qual é a frequência angular oscilatória \\(\\beta\\)?", bCoeff, cVal)
			if strings.Contains(q, ansStr) {
				continue
			}
			ex := fmt.Sprintf(
				"A equação característica é \\(r^2 + %d r + %d = 0\\). Pela fórmula quadrática, \\(r = \\frac{-%d \\pm \\sqrt{(%d)^2 - 4(%d)}}{2} = \\frac{-%d \\pm \\sqrt{-%d}}{2} = -%d \\pm %d i\\). Assim, a frequência angular é %d.",
				bCoeff, cVal, bCoeff, bCoeff, cVal, bCoeff, discNeg, alpha, beta, beta,
			)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
			}

		case 3:
			// Symbolic general solution for distinct real roots r1, r2: y(x) = c_1 e^{r1 x} + c_2 e^{r2 x}
			r1 := smallInt(1, 4)
			r2 := r1 + smallInt(1, 3)
			sumR := r1 + r2
			prodR := r1 * r2

			correct := fmt.Sprintf(`\(y(x) = c_1 e^{%d x} + c_2 e^{%d x}\)`, r1, r2)
			dist1 := fmt.Sprintf(`\(y(x) = c_1 e^{-%d x} + c_2 e^{-%d x}\)`, r1, r2)
			dist2 := fmt.Sprintf(`\(y(x) = (c_1 + c_2 x) e^{%d x}\)`, r1)
			dist3 := fmt.Sprintf(`\(y(x) = c_1 \cos(%d x) + c_2 \sin(%d x)\)`, r1, r2)

			choices := []string{correct, dist1, dist2, dist3}
			rand.Shuffle(len(choices), func(i, j int) { choices[i], choices[j] = choices[j], choices[i] })

			q := fmt.Sprintf("Qual expressão é a solução geral da equação diferencial \\(y'' - %d y' + %d y = 0\\)?\n\nA) %s\n\nB) %s\n\nC) %s\n\nD) %s",
				sumR, prodR, choices[0], choices[1], choices[2], choices[3])

			ex := fmt.Sprintf(
				"A equação característica é \\(r^2 - %d r + %d = (r - %d)(r - %d) = 0\\), com raízes reais distintas \\(r_1 = %d\\) e \\(r_2 = %d\\). Portanto, a solução geral é %s.",
				sumR, prodR, r1, r2, r1, r2, correct,
			)
			return generator.Problem{
				Question:    q,
				Answer:      correct,
				Explanation: ex,
				Facts: map[string]string{
					"r1":     strconv.Itoa(r1),
					"r2":     strconv.Itoa(r2),
					"answer": correct,
				},
			}

		default:
			// Harmonic oscillator amplitude A = sqrt(y0^2 + (v0/omega)^2) with Pythagorean pairs
			type pair struct {
				y0, k, a int
			}
			pairs := []pair{
				{3, 4, 5},
				{4, 3, 5},
				{6, 8, 10},
				{8, 6, 10},
				{5, 12, 13},
				{12, 5, 13},
				{7, 24, 25},
				{24, 7, 25},
				{8, 15, 17},
				{15, 8, 17},
				{9, 12, 15},
				{12, 9, 15},
				{10, 24, 26},
				{24, 10, 26},
				{15, 20, 25},
				{20, 15, 25},
				{20, 21, 29},
				{21, 20, 29},
			}
			p := pairs[rand.Intn(len(pairs))]
			omega := smallInt(2, 4)
			omegaSq := omega * omega
			v0 := omega * p.k
			ansStr := fmt.Sprintf("%d", p.a)
			q := fmt.Sprintf("O oscilador não amortecido \\(y'' + %d y = 0\\) satisfaz deslocamento inicial \\(y(0) = %d\\) e velocidade \\(y'(0) = %d\\). Qual é a amplitude \\(A\\) do movimento resultante \\(y(t) = A \\cos(\\omega t - \\phi)\\)?", omegaSq, p.y0, v0)
			if strings.Contains(q, ansStr) {
				continue
			}
			return generator.Problem{
				Question: q,
				Answer:   ansStr,
				Explanation: fmt.Sprintf(
					"A frequência natural é \\(\\omega = \\sqrt{%d} = %d\\). A solução é \\(y(t) = %d \\cos(%d t) + %d \\sin(%d t)\\). A amplitude é \\(A = \\sqrt{(%d)^2 + (%d)^2} = \\sqrt{%d + %d} = \\sqrt{%d} = %d\\).",
					omegaSq, omega, p.y0, omega, p.k, omega, p.y0, p.k, p.y0*p.y0, p.k*p.k, p.a*p.a, p.a,
				),
			}
		}
	}
}

type nonhomogeneousGen struct{}

func (g *nonhomogeneousGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	for attempt := 0; attempt < 200; attempt++ {
		mode := rand.Intn(5)
		var prob generator.Problem
		switch mode {
		case 0:
			// Constant particular solution y_p for y'' + b y' + c y = K
			b := smallInt(1, 5)
			c := smallInt(2, 6)
			m := smallInt(1, 7+int(ctx.Difficulty*3))
			kVal := c * m
			prob = generator.Problem{
				Question: fmt.Sprintf("Encontre a solução particular constante \\(y_p\\) para a equação diferencial \\(y'' + %dy' + %dy = %d\\).", b, c, kVal),
				Answer:   fmt.Sprintf("%d", m),
				Explanation: fmt.Sprintf(
					"Para uma solução particular constante \\(y_p = A\\), as derivadas se anulam: \\(y_p' = 0\\) e \\(y_p'' = 0\\). Substituindo, obtém-se \\(0 + 0 + %d A = %d\\), o que resulta em \\(A = \\frac{%d}{%d} = %d\\).",
					c, kVal, kVal, c, m,
				),
			}

		case 1:
			// Undamped resonance angular frequency omega_0 for a y'' + b y = cos(omega t)
			omega0 := smallInt(2, 9)
			a := smallInt(1, 4)
			b := a * omega0 * omega0
			prob = generator.Problem{
				Question: fmt.Sprintf("Em qual frequência angular de excitação \\(\\omega\\) ocorre ressonância pura para o oscilador não amortecido forçado \\(%d y'' + %d y = \\cos(\\omega t)\\)?", a, b),
				Answer:   fmt.Sprintf("%d", omega0),
				Explanation: fmt.Sprintf(
					"A ressonância pura ocorre quando a frequência de excitação coincide com a frequência natural \\(\\omega_0 = \\sqrt{\\frac{%d}{%d}} = %d\\).",
					b, a, omega0,
				),
			}

		case 2:
			// Exponential particular solution amplitude A for y'' - a^2 y = K e^(b x)
			a := smallInt(1, 3)
			b := smallInt(4, 6)
			m := smallInt(1, 5)
			aSq := a * a
			bSq := b * b
			denom := bSq - aSq
			kVal := m * denom
			prob = generator.Problem{
				Question: fmt.Sprintf("A equação diferencial \\(y'' - %d y = %d e^{%d x}\\) tem uma solução particular da forma \\(y_p(x) = A e^{%d x}\\). Qual é o valor do coeficiente de amplitude \\(A\\)?", aSq, kVal, b, b),
				Answer:   fmt.Sprintf("%d", m),
				Explanation: fmt.Sprintf(
					"Calculando as derivadas, obtém-se \\(y_p' = %d A e^{%d x}\\) e \\(y_p'' = %d A e^{%d x}\\). Substituindo na equação diferencial, obtém-se \\((%d - %d) A e^{%d x} = %d A e^{%d x} = %d e^{%d x}\\). Resolvendo para \\(A\\), obtém-se \\(A = \\frac{%d}{%d} = %d\\).",
					b, b, bSq, b, bSq, aSq, b, denom, b, kVal, b, kVal, denom, m,
				),
			}

		case 3:
			// Polynomial particular solution linear coefficient A_1 for y'' + c y = K x
			c := smallInt(2, 5)
			m := smallInt(1, 6)
			kVal := c * m
			prob = generator.Problem{
				Question: fmt.Sprintf("A equação diferencial \\(y'' + %d y = %d x\\) tem uma solução particular \\(y_p(x) = A_1 x + A_0\\). Qual é o valor do coeficiente linear \\(A_1\\)?", c, kVal),
				Answer:   fmt.Sprintf("%d", m),
				Explanation: fmt.Sprintf(
					"Para \\(y_p(x) = A_1 x + A_0\\), a segunda derivada é \\(y_p'' = 0\\). Substituindo na equação diferencial, obtém-se \\(0 + %d(A_1 x + A_0) = %d A_1 x + %d A_0 = %d x\\). Igualando os coeficientes lineares, obtém-se \\(%d A_1 = %d\\), logo \\(A_1 = %d\\).",
					c, c, c, kVal, c, kVal, m,
				),
			}

		default:
			// Initial value problem particular solution constant C_1 in y(x) = C_1 cos(omega x) + y_p with y(0) = y_0
			omega := smallInt(2, 5)
			m := smallInt(1, 5)
			y0 := smallInt(1, 9)
			if y0 == m {
				continue
			}
			omegaSq := omega * omega
			kVal := m * omegaSq
			constC1 := y0 - m
			prob = generator.Problem{
				Question: fmt.Sprintf("Para o problema de valor inicial \\(y'' + %d y = %d\\) com condições iniciais \\(y(0) = %d\\) e \\(y'(0) = 0\\), a solução geral é \\(y(x) = C_1 \\cos(%d x) + y_p\\), em que \\(y_p\\) é uma solução particular constante. Qual é o valor da constante \\(C_1\\)?", omegaSq, kVal, y0, omega),
				Answer:   fmt.Sprintf("%d", constC1),
				Explanation: fmt.Sprintf(
					"A solução particular constante é \\(y_p = \\frac{%d}{%d} = %d\\). A solução geral com velocidade inicial nula é \\(y(x) = C_1 \\cos(%d x) + %d\\). Aplicando a condição inicial \\(y(0) = C_1 + %d = %d\\), obtém-se \\(C_1 = %d - %d = %d\\).",
					kVal, omegaSq, m, omega, m, m, y0, y0, m, constC1,
				),
			}
		}

		cleanAns := strings.TrimPrefix(prob.Answer, "-")
		if strings.Contains(prob.Question, prob.Answer) || (cleanAns != "" && strings.Contains(prob.Question, cleanAns)) {
			continue
		}
		return prob
	}
	// Fallback that is provably free of read-off
	return generator.Problem{
		Question:    "Encontre a solução particular constante \\(y_p\\) para a equação diferencial \\(y'' + 4y' + 3y = 21\\).",
		Answer:      "7",
		Explanation: "Igualando as derivadas a 0, obtém-se 3*y_p = 21, logo y_p = 7.",
	}
}

type laplaceGen struct{}

func (g *laplaceGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := rand.Intn(5)
	switch mode {
	case 0:
		a := smallInt(1, 4)
		d := smallInt(1, 3)
		m := smallInt(1, 4+int(ctx.Difficulty*3))
		s0 := a + d
		k := m * d
		return generator.Problem{
			Question:    fmt.Sprintf("Calcule a transformada de Laplace \\(\\mathcal{L}\\{%d e^{%d t}\\}(s)\\) em \\(s = %d\\).", k, a, s0),
			Answer:      fmt.Sprintf("%d", m),
			Explanation: fmt.Sprintf("A transformada de Laplace é \\(\\mathcal{L}\\{e^{at}\\}(s) = 1/(s - a)\\). Assim, \\(\\mathcal{L}\\{%d e^{%d t}\\}(s) = %d / (s - %d)\\). Em \\(s = %d\\), o valor é %d / %d = %d.", k, a, k, a, s0, k, d, m),
		}
	case 1:
		s0 := smallInt(2, 4)
		m := smallInt(1, 4+int(ctx.Difficulty*3))
		k := m * s0 * s0
		return generator.Problem{
			Question:    fmt.Sprintf("Calcule a transformada de Laplace \\(\\mathcal{L}\\{%d t\\}(s)\\) em \\(s = %d\\).", k, s0),
			Answer:      fmt.Sprintf("%d", m),
			Explanation: fmt.Sprintf("A transformada de Laplace de \\(t\\) é \\(\\mathcal{L}\\{t\\}(s) = 1/s^2\\). Assim, \\(\\mathcal{L}\\{%d t\\}(%d) = %d / %d^2 = %d\\).", k, s0, k, s0, m),
		}
	case 2:
		s0 := smallInt(2, 5)
		m := smallInt(2, 6+int(ctx.Difficulty*4))
		k := m * s0
		return generator.Problem{
			Question:    fmt.Sprintf("Calcule a transformada de Laplace \\(\\mathcal{L}\\{%d\\}(s)\\) em \\(s = %d\\).", k, s0),
			Answer:      fmt.Sprintf("%d", m),
			Explanation: fmt.Sprintf("A transformada de Laplace de uma constante \\(k\\) é \\(k/s\\). Calculando em \\(s = %d\\), obtém-se %d / %d = %d.", s0, k, s0, m),
		}
	case 3:
		a := smallInt(1, 3)
		d := smallInt(1, 3)
		m := smallInt(1, 4+int(ctx.Difficulty*3))
		s0 := a + d
		k := m * d * d
		return generator.Problem{
			Question:    fmt.Sprintf("Pelo primeiro teorema do deslocamento, calcule \\(\\mathcal{L}\\{%d t e^{%d t}\\}(s)\\) em \\(s = %d\\).", k, a, s0),
			Answer:      fmt.Sprintf("%d", m),
			Explanation: fmt.Sprintf("Pelo primeiro teorema do deslocamento, \\(\\mathcal{L}\\{t e^{at}\\}(s) = 1/(s - a)^2\\). Para \\(s = %d\\) e \\(a = %d\\), \\(s - a = %d\\). Assim, \\(\\mathcal{L}\\{%d t e^{%d t}\\}(%d) = %d / (%d)^2 = %d\\).", s0, a, d, k, a, s0, k, d, m),
		}
	default:
		s0 := smallInt(2, 5)
		Y0 := smallInt(2, 6+int(ctx.Difficulty*3))
		y0 := smallInt(1, 5)
		ans := s0*Y0 - y0
		return generator.Problem{
			Question:    fmt.Sprintf("Dados \\(y(0) = %d\\) e \\(Y(%d) = %d\\), calcule o valor de \\(\\mathcal{L}\\{y'\\}(%d) = s Y(s) - y(0)\\).", y0, s0, Y0, s0),
			Answer:      fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Pela propriedade da derivada da transformada de Laplace, \\(\\mathcal{L}\\{y'\\}(s) = s Y(s) - y(0)\\). Substituindo \\(s = %d\\), \\(Y(%d) = %d\\) e \\(y(0) = %d\\), obtém-se (%d)(%d) - %d = %d.", s0, s0, Y0, y0, s0, Y0, y0, ans),
		}
	}
}

type systemsGen struct{}

func (g *systemsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := rand.Intn(5)
	switch mode {
	case 0:
		// Trace of coefficient matrix A: tr(A) = a + d
		a := smallInt(1, 6)
		b := smallInt(1, 6)
		c := smallInt(1, 6)
		d := smallInt(1, 6)
		tr := a + d
		return generator.Problem{
			Question: fmt.Sprintf("Para o sistema linear de equações diferenciais \\(x' = %d x + %d y\\) e \\(y' = %d x + %d y\\), qual é o traço \\(\\operatorname{tr}(A)\\) da matriz de coeficientes \\(A\\)?", a, b, c, d),
			Answer:   fmt.Sprintf("%d", tr),
			Explanation: fmt.Sprintf(
				"A matriz de coeficientes é \\(A = \\begin{pmatrix} %d & %d \\\\ %d & %d \\end{pmatrix}\\). O traço é a soma das entradas da diagonal: \\(\\operatorname{tr}(A) = %d + %d = %d\\).",
				a, b, c, d, a, d, tr,
			),
		}

	case 1:
		// Determinant of coefficient matrix A: det(A) = a*d - b*c
		a := smallInt(1, 5)
		b := smallInt(1, 5)
		c := smallInt(1, 5)
		d := smallInt(1, 5)
		detA := a*d - b*c
		return generator.Problem{
			Question: fmt.Sprintf("Para o sistema linear \\(x' = %d x + %d y\\) e \\(y' = %d x + %d y\\), qual é o determinante \\(\\det(A)\\) da matriz de coeficientes \\(A\\)?", a, b, c, d),
			Answer:   fmt.Sprintf("%d", detA),
			Explanation: fmt.Sprintf(
				"A matriz de coeficientes é \\(A = \\begin{pmatrix} %d & %d \\\\ %d & %d \\end{pmatrix}\\). Seu determinante é \\(\\det(A) = (%d)(%d) - (%d)(%d) = %d - %d = %d\\).",
				a, b, c, d, a, d, b, c, a*d, b*c, detA,
			),
		}

	case 2:
		// Triangular matrix eigenvalues: max(lambda1, lambda2)
		l1 := smallInt(1, 5)
		l2 := l1 + smallInt(1, 4)
		b := smallInt(1, 6)
		maxL := l2
		return generator.Problem{
			Question: fmt.Sprintf("Para o sistema acoplado \\(x' = %d x + %d y\\) e \\(y' = %d y\\), qual é o maior autovalor \\(\\lambda_{\\max}\\) da matriz do sistema?", l1, b, l2),
			Answer:   fmt.Sprintf("%d", maxL),
			Explanation: fmt.Sprintf(
				"A matriz de coeficientes \\(A = \\begin{pmatrix} %d & %d \\\\ 0 & %d \\end{pmatrix}\\) é triangular superior, então seus autovalores são as entradas da diagonal %d e %d. O maior autovalor é %d.",
				l1, b, l2, l1, l2, maxL,
			),
		}

	case 3:
		// Uncoupled system initial velocity squared: [x'(0)]^2 + [y'(0)]^2
		a := smallInt(1, 4)
		b := smallInt(1, 4)
		x0 := smallInt(1, 3)
		y0 := smallInt(1, 3)
		vx := a * x0
		vy := b * y0
		vSq := vx*vx + vy*vy
		return generator.Problem{
			Question: fmt.Sprintf("Para o sistema \\(x' = %d x\\) e \\(y' = %d y\\) com condições iniciais \\(x(0) = %d\\) e \\(y(0) = %d\\), qual é o quadrado da velocidade inicial \\([x'(0)]^2 + [y'(0)]^2\\)?", a, b, x0, y0),
			Answer:   fmt.Sprintf("%d", vSq),
			Explanation: fmt.Sprintf(
				"Em \\(t = 0\\), as componentes da velocidade são \\(x'(0) = %d(%d) = %d\\) e \\(y'(0) = %d(%d) = %d\\). O quadrado da velocidade inicial é \\((%d)^2 + (%d)^2 = %d + %d = %d\\).",
				a, x0, vx, b, y0, vy, vx, vy, vx*vx, vy*vy, vSq,
			),
		}

	default:
		// Phase portrait discriminant D = tau^2 - 4*Delta
		a := smallInt(1, 4)
		b := smallInt(1, 3)
		c := smallInt(1, 3)
		d := smallInt(1, 4)
		tau := a + d
		detA := a*d - b*c
		disc := tau*tau - 4*detA
		return generator.Problem{
			Question: fmt.Sprintf("Para o sistema linear plano com matriz de coeficientes \\(A = \\begin{pmatrix} %d & %d \\\\ %d & %d \\end{pmatrix}\\), qual é o discriminante \\(D = \\tau^2 - 4\\Delta\\) que classifica o retrato de fase?", a, b, c, d),
			Answer:   fmt.Sprintf("%d", disc),
			Explanation: fmt.Sprintf(
				"O traço é \\(\\tau = %d + %d = %d\\) e o determinante é \\(\\Delta = (%d)(%d) - (%d)(%d) = %d - %d = %d\\). O discriminante é \\(D = \\tau^2 - 4\\Delta = (%d)^2 - 4(%d) = %d - %d = %d\\).",
				a, d, tau, a, d, b, c, a*d, b*c, detA, tau, detA, tau*tau, 4*detA, disc,
			),
		}
	}
}

type variationParamsGen struct{}

func (g *variationParamsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := rand.Intn(5)
	switch mode {
	case 0:
		// Wronskian of exponential basis y1 = e^(a x), y2 = e^(b x) evaluated at x = 0
		a := smallInt(1, 4)
		b := a + smallInt(1, 4)
		w0 := b - a
		return generator.Problem{
			Question: fmt.Sprintf("Para as soluções fundamentais \\(y_1(x) = e^{%d x}\\) e \\(y_2(x) = e^{%d x}\\), qual é o valor do wronskiano \\(W(y_1, y_2)\\) calculado em \\(x = 0\\)?", a, b),
			Answer:   fmt.Sprintf("%d", w0),
			Explanation: fmt.Sprintf(
				"O wronskiano é \\(W(x) = y_1 y_2' - y_1' y_2 = e^{%d x}(%d e^{%d x}) - (%d e^{%d x})e^{%d x} = (%d - %d)e^{%d x} = %d e^{%d x}\\). Calculando em \\(x = 0\\), obtém-se %d.",
				a, b, b, a, a, b, b, a, a+b, w0, a+b, w0,
			),
		}

	case 1:
		// Wronskian of trigonometric basis y1 = cos(omega x), y2 = sin(omega x)
		omega := smallInt(2, 8+int(ctx.Difficulty*2))
		omegaSq := omega * omega
		return generator.Problem{
			Question: fmt.Sprintf("Para a equação diferencial \\(y'' + %d y = g(x)\\), a base homogênea é \\(y_1(x) = \\cos(%d x)\\) e \\(y_2(x) = \\sin(%d x)\\). Qual é o valor constante do wronskiano \\(W(y_1, y_2)\\)?", omegaSq, omega, omega),
			Answer:   fmt.Sprintf("%d", omega),
			Explanation: fmt.Sprintf(
				"Calcular o wronskiano resulta em \\(W(x) = y_1 y_2' - y_1' y_2 = \\cos(%d x)(%d \\cos(%d x)) - (-%d \\sin(%d x))\\sin(%d x) = %d(\\cos^2(%d x) + \\sin^2(%d x)) = %d\\).",
				omega, omega, omega, omega, omega, omega, omega, omega, omega, omega,
			),
		}

	case 2:
		// Variation of parameters derivative u_2'(x) for y'' + omega^2 y = k sec(omega x)
		omega := smallInt(2, 5)
		m := smallInt(1, 6)
		kVal := m * omega
		omegaSq := omega * omega
		return generator.Problem{
			Question: fmt.Sprintf("Ao aplicar a variação dos parâmetros a \\(y'' + %d y = %d \\sec(%d x)\\) com \\(y_1 = \\cos(%d x)\\), \\(y_2 = \\sin(%d x)\\) e wronskiano \\(W = %d\\), qual é o valor constante da derivada \\(u_2'(x) = \\frac{y_1(x) g(x)}{W(x)}\\)?", omegaSq, kVal, omega, omega, omega, omega),
			Answer:   fmt.Sprintf("%d", m),
			Explanation: fmt.Sprintf(
				"Substituindo, obtém-se \\(u_2'(x) = \\frac{\\cos(%d x) \\cdot %d \\sec(%d x)}{%d} = \\frac{%d}{%d} = %d\\), pois \\(\\cos(%d x)\\sec(%d x) = 1\\).",
				omega, kVal, omega, omega, kVal, omega, m, omega, omega,
			),
		}

	case 3:
		// Particular solution value y_p(0) for y'' + omega^2 y = K
		omega := smallInt(2, 5)
		m := smallInt(1, 6)
		omegaSq := omega * omega
		kVal := m * omegaSq
		return generator.Problem{
			Question: fmt.Sprintf("Para a equação diferencial \\(y'' + %d y = %d\\), a variação dos parâmetros fornece uma solução particular \\(y_p(x)\\). Qual é o valor de \\(y_p(0)\\)?", omegaSq, kVal),
			Answer:   fmt.Sprintf("%d", m),
			Explanation: fmt.Sprintf(
				"As soluções homogêneas são \\(y_1 = \\cos(%d x)\\) e \\(y_2 = \\sin(%d x)\\) com wronskiano \\(W = %d\\). A solução particular é \\(y_p = \\frac{%d}{%d} = %d\\), logo \\(y_p(0) = %d\\).",
				omega, omega, omega, kVal, omegaSq, m, m,
			),
		}

	default:
		// Wronskian of Cauchy-Euler basis y1 = x, y2 = x^2 at x = x0
		x0 := smallInt(2, 7)
		ans := x0 * x0
		return generator.Problem{
			Question: fmt.Sprintf("Para a equação diferencial com soluções fundamentais \\(y_1(x) = x\\) e \\(y_2(x) = x^2\\) (para \\(x > 0\\)), qual é o valor do wronskiano \\(W(y_1, y_2)\\) calculado em \\(x = %d\\)?", x0),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf(
				"O wronskiano é \\(W(x) = y_1 y_2' - y_1' y_2 = x(2x) - (1)(x^2) = 2x^2 - x^2 = x^2\\). Calculando em \\(x = %d\\), obtém-se %d.",
				x0, ans,
			),
		}
	}
}

type convolutionGen struct{}

func (g *convolutionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := rand.Intn(5)
	switch mode {
	case 0:
		k := smallInt(1, 3+int(ctx.Difficulty*2))
		a := 2 * k
		b := smallInt(1, 4+int(ctx.Difficulty*3))
		tVal := smallInt(1, 3+int(ctx.Difficulty*2))
		ans := k * b * tVal * tVal
		return generator.Problem{
			Question:    fmt.Sprintf("Calcule o valor da convolução \\((f * g)(%d)\\) onde \\(f(t) = %d\\) e \\(g(t) = %d t\\).", tVal, a, b),
			Answer:      fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("A convolução contínua é \\((f * g)(t) = \\int_0^t f(\\tau) g(t - \\tau) d\\tau = \\int_0^t %d \\cdot %d (t - \\tau) d\\tau = %d \\left[ t\\tau - \\frac{\\tau^2}{2} \\right]_0^t = %d \\cdot \\frac{t^2}{2}\\). Calculando em \\(t = %d\\), obtém-se %d.", a, b, a*b, a*b, tVal, ans),
		}
	case 1:
		k := smallInt(1, 3+int(ctx.Difficulty*2))
		a := 2 * k
		b := smallInt(1, 4+int(ctx.Difficulty*3))
		tVal := smallInt(1, 3+int(ctx.Difficulty*2))
		ans := k * b * tVal * tVal
		return generator.Problem{
			Question:    fmt.Sprintf("Calcule o valor da convolução \\((f * g)(%d)\\) onde \\(f(t) = %d t\\) e \\(g(t) = %d\\).", tVal, a, b),
			Answer:      fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("A integral de convolução é \\((f * g)(t) = \\int_0^t a \\tau \\cdot b d\\tau = %d \\int_0^t \\tau d\\tau = %d \\frac{t^2}{2}\\). Calculando em \\(t = %d\\), obtém-se %d.", a*b, a*b, tVal, ans),
		}
	case 2:
		a := smallInt(2, 5+int(ctx.Difficulty*3))
		b := smallInt(2, 5+int(ctx.Difficulty*3))
		tVal := smallInt(2, 6+int(ctx.Difficulty*4))
		ans := a * b * tVal
		return generator.Problem{
			Question:    fmt.Sprintf("Calcule a convolução \\((f * g)(%d)\\) onde \\(f(t) = %d\\) e \\(g(t) = %d\\).", tVal, a, b),
			Answer:      fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("A convolução de duas funções constantes é \\((f * g)(t) = \\int_0^t %d \\cdot %d d\\tau = %d t\\). Em \\(t = %d\\), o valor é %d.", a, b, a*b, tVal, ans),
		}
	case 3:
		k := smallInt(1, 2+int(ctx.Difficulty*2))
		a := 6 * k
		m := smallInt(1, 3+int(ctx.Difficulty*2))
		tVal := smallInt(1, 3)
		ans := k * m * tVal * tVal * tVal
		return generator.Problem{
			Question:    fmt.Sprintf("Calcule o valor da convolução \\((f * g)(%d)\\) onde \\(f(t) = %d t\\) e \\(g(t) = %d t\\).", tVal, a, m),
			Answer:      fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("A integral de convolução é \\((f * g)(t) = \\int_0^t %d \\tau \\cdot %d (t - \\tau) d\\tau = %d \\left[ \\frac{t \\tau^2}{2} - \\frac{\\tau^3}{3} \\right]_0^t = %d \\frac{t^3}{6} = %d t^3\\). Calculando em \\(t = %d\\), obtém-se %d.", a, m, a*m, a*m, k*m, tVal, ans),
		}
	default:
		k := smallInt(1, 2+int(ctx.Difficulty*2))
		a := 3 * k
		m := smallInt(1, 3+int(ctx.Difficulty*2))
		tVal := smallInt(1, 3)
		ans := k * m * tVal * tVal * tVal
		return generator.Problem{
			Question:    fmt.Sprintf("Calcule o valor da convolução \\((f * g)(%d)\\) onde \\(f(t) = %d t^2\\) e \\(g(t) = %d\\).", tVal, a, m),
			Answer:      fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("A integral de convolução é \\((f * g)(t) = \\int_0^t %d \\tau^2 \\cdot %d d\\tau = %d \\left[ \\frac{\\tau^3}{3} \\right]_0^t = %d t^3\\). Calculando em \\(t = %d\\), obtém-se %d.", a, m, a*m, k*m, tVal, ans),
		}
	}
}

type linearPhaseGen struct{}

func (g *linearPhaseGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := rand.Intn(5)
	switch mode {
	case 0:
		a := smallInt(-5, 5)
		d := smallInt(-5, 5)
		b := smallInt(-4, 4)
		c := smallInt(-4, 4)
		ans := a*d - b*c
		return generator.Problem{
			Question:    fmt.Sprintf("Para o sistema linear autônomo planar \\(x' = Ax\\) com \\(A = \\begin{pmatrix} %d & %d \\\\ %d & %d \\end{pmatrix}\\), calcule o determinante \\(\\det(A)\\).", a, b, c, d),
			Answer:      fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("O determinante da matriz \\(A\\) é \\(\\det(A) = (%d)(%d) - (%d)(%d) = %d\\).", a, d, b, c, ans),
		}
	case 1:
		a := smallInt(-6, 6)
		d := smallInt(-6, 6)
		ans := a + d
		b := smallInt(-4, 4)
		c := smallInt(-4, 4)
		return generator.Problem{
			Question:    fmt.Sprintf("Para o sistema linear planar \\(x' = Ax\\) com \\(A = \\begin{pmatrix} %d & %d \\\\ %d & %d \\end{pmatrix}\\), calcule o traço \\(\\operatorname{tr}(A)\\).", a, b, c, d),
			Answer:      fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("O traço é a soma dos elementos da diagonal: \\(\\operatorname{tr}(A) = %d + (%d) = %d\\).", a, d, ans),
		}
	case 2:
		a := smallInt(-4, 4)
		d := smallInt(-4, 4)
		b := smallInt(-3, 3)
		c := smallInt(-3, 3)
		tau := a + d
		delta := a*d - b*c
		ans := tau*tau - 4*delta
		return generator.Problem{
			Question:    fmt.Sprintf("Para o sistema linear autônomo planar \\(x' = Ax\\) com \\(A = \\begin{pmatrix} %d & %d \\\\ %d & %d \\end{pmatrix}\\), calcule o discriminante característico \\(\\mathcal{D} = \\tau^2 - 4\\Delta\\), onde \\(\\tau = \\operatorname{tr}(A)\\) e \\(\\Delta = \\det(A)\\).", a, b, c, d),
			Answer:      fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("O traço é \\(\\tau = %d\\) e o determinante é \\(\\Delta = %d\\). O discriminante é \\(\\tau^2 - 4\\Delta = (%d)^2 - 4(%d) = %d\\).", tau, delta, tau, delta, ans),
		}
	case 3:
		l1 := smallInt(-6, 6)
		l2 := smallInt(-6, 6)
		for l2 == l1 {
			l2 = smallInt(-6, 6)
		}
		b := smallInt(1, 5)
		ans := max(l1, l2)
		return generator.Problem{
			Question:    fmt.Sprintf("Para o sistema planar \\(x' = \\begin{pmatrix} %d & %d \\\\ 0 & %d \\end{pmatrix} x\\), qual é o maior autovalor \\(\\lambda_{\\max}\\)?", l1, b, l2),
			Answer:      fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Para uma matriz triangular superior, os autovalores são as entradas da diagonal %d e %d. O maior autovalor é %d.", l1, l2, ans),
		}
	default:
		d := smallInt(-6, 6)
		for d == 0 {
			d = smallInt(-6, 6)
		}
		b := smallInt(-4, 4)
		c := smallInt(-4, 4)
		ans := -d
		return generator.Problem{
			Question:    fmt.Sprintf("Para o sistema planar \\(x' = \\begin{pmatrix} k & %d \\\\ %d & %d \\end{pmatrix} x\\), encontre o valor do parâmetro \\(k\\) que resulta em traço nulo \\(\\operatorname{tr}(A) = 0\\).", b, c, d),
			Answer:      fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("O traço é \\(\\operatorname{tr}(A) = k + (%d) = 0\\), o que resulta em \\(k = %d\\).", d, ans),
		}
	}
}

type eulerGen struct{}

func (g *eulerGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*3)
	hChoices := []float64{0.1, 0.2, 0.5}
	h := hChoices[rand.Intn(len(hChoices))]
	x0 := 0.0
	y0 := float64(rand.Intn(max(1, scale*2)) + 1)
	// simple ODE y' = y, exact y = y0*e^x, Euler: y1 = y0 + h*y0
	y1 := y0 + h*y0
	_ = x0
	return generator.Problem{
		Question:    fmt.Sprintf("Use um passo do método de Euler com \\(h=%.1f\\) para \\(y'=y\\), \\(y(0)=%.0f\\). Estime \\(y(%.1f)\\).", h, y0, h),
		Answer:      fmt.Sprintf("%.4f", y1),
		Explanation: fmt.Sprintf("Euler: \\(y_1 = y_0 + h f(x_0,y_0) = %.0f + %.1f\\cdot%.0f = %.4f\\).", y0, h, y0, y1),
	}
}

type rk4Gen struct{}

func (g *rk4Gen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := rand.Intn(5)
	switch mode {
	case 0:
		// Stage evaluations across N steps
		n := smallInt(2, 6+int(ctx.Difficulty*10))
		ans := 4 * n
		return generator.Problem{
			Question: fmt.Sprintf("Quantas avaliações da função de estágio o método clássico de Runge-Kutta de 4ª ordem (RK4) requer ao longo de %d passos?", n),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf(
				"Cada passo do RK4 clássico avalia a inclinação em 4 estágios (k_1, k_2, k_3 e k_4). Para %d passos, o número total de avaliações é 4 * %d = %d.",
				n, n, ans,
			),
		}

	case 1:
		// Global error reduction factor under step size division
		kChoices := []int{2, 3, 4, 5}
		k := kChoices[rand.Intn(len(kChoices))]
		ans := k * k * k * k
		return generator.Problem{
			Question: fmt.Sprintf(
				"Se o tamanho do passo \\(h\\) no método de Runge-Kutta de quarta ordem (RK4) for reduzido por um fator de %d, por qual fator teórico o erro de truncamento global é reduzido?",
				k,
			),
			Answer: fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf(
				"O RK4 tem erro de truncamento global \\(\\mathcal{O}(h^4)\\). Dividir o tamanho do passo por %d reduz o erro global por um fator de \\(%d^4 = %d\\).",
				k, k, ans,
			),
		}

	case 2:
		// First stage slope k_1 = f(x_0, y_0)
		a := smallInt(1, 4)
		b := smallInt(1, 4)
		x0 := smallInt(0, 3)
		y0 := smallInt(1, 4)
		k1 := a*x0 + b*y0
		return generator.Problem{
			Question: fmt.Sprintf(
				"Para o problema de valor inicial \\(y' = %dx + %dy\\) com \\(y(%d) = %d\\), calcule a inclinação do primeiro estágio \\(k_1\\) no método RK4 clássico.",
				a, b, x0, y0,
			),
			Answer: fmt.Sprintf("%d", k1),
			Explanation: fmt.Sprintf(
				"No método RK4 clássico, a inclinação do primeiro estágio é avaliada no ponto inicial: \\(k_1 = f(x_0, y_0) = %d(%d) + %d(%d) = %d\\).",
				a, x0, b, y0, k1,
			),
		}

	case 3:
		// Truncation error order
		if rand.Float64() < 0.5 {
			return generator.Problem{
				Question:    "Qual é a ordem inteira \\(p\\) do erro de truncamento global \\(\\mathcal{O}(h^p)\\) para o método clássico de Runge-Kutta?",
				Answer:      "4",
				Explanation: "O método clássico de Runge-Kutta de quarta ordem atinge um erro de truncamento global de ordem \\(\\mathcal{O}(h^4)\\).",
			}
		}
		return generator.Problem{
			Question:    "Qual é a ordem inteira \\(p\\) do erro de truncamento local \\(\\mathcal{O}(h^p)\\) para o método clássico de Runge-Kutta de quarta ordem?",
			Answer:      "5",
			Explanation: "O RK4 clássico tem erro de truncamento local \\(\\mathcal{O}(h^5)\\), que se acumula ao longo de \\(\\mathcal{O}(1/h)\\) passos para produzir um erro global de \\(\\mathcal{O}(h^4)\\).",
		}

	default:
		// Sum of intermediate stage weights in butcher increment
		return generator.Problem{
			Question:    "Na fórmula clássica de incremento do RK4 \\(\\frac{h}{6}(k_1 + w_2 k_2 + w_3 k_3 + k_4)\\), qual é a soma dos pesos internos \\(w_2 + w_3\\)?",
			Answer:      "4",
			Explanation: "O tableau de Butcher clássico do RK4 pondera as inclinações do ponto médio com 2 cada (\\(w_2 = 2\\) e \\(w_3 = 2\\)), então \\(w_2 + w_3 = 2 + 2 = 4\\).",
		}
	}
}

type stabilityGen struct{}

func (g *stabilityGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := rand.Intn(5)
	switch mode {
	case 0:
		// Real equilibria count for x' = mu - x^2
		mus := []int{-3, -2, -1, 1, 2, 4}
		mu := mus[rand.Intn(len(mus))]
		count := 0
		reason := fmt.Sprintf("Como %d < 0, não existe solução real e há 0 equilíbrios reais.", mu)
		if mu > 0 {
			count = 2
			reason = fmt.Sprintf("Como %d > 0, há 2 equilíbrios reais em \\(\\pm\\sqrt{%d}\\).", mu, mu)
		}
		return generator.Problem{
			Question: fmt.Sprintf("Para a equação diferencial autônoma \\(x' = %d - x^2\\), quantos pontos de equilíbrio reais existem?", mu),
			Answer:   fmt.Sprintf("%d", count),
			Explanation: fmt.Sprintf(
				"Fazendo \\(x' = 0\\), obtém-se \\(x^2 = %d\\). %s",
				mu, reason,
			),
		}

	case 1:
		// Value of non-zero equilibrium point
		a := smallInt(2, 6+int(ctx.Difficulty*4))
		return generator.Problem{
			Question: fmt.Sprintf("Encontre o ponto de equilíbrio não nulo \\(x^*\\) da equação de fluxo \\(x' = %dx - x^2\\).", a),
			Answer:   fmt.Sprintf("%d", a),
			Explanation: fmt.Sprintf(
				"Fazendo \\(x' = x(%d - x) = 0\\), obtêm-se equilíbrios em \\(x = 0\\) e \\(x = %d\\). O equilíbrio não nulo é %d.",
				a, a, a,
			),
		}

	case 2:
		// Linearized derivative at stable equilibrium
		a := smallInt(2, 6+int(ctx.Difficulty*4))
		return generator.Problem{
			Question: fmt.Sprintf("Para o fluxo \\(x' = %dx - x^2\\), avalie a derivada \\(f'(x^*)\\) no equilíbrio estável \\(x^* = %d\\).", a, a),
			Answer:   fmt.Sprintf("%d", -a),
			Explanation: fmt.Sprintf(
				"A função de fluxo é \\(f(x) = %dx - x^2\\) com derivada \\(f'(x) = %d - 2x\\). Em \\(x^* = %d\\), \\(f'(%d) = %d - 2(%d) = %d\\). A derivada negativa confirma a estabilidade assintótica.",
				a, a, a, a, a, a, -a,
			),
		}

	case 3:
		// Number of asymptotically stable equilibria
		a := smallInt(2, 6+int(ctx.Difficulty*4))
		return generator.Problem{
			Question: fmt.Sprintf("Quantos pontos de equilíbrio assintoticamente estáveis a equação diferencial \\(x' = %dx - x^2\\) possui?", a),
			Answer:   "1",
			Explanation: fmt.Sprintf(
				"Os equilíbrios são \\(x = 0\\) e \\(x = %d\\). A derivada \\(f'(x) = %d - 2x\\) dá \\(f'(0) = %d > 0\\) (instável) e \\(f'(%d) = -%d < 0\\) (estável), então exatamente 1 equilíbrio é assintoticamente estável.",
				a, a, a, a, a,
			),
		}

	default:
		// 2D linear system trace
		p := smallInt(1, 5)
		q := smallInt(1, 5)
		tr := -(p + q)
		return generator.Problem{
			Question: fmt.Sprintf("Para o sistema linear 2D \\(x' = -%dx\\) e \\(y' = -%dy\\) que governa a decadência até a origem, qual é o traço da matriz do sistema \\(A\\)?", p, q),
			Answer:   fmt.Sprintf("%d", tr),
			Explanation: fmt.Sprintf(
				"A matriz do sistema é diagonal com autovalores \\(\\lambda_1 = -%d\\) e \\(\\lambda_2 = -%d\\). O traço é a soma dos autovalores: \\(\\operatorname{tr}(A) = -%d + (-%d) = %d\\).",
				p, q, p, q, tr,
			),
		}
	}
}

type characteristicsGen struct{}

func (g *characteristicsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := rand.Intn(5)
	switch mode {
	case 0:
		// Propagation speed dx/dt for transport equation u_t + c u_x = 0
		c := smallInt(2, 6+int(ctx.Difficulty*4))
		return generator.Problem{
			Question: fmt.Sprintf("Para a EDP linear de primeira ordem \\(u_t + %du_x = 0\\), qual é a velocidade de propagação característica \\(\\frac{dx}{dt}\\)?", c),
			Answer:   fmt.Sprintf("%d", c),
			Explanation: fmt.Sprintf(
				"As equações características para a equação de advecção \\(u_t + %du_x = 0\\) são \\(\\frac{dt}{1} = \\frac{dx}{%d} = \\frac{du}{0}\\). Ao longo das curvas características, \\(\\frac{dx}{dt} = %d\\).",
				c, c, c,
			),
		}

	case 1:
		// Evaluation of quadratic initial condition u(x, 0) = x^2
		c := smallInt(2, 4)
		t0 := smallInt(1, 3)
		delta := smallInt(1, 5)
		x0 := c*t0 + delta
		ans := delta * delta
		return generator.Problem{
			Question: fmt.Sprintf("Considere a equação de transporte \\(u_t + %du_x = 0\\) com perfil inicial \\(u(x, 0) = x^2\\). Avalie \\(u(%d, %d)\\).", c, x0, t0),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf(
				"Ao longo das curvas características \\(x - %dt = C\\), a solução é constante: \\(u(x, t) = u(x - %dt, 0) = (x - %dt)^2\\). Substituindo \\((x, t) = (%d, %d)\\), obtém-se \\(u(%d, %d) = (%d - %d \\cdot %d)^2 = %d^2 = %d\\).",
				c, c, c, x0, t0, x0, t0, x0, c, t0, delta, ans,
			),
		}

	case 2:
		// Linear initial condition u(x, 0) = m*x + k
		c := smallInt(2, 4)
		m := smallInt(2, 5)
		k := smallInt(1, 9)
		t0 := smallInt(1, 3)
		x0 := smallInt(2, 8) + c*t0
		xBase := x0 - c*t0
		ans := m*xBase + k
		return generator.Problem{
			Question: fmt.Sprintf("Para a equação de advecção \\(u_t + %du_x = 0\\) com condição inicial \\(u(x, 0) = %dx + %d\\), avalie \\(u(%d, %d)\\).", c, m, k, x0, t0),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf(
				"A solução geral é \\(u(x, t) = u(x - %dt, 0) = %d(x - %dt) + %d\\). Avaliando em \\((x, t) = (%d, %d)\\), obtém-se \\(u(%d, %d) = %d(%d - %d \\cdot %d) + %d = %d(%d) + %d = %d\\).",
				c, m, c, k, x0, t0, x0, t0, m, x0, c, t0, k, m, xBase, k, ans,
			),
		}

	case 3:
		// Characteristic ray origin at t = 0
		c := smallInt(2, 5)
		t1 := smallInt(2, 5)
		xOrigin := smallInt(1, 10)
		x1 := xOrigin + c*t1
		return generator.Problem{
			Question: fmt.Sprintf("Uma curva característica da EDP \\(u_t + %du_x = 0\\) passa pelo ponto \\((x, t) = (%d, %d)\\). Em qual coordenada \\(x\\) essa curva característica intersecta o eixo inicial \\(t = 0\\)?", c, x1, t1),
			Answer:   fmt.Sprintf("%d", xOrigin),
			Explanation: fmt.Sprintf(
				"As curvas características satisfazem \\(\\frac{dx}{dt} = %d\\), que integra para \\(x - %dt = x_0\\). Usando o ponto \\((%d, %d)\\), a posição inicial é \\(x_0 = %d - %d \\cdot %d = %d\\).",
				c, c, x1, t1, x1, c, t1, xOrigin,
			),
		}

	default:
		// Inhomogeneous advection with zero initial state u(x, 0) = 0
		c := smallInt(2, 6)
		k := smallInt(2, 7)
		t0 := smallInt(2, 6)
		x0 := smallInt(1, 12)
		ans := k * t0
		return generator.Problem{
			Question: fmt.Sprintf("Considere a equação de transporte não homogênea \\(u_t + %du_x = %d\\) com condição inicial \\(u(x, 0) = 0\\). Qual é o valor de \\(u(%d, %d)\\)?", c, k, x0, t0),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf(
				"Ao longo das características \\(\\frac{dx}{dt} = %d\\), a equação de transporte se simplifica para \\(\\frac{du}{dt} = %d\\). Integrando a partir de \\(t = 0\\) com \\(u(x - %dt, 0) = 0\\), obtém-se \\(u(x, t) = %dt\\). Avaliando em \\(t = %d\\), obtém-se \\(u(%d, %d) = %d \\cdot %d = %d\\).",
				c, k, c, k, t0, x0, t0, k, t0, ans,
			),
		}
	}
}

type fourierGen struct{}

func (g *fourierGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := rand.Intn(5)
	switch mode {
	case 0:
		// Algebraic multiplier evaluation at specific angular frequency omega
		k := smallInt(12, 30)
		w := smallInt(1, 4)
		pw := k - w*w
		return generator.Problem{
			Question: fmt.Sprintf("Aplicando a transformada de Fourier a \\(y'' + %dy = f(t)\\), obtém-se a relação algébrica \\(P(\\omega) \\hat{y}(\\omega) = \\hat{f}(\\omega)\\), onde \\(P(\\omega) = %d - \\omega^2\\). Avalie \\(P(%d)\\).", k, k, w),
			Answer:   fmt.Sprintf("%d", pw),
			Explanation: fmt.Sprintf(
				"A transformada de Fourier substitui \\(\\frac{d^2}{dt^2}\\) por \\((i\\omega)^2 = -\\omega^2\\). Portanto, \\(P(\\omega) = %d - \\omega^2\\). Em \\(\\omega = %d\\), \\(P(%d) = %d - %d^2 = %d - %d = %d\\).",
				k, w, w, k, w, k, w*w, pw,
			),
		}

	case 1:
		// Squared transfer denominator for first-order system y' + a*y = f(t)
		a := smallInt(2, 6)
		w := smallInt(1, 8)
		denom := w*w + a*a
		return generator.Problem{
			Question: fmt.Sprintf("Para o sistema de relaxação \\(y' + %dy = f(t)\\), o quadrado do denominador da função de resposta em frequência é \\(D(\\omega) = \\omega^2 + %d^2\\). Avalie \\(D(%d)\\).", a, a, w),
			Answer:   fmt.Sprintf("%d", denom),
			Explanation: fmt.Sprintf(
				"A transformada de Fourier do operador é \\(i\\omega + %d\\). O quadrado do denominador é \\(|i\\omega + %d|^2 = \\omega^2 + %d^2 = \\omega^2 + %d\\). Avaliando em \\(\\omega = %d\\), obtém-se \\(%d^2 + %d = %d + %d = %d\\).",
				a, a, a, a*a, w, w, a*a, w*w, a*a, denom,
			),
		}

	case 2:
		// Resonant frequency of undamped oscillator
		w0 := smallInt(2, 9)
		k := w0 * w0
		return generator.Problem{
			Question: fmt.Sprintf("Em qual frequência angular positiva \\(\\omega > 0\\) o oscilador não amortecido \\(y'' + %dy = f(t)\\) entra em ressonância?", k),
			Answer:   fmt.Sprintf("%d", w0),
			Explanation: fmt.Sprintf(
				"A transformada de Fourier dá \\((-\\omega^2 + %d)\\hat{y}(\\omega) = \\hat{f}(\\omega)\\). A ressonância ocorre quando o denominador da função de transferência se anula: \\(\\omega^2 = %d\\), resultando em \\(\\omega = %d\\).",
				k, k, w0,
			),
		}

	case 3:
		// Fourth-order operator frequency factor
		c := smallInt(1, 20)
		w := smallInt(1, 3)
		w4 := w * w * w * w
		ans := w4 + c
		return generator.Problem{
			Question: fmt.Sprintf("Para a equação diferencial de quarta ordem \\(y^{(4)} + %dy = f(t)\\), a transformada de Fourier fornece \\((\\omega^4 + %d)\\hat{y}(\\omega) = \\hat{f}(\\omega)\\). Avalie \\(\\omega^4 + %d\\) em \\(\\omega = %d\\).", c, c, c, w),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf(
				"Como \\((i\\omega)^4 = i^4 \\omega^4 = \\omega^4\\), o multiplicador do operador é \\(\\omega^4 + %d\\). Substituindo \\(\\omega = %d\\), obtemos \\(%d^4 + %d = %d + %d = %d\\).",
				c, w, w, c, w4, c, ans,
			),
		}

	default:
		// Plancherel total energy
		energy := smallInt(5, 50)
		return generator.Problem{
			Question: fmt.Sprintf("Um sinal \\(y(t)\\) tem energia total no domínio do tempo \\(\\int_{-\\infty}^\\infty |y(t)|^2 dt = %d\\). Qual é a energia espectral total \\(\\frac{1}{2\\pi}\\int_{-\\infty}^\\infty |\\hat{y}(\\omega)|^2 d\\omega\\)?", energy),
			Answer:   fmt.Sprintf("%d", energy),
			Explanation: fmt.Sprintf(
				"Pelo teorema de Plancherel para a transformada de Fourier, a energia total no domínio do tempo é idêntica à energia total no domínio da frequência: \\(\\frac{1}{2\\pi}\\int_{-\\infty}^\\infty |\\hat{y}(\\omega)|^2 d\\omega = \\int_{-\\infty}^\\infty |y(t)|^2 dt = %d\\).",
				energy,
			),
		}
	}
}

type bifurcationGen struct{}

func (g *bifurcationGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := rand.Intn(5)
	switch mode {
	case 0:
		// Real equilibria count for pitchfork bifurcation x' = mu*x - x^3
		mus := []int{-4, -3, -2, -1, 1, 2, 3, 5}
		mu := mus[rand.Intn(len(mus))]
		count := 1
		reason := fmt.Sprintf("Como \\(\\mu = %d < 0\\), a equação \\(x(\\mu - x^2) = 0\\) tem apenas a origem \\(x = 0\\) como solução real (1 equilíbrio real).", mu)
		if mu > 0 {
			count = 3
			reason = fmt.Sprintf("Como \\(\\mu = %d > 0\\), a equação \\(x(\\mu - x^2) = 0\\) fornece três equilíbrios reais em \\(x = 0\\) e \\(x = \\pm\\sqrt{%d}\\).", mu, mu)
		}
		return generator.Problem{
			Question: fmt.Sprintf("Para o sistema de bifurcação de forquilha \\(x' = %dx - x^3\\), quantos pontos de equilíbrio reais existem?", mu),
			Answer:   fmt.Sprintf("%d", count),
			Explanation: fmt.Sprintf(
				"Fazendo \\(x' = x(%d - x^2) = 0\\), obtemos os equilíbrios. %s",
				mu, reason,
			),
		}

	case 1:
		// Non-zero equilibrium point in transcritical bifurcation x' = ax - x^2
		a := smallInt(2, 6+int(ctx.Difficulty*4))
		return generator.Problem{
			Question: fmt.Sprintf("No sistema de bifurcação transcrítica \\(x' = %dx - x^2\\), encontre o valor do ponto de equilíbrio não nulo \\(x^*\\).", a),
			Answer:   fmt.Sprintf("%d", a),
			Explanation: fmt.Sprintf(
				"Fatorando \\(x' = x(%d - x) = 0\\), obtemos o equilíbrio trivial \\(x = 0\\) e o ramo não nulo \\(x^* = %d\\).",
				a, a,
			),
		}

	case 2:
		// Linearized derivative at the non-zero equilibrium of transcritical flow
		a := smallInt(2, 6+int(ctx.Difficulty*4))
		return generator.Problem{
			Question: fmt.Sprintf("Para o fluxo transcrítico \\(x' = %dx - x^2\\), avalie a derivada linearizada \\(f'(x^*)\\) no equilíbrio não nulo \\(x^* = %d\\).", a, a),
			Answer:   fmt.Sprintf("%d", -a),
			Explanation: fmt.Sprintf(
				"A função de fluxo \\(f(x) = %dx - x^2\\) tem derivada \\(f'(x) = %d - 2x\\). Em \\(x^* = %d\\), \\(f'(%d) = %d - 2(%d) = %d\\). A derivada negativa indica troca de estabilidade.",
				a, a, a, a, a, a, -a,
			),
		}

	case 3:
		// Critical saddle-node parameter r_c for x' = r + 2kx - x^2
		k := smallInt(1, 5)
		twoK := 2 * k
		rc := -(k * k)
		return generator.Problem{
			Question: fmt.Sprintf("Em que valor crítico do parâmetro \\(r_c\\) ocorre uma bifurcação sela-nó para \\(x' = r + %dx - x^2\\)?", twoK),
			Answer:   fmt.Sprintf("%d", rc),
			Explanation: fmt.Sprintf(
				"Reescrevendo \\(f(x) = r + %dx - x^2 = r + %d - (x - %d)^2\\), os equilíbrios satisfazem \\((x - %d)^2 = r + %d\\). Soluções reais aparecem quando o discriminante \\(r + %d = 0\\), resultando no parâmetro crítico \\(r_c = %d\\).",
				twoK, k*k, k, k, k*k, k*k, rc,
			),
		}

	default:
		// Squared amplitude of non-trivial equilibria in pitchfork bifurcation
		k := smallInt(2, 9)
		return generator.Problem{
			Question: fmt.Sprintf("Na bifurcação de forquilha supercrítica \\(x' = %dx - x^3\\), qual é o quadrado do módulo \\((x^*)^2\\) dos pontos de equilíbrio não triviais?", k),
			Answer:   fmt.Sprintf("%d", k),
			Explanation: fmt.Sprintf(
				"Fazendo \\(x' = x(%d - x^2) = 0\\) para equilíbrios não nulos, obtemos \\(x^2 = %d\\). Portanto, \\((x^*)^2 = %d\\).",
				k, k, k,
			),
		}
	}
}

type waveGen struct{}

func (g *waveGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := rand.Intn(5)
	switch mode {
	case 0:
		// Propagation speed c from u_tt = c^2 u_xx
		c := smallInt(2, 6+int(ctx.Difficulty*4))
		c2 := c * c
		return generator.Problem{
			Question: fmt.Sprintf("Para a equação da onda unidimensional \\(u_{tt} = %du_{xx}\\), qual é a velocidade de propagação \\(c > 0\\) das perturbações de onda viajante?", c2),
			Answer:   fmt.Sprintf("%d", c),
			Explanation: fmt.Sprintf(
				"A equação da onda é escrita como \\(u_{tt} = c^2 u_{xx}\\). Fazendo \\(c^2 = %d\\), obtemos a velocidade de onda positiva \\(c = \\sqrt{%d} = %d\\).",
				c2, c2, c,
			),
		}

	case 1:
		// d'Alembert with quadratic initial displacement u(x, 0) = x^2 and u_t(x, 0) = 0
		c := smallInt(1, 3)
		x0 := smallInt(1, 5)
		t0 := smallInt(1, 4)
		ans := x0*x0 + c*c*t0*t0
		return generator.Problem{
			Question: fmt.Sprintf("Considere a equação da onda \\(u_{tt} = %du_{xx}\\) com condições iniciais \\(u(x, 0) = x^2\\) e \\(u_t(x, 0) = 0\\). Avalie \\(u(%d, %d)\\).", c*c, x0, t0),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf(
				"Pela fórmula de d'Alembert com velocidade inicial nula, \\(u(x, t) = \\frac{1}{2}[(x - %dt)^2 + (x + %dt)^2] = x^2 + %dt^2\\). Substituindo \\((x, t) = (%d, %d)\\), obtemos \\(u(%d, %d) = %d^2 + %d(%d^2) = %d + %d = %d\\).",
				c, c, c*c, x0, t0, x0, t0, x0, c*c, t0, x0*x0, c*c*t0*t0, ans,
			),
		}

	case 2:
		// Constant initial velocity u_t(x, 0) = v0 and u(x, 0) = 0
		c := smallInt(1, 4)
		v0 := smallInt(2, 7)
		x0 := smallInt(1, 8)
		t0 := smallInt(1, 5)
		ans := v0 * t0
		return generator.Problem{
			Question: fmt.Sprintf("Considere a equação da onda \\(u_{tt} = %du_{xx}\\) com condições iniciais \\(u(x, 0) = 0\\) e velocidade inicial constante \\(u_t(x, 0) = %d\\). Avalie \\(u(%d, %d)\\).", c*c, v0, x0, t0),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf(
				"Aplicando a integral de velocidade de d'Alembert: \\(u(x, t) = \\frac{1}{2(%d)}\\int_{x - %dt}^{x + %dt} %d\\,ds = \\frac{%d}{2(%d)}(2 \\cdot %dt) = %dt\\). Em \\(t = %d\\), \\(u(%d, %d) = %d \\cdot %d = %d\\).",
				c, c, c, v0, v0, c, c, v0, t0, x0, t0, v0, t0, ans,
			),
		}

	case 3:
		// Length of domain of dependence interval [x - ct, x + ct]
		c := smallInt(2, 5)
		t0 := smallInt(2, 5)
		length := 2 * c * t0
		return generator.Problem{
			Question: fmt.Sprintf("Para a equação da onda \\(u_{tt} = %du_{xx}\\), qual é o comprimento do intervalo do domínio de dependência \\([x - ct, x + ct]\\) no eixo inicial no instante \\(t = %d\\)?", c*c, t0),
			Answer:   fmt.Sprintf("%d", length),
			Explanation: fmt.Sprintf(
				"O domínio de dependência na reta \\(t = 0\\) para um ponto \\((x, t)\\) é o intervalo \\([x - ct, x + ct]\\). Com velocidade de onda \\(c = %d\\) e tempo \\(t = %d\\), o comprimento desse intervalo é \\(2ct = 2(%d)(%d) = %d\\).",
				c, t0, c, t0, length,
			),
		}

	default:
		// Linear initial displacement u(x, 0) = mx + k and u_t(x, 0) = 0
		c := smallInt(1, 4)
		m := smallInt(2, 5)
		k := smallInt(1, 9)
		x0 := smallInt(1, 8)
		t0 := smallInt(1, 4)
		ans := m*x0 + k
		return generator.Problem{
			Question: fmt.Sprintf("Considere a equação da onda \\(u_{tt} = %du_{xx}\\) com condições iniciais \\(u(x, 0) = %dx + %d\\) e \\(u_t(x, 0) = 0\\). Avalie \\(u(%d, %d)\\).", c*c, m, k, x0, t0),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf(
				"Usando a fórmula de d'Alembert com velocidade inicial nula, obtemos \\(u(x, t) = \\frac{1}{2}[(%d(x - %dt) + %d) + (%d(x + %dt) + %d)] = %dx + %d\\). Em \\((x, t) = (%d, %d)\\), \\(u(%d, %d) = %d(%d) + %d = %d\\).",
				m, c, k, m, c, k, m, k, x0, t0, x0, t0, m, x0, k, ans,
			),
		}
	}
}

type heatGen struct{}

func (g *heatGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := rand.Intn(5)
	switch mode {
	case 0:
		// Spatial Dirichlet eigenvalue lambda_n on [0, pi]
		n := smallInt(1, 5+int(ctx.Difficulty*4))
		ans := n * n
		return generator.Problem{
			Question: fmt.Sprintf("Para a equação do calor no domínio espacial \\([0, \\pi]\\) com condições de contorno de Dirichlet \\(u(0, t) = u(\\pi, t) = 0\\), qual é o autovalor espacial \\(\\lambda_%d\\) correspondente à autofunção \\(\\sin(%dx)\\)?", n, n),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf(
				"O problema de autovalores espacial é \\(X'' + \\lambda X = 0\\) com \\(X(0) = X(\\pi) = 0\\). As autofunções são \\(X_n(x) = \\sin(nx)\\) com autovalores \\(\\lambda_n = n^2\\). Para \\(n = %d\\), \\(\\lambda_%d = %d^2 = %d\\).",
				n, n, n, ans,
			),
		}

	case 1:
		// Temporal decay rate beta = alpha * lambda_n
		alpha := smallInt(1, 5)
		n := smallInt(1, 4)
		lambda := n * n
		beta := alpha * lambda
		return generator.Problem{
			Question: fmt.Sprintf("Para a equação de difusão \\(u_t = %du_{xx}\\) em \\([0, \\pi]\\) com extremidades de Dirichlet, qual é a taxa de decaimento exponencial \\(\\beta\\) no fator temporal \\(e^{-\\beta t}\\) para o modo harmônico \\(n = %d\\)?", alpha, n),
			Answer:   fmt.Sprintf("%d", beta),
			Explanation: fmt.Sprintf(
				"A separação de variáveis fornece \\(T'(t) = -\\alpha \\lambda_n T(t)\\). Em \\([0, \\pi]\\), o autovalor espacial \\(n = %d\\) é \\(\\lambda_%d = %d^2 = %d\\). A taxa de decaimento é \\(\\beta = %d \\cdot %d = %d\\).",
				n, n, n, lambda, alpha, lambda, beta,
			),
		}

	case 2:
		// Steady-state linear temperature profile
		L := smallInt(2, 8)
		T0 := smallInt(0, 30)
		s := smallInt(2, 6)
		TL := T0 + s*L
		x0 := smallInt(1, L-1)
		ans := T0 + s*x0
		return generator.Problem{
			Question: fmt.Sprintf("Uma barra condutora de comprimento \\(L = %d\\) satisfaz a equação de regime estacionário \\(u_{xx} = 0\\) com temperaturas de contorno \\(u(0) = %d\\) e \\(u(%d) = %d\\). Avalie a temperatura \\(u(%d)\\).", L, T0, L, TL, x0),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf(
				"A distribuição de calor em regime estacionário satisfaz \\(u_{xx} = 0\\), produzindo o perfil linear \\(u(x) = T_0 + \\frac{T_L - T_0}{L}x = %d + \\frac{%d - %d}{%d}x = %d + %dx\\). Em \\(x = %d\\), \\(u(%d) = %d + %d(%d) = %d\\).",
				T0, TL, T0, L, T0, s, x0, x0, T0, s, x0, ans,
			),
		}

	case 3:
		// Count of interior nodal points
		n := smallInt(2, 8)
		nodalCount := n - 1
		return generator.Problem{
			Question: fmt.Sprintf("Quantos pontos nodais interiores (coordenadas onde \\(u(x, t) = 0\\) estritamente dentro do intervalo aberto \\(0 < x < \\pi\\)) possui o harmônico espacial \\(\\sin(%dx)\\)?", n),
			Answer:   fmt.Sprintf("%d", nodalCount),
			Explanation: fmt.Sprintf(
				"A autofunção \\(\\sin(%dx) = 0\\) ocorre quando \\(%dx = k\\pi\\) para \\(k\\) inteiro. Dentro do domínio aberto \\(0 < x < \\pi\\), os índices válidos são \\(k = 1, 2, \\dots, %d\\). Há %d pontos nodais interiores.",
				n, n, nodalCount, nodalCount,
			),
		}

	default:
		// Maximum principle bound
		L := smallInt(2, 8)
		tMax := smallInt(5, 15)
		M := smallInt(40, 95)
		return generator.Problem{
			Question: fmt.Sprintf("Um processo de difusão de calor na região \\([0, %d] \\times [0, %d]\\) tem temperaturas limitadas por \\(M = %d\\) ao longo das fronteiras inicial e espacial. Pelo princípio do máximo, qual é a temperatura máxima possível no interior?", L, tMax, M),
			Answer:   fmt.Sprintf("%d", M),
			Explanation: fmt.Sprintf(
				"Pelo princípio do máximo fraco para equações parabólicas, o máximo de \\(u(x, t)\\) em um domínio do espaço-tempo é atingido na fronteira parabólica. Portanto, a temperatura máxima no interior não pode exceder o limite superior de contorno de %d.",
				M,
			),
		}
	}
}

type greenFunctionGen struct{}

func (g *greenFunctionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := rand.Intn(5)
	switch mode {
	case 0:
		// Scaled Green's function L * G(x, xi) = min(x, xi) * (L - max(x, xi))
		L := smallInt(6, 12)
		x := smallInt(1, L-1)
		xi := smallInt(1, L-1)
		mn := x
		mx := xi
		if xi < x {
			mn = xi
			mx = x
		}
		ans := mn * (L - mx)
		return generator.Problem{
			Question: fmt.Sprintf("Para o problema de contorno \\(-y'' = f(x)\\) em \\([0, %d]\\) com condições de Dirichlet \\(y(0) = y(%d) = 0\\), a função de Green satisfaz \\(L \\cdot G(x, \\xi) = \\min(x, \\xi)(L - \\max(x, \\xi))\\). Avalie a quantidade inteira \\(%d \\cdot G(%d, %d)\\).", L, L, L, x, xi),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf(
				"Para \\(-y'' = f(x)\\) em \\([0, %d]\\), \\(G(x, \\xi) = \\frac{\\min(x, \\xi)(%d - \\max(x, \\xi))}{%d}\\). Com \\(x = %d\\) e \\(\\xi = %d\\), o mínimo é %d e o máximo é %d. Assim, \\(%d \\cdot G(%d, %d) = %d(%d - %d) = %d \\cdot %d = %d\\).",
				L, L, L, x, xi, mn, mx, L, x, xi, mn, L, mx, mn, L-mx, ans,
			),
		}

	case 1:
		// Derivative jump discontinuity magnitude
		return generator.Problem{
			Question:    "Para o operador diferencial \\(L[y] = y''\\) regido por \\(y''(x) = \\delta(x - \\xi)\\), qual é a magnitude da descontinuidade de salto \\(\\left|\\left.\\frac{dG}{dx}\\right|_{x=\\xi^+} - \\left.\\frac{dG}{dx}\\right|_{x=\\xi^-}\\right|\\) através da fonte pontual \\(x = \\xi\\)?",
			Answer:      "1",
			Explanation: "Integrando a equação \\(G''(x, \\xi) = \\delta(x - \\xi)\\) no intervalo infinitesimal \\((\\xi - \\epsilon, \\xi + \\epsilon)\\) obtém-se \\(G'(\\xi^+) - G'(\\xi^-) = \\int_{\\xi-\\epsilon}^{\\xi+\\epsilon} \\delta(x-\\xi)\\,dx = 1\\). A magnitude do salto é exatamente 1.",
		}

	case 2:
		// Midpoint deflection under constant load: y(m) = c * m^2
		m := smallInt(1, 4)
		L := 2 * m
		c := smallInt(1, 5)
		k := 2 * c
		ans := c * m * m
		return generator.Problem{
			Question: fmt.Sprintf("Uma haste estrutural regida por \\(-y'' = %d\\) em \\([0, %d]\\) com valores de contorno \\(y(0) = y(%d) = 0\\) tem deflexão dada por \\(y(x) = \\int_0^{%d} G(x, \\xi)(%d)\\,d\\xi\\). Avalie a deflexão no ponto médio \\(y(%d)\\).", k, L, L, L, k, m),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf(
				"Integrando \\(-y'' = %d\\) duas vezes com \\(y(0) = y(%d) = 0\\) obtém-se \\(y(x) = \\frac{%d}{2}x(%d - x) = %d x(%d - x)\\). Avaliando no ponto médio \\(x = %d\\) resulta \\(y(%d) = %d(%d)(%d - %d) = %d(%d)(%d) = %d\\).",
				k, L, k, L, c, L, m, m, c, m, L, m, c, m, m, ans,
			),
		}

	case 3:
		// First-order causal impulse jump
		a := smallInt(1, 5)
		k := smallInt(2, 9)
		t0 := smallInt(1, 5)
		return generator.Problem{
			Question: fmt.Sprintf("Para o sistema de relaxação \\(y' + %dy = %d \\delta(t - %d)\\) com estado inicial de repouso \\(y(0) = 0\\), qual é o valor da resposta \\(y(%d^+)\\) imediatamente após o impulso?", a, k, t0, t0),
			Answer:   fmt.Sprintf("%d", k),
			Explanation: fmt.Sprintf(
				"Integrando \\(y' + %dy = %d\\delta(t - %d)\\) através do impulso obtém-se um salto de \\(y(%d^+) - y(%d^-) = %d\\). Como o sistema está inicialmente em repouso com \\(y(%d^-) = 0\\), o estado pós-impulso é \\(y(%d^+) = %d\\).",
				a, k, t0, t0, t0, k, t0, t0, k,
			),
		}

	default:
		// Self-adjoint reciprocity relation
		x1 := smallInt(1, 4)
		xi1 := smallInt(5, 9)
		val := smallInt(2, 25)
		return generator.Problem{
			Question: fmt.Sprintf("Um problema de contorno auto-adjunto tem função de Green simétrica \\(G(x, \\xi)\\). Se \\(G(%d, %d) = %d\\), qual é o valor de \\(G(%d, %d)\\)?", x1, xi1, val, xi1, x1),
			Answer:   fmt.Sprintf("%d", val),
			Explanation: fmt.Sprintf(
				"Pelo teorema da reciprocidade para operadores diferenciais auto-adjuntos, a função de Green é simétrica: \\(G(x, \\xi) = G(\\xi, x)\\). Portanto, \\(G(%d, %d) = G(%d, %d) = %d\\).",
				xi1, x1, x1, xi1, val,
			),
		}
	}
}

type sturmLiouvilleGen struct{}

func (g *sturmLiouvilleGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := rand.Intn(5)
	switch mode {
	case 0:
		// Dirichlet eigenvalues lambda_n = n^2 on [0, pi]
		n := smallInt(1, 5+int(ctx.Difficulty*4))
		ans := n * n
		return generator.Problem{
			Question: fmt.Sprintf("Para o problema regular de autovalores de Sturm-Liouville \\(-y'' = \\lambda y\\) em \\([0, \\pi]\\) com condições de contorno de Dirichlet \\(y(0) = y(\\pi) = 0\\), qual é o autovalor \\(\\lambda_%d\\)?", n),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf(
				"As autofunções são \\(y_n(x) = \\sin(nx)\\), resultando nos autovalores \\(\\lambda_n = n^2\\). Para o modo harmônico \\(n = %d\\), \\(\\lambda_%d = %d^2 = %d\\).",
				n, n, n, ans,
			),
		}

	case 1:
		// Neumann boundary condition principal eigenvalue lambda_0 = 0
		return generator.Problem{
			Question:    "Para o problema regular de Sturm-Liouville \\(-y'' = \\lambda y\\) em \\([0, \\pi]\\) com condições de contorno homogêneas de Neumann \\(y'(0) = y'(\\pi) = 0\\), qual é o autovalor principal (o menor) \\(\\lambda_0\\)?",
			Answer:      "0",
			Explanation: "Com condições de contorno de Neumann \\(y'(0) = y'(\\pi) = 0\\), a função constante \\(y_0(x) = 1\\) satisfaz \\(-y_0'' = 0 = 0 \\cdot y_0\\), fornecendo o menor autovalor \\(\\lambda_0 = 0\\).",
		}

	case 2:
		// Orthogonality integral between distinct eigenfunctions
		m := smallInt(1, 4)
		n := m + smallInt(1, 4)
		return generator.Problem{
			Question: fmt.Sprintf("Duas autofunções distintas \\(y_{%d}(x) = \\sin(%dx)\\) e \\(y_{%d}(x) = \\sin(%dx)\\) resolvem o problema de Sturm-Liouville em \\([0, \\pi]\\) com peso unitário. Avalie a integral do produto interno \\(\\int_0^\\pi \\sin(%dx)\\sin(%dx)\\,dx\\).", m, m, n, n, m, n),
			Answer:   "0",
			Explanation: fmt.Sprintf(
				"Autofunções correspondentes a autovalores distintos de um problema regular auto-adjunto de Sturm-Liouville são estritamente ortogonais em relação à função peso: \\(\\int_0^\\pi \\sin(%dx)\\sin(%dx)\\,dx = 0\\).",
				m, n,
			),
		}

	case 3:
		// Sturm oscillation theorem: interior zeros count n - 1
		n := smallInt(2, 9)
		zeros := n - 1
		return generator.Problem{
			Question: fmt.Sprintf("Pelo teorema da oscilação de Sturm, quantos zeros interiores no intervalo aberto \\((0, \\pi)\\) possui a \\(n = %d\\)-ésima autofunção de um problema regular de Sturm-Liouville?", n),
			Answer:   fmt.Sprintf("%d", zeros),
			Explanation: fmt.Sprintf(
				"O teorema da oscilação de Sturm estabelece que a autofunção correspondente ao \\(n\\)-ésimo autovalor (ordenados \\(\\lambda_1 < \\lambda_2 < \\dots\\)) tem exatamente \\(n - 1\\) zeros no interior do domínio. Para \\(n = %d\\), há \\(%d - 1 = %d\\) zeros interiores.",
				n, n, zeros,
			),
		}

	default:
		// Scaled interval Dirichlet eigenvalue lambda_1 = k^2
		k := smallInt(2, 6)
		ans := k * k
		return generator.Problem{
			Question: fmt.Sprintf("Para o problema de Sturm-Liouville de Dirichlet \\(-y'' = \\lambda y\\) no intervalo \\([0, \\pi/%d]\\) com \\(y(0) = y(\\pi/%d) = 0\\), qual é o primeiro autovalor \\(\\lambda_1\\)?", k, k),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf(
				"A condição de contorno \\(y(\\pi/%d) = \\sin(\\sqrt{\\lambda}\\pi/%d) = 0\\) exige \\(\\sqrt{\\lambda}\\pi/%d = n\\pi\\), resultando em \\(\\sqrt{\\lambda} = n(%d)\\). Para \\(n = 1\\), \\(\\lambda_1 = %d^2 = %d\\).",
				k, k, k, k, k, ans,
			),
		}
	}
}

type boundaryValueGen struct{}

func (g *boundaryValueGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := rand.Intn(5)
	switch mode {
	case 0:
		// Linear BVP y'' = 0 on [0, L] with y(0) = y0, y(L) = yL
		L := smallInt(2, 6)
		y0 := smallInt(1, 10)
		m := smallInt(1, 5)
		yL := y0 + m*L
		x0 := smallInt(1, L-1)
		ans := y0 + m*x0
		return generator.Problem{
			Question: fmt.Sprintf("Considere o problema de contorno de dois pontos \\(y'' = 0\\) em \\([0, %d]\\) com valores de contorno \\(y(0) = %d\\) e \\(y(%d) = %d\\). Avalie \\(y(%d)\\).", L, y0, L, yL, x0),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf(
				"Integrando \\(y'' = 0\\) duas vezes obtém-se a solução linear \\(y(x) = C_1 x + C_2\\). De \\(y(0) = %d\\), \\(C_2 = %d\\). De \\(y(%d) = %d\\), \\(C_1(%d) + %d = %d\\), resultando em \\(C_1 = %d\\). Assim, \\(y(x) = %dx + %d\\). Em \\(x = %d\\), \\(y(%d) = %d(%d) + %d = %d\\).",
				y0, y0, L, yL, L, y0, yL, m, m, y0, x0, x0, m, x0, y0, ans,
			),
		}

	case 1:
		// Nonhomogeneous BVP y'' = 2c on [0, 2m] with y(0) = y(2m) = 0
		m := smallInt(1, 4)
		L := 2 * m
		c := smallInt(1, 5)
		k := 2 * c
		ans := -c * m * m
		return generator.Problem{
			Question: fmt.Sprintf("Para o problema de contorno de dois pontos \\(y'' = %d\\) em \\([0, %d]\\) com condições de Dirichlet \\(y(0) = y(%d) = 0\\), avalie o valor no ponto médio \\(y(%d)\\).", k, L, L, m),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf(
				"Integrando \\(y'' = %d\\) obtém-se \\(y(x) = %d x^2 + C_1 x + C_2\\). De \\(y(0) = 0\\), \\(C_2 = 0\\). De \\(y(%d) = 0\\), \\(%d(%d^2) + C_1(%d) = 0\\), resultando em \\(C_1 = -%d(%d) = -%d\\). Assim, \\(y(x) = %d x(x - %d)\\). Em \\(x = %d\\), \\(y(%d) = %d(%d)(%d - %d) = %d\\).",
				k, c, L, c, L, L, c, L, c*L, c, L, m, m, c, m, m, L, ans,
			),
		}

	case 2:
		// Resonant frequency non-uniqueness mode omega = n
		n := smallInt(1, 8)
		return generator.Problem{
			Question: fmt.Sprintf("Para qual inteiro positivo \\(\\omega > 0\\) o problema de contorno \\(y'' + \\omega^2 y = 0\\) em \\([0, \\pi]\\) com \\(y(0) = y(\\pi) = 0\\) possui soluções não triviais para o modo harmônico \\(n = %d\\)?", n),
			Answer:   fmt.Sprintf("%d", n),
			Explanation: fmt.Sprintf(
				"A solução geral é \\(y(x) = A\\cos(\\omega x) + B\\sin(\\omega x)\\). A condição de contorno \\(y(0) = 0\\) impõe \\(A = 0\\). Então \\(y(\\pi) = B\\sin(\\omega\\pi) = 0\\) exige \\(\\omega\\pi = n\\pi\\) para soluções não nulas. Assim, \\(\\omega = n = %d\\).",
				n,
			),
		}

	case 3:
		// Mixed Dirichlet/Neumann BVP y(0) = y0 and y'(L) = s
		s := smallInt(2, 6)
		y0 := smallInt(1, 9)
		L := smallInt(3, 8)
		x0 := smallInt(1, L-1)
		ans := s*x0 + y0
		return generator.Problem{
			Question: fmt.Sprintf("Considere o problema de contorno misto \\(y'' = 0\\) em \\([0, %d]\\) com condição de Dirichlet \\(y(0) = %d\\) e condição de Neumann \\(y'(%d) = %d\\). Avalie \\(y(%d)\\).", L, y0, L, s, x0),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf(
				"Integrando \\(y'' = 0\\) obtém-se \\(y'(x) = C_1\\). De \\(y'(%d) = %d\\), \\(C_1 = %d\\). Integrando novamente obtém-se \\(y(x) = %dx + C_2\\). Com \\(y(0) = %d\\), \\(C_2 = %d\\). Assim, \\(y(x) = %dx + %d\\). Em \\(x = %d\\), \\(y(%d) = %d(%d) + %d = %d\\).",
				L, s, s, s, y0, y0, s, y0, x0, x0, s, x0, y0, ans,
			),
		}

	default:
		// Positive definite BVP solution count = 1
		k2 := smallInt(1, 9)
		return generator.Problem{
			Question: fmt.Sprintf("Para o problema de contorno homogêneo \\(y'' - %dy = 0\\) em \\([0, 1]\\) com condições de contorno \\(y(0) = 0\\) e \\(y(1) = 0\\), quantas soluções existem?", k2),
			Answer:   "1",
			Explanation: fmt.Sprintf(
				"Como o operador \\(-y'' + %dy\\) é estritamente positivo definido, o problema de contorno tem núcleo trivial. A única solução é a solução nula \\(y(x) = 0\\), ou seja, existe exatamente 1 solução.",
				k2,
			),
		}
	}
}

type lyapunovGen struct{}

func (g *lyapunovGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := rand.Intn(5)
	switch mode {
	case 0:
		// 1D orbital derivative dot(V) = -2 k x^2
		k := smallInt(1, 5)
		x0 := smallInt(1, 4)
		ans := -2 * k * x0 * x0
		return generator.Problem{
			Question: fmt.Sprintf("Para o sistema dinâmico \\(x' = -%dx\\) com função de Lyapunov candidata \\(V(x) = x^2\\), avalie a derivada temporal orbital \\(\\dot{V}(%d)\\).", k, x0),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf(
				"A derivada orbital é \\(\\dot{V}(x) = \\frac{dV}{dx}x' = 2x(-%dx) = -%dx^2\\). Avaliando em \\(x = %d\\) obtém-se \\(\\dot{V}(%d) = -%d(%d^2) = -%d(%d) = %d\\).",
				k, 2*k, x0, x0, 2*k, x0, 2*k, x0*x0, ans,
			),
		}

	case 1:
		// 2D linear system orbital derivative dot(V)
		a := smallInt(1, 4)
		b := smallInt(1, 4)
		x0 := smallInt(1, 3)
		y0 := smallInt(1, 3)
		ans := -2*a*x0*x0 - 2*b*y0*y0
		return generator.Problem{
			Question: fmt.Sprintf("Para o sistema linear 2D \\(x' = -%dx\\) e \\(y' = -%dy\\) com função de Lyapunov \\(V(x, y) = x^2 + y^2\\), avalie a derivada temporal orbital \\(\\dot{V}(%d, %d)\\).", a, b, x0, y0),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf(
				"A derivada temporal orbital é \\(\\dot{V} = \\nabla V \\cdot (x', y') = 2x(-%dx) + 2y(-%dy) = -%dx^2 - %dy^2\\). Substituindo \\((x, y) = (%d, %d)\\) obtém-se \\(\\dot{V}(%d, %d) = -%d(%d^2) - %d(%d^2) = -%d(%d) - %d(%d) = %d\\).",
				a, b, 2*a, 2*b, x0, y0, x0, y0, 2*a, x0, 2*b, y0, 2*a, x0*x0, 2*b, y0*y0, ans,
			),
		}

	case 2:
		// Basin radius r where dot(V) < 0 for x' = -a*x + b*x^3
		b := smallInt(1, 3)
		r := smallInt(2, 5)
		a := b * r * r
		return generator.Problem{
			Question: fmt.Sprintf("Para o sistema não linear \\(x' = -%dx + %dx^3\\) com função de Lyapunov \\(V(x) = x^2\\), a origem é estritamente assintoticamente estável no intervalo aberto simétrico \\((-r, r)\\) onde \\(\\dot{V}(x) < 0\\) para \\(x \\ne 0\\). Qual é o raio positivo \\(r > 0\\)?", a, b),
			Answer:   fmt.Sprintf("%d", r),
			Explanation: fmt.Sprintf(
				"A derivada orbital é \\(\\dot{V}(x) = 2x(-%dx + %dx^3) = 2x^2(%dx^2 - %d)\\). Para \\(x \\ne 0\\), a negatividade estrita \\(\\dot{V}(x) < 0\\) exige \\(%dx^2 - %d < 0\\), o que simplifica para \\(x^2 < %d\\), ou \\(|x| < %d\\). Assim, o raio da bacia é \\(r = %d\\).",
				a, b, b, a, b, a, r*r, r, r,
			),
		}

	case 3:
		// Quadratic Lyapunov energy evaluation V(x0, y0) = a*x0^2 + b*y0^2
		a := smallInt(1, 5)
		b := smallInt(1, 5)
		x0 := smallInt(1, 4)
		y0 := smallInt(1, 4)
		ans := a*x0*x0 + b*y0*y0
		return generator.Problem{
			Question: fmt.Sprintf("Dada a função de energia de Lyapunov definida positiva \\(V(x, y) = %dx^2 + %dy^2\\), avalie o nível de energia \\(V(%d, %d)\\).", a, b, x0, y0),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf(
				"Substituindo as coordenadas \\((x, y) = (%d, %d)\\) na forma quadrática, obtém-se \\(V(%d, %d) = %d(%d^2) + %d(%d^2) = %d(%d) + %d(%d) = %d + %d = %d\\).",
				x0, y0, x0, y0, a, x0, b, y0, a, x0*x0, b, y0*y0, a*x0*x0, b*y0*y0, ans,
			),
		}

	default:
		// Conservative Hamiltonian oscillator dot(E) = 0
		k := smallInt(2, 9)
		x0 := smallInt(1, 5)
		y0 := smallInt(1, 5)
		return generator.Problem{
			Question: fmt.Sprintf("Para o oscilador harmônico não amortecido \\(x' = y\\) e \\(y' = -%dx\\) com energia mecânica total \\(E(x, y) = \\frac{%d}{2}x^2 + \\frac{1}{2}y^2\\), avalie a derivada temporal orbital \\(\\dot{E}(%d, %d)\\).", k, k, x0, y0),
			Answer:   "0",
			Explanation: fmt.Sprintf(
				"Calculando a derivada orbital ao longo das trajetórias: \\(\\dot{E} = \\frac{\\partial E}{\\partial x}x' + \\frac{\\partial E}{\\partial y}y' = (%dx)(y) + (y)(-%dx) = %dxy - %dxy = 0\\). A energia total é conservada ao longo das órbitas, logo \\(\\dot{E} = 0\\).",
				k, k, k, k,
			),
		}
	}
}

type laplaceEqGen struct{}

func (g *laplaceEqGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := rand.Intn(5)
	switch mode {
	case 0:
		// Mean Value Property at circle center
		R := smallInt(2, 6)
		x0 := smallInt(1, 5)
		y0 := smallInt(1, 5)
		v := smallInt(3, 25)
		return generator.Problem{
			Question: fmt.Sprintf("Uma função \\(u(x, y)\\) é harmônica em um disco de raio \\(R = %d\\) centrado em \\((%d, %d)\\). Se seu valor médio na fronteira satisfaz \\(\\frac{1}{2\\pi R}\\oint_{\\partial B} u\\,ds = %d\\), qual é o valor no centro \\(u(%d, %d)\\)?", R, x0, y0, v, x0, y0),
			Answer:   fmt.Sprintf("%d", v),
			Explanation: fmt.Sprintf(
				"Pela propriedade do valor médio de Gauss para funções harmônicas, o valor no centro de um disco é igual à média sobre sua circunferência de fronteira: \\(u(%d, %d) = \\frac{1}{2\\pi R}\\oint_{\\partial B} u\\,ds = %d\\).",
				x0, y0, v,
			),
		}

	case 1:
		// Harmonic cubic polynomial coefficient b for u = a*x^3 + b*x*y^2
		a := smallInt(1, 5)
		b := -3 * a
		return generator.Problem{
			Question: fmt.Sprintf("Para qual coeficiente inteiro \\(b\\) o polinômio \\(u(x, y) = %dx^3 + bx y^2\\) é uma função harmônica (\\(\\Delta u = 0\\))?", a),
			Answer:   fmt.Sprintf("%d", b),
			Explanation: fmt.Sprintf(
				"Calculando as derivadas parciais segundas: \\(u_{xx} = 6(%d)x = %dx\\) e \\(u_{yy} = 2bx\\). Exigindo \\(\\Delta u = u_{xx} + u_{yy} = %dx + 2bx = 0\\), obtém-se \\(2b = -%d\\), logo \\(b = %d\\).",
				a, 6*a, 6*a, 6*a, b,
			),
		}

	case 2:
		// Harmonic polynomial evaluation u(x, y) = x^2 - y^2
		x0 := smallInt(3, 8)
		y0 := smallInt(1, x0-1)
		ans := x0*x0 - y0*y0
		return generator.Problem{
			Question: fmt.Sprintf("Avalie o polinômio harmônico \\(u(x, y) = x^2 - y^2\\) no ponto \\((%d, %d)\\).", x0, y0),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf(
				"O polinômio é harmônico porque \\(\\Delta u = u_{xx} + u_{yy} = 2 - 2 = 0\\). Avaliando em \\((%d, %d)\\), obtém-se \\(u(%d, %d) = %d^2 - %d^2 = %d - %d = %d\\).",
				x0, y0, x0, y0, x0, y0, x0*x0, y0*y0, ans,
			),
		}

	case 3:
		// Elliptic maximum principle interior bound
		M := smallInt(15, 60)
		return generator.Problem{
			Question: fmt.Sprintf("Uma função harmônica \\(u(x, y)\\) no quadrado unitário satisfaz temperaturas de fronteira limitadas por \\(u \\le %d\\). Pelo princípio do máximo, qual é a temperatura máxima possível no centro interior \\((0.5, 0.5)\\)?", M),
			Answer:   fmt.Sprintf("%d", M),
			Explanation: fmt.Sprintf(
				"Pelo princípio do máximo forte para equações elípticas, uma função harmônica não constante atinge seu máximo estritamente na fronteira. Portanto, a temperatura interior não pode exceder o limite superior de fronteira de %d.",
				M,
			),
		}

	default:
		// Total outward normal flux of harmonic function vanishes
		return generator.Problem{
			Question:    "Para uma função harmônica suave \\(u(x, y)\\) em um domínio plano limitado \\(\\Omega\\), avalie o fluxo normal total de fronteira para fora \\(\\oint_{\\partial \\Omega} \\frac{\\partial u}{\\partial n}\\,ds\\).",
			Answer:      "0",
			Explanation: "Pela primeira identidade de Green (o teorema da divergência), \\(\\oint_{\\partial \\Omega} \\frac{\\partial u}{\\partial n}\\,ds = \\iint_\\Omega \\Delta u\\,dA\\). Como \\(u\\) é harmônica (\\(\\Delta u = 0\\)), a integral se anula identicamente, resultando em 0.",
		}
	}
}

type volterraGen struct{}

func (g *volterraGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := rand.Intn(5)
	switch mode {
	case 0:
		// Initial value y(0) = y0
		y0 := smallInt(2, 20)
		c := smallInt(1, 9)
		return generator.Problem{
			Question: fmt.Sprintf("Considere a equação integral de Volterra de segunda espécie \\(y(x) = %d + %dx + \\int_0^x (x - t)y(t)\\,dt\\). Avalie o valor inicial \\(y(0)\\).", y0, c),
			Answer:   fmt.Sprintf("%d", y0),
			Explanation: fmt.Sprintf(
				"Avaliando no limite inferior de integração \\(x = 0\\), a integral definida \\(\\int_0^0 (0 - t)y(t)\\,dt = 0\\). Portanto, \\(y(0) = %d + %d(0) + 0 = %d\\).",
				y0, c, y0,
			),
		}

	case 1:
		// Initial derivative y'(0) = m + c * k
		m := smallInt(1, 8)
		c := smallInt(1, 5)
		k := smallInt(1, 6)
		ans := m + c*k
		return generator.Problem{
			Question: fmt.Sprintf("Para a equação integral de Volterra \\(y(x) = %d + %dx + \\int_0^x %dy(t)\\,dt\\), avalie o valor da derivada \\(y'(0)\\).", k, m, c),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf(
				"Diferenciando ambos os lados em relação a \\(x\\) pela regra integral de Leibniz, obtém-se \\(y'(x) = %d + %dy(x)\\). Avaliando em \\(x = 0\\) com \\(y(0) = %d\\), obtém-se \\(y'(0) = %d + %d(%d) = %d + %d = %d\\).",
				m, c, k, m, c, k, m, c*k, ans,
			),
		}

	case 2:
		// Direct polynomial evaluation (a + c)*x0 + b
		a := smallInt(1, 5)
		b := smallInt(1, 9)
		c := smallInt(1, 5)
		x0 := smallInt(1, 6)
		ans := (a+c)*x0 + b
		return generator.Problem{
			Question: fmt.Sprintf("Para a equação integral \\(y(x) = %dx + %d + \\int_0^x %d\\,dt\\), avalie \\(y(%d)\\).", a, b, c, x0),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf(
				"Avaliando a integral definida, obtém-se \\(\\int_0^x %d\\,dt = %dx\\). Assim, \\(y(x) = %dx + %d + %dx = %dx + %d\\). Substituindo \\(x = %d\\), obtém-se \\(y(%d) = %d(%d) + %d = %d + %d = %d\\).",
				c, c, a, b, c, a+c, b, x0, x0, a+c, x0, b, (a+c)*x0, b, ans,
			),
		}

	case 3:
		// Equivalent ODE growth rate constant a = k
		y0 := smallInt(1, 9)
		k := smallInt(2, 8)
		return generator.Problem{
			Question: fmt.Sprintf("Diferenciar a equação integral de Volterra \\(y(x) = %d + \\int_0^x %dy(t)\\,dt\\) a converte no problema de valor inicial \\(y' = ay\\) com \\(y(0) = %d\\). Qual é o valor do coeficiente \\(a\\)?", y0, k, y0),
			Answer:   fmt.Sprintf("%d", k),
			Explanation: fmt.Sprintf(
				"Pelo teorema fundamental do cálculo, diferenciar \\(y(x) = %d + \\int_0^x %dy(t)\\,dt\\) resulta em \\(y'(x) = %dy(x)\\). Portanto, o coeficiente de crescimento é \\(a = %d\\).",
				y0, k, k, k,
			),
		}

	default:
		// Second derivative y''(0) = c * k
		k := smallInt(2, 7)
		c := smallInt(2, 6)
		ans := c * k
		return generator.Problem{
			Question: fmt.Sprintf("Considere a equação integral de Volterra com núcleo de deslocamento \\(y(x) = %d + \\int_0^x %d(x - t)y(t)\\,dt\\). Avalie a derivada segunda \\(y''(0)\\).", k, c),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf(
				"Diferenciando duas vezes em relação a \\(x\\) pela regra de Leibniz: \\(y'(x) = %d\\int_0^x y(t)\\,dt\\) e \\(y''(x) = %dy(x)\\). Em \\(x = 0\\), a equação integral fornece \\(y(0) = %d\\). Portanto, \\(y''(0) = %dy(0) = %d(%d) = %d\\).",
				c, c, k, c, c, k, ans,
			),
		}
	}
}
