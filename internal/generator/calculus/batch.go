package calculus

// The 2026-10-18 calculus batch: ten concepts that take the domain from 165 to
// the target of 175.
//
// The survey found the domain already dense: limits, every derivative and
// integral technique, sequences and series, multivariable and vector calculus.
// Several obvious additions were already taught and were not repeated: Taylor's
// theorem with remainder and the Weierstrass M-test in the series lessons,
// numerical-integration error bounds, the Hessian in the partial-derivatives
// lesson, hyperbolic integrals in the integration tables, and surface area of
// graphs and revolutions. The batch fills ten genuine gaps instead: hyperbolic
// derivatives, the second parametric derivative, finite differences, polar arc
// length, torsion, the Frenet frame, second-order multivariable Taylor,
// hydrostatic force, Pappus's centroid theorem, and moment of inertia.
//
// The wiring is deliberately scoped. Section 5.1 measured the sink-targeting
// policy and rejected it for calculus: the sink set is most of the domain, so
// calc1 and calc2 would stop being stages. The three courses therefore gain
// only the new concepts that belong to their stage, and the existing curated
// reach is left intact.
//
// Seven concepts are numeric, one is an expression, one is a symbolic multiple
// of pi, and one is a tuple. Every generator publishes the facts its answer
// follows from, so the tests recompute the answer from those facts.

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerBatch(reg *generator.Registry) {
	reg.Register("calc.deriv.hyperbolic", &hyperbolicDerivGen{})
	reg.Register("calc.deriv.parametric_second", &parametricSecondGen{})
	reg.Register("calc.deriv.finite_difference", &finiteDifferenceGen{})
	reg.Register("calc.polar.arc_length", &polarArcLengthGen{})
	reg.Register("calc.vec.torsion", &torsionGen{})
	reg.Register("calc.vec.frenet", &frenetGen{})
	reg.Register("calc.multi.taylor2", &taylor2Gen{})
	reg.Register("calc.integral.hydrostatic", &hydrostaticGen{})
	reg.Register("calc.integral.pappus", &pappusGen{})
	reg.Register("calc.integral.moment_inertia", &momentInertiaGen{})
}

// ---------------------------------------------------------------------------
// 1. Derivatives of hyperbolic functions (expression)
// ---------------------------------------------------------------------------

type hyperbolicDerivGen struct{}

func (g *hyperbolicDerivGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := calcKP(ctx)
	var question, answer, rule, reason string
	facts := map[string]string{}
	switch kp {
	case 1:
		// Basic hyperbolic rules with a frequency multiplier. The multiplier is
		// silent when it is one, so the original sinh(x) questions remain.
		a := randRange(ctx.Difficulty, 1, 12)
		switch rand.Intn(3) {
		case 0:
			rule = "sinh"
			question = fmt.Sprintf("Derive f(x) = senh(%s) em relação a x. (insira uma expressão)", hypArg(a))
			answer = hypScaled(a, "cosh")
			if a == 1 {
				reason = "A derivada de senh é cosh: d/dx senh(x) = cosh(x)."
			} else {
				reason = fmt.Sprintf("A derivada de senh é cosh, e a regra da cadeia multiplica pela derivada interna %d quando o argumento é %dx.", a, a)
			}
		case 1:
			rule = "cosh"
			question = fmt.Sprintf("Derive f(x) = cosh(%s) em relação a x. (insira uma expressão)", hypArg(a))
			answer = hypScaled(a, "sinh")
			if a == 1 {
				reason = "A derivada de cosh é senh, sem mudança de sinal: d/dx cosh(x) = senh(x)."
			} else {
				reason = fmt.Sprintf("A derivada de cosh é senh, sem mudança de sinal, e a regra da cadeia multiplica por %d quando o argumento é %dx.", a, a)
			}
		default:
			rule = "tanh"
			question = fmt.Sprintf("Derive f(x) = tgh(%s) em relação a x. (insira uma expressão)", hypArg(a))
			answer = hypTanh(a)
			reason = fmt.Sprintf("d/dx tgh(u) = sech^2(u) u', então tgh(%s) se deriva como %s.", hypArg(a), answer)
		}
		facts["a"] = strconv.Itoa(a)
	case 2:
		// Chain rule with a power inner function.
		n := randRange(ctx.Difficulty, 2, 8)
		if rand.Intn(2) == 0 {
			rule = "sinh_chain"
			question = fmt.Sprintf("Derive f(x) = senh(x^%d) em relação a x. (insira uma expressão)", n)
			answer = hypChain(n, "cosh")
			reason = fmt.Sprintf("A regra da cadeia dá cosh(x^%d) vezes a derivada %d x^%d da função interna.", n, n, n-1)
		} else {
			rule = "cosh_chain"
			question = fmt.Sprintf("Derive f(x) = cosh(x^%d) em relação a x. (insira uma expressão)", n)
			answer = hypChain(n, "sinh")
			reason = fmt.Sprintf("A regra da cadeia dá senh(x^%d) vezes a derivada %d x^%d da função interna.", n, n, n-1)
		}
		facts["n"] = strconv.Itoa(n)
	default:
		// The reciprocal argument keeps the answer a genuine fraction.
		a := randRange(ctx.Difficulty, 2, 16)
		rule = "tanh_chain"
		question = fmt.Sprintf("Derive f(x) = tgh(x/%d) em relação a x. (insira uma expressão)", a)
		answer = fmt.Sprintf("(1/%d)/cosh(x/%d)^2", a, a)
		reason = fmt.Sprintf("A derivada é sech^2(x/%d) vezes a derivada interna 1/%d, resultando em (1/%d)/cosh(x/%d)^2.", a, a, a, a)
		facts["a"] = strconv.Itoa(a)
	}
	facts["rule"] = rule
	facts["answer"] = answer
	return generator.Problem{
		Question:    question,
		Answer:      answer,
		Explanation: reason,
		Facts:       facts,
		KPOrdinal:   kp,
	}
}

