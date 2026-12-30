package calculus

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// Wave 23 adds twenty-three concepts from multivariable analysis, vector
// analysis on manifolds and advanced calculus: the Laplacian and Green
// functions, the heat and wave kernels, separation of variables and
// Sturm-Liouville theory, Legendre and Bessel functions, spherical harmonics,
// the delta function, weak derivatives and Sobolev spaces, weak solutions,
// differential forms, Stokes' theorem on manifolds, de Rham cohomology, the
// Hodge star, Christoffel symbols and the covariant derivative, the Riemann
// tensor and connection forms, the gamma function and the asymptotic expansion
// of the exponential integral.
//
// Every kind draws its operands from a per-ordinal range, answers with an
// integer and publishes every operand in Facts. The answer is always computed
// from those operands, never selected from a table of outputs. The ranges of
// different ordinals are disjoint, so two ordinals can never emit the same
// question even when the random source ignores its seed.

func registerWave23(reg *generator.Registry) {
	for id, kind := range map[string]string{
		"calc.multi.laplace_operator":    "laplace",
		"calc.multi.green_function":      "verde",
		"calc.multi.heat_kernel":         "heat",
		"calc.multi.wave_equation":       "wave",
		"calc.multi.separation":          "separation",
		"calc.multi.sturm_liouville":     "sturm_liouville",
		"calc.multi.legendre":            "legendre",
		"calc.multi.bessel":              "bessel",
		"calc.multi.spherical_harmonics": "spherical",
		"calc.multi.delta":               "delta",
		"calc.multi.weak_derivative":     "weak_derivative",
		"calc.multi.sobolev":             "sobolev",
		"calc.multi.weak_solution":       "weak_solution",
		"calc.vec.form_integral":         "form_integral",
		"calc.vec.stokes_manifold":       "stokes_manifold",
		"calc.vec.de_rham":               "de_rham",
		"calc.vec.hodge_star":            "hodge_star",
		"calc.vec.christoffel":           "christoffel",
		"calc.vec.covariant_derivative":  "covariant_derivative",
		"calc.vec.riemann_tensor":        "riemann_tensor",
		"calc.vec.connection_form":       "connection_form",
		"calc.adv.gamma_function":        "gamma_function",
		"calc.adv.asymptotic":            "asymptotic",
	} {
		reg.Register(id, &w23Gen{kind: kind})
	}
}

type w23Gen struct{ kind string }

func w23N(lo, hi int) int { return lo + rand.Intn(hi-lo+1) }

func w23I(f map[string]string, k string, v int) { f[k] = strconv.Itoa(v) }

func w23P(kp int, q, a, e string, f map[string]string) generator.Problem {
	f["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: e, Facts: f, KPOrdinal: kp}
}

func w23Fact(n int) int {
	p := 1
	for i := 2; i <= n; i++ {
		p *= i
	}
	return p
}

// w23Sign is the parity of n as 1 or -1.
func w23Sign(n int) int {
	if n%2 == 0 {
		return 1
	}
	return -1
}

func (g *w23Gen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "laplace":
		return w23Laplace(kp)
	case "green":
		return w23Green(kp)
	case "heat":
		return w23Heat(kp)
	case "wave":
		return w23Wave(kp)
	case "separation":
		return w23Separation(kp)
	case "sturm_liouville":
		return w23SturmLiouville(kp)
	case "legendre":
		return w23Legendre(kp)
	case "bessel":
		return w23Bessel(kp)
	case "spherical":
		return w23Spherical(kp)
	case "delta":
		return w23Delta(kp)
	case "weak_derivative":
		return w23WeakDerivative(kp)
	case "sobolev":
		return w23Sobolev(kp)
	case "weak_solution":
		return w23WeakSolution(kp)
	case "form_integral":
		return w23FormIntegral(kp)
	case "stokes_manifold":
		return w23StokesManifold(kp)
	case "de_rham":
		return w23DeRham(kp)
	case "hodge_star":
		return w23HodgeStar(kp)
	case "christoffel":
		return w23Christoffel(kp)
	case "covariant_derivative":
		return w23CovariantDerivative(kp)
	case "riemann_tensor":
		return w23RiemannTensor(kp)
	case "connection_form":
		return w23ConnectionForm(kp)
	case "gamma_function":
		return w23GammaFunction(kp)
	default:
		return w23Asymptotic(kp)
	}
}

// w23Laplace differentiates a quadratic twice in each variable. The Laplacian
// is 2a+2b, so the operands grow with the ordinal and the arithmetic does not.
func w23Laplace(kp int) generator.Problem {
	var a, b int
	switch kp {
	case 1:
		a, b = w23N(1, 4), w23N(1, 4)
	case 2:
		a, b = w23N(5, 9), w23N(5, 9)
	default:
		a, b = w23N(10, 15), w23N(10, 15)
	}
	ans := 2*a + 2*b
	f := map[string]string{}
	w23I(f, "a", a)
	w23I(f, "b", b)
	return w23P(kp,
		fmt.Sprintf("Para \\(f(x,y)=%d x^2+%d y^2\\), insira \\(\\Delta f=f_{xx}+f_{yy}\\). (insira um número)", a, b),
		strconv.Itoa(ans),
		fmt.Sprintf("A segunda derivada em x é %d e a segunda derivada em y é %d, então o laplaciano é %d+%d=%d.", 2*a, 2*b, 2*a, 2*b, ans),
		f)
}

// w23Green reports the homogeneity exponent of the fundamental solution. In
// dimension d the m-th power of the Laplacian has exponent 2m-d. The common
// branch is the Laplacian itself, where the exponent is 2-d.
func w23Green(kp int) generator.Problem {
	var d, m int
	switch kp {
	case 1:
		d, m = w23N(2, 4), w23N(1, 2)
	case 2:
		d, m = w23N(5, 7), w23N(2, 3)
	default:
		d, m = w23N(8, 10), w23N(3, 5)
	}
	ans := 2*m - d
	op := "o laplaciano"
	if m > 1 {
		op = fmt.Sprintf("a %d-ésima potência do laplaciano", m)
	}
	f := map[string]string{}
	w23I(f, "d", d)
	w23I(f, "m", m)
	return w23P(kp,
		fmt.Sprintf("Na dimensão \\(d=%d\\), a solução fundamental de %s escala como \\(G\\sim r^p\\). Insira \\(p\\). (insira um número)", d, op),
		strconv.Itoa(ans),
		fmt.Sprintf("Cada fator laplaciano contribui com dois para o expoente, então \\(p=2m-d=2\\cdot %d-%d=%d\\). No expoente zero a solução é logarítmica, e o expoente ainda é registrado como 0.", m, d, ans),
		f)
}

