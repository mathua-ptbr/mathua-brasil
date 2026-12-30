package realanalysis

// Wave 6B real analysis: fifteen concepts from the measure-theory and
// functional-analysis half of the course. Every family draws small integer
// data, so the answer is an integer and Facts carries every operand the
// answer follows from, including the answer itself.

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave6B(reg *generator.Registry) {
	for id, kind := range map[string]string{
		"ra.deriv.cantor_function":          "cantor_function",
		"ra.measure.outer":                  "outer_measure",
		"ra.measure.caratheodory":           "caratheodory",
		"ra.measure.radon_nikodym":          "radon_nikodym",
		"ra.measure.signed":                 "signed",
		"ra.measure.convergence_in_measure": "convergence_in_measure",
		"ra.measure.egorov":                 "egorov",
		"ra.measure.lusin":                  "lusin",
		"ra.metric.cauchy_schwarz":          "cauchy_schwarz",
		"ra.metric.orthogonal_projection":   "orthogonal_projection",
		"ra.metric.uniform_boundedness":     "uniform_boundedness",
		"ra.metric.open_mapping":            "open_mapping",
		"ra.metric.closed_graph":            "closed_graph",
		"ra.metric.hahn_banach":             "hahn_banach",
		"ra.metric.weak_convergence":        "weak_convergence",
	} {
		reg.Register(id, &w6bGen{kind: kind})
	}
}

type w6bGen struct{ kind string }

func (g *w6bGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "cantor_function":
		return w6bCantor(kp)
	case "outer_measure":
		return w6bOuterMeasure(kp)
	case "caratheodory":
		return w6bCaratheodory(kp)
	case "radon_nikodym":
		return w6bRadonNikodym(kp)
	case "signed":
		return w6bSigned(kp)
	case "convergence_in_measure":
		return w6bConvergenceInMeasure(kp)
	case "egorov":
		return w6bEgorov(kp)
	case "lusin":
		return w6bLusin(kp)
	case "cauchy_schwarz":
		return w6bCauchySchwarz(kp)
	case "orthogonal_projection":
		return w6bProjection(kp)
	case "uniform_boundedness":
		return w6bUniformBoundedness(kp)
	case "open_mapping":
		return w6bOpenMapping(kp)
	case "closed_graph":
		return w6bClosedGraph(kp)
	case "hahn_banach":
		return w6bHahnBanach(kp)
	case "weak_convergence":
		return w6bWeakConvergence(kp)
	}
	return generator.Problem{Question: "Quanto é 2 + 2? (insira um número)", Answer: "4", Explanation: "2 + 2 = 4."}
}

