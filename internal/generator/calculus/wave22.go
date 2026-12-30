package calculus

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// Wave 22 adds twenty-three calculus II concepts: limits and subsequences,
// the zeta and eta series, Bernoulli numbers, double series, Stirling's
// approximation, Abel summation, power-series uniqueness, grouping,
// generating functions, arithmetico-geometric series, volumes by cross
// sections, parametric length and area, the beta-gamma relation, unbounded
// integrands, pumping work, the three-eighths rule, Riemann-Stieltjes
// integrals, Holder and Jensen inequalities for integrals, and mass from a
// radial density.

func registerWave22(reg *generator.Registry) {
	for id, kind := range map[string]string{
		"calc.seq.limit":                    "limit",
		"calc.seq.subsequence":              "subsequence",
		"calc.series.riemann_zeta":          "zeta",
		"calc.series.eta":                   "eta",
		"calc.series.bernoulli":             "bernoulli",
		"calc.series.double":                "double",
		"calc.series.stirling":              "stirling",
		"calc.series.abel_summation":        "abel",
		"calc.series.power_uniqueness":      "power_uniqueness",
		"calc.series.grouping":              "grouping",
		"calc.series.generating":            "generating",
		"calc.series.arithmetico_geometric": "arithmetico_geometric",
		"calc.integral.cross_sections":      "cross_sections",
		"calc.integral.parametric_length":   "parametric_length",
		"calc.integral.parametric_area":     "parametric_area",
		"calc.integral.beta_gamma":          "beta_gamma",
		"calc.integral.unbounded":           "unbounded",
		"calc.integral.pumping":             "pumping",
		"calc.integral.simpson_38":          "simpson_38",
		"calc.integral.stieltjes":           "stieltjes",
		"calc.integral.holder":              "holder",
		"calc.integral.jensen":              "jensen",
		"calc.integral.radial_mass":         "radial_mass",
	} {
		reg.Register(id, &w22Gen{kind: kind})
	}
}

type w22Gen struct{ kind string }

func w22N(lo, hi int) int { return lo + rand.Intn(hi-lo+1) }

func w22I(f map[string]string, k string, v int) { f[k] = strconv.Itoa(v) }

