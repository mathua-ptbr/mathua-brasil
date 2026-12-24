package algebra

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"sync"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/mathutil"
)

func Register(reg *generator.Registry) {
	reg.Register("alg.poly.binomial", &binomialGen{})
	reg.Register("alg.seq.geometric_infinite", &infiniteGeometricGen{})
	reg.Register("alg.exp.from_points", &expFromPointsGen{})
	reg.Register("alg.log.scale", &logScaleGen{})
	reg.Register("alg.regression.linear", &linearRegressionGen{})
	reg.Register("alg.regression.quadratic", &w3QuadraticRegressionGen{})
	reg.Register("alg.regression.power", &w3PowerRegressionGen{})
	reg.Register("alg.regression.logarithmic", &w3LogarithmicRegressionGen{})
	reg.Register("alg.exp.regression", &w3ExpRegressionGen{})
	reg.Register("alg.conic.parabola_focus", &parabolaFocusGen{})
	reg.Register("alg.conic.ellipse_foci", &ellipseFociGen{})
	reg.Register("alg.ineq.absolute_graph", &absoluteInequalityGraphGen{})
	reg.Register("alg.poly.zeros_multiplicity", &zerosMultiplicityGen{})
	reg.Register("alg.linear.slope", &slopeGen{})
	reg.Register("alg.linear.slope_intercept", &slopeInterceptGen{})
	reg.Register("alg.linear.graph", &linearGraphGen{})
	reg.Register("alg.linear.standard_form", &stdFormGen{})
	reg.Register("alg.linear.parallel_perp", &parallelPerpGen{})

	reg.Register("alg.eq.multi_step", &multiStepEqGen{})
	reg.Register("alg.eq.vars_both_sides", &varsBothSidesGen{})
	reg.Register("alg.eq.vars_both_sides.word", &varsBothSidesWordGen{})
	reg.Register("alg.eq.literal", &literalEqGen{})
	reg.Register("alg.ineq.multi_step", &multiStepIneqGen{})
	reg.Register("alg.ineq.multi_step.word", &ineqWordGen{})
	reg.Register("alg.ineq.compound", &compoundIneqGen{})

	reg.Register("alg.systems.substitution", &sysSubstitutionGen{})
	reg.Register("alg.systems.elimination", &sysEliminationGen{})
	reg.Register("alg.systems.graphing", &systemsGraphingGen{})
	reg.Register("alg.systems.cramer", &cramerGen{})
	reg.Register("alg.systems.matrix_inverse", &w3MatrixInverseGen{})
	reg.Register("alg.systems.word", &sysWordGen{})

	reg.Register("alg.poly.concept", &polyConceptGen{})
	reg.Register("alg.poly.add_sub", &polyAddSubGen{})
	reg.Register("alg.poly.mult_mono", &polyMultMonoGen{})
	reg.Register("alg.poly.foil", &polyFoilGen{})
	reg.Register("alg.poly.special", &polySpecialGen{})
	reg.Register("alg.poly.turning_points", &turningPointsGen{})
	reg.Register("alg.poly.remainder", &polyRemainderGen{})
	reg.Register("alg.poly.reciprocal", &w3ReciprocalGen{})
	reg.Register("alg.poly.bounds", &w3PolyBoundsGen{})

	reg.Register("alg.factor.gcf", &factorGCFGen{})
	reg.Register("alg.factor.trinomial", &factorTrinomialGen{})
	reg.Register("alg.factor.diff_squares", &factorDiffSquaresGen{})
	reg.Register("alg.factor.ac_method", &factorACMethodGen{})

	reg.Register("alg.quad.solve_factor", &quadSolveFactorGen{})
	reg.Register("alg.quad.complete_square", &quadCompleteSquareGen{})
	reg.Register("alg.quad.formula", &quadFormulaGen{})
	reg.Register("alg.quad.discriminant", &quadDiscriminantGen{})

	reg.Register("alg.func.concept", &funcConceptGen{})
	reg.Register("alg.func.notation", &funcNotationGen{})
	reg.Register("alg.func.evaluate", &funcEvaluateGen{})
	reg.Register("alg.func.linear", &funcLinearGen{})
	reg.Register("alg.func.piecewise_graph", &piecewiseGraphGen{})
	reg.Register("alg.func.quad", &funcQuadGen{})
	reg.Register("alg.func.operations", &w3FuncOperationsGen{})
	reg.Register("alg.func.inverse_graph", &w3InverseGraphGen{})
	reg.Register("alg.func.composition_graph", &w3CompositionGraphGen{})

	reg.Register("alg.exp.concept", &algExpConceptGen{})
	reg.Register("alg.exp.evaluate", &algExpEvaluateGen{})
	reg.Register("alg.log.concept", &logConceptGen{})
	reg.Register("alg.log.evaluate", &logEvaluateGen{})
	reg.Register("alg.log.properties", &logPropertiesGen{})
	reg.Register("alg.log.domain", &w3LogDomainGen{})
	reg.Register("alg.log.base_equation", &w3LogBaseEquationGen{})

	reg.Register("alg.seq.arithmetic", &seqArithGen{})
	reg.Register("alg.seq.arithmetic_mean", &w3ArithmeticMeanGen{})
	// Concepts added by the 2026 content expansion.
	reg.Register("alg.func.rate_of_change", &algBridgeGen{kind: "rate_of_change"})
	reg.Register("alg.poly.graph_zeros", &algBridgeGen{kind: "poly_graph_zeros"})
	reg.Register("alg.eq.quadratic_form", &algBridgeGen{kind: "quadratic_form"})
	reg.Register("alg.ineq.linear_programming", &algBridgeGen{kind: "linear_programming"})
	reg.Register("alg.exp.natural_base", &algBridgeGen{kind: "natural_base"})
	reg.Register("alg.linear.point_slope", &algBridgeGen{kind: "point_slope"})
	reg.Register("alg.seq.recursive", &algBridgeGen{kind: "seq_recursive"})
	reg.Register("alg.seq.fibonacci", &w3FibonacciGen{})
	reg.Register("alg.radical.nth_root", &algBridgeGen{kind: "nth_root"})
	reg.Register("alg.poly.fundamental_theorem", &algBridgeGen{kind: "fundamental_theorem"})
	reg.Register("alg.exp.half_life", &algBridgeGen{kind: "half_life"})
	reg.Register("alg.eq.rational_exponent", &algBridgeGen{kind: "rational_exponent"})
	reg.Register("alg.eq.rational.word", &algBridgeGen{kind: "rational_word"})
	reg.Register("alg.func.composite_domain", &algBridgeGen{kind: "composite_domain"})
	reg.Register("alg.eq.linear.word", &algBridgeGen{kind: "linear_word"})
	reg.Register("alg.linear.horizontal_vertical", &algBridgeGen{kind: "horizontal_vertical"})

	reg.Register("alg.seq.geometric", &seqGeomGen{})
	reg.Register("alg.seq.geometric_mean", &w3GeometricMeanGen{})
	reg.Register("alg.seq.sum_arith", &seqSumArithGen{})
	reg.Register("alg.seq.sum_geo", &seqSumGeoGen{})

	reg.Register("alg.ineq.two_var", &ineqTwoVarGen{})
	reg.Register("alg.conic.circle", &conicCircleGen{})
	reg.Register("alg.conic.ellipse", &conicEllipseGen{})

	reg.Register("alg.conic.parabola", &conicParabolaGen{})
	reg.Register("alg.conic.hyperbola", &conicHyperbolaGen{})
	reg.Register("alg.conic.intersection", &w3ConicIntersectionGen{})
	reg.Register("alg.conic.translation", &w3ConicTranslationGen{})
	reg.Register("alg.conic.tangent", &w3ConicTangentGen{})
	reg.Register("alg.eq.absolute_value", &eqAbsValGen{})
	reg.Register("alg.eq.binomial", &eqBinomialGen{})
	reg.Register("alg.eq.exponential", &eqExpGen{})
	reg.Register("alg.eq.irrational", &eqIrrationalGen{})
	reg.Register("alg.eq.logarithmic", &eqLogGen{})
	reg.Register("alg.eq.polynomial", &eqPolyGen{})
	reg.Register("alg.eq.rational", &eqRationalGen{})
	reg.Register("alg.eq.trinomial", &eqTrinomialGen{})
	reg.Register("alg.func.absolute_value", &funcAbsValGen{})
	reg.Register("alg.func.composite", &funcCompositeGen{})
	reg.Register("alg.func.dirichlet", &funcDirichletGen{})
	reg.Register("alg.func.even_odd", &funcEvenOddGen{})
	reg.Register("alg.func.inverse", &funcInverseGen{})
	reg.Register("alg.func.monotonicity", &monotonicityGen{})
	reg.Register("alg.func.rational", &funcRationalGen{})
	reg.Register("alg.func.sigmoid", &funcSigmoidGen{})
	reg.Register("alg.func.sign", &funcSignGen{})
	reg.Register("alg.ineq.absolute_value", &ineqAbsValGen{})
	reg.Register("alg.ineq.interval", &ineqIntervalGen{})
	reg.Register("alg.ineq.irrational", &ineqIrrationalGen{})
	reg.Register("alg.ineq.logarithmic", &ineqLogGen{})
	reg.Register("alg.ineq.quadratic", &ineqQuadraticGen{})
	reg.Register("alg.ineq.rational", &ineqRationalGen{})
	reg.Register("alg.ineq.sign_analysis", &signAnalysisGen{})
	reg.Register("alg.ineq.systems", &ineqSystemsGen{})
	reg.Register("alg.poly.division", &polyDivisionGen{})
	reg.Register("alg.poly.monomial", &polyMonomialGen{})
	reg.Register("alg.poly.roots", &polyRootsGen{})
	reg.Register("alg.poly.synthetic_division", &synthDivGen{})
	reg.Register("alg.poly.vieta", &vietaGen{})
	reg.Register("alg.quad.complex", &quadComplexGen{})
	reg.Register("alg.quad.incomplete", &quadIncompleteGen{})
	reg.Register("alg.quad.parametric", &quadParametricGen{})
	reg.Register("alg.quad.quadratic", &quadQuadraticGen{})
	reg.Register("alg.systems.gaussian", &gaussianElimGen{})

	registerBatch(reg)
	registerRaise(reg)
	registerConversions(reg)
}

// ---------------------------------------------------------------------------
// Linear
// ---------------------------------------------------------------------------

type slopeGen struct{}

func (g *slopeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// Higher ctx.Difficulty → wider range, negative slopes more likely
	lim := int(3 + ctx.Difficulty*12)
	x1 := rand.Intn(lim)
	y1 := rand.Intn(lim)
	x2 := x1 + rand.Intn(int(ctx.Difficulty*7)+2) + 1
	y2 := y1 + rand.Intn(lim) + 1
	if rand.Intn(2) == 0 || ctx.Difficulty > 0.6 {
		y2 = y1 - rand.Intn(max(y1, 1)+1)
	}
	dy := y2 - y1
	dx := x2 - x1
	frac := reduce(dy, dx)
	num, den := frac.num, frac.den
	return generator.Problem{
		Question:    fmt.Sprintf("Encontre o coeficiente angular entre \\((%d,%d)\\) e \\((%d,%d)\\).", x1, y1, x2, y2),
		Answer:      fracOrInt(num, den),
		Explanation: fmt.Sprintf("\\(m = \\frac{%d - %d}{%d - %d} = \\frac{%d}{%d} = %s\\).", y2, y1, x2, x1, dy, dx, fracOrInt(num, den)),
		Facts:       map[string]string{"x1": strconv.Itoa(x1), "y1": strconv.Itoa(y1), "x2": strconv.Itoa(x2), "y2": strconv.Itoa(y2), "dy": strconv.Itoa(dy), "dx": strconv.Itoa(dx), "slope": fracOrInt(num, den)},
	}
}

type slopeInterceptGen struct{}

func (g *slopeInterceptGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// Higher ctx.Difficulty → fractional slopes and larger intercepts
	isFraction := false
	if ctx.KPOrdinal == 3 {
		isFraction = true
	} else if ctx.KPOrdinal == 1 || ctx.KPOrdinal == 2 {
		isFraction = false
	} else if ctx.Difficulty > 0.6 && rand.Intn(2) == 0 {
		isFraction = true
	}
	if isFraction {
		m := rand.Intn(3) + 1
		n := rand.Intn(3) + 2
		if rand.Intn(2) == 0 {
			m = -m
		}
		b := rand.Intn(int(5+ctx.Difficulty*10)) - int(3+ctx.Difficulty*5)
		return generator.Problem{
			Question:    fmt.Sprintf("Escreva a equação de uma reta com coeficiente angular \\(%d/%d\\) e coeficiente linear %d (\\(y = mx + b\\)).", m, n, b),
			Answer:      fmt.Sprintf("y = (%d/%d)x + %d", m, n, b),
			Explanation: fmt.Sprintf("\\(y = \\frac{%d}{%d}x + %d\\)", m, n, b),
			Facts:       map[string]string{"m_num": strconv.Itoa(m), "m_den": strconv.Itoa(n), "b": strconv.Itoa(b), "which": "fraction"},
		}
	}
	m := rand.Intn(int(1+ctx.Difficulty*5)) + 1
	if rand.Intn(2) == 0 {
		m = -m
	}
	b := rand.Intn(int(5+ctx.Difficulty*8)) - int(3+ctx.Difficulty*4)
	return generator.Problem{
		Question:    fmt.Sprintf("Escreva a equação de uma reta com coeficiente angular %d e coeficiente linear %d (\\(y = mx + b\\)).", m, b),
		Answer:      formatLinear(m, b),
		Explanation: fmt.Sprintf("\\(y = %dx + %d\\)", m, b),
		Facts:       map[string]string{"m_num": strconv.Itoa(m), "m_den": "1", "b": strconv.Itoa(b), "which": "integer"},
	}
}

type linearGraphGen struct{}

func (g *linearGraphGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	m := rand.Intn(5) + 1
	if rand.Intn(2) == 0 {
		m = -m
	}
	b := rand.Intn(10) - 5
	x := rand.Intn(5) + 1
	y := m*x + b
	return generator.Problem{
		Question:    fmt.Sprintf("Dado \\(%s\\), encontre \\(y\\) quando \\(x = %d\\).", formatLinear(m, b), x),
		Answer:      fmt.Sprintf("%d", y),
		Explanation: fmt.Sprintf("\\(y = %d(%d) + %d = %d + %d = %d\\)", m, x, b, m*x, b, y),
		Facts:       map[string]string{"m": strconv.Itoa(m), "b": strconv.Itoa(b), "x": strconv.Itoa(x), "mx": strconv.Itoa(m * x), "y": strconv.Itoa(y)},
	}
}

type stdFormGen struct{}

func (g *stdFormGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := rand.Intn(5) + 2
	b := rand.Intn(5) + 1
	x := rand.Intn(5) + 1
	y := rand.Intn(5) + 1
	total := a*x + b*y
	return generator.Problem{
		Question:    fmt.Sprintf("Se \\((%d,%d)\\) satisfaz \\(%dx + %dy = c\\), quanto vale \\(c\\)? (digite um número)", x, y, a, b),
		Answer:      strconv.Itoa(total),
		Explanation: fmt.Sprintf("Substitua o ponto: \\(%d(%d) + %d(%d) = %d\\), então \\(c = %d\\).", a, x, b, y, total, total),
		Facts: map[string]string{
			"x": strconv.Itoa(x), "y": strconv.Itoa(y), "a": strconv.Itoa(a), "b": strconv.Itoa(b),
			"c": strconv.Itoa(total), "ax": strconv.Itoa(a * x), "by": strconv.Itoa(b * y), "total": strconv.Itoa(total),
		},
	}
}

type parallelPerpGen struct{}

func (g *parallelPerpGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	m := rand.Intn(5) + 1
	if rand.Intn(2) == 0 {
		m = -m
	}
	pick := rand.Intn(2)
	if pick == 0 {
		return generator.Problem{
			Question:    fmt.Sprintf("Uma reta paralela a \\(y = %dx + 3\\) tem coeficiente angular:", m),
			Answer:      fmt.Sprintf("%d", m),
			Explanation: fmt.Sprintf("Retas paralelas têm coeficientes angulares iguais. Coeficiente angular = %d.", m),
			Facts:       map[string]string{"m": strconv.Itoa(m), "which": "parallel"},
		}
	}
	perp := reduce(-1, m)
	return generator.Problem{
		Question:    fmt.Sprintf("Uma reta perpendicular a \\(y = %dx + 3\\) tem coeficiente angular:", m),
		Answer:      fracOrInt(perp.num, perp.den),
		Explanation: fmt.Sprintf("Coeficientes angulares perpendiculares são recíprocos negativos: \\(-\\frac{1}{%d} = %s\\)", m, fracOrInt(perp.num, perp.den)),
		Facts:       map[string]string{"m": strconv.Itoa(m), "which": "perpendicular", "perp": fracOrInt(perp.num, perp.den)},
	}
}