func w6bR(o int, q, a, ex string, facts map[string]string) generator.Problem {
	if facts == nil {
		facts = map[string]string{}
	}
	facts["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: facts, KPOrdinal: o}
}

func w6bI(m map[string]string, k string, v int) { m[k] = strconv.Itoa(v) }

func w6bRR(lo, hi int) int {
	if hi <= lo {
		return lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func w6bRNZ(lo, hi int) int {
	if hi <= lo {
		return lo
	}
	for {
		v := w6bRR(lo, hi)
		if v != 0 {
			return v
		}
	}
}

func w6bAbs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func w6bMax(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func w6bMin(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func w6bPow(base, exp int) int {
	out := 1
	for i := 0; i < exp; i++ {
		out *= base
	}
	return out
}

func w6bJoin(xs []int) string {
	parts := make([]string, len(xs))
	for i, x := range xs {
		parts[i] = strconv.Itoa(x)
	}
	return strings.Join(parts, ",")
}

func w6bDigits(xs []int) string {
	var b strings.Builder
	for _, x := range xs {
		b.WriteString(strconv.Itoa(x))
	}
	return b.String()
}

func w6bCn(n int) string {
	if n < 0 {
		return fmt.Sprintf("(%d)", n)
	}
	return strconv.Itoa(n)
}

// w6bCantor asks for the numerator of C(m/3^k) over 2^k, for a ternary
// endpoint whose digits are 0 and 2 only. On the Cantor set those digits map
// to the binary digits 0 and 1, so the value is the binary number they spell.
func w6bCantor(kp int) generator.Problem {
	f := map[string]string{}
	var k int
	switch kp {
	case 1:
		k = w6bRR(2, 4)
	case 2:
		k = w6bRR(3, 5)
	default:
		k = w6bRR(4, 6)
	}
	digits := make([]int, k)
	bits := make([]int, k)
	m, a := 0, 0
	for i := 0; i < k; i++ {
		d := 2 * w6bRR(0, 1)
		digits[i] = d
		bits[i] = d / 2
		m = m*3 + d
		a = a*2 + d/2
	}
	den3 := w6bPow(3, k)
	den2 := w6bPow(2, k)
	w6bI(f, "k", k)
	w6bI(f, "m", m)
	w6bI(f, "denominator", den3)
	w6bI(f, "binary_denominator", den2)
	f["ternary_digits"] = w6bJoin(digits)
	f["binary_digits"] = w6bJoin(bits)
	q := fmt.Sprintf("Seja \\(C\\) a função de Cantor. O ponto ternário \\(x=%d/%d\\) tem dígitos ternários 0.%s. Se \\(C(x)=A/%d\\), qual é \\(A\\)? (digite um número)", m, den3, w6bDigits(digits), den2)
	ex := fmt.Sprintf("No conjunto de Cantor um dígito ternário 0 se torna o dígito binário 0, e um dígito ternário 2 se torna o dígito binário 1. Os dígitos %s dão os dígitos binários %s, então \\(C(%d/%d)=%d/%d\\). O numerador é %d.", w6bDigits(digits), w6bDigits(bits), m, den3, a, den2, a)
	return w6bR(kp, q, strconv.Itoa(a), ex, f)
}

func w6bOuterMeasure(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		a := w6bRR(-4, 2)
		b := a + w6bRR(1, 18)
		w6bI(f, "a", a)
		w6bI(f, "b", b)
		ans := b - a
		return w6bR(kp, fmt.Sprintf("Qual é a medida exterior \\(m^*([%d,%d])\\)? (digite um número)", a, b), strconv.Itoa(ans),
			fmt.Sprintf("A medida exterior de um intervalo limitado é seu comprimento: \\(%d-%d=%d\\).", b, a, ans), f)
	case 2:
		a := w6bRR(-4, 2)
		b := a + w6bRR(1, 18)
		n := w6bRR(1, 9)
		w6bI(f, "a", a)
		w6bI(f, "b", b)
		w6bI(f, "points", n)
		ans := b - a
		return w6bR(kp, fmt.Sprintf("Qual é a medida exterior de \\([%d,%d]\\) junto com um conjunto de %d pontos? (digite um número)", a, b, n), strconv.Itoa(ans),
			fmt.Sprintf("Um conjunto finito é enumerável, e todo conjunto enumerável tem medida exterior 0. A união, portanto, tem a medida do intervalo, \\(%d-%d=%d\\).", b, a, ans), f)
	default:
		a := w6bRR(-5, 0)
		c := a + w6bRR(1, 4)
		b := c + w6bRR(1, 5)
		d := b + w6bRR(1, 5)
		w6bI(f, "a", a)
		w6bI(f, "b", b)
		w6bI(f, "c", c)
		w6bI(f, "d", d)
		ans := d - a
		return w6bR(kp, fmt.Sprintf("Qual é \\(m^*([%d,%d]\\cup[%d,%d])\\) quando os dois intervalos se sobrepõem? (digite um número)", a, b, c, d), strconv.Itoa(ans),
			fmt.Sprintf("Como \\(%d<%d<%d<%d\\), a união é o único intervalo \\([%d,%d]\\), cuja medida é \\(%d-%d=%d\\).", a, c, b, d, a, d, d, a, ans), f)
	}
}

func w6bCaratheodory(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		a := w6bRR(-4, 0)
		c := a + w6bRR(1, 18)
		b := c + w6bRR(1, 10)
		w6bI(f, "a", a)
		w6bI(f, "b", b)
		w6bI(f, "c", c)
		ans := b - c
		return w6bR(kp, fmt.Sprintf("O critério de Carathéodory escreve \\(m^*(E)=m^*(E\\cap A)+m^*(E\\cap A^c)\\). Para \\(E=[%d,%d]\\) e \\(A=[%d,%d]\\), qual é \\(m^*(E\\cap A^c)\\)? (digite um número)", a, b, a, c), strconv.Itoa(ans),
			fmt.Sprintf("\\(E\\cap A^c=[%d,%d]\\), que tem medida \\(%d-%d=%d\\).", c, b, b, c, ans), f)
	case 2:
		a := w6bRR(-5, 0)
		b := a + w6bRR(1, 10)
		c := b + w6bRR(1, 10)
		d := c + w6bRR(1, 10)
		w6bI(f, "a", a)
		w6bI(f, "b", b)
		w6bI(f, "c", c)
		w6bI(f, "d", d)
		ans := (b - a) + (d - c)
		return w6bR(kp, fmt.Sprintf("Para o conjunto de teste \\(E=[%d,%d]\\) e o conjunto mensurável \\(A=[%d,%d]\\), qual é \\(m^*(E\\cap A^c)\\)? (digite um número)", a, d, b, c), strconv.Itoa(ans),
			fmt.Sprintf("\\(E\\cap A^c\\) é o conjunto de duas partes \\([%d,%d]\\cup[%d,%d]\\), então sua medida é \\((%d-%d)+(%d-%d)=%d\\).", a, b, c, d, b, a, d, c, ans), f)
	default:
		l1 := w6bRR(3, 12)
		x1 := w6bRR(1, l1-1)
		l2 := w6bRR(3, 12)
		x2 := w6bRR(1, l2-1)
		w6bI(f, "l1", l1)
		w6bI(f, "l2", l2)
		w6bI(f, "x1", x1)
		w6bI(f, "x2", x2)
		ans := (l1 - x1) + (l2 - x2)
		return w6bR(kp, fmt.Sprintf("Um conjunto de teste \\(E\\) é a união disjunta de dois intervalos de comprimentos %d e %d. Um conjunto mensurável \\(A\\) cobre %d unidades do primeiro intervalo e %d unidades do segundo. Qual é \\(m^*(E\\cap A^c)\\)? (digite um número)", l1, l2, x1, x2), strconv.Itoa(ans),
			fmt.Sprintf("Os comprimentos descobertos são \\(%d-%d\\) e \\(%d-%d\\), e somam \\(%d+%d=%d\\).", l1, x1, l2, x2, l1-x1, l2-x2, ans), f)
	}
}

func w6bRadonNikodym(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		rho := w6bRR(1, 9)
		l := w6bRR(1, 9)
		a := w6bRR(-3, 3)
		w6bI(f, "density", rho)
		w6bI(f, "length", l)
		w6bI(f, "a", a)
		ans := rho * l
		return w6bR(kp, fmt.Sprintf("Para a medida \\(\\nu(A)=\\int_A %d\\,dx\\), qual é \\(\\nu([%d,%d])\\)? (insira um número)", rho, a, a+l), strconv.Itoa(ans),
			fmt.Sprintf("Uma densidade constante multiplica o comprimento: \\(%d\\cdot%d=%d\\).", rho, l, ans), f)
	case 2:
		r1 := w6bRR(1, 6)
		l1 := w6bRR(1, 6)
		r2 := w6bRR(1, 6)
		l2 := w6bRR(1, 6)
		w6bI(f, "density1", r1)
		w6bI(f, "length1", l1)
		w6bI(f, "density2", r2)
		w6bI(f, "length2", l2)
		ans := r1*l1 + r2*l2
		return w6bR(kp, fmt.Sprintf("Uma densidade é igual a %d em um intervalo de comprimento %d e %d em um intervalo disjunto de comprimento %d. Qual é a massa total? (insira um número)", r1, l1, r2, l2), strconv.Itoa(ans),
			fmt.Sprintf("Integre a densidade escada peça por peça: \\(%d\\cdot%d+%d\\cdot%d=%d\\).", r1, l1, r2, l2, ans), f)
	default:
		r1, r2, r3 := w6bRR(1, 5), w6bRR(1, 5), w6bRR(1, 5)
		l1, l2, l3 := w6bRR(1, 5), w6bRR(1, 5), w6bRR(1, 5)
		w6bI(f, "density1", r1)
		w6bI(f, "length1", l1)
		w6bI(f, "density2", r2)
		w6bI(f, "length2", l2)
		w6bI(f, "density3", r3)
		w6bI(f, "length3", l3)
		ans := r1*l1 + r2*l2 + r3*l3
		return w6bR(kp, fmt.Sprintf("Uma densidade escada é igual a %d, %d e %d em três intervalos disjuntos de comprimentos %d, %d e %d. Qual é a massa total? (insira um número)", r1, r2, r3, l1, l2, l3), strconv.Itoa(ans),
			fmt.Sprintf("Some as três partes: \\(%d\\cdot%d+%d\\cdot%d+%d\\cdot%d=%d\\).", r1, l1, r2, l2, r3, l3, ans), f)
	}
}

func w6bSigned(kp int) generator.Problem {
	f := map[string]string{}
	var masses []int
	switch kp {
	case 1:
		masses = []int{w6bRNZ(-9, 9), w6bRNZ(-9, 9)}
	case 2:
		masses = []int{w6bRNZ(-7, 7), w6bRNZ(-7, 7), w6bRNZ(-7, 7)}
	default:
		masses = []int{w6bRNZ(-9, 9), w6bRNZ(-9, 9), w6bRNZ(-9, 9)}
	}
	ans := 0
	for i, m := range masses {
		w6bI(f, fmt.Sprintf("m%d", i+1), m)
		ans += w6bAbs(m)
	}
	w6bI(f, "atoms", len(masses))
	f["masses"] = w6bJoin(masses)
	parts := make([]string, len(masses))
	for i, m := range masses {
		parts[i] = strconv.Itoa(w6bAbs(m))
	}
	var q string
	if len(masses) == 2 {
		q = fmt.Sprintf("Uma medida com sinal tem suporte em dois átomos com massas %d e %d. Qual é a sua variação total? (insira um número)", masses[0], masses[1])
	} else {
		q = fmt.Sprintf("Uma medida com sinal tem suporte em três átomos com massas %d, %d e %d. Qual é a sua variação total? (insira um número)", masses[0], masses[1], masses[2])
	}
	ex := fmt.Sprintf("A variação total soma as massas absolutas: \\(%s=%d\\).", strings.Join(parts, "+"), ans)
	return w6bR(kp, q, strconv.Itoa(ans), ex, f)
}

// w6bConvergenceInMeasure uses f_n(x)=cx/n, whose superlevel set is the
// half-line (en/c, infinity). The draws keep en/c integral so the measure of
// that half-line is an integer.
func w6bConvergenceInMeasure(kp int) generator.Problem {
	f := map[string]string{}
	n := w6bRR(2, 5)
	t := w6bRR(1, 4)
	c := n * t
	q0 := w6bRR(1, 15)
	e := t * q0
	r := w6bRR(1, 15)
	l := q0 + r
	switch kp {
	case 2:
		nn := w6bRR(2, 5)
		cc := w6bRR(2, 5)
		ee := w6bRR(1, 6)
		q := ee * nn / cc
		s := w6bRR(2, 16)
		bigN := q + s
		w6bI(f, "n", nn)
		w6bI(f, "c", cc)
		w6bI(f, "epsilon", ee)
		w6bI(f, "N", bigN)
		w6bI(f, "threshold", q)
		ans := bigN - q
		return w6bR(kp, fmt.Sprintf("Em \\(\\{1,\\ldots,%d\\}\\) com medida de contagem, \\(f_n(k)=%d k/%d\\) e \\(\\epsilon=%d\\). Qual é a medida de \\(\\{k: f_n(k)>\\epsilon\\}\\)? (insira um número)", bigN, cc, nn, ee), strconv.Itoa(ans),
			fmt.Sprintf("A desigualdade \\(%d k/%d>%d\\) é \\(k>%d/%d\\), então os primeiros %d inteiros a satisfazem. Isso deixa \\(%d-%d=%d\\) pontos.", cc, nn, ee, ee*nn, cc, q, bigN, q, ans), f)
	case 3:
		w6bI(f, "n", n)
		w6bI(f, "c", c)
		w6bI(f, "epsilon", e)
		w6bI(f, "L", l)
		w6bI(f, "threshold", q0)
		return w6bR(kp, fmt.Sprintf("Em \\([0,%d]\\), \\(f_n(x)=%d x/%d\\) e \\(\\epsilon=%d\\). Qual é a medida de \\(\\{x: f_n(x)<\\epsilon\\}\\)? (insira um número)", l, c, n, e), strconv.Itoa(q0),
			fmt.Sprintf("A desigualdade \\(%d x/%d<%d\\) é \\(x<%d\\), então o conjunto é \\([0,%d)\\), de medida %d.", c, n, e, q0, q0, q0), f)
	default:
		w6bI(f, "n", n)
		w6bI(f, "c", c)
		w6bI(f, "epsilon", e)
		w6bI(f, "L", l)
		w6bI(f, "threshold", q0)
		ans := l - q0
		return w6bR(kp, fmt.Sprintf("Em \\([0,%d]\\), \\(f_n(x)=%d x/%d\\) e \\(\\epsilon=%d\\). Qual é a medida de \\(\\{x: f_n(x)>\\epsilon\\}\\)? (insira um número)", l, c, n, e), strconv.Itoa(ans),
			fmt.Sprintf("A desigualdade \\(%d x/%d>%d\\) é \\(x>%d\\), então o conjunto é \\((%d,%d]\\), de medida \\(%d-%d=%d\\).", c, n, e, q0, q0, l, l, q0, ans), f)
	}
}

func w6bEgorov(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		total := w6bRR(5, 15)
		removed := w6bRR(1, total-1)
		w6bI(f, "total", total)
		w6bI(f, "exceptional", removed)
		ans := total - removed
		return w6bR(kp, fmt.Sprintf("Um conjunto \\(E\\) tem medida %d. O teorema de Egorov fornece um conjunto \\(F\\subset E\\) com \\(m(E\\setminus F)=%d\\) no qual a sequência converge uniformemente. Qual é \\(m(F)\\)? (insira um número)", total, removed), strconv.Itoa(ans),
			fmt.Sprintf("As medidas se subtraem em um subconjunto: \\(%d-%d=%d\\).", total, removed, ans), f)
	case 2:
		m1 := w6bRR(3, 10)
		e1 := w6bRR(1, m1-1)
		m2 := w6bRR(1, 8)
		w6bI(f, "m1", m1)
		w6bI(f, "exceptional1", e1)
		w6bI(f, "m2", m2)
		ans := (m1 - e1) + m2
		return w6bR(kp, fmt.Sprintf("Um conjunto \\(E\\) é a união disjunta de \\(E_1\\) de medida %d e \\(E_2\\) de medida %d. Em \\(E_1\\) remove-se um conjunto excepcional de medida %d, e \\(E_2\\) é mantido inteiro. Qual é a medida do conjunto que resta? (insira um número)", m1, m2, e1), strconv.Itoa(ans),
			fmt.Sprintf("Mantenha \\(%d-%d=%d\\) de \\(E_1\\) e todo o %d de \\(E_2\\), obtendo \\(%d+%d=%d\\).", m1, e1, m1-e1, m2, m1-e1, m2, ans), f)
	default:
		total := w6bRR(8, 20)
		eps := w6bRR(1, total/2)
		w6bI(f, "total", total)
		w6bI(f, "epsilon", eps)
		ans := total - eps
		return w6bR(kp, fmt.Sprintf("Um conjunto \\(E\\) tem medida %d. O teorema de Egorov fornece convergência uniforme fora de um conjunto de medida no máximo %d. Qual é a menor cota inferior inteira para a medida do conjunto onde a convergência é uniforme? (insira um número)", total, eps), strconv.Itoa(ans),
			fmt.Sprintf("O conjunto de convergência uniforme tem medida pelo menos \\(%d-%d=%d\\).", total, eps, ans), f)
	}
}

func w6bLusin(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		total := w6bRR(5, 15)
		removed := w6bRR(1, total-1)
		w6bI(f, "total", total)
		w6bI(f, "removed", removed)
		ans := total - removed
		return w6bR(kp, fmt.Sprintf("Um conjunto mensurável \\(E\\) tem medida %d. Remove-se um conjunto aberto de medida %d. Qual é a medida do conjunto fechado que resta? (insira um número)", total, removed), strconv.Itoa(ans),
			fmt.Sprintf("O teorema de Lusin mantém um subconjunto fechado, e sua medida é \\(%d-%d=%d\\).", total, removed, ans), f)
	case 2:
		count := w6bRR(2, 3)
		each := w6bRR(1, 4)
		slack := w6bRR(1, 15)
		total := count*each + slack
		w6bI(f, "total", total)
		w6bI(f, "intervals", count)
		w6bI(f, "each", each)
		w6bI(f, "removed", count*each)
		ans := slack
		return w6bR(kp, fmt.Sprintf("Um conjunto mensurável de medida %d tem %d intervalos abertos disjuntos removidos, cada um de comprimento %d. Qual é a medida do conjunto fechado que resta? (insira um número)", total, count, each), strconv.Itoa(ans),
			fmt.Sprintf("A medida removida é \\(%d\\cdot%d=%d\\), então resta \\(%d-%d=%d\\).", count, each, count*each, total, count*each, ans), f)
	default:
		r1, r2, r3 := w6bRR(1, 3), w6bRR(1, 3), w6bRR(1, 3)
		slack := w6bRR(1, 15)
		total := r1 + r2 + r3 + slack
		w6bI(f, "total", total)
		w6bI(f, "removed1", r1)
		w6bI(f, "removed2", r2)
		w6bI(f, "removed3", r3)
		ans := total - (r1 + r2 + r3)
		return w6bR(kp, fmt.Sprintf("Um conjunto mensurável de medida %d tem três intervalos abertos disjuntos removidos, de comprimentos %d, %d e %d. Qual é a medida do conjunto fechado que resta? (insira um número)", total, r1, r2, r3), strconv.Itoa(ans),
			fmt.Sprintf("Remova \\(%d+%d+%d=%d\\) de %d, restando %d.", r1, r2, r3, r1+r2+r3, total, ans), f)
	}
}

