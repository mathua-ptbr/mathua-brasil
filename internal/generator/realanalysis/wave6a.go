package realanalysis

// Wave 6a real analysis: sixteen seeded integer families across order, sequence,
// limit, derivative and inverse-function concepts. Every family publishes the
// operands its integer answer follows from in Facts, every stem asks for a
// number, and every draw is built so the arithmetic can be checked by hand.

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave6A(reg *generator.Registry) {
	for id, kind := range map[string]string{
		"ra.order.dedekind":         "dedekind",
		"ra.order.well_ordering":    "well_ordering",
		"ra.order.cardinal":         "cardinal",
		"ra.seq.root_test":          "root_test",
		"ra.seq.integral_test":      "integral_test",
		"ra.seq.cesaro":             "cesaro",
		"ra.seq.dirichlet":          "dirichlet",
		"ra.limit.oscillation":      "oscillation",
		"ra.limit.semicontinuity":   "semicontinuity",
		"ra.limit.dini":             "dini",
		"ra.limit.uniform_limit":    "uniform_limit",
		"ra.deriv.rolle":            "rolle",
		"ra.deriv.convex":           "convex",
		"ra.deriv.jensen":           "jensen",
		"ra.deriv.lipschitz":        "lipschitz",
		"ra.deriv.inverse_function": "inverse_function",
	} {
		reg.Register(id, &w6aGen{kind: kind})
	}
}

type w6aGen struct{ kind string }

func (g *w6aGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "dedekind":
		return w6aNoReadOff(func() generator.Problem { return w6aDedekind(kp) })
	case "well_ordering":
		return w6aNoReadOff(func() generator.Problem { return w6aWellOrdering(kp) })
	case "cardinal":
		return w6aNoReadOff(func() generator.Problem { return w6aCardinal(kp) })
	case "root_test":
		return w6aNoReadOff(func() generator.Problem { return w6aRootTest(kp) })
	case "integral_test":
		return w6aNoReadOff(func() generator.Problem { return w6aIntegralTest(kp) })
	case "cesaro":
		return w6aNoReadOff(func() generator.Problem { return w6aCesaro(kp) })
	case "dirichlet":
		return w6aNoReadOff(func() generator.Problem { return w6aDirichlet(kp) })
	case "oscillation":
		return w6aNoReadOff(func() generator.Problem { return w6aOscillation(kp) })
	case "semicontinuity":
		return w6aNoReadOff(func() generator.Problem { return w6aSemicontinuity(kp) })
	case "dini":
		return w6aNoReadOff(func() generator.Problem { return w6aDini(kp) })
	case "uniform_limit":
		return w6aNoReadOff(func() generator.Problem { return w6aUniformLimit(kp) })
	case "rolle":
		return w6aNoReadOff(func() generator.Problem { return w6aRolle(kp) })
	case "convex":
		return w6aNoReadOff(func() generator.Problem { return w6aConvex(kp) })
	case "jensen":
		return w6aNoReadOff(func() generator.Problem { return w6aJensen(kp) })
	case "lipschitz":
		return w6aNoReadOff(func() generator.Problem { return w6aLipschitz(kp) })
	case "inverse_function":
		return w6aNoReadOff(func() generator.Problem { return w6aInverseFunction(kp) })
	}
	return generator.Problem{Question: "Quanto é 2 + 2? (insira um número)", Answer: "4", Explanation: "2 + 2 = 4.", KPOrdinal: kp}
}

// w6aNoReadOff redraws a bounded number of times when the integer answer would
// appear in the stem as a standalone token. A redraw is cheaper than a stem
// that hands the learner the number, and the ceiling keeps a family that can
// never satisfy the check from looping forever.
func w6aNoReadOff(build func() generator.Problem) generator.Problem {
	var p generator.Problem
	for i := 0; i < generator.MaxDrawAttempts; i++ {
		p = build()
		if !w6aLeaks(p.Question, p.Answer) {
			return p
		}
	}
	return p
}

func w6aLeaks(stem, ans string) bool {
	if ans == "" {
		return false
	}
	if len(ans) == 1 && ans[0] >= '0' && ans[0] <= '9' {
		return false
	}
	for i := 0; i+len(ans) <= len(stem); {
		j := strings.Index(stem[i:], ans)
		if j < 0 {
			return false
		}
		j += i
		before := j == 0 || !w6aWordByte(stem[j-1])
		after := j+len(ans) == len(stem) || !w6aWordByte(stem[j+len(ans)])
		if before && after {
			return true
		}
		i = j + 1
	}
	return false
}

func w6aWordByte(b byte) bool {
	return b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b == '_'
}

