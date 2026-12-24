package precalculus

// Wave 9 remaining precalculus: twenty concepts. Every family is an exact
// integer computation and publishes the operands it uses.

import (
	"fmt"
	"math/rand"
	"regexp"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

var w9rPureNumber = regexp.MustCompile(`\\\((-?\d+)\\\)`)
var w9rUnitCoefficient = regexp.MustCompile(`(^|[^0-9])1 ?([xyzuvtr])([^A-Za-z]|$)`)
var w9rUnitParen = regexp.MustCompile(`(^|[^0-9])1\(`)
var w9rSpaces = regexp.MustCompile(`[ \t]+`)

// w9rClean removes rendering defects that a learner should not have to read.
func w9rClean(s string) string {
	s = w9rPureNumber.ReplaceAllString(s, "$1")
	s = strings.ReplaceAll(s, "+-", "-")
	s = strings.ReplaceAll(s, "--", "+")
	s = w9rSpaces.ReplaceAllString(s, " ")
	s = w9rUnitCoefficient.ReplaceAllString(s, "${1}${2}${3}")
	s = w9rUnitParen.ReplaceAllString(s, "${1}(")
	return s
}

func registerWave9Remaining(reg *generator.Registry) {
	for id, kind := range map[string]string{
		"precalc.func.inverse_composition":        "inverse_composition",
		"precalc.func.piecewise_operations":       "piecewise_operations",
		"precalc.analytic.area_polygon":           "area_polygon",
		"precalc.rational.sign_chart":             "sign_chart",
		"precalc.rational.asymptote_intersection": "asymptote_intersection",
		"precalc.exp.doubling":                    "doubling",
		"precalc.exp.logistic_inverse":            "logistic_inverse",
		"precalc.seq.summation_properties":        "summation_properties",
		"precalc.seq.power_sums":                  "power_sums",
		"precalc.conic.parametric":                "conic_parametric",
		"precalc.conic.polar":                     "conic_polar",
		"precalc.polar.symmetry":                  "polar_symmetry",
		"precalc.polar.intersection":              "polar_intersection",
		"precalc.parametric.cycloid":              "cycloid",
		"precalc.vector.work":                     "vector_work",
		"precalc.vector.direction_cosines":        "direction_cosines",
		"precalc.systems.nonlinear_inequality":    "nonlinear_inequality",
		"precalc.partial_fractions.repeated":      "partial_repeated",
		"precalc.partial_fractions.quadratic":     "partial_quadratic",
		"precalc.binomial.multinomial":            "multinomial",
	} {
		reg.Register(id, &w9rPreGen{kind: kind})
	}
}

type w9rPreGen struct{ kind string }

func (g *w9rPreGen) Generate(ctx generator.GeneratorContext) (prob generator.Problem) {
	defer func() {
		prob.Question = w9rClean(prob.Question)
		prob.Explanation = w9rClean(prob.Explanation)
	}()
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "inverse_composition":
		return w9rInverseComposition(kp)
	case "piecewise_operations":
		return w9rPiecewiseOperations(kp)
	case "area_polygon":
		return w9rAreaPolygon(kp)
	case "sign_chart":
		return w9rSignChart(kp)
	case "asymptote_intersection":
		return w9rAsymptoteIntersection(kp)
	case "doubling":
		return w9rDoubling(kp)
	case "logistic_inverse":
		return w9rLogisticInverse(kp)
	case "summation_properties":
		return w9rSummationProperties(kp)
	case "power_sums":
		return w9rPowerSums(kp)
	case "conic_parametric":
		return w9rConicParametric(kp)
	case "conic_polar":
		return w9rConicPolar(kp)
	case "polar_symmetry":
		return w9rPolarSymmetry(kp)
	case "polar_intersection":
		return w9rPolarIntersection(kp)
	case "cycloid":
		return w9rCycloid(kp)
	case "vector_work":
		return w9rVectorWork(kp)
	case "direction_cosines":
		return w9rDirectionCosines(kp)
	case "nonlinear_inequality":
		return w9rNonlinearInequality(kp)
	case "partial_repeated":
		return w9rPartialRepeated(kp)
	case "partial_quadratic":
		return w9rPartialQuadratic(kp)
	case "multinomial":
		return w9rMultinomial(kp)
	}
	return generator.Problem{Question: "Quanto é 2 + 2? (digite um número)", Answer: "4", Explanation: "2 + 2 = 4."}
}