func w6bCauchySchwarz(kp int) generator.Problem {
	f := map[string]string{}
	a, b := w6bRNZ(-4, 4), w6bRNZ(-4, 4)
	c, d := w6bRNZ(-4, 4), w6bRNZ(-4, 4)
	w6bI(f, "a", a)
	w6bI(f, "b", b)
	w6bI(f, "c", c)
	w6bI(f, "d", d)
	switch kp {
	case 1:
		ans := a*c + b*d
		return w6bR(kp, fmt.Sprintf("Para \\(x=(%d,%d)\\) e \\(y=(%d,%d)\\), quanto é \\(\\langle x,y\\rangle\\)? (digite um número)", a, b, c, d), strconv.Itoa(ans),
			fmt.Sprintf("O produto interno é \\((%d)(%d)+(%d)(%d)=%d\\).", a, c, b, d, ans), f)
	case 2:
		ans := (a+c)*(a+c) + (b+d)*(b+d)
		return w6bR(kp, fmt.Sprintf("Para \\(x=(%d,%d)\\) e \\(y=(%d,%d)\\), qual é \\(\\|x+y\\|^2\\)? (insira um número)", a, b, c, d), strconv.Itoa(ans),
			fmt.Sprintf("Some os vetores para obter \\((%s,%s)\\), depois eleve ao quadrado: \\((%s)^2+(%s)^2=%d\\).", w6bCn(a+c), w6bCn(b+d), w6bCn(a+c), w6bCn(b+d), ans), f)
	default:
		ans := (a*d - b*c) * (a*d - b*c)
		return w6bR(kp, fmt.Sprintf("Para \\(x=(%d,%d)\\) e \\(y=(%d,%d)\\), qual é \\(\\|x\\|^2\\|y\\|^2-\\langle x,y\\rangle^2\\)? (insira um número)", a, b, c, d), strconv.Itoa(ans),
			fmt.Sprintf("O determinante de Gram é igual a \\((ad-bc)^2\\), aqui \\((%d\\cdot%d-%d\\cdot%d)^2=%d\\). Ele se anula exatamente quando os vetores são paralelos, que é o caso de igualdade de Cauchy-Schwarz.", a, d, b, c, ans), f)
	}
}