func w6aR(kp int, q, a, ex string, facts map[string]string) generator.Problem {
	if facts == nil {
		facts = map[string]string{}
	}
	facts["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: facts, KPOrdinal: kp}
}

func w6aRI(m map[string]string, k string, v int) { m[k] = strconv.Itoa(v) }

func w6aRR(lo, hi int) int {
	if hi <= lo {
		return lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func w6aRNZ(lo, hi int) int {
	if hi <= lo {
		return lo
	}
	for {
		if v := w6aRR(lo, hi); v != 0 {
			return v
		}
	}
}

func w6aMax(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func w6aMin(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func w6aAbs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// w6aDedekind: a rational cut below r. The least integer upper bound is
// ceil(r) and the greatest integer inside the cut is floor(r); both are asked
// for directly or combined, so the answer stays an integer.
func w6aDedekind(kp int) generator.Problem {
	f := map[string]string{}
	k := w6aRR(-4, 11)
	switch kp {
	case 1:
		num := 2*k + 1
		w6aRI(f, "k", k)
		w6aRI(f, "numerator", num)
		w6aRI(f, "denominator", 2)
		ans := k + 1
		return w6aR(kp, fmt.Sprintf("Um corte de Dedekind é o conjunto de todos os racionais \\(q\\) com \\(q<\\frac{%d}{2}\\). Qual é a menor cota superior inteira do corte? (digite um número)", num), strconv.Itoa(ans),
			fmt.Sprintf("O corte está abaixo de \\(\\frac{%d}{2}=%d+\\frac{1}{2}\\), então o menor inteiro maior ou igual ao corte é %d.", num, k, ans), f)
	case 2:
		num := 3*k + 1
		w6aRI(f, "k", k)
		w6aRI(f, "numerator", num)
		w6aRI(f, "denominator", 3)
		ans := k
		return w6aR(kp, fmt.Sprintf("Um corte de Dedekind é o conjunto de todos os racionais \\(q\\) com \\(q<\\frac{%d}{3}\\). Qual é o maior inteiro que pertence ao corte? (digite um número)", num), strconv.Itoa(ans),
			fmt.Sprintf("O corte está abaixo de \\(\\frac{%d}{3}=%d+\\frac{1}{3}\\), então o maior inteiro abaixo do corte é %d.", num, k, ans), f)
	default:
		num := 4*k + 3
		w6aRI(f, "k", k)
		w6aRI(f, "numerator", num)
		w6aRI(f, "denominator", 4)
		ans := 2*k + 1
		return w6aR(kp, fmt.Sprintf("Um corte de Dedekind é o conjunto de todos os racionais \\(q\\) com \\(q<\\frac{%d}{4}\\). Qual é a soma do maior inteiro no corte com a menor cota superior inteira do corte? (digite um número)", num), strconv.Itoa(ans),
			fmt.Sprintf("O corte está abaixo de \\(\\frac{%d}{4}=%d+\\frac{3}{4}\\). Seu maior inteiro é %d e sua menor cota superior inteira é %d, então a soma é \\(%d+%d=%d\\).", num, k, k, k+1, k, k+1, ans), f)
	}
}

// w6aWellOrdering: a finite well-order is a listing, so ranks are positions in
// the listing. Values are drawn above twenty so a rank can never coincide with
// a printed value.
func w6aWellOrdering(kp int) generator.Problem {
	f := map[string]string{}
	n := w6aRR(8, 12)
	perm := rand.Perm(26)[:n]
	vals := make([]int, n)
	parts := make([]string, n)
	for i := range vals {
		vals[i] = perm[i] + 20
		parts[i] = strconv.Itoa(vals[i])
	}
	order := strings.Join(parts, ", ")
	w6aRI(f, "count", n)
	f["order"] = order
	switch kp {
	case 1:
		i := rand.Intn(n)
		w6aRI(f, "target", vals[i])
		ans := i + 1
		return w6aR(kp, fmt.Sprintf("Um conjunto finito está bem ordenado como \\(v_1\\prec v_2\\prec\\cdots\\prec v_{%d}\\), com valores \\((%s)\\). Qual é a posição (com índice começando em 1) do valor %d? (digite um número)", n, order, vals[i]), strconv.Itoa(ans),
			fmt.Sprintf("Os valores estão listados em boa ordem, então %d é o %d-ésimo valor e sua posição é %d.", vals[i], ans, ans), f)
	case 2:
		imax := 0
		for i, v := range vals {
			if v > vals[imax] {
				imax = i
			}
		}
		w6aRI(f, "largest", vals[imax])
		ans := imax + 1
		return w6aR(kp, fmt.Sprintf("Um conjunto finito está bem ordenado como \\(v_1\\prec\\cdots\\prec v_{%d}\\), com valores \\((%s)\\). Qual é a posição (com índice começando em 1) do maior valor? (digite um número)", n, order), strconv.Itoa(ans),
			fmt.Sprintf("O maior valor é %d, e ele é o %d-ésimo valor da listagem, então sua posição é %d.", vals[imax], ans, ans), f)
	default:
		i := rand.Intn(n - 1)
		j := i + 1 + rand.Intn(n-i-1)
		w6aRI(f, "first", vals[i])
		w6aRI(f, "second", vals[j])
		ans := j - i - 1
		return w6aR(kp, fmt.Sprintf("Um conjunto finito está bem ordenado como \\(v_1\\prec\\cdots\\prec v_{%d}\\), com valores \\((%s)\\). Quantos elementos estão estritamente entre os valores %d e %d nesta boa ordem? (digite um número)", n, order, vals[i], vals[j]), strconv.Itoa(ans),
			fmt.Sprintf("Os valores %d e %d ocupam as posições %d e %d, então \\(%d-%d-1=%d\\) valores estão entre eles.", vals[i], vals[j], i+1, j+1, j+1, i+1, ans), f)
	}
}

func w6aCardinal(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		n := w6aRR(1, 10)
		w6aRI(f, "n", n)
		ans := 1 << n
		return w6aR(kp, fmt.Sprintf("Um conjunto \\(A\\) tem %d elementos. Quantos elementos tem seu conjunto das partes? (digite um número)", n), strconv.Itoa(ans),
			fmt.Sprintf("Cada elemento é incluído ou excluído, então o conjunto das partes tem \\(2^{%d}=%d\\) elementos.", n, ans), f)
	case 2:
		a, b := w6aRR(2, 9), w6aRR(2, 9)
		w6aRI(f, "a", a)
		w6aRI(f, "b", b)
		ans := a * b
		return w6aR(kp, fmt.Sprintf("Conjuntos finitos \\(A\\) e \\(B\\) têm %d e %d elementos. Qual é a cardinalidade de \\(A\\times B\\)? (digite um número)", a, b), strconv.Itoa(ans),
			fmt.Sprintf("Cada elemento de \\(A\\) se combina com cada elemento de \\(B\\): \\(%d\\cdot%d=%d\\).", a, b, ans), f)
	default:
		a, b := w6aRR(3, 9), w6aRR(3, 9)
		overlap := w6aRR(1, w6aMin(a, b)-1)
		w6aRI(f, "a", a)
		w6aRI(f, "b", b)
		w6aRI(f, "overlap", overlap)
		ans := a + b - overlap
		return w6aR(kp, fmt.Sprintf("Conjuntos finitos \\(A\\) e \\(B\\) têm %d e %d elementos, e sua interseção tem %d elementos. Qual é a cardinalidade de \\(A\\cup B\\)? (digite um número)", a, b, overlap), strconv.Itoa(ans),
			fmt.Sprintf("O princípio da inclusão-exclusão dá \\(%d+%d-%d=%d\\).", a, b, overlap, ans), f)
	}
}

// w6aRootTest: the limiting root of a geometric term and the radius of a
// geometric power series. The square m^2 is written unsimplified in the stem so
// the answer is a computation rather than a copy.
func w6aRootTest(kp int) generator.Problem {
	f := map[string]string{}
	m := w6aRR(2, 12)
	sq := m * m
	w6aRI(f, "base", m)
	w6aRI(f, "limit", sq)
	switch kp {
	case 1:
		return w6aR(kp, fmt.Sprintf("Para a sequência \\(a_n=(%d^2)^n\\), qual é \\(\\lim |a_n|^{1/n}\\)? (digite um número)", m), strconv.Itoa(sq),
			fmt.Sprintf("\\(|a_n|^{1/n}=%d^2=%d\\), então a raiz limite é %d.", m, sq, sq), f)
	case 2:
		return w6aR(kp, fmt.Sprintf("Para a série de potências \\(\\sum_{n\\ge0}(x/(%d^2))^n\\), qual é o raio de convergência? (digite um número)", m), strconv.Itoa(sq),
			fmt.Sprintf("A série é geométrica de razão \\(x/%d\\), então converge exatamente para \\(|x|<%d\\). O raio de convergência é %d.", sq, sq, sq), f)
	default:
		return w6aR(kp, fmt.Sprintf("Para a sequência \\(a_n=(%d^2)^n\\), qual é \\(\\lim |a_{n+1}/a_n|\\)? (digite um número)", m), strconv.Itoa(sq),
			fmt.Sprintf("A razão é \\(|a_{n+1}/a_n|=%d^2=%d\\), então o limite do teste da razão é %d.", m, sq, sq), f)
	}
}

// w6aIntegralTest: integral-test denominators for p-series tails. Answers are
// denominators or thresholds, never the integral value itself, so every answer
// is an integer.
func w6aIntegralTest(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		n := w6aRR(2, 9)
		w6aRI(f, "n", n)
		ans := 2 * n * n
		return w6aR(kp, fmt.Sprintf("O teste da integral limita a cauda \\(\\sum_{n>N}1/n^3\\) por \\(\\int_N^\\infty x^{-3}\\,dx\\). Para \\(N=%d\\) essa cota é \\(1/k\\). Qual é \\(k\\)? (digite um número)", n), strconv.Itoa(ans),
			fmt.Sprintf("\\(\\int_N^\\infty x^{-3}\\,dx=\\frac{1}{2N^2}\\), então para \\(N=%d\\) o denominador é \\(2\\cdot%d^2=%d\\).", n, n, ans), f)
	case 2:
		p := w6aRR(3, 14)
		w6aRI(f, "p", p)
		ans := p - 1
		return w6aR(kp, fmt.Sprintf("Para \\(p=%d\\), a integral \\(\\int_1^\\infty x^{-p}\\,dx\\) é igual a \\(1/k\\). Qual é \\(k\\)? (digite um número)", p), strconv.Itoa(ans),
			fmt.Sprintf("\\(\\int_1^\\infty x^{-p}\\,dx=\\frac{1}{p-1}=\\frac{1}{%d}\\), então \\(k=%d\\).", ans, ans), f)
	default:
		l := w6aRR(2, 20)
		w6aRI(f, "bound_denominator", l)
		ans := l + 1
		return w6aR(kp, fmt.Sprintf("Para a p-série com \\(p=2\\), a cota da cauda é \\(\\int_N^\\infty x^{-2}\\,dx=1/N\\). Qual é o menor inteiro \\(N\\) para o qual essa cota é menor que \\(1/%d\\)? (digite um número)", l), strconv.Itoa(ans),
			fmt.Sprintf("\\(1/N<1/%d\\) exatamente quando \\(N>%d\\), então o menor inteiro é %d.", l, l, ans), f)
	}
}

func w6aCesaro(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		c := w6aRR(10, 20)
		n := w6aRR(3, 9)
		w6aRI(f, "value", c)
		w6aRI(f, "terms", n)
		ans := c * n
		return w6aR(kp, fmt.Sprintf("Para a sequência constante \\(a_n=%d\\), a média de Cesàro dos primeiros \\(N\\) termos é \\(\\sigma_N=(a_1+\\cdots+a_N)/N\\). Qual é \\(N\\sigma_N\\) para \\(N=%d\\)? (digite um número)", c, n), strconv.Itoa(ans),
			fmt.Sprintf("Uma sequência constante tem \\(\\sigma_N=%d\\), então \\(N\\sigma_N=%d\\cdot%d=%d\\).", c, n, c, ans), f)
	case 2:
		a := w6aRR(10, 20)
		d := w6aRR(2, 9)
		n := 3 + 2*rand.Intn(4)
		w6aRI(f, "a", a)
		w6aRI(f, "d", d)
		w6aRI(f, "terms", n)
		ans := a + d*(n-1)/2
		return w6aR(kp, fmt.Sprintf("Para a progressão aritmética \\(a_n=%d+(n-1)%d\\), qual é a média de Cesàro dos primeiros \\(N\\) termos para \\(N=%d\\)? (digite um número)", a, d, n), strconv.Itoa(ans),
			fmt.Sprintf("A média de uma progressão aritmética é seu valor central: \\(%d+%d\\cdot\\frac{%d-1}{2}=%d\\).", a, d, n, ans), f)
	default:
		a := w6aRR(10, 20)
		d := w6aRR(2, 9)
		n := w6aRR(3, 9)
		w6aRI(f, "a", a)
		w6aRI(f, "d", d)
		w6aRI(f, "terms", n)
		ans := n*a + d*n*(n-1)/2
		return w6aR(kp, fmt.Sprintf("Para a progressão aritmética \\(a_n=%d+(n-1)%d\\), qual é \\(N\\) vezes a média de Cesàro dos primeiros \\(N\\) termos para \\(N=%d\\)? (digite um número)", a, d, n), strconv.Itoa(ans),
			fmt.Sprintf("A média é \\(%d+%d\\cdot\\frac{%d-1}{2}=%d\\). Multiplicando por \\(N=%d\\) obtém-se \\(%d\\cdot%d=%d\\).", a, d, n, a+d*(n-1)/2, n, n, a+d*(n-1)/2, ans), f)
	}
}

// w6aDirichlet: bounds from the Dirichlet and alternating-series tests. The
// constants are chosen so the answer is a distance or a denominator, not a
// printed operand.
func w6aDirichlet(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		m := w6aRR(2, 9)
		k := w6aRR(2, 9)
		w6aRI(f, "partial_bound", m)
		w6aRI(f, "first_term", k)
		ans := m * k
		return w6aR(kp, fmt.Sprintf("As somas parciais de \\((a_n)\\) satisfazem \\(|\\sum_{n\\le N}a_n|\\le %d\\) para todo \\(N\\), e \\((b_n)\\) decresce para 0 com \\(b_1=%d\\). O teste de Dirichlet limita \\(|\\sum a_n b_n|\\) por \\(M b_1\\). Qual é essa cota? (digite um número)", m, k), strconv.Itoa(ans),
			fmt.Sprintf("A cota é \\(M b_1=%d\\cdot%d=%d\\).", m, k, ans), f)
	case 2:
		n := w6aRR(2, 9)
		w6aRI(f, "terms", n)
		ans := (n + 1) * (n + 1)
		return w6aR(kp, fmt.Sprintf("Para a série alternada \\(\\sum(-1)^{n+1}/n^2\\), o erro após \\(N\\) termos é no máximo \\(1/(N+1)^2\\). Para \\(N=%d\\), escreva essa cota como \\(1/k\\). Qual é \\(k\\)? (digite um número)", n), strconv.Itoa(ans),
			fmt.Sprintf("O primeiro termo omitido é \\(1/(%d+1)^2=1/%d\\), então \\(k=%d\\).", n, ans, ans), f)
	default:
		n := 4 + 2*rand.Intn(5)
		b := w6aRR(50, 90)
		d := w6aRR(3, 6)
		w6aRI(f, "terms", n)
		w6aRI(f, "constant", b)
		w6aRI(f, "difference", d)
		ans := (n / 2) * d
		return w6aR(kp, fmt.Sprintf("Para \\(a_n=(-1)^{n+1}\\) e \\(b_n=%d-(n-1)%d\\), qual é \\(\\sum_{n=1}^{N}a_n b_n\\) para \\(N=%d\\)? (digite um número)", b, d, n), strconv.Itoa(ans),
			fmt.Sprintf("Agrupe termos consecutivos: \\((b_1-b_2)+(b_3-b_4)+\\cdots\\). Cada par cancela a constante e deixa a diferença %d, e há \\(%d/2=%d\\) pares, então a soma é \\(%d\\cdot%d=%d\\).", d, n, n/2, n/2, d, ans), f)
	}
}

// w6aOscillation: the oscillation is the supremum minus the infimum of the
// values a function takes on the interval.
func w6aOscillation(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		a := w6aRR(10, 15)
		b := w6aRR(40, 50)
		w6aRI(f, "value_left", a)
		w6aRI(f, "value_right", b)
		ans := b - a
		return w6aR(kp, fmt.Sprintf("Seja \\(f(x)=%d\\) para \\(x<1\\) e \\(f(x)=%d\\) para \\(x\\ge1\\). Qual é a oscilação de \\(f\\) em \\([0,2]\\)? (digite um número)", a, b), strconv.Itoa(ans),
			fmt.Sprintf("Em \\([0,2]\\) os valores são %d e %d, então a oscilação é \\(%d-%d=%d\\).", a, b, b, a, ans), f)
	case 2:
		a := w6aRR(1, 9)
		b := w6aRR(10, 19)
		c := w6aRR(30, 39)
		w6aRI(f, "value_low", a)
		w6aRI(f, "value_mid", b)
		w6aRI(f, "value_high", c)
		ans := c - a
		return w6aR(kp, fmt.Sprintf("Seja \\(f(x)=%d\\) em \\([0,1)\\), \\(f(x)=%d\\) em \\([1,2)\\) e \\(f(x)=%d\\) em \\([2,3]\\). Qual é a oscilação de \\(f\\) em \\([0,3]\\)? (digite um número)", a, b, c), strconv.Itoa(ans),
			fmt.Sprintf("O maior valor é %d e o menor é %d, então a oscilação é \\(%d-%d=%d\\).", c, a, c, a, ans), f)
	default:
		a := w6aRR(2, 5)
		b := w6aRR(10, 15)
		w6aRI(f, "a", a)
		w6aRI(f, "b", b)
		ans := b*b - a*a
		return w6aR(kp, fmt.Sprintf("Para \\(f(x)=x^2\\) em \\([%d,%d]\\), qual é a oscilação de \\(f\\) nesse intervalo? (digite um número)", a, b), strconv.Itoa(ans),
			fmt.Sprintf("\\(f\\) é crescente no intervalo, então o supremo é \\(%d^2=%d\\) e o ínfimo é \\(%d^2=%d\\). A oscilação é \\(%d-%d=%d\\).", b, b*b, a, a*a, b*b, a*a, ans), f)
	}
}

