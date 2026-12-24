package complex

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/mathutil"
)

func Register(reg *generator.Registry) {
	reg.Register("complex.basics.concept", &conceptGen{})
	reg.Register("complex.ops.add_sub", &addSubGen{})
	reg.Register("complex.ops.mult", &multGen{})
	reg.Register("complex.ops.conjugate", &conjugateGen{})
	reg.Register("complex.ops.divide", &divideGen{})
	reg.Register("complex.adv.polar", &polarGen{})
	reg.Register("complex.adv.de_moivre", &deMoivreGen{})
	reg.Register("complex.adv.roots", &rootsGen{})

	reg.Register("complex.adv.exponential", &exponentialGen{})
	reg.Register("complex.adv.inequalities", &inequalitiesGen{})
	reg.Register("complex.ops.modulus", &modulusGen{})
	reg.Register("complex.ops.argument", &argumentGen{})
	reg.Register("complex.adv.euler_identity", &eulerIdentityGen{})
	reg.Register("complex.adv.cauchy_riemann", &cauchyRiemannGen{})
	reg.Register("complex.adv.residue", &residueGen{})
	reg.Register("complex.adv.analytic", &analyticGen{})
	reg.Register("complex.series.laurent", &laurentGen{})
	reg.Register("complex.integral.contour", &contourGen{})
	reg.Register("complex.adv.harmonic", &harmonicGen{})
	reg.Register("complex.topology.riemann_sphere", &riemannSphereGen{})
	reg.Register("complex.adv.conformal", &conformalGen{})
	reg.Register("complex.integral.cauchy_goursat", &cauchyGoursatGen{})
	reg.Register("complex.series.power", &powerSeriesGen{})
	reg.Register("complex.adv.mobius", &mobiusTransformGen{})
	reg.Register("complex.adv.schwarz_lemma", &schwarzLemmaGen{})
	reg.Register("complex.adv.logarithm", &logarithmGen{})

	registerBatch(reg)
	// Concepts added by the 2026 content expansion.
	for id, kind := range complexBridgeKinds {
		reg.Register(id, &complexBridgeGen{kind: kind})
	}
	registerWave4(reg)
	registerWave19(reg)
}

func fmtComplex(r, i int) string {
	if i >= 0 {
		return fmt.Sprintf("%d+%di", r, i)
	}
	return fmt.Sprintf("%d%di", r, i)
}

type conceptGen struct{}

func (g *conceptGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	a := rand.Intn(max(1, scale*8)) + 1
	b := rand.Intn(max(1, scale*8)) + 1
	if rand.Intn(2) == 0 {
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é a parte real de \\(%s\\)?", fmtComplex(a, b)),
			Answer:      strconv.Itoa(a),
			Explanation: fmt.Sprintf("A parte real de %s é %d.", fmtComplex(a, b), a),
		}
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Qual é a parte imaginária de \\(%s\\)?", fmtComplex(a, b)),
		Answer:      strconv.Itoa(b),
		Explanation: fmt.Sprintf("A parte imaginária de %s é %d.", fmtComplex(a, b), b),
	}
}

type addSubGen struct{}

func (g *addSubGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	a := rand.Intn(max(1, scale*8)) + 1
	b := rand.Intn(max(1, scale*8)) + 1
	c := rand.Intn(max(1, scale*8)) + 1
	d := rand.Intn(max(1, scale*8)) + 1
	if rand.Intn(2) == 0 {
		r := a + c
		i := b + d
		return generator.Problem{
			Question:    fmt.Sprintf("\\((%s) + (%s) =\\) ?", fmtComplex(a, b), fmtComplex(c, d)),
			Answer:      fmtComplex(r, i),
			Explanation: fmt.Sprintf("(%s) + (%s) = (%d+%d) + (%d+%d)i = %s", fmtComplex(a, b), fmtComplex(c, d), a, c, b, d, fmtComplex(r, i)),
		}
	}
	r := a - c
	i := b - d
	return generator.Problem{
		Question:    fmt.Sprintf("\\((%s) - (%s) =\\) ?", fmtComplex(a, b), fmtComplex(c, d)),
		Answer:      fmtComplex(r, i),
		Explanation: fmt.Sprintf("(%s) - (%s) = (%d-%d) + (%d-%d)i = %s", fmtComplex(a, b), fmtComplex(c, d), a, c, b, d, fmtComplex(r, i)),
	}
}