// w23Heat reports the exponent of the prefactor (4*pi*t)^(-d/2) for an even
// dimension, because the answer must be an integer.
func w23Heat(kp int) generator.Problem {
	var d int
	switch kp {
	case 1:
		d = 2 * w23N(1, 5)
	case 2:
		d = 2 * w23N(6, 10)
	default:
		d = 2 * w23N(11, 15)
	}
	ans := -d / 2
	f := map[string]string{}
	w23I(f, "d", d)
	return w23P(kp,
		fmt.Sprintf("Em \\(\\mathbb{R}^{%d}\\) o prefator do núcleo do calor é \\((4\\pi t)^{-d/2}\\). Insira o expoente de \\(4\\pi t\\). (insira um número)", d),
		strconv.Itoa(ans),
		fmt.Sprintf("Com \\(d=%d\\) o expoente é \\(-d/2=-%d/2=%d\\).", d, d, ans),
		f)
}

// w23Wave reads the speed off a wave equation whose squared speed is a
// perfect square, so the answer is an integer.
func w23Wave(kp int) generator.Problem {
	var c int
	switch kp {
	case 1:
		c = w23N(1, 5)
	case 2:
		c = w23N(6, 10)
	default:
		c = w23N(11, 15)
	}
	k := c * c
	f := map[string]string{}
	w23I(f, "k", k)
	return w23P(kp,
		fmt.Sprintf("A equação de onda \\(u_{tt}=%d u_{xx}\\) tem velocidade \\(c\\) com \\(c^2=%d\\). Insira \\(c\\). (insira um número)", k, k),
		strconv.Itoa(c),
		fmt.Sprintf("O coeficiente de \\(u_{xx}\\) é \\(c^2=%d\\), e sua raiz quadrada é %d.", k, c),
		f)
}

// w23Separation either reads the eigenvalue index off the separated problem or
// counts the ordinary differential equations that separation produces.
func w23Separation(kp int) generator.Problem {
	var n, speed int
	switch kp {
	case 1:
		n, speed = w23N(1, 5), w23N(2, 6)
	case 2:
		n, speed = w23N(6, 10), w23N(7, 11)
	default:
		n, speed = w23N(11, 15), w23N(12, 16)
	}
	f := map[string]string{}
	if rand.Intn(4) == 0 {
		f["ask"] = "odes"
		w23I(f, "speed", speed)
		return w23P(kp,
			fmt.Sprintf("Separando \\(u_{tt}=%d u_{xx}\\) em \\(u=X(x)T(t)\\) obtém-se uma equação para X e uma para T. Insira o número de equações diferenciais ordinárias. (insira um número)", speed),
			strconv.Itoa(2),
			"A hipótese de produto separa a equação diferencial parcial em duas equações diferenciais ordinárias, uma em x e uma em t.",
			f)
	}
	ans := n * n
	f["ask"] = "eigenvalue"
	w23I(f, "n", n)
	return w23P(kp,
		fmt.Sprintf("Para \\(X''+\\lambda X=0\\) com \\(X(0)=X(L)=0\\) os autovalores são \\(\\lambda_n=n^2\\pi^2/L^2\\). Para \\(n=%d\\), insira \\(\\lambda_n L^2/\\pi^2\\). (insira um número)", n),
		strconv.Itoa(ans),
		fmt.Sprintf("Multiplique \\(\\lambda_n\\) por \\(L^2/\\pi^2\\) e o fator se cancela, restando \\(n^2=%d\\).", ans),
		f)
}

// w23SturmLiouville asks for the Dirichlet eigenvalue n^2 on (0,pi), or for
// the count of interior zeros of the n-th eigenfunction.
func w23SturmLiouville(kp int) generator.Problem {
	var n int
	switch kp {
	case 1:
		n = w23N(1, 5)
	case 2:
		n = w23N(6, 10)
	default:
		n = w23N(11, 15)
	}
	f := map[string]string{}
	w23I(f, "n", n)
	if rand.Intn(2) == 0 {
		f["ask"] = "zeros"
		ans := n - 1
		return w23P(kp,
			fmt.Sprintf("Para \\(y''+\\lambda y=0\\) em \\((0,\\pi)\\) com \\(y(0)=y(\\pi)=0\\), a n-ésima autofunção tem \\(n-1\\) zeros interiores. Para \\(n=%d\\), insira essa contagem. (insira um número)", n),
			strconv.Itoa(ans),
			fmt.Sprintf("Subtraindo um de %d obtém-se %d zeros interiores.", n, ans),
			f)
	}
	f["ask"] = "lambda"
	ans := n * n
	return w23P(kp,
		fmt.Sprintf("Para \\(y''+\\lambda y=0\\) em \\((0,\\pi)\\) com \\(y(0)=y(\\pi)=0\\), os autovalores são \\(\\lambda_n=n^2\\). Para \\(n=%d\\), insira \\(\\lambda_n\\). (insira um número)", n),
		strconv.Itoa(ans),
		fmt.Sprintf("O autovalor no índice %d é %d ao quadrado, que é %d.", n, n, ans),
		f)
}

// w23Legendre covers the endpoint values of P_n and the recurrence
// coefficient 2n+1.
func w23Legendre(kp int) generator.Problem {
	var n int
	switch kp {
	case 1:
		n = w23N(1, 5)
	case 2:
		n = w23N(6, 10)
	default:
		n = w23N(11, 15)
	}
	f := map[string]string{}
	w23I(f, "n", n)
	switch rand.Intn(3) {
	case 0:
		f["ask"] = "at_one"
		return w23P(kp,
			fmt.Sprintf("Todo polinômio de Legendre satisfaz \\(P_n(1)=1\\). Para \\(n=%d\\), insira \\(P_n(1)\\). (insira um número)", n),
			strconv.Itoa(1),
			"Em x igual a um, todos os polinômios de Legendre assumem o valor 1, independentemente de n.",
			f)
	case 1:
		f["ask"] = "at_minus_one"
		ans := w23Sign(n)
		return w23P(kp,
			fmt.Sprintf("Todo polinômio de Legendre satisfaz \\(P_n(-1)=(-1)^n\\). Para \\(n=%d\\), insira \\(P_n(-1)\\) como 1 ou -1. (insira um número)", n),
			strconv.Itoa(ans),
			fmt.Sprintf("O índice %d é %s, então o valor no extremo é %d.", n, w23Word(n), ans),
			f)
	default:
		f["ask"] = "coefficient"
		ans := 2*n + 1
		return w23P(kp,
			fmt.Sprintf("A recorrência \\((n+1)P_{n+1}=(2n+1)xP_n-nP_{n-1}\\) carrega o coeficiente \\(2n+1\\). Para \\(n=%d\\), insira esse coeficiente. (insira um número)", n),
			strconv.Itoa(ans),
			fmt.Sprintf("Duas vezes %d mais um é %d.", n, ans),
			f)
	}
}