// ---------------------------------------------------------------------------
// Equations & inequalities
// ---------------------------------------------------------------------------

type multiStepEqGen struct{}

func (g *multiStepEqGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	d := ctx.Difficulty
	// Staged ladder: plain ax+b=c → larger/subtraction → parentheses probe.
	if ctx.KPOrdinal == 3 || (ctx.KPOrdinal == 0 && d >= 0.75) {
		a := rand.Intn(4) + 2
		x := rand.Intn(8) + 2
		b := rand.Intn(8) + 1
		inner := x + b
		c := a * inner
		return generator.Problem{
			Question:    fmt.Sprintf("Resolva: \\(%d(x + %d) = %d\\)", a, b, c),
			Answer:      fmt.Sprintf("%d", x),
			Explanation: fmt.Sprintf("Dado %d(x + %d) = %d. Passo 1: divida ambos os lados por %d: x + %d = %d. Passo 2: subtraia %d: x = %d. Resposta: %d", a, b, c, a, b, inner, b, x, x),
			Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "inner": strconv.Itoa(inner), "x": strconv.Itoa(x), "which": "distributed"},
		}
	}
	scale := int(1 + d*8)
	if ctx.KPOrdinal == 1 {
		scale = 4
	} else if ctx.KPOrdinal == 2 {
		scale = 6
	}
	x := rand.Intn(scale*2) + 2
	a := rand.Intn(scale) + 2
	b := rand.Intn(scale*2) + 2
	c := a*x + b
	return generator.Problem{
		Question:    fmt.Sprintf("Resolva: \\(%dx + %d = %d\\)", a, b, c),
		Answer:      fmt.Sprintf("%d", x),
		Explanation: fmt.Sprintf("Dado %dx + %d = %d. Passo 1: subtraia %d: %dx = %d. Passo 2: divida por %d: x = %d. Resposta: %d", a, b, c, b, a, c-b, a, x, x),
		Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "ax": strconv.Itoa(c - b), "x": strconv.Itoa(x), "which": "axb"},
	}
}

type varsBothSidesGen struct{}

func (g *varsBothSidesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// Staged ladder: small coefficients → larger spread → bigger solutions.
	coefMax := 5
	if ctx.KPOrdinal == 1 {
		coefMax = 4
	} else if ctx.KPOrdinal == 2 {
		coefMax = 7
	} else if ctx.KPOrdinal == 3 {
		coefMax = 10
	} else if ctx.Difficulty >= 0.7 {
		coefMax = 9
	} else if ctx.Difficulty >= 0.45 {
		coefMax = 7
	}
	scale := coefMax
	x := rand.Intn(scale*2) + 2
	a := rand.Intn(scale) + 2
	c := rand.Intn(scale) + 1
	for a == c {
		c++
	}
	b := rand.Intn(scale*2) + 1
	d := (a-c)*x + b
	return generator.Problem{
		Question:    fmt.Sprintf("Resolva: \\(%dx + %d = %dx + %d\\)", a, b, c, d),
		Answer:      fmt.Sprintf("%d", x),
		Explanation: fmt.Sprintf("\\(%dx + %d = %dx + %d\\) → \\(%dx = %d\\) → \\(x = %d\\)", a, b, c, d, a-c, d-b, x),
		Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "d": strconv.Itoa(d), "diff": strconv.Itoa(a - c), "rhs": strconv.Itoa(d - b), "x": strconv.Itoa(x)},
	}
}

type varsBothSidesWordGen struct{}

// A story whose two offers meet at one number of uses. The meeting point is
// chosen first and the second flat fee is derived from it, so the number the
// learner has to find is an exact integer and the pool discriminates.
func (g *varsBothSidesWordGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	maxPer, maxUses := 9, 8
	if ctx.KPOrdinal == 1 {
		maxPer, maxUses = 6, 5
	} else if ctx.KPOrdinal == 2 {
		maxPer, maxUses = 13, 12
	} else if ctx.KPOrdinal == 3 {
		maxPer, maxUses = 18, 20
	} else {
		if ctx.Difficulty >= 0.45 {
			maxPer, maxUses = 13, 12
		}
		if ctx.Difficulty >= 0.7 {
			maxPer, maxUses = 18, 20
		}
	}
	perA := rand.Intn(maxPer) + 6     // 6..maxPer+5
	perB := perA - (rand.Intn(3) + 1) // 1..3 cheaper per use
	uses := rand.Intn(maxUses) + 3    // 3..maxUses+2
	joinA := rand.Intn(25) + 8        // 8..32
	joinB := joinA + (perA-perB)*uses // B is dearer to join, to compensate
	pairs := []struct{ a, b, unit, plural, thing string }{
		{"Academia A", "Academia B", "visit", "visits", "gym"},
		{"Plano A", "Plano B", "month", "months", "plano de celular"},
		{"Estúdio A", "Estúdio B", "class", "classes", "studio"},
		{"Clube A", "Clube B", "round", "rounds", "clube de golfe"},
	}
	p := pairs[rand.Intn(len(pairs))]
	return generator.Problem{
		Question: fmt.Sprintf("%s cobra $%d para entrar e $%d por %s. %s cobra $%d para entrar e $%d por %s. Depois de quantos %s os dois %ss custam o mesmo?",
			p.a, joinA, perA, p.unit, p.b, joinB, perB, p.unit, p.plural, p.thing),
		Answer: strconv.Itoa(uses),
		Explanation: fmt.Sprintf("\\(%d + %dn = %d + %dn\\) → \\(%dn = %d\\) → \\(n = %d\\).",
			joinA, perA, joinB, perB, perA-perB, joinB-joinA, uses),
		Facts: map[string]string{
			"a": p.a, "b": p.b, "unit": p.unit, "thing": p.thing,
			"joinA": strconv.Itoa(joinA), "perA": strconv.Itoa(perA),
			"joinB": strconv.Itoa(joinB), "perB": strconv.Itoa(perB),
			"diff": strconv.Itoa(perA - perB), "gap": strconv.Itoa(joinB - joinA),
			"uses": strconv.Itoa(uses),
		},
	}
}

// ineqWordGen: a budget story answered by the greatest whole number that fits.
// The budget is deliberately off the boundary, so "at most" has one integer
// answer instead of sitting exactly on a step.
type ineqWordGen struct{}

func (g *ineqWordGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	maxPer, maxCount := 5, 8
	if ctx.KPOrdinal == 1 {
		maxPer, maxCount = 4, 6
	} else if ctx.KPOrdinal == 2 {
		maxPer, maxCount = 9, 12
	} else if ctx.KPOrdinal == 3 {
		maxPer, maxCount = 15, 20
	} else {
		if ctx.Difficulty >= 0.45 {
			maxPer, maxCount = 9, 12
		}
		if ctx.Difficulty >= 0.7 {
			maxPer, maxCount = 15, 20
		}
	}
	base := rand.Intn(15) + 5        // flat fee 5..19
	per := rand.Intn(maxPer-1) + 2   // 2..maxPer
	count := rand.Intn(maxCount) + 3 // 3..maxCount+2
	slack := rand.Intn(per)          // < per, so the answer is unique
	budget := base + per*count + slack
	room := budget - base // per*count + slack
	stories := []struct{ service, unit string }{
		{"taxi", "mile"},
		{"van de entrega", "kilometre"},
		{"caminhão de mudança", "mile"},
		{"caterer", "guest"},
	}
	s := stories[rand.Intn(len(stories))]
	return generator.Problem{
		Question: fmt.Sprintf("Uma %s cobra $%d mais $%d por %s. Você pode gastar no máximo $%d. Qual é o maior número inteiro de %ss que você pode pagar?",
			s.service, base, per, s.unit, budget, s.unit),
		Answer: strconv.Itoa(count),
		Explanation: fmt.Sprintf("\\(%d + %dm \\le %d\\) → \\(%dm \\le %d\\) → \\(m \\le %d\\), e %d %ss custariam %d, mais do que o orçamento permite, então \\(m = %d\\).",
			base, per, budget, per, room, room/per, count+1, s.unit, base+per*(count+1), count),
		Facts: map[string]string{
			"service": s.service, "unit": s.unit, "base": strconv.Itoa(base),
			"per": strconv.Itoa(per), "budget": strconv.Itoa(budget),
			"room": strconv.Itoa(room), "quotient": strconv.Itoa(room / per),
			"next": strconv.Itoa(count + 1), "next_cost": strconv.Itoa(base + per*(count+1)),
			"count": strconv.Itoa(count),
		},
	}
}

type literalEqGen struct{}

func (g *literalEqGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := rand.Intn(6) + 2
	b := rand.Intn(5) + 1
	return generator.Problem{
		Question:    fmt.Sprintf("Resolva para \\(y\\): \\(%dx + %dy = z\\)", a, b),
		Answer:      fmt.Sprintf("y = (z - %dx)/%d", a, b),
		Explanation: fmt.Sprintf("\\(%dy = z - %dx\\) → \\(y = \\frac{z - %dx}{%d}\\)", b, a, a, b),
		Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b)},
	}
}

type multiStepIneqGen struct{}

// multiStepIneqGen asks for the boundary of a two-step inequality: a x + b > c
// has the solution x > x when c - b is exactly a times the boundary. The earlier
// version added a random remainder to c, so the true boundary was a fraction
// (7x + 4 > 31 gives x > 27/7) while the answer was a whole number, and a learner
// who typed 27/7 or 3 6/7, was marked wrong for being right. The remainder is
// gone and the arithmetic is exact.
func (g *multiStepIneqGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	x := rand.Intn(8) + 2
	a := rand.Intn(6) + 2
	b := rand.Intn(10) + 1
	c := a*x + b
	return generator.Problem{
		Question:    fmt.Sprintf("Resolva \\(%dx + %d > %d\\). Qual é a fronteira do conjunto solução, o número que \\(x\\) deve exceder?", a, b, c),
		Answer:      fmt.Sprintf("%d", x),
		Explanation: fmt.Sprintf("\\(%dx + %d > %d\\) → \\(%dx > %d\\) → \\(x > %d\\)", a, b, c, a, a*x, x),
		Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "rhs": strconv.Itoa(c - b), "x": strconv.Itoa(x)},
	}
}

type compoundIneqGen struct{}

func (g *compoundIneqGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	x := rand.Intn(8) + 2
	b := rand.Intn(3) + 2
	c := rand.Intn(5) - 2
	// We want a < bx + c < d with exactly one integer solution x.
	// x satisfies: a < bx + c < d
	// x-1 fails: a >= b(x-1) + c
	// x+1 fails: b(x+1) + c >= d
	// So: a = b(x-1) + c + 1, d = bx + c + 1
	a := b*(x-1) + c + 1
	d := b*x + c + 1
	return generator.Problem{
		Question:    fmt.Sprintf("Resolva: \\(%d < %dx + %d < %d\\)", a, b, c, d),
		Answer:      fmt.Sprintf("%d", x),
		Explanation: fmt.Sprintf("\\(%d < %dx + %d < %d\\) → \\(%.1f < x < %.1f\\) → \\(x = %d\\)", a, b, c, d, float64(a-c)/float64(b), float64(d-c)/float64(b), x),
		Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "d": strconv.Itoa(d), "lo": fmt.Sprintf("%.1f", float64(a-c)/float64(b)), "hi": fmt.Sprintf("%.1f", float64(d-c)/float64(b)), "x": strconv.Itoa(x)},
	}
}

// ---------------------------------------------------------------------------
// Systems
// ---------------------------------------------------------------------------

type sysSubstitutionGen struct{}

func (g *sysSubstitutionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	x := rand.Intn(8) + 2
	y := rand.Intn(8) + 2
	return generator.Problem{
		// "Solve:" alone invited half an answer: a learner found x and wrote
		// "x = 2", which a tuple graded wrong because it wanted the pair
		// (report 147). The stem now says which form to use.
		Question:    fmt.Sprintf("Resolva o sistema \\(y = %d\\), \\(x + y = %d\\). Dê ambos os valores como \\((x, y)\\).", y, x+y),
		Answer:      fmt.Sprintf("(%d,%d)", x, y),
		Explanation: fmt.Sprintf("Substitua \\(y=%d\\): \\(x + %d = %d\\) → \\(x = %d\\). Solução: \\((%d,%d)\\)", y, y, x+y, x, x, y),
		Facts:       map[string]string{"y": strconv.Itoa(y), "sum": strconv.Itoa(x + y), "x": strconv.Itoa(x)},
	}
}

type sysEliminationGen struct{}

func (g *sysEliminationGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	x := rand.Intn(8) + 2
	y := rand.Intn(8) + 2
	a := rand.Intn(5) + 2
	b := rand.Intn(5) + 2
	// The x coefficients must differ, or both equations are the same one and
	// the system has no unique solution: report 229 quoted
	// "6x + 4y = 50, 6x + 4y = 50" and no answer could be right.
	c := a
	for c == a {
		c = rand.Intn(5) + 2
	}
	eq1 := a*x + b*y
	eq2 := c*x + b*y
	return generator.Problem{
		Question:    fmt.Sprintf("Resolva o sistema \\(%dx + %dy = %d\\), \\(%dx + %dy = %d\\). Dê ambos os valores como \\((x, y)\\).", a, b, eq1, c, b, eq2),
		Answer:      fmt.Sprintf("(%d,%d)", x, y),
		Explanation: fmt.Sprintf("Subtraia: \\(%dx = %d\\) → \\(x = %d\\); \\(y = %d\\). Solução: \\((%d,%d)\\)", a-c, eq1-eq2, x, y, x, y),
		Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "eq1": strconv.Itoa(eq1), "eq2": strconv.Itoa(eq2), "coef": strconv.Itoa(a - c), "rhs": strconv.Itoa(eq1 - eq2), "x": strconv.Itoa(x), "y": strconv.Itoa(y)},
	}
}

type sysWordGen struct{}

func (g *sysWordGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// The numbers are drawn so the bigger one comes first in the algebra and
	// the answer, which is what the question asks for: "smaller first". Before
	// this the pair was drawn independently, so a draw with a < b printed a
	// negative difference and answered larger-first, and a learner who read the
	// question and wrote the smaller number first was marked wrong (report 218).
	small := rand.Intn(8) + 3
	big := small + rand.Intn(6) + 1
	sum := big + small
	diff := big - small
	return generator.Problem{
		Question:    fmt.Sprintf("Dois números somam %d e diferem em %d. Encontre ambos os números (menor primeiro).", sum, diff),
		Answer:      fmt.Sprintf("%d,%d", small, big),
		Explanation: fmt.Sprintf("\\(x + y = %d\\), \\(x - y = %d\\). Some: \\(2x = %d\\) → \\(x = %d\\). \\(y = %d\\)", sum, diff, sum+diff, big, small),
		Facts:       map[string]string{"sum": strconv.Itoa(sum), "diff": strconv.Itoa(diff), "two_x": strconv.Itoa(sum + diff), "big": strconv.Itoa(big), "small": strconv.Itoa(small)},
	}
}

// ---------------------------------------------------------------------------
// Polynomials
// ---------------------------------------------------------------------------

type polyConceptGen struct{}

func (g *polyConceptGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// The schema describes the leading term, so the degree question stays and
	// the coefficient and exponent move. The exponent runs to 9 because above
	// that the printed term stops being readable at a glance.
	coeff := rand.Intn(11) + 2
	exp := rand.Intn(8) + 2
	return generator.Problem{
		Question:    fmt.Sprintf("Qual é o grau de \\(%dx^{%d} + 3x + 1\\)?", coeff, exp),
		Answer:      fmt.Sprintf("%d", exp),
		Explanation: fmt.Sprintf("O maior expoente é %d, então o grau é %d.", exp, exp),
		Facts:       map[string]string{"coeff": strconv.Itoa(coeff), "exp": strconv.Itoa(exp)},
	}
}

type polyAddSubGen struct{}