type multGen struct{}

func (g *multGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	a := rand.Intn(max(1, scale*5)) + 1
	b := rand.Intn(max(1, scale*5)) + 1
	c := rand.Intn(max(1, scale*5)) + 1
	d := rand.Intn(max(1, scale*5)) + 1
	r := a*c - b*d
	i := a*d + b*c
	return generator.Problem{
		Question:    fmt.Sprintf("\\((%s)(%s) =\\) ?", fmtComplex(a, b), fmtComplex(c, d)),
		Answer:      fmtComplex(r, i),
		Explanation: fmt.Sprintf("(%s)(%s) = (%d)(%d) - (%d)(%d) + [(%d)(%d)+(%d)(%d)]i = %s", fmtComplex(a, b), fmtComplex(c, d), a, c, b, d, a, d, b, c, fmtComplex(r, i)),
	}
}

type conjugateGen struct{}

func (g *conjugateGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	a := rand.Intn(max(1, scale*8)) + 1
	b := rand.Intn(max(1, scale*8)) + 1
	return generator.Problem{
		Question:    fmt.Sprintf("Qual é o conjugado de \\(%s\\)?", fmtComplex(a, b)),
		Answer:      fmtComplex(a, -b),
		Explanation: fmt.Sprintf("O conjugado de %s é %s.", fmtComplex(a, b), fmtComplex(a, -b)),
	}
}

type divideGen struct{}

func (g *divideGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	r := rand.Intn(max(1, scale*4)) + 1
	s := rand.Intn(max(1, scale*4)) + 1
	c := rand.Intn(max(1, scale*3)) + 1
	d := rand.Intn(max(1, scale*3)) + 1
	numR := r*c - s*d
	numI := r*d + s*c
	return generator.Problem{
		Question:    fmt.Sprintf("\\((%s) / (%s) =\\) ?", fmtComplex(numR, numI), fmtComplex(c, d)),
		Answer:      fmtComplex(r, s),
		Explanation: fmt.Sprintf("(%s) / (%s) = %s", fmtComplex(numR, numI), fmtComplex(c, d), fmtComplex(r, s)),
	}
}

type polarGen struct{}

func (g *polarGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	type angle struct {
		deg     int
		cosReal int
		sinImag int
	}
	angles := []angle{
		{0, 1, 0},
		{90, 0, 1},
		{180, -1, 0},
		{270, 0, -1},
	}
	a := angles[rand.Intn(len(angles))]
	r := rand.Intn(max(1, scale*4)) + 2
	realPart := r * a.cosReal
	imagPart := r * a.sinImag

	if rand.Intn(2) == 0 {
		return generator.Problem{
			Question:    fmt.Sprintf("Converta \\(%d(\\cos %d^{\\circ} + i\\sin %d^{\\circ})\\) para a forma retangular.", r, a.deg, a.deg),
			Answer:      fmtComplex(realPart, imagPart),
			Explanation: fmt.Sprintf("%d(cos %d° + i sin %d°) = %d(%d) + %d(%d)i = %s", r, a.deg, a.deg, r, a.cosReal, r, a.sinImag, fmtComplex(realPart, imagPart)),
		}
	}

	return generator.Problem{
		Question:    fmt.Sprintf("Converta \\(%s\\) para a forma polar.", fmtComplex(realPart, imagPart)),
		Answer:      fmt.Sprintf("%d(cos %d° + i sin %d°)", r, a.deg, a.deg),
		Explanation: fmt.Sprintf("r = √(a²+b²) = √((%d)²+(%d)²) = %d. θ = %d°", realPart, imagPart, r, a.deg),
	}
}