func w6bProjection(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		a, b := w6bRNZ(-4, 4), w6bRNZ(-4, 4)
		k := w6bRR(2, 16)
		w6bI(f, "a", a)
		w6bI(f, "b", b)
		w6bI(f, "k", k)
		return w6bR(kp, fmt.Sprintf("Para \\(u=(%d,%d)\\) e \\(v=(%d,%d)\\), a projeção de \\(v\\) sobre \\(u\\) é \\(\\frac{v\\cdot u}{u\\cdot u}u\\). Qual é o coeficiente \\(\\frac{v\\cdot u}{u\\cdot u}\\)? (insira um número)", a, b, k*a, k*b), strconv.Itoa(k),
			fmt.Sprintf("Aqui \\(v=%du\\), então \\(v\\cdot u=%d(u\\cdot u)\\) e o coeficiente é %d.", k, k, k), f)
	case 2:
		a, b := w6bRNZ(-4, 4), w6bRNZ(-4, 4)
		c, d := w6bRNZ(-4, 4), w6bRNZ(-4, 4)
		w6bI(f, "a", a)
		w6bI(f, "b", b)
		w6bI(f, "c", c)
		w6bI(f, "d", d)
		ans := a*c + b*d
		return w6bR(kp, fmt.Sprintf("Para \\(u=(%d,%d)\\) e \\(v=(%d,%d)\\), o coeficiente da projeção de \\(v\\) sobre \\(u\\) é \\(\\frac{v\\cdot u}{u\\cdot u}\\). Qual é o numerador \\(v\\cdot u\\)? (insira um número)", a, b, c, d), strconv.Itoa(ans),
			fmt.Sprintf("O numerador é o produto interno \\((%d)(%d)+(%d)(%d)=%d\\).", a, c, b, d, ans), f)
	default:
		a, b := w6bRNZ(-3, 3), w6bRNZ(-3, 3)
		k := w6bRR(2, 5)
		w6bI(f, "a", a)
		w6bI(f, "b", b)
		w6bI(f, "k", k)
		ans := k * k * (a*a + b*b)
		return w6bR(kp, fmt.Sprintf("Para \\(u=(%d,%d)\\) e \\(v=(%d,%d)\\), a projeção de \\(v\\) sobre \\(u\\) é o próprio \\(v\\). Qual é o quadrado do seu comprimento? (digite um número)", a, b, k*a, k*b), strconv.Itoa(ans),
			fmt.Sprintf("A projeção é \\(v=%du\\), então seu comprimento ao quadrado é \\(%d^2((%d)^2+(%d)^2)=%d\\).", k, k, a, b, ans), f)
	}
}