// w23Word names the parity of n for an explanation.
func w23Word(n int) string {
	if n%2 == 0 {
		return "par"
	}
	return "ímpar"
}

// w23Bessel covers the value at zero, the power of the leading term and the
// factor 2^n in the leading denominator.
func w23Bessel(kp int) generator.Problem {
	f := map[string]string{}
	switch rand.Intn(3) {
	case 0:
		var n int
		switch kp {
		case 1:
			n = w23N(0, 4)
		case 2:
			n = w23N(5, 9)
		default:
			n = w23N(10, 14)
		}
		ans := 0
		if n == 0 {
			ans = 1
		}
		f["ask"] = "at_zero"
		w23I(f, "n", n)
		return w23P(kp,
			fmt.Sprintf("Para a função de Bessel \\(J_n\\), insira \\(J_n(0)\\) em \\(n=%d\\). (insira um número)", n),
			strconv.Itoa(ans),
			fmt.Sprintf("Apenas \\(J_0(0)\\) é igual a um, então no índice %d o valor é %d.", n, ans),
			f)
	case 1:
		var n int
		switch kp {
		case 1:
			n = w23N(1, 5)
		case 2:
			n = w23N(6, 10)
		default:
			n = w23N(11, 15)
		}
		f["ask"] = "power"
		w23I(f, "n", n)
		return w23P(kp,
			fmt.Sprintf("O termo dominante de \\(J_n(x)\\) é proporcional a \\(x^n\\). Para \\(n=%d\\), insira a potência de x nesse termo. (insira um número)", n),
			strconv.Itoa(n),
			fmt.Sprintf("A série para \\(J_n\\) começa em \\(x^n\\), então a potência é n=%d.", n),
			f)
	default:
		var n int
		switch kp {
		case 1:
			n = w23N(1, 5)
		case 2:
			n = w23N(6, 10)
		default:
			n = w23N(11, 14)
		}
		ans := 1 << uint(n)
		f["ask"] = "factor"
		w23I(f, "n", n)
		return w23P(kp,
			fmt.Sprintf("O termo dominante de \\(J_n\\) é \\((x/2)^n/n!\\), cujo denominador carrega \\(2^n\\). Para \\(n=%d\\), insira \\(2^n\\). (insira um número)", n),
			strconv.Itoa(ans),
			fmt.Sprintf("Dois elevado a %d é %d.", n, ans),
			f)
	}
}

// w23Spherical covers the multiplicity 2l+1, the parity and the inverse
// question that recovers l from the multiplicity.
func w23Spherical(kp int) generator.Problem {
	var l int
	switch kp {
	case 1:
		l = w23N(0, 4)
	case 2:
		l = w23N(5, 9)
	default:
		l = w23N(10, 14)
	}
	f := map[string]string{}
	w23I(f, "l", l)
	switch rand.Intn(3) {
	case 0:
		f["ask"] = "count"
		ans := 2*l + 1
		return w23P(kp,
			fmt.Sprintf("Para o momento angular \\(l=%d\\), o número quântico magnético m assume \\(2l+1\\) valores. Insira essa contagem. (insira um número)", l),
			strconv.Itoa(ans),
			fmt.Sprintf("Duas vezes %d mais um é %d.", l, ans),
			f)
	case 1:
		f["ask"] = "parity"
		ans := w23Sign(l)
		return w23P(kp,
			fmt.Sprintf("Um harmônico esférico de grau \\(l=%d\\) tem paridade \\((-1)^l\\) sob reflexão. Insira essa paridade como 1 ou -1. (insira um número)", l),
			strconv.Itoa(ans),
			fmt.Sprintf("O grau %d é %s, então a paridade é %d.", l, w23Word(l), ans),
			f)
	default:
		count := 2*l + 1
		f["ask"] = "degree"
		w23I(f, "count", count)
		return w23P(kp,
			fmt.Sprintf("Um harmônico esférico de grau l tem \\(2l+1\\) valores de m. Para %d valores, insira l. (insira um número)", count),
			strconv.Itoa(l),
			fmt.Sprintf("Resolvendo \\(2l+1=%d\\) obtém-se \\(l=%d\\).", count, l),
			f)
	}
}