type deMoivreGen struct{}

func (g *deMoivreGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	type stdAngle struct{ deg int }
	angles := []stdAngle{
		{30}, {45}, {60}, {90},
	}
	angle := angles[rand.Intn(len(angles))]
	r := rand.Intn(max(1, scale*4)) + 2
	n := rand.Intn(max(1, scale*2)) + 2

	newR := mathutil.IntPow(r, n)
	newDeg := (angle.deg * n) % 360

	var ans string
	switch newDeg {
	case 0:
		ans = fmtComplex(newR, 0)
	case 90:
		ans = fmtComplex(0, newR)
	case 180:
		ans = fmtComplex(-newR, 0)
	case 270:
		ans = fmtComplex(0, -newR)
	default:
		ans = fmt.Sprintf("%d(cos %d° + i sin %d°)", newR, newDeg, newDeg)
	}

	return generator.Problem{
		Question:    fmt.Sprintf("\\([%d(\\cos %d^{\\circ} + i\\sin %d^{\\circ})]^{%d} =\\) ?", r, angle.deg, angle.deg, n),
		Answer:      ans,
		Explanation: fmt.Sprintf("[%d(cos %d° + i sin %d°)]^%d = %d(cos %d×%d° + i sin %d×%d°) = %d(cos %d° + i sin %d°) = %s", r, angle.deg, angle.deg, n, r, angle.deg, n, angle.deg, n, newR, newDeg, newDeg, ans),
	}
}

type rootsGen struct{}

type exponentialGen struct{}

func (g *exponentialGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	type entry struct {
		theta    int
		realPart int
		imagPart int
	}
	angles := []entry{
		{0, 1, 0},
		{90, 0, 1},
		{180, -1, 0},
		{270, 0, -1},
		{45, 0, 1},
		{60, 0, 1},
	}
	e := angles[rand.Intn(len(angles))]
	r := rand.Intn(max(1, scale*4)) + 2
	if e.theta != 0 && e.theta != 90 && e.theta != 180 && e.theta != 270 {
		return generator.Problem{
			Question:    fmt.Sprintf("A fórmula de Euler \\(e^{i\\theta} = \\cos\\theta + i\\sin\\theta\\) vale para \\(\\theta = %d^{\\circ}\\)? (sim/não)", e.theta),
			Answer:      "sim",
			Explanation: "A fórmula de Euler e^(iθ) = cos θ + i sin θ vale para todo θ real.",
		}
	}
	realPart := r * e.realPart
	imagPart := r * e.imagPart
	if rand.Intn(2) == 0 {
		return generator.Problem{
			Question:    fmt.Sprintf("Escreva \\(%d e^{i \\cdot %d^{\\circ}}\\) na forma retangular \\((a+bi)\\).", r, e.theta),
			Answer:      fmtComplex(realPart, imagPart),
			Explanation: fmt.Sprintf("%d(cos %d° + i sin %d°) = %d(%d) + %d(%d)i = %s", r, e.theta, e.theta, r, e.realPart, r, e.imagPart, fmtComplex(realPart, imagPart)),
		}
	}
	if rand.Intn(2) == 0 {
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é o módulo de \\(%s\\)? (digite um número)", fmtComplex(realPart, imagPart)),
			Answer:      fmt.Sprintf("%d", r),
			Explanation: fmt.Sprintf("Módulo r = √(%d²+%d²) = %d.", realPart, imagPart, r),
		}
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Qual é o argumento em graus de \\(%s\\)? (digite um número)", fmtComplex(realPart, imagPart)),
		Answer:      fmt.Sprintf("%d", e.theta),
		Explanation: fmt.Sprintf("O ponto está no ângulo %d°: r = %d, θ = %d°.", e.theta, r, e.theta),
	}
}

