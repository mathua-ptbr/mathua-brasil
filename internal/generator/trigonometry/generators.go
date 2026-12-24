package trigonometry

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/mathutil"
)

func Register(reg *generator.Registry) {
	reg.Register("trig.basics.radians", &radiansGen{})
	reg.Register("trig.basics.unit_circle", &unitCircleGen{})
	reg.Register("trig.basics.sin_cos_def", &sinCosDefGen{})
	reg.Register("trig.basics.tan_def", &tanDefGen{})
	reg.Register("trig.basics.reciprocal", &reciprocalGen{})
	reg.Register("trig.ident.pythagorean", &pythagoreanIDGen{})
	reg.Register("trig.basics.special_angles", &specialAnglesGen{})
	reg.Register("trig.basics.reference_angle", &referenceAngleGen{})
	reg.Register("trig.graph.sin", &graphSinGen{})
	reg.Register("trig.graph.cos", &graphCosGen{})
	reg.Register("trig.graph.period", &periodGen{})
	reg.Register("trig.adv.inverse", &inverseGen{})
	reg.Register("trig.adv.law_sines", &lawSinesGen{})
	reg.Register("trig.adv.law_cosines", &lawCosinesGen{})

	reg.Register("trig.adv.arctan", &arctanGen{})
	reg.Register("trig.basics.right_triangle", &rightTriangleGen{})
	reg.Register("trig.eq.basic", &trigEqBasicGen{})
	reg.Register("trig.eq.homogeneous", &trigEqHomogeneousGen{})
	reg.Register("trig.hyperbolic.sinh_cosh", &sinhCoshGen{})
	reg.Register("trig.hyperbolic.tanh_coth", &tanhCothGen{})
	reg.Register("trig.ident.identities", &trigIdentGen{})
	reg.Register("trig.ineq.basic", &trigIneqGen{})
	reg.Register("trig.func.arcsine", &arcsineFuncGen{})
	reg.Register("trig.func.arccosine", &arccosineFuncGen{})
	reg.Register("trig.func.arctangent", &arctangentFuncGen{})
	reg.Register("trig.func.arccotangent", &arccotangentFuncGen{})

	// Concepts added by the 2026 content expansion.
	reg.Register("trig.eq.multiple_angle", &trigBridgeGen{kind: "multiple_angle"})
	reg.Register("trig.basics.elevation_depression", &trigBridgeGen{kind: "elevation"})
	reg.Register("trig.graph.sinusoidal_model", &trigBridgeGen{kind: "sinusoidal_model"})
	reg.Register("trig.adv.inverse_composition", &trigBridgeGen{kind: "inverse_composition"})
	reg.Register("trig.adv.vector_components", &trigBridgeGen{kind: "vector_components"})
	reg.Register("trig.ident.even_odd", &trigBridgeGen{kind: "even_odd"})
	reg.Register("trig.graph.frequency", &trigBridgeGen{kind: "frequency"})
	reg.Register("trig.eq.using_identities", &trigBridgeGen{kind: "using_identities"})
	reg.Register("trig.graph.harmonic_motion", &trigBridgeGen{kind: "harmonic_motion"})
	reg.Register("trig.basics.segment_area", &trigBridgeGen{kind: "segment_area"})
	registerComputed(reg)
	registerRaise(reg)
	registerFuncRatios(reg)
	registerWave8(reg)
	registerWave8Remaining(reg)
	registerWave9(reg)
}

type radiansGen struct{}

// trig.basics.radians is a multiple-choice concept, but this generator served a
// bare question whose answer was "\\(\\pi/2\\)", delimiters included, and no
// options to tap. A learner typed pi/2, which is right, and the choice grader
// compared it with the delimited string and marked it wrong (report 119). The
// options are plain text so they render in a button, and the answer is the
// option's own text so a tap resolves to it.
func (g *radiansGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return angleConversionProblem()
}

// others returns every value except one, for use as distractors.
func others(values []string, except string) []string {
	out := make([]string, 0, len(values))
	for _, v := range values {
		if v != except {
			out = append(out, v)
		}
	}
	return out
}

type unitCircleGen struct{}

// The angle is stored as its degree value rather than as a ready-made label. The label carries
// its own math delimiters because the solution schema quotes it in prose ("the angle [[label]] is
// marked on the unit circle"), but the question and explanation put the angle *inside* a math
// region, where a delimited label would nest one region in another -- `\(\sin(\(180^{\circ}\))\)`
// -- and the canonicaliser rendered that as `$\sin((180^{\circ}$))`, a broken question. Building
// the bare angle for the math and the delimited label for the schema keeps both correct.
var unitCircleAngles = []struct {
	deg  int
	sin  string
	cos  string
	easy bool
}{
	{0, "0", "1", true},
	{30, "\\(1/2\\)", "\\(\\sqrt{3}/2\\)", true},
	{45, "\\(\\sqrt{2}/2\\)", "\\(\\sqrt{2}/2\\)", true},
	{60, "\\(\\sqrt{3}/2\\)", "\\(1/2\\)", true},
	{90, "1", "0", true},
	{180, "0", "-1", true},
	{270, "-1", "0", true},
	{360, "0", "1", true},
	{120, "\\(\\sqrt{3}/2\\)", "\\(-1/2\\)", false},
	{135, "\\(\\sqrt{2}/2\\)", "\\(-\\sqrt{2}/2\\)", false},
	{150, "\\(1/2\\)", "\\(-\\sqrt{3}/2\\)", false},
	{210, "\\(-1/2\\)", "\\(-\\sqrt{3}/2\\)", false},
	{225, "\\(-\\sqrt{2}/2\\)", "\\(-\\sqrt{2}/2\\)", false},
	{240, "\\(-\\sqrt{3}/2\\)", "\\(-1/2\\)", false},
	{300, "\\(-\\sqrt{3}/2\\)", "\\(1/2\\)", false},
	{315, "\\(-\\sqrt{2}/2\\)", "\\(\\sqrt{2}/2\\)", false},
	{330, "\\(-1/2\\)", "\\(\\sqrt{3}/2\\)", false},
}

// bare strips a value's own math delimiters so it can be embedded inside another math region.
// Some unit-circle values are written delimited ("\(\sqrt{2}/2\)") and some bare ("-1"); the
// question and explanation put the value inside `\(...\)`, where a delimited one would nest.
func bare(v string) string {
	return strings.TrimSuffix(strings.TrimPrefix(v, "\\("), "\\)")
}

func (g *unitCircleGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return unitCircleFactsProblem()
}

// unitCirclePlainValues are the answers a unit-circle question can have, written
// the way a learner reads them. They are option labels, so they carry no math
// delimiters: the option row renders plain text.
var unitCirclePlainValues = []string{
	"-1", "-√3/2", "-√2/2", "-1/2", "0", "1/2", "√2/2", "√3/2", "1",
}

// plainUnitValue turns a table value into its plain label. The table writes
// radicals as LaTeX because the question embeds them inside a math region.
func plainUnitValue(v string) string {
	v = bare(v)
	v = strings.ReplaceAll(v, "\\sqrt{2}", "√2")
	v = strings.ReplaceAll(v, "\\sqrt{3}", "√3")
	return v
}

// unitCircleDistractors returns three other values from the same family, so the
// choice tests which coordinate the angle gives rather than which symbol looks
// familiar.
func unitCircleDistractors(want string) []string {
	pool := make([]string, 0, len(unitCirclePlainValues))
	for _, v := range unitCirclePlainValues {
		if v != want {
			pool = append(pool, v)
		}
	}
	rand.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	return pool[:3]
}

// unitCircleProblem serves the value as options because a radical and a fraction
// slash have no key on a phone keypad: report 28 was a learner who could not
// enter the answer at all. The answer text is the plain value the learner reads.
// Facts["val"] keeps its math delimiters because the solution schema quotes it
// inside prose ("its vertical coordinate is [[val]]").
func unitCircleProblem(angle, question, value, fn, label string) generator.Problem {
	plain := plainUnitValue(value)
	p := generator.MultipleChoice(question, plain, unitCircleDistractors(plain)...)
	p.Explanation = fmt.Sprintf("No círculo trigonométrico, \\(%s(%s) = %s\\).", fn, angle, bare(value))
	p.Facts = map[string]string{"label": label, "val": value, "fn": fn}
	return p
}

type sinCosDefGen struct{}

type triple struct{ opp, adj, hyp int }

var pythagoreanTriples = []triple{
	{3, 4, 5},
	{5, 12, 13},
	{8, 15, 17},
	{7, 24, 25},
	{9, 40, 41},
	{20, 21, 29},
	{12, 35, 37},
	{28, 45, 53},
	{11, 60, 61},
	{13, 84, 85},
	{16, 63, 65},
	{33, 56, 65},
	{36, 77, 85},
	{39, 80, 89},
}

func (g *sinCosDefGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	maxTriples := 3 + int(ctx.Difficulty*float64(len(pythagoreanTriples)-3))
	if maxTriples > len(pythagoreanTriples) {
		maxTriples = len(pythagoreanTriples)
	}
	t := pythagoreanTriples[rand.Intn(maxTriples)]
	k := 1 + rand.Intn(1+int(ctx.Difficulty*4))
	if rand.Intn(2) == 0 {
		opp := t.opp * k
		hyp := t.hyp * k
		gcdVal := mathutil.GCD(opp, hyp)
		num := opp / gcdVal
		den := hyp / gcdVal
		return generator.Problem{
			Question:    fmt.Sprintf("Em um triângulo retângulo, o cateto oposto ao ângulo agudo \\(\\theta\\) mede %d unidades e a hipotenusa mede %d unidades. Qual é \\(\\sin(\\theta)\\)?", opp, hyp),
			Answer:      fmt.Sprintf("%d/%d", num, den),
			Explanation: fmt.Sprintf("O seno de um ângulo é definido como a razão entre o cateto oposto e a hipotenusa: \\(\\sin(\\theta) = \\frac{\\text{oposto}}{\\text{hipotenusa}}\\). Substitua os comprimentos dos lados dados %d e %d: \\(\\sin(\\theta) = \\frac{%d}{%d}\\). Simplificando a fração dividindo numerador e denominador pelo máximo divisor comum, obtém-se %d/%d.", opp, hyp, opp, hyp, num, den),
			Facts:       map[string]string{"opp": strconv.Itoa(opp), "hyp": strconv.Itoa(hyp), "num": strconv.Itoa(num), "den": strconv.Itoa(den)},
		}
	}
	adj := t.adj * k
	hyp := t.hyp * k
	gcdVal := mathutil.GCD(adj, hyp)
	num := adj / gcdVal
	den := hyp / gcdVal
	return generator.Problem{
		Question:    fmt.Sprintf("Em um triângulo retângulo, o cateto adjacente ao ângulo agudo \\(\\theta\\) mede %d unidades e a hipotenusa mede %d unidades. Qual é \\(\\cos(\\theta)\\)?", adj, hyp),
		Answer:      fmt.Sprintf("%d/%d", num, den),
		Explanation: fmt.Sprintf("O cosseno de um ângulo é definido como a razão entre o cateto adjacente e a hipotenusa: \\(\\cos(\\theta) = \\frac{\\text{adjacente}}{\\text{hipotenusa}}\\). Substitua os comprimentos dos lados dados %d e %d: \\(\\cos(\\theta) = \\frac{%d}{%d}\\). Simplificando a fração dividindo numerador e denominador pelo máximo divisor comum, obtém-se %d/%d.", adj, hyp, adj, hyp, num, den),
		Facts:       map[string]string{"adj": strconv.Itoa(adj), "hyp": strconv.Itoa(hyp), "num": strconv.Itoa(num), "den": strconv.Itoa(den)},
	}
}

type tanDefGen struct{}