func (g *polyAddSubGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := rand.Intn(5) + 2
	b := rand.Intn(5) + 2
	c := rand.Intn(5) + 1
	return generator.Problem{
		Question:    fmt.Sprintf("Simplifique: \\((%dx^{2} + %dx) + (%dx^{2} + %dx)\\)", a, c, b, c),
		Answer:      fmt.Sprintf("%dx^2 + %dx", a+b, 2*c),
		Explanation: fmt.Sprintf("\\(%dx^{2} + %dx^{2} = %dx^{2}\\); \\(%dx + %dx = %dx\\)", a, b, a+b, c, c, 2*c),
		Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "a2": strconv.Itoa(a + b), "c1": strconv.Itoa(2 * c)},
	}
}

type polyMultMonoGen struct{}

func (g *polyMultMonoGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := rand.Intn(5) + 2
	b := rand.Intn(5) + 2
	c := rand.Intn(5) + 1
	return generator.Problem{
		Question:    fmt.Sprintf("Simplifique: \\(%dx(%dx + %d)\\)", a, b, c),
		Answer:      fmt.Sprintf("%dx^2 + %dx", a*b, a*c),
		Explanation: fmt.Sprintf("\\(%dx(%dx) + %dx(%d) = %dx^{2} + %dx\\)", a, b, a, c, a*b, a*c),
		Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "ab": strconv.Itoa(a * b), "ac": strconv.Itoa(a * c)},
	}
}

type polyFoilGen struct{}

func (g *polyFoilGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := rand.Intn(6) + 1
	b := rand.Intn(6) + 1
	c := rand.Intn(6) + 1
	d := rand.Intn(6) + 1
	return generator.Problem{
		Question: fmt.Sprintf("Simplifique: \\((%dx + %d)(%dx + %d)\\)", a, b, c, d),
		Answer:   fmt.Sprintf("%dx^2 + %dx + %d", a*c, a*d+b*c, b*d),
		Explanation: fmt.Sprintf("FOIL: \\(%dx^{2} + %dx + %dx + %d = %dx^{2} + %dx + %d\\)",
			a*c, a*d, b*c, b*d, a*c, a*d+b*c, b*d),
		Facts: map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "d": strconv.Itoa(d), "ac": strconv.Itoa(a * c), "ad": strconv.Itoa(a * d), "bc": strconv.Itoa(b * c), "bd": strconv.Itoa(b * d), "mid": strconv.Itoa(a*d + b*c)},
	}
}

type polySpecialGen struct{}

func (g *polySpecialGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := rand.Intn(6) + 1
	b := rand.Intn(5) + 1
	return generator.Problem{
		Question: fmt.Sprintf("Simplifique: \\((%dx + %d)^{2}\\)", a, b),
		Answer:   fmt.Sprintf("%dx^2 + %dx + %d", a*a, 2*a*b, b*b),
		Explanation: fmt.Sprintf("\\((%dx)^{2} + 2(%dx)(%d) + %d^{2} = %dx^{2} + %dx + %d\\)",
			a, a, b, b, a*a, 2*a*b, b*b),
		Facts: map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "a2": strconv.Itoa(a * a), "mid": strconv.Itoa(2 * a * b), "b2": strconv.Itoa(b * b)},
	}
}

// ---------------------------------------------------------------------------
// Factoring
// ---------------------------------------------------------------------------

type factorGCFGen struct{}

func (g *factorGCFGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	f := rand.Intn(5) + 2
	a := f * (rand.Intn(5) + 2)
	b := f * (rand.Intn(5) + 1)
	return generator.Problem{
		Question:    fmt.Sprintf("Fatore: \\(%dx + %d\\)", a, b),
		Answer:      fmt.Sprintf("%d(%dx + %d)", f, a/f, b/f),
		Explanation: fmt.Sprintf("O MDC é %d: \\(%dx + %d = %d(%dx + %d)\\)", f, a, b, f, a/f, b/f),
		Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "gcf": strconv.Itoa(f), "out_a": strconv.Itoa(a / f), "out_b": strconv.Itoa(b / f)},
	}
}

type factorTrinomialGen struct{}

// Grade compares the factors the learner wrote, not their punctuation. Report
// 500 answered "(x+6) , (x+2)": the factorisation was right, and the
// exact-string grader rejected the comma and the space. Multiplication
// commutes, so either order is the same factorisation.
func (g *factorTrinomialGen) Grade(expected, userAnswer string) grader.Result {
	want := normaliseFactors(expected)
	got := normaliseFactors(userAnswer)
	if got != "" && (got == want || got == swapFactorOrder(want)) {
		return grader.Result{Correct: true, Score: 1}
	}
	return grader.Result{
		Correct:  false,
		Score:    0,
		Feedback: "Multiplique os dois binômios para verificar que eles dão a expressão original.",
	}
}

func normaliseFactors(value string) string {
	r := strings.NewReplacer(" ", "", "\t", "", ",", "", "·", "", "⋅", "", "×", "", "*", "")
	return strings.ToLower(strings.TrimSpace(r.Replace(value)))
}

func swapFactorOrder(product string) string {
	middle := strings.Index(product, ")(")
	if middle < 0 || !strings.HasSuffix(product, ")") {
		return ""
	}
	return product[middle+2:] + product[:middle+1]
}

func (g *factorTrinomialGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	r1 := rand.Intn(6) + 1
	r2 := rand.Intn(6) + 1
	b := r1 + r2
	c := r1 * r2
	return generator.Problem{
		Question:    fmt.Sprintf("Fatore: \\(x^{2} + %dx + %d\\). Escreva o produto de dois binômios. (insira um produto)", b, c),
		Answer:      fmt.Sprintf("(x + %d)(x + %d)", r1, r2),
		Explanation: fmt.Sprintf("Encontre dois números que multiplicados dão %d e somados dão %d: %d e %d.", c, b, r1, r2),
		Facts:       map[string]string{"q": formatQuadratic(b, c), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "r1": strconv.Itoa(r1), "r2": strconv.Itoa(r2)},
	}
}

type factorDiffSquaresGen struct{}

func (g *factorDiffSquaresGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := waveKP(ctx)
	// The expression stays x^2 - a^2. The ordinal draws a from a different
	// band, so the three branches factor different squares.
	var a int
	switch kp {
	case 2:
		a = rand.Intn(15) + 16 // 16..30
	case 3:
		a = rand.Intn(20) + 31 // 31..50
	default:
		a = rand.Intn(14) + 2 // 2..15
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Fatore: \\(x^{2} - %d\\)", a*a),
		Answer:      fmt.Sprintf("(x + %d)(x - %d)", a, a),
		Explanation: fmt.Sprintf("\\(x^{2} - %d = (x + %d)(x - %d)\\)", a*a, a, a),
		Facts:       map[string]string{"a2": strconv.Itoa(a * a), "a": strconv.Itoa(a)},
		KPOrdinal:   kp,
	}
}

type factorACMethodGen struct{}

func (g *factorACMethodGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// The concept is "ax^2 + bx + c by the AC method", so the leading
	// coefficient must not be 1, and the printed trinomial must be the product
	// the answer claims. It used to draw the leading coefficient as a sum
	// offset (b = a + r1*r2) while answering (x + r1)(x + r2), so x^2 + 9x + 1
	// was served with (x+1)(x+1), which multiplies out to x^2 + 2x + 1. Report
	// 196 quoted exactly that pair.
	//
	// (ax + q)(x + s) = ax^2 + (as + q)x + qs, and the two numbers the method
	// looks for are as and q: they multiply to ac = a*qs and add to b.
	a := rand.Intn(4) + 2
	q := rand.Intn(5) + 1
	s := rand.Intn(5) + 1
	b := a*s + q
	c := q * s
	ac := a * c
	return generator.Problem{
		Question: fmt.Sprintf("Fatore: \\(%dx^{2} + %dx + %d\\)", a, b, c),
		Answer:   fmt.Sprintf("(%dx + %d)(x + %d)", a, q, s),
		Explanation: fmt.Sprintf("Multiplique o coeficiente líder pela constante: \\(%d \\times %d = %d\\). "+
			"Os dois números que multiplicados dão %d e somados dão %d são %d e %d. "+
			"Separe o termo do meio e agrupe: \\(%dx^{2} + %dx + %dx + %d = %dx(x + %d) + %d(x + %d) = (%dx + %d)(x + %d)\\).",
			a, c, ac, ac, b, a*s, q, a, a*s, q, c, a, s, q, s, a, q, s),
		Facts: map[string]string{
			"a":  strconv.Itoa(a),
			"b":  strconv.Itoa(b),
			"c":  strconv.Itoa(c),
			"ac": strconv.Itoa(ac),
			"m":  strconv.Itoa(a * s),
			"n":  strconv.Itoa(q),
			"s":  strconv.Itoa(s),
		},
	}
}

// ---------------------------------------------------------------------------
// Quadratics
// ---------------------------------------------------------------------------

type quadSolveFactorGen struct{}

func (g *quadSolveFactorGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	r1 := rand.Intn(8) - 4
	r2 := rand.Intn(8) - 4
	b := -(r1 + r2)
	c := r1 * r2
	q := formatQuadratic(b, c)
	// A repeated root is one number, so the answer is one number. Written as
	// "-1,-1" it asked the learner to repeat themselves, and "-1" was rejected
	// for having the wrong number of parts (report 219).
	answer := fmt.Sprintf("%d,%d", r1, r2)
	explanation := fmt.Sprintf("Fatores: \\((x %+d)(x %+d) = 0\\), então \\(x = %d\\) ou \\(x = %d\\)", -r1, -r2, r1, r2)
	if r1 == r2 {
		answer = strconv.Itoa(r1)
		explanation = fmt.Sprintf("Fatores: \\((x %+d)^2 = 0\\), então \\(x = %d\\) é a única raiz", -r1, r1)
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Resolva: %s = 0", q),
		Answer:      answer,
		Explanation: explanation,
		Facts:       map[string]string{"q": q, "r1": strconv.Itoa(r1), "r2": strconv.Itoa(r2)},
	}
}

type quadCompleteSquareGen struct {
	mu           sync.Mutex
	lastQuestion string
}

func (g *quadCompleteSquareGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := waveKP(ctx)
	g.mu.Lock()
	// The task stays "x^2 + bx + __ is a perfect square", as the authored
	// schema names. KP1 uses a negative middle term, KP2 a positive one and
	// KP3 a larger mixed-sign band, so the three ordinals pose different
	// squares. The last question is compared as text because the sign now
	// varies as well as the magnitude.
	var r, b int
	var question string
	for attempt := 0; attempt < 20; attempt++ {
		switch kp {
		case 2:
			r = rand.Intn(12) + 1 // 1..12
			b = 2 * r
		case 3:
			r = rand.Intn(12) + 13 // 13..24
			b = 2 * r
			if rand.Intn(2) == 0 {
				b = -b
			}
		default:
			r = rand.Intn(12) + 1 // 1..12
			b = -2 * r
		}
		question = fmt.Sprintf("Complete o quadrado: \\(x^{2} %+dx + \\_\\_\\) para formar um trinômio quadrado perfeito.", b)
		if question != g.lastQuestion {
			break
		}
	}
	g.lastQuestion = question
	g.mu.Unlock()
	// The fact r is the number b/2 that goes into the binomial, not its
	// magnitude: with a negative middle term b/2 is negative, and the authored
	// schema reads b/2 = r. The answer r^2 is unchanged either way.
	r = b / 2
	return generator.Problem{
		Question:    question,
		Answer:      fmt.Sprintf("%d", r*r),
		Explanation: fmt.Sprintf("\\(\\left(\\frac{b}{2}\\right)^{2} = \\left(\\frac{%d}{2}\\right)^{2} = %d\\)", b, r*r),
		Facts:       map[string]string{"b": strconv.Itoa(b), "r": strconv.Itoa(r), "r2": strconv.Itoa(r * r)},
		KPOrdinal:   kp,
	}
}

type quadFormulaGen struct{}

// quadFormulaGen answers with the two roots. A repeated root is one number, and
// the concept grades numerically rather than as a tuple so that the order the
// learner writes the roots in does not decide the mark: a report on 22 October
// gave "5, 7" for the roots of x^2 - 12x + 35 and was marked wrong.
func (g *quadFormulaGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	r1 := rand.Intn(8) + 1
	r2 := rand.Intn(8) + 1
	b := -(r1 + r2)
	c := r1 * r2
	q := formatQuadratic(b, c)
	answer := fmt.Sprintf("%d,%d", r1, r2)
	explanation := fmt.Sprintf("\\(x = \\frac{%d \\pm \\sqrt{%d - 4(%d)}}{2} = %d\\) ou %d", b, b*b, c, r1, r2)
	if r1 == r2 {
		// The discriminant is zero, so both roots are the same number and the
		// answer is a single value rather than a list of two of it.
		answer = strconv.Itoa(r1)
		explanation = fmt.Sprintf("\\(x = \\frac{%d \\pm \\sqrt{0}}{2} = %d\\) duas vezes: a raiz é repetida.", b, r1)
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Resolva usando a fórmula de Bhaskara: %s = 0", q),
		Answer:      answer,
		Explanation: explanation,
		Facts:       map[string]string{"q": q, "b": strconv.Itoa(b), "c": strconv.Itoa(c), "b2": strconv.Itoa(b * b), "four_c": strconv.Itoa(4 * c), "disc": strconv.Itoa(b*b - 4*c), "r1": strconv.Itoa(r1), "r2": strconv.Itoa(r2)},
	}
}

type quadDiscriminantGen struct{}

func (g *quadDiscriminantGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	b := rand.Intn(10) - 5
	c := rand.Intn(20) - 10
	disc := b*b - 4*c
	count := "duas reais"
	if disc == 0 {
		count = "uma real"
	} else if disc < 0 {
		count = "nenhuma real"
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Qual é o discriminante de \\(x^{2} + %dx + %d = 0\\)? (digite um número)", b, c),
		Answer:      strconv.Itoa(disc),
		Explanation: fmt.Sprintf("O discriminante é \\(b^{2} - 4ac = %d^{2} - 4(%d) = %d\\), então a equação tem %s soluções.", b, c, disc, count),
		Facts: map[string]string{
			"b": strconv.Itoa(b), "c": strconv.Itoa(c), "b2": strconv.Itoa(b * b),
			"four_c": strconv.Itoa(4 * c), "disc": strconv.Itoa(disc), "count": count,
		},
	}
}

// ---------------------------------------------------------------------------
// Functions
// ---------------------------------------------------------------------------

type funcConceptGen struct{}

func (g *funcConceptGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := rand.Intn(5) + 2
	b := rand.Intn(5) + 1
	x := rand.Intn(5) + 1
	return generator.Problem{
		Question:    fmt.Sprintf("Se \\(f(x) = %dx + %d\\), qual é \\(f(%d)\\)?", a, b, x),
		Answer:      fmt.Sprintf("%d", a*x+b),
		Explanation: fmt.Sprintf("\\(f(%d) = %d(%d) + %d = %d\\)", x, a, x, b, a*x+b),
		Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "x": strconv.Itoa(x), "ax": strconv.Itoa(a * x), "y": strconv.Itoa(a*x + b)},
	}
}

type funcNotationGen struct{}

func (g *funcNotationGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := rand.Intn(5) + 2
	x := rand.Intn(5) + 1
	b := rand.Intn(5) + 1
	y := a*x + b
	return generator.Problem{
		Question:    fmt.Sprintf("\\(f(x) = %dx + %d\\). Encontre \\(x\\) quando \\(f(x) = %d\\).", a, b, y),
		Answer:      fmt.Sprintf("%d", x),
		Explanation: fmt.Sprintf("\\(%dx + %d = %d\\) → \\(%dx = %d\\) → \\(x = %d\\)", a, b, y, a, y-b, x),
		Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "y": strconv.Itoa(y), "rhs": strconv.Itoa(y - b), "x": strconv.Itoa(x)},
	}
}

type funcEvaluateGen struct{}

func (g *funcEvaluateGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := rand.Intn(5) + 2
	x := rand.Intn(5) + 2
	b := rand.Intn(5) + 1
	c := a*x + b
	return generator.Problem{
		Question:    fmt.Sprintf("\\(f(x) = %dx + %d\\). Encontre \\(f(%d)\\).", a, b, x),
		Answer:      fmt.Sprintf("%d", c),
		Explanation: fmt.Sprintf("\\(f(%d) = %d(%d) + %d = %d\\)", x, a, x, b, c),
		Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "x": strconv.Itoa(x), "ax": strconv.Itoa(a * x), "c": strconv.Itoa(c)},
	}
}