type inequalitiesGen struct{}

func (g *inequalitiesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	type entry struct {
		a, b int
		desc string
	}
	entries := []entry{
		{3, 4, "\\(|3+4i|\\)"},
		{5, 12, "\\(|5+12i|\\)"},
		{8, 6, "\\(|8+6i|\\)"},
		{7, 24, "\\(|7+24i|\\)"},
		{9, 12, "\\(|9+12i|\\)"},
	}
	e := entries[rand.Intn(len(entries))]
	if rand.Intn(2) == 0 {
		mag := int(math.Sqrt(float64(e.a*e.a + e.b*e.b)))
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é %s?", e.desc),
			Answer:      fmt.Sprintf("%d", mag),
			Explanation: fmt.Sprintf("|%d+%di| = √(%d²+%d²) = √%d = %d", e.a, e.b, e.a, e.b, e.a*e.a+e.b*e.b, mag),
		}
	}
	r1 := rand.Intn(max(1, scale*5)) + 1
	i1 := rand.Intn(max(1, scale*5)) + 1
	r2 := rand.Intn(max(1, scale*5)) + 1
	i2 := rand.Intn(max(1, scale*5)) + 1
	// Triangle inequality: |z1+z2| ≤ |z1|+|z2|
	s := fmtComplex(r1, i1)
	t := fmtComplex(r2, i2)
	return generator.Problem{
		Question:    fmt.Sprintf("Sejam z1=%s, z2=%s. A desigualdade triangular usa menor ou igual, ou seja, |z1+z2| é menor ou igual a |z1|+|z2|? (sim/não)", s, t),
		Answer:      "sim",
		Explanation: "A desigualdade triangular |z1+z2| <= |z1|+|z2| vale para todos os números complexos.",
	}
}

func (g *rootsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	a := rand.Intn(max(1, scale*4)) + 1
	b := rand.Intn(max(1, scale*4)) + 1
	c := a*a - b*b
	d := 2 * a * b

	return generator.Problem{
		Question:    fmt.Sprintf("Encontre as raízes quadradas de \\(%s\\).", fmtComplex(c, d)),
		Answer:      fmt.Sprintf("±%s", fmtComplex(a, b)),
		Explanation: fmt.Sprintf("(%s)² = %s, então as raízes quadradas são ±%s.", fmtComplex(a, b), fmtComplex(c, d), fmtComplex(a, b)),
	}
}

type modulusGen struct{}

// modulusTriples are Pythagorean triples, so |a+bi| is an integer and the
// numeric answer stays typeable on a phone keypad.
var modulusTriples = [][3]int{
	{3, 4, 5}, {5, 12, 13}, {8, 15, 17}, {7, 24, 25},
	{9, 40, 41}, {12, 35, 37}, {20, 21, 29}, {6, 8, 10},
	{9, 12, 15}, {10, 24, 26}, {15, 20, 25}, {16, 30, 34},
	{21, 28, 35}, {12, 16, 20}, {24, 32, 40}, {14, 48, 50},
}