func (g *tanDefGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	maxTriples := 3 + int(ctx.Difficulty*float64(len(pythagoreanTriples)-3))
	if maxTriples > len(pythagoreanTriples) {
		maxTriples = len(pythagoreanTriples)
	}
	t := pythagoreanTriples[rand.Intn(maxTriples)]
	// Half the time use right triangle sides, half use sin/cos ratio
	if rand.Intn(2) == 0 {
		k := 1 + rand.Intn(1+int(ctx.Difficulty*4))
		opp := t.opp * k
		adj := t.adj * k
		gcdVal := mathutil.GCD(opp, adj)
		num := opp / gcdVal
		den := adj / gcdVal
		return generator.Problem{
			Question:    fmt.Sprintf("Em um triângulo retângulo, o cateto oposto ao ângulo agudo \\(\\theta\\) mede %d unidades e o cateto adjacente a \\(\\theta\\) mede %d unidades. Qual é \\(\\tan(\\theta)\\)?", opp, adj),
			Answer:      fmt.Sprintf("%d/%d", num, den),
			Explanation: fmt.Sprintf("A tangente de um ângulo é definida como a razão entre o cateto oposto e o cateto adjacente: \\(\\tan(\\theta) = \\frac{\\text{oposto}}{\\text{adjacente}}\\). Substitua os comprimentos dos lados dados %d e %d: \\(\\tan(\\theta) = \\frac{%d}{%d}\\). Simplificando a fração dividindo numerador e denominador pelo máximo divisor comum, obtém-se %d/%d.", opp, adj, opp, adj, num, den),
			Facts:       map[string]string{"opp": strconv.Itoa(opp), "adj": strconv.Itoa(adj), "num": strconv.Itoa(num), "den": strconv.Itoa(den)},
		}
	}
	gcdOpp := mathutil.GCD(t.opp, t.hyp)
	gcdAdj := mathutil.GCD(t.adj, t.hyp)
	sinNum := t.opp / gcdOpp
	sinDen := t.hyp / gcdOpp
	cosNum := t.adj / gcdAdj
	cosDen := t.hyp / gcdAdj
	tanGCD := mathutil.GCD(sinNum*cosDen, sinDen*cosNum)
	tanNum := sinNum * cosDen / tanGCD
	tanDen := sinDen * cosNum / tanGCD
	return generator.Problem{
		Question:    fmt.Sprintf("Para um ângulo agudo \\(\\theta\\), se \\(\\sin(\\theta) = %d/%d\\) e \\(\\cos(\\theta) = %d/%d\\), qual é \\(\\tan(\\theta)\\)?", sinNum, sinDen, cosNum, cosDen),
		Answer:      fmt.Sprintf("%d/%d", tanNum, tanDen),
		Explanation: fmt.Sprintf("A tangente de um ângulo é definida como o quociente entre o seno e o cosseno: \\(\\tan(\\theta) = \\frac{\\sin(\\theta)}{\\cos(\\theta)}\\). Substitua as razões dadas: \\(\\tan(\\theta) = \\frac{%d/%d}{%d/%d} = \\frac{%d}{%d} \\times \\frac{%d}{%d}\\). Multiplicando e reduzindo à forma irredutível, obtém-se %d/%d.", sinNum, sinDen, cosNum, cosDen, sinNum, sinDen, cosDen, cosNum, tanNum, tanDen),
		Facts:       map[string]string{"sin_num": strconv.Itoa(sinNum), "sin_den": strconv.Itoa(sinDen), "cos_num": strconv.Itoa(cosNum), "cos_den": strconv.Itoa(cosDen), "num": strconv.Itoa(tanNum), "den": strconv.Itoa(tanDen)},
	}
}

type reciprocalGen struct{}

func (g *reciprocalGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	maxTriples := 3 + int(ctx.Difficulty*float64(len(pythagoreanTriples)-3))
	if maxTriples > len(pythagoreanTriples) {
		maxTriples = len(pythagoreanTriples)
	}
	t := pythagoreanTriples[rand.Intn(maxTriples)]
	funcs := []struct {
		name  string
		num   int
		den   int
		recip string
	}{
		{"\\(\\sin(\\theta)\\)", t.opp, t.hyp, "\\(\\csc(\\theta)\\)"},
		{"\\(\\cos(\\theta)\\)", t.adj, t.hyp, "\\(\\sec(\\theta)\\)"},
		{"\\(\\tan(\\theta)\\)", t.opp, t.adj, "\\(\\cot(\\theta)\\)"},
	}
	fn := funcs[rand.Intn(3)]
	gcdVal := mathutil.GCD(fn.den, fn.num)
	recipNum := fn.den / gcdVal
	recipDen := fn.num / gcdVal
	return generator.Problem{
		Question:    fmt.Sprintf("Se %s = %d/%d, qual é %s?", fn.name, fn.num, fn.den, fn.recip),
		Answer:      fmt.Sprintf("%d/%d", recipNum, recipDen),
		Explanation: fmt.Sprintf("A recíproca de uma função trigonométrica é definida como um dividido por essa função: %s = 1/%s. Substitua a fração dada %d/%d: 1/(%d/%d) = %d/%d. Simplificando à forma irredutível, obtém-se %d/%d.", fn.recip, fn.name, fn.num, fn.den, fn.num, fn.den, fn.den, fn.num, recipNum, recipDen),
		Facts:       map[string]string{"name": fn.name, "num": strconv.Itoa(fn.num), "den": strconv.Itoa(fn.den), "recip": fn.recip, "recip_num": strconv.Itoa(recipNum), "recip_den": strconv.Itoa(recipDen)},
	}
}

type pythagoreanIDGen struct{}

func (g *pythagoreanIDGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	maxTriples := 3 + int(ctx.Difficulty*float64(len(pythagoreanTriples)-3))
	if maxTriples > len(pythagoreanTriples) {
		maxTriples = len(pythagoreanTriples)
	}
	t := pythagoreanTriples[rand.Intn(maxTriples)]
	// Randomly ask for sin from cos or cos from sin
	if rand.Intn(2) == 0 {
		sinGcd := mathutil.GCD(t.opp, t.hyp)
		sinNum := t.opp / sinGcd
		sinDen := t.hyp / sinGcd
		cosGcd := mathutil.GCD(t.adj, t.hyp)
		cosNum := t.adj / cosGcd
		cosDen := t.hyp / cosGcd
		return generator.Problem{
			Question:    fmt.Sprintf("Se \\(\\sin(\\theta) = %d/%d\\), encontre \\(\\cos(\\theta)\\) usando \\(\\sin^{2}\\theta + \\cos^{2}\\theta = 1\\) (suponha \\(\\theta\\) agudo).", sinNum, sinDen),
			Answer:      fmt.Sprintf("%d/%d", cosNum, cosDen),
			Explanation: fmt.Sprintf("Pela identidade fundamental da trigonometria, \\(\\sin^{2}\\theta + \\cos^{2}\\theta = 1\\). Substitua \\(\\sin(\\theta) = %d/%d\\) e resolva para o cosseno: \\(\\cos^{2}\\theta = 1 - (%d/%d)^{2} = 1 - %d/%d = %d/%d\\). Extraindo a raiz quadrada principal para \\(\\theta\\) agudo e simplificando, obtém-se \\(\\cos(\\theta) = %d/%d\\).", sinNum, sinDen, sinNum, sinDen, sinNum*sinNum, sinDen*sinDen, sinDen*sinDen-sinNum*sinNum, sinDen*sinDen, cosNum, cosDen),
			Facts:       map[string]string{"known": strconv.Itoa(sinNum) + "/" + strconv.Itoa(sinDen), "known_num": strconv.Itoa(sinNum), "known_den": strconv.Itoa(sinDen), "want": "$\\cos(\\theta)$", "sq_num": strconv.Itoa(sinNum * sinNum), "sq_den": strconv.Itoa(sinDen * sinDen), "rem_num": strconv.Itoa(sinDen*sinDen - sinNum*sinNum), "num": strconv.Itoa(cosNum), "den": strconv.Itoa(cosDen)},
		}
	}
	cosGcd := mathutil.GCD(t.adj, t.hyp)
	cosNum := t.adj / cosGcd
	cosDen := t.hyp / cosGcd
	sinGcd := mathutil.GCD(t.opp, t.hyp)
	sinNum := t.opp / sinGcd
	sinDen := t.hyp / sinGcd
	return generator.Problem{
		Question:    fmt.Sprintf("Se \\(\\cos(\\theta) = %d/%d\\), encontre \\(\\sin(\\theta)\\) usando \\(\\sin^{2}\\theta + \\cos^{2}\\theta = 1\\) (suponha \\(\\theta\\) agudo).", cosNum, cosDen),
		Answer:      fmt.Sprintf("%d/%d", sinNum, sinDen),
		Explanation: fmt.Sprintf("Pela identidade fundamental da trigonometria, \\(\\sin^{2}\\theta + \\cos^{2}\\theta = 1\\). Substitua \\(\\cos(\\theta) = %d/%d\\) e resolva para o seno: \\(\\sin^{2}\\theta = 1 - (%d/%d)^{2} = 1 - %d/%d = %d/%d\\). Extraindo a raiz quadrada principal para \\(\\theta\\) agudo e simplificando, obtém-se \\(\\sin(\\theta) = %d/%d\\).", cosNum, cosDen, cosNum, cosDen, cosNum*cosNum, cosDen*cosDen, cosDen*cosDen-cosNum*cosNum, cosDen*cosDen, sinNum, sinDen),
		Facts:       map[string]string{"known": strconv.Itoa(cosNum) + "/" + strconv.Itoa(cosDen), "known_num": strconv.Itoa(cosNum), "known_den": strconv.Itoa(cosDen), "want": "$\\sin(\\theta)$", "sq_num": strconv.Itoa(cosNum * cosNum), "sq_den": strconv.Itoa(cosDen * cosDen), "rem_num": strconv.Itoa(cosDen*cosDen - cosNum*cosNum), "num": strconv.Itoa(sinNum), "den": strconv.Itoa(sinDen)},
	}
}

// trig.basics.special_angles is a multiple-choice concept that served its value
// as LaTeX with no options to tap: report 28 arrived from a learner who had no
// way to enter sqrt(3)/2 that the choice grader would accept. The values are
// plain text now, so a tap resolves to the answer and a typed square root still
// reads as itself.
type specialAnglesGen struct{}

func (g *specialAnglesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return specialAngleProblem()
}

// trig.basics.reference_angle is also a multiple-choice concept, and it answered
// "60\u00b0" with no options, so a learner had nothing to tap and a typed 60 did
// not match the degree sign. The three acute answers are options now.
type referenceAngleGen struct{}

func (g *referenceAngleGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return referenceAngleProblem()
}

type graphSinGen struct{}

func (g *graphSinGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return sineGraphProblem()
}

// graphNumberValues and graphDegreeValues are the answer families a sine or
// cosine graph question draws from. Options stay inside one family so a period
// question never offers "-1" beside "360°".
var graphNumberValues = []string{"-1", "0", "1", "2"}
var graphDegreeValues = []string{"90°", "180°", "270°", "360°"}

// graphTrigProblem serves the value as options because a degree sign has no key
// on a phone keypad, and only one of these questions asks for a number a learner
// could type anyway.
func graphTrigProblem(question, answer, explanation string) generator.Problem {
	plain := strings.ReplaceAll(bare(answer), "^{\\circ}", "°")
	p := generator.MultipleChoice(question, plain, graphValueDistractors(plain)...)
	p.Explanation = explanation
	return p
}

func graphValueDistractors(want string) []string {
	pool := graphNumberValues
	if strings.HasSuffix(want, "°") {
		pool = graphDegreeValues
	}
	out := make([]string, 0, len(pool))
	for _, v := range pool {
		if v != want {
			out = append(out, v)
		}
	}
	return out
}

type graphCosGen struct{}

func (g *graphCosGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return cosineGraphProblem()
}

type periodGen struct{}