func w22P(kp int, q, a, e string, f map[string]string) generator.Problem {
	f["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: e, Facts: f, KPOrdinal: kp}
}

func w22Fact(n int) int {
	p := 1
	for i := 2; i <= n; i++ {
		p *= i
	}
	return p
}

func w22GCD(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func w22Binom(n, k int) int {
	if k < 0 || k > n {
		return 0
	}
	r := 1
	for i := 1; i <= k; i++ {
		r = r * (n - i + 1) / i
	}
	return r
}

func w22Fib(k int) int {
	a, b := 1, 1
	for i := 0; i < k; i++ {
		a, b = b, a+b
	}
	return a
}

func (g *w22Gen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "limit":
		return w22Limit(kp)
	case "subsequence":
		return w22Subsequence(kp)
	case "zeta":
		return w22Zeta(kp)
	case "eta":
		return w22Eta(kp)
	case "bernoulli":
		return w22Bernoulli(kp)
	case "double":
		return w22Double(kp)
	case "stirling":
		return w22Stirling(kp)
	case "abel":
		return w22Abel(kp)
	case "power_uniqueness":
		return w22PowerUniqueness(kp)
	case "grouping":
		return w22Grouping(kp)
	case "generating":
		return w22Generating(kp)
	case "arithmetico_geometric":
		return w22ArithmeticoGeometric(kp)
	case "cross_sections":
		return w22CrossSections(kp)
	case "parametric_length":
		return w22ParametricLength(kp)
	case "parametric_area":
		return w22ParametricArea(kp)
	case "beta_gamma":
		return w22BetaGamma(kp)
	case "unbounded":
		return w22Unbounded(kp)
	case "pumping":
		return w22Pumping(kp)
	case "simpson_38":
		return w22Simpson38(kp)
	case "stieltjes":
		return w22Stieltjes(kp)
	case "holder":
		return w22Holder(kp)
	case "jensen":
		return w22Jensen(kp)
	default:
		return w22RadialMass(kp)
	}
}

func w22Limit(kp int) generator.Problem {
	switch kp {
	case 1:
		n0 := w22N(2, 11)
		f := map[string]string{}
		w22I(f, "n0", n0)
		return w22P(kp,
			fmt.Sprintf("Para \\(a_n = 1/n\\), o menor \\(N\\) tal que \\(|a_n| < 1/%d\\) para todo \\(n \\ge N\\). Insira \\(N\\). (insira um número)", n0),
			strconv.Itoa(n0+1),
			fmt.Sprintf("A desigualdade 1/n < 1/%d é o mesmo que n > %d, então o primeiro inteiro que funciona é %d.", n0, n0, n0+1),
			f)
	case 2:
		a := w22N(-9, 9)
		b := w22N(-9, 9)
		f := map[string]string{}
		w22I(f, "a", a)
		w22I(f, "b", b)
		return w22P(kp,
			fmt.Sprintf("Uma sequência tem \\(\\lim a_n = %d\\) e \\(\\lim b_n = %d\\). Insira \\(\\lim (a_n+b_n)\\). (insira um número)", a, b),
			strconv.Itoa(a+b),
			fmt.Sprintf("O limite de uma soma é a soma dos limites: %d + (%d) = %d.", a, b, a+b),
			f)
	default:
		r := w22N(1, 4)
		k := w22N(1, 9)
		p := r * k
		q := w22N(-9, 9)
		s := w22N(1, 9)
		f := map[string]string{}
		w22I(f, "r", r)
		w22I(f, "k", k)
		w22I(f, "p", p)
		w22I(f, "q", q)
		w22I(f, "s", s)
		return w22P(kp,
			fmt.Sprintf("Insira \\(\\lim_{n\\to\\infty} \\frac{%d n + %d}{%d n + %d}\\). (insira um número)", p, q, r, s),
			strconv.Itoa(k),
			fmt.Sprintf("Divida o numerador e o denominador por n; as constantes desaparecem e o limite é %d/%d = %d.", p, r, k),
			f)
	}
}

func w22Subsequence(kp int) generator.Problem {
	switch kp {
	case 1:
		c := w22N(1, 9)
		d := w22N(1, 9)
		f := map[string]string{}
		w22I(f, "c", c)
		w22I(f, "d", d)
		return w22P(kp,
			fmt.Sprintf("A sequência \\(a_n = %d + (-1)^n %d\\) tem dois limites de subsequências. Insira a soma deles. (insira um número)", c, d),
			strconv.Itoa(2*c),
			fmt.Sprintf("Os termos pares tendem a %d + %d e os ímpares a %d - %d; os dois limites somam %d.", c, d, c, d, 2*c),
			f)
	case 2:
		a := w22N(1, 9)
		b := a + w22N(1, 9)
		f := map[string]string{}
		w22I(f, "a", a)
		w22I(f, "b", b)
		return w22P(kp,
			fmt.Sprintf("Uma sequência é limitada entre %d e %d. Bolzano-Weierstrass garante uma subsequência convergente cujo limite está nesse intervalo. Insira o número de inteiros no intervalo fechado. (insira um número)", a, b),
			strconv.Itoa(b-a+1),
			fmt.Sprintf("Os inteiros de %d a %d inclusive são %d em número.", a, b, b-a+1),
			f)
	default:
		k := w22N(1, 9)
		f := map[string]string{}
		w22I(f, "k", k)
		return w22P(kp,
			fmt.Sprintf("A sequência \\(a_n = \\frac{%d n}{n+1}\\) converge. Toda subsequência converge para o mesmo limite. Insira esse limite. (insira um número)", k),
			strconv.Itoa(k),
			fmt.Sprintf("Dividindo por n obtém-se %d/(1+1/n), que tende a %d, e uma subsequência herda o limite.", k, k),
			f)
	}
}

func w22Zeta(kp int) generator.Problem {
	switch kp {
	case 1:
		s := w22N(2, 9)
		den := 1 << uint(s)
		f := map[string]string{}
		w22I(f, "s", s)
		return w22P(kp,
			fmt.Sprintf("A série zeta é \\(\\zeta(s)=\\sum 1/n^s\\). Para \\(s=%d\\), o termo em \\(n=2\\) é \\(1/2^s\\). Insira o seu denominador. (insira um número)", s),
			strconv.Itoa(den),
			fmt.Sprintf("O denominador é 2 elevado a %d, que é %d.", s, den),
			f)
	case 2:
		p := w22N(2, 9)
		f := map[string]string{}
		w22I(f, "p", p)
		return w22P(kp,
			fmt.Sprintf("O teste da integral compara \\(\\sum 1/n^p\\) com \\(\\int_1^\\infty x^{-p}\\,dx = 1/(p-1)\\). Para \\(p=%d\\), insira \\(p-1\\). (insira um número)", p),
			strconv.Itoa(p-1),
			fmt.Sprintf("Subtraindo um de %d obtém-se %d, e um valor positivo confirma a convergência.", p, p-1),
			f)
	default:
		k := w22N(1, 9)
		f := map[string]string{}
		w22I(f, "k", k)
		return w22P(kp,
			fmt.Sprintf("A fórmula de Euler escreve \\(\\zeta(2k)\\) como um múltiplo racional de \\(\\pi^{2k}\\). Para \\(k=%d\\), insira o expoente de \\(\\pi\\). (insira um número)", k),
			strconv.Itoa(2*k),
			fmt.Sprintf("O expoente é 2k, e 2 vezes %d é %d.", k, 2*k),
			f)
	}
}

func w22Eta(kp int) generator.Problem {
	switch kp {
	case 1:
		s := w22N(2, 9)
		num := (1 << uint(s-1)) - 1
		f := map[string]string{}
		w22I(f, "s", s)
		return w22P(kp,
			fmt.Sprintf("A série eta satisfaz \\(\\eta(s)=(1-2^{1-s})\\zeta(s)\\), e \\(1-2^{1-s}=(2^{s-1}-1)/2^{s-1}\\). Para \\(s=%d\\), insira o numerador. (insira um número)", s),
			strconv.Itoa(num),
			fmt.Sprintf("O numerador é 2 elevado a %d menos um, que é %d.", s-1, num),
			f)
	case 2:
		k := w22N(1, 9)
		f := map[string]string{}
		w22I(f, "k", k)
		return w22P(kp,
			fmt.Sprintf("\\(\\eta(2k)\\) é um múltiplo racional de \\(\\pi^{2k}\\). Para \\(k=%d\\), insira o expoente de \\(\\pi\\). (insira um número)", k),
			strconv.Itoa(2*k),
			fmt.Sprintf("O expoente é 2k, e 2 vezes %d é %d.", k, 2*k),
			f)
	default:
		n := w22N(1, 10)
		dens := []int{1, 2, 6, 12, 60, 60, 420, 840, 2520, 2520}
		f := map[string]string{}
		w22I(f, "n", n)
		return w22P(kp,
			fmt.Sprintf("Para a soma parcial harmônica alternada \\(S_N=\\sum_{n=1}^{N}(-1)^{n-1}/n\\), tome \\(N=%d\\). Insira o denominador de \\(S_N\\) na forma irredutível. (insira um número)", n),
			strconv.Itoa(dens[n-1]),
			fmt.Sprintf("Combinando os primeiros %d termos obtém-se uma fração cujo denominador reduzido é %d.", n, dens[n-1]),
			f)
	}
}

func w22Bernoulli(kp int) generator.Problem {
	switch kp {
	case 1:
		k := w22N(1, 12)
		dens := []int{6, 30, 42, 30, 66, 2730, 6, 510, 798, 330, 138, 2730}
		f := map[string]string{}
		w22I(f, "k", k)
		return w22P(kp,
			fmt.Sprintf("Escreva o número de Bernoulli \\(B_{2k}\\) na forma irredutível. Para \\(k=%d\\), insira o seu denominador. (insira um número)", k),
			strconv.Itoa(dens[k-1]),
			fmt.Sprintf("O denominador reduzido de B no índice %d é %d.", 2*k, dens[k-1]),
			f)
	case 2:
		k := w22N(1, 9)
		f := map[string]string{}
		w22I(f, "k", k)
		return w22P(kp,
			fmt.Sprintf("A fórmula de Euler expressa \\(\\zeta(2k)\\) por meio de \\(B_{2k}\\) e uma potência de \\(\\pi\\). Para \\(k=%d\\), insira o expoente de \\(\\pi\\). (insira um número)", k),
			strconv.Itoa(2*k),
			fmt.Sprintf("A fórmula contém \\((2\\pi)^{2k}\\), então o expoente é %d.", 2*k),
			f)
	default:
		n := w22N(1, 12)
		dens := []int{2, 12, 0, 720, 0, 30240, 0, 1209600, 0, 47900160, 0, 1307674368000}
		f := map[string]string{}
		w22I(f, "n", n)
		return w22P(kp,
			fmt.Sprintf("O coeficiente de \\(x^n\\) em \\(x/(e^x-1)\\) é \\(B_n/n!\\). Para \\(n=%d\\), insira o seu denominador na forma irredutível, ou 0 se o coeficiente se anular. (insira um número)", n),
			strconv.Itoa(dens[n-1]),
			fmt.Sprintf("No índice %d o denominador reduzido é %d, com 0 indicando um termo ímpar que se anula.", n, dens[n-1]),
			f)
	}
}

func w22Double(kp int) generator.Problem {
	switch kp {
	case 1:
		a := w22N(2, 6)
		b := w22N(2, 6)
		d := (a - 1) * (b - 1)
		f := map[string]string{}
		w22I(f, "a", a)
		w22I(f, "b", b)
		return w22P(kp,
			fmt.Sprintf("Para \\(a=%d\\) e \\(b=%d\\), \\(\\sum_{i,j\\ge1} a^{-i} b^{-j} = 1/D\\). Insira \\(D\\). (insira um número)", a, b),
			strconv.Itoa(d),
			fmt.Sprintf("As duas somas geométricas são 1/(a-1) e 1/(b-1), então D é %d vezes %d, que é %d.", a-1, b-1, d),
			f)
	case 2:
		p := w22N(2, 9)
		q := w22N(2, 9)
		f := map[string]string{}
		w22I(f, "p", p)
		w22I(f, "q", q)
		return w22P(kp,
			fmt.Sprintf("A série dupla \\(\\sum 1/(i^p j^q)\\) converge exatamente quando \\(p>1\\) e \\(q>1\\). Para \\(p=%d\\) e \\(q=%d\\), insira \\(p+q\\). (insira um número)", p, q),
			strconv.Itoa(p+q),
			fmt.Sprintf("Ambos os expoentes excedem um, e a soma deles é %d + %d = %d.", p, q, p+q),
			f)
	default:
		ps := []int{2, 4, 6, 8}
		zetaDen := map[int]int{2: 6, 4: 90, 6: 945, 8: 9450}
		p := ps[rand.Intn(len(ps))]
		q := ps[rand.Intn(len(ps))]
		d := zetaDen[p] * zetaDen[q]
		f := map[string]string{}
		w22I(f, "p", p)
		w22I(f, "q", q)
		return w22P(kp,
			fmt.Sprintf("Para \\(p=%d\\) e \\(q=%d\\), \\(\\sum 1/(i^{2p} j^{2q}) = \\pi^{2p+2q}/D\\). Digite \\(D\\). (digite um número)", p, q),
			strconv.Itoa(d),
			fmt.Sprintf("O produto se separa em fatores zeta com denominadores %d e %d, resultando em D = %d.", zetaDen[p], zetaDen[q], d),
			f)
	}
}

func w22Stirling(kp int) generator.Problem {
	switch kp {
	case 1:
		n := w22N(1, 9)
		f := map[string]string{}
		w22I(f, "n", n)
		return w22P(kp,
			fmt.Sprintf("A fórmula de Stirling é \\(n! \\sim \\sqrt{2\\pi n}\\,(n/e)^n\\). Para \\(n=%d\\), o valor sob a raiz quadrada é \\(2\\pi n\\). Digite \\(2n\\). (digite um número)", n),
			strconv.Itoa(2*n),
			fmt.Sprintf("Duas vezes %d é %d, que é o fator que multiplica pi sob a raiz.", n, 2*n),
			f)
	case 2:
		ns := []int{5, 10, 15, 20, 25, 30, 40, 50, 75, 100}
		digits := []int{3, 7, 13, 19, 26, 33, 48, 65, 110, 158}
		i := rand.Intn(len(ns))
		n := ns[i]
		f := map[string]string{}
		w22I(f, "n", n)
		return w22P(kp,
			fmt.Sprintf("Use a aproximação de Stirling para contar os dígitos decimais de \\(n!\\). Para \\(n=%d\\), digite o número de dígitos. (digite um número)", n),
			strconv.Itoa(digits[i]),
			fmt.Sprintf("Stirling fornece o logaritmo na base dez do fatorial logo abaixo de %d, então o número tem %d dígitos.", digits[i], digits[i]),
			f)
	default:
		n := w22N(1, 9)
		f := map[string]string{}
		w22I(f, "n", n)
		return w22P(kp,
			fmt.Sprintf("O fator de correção de Stirling é \\(1+1/(12n)\\). Para \\(n=%d\\), digite \\(12n\\). (digite um número)", n),
			strconv.Itoa(12*n),
			fmt.Sprintf("Doze vezes %d é %d, o denominador da correção.", n, 12*n),
			f)
	}
}

func w22Abel(kp int) generator.Problem {
	switch kp {
	case 1:
		c := w22N(1, 9)
		n := w22N(2, 12)
		f := map[string]string{}
		w22I(f, "c", c)
		w22I(f, "n", n)
		return w22P(kp,
			fmt.Sprintf("A soma de Abel usa as somas parciais \\(A_N=\\sum_{n=1}^{N} a_n\\). Se todo \\(a_n=%d\\) e \\(N=%d\\), digite \\(A_N\\). (digite um número)", c, n),
			strconv.Itoa(c*n),
			fmt.Sprintf("Há %d termos de tamanho %d, então a soma parcial é %d.", n, c, c*n),
			f)
	case 2:
		n := w22N(2, 12)
		ans := n * (n + 1) / 2
		f := map[string]string{}
		w22I(f, "n", n)
		return w22P(kp,
			fmt.Sprintf("Se \\(a_n=n\\) e \\(N=%d\\), a soma parcial \\(A_N\\) é a soma dos primeiros N inteiros. Digite \\(A_N\\). (digite um número)", n),
			strconv.Itoa(ans),
			fmt.Sprintf("A soma triangular é %d vezes %d dividido por dois, que é %d.", n, n+1, ans),
			f)
	default:
		m := w22N(1, 9)
		b := w22N(1, 9)
		f := map[string]string{}
		w22I(f, "m", m)
		w22I(f, "b", b)
		return w22P(kp,
			fmt.Sprintf("O teste de Dirichlet limita \\(|\\sum a_n b_n|\\) por \\(M b_1\\) quando as somas parciais de \\(a_n\\) são limitadas por \\(M\\) e \\(b_n\\) decresce para zero. Para \\(M=%d\\) e \\(b_1=%d\\), digite o limite. (digite um número)", m, b),
			strconv.Itoa(m*b),
			fmt.Sprintf("O limite é o produto %d vezes %d, que é %d.", m, b, m*b),
			f)
	}
}

func w22PowerUniqueness(kp int) generator.Problem {
	switch kp {
	case 1:
		a := w22N(2, 5)
		k := w22N(1, 5)
		ans := 1
		for i := 0; i < k; i++ {
			ans *= a
		}
		f := map[string]string{}
		w22I(f, "a", a)
		w22I(f, "k", k)
		return w22P(kp,
			fmt.Sprintf("A série \\(1/(1-%d x)=\\sum %d^n x^n\\) é única. Digite o coeficiente de \\(x^k\\) para \\(k=%d\\). (digite um número)", a, a, k),
			strconv.Itoa(ans),
			fmt.Sprintf("O coeficiente é %d elevado a %d, que é %d.", a, k, ans),
			f)
	case 2:
		c := w22N(2, 5)
		n := w22N(1, 4)
		ans := 1
		for i := 0; i < n; i++ {
			ans *= c
		}
		f := map[string]string{}
		w22I(f, "c", c)
		w22I(f, "n", n)
		return w22P(kp,
			fmt.Sprintf("Para \\(e^{cx}=\\sum c^n x^n/n!\\), o coeficiente de \\(x^n\\) é \\(c^n/n!\\). Para \\(c=%d\\) e \\(n=%d\\), digite o numerador \\(c^n\\). (digite um número)", c, n),
			strconv.Itoa(ans),
			fmt.Sprintf("O numerador é %d elevado a %d, que é %d.", c, n, ans),
			f)
	default:
		k := w22N(1, 9)
		f := map[string]string{}
		w22I(f, "k", k)
		return w22P(kp,
			fmt.Sprintf("A identidade \\(x/(1-x)^2=\\sum n x^n\\) fixa cada coeficiente. Digite o coeficiente de \\(x^k\\) para \\(k=%d\\). (digite um número)", k),
			strconv.Itoa(k),
			fmt.Sprintf("O coeficiente da k-ésima potência é o próprio k, então em %d é %d.", k, k),
			f)
	}
}

func w22Grouping(kp int) generator.Problem {
	switch kp {
	case 1:
		k := w22N(1, 9)
		d := (2*k - 1) * (2 * k)
		f := map[string]string{}
		w22I(f, "k", k)
		return w22P(kp,
			fmt.Sprintf("O k-ésimo grupo da série harmônica alternada agrupada é \\(1/(2k-1)-1/(2k)=1/D\\). Para \\(k=%d\\), digite \\(D\\). (digite um número)", k),
			strconv.Itoa(d),
			fmt.Sprintf("O denominador é o produto de %d e %d, que é %d.", 2*k-1, 2*k, d),
			f)
	case 2:
		n := w22N(1, 9)
		ans := 4*n - 1
		f := map[string]string{}
		w22I(f, "n", n)
		return w22P(kp,
			fmt.Sprintf("O n-ésimo grupo é \\(1/(2n-1)-1/(2n)\\). Para \\(n=%d\\), digite a soma de seus dois denominadores. (digite um número)", n),
			strconv.Itoa(ans),
			fmt.Sprintf("Os denominadores são %d e %d, cuja soma é %d.", 2*n-1, 2*n, ans),
			f)
	default:
		k := w22N(1, 9)
		ans := 1 << uint(k)
		f := map[string]string{}
		w22I(f, "k", k)
		return w22P(kp,
			fmt.Sprintf("Uma série geométrica é agrupada em blocos de k termos. O primeiro bloco soma \\((2^k-1)/2^{k-1}\\). Para \\(k=%d\\), digite \\(2^k\\). (digite um número)", k),
			strconv.Itoa(ans),
			fmt.Sprintf("Dois elevado a %d é %d.", k, ans),
			f)
	}
}

func w22Generating(kp int) generator.Problem {
	switch kp {
	case 1:
		c := w22N(2, 9)
		f := map[string]string{}
		w22I(f, "c", c)
		return w22P(kp,
			fmt.Sprintf("A sequência \\(a_n=%d^n\\) tem função geradora \\(1/(1-cx)\\). Digite \\(c\\). (digite um número)", c),
			strconv.Itoa(c),
			fmt.Sprintf("A razão entre termos consecutivos é %d, então a função geradora é 1/(1-%d x).", c, c),
			f)
	case 2:
		m := w22N(2, 5)
		k := w22N(1, 6)
		ans := w22Binom(k+m-1, m-1)
		f := map[string]string{}
		w22I(f, "m", m)
		w22I(f, "k", k)
		return w22P(kp,
			fmt.Sprintf("A expansão \\(1/(1-x)^m=\\sum \\binom{n+m-1}{m-1}x^n\\) fornece cada coeficiente. Para \\(m=%d\\) e \\(k=%d\\), digite o coeficiente de \\(x^k\\). (digite um número)", m, k),
			strconv.Itoa(ans),
			fmt.Sprintf("O coeficiente é o número binomial com topo %d e base %d, que é %d.", k+m-1, m-1, ans),
			f)
	default:
		k := w22N(1, 10)
		ans := w22Fib(k)
		f := map[string]string{}
		w22I(f, "k", k)
		return w22P(kp,
			fmt.Sprintf("A função geradora de Fibonacci \\(1/(1-x-x^2)\\) tem coeficientes \\(F_0=F_1=1\\) e \\(F_n=F_{n-1}+F_{n-2}\\). Digite \\(F_k\\) para \\(k=%d\\). (digite um número)", k),
			strconv.Itoa(ans),
			fmt.Sprintf("Levando a recorrência até o índice %d obtém-se %d.", k, ans),
			f)
	}
}

func w22ArithmeticoGeometric(kp int) generator.Problem {
	switch kp {
	case 1:
		a := w22N(1, 9)
		d := w22N(1, 9)
		ans := 2*a + 2*d
		f := map[string]string{}
		w22I(f, "a", a)
		w22I(f, "d", d)
		return w22P(kp,
			fmt.Sprintf("Para \\(a=%d\\) e \\(d=%d\\), calcule \\(\\sum_{n\\ge0}(a+nd)/2^n\\). (digite um número)", a, d),
			strconv.Itoa(ans),
			fmt.Sprintf("As duas somas padrão são 2 e 2, então o total é 2 vezes %d mais 2 vezes %d, que é %d.", a, d, ans),
			f)
	case 2:
		A := w22N(1, 9)
		D := w22N(1, 9)
		ans := 3*A + 3*D
		f := map[string]string{}
		w22I(f, "a", 2*A)
		w22I(f, "d", 4*D)
		w22I(f, "A", A)
		w22I(f, "D", D)
		return w22P(kp,
			fmt.Sprintf("Para \\(a=%d\\) e \\(d=%d\\), calcule \\(\\sum_{n\\ge0}(a+nd)/3^n\\). (digite um número)", 2*A, 4*D),
			strconv.Itoa(ans),
			fmt.Sprintf("A soma é 3/2 vezes %d mais 3/4 vezes %d, o que simplifica para %d.", 2*A, 4*D, ans),
			f)
	default:
		A := w22N(1, 9)
		D := w22N(1, 9)
		ans := 4*A + 4*D
		f := map[string]string{}
		w22I(f, "a", 3*A)
		w22I(f, "d", 9*D)
		w22I(f, "A", A)
		w22I(f, "D", D)
		return w22P(kp,
			fmt.Sprintf("Para \\(a=%d\\) e \\(d=%d\\), calcule \\(\\sum_{n\\ge0}(a+nd)/4^n\\). (insira um número)", 3*A, 9*D),
			strconv.Itoa(ans),
			fmt.Sprintf("A soma é 4/3 vezes %d mais 4/9 vezes %d, o que simplifica para %d.", 3*A, 9*D, ans),
			f)
	}
}

func w22CrossSections(kp int) generator.Problem {
	switch kp {
	case 1:
		s := w22N(2, 9)
		h := w22N(2, 9)
		ans := s * s * h
		f := map[string]string{}
		w22I(f, "s", s)
		w22I(f, "h", h)
		return w22P(kp,
			fmt.Sprintf("Um sólido de altura %d tem seções transversais quadradas de lado %d. Insira seu volume. (insira um número)", h, s),
			strconv.Itoa(ans),
			fmt.Sprintf("Cada fatia tem área %d vezes %d, e empilhar %d fatias dá %d.", s, s, h, ans),
			f)
	case 2:
		a := w22N(1, 5)
		b := 3 * a
		h := 3 * w22N(1, 5)
		ans := b * b * h / 3
		f := map[string]string{}
		w22I(f, "b", b)
		w22I(f, "h", h)
		return w22P(kp,
			fmt.Sprintf("Uma pirâmide tem base quadrada de lado %d e altura %d. Insira seu volume. (insira um número)", b, h),
			strconv.Itoa(ans),
			fmt.Sprintf("O volume é um terço da área da base vezes a altura: %d vezes %d dividido por três é %d.", b*b, h, ans),
			f)
	default:
		c := w22N(1, 9)
		a := 3 * w22N(1, 5)
		ans := c * a * a * a / 3
		f := map[string]string{}
		w22I(f, "c", c)
		w22I(f, "a", a)
		return w22P(kp,
			fmt.Sprintf("Um sólido tem área de seção transversal \\(A(x)=%d x^2\\) para \\(0\\le x\\le %d\\). Insira seu volume. (insira um número)", c, a),
			strconv.Itoa(ans),
			fmt.Sprintf("Integrando, obtém-se %d vezes %d ao cubo dividido por três, que é %d.", c, a, ans),
			f)
	}
}

func w22ParametricLength(kp int) generator.Problem {
	switch kp {
	case 1:
		trips := [][3]int{{3, 4, 5}, {6, 8, 10}, {5, 12, 13}, {8, 15, 17}, {7, 24, 25}, {9, 40, 41}, {20, 21, 29}, {12, 35, 37}}
		t := trips[rand.Intn(len(trips))]
		f := map[string]string{}
		w22I(f, "a", t[0])
		w22I(f, "b", t[1])
		return w22P(kp,
			fmt.Sprintf("A curva \\((x,y)=(%d t,%d t)\\) vai de \\(t=0\\) a \\(t=1\\). Insira seu comprimento. (insira um número)", t[0], t[1]),
			strconv.Itoa(t[2]),
			fmt.Sprintf("A velocidade constante é a raiz quadrada de %d ao quadrado mais %d ao quadrado, que é %d.", t[0], t[1], t[2]),
			f)
	case 2:
		a := w22N(2, 9)
		b := w22N(2, 9)
		f := map[string]string{}
		w22I(f, "a", a)
		w22I(f, "b", b)
		return w22P(kp,
			fmt.Sprintf("A elipse \\((x,y)=(%d\\cos t,%d\\sin t)\\) tem velocidade \\(\\sqrt{a^2\\sin^2 t+b^2\\cos^2 t}\\). Para esses valores, insira a velocidade em \\(t=0\\). (insira um número)", a, b),
			strconv.Itoa(b),
			fmt.Sprintf("Em t igual a zero o termo do seno se anula e a velocidade é o segundo semieixo, %d.", b),
			f)
	default:
		quads := [][4]int{{1, 2, 2, 3}, {2, 3, 6, 7}, {1, 4, 8, 9}, {4, 4, 7, 9}, {2, 6, 9, 11}, {6, 6, 7, 11}, {3, 4, 12, 13}, {2, 10, 11, 15}}
		q := quads[rand.Intn(len(quads))]
		f := map[string]string{}
		w22I(f, "a", q[0])
		w22I(f, "b", q[1])
		w22I(f, "c", q[2])
		return w22P(kp,
			fmt.Sprintf("A reta \\((x,y,z)=(%d t,%d t,%d t)\\) vai de \\(t=0\\) a \\(t=1\\). Insira seu comprimento. (insira um número)", q[0], q[1], q[2]),
			strconv.Itoa(q[3]),
			fmt.Sprintf("O comprimento é a raiz quadrada da soma dos três quadrados, que é %d.", q[3]),
			f)
	}
}

func w22ParametricArea(kp int) generator.Problem {
	switch kp {
	case 1:
		a := 3 * w22N(1, 5)
		ans := a * a * a / 3
		f := map[string]string{}
		w22I(f, "a", a)
		return w22P(kp,
			fmt.Sprintf("A curva \\((x,y)=(t,t^2)\\) vai de \\(t=0\\) a \\(t=%d\\). Insira a área sob ela. (insira um número)", a),
			strconv.Itoa(ans),
			fmt.Sprintf("A área é a integral de y dx, que é %d ao cubo sobre três, ou %d.", a, ans),
			f)
	case 2:
		a := 3 * w22N(1, 5)
		ans := 2 * a * a * a / 3
		f := map[string]string{}
		w22I(f, "a", a)
		return w22P(kp,
			fmt.Sprintf("A curva \\((x,y)=(t^2,t)\\) vai de \\(t=0\\) a \\(t=%d\\). Insira a área sob ela. (insira um número)", a),
			strconv.Itoa(ans),
			fmt.Sprintf("Aqui dx é 2t dt, então a área é duas vezes %d ao cubo sobre três, ou %d.", a, ans),
			f)
	default:
		A := w22N(1, 6)
		B := w22N(1, 6)
		a := 2 * A
		b := 2 * B
		f := map[string]string{}
		w22I(f, "a", a)
		w22I(f, "b", b)
		return w22P(kp,
			fmt.Sprintf("A elipse com semieixos \\(a=%d\\) e \\(b=%d\\) delimita uma área \\(\\pi ab/4\\) no primeiro quadrante. Insira o coeficiente de \\(\\pi\\). (insira um número)", a, b),
			strconv.Itoa(A*B),
			fmt.Sprintf("O coeficiente é %d vezes %d dividido por quatro, que é %d.", a, b, A*B),
			f)
	}
}

func w22BetaGamma(kp int) generator.Problem {
	switch kp {
	case 1:
		p := w22N(2, 6)
		q := w22N(2, 6)
		num := w22Fact(p-1) * w22Fact(q-1)
		den := w22Fact(p + q - 1)
		g := w22GCD(num, den)
		ans := den / g
		f := map[string]string{}
		w22I(f, "p", p)
		w22I(f, "q", q)
		return w22P(kp,
			fmt.Sprintf("A integral beta satisfaz \\(B(p,q)=(p-1)!(q-1)!/(p+q-1)!\\). Para \\(p=%d\\) e \\(q=%d\\), insira o denominador de \\(B(p,q)\\) na forma irredutível. (insira um número)", p, q),
			strconv.Itoa(ans),
			fmt.Sprintf("O denominador não reduzido é %d; cancelando o fator comum %d, resta %d.", den, g, ans),
			f)
	case 2:
		k := w22N(2, 10)
		ans := w22Fact(k - 1)
		f := map[string]string{}
		w22I(f, "k", k)
		return w22P(kp,
			fmt.Sprintf("A função gama satisfaz \\(\\Gamma(k)=(k-1)!\\). Para \\(k=%d\\), insira \\(\\Gamma(k)\\). (insira um número)", k),
			strconv.Itoa(ans),
			fmt.Sprintf("O fatorial de %d é %d.", k-1, ans),
			f)
	default:
		p := w22N(2, 9)
		f := map[string]string{}
		w22I(f, "p", p)
		return w22P(kp,
			fmt.Sprintf("Para \\(p=%d\\), \\(B(p,1)=1/p\\). Insira o denominador na forma irredutível. (insira um número)", p),
			strconv.Itoa(p),
			fmt.Sprintf("A fração é 1 sobre %d, então o denominador é %d.", p, p),
			f)
	}
}

func w22Unbounded(kp int) generator.Problem {
	switch kp {
	case 1:
		k := w22N(2, 9)
		f := map[string]string{}
		w22I(f, "k", k)
		return w22P(kp,
			fmt.Sprintf("Para \\(p=1-1/k\\) com \\(k=%d\\), a integral imprópria \\(\\int_0^1 x^{-p}\\,dx\\) é igual a \\(k\\). Insira seu valor. (insira um número)", k),
			strconv.Itoa(k),
			fmt.Sprintf("A primitiva é x elevado a 1-p sobre 1-p, e nesse expoente o valor é %d.", k),
			f)
	case 2:
		m := w22N(1, 9)
		ans := 2 * m
		f := map[string]string{}
		w22I(f, "m", m)
		return w22P(kp,
			fmt.Sprintf("Insira \\(\\int_0^{%d} x^{-1/2}\\,dx\\). (insira um número)", m*m),
			strconv.Itoa(ans),
			fmt.Sprintf("A primitiva é 2 raiz quadrada de x; avaliada em %d dá duas vezes %d, ou %d.", m*m, m, ans),
			f)
	default:
		k := w22N(1, 9)
		f := map[string]string{}
		w22I(f, "k", k)
		return w22P(kp,
			fmt.Sprintf("Insira \\(\\int_{e^{-k}}^{1} \\frac{dx}{x}\\) para \\(k=%d\\). (insira um número)", k),
			strconv.Itoa(k),
			fmt.Sprintf("A integral é menos o logaritmo natural do limite inferior, que é %d.", k),
			f)
	}
}

func w22Pumping(kp int) generator.Problem {
	switch kp {
	case 1:
		r := w22N(1, 5)
		h := 2 * w22N(1, 5)
		ans := r * r * h * h / 2
		f := map[string]string{}
		w22I(f, "r", r)
		w22I(f, "h", h)
		return w22P(kp,
			fmt.Sprintf("Um tanque cilíndrico cheio de raio %d e altura %d é bombeado até o topo. Com densidade de peso unitária, \\(W/\\pi=r^2h^2/2\\). Insira \\(W/\\pi\\). (insira um número)", r, h),
			strconv.Itoa(ans),
			fmt.Sprintf("O coeficiente é %d ao quadrado vezes %d ao quadrado dividido por dois, que é %d.", r, h, ans),
			f)
	case 2:
		l := w22N(1, 5)
		w := w22N(1, 5)
		h := 2 * w22N(1, 5)
		ans := l * w * h * h / 2
		f := map[string]string{}
		w22I(f, "l", l)
		w22I(f, "w", w)
		w22I(f, "h", h)
		return w22P(kp,
			fmt.Sprintf("Um tanque retangular cheio de %d por %d por %d é bombeado até o topo. Com densidade de peso unitária, \\(W=lwh^2/2\\). Insira \\(W\\). (insira um número)", l, w, h),
			strconv.Itoa(ans),
			fmt.Sprintf("O coeficiente é %d vezes %d vezes %d ao quadrado dividido por dois, que é %d.", l, w, h, ans),
			f)
	default:
		r := w22N(1, 5)
		h := 2 * w22N(1, 5)
		extra := w22N(1, 5)
		ans := r * r * h * (h/2 + extra)
		f := map[string]string{}
		w22I(f, "r", r)
		w22I(f, "h", h)
		w22I(f, "extra", extra)
		return w22P(kp,
			fmt.Sprintf("Um tanque cilíndrico cheio de raio %d e altura %d é bombeado %d unidades acima do seu topo. Com densidade de peso unitária, \\(W/\\pi=r^2h(h/2+e)\\) onde e é a altura extra. Insira \\(W/\\pi\\). (insira um número)", r, h, extra),
			strconv.Itoa(ans),
			fmt.Sprintf("O colchete é %d/2 + %d, e multiplicando por %d ao quadrado vezes %d dá %d.", h, extra, r, h, ans),
			f)
	}
}

func w22Simpson38(kp int) generator.Problem {
	switch kp {
	case 1:
		f0 := w22N(1, 9)
		f1 := w22N(1, 9)
		f2 := w22N(1, 9)
		f3 := w22N(1, 9)
		ans := f0 + 3*f1 + 3*f2 + f3
		f := map[string]string{}
		w22I(f, "f0", f0)
		w22I(f, "f1", f1)
		w22I(f, "f2", f2)
		w22I(f, "f3", f3)
		return w22P(kp,
			fmt.Sprintf("Um painel da regra dos três oitavos usa pesos 1, 3, 3, 1. Para os valores \\(f_0=%d\\), \\(f_1=%d\\), \\(f_2=%d\\) e \\(f_3=%d\\), insira a soma ponderada. (insira um número)", f0, f1, f2, f3),
			strconv.Itoa(ans),
			fmt.Sprintf("A soma é %d mais três vezes %d mais três vezes %d mais %d, que é %d.", f0, f1, f2, f3, ans),
			f)
	case 2:
		v := [7]int{}
		for i := range v {
			v[i] = w22N(1, 9)
		}
		ans := v[0] + 3*v[1] + 3*v[2] + 2*v[3] + 3*v[4] + 3*v[5] + v[6]
		f := map[string]string{}
		for i := range v {
			w22I(f, fmt.Sprintf("f%d", i), v[i])
		}
		return w22P(kp,
			fmt.Sprintf("Uma regra dos três oitavos composta sobre seis subintervalos usa pesos 1, 3, 3, 2, 3, 3, 1. Para os valores \\(f_0=%d\\), \\(f_1=%d\\), \\(f_2=%d\\), \\(f_3=%d\\), \\(f_4=%d\\), \\(f_5=%d\\) e \\(f_6=%d\\), insira a soma ponderada. (insira um número)", v[0], v[1], v[2], v[3], v[4], v[5], v[6]),
			strconv.Itoa(ans),
			fmt.Sprintf("Aplicando os pesos em ordem obtém-se o total %d.", ans),
			f)
	default:
		a := w22N(0, 5)
		step := w22N(1, 4)
		b := a + 3*step
		f := map[string]string{}
		w22I(f, "a", a)
		w22I(f, "b", b)
		return w22P(kp,
			fmt.Sprintf("A regra dos três oitavos em \\([%d,%d]\\) usa três subintervalos. Insira o tamanho do passo \\(h=(b-a)/3\\). (insira um número)", a, b),
			strconv.Itoa(step),
			fmt.Sprintf("A largura é %d, e dividindo por três dá %d.", b-a, step),
			f)
	}
}

func w22Stieltjes(kp int) generator.Problem {
	switch kp {
	case 1:
		n := w22N(2, 12)
		ans := n * (n + 1) / 2
		f := map[string]string{}
		w22I(f, "n", n)
		return w22P(kp,
			fmt.Sprintf("O integrador \\(g(x)=\\lfloor x\\rfloor\\) salta de um em cada inteiro positivo. Com \\(f(x)=x\\) e um limite superior de %d, insira \\(\\int_0^{%d} f\\,dg\\). (insira um número)", n, n),
			strconv.Itoa(ans),
			fmt.Sprintf("Os saltos coletam f de 1 até %d, uma soma triangular igual a %d.", n, ans),
			f)
	case 2:
		c1 := w22N(1, 5)
		c2 := w22N(1, 5)
		c3 := w22N(1, 5)
		ans := c1 + 2*c2 + 3*c3
		f := map[string]string{}
		w22I(f, "c1", c1)
		w22I(f, "c2", c2)
		w22I(f, "c3", c3)
		return w22P(kp,
			fmt.Sprintf("Um integrador salta de %d, %d e %d em x igual a 1, 2 e 3. Com \\(f(x)=x\\), insira \\(\\int_0^3 f\\,dg\\). (insira um número)", c1, c2, c3),
			strconv.Itoa(ans),
			fmt.Sprintf("Cada salto contribui com seu tamanho vezes sua localização: %d + %d + %d = %d.", c1, 2*c2, 3*c3, ans),
			f)
	default:
		a := w22N(2, 9)
		ans := a * a
		f := map[string]string{}
		w22I(f, "a", a)
		return w22P(kp,
			fmt.Sprintf("Para \\(g(x)=x^2\\) e \\(f(x)=1\\), insira \\(\\int_0^{%d} f\\,dg\\). (insira um número)", a),
			strconv.Itoa(ans),
			fmt.Sprintf("A integral é g avaliada entre zero e %d, que é %d.", a, ans),
			f)
	}
}

func w22Holder(kp int) generator.Problem {
	switch kp {
	case 1:
		p := w22N(2, 9)
		f := map[string]string{}
		w22I(f, "p", p)
		return w22P(kp,
			fmt.Sprintf("O expoente conjugado satisfaz \\(1/p+1/q=1\\), então \\(q=p/(p-1)\\). Para \\(p=%d\\), insira o denominador de \\(q\\) na forma irredutível. (insira um número)", p),
			strconv.Itoa(p-1),
			fmt.Sprintf("A fração é %d sobre %d na forma irredutível, então o denominador é %d.", p, p-1, p-1),
			f)
	case 2:
		a := w22N(1, 9)
		p := w22N(2, 5)
		ans := a*p + 1
		f := map[string]string{}
		w22I(f, "a", a)
		w22I(f, "p", p)
		return w22P(kp,
			fmt.Sprintf("A desigualdade de Hölder emparelha \\(f\\) com um expoente \\(p\\). Para \\(f(x)=x^a\\) no intervalo unitário, \\(\\int_0^1 f^p\\,dx=1/(ap+1)\\). Para \\(a=%d\\) e \\(p=%d\\), insira o denominador. (insira um número)", a, p),
			strconv.Itoa(ans),
			fmt.Sprintf("O produto dos expoentes é %d, e adicionando um dá %d.", a*p, ans),
			f)
	default:
		p := w22N(2, 9)
		ans := 2*p - 1
		f := map[string]string{}
		w22I(f, "p", p)
		return w22P(kp,
			fmt.Sprintf("Para \\(p=%d\\), o conjugado é \\(q=p/(p-1)\\). Insira a soma do numerador e do denominador de \\(q\\) na forma irredutível. (insira um número)", p),
			strconv.Itoa(ans),
			fmt.Sprintf("A fração é %d sobre %d, e seu numerador mais denominador é %d.", p, p-1, ans),
			f)
	}
}

func w22Jensen(kp int) generator.Problem {
	switch kp {
	case 1:
		a := w22N(1, 9)
		m := w22N(1, 5)
		b := a + 2*m
		ans := m * m
		f := map[string]string{}
		w22I(f, "a", a)
		w22I(f, "b", b)
		return w22P(kp,
			fmt.Sprintf("Para a função convexa \\(f(x)=x^2\\), a lacuna de Jensen em %d e %d é \\((f(a)+f(b))/2-f((a+b)/2)\\). Insira a lacuna. (insira um número)", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("A lacuna é igual à metade da diferença ao quadrado, e metade de %d ao quadrado é %d.", b-a, ans),
			f)
	case 2:
		A := w22N(1, 5)
		l := 6 * A
		ans := l * l / 12
		f := map[string]string{}
		w22I(f, "l", l)
		return w22P(kp,
			fmt.Sprintf("Para \\(f(x)=x^2\\) em \\([0,%d]\\), a forma integral de Jensen dá uma lacuna de \\(L^2/12\\). Insira a lacuna. (insira um número)", l),
			strconv.Itoa(ans),
			fmt.Sprintf("Elevando %d ao quadrado e dividindo por doze dá %d.", l, ans),
			f)
	default:
		a := w22N(0, 9)
		m := w22N(1, 5)
		b := a + 3*m
		ans := 2 * m * m
		f := map[string]string{}
		w22I(f, "a", a)
		w22I(f, "b", b)
		return w22P(kp,
			fmt.Sprintf("Para \\(f(x)=x^2\\) com pesos 1/3 e 2/3 em %d e %d, a lacuna de Jensen ponderada é \\((2/9)(b-a)^2\\). Insira a lacuna. (insira um número)", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("A diferença é %d, e dois nonos do seu quadrado é %d.", b-a, ans),
			f)
	}
}

func w22RadialMass(kp int) generator.Problem {
	switch kp {
	case 1:
		r := w22N(1, 9)
		rho := w22N(1, 9)
		ans := rho * r * r
		f := map[string]string{}
		w22I(f, "r", r)
		w22I(f, "rho", rho)
		return w22P(kp,
			fmt.Sprintf("Um disco de raio %d tem densidade constante %d. Sua massa é \\(\\pi\\rho R^2\\). Insira \\(M/\\pi\\). (insira um número)", r, rho),
			strconv.Itoa(ans),
			fmt.Sprintf("O coeficiente é %d vezes %d ao quadrado, que é %d.", rho, r, ans),
			f)
	case 2:
		A := w22N(1, 5)
		r := 3 * A
		k := w22N(1, 9)
		ans := 18 * k * A * A * A
		f := map[string]string{}
		w22I(f, "r", r)
		w22I(f, "k", k)
		return w22P(kp,
			fmt.Sprintf("Um disco de raio %d tem densidade \\(\\rho(r)=%d r\\). Sua massa é \\(2\\pi k R^3/3\\). Insira \\(M/\\pi\\). (insira um número)", r, k),
			strconv.Itoa(ans),
			fmt.Sprintf("O coeficiente é dois terços de %d vezes %d ao cubo, que é %d.", k, r, ans),
			f)
	default:
		A := w22N(1, 5)
		r := 3 * A
		k := w22N(1, 9)
		ans := 9 * k * A * A * A
		f := map[string]string{}
		w22I(f, "r", r)
		w22I(f, "k", k)
		return w22P(kp,
			fmt.Sprintf("Um disco de raio %d tem densidade \\(\\rho(r)=%d(R-r)\\). Sua massa é \\(\\pi k R^3/3\\). Insira \\(M/\\pi\\). (insira um número)", r, k),
			strconv.Itoa(ans),
			fmt.Sprintf("O coeficiente é um terço de %d vezes %d ao cubo, que é %d.", k, r, ans),
			f)
	}
}