type funcLinearGen struct{}

func (g *funcLinearGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	m := rand.Intn(6) + 1
	if rand.Intn(2) == 0 {
		m = -m
	}
	b := rand.Intn(10) - 5
	switch rand.Intn(3) {
	case 0:
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é o coeficiente angular de \\(%s\\)? (digite um número)", formatLinear(m, b)),
			Answer:      strconv.Itoa(m),
			Explanation: fmt.Sprintf("Em \\(y = mx + b\\), o coeficiente angular é %d.", m),
			Facts:       map[string]string{"m": strconv.Itoa(m), "b": strconv.Itoa(b), "is_slope": "yes"},
		}
	case 1:
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é a interseção com o eixo y de \\(%s\\)? (digite um número)", formatLinear(m, b)),
			Answer:      strconv.Itoa(b),
			Explanation: fmt.Sprintf("Em \\(y = mx + b\\), a interseção com o eixo y é %d.", b),
			Facts:       map[string]string{"m": strconv.Itoa(m), "b": strconv.Itoa(b), "is_intercept": "yes"},
		}
	default:
		k := rand.Intn(6) + 1
		return generator.Problem{
			Question:    fmt.Sprintf("Se \\(f(x) = %s\\), qual é \\(f(%d)\\)? (digite um número)", formatLinear(m, b), k),
			Answer:      strconv.Itoa(m*k + b),
			Explanation: fmt.Sprintf("Substitua \\(x = %d\\): \\(%d(%d) + (%d) = %d\\).", k, m, k, b, m*k+b),
			Facts:       map[string]string{"m": strconv.Itoa(m), "b": strconv.Itoa(b), "x": strconv.Itoa(k), "value": strconv.Itoa(m*k + b)},
		}
	}
}

type funcQuadGen struct{}

func (g *funcQuadGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := rand.Intn(4) + 1
	b := rand.Intn(5) + 1
	return generator.Problem{
		Question:    fmt.Sprintf("\\(f(x) = %dx^{2} + %d\\). Encontre \\(f(2)\\).", a, b),
		Answer:      fmt.Sprintf("%d", 4*a+b),
		Explanation: fmt.Sprintf("\\(f(2) = %d(4) + %d = %d + %d = %d\\)", a, b, 4*a, b, 4*a+b),
		Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "four_a": strconv.Itoa(4 * a), "y": strconv.Itoa(4*a + b)},
	}
}

// ---------------------------------------------------------------------------
// Exponential & Logarithmic
// ---------------------------------------------------------------------------

type algExpConceptGen struct{}

func (g *algExpConceptGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := rand.Intn(8) + 2
	x := rand.Intn(6) + 1
	return generator.Problem{
		Question:    fmt.Sprintf("Se \\(f(x) = %d^{x}\\), encontre \\(f(%d)\\).", a, x),
		Answer:      fmt.Sprintf("%d", mathutil.IntPow(a, x)),
		Explanation: fmt.Sprintf("\\(%d^{%d} = %d\\)", a, x, mathutil.IntPow(a, x)),
		Facts:       map[string]string{"base": strconv.Itoa(a), "x": strconv.Itoa(x), "val": strconv.Itoa(mathutil.IntPow(a, x))},
	}
}

type algExpEvaluateGen struct{}

func (g *algExpEvaluateGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := rand.Intn(8) + 3
	x := rand.Intn(6) + 2
	return generator.Problem{
		Question:    fmt.Sprintf("Calcule: \\(%d^{%d}\\)", a, x),
		Answer:      fmt.Sprintf("%d", mathutil.IntPow(a, x)),
		Explanation: fmt.Sprintf("\\(%d^{%d} = %d\\)", a, x, mathutil.IntPow(a, x)),
		Facts:       map[string]string{"base": strconv.Itoa(a), "x": strconv.Itoa(x), "val": strconv.Itoa(mathutil.IntPow(a, x))},
	}
}

type logConceptGen struct{}

// The concept has three knowledge points: the definition, the basic
// identities, and the logarithmic function. The generator used to return the
// conversion prompt on every rung, so a learner who reached the identities or
// the function still saw only "write as a logarithm".
func (g *logConceptGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch ctx.KPOrdinal {
	case 2:
		return logIdentityProblem()
	case 3:
		return logarithmicFunctionProblem()
	default:
		return logDefinitionProblem()
	}
}

func logDefinitionProblem() generator.Problem {
	base := rand.Intn(3) + 2
	exp := rand.Intn(4) + 1
	val := mathutil.IntPow(base, exp)
	return generator.Problem{
		Question:    fmt.Sprintf("Se \\(%d^{%d} = %d\\), qual é \\(\\log_{%d}(%d)\\)? (digite um número)", base, exp, val, base, val),
		Answer:      strconv.Itoa(exp),
		Explanation: fmt.Sprintf("Um logaritmo responde ao expoente: \\(%d^{%d} = %d\\), então \\(\\log_{%d}(%d) = %d\\).", base, exp, val, base, val, exp),
		Facts:       map[string]string{"base": strconv.Itoa(base), "exp": strconv.Itoa(exp), "val": strconv.Itoa(val)},
	}
}

func logIdentityProblem() generator.Problem {
	base := rand.Intn(8) + 2
	switch rand.Intn(3) {
	case 0:
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é \\(\\log_{%d}(1)\\)? (digite um número)", base),
			Answer:      "0",
			Explanation: fmt.Sprintf("\\(%d^{0} = 1\\), então o logaritmo é 0.", base),
			Facts:       map[string]string{"base": strconv.Itoa(base), "value": "0"},
		}
	case 1:
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é \\(\\log_{%d}(%d)\\)? (digite um número)", base, base),
			Answer:      "1",
			Explanation: fmt.Sprintf("\\(%d^{1} = %d\\), então o logaritmo é 1.", base, base),
			Facts:       map[string]string{"base": strconv.Itoa(base), "value": "1"},
		}
	default:
		value := rand.Intn(8) + 2
		for value == base {
			value = rand.Intn(8) + 2
		}
		return generator.Problem{
			Question:    fmt.Sprintf("Simplifique \\(%d^{\\log_{%d}(%d)}\\). (digite um número)", base, base, value),
			Answer:      strconv.Itoa(value),
			Explanation: fmt.Sprintf("A exponencial e o logaritmo são inversas, então \\(%d^{\\log_{%d}(%d)} = %d\\).", base, base, value, value),
			Facts:       map[string]string{"base": strconv.Itoa(base), "value": strconv.Itoa(value)},
		}
	}
}

func logarithmicFunctionProblem() generator.Problem {
	base := rand.Intn(8) + 2
	k := rand.Intn(4) + 1
	x := mathutil.IntPow(base, k)
	return generator.Problem{
		Question:    fmt.Sprintf("Resolva \\(\\log_{%d}(x) = %d\\) para \\(x\\). (digite um número)", base, k),
		Answer:      strconv.Itoa(x),
		Explanation: fmt.Sprintf("Reescreva o logaritmo como uma exponencial: \\(x = %d^{%d} = %d\\).", base, k, x),
		Facts:       map[string]string{"base": strconv.Itoa(base), "exponent": strconv.Itoa(k), "x": strconv.Itoa(x)},
	}
}

type logEvaluateGen struct{}

func (g *logEvaluateGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	base := rand.Intn(9) + 2
	exp := rand.Intn(6) + 1
	val := mathutil.IntPow(base, exp)
	return generator.Problem{
		Question:    fmt.Sprintf("Calcule: \\(\\log_{%d}(%d)\\)", base, val),
		Answer:      fmt.Sprintf("%d", exp),
		Explanation: fmt.Sprintf("\\(%d^{%d} = %d\\), então \\(\\log_{%d}(%d) = %d\\)", base, exp, val, base, val, exp),
		Facts:       map[string]string{"base": strconv.Itoa(base), "exp": strconv.Itoa(exp), "val": strconv.Itoa(val)},
	}
}

type logPropertiesGen struct{}

func (g *logPropertiesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	base := rand.Intn(3) + 2
	a := mathutil.IntPow(base, rand.Intn(3)+1)
	b := mathutil.IntPow(base, rand.Intn(3)+2)
	return generator.Problem{
		Question:    fmt.Sprintf("Simplifique: \\(\\log_{%d}(%d \\times %d)\\)", base, a, b),
		Answer:      fmt.Sprintf("log_%d(%d) + log_%d(%d)", base, a, base, b),
		Explanation: fmt.Sprintf("log_b(xy) = log_b(x) + log_b(y)."),
		Facts:       map[string]string{"base": strconv.Itoa(base), "a": strconv.Itoa(a), "b": strconv.Itoa(b)},
	}
}

// ---------------------------------------------------------------------------
// Sequences
// ---------------------------------------------------------------------------

type seqArithGen struct{}

func (g *seqArithGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a1 := rand.Intn(10) + 1
	d := rand.Intn(5) + 2
	n := rand.Intn(5) + 3
	an := a1 + (n-1)*d
	return generator.Problem{
		Question:    fmt.Sprintf("Progressão aritmética: \\(%d, %d, %d, \\ldots\\) Encontre o termo %d.", a1, a1+d, a1+2*d, n),
		Answer:      fmt.Sprintf("%d", an),
		Explanation: fmt.Sprintf("\\(a_{n} = a_{1} + (n-1)d = %d + (%d)(%d) = %d\\)", a1, n-1, d, an),
		Facts:       map[string]string{"a1": strconv.Itoa(a1), "d": strconv.Itoa(d), "n": strconv.Itoa(n), "nm1": strconv.Itoa(n - 1), "an": strconv.Itoa(an)},
	}
}

type seqGeomGen struct{}

func (g *seqGeomGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a1 := rand.Intn(5) + 2
	r := rand.Intn(3) + 2
	// The question prints the first three terms, so asking for term 2 or 3
	// answers itself. Report 453 asked for term 3 of 5, 10, 20; start at 4.
	n := rand.Intn(4) + 4
	an := a1 * mathutil.IntPow(r, n-1)
	return generator.Problem{
		Question:    fmt.Sprintf("Progressão geométrica: \\(%d, %d, %d, \\ldots\\) Encontre o termo %d.", a1, a1*r, a1*r*r, n),
		Answer:      fmt.Sprintf("%d", an),
		Explanation: fmt.Sprintf("\\(a_{n} = a_{1} \\times r^{n-1} = %d \\times %d^{%d} = %d\\)", a1, r, n-1, an),
		Facts:       map[string]string{"a1": strconv.Itoa(a1), "r": strconv.Itoa(r), "n": strconv.Itoa(n), "nm1": strconv.Itoa(n - 1), "an": strconv.Itoa(an)},
	}
}

type seqSumArithGen struct{}

func (g *seqSumArithGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a1 := rand.Intn(10) + 1
	d := rand.Intn(5) + 2
	n := rand.Intn(6) + 2
	an := a1 + (n-1)*d
	sum := n * (a1 + an) / 2
	return generator.Problem{
		Question:    fmt.Sprintf("Encontre a soma da série aritmética: \\(%d + %d + %d + \\cdots\\) (primeiros %d termos).", a1, a1+d, a1+2*d, n),
		Answer:      fmt.Sprintf("%d", sum),
		Explanation: fmt.Sprintf("\\(S_{n} = \\frac{n(a_{1}+a_{n})}{2} = \\frac{%d(%d+%d)}{2} = %d\\)", n, a1, an, sum),
		Facts:       map[string]string{"n": strconv.Itoa(n), "a1": strconv.Itoa(a1), "an": strconv.Itoa(an), "ends": strconv.Itoa(a1 + an), "sum": strconv.Itoa(sum)},
	}
}

type seqSumGeoGen struct{}