// hypArg renders the argument of a hyperbolic function: a multiplier of one is
// silent, so sinh(1x) never appears.
func hypArg(a int) string {
	if a == 1 {
		return "x"
	}
	return fmt.Sprintf("%dx", a)
}

// hypScaled renders the derivative of fn(a x), which is a times the companion
// hyperbolic function evaluated at a x.
func hypScaled(a int, fn string) string {
	if a == 1 {
		return fmt.Sprintf("%s(x)", fn)
	}
	return fmt.Sprintf("%d*%s(%d*x)", a, fn, a)
}

// hypTanh renders the derivative of tanh(a x).
func hypTanh(a int) string {
	if a == 1 {
		return "1/cosh(x)^2"
	}
	return fmt.Sprintf("%d/cosh(%d*x)^2", a, a)
}

// hypChain renders the derivative of fn(x^n), where fn is the companion
// hyperbolic function: n x^(n-1) fn(x^n).
func hypChain(n int, fn string) string {
	power := "x"
	if n-1 > 1 {
		power = fmt.Sprintf("x^%d", n-1)
	}
	return fmt.Sprintf("%d*%s*%s(x^%d)", n, power, fn, n)
}

// ---------------------------------------------------------------------------
// 2. The second derivative of a parametric curve (numeric)
// ---------------------------------------------------------------------------

type parametricSecondGen struct{}

func (g *parametricSecondGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type claim struct {
		question string
		answer   string
		xp, yp   int
		xpp, ypp int
		reason   string
	}
	claims := []claim{
		{
			question: "Em um ponto de uma curva paramétrica, x' = 1, y' = 2, x'' = 0 e y'' = 2. Qual é d^2y/dx^2 = (x'y'' - y'x'')/(x')^3? (insira um número)",
			answer:   "2", xp: 1, yp: 2, xpp: 0, ypp: 2,
			reason: "O numerador é 1*2 - 2*0 = 2, e o denominador é 1, então a segunda derivada é 2.",
		},
		{
			question: "Em um ponto de uma curva paramétrica, x' = 2, y' = 3, x'' = 2 e y'' = 6. Qual é d^2y/dx^2 = (x'y'' - y'x'')/(x')^3? (insira um decimal)",
			answer:   "0.75", xp: 2, yp: 3, xpp: 2, ypp: 6,
			reason: "O numerador é 2*6 - 3*2 = 6, e o denominador é 8, então a segunda derivada é 0,75.",
		},
		{
			question: "Em um ponto de uma curva paramétrica, x' = -1, y' = 0, x'' = 0 e y'' = -1. Qual é d^2y/dx^2 = (x'y'' - y'x'')/(x')^3? (insira um número)",
			answer:   "-1", xp: -1, yp: 0, xpp: 0, ypp: -1,
			reason: "O numerador é (-1)(-1) - 0 = 1, e o denominador é -1, então a segunda derivada é -1.",
		},
		{
			question: "Em um ponto de uma curva paramétrica, x' = 1, y' = 12, x'' = 0 e y'' = 12. Qual é d^2y/dx^2 = (x'y'' - y'x'')/(x')^3? (insira um número)",
			answer:   "12", xp: 1, yp: 12, xpp: 0, ypp: 12,
			reason: "O numerador é 12 e o denominador é 1, então a segunda derivada é 12.",
		},
		{
			question: "Em um ponto de uma curva paramétrica, x' = 1, y' = 2, x'' = 1 e y'' = 4. Qual é d^2y/dx^2 = (x'y'' - y'x'')/(x')^3? (insira um número)",
			answer:   "2", xp: 1, yp: 2, xpp: 1, ypp: 4,
			reason: "O numerador é 1*4 - 2*1 = 2, e o denominador é 1, então a segunda derivada é 2.",
		},
		{
			question: "Em um ponto de uma curva paramétrica, x' = 4, y' = 1, x'' = 2 e y'' = 0. Qual é d^2y/dx^2 = (x'y'' - y'x'')/(x')^3? (insira um decimal)",
			answer:   "-0.03125", xp: 4, yp: 1, xpp: 2, ypp: 0,
			reason: "O numerador é 0 - 2 = -2, e o denominador é 64, então a segunda derivada é -0,03125.",
		},
		{
			question: "Em um ponto de uma curva paramétrica, x' = 1, y' = 1, x'' = 0 e y'' = 3. Qual é d^2y/dx^2 = (x'y'' - y'x'')/(x')^3? (insira um número)",
			answer:   "3", xp: 1, yp: 1, xpp: 0, ypp: 3,
			reason: "O numerador é 1*3 - 1*0 = 3, e o denominador é 1, então a segunda derivada é 3.",
		},
		{
			question: "Em um ponto de uma curva paramétrica, x' = 1, y' = 2, x'' = 0 e y'' = 5. Qual é d^2y/dx^2 = (x'y'' - y'x'')/(x')^3? (insira um número)",
			answer:   "5", xp: 1, yp: 2, xpp: 0, ypp: 5,
			reason: "O numerador é 1*5 - 2*0 = 5, e o denominador é 1, então a segunda derivada é 5.",
		},
		{
			question: "Em um ponto de uma curva paramétrica, x' = 1, y' = 1, x'' = 0 e y'' = 7. Qual é d^2y/dx^2 = (x'y'' - y'x'')/(x')^3? (insira um número)",
			answer:   "7", xp: 1, yp: 1, xpp: 0, ypp: 7,
			reason: "O numerador é 1*7 - 1*0 = 7, e o denominador é 1, então a segunda derivada é 7.",
		},
		{
			question: "Em um ponto de uma curva paramétrica, x' = 1, y' = 3, x'' = 0 e y'' = 1. Qual é d^2y/dx^2 = (x'y'' - y'x'')/(x')^3? (insira um número)",
			answer:   "1", xp: 1, yp: 3, xpp: 0, ypp: 1,
			reason: "O numerador é 1*1 - 3*0 = 1, e o denominador é 1, então a segunda derivada é 1.",
		},
		{
			question: "Em um ponto de uma curva paramétrica, x' = 1, y' = 3, x'' = 1 e y'' = 9. Qual é d^2y/dx^2 = (x'y'' - y'x'')/(x')^3? (insira um número)",
			answer:   "6", xp: 1, yp: 3, xpp: 1, ypp: 9,
			reason: "O numerador é 1*9 - 3*1 = 6, e o denominador é 1, então a segunda derivada é 6.",
		},
		{
			question: "Em um ponto de uma curva paramétrica, x' = 1, y' = 2, x'' = 2 e y'' = 8. Qual é d^2y/dx^2 = (x'y'' - y'x'')/(x')^3? (insira um número)",
			answer:   "4", xp: 1, yp: 2, xpp: 2, ypp: 8,
			reason: "O numerador é 1*8 - 2*2 = 4, e o denominador é 1, então a segunda derivada é 4.",
		},
	}
	c := claims[rand.Intn(len(claims))]
	question := strings.ReplaceAll(c.question, "d^2y/dx^2 = (x'y'' - y'x'')/(x')^3", "\\(\\frac{d^2y}{dx^2} = \\frac{x'y'' - y'x''}{(x')^3}\\)")
	return generator.Problem{
		Question:    question,
		Answer:      c.answer,
		Explanation: c.reason,
		Facts: map[string]string{
			"xp": strconv.Itoa(c.xp), "yp": strconv.Itoa(c.yp),
			"xpp": strconv.Itoa(c.xpp), "ypp": strconv.Itoa(c.ypp), "answer": c.answer,
		},
	}
}