// w6aSemicontinuity: a jump at c. Lower semicontinuity caps f(c) by the
// smaller one-sided limit, upper semicontinuity floors it by the larger one.
func w6aSemicontinuity(kp int) generator.Problem {
	f := map[string]string{}
	m := w6aRNZ(-3, 3)
	c := w6aRR(1, 6)
	b := w6aRR(20, 30)
	d := w6aRR(40, 50)
	left := m*c + b
	right := m*c + d
	w6aRI(f, "slope", m)
	w6aRI(f, "point", c)
	w6aRI(f, "left_offset", b)
	w6aRI(f, "right_offset", d)
	w6aRI(f, "left_limit", left)
	w6aRI(f, "right_limit", right)
	switch kp {
	case 1:
		ans := w6aMin(left, right)
		return w6aR(kp, fmt.Sprintf("Uma função é igual a \\(%dx+%d\\) para \\(x<%d\\) e \\(%dx+%d\\) para \\(x>%d\\). Ela é semicontínua inferiormente em %d. Qual é o maior valor permitido de \\(f(%d)\\)? (digite um número)", m, b, c, m, d, c, c, c), strconv.Itoa(ans),
			fmt.Sprintf("O limite à esquerda é \\(%d\\cdot%d+%d=%d\\) e o limite à direita é \\(%d\\cdot%d+%d=%d\\). A semicontinuidade inferior exige \\(f(%d)\\le\\min(%d,%d)=%d\\), então o maior valor permitido é %d.", m, c, b, left, m, c, d, right, c, left, right, ans, ans), f)
	case 2:
		ans := w6aMax(left, right)
		return w6aR(kp, fmt.Sprintf("Uma função é igual a \\(%dx+%d\\) para \\(x<%d\\) e \\(%dx+%d\\) para \\(x>%d\\). Ela é semicontínua superiormente em %d. Qual é o menor valor permitido de \\(f(%d)\\)? (digite um número)", m, b, c, m, d, c, c, c), strconv.Itoa(ans),
			fmt.Sprintf("O limite à esquerda é \\(%d\\cdot%d+%d=%d\\) e o limite à direita é \\(%d\\cdot%d+%d=%d\\). A semicontinuidade superior exige \\(f(%d)\\ge\\max(%d,%d)=%d\\), então o menor valor permitido é %d.", m, c, b, left, m, c, d, right, c, left, right, ans, ans), f)
	default:
		ans := d - b
		return w6aR(kp, fmt.Sprintf("Uma função é igual a \\(%dx+%d\\) para \\(x<%d\\) e \\(%dx+%d\\) para \\(x>%d\\), e é semicontínua superiormente em %d. No menor \\(f(%d)\\) permitido, qual é \\(f(%d)-f(%d^-)\\), onde o segundo termo é o limite à esquerda? (digite um número)", m, b, c, m, d, c, c, c, c, c), strconv.Itoa(ans),
			fmt.Sprintf("A semicontinuidade superior dá \\(f(%d)\\ge\\max(%d,%d)=%d\\). O limite à esquerda é %d, então o salto é \\(%d-%d=%d\\).", c, left, right, right, left, right, left, ans), f)
	}
}