func (g *periodGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// B is chosen from divisors of 360 so the period in degrees is an exact integer.
	bDivisors := []int{1, 2, 3, 4, 5, 6, 8, 9, 10, 12}
	b := bDivisors[rand.Intn(len(bDivisors))]
	a := rand.Intn(7) + 2
	period := 360 / b

	fn := "sin"
	if rand.Intn(2) == 1 {
		fn = "cos"
	}

	q := fmt.Sprintf("Para a função trigonométrica \\(y = %d \\%s(%dx)\\), qual é o seu período em graus? (digite um número inteiro)",
		a, fn, b)
	exp := fmt.Sprintf("O período de uma função \\(\\%s\\) padrão é \\(360^{\\circ}\\). O multiplicador de frequência \\(B = %d\\) comprime o período por um fator de %d: \\(360^{\\circ} / %d = %d^{\\circ}\\).",
		fn, b, b, b, period)

	return generator.Problem{
		Question:    q,
		Answer:      strconv.Itoa(period),
		Explanation: exp,
		Facts: map[string]string{
			"A":           strconv.Itoa(a),
			"B":           strconv.Itoa(b),
			"fn":          fn,
			"base_period": "360",
			"answer":      strconv.Itoa(period),
		},
	}
}

type inverseGen struct{}

func (g *inverseGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return inverseFunctionProblem()
}

// inverseAngleValues are the principal angles an inverse-function question can
// return, including the negative arcsin value.
var inverseAngleValues = []string{"-30°", "0°", "30°", "45°", "60°", "90°", "120°"}

func inverseAngleDistractors(want string) []string {
	pool := make([]string, 0, len(inverseAngleValues))
	for _, v := range inverseAngleValues {
		if v != want {
			pool = append(pool, v)
		}
	}
	rand.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	return pool[:3]
}

type lawSinesGen struct{}

func (g *lawSinesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type anglePair struct {
		A, B int
	}
	pairs := []anglePair{
		{30, 45}, {30, 60}, {45, 60}, {30, 30},
		{45, 30}, {60, 30}, {30, 90}, {45, 90},
		{60, 45}, {60, 90}, {45, 45},
	}
	p := pairs[rand.Intn(len(pairs))]
	a := 6 + rand.Intn(10+int(ctx.Difficulty*30))
	sinA := math.Sin(float64(p.A) * math.Pi / 180.0)
	sinB := math.Sin(float64(p.B) * math.Pi / 180.0)
	b := float64(a) * sinB / sinA
	bRounded := math.Round(b*10.0) / 10.0
	bStr := fmt.Sprintf("%.1f", bRounded)
	return generator.Problem{
		Question:    fmt.Sprintf("No triângulo ABC, \\(A = %d^{\\circ}\\), \\(B = %d^{\\circ}\\) e o lado \\(a = %d\\). Encontre o lado \\(b\\) usando a lei dos senos.", p.A, p.B, a),
		Answer:      bStr,
		Explanation: fmt.Sprintf("Pela lei dos senos, a razão entre um lado e o seno do ângulo oposto é constante: \\(\\frac{a}{\\sin(A)} = \\frac{b}{\\sin(B)}\\). Reorganize para resolver o lado b: \\(b = \\frac{a \\sin(B)}{\\sin(A)} = \\frac{%d \\sin(%d^{\\circ})}{\\sin(%d^{\\circ})}\\). Calculando com os valores trigonométricos e arredondando para uma casa decimal, obtém-se %s.", a, p.B, p.A, bStr),
		Facts:       map[string]string{"a": strconv.Itoa(a), "A": strconv.Itoa(p.A), "B": strconv.Itoa(p.B), "b": bStr},
	}
}

type lawCosinesGen struct{}

func (g *lawCosinesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	C := 60
	a := 3 + rand.Intn(6+int(ctx.Difficulty*15))
	b := a + 1 + rand.Intn(5+int(ctx.Difficulty*10))
	crossTerm := a * b // 2 * a * b * cos(60) = a * b
	c2 := a*a + b*b - crossTerm
	cVal := math.Sqrt(float64(c2))
	cRounded := math.Round(cVal*10.0) / 10.0
	cStr := fmt.Sprintf("%.1f", cRounded)
	return generator.Problem{
		Question:    fmt.Sprintf("No triângulo ABC, \\(a = %d\\), \\(b = %d\\) e \\(C = %d^{\\circ}\\). Encontre o lado \\(c\\) usando a lei dos cossenos.", a, b, C),
		Answer:      cStr,
		Explanation: fmt.Sprintf("Pela lei dos cossenos, o lado desconhecido satisfaz \\(c^{2} = a^{2} + b^{2} - 2ab\\cos(C)\\). Substitua os parâmetros dados: \\(c^{2} = %d^{2} + %d^{2} - 2(%d)(%d)\\cos(%d^{\\circ}) = %d + %d - %d = %d\\). Extraindo a raiz quadrada e arredondando para uma casa decimal, obtém-se \\(c = \\sqrt{%d} \\approx %s\\).", a, b, a, b, C, a*a, b*b, crossTerm, c2, c2, cStr),
		Facts: map[string]string{
			"a":      strconv.Itoa(a),
			"b":      strconv.Itoa(b),
			"C":      strconv.Itoa(C),
			"a_sq":   strconv.Itoa(a * a),
			"b_sq":   strconv.Itoa(b * b),
			"two_ab": strconv.Itoa(crossTerm),
			"c_sq":   strconv.Itoa(c2),
			"c":      cStr,
		},
	}
}

// trigQA is one fixed written question with its answer and its reasoning. The
// variety pass keeps the strongest written questions from a pool and places
// parameterised forms beside them, so a branch is never a table of eight.
type trigQA struct {
	question string
	answer   string
	exp      string
}

// arctan: compute arctan values and properties
type arctanGen struct{}

// arctanExactArgs are the arguments whose arctangent is a whole number of
// degrees. There are only finitely many, so this half of the supply is a table;
// the reciprocal and telescoping identities below add the parameterised half.
var arctanExactArgs = []struct{ arg, deg string }{
	{"0", "0"},
	{"1", "45"},
	{"-1", "-45"},
	{"\\sqrt{3}", "60"},
	{"-\\sqrt{3}", "-60"},
	{"1/\\sqrt{3}", "30"},
	{"-1/\\sqrt{3}", "-30"},
	{"\\sqrt{3}/3", "30"},
	{"-\\sqrt{3}/3", "-30"},
}

func (g *arctanGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := trigOrdinal(ctx)
	switch o {
	case 1:
		if rand.Intn(3) > 0 {
			e := arctanExactArgs[rand.Intn(len(arctanExactArgs))]
			return trigProb(o,
				fmt.Sprintf("Qual é \\(\\arctan(%s)\\) em graus?", e.arg),
				e.deg,
				fmt.Sprintf("\\(\\tan(%s^{\\circ}) = %s\\), logo \\(\\arctan(%s) = %s^{\\circ}\\).", e.deg, e.arg, e.arg, e.deg))
		}
		// arctan(x) + arctan(1/x) is a right angle for every positive x,
		// because the two arguments are complementary slopes.
		k := 2 + rand.Intn(19)
		return trigProb(o,
			fmt.Sprintf("Para \\(x = %d > 0\\), qual é \\(\\arctan(x) + \\arctan(1/x)\\) em graus?", k),
			"90",
			fmt.Sprintf("Os dois argumentos são inclinações recíprocas, então os ângulos são complementares: \\(\\arctan(%d) + \\arctan(1/%d) = 90^{\\circ}\\).", k, k))
	case 2:
		written := []trigQA{
			{"Qual é o contradomínio de \\(\\arctan(x)\\)? (em graus)", "-90 a 90", "\\(\\arctan(x)\\) retorna valores em \\((-90^{\\circ}, 90^{\\circ})\\)."},
			{"\\(\\arctan(x)\\) é uma função ímpar? (sim/não)", "sim", "\\(\\arctan(-x) = -\\arctan(x)\\), logo é ímpar."},
			{"Quando \\(x \\to \\infty\\), \\(\\arctan(x)\\) se aproxima de qual valor em graus?", "90", "\\(\\lim_{x\\to\\infty} \\arctan(x) = 90^{\\circ}\\)."},
			{"Quando \\(x \\to -\\infty\\), \\(\\arctan(x)\\) se aproxima de qual valor em graus?", "-90", "\\(\\lim_{x\\to-\\infty} \\arctan(x) = -90^{\\circ}\\)."},
			{"\\(\\arctan(x)\\) é crescente em todo o seu domínio? (sim/não)", "sim", "Sua derivada \\(1/(1+x^2)\\) é positiva em todos os pontos, então o gráfico nunca volta atrás."},
			{"Quantas assíntotas horizontais tem \\(y = \\arctan(x)\\)? (digite um número)", "2", "O gráfico se aproxima de \\(y = 90^{\\circ}\\) e \\(y = -90^{\\circ}\\), então tem duas."},
			{"Qual é o valor de \\(\\arctan(0)\\) em graus?", "0", "\\(\\tan(0^{\\circ}) = 0\\), então \\(\\arctan(0) = 0^{\\circ}\\)."},
			{"Qual é a derivada de \\(\\arctan(x)\\) em \\(x = 0\\)?", "1", "A derivada é \\(1/(1+x^2)\\), que é igual a 1 na origem."},
		}
		if rand.Intn(2) == 0 {
			e := written[rand.Intn(len(written))]
			return trigProb(o, e.question, e.answer, e.exp)
		}
		// tan(arctan(x)) returns x on the whole real line, unlike the
		// compositions that only return the principal value.
		k := 2 + rand.Intn(23)
		return trigProb(o,
			fmt.Sprintf("Para \\(x = %d\\), qual é o valor de \\(\\tan(\\arctan(x))\\)? (digite um número)", k),
			strconv.Itoa(k),
			fmt.Sprintf("\\(\\arctan\\) retorna um ângulo cuja tangente é o valor de entrada, então \\(\\tan(\\arctan(%d)) = %d\\).", k, k))
	default:
		written := []trigQA{
			{"Qual é o valor de \\(\\arctan(1/2) + \\arctan(1/3)\\) em graus?", "45", "A fórmula de adição de tangentes dá \\((1/2+1/3)/(1-1/6) = 1\\), então a soma é \\(45^{\\circ}\\)."},
			{"Qual é o valor de \\(\\arctan(1) + \\arctan(2) + \\arctan(3)\\) em graus?", "180", "Os dois primeiros termos somam \\(108.43^{\\circ}\\), e o terceiro leva o total a um ângulo raso."},
			{"Qual é o valor de \\(\\arctan(1/2) + \\arctan(1/5) + \\arctan(1/8)\\) em graus?", "45", "A fórmula de adição de tangentes aplicada duas vezes deixa uma tangente igual a 1, então os três ângulos somam \\(45^{\\circ}\\)."},
			{"Qual é o valor de \\(\\arctan(\\sqrt{3}) - \\arctan(1/\\sqrt{3})\\) em graus?", "30", "\\(60^{\\circ} - 30^{\\circ} = 30^{\\circ}\\)."},
			{"Qual é o valor de \\(\\lim_{x\\to 0} \\arctan(x)/x\\)?", "1", "Perto da origem \\(\\arctan(x)\\) se aproxima de \\(x\\), então a razão tende a 1."},
			{"Qual é a derivada de \\(\\arctan(x)\\) em \\(x = 1\\)? Dê uma fração exata.", "1/2", "A derivada é \\(1/(1+x^2)\\), que é igual a \\(1/2\\) em \\(x = 1\\)."},
			{"Se \\(\\arctan(x) = 30^{\\circ}\\), qual é o valor de \\(x\\)?", "1/\\sqrt{3}", "\\(x = \\tan(30^{\\circ}) = 1/\\sqrt{3}\\)."},
			{"Quantas soluções tem \\(\\arctan(x) = 45^{\\circ}\\)? (digite um número)", "1", "\\(\\arctan\\) é injetora, então a reta horizontal encontra o gráfico uma única vez."},
		}
		if rand.Intn(2) == 0 {
			e := written[rand.Intn(len(written))]
			return trigProb(o, e.question, e.answer, e.exp)
		}
		k := 1 + rand.Intn(19)
		return trigProb(o,
			fmt.Sprintf("Para \\(x = -%d < 0\\), qual é o valor de \\(\\arctan(x) + \\arctan(1/x)\\) em graus?", k),
			"-90",
			fmt.Sprintf("Para um argumento negativo, ambos os ângulos principais são negativos, e as inclinações recíprocas ainda são complementares: \\(\\arctan(-%d) + \\arctan(-1/%d) = -90^{\\circ}\\).", k, k))
	}
}