func (g *seqSumGeoGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a1 := rand.Intn(5) + 2
	r := rand.Intn(3) + 2
	// Sum of first n terms: a1(1-r^n)/(1-r)
	// Keep values small
	n := rand.Intn(4) + 2
	rn := mathutil.IntPow(r, n)
	sum := a1 * (1 - rn) / (1 - r)
	return generator.Problem{
		Question:    fmt.Sprintf("Encontre a soma da série geométrica: \\(%d + %d + %d + \\cdots\\) (primeiros %d termos, \\(r=%d\\)).", a1, a1*r, a1*r*r, n, r),
		Answer:      fmt.Sprintf("%d", sum),
		Explanation: fmt.Sprintf("\\(S_{n} = \\frac{a_{1}(1-r^{n})}{1-r} = \\frac{%d(1-%d)}{1-%d} = %d\\)", a1, rn, r, sum),
		Facts:       map[string]string{"a1": strconv.Itoa(a1), "r": strconv.Itoa(r), "n": strconv.Itoa(n), "rn": strconv.Itoa(rn), "sum": strconv.Itoa(sum)},
	}
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

type frac struct{ num, den int }

func reduce(num, den int) frac {
	if num == 0 {
		return frac{0, 1}
	}
	g := mathutil.GCD(mathutil.Abs(num), den)
	n := num / g
	d := den / g
	if d < 0 {
		n, d = -n, -d
	}
	return frac{n, d}
}

func fracOrInt(num, den int) string {
	f := reduce(num, den)
	if f.den == 1 {
		return fmt.Sprintf("%d", f.num)
	}
	return fmt.Sprintf("%d/%d", f.num, f.den)
}

func formatLinear(m, b int) string {
	if b == 0 {
		return fmt.Sprintf("y = %dx", m)
	}
	if b < 0 {
		return fmt.Sprintf("y = %dx - %d", m, -b)
	}
	return fmt.Sprintf("y = %dx + %d", m, b)
}

// formatLinearExpr formats "ax + b" with proper signs, e.g. "3x - 5"
func formatLinearExpr(a, b int) string {
	if b == 0 {
		return fmt.Sprintf("%dx", a)
	}
	if b < 0 {
		return fmt.Sprintf("%dx - %d", a, -b)
	}
	return fmt.Sprintf("%dx + %d", a, b)
}

func formatQuadratic(b, c int) string {
	var parts []string
	parts = append(parts, "x^2")
	if b != 0 {
		if b == 1 {
			parts = append(parts, "+ x")
		} else if b == -1 {
			parts = append(parts, "- x")
		} else if b > 0 {
			parts = append(parts, fmt.Sprintf("+ %dx", b))
		} else {
			parts = append(parts, fmt.Sprintf("- %dx", -b))
		}
	}
	if c != 0 {
		if c > 0 {
			parts = append(parts, fmt.Sprintf("+ %d", c))
		} else {
			parts = append(parts, fmt.Sprintf("- %d", -c))
		}
	}
	return strings.Join(parts, " ")
}

type ineqTwoVarGen struct{}

func (g *ineqTwoVarGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	m := rand.Intn(4) + 1
	b := rand.Intn(6) - 3
	op := "<"
	if rand.Intn(2) == 0 {
		op = ">"
	}
	testX := rand.Intn(5) + 1
	boundary := m*testX + b
	answer := boundary - 1
	adjective := "largest"
	if op == ">" {
		answer = boundary + 1
		adjective = "smallest"
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Para \\(y %s %dx + %d\\) com \\(x = %d\\), qual é o %s valor inteiro de \\(y\\) que satisfaz a inequação? (digite um número)", op, m, b, testX, adjective),
		Answer:      strconv.Itoa(answer),
		Explanation: fmt.Sprintf("Em \\(x = %d\\) a fronteira é \\(y = %d\\), então o %s inteiro que satisfaz \\(y %s %d\\) é %d.", testX, boundary, adjective, op, boundary, answer),
		Facts:       map[string]string{"x": strconv.Itoa(testX), "m": strconv.Itoa(m), "b": strconv.Itoa(b), "op": op, "boundary": strconv.Itoa(boundary), "answer": strconv.Itoa(answer)},
	}
}

type conicCircleGen struct{}

func (g *conicCircleGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	h := rand.Intn(5) - 2
	k := rand.Intn(5) - 2
	r := rand.Intn(4) + 2
	r2 := r * r
	return generator.Problem{
		Question:    fmt.Sprintf("Qual é o raio de \\((x%+d)^{2} + (y%+d)^{2} = %d\\)?", -h, -k, r2),
		Answer:      fmt.Sprintf("%d", r),
		Explanation: fmt.Sprintf("O raio é \\(\\sqrt{%d} = %d\\)", r2, r),
		Facts:       map[string]string{"r2": strconv.Itoa(r2), "r": strconv.Itoa(r)},
	}
}

type conicEllipseGen struct{}

func (g *conicEllipseGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	h := rand.Intn(5) - 2
	k := rand.Intn(5) - 2
	a := rand.Intn(3) + 2
	b := rand.Intn(2) + 1
	for a <= b {
		b = rand.Intn(2) + 1
	}
	a2 := a * a
	b2 := b * b
	askMajor := rand.Intn(2) == 0
	label := "semieixo menor"
	val := b
	if askMajor {
		label = "semieixo maior"
		val = a
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Qual é o comprimento do %s eixo de \\(\\frac{(x%+d)^{2}}{%d} + \\frac{(y%+d)^{2}}{%d} = 1\\)?", label, -h, a2, -k, b2),
		Answer:      fmt.Sprintf("%d", val),
		Explanation: fmt.Sprintf("O comprimento do eixo %s é %d porque \\(%s^{2} = %d\\)", label, val, label[:6], val*val),
		Facts:       map[string]string{"label": label, "val": strconv.Itoa(val), "val2": strconv.Itoa(val * val)},
	}
}

// ============= conic =============

type conicParabolaGen struct{}

func (g *conicParabolaGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	h := rand.Intn(5) - 2
	k := rand.Intn(5) - 2
	p := rand.Intn(3) + 1
	if rand.Intn(2) == 0 {
		p = -p
	}
	if rand.Intn(2) == 0 {
		return generator.Problem{
			Question:    fmt.Sprintf("Parábola: \\((x%+d)^{2} = %d(y%+d)\\). Para qual direção ela se abre?", -h, 4*p, -k),
			Answer:      map[bool]string{true: "para cima", false: "para baixo"}[p > 0],
			Explanation: fmt.Sprintf("Se 4p > 0, abre para cima; se 4p < 0, abre para baixo. Aqui 4p = %d.", 4*p),
			Facts:       map[string]string{"p": strconv.Itoa(p), "four_p": strconv.Itoa(4 * p), "is_vertical_axis": "yes"},
		}
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Parábola: \\((y%+d)^{2} = %d(x%+d)\\). Para qual direção ela se abre?", -k, 4*p, -h),
		Answer:      map[bool]string{true: "para a direita", false: "para a esquerda"}[p > 0],
		Explanation: fmt.Sprintf("Se 4p > 0, abre para a direita; se 4p < 0, abre para a esquerda. Aqui 4p = %d.", 4*p),
		Facts:       map[string]string{"p": strconv.Itoa(p), "four_p": strconv.Itoa(4 * p), "is_horizontal_axis": "yes"},
	}
}

type conicHyperbolaGen struct{}

func (g *conicHyperbolaGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := rand.Intn(3) + 2
	b := rand.Intn(2) + 1
	h := rand.Intn(3) - 1
	k := rand.Intn(3) - 1
	if rand.Intn(2) == 0 {
		return generator.Problem{
			Question:    fmt.Sprintf("Hipérbole: \\(\\frac{(x%+d)^{2}}{%d} - \\frac{(y%+d)^{2}}{%d} = 1\\). Qual eixo é o transverso?", -h, a*a, -k, b*b),
			Answer:      "horizontal (eixo x)",
			Explanation: fmt.Sprintf("termo em x positivo → eixo transverso horizontal."),
			Facts:       map[string]string{"is_horizontal": "yes"},
		}
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Hipérbole: \\(\\frac{(y%+d)^{2}}{%d} - \\frac{(x%+d)^{2}}{%d} = 1\\). Qual eixo é o transverso?", -k, a*a, -h, b*b),
		Answer:      "vertical (eixo y)",
		Explanation: fmt.Sprintf("termo em y positivo → eixo transverso vertical."),
		Facts:       map[string]string{"is_vertical": "yes"},
	}
}

// ============= equations =============

type eqAbsValGen struct{}

// absValueTerm writes the inside of the absolute value without the
// "x + -1" that a bare %+d-style concatenation produces.
func absValueTerm(b int) string {
	switch {
	case b > 0:
		return fmt.Sprintf("x + %d", b)
	case b < 0:
		return fmt.Sprintf("x - %d", -b)
	default:
		return "x"
	}
}

func (g *eqAbsValGen) AnswerFormat() generator.AnswerFormat {
	return generator.AnswerFormat{Hint: "Ambas as soluções separadas por vírgula, por exemplo -3, 5", InputMode: "text"}
}

func (g *eqAbsValGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := rand.Intn(8) + 1
	b := rand.Intn(10) - 5
	term := absValueTerm(b)
	return generator.Problem{
		Question:    fmt.Sprintf("Resolva: \\(|%s| = %d\\)", term, a),
		Answer:      fmt.Sprintf("%d,%d", a-b, -a-b),
		Explanation: fmt.Sprintf("\\(%s = %d\\) ou \\(%s = -%d\\) → \\(x = %d\\) ou \\(x = %d\\)", term, a, term, a, a-b, -a-b),
		Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "r1": strconv.Itoa(a - b), "r2": strconv.Itoa(-a - b)},
	}
}

type eqBinomialGen struct{}

func (g *eqBinomialGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	r := rand.Intn(9) + 1
	k := rand.Intn(4) + 2
	rhs := mathutil.IntPow(k, r)
	return generator.Problem{
		Question:    fmt.Sprintf("Resolva: \\(x^{%d} = %d\\)", r, rhs),
		Answer:      fmt.Sprintf("%d", k),
		Explanation: fmt.Sprintf("\\(x^{%d} = %d\\) → \\(x = %d^{\\frac{1}{%d}} = %d\\)", r, rhs, rhs, r, k),
		Facts:       map[string]string{"r": strconv.Itoa(r), "rhs": strconv.Itoa(rhs), "k": strconv.Itoa(k)},
	}
}

type eqExpGen struct{}

func (g *eqExpGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	b := rand.Intn(4) + 2
	e := rand.Intn(4) + 1
	p := rand.Intn(3) + 1
	rhs := mathutil.IntPow(b, e+p)
	return generator.Problem{
		Question:    fmt.Sprintf("Resolva: \\(%d^{x-%d} = %d\\)", b, p, rhs),
		Answer:      fmt.Sprintf("%d", e+p),
		Explanation: fmt.Sprintf("\\(%d^{x-%d} = %d^{%d}\\) → \\(x-%d = %d\\) → \\(x = %d\\)", b, p, b, e+p, p, e, e+p),
		Facts:       map[string]string{"base": strconv.Itoa(b), "p": strconv.Itoa(p), "rhs": strconv.Itoa(rhs), "e": strconv.Itoa(e), "x": strconv.Itoa(e + p)},
	}
}

type extraneousRootsGen struct{}

func (g *extraneousRootsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type entry struct {
		question string
		answer   string
		exp      string
	}
	entries := []entry{
		{"Elevar ambos os lados de uma equação ao quadrado pode introduzir raízes estranhas? (sim/não)", "sim", "Elevar ao quadrado não é reversível: se a=b então a²=b², mas b²=a² não implica a=b (por exemplo, a=2, b=-2). Assim, elevar ao quadrado pode introduzir raízes estranhas; sempre verifique os candidatos na equação original."},
		{"Resolva \\(\\sqrt{x} = -2\\). Quantas soluções? (digite um número)", "0", "A raiz quadrada principal é sempre \\(\\geq 0\\), então \\(\\sqrt{x} = -2\\) não tem solução."},
		{"Os candidatos ao resolver \\(\\sqrt{x+3} = x-3\\) são \\(x = 1\\) e \\(x = 6\\). Qual deles satisfaz a equação original? (digite um número)", "6", "Verifique: \\(\\sqrt{1+3} = 2\\) mas \\(1-3 = -2\\), então \\(x=1\\) é estranha; \\(\\sqrt{6+3} = 3\\) e \\(6-3 = 3\\), então \\(x=6\\) funciona. Raízes estranhas satisfazem a equação elevada ao quadrado, mas não a original."},
		{"Se você multiplicar ambos os lados de uma equação por \\((x - 2)\\), deve verificar se \\(x = 2\\) é estranha? (sim/não)", "sim", "Se você multiplicar por algo que é igual a 0 para algum x, pode introduzir soluções estranhas; sempre substitua os candidatos de volta na equação original."},
	}
	e := entries[rand.Intn(len(entries))]
	return generator.Problem{
		Question: e.question, Answer: e.answer, Explanation: e.exp,
	}
}

type eqIrrationalGen struct{}

func (g *eqIrrationalGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := waveKP(ctx)
	// The equation stays sqrt(x) = k, the shape the authored schema names.
	// The ordinal draws k from a different band, so KP1 meets small roots,
	// KP2 medium ones and KP3 large ones instead of the same eight values.
	var x int
	switch kp {
	case 2:
		x = rand.Intn(12) + 14 // 14..25
	case 3:
		x = rand.Intn(15) + 26 // 26..40
	default:
		x = rand.Intn(12) + 2 // 2..13
	}
	k := x * x
	return generator.Problem{
		Question:    fmt.Sprintf("Resolva: \\(\\sqrt{x} = %d\\). (digite um número)", x),
		Answer:      fmt.Sprintf("%d", k),
		Explanation: fmt.Sprintf("Eleve ambos os lados ao quadrado: \\(x = %d^{2} = %d\\)", x, k),
		Facts:       map[string]string{"x": strconv.Itoa(x), "k": strconv.Itoa(k)},
		KPOrdinal:   kp,
	}
}

type eqLogGen struct{}

func (g *eqLogGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := waveKP(ctx)
	// The equation stays log_b(x) = e. The ordinal chooses the exponent band:
	// one or two steps, three or four, then five or six, so no two branches
	// share the same set of powers.
	b := rand.Intn(9) + 2 // 2..10
	var e int
	switch kp {
	case 2:
		e = rand.Intn(2) + 3 // 3..4
	case 3:
		e = rand.Intn(2) + 5 // 5..6
	default:
		e = rand.Intn(2) + 1 // 1..2
	}
	v := mathutil.IntPow(b, e)
	return generator.Problem{
		Question:    fmt.Sprintf("Resolva: \\(\\log_{%d}(x) = %d\\). (digite um número)", b, e),
		Answer:      fmt.Sprintf("%d", v),
		Explanation: fmt.Sprintf("\\(\\log_{%d}(x) = %d\\) → \\(x = %d^{%d} = %d\\)", b, e, b, e, v),
		Facts:       map[string]string{"base": strconv.Itoa(b), "e": strconv.Itoa(e), "v": strconv.Itoa(v)},
		KPOrdinal:   kp,
	}
}

type eqPolyGen struct{}

func (g *eqPolyGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	r1 := rand.Intn(6) - 3
	r2 := rand.Intn(6) - 3
	// (x - r1)(x - r2) = 0
	b := -(r1 + r2)
	c := r1 * r2
	q := formatQuadratic(b, c)
	return generator.Problem{
		Question:    fmt.Sprintf("Resolva o polinômio: %s = 0", q),
		Answer:      fmt.Sprintf("%d,%d", r1, r2),
		Explanation: fmt.Sprintf("\\((x %+d)(x %+d) = 0\\) → \\(x = %d\\) ou \\(x = %d\\)", -r1, -r2, r1, r2),
		Facts:       map[string]string{"q": q, "r1": strconv.Itoa(r1), "r2": strconv.Itoa(r2)},
	}
}

type eqRationalGen struct{}

func (g *eqRationalGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := rand.Intn(5) + 1
	b := rand.Intn(5) + 1
	// x must be a multiple of b/gcd(a,b), or a*x/b truncates and the printed
	// right side no longer solves the printed equation.
	step := b / mathutil.GCD(a, b)
	x := step * (rand.Intn(4) + 1)
	if x < 2 {
		x += step
	}
	rhs := a * x / b
	return generator.Problem{
		Question:    fmt.Sprintf("Resolva: \\(%dx/%d = %d\\)", a, b, rhs),
		Answer:      fmt.Sprintf("%d", x),
		Explanation: fmt.Sprintf("Multiplique ambos os lados por %d: \\(%dx = %d\\) → \\(x = %d\\)", b, a, rhs*b, x),
		Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "rhs": strconv.Itoa(rhs), "ax": strconv.Itoa(rhs * b), "x": strconv.Itoa(x)},
	}
}

type eqTrinomialGen struct{}

func (g *eqTrinomialGen) AnswerFormat() generator.AnswerFormat {
	return generator.AnswerFormat{
		Hint:      "O valor de x, por exemplo -6",
		InputMode: "numeric",
	}
}

func (g *eqTrinomialGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := waveKP(ctx)
	// x^2 + 2r x + r^2 = 0 stays the perfect-square trinomial the authored
	// schema names. The ordinal picks the size of r, so each branch poses a
	// different band of constants rather than the same six.
	var r int
	switch kp {
	case 2:
		r = rand.Intn(12) + 14 // 14..25
	case 3:
		r = rand.Intn(15) + 26 // 26..40
	default:
		r = rand.Intn(12) + 2 // 2..13
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Resolva para \\(x\\): \\(x^{2} + %dx + %d = 0\\). Digite o valor de \\(x\\).", 2*r, r*r),
		Answer:      fmt.Sprintf("%d", -r),
		Explanation: fmt.Sprintf("\\((x + %d)^{2} = 0\\) → \\(x = %d\\)", r, -r),
		Facts:       map[string]string{"r": strconv.Itoa(r), "coef": strconv.Itoa(2 * r), "const": strconv.Itoa(r * r), "x": strconv.Itoa(-r)},
		KPOrdinal:   kp,
	}
}

// ============= functions =============

type funcAbsValGen struct{}

func (g *funcAbsValGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// The authored walkthrough fixes the shape as f(x) = |x| evaluated at x, so
	// the widening is the range of x rather than a second family of functions.
	x := rand.Intn(81) - 40
	return generator.Problem{
		Question:    fmt.Sprintf("Se \\(f(x) = |x|\\), qual é \\(f(%d)\\)?", x),
		Answer:      fmt.Sprintf("%d", mathutil.Abs(x)),
		Explanation: fmt.Sprintf("\\(|%d| = %d\\)", x, mathutil.Abs(x)),
		Facts:       map[string]string{"x": strconv.Itoa(x), "abs": strconv.Itoa(mathutil.Abs(x))},
	}
}

type funcCompositeGen struct{}

func (g *funcCompositeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	x := rand.Intn(5) + 1
	a := rand.Intn(4) + 1
	b := rand.Intn(4) + 1
	return generator.Problem{
		Question:    fmt.Sprintf("Se \\(f(x) = %dx\\) e \\(g(x) = x + %d\\), qual é \\(f(g(%d))\\)?", a, b, x),
		Answer:      fmt.Sprintf("%d", a*(x+b)),
		Explanation: fmt.Sprintf("\\(g(%d) = %d+%d = %d\\). \\(f(g(%d)) = f(%d) = %d \\times %d = %d\\)", x, x, b, x+b, x, x+b, a, x+b, a*(x+b)),
		Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "x": strconv.Itoa(x), "gx": strconv.Itoa(x + b), "y": strconv.Itoa(a * (x + b))},
	}
}

type funcDirichletGen struct{}