// ---------------------------------------------------------------------------
// 3. Finite differences (numeric)
// ---------------------------------------------------------------------------

type finiteDifferenceGen struct{}

// formatBatchValue keeps computed answers readable: floating point arithmetic
// can leave 6.100000000000001 where the learner should see 6.1.
func formatBatchValue(v float64) string {
	return strconv.FormatFloat(math.Round(v*1e9)/1e9, 'g', -1, 64)
}

func (g *finiteDifferenceGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	methods := []string{"forward", "backward", "central"}
	method := methods[rand.Intn(len(methods))]
	function := "square"
	functionLabel := "x^2"
	if rand.Intn(2) == 1 {
		function = "cube"
		functionLabel = "x^3"
	}
	x := float64(1 + rand.Intn(5))
	steps := []float64{0.1, 0.2, 0.25, 0.5}
	h := steps[rand.Intn(len(steps))]
	f := func(v float64) float64 {
		if function == "cube" {
			return v * v * v
		}
		return v * v
	}
	var value float64
	var formula string
	var reason string
	switch method {
	case "forward":
		formula = "(f(x+h) - f(x))/h"
		value = (f(x+h) - f(x)) / h
		reason = fmt.Sprintf("f(%s) = %s e f(%s) = %s, então (%s - %s)/%s = %s.",
			formatBatchValue(x+h), formatBatchValue(f(x+h)), formatBatchValue(x), formatBatchValue(f(x)),
			formatBatchValue(f(x+h)), formatBatchValue(f(x)), formatBatchValue(h), formatBatchValue(value))
	case "backward":
		formula = "(f(x) - f(x-h))/h"
		value = (f(x) - f(x-h)) / h
		reason = fmt.Sprintf("f(%s) = %s e f(%s) = %s, então (%s - %s)/%s = %s.",
			formatBatchValue(x), formatBatchValue(f(x)), formatBatchValue(x-h), formatBatchValue(f(x-h)),
			formatBatchValue(f(x)), formatBatchValue(f(x-h)), formatBatchValue(h), formatBatchValue(value))
	default:
		method = "central"
		formula = "(f(x+h) - f(x-h))/(2h)"
		value = (f(x+h) - f(x-h)) / (2 * h)
		reason = fmt.Sprintf("f(%s) = %s e f(%s) = %s, então (%s - %s)/%s = %s.",
			formatBatchValue(x+h), formatBatchValue(f(x+h)), formatBatchValue(x-h), formatBatchValue(f(x-h)),
			formatBatchValue(f(x+h)), formatBatchValue(f(x-h)), formatBatchValue(2*h), formatBatchValue(value))
	}
	answer := formatBatchValue(value)
	return generator.Problem{
		Question: fmt.Sprintf("Use a diferença %s %s para f(x) = %s em x = %s com h = %s. Qual é a estimativa? (insira um decimal)",
			method, formula, functionLabel, formatBatchValue(x), formatBatchValue(h)),
		Answer:      answer,
		Explanation: reason,
		Facts: map[string]string{
			"method": method, "function": function,
			"x": formatBatchValue(x), "h": formatBatchValue(h), "answer": answer,
		},
	}
}