func modulusAbs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func (g *modulusGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	switch kp {
	case 2:
		a := rand.Intn(19) - 9
		b := rand.Intn(19) - 9
		if a == 0 && b == 0 {
			a = 3
			b = 4
		}
		z := fmtComplex(a, b)
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é \\(|%s|^2\\)? (digite um número)", z),
			Answer:      strconv.Itoa(a*a + b*b),
			Explanation: fmt.Sprintf("Multiplique pelo conjugado: z z̄ = %d² + (%d)² = %d.", a, b, a*a+b*b),
			Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "answer": strconv.Itoa(a*a + b*b)},
			KPOrdinal:   kp,
		}
	case 3:
		t := modulusTriples[rand.Intn(len(modulusTriples))]
		a, b, r := t[0], t[1], t[2]
		z1 := fmtComplex(a, b)
		var z2 string
		c, d := 0, 0
		holds := 1
		switch rand.Intn(3) {
		case 0:
			// Same direction, so the triangle inequality is an equality.
			k := 2 + rand.Intn(3)
			c, d = k*a, k*b
			z2 = fmtComplex(c, d)
		case 1:
			// A quarter turn, so the two vectors are not parallel.
			c, d = -b, a
			z2 = fmtComplex(c, d)
			holds = 0
		default:
			// Opposite direction, which is also strict.
			c, d = -a, -b
			z2 = fmtComplex(c, d)
			holds = 0
		}
		explanation := "Os dois vetores apontam na mesma direção, então |z1+z2| é igual a |z1|+|z2|."
		if holds == 0 {
			explanation = "Os dois vetores não são paralelos, então |z1+z2| é estritamente menor que |z1|+|z2|."
		}
		return generator.Problem{
			Question:    fmt.Sprintf("Sejam z1=%s e z2=%s. Vale |z1+z2| = |z1|+|z2|? Digite 1 para sim e 0 para não.", z1, z2),
			Answer:      strconv.Itoa(holds),
			Explanation: explanation,
			Facts: map[string]string{
				"a": strconv.Itoa(a), "b": strconv.Itoa(b), "r": strconv.Itoa(r),
				"c": strconv.Itoa(c), "d": strconv.Itoa(d), "answer": strconv.Itoa(holds),
			},
			KPOrdinal: kp,
		}
	}
	t := modulusTriples[rand.Intn(len(modulusTriples))]
	a, b, r := t[0], t[1], t[2]
	if rand.Intn(2) == 0 {
		a = -a
	}
	if rand.Intn(2) == 0 {
		b = -b
	}
	aa, bb := modulusAbs(a), modulusAbs(b)
	return generator.Problem{
		Question:    fmt.Sprintf("Qual é \\(|%s|\\)? (digite um número)", fmtComplex(a, b)),
		Answer:      strconv.Itoa(r),
		Explanation: fmt.Sprintf("|%s| = √(%d²+%d²) = √%d = %d", fmtComplex(a, b), aa, bb, a*a+b*b, r),
		Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "r": strconv.Itoa(r), "answer": strconv.Itoa(r)},
		KPOrdinal:   kp,
	}
}

type argumentGen struct{}