func (g *funcDirichletGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch rand.Intn(4) {
	case 0:
		// Rational input evaluations
		type ratSpec struct {
			val string
		}
		rats := []ratSpec{
			{"1/2"}, {"-1/2"}, {"2/3"}, {"-3/4"}, {"5/7"}, {"-7/9"},
			{"4/5"}, {"-1/3"}, {"8/5"}, {"-5/6"}, {"22/7"}, {"0"},
			{"1"}, {"-4"}, {"12"}, {"3/8"}, {"-9/2"}, {"7/10"},
		}
		r := rats[rand.Intn(len(rats))]
		return generator.Problem{
			Question:    fmt.Sprintf("Para a função de Dirichlet D(x) (1 nos racionais, 0 nos irracionais), quanto é D(%s)? (digite um número)", r.val),
			Answer:      "1",
			Explanation: fmt.Sprintf("%s é um número racional, então por definição D(%s) = 1.", r.val, r.val),
			Facts:       map[string]string{"input": r.val, "kind": "rational", "answer": "1"},
		}
	case 1:
		// Irrational input evaluations
		type irratSpec struct {
			val string
		}
		irrats := []irratSpec{
			{"\\sqrt{2}"}, {"\\sqrt{3}"}, {"\\sqrt{5}"}, {"\\pi"}, {"e"},
			{"\\sqrt{7}"}, {"\\pi/2"}, {"\\pi/4"}, {"\\sqrt{11}"}, {"\\ln(2)"},
			{"1 + \\sqrt{2}"}, {"\\sqrt{10}"}, {"2\\pi"}, {"\\sqrt{6}"},
		}
		ir := irrats[rand.Intn(len(irrats))]
		return generator.Problem{
			Question:    fmt.Sprintf("Para a função de Dirichlet D(x) (1 nos racionais, 0 nos irracionais), quanto é D(%s)? (digite um número)", ir.val),
			Answer:      "0",
			Explanation: fmt.Sprintf("%s é um número irracional, então por definição D(%s) = 0.", ir.val, ir.val),
			Facts:       map[string]string{"input": ir.val, "kind": "irrational", "answer": "0"},
		}
	case 2:
		// Scaled combination a * D(x) + b
		a := rand.Intn(6) + 2
		b := rand.Intn(6) + 1
		isRat := rand.Intn(2) == 0
		if isRat {
			rats := []string{"3/5", "-2/7", "5/2", "1/4", "-4/3", "7/8"}
			val := rats[rand.Intn(len(rats))]
			ans := strconv.Itoa(a + b)
			return generator.Problem{
				Question:    fmt.Sprintf("Seja D(x) a função de Dirichlet. Quanto é %d D(%s) + %d? (digite um número)", a, val, b),
				Answer:      ans,
				Explanation: fmt.Sprintf("Como %s é racional, D(%s) = 1. Assim, %d(1) + %d = %s.", val, val, a, b, ans),
				Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "input": val, "answer": ans},
			}
		}
		irrats := []string{"\\sqrt{3}", "\\pi", "e", "\\sqrt{5}", "\\pi/3"}
		val := irrats[rand.Intn(len(irrats))]
		ans := strconv.Itoa(b)
		return generator.Problem{
			Question:    fmt.Sprintf("Seja D(x) a função de Dirichlet. Quanto é %d D(%s) + %d? (digite um número)", a, val, b),
			Answer:      ans,
			Explanation: fmt.Sprintf("Como %s é irracional, D(%s) = 0. Assim, %d(0) + %d = %s.", val, val, a, b, ans),
			Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "input": val, "answer": ans},
		}
	default:
		// Conceptual properties
		type propSpec struct {
			q   string
			ans string
			exp string
		}
		props := []propSpec{
			{"A função de Dirichlet é contínua em algum ponto? (sim/não)", "não", "A função de Dirichlet é descontínua em todo ponto real, pois tanto os racionais quanto os irracionais são densos."},
			{"A função de Dirichlet é periódica? (sim/não)", "sim", "A função de Dirichlet é periódica, com todo número racional como período."},
			{"A função de Dirichlet tem um período fundamental (o menor período positivo)? (sim/não)", "não", "Não existe o menor número racional positivo, então não existe período fundamental."},
			{"A função de Dirichlet é integrável à Riemann em [0, 1]? (sim/não)", "não", "As somas superiores de Darboux são iguais a 1 e as inferiores a 0, então ela não é integrável à Riemann."},
			{"A função de Dirichlet é integrável à Lebesgue em [0, 1]? (sim/não)", "sim", "Os racionais têm medida de Lebesgue 0, então a função é igual a 0 quase em toda parte e é integrável à Lebesgue."},
			{"Qual é a integral de Lebesgue da função de Dirichlet em [0, 1]? (digite um número)", "0", "Como os racionais têm medida 0, a integral de Lebesgue em [0, 1] é exatamente 0."},
			{"A função de Dirichlet é uma função par que satisfaz D(-x) = D(x)? (sim/não)", "sim", "-x é racional se e somente se x é racional, então D(-x) = D(x)."},
			{"A função de Dirichlet é limitada na reta real? (sim/não)", "sim", "A imagem de D(x) é {0, 1}, que é limitada."},
		}
		p := props[rand.Intn(len(props))]
		return generator.Problem{
			Question:    p.q,
			Answer:      p.ans,
			Explanation: p.exp,
			Facts:       map[string]string{"question": p.q, "answer": p.ans},
		}
	}
}

type funcDomainGen struct{}

func (g *funcDomainGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type entry struct {
		question string
		answer   string
		exp      string
	}
	entries := []entry{
		{"O que é excluído do domínio de \\(f(x) = 1/x\\)? (digite um número)", "0", "A divisão por zero é indefinida, então \\(x\\) não pode ser 0. O domínio é todos os reais não nulos."},
		{"Qual é o menor inteiro no domínio de \\(f(x) = \\sqrt{x}\\)? (digite um número)", "0", "A raiz quadrada de um número negativo não é real, então o domínio é \\(x \\geq 0\\); o menor inteiro nele é 0."},
		{"Qual é o menor inteiro no domínio de \\(f(x) = \\ln(x)\\)? (digite um número)", "1", "O logaritmo natural de zero ou de números negativos é indefinido, então o domínio é \\(x > 0\\); o menor inteiro nele é 1."},
		{"O que é excluído do domínio de \\(f(x) = 1/(x-2)\\)? (digite um número)", "2", "O denominador é zero em \\(x = 2\\), então 2 é excluído do domínio."},
	}
	e := entries[rand.Intn(len(entries))]
	return generator.Problem{
		Question: e.question, Answer: e.answer, Explanation: e.exp,
	}
}

type funcEvenOddGen struct{}

func (g *funcEvenOddGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := waveKP(ctx)
	type entry struct{ expr, parity, why string }
	var entries []entry
	// Even families. The power is at least two so every term is a genuine
	// even function and the classification cannot be ambiguous.
	for n := 1; n <= 8; n++ {
		exp := 2 * n
		entries = append(entries, entry{
			expr:   fmt.Sprintf("x^{%d}", exp),
			parity: "par",
			why:    fmt.Sprintf("\\((-x)^{%d} = x^{%d}\\)", exp, exp),
		})
	}
	for c := 2; c <= 5; c++ {
		for n := 1; n <= 3; n++ {
			exp := 2 * n
			entries = append(entries, entry{
				expr:   fmt.Sprintf("%dx^{%d}", c, exp),
				parity: "par",
				why:    fmt.Sprintf("\\(%d(-x)^{%d} = %dx^{%d}\\)", c, exp, c, exp),
			})
		}
	}
	for n := 1; n <= 4; n++ {
		exp := 2 * n
		entries = append(entries, entry{
			expr:   fmt.Sprintf("x^{%d} + %d", exp, n),
			parity: "par",
			why:    fmt.Sprintf("\\((-x)^{%d} + %d = x^{%d} + %d\\)", exp, n, exp, n),
		})
	}
	entries = append(entries,
		entry{"|x|", "par", "\\(|-x| = |x|\\)"},
		entry{"\\cos(x)", "par", "\\(\\cos(-x) = \\cos(x)\\)"},
		entry{"x^{4} + x^{2}", "par", "ambos os termos são potências pares de \\(x\\)"},
		entry{"x^{6} + x^{4}", "par", "ambos os termos são potências pares de \\(x\\)"},
		entry{"|x| + 3", "par", "\\(|-x| + 3 = |x| + 3\\)"},
	)
	// Odd families.
	for n := 1; n <= 8; n++ {
		exp := 2*n + 1
		entries = append(entries, entry{
			expr:   fmt.Sprintf("x^{%d}", exp),
			parity: "ímpar",
			why:    fmt.Sprintf("\\((-x)^{%d} = -x^{%d}\\)", exp, exp),
		})
	}
	for c := 2; c <= 5; c++ {
		for n := 1; n <= 3; n++ {
			exp := 2*n + 1
			entries = append(entries, entry{
				expr:   fmt.Sprintf("%dx^{%d}", c, exp),
				parity: "ímpar",
				why:    fmt.Sprintf("\\(%d(-x)^{%d} = -%dx^{%d}\\)", c, exp, c, exp),
			})
		}
	}
	entries = append(entries,
		entry{"\\sin(x)", "ímpar", "\\(\\sin(-x) = -\\sin(x)\\)"},
		entry{"x^{3} + x", "ímpar", "ambos os termos são potências ímpares de \\(x\\)"},
		entry{"x^{5} + x^{3}", "ímpar", "ambos os termos são potências ímpares de \\(x\\)"},
		entry{"\\sin(x) + x^{3}", "ímpar", "a soma de funções ímpares é ímpar"},
	)

	// KP1 compares both symmetries, KP2 stays on even functions and KP3 stays
	// on odd ones, so the ordinal changes the family under test.
	var pool []entry
	for _, e := range entries {
		if kp == 2 && e.parity != "par" {
			continue
		}
		if kp == 3 && e.parity != "ímpar" {
			continue
		}
		pool = append(pool, e)
	}
	e := pool[rand.Intn(len(pool))]
	return generator.Problem{
		Question:    fmt.Sprintf("\\(f(x) = %s\\) é par ou ímpar?", e.expr),
		Answer:      e.parity,
		Explanation: fmt.Sprintf("Para \\(f(x) = %s\\), %s. Logo, a função é %s.", e.expr, e.why, e.parity),
		Facts:       map[string]string{"function": e.expr, "parity": e.parity, "answer": e.parity},
		KPOrdinal:   kp,
	}
}

type graphAnalysisGen struct{}

func (g *graphAnalysisGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type entry struct {
		question string
		answer   string
		exp      string
	}
	entries := []entry{
		{"Para \\(f(x) = 3x + 2\\), quanto é \\(f(0)\\)? (digite um número)", "2", "A interseção com o eixo y é f(0), o valor de saída quando x = 0. Aqui, \\(f(0) = 3(0)+2 = 2\\)."},
		{"Qual é a interseção com o eixo x de \\(f(x) = 2x - 4\\)? (insira um número)", "2", "As interseções com o eixo x são as raízes/soluções reais de f(x) = 0: \\(2x-4 = 0\\) resulta em \\(x = 2\\)."},
		{"Se \\(f'(x) > 0\\) em um intervalo, \\(f\\) é crescente nesse intervalo? (sim/não)", "sim", "Uma derivada positiva significa que a função é crescente nesse intervalo."},
		{"\\(f(x) = 1/(x-2)\\) tem uma assíntota vertical em \\(x = 2\\)? (sim/não)", "sim", "Quando \\(x \\to 2\\), \\(f(x) \\to \\pm\\infty\\): uma assíntota vertical em x = a significa que a função tende a ±∞ nesse x."},
	}
	e := entries[rand.Intn(len(entries))]
	return generator.Problem{
		Question: e.question, Answer: e.answer, Explanation: e.exp,
	}
}

type funcInverseGen struct{}

func (g *funcInverseGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := rand.Intn(5) + 2
	b := rand.Intn(10) - 5
	return generator.Problem{
		Question:    fmt.Sprintf("Se \\(f(x) = %dx + %d\\), qual é \\(f^{-1}(x)\\)?", a, b),
		Answer:      fmt.Sprintf("(x %+d)/%d", -b, a),
		Explanation: fmt.Sprintf("\\(y = %dx + %d\\) → \\(x = \\frac{y %+d}{%d}\\) → \\(f^{-1}(x) = \\frac{x %+d}{%d}\\)", a, b, -b, a, -b, a),
		Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "neg_b": strconv.Itoa(-b)},
	}
}

type monotonicityGen struct{}

func (g *monotonicityGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// The authored walkthrough describes f(x) = ax and asks which way it goes,
	// so the slope is the only free parameter. Both signs must stay reachable,
	// otherwise the question is answerable without reading it.
	a := rand.Intn(25) + 1
	if rand.Intn(2) == 0 {
		a = -a
	}
	return generator.Problem{
		Question:    fmt.Sprintf("\\(f(x) = %dx\\) é crescente ou decrescente em \\(\\mathbb{R}\\)?", a),
		Answer:      map[bool]string{true: "increasing", false: "decreasing"}[a > 0],
		Explanation: fmt.Sprintf("Coeficiente angular = %d. Coeficiente angular %s significa que a função é %s.", a, map[bool]string{true: "Positivo", false: "Negativo"}[a > 0], map[bool]string{true: "increasing", false: "decreasing"}[a > 0]),
		Facts:       map[string]string{"a": strconv.Itoa(a), "dir": map[bool]string{true: "increasing", false: "decreasing"}[a > 0], "sign": map[bool]string{true: "positive", false: "negative"}[a > 0]},
	}
}

type funcRationalGen struct{}

func (g *funcRationalGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// The authored walkthrough describes a/(x - b), so only a and b are free.
	// b reaches further than a because the asymptote is what the learner reads.
	a := rand.Intn(9) + 1
	b := rand.Intn(15) + 1
	return generator.Problem{
		Question:    fmt.Sprintf("Qual é a assíntota vertical de \\(f(x) = \\frac{%d}{x-%d}\\)?", a, b),
		Answer:      fmt.Sprintf("%d", b),
		Explanation: fmt.Sprintf("O denominador é zero em x = %d, então há uma assíntota vertical em x = %d.", b, b),
		Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b)},
	}
}

type funcSigmoidGen struct{}

func (g *funcSigmoidGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// Every question is evaluated at a point where the sigmoid is exactly rational, so
	// the answer is an exact fraction rather than a rounded decimal and symbolic grading
	// compares it without a tolerance.
	ks := []int{2, 3, 4, 5, 6, 9, 11}
	k := ks[rand.Intn(len(ks))]
	switch rand.Intn(3) {
	case 0:
		return generator.Problem{
			Question: fmt.Sprintf("Calcule \\(\\sigma(x)\\) em \\(x = \\ln %d\\), onde \\(\\sigma(x) = 1/(1+e^{-x})\\).", k),
			Answer:   fmt.Sprintf("%d/%d", k, k+1),
			Explanation: fmt.Sprintf("\\(e^{-\\ln %d} = 1/%d\\), então \\(\\sigma(\\ln %d) = 1/(1+1/%d) = %d/%d\\).",
				k, k, k, k, k, k+1),
			Facts: map[string]string{"k": strconv.Itoa(k), "x": "ln " + strconv.Itoa(k)},
		}
	case 1:
		return generator.Problem{
			Question: fmt.Sprintf("Calcule \\(\\sigma(x)\\) em \\(x = -\\ln %d\\), onde \\(\\sigma(x) = 1/(1+e^{-x})\\).", k),
			Answer:   fmt.Sprintf("1/%d", k+1),
			Explanation: fmt.Sprintf("\\(e^{\\ln %d} = %d\\), então \\(\\sigma(-\\ln %d) = 1/(1+%d) = 1/%d\\).",
				k, k, k, k, k+1),
			Facts: map[string]string{"k": strconv.Itoa(k), "x": "-ln " + strconv.Itoa(k)},
		}
	default:
		return generator.Problem{
			Question: fmt.Sprintf("Qual é o coeficiente angular de \\(\\sigma(kx)\\) em \\(x = 0\\), onde \\(\\sigma(u) = 1/(1+e^{-u})\\) e \\(k = %d\\)?", k),
			Answer:   fmt.Sprintf("%d/4", k),
			Explanation: fmt.Sprintf("\\(\\sigma'(u) = \\sigma(u)(1-\\sigma(u))\\) e \\(\\sigma(0) = 1/2\\), então a regra da cadeia dá \\(k \\cdot (1/2)(1/2) = %d/4\\).",
				k),
			Facts: map[string]string{"k": strconv.Itoa(k), "x": "0"},
		}
	}
}

type funcSignGen struct{}

func (g *funcSignGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := waveKP(ctx)
	// f stays the identity map the authored schema names. The ordinal chooses
	// how far from zero the sample lies: KP1 near zero, KP2 in the tens and
	// KP3 further out, so the three branches do not share the same inputs.
	limit := 10
	switch kp {
	case 2:
		limit = 40
	case 3:
		limit = 120
	}
	offset := 0
	switch kp {
	case 2:
		offset = 10
	case 3:
		offset = 40
	}
	x := rand.Intn(limit-offset) + offset + 1
	if rand.Intn(2) == 0 {
		x = -x
	}
	ans := "positivo"
	if x < 0 {
		ans = "negativo"
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Qual é o sinal de \\(f(x) = x\\) em \\(x = %d\\)?", x),
		Answer:      ans,
		Explanation: fmt.Sprintf("Em x = %d, f(x) = %d, que é %s.", x, x, ans),
		Facts:       map[string]string{"x": strconv.Itoa(x), "ans": ans},
		KPOrdinal:   kp,
	}
}

// ============= inequalities =============

type ineqAbsValGen struct{}