// ---------------------------------------------------------------------------
// 4. Arc length in polar coordinates (numeric)
// ---------------------------------------------------------------------------

type polarArcLengthGen struct{}

func (g *polarArcLengthGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// One draw in four is a cardioid, whose length does not depend on its size
	// once the curve is written r = 1 + cos(theta). The rest vary the radius of
	// the secant spiral, which keeps the length equal to its coefficient.
	if rand.Intn(4) == 0 {
		b0 := "pi"
		answer := "4"
		reason := "O integrando simplifica para 2*cos(theta/2), cuja integral de 0 a pi é 4."
		if rand.Intn(2) == 1 {
			b0 = "2*pi"
			answer = "8"
			reason = "A cardióide completa tem comprimento de arco 8: o dobro do comprimento da meia cardióide 4."
		}
		return generator.Problem{
			Question:    fmt.Sprintf("A cardióide r = 1 + cos(theta) é traçada de theta = 0 a theta = %s. Qual é o seu comprimento de arco L = integral de sqrt(r^2 + (dr/dtheta)^2) dtheta? (insira um número)", b0),
			Answer:      answer,
			Explanation: reason,
			Facts: map[string]string{
				"kind": "cardioid", "a": "1", "b0": b0, "answer": answer,
			},
		}
	}
	a := 1 + rand.Intn(12)
	answer := strconv.Itoa(a)
	return generator.Problem{
		Question:    fmt.Sprintf("A curva polar r = %d*sec(theta) é traçada de theta = 0 a theta = pi/4. Qual é o seu comprimento de arco L = integral de sqrt(r^2 + (dr/dtheta)^2) dtheta? (insira um número)", a),
		Answer:      answer,
		Explanation: fmt.Sprintf("O integrando é %d*sec^2(theta), então L = %d tan(theta) de 0 a pi/4 = %d.", a, a, a),
		Facts: map[string]string{
			"kind": "sec", "a": strconv.Itoa(a), "b0": "pi/4", "answer": answer,
		},
	}
}

// ---------------------------------------------------------------------------
// 5. Torsion of a space curve (numeric)
// ---------------------------------------------------------------------------

type torsionGen struct{}

func (g *torsionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// r' and r'' span the osculating plane and r''' is normal to it, so the
	// triple product is easy to state and the torsion is the integer multiplier
	// on r''' divided by a*b.
	a := 1 + rand.Intn(4)
	b := 1 + rand.Intn(4)
	m := rand.Intn(4)
	rp := [3]int{a, 0, 0}
	rpp := [3]int{0, b, 0}
	rppp := [3]int{0, 0, m * a * b}
	answer := strconv.Itoa(m)
	return generator.Problem{
		Question: fmt.Sprintf("Uma curva espacial regular tem r' = %s, r'' = %s e r''' = %s em um ponto. Qual é a sua torção tau = ((r' x r'') . r''')/|r' x r''|^2? (insira um número)",
			frenetString(rp), frenetString(rpp), frenetString(rppp)),
		Answer: answer,
		Explanation: fmt.Sprintf("r' x r'' = (0, 0, %d), seu comprimento ao quadrado é %d, e o produto escalar com r''' é %d, então tau = %d/%d = %s.",
			a*b, a*a*b*b, m*a*a*b*b, m*a*a*b*b, a*a*b*b, answer),
		Facts: map[string]string{
			"rp":     frenetFactsString(rp),
			"rpp":    frenetFactsString(rpp),
			"rppp":   frenetFactsString(rppp),
			"answer": answer,
		},
	}
}

// ---------------------------------------------------------------------------
// 6. The Frenet frame (tuple)
// ---------------------------------------------------------------------------

type frenetGen struct{}

func frenetCrossInt(a, b [3]int) [3]int {
	return [3]int{
		a[1]*b[2] - a[2]*b[1],
		a[2]*b[0] - a[0]*b[2],
		a[0]*b[1] - a[1]*b[0],
	}
}

func frenetNormInt(a [3]int) int {
	return int(math.Sqrt(float64(a[0]*a[0] + a[1]*a[1] + a[2]*a[2])))
}

func frenetString(v [3]int) string {
	return fmt.Sprintf("(%d, %d, %d)", v[0], v[1], v[2])
}