// right triangle trig: SOH CAH TOA
type rightTriangleGen struct{}

func (g *rightTriangleGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type triple struct{ opp, adj, hyp int }
	triples := []triple{
		{3, 4, 5}, {4, 3, 5},
		{5, 12, 13}, {12, 5, 13},
		{6, 8, 10}, {8, 6, 10},
		{7, 24, 25}, {24, 7, 25},
		{8, 15, 17}, {15, 8, 17},
		{9, 12, 15}, {12, 9, 15},
	}
	t := triples[rand.Intn(len(triples))]
	angle := rand.Intn(2) // 0 = angle opposite side opp, 1 = angle adjacent to side opp
	opp := t.opp
	adj := t.adj
	if angle == 0 {
		opp = t.adj
	}
	funcs := []string{"sin", "cos", "tan"}
	f := funcs[rand.Intn(len(funcs))]
	var ans string
	switch f {
	case "sin":
		ans = fmt.Sprintf("%d/%d", opp, t.hyp)
	case "cos":
		ans = fmt.Sprintf("%d/%d", adj, t.hyp)
	case "tan":
		ans = fmt.Sprintf("%d/%d", opp, adj)
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Em um triângulo retângulo com lados %d, %d, %d, qual é o \\(\\%s\\) do ângulo oposto ao lado de comprimento %d? (como fração)", t.opp, t.adj, t.hyp, f, t.opp),
		Answer:      ans,
		Explanation: fmt.Sprintf("SOH CAH TOA: %s(θ) = %s", f, ans),
		Facts:       map[string]string{"fn": f, "opp": strconv.Itoa(t.opp), "adj": strconv.Itoa(adj), "hyp": strconv.Itoa(t.hyp), "val": ans},
	}
}

// trigDegreeList renders a comma separated list of degree answers the way an
// explanation reads it: 30,150 becomes 30° and 150°.
func trigDegreeList(list string) string {
	parts := strings.Split(list, ",")
	for i, p := range parts {
		parts[i] = p + "^{\\circ}"
	}
	if len(parts) == 1 {
		return parts[0]
	}
	return strings.Join(parts[:len(parts)-1], ", ") + " e " + parts[len(parts)-1]
}

// basic trig equations
type trigEqBasicGen struct{}

func (g *trigEqBasicGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := trigOrdinal(ctx)
	type solution struct{ equation, answer string }
	pool := []solution{
		{"\\sin(x) = 0", "0,180"},
		{"\\sin(x) = 1", "90"},
		{"\\sin(x) = -1", "270"},
		{"\\sin(x) = 1/2", "30,150"},
		{"\\sin(x) = -1/2", "210,330"},
		{"\\sin(x) = \\sqrt{2}/2", "45,135"},
		{"\\sin(x) = -\\sqrt{2}/2", "225,315"},
		{"\\sin(x) = \\sqrt{3}/2", "60,120"},
		{"\\sin(x) = -\\sqrt{3}/2", "240,300"},
		// A doubled argument compresses two periods into the first turn, so the
		// solution set is a different one even for the same right-hand side.
		{"\\sin(2x) = 0", "0,90,180,270"},
		{"\\sin(2x) = 1", "45,225"},
		{"\\sin(2x) = -1", "135,315"},
		{"\\sin(2x) = 1/2", "15,75,195,255"},
		{"\\sin(2x) = -1/2", "105,165,285,345"},
		{"\\sin(3x) = 0", "0,60,120,180,240,300"},
		{"\\sin(3x) = 1", "30,150,270"},
	}
	switch o {
	case 2:
		pool = []solution{
			{"\\cos(x) = 0", "90,270"},
			{"\\cos(x) = 1", "0"},
			{"\\cos(x) = -1", "180"},
			{"\\cos(x) = 1/2", "60,300"},
			{"\\cos(x) = -1/2", "120,240"},
			{"\\cos(x) = \\sqrt{2}/2", "45,315"},
			{"\\cos(x) = -\\sqrt{2}/2", "135,225"},
			{"\\cos(x) = \\sqrt{3}/2", "30,330"},
			{"\\cos(x) = -\\sqrt{3}/2", "150,210"},
			{"\\cos(2x) = 0", "45,135,225,315"},
			{"\\cos(2x) = 1", "0,180"},
			{"\\cos(2x) = -1", "90,270"},
			{"\\cos(2x) = 1/2", "30,150,210,330"},
			{"\\cos(2x) = -1/2", "60,120,240,300"},
			{"\\cos(3x) = 0", "30,90,150,210,270,330"},
			{"\\cos(3x) = -1", "60,180,300"},
		}
	case 3:
		pool = []solution{
			{"\\tan(x) = 0", "0,180"},
			{"\\tan(x) = 1", "45,225"},
			{"\\tan(x) = -1", "135,315"},
			{"\\tan(x) = \\sqrt{3}", "60,240"},
			{"\\tan(x) = -\\sqrt{3}", "120,300"},
			{"\\tan(x) = 1/\\sqrt{3}", "30,210"},
			{"\\tan(x) = -1/\\sqrt{3}", "150,330"},
			{"\\tan(2x) = 0", "0,90,180,270"},
		}
		// A value outside the range of the function has no solution, which is a
		// different question from solving one that does.
		if rand.Intn(3) == 0 {
			type impossible struct{ equation string }
			out := []impossible{
				{"\\sin(x) = 2"}, {"\\sin(x) = -2"}, {"\\sin(x) = 3/2"},
				{"\\cos(x) = 2"}, {"\\cos(x) = -2"}, {"\\cos(x) = 3/2"},
			}
			e := out[rand.Intn(len(out))]
			return generator.Problem{
				Question:    fmt.Sprintf("Quantas soluções tem \\(%s\\) para \\(0^{\\circ} \\leq x < 360^{\\circ}\\)? (digite um número)", e.equation),
				Answer:      "0",
				Explanation: fmt.Sprintf("As funções seno e cosseno nunca saem de \\([-1, 1]\\), então \\(%s\\) nunca é atingido e não há soluções.", e.equation),
				Facts:       map[string]string{"equation": e.equation, "answer": "0"},
				KPOrdinal:   o,
			}
		}
	}
	e := pool[rand.Intn(len(pool))]
	return generator.Problem{
		Question: fmt.Sprintf("Resolva \\(%s\\) para \\(0^{\\circ} \\leq x < 360^{\\circ}\\).", e.equation),
		Answer:   e.answer,
		Explanation: fmt.Sprintf("Na primeira volta, \\(%s\\) vale em \\(x = %s\\). Esses são os ângulos que o círculo trigonométrico associa a esse valor, e nenhum outro ângulo em \\([0^{\\circ}, 360^{\\circ})\\) o compartilha.",
			e.equation, trigDegreeList(e.answer)),
		Facts:     map[string]string{"equation": e.equation, "answer": e.answer},
		KPOrdinal: o,
	}
}

// homogeneous trig equations
type trigEqHomogeneousGen struct{}

func (g *trigEqHomogeneousGen) Grade(expected, userAnswer string) grader.Result {
	eParts := strings.Split(expected, ",")
	aParts := strings.Split(strings.Trim(strings.TrimSpace(userAnswer), "()[]"), ",")
	if len(eParts) > 1 && len(aParts) == len(eParts) {
		matched := true
		used := make([]bool, len(eParts))
		for _, a := range aParts {
			found := false
			aTrim := strings.TrimSpace(a)
			for i, e := range eParts {
				if !used[i] && strings.TrimSpace(e) == aTrim {
					used[i] = true
					found = true
					break
				}
			}
			if !found {
				matched = false
				break
			}
		}
		if matched {
			return grader.Result{Correct: true, Score: 1}
		}
	}
	router := grader.NewRouter()
	return router.Grade(grader.GradingTuple, expected, userAnswer)
}

// trigTurnList lists the angles a tangent value repeats at inside a whole
// number of turns. The tangent period is 180 degrees, so an interval of
// 360*turns degrees holds 2*turns solutions.
func trigTurnList(base, turns int) string {
	parts := make([]string, 0, 2*turns)
	for j := 0; j < 2*turns; j++ {
		parts = append(parts, strconv.Itoa(base+180*j))
	}
	return strings.Join(parts, ",")
}

// homogeneousEntry is one linear equation in sine and cosine, with the tangent
// value it reduces to and the first-turn angle that tangent starts from.
type homogeneousEntry struct {
	equation string
	slope    string
	base     int
}

var homogeneousEquations = []homogeneousEntry{
	{"\\sin(x) - \\cos(x) = 0", "1", 45},
	{"2\\sin(x) - 2\\cos(x) = 0", "1", 45},
	{"\\sin(x) + \\cos(x) = 0", "-1", 135},
	{"3\\sin(x) + 3\\cos(x) = 0", "-1", 135},
	{"\\sqrt{3}\\sin(x) - \\cos(x) = 0", "1/\\sqrt{3}", 30},
	{"3\\sin(x) - \\sqrt{3}\\cos(x) = 0", "1/\\sqrt{3}", 30},
	{"\\sin(x) - \\sqrt{3}\\cos(x) = 0", "\\sqrt{3}", 60},
	{"\\sqrt{3}\\sin(x) - 3\\cos(x) = 0", "\\sqrt{3}", 60},
	{"\\sin(x) + \\sqrt{3}\\cos(x) = 0", "-\\sqrt{3}", 120},
	{"\\sqrt{3}\\sin(x) + \\cos(x) = 0", "-1/\\sqrt{3}", 150},
	{"\\sin(x) = 0", "0", 0},
	{"2\\sin(x) = 0", "0", 0},
}

var homogeneousMethods = []trigQA{
	{"Qual substituição é usada para resolver \\(a\\sin(x) + b\\cos(x) = 0\\)?", "tan(x) = -b/a", "Divida ambos os lados por \\(\\cos(x)\\): \\(a\\tan(x) + b = 0 \\to \\tan(x) = -b/a\\)."},
	{"Qual é o método geral para resolver \\(a\\sin(x) + b\\cos(x) = 0\\)?", "dividir por cos(x)", "Dividir por \\(\\cos(x)\\) dá \\(a\\tan(x) + b = 0\\), que pode ser resolvido para \\(x\\)."},
}

var homogeneousGeneral = []trigQA{
	{"Resolva \\(\\tan(x) = 1\\) para todo \\(x\\) real em graus. Digite a solução geral na forma a + 180k.", "45 + 180k", "\\(\\tan\\) se repete a cada \\(180^{\\circ}\\), então toda solução é \\(45^{\\circ}\\) mais um número inteiro de meias-voltas."},
	{"Resolva \\(\\tan(x) = \\sqrt{3}\\) para todo \\(x\\) real em graus. Digite a solução geral na forma a + 180k.", "60 + 180k", "A primeira solução é \\(60^{\\circ}\\) e o período da tangente acrescenta \\(180^{\\circ}\\) a cada vez."},
	{"Resolva \\(\\tan(x) = 1/\\sqrt{3}\\) para todo \\(x\\) real em graus. Insira a solução geral na forma a + 180k.", "30 + 180k", "A primeira solução é \\(30^{\\circ}\\) e o período da tangente acrescenta \\(180^{\\circ}\\) a cada vez."},
	{"Resolva \\(\\tan(x) = -1\\) para todo \\(x\\) real em graus. Insira a solução geral na forma a + 180k.", "135 + 180k", "A primeira solução positiva é \\(135^{\\circ}\\), e a cada meia-volta ela se repete."},
	{"Resolva \\(\\tan(x) = -\\sqrt{3}\\) para todo \\(x\\) real em graus. Insira a solução geral na forma a + 180k.", "120 + 180k", "A primeira solução positiva é \\(120^{\\circ}\\), e a cada meia-volta ela se repete."},
	{"Resolva \\(\\tan(x) = -1/\\sqrt{3}\\) para todo \\(x\\) real em graus. Insira a solução geral na forma a + 180k.", "150 + 180k", "A primeira solução positiva é \\(150^{\\circ}\\), e a cada meia-volta ela se repete."},
	{"Resolva \\(\\sin(x) = 0\\) para todo \\(x\\) real em graus. Insira a solução geral na forma 180k.", "180k", "O seno se anula em todo número inteiro de meias-voltas."},
	{"Resolva \\(\\cos(x) = 0\\) para todo \\(x\\) real em graus. Insira a solução geral na forma a + 180k.", "90 + 180k", "O cosseno se anula em cada quarto de volta seguido de meias-voltas inteiras."},
}

