package odes

// Wave 4 ODE: twenty concepts. Each family publishes the numbers its answer
// follows from, and wave4_test.go recomputes every answer from those facts.

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave4(reg *generator.Registry) {
	for id, kind := range map[string]string{
		"ode.first_order.homogeneous_substitution": "homogeneous_substitution",
		"ode.first_order.clairaut":                 "clairaut",
		"ode.first_order.riccati":                  "riccati",
		"ode.transforms.inverse_laplace":           "inverse_laplace",
		"ode.transforms.derivative":                "laplace_derivative",
		"ode.transforms.periodic":                  "periodic",
		"ode.transforms.initial_final":             "initial_final",
		"ode.second_order.frobenius":               "frobenius",
		"ode.second_order.bessel":                  "bessel",
		"ode.second_order.legendre":                "legendre",
		"ode.numerical.multistep":                  "multistep",
		"ode.numerical.rkf":                        "rkf",
		"ode.numerical.implicit":                   "implicit_euler",
		"ode.boundary.shooting":                    "shooting",
		"ode.boundary.finite_difference":           "finite_difference",
		"ode.integral.fredholm":                    "fredholm",
		"ode.basics.delay":                         "delay",
		"ode.nonlinear.perturbation":               "perturbation",
		"ode.pde.duhamel":                          "duhamel",
		"ode.pde.images":                           "images",
	} {
		reg.Register(id, &w4ODEGen{kind: kind})
	}
}

type w4ODEGen struct{ kind string }

func (g *w4ODEGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "homogeneous_substitution":
		return w4Homogeneous(kp)
	case "clairaut":
		return w4Clairaut(kp)
	case "riccati":
		return w4Riccati(kp)
	case "inverse_laplace":
		return w4InverseLaplace(kp)
	case "laplace_derivative":
		return w4LaplaceDerivative(kp)
	case "periodic":
		return w4Periodic(kp)
	case "initial_final":
		return w4InitialFinal(kp)
	case "frobenius":
		return w4Frobenius(kp)
	case "bessel":
		return w4Bessel(kp)
	case "legendre":
		return w4Legendre(kp)
	case "multistep":
		return w4Multistep(kp)
	case "rkf":
		return w4RKF(kp)
	case "implicit_euler":
		return w4ImplicitEuler(kp)
	case "shooting":
		return w4Shooting(kp)
	case "finite_difference":
		return w4FiniteDifference(kp)
	case "fredholm":
		return w4Fredholm(kp)
	case "delay":
		return w4Delay(kp)
	case "perturbation":
		return w4Perturbation(kp)
	case "duhamel":
		return w4Duhamel(kp)
	case "images":
		return w4Images(kp)
	}
	return generator.Problem{Question: "Quanto é 2 + 2? (digite um número)", Answer: "4", Explanation: "2 + 2 = 4."}
}