// frenetGen asks for the whole frame, not just the binormal: the concept is
// named for the frame, and a question that returns one of its three vectors
// tests a third of the concept.
func frenetFactsString(v [3]int) string {
	return strconv.Itoa(v[0]) + "," + strconv.Itoa(v[1]) + "," + strconv.Itoa(v[2])
}

func (g *frenetGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	axes := [][3]int{{1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0}, {0, 0, 1}, {0, 0, -1}}
	rp := axes[rand.Intn(len(axes))]
	perp := make([][3]int, 0, 4)
	for _, axis := range axes {
		if axis[0]*rp[0]+axis[1]*rp[1]+axis[2]*rp[2] == 0 {
			perp = append(perp, axis)
		}
	}
	scale := 1 + rand.Intn(3)
	base := perp[rand.Intn(len(perp))]
	rpp := [3]int{base[0] * scale, base[1] * scale, base[2] * scale}
	tangent := rp
	cross := frenetCrossInt(rp, rpp)
	norm := frenetNormInt(cross)
	binormal := [3]int{cross[0] / norm, cross[1] / norm, cross[2] / norm}
	normal := frenetCrossInt(binormal, tangent)
	answer := fmt.Sprintf("(%d,%d,%d,%d,%d,%d,%d,%d,%d)",
		tangent[0], tangent[1], tangent[2],
		normal[0], normal[1], normal[2],
		binormal[0], binormal[1], binormal[2])
	return generator.Problem{
		Question: fmt.Sprintf("Para uma curva espacial regular com r' = %s e r'' = %s em um ponto, o referencial de Frenet é (T, N, B) com T = r'/|r'|, B = (r' x r'')/|r' x r''| e N = B x T. Insira as nove componentes na ordem (Tx, Ty, Tz, Nx, Ny, Nz, Bx, By, Bz).",
			frenetString(rp), frenetString(rpp)),
		Answer: answer,
		Explanation: fmt.Sprintf("r' já é um vetor unitário, então T = %s. r' x r'' = %s tem comprimento %d, então B = %s. Então N = B x T = %s, que aponta na mesma direção que a componente de r'' perpendicular a T.",
			frenetString(tangent), frenetString(cross), norm, frenetString(binormal), frenetString(normal)),
		Facts: map[string]string{
			"rp":     frenetFactsString(rp),
			"rpp":    frenetFactsString(rpp),
			"answer": answer,
		},
	}
}

// ---------------------------------------------------------------------------
// 7. Second-order Taylor approximation (numeric)
// ---------------------------------------------------------------------------

type taylor2Gen struct{}

func (g *taylor2Gen) Generate(ctx generator.GeneratorContext) generator.Problem {
	f0 := float64(rand.Intn(6))
	fx := float64(rand.Intn(8) - 3)
	fy := float64(rand.Intn(8) - 3)
	fxx := float64(2 * (rand.Intn(3) - 1))
	fxy := float64(2 * (rand.Intn(3) - 1))
	fyy := float64(2 * (rand.Intn(3) - 1))
	steps := []float64{-0.2, -0.1, 0.1, 0.2}
	dx := steps[rand.Intn(len(steps))]
	dy := steps[rand.Intn(len(steps))]
	value := f0 + fx*dx + fy*dy + 0.5*(fxx*dx*dx+2*fxy*dx*dy+fyy*dy*dy)
	answer := formatBatchValue(value)
	linearX := fx * dx
	linearY := fy * dy
	hessianXX := fxx * dx * dx
	hessianXY := 2 * fxy * dx * dy
	hessianYY := fyy * dy * dy
	hessian := 0.5 * (hessianXX + hessianXY + hessianYY)
	return generator.Problem{
		Question: fmt.Sprintf("No ponto de expansão, f = %s, fx = %s, fy = %s, fxx = %s, fxy = %s e fyy = %s. Para dx = %s e dy = %s, qual é a aproximação de Taylor de segunda ordem f + fx dx + fy dy + (1/2)(fxx dx^2 + 2 fxy dx dy + fyy dy^2)? (insira um decimal)",
			formatBatchValue(f0), formatBatchValue(fx), formatBatchValue(fy),
			formatBatchValue(fxx), formatBatchValue(fxy), formatBatchValue(fyy),
			formatBatchValue(dx), formatBatchValue(dy)),
		Answer: answer,
		Explanation: fmt.Sprintf("A parte linear é %s + %s = %s e a parte hessiana é 0.5(%s + %s + %s) = %s, então o valor é %s.",
			formatBatchValue(linearX), formatBatchValue(linearY), formatBatchValue(linearX+linearY),
			formatBatchValue(hessianXX), formatBatchValue(hessianXY), formatBatchValue(hessianYY),
			formatBatchValue(hessian), answer),
		Facts: map[string]string{
			"f0": formatBatchValue(f0), "fx": formatBatchValue(fx), "fy": formatBatchValue(fy),
			"fxx": formatBatchValue(fxx), "fxy": formatBatchValue(fxy), "fyy": formatBatchValue(fyy),
			"dx": formatBatchValue(dx), "dy": formatBatchValue(dy), "answer": answer,
		},
	}
}

// ---------------------------------------------------------------------------
// 8. Hydrostatic force (numeric)
// ---------------------------------------------------------------------------

type hydrostaticGen struct{}