func (g *trigEqHomogeneousGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := trigOrdinal(ctx)
	turns := 1
	switch o {
	case 2:
		turns = 2
	case 3:
		turns = 3
		if rand.Intn(2) == 0 {
			e := homogeneousGeneral[rand.Intn(len(homogeneousGeneral))]
			return trigProb(o, e.question, e.answer, e.exp)
		}
	}
	if o == 1 && rand.Intn(4) == 0 {
		e := homogeneousMethods[rand.Intn(len(homogeneousMethods))]
		return trigProb(o, e.question, e.answer, e.exp)
	}
	e := homogeneousEquations[rand.Intn(len(homogeneousEquations))]
	answer := trigTurnList(e.base, turns)
	limit := 360 * turns
	return generator.Problem{
		Question: fmt.Sprintf("Resolva \\(%s\\) para \\(0^{\\circ} \\leq x < %d^{\\circ}\\). Insira os graus separados por vírgulas.", e.equation, limit),
		Answer:   answer,
		Explanation: fmt.Sprintf("Dividir por \\(\\cos(x)\\) transforma \\(%s\\) em \\(\\tan(x) = %s\\), cujo ângulo na primeira volta é \\(%d^{\\circ}\\). A tangente se repete a cada \\(180^{\\circ}\\), então \\([0^{\\circ}, %d^{\\circ})\\) contém as soluções \\(x = %s\\).",
			e.equation, e.slope, e.base, limit, trigDegreeList(answer)),
		Facts:     map[string]string{"equation": e.equation, "slope": e.slope, "base": strconv.Itoa(e.base), "turns": strconv.Itoa(turns), "answer": answer},
		KPOrdinal: o,
	}
}

// hyperbolic: sinh and cosh
type sinhCoshGen struct{}

func (g *sinhCoshGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := trigOrdinal(ctx)
	switch o {
	case 1:
		written := []trigQA{
			{"Quanto é sinh(0)? (insira um número)", "0", "sinh(0) = (e^{0} - e^{-0})/2 = (1 - 1)/2 = 0; \\(\\sinh(x) = (e^{x} - e^{-x})/2\\), a parte ímpar da função exponencial."},
			{"Quanto é cosh(0)? (insira um número)", "1", "cosh(0) = (e^{0} + e^{-0})/2 = (1 + 1)/2 = 1; \\(\\cosh(x) = (e^{x} + e^{-x})/2\\), a parte par da função exponencial."},
			{"Quanto é \\(\\cosh^{2}(x) - \\sinh^{2}(x)\\)?", "1", "\\(\\cosh^{2}(x) - \\sinh^{2}(x) = 1\\) (o análogo hiperbólico de \\(\\cos^{2}+\\sin^{2}=1\\))."},
			{"\\(\\sinh(x)\\) é uma função par ou ímpar?", "ímpar", "\\(\\sinh(-x) = -\\sinh(x)\\), então \\(\\sinh\\) é ímpar."},
			{"\\(\\cosh(x)\\) é uma função par ou ímpar?", "par", "\\(\\cosh(-x) = \\cosh(x)\\), então \\(\\cosh\\) é par."},
			{"Qual é a derivada de \\(\\sinh(x)\\)?", "cosh(x)", "\\(d/dx \\sinh(x) = \\cosh(x)\\)."},
			{"Qual é a derivada de \\(\\cosh(x)\\)?", "sinh(x)", "\\(d/dx \\cosh(x) = \\sinh(x)\\)."},
			{"Quanto é \\(\\sinh(-x)\\) em termos de \\(\\sinh(x)\\)?", "-sinh(x)", "\\(\\sinh\\) é ímpar, então o sinal sai."},
			{"Quanto é \\(\\cosh(-x)\\) em termos de \\(\\cosh(x)\\)?", "cosh(x)", "\\(\\cosh\\) é par, então o valor não muda."},
		}
		if rand.Intn(2) == 0 {
			e := written[rand.Intn(len(written))]
			return trigProb(o, e.question, e.answer, e.exp)
		}
		// sinh(ln k) = (k - 1/k)/2, which is rational for every whole k.
		k := 2 + rand.Intn(11)
		return trigProb(o,
			fmt.Sprintf("Quanto é \\(\\sinh(\\ln %d)\\)? Dê uma fração exata.", k),
			trigFrac(k*k-1, 2*k),
			fmt.Sprintf("\\(\\sinh(\\ln %d) = (e^{\\ln %d} - e^{-\\ln %d})/2 = (%d - 1/%d)/2 = %s\\).", k, k, k, k, k, trigFrac(k*k-1, 2*k)))
	case 2:
		written := []trigQA{
			{"Quanto é \\(\\cosh^{2}(x) - \\sinh^{2}(x)\\)?", "1", "\\(\\cosh^{2}(x) - \\sinh^{2}(x) = 1\\) para todo \\(x\\) real."},
			{"Qual é a segunda derivada de \\(\\sinh(x)\\)?", "sinh(x)", "Derivar \\(\\cosh(x)\\) resulta em \\(\\sinh(x)\\)."},
			{"Qual é a segunda derivada de \\(\\cosh(x)\\)?", "cosh(x)", "Derivar \\(\\sinh(x)\\) resulta em \\(\\cosh(x)\\)."},
			{"Qual é a integral indefinida de \\(\\sinh(x)\\)?", "cosh(x)", "Como \\(d/dx \\cosh(x) = \\sinh(x)\\), a integral é \\(\\cosh(x) + c\\)."},
			{"Qual é a integral indefinida de \\(\\cosh(x)\\)?", "sinh(x)", "Como \\(d/dx \\sinh(x) = \\cosh(x)\\), a integral é \\(\\sinh(x) + c\\)."},
			{"Quanto é \\(\\sinh(2x)\\) em termos de \\(\\sinh(x)\\) e \\(\\cosh(x)\\)?", "2*sinh(x)*cosh(x)", "\\(\\sinh(2x) = 2\\sinh(x)\\cosh(x)\\)."},
			{"Quanto é \\(\\cosh(2x)\\) em termos de \\(\\sinh(x)\\) e \\(\\cosh(x)\\)?", "cosh(x)^2 + sinh(x)^2", "\\(\\cosh(2x) = \\cosh^{2}(x) + \\sinh^{2}(x)\\)."},
		}
		if rand.Intn(2) == 0 {
			e := written[rand.Intn(len(written))]
			return trigProb(o, e.question, e.answer, e.exp)
		}
		// The chain rule on sinh(kx) and on cosh(kx) carries the coefficient.
		k := 2 + rand.Intn(11)
		if rand.Intn(2) == 0 {
			return trigProb(o,
				fmt.Sprintf("Qual é a derivada de \\(\\sinh(%dx)\\)?", k),
				fmt.Sprintf("%d cosh(%dx)", k, k),
				fmt.Sprintf("A regra da cadeia multiplica pelo coeficiente interno %d, então a derivada é \\(%d\\cosh(%dx)\\).", k, k, k))
		}
		return trigProb(o,
			fmt.Sprintf("Qual é a derivada de \\(\\cosh(%dx)\\)?", k),
			fmt.Sprintf("%d sinh(%dx)", k, k),
			fmt.Sprintf("A regra da cadeia multiplica pelo coeficiente interno %d, então a derivada é \\(%d\\sinh(%dx)\\).", k, k, k))
	default:
		written := []trigQA{
			{"Quanto é \\(\\cosh(2x)\\) em termos apenas de \\(\\cosh(x)\\)?", "2*cosh(x)^2 - 1", "\\(\\cosh(2x) = 2\\cosh^{2}(x) - 1\\)."},
			{"Quanto é \\(\\sinh(x+y)\\) em termos das funções hiperbólicas de \\(x\\) e \\(y\\)?", "sinh(x)cosh(y) + cosh(x)sinh(y)", "\\(\\sinh(x+y) = \\sinh(x)\\cosh(y) + \\cosh(x)\\sinh(y)\\)."},
			{"Quanto é \\(\\cosh(x+y)\\) em termos das funções hiperbólicas de \\(x\\) e \\(y\\)?", "cosh(x)cosh(y) + sinh(x)sinh(y)", "\\(\\cosh(x+y) = \\cosh(x)\\cosh(y) + \\sinh(x)\\sinh(y)\\)."},
		}
		if rand.Intn(4) == 0 {
			e := written[rand.Intn(len(written))]
			return trigProb(o, e.question, e.answer, e.exp)
		}
		// cosh(ln k) is rational, and so is cosh(2x) built from the pair
		// sinh(ln k) and cosh(ln k).
		k := 2 + rand.Intn(11)
		switch rand.Intn(2) {
		case 0:
			return trigProb(o,
				fmt.Sprintf("Quanto é \\(\\cosh(\\ln %d)\\)? Dê uma fração exata.", k),
				trigFrac(k*k+1, 2*k),
				fmt.Sprintf("\\(\\cosh(\\ln %d) = (%d + 1/%d)/2 = %s\\).", k, k, k, trigFrac(k*k+1, 2*k)))
		default:
			sinhPart := trigFrac(k*k-1, 2*k)
			coshPart := trigFrac(k*k+1, 2*k)
			return trigProb(o,
				fmt.Sprintf("Se \\(\\sinh x = %s\\) e \\(\\cosh x = %s\\), quanto é \\(\\cosh(2x)\\)? Dê uma fração exata.", sinhPart, coshPart),
				trigFrac(k*k*k*k+1, 2*k*k),
				fmt.Sprintf("\\(\\cosh(2x) = \\cosh^{2}(x) + \\sinh^{2}(x) = %s\\).", trigFrac(k*k*k*k+1, 2*k*k)))
		}
	}
}

// hyperbolic: tanh and coth
type tanhCothGen struct{}

