package calculus

// Wave 9 calculus: five review concepts, three from Calculus I and two from
// Calculus II. Every answer is an integer and every family publishes its facts.

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave9(reg *generator.Registry) {
	for id, kind := range map[string]string{
		"calc.limit.asymptotic_equivalence": "asymptotic_equivalence",
		"calc.deriv.elasticity":             "elasticity",
		"calc.integral.leibniz":             "leibniz",
		"calc.series.cesaro":                "cesaro",
		"calc.series.dirichlet_series":      "dirichlet_series",
	} {
		reg.Register(id, &w9CalcGen{kind: kind})
	}
}

type w9CalcGen struct{ kind string }

func (g *w9CalcGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "asymptotic_equivalence":
		return w9Asymptotic(kp)
	case "elasticity":
		return w9Elasticity(kp)
	case "leibniz":
		return w9Leibniz(kp)
	case "cesaro":
		return w9Cesaro(kp)
	case "dirichlet_series":
		return w9Dirichlet(kp)
	}
	return generator.Problem{Question: "Quanto é 2 + 2? (digite um número)", Answer: "4", Explanation: "2 + 2 = 4."}
}

func w9C(o int, q, a, ex string, facts map[string]string) generator.Problem {
	if facts == nil {
		facts = map[string]string{}
	}
	facts["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: facts, KPOrdinal: o}
}

func w9CI(m map[string]string, k string, v int) { m[k] = strconv.Itoa(v) }

func w9CR(lo, hi int) int {
	if hi <= lo {
		return lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func w9CIntPow(b, e int) int {
	r := 1
	for i := 0; i < e; i++ {
		r *= b
	}
	return r
}

func w9Asymptotic(kp int) generator.Problem {
	a := w9CR(2, 12)
	b := w9CR(1, a-1)
	for a%b != 0 {
		b = w9CR(1, a-1)
	}
	p := w9CR(2, 10)
	c := w9CR(-5, 5)
	f := map[string]string{}
	w9CI(f, "a", a)
	w9CI(f, "b", b)
	w9CI(f, "p", p)
	w9CI(f, "c", c)
	g := fmt.Sprintf("%d x^%d", b, p)
	if b == 1 {
		g = fmt.Sprintf("x^%d", p)
	}
	switch kp {
	case 1:
		return w9C(kp, fmt.Sprintf("Para f(x)=%d x^%d + (%d) x^%d e g(x)=%s, qual é o limite de f(x)/g(x) quando x tende ao infinito? (insira um número)", a, p, c, p-1, g), strconv.Itoa(a/b),
			fmt.Sprintf("Os termos dominantes prevalecem, então a razão tende a %d/%d = %d.", a, b, a/b), f)
	case 2:
		return w9C(kp, fmt.Sprintf("Para f(x)=%d x^%d + (%d) x^%d, qual é o limite de f(x)/x^%d quando x tende ao infinito? (insira um número)", a, p, c, p-1, p), strconv.Itoa(a),
			fmt.Sprintf("Divida cada termo por x^%d. O termo de menor grau desaparece, restando %d.", p, a), f)
	default:
		q := p + w9CR(1, 3)
		w9CI(f, "q", q)
		return w9C(kp, fmt.Sprintf("Compare x^%d e x^%d quando x tende ao infinito. Insira 1 se o primeiro cresce mais rápido, -1 se o segundo cresce mais rápido, e 0 se têm a mesma ordem.", p, q), "-1",
			fmt.Sprintf("O maior expoente %d domina, então x^%d cresce mais rápido que x^%d. A resposta é -1.", q, q, p), f)
	}
}

func w9Elasticity(kp int) generator.Problem {
	k := w9CR(1, 6)
	a := w9CR(2, 9)
	f := map[string]string{}
	w9CI(f, "k", k)
	w9CI(f, "a", a)
	switch kp {
	case 1:
		return w9C(kp, fmt.Sprintf("A demanda é q=%d p^(-%d). Qual é a elasticidade-preço da demanda? (insira um número)", a, k), strconv.Itoa(k),
			fmt.Sprintf("Para q=A p^(-k), a elasticidade é a constante positiva k. Aqui k=%d.", k), f)
	case 2:
		code := 3
		if k > 1 {
			code = 1
		} else if k < 1 {
			code = 2
		}
		return w9C(kp, fmt.Sprintf("A demanda é q=%d p^(-%d). Insira 1 se a demanda é elástica, 2 se é inelástica, e 3 se é de elasticidade unitária.", a, k), strconv.Itoa(code),
			fmt.Sprintf("A elasticidade é %d. A demanda é elástica acima de 1, inelástica abaixo de 1, e de elasticidade unitária em 1.", k), f)
	default:
		sign := 0
		if k < 1 {
			sign = 1
		} else if k > 1 {
			sign = -1
		}
		return w9C(kp, fmt.Sprintf("A demanda é q=%d p^(-%d). Quando o preço aumenta, a receita sobe (insira 1), cai (insira -1) ou permanece constante (insira 0)?", a, k), strconv.Itoa(sign),
			fmt.Sprintf("A receita é R=pq=A p^(1-k). Sua derivada tem o sinal de 1-k. Com k=%d, o sinal é %d.", k, sign), f)
	}
}

func w9Leibniz(kp int) generator.Problem {
	a := w9CR(1, 6)
	b := w9CR(1, 5)
	f := map[string]string{}
	w9CI(f, "a", a)
	w9CI(f, "b", b)
	bx := fmt.Sprintf("%d a x", b)
	if b == 1 {
		bx = "a x"
	}
	switch kp {
	case 1:
		return w9C(kp, fmt.Sprintf("Seja F(a)=∫_0^1 (a^2 x^2 + %s) dx. Qual é 6F'(a) em a=%d? (insira um número)", bx, a), strconv.Itoa(4*a+3*b),
			fmt.Sprintf("Derive sob o sinal da integral e integre: 6F'(a)=4a+%d. Em a=%d isso é %d.", 3*b, a, 4*a+3*b), f)
	case 2:
		return w9C(kp, fmt.Sprintf("Seja F(a)=∫_0^1 (a^2 x^2 + %s) dx. Qual é 6F(a) em a=%d? (insira um número)", bx, a), strconv.Itoa(2*a*a+3*a*b),
			fmt.Sprintf("Integrando primeiro, obtém-se 6F(a)=2a^2+%d a. Em a=%d isso é %d.", 3*b, a, 2*a*a+3*a*b), f)
	default:
		return w9C(kp, fmt.Sprintf("Para f(x,a)=a^2 x^2 + %s, qual é a derivada parcial em relação a a em x=1 e a=%d? (insira um número)", bx, a), strconv.Itoa(2*a+b),
			fmt.Sprintf("A derivada parcial é 2a x + %d. Em x=1 e a=%d isso é %d.", b, a, 2*a+b), f)
	}
}

func w9Cesaro(kp int) generator.Problem {
	switch kp {
	case 1:
		c := w9CR(1, 6)
		n := 2*w9CR(1, 4) + 1
		f := map[string]string{}
		w9CI(f, "c", c)
		w9CI(f, "n", n)
		return w9C(kp, fmt.Sprintf("Para a sequência a_k=%d+k, qual é a média de Cesàro dos primeiros %d termos? (insira um número)", c, n), strconv.Itoa(c+(n+1)/2),
			fmt.Sprintf("A média dos primeiros %d termos é %d+(%d+1)/2=%d.", n, c, n, c+(n+1)/2), f)
	case 2:
		c := w9CR(1, 6)
		n := []int{3, 5, 7}[rand.Intn(3)]
		d := n * w9CR(1, 4)
		f := map[string]string{}
		w9CI(f, "c", c)
		w9CI(f, "d", d)
		w9CI(f, "n", n)
		return w9C(kp, fmt.Sprintf("Para a_k=%d+(-1)^k(%d), qual é a média de Cesàro dos primeiros %d termos? (insira um número)", c, d, n), strconv.Itoa(c-d/n),
			fmt.Sprintf("A perturbação alternada contribui com -%d para a soma de um número ímpar de termos, então a média é %d-%d/%d=%d.", d, c, d, n, c-d/n), f)
	default:
		c := w9CR(1, 8)
		d := w9CR(1, 6)
		f := map[string]string{}
		w9CI(f, "c", c)
		w9CI(f, "d", d)
		return w9C(kp, fmt.Sprintf("Para a_k=%d+%d/k, qual é o limite das médias de Cesàro dos primeiros n termos quando n tende ao infinito? (insira um número)", c, d), strconv.Itoa(c),
			fmt.Sprintf("A média de %d/k para k=1..n tende a 0, então as médias de Cesàro tendem a %d.", d, c), f)
	}
}

func w9Dirichlet(kp int) generator.Problem {
	switch kp {
	case 1:
		n := w9CR(2, 6)
		p := w9CR(1, 4)
		f := map[string]string{}
		w9CI(f, "n", n)
		w9CI(f, "p", p)
		return w9C(kp, fmt.Sprintf("Na série de Dirichlet com a_n=n^%d, qual é o coeficiente de %d^(-s)? (insira um número)", p, n), strconv.Itoa(w9CIntPow(n, p)),
			fmt.Sprintf("O coeficiente em n=%d é n^%d=%d.", n, p, w9CIntPow(n, p)), f)
	case 2:
		p := w9CR(1, 24)
		f := map[string]string{}
		w9CI(f, "p", p)
		return w9C(kp, fmt.Sprintf("Para a série de Dirichlet com a_n=n^%d, qual é a abscissa de convergência? (insira um número)", p), strconv.Itoa(p+1),
			fmt.Sprintf("A série é Σ n^(%d-s), que converge exatamente quando s>%d. A abscissa é %d.", p, p+1, p+1), f)
	default:
		c := w9CR(1, 6)
		n := w9CR(2, 6)
		f := map[string]string{}
		w9CI(f, "c", c)
		w9CI(f, "N", n)
		coef := fmt.Sprintf("%d n^(-s)", c)
		if c == 1 {
			coef = "n^(-s)"
		}
		return w9C(kp, fmt.Sprintf("Para a série de Dirichlet finita Σ_{n=1}^{%d} %s, qual é seu valor em s=0? (insira um número)", n, coef), strconv.Itoa(c*n),
			fmt.Sprintf("Em s=0 cada termo é igual a %d. Há %d termos, então o valor é %d.", c, n, c*n), f)
	}
}