func (g *hydrostaticGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type claim struct {
		question string
		answer   string
		w, a, b  int
		reason   string
	}
	claims := []claim{
		{
			question: "Uma placa retangular vertical tem 2 metros de largura, com sua borda superior na profundidade 0 e sua borda inferior na profundidade 3. Tomando rho*g = 10, qual é a força hidrostática F = rho*g * integral de a a b de w*y dy? (insira um número)",
			answer:   "90", w: 2, a: 0, b: 3,
			reason: "A integral é 2 * (3^2 - 0^2)/2 = 9, então F = 10 * 9 = 90.",
		},
		{
			question: "Uma placa retangular vertical tem 3 metros de largura, com sua borda superior na profundidade 1 e sua borda inferior na profundidade 3. Tomando rho*g = 10, qual é a força hidrostática F = rho*g * integral de a a b de w*y dy? (insira um número)",
			answer:   "120", w: 3, a: 1, b: 3,
			reason: "A integral é 3 * (9 - 1)/2 = 12, então F = 10 * 12 = 120.",
		},
		{
			question: "Uma placa retangular vertical tem 4 metros de largura, com sua borda superior na profundidade 2 e sua borda inferior na profundidade 4. Tomando rho*g = 10, qual é a força hidrostática F = rho*g * integral de a a b de w*y dy? (insira um número)",
			answer:   "240", w: 4, a: 2, b: 4,
			reason: "A integral é 4 * (16 - 4)/2 = 24, então F = 10 * 24 = 240.",
		},
		{
			question: "Uma placa retangular vertical tem 1 metro de largura, com sua borda superior na profundidade 0 e sua borda inferior na profundidade 4. Tomando rho*g = 10, qual é a força hidrostática F = rho*g * integral de a a b de w*y dy? (insira um número)",
			answer:   "80", w: 1, a: 0, b: 4,
			reason: "A integral é 1 * (16 - 0)/2 = 8, então F = 10 * 8 = 80.",
		},
		{
			question: "Uma placa retangular vertical tem 5 metros de largura, com sua borda superior na profundidade 0 e sua borda inferior na profundidade 2. Tomando rho*g = 10, qual é a força hidrostática F = rho*g * integral de a a b de w*y dy? (insira um número)",
			answer:   "100", w: 5, a: 0, b: 2,
			reason: "A integral é 5 * (4 - 0)/2 = 10, então F = 10 * 10 = 100.",
		},
		{
			question: "Uma placa retangular vertical tem 2 metros de largura, com sua borda superior na profundidade 3 e sua borda inferior na profundidade 5. Tomando rho*g = 10, qual é a força hidrostática F = rho*g * integral de a a b de w*y dy? (insira um número)",
			answer:   "160", w: 2, a: 3, b: 5,
			reason: "A integral é 2 * (25 - 9)/2 = 16, então F = 10 * 16 = 160.",
		},
	}
	// Draw the plate instead of reciting four of them. The depth gap is even so
	// the integral w*(b^2-a^2)/2 stays an integer.
	w := 1 + rand.Intn(5)
	a := rand.Intn(3)
	b := a + 2 + 2*rand.Intn(2)
	integral := w * (b*b - a*a) / 2
	claims = append(claims,
		claim{
			question: fmt.Sprintf("Uma placa retangular vertical tem %d metros de largura, com sua borda superior na profundidade %d e sua borda inferior na profundidade %d. Tomando rho*g = 10, qual é a força hidrostática? (insira um número)", w, a, b),
			answer:   strconv.Itoa(10 * integral),
			w:        w, a: a, b: b,
			reason: fmt.Sprintf("A integral é %d * (%d^2 - %d^2)/2 = %d, então F = 10 * %d = %d.", w, b, a, integral, integral, 10*integral),
		},
	)
	c := claims[rand.Intn(len(claims))]
	return generator.Problem{
		Question:    c.question,
		Answer:      c.answer,
		Explanation: c.reason,
		Facts: map[string]string{
			"w": strconv.Itoa(c.w), "a": strconv.Itoa(c.a), "b": strconv.Itoa(c.b), "answer": c.answer,
		},
	}
}

// ---------------------------------------------------------------------------
// 9. Pappus's centroid theorem (symbolic)
// ---------------------------------------------------------------------------

type pappusGen struct{}