func w4OR(lo, hi int) int {
	if hi <= lo {
		return lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func w4O(o int, q, a, ex string, facts map[string]string) generator.Problem {
	if facts == nil {
		facts = map[string]string{}
	}
	facts["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: facts, KPOrdinal: o}
}

func w4OI(f map[string]string, k string, v int) { f[k] = strconv.Itoa(v) }

func w4Homogeneous(kp int) generator.Problem {
	a, b, k := w4OR(1, 5), 2, w4OR(1, 5)
	f := map[string]string{}
	w4OI(f, "a", a)
	w4OI(f, "b", b)
	w4OI(f, "y1", k)
	switch kp {
	case 1:
		return w4O(kp, fmt.Sprintf("Para \\(y'=(%d x + %d y)/x\\), após escrever \\(v=y/x\\), qual é o coeficiente de \\(v\\) no numerador?", a, b), strconv.Itoa(b),
			fmt.Sprintf("Substitua \\(y=vx\\): o numerador é \\(%dx+%d(vx)=x(%d+%dv)\\), então o coeficiente é %d.", a, b, a, b, b), f)
	case 2:
		return w4O(kp, fmt.Sprintf("Para \\(y'=(%d x + %d y)/x\\), após \\(v=y/x\\), qual é o termo constante em \\(x v'=(a+(b-1)v)\\)?", a, b), strconv.Itoa(a),
			fmt.Sprintf("A equação se reduz a \\(x v'=%d+(%d-1)v\\), cujo termo constante é %d.", a, b, a), f)
	default:
		ans := 2 * (2*k + a)
		return w4O(kp, fmt.Sprintf("Resolva \\(y'=(%d x+%d y)/x\\) com \\(y(1)=%d\\). Qual é \\(y(2)\\)? (digite um número)", a, b, k), strconv.Itoa(ans),
			fmt.Sprintf("Com \\(b=2\\), a solução é \\(y=x(Cx-%d)\\). A condição \\(y(1)=%d\\) dá \\(C=%d\\), então \\(y(2)=%d\\).", a, k, a+k, ans), f)
	}
}

func w4Clairaut(kp int) generator.Problem {
	c := w4OR(1, 5)
	m := w4OR(1, 5)
	x0 := 2 * m
	f := map[string]string{}
	w4OI(f, "c", c)
	w4OI(f, "x0", x0)
	switch kp {
	case 1:
		ans := c*x0 + c*c
		return w4O(kp, fmt.Sprintf("Para a equação de Clairaut \\(y=xy'+y'^2\\), a solução geral é \\(y=Cx+C^2\\). Qual é \\(y(%d)\\) quando \\(C=%d\\)?", x0, c), strconv.Itoa(ans),
			fmt.Sprintf("Substitua \\(x=%d\\) e \\(C=%d\\): \\(y=%d\\cdot%d+%d^2=%d\\).", x0, c, c, x0, c, ans), f)
	case 2:
		ans := -(x0 * x0) / 4
		return w4O(kp, fmt.Sprintf("Para \\(y=xy'+y'^2\\), a solução singular é \\(y=-x^2/4\\). Qual é \\(y(%d)\\)?", x0), strconv.Itoa(ans),
			fmt.Sprintf("Em \\(x=%d\\), \\(-x^2/4=-%d/4=%d\\).", x0, x0*x0, ans), f)
	default:
		return w4O(kp, fmt.Sprintf("Para a solução singular \\(y=-x^2/4\\), qual é \\(y+x^2/4\\) em \\(x=%d\\)?", x0), "0",
			"A solução singular satisfaz \\(y+x^2/4=0\\) em todos os pontos.", f)
	}
}

func w4Riccati(kp int) generator.Problem {
	a := w4OR(1, 14)
	f := map[string]string{}
	w4OI(f, "a", a)
	lead := fmt.Sprintf("%d y^2", a)
	if a == 1 {
		lead = "y^2"
	}
	switch kp {
	case 1:
		return w4O(kp, fmt.Sprintf("Para \\(y'=%s-%d\\), qual solução particular constante positiva \\(y=k\\) funciona?", lead, a), "1",
			fmt.Sprintf("\\(y=1\\) dá \\(y'=0\\) e \\(%d\\cdot1^2-%d=0\\), e é a positiva.", a, a), f)
	case 2:
		return w4O(kp, fmt.Sprintf("Para \\(y'=%d y^2-%d\\), após \\(y=1+1/u\\), qual é o coeficiente de \\(u\\) na equação linear resultante?", a, a), strconv.Itoa(2*a),
			fmt.Sprintf("A substituição dá \\(u'+%du=-%d\\), então o coeficiente é %d.", 2*a, a, 2*a), f)
	default:
		return w4O(kp, fmt.Sprintf("Para \\(y'=%d y^2-%d\\), a substituição \\(y=1+1/u\\) dá \\(u'+%du=-%d\\). Qual é a constante forçante do lado direito?", a, a, 2*a, a), strconv.Itoa(-a),
			fmt.Sprintf("A equação linear é \\(u'+%du=-%d\\), então a constante é %d.", 2*a, a, -a), f)
	}
}

func w4InverseLaplace(kp int) generator.Problem {
	a := w4OR(1, 5)
	b := a + w4OR(1, 4)
	A := w4OR(1, 4)
	B := w4OR(1, 4)
	c := w4OR(1, 4)
	f := map[string]string{}
	w4OI(f, "a", a)
	w4OI(f, "b", b)
	w4OI(f, "A", A)
	w4OI(f, "B", B)
	w4OI(f, "c", c)
	switch kp {
	case 1:
		return w4O(kp, fmt.Sprintf("Para \\(F(s)=1/(s-%d)\\), qual é \\(f(0)\\)?", a), "1",
			fmt.Sprintf("\\(f(t)=e^{%dt}\\), então \\(f(0)=1\\).", a), f)
	case 2:
		return w4O(kp, fmt.Sprintf("Para \\(F(s)=%d/(s-%d)+%d/(s-%d)\\), qual é \\(f(0)\\)?", A, a, B, b), strconv.Itoa(A+B),
			fmt.Sprintf("A inversa é \\(%de^{%dt}+%de^{%dt}\\), cujo valor em 0 é %d.", A, a, B, b, A+B), f)
	default:
		t := c + w4OR(1, 2)
		w4OI(f, "t", t)
		return w4O(kp, fmt.Sprintf("Para \\(F(s)=e^{-%ds}/s\\), qual é \\(f(%d)\\)?", c, t), "1",
			fmt.Sprintf("A inversa é o degrau unitário em \\(t=%d\\), então vale 1 após o degrau.", c), f)
	}
}

func w4LaplaceDerivative(kp int) generator.Problem {
	a := w4OR(1, 4)
	y0 := a * w4OR(1, 4)
	f := map[string]string{}
	w4OI(f, "a", a)
	w4OI(f, "y0", y0)
	switch kp {
	case 1:
		return w4O(kp, fmt.Sprintf("Para \\(y(0)=%d\\), qual é o termo constante em \\(\\mathcal{L}\\{y'\\}\\)?", y0), strconv.Itoa(-y0),
			fmt.Sprintf("\\(\\mathcal{L}\\{y'\\}=sY(s)-y(0)=sY(s)-%d\\).", y0), f)
	case 2:
		return w4O(kp, fmt.Sprintf("Para \\(y(0)=%d\\), qual é o coeficiente de \\(s\\) em \\(\\mathcal{L}\\{y''\\}\\)?", y0), strconv.Itoa(-y0),
			fmt.Sprintf("\\(\\mathcal{L}\\{y''\\}=s^2Y(s)-s y(0)-y'(0)\\), então o coeficiente é \\(-y(0)=%d\\).", -y0), f)
	default:
		ans := y0 / a
		return w4O(kp, fmt.Sprintf("Resolva \\(y'+%d y=0\\) com \\(y(0)=%d\\). Qual é \\(Y(0)\\), onde \\(Y=\\mathcal{L}\\{y\\}\\)?", a, y0), strconv.Itoa(ans),
			fmt.Sprintf("A transformada é \\(Y(s)=%d/(s+%d)\\), então \\(Y(0)=%d/%d=%d\\).", y0, a, y0, a, ans), f)
	}
}

func w4Units(n int) string {
	if n == 1 {
		return "1 unidade"
	}
	return fmt.Sprintf("%d unidades", n)
}

func w4Periodic(kp int) generator.Problem {
	T := w4OR(2, 6)
	duty := w4OR(1, T-1)
	high := w4OR(1, 5)
	f := map[string]string{}
	w4OI(f, "period", T)
	w4OI(f, "duty", duty)
	w4OI(f, "high", high)
	switch kp {
	case 1:
		return w4O(kp, fmt.Sprintf("Uma função periódica se repete a cada %d unidades. Qual é o comprimento de três períodos?", T), strconv.Itoa(3*T),
			fmt.Sprintf("Um período é %d unidades, então três períodos abrangem %d unidades.", T, 3*T), f)
	case 2:
		t := w4OR(0, T-1)
		ans := 0
		if t < duty {
			ans = high
		}
		w4OI(f, "t", t)
		return w4O(kp, fmt.Sprintf("Em um período, uma função vale %d durante os primeiros %s e 0 depois. Qual é o seu valor em \\(t=%d\\)?", high, w4Units(duty), t), strconv.Itoa(ans),
			fmt.Sprintf("O tempo %d está na parte %s do período, então o valor é %d.", t, map[bool]string{true: "high", false: "zero"}[t < duty], ans), f)
	default:
		ans := high * duty
		return w4O(kp, fmt.Sprintf("Uma função periódica é igual a %d para %s e 0 para os %s restantes do seu período. Qual é o comprimento do período multiplicado pelo seu valor médio?", high, w4Units(duty), w4Units(T-duty)), strconv.Itoa(ans),
			fmt.Sprintf("A média é \\(%d\\cdot%d/%d\\), então o período multiplicado pela média é %d.", high, duty, T, ans), f)
	}
}

func w4InitialFinal(kp int) generator.Problem {
	b := w4OR(1, 7)
	a := b * w4OR(1, 3)
	k := w4OR(1, 4)
	f := map[string]string{}
	w4OI(f, "a", a)
	w4OI(f, "b", b)
	w4OI(f, "k", k)
	switch kp {
	case 1:
		return w4O(kp, fmt.Sprintf("Para \\(Y(s)=(%d s+%d)/(s+%d)\\), qual é o valor inicial \\(y(0)\\)?", a, b, b), strconv.Itoa(a),
			fmt.Sprintf("O teorema do valor inicial dá \\(\\lim_{s\\to\\infty}sY(s)=%d\\).", a), f)
	case 2:
		return w4O(kp, fmt.Sprintf("Para \\(Y(s)=%d/(s+%d)\\), qual é o valor final \\(y(\\infty)\\)?", a*k, b), strconv.Itoa(a*k/b),
			fmt.Sprintf("O valor final é \\(\\lim_{s\\to0}sY(s)=%d/%d=%d\\).", a*k, b, a*k/b), f)
	default:
		stable := 1
		if b < 0 {
			stable = 0
		}
		return w4O(kp, fmt.Sprintf("O teorema do valor final se aplica a \\(Y(s)=1/(s+%d)\\)? Digite 1 para sim e 0 para não.", b), strconv.Itoa(stable),
			fmt.Sprintf("O polo está em \\(s=-%d\\), que fica no semiplano esquerdo, então o teorema do valor final se aplica. A resposta é %d.", b, stable), f)
	}
}

func w4Frobenius(kp int) generator.Problem {
	p0 := w4OR(-3, 3)
	q0 := w4OR(-3, 3)
	f := map[string]string{}
	w4OI(f, "p0", p0)
	w4OI(f, "q0", q0)
	sum := 1 - p0
	prod := q0
	disc := (p0-1)*(p0-1) - 4*q0
	switch kp {
	case 1:
		return w4O(kp, fmt.Sprintf("Para uma equação de Frobenius com \\(p_0=%d\\), qual é a soma das raízes indiciais?", p0), strconv.Itoa(sum),
			fmt.Sprintf("A equação indicial é \\(r(r-1)+p_0r+q_0=0\\), cuja soma das raízes é \\(1-p_0=%d\\).", sum), f)
	case 2:
		return w4O(kp, fmt.Sprintf("Para uma equação de Frobenius com \\(q_0=%d\\), qual é o produto das raízes indiciais?", q0), strconv.Itoa(prod),
			fmt.Sprintf("O termo constante da equação indicial é \\(q_0=%d\\), que é o produto das raízes.", q0), f)
	default:
		return w4O(kp, fmt.Sprintf("Para uma equação de Frobenius com \\(p_0=%d\\) e \\(q_0=%d\\), qual é o discriminante da equação indicial?", p0, q0), strconv.Itoa(disc),
			fmt.Sprintf("O discriminante é \\((p_0-1)^2-4q_0=(%d)^2-4(%d)=%d\\).", p0-1, q0, disc), f)
	}
}

func w4Bessel(kp int) generator.Problem {
	nu := w4OR(0, 7)
	k := w4OR(1, 3)
	f := map[string]string{}
	w4OI(f, "nu", nu)
	w4OI(f, "k", k)
	switch kp {
	case 1:
		return w4O(kp, fmt.Sprintf("Para a equação de Bessel com parâmetro \\(\\nu=%d\\), qual é a ordem da equação?", nu), strconv.Itoa(nu),
			fmt.Sprintf("O parâmetro em \\(x^2y''+xy'+(x^2-\\nu^2)y=0\\) é a ordem, aqui %d.", nu), f)
	case 2:
		den := 2 * k * (nu + k)
		return w4O(kp, fmt.Sprintf("Na recorrência de Bessel, o coeficiente \\(a_{2k}\\) tem denominador \\(2k(\\nu+k)\\). Para \\(\\nu=%d\\) e \\(k=%d\\), qual é esse denominador?", nu, k), strconv.Itoa(den),
			fmt.Sprintf("\\(2\\cdot%d\\cdot(%d+%d)=%d\\).", k, nu, k, den), f)
	default:
		val := 0
		if nu == 0 {
			val = 1
		}
		return w4O(kp, fmt.Sprintf("Qual é \\(J_{%d}(0)\\)?", nu), strconv.Itoa(val),
			fmt.Sprintf("\\(J_0(0)=1\\) e toda função de Bessel de ordem inteira positiva se anula em 0. Para a ordem %d o valor é %d.", nu, val), f)
	}
}

func w4Legendre(kp int) generator.Problem {
	n := w4OR(0, 4)
	x := 1
	if rand.Intn(2) == 0 {
		x = -1
	}
	f := map[string]string{}
	w4OI(f, "n", n)
	w4OI(f, "x", x)
	val := 1
	if x == -1 && n%2 == 1 {
		val = -1
	}
	switch kp {
	case 1:
		return w4O(kp, fmt.Sprintf("Qual é \\(P_{%d}(%d)\\)?", n, x), strconv.Itoa(val),
			fmt.Sprintf("\\(P_n(1)=1\\) e \\(P_n(-1)=(-1)^n\\). Para \\(n=%d\\) e \\(x=%d\\), o valor é %d.", n, x, val), f)
	case 2:
		return w4O(kp, fmt.Sprintf("Para os polinômios de Legendre, qual é \\((2n+1)\\int_{-1}^{1}P_n(x)^2\\,dx\\) quando \\(n=%d\\)?", n), "2",
			"A integral de ortogonalidade é \\(2/(2n+1)\\), então multiplicando por \\(2n+1\\) obtém-se 2.", f)
	default:
		return w4O(kp, fmt.Sprintf("Na recorrência de Legendre, qual é o coeficiente \\(2n+1\\) quando \\(n=%d\\)?", n), strconv.Itoa(2*n+1),
			fmt.Sprintf("\\(2\\cdot%d+1=%d\\).", n, 2*n+1), f)
	}
}

func w4Multistep(kp int) generator.Problem {
	y := w4OR(1, 5)
	fn := w4OR(1, 5)
	fp := w4OR(1, 5)
	f := map[string]string{}
	w4OI(f, "y", y)
	w4OI(f, "fn", fn)
	w4OI(f, "fprev", fp)
	switch kp {
	case 1:
		ans := y + 3*fn - fp
		return w4O(kp, fmt.Sprintf("Use o método de Adams-Bashforth de dois passos \\(y_{n+1}=y_n+\\frac{h}{2}(3f_n-f_{n-1})\\) com \\(h=2\\), \\(y_n=%d\\), \\(f_n=%d\\) e \\(f_{n-1}=%d\\). Qual é \\(y_{n+1}\\)?", y, fn, fp), strconv.Itoa(ans),
			fmt.Sprintf("\\(y_{n+1}=%d+3\\cdot%d-%d=%d\\).", y, fn, fp, ans), f)
	case 2:
		h := w4OR(1, 9)
		w4OI(f, "h", h)
		return w4O(kp, fmt.Sprintf("Para o método de Adams-Bashforth de dois passos aplicado com passo h=%d, qual é a sua ordem?", h), "2",
			"O método de Adams-Bashforth de dois passos é preciso de segunda ordem.", f)
	default:
		r := w4OR(-3, 3)
		w4OI(f, "root", r)
		stable := 0
		if r >= -1 && r <= 1 {
			stable = 1
		}
		return w4O(kp, fmt.Sprintf("Um método de múltiplos passos tem uma raiz característica \\(r=%d\\). Ele satisfaz a condição de raiz de estabilidade zero? Digite 1 para sim e 0 para não.", r), strconv.Itoa(stable),
			fmt.Sprintf("A estabilidade zero exige que toda raiz satisfaça \\(|r|\\le1\\), com raízes sobre o círculo unitário simples. Para \\(r=%d\\) a resposta é %d.", r, stable), f)
	}
}

func w4RKF(kp int) generator.Problem {
	a := w4OR(1, 10)
	b := a + w4OR(1, 5)
	f := map[string]string{}
	w4OI(f, "low", a)
	w4OI(f, "high", b)
	switch kp {
	case 1:
		h := w4OR(1, 9)
		w4OI(f, "h", h)
		w4OI(f, "low", 4)
		w4OI(f, "high", 5)
		return w4O(kp, fmt.Sprintf("Um par de Runge-Kutta-Fehlberg embute um método de quarta ordem em um método de quinta ordem. Para um passo de teste h=%d, qual é a soma das duas ordens?", h), "9",
			"O par embutido compara as ordens 4 e 5, cuja soma é 9.", f)
	case 2:
		return w4O(kp, fmt.Sprintf("A estimativa de quarta ordem é %d e a de quinta ordem é %d. Qual é a estimativa do erro local absoluto?", a, b), strconv.Itoa(b-a),
			fmt.Sprintf("\\(|%d-%d|=%d\\).", b, a, b-a), f)
	default:
		tol := w4OR(1, 9)
		w4OI(f, "tol", tol)
		return w4O(kp, fmt.Sprintf("Na lei de controle do tamanho do passo \\(h_{\\text{new}}=h(\\text{tol}/\\text{err})^{1/5}\\) com tol=%d, qual é o denominador do expoente?", tol), "5",
			"O expoente é \\(1/5\\), então o denominador é 5.", f)
	}
}

func w4ImplicitEuler(kp int) generator.Problem {
	h := w4OR(1, 3)
	lambda := w4OR(1, 4)
	k := w4OR(1, 4)
	y0 := (1 + h*lambda) * k
	f := map[string]string{}
	w4OI(f, "h", h)
	w4OI(f, "lambda", lambda)
	w4OI(f, "y0", y0)
	switch kp {
	case 1:
		return w4O(kp, fmt.Sprintf("Aplique Euler implícito a \\(y'=-%d y\\) com \\(h=%d\\) e \\(y_n=%d\\). Qual é \\(y_{n+1}=y_n/(1+h\\lambda)\\)?", lambda, h, y0), strconv.Itoa(k),
			fmt.Sprintf("\\(y_{n+1}=%d/(1+%d\\cdot%d)=%d\\).", y0, h, lambda, k), f)
	case 2:
		return w4O(kp, fmt.Sprintf("Para \\(y'=-%d y\\), \\(h=%d\\) e \\(y_n=%d\\), resolva o passo implícito para \\(y_{n+1}\\).", lambda, h, y0), strconv.Itoa(k),
			fmt.Sprintf("A equação implícita é \\(y_{n+1}=%d-%d\\cdot%d\\cdot y_{n+1}\\), então \\(y_{n+1}=%d\\).", y0, h, lambda, k), f)
	default:
		stable := 0
		if h*lambda > 0 {
			stable = 1
		}
		return w4O(kp, fmt.Sprintf("Para Euler implícito aplicado a \\(y'=-%d y\\) com \\(h=%d\\), o passo é estável? Digite 1 para sim e 0 para não.", lambda, h), strconv.Itoa(stable),
			fmt.Sprintf("O fator de amplificação é \\(1/(1+h\\lambda)\\), cujo módulo é menor que 1 quando \\(h\\lambda>0\\). Aqui \\(h\\lambda=%d\\), então a resposta é %d.", h*lambda, stable), f)
	}
}

func w4Shooting(kp int) generator.Problem {
	a := w4OR(1, 5)
	b := w4OR(1, 5)
	m := w4OR(1, 5)
	f := map[string]string{}
	w4OI(f, "a", a)
	w4OI(f, "b", b)
	w4OI(f, "m", m)
	switch kp {
	case 1:
		return w4O(kp, fmt.Sprintf("Para \\(y''=0\\), \\(y(0)=%d\\) e \\(y(1)=%d\\), qual inclinação inicial \\(m=y'(0)\\) atinge a fronteira?", a, b), strconv.Itoa(b-a),
			fmt.Sprintf("A solução é \\(y=%d+mx\\). Em \\(x=1\\), \\(m=%d-%d=%d\\).", a, b, a, b-a), f)
	case 2:
		res := a + m - b
		return w4O(kp, fmt.Sprintf("Para \\(y''=0\\), \\(y(0)=%d\\), \\(y(1)=%d\\) e inclinação de teste \\(m=%d\\), qual é o resíduo \\(y(1)-%d\\)?", a, b, m, b), strconv.Itoa(res),
			fmt.Sprintf("A solução de teste é \\(y=%d+%dx\\), então \\(y(1)-%d=%d\\).", a, m, b, res), f)
	default:
		return w4O(kp, fmt.Sprintf("Para o problema de tiro linear \\(y''=0\\), \\(y(0)=%d\\), \\(y(1)=%d\\), quantas atualizações de correção são necessárias após o primeiro teste?", a, b), "1",
			"Para um problema de contorno linear a atualização é exata, então uma correção é suficiente.", f)
	}
}

func w4FiniteDifference(kp int) generator.Problem {
	n := w4OR(2, 9)
	k := w4OR(1, 4)
	f := map[string]string{}
	w4OI(f, "n", n)
	w4OI(f, "k", k)
	switch kp {
	case 1:
		return w4O(kp, fmt.Sprintf("Uma malha de diferenças finitas usa \\(N=%d\\) intervalos iguais em \\([0,1]\\). Quantos pontos interiores da malha existem?", n), strconv.Itoa(n-1),
			fmt.Sprintf("Os pontos interiores são \\(x_1\\) até \\(x_{N-1}\\), então há \\(N-1=%d\\).", n-1), f)
	case 2:
		return w4O(kp, fmt.Sprintf("Para \\(y''=0\\) em \\([0,1]\\) com \\(N=%d\\) intervalos, \\(y(0)=0\\) e \\(y(1)=%d\\), qual é o valor de fronteira \\(y_N\\)?", n, n*k), strconv.Itoa(n*k),
			fmt.Sprintf("A fronteira direita é \\(y(1)=%d\\).", n*k), f)
	default:
		i := w4OR(1, n-1)
		ans := i * k
		w4OI(f, "i", i)
		return w4O(kp, fmt.Sprintf("Para \\(y''=0\\) com \\(N=%d\\), \\(y(0)=0\\) e \\(y(1)=%d\\), qual é \\(y_{%d}\\)?", n, n*k, i), strconv.Itoa(ans),
			fmt.Sprintf("A solução linear exata é \\(y=%dx\\), então \\(y_{%d}=%d\\).", k, i, ans), f)
	}
}

func w4Fredholm(kp int) generator.Problem {
	a := w4OR(1, 9)
	b := w4OR(1, 4)
	lambda := w4OR(1, 2)
	f := map[string]string{}
	w4OI(f, "a", a)
	w4OI(f, "b", b)
	w4OI(f, "lambda", lambda)
	switch kp {
	case 1:
		return w4O(kp, fmt.Sprintf("Para o núcleo de Fredholm \\(K(x,t)=%dxt\\), qual é \\(K(1,1)\\)?", a), strconv.Itoa(a),
			fmt.Sprintf("\\(K(1,1)=%d\\cdot1\\cdot1=%d\\).", a, a), f)
	case 2:
		return w4O(kp, fmt.Sprintf("Para o núcleo separável \\(K(x,t)=%d x\\cdot%d t\\), qual é o produto dos dois fatores constantes?", a, b), strconv.Itoa(a*b),
			fmt.Sprintf("\\(%d\\cdot%d=%d\\).", a, b, a*b), f)
	default:
		den := 1 - lambda*a*b
		return w4O(kp, fmt.Sprintf("Para o núcleo de Fredholm de posto um \\(K(x,t)=%d x\\cdot%d t\\) e \\(\\lambda=%d\\), qual é o denominador \\(1-\\lambda ab\\) da resolvente?", a, b, lambda), strconv.Itoa(den),
			fmt.Sprintf("\\(1-%d\\cdot%d\\cdot%d=%d\\).", lambda, a, b, den), f)
	}
}

func w4Delay(kp int) generator.Problem {
	a := w4OR(1, 4)
	tau := w4OR(1, 3)
	phi := w4OR(1, 5)
	f := map[string]string{}
	w4OI(f, "a", a)
	w4OI(f, "tau", tau)
	w4OI(f, "phi", phi)
	switch kp {
	case 1:
		return w4O(kp, fmt.Sprintf("Uma equação com retardo tem histórico \\(y(t)=%d\\) para \\(t\\le0\\). Qual é \\(y(-1)\\)?", phi), strconv.Itoa(phi),
			fmt.Sprintf("O valor do histórico é %d em todo o intervalo passado.", phi), f)
	case 2:
		ans := 1 - a*tau
		return w4O(kp, fmt.Sprintf("Para \\(y'=-%d y(t-%d)\\) com \\(y(t)=1\\) em \\([-%d,0]\\), qual é \\(y(%d)\\)?", a, tau, tau, tau), strconv.Itoa(ans),
			fmt.Sprintf("Em \\([0,%d]\\), \\(y'=-%d\\), então \\(y(t)=1-%dt\\). Em \\(t=%d\\), \\(y=%d\\).", tau, a, a, tau, ans), f)
	default:
		return w4O(kp, fmt.Sprintf("Para a equação com retardo \\(y'=-%d y(t-%d)\\), qual é o coeficiente \\(a\\) na equação característica \\(\\lambda=-a e^{-\\lambda\\tau}\\)?", a, tau), strconv.Itoa(a),
			fmt.Sprintf("A equação é \\(y'=-%d y(t-%d)\\), então o coeficiente é %d.", a, tau, a), f)
	}
}

func w4Perturbation(kp int) generator.Problem {
	eps := []int{1, 2, 3}[rand.Intn(3)]
	c := w4OR(1, 5)
	f := map[string]string{}
	w4OI(f, "eps_tenths", eps)
	w4OI(f, "c", c)
	switch kp {
	case 1:
		return w4O(kp, fmt.Sprintf("Para \\(x=%d+\\epsilon x^2\\), qual é o valor de ordem dominante \\(x_0\\)?", c), strconv.Itoa(c),
			fmt.Sprintf("Em \\(\\epsilon=0\\), a equação é \\(x=%d\\), então \\(x_0=%d\\).", c, c), f)
	case 2:
		return w4O(kp, fmt.Sprintf("Para \\(x=%d+\\epsilon x^2\\), qual é a primeira correção \\(x_1\\)?", c), strconv.Itoa(c*c),
			fmt.Sprintf("Escreva \\(x=%d+\\epsilon x_1+\\cdots\\). O lado direito é \\(%d+\\epsilon %d^2\\), então \\(x_1=%d\\).", c, c, c, c*c), f)
	default:
		return w4O(kp, fmt.Sprintf("Para \\(x=%d+\\epsilon x^2\\) com \\(\\epsilon=0.%d\\), o parâmetro de perturbação está no intervalo usual pequeno \\(|\\epsilon|<1\\)? Digite 1 para sim e 0 para não.", c, eps), "1",
			fmt.Sprintf("\\(0.%d<1\\), então a série de perturbação está sendo usada em seu intervalo usual.", eps), f)
	}
}

func w4Duhamel(kp int) generator.Problem {
	a := w4OR(1, 14)
	f := map[string]string{}
	w4OI(f, "a", a)
	switch kp {
	case 1:
		return w4O(kp, fmt.Sprintf("Para \\(y'+%d y=\\delta(t)\\), qual é a resposta ao impulso em \\(t=0\\)?", a), "1",
			fmt.Sprintf("A resposta ao impulso é \\(e^{-%dt}\\), cujo valor em 0 é 1.", a), f)
	case 2:
		if a == 1 {
			return w4O(kp, fmt.Sprintf("Para \\(y'+1 y=1\\) com condição inicial nula, qual é o valor limite de \\(y(t)\\) quando \\(t\\to\\infty\\)?"), "1",
				"O valor limite é 1/1, que é 1.", f)
		}
		return w4O(kp, fmt.Sprintf("Para \\(y'+%d y=1\\) com condição inicial nula, qual é %d vezes o valor limite de \\(y(t)\\) quando \\(t\\to\\infty\\)?", a, a), "1",
			fmt.Sprintf("O valor limite é \\(1/%d\\), então %d vezes ele é 1.", a, a), f)
	default:
		return w4O(kp, fmt.Sprintf("Para a convolução de Duhamel \\(y(t)=\\int_0^t e^{-%d(t-s)}f(s)\\,ds\\), qual é \\(y(0)\\)?", a), "0",
			"A integral tem largura zero em \\(t=0\\), então \\(y(0)=0\\).", f)
	}
}

func w4Images(kp int) generator.Problem {
	x0 := w4OR(1, 5)
	y0 := w4OR(1, 5)
	f := map[string]string{}
	w4OI(f, "x0", x0)
	w4OI(f, "y0", y0)
	switch kp {
	case 1:
		return w4O(kp, fmt.Sprintf("Uma fonte pontual está em \\((%d,%d)\\) acima da reta \\(y=0\\). Qual é a coordenada y de sua fonte imagem?", x0, y0), strconv.Itoa(-y0),
			fmt.Sprintf("A imagem é refletida em relação a \\(y=0\\), então sua coordenada y é \\(-%d\\).", y0), f)
	case 2:
		return w4O(kp, fmt.Sprintf("Para uma fonte em \\((%d,%d)\\) e dados de contorno nulos em \\(y=0\\), qual é o potencial em \\((%d,0)\\)?", x0, y0, x0), "0",
			"A condição de contorno define o potencial como zero na reta \\(y=0\\).", f)
	default:
		return w4O(kp, fmt.Sprintf("Para uma fonte em \\((%d,%d)\\) e sua imagem \\((%d,-%d)\\), qual é a distância vertical entre as duas fontes?", x0, y0, x0, y0), strconv.Itoa(2*y0),
			fmt.Sprintf("A separação vertical é \\(%d-(-%d)=%d\\).", y0, y0, 2*y0), f)
	}
}