func w6bUniformBoundedness(kp int) generator.Problem {
	f := map[string]string{}
	p := w6bRR(2, 15)
	q := w6bRR(2, 15)
	r := w6bRR(2, 15)
	w6bI(f, "bound1", p)
	w6bI(f, "bound2", q)
	w6bI(f, "bound3", r)
	switch kp {
	case 1:
		return w6bR(kp, fmt.Sprintf("Cada operador \\(T_n\\) em \\(\\mathbb{R}\\) satisfaz \\(|T_n(1)|\\le %d\\) para todo \\(n\\). Qual é o menor inteiro \\(B\\) com \\(\\|T_n\\|\\le B\\) para todo \\(n\\)? (digite um número)", p), strconv.Itoa(p),
			fmt.Sprintf("Em uma dimensão \\(\\|T_n\\|=|T_n(1)|\\), então a cota pontual %d é a cota uniforme.", p), f)
	case 2:
		ans := w6bMax(p, q)
		return w6bR(kp, fmt.Sprintf("Cada operador diagonal \\(T_n(x,y)=(\\alpha_n x,\\beta_n y)\\) em \\(\\mathbb{R}^2\\) satisfaz \\(|\\alpha_n|\\le %d\\) e \\(|\\beta_n|\\le %d\\) para todo \\(n\\). Qual é o menor inteiro \\(B\\) com \\(\\|T_n\\|\\le B\\) para todo \\(n\\)? (digite um número)", p, q), strconv.Itoa(ans),
			fmt.Sprintf("A norma do operador é a maior magnitude diagonal, e as cotas pontuais dão \\(\\max(%d,%d)=%d\\).", p, q, ans), f)
	default:
		ans := w6bMax(w6bMax(p, q), r)
		return w6bR(kp, fmt.Sprintf("Cada operador diagonal \\(T_n\\) em \\(\\mathbb{R}^3\\) tem entradas diagonais limitadas por %d, %d e %d para todo \\(n\\). Qual é o menor inteiro \\(B\\) com \\(\\|T_n\\|\\le B\\) para todo \\(n\\)? (digite um número)", p, q, r), strconv.Itoa(ans),
			fmt.Sprintf("A cota uniforme é a maior das três cotas pontuais: \\(\\max(%d,%d,%d)=%d\\).", p, q, r, ans), f)
	}
}