func (g *pappusGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type claim struct {
		question string
		answer   string
		area, d  int
		reason   string
	}
	claims := []claim{
		{
			question: "Uma região plana de área 6 tem seu centroide a 5 unidades de um eixo externo que não corta a região. O teorema do centroide de Pappus dá o volume gerado como V = 2*pi*d*A. Qual é V? (insira um múltiplo exato de pi, como 60*pi)",
			answer:   "60*pi", area: 6, d: 5,
			reason: "V = 2*pi*5*6 = 60*pi.",
		},
		{
			question: "Uma região plana de área 4 tem seu centroide a 3 unidades de um eixo externo que não corta a região. O teorema do centroide de Pappus fornece o volume gerado como V = 2*pi*d*A. Qual é V? (insira um múltiplo exato de pi, como 24*pi)",
			answer:   "24*pi", area: 4, d: 3,
			reason: "V = 2*pi*3*4 = 24*pi.",
		},
		{
			question: "Uma região plana de área 6 tem seu centroide a 2 unidades de um eixo externo que não corta a região. O teorema do centroide de Pappus fornece o volume gerado como V = 2*pi*d*A. Qual é V? (insira um múltiplo exato de pi, como 24*pi)",
			answer:   "24*pi", area: 6, d: 2,
			reason: "V = 2*pi*2*6 = 24*pi.",
		},
		{
			question: "Uma região plana de área 9 tem seu centroide a 4 unidades de um eixo externo que não corta a região. O teorema do centroide de Pappus fornece o volume gerado como V = 2*pi*d*A. Qual é V? (insira um múltiplo exato de pi, como 72*pi)",
			answer:   "72*pi", area: 9, d: 4,
			reason: "V = 2*pi*4*9 = 72*pi.",
		},
		{
			question: "Uma região plana de área 10 tem seu centroide a 1 unidade de um eixo externo que não corta a região. O teorema do centroide de Pappus fornece o volume gerado como V = 2*pi*d*A. Qual é V? (insira um múltiplo exato de pi, como 20*pi)",
			answer:   "20*pi", area: 10, d: 1,
			reason: "V = 2*pi*1*10 = 20*pi.",
		},
		{
			question: "Uma região plana de área 8 tem seu centroide a 3 unidades de um eixo externo que não corta a região. O teorema do centroide de Pappus fornece o volume gerado como V = 2*pi*d*A. Qual é V? (insira um múltiplo exato de pi, como 48*pi)",
			answer:   "48*pi", area: 8, d: 3,
			reason: "V = 2*pi*3*8 = 48*pi.",
		},
		{
			question: "Uma região plana de área 3 tem seu centroide a 1 unidade de um eixo externo que não corta a região. O teorema do centroide de Pappus fornece o volume gerado como V = 2*pi*d*A. Qual é V? (insira um múltiplo exato de pi, como 6*pi)",
			answer:   "6*pi", area: 3, d: 1,
			reason: "V = 2*pi*1*3 = 6*pi.",
		},
		{
			question: "Uma região plana de área 4 tem seu centroide a 2 unidades de um eixo externo que não corta a região. O teorema do centroide de Pappus fornece o volume gerado como V = 2*pi*d*A. Qual é V? (insira um múltiplo exato de pi, como 16*pi)",
			answer:   "16*pi", area: 4, d: 2,
			reason: "V = 2*pi*2*4 = 16*pi.",
		},
		{
			question: "Uma região plana de área 5 tem seu centroide a 3 unidades de um eixo externo que não corta a região. O teorema do centroide de Pappus fornece o volume gerado como V = 2*pi*d*A. Qual é V? (insira um múltiplo exato de pi, como 30*pi)",
			answer:   "30*pi", area: 5, d: 3,
			reason: "V = 2*pi*3*5 = 30*pi.",
		},
		{
			question: "Uma região plana de área 1 tem seu centroide a 6 unidades de um eixo externo que não corta a região. O teorema do centroide de Pappus fornece o volume gerado como V = 2*pi*d*A. Qual é V? (insira um múltiplo exato de pi, como 12*pi)",
			answer:   "12*pi", area: 1, d: 6,
			reason: "V = 2*pi*6*1 = 12*pi.",
		},
		{
			question: "Uma região plana de área 7 tem seu centroide a 3 unidades de um eixo externo que não corta a região. O teorema do centroide de Pappus fornece o volume gerado como V = 2*pi*d*A. Qual é V? (insira um múltiplo exato de pi, como 42*pi)",
			answer:   "42*pi", area: 7, d: 3,
			reason: "V = 2*pi*3*7 = 42*pi.",
		},
		{
			question: "Uma região plana de área 9 tem seu centroide a 2 unidades de um eixo externo que não corta a região. O teorema do centroide de Pappus fornece o volume gerado como V = 2*pi*d*A. Qual é V? (insira um múltiplo exato de pi, como 36*pi)",
			answer:   "36*pi", area: 9, d: 2,
			reason: "V = 2*pi*2*9 = 36*pi.",
		},
	}
	c := claims[rand.Intn(len(claims))]
	return generator.Problem{
		Question:    c.question,
		Answer:      c.answer,
		Explanation: c.reason,
		Facts: map[string]string{
			"area": strconv.Itoa(c.area), "d": strconv.Itoa(c.d), "answer": c.answer,
		},
	}
}

// ---------------------------------------------------------------------------
// 10. Moment of inertia (numeric)
// ---------------------------------------------------------------------------

type momentInertiaGen struct{}