func w6aDini(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		n := w6aRR(2, 6)
		k := w6aRR(10, 19)
		a := k * n
		w6aRI(f, "index", n)
		w6aRI(f, "endpoint", a)
		return w6aR(kp, fmt.Sprintf("Para \\(f_n(x)=x/%d\\) em \\([0,%d]\\), qual é a norma do supremo \\(\\|f_n\\|_\\infty\\)? (digite um número)", n, a), strconv.Itoa(k),
			fmt.Sprintf("\\(f_n\\) é crescente no intervalo, então seu máximo está em \\(x=%d\\): \\(%d/%d=%d\\).", a, a, n, k), f)
	case 2:
		n := w6aRR(2, 6)
		k := w6aRR(10, 19)
		a := k * n * n
		w6aRI(f, "index", n)
		w6aRI(f, "endpoint", a)
		return w6aR(kp, fmt.Sprintf("Para \\(f_n(x)=x/(%d^2)\\) em \\([0,%d]\\), qual é a norma do supremo \\(\\|f_n\\|_\\infty\\)? (digite um número)", n, a), strconv.Itoa(k),
			fmt.Sprintf("\\(f_n\\) é crescente e atinge \\(%d/%d^2=%d\\) no extremo.", a, n, k), f)
	default:
		a := w6aRR(3, 20)
		w6aRI(f, "endpoint", a)
		ans := a + 1
		return w6aR(kp, fmt.Sprintf("Para \\(f_n(x)=x/n\\) em \\([0,%d]\\), qual é o menor \\(N\\) com \\(\\|f_N\\|_\\infty<1\\)? (digite um número)", a), strconv.Itoa(ans),
			fmt.Sprintf("A norma do supremo é \\(%d/N\\), e \\(%d/N<1\\) exatamente quando \\(N>%d\\). O menor inteiro é %d.", a, a, a, ans), f)
	}
}