// w23Delta covers the sampling property, the Jacobian factor |a| and the
// exponent in the n-dimensional scaling law.
func w23Delta(kp int) generator.Problem {
	f := map[string]string{}
	switch rand.Intn(3) {
	case 0:
		var c, d, a int
		switch kp {
		case 1:
			c, d, a = w23N(1, 3), w23N(1, 4), w23N(1, 4)
		case 2:
			c, d, a = w23N(4, 6), w23N(5, 9), w23N(5, 8)
		default:
			c, d, a = w23N(7, 9), w23N(10, 15), w23N(9, 12)
		}
		ans := c*a + d
		f["ask"] = "sample"
		w23I(f, "c", c)
		w23I(f, "d", d)
		w23I(f, "a", a)
		return w23P(kp,
			fmt.Sprintf("A função delta amostra uma função em um ponto: \\(\\int f(x)\\delta(x-a)\\,dx=f(a)\\). Para \\(f(x)=%d x+%d\\) e \\(a=%d\\), insira \\(f(a)\\). (insira um número)", c, d, a),
			strconv.Itoa(ans),
			fmt.Sprintf("Avaliar a função linear em %d dá %d vezes %d mais %d, que é %d.", a, c, a, d, ans),
			f)
	case 1:
		var a int
		switch kp {
		case 1:
			a = w23N(2, 6)
		case 2:
			a = w23N(7, 11)
		default:
			a = w23N(12, 16)
		}
		if rand.Intn(2) == 0 {
			a = -a
		}
		ans := a
		if ans < 0 {
			ans = -ans
		}
		f["ask"] = "denominator"
		w23I(f, "a", a)
		return w23P(kp,
			fmt.Sprintf("A identidade \\(\\delta(ax)=\\delta(x)/|a|\\) tem denominador \\(|a|\\). Para \\(a=%d\\), insira \\(|a|\\). (insira um número)", a),
			strconv.Itoa(ans),
			fmt.Sprintf("O valor absoluto de %d é %d.", a, ans),
			f)
	default:
		var e int
		switch kp {
		case 1:
			e = w23N(2, 6)
		case 2:
			e = w23N(7, 11)
		default:
			e = w23N(12, 16)
		}
		f["ask"] = "dimension"
		w23I(f, "e", e)
		return w23P(kp,
			fmt.Sprintf("Em \\(\\mathbb{R}^n\\) a função delta escala como \\(\\delta(ax)=|a|^{-e}\\delta(x)\\). Para \\(e=%d\\), insira a dimensão \\(n\\). (insira um número)", e),
			strconv.Itoa(e),
			fmt.Sprintf("O expoente de escala é igual à dimensão, então \\(n=e=%d\\).", e),
			f)
	}
}

// w23WeakDerivative covers the coefficient in the derivative of a scaled
// absolute value, the fixed coefficient for x|x| and the derivative of |x| at
// a positive point.
func w23WeakDerivative(kp int) generator.Problem {
	f := map[string]string{}
	switch rand.Intn(3) {
	case 0:
		var a int
		switch kp {
		case 1:
			a = w23N(1, 5)
		case 2:
			a = w23N(6, 10)
		default:
			a = w23N(11, 15)
		}
		ans := 2 * a
		f["ask"] = "scaled"
		w23I(f, "a", a)
		return w23P(kp,
			fmt.Sprintf("A derivada fraca de \\(f(x)=%d x|x|\\) é \\(c|x|\\). Insira \\(c\\). (insira um número)", a),
			strconv.Itoa(ans),
			fmt.Sprintf("Derivar \\(x|x|\\) longe de zero dá \\(2|x|\\), e o fator %d o dobra para %d.", a, ans),
			f)
	case 1:
		var b int
		switch kp {
		case 1:
			b = w23N(1, 4)
		case 2:
			b = w23N(5, 8)
		default:
			b = w23N(9, 12)
		}
		f["ask"] = "x_abs"
		w23I(f, "b", b)
		return w23P(kp,
			fmt.Sprintf("A derivada fraca de \\(f(x)=x|x|+%d\\) é \\(c|x|\\). Insira \\(c\\). (insira um número)", b),
			strconv.Itoa(2),
			fmt.Sprintf("A constante %d tem derivada zero, e \\(x|x|\\) tem derivada \\(2|x|\\), então o coeficiente é 2.", b),
			f)
	default:
		var p int
		switch kp {
		case 1:
			p = w23N(1, 5)
		case 2:
			p = w23N(6, 10)
		default:
			p = w23N(11, 15)
		}
		f["ask"] = "point"
		w23I(f, "p", p)
		return w23P(kp,
			fmt.Sprintf("Insira a derivada de \\(|x|\\) no ponto positivo \\(x=%d\\). (insira um número)", p),
			strconv.Itoa(1),
			fmt.Sprintf("À direita de zero o valor absoluto é a identidade, então sua derivada em %d é 1.", p),
			f)
	}
}

// w23Sobolev covers the order k of H^k, the exponent 2 in the H^1 norm and
// the smallest k with 2k greater than n.
func w23Sobolev(kp int) generator.Problem {
	f := map[string]string{}
	switch rand.Intn(3) {
	case 0:
		var k int
		switch kp {
		case 1:
			k = w23N(1, 6)
		case 2:
			k = w23N(7, 12)
		default:
			k = w23N(13, 18)
		}
		f["ask"] = "order"
		w23I(f, "k", k)
		return w23P(kp,
			fmt.Sprintf("Pertencer a \\(H^k(\\mathbb{R})\\) exige k derivadas fracas em \\(L^2\\). Para \\(k=%d\\), insira o número de derivadas fracas. (insira um número)", k),
			strconv.Itoa(k),
			fmt.Sprintf("O espaço \\(H^{%d}\\) impõe exatamente %d derivadas fracas.", k, k),
			f)
	case 1:
		var n int
		switch kp {
		case 1:
			n = w23N(1, 4)
		case 2:
			n = w23N(5, 8)
		default:
			n = w23N(9, 12)
		}
		f["ask"] = "exponent"
		w23I(f, "n", n)
		return w23P(kp,
			fmt.Sprintf("A norma de Sobolev \\(\\|u\\|_{H^1(\\mathbb{R}^{%d})}=\\left(\\sum_{|\\alpha|\\le1}\\|D^\\alpha u\\|_2^2\\right)^{1/p}\\) eleva a soma a \\(1/p\\). Insira \\(p\\). (insira um número)", n),
			strconv.Itoa(2),
			"A soma das normas ao quadrado está sob uma raiz quadrada, então é elevada à potência 1/2 e p é 2.",
			f)
	default:
		var n int
		switch kp {
		case 1:
			n = w23N(1, 8)
		case 2:
			n = w23N(9, 16)
		default:
			n = w23N(17, 24)
		}
		ans := n/2 + 1
		f["ask"] = "embedding"
		w23I(f, "n", n)
		return w23P(kp,
			fmt.Sprintf("Insira o menor inteiro \\(k\\) com \\(2k>%d\\). (insira um número)", n),
			strconv.Itoa(ans),
			fmt.Sprintf("Dividir %d por dois dá %d com resto, e o próximo inteiro é %d.", n, n/2, ans),
			f)
	}
}