func (g *argumentGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	k := rand.Intn(max(1, int(1+ctx.Difficulty*4))) + 1

	type angleCase struct {
		zLatex      string
		deg         int
		quadrant    string
		explanation string
	}

	var cases []angleCase

	kStr := strconv.Itoa(k)
	if k == 1 {
		kStr = ""
	}
	cases = append(cases,
		angleCase{
			zLatex:      strconv.Itoa(k),
			deg:         0,
			quadrant:    "eixo real positivo",
			explanation: fmt.Sprintf("O número complexo \\(z = %d\\) está sobre o eixo real positivo. Portanto, \\(\\arg(z) = 0^\\circ\\).", k),
		},
		angleCase{
			zLatex:      kStr + "i",
			deg:         90,
			quadrant:    "eixo imaginário positivo",
			explanation: fmt.Sprintf("O número complexo \\(z = %si\\) está sobre o eixo imaginário positivo. Portanto, \\(\\arg(z) = 90^\\circ\\).", kStr),
		},
		angleCase{
			zLatex:      fmt.Sprintf("-%d", k),
			deg:         180,
			quadrant:    "eixo real negativo",
			explanation: fmt.Sprintf("O número complexo \\(z = -%d\\) está sobre o eixo real negativo. Portanto, \\(\\arg(z) = 180^\\circ\\).", k),
		},
		angleCase{
			zLatex:      "-" + kStr + "i",
			deg:         270,
			quadrant:    "eixo imaginário negativo",
			explanation: fmt.Sprintf("O número complexo \\(z = -%si\\) está sobre o eixo imaginário negativo. Portanto, \\(\\arg(z) = 270^\\circ\\).", kStr),
		},
	)

	var z45, z135, z225, z315 string
	if k == 1 {
		z45 = "1 + i"
		z135 = "-1 + i"
		z225 = "-1 - i"
		z315 = "1 - i"
	} else {
		z45 = fmt.Sprintf("%d + %di", k, k)
		z135 = fmt.Sprintf("-%d + %di", k, k)
		z225 = fmt.Sprintf("-%d - %di", k, k)
		z315 = fmt.Sprintf("%d - %di", k, k)
	}

	cases = append(cases,
		angleCase{
			zLatex:      z45,
			deg:         45,
			quadrant:    "quadrante 1",
			explanation: fmt.Sprintf("O número complexo \\(z = %s\\) está no quadrante 1 com partes real e imaginária iguais. O ângulo de referência é \\(\\arctan(1) = 45^\\circ\\), então \\(\\arg(z) = 45^\\circ\\).", z45),
		},
		angleCase{
			zLatex:      z135,
			deg:         135,
			quadrant:    "quadrante 2",
			explanation: fmt.Sprintf("O número complexo \\(z = %s\\) está no quadrante 2. O ângulo de referência é \\(\\arctan(1) = 45^\\circ\\), então \\(\\arg(z) = 180^\\circ - 45^\\circ = 135^\\circ\\).", z135),
		},
		angleCase{
			zLatex:      z225,
			deg:         225,
			quadrant:    "quadrante 3",
			explanation: fmt.Sprintf("O número complexo \\(z = %s\\) está no quadrante 3. O ângulo de referência é \\(\\arctan(1) = 45^\\circ\\), então \\(\\arg(z) = 180^\\circ + 45^\\circ = 225^\\circ\\).", z225),
		},
		angleCase{
			zLatex:      z315,
			deg:         315,
			quadrant:    "quadrante 4",
			explanation: fmt.Sprintf("O número complexo \\(z = %s\\) está no quadrante 4. O ângulo de referência é \\(\\arctan(1) = 45^\\circ\\), então \\(\\arg(z) = 360^\\circ - 45^\\circ = 315^\\circ\\).", z315),
		},
	)

	if ctx.Difficulty > 0.3 {
		var sqrt3Term, kTerm string
		if k == 1 {
			sqrt3Term = "\\sqrt{3}"
			kTerm = "1"
		} else {
			sqrt3Term = fmt.Sprintf("%d\\sqrt{3}", k)
			kTerm = strconv.Itoa(k)
		}
		var iTerm string
		if k == 1 {
			iTerm = "i"
		} else {
			iTerm = fmt.Sprintf("%di", k)
		}

		z30 := fmt.Sprintf("%s + %s", sqrt3Term, iTerm)
		z60 := fmt.Sprintf("%s + %s i", kTerm, sqrt3Term)
		z120 := fmt.Sprintf("-%s + %s i", kTerm, sqrt3Term)
		z150 := fmt.Sprintf("-%s + %s", sqrt3Term, iTerm)
		z210 := fmt.Sprintf("-%s - %s", sqrt3Term, iTerm)
		z240 := fmt.Sprintf("-%s - %s i", kTerm, sqrt3Term)
		z300 := fmt.Sprintf("%s - %s i", kTerm, sqrt3Term)
		z330 := fmt.Sprintf("%s - %s", sqrt3Term, iTerm)

		cases = append(cases,
			angleCase{
				zLatex:      z30,
				deg:         30,
				quadrant:    "quadrante 1",
				explanation: fmt.Sprintf("O número complexo \\(z = %s\\) está no quadrante 1 com razão entre parte imaginária e real \\(1/\\sqrt{3}\\). O ângulo de referência é \\(\\arctan(1/\\sqrt{3}) = 30^\\circ\\), então \\(\\arg(z) = 30^\\circ\\).", z30),
			},
			angleCase{
				zLatex:      z60,
				deg:         60,
				quadrant:    "quadrante 1",
				explanation: fmt.Sprintf("O número complexo \\(z = %s\\) está no quadrante 1 com razão entre parte imaginária e real \\(\\sqrt{3}\\). O ângulo de referência é \\(\\arctan(\\sqrt{3}) = 60^\\circ\\), então \\(\\arg(z) = 60^\\circ\\).", z60),
			},
			angleCase{
				zLatex:      z120,
				deg:         120,
				quadrant:    "quadrante 2",
				explanation: fmt.Sprintf("O número complexo \\(z = %s\\) está no quadrante 2. O ângulo de referência é \\(\\arctan(\\sqrt{3}) = 60^\\circ\\), então \\(\\arg(z) = 180^\\circ - 60^\\circ = 120^\\circ\\).", z120),
			},
			angleCase{
				zLatex:      z150,
				deg:         150,
				quadrant:    "quadrante 2",
				explanation: fmt.Sprintf("O número complexo \\(z = %s\\) está no quadrante 2. O ângulo de referência é \\(\\arctan(1/\\sqrt{3}) = 30^\\circ\\), então \\(\\arg(z) = 180^\\circ - 30^\\circ = 150^\\circ\\).", z150),
			},
			angleCase{
				zLatex:      z210,
				deg:         210,
				quadrant:    "quadrante 3",
				explanation: fmt.Sprintf("O número complexo \\(z = %s\\) está no quadrante 3. O ângulo de referência é \\(\\arctan(1/\\sqrt{3}) = 30^\\circ\\), então \\(\\arg(z) = 180^\\circ + 30^\\circ = 210^\\circ\\).", z210),
			},
			angleCase{
				zLatex:      z240,
				deg:         240,
				quadrant:    "quadrante 3",
				explanation: fmt.Sprintf("O número complexo \\(z = %s\\) está no quadrante 3. O ângulo de referência é \\(\\arctan(\\sqrt{3}) = 60^\\circ\\), então \\(\\arg(z) = 180^\\circ + 60^\\circ = 240^\\circ\\).", z240),
			},
			angleCase{
				zLatex:      z300,
				deg:         300,
				quadrant:    "quadrante 4",
				explanation: fmt.Sprintf("O número complexo \\(z = %s\\) está no quadrante 4. O ângulo de referência é \\(\\arctan(\\sqrt{3}) = 60^\\circ\\), então \\(\\arg(z) = 360^\\circ - 60^\\circ = 300^\\circ\\).", z300),
			},
			angleCase{
				zLatex:      z330,
				deg:         330,
				quadrant:    "quadrante 4",
				explanation: fmt.Sprintf("O número complexo \\(z = %s\\) está no quadrante 4. O ângulo de referência é \\(\\arctan(1/\\sqrt{3}) = 30^\\circ\\), então \\(\\arg(z) = 360^\\circ - 30^\\circ = 330^\\circ\\).", z330),
			},
		)
	}

	c := cases[rand.Intn(len(cases))]
	q := fmt.Sprintf("Qual é o argumento principal \\(\\arg(z)\\) em graus para \\(z = %s\\)? (digite um inteiro em \\([0, 360)\\))", c.zLatex)
	ans := strconv.Itoa(c.deg)

	return generator.Problem{
		Question:    q,
		Answer:      ans,
		Explanation: c.explanation,
		Facts: map[string]string{
			"z":        c.zLatex,
			"arg_deg":  strconv.Itoa(c.deg),
			"quadrant": c.quadrant,
		},
	}
}