func (g *ineqAbsValGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := rand.Intn(18) + 3
	switch rand.Intn(3) {
	case 0:
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é o maior inteiro \\(x\\) com \\(|x| < %d\\)? (insira um número)", a),
			Answer:      fmt.Sprintf("%d", a-1),
			Explanation: fmt.Sprintf("\\(|x| < %d\\) significa \\(-%d < x < %d\\), então o maior inteiro é %d", a, a, a, a-1),
			Facts:       map[string]string{"a": strconv.Itoa(a), "x": strconv.Itoa(a - 1)},
		}
	case 1:
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é o maior inteiro \\(x\\) com \\(|x| \\leq %d\\)? (insira um número)", a),
			Answer:      fmt.Sprintf("%d", a),
			Explanation: fmt.Sprintf("\\(|x| \\leq %d\\) significa \\(-%d \\leq x \\leq %d\\), e %d está incluído, então o maior inteiro é %d", a, a, a, a, a),
			Facts:       map[string]string{"a": strconv.Itoa(a), "x": strconv.Itoa(a)},
		}
	default:
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é o menor inteiro positivo \\(x\\) com \\(|x| > %d\\)? (insira um número)", a),
			Answer:      fmt.Sprintf("%d", a+1),
			Explanation: fmt.Sprintf("\\(|x| > %d\\) exclui todos os valores de \\(-%d\\) a %d. Entre os inteiros positivos, o menor acima da lacuna é %d", a, a, a, a+1),
			Facts:       map[string]string{"a": strconv.Itoa(a), "x": strconv.Itoa(a + 1)},
		}
	}
}

type ineqIntervalGen struct{}

func (g *ineqIntervalGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := rand.Intn(8) + 1
	b := a + rand.Intn(5) + 2
	leftClosed := rand.Intn(2) == 0
	rightClosed := rand.Intn(2) == 0
	leftBracket := "("
	if leftClosed {
		leftBracket = "["
	}
	rightBracket := ")"
	if rightClosed {
		rightBracket = "]"
	}
	notation := fmt.Sprintf("%s%d, %d%s", leftBracket, a, b, rightBracket)
	smallest := rand.Intn(2) == 0
	answer := a
	extreme := "smallest"
	if smallest {
		if !leftClosed {
			answer = a + 1
		}
	} else {
		extreme = "largest"
		answer = b
		if !rightClosed {
			answer = b - 1
		}
	}
	return generator.Problem{
		Question: fmt.Sprintf("Qual é o inteiro %s no intervalo \\(%s\\)? (insira um número)", extreme, notation),
		Answer:   strconv.Itoa(answer),
		Explanation: fmt.Sprintf("O intervalo \\(%s\\) contém os inteiros de %d a %d, então seu inteiro %s é %d.", notation, func() int {
			if leftClosed {
				return a
			}
			return a + 1
		}(), func() int {
			if rightClosed {
				return b
			}
			return b - 1
		}(), extreme, answer),
		Facts: map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "notation": notation, "answer": strconv.Itoa(answer)},
	}
}

type ineqIrrationalGen struct{}

func (g *ineqIrrationalGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := waveKP(ctx)
	// The inequality stays sqrt(x) > k. The ordinal draws k from a different
	// band so the three branches pose different integer squares.
	var x int
	switch kp {
	case 2:
		x = rand.Intn(12) + 14 // 14..25
	case 3:
		x = rand.Intn(15) + 26 // 26..40
	default:
		x = rand.Intn(12) + 2 // 2..13
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Qual é o menor inteiro \\(x\\) com \\(\\sqrt{x} > %d\\)? (insira um número)", x),
		Answer:      fmt.Sprintf("%d", x*x+1),
		Explanation: fmt.Sprintf("\\(\\sqrt{x} > %d\\) → \\(x > %d^{2} = %d\\) (x ≥ 0 implícito), então o menor inteiro é %d", x, x, x*x, x*x+1),
		Facts:       map[string]string{"x": strconv.Itoa(x), "x2": strconv.Itoa(x * x), "ans": strconv.Itoa(x*x + 1)},
		KPOrdinal:   kp,
	}
}

type ineqLogGen struct{}

func (g *ineqLogGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := waveKP(ctx)
	// The inequality stays log_b(x) > e. The ordinal chooses the exponent
	// band, so each branch compares against a different family of powers.
	b := rand.Intn(7) + 2 // 2..8
	var e int
	switch kp {
	case 2:
		e = rand.Intn(2) + 3 // 3..4
	case 3:
		e = rand.Intn(2) + 5 // 5..6
	default:
		e = rand.Intn(2) + 1 // 1..2
	}
	v := mathutil.IntPow(b, e)
	return generator.Problem{
		Question:    fmt.Sprintf("Qual é o menor inteiro \\(x\\) com \\(\\log_{%d}(x) > %d\\)? (insira um número)", b, e),
		Answer:      fmt.Sprintf("%d", v+1),
		Explanation: fmt.Sprintf("\\(\\log_{%d}(x) > %d\\) → \\(x > %d^{%d} = %d\\) (base > 1 preserva a desigualdade), então o menor inteiro é %d", b, e, b, e, v, v+1),
		Facts:       map[string]string{"base": strconv.Itoa(b), "e": strconv.Itoa(e), "v": strconv.Itoa(v), "x": strconv.Itoa(v + 1)},
		KPOrdinal:   kp,
	}
}

type ineqQuadraticGen struct{}

func (g *ineqQuadraticGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	r := rand.Intn(18) + 2
	// The endpoint case is the one learners get wrong: a strict inequality
	// excludes the root, an inclusive one includes it.
	if rand.Intn(2) == 0 {
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é o maior inteiro \\(x\\) com \\(x^{2} - %d < 0\\)? (insira um número)", r*r),
			Answer:      fmt.Sprintf("%d", r-1),
			Explanation: fmt.Sprintf("\\(x^{2} - %d < 0\\) → \\((x-%d)(x+%d) < 0\\) → \\(-%d < x < %d\\), então o maior inteiro é %d", r*r, r, r, r, r, r-1),
			Facts:       map[string]string{"r2": strconv.Itoa(r * r), "r": strconv.Itoa(r), "x": strconv.Itoa(r - 1)},
		}
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Qual é o maior inteiro \\(x\\) com \\(x^{2} - %d \\leq 0\\)? (insira um número)", r*r),
		Answer:      fmt.Sprintf("%d", r),
		Explanation: fmt.Sprintf("\\(x^{2} \\leq %d\\) permite \\(x = %d\\) assim como todos os valores entre \\(-%d\\) e %d, então o maior inteiro é %d", r*r, r, r, r, r),
		Facts:       map[string]string{"r2": strconv.Itoa(r * r), "r": strconv.Itoa(r), "x": strconv.Itoa(r)},
	}
}

type ineqRationalGen struct{}

func (g *ineqRationalGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := rand.Intn(18) + 2
	if rand.Intn(2) == 0 {
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é o menor inteiro \\(x\\) com \\(\\frac{1}{x-%d} > 0\\)? (insira um número)", a),
			Answer:      fmt.Sprintf("%d", a+1),
			Explanation: fmt.Sprintf("O numerador 1 é sempre positivo, então \\(\\frac{1}{x-%d} > 0\\) quando \\(x-%d > 0\\) → \\(x > %d\\); o menor inteiro é %d", a, a, a, a+1),
			Facts: map[string]string{
				"a": strconv.Itoa(a), "ans": strconv.Itoa(a + 1),
				"extreme": "menor", "relation": ">",
				"positive_branch": "yes", "positive_answer": "yes",
			},
		}
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Qual é o maior inteiro \\(x\\) com \\(\\frac{1}{x-%d} < 0\\)? (digite um número)", a),
		Answer:      fmt.Sprintf("%d", a-1),
		Explanation: fmt.Sprintf("Um recíproco negativo precisa de um denominador negativo, então \\(x-%d < 0\\) → \\(x < %d\\); o maior inteiro é %d", a, a, a-1),
		Facts: map[string]string{
			"a": strconv.Itoa(a), "ans": strconv.Itoa(a - 1),
			"extreme": "maior", "relation": "<",
			"negative_branch": "yes", "negative_answer": "yes",
		},
	}
}

type signAnalysisGen struct{}

func (g *signAnalysisGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	r := rand.Intn(5) + 1
	switch rand.Intn(4) {
	case 0:
		// production: name the zeros (unique answers).
		return generator.Problem{
			Question:    fmt.Sprintf("Quais são os zeros de \\(f(x) = (x+%d)(x-%d)\\)? (digite como a,b com a<b)", r, r),
			Answer:      fmt.Sprintf("%d,%d", -r, r),
			Explanation: fmt.Sprintf("\\(x+%d = 0\\) dá \\(x = %d\\); \\(x-%d = 0\\) dá \\(x = %d\\).", r, -r, r, r),
			Facts:       map[string]string{"r": strconv.Itoa(r), "lo": strconv.Itoa(-r), "hi": strconv.Itoa(r), "is_zeros": "yes"},
		}
	case 1:
		// production: sign between the roots (unique answer).
		return generator.Problem{
			Question:    fmt.Sprintf("Analise o sinal de \\(f(x) = (x+%d)(x-%d)\\) para \\(-%d < x < %d\\).", r, r, r, r),
			Answer:      "negative",
			Explanation: fmt.Sprintf("Para \\(-%d < x < %d\\): \\((x+%d)\\) é positivo, mas \\((x-%d)\\) é negativo, o produto é negativo.", r, r, r, r),
			Facts:       map[string]string{"r": strconv.Itoa(r), "is_between": "yes"},
		}
	default:
		if rand.Intn(2) == 0 {
			return generator.Problem{
				Question:    fmt.Sprintf("Analise o sinal de \\(f(x) = (x+%d)(x-%d)\\) para \\(x < -%d\\).", r, r, r),
				Answer:      "positive",
				Explanation: fmt.Sprintf("Para \\(x < -%d\\): tanto \\((x+%d)\\) quanto \\((x-%d)\\) são negativos, o produto é positivo.", r, r, r),
				Facts:       map[string]string{"r": strconv.Itoa(r), "is_below": "yes"},
			}
		}
		return generator.Problem{
			Question:    fmt.Sprintf("Analise o sinal de \\(f(x) = (x+%d)(x-%d)\\) para \\(x > %d\\).", r, r, r),
			Answer:      "positive",
			Explanation: fmt.Sprintf("Para \\(x > %d\\): tanto \\((x+%d)\\) quanto \\((x-%d)\\) são positivos, o produto é positivo.", r, r, r),
			Facts:       map[string]string{"r": strconv.Itoa(r), "is_above": "yes"},
		}
	}
}

type ineqSystemsGen struct{}

func (g *ineqSystemsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := rand.Intn(4) + 2
	b := rand.Intn(5) - 2
	x := rand.Intn(4) + 1
	y := a*x + b + rand.Intn(3)
	satisfies := y > a*x+b
	ans := map[bool]string{true: "sim", false: "não"}[satisfies]
	return generator.Problem{
		Question:    fmt.Sprintf("\\((%d,%d)\\) é solução de \\(y > %dx + %d\\)?", x, y, a, b),
		Answer:      ans,
		Explanation: fmt.Sprintf("Em \\(x=%d\\): lado direito = \\(%d(%d)+%d = %d\\). \\(y=%d %s %d\\), então %s.", x, a, x, b, a*x+b, y, map[bool]string{true: ">", false: "≤"}[satisfies], a*x+b, ans),
		Facts:       map[string]string{"x": strconv.Itoa(x), "y": strconv.Itoa(y), "a": strconv.Itoa(a), "b": strconv.Itoa(b), "rhs": strconv.Itoa(a*x + b), "ans": ans},
	}
}

// ============= polynomials =============

type polyDivisionGen struct{}

func (g *polyDivisionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	r := rand.Intn(9) + 1
	a := rand.Intn(4) + 1
	// (ax^2 + r*x) / x = ax + r
	return generator.Problem{
		Question:    fmt.Sprintf("Simplifique: \\((%dx^{2} + %dx) / x\\)", a, r*a),
		Answer:      fmt.Sprintf("%dx + %d", a, r*a),
		Explanation: fmt.Sprintf("Divida cada termo: \\(%dx^{2}/x = %dx\\), \\(%dx/x = %d\\)", a, a, r*a, r*a),
		Facts:       map[string]string{"a": strconv.Itoa(a), "r": strconv.Itoa(r), "ra": strconv.Itoa(r * a)},
	}
}

type polyMonomialGen struct{}

func (g *polyMonomialGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := rand.Intn(5) + 1
	n := rand.Intn(4) + 2
	return generator.Problem{
		Question:    fmt.Sprintf("Qual é o grau de \\(%dx^{%d}\\)?", a, n),
		Answer:      fmt.Sprintf("%d", n),
		Explanation: fmt.Sprintf("O monômio \\(%dx^{%d}\\) tem grau %d.", a, n, n),
		Facts:       map[string]string{"a": strconv.Itoa(a), "n": strconv.Itoa(n)},
	}
}

type polyRootsGen struct{}

func (g *polyRootsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	r1 := rand.Intn(6) - 3
	r2 := rand.Intn(6) - 3
	b := -(r1 + r2)
	c := r1 * r2
	// The stem comes from formatQuadratic, which prints "x^2 - 2x - 3". The
	// old "x^{2} + %dx + %d" format printed "x^2 + -2x + 0" whenever a
	// coefficient was negative or zero, which is what report 224 quoted.
	q := formatQuadratic(b, c)
	answer := fmt.Sprintf("%d,%d", r1, r2)
	explanation := fmt.Sprintf("\\((x %+d)(x %+d) = 0\\) → as raízes são %d e %d", -r1, -r2, r1, r2)
	if r1 == r2 {
		// A double root is one root, not two: publishing "2,2" rejected the
		// learner who wrote 2, the same defect the quadratic solver had.
		answer = fmt.Sprintf("%d", r1)
		explanation = fmt.Sprintf("\\((x %+d)^{2} = 0\\), então %d é uma raiz dupla", -r1, r1)
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Encontre as raízes de \\(%s = 0\\).", q),
		Answer:      answer,
		Explanation: explanation,
		Facts:       map[string]string{"q": q, "b": strconv.Itoa(b), "c": strconv.Itoa(c), "r1": strconv.Itoa(r1), "r2": strconv.Itoa(r2)},
	}
}

type synthDivGen struct{}

func (g *synthDivGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	r := rand.Intn(6) - 3
	a := rand.Intn(4) + 1
	b := rand.Intn(5) - 2
	// (ax^2 + bx - ar) / (x - r) = ax + (ar + b)
	return generator.Problem{
		Question:    fmt.Sprintf("Use o método de Briot-Ruffini para dividir \\((%dx^{2} + %dx)\\) por \\((x - %d)\\). Qual é o quociente?", a, b, r),
		Answer:      fmt.Sprintf("%dx + %d", a, b+a*r),
		Explanation: fmt.Sprintf("A divisão por %d pelo método de Briot-Ruffini dá coeficientes %d e %d → \\(%dx + %d\\)", r, a, b+a*r, a, b+a*r),
		Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "r": strconv.Itoa(r), "out_a": strconv.Itoa(a), "out_b": strconv.Itoa(b + a*r)},
	}
}

type vietaGen struct{}

func (g *vietaGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	r1 := rand.Intn(6) + 1
	r2 := rand.Intn(6) + 1
	b := -(r1 + r2)
	c := r1 * r2
	return generator.Problem{
		Question:    fmt.Sprintf("Para \\(x^{2} + %dx + %d = 0\\), qual é a soma das raízes?", b, c),
		Answer:      fmt.Sprintf("%d", r1+r2),
		Explanation: fmt.Sprintf("Por Girard: soma das raízes = %d. As raízes são %d e %d, soma = %d", -b, r1, r2, r1+r2),
		Facts:       map[string]string{"q": formatQuadratic(b, c), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "sum": strconv.Itoa(r1 + r2), "neg_b": strconv.Itoa(-b), "r1": strconv.Itoa(r1), "r2": strconv.Itoa(r2)},
	}
}

// ============= quadratics =============

type quadComplexGen struct{}