func w6aUniformLimit(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		c := w6aRR(20, 30)
		n := w6aRR(2, 6)
		k := w6aRR(10, 19)
		a := k * n
		w6aRI(f, "level", c)
		w6aRI(f, "index", n)
		w6aRI(f, "endpoint", a)
		return w6aR(kp, fmt.Sprintf("Para \\(f_n(x)=%d+x/%d\\) em \\([0,%d]\\), o limite pontual é a constante %d. Qual é \\(\\|f_n-%d\\|_\\infty\\)? (digite um número)", c, n, a, c, c), strconv.Itoa(k),
			fmt.Sprintf("A diferença é \\(x/%d\\), que é máxima em \\(x=%d\\): \\(%d/%d=%d\\).", n, a, a, n, k), f)
	case 2:
		c := w6aRR(20, 30)
		n := w6aRR(2, 6)
		k := w6aRR(10, 19)
		a := k * n
		w6aRI(f, "level", c)
		w6aRI(f, "index", n)
		w6aRI(f, "endpoint", a)
		return w6aR(kp, fmt.Sprintf("Para \\(f_n(x)=%d-x/%d\\) em \\([0,%d]\\), o limite pontual é a constante %d. Qual é \\(\\|f_n-%d\\|_\\infty\\)? (digite um número)", c, n, a, c, c), strconv.Itoa(k),
			fmt.Sprintf("A diferença é \\(-x/%d\\), cujo módulo é máximo em \\(x=%d\\): \\(%d/%d=%d\\).", n, a, a, n, k), f)
	default:
		a := w6aRR(3, 20)
		w6aRI(f, "endpoint", a)
		ans := 2 * a
		return w6aR(kp, fmt.Sprintf("Para \\(f_n(x)=x/n\\) em \\([0,%d]\\), qual é o menor \\(N\\) com \\(\\|f_N\\|_\\infty\\le\\frac{1}{2}\\)? (digite um número)", a), strconv.Itoa(ans),
			fmt.Sprintf("A norma do supremo é \\(%d/N\\), e \\(%d/N\\le\\frac{1}{2}\\) exatamente quando \\(N\\ge%d\\). O menor inteiro é %d.", a, a, ans, ans), f)
	}
}