func (g *momentInertiaGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type claim struct {
		question  string
		answer    string
		kind      string
		m, l      int
		r         int
		masses    []int
		distances []int
		reason    string
	}
	claims := []claim{
		{
			question: "Uma haste uniforme de massa 12 e comprimento 2 gira em torno de um eixo que passa pelo seu centro, perpendicular à haste. Qual é o seu momento de inércia M*L^2/12? (insira um número)",
			answer:   "4", kind: "rod_center", m: 12, l: 2,
			reason: "M*L^2/12 = 12*4/12 = 4.",
		},
		{
			question: "Uma barra uniforme de massa 12 e comprimento 1 gira em torno de um eixo que passa por uma das extremidades, perpendicular à barra. Qual é o seu momento de inércia M*L^2/3? (insira um número)",
			answer:   "4", kind: "rod_end", m: 12, l: 1,
			reason: "M*L^2/3 = 12*1/3 = 4.",
		},
		{
			question: "Uma barra uniforme de massa 3 e comprimento 2 gira em torno de um eixo que passa pelo seu centro, perpendicular à barra. Qual é o seu momento de inércia M*L^2/12? (insira um número)",
			answer:   "1", kind: "rod_center", m: 3, l: 2,
			reason: "M*L^2/12 = 3*4/12 = 1.",
		},
		{
			question: "Uma barra uniforme de massa 6 e comprimento 2 gira em torno de um eixo que passa por uma das extremidades, perpendicular à barra. Qual é o seu momento de inércia M*L^2/3? (insira um número)",
			answer:   "8", kind: "rod_end", m: 6, l: 2,
			reason: "M*L^2/3 = 6*4/3 = 8.",
		},
		{
			question: "Massas pontuais 2 e 3 estão a distâncias 1 e 2 de um eixo. Qual é o momento de inércia soma m*r^2? (insira um número)",
			answer:   "14", kind: "points", masses: []int{2, 3}, distances: []int{1, 2},
			reason: "2*1^2 + 3*2^2 = 2 + 12 = 14.",
		},
		{
			question: "Um disco uniforme de massa 4 e raio 2 gira em torno do seu eixo central. Qual é o seu momento de inércia (1/2)M*R^2? (insira um número)",
			answer:   "8", kind: "disk", m: 4, r: 2,
			reason: "(1/2)M*R^2 = 0.5*4*4 = 8.",
		},
		{
			question: "Uma barra uniforme de massa 6 e comprimento 2 gira em torno de um eixo que passa pelo seu centro, perpendicular à barra. Qual é o seu momento de inércia M*L^2/12? (insira um número)",
			answer:   "2", kind: "rod_center", m: 6, l: 2,
			reason: "M*L^2/12 = 6*4/12 = 2.",
		},
		{
			question: "Uma barra uniforme de massa 9 e comprimento 1 gira em torno de um eixo que passa por uma das extremidades, perpendicular à barra. Qual é o seu momento de inércia M*L^2/3? (insira um número)",
			answer:   "3", kind: "rod_end", m: 9, l: 1,
			reason: "M*L^2/3 = 9*1/3 = 3.",
		},
		{
			question: "Uma barra uniforme de massa 12 e comprimento 4 gira em torno de um eixo que passa pelo seu centro, perpendicular à barra. Qual é o seu momento de inércia M*L^2/12? (insira um número)",
			answer:   "16", kind: "rod_center", m: 12, l: 4,
			reason: "M*L^2/12 = 12*16/12 = 16.",
		},
		{
			question: "Uma barra uniforme de massa 15 e comprimento 2 gira em torno de um eixo que passa por uma das extremidades, perpendicular à barra. Qual é o seu momento de inércia M*L^2/3? (insira um número)",
			answer:   "20", kind: "rod_end", m: 15, l: 2,
			reason: "M*L^2/3 = 15*4/3 = 20.",
		},
		{
			question: "Um disco uniforme de massa 4 e raio 3 gira em torno do seu eixo central. Qual é o seu momento de inércia (1/2)M*R^2? (insira um número)",
			answer:   "18", kind: "disk", m: 4, r: 3,
			reason: "(1/2)M*R^2 = 0.5*4*9 = 18.",
		},
		{
			question: "Um disco uniforme de massa 6 e raio 2 gira em torno do seu eixo central. Qual é o seu momento de inércia (1/2)M*R^2? (insira um número)",
			answer:   "12", kind: "disk", m: 6, r: 2,
			reason: "(1/2)M*R^2 = 0.5*6*4 = 12.",
		},
		{
			question: "Massas pontuais 1 e 2 estão a distâncias 2 e 3 de um eixo. Qual é o momento de inércia soma m*r^2? (insira um número)",
			answer:   "22", kind: "points", masses: []int{1, 2}, distances: []int{2, 3},
			reason: "1*2^2 + 2*3^2 = 4 + 18 = 22.",
		},
		{
			question: "Massas pontuais 3 e 4 estão a distâncias 1 e 2 de um eixo. Qual é o momento de inércia soma m*r^2? (insira um número)",
			answer:   "19", kind: "points", masses: []int{3, 4}, distances: []int{1, 2},
			reason: "3*1^2 + 4*2^2 = 3 + 16 = 19.",
		},
	}
	c := claims[rand.Intn(len(claims))]
	facts := map[string]string{"kind": c.kind, "answer": c.answer}
	switch c.kind {
	case "rod_center", "rod_end":
		facts["m"] = strconv.Itoa(c.m)
		facts["l"] = strconv.Itoa(c.l)
	case "disk":
		facts["m"] = strconv.Itoa(c.m)
		facts["r"] = strconv.Itoa(c.r)
	case "points":
		masses := make([]string, len(c.masses))
		distances := make([]string, len(c.distances))
		for i := range c.masses {
			masses[i] = strconv.Itoa(c.masses[i])
			distances[i] = strconv.Itoa(c.distances[i])
		}
		facts["masses"] = strings.Join(masses, ",")
		facts["distances"] = strings.Join(distances, ",")
	}
	return generator.Problem{
		Question:    c.question,
		Answer:      c.answer,
		Explanation: c.reason,
		Facts:       facts,
	}
}