func (g *quadComplexGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	b := rand.Intn(max(5, scale*2)) + 2
	if scale > 3 {
		b = rand.Intn(12) + 6
	}
	c := (b*b)/4 + 1
	disc := b*b - 4*c
	if rand.Intn(3) == 0 {
		// production: discriminant value and complex-solution count (unique answers).
		if rand.Intn(2) == 0 {
			return generator.Problem{
				Question:    fmt.Sprintf("Qual é o discriminante de \\(x^{2} + %dx + %d = 0\\)? (digite um número)", b, c),
				Answer:      fmt.Sprintf("%d", disc),
				Explanation: fmt.Sprintf("Discriminante = \\(%d^{2} - 4(%d) = %d - %d = %d < 0\\) → duas soluções complexas (não reais).", b, c, b*b, 4*c, disc),
				Facts:       map[string]string{"b": strconv.Itoa(b), "c": strconv.Itoa(c), "b2": strconv.Itoa(b * b), "four_c": strconv.Itoa(4 * c), "disc": strconv.Itoa(disc), "want_disc": "yes"},
			}
		}
		return generator.Problem{
			Question:    fmt.Sprintf("Quantas soluções complexas (não reais) tem \\(x^{2} + %dx + %d = 0\\)? (digite um número)", b, c),
			Answer:      "2",
			Explanation: fmt.Sprintf("Discriminante = \\(%d^{2} - 4(%d) = %d < 0\\), então ambas as soluções são complexas (não reais).", b, c, disc),
			Facts:       map[string]string{"b": strconv.Itoa(b), "c": strconv.Itoa(c), "b2": strconv.Itoa(b * b), "four_c": strconv.Itoa(4 * c), "disc": strconv.Itoa(disc), "want_complex": "yes"},
		}
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Quantas soluções reais tem \\(x^{2} + %dx + %d = 0\\)?", b, c),
		Answer:      "0",
		Explanation: fmt.Sprintf("Discriminante = \\(%d^{2} - 4(%d) = %d - %d = %d < 0\\) → duas soluções complexas (não reais).", b, c, b*b, 4*c, disc),
		Facts:       map[string]string{"b": strconv.Itoa(b), "c": strconv.Itoa(c), "b2": strconv.Itoa(b * b), "four_c": strconv.Itoa(4 * c), "disc": strconv.Itoa(disc), "want_real": "yes"},
	}
}

type quadIncompleteGen struct{}

func (g *quadIncompleteGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	k := rand.Intn(18) + 2
	if rand.Intn(2) == 0 {
		return generator.Problem{
			Question:    fmt.Sprintf("Resolva: \\(x^{2} - %d = 0\\)", k*k),
			Answer:      fmt.Sprintf("%d,%d", k, -k),
			Explanation: fmt.Sprintf("\\(x^{2} = %d\\) → \\(x = \\pm \\sqrt{%d} = \\pm %d\\)", k*k, k*k, k),
			Facts:       map[string]string{"k2": strconv.Itoa(k * k), "k": strconv.Itoa(k)},
		}
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Resolva: \\(x^{2} = %d\\)", k*k),
		Answer:      fmt.Sprintf("%d,%d", k, -k),
		Explanation: fmt.Sprintf("Extraindo a raiz quadrada de ambos os lados, obtemos \\(x = \\pm %d\\), e %d é um quadrado perfeito, então ambas as raízes são inteiras.", k, k*k),
		Facts:       map[string]string{"k2": strconv.Itoa(k * k), "k": strconv.Itoa(k)},
	}
}

// quadParametricGen asks for the positive k that makes x² + kx + p² a perfect
// square, so the discriminant is k² - 4p².
//
// The parameter has to appear in the printed equation. Before 23 October 2026
// the question showed x² + 2px + p² and asked for k, which was not in it, and
// the explanation "solved" a discriminant that is already zero for every p.
// Nine learners reported the same missing k that day, which is the whole reason
// this comment names the failure rather than the shape.
type quadParametricGen struct{}

func (g *quadParametricGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	p := rand.Intn(29) + 2
	k := 2 * p
	// Three ways of asking the same discriminant condition, so the answer set is
	// not one number per parameter: k from the constant, the constant from k, and
	// the negative middle coefficient.
	switch rand.Intn(3) {
	case 0:
		return generator.Problem{
			Question:    fmt.Sprintf("Para qual valor positivo de \\(k\\) a equação \\(x^{2} + kx + %d = 0\\) tem exatamente uma solução?", p*p),
			Answer:      strconv.Itoa(k),
			Explanation: fmt.Sprintf("Exatamente uma solução significa que o discriminante é zero: \\(k^{2} - 4(%d) = 0\\), então \\(k^{2} = %d\\) e o valor positivo é \\(k = %d\\).", p*p, k*k, k),
			Facts:       map[string]string{"shape": "askK", "coef": strconv.Itoa(k), "const": strconv.Itoa(p * p), "k": strconv.Itoa(k), "answer": strconv.Itoa(k)},
		}
	case 1:
		return generator.Problem{
			Question:    fmt.Sprintf("Para qual valor positivo de \\(c\\) a equação \\(x^{2} + %dx + c = 0\\) tem exatamente uma solução?", k),
			Answer:      strconv.Itoa(p * p),
			Explanation: fmt.Sprintf("O discriminante é \\(%d^{2} - 4c\\), e ele deve ser zero: \\(4c = %d\\), então \\(c = %d\\).", k, k*k, p*p),
			Facts:       map[string]string{"shape": "askC", "coef": strconv.Itoa(k), "const": strconv.Itoa(p * p), "k": strconv.Itoa(k), "answer": strconv.Itoa(p * p)},
		}
	default:
		return generator.Problem{
			Question:    fmt.Sprintf("Para qual valor positivo de \\(k\\) a equação \\(x^{2} - kx + %d = 0\\) tem exatamente uma solução?", p*p),
			Answer:      strconv.Itoa(k),
			Explanation: fmt.Sprintf("O discriminante é \\(k^{2} - 4(%d)\\), que é zero quando \\(k = %d\\) para a escolha positiva.", p*p, k),
			Facts:       map[string]string{"shape": "askKNeg", "coef": strconv.Itoa(-k), "const": strconv.Itoa(p * p), "k": strconv.Itoa(k), "answer": strconv.Itoa(k)},
		}
	}
}

type quadQuadraticGen struct{}

func (g *quadQuadraticGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// Gradable numeric forms: the standard-form / formula / discriminant facts
	// live in the Explanation (never graded); the graded answer is a number.
	switch rand.Intn(4) {
	case 0:
		b := rand.Intn(5) + 1
		c := rand.Intn(5) + 1
		return generator.Problem{
			Question:    fmt.Sprintf("Para \\(x^{2} + %dx + %d = 0\\) na forma geral \\(ax^{2} + bx + c = 0\\), qual é \\(b\\)? (digite um número)", b, c),
			Answer:      fmt.Sprintf("%d", b),
			Explanation: fmt.Sprintf("A forma geral é \\(ax^{2} + bx + c = 0\\) com \\(a \\neq 0\\); aqui \\(a=1\\), \\(b=%d\\), \\(c=%d\\)", b, c),
			Facts:       map[string]string{"b": strconv.Itoa(b), "c": strconv.Itoa(c), "is_standard": "yes"},
		}
	case 1:
		r1 := rand.Intn(6) + 2
		r2 := rand.Intn(6) + 2
		b := -(r1 + r2)
		c := r1 * r2
		lo := min(r1, r2)
		return generator.Problem{
			Question:    fmt.Sprintf("Resolva com a fórmula de Bhaskara: %s = 0. Qual é a menor raiz? (digite um número)", formatQuadratic(b, c)),
			Answer:      fmt.Sprintf("%d", lo),
			Explanation: fmt.Sprintf("\\(x = [-b \\pm \\sqrt{b^{2}-4ac}]/(2a)\\) dá \\(x = %d\\) ou \\(x = %d\\); a menor raiz é %d. A fórmula resolve \\(ax^{2} + bx + c = 0\\).", r1, r2, lo),
			Facts:       map[string]string{"q": formatQuadratic(b, c), "r1": strconv.Itoa(r1), "r2": strconv.Itoa(r2), "lo": strconv.Itoa(lo)},
		}
	case 2:
		b := rand.Intn(5) + 2
		c := rand.Intn(5) + 1
		disc := b*b - 4*c
		return generator.Problem{
			Question:    fmt.Sprintf("Para \\(x^{2} + %dx + %d = 0\\), qual é o discriminante \\(b^{2} - 4ac\\)? (digite um número)", b, c),
			Answer:      fmt.Sprintf("%d", disc),
			Explanation: fmt.Sprintf("O discriminante \\(b^{2}-4ac = %d\\) determina o número e o tipo de soluções: \\(> 0\\): duas reais; \\(= 0\\): uma real; \\(< 0\\): duas complexas.", disc),
			Facts:       map[string]string{"b": strconv.Itoa(b), "c": strconv.Itoa(c), "disc": strconv.Itoa(disc)},
		}
	default:
		return generator.Problem{
			Question:    "O gráfico de uma função quadrática é uma ____.",
			Answer:      "parabola",
			Explanation: "\\(f(x) = ax^{2} + bx + c\\) tem como gráfico uma parábola.",
			Facts:       map[string]string{"parabola": "yes"},
		}
	}
}

// ============= systems =============

type systemsConceptGen struct{}

func (g *systemsConceptGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type entry struct {
		question string
		answer   string
		exp      string
	}
	entries := []entry{
		{"\\((2,3)\\) é solução do sistema \\(x + y = 5\\), \\(x - y = -1\\)? (sim/não)", "sim", "Resolver um sistema é encontrar valores que satisfazem todas as equações simultaneamente: \\(2+3 = 5\\) e \\(2-3 = -1\\), então sim."},
		{"Duas retas paralelas distintas se intersectam em quantos pontos? (digite um número)", "0", "Um sistema de duas equações lineares tem 0 soluções (retas paralelas distintas), 1 (retas concorrentes) ou infinitas (a mesma reta)."},
		{"O sistema \\(x + y = 3\\), \\(x - y = 1\\) é consistente? (sim/não)", "sim", "Um sistema consistente tem pelo menos uma solução: \\(x=2\\), \\(y=1\\) satisfaz ambas as equações, então sim."},
		{"Quantas soluções tem um sistema inconsistente? (digite um número)", "0", "Um sistema inconsistente não tem solução (retas paralelas que nunca se intersectam)."},
	}
	e := entries[rand.Intn(len(entries))]
	return generator.Problem{
		Question: e.question, Answer: e.answer, Explanation: e.exp,
	}
}

type gaussianElimGen struct{}

func (g *gaussianElimGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// 2x2 system with integer solution
	x := rand.Intn(5) - 2
	y := rand.Intn(5) - 2
	a := rand.Intn(4) + 1
	b := rand.Intn(4) + 1
	// c is a multiple of a so the row-echelon entries stay integers.
	c := a * (rand.Intn(2) + 1)
	d := rand.Intn(4) + 1
	// Ensure determinant ≠ 0
	for a*d-b*c == 0 {
		d++
	}
	e1 := a*x + b*y
	e2 := c*x + d*y
	if rand.Intn(2) == 0 {
		return generator.Problem{
			Question:    fmt.Sprintf("Resolva por eliminação: \\(%dx + %dy = %d\\), \\(%dx + %dy = %d\\)", a, b, e1, c, d, e2),
			Answer:      fmt.Sprintf("(%d,%d)", x, y),
			Explanation: fmt.Sprintf("Solução: \\(x=%d\\), \\(y=%d\\)", x, y),
			Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "d": strconv.Itoa(d), "e1": strconv.Itoa(e1), "e2": strconv.Itoa(e2), "x": strconv.Itoa(x), "y": strconv.Itoa(y), "is_solve": "yes"},
		}
	}
	// Row echelon form question
	return generator.Problem{
		Question:    fmt.Sprintf("Coloque o sistema \\(%dx + %dy = %d\\), \\(%dx + %dy = %d\\) na forma escalonada. Digite as seis entradas da matriz aumentada linha por linha, separadas por vírgulas.", a, b, e1, c, d, e2),
		Answer:      fmt.Sprintf("%d,%d,%d,0,%d,%d", a, b, e1, d-c*b/a, e2-c*e1/a),
		Explanation: fmt.Sprintf("A matriz aumentada [[%d,%d,%d],[%d,%d,%d]] se reduz a [[%d,%d,%d],[0,%d,%d]].", a, b, e1, c, d, e2, a, b, e1, d-c*b/a, e2-c*e1/a),
		Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "d": strconv.Itoa(d), "e1": strconv.Itoa(e1), "e2": strconv.Itoa(e2), "is_echelon": "yes"},
	}
}

type injectivityGen struct{}

func (g *injectivityGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*4)
	type entry struct {
		question string
		answer   string
		reason   string
	}
	tableEasy := []entry{
		{"f(x) = 2x + 3 é injetora? (sim/não)", "sim", "Estritamente monótona: entradas distintas dão saídas distintas."},
		{"f(x) = x^2 é injetora em todo o R? (sim/não)", "não", "f(-1) = f(1) = 1."},
		{"f(x) = x^3 é bijetora de R em R? (sim/não)", "sim", "Estritamente crescente e ilimitada nos dois sentidos."},
		{"Uma função passa entradas por um mapeamento um a um. No máximo quantas pré-imagens uma saída pode ter? (digite um número)", "1", "Injetora significa no máximo uma."},
	}
	tableHard := []entry{
		{"f(x) = e^x é sobrejetora em R? (sim/não)", "não", "A imagem é (0, inf): os negativos nunca são atingidos."},
		{"Se f é bijetora, quantas inversas cada saída tem? (digite um número)", "1", "Exatamente uma: bijetora é injetora e sobrejetora."},
		{"A composição de duas funções injetoras é injetora? (sim/não)", "sim", "Entradas distintas permanecem distintas através dos dois mapeamentos."},
	}
	pool := tableEasy
	if scale > 3 {
		pool = append(tableEasy, tableHard...)
	}
	e := pool[rand.Intn(len(pool))]
	return generator.Problem{Question: e.question, Answer: e.answer, Explanation: e.reason}
}

type powerFuncGen struct{}

func (g *powerFuncGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*4)
	type entry struct {
		question string
		answer   string
		reason   string
	}
	tableEasy := []entry{
		{"Quanto é 2^5? (digite um número)", "32", "2·2·2·2·2 = 32."},
		{"Para x^a com a > 0, a função é crescente para x > 0? (sim/não)", "sim", "Expoente positivo: base maior dá valor maior."},
		{"Quanto é 10^3? (digite um número)", "1000", "1 seguido de 3 zeros."},
		{"x^2 é uma função par? (sim/não)", "sim", "(-x)^2 = x^2."},
	}
	tableHard := []entry{
		{"Quanto é 3^4? (digite um número)", "81", "3·3·3·3 = 81."},
		{"Para 0 < a < 1, x^a é crescente ou decrescente para x > 0? (digite crescente ou decrescente)", "increasing", "Ainda crescente, apenas mais lenta (côncava)."},
		{"Quanto é (-2)^3? (digite um número)", "-8", "Potência ímpar preserva o sinal."},
	}
	pool := tableEasy
	if scale > 3 {
		pool = append(tableEasy, tableHard...)
	}
	e := pool[rand.Intn(len(pool))]
	return generator.Problem{Question: e.question, Answer: e.answer, Explanation: e.reason}
}

type irrationalFuncGen struct{}

func (g *irrationalFuncGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*4)
	type entry struct {
		question string
		answer   string
		reason   string
	}
	tableEasy := []entry{
		{"Quanto é sqrt(49)? (digite um número)", "7", "7·7 = 49."},
		{"Quanto é cbrt(-8)? (digite um número)", "-2", "(-2)^3 = -8; raízes ímpares aceitam negativos."},
		{"sqrt(x) está definida em x = -1 nos reais? (sim/não)", "não", "Não existe raiz quadrada real de um número negativo."},
		{"sqrt(x^2) = |x| vale para todo x real? (sim/não)", "sim", "A raiz principal é não negativa por definição."},
	}
	tableHard := []entry{
		{"Quanto é sqrt(144)? (digite um número)", "12", "12·12 = 144."},
		{"Quanto é cbrt(27)? (digite um número)", "3", "3·3·3 = 27."},
		{"A raiz quarta de x está definida para x negativo nos reais? (sim/não)", "não", "Raízes de índice par exigem radicandos não negativos."},
	}
	pool := tableEasy
	if scale > 3 {
		pool = append(tableEasy, tableHard...)
	}
	e := pool[rand.Intn(len(pool))]
	return generator.Problem{Question: e.question, Answer: e.answer, Explanation: e.reason}
}