func w6bOpenMapping(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		a := w6bRNZ(-8, 8)
		r := w6bRR(1, 4)
		w6bI(f, "a", a)
		w6bI(f, "radius", r)
		ans := w6bAbs(a) * r
		return w6bR(kp, fmt.Sprintf("A aplicação \\(T(x,y)=(%d x,%d y)\\) é aberta. A imagem da bola de raio %d centrada na origem contém uma bola de raio \\(s\\) centrada na origem. Qual é \\(s\\)? (digite um número)", a, a, r), strconv.Itoa(ans),
			fmt.Sprintf("A aplicação escala cada vetor por \\(|%d|=%d\\), então a bola imagem tem raio \\(%d\\cdot%d=%d\\).", a, w6bAbs(a), w6bAbs(a), r, ans), f)
	case 2:
		a := w6bRNZ(-16, 16)
		b := w6bRNZ(-16, 16)
		w6bI(f, "a", a)
		w6bI(f, "b", b)
		ans := w6bMin(w6bAbs(a), w6bAbs(b))
		return w6bR(kp, fmt.Sprintf("A aplicação \\(T(x,y)=(%d x,%d y)\\) tem inversa \\(T^{-1}\\) com \\(\\|T^{-1}\\|=1/m\\). Qual é \\(m\\)? (digite um número)", a, b), strconv.Itoa(ans),
			fmt.Sprintf("\\(T^{-1}(u,v)=(u/%d,v/%d)\\), então \\(\\|T^{-1}\\|=1/\\min(|%d|,|%d|)=1/%d\\) e \\(m=%d\\).", a, b, a, b, ans, ans), f)
	default:
		a := w6bRNZ(-6, 6)
		b := w6bRNZ(-6, 6)
		r := w6bRR(1, 3)
		w6bI(f, "a", a)
		w6bI(f, "b", b)
		w6bI(f, "radius", r)
		ans := w6bAbs(a*b) * r
		return w6bR(kp, fmt.Sprintf("Sejam \\(T(x,y)=(%d x,%d y)\\) e \\(S(x,y)=(%d x,%d y)\\). A imagem da bola de raio %d sob \\(S\\circ T\\) contém uma bola de raio \\(s\\). Qual é \\(s\\)? (digite um número)", a, a, b, b, r), strconv.Itoa(ans),
			fmt.Sprintf("A composta escala por \\(|%d\\cdot%d|=%d\\), então \\(s=%d\\cdot%d=%d\\).", a, b, w6bAbs(a*b), w6bAbs(a*b), r, ans), f)
	}
}