type laurentGen struct{}

func (g *laurentGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return laurentProblem()
}

type contourGen struct{}

func (g *contourGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return contourProblem()
}

type riemannSphereGen struct{}

func (g *riemannSphereGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return riemannSphereProblem()
}

type cauchyGoursatGen struct{}

func (g *cauchyGoursatGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return cauchyGoursatProblem()
}

type powerSeriesGen struct{}

func (g *powerSeriesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return powerSeriesProblem()
}

// ----- complex logarithm -----

type logarithmGen struct{}

// logRayAngles are the ray angles a branch cut may follow, in degrees.
var logRayAngles = []int{0, 45, 90, 135, 180, 225, 270, 315}

// logarithmGen asks about the principal value, about which points a chosen cut
// removes and about the correction the product law needs. All three answers are
// integers, so the question is gradable without a symbolic parser.
func (g *logarithmGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	switch kp {
	case 1:
		n := 1 + rand.Intn(14)
		imag := 0
		z := n
		where := "no semieixo real positivo, onde o argumento principal é 0"
		if rand.Intn(2) == 0 {
			z = -n
			imag = 1
			where = "no semieixo real negativo, onde o argumento principal é pi"
		}
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é a parte imaginária do Log principal de z=%d, em unidades de pi? (digite um número)", z),
			Answer:      strconv.Itoa(imag),
			Explanation: fmt.Sprintf("Log(%d) = ln(%d) + i·(%d·pi): o ponto %d %s.", z, n, imag, z, where),
			Facts:       map[string]string{"n": strconv.Itoa(n), "z": strconv.Itoa(z), "imag_pi": strconv.Itoa(imag), "answer": strconv.Itoa(imag)},
			KPOrdinal:   kp,
		}
	case 2:
		d := w4Dirs[rand.Intn(len(w4Dirs))]
		r := 2 + rand.Intn(8)
		re, im := r*d.re, r*d.im
		ray := logRayAngles[rand.Intn(len(logRayAngles))]
		dirDeg := (d.deg + 360) % 360
		onRay := 0
		word := "não está sobre"
		if dirDeg == ray {
			onRay = 1
			word = "está sobre"
		}
		return generator.Problem{
			Question:    fmt.Sprintf("Um ramo do logaritmo é cortado ao longo da semirreta de ângulo %d graus. Essa semirreta contém o ponto %s? Digite 1 para sim e 0 para não.", ray, w4Point(re, im)),
			Answer:      strconv.Itoa(onRay),
			Explanation: fmt.Sprintf("O ponto %s está a %d graus, então ele %s a semirreta de corte a %d graus.", w4Point(re, im), dirDeg, word, ray),
			Facts:       map[string]string{"re": strconv.Itoa(re), "im": strconv.Itoa(im), "ray": strconv.Itoa(ray), "on_ray": strconv.Itoa(onRay), "answer": strconv.Itoa(onRay)},
			KPOrdinal:   kp,
		}
	default:
		d1 := w4Dirs[rand.Intn(len(w4Dirs))]
		d2 := w4Dirs[rand.Intn(len(w4Dirs))]
		r1 := 2 + rand.Intn(4)
		r2 := 2 + rand.Intn(4)
		re1, im1 := r1*d1.re, r1*d1.im
		re2, im2 := r2*d2.re, r2*d2.im
		sum := d1.deg + d2.deg
		m := 0
		switch {
		case sum > 180:
			m = 1
		case sum <= -180:
			m = -1
		}
		principal := sum - 360*m
		k := -m
		return generator.Problem{
			Question: fmt.Sprintf("Para z1=%s e z2=%s, a lei do produto Log(z1 z2) = Log z1 + Log z2 + 2 pi i k precisa de uma correção. Qual é o k? (digite um número)", w4Point(re1, im1), w4Point(re2, im2)),
			Answer:   strconv.Itoa(k),
			Explanation: fmt.Sprintf("Arg z1 + Arg z2 = %d graus, enquanto o argumento principal de z1 z2 é %d graus. "+
				"A soma é reduzida em %d vezes 360 graus, o que é %d vezes 2 pi na parte imaginária, então k=%d.",
				sum, principal, m, m, k),
			Facts:     map[string]string{"k": strconv.Itoa(k), "sum": strconv.Itoa(sum), "answer": strconv.Itoa(k)},
			KPOrdinal: kp,
		}
	}
}