// w23WeakSolution covers the boundary coefficient that vanishes, the
// coefficient of the symmetric bilinear form and the number of integration by
// parts steps for an operator of order 2m.
func w23WeakSolution(kp int) generator.Problem {
	f := map[string]string{}
	switch rand.Intn(3) {
	case 0:
		var a int
		switch kp {
		case 1:
			a = w23N(1, 5)
		case 2:
			a = w23N(6, 10)
		default:
			a = w23N(11, 15)
		}
		f["ask"] = "boundary"
		w23I(f, "a", a)
		return w23P(kp,
			fmt.Sprintf("Para \\(-\\nabla\\cdot(a\\nabla u)=f\\) com \\(a=%d\\), a integração por partes deixa o termo de fronteira \\(a\\,\\partial_\\nu u\\,v\\), que se anula porque \\(v=0\\) na fronteira. Insira seu coeficiente. (insira um número)", a),
			strconv.Itoa(a),
			fmt.Sprintf("O coeficiente do termo de fronteira é a condutividade %d, e a função teste remove o termo.", a),
			f)
	case 1:
		var a int
		switch kp {
		case 1:
			a = w23N(1, 5)
		case 2:
			a = w23N(6, 10)
		default:
			a = w23N(11, 15)
		}
		f["ask"] = "bilinear"
		w23I(f, "a", a)
		return w23P(kp,
			fmt.Sprintf("Para \\(-a u''=f\\) a forma fraca é \\(a\\int u'v'=\\int fv\\). Com \\(a=%d\\), insira o coeficiente da integral do lado esquerdo. (insira um número)", a),
			strconv.Itoa(a),
			fmt.Sprintf("A forma fraca multiplica a forma bilinear simétrica por %d, então esse é o coeficiente.", a),
			f)
	default:
		var m int
		switch kp {
		case 1:
			m = w23N(1, 5)
		case 2:
			m = w23N(6, 10)
		default:
			m = w23N(11, 15)
		}
		f["ask"] = "steps"
		w23I(f, "m", m)
		return w23P(kp,
			fmt.Sprintf("A forma fraca de uma equação de ordem \\(2m\\) precisa de uma integração por partes por ordem. Para \\(m=%d\\), insira o número de passos. (insira um número)", m),
			strconv.Itoa(m),
			fmt.Sprintf("Há %d ordens em \\(2m\\) com \\(m=%d\\), então são necessárias %d integrações por partes.", m, m, m),
			f)
	}
}