func (g *tanhCothGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := trigOrdinal(ctx)
	switch o {
	case 1:
		written := []trigQA{
			{"Qual é a definição de \\(\\tanh(x)\\)?", "sinh(x)/cosh(x)", "\\(\\tanh(x) = \\sinh(x)/\\cosh(x) = (e^{x} - e^{-x})/(e^{x} + e^{-x})\\)."},
			{"Quanto é \\(\\tanh(0)\\)?", "0", "\\(\\tanh(0) = \\sinh(0)/\\cosh(0) = 0/1 = 0\\)."},
			{"Quando \\(x \\to \\infty\\), \\(\\tanh(x)\\) se aproxima de qual valor?", "1", "\\(\\lim_{x\\to\\infty} \\tanh(x) = 1\\) porque \\(e^{x}\\) domina \\(e^{-x}\\)."},
			{"Quando \\(x \\to -\\infty\\), \\(\\tanh(x)\\) se aproxima de qual valor?", "-1", "\\(\\lim_{x\\to-\\infty} \\tanh(x) = -1\\) porque \\(e^{-x}\\) domina \\(e^{x}\\)."},
			{"Quantas assíntotas horizontais tem \\(y = \\tanh(x)\\)? (digite um número)", "2", "\\(\\tanh(x)\\) leva os números reais ao intervalo aberto \\((-1, 1)\\), com assíntotas horizontais \\(y = 1\\) e \\(y = -1\\)."},
			{"\\(\\tanh(x)\\) é uma função par ou ímpar?", "ímpar", "\\(\\tanh(-x) = -\\tanh(x)\\), então \\(\\tanh\\) é ímpar."},
			{"Quanto é \\(\\tanh(-x)\\) em termos de \\(\\tanh(x)\\)?", "-tanh(x)", "\\(\\tanh\\) é ímpar, então o sinal sai."},
			{"Qual é o limite de \\(\\tanh(x)\\) quando \\(x \\to 0\\)?", "0", "A tangente hiperbólica é contínua na origem e \\(\\tanh(0) = 0\\)."},
		}
		if rand.Intn(2) == 0 {
			e := written[rand.Intn(len(written))]
			return trigProb(o, e.question, e.answer, e.exp)
		}
		// tanh(ln k) = (k^2-1)/(k^2+1), which is rational for every whole k.
		k := 2 + rand.Intn(11)
		return trigProb(o,
			fmt.Sprintf("Quanto é \\(\\tanh(\\ln %d)\\)? Dê uma fração exata.", k),
			trigFrac(k*k-1, k*k+1),
			fmt.Sprintf("\\(\\tanh(\\ln %d) = (%d - 1/%d)/(%d + 1/%d) = %s\\).", k, k, k, k, k, trigFrac(k*k-1, k*k+1)))
	case 2:
		written := []trigQA{
			{"Qual é a definição de \\(\\coth(x)\\)?", "cosh(x)/sinh(x)", "\\(\\coth(x) = \\cosh(x)/\\sinh(x) = 1/\\tanh(x)\\)."},
			{"Qual é o valor de \\(\\coth(x)\\) em \\(x = 0\\)?", "indefinido", "\\(\\sinh(0) = 0\\), então \\(\\coth\\) tem uma assíntota vertical na origem e não tem valor nesse ponto."},
			{"Em qual \\(x\\) em \\((-1, 1)\\) a função \\(\\coth(x)\\) é indefinida? (digite um número)", "0", "\\(\\coth\\) é indefinida apenas onde \\(\\sinh(x) = 0\\), que é o único ponto \\(x = 0\\) nesse intervalo."},
			{"\\(\\coth(x)\\) é uma função par ou ímpar?", "ímpar", "\\(\\coth(-x) = -\\coth(x)\\), então \\(\\coth\\) é ímpar."},
			{"Quando \\(x \\to \\infty\\), \\(\\coth(x)\\) se aproxima de qual valor?", "1", "Tanto \\(\\cosh(x)\\) quanto \\(\\sinh(x)\\) crescem como \\(e^{x}/2\\), então a razão entre eles tende a 1."},
			{"Quando \\(x \\to 0^{+}\\), \\(\\coth(x)\\) se aproxima de qual valor?", "+infinito", "O numerador tende a 1 enquanto o denominador tende a zero por valores positivos."},
			{"Qual é o valor de \\(1 - \\coth^{2}(x)\\)?", "-csch(x)^2", "\\(\\coth^{2}(x) - 1 = \\operatorname{csch}^{2}(x)\\), então \\(1 - \\coth^{2}(x) = -\\operatorname{csch}^{2}(x)\\)."},
		}
		if rand.Intn(2) == 0 {
			e := written[rand.Intn(len(written))]
			return trigProb(o, e.question, e.answer, e.exp)
		}
		k := 2 + rand.Intn(11)
		return trigProb(o,
			fmt.Sprintf("Qual é o valor de \\(\\coth(\\ln %d)\\)? Dê uma fração exata.", k),
			trigFrac(k*k+1, k*k-1),
			fmt.Sprintf("\\(\\coth(\\ln %d) = (%d + 1/%d)/(%d - 1/%d) = %s\\).", k, k, k, k, k, trigFrac(k*k+1, k*k-1)))
	default:
		written := []trigQA{
			{"Qual é o valor de \\(1 - \\tanh^{2}(x)\\)?", "sech(x)^2", "\\(1 - \\tanh^{2}(x) = \\operatorname{sech}^{2}(x) = 1/\\cosh^{2}(x)\\)."},
			{"Qual é o valor de \\(\\tanh(x+y)\\) em termos de \\(\\tanh(x)\\) e \\(\\tanh(y)\\)?", "(tanh(x)+tanh(y))/(1+tanh(x)tanh(y))", "\\(\\tanh(x+y) = \\frac{\\tanh(x)+\\tanh(y)}{1+\\tanh(x)\\tanh(y)}\\)."},
			{"Qual é o valor de \\(\\coth(x+y)\\) em termos de \\(\\coth(x)\\) e \\(\\coth(y)\\)?", "(coth(x)coth(y)+1)/(coth(x)+coth(y))", "\\(\\coth(x+y) = \\frac{\\coth(x)\\coth(y)+1}{\\coth(x)+\\coth(y)}\\)."},
			{"Qual é a derivada de \\(\\tanh(x)\\)?", "sech(x)^2", "\\(d/dx \\tanh(x) = \\operatorname{sech}^{2}(x)\\)."},
			{"Qual é a derivada de \\(\\coth(x)\\)?", "-csch(x)^2", "\\(d/dx \\coth(x) = -\\operatorname{csch}^{2}(x)\\)."},
		}
		if rand.Intn(4) == 0 {
			e := written[rand.Intn(len(written))]
			return trigProb(o, e.question, e.answer, e.exp)
		}
		// The chain rule on tanh(kx) and on coth(kx) carries the coefficient and
		// the sign, so both are exact written answers.
		k := 2 + rand.Intn(11)
		if rand.Intn(2) == 0 {
			return trigProb(o,
				fmt.Sprintf("Qual é a derivada de \\(\\tanh(%dx)\\)?", k),
				fmt.Sprintf("%d sech(%dx)^2", k, k),
				fmt.Sprintf("A regra da cadeia multiplica pelo coeficiente interno %d, então a derivada é \\(%d\\operatorname{sech}^{2}(%dx)\\).", k, k, k))
		}
		return trigProb(o,
			fmt.Sprintf("Qual é a derivada de \\(\\coth(%dx)\\)?", k),
			fmt.Sprintf("-%d csch(%dx)^2", k, k),
			fmt.Sprintf("A regra da cadeia multiplica pelo coeficiente interno %d e a derivada de coth é negativa, então a resposta é \\(-%d\\operatorname{csch}^{2}(%dx)\\).", k, k, k))
	}
}

// trig identities
type trigIdentGen struct{}

func (g *trigIdentGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := trigOrdinal(ctx)
	switch o {
	case 1:
		written := []trigQA{
			{"Simplifique \\(\\sin^{2}(x) + \\cos^{2}(x)\\).", "1", "\\(\\sin^{2}(x) + \\cos^{2}(x) = 1\\) (a identidade fundamental)."},
			{"Simplifique \\(1 + \\cot^{2}(x)\\).", "csc(x)^2", "\\(1 + \\cot^{2}(x) = \\csc^{2}(x)\\), obtida de \\(\\sin^{2}+\\cos^{2}=1\\) dividida por \\(\\sin^{2}\\)."},
			{"Simplifique \\(1 + \\tan^{2}(x)\\).", "sec(x)^2", "\\(1 + \\tan^{2}(x) = \\sec^{2}(x)\\), derivada de \\(\\sin^{2}+\\cos^{2}=1\\) dividida por \\(\\cos^{2}\\)."},
			{"Qual é o valor de 1 + tan(x)^2 em x = 45 graus? (insira um número)", "2", "A 45 graus, tan = 1, então 1 + tan^2 = 1 + 1 = 2; em geral \\(1 + \\tan^{2}(x) = \\sec^{2}(x)\\), derivada de \\(\\sin^{2}+\\cos^{2}=1\\) dividida por \\(\\cos^{2}\\)."},
		}
		if rand.Intn(3) == 0 {
			e := written[rand.Intn(len(written))]
			return trigProb(o, e.question, e.answer, e.exp)
		}
		// A Pythagorean triple supplies an exact sine, so the identity returns
		// an exact rational square rather than a rounded decimal.
		a, b, c := pythagoreanPair(9)
		return trigProb(o,
			fmt.Sprintf("Se \\(\\sin(x) = %d/%d\\) e \\(x\\) é agudo, qual é \\(\\cos^{2}(x)\\)? Dê uma fração exata.", a, c),
			trigFrac(b*b, c*c),
			fmt.Sprintf("\\(\\cos^{2}(x) = 1 - \\sin^{2}(x) = 1 - %d/%d = %d/%d\\), que se reduz a %s.",
				a*a, c*c, c*c-a*a, c*c, trigFrac(b*b, c*c)))
	case 2:
		written := []trigQA{
			{"Qual é \\(\\sin(-x)\\) em termos de \\(\\sin(x)\\)?", "-sin(x)", "\\(\\sin(-x) = -\\sin(x)\\) (o seno é ímpar)."},
			{"Qual é \\(\\cos(-x)\\) em termos de \\(\\cos(x)\\)?", "cos(x)", "\\(\\cos(-x) = \\cos(x)\\) (o cosseno é par)."},
			{"Qual é \\(\\sin(2x)\\) em termos de \\(\\sin(x)\\) e \\(\\cos(x)\\)?", "2*sin(x)*cos(x)", "\\(\\sin(2x) = 2\\sin(x)\\cos(x)\\) (fórmula do arco duplo)."},
			{"Qual é o valor de cos(2x) em x = 90 graus? (insira um número)", "-1", "cos(180 graus) = -1; em geral \\(\\cos(2x) = 2\\cos^{2}(x) - 1 = \\cos^{2}(x) - \\sin^{2}(x) = 1 - 2\\sin^{2}(x)\\)."},
			{"Qual é \\(\\cos(2x)\\) em termos apenas de \\(\\cos(x)\\)?", "2*cos(x)^2 - 1", "\\(\\cos(2x) = 2\\cos^{2}(x) - 1\\)."},
		}
		if rand.Intn(3) == 0 {
			e := written[rand.Intn(len(written))]
			return trigProb(o, e.question, e.answer, e.exp)
		}
		a, b, c := pythagoreanPair(9)
		return trigProb(o,
			fmt.Sprintf("Se \\(\\sin(x) = %d/%d\\) e \\(x\\) é agudo, qual é \\(\\sin(2x)\\)? Dê uma fração exata.", a, c),
			trigFrac(2*a*b, c*c),
			fmt.Sprintf("\\(\\sin(2x) = 2\\sin(x)\\cos(x)\\), e o triplo dá \\(\\cos(x) = %d/%d\\), então o produto é \\(2 \\cdot %d/%d \\cdot %d/%d = %s\\).",
				b, c, a, c, b, c, trigFrac(2*a*b, c*c)))
	default:
		written := []trigQA{
			{"Simplifique \\(\\sin(x)\\cos(y) + \\cos(x)\\sin(y)\\).", "sin(x+y)", "\\(\\sin(x+y) = \\sin(x)\\cos(y) + \\cos(x)\\sin(y)\\) (fórmula de adição)."},
			{"Simplifique \\(\\cos(x)\\cos(y) - \\sin(x)\\sin(y)\\).", "cos(x+y)", "\\(\\cos(x+y) = \\cos(x)\\cos(y) - \\sin(x)\\sin(y)\\) (fórmula de adição)."},
			{"Simplifique \\(\\sin(x)\\cos(y) - \\cos(x)\\sin(y)\\).", "sin(x-y)", "\\(\\sin(x-y) = \\sin(x)\\cos(y) - \\cos(x)\\sin(y)\\)."},
			{"Simplifique \\(\\cos(x)\\cos(y) + \\sin(x)\\sin(y)\\).", "cos(x-y)", "\\(\\cos(x-y) = \\cos(x)\\cos(y) + \\sin(x)\\sin(y)\\)."},
			{"Qual é \\(\\tan(2x)\\) em termos de \\(\\tan(x)\\)?", "2*tan(x)/(1-tan(x)^2)", "\\(\\tan(2x) = \\frac{2\\tan(x)}{1-\\tan^{2}(x)}\\)."},
		}
		if rand.Intn(3) == 0 {
			e := written[rand.Intn(len(written))]
			return trigProb(o, e.question, e.answer, e.exp)
		}
		a, b, c := pythagoreanPair(9)
		return trigProb(o,
			fmt.Sprintf("Se \\(\\sin(x) = %d/%d\\) e \\(x\\) é agudo, qual é \\(\\cos(2x)\\)? Dê uma fração exata.", a, c),
			trigFrac(b*b-a*a, c*c),
			fmt.Sprintf("\\(\\cos(2x) = \\cos^{2}(x) - \\sin^{2}(x) = %d/%d - %d/%d = %s\\).",
				b*b, c*c, a*a, c*c, trigFrac(b*b-a*a, c*c)))
	}
}