func w6bClosedGraph(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		// The norm is max(|a|,|b|), so the answer space is only as wide as the
		// operand range. A 1..9 range gives nine answers, which the diversity
		// test can miss two of in 200 draws; the wider range keeps the question
		// varied without making the arithmetic harder than the concept needs.
		a := w6bRNZ(-19, 19)
		b := w6bRNZ(-19, 19)
		w6bI(f, "a", a)
		w6bI(f, "b", b)
		ans := w6bMax(w6bAbs(a), w6bAbs(b))
		return w6bR(kp, fmt.Sprintf("Para o operador diagonal \\(T(x,y)=(%d x,%d y)\\), qual é a sua norma de operador? (digite um número)", a, b), strconv.Itoa(ans),
			fmt.Sprintf("A norma de um operador diagonal é a maior magnitude diagonal, \\(\\max(|%d|,|%d|)=%d\\).", a, b, ans), f)
	case 2:
		a, b := w6bRR(1, 4), w6bRR(1, 4)
		p, q := w6bRR(1, 5), w6bRR(1, 5)
		w6bI(f, "a", a)
		w6bI(f, "b", b)
		w6bI(f, "p", p)
		w6bI(f, "q", q)
		ans := (p + q) + (a*p + b*q)
		return w6bR(kp, fmt.Sprintf("Para \\(T(x,y)=(%d x,%d y)\\) e o ponto \\((p,q)=(%d,%d)\\), a norma do gráfico é \\(\\|(x,Tx)\\|_1=\\|x\\|_1+\\|Tx\\|_1\\). Qual é a norma do gráfico de \\((%d,%d)\\)? (digite um número)", a, b, p, q, p, q), strconv.Itoa(ans),
			fmt.Sprintf("\\(\\|(%d,%d)\\|_1=%d\\) e \\(\\|T(%d,%d)\\|_1=%d+%d=%d\\). A norma do gráfico é \\(%d+%d=%d\\).", p, q, p+q, p, q, a*p, b*q, a*p+b*q, p+q, a*p+b*q, ans), f)
	default:
		a := w6bRNZ(-9, 9)
		b := w6bRNZ(-9, 9)
		w6bI(f, "a", a)
		w6bI(f, "b", b)
		ans := w6bAbs(a * b)
		return w6bR(kp, fmt.Sprintf("Sejam \\(T(x,y)=(%d x,%d y)\\) e \\(S(x,y)=(%d x,%d y)\\). O gráfico de \\(S\\circ T\\) é fechado. Qual é \\(\\|S\\circ T\\|\\)? (digite um número)", a, a, b, b), strconv.Itoa(ans),
			fmt.Sprintf("A composta é a escala por \\(%d\\cdot%d\\), então sua norma é \\(|%d\\cdot%d|=%d\\).", a, b, a, b, ans), f)
	}
}