// w23FormIntegral covers the unit-square integral of a constant form, a
// pullback determinant and the integral over a region of stated area.
func w23FormIntegral(kp int) generator.Problem {
	f := map[string]string{}
	switch rand.Intn(3) {
	case 0:
		var c int
		switch kp {
		case 1:
			c = w23N(1, 5)
		case 2:
			c = w23N(6, 10)
		default:
			c = w23N(11, 15)
		}
		f["ask"] = "square"
		w23I(f, "c", c)
		return w23P(kp,
			fmt.Sprintf("Insira \\(\\int_{[0,1]^2} %d\\,dx\\wedge dy\\). (insira um número)", c),
			strconv.Itoa(c),
			fmt.Sprintf("O quadrado unitário tem área 1, então a integral da forma constante é %d.", c),
			f)
	case 1:
		var a, b int
		switch kp {
		case 1:
			a, b = w23N(1, 4), w23N(1, 4)
		case 2:
			a, b = w23N(5, 8), w23N(5, 8)
		default:
			a, b = w23N(9, 12), w23N(9, 12)
		}
		ans := a * b
		f["ask"] = "pullback"
		w23I(f, "a", a)
		w23I(f, "b", b)
		return w23P(kp,
			fmt.Sprintf("A aplicação \\((u,v)\\mapsto(%d u,%d v)\\) puxa \\(dx\\wedge dy\\) de volta para \\(D\\,du\\wedge dv\\). Insira \\(D\\). (insira um número)", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("O determinante do pullback é o produto das entradas diagonais, %d vezes %d, que é %d.", a, b, ans),
			f)
	default:
		var c, area int
		switch kp {
		case 1:
			c, area = w23N(1, 5), w23N(1, 5)
		case 2:
			c, area = w23N(6, 10), w23N(6, 10)
		default:
			c, area = w23N(11, 15), w23N(11, 15)
		}
		ans := c * area
		f["ask"] = "flux"
		w23I(f, "c", c)
		w23I(f, "area", area)
		return w23P(kp,
			fmt.Sprintf("A 2-forma \\(\\omega=%d\\,dx\\wedge dy\\) é integrada sobre uma região plana de área %d. Insira \\(\\int\\omega\\). (insira um número)", c, area),
			strconv.Itoa(ans),
			fmt.Sprintf("A integral é o coeficiente %d vezes a área %d, que é %d.", c, area, ans),
			f)
	}
}

// w23StokesManifold covers the dimension of a boundary, the orientation sign
// and the common value of the two sides of Stokes' theorem.
func w23StokesManifold(kp int) generator.Problem {
	var n int
	switch kp {
	case 1:
		n = w23N(2, 6)
	case 2:
		n = w23N(7, 11)
	default:
		n = w23N(12, 16)
	}
	f := map[string]string{}
	switch rand.Intn(3) {
	case 0:
		ans := n - 1
		f["ask"] = "boundary"
		w23I(f, "n", n)
		return w23P(kp,
			fmt.Sprintf("Uma variedade de dimensão \\(n=%d\\) tem fronteira de dimensão \\(n-1\\). Insira essa dimensão. (insira um número)", n),
			strconv.Itoa(ans),
			fmt.Sprintf("Subtrair um de %d dá %d.", n, ans),
			f)
	case 1:
		ans := w23Sign(n)
		f["ask"] = "orientation"
		w23I(f, "n", n)
		return w23P(kp,
			fmt.Sprintf("Com a normal exterior primeiro, a orientação induzida da fronteira de \\(\\mathbb{R}^n_+\\) carrega o sinal \\((-1)^n\\). Para \\(n=%d\\), insira esse sinal como 1 ou -1. (insira um número)", n),
			strconv.Itoa(ans),
			fmt.Sprintf("A dimensão %d é %s, então o sinal é %d.", n, w23Word(n), ans),
			f)
	default:
		var v int
		switch kp {
		case 1:
			v = w23N(1, 5)
		case 2:
			v = w23N(6, 10)
		default:
			v = w23N(11, 15)
		}
		f["ask"] = "equality"
		w23I(f, "v", v)
		w23I(f, "n", n)
		return w23P(kp,
			fmt.Sprintf("O teorema de Stokes dá \\(\\int_M d\\omega=\\int_{\\partial M}\\omega\\). Para uma forma cujas duas integrais são ambas iguais a %d, insira esse valor comum. (insira um número)", v),
			strconv.Itoa(v),
			"O teorema força as duas integrais a concordarem, então ambas carregam o valor indicado.",
			f)
	}
}

// w23DeRham computes Betti numbers on spaces whose homology is known exactly:
// spheres, orientable surfaces of genus g, wedges of circles and the punctured
// plane.
func w23DeRham(kp int) generator.Problem {
	f := map[string]string{}
	space := ""
	switch kp {
	case 1:
		if rand.Intn(2) == 0 {
			space = "sphere"
		} else {
			space = "genus"
		}
	case 2:
		if rand.Intn(2) == 0 {
			space = "sphere"
		} else {
			space = "wedge"
		}
	default:
		if rand.Intn(2) == 0 {
			space = "genus"
		} else {
			space = "punctured"
		}
	}
	f["space"] = space
	switch space {
	case "sphere":
		var n, k int
		switch kp {
		case 1:
			n = w23N(1, 4)
		case 2:
			n = w23N(5, 8)
		default:
			n = w23N(9, 12)
		}
		k = w23N(0, n)
		ans := 0
		if k == 0 || k == n {
			ans = 1
		}
		f["ask"] = "betti"
		w23I(f, "n", n)
		w23I(f, "k", k)
		return w23P(kp,
			fmt.Sprintf("Para a esfera \\(S^{%d}\\), insira o número de Betti \\(b_{%d}\\). (insira um número)", n, k),
			strconv.Itoa(ans),
			fmt.Sprintf("A homologia de \\(S^{%d}\\) é unidimensional nos graus 0 e %d e nula entre eles, logo \\(b_{%d}=%d\\).", n, n, k, ans),
			f)
	case "genus":
		var g int
		switch kp {
		case 1:
			g = w23N(1, 5)
		case 2:
			g = w23N(6, 10)
		default:
			g = w23N(11, 15)
		}
		ans := 2 * g
		f["ask"] = "b1"
		w23I(f, "g", g)
		return w23P(kp,
			fmt.Sprintf("Uma superfície fechada orientável de gênero %d tem primeiro número de Betti \\(2g\\). Insira \\(b_1\\). (insira um número)", g),
			strconv.Itoa(ans),
			fmt.Sprintf("O dobro do gênero %d é %d.", g, ans),
			f)
	case "wedge":
		var m int
		switch kp {
		case 1:
			m = w23N(2, 6)
		case 2:
			m = w23N(7, 11)
		default:
			m = w23N(12, 16)
		}
		f["ask"] = "b1"
		w23I(f, "m", m)
		return w23P(kp,
			fmt.Sprintf("Um buquê de %d círculos tem primeiro número de Betti igual ao número de círculos. Insira \\(b_1\\). (insira um número)", m),
			strconv.Itoa(m),
			fmt.Sprintf("Cada círculo contribui com um gerador, então há %d deles.", m),
			f)
	default:
		var k int
		switch kp {
		case 1:
			k = w23N(0, 2)
		case 2:
			k = w23N(3, 5)
		default:
			k = w23N(6, 8)
		}
		ans := 0
		if k <= 1 {
			ans = 1
		}
		f["ask"] = "betti"
		w23I(f, "k", k)
		return w23P(kp,
			fmt.Sprintf("O plano perfurado \\(\\mathbb{R}^2\\setminus\\{0\\}\\) se retrai por deformação a um círculo. Insira seu número de Betti \\(b_{%d}\\). (insira um número)", k),
			strconv.Itoa(ans),
			fmt.Sprintf("Um círculo tem números de Betti iguais a um nos graus 0 e 1 e nulos acima, logo \\(b_{%d}=%d\\).", k, ans),
			f)
	}
}

// w23HodgeStar covers the exponent k(n-k) in the square of the Hodge star and
// the sign that exponent produces.
func w23HodgeStar(kp int) generator.Problem {
	var n int
	switch kp {
	case 1:
		n = w23N(2, 4)
	case 2:
		n = w23N(5, 7)
	default:
		n = w23N(8, 10)
	}
	k := w23N(0, n)
	e := k * (n - k)
	f := map[string]string{}
	w23I(f, "n", n)
	w23I(f, "k", k)
	if rand.Intn(2) == 0 {
		f["ask"] = "exponent"
		return w23P(kp,
			fmt.Sprintf("Sobre k-formas em \\(\\mathbb{R}^n\\) o operador estrela de Hodge satisfaz \\(\\star^2=(-1)^{k(n-k)}\\). Para \\(n=%d\\) e \\(k=%d\\), insira \\(k(n-k)\\). (insira um número)", n, k),
			strconv.Itoa(e),
			fmt.Sprintf("O produto é %d vezes %d, que é %d.", k, n-k, e),
			f)
	}
	ans := 1
	if e%2 == 1 {
		ans = -1
	}
	f["ask"] = "sign"
	return w23P(kp,
		fmt.Sprintf("Para \\(n=%d\\) e \\(k=%d\\), insira o sinal \\((-1)^{k(n-k)}\\) como 1 ou -1. (insira um número)", n, k),
		strconv.Itoa(ans),
		fmt.Sprintf("O expoente \\(k(n-k)\\) é %d, que é %s, logo o sinal é %d.", e, w23Word(e), ans),
		f)
}

// w23Christoffel covers the symbol count n^3, the coefficient in the polar
// connection and the number of nonzero symbols for a rotationally symmetric
// metric.
func w23Christoffel(kp int) generator.Problem {
	f := map[string]string{}
	switch rand.Intn(3) {
	case 0:
		var n int
		switch kp {
		case 1:
			n = w23N(2, 6)
		case 2:
			n = w23N(7, 11)
		default:
			n = w23N(12, 16)
		}
		ans := n * n * n
		f["ask"] = "symbols"
		w23I(f, "n", n)
		return w23P(kp,
			fmt.Sprintf("Em dimensão n os símbolos de Christoffel \\(\\Gamma^k_{ij}\\) são em número de \\(n^3\\). Para \\(n=%d\\), insira o número de símbolos. (insira um número)", n),
			strconv.Itoa(ans),
			fmt.Sprintf("Elevar %d ao cubo dá %d.", n, ans),
			f)
	case 1:
		var m int
		switch kp {
		case 1:
			m = w23N(1, 5)
		case 2:
			m = w23N(6, 10)
		default:
			m = w23N(11, 15)
		}
		ans := -m
		f["ask"] = "polar"
		w23I(f, "m", m)
		return w23P(kp,
			fmt.Sprintf("Para a métrica \\(ds^2=dr^2+r^{2m}d\\theta^2\\) o coeficiente de conexão é \\(\\Gamma^r_{\\theta\\theta}=-m r^{2m-1}\\). Para \\(m=%d\\), insira o coeficiente de \\(r^{2m-1}\\). (insira um número)", m),
			strconv.Itoa(ans),
			fmt.Sprintf("O coeficiente é \\(-m\\), e com \\(m=%d\\) isso dá %d.", m, ans),
			f)
	default:
		var a int
		switch kp {
		case 1:
			a = w23N(1, 4)
		case 2:
			a = w23N(5, 8)
		default:
			a = w23N(9, 12)
		}
		f["ask"] = "nonzero"
		w23I(f, "a", a)
		return w23P(kp,
			fmt.Sprintf("Para a métrica \\(ds^2=dr^2+(%d r)^2d\\theta^2\\), quantos símbolos de Christoffel são não nulos? (insira um número)", a),
			strconv.Itoa(3),
			fmt.Sprintf("Os símbolos não nulos são \\(\\Gamma^r_{\\theta\\theta}=-a^2r\\) e o par \\(\\Gamma^\\theta_{r\\theta}=\\Gamma^\\theta_{\\theta r}=1/r\\), logo a contagem é 3 para todo valor de a, aqui %d.", a),
			f)
	}
}

// w23CovariantDerivative covers the coefficient in the derivative of the
// radial basis vector, the number of components of a vector field and the
// polar connection coefficient at a point.
func w23CovariantDerivative(kp int) generator.Problem {
	f := map[string]string{}
	switch rand.Intn(3) {
	case 0:
		var phi int
		switch kp {
		case 1:
			phi = w23N(1, 4)
		case 2:
			phi = w23N(5, 8)
		default:
			phi = w23N(9, 12)
		}
		f["ask"] = "basis"
		w23I(f, "phi", phi)
		return w23P(kp,
			fmt.Sprintf("Em coordenadas polares \\(\\partial_\\theta\\hat e_r=\\hat e_\\theta\\) em todo ângulo. Em \\(\\theta=%d\\) radianos, insira o coeficiente \\(c\\) em \\(\\partial_\\theta\\hat e_r=c\\hat e_\\theta\\). (insira um número)", phi),
			strconv.Itoa(1),
			"A derivada angular do vetor unitário radial é o vetor unitário angular, com coeficiente 1 em todo ponto.",
			f)
	case 1:
		var n int
		switch kp {
		case 1:
			n = w23N(2, 6)
		case 2:
			n = w23N(7, 11)
		default:
			n = w23N(12, 16)
		}
		f["ask"] = "components"
		w23I(f, "n", n)
		return w23P(kp,
			fmt.Sprintf("Um campo vetorial em uma variedade de dimensão %d tem quantas componentes? (insira um número)", n),
			strconv.Itoa(n),
			fmt.Sprintf("Uma componente para cada direção coordenada, logo %d no total.", n),
			f)
	default:
		var r int
		switch kp {
		case 1:
			r = w23N(2, 6)
		case 2:
			r = w23N(7, 11)
		default:
			r = w23N(12, 16)
		}
		ans := -r
		f["ask"] = "connection"
		w23I(f, "r", r)
		return w23P(kp,
			fmt.Sprintf("Para a métrica polar, \\(\\Gamma^r_{\\theta\\theta}=-r\\). Em \\(r=%d\\), insira \\(\\Gamma^r_{\\theta\\theta}\\). (insira um número)", r),
			strconv.Itoa(ans),
			fmt.Sprintf("Substituindo %d no lugar de r obtém-se %d.", r, ans),
			f)
	}
}

// w23RiemannTensor covers the component count n^4, the single independent
// component in two dimensions and the numerator of the sphere curvature.
func w23RiemannTensor(kp int) generator.Problem {
	var n int
	switch kp {
	case 1:
		n = w23N(2, 6)
	case 2:
		n = w23N(7, 11)
	default:
		n = w23N(12, 16)
	}
	f := map[string]string{}
	switch rand.Intn(3) {
	case 0:
		ans := n * n * n * n
		f["ask"] = "components"
		w23I(f, "n", n)
		return w23P(kp,
			fmt.Sprintf("O tensor de Riemann \\(R^i{}_{jkl}\\) em dimensão n tem \\(n^4\\) componentes. Para \\(n=%d\\), insira o número de componentes. (insira um número)", n),
			strconv.Itoa(ans),
			fmt.Sprintf("Elevar %d à quarta potência dá %d.", n, ans),
			f)
	case 1:
		var a int
		switch kp {
		case 1:
			a = w23N(1, 4)
		case 2:
			a = w23N(5, 8)
		default:
			a = w23N(9, 12)
		}
		f["ask"] = "independent"
		w23I(f, "a", a)
		return w23P(kp,
			fmt.Sprintf("Em dimensão 2 o tensor de Riemann tem uma componente independente. Para uma superfície com \\(R_{1212}=%d\\), insira o número de componentes independentes. (insira um número)", a),
			strconv.Itoa(1),
			fmt.Sprintf("Toda a informação de curvatura em duas dimensões está em \\(R_{1212}\\); aqui essa componente é %d e a contagem permanece 1.", a),
			f)
	default:
		var r int
		switch kp {
		case 1:
			r = w23N(2, 6)
		case 2:
			r = w23N(7, 11)
		default:
			r = w23N(12, 16)
		}
		f["ask"] = "curvature"
		w23I(f, "radius", r)
		return w23P(kp,
			fmt.Sprintf("A esfera de raio \\(R=%d\\) tem curvatura seccional \\(1/R^2\\). Insira o numerador dessa curvatura quando escrita sobre \\(R^2\\). (insira um número)", r),
			strconv.Itoa(1),
			fmt.Sprintf("A curvatura é o numerador unitário sobre \\(R^2\\), logo o numerador é 1 para todo raio, aqui %d.", r),
			f)
	}
}

// w23ConnectionForm covers the half in the curvature expansion, the two
// Cartan structure equations and the n^2 entries of the connection matrix.
func w23ConnectionForm(kp int) generator.Problem {
	var n int
	switch kp {
	case 1:
		n = w23N(2, 6)
	case 2:
		n = w23N(7, 11)
	default:
		n = w23N(12, 16)
	}
	f := map[string]string{}
	switch rand.Intn(3) {
	case 0:
		f["ask"] = "curvature"
		w23I(f, "n", n)
		return w23P(kp,
			fmt.Sprintf("Uma conexão em uma variedade de dimensão %d tem curvatura \\(\\Omega=d\\omega+\\frac{1}{c}[\\omega,\\omega]\\). Insira \\(c\\). (insira um número)", n),
			strconv.Itoa(2),
			"O produto wedge de duas 1-formas é antissimétrico, logo o fator de simetria é 1/2 e c é 2.",
			f)
	case 1:
		f["ask"] = "equations"
		w23I(f, "n", n)
		return w23P(kp,
			fmt.Sprintf("As equações de estrutura de Cartan em uma variedade de dimensão %d são a equação de torção e a equação de curvatura. Insira quantas equações há. (insira um número)", n),
			strconv.Itoa(2),
			"Uma equação define a torção e uma define a curvatura, logo há duas.",
			f)
	default:
		ans := n * n
		f["ask"] = "forms"
		w23I(f, "n", n)
		return w23P(kp,
			fmt.Sprintf("Uma conexão em uma variedade de dimensão %d é uma matriz \\(\\omega^i{}_j\\) de 1-formas. Insira o número de entradas \\(n^2\\). (insira um número)", n),
			strconv.Itoa(ans),
			fmt.Sprintf("A matriz tem %d linhas e %d colunas, o que dá %d entradas.", n, n, ans),
			f)
	}
}

// w23GammaFunction covers the factorial value, the recurrence coefficient and
// the base case of the recurrence.
func w23GammaFunction(kp int) generator.Problem {
	f := map[string]string{}
	switch rand.Intn(3) {
	case 0:
		var n int
		switch kp {
		case 1:
			n = w23N(1, 6)
		case 2:
			n = w23N(7, 12)
		default:
			n = w23N(13, 18)
		}
		ans := w23Fact(n - 1)
		f["ask"] = "value"
		w23I(f, "n", n)
		return w23P(kp,
			fmt.Sprintf("Para n inteiro, a função gama satisfaz \\(\\Gamma(n)=(n-1)!\\). Para \\(n=%d\\), informe \\(\\Gamma(n)\\). (informe um número)", n),
			strconv.Itoa(ans),
			fmt.Sprintf("O fatorial de %d é %d.", n-1, ans),
			f)
	case 1:
		var x int
		switch kp {
		case 1:
			x = w23N(2, 7)
		case 2:
			x = w23N(8, 13)
		default:
			x = w23N(14, 19)
		}
		f["ask"] = "coefficient"
		w23I(f, "x", x)
		return w23P(kp,
			fmt.Sprintf("A recorrência \\(\\Gamma(x+1)=x\\Gamma(x)\\) em \\(x=%d\\) tem um coeficiente c multiplicando \\(\\Gamma(x)\\). Informe c. (informe um número)", x),
			strconv.Itoa(x),
			fmt.Sprintf("O coeficiente é o próprio argumento, então em x=%d ele é %d.", x, x),
			f)
	default:
		var k int
		switch kp {
		case 1:
			k = w23N(1, 4)
		case 2:
			k = w23N(5, 8)
		default:
			k = w23N(9, 12)
		}
		f["ask"] = "base"
		w23I(f, "k", k)
		w23I(f, "target", k+1)
		return w23P(kp,
			fmt.Sprintf("Partindo de \\(\\Gamma(1)=1\\), a recorrência chega a \\(\\Gamma(%d)\\) após %d passos. Informe o valor de onde você parte. (informe um número)", k+1, k),
			strconv.Itoa(1),
			"A recorrência multiplica por inteiros sucessivos, e o caso base é \\(\\Gamma(1)=1\\).",
			f)
	}
}

// w23Asymptotic covers the factorial coefficient of the exponential integral,
// the alternating sign and the index where the terms stop decreasing.
func w23Asymptotic(kp int) generator.Problem {
	f := map[string]string{}
	switch rand.Intn(3) {
	case 0:
		var n int
		switch kp {
		case 1:
			n = w23N(1, 5)
		case 2:
			n = w23N(6, 10)
		default:
			n = w23N(11, 15)
		}
		ans := w23Fact(n)
		f["ask"] = "factorial"
		w23I(f, "n", n)
		return w23P(kp,
			fmt.Sprintf("A expansão assintótica da integral exponencial é \\(\\mathrm{Ei}(x)\\sim\\frac{e^x}{x}\\sum_{n\\ge0}\\frac{n!}{x^n}\\). Para \\(n=%d\\), informe \\(n!\\). (informe um número)", n),
			strconv.Itoa(ans),
			fmt.Sprintf("O fatorial de %d é %d.", n, ans),
			f)
	case 1:
		var n int
		switch kp {
		case 1:
			n = w23N(1, 5)
		case 2:
			n = w23N(6, 10)
		default:
			n = w23N(11, 15)
		}
		ans := w23Sign(n)
		f["ask"] = "sign"
		w23I(f, "n", n)
		return w23P(kp,
			fmt.Sprintf("Na expansão alternada de \\(\\mathrm{Ei}(-x)\\), o n-ésimo termo carrega o sinal \\((-1)^n\\). Para \\(n=%d\\), informe esse sinal como 1 ou -1. (informe um número)", n),
			strconv.Itoa(ans),
			fmt.Sprintf("O índice %d é %s, então o sinal é %d.", n, w23Word(n), ans),
			f)
	default:
		var x int
		switch kp {
		case 1:
			x = w23N(2, 6)
		case 2:
			x = w23N(7, 11)
		default:
			x = w23N(12, 16)
		}
		ans := x - 1
		f["ask"] = "smallest"
		w23I(f, "x", x)
		return w23P(kp,
			fmt.Sprintf("Para \\(\\sum_{n\\ge0}n!/x^{n+1}\\), termos consecutivos têm razão \\((n+1)/x\\). Para \\(x=%d\\), informe o menor n com \\((n+1)/x\\ge1\\). (informe um número)", x),
			strconv.Itoa(ans),
			fmt.Sprintf("A desigualdade é n+1 pelo menos %d, então o menor n é %d.", x, ans),
			f)
	}
}