func w6aRolle(kp int) generator.Problem {
	f := map[string]string{}
	a := w6aRR(-6, 6)
	b := a + 2*w6aRR(1, 4)
	c := (a + b) / 2
	w6aRI(f, "root1", a)
	w6aRI(f, "root2", b)
	switch kp {
	case 1:
		return w6aR(kp, fmt.Sprintf("A quadrática \\(f(x)=(x-%d)(x-%d)\\) tem raízes %d e %d. O teorema de Rolle garante um ponto crítico interior. Qual é ele? (digite um número)", a, b, a, b), strconv.Itoa(c),
			fmt.Sprintf("Uma quadrática é simétrica em relação ao ponto médio de suas raízes: \\(x=\\frac{%d+%d}{2}=%d\\), e %d está estritamente entre as raízes.", a, b, c, c), f)
	case 2:
		k := w6aRR(2, 5)
		w6aRI(f, "scale", k)
		return w6aR(kp, fmt.Sprintf("A quadrática \\(f(x)=%d(x-%d)(x-%d)\\) tem raízes %d e %d. Onde está seu ponto crítico interior? (digite um número)", k, a, b, a, b), strconv.Itoa(c),
			fmt.Sprintf("O fator %d reescala os valores, mas não a localização do ponto crítico: \\(x=\\frac{%d+%d}{2}=%d\\).", k, a, b, c), f)
	default:
		half := (b - a) / 2
		ans := -half * half
		return w6aR(kp, fmt.Sprintf("A quadrática \\(f(x)=(x-%d)(x-%d)\\) tem raízes %d e %d. Qual é o valor de \\(f\\) em seu ponto crítico interior? (digite um número)", a, b, a, b), strconv.Itoa(ans),
			fmt.Sprintf("O ponto crítico é \\(\\frac{%d+%d}{2}=%d\\). Então \\(f(%d)=(%d-%d)(%d-%d)=(%d)(%d)=%d\\).", a, b, c, c, c, a, c, b, c-a, c-b, ans), f)
	}
}