// basic trig inequalities
type trigIneqGen struct{}

func (g *trigIneqGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := trigOrdinal(ctx)
	switch o {
	case 1:
		written := []trigQA{
			{"Qual é o valor máximo de \\(\\sin(x)\\)?", "1", "O máximo de \\(\\sin(x)\\) é 1, atingido em \\(x = 90^{\\circ}\\)."},
			{"Qual é o valor mínimo de \\(\\sin(x)\\)?", "-1", "O mínimo de \\(\\sin(x)\\) é -1, atingido em \\(x = 270^{\\circ}\\)."},
			{"Qual é o valor máximo de \\(\\cos(x)\\)?", "1", "O máximo de \\(\\cos(x)\\) é 1, atingido em \\(x = 0^{\\circ}\\)."},
			{"Qual é o valor mínimo de \\(\\cos(x)\\)?", "-1", "O mínimo de \\(\\cos(x)\\) é -1, atingido em \\(x = 180^{\\circ}\\)."},
		}
		if rand.Intn(2) == 0 {
			e := written[rand.Intn(len(written))]
			return trigProb(o, e.question, e.answer, e.exp)
		}
		// A vertical shift or a coefficient moves the extreme value by an
		// amount the learner has to read off the expression.
		k := 1 + rand.Intn(20)
		switch rand.Intn(4) {
		case 0:
			return trigProb(o,
				fmt.Sprintf("Qual é o valor máximo de \\(y = %d + \\sin(x)\\)?", k),
				strconv.Itoa(k+1),
				fmt.Sprintf("O seno nunca ultrapassa 1, então o máximo é \\(%d + 1 = %d\\).", k, k+1))
		case 1:
			return trigProb(o,
				fmt.Sprintf("Qual é o valor mínimo de \\(y = %d + \\cos(x)\\)?", k),
				strconv.Itoa(k-1),
				fmt.Sprintf("O cosseno nunca fica abaixo de -1, então o mínimo é \\(%d - 1 = %d\\).", k, k-1))
		case 2:
			return trigProb(o,
				fmt.Sprintf("Qual é o valor máximo de \\(y = %d\\sin(x)\\)?", k),
				strconv.Itoa(k),
				fmt.Sprintf("O coeficiente positivo amplia o pico do seno, então o máximo é %d.", k))
		default:
			return trigProb(o,
				fmt.Sprintf("Qual é o valor mínimo de \\(y = -%d\\cos(x)\\)?", k),
				strconv.Itoa(-k),
				fmt.Sprintf("O cosseno atinge 1 na origem, então \\(-%d\\cos(x)\\) atinge \\(-%d\\) ali.", k, k))
		}
	case 2:
		fn := []string{"\\sin", "\\cos", "\\tan"}[rand.Intn(3)]
		angle := 1 + rand.Intn(359)
		for angle%90 == 0 {
			angle = 1 + rand.Intn(359)
		}
		positive := false
		switch fn {
		case "\\sin":
			positive = angle < 180
		case "\\cos":
			positive = angle < 90 || angle > 270
		default:
			positive = angle < 90 || (angle > 180 && angle < 270)
		}
		word := "negativo"
		if positive {
			word = "positivo"
		}
		return generator.Problem{
			Question:    fmt.Sprintf("Para \\(x = %d^{\\circ}\\), \\(%s(x)\\) é positivo ou negativo?", angle, fn),
			Answer:      word,
			Explanation: fmt.Sprintf("Um ângulo de \\(%d^{\\circ}\\) termina no quadrante %d, onde \\(%s\\) é %s. O sinal de uma função trigonométrica é determinado pelo quadrante, não pelo tamanho do ângulo.", angle, angle/90+1, strings.TrimPrefix(fn, "\\"), word),
			Facts:       map[string]string{"fn": fn, "angle": strconv.Itoa(angle), "answer": word},
			KPOrdinal:   o,
		}
	default:
		type monotone struct {
			fn       string
			lo, hi   int
			behavior string
		}
		pool := []monotone{
			{"\\sin", 0, 90, "increasing"},
			{"\\sin", 90, 270, "decreasing"},
			{"\\sin", 270, 360, "increasing"},
			{"\\sin", 0, 180, "neither"},
			{"\\cos", 0, 180, "decreasing"},
			{"\\cos", 180, 360, "increasing"},
			{"\\cos", 0, 90, "decreasing"},
			{"\\cos", 90, 180, "decreasing"},
			{"\\cos", 0, 360, "neither"},
			{"\\tan", 0, 90, "increasing"},
			{"\\tan", 90, 180, "increasing"},
			{"\\tan", 180, 270, "increasing"},
		}
		e := pool[rand.Intn(len(pool))]
		return generator.Problem{
			Question:    fmt.Sprintf("Para \\(%d^{\\circ} < x < %d^{\\circ}\\), \\(%s(x)\\) é crescente, decrescente ou nenhum dos dois?", e.lo, e.hi, e.fn),
			Answer:      e.behavior,
			Explanation: fmt.Sprintf("Em \\((%d^{\\circ}, %d^{\\circ})\\), \\(%s(x)\\) é %s. O sinal da derivada decide a direção, e uma curva que muda de sentido dentro do intervalo não é crescente nem decrescente em todo ele.", e.lo, e.hi, e.fn, e.behavior),
			Facts:       map[string]string{"fn": e.fn, "lo": strconv.Itoa(e.lo), "hi": strconv.Itoa(e.hi), "answer": e.behavior},
			KPOrdinal:   o,
		}
	}
}

// ----- P3.1 trig functions wave: each function as a real function of a real
// variable (domain, parity, asymptotes, limits, derivatives, integrals).
// Easy pools are fully typed (no yes/no recognition); hard rows unlock at
// scale > 3. All answers are ASCII-safe short forms.

type funcEntry struct {
	question string
	answer   string
	exp      string
}

// functionChoices gives the options for the prose answers in the function pools.
// A word cannot survive the math field: report #198 recorded a whole sentence
// with every space stripped. Numeric answers are left as typed input.
var functionChoices = map[string][]string{
	"odd":           {"ímpar", "par", "neither"},
	"even":          {"ímpar", "par", "neither"},
	"neither":       {"ímpar", "par", "neither"},
	"increasing":    {"increasing", "decreasing", "neither"},
	"decreasing":    {"increasing", "decreasing", "neither"},
	"all reals":     {"todos os reais", "[-1, 1]", "[0, pi]", "(-pi/2, pi/2)"},
	"[-pi/2,pi/2]":  {"[-pi/2,pi/2]", "[-1, 1]", "[0, pi]", "todos os reais"},
	"[-pi/2, pi/2]": {"[-pi/2, pi/2]", "[-1, 1]", "[0, pi]", "todos os reais"},
	"[0, pi]":       {"[0, pi]", "[-1, 1]", "todos os reais", "(-pi/2, pi/2)"},
	"(0, pi)":       {"(0, pi)", "[-1, 1]", "todos os reais", "[0, pi]"},
}

func funcPool(ctx generator.GeneratorContext, easy, hard []funcEntry) generator.Problem {
	scale := int(1 + ctx.Difficulty*4)
	pool := easy
	if scale > 3 {
		pool = append(easy, hard...)
	}
	e := pool[rand.Intn(len(pool))]
	if options, ok := functionChoices[e.answer]; ok {
		p := generator.MultipleChoice(strings.ReplaceAll(e.question, " (digite uma palavra)", ""), e.answer, options...)
		p.Explanation = e.exp
		return p
	}
	return generator.Problem{Question: e.question, Answer: e.answer, Explanation: e.exp}
}

// sine as a real function
type sineFuncGen struct{}

func (g *sineFuncGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	easy := []funcEntry{
		{"Qual é o período de \\(y = \\sin(x)\\)? (digite como 2pi)", "2pi", "A onda senoidal se repete a cada \\(2\\pi\\) radianos."},
		{"Qual é o valor máximo de \\(y = \\sin(x)\\)? (digite um número)", "1", "A função seno oscila entre -1 e 1; o máximo é 1."},
		{"Qual é o valor mínimo de \\(y = \\sin(x)\\)? (digite um número)", "-1", "A função seno oscila entre -1 e 1; o mínimo é -1."},
		{"Quanto é \\(\\sin(0)\\)? (digite um número)", "0", "\\(\\sin(0) = 0\\): a onda começa na origem."},
		{"\\(\\sin(x)\\) é ímpar, par ou nenhum dos dois? (digite uma palavra)", "ímpar", "\\(\\sin(-x) = -\\sin(x)\\), então o seno é ímpar."},
		{"Qual é a derivada de \\(\\sin(x)\\)?", "cos(x)", "\\(d/dx \\sin(x) = \\cos(x)\\)."},
		{"Qual é a integral indefinida de \\(\\sin(x)\\)?", "-cos(x)", "Como \\(d/dx(-\\cos(x)) = \\sin(x)\\), a integral é \\(-\\cos(x) + c\\)."},
		{"Qual é o limite de \\(\\sin(x)/x\\) quando \\(x \\to 0\\)? (digite um número)", "1", "Perto da origem a curva do seno coincide com \\(y = x\\), então a razão tende a 1."},
	}
	hard := []funcEntry{
		{"Quanto é \\(\\sin(\\pi/2)\\)? (digite um número)", "1", "\\(\\sin(\\pi/2) = 1\\): o primeiro máximo da onda."},
		{"Qual é a segunda derivada de \\(\\sin(x)\\)?", "-sin(x)", "Derivando duas vezes: \\(\\cos(x) \\to -\\sin(x)\\)."},
		{"Qual é o primeiro termo da série de Maclaurin de \\(\\sin(x)\\)?", "x", "\\(\\sin(x) = x - x^3/3! + \\cdots\\): apenas potências ímpares aparecem."},
		{"Quanto é \\(\\sin(\\pi)\\)? (digite um número)", "0", "\\(\\sin(\\pi) = 0\\): uma raiz em cada \\(n\\pi\\)."},
	}
	return funcPool(ctx, easy, hard)
}

// cosine as a real function
type cosineFuncGen struct{}

func (g *cosineFuncGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	easy := []funcEntry{
		{"Qual é o período de \\(y = \\cos(x)\\)? (digite como 2pi)", "2pi", "A onda do cosseno se repete a cada \\(2\\pi\\) radianos."},
		{"Qual é o valor máximo de \\(y = \\cos(x)\\)? (digite um número)", "1", "A função cosseno oscila entre -1 e 1; o máximo é 1."},
		{"Qual é o valor mínimo de \\(y = \\cos(x)\\)? (digite um número)", "-1", "A função cosseno oscila entre -1 e 1; o mínimo é -1."},
		{"Quanto é \\(\\cos(0)\\)? (digite um número)", "1", "\\(\\cos(0) = 1\\): a onda começa no seu pico."},
		{"\\(\\cos(x)\\) é ímpar, par ou nenhum dos dois? (digite uma palavra)", "par", "\\(\\cos(-x) = \\cos(x)\\), então o cosseno é par."},
		{"Qual é a derivada de \\(\\cos(x)\\)?", "-sin(x)", "\\(d/dx \\cos(x) = -\\sin(x)\\)."},
		{"Qual é a integral indefinida de \\(\\cos(x)\\)?", "sin(x)", "Como \\(d/dx(\\sin(x)) = \\cos(x)\\), a integral é \\(\\sin(x) + c\\)."},
		{"Qual é o limite de \\((1 - \\cos(x))/x\\) quando \\(x \\to 0\\)? (digite um número)", "0", "Perto da origem, \\(1 - \\cos(x)\\) tende a zero mais rápido que \\(x\\), então a razão tende a 0."},
	}
	hard := []funcEntry{
		{"Quanto é \\(\\cos(\\pi)\\)? (digite um número)", "-1", "\\(\\cos(\\pi) = -1\\): o primeiro mínimo da onda."},
		{"Qual é a segunda derivada de \\(\\cos(x)\\)?", "-cos(x)", "Derivando duas vezes: \\(-\\sin(x) \\to -\\cos(x)\\)."},
		{"Qual é o termo constante da série de Maclaurin de \\(\\cos(x)\\)? (digite um número)", "1", "\\(\\cos(x) = 1 - x^2/2! + \\cdots\\): apenas potências pares aparecem."},
		{"Calcule a integral de \\(\\cos(x)\\) de 0 a \\(\\pi/2\\). (digite um número)", "1", "\\(\\sin(\\pi/2) - \\sin(0) = 1 - 0 = 1\\)."},
	}
	return funcPool(ctx, easy, hard)
}