func w9rP(o int, q, a, ex string, facts map[string]string) generator.Problem {
	if facts == nil {
		facts = map[string]string{}
	}
	facts["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: facts, KPOrdinal: o}
}

func w9rPI(m map[string]string, k string, v int) { m[k] = strconv.Itoa(v) }

func w9rPR(lo, hi int) int {
	if hi <= lo {
		return lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func w9rPNZ(lo, hi int) int {
	for {
		v := w9rPR(lo, hi)
		if v != 0 {
			return v
		}
	}
}

func w9rChoose(n, k int) int {
	if k < 0 || k > n {
		return 0
	}
	r := 1
	for i := 1; i <= k; i++ {
		r = r * (n - k + i) / i
	}
	return r
}

func w9rInverseComposition(kp int) generator.Problem {
	x := 2
	m := w9rPR(1, 4)
	b := w9rPR(-4, 4)
	n, c := w9rPR(1, 3), w9rPR(-4, 4)
	if kp == 3 && rand.Intn(2) == 0 {
		n, c = 1, -b
	}
	f := map[string]string{}
	w9rPI(f, "m", m)
	w9rPI(f, "b", b)
	w9rPI(f, "n", n)
	w9rPI(f, "c", c)
	w9rPI(f, "x", x)
	switch kp {
	case 1:
		ans := m*(n*x+c) + b
		return w9rP(kp, fmt.Sprintf("Para \\(f(x)=%dx+%d\\) e \\(g(x)=%dx+%d\\), quanto é \\(f(g(%d))\\)? (digite um número)", m, b, n, c, x), strconv.Itoa(ans),
			fmt.Sprintf("\\(g(%d)=%d\\), então \\(f(g(%d))=%d\\).", x, n*x+c, x, ans), f)
	case 2:
		ans := n*(m*x+b) + c
		return w9rP(kp, fmt.Sprintf("Para \\(f(x)=%dx+%d\\) e \\(g(x)=%dx+%d\\), quanto é \\(g(f(%d))\\)? (digite um número)", m, b, n, c, x), strconv.Itoa(ans),
			fmt.Sprintf("\\(f(%d)=%d\\), então \\(g(f(%d))=%d\\).", x, m*x+b, x, ans), f)
	default:
		ok := 0
		if m*n == 1 && m*c+b == 0 {
			ok = 1
		}
		return w9rP(kp, fmt.Sprintf("As funções \\(f(x)=%dx+%d\\) e \\(g(x)=%dx+%d\\) são inversas? Digite 1 para sim e 0 para não.", m, b, n, c), strconv.Itoa(ok),
			fmt.Sprintf("Elas são inversas exatamente quando \\(mn=1\\) e \\(mc+b=0\\). Aqui \\(mn=%d\\) e \\(mc+b=%d\\), então a resposta é %d.", m*n, m*c+b, ok), f)
	}
}

func w9rPiecewiseOperations(kp int) generator.Problem {
	x := w9rPR(-8, 8)
	a, b, c, d := w9rPNZ(-3, 3), w9rPR(-4, 4), w9rPNZ(-3, 3), w9rPR(-4, 4)
	e, f2, g, h := w9rPNZ(-3, 3), w9rPR(-4, 4), w9rPNZ(-3, 3), w9rPR(-4, 4)
	f := map[string]string{}
	for key, v := range map[string]int{"a": a, "b": b, "c": c, "d": d, "e": e, "f": f2, "g": g, "h": h, "x": x} {
		w9rPI(f, key, v)
	}
	fv := a*x + b
	gv := e*x + f2
	if x >= 0 {
		fv = c*x + d
	}
	if x >= 1 {
		gv = g*x + h
	}
	switch kp {
	case 1:
		return w9rP(kp, fmt.Sprintf("Para as funções definidas por partes \\(f\\) e \\(g\\) dadas por \\(f(x)=%dx+%d\\) para \\(x<0\\), \\(f(x)=%dx+%d\\) para \\(x\\ge0\\), \\(g(x)=%dx+%d\\) para \\(x<1\\) e \\(g(x)=%dx+%d\\) para \\(x\\ge1\\), quanto é \\(f(%d)+g(%d)\\)? (digite um número)", a, b, c, d, e, f2, g, h, x, x), strconv.Itoa(fv+gv),
			fmt.Sprintf("Em \\(x=%d\\), \\(f(x)=%d\\) e \\(g(x)=%d\\). A soma deles é %d.", x, fv, gv, fv+gv), f)
	case 2:
		return w9rP(kp, fmt.Sprintf("Para as mesmas funções definidas por partes, quanto é \\(f(%d)g(%d)\\)? (digite um número)", x, x), strconv.Itoa(fv*gv),
			fmt.Sprintf("Em \\(x=%d\\), \\(f(x)=%d\\) e \\(g(x)=%d\\). O produto deles é %d.", x, fv, gv, fv*gv), f)
	default:
		code := 3
		if x < 0 {
			code = 1
		} else if x < 1 {
			code = 2
		}
		return w9rP(kp, fmt.Sprintf("Para as mesmas funções definidas por partes, qual par de ramos se aplica em \\(x=%d\\)? Digite 1 para \\(x<0\\), 2 para \\(0\\le x<1\\) e 3 para \\(x\\ge1\\).", x), strconv.Itoa(code),
			fmt.Sprintf("O valor \\(x=%d\\) está no ramo %d.", x, code), f)
	}
}

func w9rAreaPolygon(kp int) generator.Problem {
	a := w9rPR(2, 9)
	b := w9rPR(2, 9)
	w, h := w9rPR(2, 9), w9rPR(2, 9)
	if a%2 == 1 {
		b = b * 2
	}
	f := map[string]string{}
	w9rPI(f, "a", a)
	w9rPI(f, "b", b)
	w9rPI(f, "w", w)
	w9rPI(f, "h", h)
	switch kp {
	case 1:
		return w9rP(kp, fmt.Sprintf("Um triângulo tem vértices \\((0,0)\\), \\((%d,0)\\) e \\((0,%d)\\). Qual é sua área? (digite um número)", a, b), strconv.Itoa(a*b/2),
			fmt.Sprintf("Os catetos têm comprimentos %d e %d, então a área é \\(%d\\cdot%d/2=%d\\).", a, b, a, b, a*b/2), f)
	case 2:
		return w9rP(kp, fmt.Sprintf("Um retângulo tem vértices \\((0,0)\\), \\((%d,0)\\), \\((%d,%d)\\) e \\((0,%d)\\). Qual é sua área? (digite um número)", w, w, h, h), strconv.Itoa(w*h),
			fmt.Sprintf("O retângulo tem largura %d e altura %d, então sua área é %d.", w, h, w*h), f)
	default:
		return w9rP(kp, fmt.Sprintf("Para o triângulo com vértices \\((0,0)\\), \\((%d,0)\\) e \\((0,%d)\\), quanto é o dobro de sua área (o determinante do método do cadarço)? (digite um número)", a, b), strconv.Itoa(a*b),
			fmt.Sprintf("O dobro da área é o valor absoluto do determinante do cadarço \\(%d\\cdot%d=%d\\).", a, b, a*b), f)
	}
}

func w9rSignChart(kp int) generator.Problem {
	a := w9rPR(-3, 3)
	b := w9rPR(-3, 3)
	for b == a {
		b = w9rPR(-3, 3)
	}
	x := w9rPR(-5, 5)
	for x == a || x == b {
		x = w9rPR(-5, 5)
	}
	f := map[string]string{}
	w9rPI(f, "a", a)
	w9rPI(f, "b", b)
	w9rPI(f, "x", x)
	switch kp {
	case 1:
		return w9rP(kp, fmt.Sprintf("Para \\(r(x)=(x-%d)/(x-%d)\\), quanto é o numerador em \\(x=%d\\)? (digite um número)", a, b, x), strconv.Itoa(x-a),
			fmt.Sprintf("O numerador é \\(x-%d=%d\\).", a, x-a), f)
	case 2:
		return w9rP(kp, fmt.Sprintf("Para \\(r(x)=(x-%d)/(x-%d)\\), quanto é o denominador em \\(x=%d\\)? (digite um número)", a, b, x), strconv.Itoa(x-b),
			fmt.Sprintf("O denominador é \\(x-%d=%d\\), que é diferente de zero no ponto de teste escolhido.", b, x-b), f)
	default:
		sign := 1
		if (x-a)*(x-b) < 0 {
			sign = -1
		}
		return w9rP(kp, fmt.Sprintf("Para \\(r(x)=(x-%d)/(x-%d)\\), qual é o sinal de \\(r(%d)\\)? Digite 1 para positivo e -1 para negativo.", a, b, x), strconv.Itoa(sign),
			fmt.Sprintf("O numerador é %d e o denominador é %d, então o sinal é %d.", x-a, x-b, sign), f)
	}
}

func w9rAsymptoteIntersection(kp int) generator.Problem {
	m := w9rPR(1, 4)
	c := w9rPR(-4, 4)
	a := []int{-2, -1, 1, 2}[rand.Intn(4)]
	pad := w9rPR(1, 3)
	x0 := a + pad
	k := a * w9rPR(1, 4) * pad
	f := map[string]string{}
	w9rPI(f, "m", m)
	w9rPI(f, "c", c)
	w9rPI(f, "a", a)
	w9rPI(f, "k", k)
	w9rPI(f, "x0", x0)
	switch kp {
	case 1:
		off := -k / a
		return w9rP(kp, fmt.Sprintf("Para \\(f(x)=%dx+%d+%d/(x-%d)\\), qual é o deslocamento vertical de \\(f(0)\\) em relação à assíntota oblíqua \\(y=%dx+%d\\)? (digite um número)", m, c, k, a, m, c), strconv.Itoa(off),
			fmt.Sprintf("O deslocamento é \\(f(0)-c=%d/(0-%d)=%d\\).", k, a, off), f)
	case 2:
		return w9rP(kp, fmt.Sprintf("Quantos pontos finitos satisfazem \\(f(x)=%dx+%d\\) para \\(f(x)=%dx+%d+%d/(x-%d)\\)? (digite um número)", m, c, m, c, k, a), "0",
			"A equação se reduz ao numerador constante não nulo sobre \\(x-a\\), então não há solução finita.", f)
	default:
		off := k / (x0 - a)
		return w9rP(kp, fmt.Sprintf("Para \\(f(x)=%dx+%d+%d/(x-%d)\\), quão acima da assíntota está \\(f(%d)\\)? (insira um número)", m, c, k, a, x0), strconv.Itoa(off),
			fmt.Sprintf("O deslocamento é \\(%d/(%d-%d)=%d\\).", k, x0, a, off), f)
	}
}

func w9rDoubling(kp int) generator.Problem {
	A := w9rPR(2, 12)
	T := w9rPR(2, 10)
	k := w9rPR(1, 6)
	m := w9rPR(1, 7)
	f := map[string]string{}
	w9rPI(f, "A", A)
	w9rPI(f, "T", T)
	w9rPI(f, "k", k)
	w9rPI(f, "m", m)
	switch kp {
	case 1:
		ans := A * (1 << k)
		return w9rP(kp, fmt.Sprintf("Uma quantidade começa em %d e dobra a cada %d anos. Qual é o seu valor após %d anos? (insira um número)", A, T, k*T), strconv.Itoa(ans),
			fmt.Sprintf("%d anos são %d períodos de duplicação, então o valor é \\(%d\\cdot2^{%d}=%d\\).", k*T, k, A, k, ans), f)
	case 2:
		return w9rP(kp, fmt.Sprintf("Uma quantidade começa em %d e dobra a cada %d anos. Quantos anos se passam durante %d duplicações? (insira um número)", A, T, k), strconv.Itoa(k*T),
			fmt.Sprintf("%d duplicações levam \\(%d\\cdot%d=%d\\) anos.", k, k, T, k*T), f)
	default:
		return w9rP(kp, fmt.Sprintf("Uma quantidade começa em %d e dobra a cada %d anos. Quantas duplicações são necessárias para atingir %d vezes o seu valor inicial? (insira um número)", A, T, 1<<m), strconv.Itoa(m),
			fmt.Sprintf("O fator é \\(2^{%d}\\), então são necessárias %d duplicações.", m, m), f)
	}
}

func w9rLogisticInverse(kp int) generator.Problem {
	z := w9rPR(1, 12)
	f := map[string]string{}
	w9rPI(f, "z", z)
	p := 1 << z
	switch kp {
	case 1:
		return w9rP(kp, fmt.Sprintf("Para a probabilidade logística \\(p=2^{%d}/(2^{%d}+1)\\), qual é o logit \\(\\ln(p/(1-p))\\) dividido por \\(\\ln 2\\)? (insira um número)", z, z), strconv.Itoa(z),
			fmt.Sprintf("As chances são \\(2^{%d}\\), então o logit na base 2 é %d.", z, z), f)
	case 2:
		return w9rP(kp, fmt.Sprintf("O logit na base 2 é %d. Se a probabilidade logística tem a forma \\(2^{z}/(2^{z}+1)\\), qual é o seu numerador? (insira um número)", z), strconv.Itoa(p),
			fmt.Sprintf("O numerador é \\(2^{%d}=%d\\).", z, p), f)
	default:
		return w9rP(kp, fmt.Sprintf("O logit na base 2 é %d. Se a probabilidade logística tem a forma \\(2^{z}/(2^{z}+1)\\), qual é o seu denominador? (insira um número)", z), strconv.Itoa(p+1),
			fmt.Sprintf("O denominador é \\(2^{%d}+1=%d\\).", z, p+1), f)
	}
}

func w9rSummationProperties(kp int) generator.Problem {
	a := w9rPR(1, 5)
	b := w9rPR(-4, 5)
	c := w9rPR(1, 4)
	d := w9rPR(-4, 5)
	n := w9rPR(2, 10)
	sumK := n * (n + 1) / 2
	f := map[string]string{}
	for key, v := range map[string]int{"a": a, "b": b, "c": c, "d": d, "n": n} {
		w9rPI(f, key, v)
	}
	switch kp {
	case 1:
		ans := a*sumK + b*n
		return w9rP(kp, fmt.Sprintf("Quanto é \\(\\sum_{k=1}^{%d}(%d k%+d)\\)? (insira um número)", n, a, b), strconv.Itoa(ans),
			fmt.Sprintf("A soma é \\(%d\\cdot\\frac{%d\\cdot%d}{2}+%d\\cdot%d=%d\\).", a, n, n+1, b, n, ans), f)
	case 2:
		ans := c * a * sumK
		return w9rP(kp, fmt.Sprintf("Quanto é \\(\\sum_{k=1}^{%d}%d\\cdot(%d k)\\)? (insira um número)", n, c, a), strconv.Itoa(ans),
			fmt.Sprintf("Um fator constante pode ser colocado em evidência: \\(%d\\cdot%d\\cdot\\frac{%d\\cdot%d}{2}=%d\\).", c, a, n, n+1, ans), f)
	default:
		ans := (a+c)*sumK + (b+d)*n
		return w9rP(kp, fmt.Sprintf("Quanto é \\(\\sum_{k=1}^{%d}(%d k%+d+%d k%+d)\\)? (insira um número)", n, a, b, c, d), strconv.Itoa(ans),
			fmt.Sprintf("Combine os termos semelhantes: \\((%d+%d)\\frac{%d\\cdot%d}{2}+(%d+%d)%d=%d\\).", a, c, n, n+1, b, d, n, ans), f)
	}
}

func w9rPowerSums(kp int) generator.Problem {
	n := w9rPR(2, 12)
	s1 := n * (n + 1) / 2
	f := map[string]string{}
	w9rPI(f, "n", n)
	switch kp {
	case 1:
		return w9rP(kp, fmt.Sprintf("Quanto é \\(\\sum_{k=1}^{%d} k\\)? (insira um número)", n), strconv.Itoa(s1),
			fmt.Sprintf("A soma é \\(%d\\cdot%d/2=%d\\).", n, n+1, s1), f)
	case 2:
		ans := n * (n + 1) * (2*n + 1) / 6
		return w9rP(kp, fmt.Sprintf("Quanto é \\(\\sum_{k=1}^{%d} k^2\\)? (insira um número)", n), strconv.Itoa(ans),
			fmt.Sprintf("Use \\(n(n+1)(2n+1)/6\\): o valor é %d.", ans), f)
	default:
		return w9rP(kp, fmt.Sprintf("Quanto é \\(\\sum_{k=1}^{%d} k^3\\)? (insira um número)", n), strconv.Itoa(s1*s1),
			fmt.Sprintf("A soma dos cubos é o quadrado da soma: \\(%d^2=%d\\).", s1, s1*s1), f)
	}
}

func w9rConicParametric(kp int) generator.Problem {
	h := w9rPR(-3, 3)
	k := w9rPR(-3, 3)
	a := w9rPR(1, 5)
	b := w9rPR(1, 5)
	f := map[string]string{}
	for key, v := range map[string]int{"h": h, "k": k, "a": a, "b": b} {
		w9rPI(f, key, v)
	}
	switch kp {
	case 1:
		return w9rP(kp, fmt.Sprintf("Para \\(x=%d+%d\\cos t\\) e \\(y=%d+%d\\sin t\\), quanto é \\(x\\) em \\(t=0\\)? (insira um número)", h, a, k, b), strconv.Itoa(h+a),
			fmt.Sprintf("\\(\\cos 0=1\\), então \\(x=%d+%d=%d\\).", h, a, h+a), f)
	case 2:
		return w9rP(kp, fmt.Sprintf("Para \\(x=%d+%d\\cos t\\) e \\(y=%d+%d\\sin t\\), quanto é \\(y\\) em \\(t=\\pi/2\\)? (insira um número)", h, a, k, b), strconv.Itoa(k+b),
			fmt.Sprintf("\\(\\sin(\\pi/2)=1\\), então \\(y=%d+%d=%d\\).", k, b, k+b), f)
	default:
		return w9rP(kp, fmt.Sprintf("Para \\(x=%d+%d\\cos t\\) e \\(y=%d+%d\\sin t\\), quanto é \\(x\\) em \\(t=\\pi\\)? (insira um número)", h, a, k, b), strconv.Itoa(h-a),
			fmt.Sprintf("\\(\\cos\\pi=-1\\), então \\(x=%d-%d=%d\\).", h, a, h-a), f)
	}
}

func w9rConicPolar(kp int) generator.Problem {
	en := []int{1, 1, 2, 3}[rand.Intn(4)]
	ed := 1
	if en == 1 && rand.Intn(2) == 0 {
		ed = 2
	}
	d := w9rPR(2, 9)
	f := map[string]string{}
	w9rPI(f, "e_num", en)
	w9rPI(f, "e_den", ed)
	w9rPI(f, "d", d)
	switch kp {
	case 1:
		code := 1
		if en > ed {
			code = 2
		} else if en < ed {
			code = 3
		}
		return w9rP(kp, fmt.Sprintf("Uma cônica tem equação polar \\(r=%d/(%d+%d\\cos\\theta)\\). É uma parábola, hipérbole ou elipse? Insira 1 para parábola, 2 para hipérbole e 3 para elipse.", en*d, ed, en), strconv.Itoa(code),
			fmt.Sprintf("A excentricidade é \\(e=%d/%d=%d.%d\\), então a cônica é %s.", en, ed, en/ed, (en%ed)*10/ed, map[int]string{1: "uma parábola", 2: "uma hipérbole", 3: "uma elipse"}[code]), f)
	case 2:
		return w9rP(kp, fmt.Sprintf("Para a equação polar \\(r=%d/(%d+%d\\cos\\theta)\\), qual é o valor do denominador em \\(\\theta=0\\)? (insira um número)", en*d, ed, en), strconv.Itoa(ed+en),
			fmt.Sprintf("Em \\(\\theta=0\\), \\(\\cos\\theta=1\\), então o denominador é \\(%d+%d=%d\\).", ed, en, ed+en), f)
	default:
		return w9rP(kp, fmt.Sprintf("Uma cônica tem equação polar \\(r=%d/(%d+%d\\cos\\theta)\\). Qual é a distância \\(d\\) à diretriz? (insira um número)", en*d, ed, en), strconv.Itoa(d),
			fmt.Sprintf("O numerador constante é \\(ed=%d\\cdot%d=%d\\), então \\(d=%d\\).", en, d, en*d, d), f)
	}
}

func w9rPolarSymmetry(kp int) generator.Problem {
	typ := w9rPR(1, 3)
	k := w9rPR(1, 4)
	f := map[string]string{}
	w9rPI(f, "type", typ)
	w9rPI(f, "k", k)
	eq := fmt.Sprintf("r=%d", k)
	if typ == 2 {
		eq = fmt.Sprintf("r=%d\\sin\\theta", k)
	} else if typ == 3 {
		eq = fmt.Sprintf("r=%d\\cos 2\\theta", k)
	}
	switch kp {
	case 1:
		sym := 1
		if typ == 2 {
			sym = 0
		}
		return w9rP(kp, fmt.Sprintf("Para a curva polar \\(%s\\), a curva é simétrica em relação ao eixo x? Insira 1 para sim e 0 para não.", eq), strconv.Itoa(sym),
			fmt.Sprintf("O teste de simetria fornece o código %d para esta curva.", sym), f)
	case 2:
		test := 1
		if typ == 2 {
			test = 0
		}
		return w9rP(kp, fmt.Sprintf("Para a curva polar \\(%s\\), substituir \\(\\theta\\) por \\(-\\theta\\) deixa a equação inalterada? Insira 1 para sim e 0 para não.", eq), strconv.Itoa(test),
			fmt.Sprintf("A substituição fornece o código %d para esta curva.", test), f)
	default:
		count := 1
		if typ == 1 || typ == 3 {
			count = 2
		}
		return w9rP(kp, fmt.Sprintf("Para a curva polar \\(%s\\), quantas simetrias em relação aos eixos coordenados ela possui? (insira um número)", eq), strconv.Itoa(count),
			fmt.Sprintf("A contagem de simetrias em relação aos eixos coordenados é %d.", count), f)
	}
}

func w9rPolarIntersection(kp int) generator.Problem {
	a := w9rPR(1, 12)
	f := map[string]string{}
	w9rPI(f, "a", a)
	switch kp {
	case 1:
		return w9rP(kp, fmt.Sprintf("Quantos pontos de interseção têm \\(r=%d\\) e \\(r=2\\cdot%d\\cos\\theta\\)? (insira um número)", a, a), "2",
			"\\(\\cos\\theta=1/2\\) fornece dois ângulos, então há dois pontos de interseção.", f)
	case 2:
		return w9rP(kp, fmt.Sprintf("Para \\(r=%d\\) e \\(r=2\\cdot%d\\cos\\theta\\), qual é o ângulo de interseção em graus entre 0 e 90? (insira um número)", a, a), "60",
			"\\(\\cos\\theta=1/2\\) fornece \\(\\theta=60^\\circ\\) no primeiro quadrante.", f)
	default:
		return w9rP(kp, fmt.Sprintf("Para \\(r=%d\\) e \\(r=2\\cdot%d\\cos\\theta\\), qual é o raio comum na interseção do primeiro quadrante? (insira um número)", a, a), strconv.Itoa(a),
			fmt.Sprintf("O círculo \\(r=%d\\) fixa o raio comum em %d.", a, a), f)
	}
}

func w9rCycloid(kp int) generator.Problem {
	a := w9rPR(1, 12)
	f := map[string]string{}
	w9rPI(f, "a", a)
	switch kp {
	case 1:
		return w9rP(kp, fmt.Sprintf("Uma cicloide tem \\(x=%d(t-\\sin t)\\), \\(y=%d(1-\\cos t)\\). Qual é a sua altura máxima? (insira um número)", a, a), strconv.Itoa(2*a),
			fmt.Sprintf("O máximo de \\(1-\\cos t\\) é 2, então a altura é \\(2\\cdot%d=%d\\).", a, 2*a), f)
	case 2:
		return w9rP(kp, fmt.Sprintf("Para a cicloide \\(x=%d(t-\\sin t)\\), \\(y=%d(1-\\cos t)\\), qual é \\(y\\) em \\(t=\\pi\\)? (insira um número)", a, a), strconv.Itoa(2*a),
			fmt.Sprintf("\\(\\cos\\pi=-1\\), então \\(y=%d(1-(-1))=%d\\).", a, 2*a), f)
	default:
		return w9rP(kp, fmt.Sprintf("Para a cicloide \\(x=%d(t-\\sin t)\\), \\(y=%d(1-\\cos t)\\), o período é quantos múltiplos de \\(\\pi %d\\)? (insira um número)", a, a, a), "2",
			"O período é \\(2\\pi a\\), então o multiplicador é 2.", f)
	}
}

func w9rVectorWork(kp int) generator.Problem {
	p, q := w9rPR(-4, 5), w9rPR(-4, 5)
	a, b := 3, 4
	work := p*a + q*b
	for work%5 != 0 {
		p, q = w9rPR(-4, 5), w9rPR(-4, 5)
		work = p*a + q*b
	}
	f := map[string]string{}
	for key, v := range map[string]int{"p": p, "q": q, "a": a, "b": b} {
		w9rPI(f, key, v)
	}
	switch kp {
	case 1:
		return w9rP(kp, fmt.Sprintf("Uma força constante \\(F=(%d,%d)\\) atua ao longo do deslocamento \\(d=(%d,%d)\\). Qual é o trabalho? (insira um número)", p, q, a, b), strconv.Itoa(work),
			fmt.Sprintf("O trabalho é o produto escalar \\(%d\\cdot%d+%d\\cdot%d=%d\\).", p, a, q, b, work), f)
	case 2:
		return w9rP(kp, fmt.Sprintf("Para \\(F=(%d,%d)\\) e \\(d=(%d,%d)\\), qual é a projeção escalar de \\(F\\) sobre \\(d\\)? (insira um número)", p, q, a, b), strconv.Itoa(work/5),
			fmt.Sprintf("O produto escalar é %d e \\(\\|d\\|=5\\), então a projeção é \\(%d/5=%d\\).", work, work, work/5), f)
	default:
		return w9rP(kp, fmt.Sprintf("Para \\(F=(%d,%d)\\) e \\(d=(%d,%d)\\), qual é o trabalho se o deslocamento for dobrado? (insira um número)", p, q, a, b), strconv.Itoa(2*work),
			fmt.Sprintf("Dobrar o deslocamento dobra o produto escalar: \\(2(%d)=%d\\).", work, 2*work), f)
	}
}

func w9rDirectionCosines(kp int) generator.Problem {
	triples := [][4]int{{1, 2, 2, 3}, {2, 3, 6, 7}, {3, 4, 12, 13}}
	t := triples[rand.Intn(len(triples))]
	scale := w9rPR(1, 4)
	a, b, c, r := t[0]*scale, t[1]*scale, t[2]*scale, t[3]*scale
	f := map[string]string{}
	for key, v := range map[string]int{"a": a, "b": b, "c": c, "r": r} {
		w9rPI(f, key, v)
	}
	switch kp {
	case 1:
		return w9rP(kp, fmt.Sprintf("Para o vetor com componentes \\((%d,%d,%d)\\) e módulo %d, qual é o numerador de \\(\\cos\\beta\\) quando escrito sobre %d? (insira um número)", a, b, c, r, r), strconv.Itoa(b),
			fmt.Sprintf("O segundo cosseno diretor é \\(%d/%d\\), então seu numerador é %d.", b, r, b), f)
	case 2:
		return w9rP(kp, fmt.Sprintf("Para a direção do vetor com componentes \\((%d,%d,%d)\\), qual é a soma dos quadrados dos cossenos diretores multiplicada por %d ao quadrado? (insira um número)", a, b, c, r), strconv.Itoa(r*r),
			fmt.Sprintf("Os quadrados somam 1, então multiplicados por \\(r^2=%d\\) o resultado é %d.", r*r, r*r), f)
	default:
		return w9rP(kp, fmt.Sprintf("Um vetor tem módulo %d e primeiro cosseno diretor \\(%d/%d\\). Qual é a sua primeira componente? (insira um número)", r, a, r), strconv.Itoa(a),
			fmt.Sprintf("A primeira componente é \\(%d\\cdot(%d/%d)=%d\\).", r, a, r, a), f)
	}
}

func w9rNonlinearInequality(kp int) generator.Problem {
	r := w9rPR(2, 8)
	px, py := w9rPR(-8, 8), w9rPR(-8, 8)
	dist := px*px + py*py
	f := map[string]string{}
	w9rPI(f, "r", r)
	w9rPI(f, "px", px)
	w9rPI(f, "py", py)
	switch kp {
	case 1:
		inside := 0
		if dist <= r*r {
			inside = 1
		}
		return w9rP(kp, fmt.Sprintf("O ponto \\((%d,%d)\\) satisfaz \\(x^2+y^2\\le %d^2\\)? Insira 1 para sim e 0 para não.", px, py, r), strconv.Itoa(inside),
			fmt.Sprintf("A distância ao quadrado é \\(%d\\), comparada com \\(r^2=%d\\). A resposta é %d.", dist, r*r, inside), f)
	case 2:
		strict := 0
		if dist < r*r {
			strict = 1
		}
		return w9rP(kp, fmt.Sprintf("O ponto \\((%d,%d)\\) satisfaz a inequação estrita \\(x^2+y^2< %d^2\\)? Insira 1 para sim e 0 para não.", px, py, r), strconv.Itoa(strict),
			fmt.Sprintf("A distância ao quadrado é %d, comparada com %d; a inequação estrita é válida? %d.", dist, r*r, strict), f)
	default:
		return w9rP(kp, fmt.Sprintf("Qual é a distância ao quadrado de \\((%d,%d)\\) até a origem? (insira um número)", px, py), strconv.Itoa(dist),
			fmt.Sprintf("A distância ao quadrado é \\((%d)^2+(%d)^2=%d\\).", px, py, dist), f)
	}
}

func w9rPartialRepeated(kp int) generator.Problem {
	a := 0
	for a == 0 {
		a = w9rPR(-3, 3)
	}
	A := w9rPR(1, 5)
	if rand.Intn(2) == 0 {
		A = -A
	}
	B := w9rPR(-5, 5)
	n0 := B - A*a
	f := map[string]string{}
	w9rPI(f, "a", a)
	w9rPI(f, "A", A)
	w9rPI(f, "B", B)
	w9rPI(f, "n0", n0)
	switch kp {
	case 1:
		return w9rP(kp, fmt.Sprintf("A decomposição \\((%d x+%d)/(x-%d)^2=%d/(x-%d)+C/(x-%d)^2\\) tem qual valor de \\(C\\)? (insira um número)", A, n0, a, A, a, a), strconv.Itoa(B),
			fmt.Sprintf("O numerador é \\(%d(x-%d)+C\\). Igualando a constante, obtém-se \\(%d=%d(-%d)+C\\), então \\(C=%d\\).", A, a, n0, A, a, B), f)
	case 2:
		return w9rP(kp, fmt.Sprintf("A decomposição \\((A x+%d)/(x-%d)^2=A/(x-%d)+%d/(x-%d)^2\\) tem qual valor de \\(A\\)? (digite um número)", n0, a, a, B, a), strconv.Itoa(A),
			fmt.Sprintf("Igualando a constante, obtemos \\(%d=A(-%d)+%d\\), então \\(A=%d\\).", n0, a, B, A), f)
	default:
		val := A + n0
		return w9rP(kp, fmt.Sprintf("Para o numerador \\(A x+%d\\) na decomposição com \\(A=%d\\), qual é o seu valor em \\(x=1\\)? (digite um número)", n0, A), strconv.Itoa(val),
			fmt.Sprintf("Em \\(x=1\\), o numerador é \\(%d+%d=%d\\).", A, n0, val), f)
	}
}

func w9rPartialQuadratic(kp int) generator.Problem {
	p := w9rPNZ(-3, 3)
	q := w9rPR(1, 8)
	n1 := w9rPR(-5, 5)
	n0 := w9rPR(-5, 5)
	f := map[string]string{}
	for key, v := range map[string]int{"p": p, "q": q, "n1": n1, "n0": n0} {
		w9rPI(f, key, v)
	}
	switch kp {
	case 1:
		return w9rP(kp, fmt.Sprintf("Para o numerador \\(%d x+%d\\) sobre o quadrático irredutível \\(x^2+%d x+%d\\), qual é o valor do numerador em \\(x=1\\)? (digite um número)", n1, n0, p, q), strconv.Itoa(n1+n0),
			fmt.Sprintf("Em \\(x=1\\), o numerador é \\(%d+%d=%d\\).", n1, n0, n1+n0), f)
	case 2:
		return w9rP(kp, fmt.Sprintf("Para o numerador \\(%d x+%d\\) sobre \\(x^2+%d x+%d\\), qual é o valor do numerador em \\(x=0\\)? (digite um número)", n1, n0, p, q), strconv.Itoa(n0),
			fmt.Sprintf("Em \\(x=0\\), o numerador é %d.", n0), f)
	default:
		return w9rP(kp, fmt.Sprintf("Para o quadrático irredutível \\(x^2+%d x+%d\\), qual é o seu discriminante? (digite um número)", p, q), strconv.Itoa(p*p-4*q),
			fmt.Sprintf("O discriminante é \\(%d^2-4\\cdot%d=%d\\).", p, q, p*p-4*q), f)
	}
}

func w9rMultinomial(kp int) generator.Problem {
	n := w9rPR(2, 6)
	a := w9rPR(0, n)
	b := w9rPR(0, n-a)
	c := n - a - b
	coef := 1
	for i := 2; i <= n; i++ {
		coef *= i
	}
	den := 1
	for i := 2; i <= a; i++ {
		den *= i
	}
	for i := 2; i <= b; i++ {
		den *= i
	}
	for i := 2; i <= c; i++ {
		den *= i
	}
	coef /= den
	f := map[string]string{}
	for key, v := range map[string]int{"n": n, "a": a, "b": b, "c": c} {
		w9rPI(f, key, v)
	}
	switch kp {
	case 1:
		return w9rP(kp, fmt.Sprintf("Qual é o coeficiente de \\(x^{%d}y^{%d}z^{%d}\\) em \\((x+y+z)^{%d}\\)? (digite um número)", a, b, c, n), strconv.Itoa(coef),
			fmt.Sprintf("O coeficiente é \\(%d!/(%d!%d!%d!)=%d\\).", n, a, b, c, coef), f)
	case 2:
		return w9rP(kp, fmt.Sprintf("Quantos termos tem a expansão de \\((x+y+z)^{%d}\\)? (digite um número)", n), strconv.Itoa(w9rChoose(n+2, 2)),
			fmt.Sprintf("O número de monômios de grau %d em três variáveis é \\(\\binom{%d}{2}=%d\\).", n, n+2, w9rChoose(n+2, 2)), f)
	default:
		return w9rP(kp, fmt.Sprintf("Quanto é \\((1+1+1)^{%d}\\)? (digite um número)", n), strconv.Itoa(w9rPow3(n)),
			fmt.Sprintf("A soma de todos os coeficientes é \\(3^{%d}=%d\\).", n, w9rPow3(n)), f)
	}
}

func w9rPow3(n int) int {
	r := 1
	for i := 0; i < n; i++ {
		r *= 3
	}
	return r
}