// w6aConvex: gaps for x^2. The gap at the midpoint is (a-b)^2/4, so equal
// parity gives an integer gap and four times the gap is always an integer.
func w6aConvex(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		a := w6aRR(-8, 8)
		b := a + 2*w6aRR(1, 5)
		c := (a + b) / 2
		half := (b - a) / 2
		ans := half * half
		w6aRI(f, "a", a)
		w6aRI(f, "b", b)
		return w6aR(kp, fmt.Sprintf("Para \\(f(x)=x^2\\), a lacuna de Jensen no ponto médio \\(m\\) de %d e %d é \\(\\frac{f(%d)+f(%d)}{2}-f(m)\\). Qual é essa lacuna? (digite um número)", a, b, a, b), strconv.Itoa(ans),
			fmt.Sprintf("\\(m=%d\\), então a lacuna é \\(\\frac{%d+%d}{2}-%d=%d\\), que também é igual a \\((\\frac{%d-%d}{2})^2=%d\\).", c, a*a, b*b, c*c, ans, a, b, ans), f)
	case 2:
		a := w6aRR(-8, 8)
		b := a + w6aRR(1, 7)
		ans := (a - b) * (a - b)
		w6aRI(f, "a", a)
		w6aRI(f, "b", b)
		return w6aR(kp, fmt.Sprintf("Para \\(f(x)=x^2\\), a lacuna de Jensen no ponto médio de %d e %d é \\(\\frac{(a-b)^2}{4}\\). Qual é o quádruplo da lacuna? (digite um número)", a, b), strconv.Itoa(ans),
			fmt.Sprintf("A lacuna é \\(\\frac{(%d-%d)^2}{4}\\), então o quádruplo dela é \\((%d-%d)^2=%d\\).", a, b, a, b, ans), f)
	default:
		a := w6aRR(-8, 8)
		b := a + 2*w6aRR(1, 5)
		ans := (a*a + b*b) / 2
		w6aRI(f, "a", a)
		w6aRI(f, "b", b)
		return w6aR(kp, fmt.Sprintf("Para \\(f(x)=x^2\\), qual é a média \\(\\frac{f(%d)+f(%d)}{2}\\)? (digite um número)", a, b), strconv.Itoa(ans),
			fmt.Sprintf("A média é \\(\\frac{%d+%d}{2}=\\frac{%d}{2}=%d\\).", a*a, b*b, a*a+b*b, ans), f)
	}
}

// w6aJensen: the weighted Jensen gap of x^2 is pq(a-b)^2/d^2 for weights p/d
// and q/d. Each ordinal uses a different weight pair, and a-b is a multiple of
// d, so the gap is an integer.
func w6aJensen(kp int) generator.Problem {
	f := map[string]string{}
	p, q, d := 1, 1, 2
	switch kp {
	case 2:
		p, q, d = 1, 2, 3
	case 3:
		p, q, d = 2, 3, 5
	}
	k := w6aRR(1, 9)
	a := w6aRR(-5, 5)
	b := a + d*k
	w6aRI(f, "weight_a", p)
	w6aRI(f, "weight_b", q)
	w6aRI(f, "denominator", d)
	w6aRI(f, "a", a)
	w6aRI(f, "b", b)
	ans := p * q * k * k
	return w6aR(kp, fmt.Sprintf("Para \\(f(x)=x^2\\) e pesos \\(\\frac{%d}{%d}\\) e \\(\\frac{%d}{%d}\\), a lacuna de Jensen em %d e %d é \\(\\frac{%d}{%d}f(%d)+\\frac{%d}{%d}f(%d)-f(\\frac{%d}{%d}%d+\\frac{%d}{%d}%d)\\). Qual é essa lacuna? (digite um número)", p, d, q, d, a, b, p, d, a, q, d, b, p, d, a, q, d, b), strconv.Itoa(ans),
		fmt.Sprintf("Para \\(f(x)=x^2\\) a lacuna é \\(\\frac{pq}{d^2}(a-b)^2\\). Aqui \\(a-b=%d\\), então a lacuna é \\(\\frac{%d\\cdot%d}{%d^2}\\cdot%d^2=%d\\).", a-b, p, q, d, k, ans), f)
}