// tangent as a real function
type tangentFuncGen struct{}

func (g *tangentFuncGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	easy := []funcEntry{
		{"Qual é o período de \\(y = \\tan(x)\\)? (digite como pi)", "pi", "A tangente se repete a cada \\(\\pi\\) radianos, com um ramo por período."},
		{"Quanto é \\(\\tan(0)\\)? (digite um número)", "0", "\\(\\tan(0) = \\sin(0)/\\cos(0) = 0/1 = 0\\)."},
		{"\\(\\tan(x)\\) é ímpar, par ou nenhum dos dois? (digite uma palavra)", "ímpar", "\\(\\tan(-x) = -\\tan(x)\\), então a tangente é ímpar."},
		{"Qual é a derivada de \\(\\tan(x)\\)?", "sec^2(x)", "\\(d/dx \\tan(x) = \\sec^{2}(x)\\)."},
		{"Qual é a integral indefinida de \\(\\tan(x)\\)?", "-ln|cos(x)|", "A integral é \\(-\\ln|\\cos(x)| + c\\)."},
		{"Em qual \\(x\\) em \\([0, \\pi)\\) a \\(\\tan(x)\\) é indefinida? (digite como pi/2)", "pi/2", "O cosseno se anula em \\(\\pi/2\\), então a tangente tem uma assíntota vertical ali."},
		{"Qual é o contradomínio de \\(\\tan(x)\\)? (digite: todos os reais)", "todos os reais", "Cada ramo da tangente cobre todos os valores reais."},
		{"\\(\\tan(x)\\) é crescente ou decrescente em cada ramo? (digite uma palavra)", "increasing", "A tangente é estritamente crescente em todo intervalo \\((-\\pi/2 + k\\pi, \\pi/2 + k\\pi)\\)."},
	}
	hard := []funcEntry{
		{"Quanto é \\(\\tan(\\pi/4)\\)? (digite um número)", "1", "\\(\\tan(\\pi/4) = \\sin(\\pi/4)/\\cos(\\pi/4) = 1\\)."},
		{"Quanto é \\(\\tan(-\\pi/4)\\)? (digite um número)", "-1", "A tangente é ímpar, então \\(\\tan(-\\pi/4) = -\\tan(\\pi/4) = -1\\)."},
		{"Qual é o limite de \\(\\tan(x)/x\\) quando \\(x \\to 0\\)? (digite um número)", "1", "Perto da origem a curva da tangente coincide com \\(y = x\\), então a razão tende a 1."},
		{"Qual é o limite de \\(\\tan(x)\\) quando \\(x \\to \\pi/2\\) pela esquerda? (digite +infinito ou -infinito)", "+infinito", "Pela esquerda o cosseno é positivo e tende a zero, então a tangente cresce sem limite."},
	}
	return funcPool(ctx, easy, hard)
}

// cotangent as a real function
type cotangentFuncGen struct{}

func (g *cotangentFuncGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	zeros := []funcEntry{
		{"Cite um ponto em \\([0, \\pi]\\) onde \\(\\cot(x)\\) não está definida (digite 0 ou pi)", "0", "O seno se anula em 0, então a cotangente tem uma assíntota vertical ali."},
		{"Cite um ponto em \\([0, \\pi]\\) onde \\(\\cot(x)\\) não está definida (digite 0 ou pi)", "pi", "O seno se anula em \\(\\pi\\), então a cotangente tem uma assíntota vertical ali."},
	}
	easy := []funcEntry{
		{"Qual é o período de \\(y = \\cot(x)\\)? (digite algo como pi)", "pi", "A cotangente se repete a cada \\(\\pi\\) radianos, com um ramo por período."},
		{"\\(\\cot(x)\\) é ímpar, par ou nenhum dos dois? (digite uma palavra)", "ímpar", "\\(\\cot(-x) = -\\cot(x)\\), então a cotangente é ímpar."},
		{"Qual é a derivada de \\(\\cot(x)\\)?", "-csc^2(x)", "\\(d/dx \\cot(x) = -\\csc^{2}(x)\\)."},
		{"Qual é a integral indefinida de \\(\\cot(x)\\)?", "ln|sin(x)|", "A integral é \\(\\ln|\\sin(x)| + c\\)."},
		{"Quanto é \\(\\cot(\\pi/2)\\)? (digite um número)", "0", "\\(\\cot(\\pi/2) = \\cos(\\pi/2)/\\sin(\\pi/2) = 0/1 = 0\\)."},
		{"Qual é o contradomínio de \\(\\cot(x)\\)? (digite: todos os reais)", "todos os reais", "Cada ramo da cotangente cobre todos os valores reais."},
	}
	easy = append(easy, zeros...)
	hard := []funcEntry{
		{"Quanto é \\(\\cot(\\pi/4)\\)? (digite um número)", "1", "\\(\\cot(\\pi/4) = \\cos(\\pi/4)/\\sin(\\pi/4) = 1\\)."},
		{"Qual é o limite de \\(x\\cot(x)\\) quando \\(x \\to 0\\)? (digite um número)", "1", "Como \\(\\cot(x) = \\cos(x)/\\sin(x)\\) e \\(\\sin(x)/x \\to 1\\), o produto tende a 1."},
		{"\\(\\cot(x)\\) é crescente ou decrescente em cada ramo? (digite uma palavra)", "decreasing", "A cotangente é estritamente decrescente em todo intervalo \\((k\\pi, \\pi + k\\pi)\\)."},
	}
	return funcPool(ctx, easy, hard)
}

// secant as a real function
type secantFuncGen struct{}

func (g *secantFuncGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	recips := []funcEntry{
		{"Se \\(\\cos(\\theta) = 1/2\\), quanto é \\(\\sec(\\theta)\\)? (digite um número)", "2", "A secante é a recíproca do cosseno: \\(1/(1/2) = 2\\)."},
		{"Se \\(\\cos(\\theta) = 1/3\\), quanto é \\(\\sec(\\theta)\\)? (digite um número)", "3", "A secante é a recíproca do cosseno: \\(1/(1/3) = 3\\)."},
		{"Se \\(\\cos(\\theta) = 1/4\\), quanto é \\(\\sec(\\theta)\\)? (digite um número)", "4", "A secante é a recíproca do cosseno: \\(1/(1/4) = 4\\)."},
		{"Se \\(\\cos(\\theta) = 1/5\\), quanto é \\(\\sec(\\theta)\\)? (digite um número)", "5", "A secante é a recíproca do cosseno: \\(1/(1/5) = 5\\)."},
	}
	easy := []funcEntry{
		{"Quanto é \\(\\sec(0)\\)? (digite um número)", "1", "\\(\\sec(0) = 1/\\cos(0) = 1/1 = 1\\): o menor valor positivo."},
		{"Qual é o período de \\(y = \\sec(x)\\)? (digite como 2pi)", "2pi", "A secante herda o período \\(2\\pi\\) do cosseno."},
		{"\\(\\sec(x)\\) é ímpar, par ou nenhum dos dois? (digite uma palavra)", "par", "\\(\\sec(-x) = \\sec(x)\\), então a secante é par."},
		{"Qual é a derivada de \\(\\sec(x)\\)?", "sec(x)tan(x)", "\\(d/dx \\sec(x) = \\sec(x)\\tan(x)\\)."},
		{"Em qual \\(x\\) em \\([0, \\pi]\\) a função \\(\\sec(x)\\) é indefinida? (digite como pi/2)", "pi/2", "O cosseno se anula em \\(\\pi/2\\), então a secante tem uma assíntota vertical nesse ponto."},
	}
	easy = append(easy, recips...)
	hard := []funcEntry{
		{"Qual é o valor de \\(\\sec(\\pi/3)\\)? (digite um número)", "2", "\\(\\sec(\\pi/3) = 1/\\cos(\\pi/3) = 1/(1/2) = 2\\)."},
		{"Qual é o valor de \\(\\sec^{2}(x) - \\tan^{2}(x)\\)? (digite um número)", "1", "Dividindo \\(\\sin^{2}+\\cos^{2}=1\\) por \\(\\cos^{2}\\), obtém-se \\(\\sec^{2} - \\tan^{2} = 1\\)."},
		{"Qual é a integral indefinida de \\(\\sec(x)\\)?", "ln|sec(x)+tan(x)|", "A integral é \\(\\ln|\\sec(x)+\\tan(x)| + c\\)."},
	}
	return funcPool(ctx, easy, hard)
}

// cosecant as a real function
type cosecantFuncGen struct{}

func (g *cosecantFuncGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	recips := []funcEntry{
		{"Se \\(\\sin(\\theta) = 1/2\\), qual é o valor de \\(\\csc(\\theta)\\)? (digite um número)", "2", "A cossecante é a recíproca do seno: \\(1/(1/2) = 2\\)."},
		{"Se \\(\\sin(\\theta) = 1/3\\), qual é o valor de \\(\\csc(\\theta)\\)? (digite um número)", "3", "A cossecante é a recíproca do seno: \\(1/(1/3) = 3\\)."},
		{"Se \\(\\sin(\\theta) = 1/4\\), qual é o valor de \\(\\csc(\\theta)\\)? (digite um número)", "4", "A cossecante é a recíproca do seno: \\(1/(1/4) = 4\\)."},
	}
	easy := []funcEntry{
		{"Qual é o valor de \\(\\csc(\\pi/2)\\)? (digite um número)", "1", "\\(\\csc(\\pi/2) = 1/\\sin(\\pi/2) = 1/1 = 1\\): o menor valor positivo."},
		{"Qual é o período de \\(y = \\csc(x)\\)? (digite como 2pi)", "2pi", "A cossecante herda o período \\(2\\pi\\) do seno."},
		{"\\(\\csc(x)\\) é ímpar, par ou nenhum dos dois? (digite uma palavra)", "ímpar", "\\(\\csc(-x) = -\\csc(x)\\), então a cossecante é ímpar."},
		{"Qual é a derivada de \\(\\csc(x)\\)?", "-csc(x)cot(x)", "\\(d/dx \\csc(x) = -\\csc(x)\\cot(x)\\)."},
		{"Em qual \\(x\\) em \\([0, \\pi]\\) a função \\(\\csc(x)\\) é indefinida? (digite 0 ou pi)", "0", "O seno se anula em 0, então a cossecante tem uma assíntota vertical nesse ponto."},
	}
	easy = append(easy, recips...)
	hard := []funcEntry{
		{"Qual é o valor de \\(\\csc(\\pi/6)\\)? (digite um número)", "2", "\\(\\csc(\\pi/6) = 1/\\sin(\\pi/6) = 1/(1/2) = 2\\)."},
		{"Qual é o valor de \\(\\csc^{2}(x) - \\cot^{2}(x)\\)? (digite um número)", "1", "Dividindo \\(\\sin^{2}+\\cos^{2}=1\\) por \\(\\sin^{2}\\), obtém-se \\(\\csc^{2} - \\cot^{2} = 1\\)."},
		{"Qual é a integral indefinida de \\(\\csc(x)\\)?", "-ln|csc(x)+cot(x)|", "A integral é \\(-\\ln|\\csc(x)+\\cot(x)| + c\\)."},
	}
	return funcPool(ctx, easy, hard)
}

// arcsine as a real function
type arcsineFuncGen struct{}

func (g *arcsineFuncGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return arcsineProblem()
}

// arccosine as a real function
type arccosineFuncGen struct{}

func (g *arccosineFuncGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return arccosineProblem()
}

// arctangent as a real function
type arctangentFuncGen struct{}

func (g *arctangentFuncGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return arctangentProblem()
}

// arccotangent as a real function
type arccotangentFuncGen struct{}

func (g *arccotangentFuncGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return arccotangentProblem()
}