func w6bHahnBanach(kp int) generator.Problem {
	f := map[string]string{}
	a := w6bRNZ(-14, 14)
	b := w6bRNZ(-14, 14)
	p := w6bRR(-14, 14)
	q := w6bRR(-14, 14)
	w6bI(f, "a", a)
	w6bI(f, "b", b)
	w6bI(f, "p", p)
	w6bI(f, "q", q)
	switch kp {
	case 1:
		ans := w6bAbs(a)
		return w6bR(kp, fmt.Sprintf("Em \\((\\mathbb{R}^2,\\|\\cdot\\|_1)\\) o funcional \\(f(x,y)=%d x\\) tem uma extensão de Hahn-Banach que preserva a norma. Qual é a sua norma? (digite um número)", a), strconv.Itoa(ans),
			fmt.Sprintf("A cota \\(|%d x|\\le %d(|x|+|y|)\\) é atingida em \\((1,0)\\), então a norma é \\(|%d|=%d\\).", a, w6bAbs(a), a, ans), f)
	case 2:
		ans := w6bAbs(p)
		return w6bR(kp, fmt.Sprintf("Hahn-Banach separa o ponto \\((%d,%d)\\) do hiperplano \\(\\{(x,y):x=0\\}\\). Qual é a distância de separação? (digite um número)", p, q), strconv.Itoa(ans),
			fmt.Sprintf("O ponto mais próximo do hiperplano é \\((0,%d)\\), então a distância é \\(|%d|=%d\\).", q, p, ans), f)
	default:
		ans := w6bAbs(a) + w6bAbs(b)
		return w6bR(kp, fmt.Sprintf("Em \\((\\mathbb{R}^2,\\|\\cdot\\|_\\infty)\\) o funcional \\(f(x,y)=%d x+%d y\\) tem uma extensão de Hahn-Banach que preserva a norma. Qual é a sua norma? (digite um número)", a, b), strconv.Itoa(ans),
			fmt.Sprintf("Na norma \\(\\ell^\\infty\\) a norma dual é a norma \\(\\ell^1\\): \\(|%d|+|%d|=%d\\).", a, b, ans), f)
	}
}

func w6bWeakConvergence(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		coords := []int{w6bRR(-9, 9), w6bRR(-9, 9), w6bRR(-9, 9), w6bRR(-9, 9), w6bRR(-9, 9)}
		n := w6bRR(1, 5)
		f["coords"] = w6bJoin(coords)
		w6bI(f, "N", n)
		ans := coords[n-1]
		return w6bR(kp, fmt.Sprintf("Em \\(\\ell^2\\) o vetor \\(x\\) tem coordenadas \\((%s)\\). Qual é \\(\\langle e_{%d},x\\rangle\\)? (digite um número)", w6bJoin(coords), n), strconv.Itoa(ans),
			fmt.Sprintf("O vetor da base \\(e_{%d}\\) seleciona a %d-ésima coordenada, que é %d.", n, n, ans), f)
	case 2:
		c := w6bRR(1, 3)
		r := w6bRR(1, 3)
		n := w6bRR(1, 4)
		w6bI(f, "c", c)
		w6bI(f, "ratio", r)
		w6bI(f, "N", n)
		ans := c * w6bPow(r, n-1)
		return w6bR(kp, fmt.Sprintf("Em \\(\\mathbb{R}^4\\) o vetor \\(x\\) tem \\(k\\)-ésima coordenada \\(%d\\cdot%d^{k-1}\\). Qual é \\(\\langle e_{%d},x\\rangle\\)? (digite um número)", c, r, n), strconv.Itoa(ans),
			fmt.Sprintf("O funcional \\(\\langle e_{%d},\\cdot\\rangle\\) lê a %d-ésima coordenada: \\(%d\\cdot%d^{%d}=%d\\).", n, n, c, r, n-1, ans), f)
	default:
		a1, a2, a3 := w6bRR(-4, 6), w6bRR(-4, 6), w6bRR(-4, 6)
		w6bI(f, "a1", a1)
		w6bI(f, "a2", a2)
		w6bI(f, "a3", a3)
		ans := a1 + a2 + a3
		return w6bR(kp, fmt.Sprintf("Em \\(\\mathbb{R}^3\\) a sequência \\(x^{(n)}=(%d+1/n,\\ %d-1/n,\\ %d)\\) converge fracamente para \\(x\\). Qual é \\(x_1+x_2+x_3\\)? (digite um número)", a1, a2, a3), strconv.Itoa(ans),
			fmt.Sprintf("A convergência fraca em dimensão finita é coordenada a coordenada, então \\(x=(%d,%d,%d)\\) e a soma é \\(%d+%d+%d=%d\\).", a1, a2, a3, a1, a2, a3, ans), f)
	}
}