func w6aLipschitz(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		sign := 1
		if rand.Intn(2) == 0 {
			sign = -1
		}
		s := sign * w6aRR(3, 9)
		p0 := w6aRR(20, 30)
		p2 := p0 + 2*s
		w6aRI(f, "f0", p0)
		w6aRI(f, "f2", p2)
		ans := w6aAbs(s)
		return w6aR(kp, fmt.Sprintf("Uma função linear satisfaz \\(f(0)=%d\\) e \\(f(2)=%d\\). Qual é sua melhor constante de Lipschitz em \\(\\mathbb{R}\\)? (digite um número)", p0, p2), strconv.Itoa(ans),
			fmt.Sprintf("A inclinação é \\(\\frac{%d-%d}{2}=%d\\), então \\(|f(x)-f(y)|=%d|x-y|\\) e a melhor constante é %d.", p2, p0, s, ans, ans), f)
	case 2:
		a := w6aRR(2, 9)
		w6aRI(f, "endpoint", a)
		ans := 2 * a
		return w6aR(kp, fmt.Sprintf("Qual é a melhor constante de Lipschitz de \\(f(x)=x^2\\) em \\([0,%d]\\)? (digite um número)", a), strconv.Itoa(ans),
			fmt.Sprintf("\\(|f'(x)|=2x\\le 2\\cdot%d=%d\\) no intervalo, e a cota é atingida em \\(x=%d\\).", a, ans, a), f)
	default:
		a := w6aRR(1, 6)
		b := w6aRR(8, 20)
		w6aRI(f, "a", a)
		w6aRI(f, "b", b)
		ans := 2 * b
		return w6aR(kp, fmt.Sprintf("Qual é a melhor constante de Lipschitz de \\(f(x)=x^2\\) em \\([-%d,%d]\\)? (digite um número)", a, b), strconv.Itoa(ans),
			fmt.Sprintf("\\(|f'(x)|=2|x|\\), e o maior valor em \\([-%d,%d]\\) é em \\(x=%d\\): \\(2\\cdot%d=%d\\).", a, b, b, b, ans), f)
	}
}

// w6aInverseFunction: g'(y0)=1/f'(x0). The questions ask for the denominator k,
// so every answer is f'(x0), an integer by construction.
func w6aInverseFunction(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		s := w6aRNZ(-9, 9)
		for s > -3 && s < 3 {
			s = w6aRNZ(-9, 9)
		}
		p0 := w6aRR(20, 30)
		p2 := p0 + 2*s
		w6aRI(f, "f0", p0)
		w6aRI(f, "f2", p2)
		return w6aR(kp, fmt.Sprintf("Uma função linear satisfaz \\(f(0)=%d\\) e \\(f(2)=%d\\). Seja \\(g=f^{-1}\\). Em \\(y_0=f(0)\\), \\(g'(y_0)=1/k\\). Qual é \\(k\\)? (digite um número)", p0, p2), strconv.Itoa(s),
			fmt.Sprintf("A inclinação é \\(\\frac{%d-%d}{2}=%d\\), então \\(f'(0)=%d\\) e \\(g'(y_0)=\\frac{1}{%d}\\). Portanto \\(k=%d\\).", p2, p0, s, s, s, s), f)
	case 2:
		c := w6aRR(20, 30)
		x0 := w6aRR(2, 9)
		w6aRI(f, "c", c)
		w6aRI(f, "x0", x0)
		ans := 2 * x0
		return w6aR(kp, fmt.Sprintf("Em \\(x\\ge0\\), \\(f(x)=x^2+%d\\). Seja \\(g=f^{-1}\\). Em \\(y_0=f(%d)\\), \\(g'(y_0)=1/k\\). Qual é \\(k\\)? (digite um número)", c, x0), strconv.Itoa(ans),
			fmt.Sprintf("\\(f'(x)=2x\\), então \\(f'(%d)=%d\\) e \\(g'(y_0)=\\frac{1}{%d}\\). Portanto \\(k=%d\\).", x0, ans, ans, ans), f)
	default:
		a := w6aRR(1, 4)
		c := w6aRR(2, 9)
		x0 := w6aRR(2, 5)
		d := w6aRR(-5, 5)
		w6aRI(f, "a", a)
		w6aRI(f, "c", c)
		w6aRI(f, "x0", x0)
		w6aRI(f, "d", d)
		ans := 3*a*x0*x0 + c
		return w6aR(kp, fmt.Sprintf("Seja \\(f(x)=%dx^3+%dx+%d\\) e \\(g=f^{-1}\\). Em \\(y_0=f(%d)\\), \\(g'(y_0)=1/k\\). Qual é \\(k\\)? (digite um número)", a, c, d, x0), strconv.Itoa(ans),
			fmt.Sprintf("\\(f'(x)=3\\cdot%d\\,x^2+%d\\), então \\(f'(%d)=3\\cdot%d\\cdot%d^2+%d=%d\\) e \\(g'(y_0)=\\frac{1}{%d}\\). Portanto \\(k=%d\\).", a, c, x0, a, x0, c, ans, ans, ans), f)
	}
}
