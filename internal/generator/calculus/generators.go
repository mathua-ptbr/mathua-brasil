package calculus

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/mathutil"
)

func Register(reg *generator.Registry) {
	reg.Register("calc.limit.conjugate", &conjugateLimitGen{})
	reg.Register("calc.limit.complex_fraction", &complexFractionLimitGen{})
	reg.Register("calc.limit.absolute_value", &absoluteValueLimitGen{})
	reg.Register("calc.deriv.normal_line", &normalLineGen{})
	reg.Register("calc.deriv.piecewise", &piecewiseDerivativeGen{})
	reg.Register("calc.deriv.optimization_fence", &fenceOptimizationGen{})
	reg.Register("calc.deriv.optimization_revenue", &revenueOptimizationGen{})
	reg.Register("calc.deriv.related_rates_ladder", &ladderRateGen{})
	reg.Register("calc.deriv.related_rates_cone", &coneRateGen{})
	reg.Register("calc.integral.total_distance", &totalDistanceGen{})
	reg.Register("calc.integral.piecewise", &piecewiseIntegralGen{})
	reg.Register("calc.integral.absolute_value", &absoluteIntegralGen{})
	reg.Register("calc.integral.accumulation", &accumulationGen{})
	reg.Register("calc.integral.motion", &motionGen{})
	reg.Register("calc.limit.concept", &limitConceptGen{})
	reg.Register("calc.limit.numeric", &varietyWrap{id: "calc.limit.numeric", inner: &limitNumericGen{}})
	reg.Register("calc.limit.properties", &limitPropertiesGen{})
	reg.Register("calc.limit.infinity", &limitInfinityGen{})
	reg.Register("calc.limit.continuity", &calcCountGen{build: continuityStatementsProblem})
	reg.Register("calc.limit.piecewise", &limitPiecewiseGen{})
	reg.Register("calc.limit.continuity_interval", &continuityIntervalGen{})

	reg.Register("calc.deriv.concept", &derivConceptGen{})
	reg.Register("calc.deriv.power_rule", &derivPowerRuleGen{})
	reg.Register("calc.deriv.sum_rule", &derivSumRuleGen{})
	reg.Register("calc.deriv.product_rule", &derivProductRuleGen{})
	reg.Register("calc.deriv.quotient_rule", &derivQuotientRuleGen{})
	reg.Register("calc.deriv.chain_rule", &derivChainRuleGen{})
	reg.Register("calc.deriv.trig", &derivTrigGen{})
	reg.Register("calc.deriv.exp_log", &derivExpLogGen{})
	reg.Register("calc.deriv.applications", &derivApplicationsGen{})
	reg.Register("calc.deriv.optimization", &varietyWrap{id: "calc.deriv.optimization", inner: &derivOptimizationGen{}})

	reg.Register("calc.integral.indefinite", &integralIndefiniteGen{})
	reg.Register("calc.integral.power_rule", &integralPowerRuleGen{})
	reg.Register("calc.integral.substitution", &integralSubstitutionGen{})
	reg.Register("calc.integral.definite", &integralDefiniteGen{})
	reg.Register("calc.integral.ftc", &integralFTCGen{})
	reg.Register("calc.integral.area_between", &integralAreaBetweenGen{})
	reg.Register("calc.integral.volume", &integralVolumeGen{})

	reg.Register("calc.deriv.implicit", &derivImplicitGen{})
	reg.Register("calc.deriv.related_rates", &derivRelatedRatesGen{})
	reg.Register("calc.integral.parts", &integralPartsGen{})
	reg.Register("calc.integral.partial_fractions", &integralPartialFractionsGen{})

	reg.Register("calc.deriv.cauchy_mvt", &cauchyMVTGen{})
	reg.Register("calc.deriv.convexity", &convexityGen{})
	reg.Register("calc.deriv.difference_quotient", &differenceQuotientGen{})
	reg.Register("calc.deriv.differential", &differentialGen{})
	reg.Register("calc.deriv.fermat", &fermatGen{})
	reg.Register("calc.deriv.mvt", &mvtGen{})
	reg.Register("calc.deriv.non_differentiability", &nonDiffGen{})
	reg.Register("calc.deriv.partial", &partialDerivGen{})
	reg.Register("calc.deriv.rolle", &rolleGen{})
	reg.Register("calc.integral.arc_length", &arcLengthGen{})
	reg.Register("calc.integral.exp_integral", &expIntegralGen{})
	reg.Register("calc.integral.improper", &improperIntegralGen{})
	reg.Register("calc.integral.numerical", &numericalIntegralGen{})
	reg.Register("calc.integral.riemann_criteria", &riemannCriteriaGen{})
	reg.Register("calc.integral.trig_integrals", &varietyWrap{id: "calc.integral.trig_integrals", inner: &trigIntegralsGen{}})
	reg.Register("calc.integral.trig_substitution", &trigSubstitutionGen{})
	reg.Register("calc.integral.weierstrass_sub", &weierstrassSubGen{})
	reg.Register("calc.limit.algebra", &limitAlgebraGen{})
	reg.Register("calc.limit.asymptotes", &asymptotesGen{})
	reg.Register("calc.limit.big_o", &varietyWrap{id: "calc.limit.big_o", inner: &bigOGen{}})
	reg.Register("calc.limit.discontinuity", &calcCountGen{build: discontinuityCountProblem})
	reg.Register("calc.limit.indeterminate", &varietyWrap{id: "calc.limit.indeterminate", inner: &indeterminateGen{}})
	reg.Register("calc.limit.lhopital", &lhopitalGen{})
	reg.Register("calc.limit.little_o", &calcCountGen{build: littleOStatementsProblem})
	reg.Register("calc.limit.squeeze", &squeezeGen{})
	reg.Register("calc.limit.supremum", &supremumGen{})
	reg.Register("calc.limit.uniform_continuity", &varietyWrap{id: "calc.limit.uniform_continuity", inner: &uniformContinuityGen{}})
	reg.Register("calc.limit.weierstrass", &weierstrassLimitGen{})
	reg.Register("calc.seq.cauchy", &cauchySeqGen{})
	reg.Register("calc.seq.concept", &seqConceptGen{})
	reg.Register("calc.seq.convergence", &calcCountGen{build: seqConvergenceStatementsProblem})
	reg.Register("calc.seq.euler", &eulerSeqGen{})
	reg.Register("calc.seq.function_sequences", &varietyWrap{id: "calc.seq.function_sequences", inner: &functionSequencesGen{}})
	reg.Register("calc.seq.monotone", &varietyWrap{id: "calc.seq.monotone", inner: &monotoneSeqGen{}})
	reg.Register("calc.series.alternating", &alternatingSeriesGen{})
	reg.Register("calc.series.cauchy_criterion", &varietyWrap{id: "calc.series.cauchy_criterion", inner: &cauchyCriterionSeriesGen{}})
	reg.Register("calc.series.concept", &seriesConceptGen{})
	reg.Register("calc.series.fourier", &varietyWrap{id: "calc.series.fourier", inner: &fourierSeriesGen{}})
	reg.Register("calc.series.function_series", &functionSeriesGen{})
	reg.Register("calc.series.harmonic", &harmonicSeriesGen{})
	reg.Register("calc.series.integral_test", &integralTestGen{})
	reg.Register("calc.series.positive_terms", &positiveTermsGen{})
	reg.Register("calc.series.power", &varietyWrap{id: "calc.series.power", inner: &powerSeriesGen{}})
	reg.Register("calc.series.root_test", &varietyWrap{id: "calc.series.root_test", inner: &rootTestGen{}})
	reg.Register("calc.series.taylor", &varietyWrap{id: "calc.series.taylor", inner: &taylorSeriesGen{}})
	reg.Register("calc.deriv.trig_other", &derivTrigOtherGen{})
	reg.Register("calc.deriv.inverse_trig", &derivInverseTrigGen{})
	reg.Register("calc.deriv.general_exp", &derivGeneralExpGen{})
	reg.Register("calc.deriv.log_diff", &derivLogDiffGen{})
	reg.Register("calc.deriv.higher_order", &derivHigherOrderGen{})
	reg.Register("calc.deriv.inverse_func", &derivInverseFuncGen{})
	reg.Register("calc.deriv.critical_points", &derivCriticalPointsGen{})
	reg.Register("calc.deriv.second_test", &varietyWrap{id: "calc.deriv.second_test", inner: &derivSecondTestGen{}})
	reg.Register("calc.deriv.inflection", &derivInflectionGen{})
	reg.Register("calc.deriv.global_extrema", &derivGlobalExtremaGen{})
	reg.Register("calc.deriv.curve_sketch", &derivCurveSketchGen{})
	reg.Register("calc.deriv.tangent_line", &derivTangentLineGen{})
	reg.Register("calc.deriv.linear_approx", &derivLinearApproxGen{})
	reg.Register("calc.deriv.newton", &derivNewtonGen{})
	reg.Register("calc.deriv.error_prop", &derivErrorPropGen{})
	reg.Register("calc.deriv.implicit_second", &varietyWrap{id: "calc.deriv.implicit_second", inner: &derivImplicitSecondGen{}})
	reg.Register("calc.deriv.chain_power", &derivChainPowerGen{})
	reg.Register("calc.deriv.chain_multi", &derivChainMultiGen{})
	reg.Register("calc.deriv.gradient", &derivGradientGen{})
	reg.Register("calc.deriv.directional", &derivDirectionalGen{})
	reg.Register("calc.deriv.partial_higher", &derivPartialHigherGen{})
	reg.Register("calc.deriv.clairaut", &derivClairautGen{})
	reg.Register("calc.deriv.total_diff", &derivTotalDiffGen{})
	reg.Register("calc.deriv.diff_continuity", &derivDiffContinuityGen{})
	reg.Register("calc.deriv.jacobian", &derivJacobianGen{})
	reg.Register("calc.integral.net_change", &integralNetChangeGen{})
	reg.Register("calc.integral.variable_limits", &integralVariableLimitsGen{})
	reg.Register("calc.integral.mvt", &integralMVTGen{})
	reg.Register("calc.integral.work", &integralWorkGen{})
	reg.Register("calc.integral.center_mass", &integralCenterMassGen{})
	reg.Register("calc.integral.surface_area", &integralSurfaceAreaGen{})
	reg.Register("calc.integral.disc", &discMethodGen{})
	reg.Register("calc.integral.washer", &washerMethodGen{})
	reg.Register("calc.integral.shell", &shellMethodGen{})
	reg.Register("calc.integral.trapezoid", &integralTrapezoidGen{})
	reg.Register("calc.integral.simpson", &integralSimpsonGen{})
	reg.Register("calc.integral.improper_compare", &integralImproperCompareGen{})
	reg.Register("calc.integral.p_test", &integralPTestGen{})
	reg.Register("calc.series.ratio_test", &varietyWrap{id: "calc.series.ratio_test", inner: &ratioTestGen{}})
	reg.Register("calc.series.geometric", &geometricSeriesGen{})
	reg.Register("calc.series.nth_term", &nthTermGen{})
	reg.Register("calc.series.telescoping", &telescopingSeriesGen{})
	reg.Register("calc.series.direct_compare", &directCompareGen{})
	reg.Register("calc.series.limit_compare", &limitCompareGen{})
	reg.Register("calc.series.absolute", &varietyWrap{id: "calc.series.absolute", inner: &absoluteConvergenceGen{}})
	reg.Register("calc.series.remainder", &alternatingRemainderGen{})
	reg.Register("calc.series.radius", &convergenceRadiusGen{})
	reg.Register("calc.limit.epsilon_delta", &epsilonDeltaGen{})
	reg.Register("calc.limit.one_sided", &oneSidedLimitGen{})
	reg.Register("calc.limit.infinite", &infiniteLimitGen{})
	reg.Register("calc.limit.sine_limit", &sineLimitGen{})
	reg.Register("calc.limit.exp_limit", &expLimitGen{})
	reg.Register("calc.seq.bounded", &boundedSeqGen{})
	reg.Register("calc.integral.convergence", &varietyWrap{id: "calc.integral.convergence", inner: &convergenceGen{}})
	reg.Register("calc.integral.irrational", &varietyWrap{id: "calc.integral.irrational", inner: &irrationalIntegralGen{}})
	reg.Register("calc.integral.strategy", &calcCountGen{build: integralStrategyProblem})
	reg.Register("calc.integral.reduction", &varietyWrap{id: "calc.integral.reduction", inner: &reductionGen{}})
	reg.Register("calc.series.cauchy_condensation", &w3CauchyCondensationGen{})
	reg.Register("calc.series.raabe", &w3RaabeGen{})
	reg.Register("calc.series.bertrand", &w3BertrandGen{})
	reg.Register("calc.series.kummer", &w3KummerGen{})
	reg.Register("calc.series.gauss", &w3GaussGen{})
	reg.Register("calc.series.abel", &w3AbelGen{})
	reg.Register("calc.series.uniform_convergence", &w3UniformConvergenceGen{})
	reg.Register("calc.series.euler_transform", &w3EulerTransformGen{})
	reg.Register("calc.series.power_integration", &w3PowerIntegrationGen{})
	reg.Register("calc.series.power_differentiation", &w3PowerDifferentiationGen{})
	reg.Register("calc.series.lagrange_inversion", &w3LagrangeInversionGen{})
	reg.Register("calc.integral.romberg", &w3RombergGen{})
	reg.Register("calc.integral.monte_carlo", &w3MonteCarloGen{})
	reg.Register("calc.integral.gauss_legendre", &w3GaussLegendreGen{})
	reg.Register("calc.integral.fresnel", &w3FresnelGen{})
	reg.Register("calc.integral.elliptic", &w3EllipticGen{})
	reg.Register("calc.integral.wallis", &w3WallisGen{})
	reg.Register("calc.integral.centroid_curve", &w3CentroidCurveGen{})
	registerMultivariable(reg)
	registerVector(reg)
	registerVector3D(reg)
	registerSurface(reg)
	registerRemaining(reg)
	registerNumeric(reg)
	registerBatch(reg)
	registerWave5(reg)
	registerWave5Remaining(reg)
	registerRaise(reg)
	registerBridge(reg)
	registerWave9(reg)
	registerWave9Remaining(reg)
	registerWave21(reg)
	registerWave22(reg)
	registerWave23(reg)
}

type limitConceptGen struct{}

func (g *limitConceptGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	m := rand.Intn(scale*2) + 1
	b := rand.Intn(scale*5) + 1
	x0 := rand.Intn(scale*2) + 1
	ans := m*x0 + b
	return generator.Problem{
		Question:    fmt.Sprintf("Quando \\(x\\) se aproxima de %d, para qual valor \\(f(x)=%dx+%d\\) se aproxima?", x0, m, b),
		Answer:      fmt.Sprintf("%d", ans),
		Explanation: fmt.Sprintf("Como f(x)=%dx+%d é contínua, o limite quando x→%d é igual a f(%d)=%d(%d)+%d=%d.", m, b, x0, x0, m, x0, b, ans),
	}
}

type limitNumericGen struct{}

func (g *limitNumericGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	a := rand.Intn(scale*2) + 2
	ans := 2 * a
	return generator.Problem{
		Question:    fmt.Sprintf("Estime \\(\\lim_{x \\to %d}\\) de \\(\\frac{x^{2}-%d}{x-%d}\\) avaliando próximo de \\(x=%d\\).", a, a*a, a, a),
		Answer:      fmt.Sprintf("%d", ans),
		Explanation: fmt.Sprintf("Fatore: (x²-%d)/(x-%d) = (x-%d)(x+%d)/(x-%d) = x+%d para x≠%d. O limite quando x→%d é %d+%d=%d.", a*a, a, a, a, a, a, a, a, a, a, ans),
	}
}

// selectMode selects template mode 0, 1 or 2 when ctx.KPOrdinal is 1, 2 or 3.
// When ctx.KPOrdinal is 0, it selects randomly from totalModes.
func selectMode(ctx generator.GeneratorContext, totalModes int) int {
	if ctx.KPOrdinal >= 1 && ctx.KPOrdinal <= 3 {
		return ctx.KPOrdinal - 1
	}
	return rand.Intn(totalModes)
}

type limitPropertiesGen struct{}

func (g *limitPropertiesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	fLim := rand.Intn(scale*2) + 1
	gLim := rand.Intn(scale*2) + 1
	op := selectMode(ctx, 5)
	var ans int
	var opStr, desc string
	switch op {
	case 0:
		ans = fLim + gLim
		opStr = "f(x)+g(x)"
		desc = fmt.Sprintf("lim(f+g) = lim f + lim g = %d+%d=%d.", fLim, gLim, ans)
	case 1:
		ans = fLim - gLim
		opStr = "f(x)-g(x)"
		desc = fmt.Sprintf("lim(f-g) = lim f - lim g = %d-%d=%d.", fLim, gLim, ans)
	case 2:
		ans = fLim * gLim
		opStr = "f(x)·g(x)"
		desc = fmt.Sprintf("lim(f·g) = lim f · lim g = %d·%d=%d.", fLim, gLim, ans)
	case 3:
		c := rand.Intn(4) + 2
		ans = c * fLim
		opStr = fmt.Sprintf("%d·f(x)", c)
		desc = fmt.Sprintf("lim(%d·f) = %d·lim f = %d·%d=%d.", c, c, c, fLim, ans)
	case 4:
		if gLim == 0 {
			gLim = 1
		}
		ans = fLim / gLim
		opStr = "f(x)/g(x)"
		desc = fmt.Sprintf("lim(f/g) = lim f / lim g = %d/%d=%d.", fLim, gLim, ans)
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Se \\(\\lim f(x)=%d\\) e \\(\\lim g(x)=%d\\), qual é \\(\\lim (%s)\\)?", fLim, gLim, opStr),
		Answer:      fmt.Sprintf("%d", ans),
		Explanation: desc,
	}
}

type limitContinuityGen struct{}

func (g *limitContinuityGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type entry struct {
		q, a, e string
	}
	table := []entry{
		{"\\(f(x)=x^{2}\\) é contínua em \\(x=2\\)?", "sim", "\\(f(x)=x^{2}\\) é um polinômio, contínuo em toda parte. \\(f(2)=4\\) e \\(\\lim_{x \\to 2} f(x)=4\\)."},
		{"\\(f(x)=\\sin(x)\\) é contínua em \\(x=0\\)?", "sim", "\\(\\sin(x)\\) é contínua em toda parte. \\(\\sin(0)=0\\) e \\(\\lim_{x \\to 0} \\sin(x)=0\\)."},
		{"\\(f(x)=e^{x}\\) é contínua em \\(x=0\\)?", "sim", "\\(e^{x}\\) é contínua em toda parte. \\(e^{0}=1\\) e \\(\\lim_{x \\to 0} e^{x}=1\\)."},
		{"\\(f(x)=|x|\\) é contínua em \\(x=0\\)?", "sim", "\\(|x|\\) é contínua em 0. \\(|0|=0\\) e \\(\\lim_{x \\to 0} |x|=0\\)."},
		{"\\(f(x)=1/x\\) é contínua em \\(x=0\\)?", "não", "\\(1/x\\) tem uma descontinuidade infinita em x=0 (assíntota vertical)."},
		{"\\(f(x)=1/x^{2}\\) é contínua em \\(x=0\\)?", "não", "\\(1/x^{2}\\) tem uma descontinuidade infinita em \\(x=0\\)."},
		{"\\(f(x)=\\tan(x)\\) é contínua em \\(x=\\pi/2\\)?", "não", "\\(\\tan(x)\\) tem uma descontinuidade infinita em \\(x=\\pi/2\\)."},
		{"\\(f(x)=|x|/x\\) é contínua em \\(x=0\\)?", "não", "\\(|x|/x\\) tem uma descontinuidade de salto em \\(x=0\\) (limite à esquerda \\(=-1\\), limite à direita \\(=1\\)."},
	}
	e := table[rand.Intn(len(table))]
	return generator.Problem{
		Question:    e.q,
		Answer:      e.a,
		Explanation: e.e,
	}
}

type derivConceptGen struct{}

func (g *derivConceptGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type entry struct {
		q string
		a int
		e string
	}
	a := randRange(ctx.Difficulty, 1, 5)
	n := randRange(ctx.Difficulty, 2, 4)
	b := randRange(ctx.Difficulty, 1, 6)
	deriv := scaledXPow(a*n, n-1)
	return generator.Problem{
		Question:    fmt.Sprintf("Qual é o coeficiente angular de \\(f(x)=%s\\) em \\(x=%d\\)?", scaledXPow(a, n), b),
		Answer:      strconv.Itoa(a * n * intPow(b, n-1)),
		Explanation: fmt.Sprintf("\\(f'(x)=%s\\), então \\(f'(%d)=%d\\).", deriv, b, a*n*intPow(b, n-1)),
	}
}

type derivPowerRuleGen struct{}

func (g *derivPowerRuleGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	a := rand.Intn(scale*2) + 1
	n := rand.Intn(scale) + 2
	coef := a * n
	exp := n - 1
	return generator.Problem{
		Question:    fmt.Sprintf("Encontre \\(f'(x)\\) se \\(f(x)=%dx^{%d}\\).", a, n),
		Answer:      singleTerm(coef, exp),
		Explanation: fmt.Sprintf("Regra da potência: f'(x)=%d·%d·x^(%d-1)=%s.", a, n, n, singleTerm(coef, exp)),
	}
}

type derivSumRuleGen struct{}

func (g *derivSumRuleGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	a := rand.Intn(max(1, scale*2)) + 2
	n := rand.Intn(max(2, scale)) + 2
	b := rand.Intn(max(1, scale*2)) + 2
	m := rand.Intn(max(2, scale)) + 2
	for m == n {
		m = rand.Intn(max(2, scale)) + 2
	}
	coef1 := a * n
	exp1 := n - 1
	coef2 := b * m
	exp2 := m - 1
	answer := formatPoly([]term{{coef1, exp1}, {coef2, exp2}})
	return generator.Problem{
		Question:    fmt.Sprintf("Encontre \\(f'(x)\\) se \\(f(x)=%dx^{%d}+%dx^{%d}\\).", a, n, b, m),
		Answer:      answer,
		Explanation: fmt.Sprintf("f'(x) = %d·%dx^%d + %d·%dx^%d = %s.", a, n, n-1, b, m, m-1, answer),
	}
}

type derivProductRuleGen struct{}

func (g *derivProductRuleGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	n := rand.Intn(max(1, scale)) + 1
	m := rand.Intn(max(1, scale)) + 1
	a := rand.Intn(max(1, scale*2)) + 1
	// f(x) = x^n (x^m + a) = x^(n+m) + a·x^n
	// f'(x) = (n+m)x^(n+m-1) + a·n·x^(n-1)
	coef1 := n + m
	exp1 := n + m - 1
	coef2 := a * n
	exp2 := n - 1
	answer := formatPoly([]term{{coef1, exp1}, {coef2, exp2}})
	return generator.Problem{
		Question:    fmt.Sprintf("Encontre \\(f'(x)\\) se \\(f(x)=x^{%d}(x^{%d}+%d)\\).", n, m, a),
		Answer:      answer,
		Explanation: fmt.Sprintf("Regra do produto: f'(x)=%dx^%d·(x^%d+%d)+x^%d·%dx^%d = %s.", n, n-1, m, a, n, m, m-1, answer),
	}
}

type derivQuotientRuleGen struct{}

func (g *derivQuotientRuleGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := randRange(ctx.Difficulty, 1, 6)
	b := randRange(ctx.Difficulty, 1, 6)
	if a == b {
		b++
	}
	if rand.Intn(2) == 0 {
		return generator.Problem{
			Question:    fmt.Sprintf("Encontre \\(f'(x)\\) se \\(f(x)=\\frac{x+%d}{x+%d}\\).", a, b),
			Answer:      fmt.Sprintf("%d/(x+%d)^2", b-a, b),
			Explanation: fmt.Sprintf("Regra do quociente: o numerador é \\((x+%d)-(x+%d)=%d\\), então \\(f'(x)=%d/(x+%d)^2\\).", b, a, b-a, b-a, b),
		}
	}
	c := randRange(ctx.Difficulty, 1, 6)
	d := randRange(ctx.Difficulty, 1, 6)
	num := fmt.Sprintf("%dx+%d", a, b)
	den := fmt.Sprintf("%dx+%d", c, d)
	if a == 1 {
		num = fmt.Sprintf("x+%d", b)
	}
	if c == 1 {
		den = fmt.Sprintf("x+%d", d)
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Encontre \\(f'(x)\\) se \\(f(x)=\\frac{%s}{%s}\\).", num, den),
		Answer:      fmt.Sprintf("%d/(%s)^2", a*d-b*c, den),
		Explanation: fmt.Sprintf("Regra do quociente: \\((ad-bc)\\) com \\(a=%d\\), \\(d=%d\\), \\(b=%d\\), \\(c=%d\\) resulta em \\(%d/(%s)^2\\).", a, d, b, c, a*d-b*c, den),
	}
}

type derivChainRuleGen struct{}

func (g *derivChainRuleGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	a := rand.Intn(max(1, scale*2)) + 1
	b := rand.Intn(max(1, scale*2)) + 1
	n := rand.Intn(max(1, scale)) + 2
	// f(x) = (ax+b)^n
	// f'(x) = n·a·(ax+b)^(n-1)
	coef := n * a
	inExp := n - 1
	inner := fmt.Sprintf("%dx+%d", a, b)
	answer := fmt.Sprintf("%d(%s)^%d", coef, inner, inExp)
	return generator.Problem{
		// The exponent used to bind only to the constant: f(x)=6x+1^4 read as
		// 6x + 1^4, whose derivative is a constant, and three reports said so.
		Question:    fmt.Sprintf("Encontre \\(f'(x)\\) se \\(f(x)=(%s)^{%d}\\).", inner, n),
		Answer:      answer,
		Explanation: fmt.Sprintf("Regra da cadeia: f'(x)=%d·(%s)^%d·%d = %s.", n, inner, inExp, a, answer),
	}
}

type derivTrigGen struct{}

func (g *derivTrigGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type entry struct {
		q, a, e string
	}
	a := randRange(ctx.Difficulty, 1, 9)
	b := randRange(ctx.Difficulty, 1, 9)
	switch rand.Intn(3) {
	case 0:
		return generator.Problem{
			Question:    fmt.Sprintf("Encontre \\(f'(x)\\) se \\(f(x)=\\sin(%s)\\).", argX(a)),
			Answer:      coefTerm(a, fmt.Sprintf("cos(%s)", argX(a))),
			Explanation: fmt.Sprintf("Regra da cadeia: \\(\\frac{d}{dx}\\sin(%s)=\\cos(%s)\\cdot %d\\).", argX(a), argX(a), a),
		}
	case 1:
		return generator.Problem{
			Question:    fmt.Sprintf("Encontre \\(f'(x)\\) se \\(f(x)=\\cos(%s)\\).", argX(a)),
			Answer:      "-" + coefTerm(a, fmt.Sprintf("sin(%s)", argX(a))),
			Explanation: fmt.Sprintf("Regra da cadeia: \\(\\frac{d}{dx}\\cos(%s)=-\\sin(%s)\\cdot %d\\).", argX(a), argX(a), a),
		}
	default:
		return generator.Problem{
			Question:    fmt.Sprintf("Encontre \\(f'(x)\\) se \\(f(x)=\\sin(%s)+\\cos(%s)\\).", argX(a), argX(b)),
			Answer:      fmt.Sprintf("%s-%s", coefTerm(a, fmt.Sprintf("cos(%s)", argX(a))), coefTerm(b, fmt.Sprintf("sin(%s)", argX(b)))),
			Explanation: fmt.Sprintf("Derive cada termo: \\(%s\\) e depois \\(-%s\\).", coefTerm(a, fmt.Sprintf("cos(%s)", argX(a))), coefTerm(b, fmt.Sprintf("sin(%s)", argX(b)))),
		}
	}
}

type derivExpLogGen struct{}

func (g *derivExpLogGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type entry struct {
		q, a, e string
	}
	a := randRange(ctx.Difficulty, 1, 9)
	b := randRange(ctx.Difficulty, 1, 5)
	switch rand.Intn(3) {
	case 0:
		inner := "x"
		if a > 1 {
			inner = fmt.Sprintf("%dx", a)
		}
		return generator.Problem{
			Question:    fmt.Sprintf("Encontre \\(f'(x)\\) se \\(f(x)=e^{%s}\\).", inner),
			Answer:      coefTerm(a, fmt.Sprintf("e^(%s)", inner)),
			Explanation: fmt.Sprintf("Regra da cadeia: \\(\\frac{d}{dx}e^{%s}=e^{%s}\\cdot %d\\).", inner, inner, a),
		}
	case 1:
		arg := fmt.Sprintf("%dx+%d", a, b)
		if a == 1 {
			arg = fmt.Sprintf("x+%d", b)
		}
		return generator.Problem{
			Question:    fmt.Sprintf("Encontre \\(f'(x)\\) se \\(f(x)=\\ln(%s)\\).", arg),
			Answer:      fmt.Sprintf("%d/(%s)", a, arg),
			Explanation: fmt.Sprintf("Regra da cadeia: \\(\\frac{d}{dx}\\ln(%s)=\\frac{%d}{%s}\\).", arg, a, arg),
		}
	default:
		return generator.Problem{
			Question:    fmt.Sprintf("Encontre \\(f'(x)\\) se \\(f(x)=\\ln(x^{%d})\\).", a),
			Answer:      fmt.Sprintf("%d/x", a),
			Explanation: fmt.Sprintf("\\(\\ln(x^{%d})=%d\\ln x\\), então a derivada é \\(%d/x\\).", a, a, a),
		}
	}
}

type derivApplicationsGen struct{}

func (g *derivApplicationsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	a := rand.Intn(max(1, scale*2)) + 1
	b := rand.Intn(max(1, scale*2)) + 1
	c := rand.Intn(max(1, scale*2)) + 1
	t0 := rand.Intn(max(1, scale*2)) + 1
	vel := 2*a*t0 + b
	return generator.Problem{
		Question:    fmt.Sprintf("Se \\(s(t)=%dt^{2}+%dt+%d\\), qual é a velocidade em \\(t=%d\\)?", a, b, c, t0),
		Answer:      fmt.Sprintf("%d", vel),
		Explanation: fmt.Sprintf("v(t)=s'(t)=%dt+%d. v(%d)=%d(%d)+%d=%d.", 2*a, b, t0, 2*a, t0, b, vel),
	}
}

type derivOptimizationGen struct{}

func (g *derivOptimizationGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	perim := (rand.Intn(max(1, scale*2)) + 3) * 4 // 12, 16, 20, 24
	width := perim / 4
	area := width * width
	return generator.Problem{
		Question:    fmt.Sprintf("Um retângulo tem perímetro %d. Qual largura (nas mesmas unidades) maximiza a área?", perim),
		Answer:      fmt.Sprintf("%d", width),
		Explanation: fmt.Sprintf("Seja largura=w, altura=%d-w. Área A(w)=w(%d-w)=%dw-w². A'(w)=%d-2w=0 → w=%d. Área máxima = %d.", perim/2, perim/2, perim/2, perim/2, width, area),
	}
}

type integralIndefiniteGen struct{}

func (g *integralIndefiniteGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	a := rand.Intn(max(1, scale*2)) + 1
	n := rand.Intn(max(1, scale)) + 1
	num := a
	den := n + 1
	exp := n + 1
	var answer string
	if num%den == 0 {
		coef := num / den
		answer = fmt.Sprintf("%dx^%d+C", coef, exp)
	} else {
		answer = fmt.Sprintf("(%d/%d)x^%d+C", num, den, exp)
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Calcule \\(\\int %d x^{%d} \\, dx\\).", a, n),
		Answer:      answer,
		Explanation: fmt.Sprintf("Regra da potência para integração: ∫%dx^%d dx = %d/(%d)·x^(%d+1)+C = %s.", a, n, a, n, n, answer),
	}
}

type integralPowerRuleGen struct{}

func (g *integralPowerRuleGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	n := randRange(ctx.Difficulty, 1, 2+scale)
	// The coefficient is a multiple of n+1 so that the antiderivative stays an
	// integer multiple of x^(n+1). An arbitrary coefficient would divide to a
	// fraction, and the concept is graded as an expression.
	k := randRange(ctx.Difficulty, 1, 4)
	c := k * (n + 1)
	answer := coefStr(k) + varPow("x", n+1)
	return generator.Problem{
		Question:    fmt.Sprintf("Calcule \\(\\int %d x^{%d} \\, dx\\) (use a regra da potência para integração, omita \\(+C\\)).", c, n),
		Answer:      answer,
		Explanation: fmt.Sprintf("∫%dx^%d dx = %d/(%d+1)·x^(%d+1)+C = %s+C.", c, n, c, n, n, answer),
	}
}

type integralSubstitutionGen struct{}

// sinPow renders the power of sine used in a substitution stem. A first power
// is the bare function, because \\sin(x)^{1} reads as machine output.
func sinPow(p int) string {
	if p == 1 {
		return "\\sin(x)"
	}
	return fmt.Sprintf("\\sin^{%d}(x)", p)
}

// coefTerm joins a coefficient to a rendered term, dropping the coefficient when
// it is one so the stem does not read as 1 t^{2}.
func coefTerm(c int, term string) string {
	if c == 1 {
		return term
	}
	return fmt.Sprintf("%d %s", c, term)
}

func (g *integralSubstitutionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// One shape is not enough here: a single substitution family varies only in the
	// exponents, which is why this generator produced five stems. Each case below is
	// a different substitution with its answer derived from the parameters, not chosen.
	p := randRange(ctx.Difficulty, 1, 4)
	switch rand.Intn(5) {
	case 0:
		k := randRange(ctx.Difficulty, 1, 4)
		c := k * (p + 1)
		return generator.Problem{
			Question:    fmt.Sprintf("Calcule \\(\\int %d %s e^{%s} \\, dx\\).", c, texPow("x", p), texPow("x", p+1)),
			Answer:      fmt.Sprintf("%se^(x^%d)+C", coefStr(k), p+1),
			Explanation: fmt.Sprintf("Seja u=x^%d, então du=%d x^%d dx. A integral se torna %d vezes a integral de e^u du, que é %de^u+C, ou seja, %se^(x^%d)+C.", p+1, p+1, p, k, k, coefStr(k), p+1),
		}
	case 1:
		return generator.Problem{
			Question:    fmt.Sprintf("Calcule \\(\\int %s \\sin(%s) \\, dx\\).", texPow("x", p), texPow("x", p+1)),
			Answer:      fmt.Sprintf("-cos(x^%d)/%d+C", p+1, p+1),
			Explanation: fmt.Sprintf("Seja u=x^%d, então du=%d x^%d dx. A integral é a integral de sin(u) du sobre %d, que é -cos(u)/%d+C.", p+1, p+1, p, p+1, p+1),
		}
	case 2:
		return generator.Problem{
			Question:    fmt.Sprintf("Calcule \\(\\int \\cos(x) %s \\, dx\\).", sinPow(p)),
			Answer:      fmt.Sprintf("sin^%d(x)/%d+C", p+1, p+1),
			Explanation: fmt.Sprintf("Seja u=sin(x), então du=cos(x) dx. A integral se torna a integral de u^%d du, que é u^%d/%d+C.", p, p+1, p+1),
		}
	case 3:
		b := randRange(ctx.Difficulty, 1, 4)
		return generator.Problem{
			Question:    fmt.Sprintf("Calcule \\(\\int (x+%d)^{%d} \\, dx\\).", b, p+1),
			Answer:      fmt.Sprintf("(x+%d)^%d/%d+C", b, p+2, p+2),
			Explanation: fmt.Sprintf("Seja u=x+%d, então du=dx. A integral se torna a integral de u^%d du, que é u^%d/%d+C.", b, p+1, p+2, p+2),
		}
	default:
		c := randRange(ctx.Difficulty, 1, 6)
		return generator.Problem{
			Question:    fmt.Sprintf("Calcule \\(\\int \\frac{x}{x^{2}+%d} \\, dx\\).", c),
			Answer:      fmt.Sprintf("(1/2)ln(x^2+%d)+C", c),
			Explanation: fmt.Sprintf("Seja u=x^2+%d, então du=2x dx e x dx = du/2. A integral se torna metade da integral de du/u, que é (1/2)ln(x^2+%d)+C.", c, c),
		}
	}
}

type integralDefiniteGen struct{}

func (g *integralDefiniteGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	n := rand.Intn(max(1, scale)) + 1
	k := rand.Intn(max(1, scale*2)) + 1
	a := k * (n + 1)
	upper := rand.Intn(max(1, scale*2)) + 1
	ans := k * mathutil.IntPow(upper, n+1)
	return generator.Problem{
		Question:    fmt.Sprintf("Calcule \\(\\int_{0}^{%d} %d x^{%d} \\, dx\\).", upper, a, n),
		Answer:      fmt.Sprintf("%d", ans),
		Explanation: fmt.Sprintf("∫%dx^%d dx = %d/(%d)·x^(%d). De 0 a %d: %d·%d^(%d)/%d = %d.", a, n, a, n+1, n+1, upper, a, upper, n+1, n+1, ans),
		Facts:       map[string]string{"a": strconv.Itoa(a), "n": strconv.Itoa(n), "upper": strconv.Itoa(upper), "answer": strconv.Itoa(ans)},
	}
}

type integralFTCGen struct{}

func (g *integralFTCGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// The original case only varied the exponent of one integrand. The cases below
	// ask about the derivative of an accumulation function whose upper limit, lower
	// limit and integrand differ, so the answer has to be derived through the rule.
	p := randRange(ctx.Difficulty, 1, 5)
	switch rand.Intn(4) {
	case 0:
		c := randRange(ctx.Difficulty, 2, 5)
		b := randRange(ctx.Difficulty, 1, 6)
		return generator.Problem{
			Question:    fmt.Sprintf("Se \\(F(x)=\\int_{%d}^{x} (%d %s + %d)\\, dt\\), qual é \\(F'(x)\\)?", c, c, texPow("t", p), b),
			Answer:      fmt.Sprintf("%s+%d", coefStr(c)+varPow("x", p), b),
			Explanation: fmt.Sprintf("Pelo Teorema Fundamental do Cálculo, o limite inferior é uma constante, então não contribui para a derivada. Derivar o integrando em t=x dá %s+%d.", coefStr(c)+varPow("x", p), b),
		}
	case 1:
		q := randRange(ctx.Difficulty, 2, 3)
		// F(x) = integral from 0 to x^q of t^p dt, so F'(x) = q x^(q-1) * (x^q)^p.
		exp := q*p + q - 1
		coef := q
		return generator.Problem{
			Question:    fmt.Sprintf("Se \\(F(x)=\\int_{0}^{%s} %s \\, dt\\), qual é \\(F'(x)\\)?", texPow("x", q), texPow("t", p)),
			Answer:      coefStr(coef) + varPow("x", exp),
			Explanation: fmt.Sprintf("Seja u=x^%d, então du=%d x^%d dx. Então F(u)=u^%d/%d e F'(x)=(x^%d)^%d vezes %d x^%d, ou seja, %s.", q, q, q-1, p+1, p+1, q, p, q, q-1, coefStr(coef)+varPow("x", exp)),
		}
	case 2:
		c := randRange(ctx.Difficulty, 1, 6)
		return generator.Problem{
			Question:    fmt.Sprintf("Se \\(F(x)=\\int_{1}^{x} \\frac{%d}{t} \\, dt\\), qual é \\(F'(x)\\)?", c),
			Answer:      fmt.Sprintf("%d/x", c),
			Explanation: fmt.Sprintf("O integrando avaliado em t=x é %d/x, e o limite inferior é constante, então F'(x)=%d/x.", c, c),
		}
	default:
		q := 1 + rand.Intn(3)
		for q == p {
			q = 1 + rand.Intn(3)
		}
		c := randRange(ctx.Difficulty, 1, 4)
		// F(x) = integral of t^p + c t^q, differentiated term by term.
		answer := fmt.Sprintf("%s+%s", powTerm(p, p-1), powTerm(c*q, q-1))
		return generator.Problem{
			Question:    fmt.Sprintf("Se \\(F(x)=\\int_{0}^{x} (%s + %s)\\, dt\\), qual é \\(F'(x)\\)?", texPow("t", p), coefTerm(c, texPow("t", q))),
			Answer:      answer,
			Explanation: fmt.Sprintf("Derivar o integrando em t=x termo a termo dá %s+%s.", powTerm(p, p-1), powTerm(c*q, q-1)),
		}
	}
}

type integralAreaBetweenGen struct{}

func (g *integralAreaBetweenGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := selectMode(ctx, 5)
	switch mode {
	case 0:
		// Area between y = mx and y = 0 from x = 0 to x = L with m even
		m := 2 * randRange(ctx.Difficulty, 1, 9)
		L := randRange(ctx.Difficulty, 1, 8)
		ans := (m * L * L) / 2
		return generator.Problem{
			Question: fmt.Sprintf("Calcule a área delimitada entre \\(y = %d x\\) e o eixo x \\(y = 0\\) de \\(x = 0\\) a \\(x = %d\\).", m, L),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Meta 1: Enuncie a fórmula que rege a área entre curvas: \\(A = \\int_{a}^{b} (f(x) - g(x))\\,dx\\).\\n"+
				"Meta 2: Substitua os parâmetros \\(f(x) = %d x\\), \\(g(x) = 0\\), \\(a = 0\\) e \\(b = %d\\).\\n"+
				"Meta 3: Calcule a integral definida: \\(\\int_{0}^{%d} %d x\\,dx = [%d x^2 / 2]_{0}^{%d} = %d\\).", m, L, L, m, m, L, ans),
		}
	case 1:
		// Area between parabola y = r^2 - x^2 and y = 0 on [-r, r] with r = 3k
		k := randRange(ctx.Difficulty, 1, 12)
		r := 3 * k
		H := r * r
		ans := (4 * r * r * r) / 3
		return generator.Problem{
			Question: fmt.Sprintf("Calcule a área delimitada pela parábola \\(y = %d - x^2\\) e o eixo x \\(y = 0\\).", H),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Meta 1: Enuncie a fórmula que rege: encontre as raízes \\(\\pm %d\\) e integre \\(A = \\int_{-%d}^{%d} (%d - x^2)\\,dx\\).\\n"+
				"Meta 2: Use a simetria: \\(A = 2 \\int_{0}^{%d} (%d - x^2)\\,dx\\).\\n"+
				"Meta 3: Calcule e simplifique: \\(2 [%d x - x^3 / 3]_{0}^{%d} = 2 (%d - %d) = %d\\).", r, r, r, H, r, H, H, r, H*r, (r*r*r)/3, ans),
		}
	case 2:
		// Area between y = kx and y = x^2 from x = 0 to x = k with k = 6m
		m := randRange(ctx.Difficulty, 1, 12)
		k := 6 * m
		ans := (k * k * k) / 6
		return generator.Problem{
			Question: fmt.Sprintf("Calcule a área da região delimitada por \\(y = %d x\\) e \\(y = x^2\\).", k),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Meta 1: Enuncie a fórmula que rege: as interseções ocorrem em \\(x = 0\\) e \\(x = %d\\), então \\(A = \\int_{0}^{%d} (%d x - x^2)\\,dx\\).\\n"+
				"Meta 2: Encontre a primitiva: \\([%d x^2 / 2 - x^3 / 3]_{0}^{%d}\\).\\n"+
				"Meta 3: Calcule e simplifique: \\(\\frac{%d \\cdot %d}{2} - \\frac{%d}{3} = %d\\).", k, k, k, k, k, k, k*k, k*k*k, ans),
		}
	case 3:
		// Area between y = 3kx^2 and y = 0 from x = 0 to x = L
		k := mathutil.ScaleInt(ctx.Difficulty, 1, 5)
		L := mathutil.ScaleInt(ctx.Difficulty, 1, 6)
		ans := k * L * L * L
		coeff := 3 * k
		return generator.Problem{
			Question: fmt.Sprintf("Calcule a área sob a curva \\(y = %d x^2\\) de \\(x = 0\\) a \\(x = %d\\).", coeff, L),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Meta 1: Enuncie a fórmula que rege: \\(A = \\int_{0}^{%d} %d x^2\\,dx\\).\\n"+
				"Meta 2: Encontre a primitiva: \\([%d x^3]_{0}^{%d}\\).\\n"+
				"Meta 3: Calcule e simplifique: \\(%d \\cdot %d^3 = %d\\).", L, coeff, k, L, k, L, ans),
		}
	default:
		// Area between two parallel lines y = mx + b and y = mx from x = 0 to x = L
		m := mathutil.ScaleInt(ctx.Difficulty, 1, 5)
		b := mathutil.ScaleInt(ctx.Difficulty, 2, 8)
		L := mathutil.ScaleInt(ctx.Difficulty, 1, 7)
		ans := b * L
		return generator.Problem{
			Question: fmt.Sprintf("Calcule a área entre as retas \\(y = %d x + %d\\) e \\(y = %d x\\) no intervalo [%d, %d].", m, b, m, 0, L),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Meta 1: Enuncie a fórmula que rege: \\(A = \\int_{a}^{b} (f(x) - g(x))\\,dx\\).\\n"+
				"Meta 2: Substitua \\(f(x) - g(x) = (%d x + %d) - %d x = %d\\).\\n"+
				"Subobjetivo 3: Calcule: \\(\\int_{0}^{%d} %d\\,dx = %d \\cdot %d = %d\\).", m, b, m, b, L, b, b, L, ans),
		}
	}
}

type integralVolumeGen struct{}

func (g *integralVolumeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// The disc method is one formula, so the variety has to come from the curve, the
	// limits and the axis of revolution rather than from picking a row. Each case
	// derives V = pi * integral of radius squared from the parameters it drew.
	reduce := func(num, den int) string {
		d := mathutil.GCD(num, den)
		num, den = num/d, den/d
		if den == 1 {
			return fmt.Sprintf("%dpi", num)
		}
		return fmt.Sprintf("%dpi/%d", num, den)
	}
	switch rand.Intn(4) {
	case 0:
		p := randRange(ctx.Difficulty, 1, 3)
		c := randRange(ctx.Difficulty, 1, 3)
		b := randRange(ctx.Difficulty, 1, 5)
		num := c * c * intPow(b, 2*p+1)
		den := 2*p + 1
		return generator.Problem{
			Question:    fmt.Sprintf("Encontre o volume quando \\(y=%s\\) de \\(x=0\\) a %d é girado em torno do eixo \\(x\\).", coefStr(c)+varPow("x", p), b),
			Answer:      reduce(num, den),
			Explanation: fmt.Sprintf("O método dos discos dá V = pi vezes a integral de (%s)^2 de 0 a %d, ou seja, %d pi x^(%d) integrado, que é %d pi b^(%d)/(%d) com b = %d.", coefStr(c)+varPow("x", p), b, c*c, 2*p, c*c, 2*p+1, 2*p+1, b),
		}
	case 1:
		r := randRange(ctx.Difficulty, 1, 5)
		l := randRange(ctx.Difficulty, 1, 6)
		return generator.Problem{
			Question:    fmt.Sprintf("Encontre o volume quando \\(y=%d\\) de \\(x=0\\) a %d é girado em torno do eixo \\(x\\).", r, l),
			Answer:      fmt.Sprintf("%dpi", r*r*l),
			Explanation: fmt.Sprintf("Um raio constante girando em torno do eixo x varre um cilindro de raio %d e comprimento %d, então V = pi r^2 L = %dpi.", r, l, r*r*l),
		}
	case 2:
		c := randRange(ctx.Difficulty, 1, 4)
		b := randRange(ctx.Difficulty, 1, 6)
		num := c * c * b * b
		curve := "\\sqrt{x}"
		if c != 1 {
			curve = fmt.Sprintf("%d\\sqrt{x}", c)
		}
		return generator.Problem{
			Question:    fmt.Sprintf("Encontre o volume quando \\(y=%s\\) de \\(x=0\\) a %d é girado em torno do eixo \\(x\\).", curve, b),
			Answer:      reduce(num, 2),
			Explanation: fmt.Sprintf("Elevar o raio ao quadrado dá %dx, então V = pi vezes %d vezes b^2/2 com b = %d, ou seja, %d pi/2 reduzido.", c*c, c*c, b, num),
		}
	default:
		p := randRange(ctx.Difficulty, 1, 2)
		c := randRange(ctx.Difficulty, 1, 2)
		a := randRange(ctx.Difficulty, 1, 2)
		b := a + randRange(ctx.Difficulty, 1, 4)
		num := c * c * (intPow(b, 2*p+1) - intPow(a, 2*p+1))
		den := 2*p + 1
		return generator.Problem{
			Question:    fmt.Sprintf("Encontre o volume quando \\(y=%s\\) de \\(x=%d\\) a %d é girado em torno do eixo \\(x\\).", coefStr(c)+varPow("x", p), a, b),
			Answer:      reduce(num, den),
			Explanation: fmt.Sprintf("V = pi vezes a integral de (%s)^2 de %d a %d, que é %d pi (b^(%d) - a^(%d))/(%d) com a = %d e b = %d.", coefStr(c)+varPow("x", p), a, b, c*c, 2*p+1, 2*p+1, 2*p+1, a, b),
		}
	}
}

type derivImplicitGen struct{}

func (g *derivImplicitGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	r := rand.Intn(max(1, scale*2)) + 3
	a := rand.Intn(max(1, scale*2)) + 1
	b := r*r - a*a
	// Ensure integer b
	for b <= 0 {
		a = rand.Intn(r) + 1
		b = r*r - a*a
	}
	bSqrt := 1
	for i := 2; i*i <= b; i++ {
		if i*i == b {
			bSqrt = i
			break
		}
	}
	if bSqrt == 1 {
		bSqrt = b
	}
	// dy/dx = -a/bSqrt
	gcd := mathutil.GCD(mathutil.Abs(a), bSqrt)
	num := -a / gcd
	den := bSqrt / gcd
	answer := fmt.Sprintf("%d/%d", num, den)
	if den == 1 {
		answer = fmt.Sprintf("%d", num)
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Encontre \\(dy/dx\\) em \\((%d,%d)\\) para \\(x^{2}+y^{2}=%d\\).", a, bSqrt, r*r),
		Answer:      answer,
		Explanation: fmt.Sprintf("2x+2y·dy/dx=0 → dy/dx=-x/y. Em (%d,%d): dy/dx=-%d/%d=%s.", a, bSqrt, a, bSqrt, answer),
	}
}

type derivRelatedRatesGen struct{}

func (g *derivRelatedRatesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	dr := rand.Intn(max(1, scale*2)) + 1
	r := rand.Intn(max(1, scale*2)) + 3
	ans := 2 * 3 * r * dr
	answer := fmt.Sprintf("%dpi", ans)
	return generator.Problem{
		Question:    fmt.Sprintf("O raio de um círculo cresce a %d cm/s. Com que rapidez a área cresce quando \\(r=%d\\)?", dr, r),
		Answer:      answer,
		Explanation: fmt.Sprintf("A=πr², dA/dt=2πr·dr/dt=2π(%d)(%d)=%dpi cm²/s.", r, dr, ans),
	}
}

func calcSmallInt(minVal, maxVal int) int {
	if maxVal <= minVal {
		return minVal
	}
	return minVal + rand.Intn(maxVal-minVal+1)
}

func calcAbs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

type integralPartsGen struct{}

func (g *integralPartsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	mode := rand.Intn(5)
	switch mode {
	case 0:
		// int a * x * e^(k * x) dx
		// u = a * x, dv = e^(k * x) dx -> du = a dx, v = e^(k * x) / k
		// int = a * x * e^(k * x) / k - a * e^(k * x) / (k^2) + C
		kVals := []int{1, 2, -1, 3}
		k := kVals[rand.Intn(len(kVals))]
		m := calcSmallInt(1, 3+tier)
		a := m * calcAbs(k)
		if k == 1 {
			q := fmt.Sprintf("Encontre \\(\\int %s e^{x} \\, dx\\).", singleTerm(a, 1))
			ans := fmt.Sprintf("%se^x-%se^x+C", singleTerm(a, 1), singleTerm(a, 0))
			if a == 1 {
				ans = "xe^x-e^x+C"
			}
			ex := fmt.Sprintf("Integração por partes: seja \\(u = %s\\) e \\(dv = e^x \\, dx\\). Então \\(du = %d \\, dx\\) e \\(v = e^x\\). Usando \\(\\int u \\, dv = uv - \\int v \\, du\\), obtém-se \\(%s e^x - \\int %d e^x \\, dx = %s e^x - %d e^x + C\\).",
				singleTerm(a, 1), a, singleTerm(a, 1), a, singleTerm(a, 1), a)
			return generator.Problem{Question: q, Answer: ans, Explanation: ex}
		} else if k == -1 {
			q := fmt.Sprintf("Encontre \\(\\int %s e^{-x} \\, dx\\).", singleTerm(a, 1))
			ans := fmt.Sprintf("-%se^(-x)-%se^(-x)+C", singleTerm(a, 1), singleTerm(a, 0))
			if a == 1 {
				ans = "-xe^(-x)-e^(-x)+C"
			}
			ex := fmt.Sprintf("Integração por partes: seja \\(u = %s\\) e \\(dv = e^{-x} \\, dx\\). Então \\(du = %d \\, dx\\) e \\(v = -e^{-x}\\). Aplicando a fórmula, obtém-se \\(-%s e^{-x} - \\int -%d e^{-x} \\, dx = -%s e^{-x} - %d e^{-x} + C\\).",
				singleTerm(a, 1), a, singleTerm(a, 1), a, singleTerm(a, 1), a)
			return generator.Problem{Question: q, Answer: ans, Explanation: ex}
		} else {
			// k = 2 or 3
			q := fmt.Sprintf("Encontre \\(\\int %s e^{%dx} \\, dx\\).", singleTerm(a, 1), k)
			denom := k * k
			ans := fmt.Sprintf("(%dx-1)e^(%dx)/%d+C", k, k, denom)
			if a > 1 {
				ans = fmt.Sprintf("(%dx-%d)e^(%dx)/%d+C", k*a, a, k, denom)
			}
			ex := fmt.Sprintf("Integração por partes: seja \\(u = %s\\) e \\(dv = e^{%dx} \\, dx\\). Então \\(du = %d \\, dx\\) e \\(v = \\frac{1}{%d} e^{%dx}\\). Portanto \\(\\int %s e^{%dx} \\, dx = \\frac{%s}{%d} e^{%dx} - \\frac{%d}{%d} e^{%dx} + C\\).",
				singleTerm(a, 1), k, a, k, k, singleTerm(a, 1), k, singleTerm(a, 1), k, k, a, denom, k)
			return generator.Problem{Question: q, Answer: ans, Explanation: ex}
		}
	case 1:
		// int a * x * sin(x) dx = -a * x * cos(x) + a * sin(x) + C
		a := calcSmallInt(1, 4+tier)
		q := fmt.Sprintf("Encontre \\(\\int %s \\sin(x) \\, dx\\).", singleTerm(a, 1))
		ans := fmt.Sprintf("-%s*cos(x)+%s*sin(x)+C", singleTerm(a, 1), singleTerm(a, 0))
		if a == 1 {
			ans = "-x*cos(x)+sin(x)+C"
		}
		ex := fmt.Sprintf("Integração por partes: seja \\(u = %s\\) e \\(dv = \\sin(x) \\, dx\\). Então \\(du = %d \\, dx\\) e \\(v = -\\cos(x)\\). Assim, \\(\\int %s \\sin(x) \\, dx = -%s \\cos(x) - \\int -%d \\cos(x) \\, dx = -%s \\cos(x) + %d \\sin(x) + C\\).",
			singleTerm(a, 1), a, singleTerm(a, 1), singleTerm(a, 1), a, singleTerm(a, 1), a)
		return generator.Problem{Question: q, Answer: ans, Explanation: ex}
	case 2:
		// int a * x * cos(x) dx = a * x * sin(x) + a * cos(x) + C
		a := calcSmallInt(1, 4+tier)
		q := fmt.Sprintf("Encontre \\(\\int %s \\cos(x) \\, dx\\).", singleTerm(a, 1))
		ans := fmt.Sprintf("%s*sin(x)+%s*cos(x)+C", singleTerm(a, 1), singleTerm(a, 0))
		if a == 1 {
			ans = "x*sin(x)+cos(x)+C"
		}
		ex := fmt.Sprintf("Integração por partes: seja \\(u = %s\\) e \\(dv = \\cos(x) \\, dx\\). Então \\(du = %d \\, dx\\) e \\(v = \\sin(x)\\). Assim, \\(\\int %s \\cos(x) \\, dx = %s \\sin(x) - \\int %d \\sin(x) \\, dx = %s \\sin(x) + %d \\cos(x) + C\\).",
			singleTerm(a, 1), a, singleTerm(a, 1), singleTerm(a, 1), a, singleTerm(a, 1), a)
		return generator.Problem{Question: q, Answer: ans, Explanation: ex}
	case 3:
		// int x^n * ln(x) dx
		n := calcSmallInt(1, 2)
		if n == 1 {
			q := "Encontre \\(\\int x \\ln(x) \\, dx\\)."
			ans := "x^2ln(x)/2-x^2/4+C"
			ex := "Integração por partes: seja \\(u = \\ln(x)\\) e \\(dv = x \\, dx\\). Então \\(du = \\frac{1}{x} \\, dx\\) e \\(v = \\frac{x^2}{2}\\). Assim, \\(\\int x \\ln(x) \\, dx = \\frac{x^2}{2} \\ln(x) - \\int \\frac{x}{2} \\, dx = \\frac{x^2}{2} \\ln(x) - \\frac{x^2}{4} + C\\)."
			return generator.Problem{Question: q, Answer: ans, Explanation: ex}
		}
		q := "Encontre \\(\\int x^2 \\ln(x) \\, dx\\)."
		ans := "x^3ln(x)/3-x^3/9+C"
		ex := "Integração por partes: seja \\(u = \\ln(x)\\) e \\(dv = x^2 \\, dx\\). Então \\(du = \\frac{1}{x} \\, dx\\) e \\(v = \\frac{x^3}{3}\\). Assim, \\(\\int x^2 \\ln(x) \\, dx = \\frac{x^3}{3} \\ln(x) - \\int \\frac{x^2}{3} \\, dx = \\frac{x^3}{3} \\ln(x) - \\frac{x^3}{9} + C\\)."
		return generator.Problem{Question: q, Answer: ans, Explanation: ex}
	default:
		// int (ax + b) e^x dx = (ax + b) e^x - a e^x + C = (ax + (b - a)) e^x + C
		a := calcSmallInt(1, 3+tier)
		b := calcSmallInt(1, 4+tier)
		q := fmt.Sprintf("Calcule \\(\\int (%s + %d) e^{x} \\, dx\\).", singleTerm(a, 1), b)
		cVal := b - a
		var ans string
		if cVal == 0 {
			ans = fmt.Sprintf("%se^x+C", singleTerm(a, 1))
		} else if cVal > 0 {
			ans = fmt.Sprintf("(%s+%d)e^x+C", singleTerm(a, 1), cVal)
		} else {
			ans = fmt.Sprintf("(%s-%d)e^x+C", singleTerm(a, 1), -cVal)
		}
		ex := fmt.Sprintf("Integração por partes: seja \\(u = %s + %d\\) e \\(dv = e^x \\, dx\\). Então \\(du = %d \\, dx\\) e \\(v = e^x\\). Assim, \\(\\int (%s + %d) e^x \\, dx = (%s + %d) e^x - \\int %d e^x \\, dx = (%s + %d - %d) e^x + C = %s\\).",
			singleTerm(a, 1), b, a, singleTerm(a, 1), b, singleTerm(a, 1), b, a, singleTerm(a, 1), b, a, ans)
		return generator.Problem{Question: q, Answer: ans, Explanation: ex}
	}
}

type integralPartialFractionsGen struct{}

func (g *integralPartialFractionsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	mode := rand.Intn(4)
	switch mode {
	case 0:
		// Distinct linear roots r1 != r2, integer coefficients A, B:
		// f(x) = A / (x - r1) + B / (x - r2) = [(A+B)x - (A*r2 + B*r1)] / [(x - r1)(x - r2)]
		r1 := calcSmallInt(1, 4+tier)
		r2 := -calcSmallInt(1, 4+tier)
		A := calcSmallInt(1, 3+tier)
		B := calcSmallInt(1, 3+tier)
		if rand.Intn(2) == 1 {
			B = -B
		}
		if A+B == 0 && A == 1 {
			B = 2
		}

		pCoeff := A + B
		qCoeff := -(A*r2 + B*r1)

		// Denominator: x^2 - (r1+r2)x + r1*r2
		bDenom := -(r1 + r2)
		cDenom := r1 * r2

		numPoly := formatPoly([]term{{coef: pCoeff, exp: 1}, {coef: qCoeff, exp: 0}})
		denomPoly := formatPoly([]term{{coef: 1, exp: 2}, {coef: bDenom, exp: 1}, {coef: cDenom, exp: 0}})

		q := fmt.Sprintf("Calcule \\(\\int \\frac{%s}{%s} \\, dx\\).", numPoly, denomPoly)

		// Format answer A*ln|x - r1| + B*ln|x - r2| + C
		var ansPartA, ansPartB string
		if A == 1 {
			ansPartA = fmt.Sprintf("ln|x-%d|", r1)
		} else if A == -1 {
			ansPartA = fmt.Sprintf("-ln|x-%d|", r1)
		} else {
			ansPartA = fmt.Sprintf("%dln|x-%d|", A, r1)
		}

		if B == 1 {
			ansPartB = fmt.Sprintf("+ln|x+%d|", -r2)
		} else if B == -1 {
			ansPartB = fmt.Sprintf("-ln|x+%d|", -r2)
		} else if B > 0 {
			ansPartB = fmt.Sprintf("+%dln|x+%d|", B, -r2)
		} else {
			ansPartB = fmt.Sprintf("-%dln|x+%d|", -B, -r2)
		}
		ans := fmt.Sprintf("%s%s+C", ansPartA, ansPartB)

		ex := fmt.Sprintf("Decomposição em frações parciais: \\(\\frac{%s}{(x - %d)(x + %d)} = \\frac{%d}{x - %d} + \\frac{%d}{x + %d}\\). "+
			"Integrando termo a termo, obtém-se \\(%s\\).",
			numPoly, r1, -r2, A, r1, B, -r2, ans)
		return generator.Problem{Question: q, Answer: ans, Explanation: ex}

	case 1:
		// Difference of squares: 2c / (x^2 - c^2) = 1/(x-c) - 1/(x+c)
		c := calcSmallInt(1, 4+tier)
		q := fmt.Sprintf("Calcule \\(\\int \\frac{%d}{x^{2}-%d} \\, dx\\).", 2*c, c*c)
		ans := fmt.Sprintf("ln|x-%d|-ln|x+%d|+C", c, c)
		ex := fmt.Sprintf("Frações parciais: \\(\\frac{%d}{x^2 - %d} = \\frac{1}{x - %d} - \\frac{1}{x + %d}\\). "+
			"Integrando, obtém-se \\(\\ln|x - %d| - \\ln|x + %d| + C\\).", 2*c, c*c, c, c, c, c)
		return generator.Problem{Question: q, Answer: ans, Explanation: ex}

	case 2:
		// x(x + k) where k in {1, -1, 2, -2}
		k := calcSmallInt(1, 3)
		sign := 1
		if rand.Intn(2) == 1 {
			sign = -1
		}
		kVal := sign * k
		if kVal > 0 {
			q := fmt.Sprintf("Calcule \\(\\int \\frac{1}{x(x+%d)} \\, dx\\).", kVal)
			ans := fmt.Sprintf("(1/%d)ln|x|-(1/%d)ln|x+%d|+C", kVal, kVal, kVal)
			if kVal == 1 {
				ans = "ln|x|-ln|x+1|+C"
			}
			ex := fmt.Sprintf("Frações parciais: \\(\\frac{1}{x(x + %d)} = \\frac{1}{%d} \\left(\\frac{1}{x} - \\frac{1}{x + %d}\\right)\\). Integrando, obtém-se \\(%s\\).",
				kVal, kVal, kVal, ans)
			return generator.Problem{Question: q, Answer: ans, Explanation: ex}
		}
		posK := -kVal
		q := fmt.Sprintf("Calcule \\(\\int \\frac{1}{x(x-%d)} \\, dx\\).", posK)
		ans := fmt.Sprintf("(1/%d)ln|x-%d|-(1/%d)ln|x|+C", posK, posK, posK)
		if posK == 1 {
			ans = "ln|x-1|-ln|x|+C"
		}
		ex := fmt.Sprintf("Frações parciais: \\(\\frac{1}{x(x - %d)} = \\frac{1}{%d} \\left(\\frac{1}{x - %d} - \\frac{1}{x}\\right)\\). Integrando, obtém-se \\(%s\\).",
			posK, posK, posK, ans)
		return generator.Problem{Question: q, Answer: ans, Explanation: ex}

	default:
		// Solve for partial fraction coefficient A:
		// 1 / (x^2 - c^2) = A / (x - c) + B / (x + c) -> A = 1 / (2c)
		c := calcSmallInt(1, 3+tier)
		q := fmt.Sprintf("Na decomposição em frações parciais \\(\\frac{1}{x^{2}-%d} = \\frac{A}{x-%d} + \\frac{B}{x+%d}\\), qual é o valor de \\(A\\)?", c*c, c, c)
		ans := fmt.Sprintf("1/%d", 2*c)
		ex := fmt.Sprintf("Escreva \\(1 = A(x + %d) + B(x - %d)\\). Fazendo \\(x = %d\\), obtém-se \\(1 = %dA\\), logo \\(A = \\frac{1}{%d}\\).",
			c, c, c, 2*c, 2*c)
		return generator.Problem{Question: q, Answer: ans, Explanation: ex}
	}
}

func singleTerm(coef, exp int) string {
	if coef == 0 {
		return "0"
	}
	if exp == 0 {
		return fmt.Sprintf("%d", coef)
	}
	if exp == 1 {
		if coef == 1 {
			return "x"
		}
		if coef == -1 {
			return "-x"
		}
		return fmt.Sprintf("%dx", coef)
	}
	if coef == 1 {
		return fmt.Sprintf("x^%d", exp)
	}
	if coef == -1 {
		return fmt.Sprintf("-x^%d", exp)
	}
	return fmt.Sprintf("%dx^%d", coef, exp)
}

type term struct {
	coef int
	exp  int
}

func formatPoly(terms []term) string {
	var parts []string
	for _, t := range terms {
		if t.coef == 0 {
			continue
		}
		parts = append(parts, singleTerm(t.coef, t.exp))
	}
	if len(parts) == 0 {
		return "0"
	}
	var sb strings.Builder
	sb.WriteString(parts[0])
	for _, p := range parts[1:] {
		if strings.HasPrefix(p, "-") {
			sb.WriteString(p)
		} else {
			sb.WriteString("+")
			sb.WriteString(p)
		}
	}
	return sb.String()
}

// --- Derivative generators ---

type rolleGen struct{}

func (g *rolleGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := calcKP(ctx)
	switch kp {
	case 1:
		if rand.Intn(2) == 0 {
			// Monic quadratic with integer roots r1 and r2. The roots share
			// parity, so their midpoint is an integer.
			r1 := randRange(ctx.Difficulty, 1, 20)
			span := 2 * randRange(ctx.Difficulty, 1, 10)
			r2 := r1 + span
			b := r1 + r2
			cVal := r1 * r2
			cMid := b / 2
			return generator.Problem{
				Question: fmt.Sprintf("Para a função \\(f(x) = x^2 - %d x + %d\\) no intervalo \\([%d, %d]\\), encontre o valor \\(c \\in (%d, %d)\\) garantido pelo Teorema de Rolle tal que \\(f'(c) = 0\\).", b, cVal, r1, r2, r1, r2),
				Answer:   fmt.Sprintf("%d", cMid),
				Explanation: fmt.Sprintf("Meta 1: Enuncie o Teorema de Rolle: se \\(f\\) é contínua em \\([a, b]\\), derivável em \\((a, b)\\) e \\(f(a) = f(b)\\), então existe \\(c \\in (a, b)\\) com \\(f'(c) = 0\\).\\n"+
					"Meta 2: Calcule a derivada \\(f'(x) = 2x - %d\\) e iguale-a a zero.\\n"+
					"Meta 3: Resolva para \\(c\\): \\(2c - %d = 0 \\implies c = %d\\).", b, b, cMid),
				KPOrdinal: kp,
			}
		}
		// Scaled quadratic a x^2 - 2ac x is symmetric about c on [c-d, c+d].
		a := randRange(ctx.Difficulty, 2, 4)
		c := randRange(ctx.Difficulty, 2, 20)
		d := randRange(ctx.Difficulty, 1, 6)
		x1 := c - d
		x2 := c + d
		return generator.Problem{
			Question: fmt.Sprintf("Para \\(f(x) = %d x^2 - %d x\\) em \\([%d, %d]\\), encontre o valor \\(c\\) onde \\(f'(c) = 0\\), conforme garantido pelo Teorema de Rolle.", a, 2*a*c, x1, x2),
			Answer:   fmt.Sprintf("%d", c),
			Explanation: fmt.Sprintf("Meta 1: Enuncie o Teorema de Rolle: como \\(f(%d) = f(%d)\\), existe \\(c \\in (%d, %d)\\) com \\(f'(c) = 0\\).\\n"+
				"Meta 2: Derive \\(f(x)\\): \\(f'(x) = %d x - %d\\).\\n"+
				"Meta 3: Resolva \\(%d c - %d = 0 \\implies c = %d\\).", x1, x2, x1, x2, 2*a, 2*a*c, 2*a, 2*a*c, c),
			KPOrdinal: kp,
		}
	case 2:
		if rand.Intn(2) == 0 {
			// Inverted quadratic f(x) = -x^2 + 2kx on [0, 2k].
			k := randRange(ctx.Difficulty, 1, 20)
			b := 2 * k
			return generator.Problem{
				Question: fmt.Sprintf("Para \\(f(x) = -x^2 + %d x\\) em \\([0, %d]\\), encontre o ponto crítico \\(c\\) garantido pelo Teorema de Rolle.", b, b),
				Answer:   fmt.Sprintf("%d", k),
				Explanation: fmt.Sprintf("Meta 1: Confirme a condição de fronteira \\(f(0) = 0\\) e \\(f(%d) = -(%d)^2 + %d(%d) = 0\\).\\n"+
					"Meta 2: Calcule \\(f'(x) = -2x + %d\\) e iguale a zero.\\n"+
					"Meta 3: Resolva \\(-2c + %d = 0 \\implies c = %d\\).", b, b, b, b, b, b, k),
				KPOrdinal: kp,
			}
		}
		// The same parabola scaled by a.
		a := randRange(ctx.Difficulty, 2, 3)
		k := randRange(ctx.Difficulty, 1, 15)
		b := 2 * k
		return generator.Problem{
			Question: fmt.Sprintf("Para \\(f(x) = -%d x^2 + %d x\\) em \\([0, %d]\\), encontre o ponto crítico \\(c\\) garantido pelo Teorema de Rolle.", a, 2*a*k, b),
			Answer:   fmt.Sprintf("%d", k),
			Explanation: fmt.Sprintf("Meta 1: Confirme a condição de fronteira \\(f(0) = 0\\) e \\(f(%d) = -%d(%d)^2 + %d(%d) = 0\\).\\n"+
				"Meta 2: Calcule \\(f'(x) = -%d x + %d\\) e iguale a zero.\\n"+
				"Meta 3: Resolva \\(-%d c + %d = 0 \\implies c = %d\\).", b, a, b, 2*a*k, b, 2*a, 2*a*k, 2*a, 2*a*k, k),
			KPOrdinal: kp,
		}
	default:
		if rand.Intn(2) == 0 {
			// Value of the derivative guaranteed by Rolle.
			x1 := randRange(ctx.Difficulty, 1, 20)
			x2 := x1 + randRange(ctx.Difficulty, 1, 12)
			return generator.Problem{
				Question: fmt.Sprintf("Se uma função diferenciável \\(f(x)\\) satisfaz \\(f(%d) = f(%d)\\) em \\([%d, %d]\\), qual é o valor de \\(f'(c)\\) no ponto \\(c\\) garantido pelo Teorema de Rolle?", x1, x2, x1, x2),
				Answer:   "0",
				Explanation: "Subobjetivo 1: Enunciar a conclusão do Teorema de Rolle: a derivada deve se anular em algum ponto interior \\(c \\in (a, b)\\).\\n" +
					"Subobjetivo 2: Identificar a condição crítica: \\(f'(c) = 0\\).\\n" +
					"Subobjetivo 3: Concluir que o valor da derivada é 0.",
				KPOrdinal: kp,
			}
		}
		// The common value is a different question surface, and the answer is
		// still zero because Rolle's Theorem only needs equality at the ends.
		x1 := randRange(ctx.Difficulty, 1, 15)
		x2 := x1 + randRange(ctx.Difficulty, 2, 12)
		v := randRange(ctx.Difficulty, 0, 20)
		return generator.Problem{
			Question: fmt.Sprintf("Uma função diferenciável satisfaz \\(f(%d) = f(%d) = %d\\) em \\([%d, %d]\\). Qual é o valor de \\(f'(c)\\) no ponto \\(c\\) garantido pelo Teorema de Rolle?", x1, x2, v, x1, x2),
			Answer:   "0",
			Explanation: fmt.Sprintf("Subobjetivo 1: Os dois valores nos extremos são iguais, então o Teorema de Rolle se aplica em \\([%d, %d]\\).\\n"+
				"Subobjetivo 2: O teorema garante um ponto interior \\(c\\) com \\(f'(c) = 0\\).\\n"+
				"Subobjetivo 3: O valor comum %d não altera a derivada nesse ponto, então a resposta é 0.", x1, x2, v),
			KPOrdinal: kp,
		}
	}
}

type mvtGen struct{}

func (g *mvtGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := selectMode(ctx, 5)
	switch mode {
	case 0:
		// Quadratic f(x) = x^2 on [a, b] with same parity
		a := mathutil.ScaleInt(ctx.Difficulty, 1, 6)
		span := 2 * mathutil.ScaleInt(ctx.Difficulty, 1, 4)
		b := a + span
		cMid := (a + b) / 2
		return generator.Problem{
			Question: fmt.Sprintf("Para \\(f(x) = x^2\\) no intervalo \\([%d, %d]\\), encontre o valor \\(c \\in (%d, %d)\\) que satisfaz o Teorema do Valor Médio.", a, b, a, b),
			Answer:   fmt.Sprintf("%d", cMid),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula do Teorema do Valor Médio: \\(f'(c) = \\frac{f(b) - f(a)}{b - a}\\).\\n"+
				"Subobjetivo 2: Calcular a taxa de variação média: \\(\\frac{(%d)^2 - (%d)^2}{%d - %d} = \\frac{%d - %d}{%d} = %d\\).\\n"+
				"Subobjetivo 3: Igualar a \\(f'(c) = 2c = %d\\) e resolver para \\(c = %d\\).", b, a, b, a, b*b, a*a, b-a, a+b, a+b, cMid),
		}
	case 1:
		// General quadratic f(x) = kx^2 + mx on [a, b]
		k := mathutil.ScaleInt(ctx.Difficulty, 1, 4)
		m := mathutil.ScaleInt(ctx.Difficulty, 1, 5)
		a := mathutil.ScaleInt(ctx.Difficulty, 0, 5)
		span := 2 * mathutil.ScaleInt(ctx.Difficulty, 1, 3)
		b := a + span
		cMid := (a + b) / 2
		return generator.Problem{
			Question: fmt.Sprintf("Para \\(f(x) = %d x^2 + %d x\\) em \\([%d, %d]\\), encontre o ponto \\(c\\) garantido pelo Teorema do Valor Médio.", k, m, a, b),
			Answer:   fmt.Sprintf("%d", cMid),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enunciar o Teorema do Valor Médio: \\(f'(c) = \\frac{f(b) - f(a)}{b - a}\\).\\n"+
				"Subobjetivo 2: Para qualquer função quadrática, a taxa de variação instantânea é igual à taxa de variação média no ponto médio \\(c = \\frac{a + b}{2}\\).\\n"+
				"Subobjetivo 3: Calcular o ponto médio: \\(c = \\frac{%d + %d}{2} = %d\\).", a, b, cMid),
		}
	case 2:
		// Average rate of change on [0, b]
		b := mathutil.ScaleInt(ctx.Difficulty, 2, 8)
		k := mathutil.ScaleInt(ctx.Difficulty, 1, 5)
		ans := b + k
		return generator.Problem{
			Question: fmt.Sprintf("Encontre a taxa de variação média \\(\\frac{f(b) - f(a)}{b - a}\\) de \\(f(x) = x^2 + %d x\\) em \\([0, %d]\\).", k, b),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula da taxa de variação média: \\(\\frac{f(b) - f(a)}{b - a}\\).\\n"+
				"Subobjetivo 2: Calcular \\(f(%d) = (%d)^2 + %d(%d) = %d\\) e \\(f(0) = 0\\).\\n"+
				"Subobjetivo 3: Dividir pela largura do intervalo: \\(\\frac{%d - 0}{%d} = %d\\).", b, b, k, b, b*b+k*b, b*b+k*b, b, ans),
		}
	case 3:
		// Kinematics velocity interpretation
		hours := 2
		if ctx.Difficulty > 0.5 {
			hours = 3
		}
		speed := mathutil.ScaleInt(ctx.Difficulty, 45, 80)
		miles := speed * hours
		return generator.Problem{
			Question: fmt.Sprintf("Um carro percorre %d milhas em %d horas. Pelo Teorema do Valor Médio, a que velocidade instantânea (em mph) o carro estava viajando em algum momento durante a viagem?", miles, hours),
			Answer:   fmt.Sprintf("%d", speed),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enunciar o Teorema do Valor Médio na cinemática: \\(v_{\\text{avg}} = \\frac{s(t_2) - s(t_1)}{t_2 - t_1} = s'(c)\\).\\n"+
				"Subobjetivo 2: Substituir a distância \\(\\Delta s = %d\\) e o tempo \\(\\Delta t = %d\\): \\(\\frac{%d}{%d}\\).\\n"+
				"Subobjetivo 3: Dividir para obter a velocidade instantânea %d mph.", miles, hours, miles, hours, speed),
		}
	default:
		// Cubic f(x) = x^3 on [0, 3k] derivative value f'(c)
		k := mathutil.ScaleInt(ctx.Difficulty, 1, 4)
		b := 3 * k
		derivVal := b * b
		return generator.Problem{
			Question: fmt.Sprintf("Para \\(f(x) = x^3\\) em \\([0, %d]\\), qual é o valor da derivada \\(f'(c)\\) garantido pelo Teorema do Valor Médio?", b),
			Answer:   fmt.Sprintf("%d", derivVal),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enunciar o Teorema do Valor Médio: \\(f'(c) = \\frac{f(b) - f(a)}{b - a}\\).\\n"+
				"Subobjetivo 2: Calcular \\(f(%d) = (%d)^3 = %d\\) e \\(f(0) = 0\\).\\n"+
				"Subobjetivo 3: Calcular \\(f'(c) = \\frac{%d}{%d} = %d\\).", b, b, b*b*b, b*b*b, b, derivVal),
		}
	}
}

type cauchyMVTGen struct{}

func (g *cauchyMVTGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := calcKP(ctx)
	switch kp {
	case 1:
		if rand.Intn(2) == 0 {
			// f(x) = x^2, g(x) = x on [a, b].
			a := randRange(ctx.Difficulty, 1, 15)
			span := 2 * randRange(ctx.Difficulty, 1, 8)
			b := a + span
			cMid := (a + b) / 2
			return generator.Problem{
				Question: fmt.Sprintf("Para \\(f(x) = x^2\\) e \\(g(x) = x\\) em \\([%d, %d]\\), encontre o valor \\(c\\) que satisfaz o Teorema do Valor Médio de Cauchy: \\(\\frac{f(b)-f(a)}{g(b)-g(a)} = \\frac{f'(c)}{g'(c)}\\).", a, b),
				Answer:   fmt.Sprintf("%d", cMid),
				Explanation: fmt.Sprintf("Subobjetivo 1: Enunciar o Teorema do Valor Médio de Cauchy: \\(\\frac{f(b) - f(a)}{g(b) - g(a)} = \\frac{f'(c)}{g'(c)}\\).\\n"+
					"Subobjetivo 2: Derivar \\(f'(x) = 2x\\) e \\(g'(x) = 1\\), obtendo o quociente \\(\\frac{2c}{1} = \\frac{(%d)^2 - (%d)^2}{%d - %d} = %d\\).\\n"+
					"Subobjetivo 3: Resolver para \\(c\\): \\(2c = %d \\implies c = %d\\).", a, b, a, b, a+b, a+b, cMid),
				KPOrdinal: kp,
			}
		}
		// Consecutive powers: f(x) = x^n and g(x) = x^(n+1) on [0, (n+1)k].
		// The Cauchy quotient is 1/b, and the derivative quotient is
		// n/((n+1)c), so c = n b/(n+1) = n k.
		n := 2 + rand.Intn(3)
		k := randRange(ctx.Difficulty, 1, 8)
		b := (n + 1) * k
		cVal := n * k
		return generator.Problem{
			Question: fmt.Sprintf("Para \\(f(x) = x^%d\\) e \\(g(x) = x^%d\\) em \\([0, %d]\\), encontre o valor \\(c\\) que satisfaz o Teorema do Valor Médio de Cauchy: \\(\\frac{f(b)-f(a)}{g(b)-g(a)} = \\frac{f'(c)}{g'(c)}\\).", n, n+1, b),
			Answer:   fmt.Sprintf("%d", cVal),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enunciar o Teorema do Valor Médio de Cauchy: \\(\\frac{f(b) - f(a)}{g(b) - g(a)} = \\frac{f'(c)}{g'(c)}\\).\\n"+
				"Subobjetivo 2: O quociente é \\(\\frac{%d^%d}{%d^%d} = \\frac{1}{%d}\\), enquanto o quociente das derivadas é \\(\\frac{%d c^%d}{%d c^%d} = \\frac{%d}{%d c}\\).\\n"+
				"Subobjetivo 3: Resolver \\(\\frac{%d}{%d c} = \\frac{1}{%d}\\), o que dá \\(c = \\frac{%d·%d}{%d} = %d\\).", b, n, b, n+1, b, n, n-1, n+1, n, n, n+1, n, n+1, b, n, b, n+1, cVal),
			KPOrdinal: kp,
		}
	case 2:
		if rand.Intn(2) == 0 {
			// f(x) = x^3, g(x) = x^2 on [0, 3k] gives c = 2k.
			k := randRange(ctx.Difficulty, 1, 20)
			b := 3 * k
			cVal := 2 * k
			return generator.Problem{
				Question: fmt.Sprintf("Para \\(f(x) = x^3\\) e \\(g(x) = x^2\\) em \\([0, %d]\\), encontre \\(c\\) que satisfaz o Teorema do Valor Médio de Cauchy.", b),
				Answer:   fmt.Sprintf("%d", cVal),
				Explanation: fmt.Sprintf("Subobjetivo 1: Enunciar o Teorema do Valor Médio de Cauchy: \\(\\frac{f(b) - f(a)}{g(b) - g(a)} = \\frac{f'(c)}{g'(c)}\\).\\n"+
					"Subobjetivo 2: Substitua as derivadas \\(f'(c) = 3c^2\\) e \\(g'(c) = 2c\\), então \\(\\frac{3c^2}{2c} = \\frac{3}{2}c\\).\\n"+
					"Subobjetivo 3: Calcule o quociente \\(\\frac{(%d)^3 - 0}{(%d)^2 - 0} = %d\\) e resolva \\(\\frac{3}{2}c = %d \\implies c = %d\\).", b, b, b, b, cVal),
				KPOrdinal: kp,
			}
		}
		// A coefficient on f cancels from both sides, so c is unchanged but the
		// question is a different pair of functions.
		m := randRange(ctx.Difficulty, 2, 3)
		k := randRange(ctx.Difficulty, 1, 20)
		b := 3 * k
		cVal := 2 * k
		return generator.Problem{
			Question: fmt.Sprintf("Para \\(f(x) = %d x^3\\) e \\(g(x) = x^2\\) em \\([0, %d]\\), encontre \\(c\\) que satisfaz o Teorema do Valor Médio de Cauchy.", m, b),
			Answer:   fmt.Sprintf("%d", cVal),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enunciar o Teorema do Valor Médio de Cauchy: \\(\\frac{f(b) - f(a)}{g(b) - g(a)} = \\frac{f'(c)}{g'(c)}\\).\\n"+
				"Subobjetivo 2: O quociente é \\(\\frac{%d(%d)^3}{(%d)^2} = %d\\), e o quociente das derivadas é \\(\\frac{%d c^2}{2c} = \\frac{%d}{2}c\\).\\n"+
				"Subobjetivo 3: Resolva \\(\\frac{%d}{2}c = %d \\implies c = %d\\).", m, b, b, m*b, 3*m, 3*m, 3*m, m*b, cVal),
			KPOrdinal: kp,
		}
	default:
		// Cauchy quotient evaluation for a general pair of powers.
		p := 2 + rand.Intn(3)
		q := 1 + rand.Intn(p-1)
		k := randRange(ctx.Difficulty, 2, 6)
		b := randRange(ctx.Difficulty, 2, 6)
		ans := k * intPow(b, p-q)
		return generator.Problem{
			Question: fmt.Sprintf("Calcule o quociente de Cauchy \\(\\frac{f(b)-f(a)}{g(b)-g(a)}\\) para \\(f(x) = %d x^%d\\) e \\(g(x) = x^%d\\) em \\([0, %d]\\).", k, p, q, b),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie o quociente de diferenças de Cauchy: \\(\\frac{f(b) - f(a)}{g(b) - g(a)}\\).\\n"+
				"Subobjetivo 2: Calcule \\(f(%d) = %d(%d)^%d = %d\\) e \\(g(%d) = (%d)^%d = %d\\).\\n"+
				"Subobjetivo 3: Divida: \\(\\frac{%d}{%d} = %d\\).", b, k, b, p, k*intPow(b, p), b, b, q, intPow(b, q), k*intPow(b, p), intPow(b, q), ans),
			KPOrdinal: kp,
		}
	}
}

type fermatGen struct{}

func (g *fermatGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := selectMode(ctx, 5)
	switch mode {
	case 0:
		// Parabola vertex local extremum c
		h := mathutil.ScaleInt(ctx.Difficulty, 1, 8)
		a := mathutil.ScaleInt(ctx.Difficulty, 1, 3)
		b := 2 * a * h
		k := mathutil.ScaleInt(ctx.Difficulty, 1, 10)
		cConst := a*h*h + k
		return generator.Problem{
			Question: fmt.Sprintf("Encontre o ponto crítico \\(c\\) onde \\(f(x) = %d x^2 - %d x + %d\\) atinge seu extremo local de acordo com o Teorema de Fermat.", a, b, cConst),
			Answer:   fmt.Sprintf("%d", h),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie o Teorema de Fermat: extremos locais diferenciáveis satisfazem \\(f'(c) = 0\\).\\n"+
				"Subobjetivo 2: Derive: \\(f'(x) = 2(%d)x - %d = %d x - %d\\).\\n"+
				"Subobjetivo 3: Iguale \\(%d c - %d = 0\\) e resolva para \\(c = %d\\).", a, b, 2*a, b, 2*a, b, h),
		}
	case 1:
		// Value of derivative at local extremum
		x0 := mathutil.ScaleInt(ctx.Difficulty, 1, 12)
		return generator.Problem{
			Question: fmt.Sprintf("Se uma função diferenciável \\(f(x)\\) atinge um extremo local em \\(x = %d\\), qual é o valor de \\(f'(%d)\\) pelo Teorema de Fermat?", x0, x0),
			Answer:   "0",
			Explanation: "Subobjetivo 1: Enuncie o Teorema de Fermat sobre pontos estacionários: se \\(f\\) tem um extremo local em \\(c\\) e \\(f'(c)\\) existe, então \\(f'(c) = 0\\).\\n" +
				"Subobjetivo 2: Identifique que \\(f\\) é diferenciável no extremo local.\\n" +
				"Subobjetivo 3: Conclua que \\(f'(c) = 0\\).",
		}
	case 2:
		// Smaller critical point of cubic
		h1 := mathutil.ScaleInt(ctx.Difficulty, 1, 5)
		h2 := h1 + mathutil.ScaleInt(ctx.Difficulty, 1, 4)
		b := 3 * (h1 + h2)
		cVal := 6 * h1 * h2
		return generator.Problem{
			Question: fmt.Sprintf("Encontre o menor ponto crítico de \\(f(x) = 2x^3 - %d x^2 + %d x\\) onde pode ocorrer um extremo local.", b, cVal),
			Answer:   fmt.Sprintf("%d", h1),
			Explanation: fmt.Sprintf("Subobjetivo 1: Derive \\(f(x)\\): \\(f'(x) = 6x^2 - %d x + %d = 6(x - %d)(x - %d)\\).\\n"+
				"Subobjetivo 2: Iguale \\(f'(x) = 0\\) para encontrar os pontos estacionários \\(x = %d\\) e \\(x = %d\\).\\n"+
				"Subobjetivo 3: Selecione o menor ponto crítico: %d.", 2*b, cVal, h1, h2, h1, h2, h1),
		}
	case 3:
		// Maximum value at stationary point for f(x) = -(x - h)^2 + K
		h := mathutil.ScaleInt(ctx.Difficulty, 1, 7)
		k := mathutil.ScaleInt(ctx.Difficulty, 5, 25)
		return generator.Problem{
			Question: fmt.Sprintf("A função \\(f(x) = -(x - %d)^2 + %d\\) atinge seu máximo local em seu ponto estacionário. Qual é esse valor máximo?", h, k),
			Answer:   fmt.Sprintf("%d", k),
			Explanation: fmt.Sprintf("Subobjetivo 1: Aplique o Teorema de Fermat: o ponto estacionário ocorre onde \\(f'(x) = -2(x - %d) = 0 \\implies x = %d\\).\\n"+
				"Subobjetivo 2: Substitua \\(x = %d\\) em \\(f(x)\\): \\(f(%d) = -(%d - %d)^2 + %d\\).\\n"+
				"Subobjetivo 3: Calcule: \\(0 + %d = %d\\).", h, h, h, h, h, h, k, k, k),
		}
	default:
		// Count of stationary points for non-degenerate quadratic
		return generator.Problem{
			Question: "Quantos pontos estacionários (onde \\(f'(c) = 0\\)) possui um polinômio quadrático não degenerado \\(f(x) = ax^2 + bx + c\\)?",
			Answer:   "1",
			Explanation: "Subobjetivo 1: Calcule a derivada de uma quadrática: \\(f'(x) = 2ax + b\\).\\n" +
				"Subobjetivo 2: Iguale \\(2ax + b = 0\\).\\n" +
				"Subobjetivo 3: Como \\(a \\ne 0\\), há exatamente uma solução única \\(x = -\\frac{b}{2a}\\), então a contagem é 1.",
		}
	}
}

type differenceQuotientGen struct{}

func (g *differenceQuotientGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := selectMode(ctx, 5)
	switch mode {
	case 0:
		// f(x) = a x^2 + b x
		a := mathutil.ScaleInt(ctx.Difficulty, 1, 4)
		b := mathutil.ScaleInt(ctx.Difficulty, 1, 5)
		x0 := mathutil.ScaleInt(ctx.Difficulty, 1, 6)
		h := mathutil.ScaleInt(ctx.Difficulty, 1, 4)
		fx0 := a*x0*x0 + b*x0
		x1 := x0 + h
		fx1 := a*x1*x1 + b*x1
		ans := (fx1 - fx0) / h
		return generator.Problem{
			Question: fmt.Sprintf("Para \\(f(x) = %d x^2 + %d x\\), calcule o quociente de diferenças \\(\\frac{f(%d + %d) - f(%d)}{%d}\\).", a, b, x0, h, x0, h),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a fórmula do quociente de diferenças: \\(\\frac{f(x_0 + h) - f(x_0)}{h}\\).\\n"+
				"Subobjetivo 2: Calcule \\(f(%d) = %d\\) e \\(f(%d) = %d\\), então \\(f(%d) - f(%d) = %d - %d = %d\\).\\n"+
				"Subobjetivo 3: Divida por \\(h = %d\\): \\(\\frac{%d}{%d} = %d\\).", x1, fx1, x0, fx0, x1, x0, fx1, fx0, fx1-fx0, h, fx1-fx0, h, ans),
		}
	case 1:
		// Linear function f(x) = m x + b
		m := mathutil.ScaleInt(ctx.Difficulty, 2, 8)
		b := mathutil.ScaleInt(ctx.Difficulty, 1, 10)
		x0 := mathutil.ScaleInt(ctx.Difficulty, 1, 5)
		h := mathutil.ScaleInt(ctx.Difficulty, 1, 4)
		return generator.Problem{
			Question: fmt.Sprintf("Para a função linear \\(f(x) = %d x + %d\\), calcule o quociente de diferenças \\(\\frac{f(%d + %d) - f(%d)}{%d}\\).", m, b, x0, h, x0, h),
			Answer:   fmt.Sprintf("%d", m),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie o quociente de diferenças para uma função linear: \\(\\frac{f(x + h) - f(x)}{h}\\).\\n"+
				"Subobjetivo 2: Substitua \\(f(x + h) - f(x) = [%d(x + h) + %d] - [%d x + %d] = %d h\\).\\n"+
				"Subobjetivo 3: Divida por \\(h\\): \\(\\frac{%d h}{h} = %d\\).", m, b, m, b, m, m, m),
		}
	case 2:
		// f(x) = x^3 at a variable base point, so both x0 and h vary.
		x0 := randRange(ctx.Difficulty, 1, 9)
		h := randRange(ctx.Difficulty, 1, 12)
		ans := 3*x0*x0 + 3*x0*h + h*h
		return generator.Problem{
			Question: fmt.Sprintf("Para \\(f(x) = x^3\\), calcule o quociente diferencial \\(\\frac{f(%d + %d) - f(%d)}{%d}\\).", x0, h, x0, h),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: Expanda \\((x_0 + h)^3 = x_0^3 + 3x_0^2h + 3x_0h^2 + h^3\\) com \\(x_0 = %d\\) e \\(h = %d\\).\\n"+
				"Subobjetivo 2: Subtraia \\(f(x_0) = x_0^3\\), restando \\(3x_0^2h + 3x_0h^2 + h^3\\), e divida por \\(h\\) para obter \\(3x_0^2 + 3x_0h + h^2\\).\\n"+
				"Subobjetivo 3: Substitua: \\(3(%d)^2 + 3(%d)(%d) + (%d)^2 = %d\\).", x0, h, x0, x0, h, h, ans),
			Facts: map[string]string{"x0": fmt.Sprintf("%d", x0), "h": fmt.Sprintf("%d", h), "answer": fmt.Sprintf("%d", ans)},
		}
	case 3:
		// Limit of difference quotient (instantaneous derivative)
		a := mathutil.ScaleInt(ctx.Difficulty, 1, 5)
		x0 := mathutil.ScaleInt(ctx.Difficulty, 1, 6)
		ans := 2 * a * x0
		return generator.Problem{
			Question: fmt.Sprintf("Qual é o limite do quociente diferencial \\(\\lim_{h \\to 0} \\frac{f(%d + h) - f(%d)}{h}\\) para \\(f(x) = %d x^2\\)?", x0, x0, a),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: Reconheça que o limite do quociente diferencial define a derivada: \\(f'(x_0) = \\lim_{h \\to 0} \\frac{f(x_0 + h) - f(x_0)}{h}\\).\\n"+
				"Subobjetivo 2: Derive \\(f(x) = %d x^2\\): \\(f'(x) = 2(%d)x = %d x\\).\\n"+
				"Subobjetivo 3: Calcule em \\(x = %d\\): \\(f'(%d) = %d(%d) = %d\\).", a, a, 2*a, x0, x0, 2*a, x0, ans),
		}
	default:
		// Quadratic difference quotient at x0 = 0
		a := mathutil.ScaleInt(ctx.Difficulty, 1, 5)
		b := mathutil.ScaleInt(ctx.Difficulty, 1, 5)
		h := mathutil.ScaleInt(ctx.Difficulty, 1, 6)
		ans := a*h + b
		return generator.Problem{
			Question: fmt.Sprintf("Para \\(f(x) = %d x^2 + %d x\\), calcule \\(\\frac{f(%d) - f(0)}{%d}\\).", a, b, h, h),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: Substitua \\(x = %d\\) em \\(f(x)\\): \\(f(%d) = %d(%d)^2 + %d(%d) = %d\\).\\n"+
				"Subobjetivo 2: Subtraia \\(f(0) = 0\\), obtendo o numerador %d.\\n"+
				"Subobjetivo 3: Divida por %d: \\(\\frac{%d}{%d} = %d\\).", h, h, a, h, b, h, a*h*h+b*h, a*h*h+b*h, h, a*h*h+b*h, h, ans),
		}
	}
}

type differentialGen struct{}

func (g *differentialGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := calcKP(ctx)

	var question, explanation string
	var answer int
	switch kp {
	case 1:
		// Differential dy = f'(x) dx for y = a x^p.
		p := 2 + rand.Intn(2)
		a := randRange(ctx.Difficulty, 2, 5)
		x0 := randRange(ctx.Difficulty, 1, 9)
		dx := randRange(ctx.Difficulty, 1, 5)
		deriv := p * a * intPow(x0, p-1)
		answer = deriv * dx
		question = fmt.Sprintf("Se \\(y = %d x^%d\\) em \\(x = %d\\), calcule o diferencial \\(dy\\) para \\(dx = %d\\).", a, p, x0, dx)
		explanation = fmt.Sprintf("Subobjetivo 1: Enuncie a definição de diferencial: \\(dy = f'(x) dx\\).\\n"+
			"Subobjetivo 2: Derive: \\(f'(x) = %s\\) e calcule em \\(x = %d\\): \\(f'(%d) = %d\\).\\n"+
			"Subobjetivo 3: Multiplique por \\(dx = %d\\): \\(dy = (%d)(%d) = %d\\).", calcPowerTerm(p*a, p-1), x0, x0, deriv, dx, deriv, dx, answer)
	case 2:
		// The cubic and quartic differentials keep the same rule and a larger
		// evaluation point than the quadratic branch.
		p := 3 + rand.Intn(2)
		a := randRange(ctx.Difficulty, 2, 4)
		x0 := randRange(ctx.Difficulty, 1, 6)
		dx := randRange(ctx.Difficulty, 1, 4)
		deriv := p * a * intPow(x0, p-1)
		answer = deriv * dx
		question = fmt.Sprintf("Se \\(y = %d x^%d\\) em \\(x = %d\\), calcule o diferencial \\(dy\\) para \\(dx = %d\\).", a, p, x0, dx)
		explanation = fmt.Sprintf("Subobjetivo 1: Enuncie a fórmula do diferencial: \\(dy = f'(x) dx\\).\\n"+
			"Subobjetivo 2: Derive: \\(f'(x) = %s\\) e calcule em \\(x = %d\\): \\(f'(%d) = %d\\).\\n"+
			"Subobjetivo 3: Multiplique por \\(dx = %d\\): \\(dy = (%d)(%d) = %d\\).", calcPowerTerm(p*a, p-1), x0, x0, deriv, dx, deriv, dx, answer)
	default:
		// Linear approximation change for f(x) = a x^p + b x.
		p := 2 + rand.Intn(2)
		a := randRange(ctx.Difficulty, 2, 4)
		b := randRange(ctx.Difficulty, 2, 6)
		x0 := randRange(ctx.Difficulty, 1, 6)
		dx := randRange(ctx.Difficulty, 1, 4)
		deriv := p*a*intPow(x0, p-1) + b
		answer = deriv * dx
		question = fmt.Sprintf("Para \\(f(x) = %d x^%d + %d x\\) em \\(x = %d\\), calcule a aproximação diferencial \\(dy\\) para \\(dx = %d\\).", a, p, b, x0, dx)
		explanation = fmt.Sprintf("Subobjetivo 1: Enuncie o diferencial da aproximação linear: \\(dy = f'(x) dx\\).\\n"+
			"Subobjetivo 2: Calcule \\(f'(x) = %s + %d\\) e avalie em \\(x = %d\\): \\(f'(%d) = %d\\).\\n"+
			"Subobjetivo 3: Multiplique por \\(dx = %d\\): \\(dy = (%d)(%d) = %d\\).", calcPowerTerm(p*a, p-1), b, x0, x0, deriv, dx, deriv, dx, answer)
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       map[string]string{"answer": strconv.Itoa(answer)},
		KPOrdinal:   kp,
	}
}

// calcPowerTerm renders c x^k with a silent unit coefficient and no exponent
// when k is one.
func calcPowerTerm(c, k int) string {
	switch {
	case c == 1 && k == 0:
		return "1"
	case c == 1 && k == 1:
		return "x"
	case c == 1:
		return fmt.Sprintf("x^%d", k)
	case k == 0:
		return strconv.Itoa(c)
	case k == 1:
		return fmt.Sprintf("%d x", c)
	default:
		return fmt.Sprintf("%d x^%d", c, k)
	}
}

type convexityGen struct{}

func (g *convexityGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// The answer is a classification rather than an expression, so the question
	// is multiple choice. A symbolic concept renders a maths field, and a learner
	// who types "convex" into it is marked wrong (report 118).
	const convex, concave, neither = "convex", "concave", "neither"
	var question, answer, explanation string
	switch rand.Intn(3) {
	case 0:
		a := randRange(ctx.Difficulty, 1, 6)
		if rand.Intn(2) == 0 {
			a = -a
		}
		b := randRange(ctx.Difficulty, 0, 9)
		f := fmt.Sprintf("%sx^{2}%s", coefStr(a), signedTerm(b, "x"))
		question = fmt.Sprintf("\\(f(x)=%s\\) é convexa ou côncava?", f)
		if a > 0 {
			answer = convex
		} else {
			answer = concave
		}
		explanation = fmt.Sprintf("\\(f'(x)=2\\cdot(%d)x%+d\\) e \\(f''(x)=%d\\), que é %s que zero em toda parte, então \\(f\\) é %s em toda parte.", a, b, 2*a, map[bool]string{true: "above", false: "below"}[a > 0], answer)
	case 1:
		a := randRange(ctx.Difficulty, 1, 3)
		if rand.Intn(2) == 0 {
			a = -a
		}
		p := randRange(ctx.Difficulty, 1, 4)
		if rand.Intn(2) == 0 {
			p = -p
		}
		b := randRange(ctx.Difficulty, 0, 6)
		f := fmt.Sprintf("%sx^{3}%s", coefStr(a), signedTerm(b, "x"))
		question = fmt.Sprintf("\\(f(x)=%s\\) é convexa ou côncava em \\(x=%d\\)?", f, p)
		second := 6 * a * p
		if second > 0 {
			answer = convex
		} else {
			answer = concave
		}
		explanation = fmt.Sprintf("\\(f''(x)=%dx\\), então \\(f''(%d)=%d\\), que é %s que zero. A curva é %s nesse ponto.", 6*a, p, second, map[bool]string{true: "above", false: "below"}[second > 0], answer)
	default:
		n := randRange(ctx.Difficulty, 2, 6)
		question = fmt.Sprintf("\\(f(x)=x^{%d}\\) é convexa ou côncava em \\(x=1\\)?", n)
		answer = convex
		explanation = fmt.Sprintf("\\(f''(x)=%s\\), e em \\(x=1\\) isso é %d, que é positivo. Então \\(f\\) é convexa em \\(x=1\\).", powTerm(n*(n-1), n-2), n*(n-1))
	}
	distractors := []string{}
	for _, o := range []string{convex, concave, neither} {
		if o != answer {
			distractors = append(distractors, o)
		}
	}
	p := generator.MultipleChoice(question, answer, distractors...)
	p.Explanation = explanation
	return p
}

type nonDiffGen struct{}

func (g *nonDiffGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// Same reason as the continuity generator: the answer is a verdict, not an
	// expression, so it is offered as choices instead of a maths field.
	a := randRange(ctx.Difficulty, 1, 5)
	if rand.Intn(2) == 0 {
		a = -a
	}
	c := randRange(ctx.Difficulty, 1, 4)
	var question, answer, explanation string
	switch rand.Intn(5) {
	case 0:
		question = fmt.Sprintf("\\(f(x)=|x%+d|\\) é diferenciável em \\(x=%d\\)?", -a, a)
		answer = "não"
		explanation = fmt.Sprintf("A inclinação à esquerda em \\(x=%d\\) é -1 e a inclinação à direita é 1. Um bico não tem uma única reta tangente, então a derivada não existe, embora a função seja contínua nesse ponto.", a)
	case 1:
		question = fmt.Sprintf("\\(f(x)=x^{2}%+d\\) é diferenciável em \\(x=%d\\)?", c, a)
		answer = "sim"
		explanation = fmt.Sprintf("Um polinômio é diferenciável em toda parte. \\(f'(x)=2x\\), então a inclinação em \\(x=%d\\) é %d.", a, 2*a)
	case 2:
		question = fmt.Sprintf("\\(f(x)=\\sqrt[3]{x%+d}\\) é diferenciável em \\(x=%d\\)?", -a, a)
		answer = "não"
		explanation = fmt.Sprintf("A função é contínua em \\(x=%d\\), mas sua inclinação cresce sem limite quando \\(x\\) se aproxima de %d. Uma tangente vertical significa que a derivada não existe.", a, a)
	case 3:
		question = fmt.Sprintf("\\(f(x)=\\frac{%d}{x%+d}\\) é diferenciável em \\(x=%d\\)?", c, -a, a)
		answer = "não"
		explanation = fmt.Sprintf("A função nem sequer está definida em \\(x=%d\\), porque o denominador é zero ali. A diferenciabilidade exige que a função exista no ponto, então ela falha antes da derivada.", a)
	default:
		question = fmt.Sprintf("\\(f(x)=(x%+d)|x%+d|\\) é diferenciável em \\(x=%d\\)?", -a, -a, a)
		answer = "sim"
		explanation = fmt.Sprintf("Ambos os quocientes de diferenças laterais em \\(x=%d\\) tendem a 0, então a derivada existe e é igual a 0. O valor absoluto tem um bico por si só, mas multiplicar por \\((x%+d)\\) achata esse bico em uma tangente horizontal.", a, -a)
	}
	p := generator.MultipleChoice(question, answer, "sim", "não")
	p.Explanation = explanation
	return p
}

type partialDerivGen struct{}

func (g *partialDerivGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	a := rand.Intn(max(1, scale*2)) + 1
	b := rand.Intn(max(1, scale*2)) + 1
	// f(x,y) = a·x²·y + b·xy²
	// ∂f/∂x = 2a·xy + b·y²
	// ∂f/∂y = a·x² + 2b·xy
	x0 := rand.Intn(max(1, scale*2)) + 1
	y0 := rand.Intn(max(1, scale*2)) + 1
	which := rand.Intn(2)
	var answerStr, explainStr string
	if which == 0 {
		val := 2*a*x0*y0 + b*y0*y0
		answerStr = fmt.Sprintf("%d", val)
		explainStr = fmt.Sprintf("df/dx = 2axy + by^2 = 2(%d)(%d)(%d)+%d(%d)^2 = %d.", a, x0, y0, b, y0, val)
	} else {
		val := a*x0*x0 + 2*b*x0*y0
		answerStr = fmt.Sprintf("%d", val)
		explainStr = fmt.Sprintf("df/dy = ax^2 + 2bxy = (%d)(%d)^2+2(%d)(%d)(%d) = %d.", a, x0, b, x0, y0, val)
	}
	dir := []string{"x", "y"}[which]
	return generator.Problem{
		Question:    fmt.Sprintf("Encontre \\(\\partial f/\\partial %s\\) em \\((%d,%d)\\) para \\(f(x,y)=%dx^{2}y+%dxy^{2}\\). (insira um número)", dir, x0, y0, a, b),
		Answer:      answerStr,
		Explanation: explainStr,
	}
}

// --- Integral generators ---

type arcLengthGen struct{}

func (g *arcLengthGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*4)
	type entry struct {
		q, a, e string
	}
	tableEasy := []entry{
		{"O comprimento de arco integra a velocidade sqrt(1+(f')^2). Para \\(y=3x\\), quanto é \\((f')^2\\)? (insira um número)", "9", "f'=3, então (f')^2=9 e o integrando é sqrt(1+9)=sqrt(10). O comprimento de arco é a integral da velocidade: ∫ₐᵇ √(1+(f'(x))²) dx."},
		{"Qual é o comprimento de arco de \\(y=2x\\) de \\(x=0\\) a 1?", "sqrt(5)", "f'(x)=2, então L = ∫₀¹√(1+4)dx = √5."},
		{"Qual é o comprimento de arco de \\(y=x\\) de \\(x=0\\) a 3?", "3sqrt(2)", "f'(x)=1, então L = ∫₀³√2 dx = 3√2."},
		{"No integrando do comprimento de arco √(1+(f')²), quanto é f' para \\(y=3x\\)?", "3", "A derivada de 3x é a constante 3."},
	}
	tableHard := []entry{
		{"Qual é o comprimento de arco de \\(y=4x\\) de \\(x=0\\) a 2?", "2sqrt(17)", "f'(x)=4, então L = ∫₀²√17 dx = 2√17."},
		{"Qual integrando substitui √(1+(f')²) para uma curva paramétrica \\((x(t),y(t))\\)?", "sqrt((dx/dt)^2+(dy/dt)^2)", "O comprimento de arco paramétrico usa ∫√((dx/dt)²+(dy/dt)²)dt."},
	}
	// Computed shapes: a line y = m x over a drawn interval gives length
	// b sqrt(1 + m^2), and the parametric line (3t, 4t) moves at constant
	// speed 5, so both vary with the parameters rather than with a fixed six.
	m := 1 + rand.Intn(6)
	b := 1 + rand.Intn(5)
	length := fmt.Sprintf("%dsqrt(%d)", b, 1+m*m)
	if b == 1 {
		length = fmt.Sprintf("sqrt(%d)", 1+m*m)
	}
	k := 1 + rand.Intn(5)
	tableEasy = append(tableEasy,
		entry{fmt.Sprintf("Qual é o comprimento de arco de \\(y=%dx\\) de \\(x=0\\) a %d?", m, b), length,
			fmt.Sprintf("f'(x) = %d, então o integrando é sqrt(1+%d) e L = %d sqrt(%d).", m, m*m, b, 1+m*m)},
		entry{fmt.Sprintf("Para \\(y=%dx\\), quanto é \\((f')^2\\)? (insira um número)", m), strconv.Itoa(m * m),
			fmt.Sprintf("A derivada de %dx é a constante %d, então seu quadrado é %d.", m, m, m*m)},
		entry{fmt.Sprintf("Qual é o comprimento de arco da curva paramétrica \\((x,y)=(3t,4t)\\) de \\(t=0\\) a %d?", k), strconv.Itoa(5 * k),
			fmt.Sprintf("A velocidade é sqrt(3^2+4^2) = 5, então o comprimento é 5 vezes %d.", k)},
	)
	pool := tableEasy
	if scale > 3 {
		pool = append(tableEasy, tableHard...)
	}
	e := pool[rand.Intn(len(pool))]
	return generator.Problem{Question: e.q, Answer: e.a, Explanation: e.e}
}

type expIntegralGen struct{}

func (g *expIntegralGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	a := rand.Intn(max(1, scale*2)) + 1
	b := rand.Intn(max(1, scale*2)) + 1
	return generator.Problem{
		Question:    fmt.Sprintf("Calcule \\(\\int %d e^{%d x} \\, dx\\).", a, b),
		Answer:      fmt.Sprintf("(%d/%d)e^(%dx)+C", a, b, b),
		Explanation: fmt.Sprintf("∫%d·e^(%dx) dx = %d·(1/%d)·e^(%dx)+C = (%d/%d)e^(%dx)+C.", a, b, a, b, b, a, b, b),
	}
}

type improperIntegralGen struct{}

func (g *improperIntegralGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*4)
	type entry struct {
		q, a, e string
	}
	tableEasy := []entry{
		{"Determine se \\(\\int_{1}^{\\infty} \\frac{1}{x^{2}} \\, dx\\) converge ou diverge.", "converge (para 1)", "∫₁^∞ 1/x² dx = lim_{b→∞} [-1/x]₁ᵇ = lim_{b→∞} (-1/b+1) = 1. A integral converge para 1."},
		{"Determine se \\(\\int_{1}^{\\infty} \\frac{1}{x^{3}} \\, dx\\) converge ou diverge.", "converge (para 1/2)", "∫₁^∞ x⁻³dx = lim_{b→∞} [-1/(2x²)]₁ᵇ = 1/2. A integral converge para 1/2."},
		{"Determine se \\(\\int_{1}^{\\infty} \\frac{1}{x} \\, dx\\) converge ou diverge.", "diverges", "∫₁^∞ 1/x dx = lim_{b→∞} [ln x]₁ᵇ = ∞. A integral diverge (crescimento logarítmico)."},
		{"Qual é o menor inteiro p para o qual \\(\\int_{1}^{\\infty} dx/x^{p}\\) converge? (digite um número)", "2", "A p-integral converge se, e somente se, p>1 (os casos p=2 e p=3 acima convergem; p=1 diverge), então o menor inteiro é 2."},
	}
	tableHard := []entry{
		{"Determine se \\(\\int_{0}^{1} \\frac{1}{\\sqrt{x}} \\, dx\\) converge ou diverge.", "converge (para 2)", "∫₀¹ x^{-1/2}dx = lim_{a→0+} [2√x]ₐ¹ = 2. A integral converge para 2."},
		{"Determine se \\(\\int_{1}^{\\infty} \\frac{1}{\\sqrt{x}} \\, dx\\) converge ou diverge.", "diverges", "Aqui p=1/2 ≤ 1, então a p-integral diverge."},
	}
	// Three computed families, because six fixed rows were the whole supply
	// however the difficulty moved: a convergent p-integral, a divergent
	// integral at zero, and a fractional exponent that still converges.
	k := 2 + rand.Intn(6)
	toOne := "1"
	if k > 2 {
		toOne = fmt.Sprintf("1/%d", k-1)
	}
	tableEasy = append(tableEasy, entry{
		fmt.Sprintf("Determine se \\(\\int_{1}^{\\infty} \\frac{1}{x^{%d}} \\, dx\\) converge ou diverge.", k),
		fmt.Sprintf("converge (para %s)", toOne),
		fmt.Sprintf("A p-integral converge para p>1, e aqui p=%d, então o valor é 1/(%d) = %s.", k, k-1, toOne),
	})
	q := 2 + rand.Intn(3)
	tableEasy = append(tableEasy, entry{
		fmt.Sprintf("Determine se \\(\\int_{0}^{1} \\frac{1}{x^{%d}} \\, dx\\) converge ou diverge.", q),
		"diverges",
		fmt.Sprintf("Próximo de zero o integrando cresce como x^{-%d}, e um expoente de -%d ou mais negativo diverge ali.", q, q),
	})
	m := 2 + rand.Intn(3)
	mVal := fmt.Sprintf("%d", m)
	if m > 2 {
		mVal = fmt.Sprintf("%d/%d", m, m-1)
	}
	tableEasy = append(tableEasy, entry{
		fmt.Sprintf("Determine se \\(\\int_{0}^{1} \\frac{1}{x^{1/%d}} \\, dx\\) converge ou diverge.", m),
		fmt.Sprintf("converge (para %s)", mVal),
		fmt.Sprintf("O expoente -1/%d é maior que -1, então a integral converge para %s.", m, mVal),
	})

	pool := tableEasy
	if scale > 3 {
		pool = append(tableEasy, tableHard...)
	}
	e := pool[rand.Intn(len(pool))]
	return generator.Problem{Question: e.q, Answer: e.a, Explanation: e.e}
}

type numericalIntegralGen struct{}

func (g *numericalIntegralGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	switch rand.Intn(8) {
	case 0:
		return generator.Problem{
			Question:    "Qual método aproxima a integral usando retângulos? (digite trapézios, parábolas ou retângulos)",
			Answer:      "retângulos",
			Explanation: "As somas de Riemann particionam [a,b] em subintervalos e usam retângulos para aproximar a área.",
		}
	case 1:
		return generator.Problem{
			Question:    "Qual método aproxima a integral usando trapézios? (digite trapézios, parábolas ou retângulos)",
			Answer:      "trapézios",
			Explanation: "A regra do trapézio aproxima a integral com (Δx/2)(f(x₀)+2f(x₁)+...+2f(xₙ₋₁)+f(xₙ)).",
		}
	case 2:
		return generator.Problem{
			Question:    "Qual método aproxima a integral usando parábolas? (digite trapézios, parábolas ou retângulos)",
			Answer:      "parábolas",
			Explanation: "A regra de Simpson usa polinômios quadráticos e é mais precisa que a do trapézio para funções suaves.",
		}
	case 3:
		return generator.Problem{
			Question:    "Qual potência de h dá a ordem de precisão da regra do trapézio? (digite um número)",
			Answer:      "2",
			Explanation: "O erro da regra do trapézio é proporcional a h^2 vezes f'' em algum ponto, o que a torna precisa de segunda ordem: O(h^2).",
		}
	case 4:
		return generator.Problem{
			Question:    "Qual potência de h dá a ordem de precisão da regra de Simpson? (digite um número)",
			Answer:      "4",
			Explanation: "O erro da regra de Simpson é proporcional a h^4 vezes a quarta derivada, então é O(h^4) e supera a regra do trapézio em funções suaves.",
		}
	case 5:
		return generator.Problem{
			Question:    "Qual potência de h dá a ordem de precisão da regra do ponto médio? (digite um número)",
			Answer:      "2",
			Explanation: "O erro da regra do ponto médio é proporcional a h^2 vezes f'' em algum ponto, então é precisa de segunda ordem como a regra do trapézio.",
		}
	case 6:
		return generator.Problem{
			Question:    "Qual potência de h dá a ordem de precisão da soma de Riemann pelos extremos esquerdos? (digite um número)",
			Answer:      "1",
			Explanation: "O erro de uma soma de Riemann de um ponto é proporcional a h vezes f' em algum ponto, então é apenas precisa de primeira ordem: O(h).",
		}
	}
	// The step size for n equal subintervals of [a,b] is h = (b-a)/n.
	n := randRange(ctx.Difficulty, 2, 4+scale)
	a := randRange(ctx.Difficulty, 0, 3)
	b := a + n*randRange(ctx.Difficulty, 1, 3)
	h := decimal(float64(b-a)/float64(n), 4)
	return generator.Problem{
		Question: fmt.Sprintf("Em \\([%d,%d]\\) com \\(n=%d\\) subintervalos iguais, qual é o tamanho do passo \\(h\\)? (digite um número)", a, b, n),
		Answer:   h,
		Explanation: fmt.Sprintf("\\(h = (b-a)/n = (%d-%d)/%d = %s\\). Toda regra de quadratura neste painel usa esse tamanho de passo.",
			b, a, n, h),
	}
}

type riemannCriteriaGen struct{}

func (g *riemannCriteriaGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	claims := []conceptClaim{
		{question: "f(x)=x² é integrável à Riemann em [0,1]?", correct: "sim", reason: "x² é contínua em [0,1], e funções contínuas em intervalos fechados são integráveis à Riemann.", distractors: []string{"não"}},
		{question: "f(x)={0 para x racional, 1 para x irracional} é integrável à Riemann em [0,1]?", correct: "não", reason: "A soma superior = 1 e a soma inferior = 0 para qualquer partição, então a integral não existe (função de Dirichlet).", distractors: []string{"sim"}},
		{question: "f(x)=1/x é integrável à Riemann em [0,1]?", correct: "não", reason: "1/x é ilimitada perto de 0, então não é integrável à Riemann em [0,1] (embora a integral imprópria exista).", distractors: []string{"sim"}},
		{question: "Uma função com finitas descontinuidades é integrável à Riemann?", correct: "sim", reason: "Uma função limitada com finitas descontinuidades em [a,b] é integrável à Riemann.", distractors: []string{"não"}},
	}
	return conceptPickMC(append(claims, computedConceptClaims("calc.integral.riemann_criteria")...))
}

type trigIntegralsGen struct{}

func (g *trigIntegralsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type entry struct {
		q, a, e string
	}
	table := []entry{
		{"Calcule \\(\\int \\sin(x) \\, dx\\).", "-cos(x)+C", "\\(\\int \\sin(x) \\, dx = -\\cos(x)+C\\)."},
		{"Calcule \\(\\int \\cos(x) \\, dx\\).", "sin(x)+C", "\\(\\int \\cos(x) \\, dx = \\sin(x)+C\\)."},
		{"Calcule \\(\\int \\sec^{2}(x) \\, dx\\).", "tan(x)+C", "\\(\\int \\sec^{2}(x) \\, dx = \\tan(x)+C\\)."},
		{"Calcule \\(\\int \\csc^{2}(x) \\, dx\\).", "-cot(x)+C", "\\(\\int \\csc^{2}(x) \\, dx = -\\cot(x)+C\\)."},
		{"Calcule \\(\\int \\sec(x)\\tan(x) \\, dx\\).", "sec(x)+C", "\\(\\int \\sec(x)\\tan(x) \\, dx = \\sec(x)+C\\)."},
		{"Calcule \\(\\int \\csc(x)\\cot(x) \\, dx\\).", "-csc(x)+C", "\\(\\int \\csc(x)\\cot(x) \\, dx = -\\csc(x)+C\\)."},
		{"Calcule \\(\\int \\tan(x) \\, dx\\).", "ln|sec(x)|+C", "\\(\\int \\tan(x) \\, dx = \\ln|\\sec(x)|+C\\)."},
	}
	e := table[rand.Intn(len(table))]
	return generator.Problem{Question: e.q, Answer: e.a, Explanation: e.e}
}

type weierstrassSubGen struct{}

func (g *weierstrassSubGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch rand.Intn(6) {
	case 0:
		return generator.Problem{
			Question:    "Qual é a substituição de Weierstrass? (insira como t = ...)",
			Answer:      "t = tan(x/2)",
			Explanation: "Seja \\(t=\\tan(x/2)\\). Então \\(\\sin(x)=2t/(1+t^{2})\\), \\(\\cos(x)=(1-t^{2})/(1+t^{2})\\), \\(dx=2/(1+t^{2})dt\\).",
		}
	case 1:
		return generator.Problem{
			Question:    "Qual é \\(\\sin(x)\\) em termos de \\(t=\\tan(x/2)\\)?",
			Answer:      "2t/(1+t^2)",
			Explanation: "\\(\\sin(x) = 2t/(1+t^{2})\\) onde \\(t=\\tan(x/2)\\).",
		}
	case 2:
		return generator.Problem{
			Question:    "Qual é \\(\\cos(x)\\) em termos de \\(t=\\tan(x/2)\\)?",
			Answer:      "(1-t^2)/(1+t^2)",
			Explanation: "\\(\\cos(x) = (1-t^{2})/(1+t^{2})\\) onde \\(t=\\tan(x/2)\\).",
		}
	case 3:
		return generator.Problem{
			Question:    "Qual é \\(dx\\) em termos de \\(t=\\tan(x/2)\\)?",
			Answer:      "2/(1+t^2) dt",
			Explanation: "\\(dx = 2/(1+t^{2}) dt\\) onde \\(t=\\tan(x/2)\\).",
		}
	case 4:
		return generator.Problem{
			Question:    "Qual é \\(\\tan(x)\\) em termos de \\(t=\\tan(x/2)\\)?",
			Answer:      "2t/(1-t^2)",
			Explanation: "\\(\\tan(x) = \\sin(x)/\\cos(x) = \\frac{2t}{1-t^{2}}\\) onde \\(t=\\tan(x/2)\\), válido onde \\(t \\ne \\pm 1\\).",
		}
	}
	// A concrete value keeps the substitution honest: the learner cannot answer by
	// pattern-matching the general identity.
	t := randRange(ctx.Difficulty, 1, 4)
	sinValue := decimal(2*float64(t)/float64(1+t*t), 4)
	cosValue := decimal(float64(1-t*t)/float64(1+t*t), 4)
	if rand.Intn(2) == 0 {
		return generator.Problem{
			Question:    fmt.Sprintf("Se \\(t=\\tan(x/2)=%d\\), qual é \\(\\sin(x)\\)? (insira um decimal)", t),
			Answer:      sinValue,
			Explanation: fmt.Sprintf("\\(\\sin(x) = 2t/(1+t^{2}) = %d/(1+%d) = %s\\).", 2*t, t*t, sinValue),
		}
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Se \\(t=\\tan(x/2)=%d\\), qual é \\(\\cos(x)\\)? (insira um decimal)", t),
		Answer:      cosValue,
		Explanation: fmt.Sprintf("\\(\\cos(x) = (1-t^{2})/(1+t^{2}) = (1-%d)/(1+%d) = %s\\).", t*t, t*t, cosValue),
	}
}

// --- Limit generators ---

type discontinuityGen struct{}

// discontinuityProblem turns the classification into a multiple-choice
// question. The answer is a single word, and a free-text field accepted
// typos and near-misses that had nothing to do with the mathematics
// (report 254: "removablediscounty").
func discontinuityProblem(question, correct, explanation string) generator.Problem {
	kinds := []string{"removable", "jump", "infinite", "essential"}
	distractors := make([]string, 0, len(kinds)-1)
	for _, kind := range kinds {
		if kind != correct {
			distractors = append(distractors, kind)
		}
	}
	p := generator.MultipleChoice(question, correct, distractors...)
	p.Explanation = explanation
	return p
}

func (g *discontinuityGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// The four kinds are fixed mathematics; the function, the coefficient and the
	// singular point are drawn, so the answer word is derived from the shape that
	// was actually built rather than selected from a list of answers.
	a := randRange(ctx.Difficulty, 1, 5)
	if rand.Intn(2) == 0 {
		a = -a
	}
	k := randRange(ctx.Difficulty, 1, 3)
	b := randRange(ctx.Difficulty, 1, 4)
	switch rand.Intn(4) {
	case 0:
		f := fmt.Sprintf("\\frac{%d}{x-%d}", k, a)
		if rand.Intn(2) == 0 {
			f = fmt.Sprintf("\\frac{%d}{(x-%d)^{2}}", k, a)
		}
		return discontinuityProblem(
			fmt.Sprintf("Que tipo de descontinuidade \\(f(x)=%s\\) tem em \\(x=%d\\)?", f, a),
			"infinite",
			fmt.Sprintf("Quando \\(x \\to %d\\), o denominador tende a zero enquanto o numerador permanece em %d, então \\(f\\) cresce sem limite. A reta \\(x=%d\\) é uma assíntota vertical, o que torna a descontinuidade infinita.", a, k, a),
		)
	case 1:
		f := fmt.Sprintf("\\frac{|x-%d|}{x-%d}", a, a)
		if rand.Intn(2) == 0 {
			f = fmt.Sprintf("\\frac{x-%d}{|x-%d|}", a, a)
		}
		return discontinuityProblem(
			fmt.Sprintf("Que tipo de descontinuidade \\(f(x)=%s\\) tem em \\(x=%d\\)?", f, a),
			"jump",
			fmt.Sprintf("Os limites laterais são diferentes: pela esquerda a razão tende a -1 e pela direita a 1. Ambos são finitos mas desiguais, então a descontinuidade em \\(x=%d\\) é de salto.", a),
		)
	case 2:
		f := fmt.Sprintf("\\frac{x^{2}-%d}{x-%d}", a*a, a)
		if rand.Intn(2) == 0 {
			f = fmt.Sprintf("\\frac{(x-%d)(x+%d)}{x-%d}", a, b, a)
		}
		return discontinuityProblem(
			fmt.Sprintf("Que tipo de descontinuidade \\(f(x)=%s\\) tem em \\(x=%d\\)?", f, a),
			"removable",
			fmt.Sprintf("O numerador compartilha o fator \\(x-%d\\) com o denominador, então o quociente se simplifica para um polinômio para \\(x \\neq %d\\). O limite existe e é igual ao valor que essa simplificação fornece, então o único ponto faltante é removível.", a, a),
		)
	default:
		f := fmt.Sprintf("\\sin\\left(\\frac{%d}{x-%d}\\right)", k, a)
		if rand.Intn(2) == 0 {
			f = fmt.Sprintf("\\cos\\left(\\frac{%d}{x-%d}\\right)", k, a)
		}
		return discontinuityProblem(
			fmt.Sprintf("Que tipo de descontinuidade \\(f(x)=%s\\) tem em \\(x=%d\\)?", f, a),
			"essential",
			fmt.Sprintf("Quando \\(x \\to %d\\), o argumento cresce sem limite, então a função oscila por todo o seu contradomínio infinitas vezes. Nenhum limite existe e o valor nunca se estabiliza, o que torna a descontinuidade essencial.", a),
		)
	}
}

type indeterminateGen struct{}

func (g *indeterminateGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type entry struct {
		q, a, e string
	}
	table := []entry{
		{"\\(0/0\\) é uma forma indeterminada?", "sim", "\\(0/0\\) é indeterminada, o limite pode ser qualquer número real dependendo das funções."},
		{"\\(\\infty/\\infty\\) é uma forma indeterminada?", "sim", "\\(\\infty/\\infty\\) é indeterminada, a razão de funções que ambas tendem ao infinito pode convergir para qualquer coisa."},
		{"\\(0 \\cdot \\infty\\) é uma forma indeterminada?", "sim", "\\(0 \\cdot \\infty\\) é indeterminada, pode ser reescrita como \\(0/0\\) ou \\(\\infty/\\infty\\)."},
		{"\\(\\infty - \\infty\\) é uma forma indeterminada?", "sim", "\\(\\infty - \\infty\\) é indeterminada, a diferença de duas quantidades que tendem ao infinito pode ser qualquer coisa."},
		{"\\(0^{\\infty}\\) é uma forma indeterminada?", "não", "\\(0^{\\infty} = 0\\). Se a base tende a 0 e o expoente tende a \\(\\infty\\), o resultado é 0 (não é indeterminado)."},
		{"\\(1^{\\infty}\\) é uma forma indeterminada?", "sim", "\\(1^{\\infty}\\) é indeterminada, frequentemente surge com limites exponenciais e pode tender a \\(e\\), 1 ou outros valores."},
	}
	e := table[rand.Intn(len(table))]
	return generator.Problem{Question: e.q, Answer: e.a, Explanation: e.e}
}

type bigOGen struct{}

func (g *bigOGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type entry struct {
		q, a, e string
	}
	table := []entry{
		{"O que significa f(x)=O(g(x)) quando x→∞? (sim/não: |f| limitado por M|g| para x grande)", "sim", "f=O(g) significa que existem M>0 e x₀ tais que |f(x)|≤M·|g(x)| para todo x>x₀."},
		{"x²=O(x³) quando x→∞?", "sim", "x² ≤ 1·x³ para x≥1, então x²=O(x³)."},
		{"x³=O(x²) quando x→∞?", "não", "x³/x² = x → ∞, então nenhuma constante M pode limitar x³ por x² para todo x grande."},
		{"sin(x)=O(1) quando x→∞?", "sim", "|sin(x)| ≤ 1, então sin(x)=O(1). De fato, qualquer função limitada é O(1)."},
		{"Para que serve principalmente a notação big-O?", "descrever taxas de crescimento assintótico", "A notação big-O descreve o comportamento limite de funções, qual função domina quando o argumento cresce."},
	}
	e := table[rand.Intn(len(table))]
	return generator.Problem{Question: e.q, Answer: e.a, Explanation: e.e}
}

type littleOGen struct{}

func (g *littleOGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	claims := []conceptClaim{
		{question: "É verdade que f(x)=o(g(x)) quando x→∞ significa que f(x)/g(x) tende a 0?", correct: "sim", reason: "f=o(g) significa que f(x)/g(x) → 0 quando x → ∞ (f cresce estritamente mais devagar que g).", distractors: []string{"não"}},
		{question: "x²=o(x³) quando x→∞?", correct: "sim", reason: "x²/x³ = 1/x → 0, então x²=o(x³).", distractors: []string{"não"}},
		{question: "x³=o(x³) quando x→∞?", correct: "não", reason: "x³/x³ = 1 → 1, não 0, então x³≠o(x³). No entanto, x³=O(x³).", distractors: []string{"sim"}},
		{question: "Qual é a diferença entre O e o? (sim/não: o exige razão → 0, O permite qualquer razão limitada)", correct: "sim", reason: "f=O(g) significa |f|≤M·|g| para x grande. f=o(g) significa f/g → 0, que é uma exigência mais estrita: o exige razão → 0; O permite qualquer razão limitada.", distractors: []string{"não"}},
	}
	return conceptPickMC(append(claims, computedConceptClaims("calc.limit.little_o")...))
}

type uniformContinuityGen struct{}

func (g *uniformContinuityGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type entry struct {
		q, a, e string
	}
	table := []entry{
		{"O que é continuidade uniforme? (sim/não: delta depende apenas de epsilon)", "sim", "Uma função é uniformemente contínua se, para qualquer ε>0, existe δ>0 (dependendo apenas de ε, não do ponto) tal que |x-y|<δ implica |f(x)-f(y)|<ε para TODOS os x,y."},
		{"f(x)=x² é uniformemente contínua em ℝ?", "não", "x² não é uniformemente contínua em ℝ porque o coeficiente angular cresce ilimitadamente. No entanto, ela É uniformemente contínua em intervalos limitados."},
		{"f(x)=x é uniformemente contínua em ℝ?", "sim", "|x-y|<δ implica |f(x)-f(y)|=|x-y|<δ. Basta tomar δ=ε. f(x)=x é uniformemente contínua em ℝ."},
		{"f(x)=√x é uniformemente contínua em [0,∞)?", "sim", "√x é contínua em [0,∞) e funções contínuas em intervalos fechados e limitados são uniformemente contínuas. A extensão para [0,∞) funciona devido ao coeficiente angular decrescente."},
		{"Qual teorema garante a continuidade uniforme em [a,b]?", "teorema de Heine-Cantor", "O teorema de Heine-Cantor afirma que uma função contínua em um intervalo fechado e limitado [a,b] é uniformemente contínua."},
	}
	e := table[rand.Intn(len(table))]
	return generator.Problem{Question: e.q, Answer: e.a, Explanation: e.e}
}

type weierstrassLimitGen struct{}

func (g *weierstrassLimitGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	claims := []conceptClaim{
		{question: "O que afirma o teorema do valor extremo (Weierstrass)? (sim/não: f contínua em [a,b] atinge máximo e mínimo)", correct: "sim", reason: "Se f é contínua em [a,b], então existem c,d∈[a,b] tais que f(c)≤f(x)≤f(d) para todo x∈[a,b]: uma função contínua em [a,b] atinge seu máximo e seu mínimo.", distractors: []string{"não"}},
		{question: "O teorema do valor extremo se aplica a f(x)=1/x em (0,1]?", correct: "não", reason: "O intervalo deve ser fechado. (0,1] não é fechado e, de fato, 1/x → ∞ quando x→0+.", distractors: []string{"sim"}},
		{question: "O teorema do valor extremo se aplica a f(x)=x em [0,1]?", correct: "sim", reason: "f(x)=x é contínua no intervalo fechado e limitado [0,1], então atinge máximo=1 em x=1 e mínimo=0 em x=0.", distractors: []string{"não"}},
		{question: "O teorema do valor extremo se aplica a f(x)={x para x<1, 2 para x=1} em [0,1]?", correct: "não", reason: "f não é contínua em [0,1] (salto em x=1), então o TVE não se aplica.", distractors: []string{"sim"}},
	}
	return conceptPickMC(append(claims, computedConceptClaims("calc.limit.weierstrass")...))
}

// --- Sequence generators ---

type seqConceptGen struct{}

func reducedFraction(numerator, denominator int) string {
	a, b := numerator, denominator
	for b != 0 {
		a, b = b, a%b
	}
	if a < 0 {
		a = -a
	}
	if a == 0 {
		return "0"
	}
	return fmt.Sprintf("%d/%d", numerator/a, denominator/a)
}

func (g *seqConceptGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*4)
	switch rand.Intn(3) {
	case 0:
		// a_n = n/(n+k): every term is a fresh fraction.
		k := randRange(ctx.Difficulty, 1, 2+scale)
		terms := make([]string, 3)
		for i := 1; i <= 3; i++ {
			terms[i-1] = reducedFraction(i, i+k)
		}
		answer := strings.Join(terms, ", ")
		return generator.Problem{
			Question:    fmt.Sprintf("Para \\(a_{n} = n/(n+%d)\\), escreva os 3 primeiros termos começando em \\(n=1\\). (separe com vírgulas)", k),
			Answer:      answer,
			Explanation: fmt.Sprintf("Substituindo \\(n=1,2,3\\), obtemos \\(%s\\). Os termos aumentam em direção a 1 quando \\(n\\to\\infty\\).", answer),
		}
	case 1:
		// An arithmetic sequence: a_n = a_1 + (n-1)d.
		a := randRange(ctx.Difficulty, 1, 9)
		d := randRange(ctx.Difficulty, 1, 5)
		terms := make([]string, 4)
		for i := 0; i < 4; i++ {
			terms[i] = strconv.Itoa(a + i*d)
		}
		answer := strings.Join(terms, ", ")
		return generator.Problem{
			Question:    fmt.Sprintf("Para a progressão aritmética com \\(a_{1}=%d\\) e razão \\(d=%d\\), escreva os 4 primeiros termos. (separe com vírgulas)", a, d),
			Answer:      answer,
			Explanation: fmt.Sprintf("Cada termo soma \\(d=%d\\): \\(%s\\).", d, answer),
		}
	}
	// A geometric sequence: a_n = a r^(n-1).
	a := randRange(ctx.Difficulty, 1, 4)
	r := randRange(ctx.Difficulty, 2, 3)
	terms := make([]string, 3)
	v := a
	for i := 0; i < 3; i++ {
		terms[i] = strconv.Itoa(v)
		v *= r
	}
	answer := strings.Join(terms, ", ")
	return generator.Problem{
		Question:    fmt.Sprintf("Para a progressão geométrica com \\(a_{1}=%d\\) e razão \\(r=%d\\), escreva os 3 primeiros termos. (separe com vírgulas)", a, r),
		Answer:      answer,
		Explanation: fmt.Sprintf("Multiplique por \\(r=%d\\) a cada vez: \\(%s\\).", r, answer),
	}
}

type seqConvergenceGen struct{}

func (g *seqConvergenceGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// The answers used to be prose ("no (diverges to \\(\\infty\\))") on a concept
	// graded as a tuple, so a learner who answered "False" was compared against
	// text and marked wrong, and nobody could type the parenthetical anyway
	// (report 178). The question is now answerable by tapping yes or no, and the
	// limit it converges to lives in the explanation where it belongs.
	type entry struct {
		q      string
		answer string
		reason string
	}
	table := []entry{
		{"\\(a_{n} = 1/n\\) converge?", "sim", "Quando \\(n\\to\\infty\\), \\(1/n \\to 0\\), então a sequência converge para 0."},
		{"\\(a_{n} = n/(n+1)\\) converge?", "sim", "\\(n/(n+1) = 1/(1+1/n) \\to 1/(1+0) = 1\\), então converge para 1."},
		{"\\(a_{n} = (-1)^{n}\\) converge?", "não", "\\((-1)^{n}\\) oscila entre -1 e 1 sem se aproximar de um único limite."},
		{"\\(a_{n} = n^{2}\\) converge?", "não", "\\(n^{2} \\to \\infty\\) quando \\(n\\to\\infty\\), então a sequência diverge."},
		{"A sequência \\(a_{n} = 2^{n}/n!\\) converge?", "sim", "O fatorial cresce mais rápido que a exponencial, então \\(2^{n}/n! \\to 0\\)."},
	}
	e := table[rand.Intn(len(table))]
	p := generator.MultipleChoice(e.q, e.answer, "sim", "não")
	p.Explanation = e.reason
	return p
}

type cauchySeqGen struct{}

func (g *cauchySeqGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	claims := []conceptClaim{
		{question: "Em uma sequência de Cauchy, os termos ficam arbitrariamente próximos conforme n aumenta? (sim/não)", correct: "sim", reason: "Uma sequência é de Cauchy quando, para qualquer ε>0, existe N tal que |aₘ-aₙ|<ε para todos m,n>N; os termos ficam arbitrariamente próximos conforme n aumenta.", distractors: []string{"não"}},
		{question: "Em ℝ, todas as sequências de Cauchy convergem?", correct: "sim", reason: "ℝ é completo, toda sequência de Cauchy em ℝ converge para um número real.", distractors: []string{"não"}},
		{question: "Em ℚ, todas as sequências de Cauchy convergem?", correct: "não", reason: "ℚ não é completo. Por exemplo, uma sequência de racionais que converge para √2 é de Cauchy em ℚ, mas não converge em ℚ.", distractors: []string{"sim"}},
		{question: "Toda sequência convergente é de Cauchy?", correct: "sim", reason: "Toda sequência convergente é de Cauchy. Em ℝ, a recíproca também vale: de Cauchy ⟺ convergente.", distractors: []string{"não"}},
	}
	return conceptPickMC(append(claims, computedConceptClaims("calc.seq.cauchy")...))
}

type monotoneSeqGen struct{}

func (g *monotoneSeqGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type entry struct {
		q, a, e string
	}
	table := []entry{
		{"Monótona crescente significa que cada termo é pelo menos igual ao anterior? (sim/não)", "sim", "Cada termo satisfaz a(n+1) >= a(n). Por exemplo, 1, 2, 3, 4, ..."},
		{"Uma sequência monótona limitada converge? (sim/não)", "sim", "Teorema da convergência monótona: se uma sequência é monótona (crescente ou decrescente) e limitada, então ela converge; uma sequência monótona limitada converge."},
		{"A sequência a(n) = 1-1/n converge? (sim/não)", "sim", "a(n) cresce: 1-1/(n+1) > 1-1/n. Ela é limitada superiormente por 1. Pelo teorema da convergência monótona, ela converge para 1; é limitada e crescente."},
		{"A sequência a(n) = n converge? (sim/não)", "não", "a(n) é crescente, mas não é limitada superiormente (ilimitada), então diverge."},
		{"Se uma sequência não é monótona, ela ainda pode convergir?", "sim", "Por exemplo, aₙ = (-1)ⁿ/n não é monótona, mas converge para 0."},
	}
	e := table[rand.Intn(len(table))]
	return generator.Problem{Question: e.q, Answer: e.a, Explanation: e.e}
}

type functionSequencesGen struct{}

func (g *functionSequencesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type entry struct {
		q, a, e string
	}
	table := []entry{
		{"Uma sequência de funções é aquela em que cada termo é uma função? (sim/não)", "sim", "Uma sequência de funções {fₙ} tem cada fₙ: D → ℝ definida em um domínio comum D; uma sequência em que cada termo é uma função."},
		{"Convergência pontual significa que f_n(x) converge para cada x fixado? (sim/não)", "sim", "fₙ → f pontualmente se, para cada x em D, a sequência numérica fₙ(x) → f(x); a soma f_n(x) converge para cada x fixado."},
		{"A convergência uniforme implica convergência pontual? (sim/não)", "sim", "Uniforme significa sup|fₙ(x)-f(x)| → 0; a convergência uniforme implica convergência pontual, mas a recíproca é falsa. Por exemplo, fₙ(x)=xⁿ em [0,1] converge pontualmente, mas não uniformemente."},
		{"A convergência pontual implica convergência uniforme? (sim/não)", "não", "fₙ(x)=xⁿ em [0,1] converge pontualmente, mas não uniformemente: a norma do supremo permanece 1."},
	}
	e := table[rand.Intn(len(table))]
	if rand.Intn(3) == 0 {
		return generator.Problem{
			Question:    "f_n(x)=x^n em [0,1] converge pontualmente, mas não uniformemente. Qual é lim f_n(1)? (digite um número)",
			Answer:      "1",
			Explanation: "Em x=1, x^n=1 para todo n, então o limite pontual ali é 1 (nos demais pontos, 0).",
		}
	}
	return generator.Problem{Question: e.q, Answer: e.a, Explanation: e.e}
}

// --- Series generators ---

type seriesConceptGen struct{}

type harmonicSeriesGen struct{}

type positiveTermsGen struct{}

func (g *positiveTermsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	p := randRange(ctx.Difficulty, 2, 5)
	c := randRange(ctx.Difficulty, 1, 9)
	// Classification answers are multiple choice: this concept is graded
	// symbolic, and "yes" cannot be typed into a maths field. Two of the four
	// shapes answer "no", because an easy pool where every answer is "yes"
	// lets a learner score without reading the question.
	switch rand.Intn(4) {
	case 0:
		q := fmt.Sprintf("Todo termo de \\(\\sum_{n=1}^{\\infty}\\frac{1}{n^{%d}+%d}\\) satisfaz \\(a_n\\ge 0\\)?", p, c)
		r := generator.MultipleChoice(q, "sim", "não")
		r.Explanation = "Para todo \\(n\\ge 1\\), o denominador é positivo, então cada termo é positivo. É essa positividade que torna os testes de comparação utilizáveis."
		return r
	case 1:
		q := fmt.Sprintf("Todo termo de \\(\\sum_{n=1}^{\\infty}\\frac{(-1)^{n}}{n+%d}\\) satisfaz \\(a_n\\ge 0\\)?", c)
		r := generator.MultipleChoice(q, "não", "sim")
		r.Explanation = "Os sinais se alternam: \\(n\\) ímpar dá um termo negativo, \\(n\\) par um positivo. Os testes de comparação exigem termos não negativos, então esta série deve ser tratada como uma série alternada."
		return r
	case 2:
		q := "Se \\(0\\le a_n\\le b_n\\) e \\(\\sum b_n\\) converge, \\(\\sum a_n\\) deve convergir?"
		r := generator.MultipleChoice(q, "sim", "não")
		r.Explanation = "Comparação direta: as somas parciais de \\(\\sum a_n\\) aumentam e são limitadas superiormente pelas somas parciais da série convergente \\(\\sum b_n\\), logo convergem."
		return r
	}
	q := "Se \\(0\\le a_n\\le b_n\\) e \\(\\sum b_n\\) diverge, \\(\\sum a_n\\) deve divergir?"
	r := generator.MultipleChoice(q, "não", "sim")
	r.Explanation = "Não. Uma série menor pode convergir enquanto a maior diverge, por exemplo \\(a_n=1/n^{2}\\) sob \\(b_n=1/n\\). A comparação só transfere convergência para baixo e divergência para cima."
	return r
}

type alternatingSeriesGen struct{}

type integralTestGen struct{}

type rootTestEntry struct {
	q, a, e string
}

// rootTestTable is package-level so the completeness test can assert the entry
// count and question uniqueness directly. A sampled test cannot tell an added
// duplicate entry from the eight intended items.
var rootTestTable = []rootTestEntry{
	{"O teste da raiz usa a raiz n-ésima de \\(|a_n|\\)? (sim/não)", "sim", "O teste da raiz avalia limsup |a(n)|^(1/n); se L < 1, a soma a(n) converge absolutamente. Se L > 1, diverge. Inconclusivo se L=1."},
	{"\\(\\sum (n/(n+1))^{n^2}\\) converge? (sim/não)", "sim", "|a(n)|^(1/n) = (n/(n+1))^n = 1/(1+1/n)^n → 1/e < 1. A série converge pelo teste da raiz."},
	{"\\(\\sum 1/2^n\\) converge? (sim/não)", "sim", "|a(n)|^(1/n) = 1/2 < 1. A série soma 1/2^n converge pelo teste da raiz (é uma série geométrica)."},
	{"O teste da raiz é útil quando \\(a_n\\) envolve potências n-ésimas? (sim/não)", "sim", "O teste da raiz é especialmente útil quando a(n) contém expressões como (algo)^n ou potências n-ésimas."},
	{"Para \\(a_n = (2n/(3n+1))^n\\), qual é o limite do teste da raiz \\(L = \\lim |a_n|^{1/n}\\)? (insira uma fração exata)", "2/3", "|a(n)|^(1/n) = 2n/(3n+1) → 2/3 < 1, então a série converge absolutamente pelo teste da raiz."},
	{"Para \\(a_n = ((3n+1)/n)^n\\), qual é o limite do teste da raiz \\(L = \\lim |a_n|^{1/n}\\)? (insira um número)", "3", "|a(n)|^(1/n) = (3n+1)/n → 3 > 1, então a série diverge pelo teste da raiz."},
	{"Para \\(a_n = ((n+1)/n)^n\\), qual é o limite do teste da raiz \\(L = \\lim |a_n|^{1/n}\\)? (insira um número)", "1", "|a(n)|^(1/n) = (n+1)/n → 1, então o teste da raiz é inconclusivo. A série ainda diverge: a(n) → e ≠ 0, então o teste do termo geral se aplica."},
	{"Uma série tem limite do teste da raiz \\(L = 1\\). O teste da raiz decide a convergência? (sim/não)", "não", "Quando L = 1 o teste da raiz não dá conclusão, então outro teste é necessário."},
}

type rootTestGen struct{}

func (g *rootTestGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	e := rootTestTable[rand.Intn(len(rootTestTable))]
	return generator.Problem{Question: e.q, Answer: e.a, Explanation: e.e}
}

type powerSeriesGen struct{}

func (g *powerSeriesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type entry struct {
		q, a, e string
	}
	table := []entry{
		{"Qual é o coeficiente de x^2 na série de Maclaurin para cos? (insira uma fração)", "-1/2", "Forma geral soma c(n)(x-a)^n; cos(x) = 1 - x^2/2! + x^4/4! - ...; o coeficiente de x^2 é -1/2."},
		{"Uma série de potências converge para |x-a|<R? (sim/não)", "sim", "Raio R: a série converge para |x-a|<R, diverge para |x-a|>R; converge absolutamente no interior."},
		{"1/(1-x) = soma x^n para |x|<1? (sim/não)", "sim", "1/(1-x) = 1 + x + x^2 + x^3 + ... = soma x^n, que converge para |x|<1."},
		{"Qual é o coeficiente de x^2 na série de Maclaurin para e^x? (insira uma fração)", "1/2", "e^x = 1 + x + x^2/2! + x^3/3! + ... = soma x^n/n!, que converge para todo x real; o coeficiente de x^2 é 1/2."},
		{"Qual é o coeficiente de x^3 na série de Maclaurin para sin? (insira uma fração)", "-1/6", "sin(x) = x - x^3/3! + x^5/5! - ..., convergindo para todo x real; o coeficiente de x^3 é -1/6."},
	}
	e := table[rand.Intn(len(table))]
	return generator.Problem{Question: e.q, Answer: e.a, Explanation: e.e}
}

type taylorSeriesGen struct{}

func (g *taylorSeriesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type entry struct {
		q, a, e string
	}
	table := []entry{
		{"Uma série de Taylor é construída a partir de derivadas em a? (sim/não)", "sim", "Taylor: f(x) = soma f^(n)(a)(x-a)^n/n!; centrada em a com raio R."},
		{"Qual é o coeficiente de x^2 na série de Maclaurin para e^x? (insira uma fração)", "1/2", "e^x = soma x^n/n! com raio R=infinito; o coeficiente de x^2 é 1/2."},
		{"Qual é o coeficiente de x^3 na série de Maclaurin para sin? (insira uma fração)", "-1/6", "sin(x) = x - x^3/3! + x^5/5! - ... com R=infinito; o coeficiente de x^3 é -1/6."},
		{"Qual é o coeficiente de x^2 na série de Maclaurin para cos? (insira uma fração)", "-1/2", "cos(x) = 1 - x^2/2! + x^4/4! - ... com R=infinito; o coeficiente de x^2 é -1/2."},
		{"ln(1+x) = x - x^2/2 + x^3/3 - ... para |x|<1? (sim/não)", "sim", "ln(1+x) = x - x^2/2 + x^3/3 - x^4/4 + ... com R=1."},
	}
	e := table[rand.Intn(len(table))]
	return generator.Problem{Question: e.q, Answer: e.a, Explanation: e.e}
}

type cauchyCriterionSeriesGen struct{}

func (g *cauchyCriterionSeriesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type entry struct {
		q, a, e string
	}
	table := []entry{
		{"Séries convergentes têm somas parciais formando uma sequência de Cauchy? (sim/não)", "sim", "A soma a(n) converge se, e somente se, para todo e>0, existe N tal que |soma_{k=m}^n a(k)|<e para todos n>=m>N; as somas parciais formam uma sequência de Cauchy."},
		{"Se a soma a_n converge, a_n deve tender a 0? (sim/não)", "sim", "Se a soma a(n) converge, então pelo critério de Cauchy com n=m, |a(m)|<e para m>N, logo a(n) → 0."},
		{"A condensação diz que a soma f(n) e a soma 2^n f(2^n) têm o mesmo destino? (sim/não)", "sim", "Condensação de Cauchy: para f positiva decrescente, a série condensada soma 2^n f(2^n) tem a mesma convergência que a soma f(n); a soma f(n) converge se, e somente se, a soma 2^n f(2^n) converge."},
		{"a_n → 0 garante que a soma a_n converge? (sim/não)", "não", "Série harmônica: os termos tendem a 0, mas a soma diverge. É condição necessária, não suficiente."},
	}
	e := table[rand.Intn(len(table))]
	if rand.Intn(3) == 0 {
		return generator.Problem{
			Question:    "A condensação de Cauchy substitui a soma f(n) pela soma 2^n f(2^n). Qual é o multiplicador? (digite como 2^n)",
			Answer:      "2^n",
			Explanation: "Termo condensado: 2^n f(2^n).",
		}
	}
	return generator.Problem{Question: e.q, Answer: e.a, Explanation: e.e}
}

type fourierSeriesGen struct{}

func (g *fourierSeriesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type entry struct {
		q, a, e string
	}
	table := []entry{
		{"Uma série de Fourier usa senos e cossenos? (sim/não)", "sim", "Uma série de Fourier soma (a(n)cos(nx) + b(n)sin(nx)) representa uma função periódica como uma soma de senos e cossenos."},
		{"a_0 está relacionado ao valor médio? (sim/não)", "sim", "a(0) = (1/pi) int f(x) dx em um período, dando o dobro do valor médio; o valor médio em um período."},
		{"a_n envolve cos(nx)? (sim/não)", "sim", "Coeficiente de Fourier a(n) = (1/pi) int f(x)cos(nx) dx para n>=0."},
		{"b_n envolve sin(nx)? (sim/não)", "sim", "Coeficiente de Fourier b(n) = (1/pi) int f(x)sin(nx) dx para n>=1."},
		{"Quais termos permanecem para uma função ímpar? (digite seno)", "sine", "Funções ímpares têm série de Fourier apenas com termos em seno: todos a(n)=0."},
	}
	e := table[rand.Intn(len(table))]
	return generator.Problem{Question: e.q, Answer: e.a, Explanation: e.e}
}

type functionSeriesGen struct{}

func (g *functionSeriesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	claims := []conceptClaim{
		{question: "Uma série de funções é aquela em que cada termo é uma função? (sim/não)", correct: "sim", reason: "Uma série de funções soma f(n)(x) é a soma de uma sequência de funções; soma f_n(x) em que cada termo é uma função.", distractors: []string{"não"}},
		{question: "Convergência pontual significa convergência para cada x fixado? (sim/não)", correct: "sim", reason: "A série converge pontualmente se, para cada x do domínio, a série numérica converge; soma f_n(x) converge para cada x fixado.", distractors: []string{"não"}},
		{question: "Convergência uniforme significa que as somas parciais convergem uniformemente? (sim/não)", correct: "sim", reason: "A série converge uniformemente se a sequência de somas parciais converge uniformemente; as somas parciais convergem uniformemente.", distractors: []string{"não"}},
		{question: "Qual convergência o teste M de Weierstrass fornece? (digite uniforme)", correct: "uniform", reason: "Teste M de Weierstrass para testar convergência uniforme: se |f(n)(x)| ≤ M(n) e a soma M(n) converge, então a soma f(n)(x) converge uniforme e absolutamente.", distractors: []string{"pointwise", "absolutely", "quase em toda parte"}},
	}
	return conceptPickMC(append(claims, computedConceptClaims("calc.series.function_series")...))
}

type derivTrigOtherGen struct{}

func (g *derivTrigOtherGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type entry struct {
		q, a, e string
	}
	a := randRange(ctx.Difficulty, 1, 9)
	inner := argX(a)
	switch rand.Intn(4) {
	case 0:
		return generator.Problem{
			Question:    fmt.Sprintf("Encontre \\(f'(x)\\) se \\(f(x)=\\tan(%s)\\).", inner),
			Answer:      coefTerm(a, fmt.Sprintf("sec(%s)^2", inner)),
			Explanation: fmt.Sprintf("\\(\\frac{d}{dx}\\tan(%s)=\\sec^{2}(%s)\\cdot %d\\).", inner, inner, a),
		}
	case 1:
		return generator.Problem{
			Question:    fmt.Sprintf("Encontre \\(f'(x)\\) se \\(f(x)=\\sec(%s)\\).", inner),
			Answer:      coefTerm(a, fmt.Sprintf("sec(%s)tan(%s)", inner, inner)),
			Explanation: fmt.Sprintf("\\(\\frac{d}{dx}\\sec(%s)=\\sec(%s)\\tan(%s)\\cdot %d\\).", inner, inner, inner, a),
		}
	case 2:
		return generator.Problem{
			Question:    fmt.Sprintf("Encontre \\(f'(x)\\) se \\(f(x)=\\csc(%s)\\).", inner),
			Answer:      "-" + coefTerm(a, fmt.Sprintf("csc(%s)cot(%s)", inner, inner)),
			Explanation: fmt.Sprintf("\\(\\frac{d}{dx}\\csc(%s)=-\\csc(%s)\\cot(%s)\\cdot %d\\).", inner, inner, inner, a),
		}
	default:
		return generator.Problem{
			Question:    fmt.Sprintf("Encontre \\(f'(x)\\) se \\(f(x)=\\cot(%s)\\).", inner),
			Answer:      "-" + coefTerm(a, fmt.Sprintf("csc(%s)^2", inner)),
			Explanation: fmt.Sprintf("\\(\\frac{d}{dx}\\cot(%s)=-\\csc^{2}(%s)\\cdot %d\\).", inner, inner, a),
		}
	}
}

type derivInverseTrigGen struct{}

func (g *derivInverseTrigGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := randRange(ctx.Difficulty, 2, 12)
	a2 := a * a
	ax := scaledXPow(a, 1)
	a2x := scaledXPow(a2, 2)
	switch rand.Intn(5) {
	case 0:
		return generator.Problem{
			Question:    fmt.Sprintf("Encontre \\(f'(x)\\) se \\(f(x)=\\arcsin(%s)\\).", ax),
			Answer:      fmt.Sprintf("%d/sqrt(1-%s)", a, a2x),
			Explanation: fmt.Sprintf("\\(\\frac{d}{dx}\\arcsin(%s) = \\frac{1}{\\sqrt{1-(%s)^{2}}}\\cdot %d = \\frac{%d}{\\sqrt{1-%s}}\\).", ax, ax, a, a, a2x),
		}
	case 1:
		return generator.Problem{
			Question:    fmt.Sprintf("Encontre \\(f'(x)\\) se \\(f(x)=\\arccos(%s)\\).", ax),
			Answer:      fmt.Sprintf("-%d/sqrt(1-%s)", a, a2x),
			Explanation: fmt.Sprintf("\\(\\frac{d}{dx}\\arccos(%s) = -\\frac{1}{\\sqrt{1-(%s)^{2}}}\\cdot %d = -\\frac{%d}{\\sqrt{1-%s}}\\).", ax, ax, a, a, a2x),
		}
	case 2:
		return generator.Problem{
			Question:    fmt.Sprintf("Encontre \\(f'(x)\\) se \\(f(x)=\\arctan(%s)\\).", ax),
			Answer:      fmt.Sprintf("%d/(1+%s)", a, a2x),
			Explanation: fmt.Sprintf("\\(\\frac{d}{dx}\\arctan(%s) = \\frac{1}{1+(%s)^{2}}\\cdot %d = \\frac{%d}{1+%s}\\).", ax, ax, a, a, a2x),
		}
	case 3:
		return generator.Problem{
			Question:    fmt.Sprintf("Encontre \\(f'(x)\\) se \\(f(x)=\\text{arccot}(%s)\\).", ax),
			Answer:      fmt.Sprintf("-%d/(1+%s)", a, a2x),
			Explanation: fmt.Sprintf("\\(\\frac{d}{dx}\\text{arccot}(%s) = -\\frac{1}{1+(%s)^{2}}\\cdot %d = -\\frac{%d}{1+%s}\\).", ax, ax, a, a, a2x),
		}
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Encontre \\(f'(x)\\) se \\(f(x)=\\arcsin(x/%d)\\).", a),
		Answer:      fmt.Sprintf("1/sqrt(%d-x^2)", a2),
		Explanation: fmt.Sprintf("\\(\\frac{d}{dx}\\arcsin(x/%d) = \\frac{1}{\\sqrt{1-(x/%d)^{2}}}\\cdot\\frac{1}{%d} = \\frac{1}{\\sqrt{%d-x^{2}}}\\).", a, a, a, a2),
	}
}

type derivGeneralExpGen struct{}

func (g *derivGeneralExpGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	bases := []int{2, 3, 5, 6, 7, 10}
	a := bases[rand.Intn(len(bases))]
	b := randRange(ctx.Difficulty, 1, 8)
	if b == 1 {
		return generator.Problem{
			Question:    fmt.Sprintf("Encontre \\(f'(x)\\) se \\(f(x)=%d^{x}\\).", a),
			Answer:      fmt.Sprintf("%d^x*ln(%d)", a, a),
			Explanation: fmt.Sprintf("\\(\\frac{d}{dx}%d^{x} = %d^{x}\\ln %d\\).", a, a, a),
		}
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Encontre \\(f'(x)\\) se \\(f(x)=%d^{%dx}\\).", a, b),
		Answer:      fmt.Sprintf("%d*%d^(%dx)*ln(%d)", b, a, b, a),
		Explanation: fmt.Sprintf("Regra da cadeia: \\(\\frac{d}{dx}%d^{%dx} = %d^{%dx}\\ln %d \\cdot %d\\).", a, b, a, b, a, b),
	}
}

type derivLogDiffGen struct{}

func (g *derivLogDiffGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch rand.Intn(3) {
	case 0:
		k := randRange(ctx.Difficulty, 2, 12)
		return generator.Problem{
			Question:    fmt.Sprintf("Use derivação logarítmica: encontre \\(f'(x)\\) se \\(f(x)=x^{%dx}\\).", k),
			Answer:      fmt.Sprintf("x^(%dx)*(%dln(x)+%d)", k, k, k),
			Explanation: fmt.Sprintf("Aplique logaritmos: \\(\\ln f = %dx\\ln x\\), então \\(f'/f = %d\\ln x + %d\\) e \\(f' = x^{%dx}(%d\\ln x + %d)\\).", k, k, k, k, k, k),
		}
	case 1:
		a := randRange(ctx.Difficulty, 2, 9)
		return generator.Problem{
			Question:    fmt.Sprintf("Use derivação logarítmica: encontre \\(f'(x)\\) se \\(f(x)=(%dx)^{x}\\).", a),
			Answer:      fmt.Sprintf("(%dx)^x*(ln(%dx)+1)", a, a),
			Explanation: fmt.Sprintf("Aplique logaritmos: \\(\\ln f = x\\ln(%dx)\\), então \\(f'/f = \\ln(%dx) + 1\\) e \\(f' = (%dx)^{x}(\\ln(%dx) + 1)\\).", a, a, a, a),
		}
	}
	n := randRange(ctx.Difficulty, 2, 8)
	return generator.Problem{
		Question:    fmt.Sprintf("Use derivação logarítmica: encontre \\(f'(x)\\) se \\(f(x)=x^{%d}e^{x}\\).", n),
		Answer:      fmt.Sprintf("x^%d*e^x*(%d/x+1)", n, n),
		Explanation: fmt.Sprintf("Aplique logaritmos: \\(\\ln f = %d\\ln x + x\\), então \\(f'/f = %d/x + 1\\) e \\(f' = x^{%d}e^{x}(%d/x + 1)\\).", n, n, n, n),
	}
}

type derivHigherOrderGen struct{}

func (g *derivHigherOrderGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch rand.Intn(4) {
	case 0:
		n := randRange(ctx.Difficulty, 3, 12)
		return generator.Problem{
			Question:    fmt.Sprintf("Encontre \\(f''(x)\\) se \\(f(x)=x^{%d}\\).", n),
			Answer:      powTerm(n*(n-1), n-2),
			Explanation: fmt.Sprintf("\\(f'(x) = %s\\), então \\(f''(x) = %s\\).", powTerm(n, n-1), powTerm(n*(n-1), n-2)),
		}
	case 1:
		a := randRange(ctx.Difficulty, 1, 8)
		if a == 1 {
			return generator.Problem{
				Question:    "Encontre \\(f''(x)\\) se \\(f(x)=\\sin(x)\\).",
				Answer:      "-sin(x)",
				Explanation: "\\(f'(x) = \\cos(x)\\), então \\(f''(x) = -\\sin(x)\\).",
			}
		}
		return generator.Problem{
			Question:    fmt.Sprintf("Encontre \\(f''(x)\\) se \\(f(x)=\\sin(%dx)\\).", a),
			Answer:      fmt.Sprintf("-%d*sin(%dx)", a*a, a),
			Explanation: fmt.Sprintf("\\(f'(x) = %d\\cos(%dx)\\), então \\(f''(x) = -%d\\sin(%dx)\\).", a, a, a*a, a),
		}
	case 2:
		a := randRange(ctx.Difficulty, 1, 8)
		if a == 1 {
			return generator.Problem{
				Question:    "Encontre \\(f''(x)\\) se \\(f(x)=e^{x}\\).",
				Answer:      "e^x",
				Explanation: "\\(f'(x) = e^{x}\\), então \\(f''(x) = e^{x}\\).",
			}
		}
		return generator.Problem{
			Question:    fmt.Sprintf("Encontre \\(f''(x)\\) se \\(f(x)=e^{%dx}\\).", a),
			Answer:      fmt.Sprintf("%de^(%dx)", a*a, a),
			Explanation: fmt.Sprintf("\\(f'(x) = %de^{%dx}\\), então \\(f''(x) = %de^{%dx}\\).", a, a, a*a, a),
		}
	}
	n := randRange(ctx.Difficulty, 4, 13)
	return generator.Problem{
		Question:    fmt.Sprintf("Encontre a terceira derivada de \\(f(x)=x^{%d}\\).", n),
		Answer:      powTerm(n*(n-1)*(n-2), n-3),
		Explanation: fmt.Sprintf("\\(f' = %s\\), \\(f'' = %s\\), \\(f''' = %s\\).", powTerm(n, n-1), powTerm(n*(n-1), n-2), powTerm(n*(n-1)*(n-2), n-3)),
	}
}

type derivInverseFuncGen struct{}

func (g *derivInverseFuncGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	if rand.Intn(2) == 0 {
		a := randRange(ctx.Difficulty, 1, 5)
		b := randRange(ctx.Difficulty, 2, 9)
		return generator.Problem{
			Question:    fmt.Sprintf("Se \\(f\\) é invertível e \\(f'(%d)=%d\\), qual é \\((f^{-1})'(f(%d))\\)?", a, b, a),
			Answer:      fmt.Sprintf("1/%d", b),
			Explanation: fmt.Sprintf("A regra da função inversa dá \\((f^{-1})'(f(%d)) = 1/f'(%d) = 1/%d\\): os coeficientes angulares são recíprocos em pontos correspondentes.", a, a, b),
		}
	}
	n := randRange(ctx.Difficulty, 2, 9)
	a := randRange(ctx.Difficulty, 2, 6)
	y := intPow(a, n)
	return generator.Problem{
		Question:    fmt.Sprintf("Se \\(f(x)=x^{%d}\\) e \\(g\\) é sua inversa, qual é \\(g'(%d)\\)?", n, y),
		Answer:      fmt.Sprintf("1/%d", n*intPow(a, n-1)),
		Explanation: fmt.Sprintf("\\(f'(x) = %s\\); em \\(x=%d\\), \\(f(%d)=%d\\) e \\(f'(%d)=%d\\), então \\(g'(%d)=1/%d\\).", powTerm(n, n-1), a, a, y, a, n*intPow(a, n-1), y, n*intPow(a, n-1)),
	}
}

type derivCriticalPointsGen struct{}

func (g *derivCriticalPointsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type entry struct {
		q, a, e string
	}
	b := 2 * randRange(ctx.Difficulty, 1, 8)
	c := randRange(ctx.Difficulty, 0, 9)
	if rand.Intn(2) == 0 {
		b = -b
	}
	f := fmt.Sprintf("x^{2}%s", signedTerm(b, "x"))
	if c != 0 {
		f += fmt.Sprintf("+%d", c)
	}
	root := -b / 2
	return generator.Problem{
		Question:    fmt.Sprintf("Encontre o ponto crítico de \\(f(x)=%s\\).", f),
		Answer:      fmt.Sprintf("x=%d", root),
		Explanation: fmt.Sprintf("\\(f'(x)=2x%+d=0\\) dá \\(x=%d\\). Uma função quadrática tem exatamente um ponto crítico, e ele é o vértice.", b, root),
	}
}

type derivSecondTestGen struct{}

func (g *derivSecondTestGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type entry struct {
		q, a, e string
	}
	table := []entry{
		{"Qual é \\(f''(0)\\) para \\(f(x)=x^{2}\\)? (digite um número)", "2", "\\(f''(x) = 2\\), então \\(f''(0) = 2 > 0\\): \\(x=0\\) é um mínimo local."},
		{"Qual é \\(f''(0)\\) para \\(f(x)=-x^{2}\\)? (digite um número)", "-2", "\\(f''(x) = -2\\), então \\(f''(0) = -2 < 0\\): \\(x=0\\) é um máximo local."},
		{"Se \\(f'(c)=0\\) e \\(f''(c)>0\\), \\(c\\) é um mínimo local? (sim/não)", "sim", "Teste da segunda derivada: f''(c)>0 dá um mínimo local, f''(c)<0 um máximo local, f''(c)=0 é inconclusivo."},
		{"\\(x=0\\) é um mínimo local de \\(f(x)=x^{3}-3x^{2}\\) pelo teste da segunda derivada? (sim/não)", "não", "\\(f''(x) = 6x-6\\); \\(f''(0) = -6 < 0\\), então \\(x=0\\) é um máximo local, não um mínimo."},
		{"\\(x=2\\) é um mínimo local de \\(f(x)=x^{3}-3x^{2}\\) pelo teste da segunda derivada? (sim/não)", "sim", "\\(f''(x) = 6x-6\\); \\(f''(2) = 6 > 0\\), então \\(x=2\\) é um mínimo local."},
	}
	e := table[rand.Intn(len(table))]
	return generator.Problem{Question: e.q, Answer: e.a, Explanation: e.e}
}

type derivInflectionGen struct{}

func (g *derivInflectionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type entry struct {
		q, a, e string
	}
	b := 3 * randRange(ctx.Difficulty, 1, 12)
	if rand.Intn(2) == 0 {
		b = -b
	}
	if rand.Intn(3) == 0 {
		return generator.Problem{
			Question:    fmt.Sprintf("Quantos pontos de inflexão tem \\(f(x)=x^{4}%s\\)? (digite um número)", signedTerm(2*3*b, "x^{2}")),
			Answer:      strconv.Itoa(0),
			Explanation: fmt.Sprintf("\\(f''(x)=12x^{2}%+d\\) é positiva em toda parte, então a concavidade nunca muda: nenhum ponto de inflexão.", 12*3*b),
		}
	}
	root := -b / 3
	return generator.Problem{
		Question:    fmt.Sprintf("Encontre o ponto de inflexão de \\(f(x)=x^{3}%s\\).", signedTerm(b, "x^{2}")),
		Answer:      fmt.Sprintf("x=%d", root),
		Explanation: fmt.Sprintf("\\(f''(x)=6x%+d=0\\) dá \\(x=%d\\), e \\(f''\\) muda de sinal ali, então é um ponto de inflexão.", 2*b, root),
	}
}

type derivGlobalExtremaGen struct{}

func (g *derivGlobalExtremaGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	b := 2 * randRange(ctx.Difficulty, 1, 10)
	m := b + 2
	vertex := b / 2
	if rand.Intn(2) == 0 {
		f := fmt.Sprintf("x^{2}-%dx", b)
		if rand.Intn(2) == 0 {
			return generator.Problem{
				Question:    fmt.Sprintf("Qual é o VALOR do mínimo global de \\(f(x)=%s\\) em \\([0,%d]\\)? (digite um número)", f, m),
				Answer:      strconv.Itoa(-(b * b) / 4),
				Explanation: fmt.Sprintf("Ponto crítico \\(x=%d\\): \\(f(%d)=%d\\). Extremos: \\(f(0)=0\\), \\(f(%d)=%d\\). O valor do mínimo global é %d em \\(x=%d\\).", vertex, vertex, -(b*b)/4, m, m*(m-b), -(b*b)/4, vertex),
			}
		}
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é o VALOR do máximo global de \\(f(x)=%s\\) em \\([0,%d]\\)? (digite um número)", f, m),
			Answer:      strconv.Itoa(m * (m - b)),
			Explanation: fmt.Sprintf("Ponto crítico \\(x=%d\\): \\(f(%d)=%d\\). Extremos: \\(f(0)=0\\), \\(f(%d)=%d\\). O valor do máximo global é %d em \\(x=%d\\).", vertex, vertex, -(b*b)/4, m, m*(m-b), m*(m-b), m),
		}
	}
	f := fmt.Sprintf("-x^{2}+%dx", b)
	if rand.Intn(2) == 0 {
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é o VALOR do máximo global de \\(f(x)=%s\\) em \\([0,%d]\\)? (digite um número)", f, m),
			Answer:      strconv.Itoa((b * b) / 4),
			Explanation: fmt.Sprintf("Ponto crítico \\(x=%d\\): \\(f(%d)=%d\\). Extremos: \\(f(0)=0\\), \\(f(%d)=%d\\). O valor do máximo global é %d em \\(x=%d\\).", vertex, vertex, (b*b)/4, m, -m*(m-b), (b*b)/4, vertex),
		}
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Qual é o VALOR do mínimo global de \\(f(x)=%s\\) em \\([0,%d]\\)? (digite um número)", f, m),
		Answer:      strconv.Itoa(-m * (m - b)),
		Explanation: fmt.Sprintf("Ponto crítico \\(x=%d\\): \\(f(%d)=%d\\). Extremos: \\(f(0)=0\\), \\(f(%d)=%d\\). O valor do mínimo global é %d em \\(x=%d\\).", vertex, vertex, (b*b)/4, m, -m*(m-b), -m*(m-b), m),
	}
}

type derivCurveSketchGen struct{}

// Every entry is a choice now. Three of the four used to answer "yes"/"no" on a
// concept graded symbolic, so the client showed a maths field: a learner typed
// y for yes and was marked wrong (report 118), and no form of the answer was
// typeable in a maths editor.
func (g *derivCurveSketchGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// Every entry is a choice. Three of the four used to answer "yes"/"no" on a
	// concept graded symbolic, so the client showed a maths field: a learner typed
	// y for yes and was marked wrong (report 118).
	type row struct {
		q       string
		a       string
		e       string
		options []string
	}
	table := []row{
		{
			q:       "Onde está o ponto de inflexão de \\(f(x)=x^{3}-3x\\)?",
			a:       "0",
			e:       "\\(f' = 3x^{2}-3\\): pontos críticos em -1 e 1. \\(f'' = 6x\\): inflexão em \\(x=0\\).",
			options: []string{"-1", "0", "1", "2"},
		},
		{
			q:       "O esboço de gráficos usa a primeira derivada?",
			a:       "sim",
			e:       "O esboço combina interseções, assíntotas (limites no infinito), pontos críticos da primeira derivada e concavidade/inflexão da segunda derivada.",
			options: []string{"sim", "não"},
		},
		{
			q:       "\\(f(x)=x^{2}\\) é crescente em \\((0, \\infty)\\)?",
			a:       "sim",
			e:       "\\(f'(x) = 2x > 0\\) para \\(x>0\\), então f é crescente em \\((0,\\infty)\\).",
			options: []string{"sim", "não"},
		},
		{
			q:       "\\(f(x)=1/x\\) tem uma assíntota vertical em \\(x=0\\)?",
			a:       "sim",
			e:       "\\(\\lim_{x\\to 0} 1/x = \\pm\\infty\\) dá a assíntota vertical \\(x=0\\); \\(\\lim_{x\\to\\pm\\infty} 1/x = 0\\) dá a assíntota horizontal \\(y=0\\).",
			options: []string{"sim", "não"},
		},
	}
	claims := make([]conceptClaim, 0, len(table))
	for _, e := range table {
		distractors := make([]string, 0, len(e.options))
		for _, o := range e.options {
			if o != e.a {
				distractors = append(distractors, o)
			}
		}
		claims = append(claims, conceptClaim{
			question:    e.q,
			correct:     e.a,
			distractors: distractors,
			reason:      e.e,
		})
	}
	return conceptPickMC(append(claims, computedCurveSketchClaims()...))
}

type derivTangentLineGen struct{}

func (g *derivTangentLineGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// f(x)=x^n at x=a: the tangent is y = a^n + n a^(n-1) (x-a).
	n := randRange(ctx.Difficulty, 2, 4)
	a := randRange(ctx.Difficulty, 1, 4)
	fv := intPow(a, n)
	slope := n * intPow(a, n-1)
	return generator.Problem{
		Question: fmt.Sprintf("Encontre a reta tangente a \\(f(x)=x^{%d}\\) em \\(x=%d\\).", n, a),
		Answer:   fmt.Sprintf("%d+%d(x-%d)", fv, slope, a),
		Explanation: fmt.Sprintf(
			"Subobjetivo 1: Derive: \\(f'(x)=%d%s\\).\\n"+
				"Subobjetivo 2: O coeficiente angular em \\(x=%d\\) é \\(f'(%d)=%d\\) e o ponto de tangência é \\((%d,%d)\\).\\n"+
				"Subobjetivo 3: A forma ponto-inclinação dá \\(y-%d=%d(x-%d)\\), ou seja, \\(y=%d+%d(x-%d)\\).",
			n, varPow("x", n-1), a, a, slope, a, fv, fv, slope, a, fv, slope, a),
	}
}

type derivLinearApproxGen struct{}

func (g *derivLinearApproxGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// Linearize f(x)=x^n at x=a and evaluate the tangent at a+h.
	n := randRange(ctx.Difficulty, 2, 3)
	a := randRange(ctx.Difficulty, 2, 6)
	h := []float64{0.1, 0.2}[rand.Intn(2)]
	fv := intPow(a, n)
	slope := n * intPow(a, n-1)
	estimate := float64(fv) + float64(slope)*h
	return generator.Problem{
		Question: fmt.Sprintf("Use a linearização de \\(f(x)=x^{%d}\\) em \\(x=%d\\) para estimar \\((%.1f)^{%d}\\). (insira um decimal)", n, a, float64(a)+h, n),
		Answer:   decimal(estimate, 4),
		Explanation: fmt.Sprintf(
			"Subobjetivo 1: \\(f(%d)=%d\\) e \\(f'(x)=%d%s\\), então \\(f'(%d)=%d\\).\\n"+
				"Subobjetivo 2: A linearização é \\(L(x)=%d+%d(x-%d)\\).\\n"+
				"Subobjetivo 3: Calcule em \\(x=%.1f\\): \\(L(%.1f)=%d+%d(%.1f)=%s\\).",
			a, fv, n, varPow("x", n-1), a, slope, fv, slope, a, float64(a)+h, float64(a)+h, fv, slope, h, decimal(estimate, 4)),
	}
}

type derivNewtonGen struct{}

func (g *derivNewtonGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// One Newton step for f(x)=x^2-c from x0: x1 = x0 - (x0^2-c)/(2 x0).
	c := randRange(ctx.Difficulty, 2, 9)
	x0 := randRange(ctx.Difficulty, 1, 4)
	if x0*x0 == c {
		// x0 would already be the root, which makes the step a no-op.
		x0 = x0%4 + 1
	}
	x1 := (float64(x0*x0) + float64(c)) / float64(2*x0)
	return generator.Problem{
		Question: fmt.Sprintf("Um passo de Newton para \\(f(x)=x^{2}-%d\\) a partir de \\(x_{0}=%d\\). (insira um número)", c, x0),
		Answer:   decimal(x1, 4),
		Explanation: fmt.Sprintf(
			"Subobjetivo 1: O método de Newton usa \\(x_{1}=x_{0}-f(x_{0})/f'(x_{0})\\) com \\(f'(x)=2x\\).\\n"+
				"Subobjetivo 2: \\(f(%d)=%d-%d=%d\\) e \\(f'(%d)=%d\\).\\n"+
				"Subobjetivo 3: \\(x_{1}=%d-%d/%d=%s\\).",
			x0, x0*x0, c, x0*x0-c, x0, 2*x0, x0, x0*x0-c, 2*x0, decimal(x1, 4)),
	}
}

type derivErrorPropGen struct{}

func (g *derivErrorPropGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// y=x^n with x measured as x0±dx gives dy = n x0^(n-1) dx.
	n := randRange(ctx.Difficulty, 2, 3)
	x0 := randRange(ctx.Difficulty, 2, 5)
	dx := []float64{0.1, 0.2}[rand.Intn(2)]
	dy := float64(n*intPow(x0, n-1)) * dx
	return generator.Problem{
		Question: fmt.Sprintf("Se \\(y=x^{%d}\\) e \\(x=%d\\pm %.1f\\), estime \\(\\Delta y\\). (insira um decimal)", n, x0, dx),
		Answer:   decimal(dy, 4),
		Explanation: fmt.Sprintf(
			"Subobjetivo 1: Para pequenas variações \\(\\Delta y \\approx dy = f'(x)\\,dx\\).\\n"+
				"Subobjetivo 2: \\(f'(x)=%d%s\\), então \\(f'(%d)=%d\\).\\n"+
				"Subobjetivo 3: \\(\\Delta y \\approx %d \\cdot %.1f = %s\\).",
			n, varPow("x", n-1), x0, n*intPow(x0, n-1), n*intPow(x0, n-1), dx, decimal(dy, 4)),
	}
}

type derivImplicitSecondGen struct{}

func (g *derivImplicitSecondGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// x^2+y^2=r^2 gives y'=-x/y and y''=-r^2/y^3.
	r := randRange(ctx.Difficulty, 3, 6)
	if rand.Intn(2) == 0 {
		return generator.Problem{
			Question: fmt.Sprintf("Para \\(x^{2}+y^{2}=%d\\), qual é \\(dy/dx\\)?", r*r),
			Answer:   "-x/y",
			Explanation: fmt.Sprintf(
				"Subobjetivo 1: Derive ambos os lados implicitamente: \\(2x+2y\\,y'=0\\).\\n"+
					"Subobjetivo 2: Isole \\(y'\\): \\(y'=-x/y\\).\\n"+
					"Subobjetivo 3: Isso vale no círculo \\(x^{2}+y^{2}=%d\\) sempre que \\(y\\neq 0\\).", r*r),
		}
	}
	return generator.Problem{
		Question: fmt.Sprintf("Para \\(x^{2}+y^{2}=%d\\), qual é \\(d^{2}y/dx^{2}\\) em termos de \\(x,y\\)?", r*r),
		Answer:   fmt.Sprintf("-%d/y^3", r*r),
		Explanation: fmt.Sprintf(
			"Subobjetivo 1: De \\(y'=-x/y\\), derive novamente: \\(y''=-(y-xy')/y^{2}\\).\\n"+
				"Subobjetivo 2: Substitua \\(y'=-x/y\\): \\(y''=-(y+x^{2}/y)/y^{2}=-(y^{2}+x^{2})/y^{3}\\).\\n"+
				"Subobjetivo 3: No círculo \\(x^{2}+y^{2}=%d\\), então \\(y''=-%d/y^{3}\\).", r*r, r*r),
	}
}

type derivChainPowerGen struct{}

func (g *derivChainPowerGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// (ax+b)^n differentiates to n a (ax+b)^(n-1).
	a := randRange(ctx.Difficulty, 1, 4)
	b := randRange(ctx.Difficulty, 1, 5)
	n := randRange(ctx.Difficulty, 2, 4)
	coef := n * a
	inner := innerLinear(a, b)
	answer := coefStr(coef) + "(" + inner + ")" + powSuffix(n-1)
	return generator.Problem{
		Question: fmt.Sprintf("Encontre \\(f'(x)\\) se \\(f(x)=(%s)^{%d}\\).", inner, n),
		Answer:   answer,
		Explanation: fmt.Sprintf(
			"Subobjetivo 1: A regra da potência externa dá \\(%d(%s)^{%d}\\).\\n"+
				"Subobjetivo 2: A derivada interna é %d.\\n"+
				"Subobjetivo 3: Multiplique: \\(f'(x)=%d(%s)^{%d}=%s\\).",
			n, inner, n-1, a, coef, inner, n-1, answer),
	}
}

type derivChainMultiGen struct{}

func (g *derivChainMultiGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// z=ax+by with x=t, y=t^2 gives dz/dt = a + 2 b t.
	a := randRange(ctx.Difficulty, 1, 5)
	b := randRange(ctx.Difficulty, 1, 5)
	t0 := randRange(ctx.Difficulty, 1, 4)
	answer := a + 2*b*t0
	return generator.Problem{
		Question: fmt.Sprintf("Para \\(z=%s\\), \\(x=t\\), \\(y=t^{2}\\), encontre \\(dz/dt\\) em \\(t=%d\\). (insira um número)", linearIn(a, b), t0),
		Answer:   fmt.Sprintf("%d", answer),
		Explanation: fmt.Sprintf(
			"Subobjetivo 1: A regra da cadeia multivariável é \\(dz/dt = z_{x}\\,x'(t) + z_{y}\\,y'(t)\\).\\n"+
				"Subobjetivo 2: \\(z_{x}=%d\\), \\(z_{y}=%d\\), \\(x'(t)=1\\), \\(y'(t)=2t\\).\\n"+
				"Subobjetivo 3: \\(dz/dt = %d + %d t\\), então em \\(t=%d\\) é igual a %d.",
			a, b, a, 2*b, t0, answer),
	}
}

type derivGradientGen struct{}

func (g *derivGradientGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// f = c x^p y^q gives grad f = (c p x^(p-1) y^q, c q x^p y^(q-1)).
	c := randRange(ctx.Difficulty, 1, 4)
	p := randRange(ctx.Difficulty, 2, 3)
	q := randRange(ctx.Difficulty, 2, 3)
	f := monoTerm(c, p, q)
	fx := monoTerm(c*p, p-1, q)
	fy := monoTerm(c*q, p, q-1)
	return generator.Problem{
		Question: fmt.Sprintf("Encontre \\(\\nabla f\\) para \\(f(x,y)=%s\\).", f),
		Answer:   fmt.Sprintf("(%s, %s)", fx, fy),
		Explanation: fmt.Sprintf(
			"Subobjetivo 1: \\(\\nabla f=(f_{x},f_{y})\\).\\n"+
				"Subobjetivo 2: Derive em \\(x\\) mantendo \\(y\\) fixo: \\(f_{x}=%s\\).\\n"+
				"Subobjetivo 3: Derive em \\(y\\) mantendo \\(x\\) fixo: \\(f_{y}=%s\\). Então \\(\\nabla f=(%s, %s)\\).",
			fx, fy, fx, fy),
	}
}

type derivDirectionalGen struct{}

func (g *derivDirectionalGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// f=a x^2+b y^2, so D_u f at (p,q) is 2ap or 2bq with the sign of u.
	a := randRange(ctx.Difficulty, 1, 4)
	b := randRange(ctx.Difficulty, 1, 4)
	p := randRange(ctx.Difficulty, 1, 4)
	q := randRange(ctx.Difficulty, 1, 4)
	dirs := []struct {
		label string
		x, y  int
	}{
		{"(1,0)", 1, 0},
		{"(0,1)", 0, 1},
		{"(-1,0)", -1, 0},
		{"(0,-1)", 0, -1},
	}
	d := dirs[rand.Intn(len(dirs))]
	answer := d.x*2*a*p + d.y*2*b*q
	return generator.Problem{
		Question: fmt.Sprintf("Para \\(f(x,y)=%s\\), encontre a derivada direcional em \\((%d,%d)\\) na direção \\(u=%s\\). (insira um número)", quadForm(a, b), p, q, d.label),
		Answer:   fmt.Sprintf("%d", answer),
		Explanation: fmt.Sprintf(
			"Subobjetivo 1: \\(D_{u}f=\\nabla f\\cdot u\\) para uma direção unitária \\(u\\).\\n"+
				"Subobjetivo 2: \\(\\nabla f=(%s, %s)\\), então em \\((%d,%d)\\) é \\((%d, %d)\\).\\n"+
				"Subobjetivo 3: Produto escalar com \\(u=%s\\): %d.",
			monoTerm(2*a, 1, 0), monoTerm(2*b, 0, 1), p, q, 2*a*p, 2*b*q, d.label, answer),
	}
}

type derivPartialHigherGen struct{}

func (g *derivPartialHigherGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// f = c x^p y^q; ask for one of the three second partials.
	c := randRange(ctx.Difficulty, 1, 4)
	p := randRange(ctx.Difficulty, 2, 4)
	q := randRange(ctx.Difficulty, 2, 4)
	f := monoTerm(c, p, q)
	which := []struct {
		label string
		coef  int
		px    int
		py    int
	}{
		{"f_{xx}", c * p * (p - 1), p - 2, q},
		{"f_{yy}", c * q * (q - 1), p, q - 2},
		{"f_{xy}", c * p * q, p - 1, q - 1},
	}[rand.Intn(3)]
	answer := monoTerm(which.coef, which.px, which.py)
	return generator.Problem{
		Question: fmt.Sprintf("Para \\(f(x,y)=%s\\), encontre \\(%s\\).", f, which.label),
		Answer:   answer,
		Explanation: fmt.Sprintf(
			"Subobjetivo 1: Derive uma vez em cada variável, mantendo a outra fixa.\\n"+
				"Subobjetivo 2: As potências caem uma unidade por derivada, então os expoentes que restam são \\(x^{%d}y^{%d}\\).\\n"+
				"Subobjetivo 3: Os coeficientes se multiplicam resultando em %d, o que dá \\(%s\\).",
			which.px, which.py, which.coef, answer),
	}
}

type derivClairautGen struct{}

func (g *derivClairautGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// f = c x^m y^n, so f_xy = f_yx = c m n x^(m-1) y^(n-1) for polynomials.
	c := randRange(ctx.Difficulty, 1, 4)
	m := randRange(ctx.Difficulty, 2, 4)
	n := randRange(ctx.Difficulty, 2, 4)
	f := monoTerm(c, m, n)
	answer := monoTerm(c*m*n, m-1, n-1)
	return generator.Problem{
		Question: fmt.Sprintf("Para \\(f(x,y)=%s\\), calcule \\(f_{xy}\\) (o teorema de Clairaut diz que isso é igual a \\(f_{yx}\\)).", f),
		Answer:   answer,
		Explanation: fmt.Sprintf(
			"Subobjetivo 1: Derive primeiro em \\(x\\): \\(f_{x}=%s\\).\\n"+
				"Subobjetivo 2: Em seguida, derive isso em \\(y\\): \\(f_{xy}=%s\\).\\n"+
				"Subobjetivo 3: A outra ordem dá o mesmo termo porque as derivadas parciais mistas de um polinômio são contínuas, o que é exatamente a hipótese de Clairaut.",
			monoTerm(c*m, m-1, n), answer),
	}
}

type derivTotalDiffGen struct{}

func (g *derivTotalDiffGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// z=c x^p y^q, so dz = (p c x^(p-1) y^q) dx + (q c x^p y^(q-1)) dy.
	c := randRange(ctx.Difficulty, 1, 3)
	p := randRange(ctx.Difficulty, 2, 3)
	q := randRange(ctx.Difficulty, 2, 3)
	x0 := randRange(ctx.Difficulty, 1, 3)
	y0 := randRange(ctx.Difficulty, 1, 3)
	dx, dy := 0.1, 0.1
	fx := c * p * intPow(x0, p-1) * intPow(y0, q)
	fy := c * q * intPow(x0, p) * intPow(y0, q-1)
	dz := (float64(fx) + float64(fy)) * dx
	return generator.Problem{
		Question: fmt.Sprintf("Para \\(z=%s\\), estime \\(\\Delta z\\) quando \\(x\\) cresce de %d para %.1f e \\(y\\) cresce de %d para %.1f. (insira um decimal)", monoTerm(c, p, q), x0, float64(x0)+dx, y0, float64(y0)+dy),
		Answer:   decimal(dz, 4),
		Explanation: fmt.Sprintf(
			"Subobjetivo 1: A diferencial total é \\(dz=z_{x}\\,dx+z_{y}\\,dy\\).\\n"+
				"Subobjetivo 2: Em \\((%d,%d)\\), \\(z_{x}=%d\\) e \\(z_{y}=%d\\).\\n"+
				"Subobjetivo 3: \\(dz\\approx %d(%.1f)+%d(%.1f)=%s\\).",
			x0, y0, fx, fy, fx, dx, fy, dy, decimal(dz, 4)),
	}
}

type derivDiffContinuityGen struct{}

func (g *derivDiffContinuityGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// A classification answer cannot be typed into a maths field, so every case
	// is multiple choice. "differentiable but not continuous" is impossible by
	// the theorem this concept teaches, and is the distractor that catches a
	// learner who has the implication backwards.
	const both = "both"
	const contNotDiff = "contínua mas não diferenciável"
	const diffNotCont = "diferenciável mas não contínua"
	const neither = "neither"
	a := randRange(ctx.Difficulty, 1, 5)
	if rand.Intn(2) == 0 {
		a = -a
	}
	c := randRange(ctx.Difficulty, 1, 4)
	var question, answer, explanation string
	// Six shapes: the removable case at the end is the sixth, so the bound must
	// be six or the default branch is unreachable.
	switch rand.Intn(6) {
	case 0:
		question = fmt.Sprintf("Em \\(x=%d\\), \\(f(x)=|x%+d|\\) é contínua, diferenciável, ambas ou nenhuma?", a, -a)
		answer = contNotDiff
		explanation = fmt.Sprintf("Os dois limites laterais coincidem, então \\(f\\) é contínua em \\(x=%d\\). A inclinação à esquerda é -1 e a inclinação à direita é 1, então a derivada não existe ali: um bico.", a)
	case 1:
		question = fmt.Sprintf("Em \\(x=%d\\), \\(f(x)=x^{2}%+d\\) é contínua, diferenciável, ambas ou nenhuma?", a, c)
		answer = both
		explanation = fmt.Sprintf("Um polinômio é contínuo e diferenciável em toda parte, então em \\(x=%d\\) é ambas. \\(f'(x)=2x\\), então a inclinação ali é %d.", a, 2*a)
	case 2:
		question = fmt.Sprintf("Em \\(x=%d\\), \\(f(x)=\\frac{%d}{x%+d}\\) é contínua, diferenciável, ambas ou nenhuma?", a, c, -a)
		answer = neither
		explanation = fmt.Sprintf("O denominador é zero em \\(x=%d\\), então \\(f\\) não está definida ali e não pode ser contínua. A diferenciabilidade exige continuidade, então é nenhuma.", a)
	case 3:
		question = fmt.Sprintf("Em \\(x=%d\\), \\(f(x)=|x%+d|\\) é contínua, diferenciável, ambas ou nenhuma?", a+1, -a)
		answer = both
		explanation = fmt.Sprintf("O bico de \\(|x%+d|\\) fica em \\(x=%d\\), não em \\(x=%d\\). Em \\(x=%d\\) a função é suave, então é contínua e diferenciável: em um ponto longe de um bico, \\(|x|\\) se comporta como uma reta.", -a, a, a+1, a+1)
	case 4:
		question = fmt.Sprintf("Em \\(x=%d\\), \\(f(x)=\\sqrt[3]{x%+d}\\) é contínua, diferenciável, ambas ou nenhuma?", a, -a)
		answer = contNotDiff
		explanation = fmt.Sprintf("Uma raiz cúbica é contínua em \\(x=%d\\), pois o limite é igual ao valor. Sua derivada se comporta como \\((x%+d)^{-2/3}\\), que cresce sem limite perto de \\(x=%d\\), então a tangente é vertical e a derivada não existe.", a, -a, a)
	default:
		question = fmt.Sprintf("Em \\(x=%d\\), \\(f(x)=\\frac{x^{2}%+d}{x%+d}\\) é contínua, diferenciável, ambas ou nenhuma?", a, -a*a, -a)
		answer = neither
		explanation = fmt.Sprintf("O numerador se fatora como \\((x%+d)(x%+d)\\), então o limite em \\(x=%d\\) existe e é igual a %d. A função em si não está definida ali, porque a expressão ainda divide por zero: a descontinuidade é removível, mas em \\(x=%d\\) ela não é contínua nem diferenciável.", -a, a, a, 2*a, a)
	}
	distractors := []string{}
	for _, o := range []string{both, contNotDiff, diffNotCont, neither} {
		if o != answer {
			distractors = append(distractors, o)
		}
	}
	p := generator.MultipleChoice(question, answer, distractors...)
	p.Explanation = explanation
	return p
}

type derivJacobianGen struct{}

func (g *derivJacobianGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// Two shapes: a power map, whose Jacobian is diagonal, and a linear map,
	// whose Jacobian is the constant coefficient matrix.
	if rand.Intn(2) == 0 {
		p := randRange(ctx.Difficulty, 2, 3)
		q := randRange(ctx.Difficulty, 2, 3)
		fx := monoTerm(p, p-1, 0)
		fy := monoTerm(q, 0, q-1)
		return generator.Problem{
			Question: fmt.Sprintf("Escreva o jacobiano de \\(T(x,y)=(x^{%d},y^{%d})\\).", p, q),
			Answer:   fmt.Sprintf("[[%s,0],[0,%s]]", fx, fy),
			Explanation: fmt.Sprintf(
				"Subobjetivo 1: A linha 1 contém as parciais da primeira componente \\(x^{%d}\\): \\(%s\\) em \\(x\\) e 0 em \\(y\\).\\n"+
					"Subobjetivo 2: A linha 2 contém as parciais de \\(y^{%d}\\): 0 em \\(x\\) e \\(%s\\) em \\(y\\).\\n"+
					"Subobjetivo 3: Monte a matriz \\(\\begin{pmatrix}%s&0\\\\0&%s\\end{pmatrix}\\).",
				p, fx, q, fy, fx, fy),
		}
	}
	a := randRange(ctx.Difficulty, 1, 4)
	b := randRange(ctx.Difficulty, 1, 4)
	c := randRange(ctx.Difficulty, 1, 4)
	d := randRange(ctx.Difficulty, 1, 4)
	return generator.Problem{
		Question: fmt.Sprintf("Escreva o jacobiano de \\(T(x,y)=(%s,%s)\\).", linearIn(a, b), linearIn(c, d)),
		Answer:   fmt.Sprintf("[[%d,%d],[%d,%d]]", a, b, c, d),
		Explanation: fmt.Sprintf(
			"Subobjetivo 1: A primeira linha contém \\(\\partial T_{1}/\\partial x=%d\\) e \\(\\partial T_{1}/\\partial y=%d\\).\\n"+
				"Subobjetivo 2: A segunda linha contém \\(\\partial T_{2}/\\partial x=%d\\) e \\(\\partial T_{2}/\\partial y=%d\\).\\n"+
				"Subobjetivo 3: Uma transformação linear tem jacobiano constante, então a matriz é a própria matriz de coeficientes.",
			a, b, c, d),
	}
}

type integralNetChangeGen struct{}

func (g *integralNetChangeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := selectMode(ctx, 5)
	switch mode {
	case 0:
		// v(t) = 3 k t^2 from t = 0 to t = T -> displacement = k T^3
		k := mathutil.ScaleInt(ctx.Difficulty, 1, 5)
		T := mathutil.ScaleInt(ctx.Difficulty, 1, 6)
		ans := k * T * T * T
		coeff := 3 * k
		return generator.Problem{
			Question: fmt.Sprintf("Uma partícula se move ao longo de uma reta com velocidade \\(v(t) = %d t^2\\) m/s. Encontre o deslocamento total da partícula de \\(t = 0\\) a \\(t = %d\\) segundos.", coeff, T),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie o Teorema da Variação Líquida: o deslocamento é igual a \\(\\int_{t_1}^{t_2} v(t)\\,dt\\).\\n"+
				"Subobjetivo 2: Substitua \\(v(t) = %d t^2\\), \\(t_1 = 0\\) e \\(t_2 = %d\\).\\n"+
				"Subobjetivo 3: Calcule a integral definida: \\(\\int_{0}^{%d} %d t^2\\,dt = [%d t^3]_{0}^{%d} = %d\\).", coeff, T, T, coeff, k, T, ans),
		}
	case 1:
		// r(t) = 2 k t + b from t = 0 to t = T -> net change = k T^2 + b T
		k := mathutil.ScaleInt(ctx.Difficulty, 1, 5)
		b := mathutil.ScaleInt(ctx.Difficulty, 1, 8)
		T := mathutil.ScaleInt(ctx.Difficulty, 1, 6)
		ans := k*T*T + b*T
		coeff := 2 * k
		return generator.Problem{
			Question: fmt.Sprintf("A água flui para um tanque a uma taxa de \\(r(t) = %d t + %d\\) L/min. Quantos litros de água entram no tanque entre \\(t = 0\\) e \\(t = %d\\) minutos?", coeff, b, T),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a fórmula que rege o problema: a variação líquida de volume é \\(\\int_{a}^{b} r(t)\\,dt\\).\\n"+
				"Subobjetivo 2: Substitua o integrando \\(r(t) = %d t + %d\\) com limites de 0 a %d.\\n"+
				"Subobjetivo 3: Calcule a primitiva: \\([%d t^2 + %d t]_{0}^{%d} = %d \\cdot %d + %d \\cdot %d = %d\\).", coeff, b, T, k, b, T, k, T*T, b, T, ans),
		}
	case 2:
		// f'(x) = 2 k x and f(0) = c, find f(b) -> f(b) = c + k b^2
		k := mathutil.ScaleInt(ctx.Difficulty, 1, 5)
		c := mathutil.ScaleInt(ctx.Difficulty, 1, 10)
		b := mathutil.ScaleInt(ctx.Difficulty, 1, 6)
		ans := c + k*b*b
		coeff := 2 * k
		return generator.Problem{
			Question: fmt.Sprintf("Dado \\(f'(x) = %d x\\) e \\(f(0) = %d\\), determine o valor de \\(f(%d)\\).", coeff, c, b),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: Aplique o Teorema da Variação Líquida: \\(f(b) = f(a) + \\int_{a}^{b} f'(x)\\,dx\\).\\n"+
				"Subobjetivo 2: Substitua os parâmetros \\(f(0) = %d\\) e \\(\\int_{0}^{%d} %d x\\,dx\\).\\n"+
				"Subobjetivo 3: Calcule e some: \\(%d + [%d x^2]_{0}^{%d} = %d + %d = %d\\).", c, b, coeff, c, k, b, c, k*b*b, ans),
		}
	case 3:
		// Inflow rate r(t) = 6 k t^2 from t = 0 to t = T -> volume = 2 k T^3
		k := mathutil.ScaleInt(ctx.Difficulty, 1, 4)
		T := mathutil.ScaleInt(ctx.Difficulty, 1, 5)
		ans := 2 * k * T * T * T
		coeff := 6 * k
		return generator.Problem{
			Question: fmt.Sprintf("Uma solução química é adicionada a uma taxa de \\(r(t) = %d t^2\\) mL/s. Calcule a quantidade total adicionada no intervalo [0, %d].", coeff, T),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a fórmula que rege o problema: a acumulação líquida é \\(\\Delta V = \\int_{0}^{T} r(t)\\,dt\\).\\n"+
				"Subobjetivo 2: Integre \\(\\int_{0}^{%d} %d t^2\\,dt = [%d t^3]_{0}^{%d}\\).\\n"+
				"Subobjetivo 3: Calcule: \\(%d \\cdot %d = %d\\).", T, coeff, 2*k, T, 2*k, T*T*T, ans),
		}
	default:
		// Acceleration a(t) = 2 k with v(0) = v0, find v(T) -> v(T) = v0 + 2 k T
		k := mathutil.ScaleInt(ctx.Difficulty, 1, 6)
		v0 := mathutil.ScaleInt(ctx.Difficulty, 1, 15)
		T := mathutil.ScaleInt(ctx.Difficulty, 1, 8)
		ans := v0 + 2*k*T
		coeff := 2 * k
		return generator.Problem{
			Question: fmt.Sprintf("Um objeto em aceleração tem aceleração constante \\(a(t) = %d\\) m/s\\(^2\\) e velocidade inicial \\(v(0) = %d\\) m/s. Encontre \\(v(%d)\\).", coeff, v0, T),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie o Teorema da Variação Líquida para a aceleração: \\(v(T) = v(0) + \\int_{0}^{T} a(t)\\,dt\\).\\n"+
				"Subobjetivo 2: Substitua \\(v(0) = %d\\) e \\(\\int_{0}^{%d} %d\\,dt\\).\\n"+
				"Subobjetivo 3: Calcule e compute: \\(%d + (%d \\cdot %d) = %d\\).", v0, T, coeff, v0, coeff, T, ans),
		}
	}
}

type integralVariableLimitsGen struct{}

func (g *integralVariableLimitsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	p := randRange(ctx.Difficulty, 1, 2+scale)
	// q is a multiple of p+1 so the chain rule cancels the antiderivative's
	// denominator and the answer stays an integer multiple of a power of x.
	k := randRange(ctx.Difficulty, 1, 3)
	q := k * (p + 1)
	a := randRange(ctx.Difficulty, 0, 3)
	exp := q*p + q - 1
	body := coefStr(k) + varPow("x", exp)
	upper := fmt.Sprintf("x^{%d}", q)
	lower := fmt.Sprintf("%d", a)
	flipped := rand.Intn(3) == 0
	if flipped {
		upper, lower = lower, upper
		body = "-" + body
	}
	dir := ""
	if flipped {
		dir = "Inverter os limites introduz um sinal de menos. "
	}
	return generator.Problem{
		Question: fmt.Sprintf("Encontre \\(\\frac{d}{dx}\\int_{%s}^{%s} t^{%d}\\,dt\\).", lower, upper, p),
		Answer:   body,
		Explanation: fmt.Sprintf("%sTFC parte 1 com a regra da cadeia: o integrando no limite superior vezes a derivada do limite superior, "+
			"\\(%s \\cdot %d x^{%d} = %s\\).", dir, upper, q, q-1, body),
	}
}

type integralMVTGen struct{}

func (g *integralMVTGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := selectMode(ctx, 5)
	switch mode {
	case 0:
		// Average value of f(x) = 2 k x on [0, b] -> f_avg = k b
		k := mathutil.ScaleInt(ctx.Difficulty, 1, 6)
		b := mathutil.ScaleInt(ctx.Difficulty, 1, 8)
		ans := k * b
		coeff := 2 * k
		return generator.Problem{
			Question: fmt.Sprintf("Encontre o valor médio de \\(f(x) = %d x\\) no intervalo [0, %d].", coeff, b),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a fórmula que rege o problema: \\(f_{\\text{avg}} = \\frac{1}{b-a}\\int_{a}^{b} f(x)\\,dx\\).\\n"+
				"Subobjetivo 2: Substitua os parâmetros \\(a = 0\\), \\(b = %d\\) e \\(f(x) = %d x\\).\\n"+
				"Subobjetivo 3: Calcule: \\(\\frac{1}{%d}\\int_{0}^{%d} %d x\\,dx = \\frac{1}{%d} [%d x^2]_{0}^{%d} = \\frac{%d}{%d} = %d\\).", b, coeff, b, b, coeff, b, k, b, k*b*b, b, ans),
		}
	case 1:
		// Average value of f(x) = 3 k x^2 on [0, b] -> f_avg = k b^2
		k := mathutil.ScaleInt(ctx.Difficulty, 1, 5)
		b := mathutil.ScaleInt(ctx.Difficulty, 1, 6)
		ans := k * b * b
		coeff := 3 * k
		return generator.Problem{
			Question: fmt.Sprintf("Calcule o valor médio de \\(f(x) = %d x^2\\) em [0, %d].", coeff, b),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a fórmula do valor médio: \\(f_{\\text{avg}} = \\frac{1}{b-a}\\int_{a}^{b} f(x)\\,dx\\).\\n"+
				"Subobjetivo 2: Substitua os limites de 0 a %d com o integrando \\(%d x^2\\).\\n"+
				"Subobjetivo 3: Calcule a primitiva: \\(\\frac{1}{%d} [%d x^3]_{0}^{%d} = \\frac{%d \\cdot %d}{%d} = %d\\).", b, coeff, b, k, b, k, b*b*b, b, ans),
		}
	case 2:
		// Find c in (0, 2k) guaranteed by MVT for f(x) = 2x on [0, 2k] -> c = k
		k := mathutil.ScaleInt(ctx.Difficulty, 1, 8)
		b := 2 * k
		ans := k
		return generator.Problem{
			Question: fmt.Sprintf("Encontre o valor \\(c\\) garantido pelo Teorema do Valor Médio para Integrais para \\(f(x) = 2x\\) em [0, %d].", b),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie o teorema: existe \\(c \\in [a, b]\\) tal que \\(f(c) = f_{\\text{avg}} = \\frac{1}{b-a}\\int_{a}^{b} f(x)\\,dx\\).\\n"+
				"Subobjetivo 2: Calcule \\(f_{\\text{avg}} = \\frac{1}{%d} \\int_{0}^{%d} 2x\\,dx = \\frac{1}{%d} [x^2]_{0}^{%d} = %d\\).\\n"+
				"Subobjetivo 3: Faça \\(f(c) = f_{\\text{avg}} \\implies 2c = %d \\implies c = %d\\).", b, b, b, b, b, b, ans),
		}
	case 3:
		// Average value of linear f(x) = 2 k x + d on [0, b] -> f_avg = k b + d
		k := mathutil.ScaleInt(ctx.Difficulty, 1, 5)
		d := mathutil.ScaleInt(ctx.Difficulty, 1, 8)
		b := mathutil.ScaleInt(ctx.Difficulty, 1, 7)
		ans := k*b + d
		coeff := 2 * k
		return generator.Problem{
			Question: fmt.Sprintf("Encontre o valor médio de \\(f(x) = %d x + %d\\) em [0, %d].", coeff, d, b),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a fórmula que rege o problema: \\(f_{\\text{avg}} = \\frac{1}{b-a}\\int_{a}^{b} f(x)\\,dx\\).\\n"+
				"Subobjetivo 2: Calcule \\(\\int_{0}^{%d} (%d x + %d)\\,dx = [%d x^2 + %d x]_{0}^{%d} = %d\\).\\n"+
				"Subobjetivo 3: Divida pelo comprimento do intervalo %d: \\(\\frac{%d}{%d} = %d\\).", b, coeff, d, k, d, b, k*b*b+d*b, b, k*b*b+d*b, b, ans),
		}
	default:
		// Average value of f(x) = 4 k x^3 on [0, b] -> f_avg = k b^3
		k := mathutil.ScaleInt(ctx.Difficulty, 1, 4)
		b := mathutil.ScaleInt(ctx.Difficulty, 1, 5)
		ans := k * b * b * b
		coeff := 4 * k
		return generator.Problem{
			Question: fmt.Sprintf("Calcule o valor médio de \\(f(x) = %d x^3\\) em [0, %d].", coeff, b),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a fórmula que rege o problema: \\(f_{\\text{avg}} = \\frac{1}{b-a}\\int_{a}^{b} f(x)\\,dx\\).\\n"+
				"Subobjetivo 2: Substitua o integrando \\(%d x^3\\) no intervalo [0, %d].\\n"+
				"Subobjetivo 3: Calcule: \\(\\frac{1}{%d} [k x^4]_{0}^{%d} = \\frac{%d \\cdot %d}{%d} = %d\\).", coeff, b, b, b, k, b*b*b*b, b, ans),
		}
	}
}

type integralWorkGen struct{}

func (g *integralWorkGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := selectMode(ctx, 5)
	switch mode {
	case 0:
		// Spring force F(x) = 2 k x stretched from 0 to D -> W = k D^2
		k := mathutil.ScaleInt(ctx.Difficulty, 1, 6)
		D := mathutil.ScaleInt(ctx.Difficulty, 1, 7)
		ans := k * D * D
		coeff := 2 * k
		return generator.Problem{
			Question: fmt.Sprintf("Uma mola exige uma força de \\(F(x) = %d x\\) N para distender uma distância de \\(x\\) metros. Calcule o trabalho realizado ao distender a mola de \\(x = 0\\) a \\(x = %d\\) metros.", coeff, D),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a fórmula que rege o trabalho: \\(W = \\int_{a}^{b} F(x)\\,dx\\).\\n"+
				"Subobjetivo 2: Substitua \\(F(x) = %d x\\) com limites \\(a = 0\\) e \\(b = %d\\).\\n"+
				"Subobjetivo 3: Calcule a integral: \\(\\int_{0}^{%d} %d x\\,dx = [%d x^2]_{0}^{%d} = %d \\cdot %d = %d\\) J.", coeff, D, D, coeff, k, D, k, D*D, ans),
		}
	case 1:
		// Force F(x) = 3 k x^2 moving an object from 0 to D -> W = k D^3
		k := mathutil.ScaleInt(ctx.Difficulty, 1, 5)
		D := mathutil.ScaleInt(ctx.Difficulty, 1, 6)
		ans := k * D * D * D
		coeff := 3 * k
		return generator.Problem{
			Question: fmt.Sprintf("Uma força variável \\(F(x) = %d x^2\\) N atua sobre um objeto que se move ao longo do eixo x. Encontre o trabalho realizado ao mover o objeto de \\(x = 0\\) a \\(x = %d\\) metros.", coeff, D),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a fórmula que rege o trabalho: \\(W = \\int_{0}^{D} F(x)\\,dx\\).\\n"+
				"Subobjetivo 2: Substitua a força \\(F(x) = %d x^2\\) e a distância \\(D = %d\\).\\n"+
				"Subobjetivo 3: Calcule a primitiva: \\([%d x^3]_{0}^{%d} = %d \\cdot %d = %d\\) J.", coeff, D, k, D, k, D*D*D, ans),
		}
	case 2:
		// Spring stretched from x1 to x2 with F(x) = 2 k x -> W = k(x2^2 - x1^2)
		k := mathutil.ScaleInt(ctx.Difficulty, 1, 5)
		x1 := mathutil.ScaleInt(ctx.Difficulty, 1, 4)
		span := mathutil.ScaleInt(ctx.Difficulty, 1, 4)
		x2 := x1 + span
		ans := k * (x2*x2 - x1*x1)
		coeff := 2 * k
		return generator.Problem{
			Question: fmt.Sprintf("Encontre o trabalho realizado (em Joules) por uma força \\(F(x) = %d x\\) N ao mover um objeto de \\(x = %d\\) a \\(x = %d\\) metros.", coeff, x1, x2),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a fórmula que rege o trabalho: \\(W = \\int_{x_1}^{x_2} F(x)\\,dx\\).\\n"+
				"Subobjetivo 2: Substitua \\(F(x) = %d x\\), \\(x_1 = %d\\) e \\(x_2 = %d\\).\\n"+
				"Subobjetivo 3: Calcule: \\([%d x^2]_{%d}^{%d} = %d (%d - %d) = %d\\) J.", coeff, x1, x2, k, x1, x2, k, x2*x2, x1*x1, ans),
		}
	case 3:
		// Linear force F(x) = 2 k x + C from 0 to D -> W = k D^2 + C D
		k := mathutil.ScaleInt(ctx.Difficulty, 1, 4)
		C := mathutil.ScaleInt(ctx.Difficulty, 2, 8)
		D := mathutil.ScaleInt(ctx.Difficulty, 1, 6)
		ans := k*D*D + C*D
		coeff := 2 * k
		return generator.Problem{
			Question: fmt.Sprintf("Calcule o trabalho realizado por uma força \\(F(x) = %d x + %d\\) N ao deslocar uma partícula de \\(x = 0\\) a \\(x = %d\\) metros.", coeff, C, D),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a fórmula que rege o trabalho: \\(W = \\int_{0}^{D} (mx + C)\\,dx\\).\\n"+
				"Subobjetivo 2: Calcule a primitiva \\([%d x^2 + %d x]_{0}^{%d}\\).\\n"+
				"Subobjetivo 3: Calcule: \\(%d \\cdot %d + %d \\cdot %d = %d\\) J.", k, C, D, k, D*D, C, D, ans),
		}
	default:
		// Constant force F0 over distance D -> W = F0 * D
		F0 := mathutil.ScaleInt(ctx.Difficulty, 5, 25)
		D := mathutil.ScaleInt(ctx.Difficulty, 2, 10)
		ans := F0 * D
		return generator.Problem{
			Question: fmt.Sprintf("Uma força constante de %d N empurra uma caixa sobre um piso sem atrito por uma distância de %d metros. Calcule o trabalho total realizado.", F0, D),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a fórmula que rege o trabalho: \\(W = F \\cdot d\\).\\n"+
				"Subobjetivo 2: Substitua a força constante \\(F = %d\\) N e o deslocamento \\(d = %d\\) m.\\n"+
				"Subobjetivo 3: Multiplique: \\(%d \\cdot %d = %d\\) J.", F0, D, F0, D, ans),
		}
	}
}

type integralCenterMassGen struct{}

func (g *integralCenterMassGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := selectMode(ctx, 5)
	switch mode {
	case 0:
		// Uniform rod on [0, 2k] -> xbar = k
		k := mathutil.ScaleInt(ctx.Difficulty, 1, 9)
		L := 2 * k
		ans := k
		return generator.Problem{
			Question: fmt.Sprintf("Uma haste fina de densidade uniforme ocupa o intervalo [0, %d] no eixo x. Encontre a coordenada x de seu centro de massa.", L),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a fórmula que rege o trabalho para uma haste uniforme: \\(\\bar{x} = \\frac{a + b}{2}\\).\\n"+
				"Subobjetivo 2: Substitua os extremos \\(a = 0\\) e \\(b = %d\\).\\n"+
				"Subobjetivo 3: Calcule: \\(\\bar{x} = \\frac{0 + %d}{2} = %d\\).", L, L, ans),
		}
	case 1:
		// Non-uniform rod on [0, L] with rho(x) = k x, where L = 3 m -> xbar = 2 m
		m := mathutil.ScaleInt(ctx.Difficulty, 1, 6)
		L := 3 * m
		ans := 2 * m
		return generator.Problem{
			Question: fmt.Sprintf("Uma haste de comprimento %d em [0, %d] tem densidade linear \\(\\rho(x) = x\\). Encontre seu centro de massa \\(\\bar{x}\\).", L, L),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a fórmula que rege o trabalho: \\(\\bar{x} = \\frac{M_y}{M} = \\frac{\\int_{0}^{L} x \\rho(x)\\,dx}{\\int_{0}^{L} \\rho(x)\\,dx}\\).\\n"+
				"Subobjetivo 2: Calcule a massa total \\(M = \\int_{0}^{%d} x\\,dx = \\frac{%d^2}{2}\\) e o momento \\(M_y = \\int_{0}^{%d} x^2\\,dx = \\frac{%d^3}{3}\\).\\n"+
				"Subobjetivo 3: Simplifique a razão: \\(\\bar{x} = \\frac{2}{3} L = \\frac{2}{3} (%d) = %d\\).", L, L, L, L, L, ans),
		}
	case 2:
		// Rod on [0, L] with rho(x) = x^2, where L = 4 m -> xbar = 3 m
		m := randRange(ctx.Difficulty, 1, 20)
		L := 4 * m
		ans := 3 * m
		return generator.Problem{
			Question: fmt.Sprintf("Uma barra que ocupa [0, %d] tem densidade \\(\\rho(x) = x^2\\). Determine o centro de massa \\(\\bar{x}\\).", L),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a fórmula geral: \\(\\bar{x} = \\frac{\\int_{0}^{L} x^3\\,dx}{\\int_{0}^{L} x^2\\,dx}\\).\\n"+
				"Subobjetivo 2: Calcule as integrais: o numerador é \\(L^4 / 4\\) e o denominador é \\(L^3 / 3\\).\\n"+
				"Subobjetivo 3: Calcule \\(\\bar{x} = \\frac{3}{4} L = \\frac{3}{4} (%d) = %d\\).", L, ans),
		}
	case 3:
		// Uniform rod on [a, b] with same parity -> xbar = (a + b) / 2
		a := mathutil.ScaleInt(ctx.Difficulty, 1, 6)
		span := 2 * mathutil.ScaleInt(ctx.Difficulty, 1, 5)
		b := a + span
		ans := (a + b) / 2
		return generator.Problem{
			Question: fmt.Sprintf("Uma barra uniforme se estende ao longo do eixo x de \\(x = %d\\) a \\(x = %d\\). Encontre o centro de massa \\(\\bar{x}\\).", a, b),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a fórmula geral: por simetria, \\(\\bar{x} = \\frac{a + b}{2}\\).\\n"+
				"Subobjetivo 2: Substitua os extremos \\(a = %d\\) e \\(b = %d\\).\\n"+
				"Subobjetivo 3: Calcule: \\(\\bar{x} = \\frac{%d + %d}{2} = %d\\).", a, b, a, b, ans),
		}
	default:
		// Two equal point masses m at x = 0 and x = 2d -> xbar = d
		d := mathutil.ScaleInt(ctx.Difficulty, 1, 8)
		ans := d
		return generator.Problem{
			Question: fmt.Sprintf("Duas massas pontuais iguais \\(m\\) são colocadas nas posições \\(x = 0\\) e \\(x = %d\\). Encontre o centro de massa do sistema.", 2*d),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a fórmula geral: \\(\\bar{x} = \\frac{\\sum m_i x_i}{\\sum m_i}\\).\\n"+
				"Subobjetivo 2: Substitua \\(m_1 = m_2 = m\\), \\(x_1 = 0\\) e \\(x_2 = %d\\).\\n"+
				"Subobjetivo 3: Calcule: \\(\\bar{x} = \\frac{m(0) + m(%d)}{2m} = \\frac{%d}{2} = %d\\).", 2*d, 2*d, 2*d, ans),
		}
	}
}

type integralSurfaceAreaGen struct{}

func (g *integralSurfaceAreaGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	if rand.Intn(2) == 0 {
		// Revolving a semicircle of radius r gives S = 4 pi r^2.
		r := randRange(ctx.Difficulty, 1, 2+scale)
		answer := fmt.Sprintf("%dpi", 4*r*r)
		return generator.Problem{
			Question: fmt.Sprintf("Qual é a área da superfície de uma esfera de raio %d? (insira em termos de pi)", r),
			Answer:   answer,
			Explanation: fmt.Sprintf("Girar um semicírculo resulta em \\(S = 4\\pi r^{2}\\); com \\(r=%d\\): \\(4\\pi \\cdot %d = %s\\). "+
				"A fórmula geral da faixa é \\(S = 2\\pi\\int f(x)\\sqrt{1+(f'(x))^{2}}\\,dx\\).", r, r*r, answer),
		}
	}
	// The slant factor of a line y = m x: 1 + (f')^2 = 1 + m^2.
	m := randRange(ctx.Difficulty, 1, 2+scale)
	answer := fmt.Sprintf("%d", 1+m*m)
	return generator.Problem{
		Question: fmt.Sprintf("Para \\(y=%dx\\), quanto é \\(1+(f'(x))^{2}\\)? (insira um número)", m),
		Answer:   answer,
		Explanation: fmt.Sprintf("\\(f'=%d\\), então \\(1+(f')^{2} = 1+%d = %s\\). "+
			"O elemento de comprimento de arco \\(\\sqrt{1+(f')^{2}}\\,dx\\) mede o comprimento inclinado na fórmula da superfície.", m, m*m, answer),
	}
}

type integralTrapezoidGen struct{}

func (g *integralTrapezoidGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := selectMode(ctx, 5)
	switch mode {
	case 0:
		// Trapezoidal approximation for f(x) = x^2 on [0, 2k] with n = 1 -> T_1 = 4 k^3
		k := randRange(ctx.Difficulty, 1, 12)
		b := 2 * k
		ans := 4 * k * k * k
		return generator.Problem{
			Question: fmt.Sprintf("Aproxime \\(\\int_{0}^{%d} x^2\\,dx\\) usando a Regra do Trapézio com \\(n = 1\\) subintervalo.", b),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a Regra do Trapézio para \\(n = 1\\): \\(T_1 = \\frac{b-a}{2} (f(a) + f(b))\\).\\n"+
				"Subobjetivo 2: Substitua \\(a = 0\\), \\(b = %d\\), \\(f(0) = 0\\) e \\(f(%d) = %d\\).\\n"+
				"Subobjetivo 3: Calcule: \\(T_1 = \\frac{%d}{2} (0 + %d) = %d \\cdot %d = %d\\).", b, b, b*b, b, b*b, k, b*b, ans),
		}
	case 1:
		// Trapezoidal rule for linear function f(x) = 2mx + b0 on [0, L] with n = 2 -> exact integral m L^2 + b0 L
		m := mathutil.ScaleInt(ctx.Difficulty, 1, 4)
		b0 := mathutil.ScaleInt(ctx.Difficulty, 1, 6)
		L := 2 * mathutil.ScaleInt(ctx.Difficulty, 1, 4)
		ans := m*L*L + b0*L
		coeff := 2 * m
		return generator.Problem{
			Question: fmt.Sprintf("Aproxime \\(\\int_{0}^{%d} (%d x + %d)\\,dx\\) usando a Regra do Trapézio com \\(n = 2\\).", L, coeff, b0),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a Regra do Trapézio: \\(T_n = \\frac{\\Delta x}{2} [f(x_0) + 2f(x_1) + f(x_2)]\\).\\n"+
				"Subobjetivo 2: Observe que a Regra do Trapézio é exata para polinômios lineares, então \\(T_2 = \\int_{0}^{%d} (%d x + %d)\\,dx\\).\\n"+
				"Subobjetivo 3: Calcule a integral exata: \\([%d x^2 + %d x]_{0}^{%d} = %d\\).", L, coeff, b0, m, b0, L, ans),
		}
	case 2:
		// Trapezoidal approximation for f(x) = x^2 on [0, 2k] with n = 2 -> T_2 = 3 k^3
		k := randRange(ctx.Difficulty, 1, 12)
		b := 2 * k
		ans := 3 * k * k * k
		return generator.Problem{
			Question: fmt.Sprintf("Use a Regra do Trapézio com \\(n = 2\\) subintervalos para aproximar \\(\\int_{0}^{%d} x^2\\,dx\\).", b),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a fórmula geral: \\(\\Delta x = \\frac{b-a}{n} = %d\\), \\(T_2 = \\frac{%d}{2} [f(0) + 2f(%d) + f(%d)]\\).\\n"+
				"Subobjetivo 2: Substitua os valores da função \\(f(0) = 0\\), \\(f(%d) = %d\\) e \\(f(%d) = %d\\).\\n"+
				"Subobjetivo 3: Calcule: \\(\\frac{%d}{2} [0 + 2(%d) + %d] = \\frac{%d}{2} [%d] = %d\\).", k, k, k, b, k, k*k, b, b*b, k, k*k, b*b, k, 2*k*k+b*b, ans),
		}
	case 3:
		// Subinterval count n given [a, b] and h -> n = (b - a) / h
		a := mathutil.ScaleInt(ctx.Difficulty, 1, 5)
		h := mathutil.ScaleInt(ctx.Difficulty, 1, 3)
		n := mathutil.ScaleInt(ctx.Difficulty, 4, 12)
		b := a + n*h
		ans := n
		return generator.Problem{
			Question: fmt.Sprintf("Se o intervalo \\([%d, %d]\\) é dividido em subintervalos de largura uniforme \\(\\Delta x = %d\\), quantos subintervalos \\(n\\) são criados?", a, b, h),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a fórmula geral: \\(\\Delta x = \\frac{b - a}{n} \\implies n = \\frac{b - a}{\\Delta x}\\).\\n"+
				"Subobjetivo 2: Substitua os parâmetros \\(a = %d\\), \\(b = %d\\) e \\(\\Delta x = %d\\).\\n"+
				"Subobjetivo 3: Calcule: \\(n = \\frac{%d - %d}{%d} = \\frac{%d}{%d} = %d\\).", a, b, h, b, a, h, b-a, h, ans),
		}
	default:
		// Trapezoidal rule for f(x) = 2kx^2 on [0, 2] with n = 1 -> T_1 = 8k
		k := mathutil.ScaleInt(ctx.Difficulty, 1, 8)
		ans := 8 * k
		coeff := 2 * k
		return generator.Problem{
			Question: fmt.Sprintf("Aproxime \\(\\int_{0}^{2} %d x^2\\,dx\\) usando a Regra do Trapézio com \\(n = 1\\).", coeff),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a Regra do Trapézio: \\(T_1 = \\frac{b-a}{2} (f(a) + f(b))\\).\\n"+
				"Subobjetivo 2: Para \\([0, 2]\\), \\(\\frac{b-a}{2} = 1\\), \\(f(0) = 0\\) e \\(f(2) = %d(4) = %d\\).\\n"+
				"Subobjetivo 3: Calcule: \\(T_1 = 1 \\cdot (0 + %d) = %d\\).", coeff, 4*coeff, 4*coeff, ans),
		}
	}
}

type integralSimpsonGen struct{}

func (g *integralSimpsonGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := selectMode(ctx, 5)
	switch mode {
	case 0:
		// Simpson's rule for cubic f(x) = x^3 on [0, 2k] with n = 2 -> exact integral (2k)^4 / 4 = 4 k^4
		k := randRange(ctx.Difficulty, 1, 15)
		b := 2 * k
		ans := 4 * k * k * k * k
		return generator.Problem{
			Question: fmt.Sprintf("Aproxime \\(\\int_{0}^{%d} x^3\\,dx\\) usando a Regra de Simpson com \\(n = 2\\).", b),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a fórmula aplicável: a Regra de Simpson é exata para polinômios de grau até 3.\\n"+
				"Subobjetivo 2: Reconheça que \\(S_2 = \\int_{0}^{%d} x^3\\,dx\\).\\n"+
				"Subobjetivo 3: Calcule a integral exata: \\([\\frac{x^4}{4}]_{0}^{%d} = \\frac{%d^4}{4} = %d\\).", b, b, b, ans),
		}
	case 1:
		// Simpson's rule for quadratic f(x) = 3 x^2 on [0, 2k] with n = 2 -> exact integral (2k)^3 = 8 k^3
		k := randRange(ctx.Difficulty, 1, 15)
		b := 2 * k
		ans := 8 * k * k * k
		return generator.Problem{
			Question: fmt.Sprintf("Use a Regra de Simpson com \\(n = 2\\) subintervalos para aproximar \\(\\int_{0}^{%d} 3x^2\\,dx\\).", b),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a fórmula aplicável: a Regra de Simpson é exata para polinômios quadráticos.\\n"+
				"Subobjetivo 2: Calcule \\(S_2 = \\int_{0}^{%d} 3x^2\\,dx = [x^3]_{0}^{%d}\\).\\n"+
				"Subobjetivo 3: Calcule: \\(%d^3 = %d\\).", b, b, b, ans),
		}
	case 2:
		// Simpson's Rule needs an even number of subintervals. Ask for the
		// smallest even n that exactly covers [a, b] at width h, so the
		// question varies instead of always returning 2.
		n := 2 * randRange(ctx.Difficulty, 1, 10)
		h := randRange(ctx.Difficulty, 1, 6)
		a := randRange(ctx.Difficulty, 0, 9)
		b := a + n*h
		return generator.Problem{
			Question: fmt.Sprintf("O intervalo \\([%d, %d]\\) é dividido em subintervalos iguais de largura %d. A Regra de Simpson exige um número par de subintervalos. Qual é o menor \\(n\\) par que cobre o intervalo?", a, b, h),
			Answer:   fmt.Sprintf("%d", n),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie o requisito da Regra de Simpson: parábolas são ajustadas em pares de subintervalos adjacentes, então \\(n\\) deve ser par.\\n"+
				"Subobjetivo 2: Calcule a largura do intervalo \\(b - a = %d - %d = %d\\), com cada subintervalo de largura \\(h = %d\\).\\n"+
				"Subobjetivo 3: Divida: \\(n = \\frac{%d}{%d} = %d\\), que é par.", b, a, b-a, h, b-a, h, n),
			Facts: map[string]string{"a": fmt.Sprintf("%d", a), "b": fmt.Sprintf("%d", b), "h": fmt.Sprintf("%d", h), "n": fmt.Sprintf("%d", n)},
		}
	case 3:
		// Simpson's rule for linear f(x) = 2mx on [0, 2k] with n = 2 -> exact integral 4 m k^2
		m := randRange(ctx.Difficulty, 1, 8)
		k := randRange(ctx.Difficulty, 1, 8)
		b := 2 * k
		ans := 4 * m * k * k
		coeff := 2 * m
		return generator.Problem{
			Question: fmt.Sprintf("Aproxime \\(\\int_{0}^{%d} %d x\\,dx\\) usando a Regra de Simpson com \\(n = 2\\).", b, coeff),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a fórmula aplicável: Regra de Simpson \\(S_2 = \\frac{\\Delta x}{3} [f(x_0) + 4f(x_1) + f(x_2)]\\).\\n"+
				"Subobjetivo 2: Como o integrando é linear, a Regra de Simpson fornece o valor exato da integral \\(\\int_{0}^{%d} %d x\\,dx\\).\\n"+
				"Subobjetivo 3: Calcule: \\([%d x^2]_{0}^{%d} = %d \\cdot %d = %d\\).", b, coeff, m, b, m, b*b, ans),
		}
	default:
		// Simpson's rule for f(x) = x^2 on [0, 6k] with n = 2 -> exact value 72 k^3
		k := randRange(ctx.Difficulty, 1, 8)
		b := 6 * k
		ans := 72 * k * k * k
		return generator.Problem{
			Question: fmt.Sprintf("Aplique a Regra de Simpson com \\(n = 2\\) subintervalos para aproximar \\(\\int_{0}^{%d} x^2\\,dx\\).", b),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a fórmula aplicável: a Regra de Simpson é exata para polinômios quadráticos.\\n"+
				"Subobjetivo 2: Calcule a integral exata \\(\\int_{0}^{%d} x^2\\,dx = [\\frac{x^3}{3}]_{0}^{%d}\\).\\n"+
				"Subobjetivo 3: Calcule: \\(\\frac{%d^3}{3} = \\frac{%d}{3} = %d\\).", b, b, b, b*b*b, ans),
		}
	}
}

type integralPTestGen struct{}

func (g *integralPTestGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	claims := []conceptClaim{
		{question: "Qual é o menor inteiro p para o qual \\(\\int_{1}^{\\infty}dx/x^{p}\\) converge? (digite um número)", correct: "2", reason: "A \\(p\\)-integral converge se, e somente se, \\(p>1\\): menor inteiro 2.", distractors: []string{"1", "3", "0"}},
		{question: "\\(\\int_{1}^{\\infty}dx/x^{3}\\) converge? (sim/não)", correct: "sim", reason: "Como \\(p=3>1\\), a integral converge.", distractors: []string{"não"}},
		{question: "\\(\\int_{1}^{\\infty}dx/x\\) converge? (sim/não)", correct: "não", reason: "O caso harmônico \\(p=1\\) diverge (crescimento logarítmico).", distractors: []string{"sim"}},
		{question: "\\(\\int_{0}^{1}dx/x^{p}\\) converge para \\(p<1\\)? (sim/não)", correct: "sim", reason: "Em 0, \\(\\int_{0}^{1}dx/x^{p}\\) converge se, e somente se, \\(p<1\\) (condição invertida).", distractors: []string{"não"}},
	}
	return conceptPickMC(append(claims, computedConceptClaims("calc.integral.p_test")...))
}

type ratioTestGen struct{}

func (g *ratioTestGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type entry struct {
		q, a, e string
	}
	table := []entry{
		{"No teste da razão, L<1 implica convergência? (sim/não)", "sim", "Com L=lim|a(n+1)/a(n)|: L<1 converge, L>1 diverge, L=1 nada diz; L<1 converge, L>1 diverge, L=1 inconclusivo."},
		{"A soma 1/n! converge? (sim/não)", "sim", "|a(n+1)/a(n)| = 1/(n+1) → 0 < 1, então converge (L=0)."},
		{"A série \\sum n!/n^n converge? (sim/não)", "sim", "A razão tende a 1/e < 1, então converge (L=1/e)."},
		{"L=1 decide a convergência no teste da razão? (sim/não)", "não", "L=1 é inconclusivo e não diz nada: tente os testes da comparação, da integral ou da raiz."},
	}
	e := table[rand.Intn(len(table))]
	if rand.Intn(3) == 0 {
		return generator.Problem{
			Question:    "Para \\sum 1/n!, o limite da razão L é 0. Qual é L? (digite um número)",
			Answer:      "0",
			Explanation: "|a(n+1)/a(n)| = 1/(n+1) → 0.",
		}
	}
	return generator.Problem{Question: e.q, Answer: e.a, Explanation: e.e}
}

type geometricSeriesGen struct{}

func (g *geometricSeriesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := randRange(ctx.Difficulty, 1, 6)
	q := randRange(ctx.Difficulty, 2, 6)
	if rand.Intn(3) == 0 {
		ratio := fmt.Sprintf("%d", q)
		if q-1 != 1 {
			ratio = fmt.Sprintf("%d/%d", q, q-1)
		}
		r := fmt.Sprintf("\\(\\sum_{n=0}^{\\infty}\\left(%s\\right)^{n}\\) converge?", ratio)
		res := generator.MultipleChoice(r, "não", "sim")
		res.Explanation = fmt.Sprintf("A razão é \\(%s>1\\), então os termos crescem sem limite e a série diverge. Uma série geométrica converge apenas quando \\(|r|<1\\).", ratio)
		return res
	}
	// Sum from n = 0: a/(1 - 1/q) = aq/(q-1), reduced to lowest terms.
	num, den := a*q, q-1
	d := mathutil.GCD(num, den)
	num, den = num/d, den/d
	answer := strconv.Itoa(num)
	if den != 1 {
		answer = fmt.Sprintf("%d/%d", num, den)
	}
	stem := fmt.Sprintf("\\left(\\frac{1}{%d}\\right)^{n}", q)
	if a != 1 {
		stem = fmt.Sprintf("%d\\left(\\frac{1}{%d}\\right)^{n}", a, q)
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Encontre a soma de \\(\\sum_{n=0}^{\\infty}%s\\).", stem),
		Answer:      answer,
		Explanation: fmt.Sprintf("Geométrica com primeiro termo %d e razão 1/%d: a soma é \\(\\frac{%d}{1-1/%d}=\\frac{%d}{%d}\\).", a, q, a, q, num, den),
		Facts:       map[string]string{"a": strconv.Itoa(a), "q": strconv.Itoa(q)},
	}
}

type nthTermGen struct{}

type telescopingSeriesGen struct{}

func (g *telescopingSeriesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	k := randRange(ctx.Difficulty, 1, 9)
	switch rand.Intn(4) {
	case 0:
		return generator.Problem{
			Question:    fmt.Sprintf("Calcule \\(\\sum_{n=1}^{\\infty}\\left(\\frac{%d}{n}-\\frac{%d}{n+1}\\right)\\).", k, k),
			Answer:      strconv.Itoa(k),
			Explanation: fmt.Sprintf("Toda soma parcial se reduz a \\(%d-\\frac{%d}{N+1}\\), que tende a %d.", k, k, k),
		}
	case 1:
		a := randRange(ctx.Difficulty, 1, 5)
		return generator.Problem{
			Question:    fmt.Sprintf("Calcule \\(\\sum_{n=1}^{\\infty}\\left(\\frac{1}{n+%d}-\\frac{1}{n+%d}\\right)\\).", a, a+1),
			Answer:      fmt.Sprintf("1/%d", a+1),
			Explanation: fmt.Sprintf("As somas parciais se reduzem a \\(\\frac{1}{%d}-\\frac{1}{N+%d}\\), então a série tem valor \\(1/%d\\).", a+1, a+1, a+1),
		}
	case 2:
		return generator.Problem{
			Question:    fmt.Sprintf("Calcule \\(\\sum_{n=1}^{\\infty}\\frac{%d}{n(n+1)}\\) por frações parciais.", k),
			Answer:      strconv.Itoa(k),
			Explanation: fmt.Sprintf("\\(\\frac{%d}{n(n+1)}=\\frac{%d}{n}-\\frac{%d}{n+1}\\), e as somas parciais telescopam para %d.", k, k, k, k),
		}
	default:
		return generator.Problem{
			Question:    "Os termos internos se cancelam em uma soma parcial telescópica? (sim/não)",
			Answer:      "sim",
			Explanation: "Escrever cada termo como uma diferença faz os termos consecutivos se cancelarem, então apenas o primeiro e o último sobrevivem.",
		}
	}
}

type directCompareGen struct{}

func (g *directCompareGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	p := randRange(ctx.Difficulty, 2, 5)
	c := randRange(ctx.Difficulty, 1, 9)
	if rand.Intn(4) == 0 {
		res := generator.MultipleChoice(
			"Qual teste prova convergência limitando cada termo superiormente por uma série convergente maior?",
			"comparação direta", "teste da razão", "teste da raiz", "teste da integral")
		res.Explanation = "A comparação direta precisa de uma segunda série que você já conhece: \\(0\\le a_n\\le b_n\\) com \\(\\sum b_n\\) convergente força \\(\\sum a_n\\) a convergir."
		return res
	}
	if rand.Intn(3) == 0 {
		// Divergent comparison: the harmonic-like series is the lower bound.
		var q string
		if rand.Intn(2) == 0 {
			q = fmt.Sprintf("\\(\\sum_{n=1}^{\\infty}\\frac{1}{n+%d}\\) converge?", c)
		} else {
			q = fmt.Sprintf("\\(\\sum_{n=1}^{\\infty}\\frac{1}{\\sqrt{n}+%d}\\) converge?", c)
		}
		res := generator.MultipleChoice(q, "não", "sim")
		res.Explanation = fmt.Sprintf("O denominador cresce como \\(n\\) (ou mais devagar), então os termos dominam uma série harmônica deslocada, que diverge. Somar %d não muda isso.", c)
		return res
	}
	q := fmt.Sprintf("\\(\\sum_{n=1}^{\\infty}\\frac{1}{n^{%d}+%d}\\) converge?", p, c)
	res := generator.MultipleChoice(q, "sim", "não")
	res.Explanation = fmt.Sprintf("Para \\(n\\ge 1\\) temos \\(\\frac{1}{n^{%d}+%d}<\\frac{1}{n^{%d}}\\), e \\(\\sum 1/n^{%d}\\) converge porque \\(%d>1\\). A comparação direta dá convergência.", p, c, p, p, p)
	return res
}

type limitCompareGen struct{}

func (g *limitCompareGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	k := randRange(ctx.Difficulty, 1, 3)
	d := randRange(ctx.Difficulty, 1, 3)
	m := k + d
	c := randRange(ctx.Difficulty, 1, 9)
	if rand.Intn(3) == 0 {
		// Ask for the comparison exponent directly; a small integer is typeable.
		return generator.Problem{
			Question:    fmt.Sprintf("Para \\(\\sum_{n=1}^{\\infty}\\frac{n^{%d}}{n^{%d}+%d}\\), a comparação no limite com \\(\\sum 1/n^{p}\\) usa qual \\(p\\)?", k, m, c),
			Answer:      strconv.Itoa(d),
			Explanation: fmt.Sprintf("O numerador tem grau %d e o denominador grau %d, então os termos se comportam como \\(1/n^{%d}\\): \\(p=%d\\).", k, m, d, d),
			Facts:       map[string]string{"k": strconv.Itoa(k), "m": strconv.Itoa(m), "p": strconv.Itoa(d)},
		}
	}
	ans := "não"
	why := fmt.Sprintf("Os termos se comportam como \\(1/n^{%d}\\), e uma p-série diverge quando \\(p\\le 1\\).", d)
	if d > 1 {
		ans = "sim"
		why = fmt.Sprintf("Os termos se comportam como \\(1/n^{%d}\\), e \\(\\sum 1/n^{%d}\\) converge porque \\(%d>1\\), então o teste da comparação no limite dá convergência.", d, d, d)
	}
	q := fmt.Sprintf("\\(\\sum_{n=1}^{\\infty}\\frac{n^{%d}}{n^{%d}+%d}\\) converge?", k, m, c)
	res := generator.MultipleChoice(q, ans, "sim", "não")
	res.Explanation = why
	return res
}

type absoluteConvergenceGen struct{}

type alternatingRemainderGen struct{}

func (g *alternatingRemainderGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	p := randRange(ctx.Difficulty, 1, 3)
	n := randRange(ctx.Difficulty, 4, 20)
	first := n + 1
	den := intPow(first, p)
	if p == 1 {
		return generator.Problem{
			Question:    fmt.Sprintf("Limite o erro ao parar \\(\\sum (-1)^{n}/n\\) após \\(n=%d\\).", n),
			Answer:      fmt.Sprintf("1/%d", first),
			Explanation: fmt.Sprintf("Para uma série alternada, o erro é no máximo o primeiro termo omitido: \\(a_{%d}=1/%d\\).", first, first),
		}
	}
	if rand.Intn(2) == 0 {
		return generator.Problem{
			Question:    fmt.Sprintf("Limite o erro ao parar \\(\\sum (-1)^{n}/n^{%d}\\) após \\(n=%d\\).", p, n),
			Answer:      fmt.Sprintf("1/%d", den),
			Explanation: fmt.Sprintf("O primeiro termo omitido limita o erro: \\(1/%d^{%d}=1/%d\\).", first, p, den),
		}
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Uma série alternada é interrompida após o termo com \\(n=%d\\). Qual número de termo limita o erro de truncamento? (digite um número)", n),
		Answer:      strconv.Itoa(first),
		Explanation: fmt.Sprintf("O erro é no máximo o primeiro termo descartado, que é \\(a_{%d}\\).", first),
	}
}

type convergenceRadiusGen struct{}

func (g *convergenceRadiusGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	c := randRange(ctx.Difficulty, 2, 9)
	switch rand.Intn(6) {
	case 0:
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é o raio de convergência de \\(\\sum x^{n}/%d^{n}\\)?", c),
			Answer:      strconv.Itoa(c),
			Explanation: fmt.Sprintf("O teste da razão fornece \\(|x|/%d<1\\), então \\(R=%d\\).", c, c),
		}
	case 1:
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é o raio de convergência de \\(\\sum %d^{n}x^{n}\\)?", c),
			Answer:      fmt.Sprintf("1/%d", c),
			Explanation: fmt.Sprintf("O teste da razão fornece \\(%d|x|<1\\), então \\(R=1/%d\\).", c, c),
		}
	case 2:
		return generator.Problem{
			Question:    "Qual é o raio de convergência de \\(\\sum x^{n}\\)?",
			Answer:      "1",
			Explanation: "O teste da razão fornece \\(|x|<1\\), então \\(R=1\\).",
		}
	case 3:
		return generator.Problem{
			Question:    "Qual é o raio de convergência de \\(\\sum x^{n}/n!\\)?",
			Answer:      "infinito",
			Explanation: "O teste da razão fornece \\(L=0\\) para todo \\(x\\), então \\(R=\\infty\\).",
		}
	case 4:
		return generator.Problem{
			Question:    "Qual é o raio de convergência de \\(\\sum n!x^{n}\\)?",
			Answer:      "0",
			Explanation: "O teste da razão diverge para todo \\(x\\neq 0\\), então \\(R=0\\).",
		}
	default:
		return generator.Problem{
			Question:    "O que o intervalo de convergência acrescenta ao raio?",
			Answer:      "verificação dos extremos",
			Explanation: "O raio fornece o intervalo aberto; cada extremidade deve ser testada separadamente.",
		}
	}
}

type epsilonDeltaGen struct{}

func (g *epsilonDeltaGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	k := randRange(ctx.Difficulty, 2, 9)
	a := randRange(ctx.Difficulty, 1, 5)
	switch rand.Intn(3) {
	case 0:
		return generator.Problem{
			Question:    fmt.Sprintf("Prove \\(\\lim_{x\\to %d}%dx = %d\\): qual número \\(N\\) satisfaz \\(\\delta=\\varepsilon/N\\)? (digite um número)", a, k, k*a),
			Answer:      strconv.Itoa(k),
			Explanation: fmt.Sprintf("\\(|%dx-%d| = %d|x-%d| < \\varepsilon\\) quando \\(|x-%d|<\\varepsilon/%d\\), então \\(N=%d\\).", k, k*a, k, a, a, k, k),
		}
	case 1:
		return generator.Problem{
			Question:    "A definição épsilon-delta exige um delta para cada épsilon? (sim/não)",
			Answer:      "sim",
			Explanation: "Para toda tolerância existe uma distância que mantém a saída dentro dela: dado \\(\\varepsilon>0\\) existe \\(\\delta>0\\) com \\(0<|x-x_0|<\\delta\\) implicando \\(|f(x)-L|<\\varepsilon\\).",
		}
	default:
		return generator.Problem{
			Question:    "Em épsilon-delta, o que delta controla?",
			Answer:      "quão próximo x deve estar de x_0",
			Explanation: "\\(\\delta\\) limita a distância na entrada enquanto \\(\\varepsilon\\) limita o erro na saída.",
		}
	}
}

type oneSidedLimitGen struct{}

func (g *oneSidedLimitGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := randRange(ctx.Difficulty, 1, 6)
	switch rand.Intn(4) {
	case 0:
		return generator.Problem{
			Question:    fmt.Sprintf("Calcule \\(\\lim_{x\\to %d^{+}}\\frac{|x-%d|}{x-%d}\\).", a, a, a),
			Answer:      "1",
			Explanation: fmt.Sprintf("Para \\(x>%d\\) o numerador é igual ao denominador, então o quociente é 1.", a),
		}
	case 1:
		return generator.Problem{
			Question:    fmt.Sprintf("Calcule \\(\\lim_{x\\to %d^{-}}\\frac{|x-%d|}{x-%d}\\).", a, a, a),
			Answer:      "-1",
			Explanation: fmt.Sprintf("Para \\(x<%d\\) o numerador é o oposto do denominador, então o quociente é -1.", a),
		}
	case 2:
		return generator.Problem{
			Question:    fmt.Sprintf("Calcule \\(\\lim_{x\\to %d}\\frac{x^{2}-%d}{x-%d}\\).", a, a*a, a),
			Answer:      strconv.Itoa(2 * a),
			Explanation: fmt.Sprintf("Fatore: \\(\\frac{(x-%d)(x+%d)}{x-%d}=x+%d\\), que tende a %d.", a, a, a, a, 2*a),
		}
	default:
		return generator.Problem{
			Question:    "Quantos limites laterais devem coincidir para que um limite bilateral exista? (digite um número)",
			Answer:      "2",
			Explanation: "\\(\\lim_{x\\to a}f\\) existe exatamente quando ambos os limites laterais existem e são iguais.",
		}
	}
}

type infiniteLimitGen struct{}

func (g *infiniteLimitGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := randRange(ctx.Difficulty, 1, 6)
	c := randRange(ctx.Difficulty, 1, 5)
	switch rand.Intn(5) {
	case 0:
		return generator.Problem{
			Question:    fmt.Sprintf("Calcule \\(\\lim_{x\\to %d}\\frac{%d}{(x-%d)^{2}}\\).", a, c, a),
			Answer:      "infinito",
			Explanation: fmt.Sprintf("\\(%d/(x-%d)^{2}\\) cresce sem limite de ambos os lados, então o limite é \\(+\\infty\\).", c, a),
		}
	case 1:
		return generator.Problem{
			Question:    fmt.Sprintf("Calcule \\(\\lim_{x\\to %d^{+}}\\frac{%d}{x-%d}\\).", a, c, a),
			Answer:      "infinito",
			Explanation: fmt.Sprintf("Para \\(x>%d\\) o denominador é positivo e muito pequeno, então o quociente tende a \\(+\\infty\\).", a),
		}
	case 2:
		return generator.Problem{
			Question:    fmt.Sprintf("Calcule \\(\\lim_{x\\to %d^{-}}\\frac{%d}{x-%d}\\).", a, c, a),
			Answer:      "-infinito",
			Explanation: fmt.Sprintf("Para \\(x<%d\\) o denominador é negativo e muito pequeno, então o quociente tende a \\(-\\infty\\).", a),
		}
	case 3:
		return generator.Problem{
			Question:    fmt.Sprintf("Que assíntota o limite \\(\\lim_{x\\to %d}\\frac{%d}{x-%d}=\\pm\\infty\\) indica? (digite vertical ou horizontal)", a, c, a),
			Answer:      "vertical",
			Explanation: fmt.Sprintf("Um limite infinito em um valor finito de entrada significa que \\(x=%d\\) é uma assíntota vertical.", a),
		}
	default:
		return generator.Problem{
			Question:    "Calcule \\(\\lim_{x\\to 0}\\frac{1}{x^{2}}\\).",
			Answer:      "infinito",
			Explanation: "\\(1/x^{2}\\) tende a \\(+\\infty\\) pelos dois lados.",
		}
	}
}

type sineLimitGen struct{}

func (g *sineLimitGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	k := randRange(ctx.Difficulty, 1, 9)
	switch rand.Intn(4) {
	case 0:
		return generator.Problem{
			Question:    fmt.Sprintf("Calcule \\(\\lim_{x\\to 0}\\frac{\\sin(%dx)}{x}\\).", k),
			Answer:      strconv.Itoa(k),
			Explanation: fmt.Sprintf("\\(\\frac{\\sin(%dx)}{x} = %d\\cdot\\frac{\\sin(%dx)}{%dx} \\to %d\\).", k, k, k, k, k),
		}
	case 1:
		return generator.Problem{
			Question:    fmt.Sprintf("Calcule \\(\\lim_{x\\to 0}\\frac{\\tan(%dx)}{x}\\).", k),
			Answer:      strconv.Itoa(k),
			Explanation: fmt.Sprintf("\\(\\frac{\\tan(%dx)}{x} = %d\\cdot\\frac{\\sin(%dx)}{%dx}\\cdot\\frac{1}{\\cos(%dx)} \\to %d\\).", k, k, k, k, k, k),
		}
	case 2:
		return generator.Problem{
			Question:    fmt.Sprintf("Calcule \\(\\lim_{x\\to 0}\\frac{1-\\cos(%dx)}{x^{2}}\\).", k),
			Answer:      decimal(float64(k*k)/2, 1),
			Explanation: fmt.Sprintf("\\(1-\\cos(%dx) \\approx \\frac{(%dx)^{2}}{2}\\), então o quociente tende a \\(%d/2\\).", k, k, k*k),
		}
	default:
		return generator.Problem{
			Question:    fmt.Sprintf("Calcule \\(\\lim_{x\\to 0}\\frac{x}{\\sin(%dx)}\\).", k),
			Answer:      fmt.Sprintf("1/%d", k),
			Explanation: fmt.Sprintf("\\(\\frac{x}{\\sin(%dx)} = \\frac{1}{%d}\\cdot\\frac{%dx}{\\sin(%dx)} \\to 1/%d\\).", k, k, k, k, k),
		}
	}
}

type expLimitGen struct{}

func (g *expLimitGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	k := randRange(ctx.Difficulty, 1, 9)
	switch rand.Intn(4) {
	case 0:
		return generator.Problem{
			Question:    fmt.Sprintf("Calcule \\(\\lim_{x\\to 0}\\frac{e^{%dx}-1}{x}\\).", k),
			Answer:      strconv.Itoa(k),
			Explanation: fmt.Sprintf("\\(\\frac{e^{%dx}-1}{x} = %d\\cdot\\frac{e^{%dx}-1}{%dx} \\to %d\\).", k, k, k, k, k),
		}
	case 1:
		return generator.Problem{
			Question:    fmt.Sprintf("Calcule \\(\\lim_{x\\to 0}\\frac{\\ln(1+%dx)}{x}\\).", k),
			Answer:      strconv.Itoa(k),
			Explanation: fmt.Sprintf("\\(\\frac{\\ln(1+%dx)}{x} = %d\\cdot\\frac{\\ln(1+%dx)}{%dx} \\to %d\\).", k, k, k, k, k),
		}
	case 2:
		return generator.Problem{
			Question:    fmt.Sprintf("Calcule \\(\\lim_{n\\to\\infty}\\left(1+\\frac{%d}{n}\\right)^{n}\\).", k),
			Answer:      fmt.Sprintf("e^%d", k),
			Explanation: fmt.Sprintf("\\(\\left(1+\\frac{%d}{n}\\right)^{n} \\to e^{%d}\\).", k, k),
		}
	default:
		return generator.Problem{
			Question:    fmt.Sprintf("Calcule \\(\\lim_{n\\to\\infty}\\left(1+\\frac{1}{n}\\right)^{%dn}\\).", k),
			Answer:      fmt.Sprintf("e^%d", k),
			Explanation: fmt.Sprintf("O colchete interno tende a \\(e\\), então a %d-ésima potência tende a \\(e^{%d}\\).", k, k),
		}
	}
}

type boundedSeqGen struct{}

func (g *boundedSeqGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	claims := []conceptClaim{
		{question: "\\(a_{n}=(-1)^{n}\\) é limitada? (sim/não)", correct: "sim", reason: "Ela oscila entre -1 e 1: limitada (|a_n|≤1), mas divergente.", distractors: []string{"não"}},
		{question: "Toda sequência convergente precisa ser limitada?", correct: "sim", reason: "A convergência força a limitação (os termos acabam permanecendo próximos do limite).", distractors: []string{"não"}},
		{question: "\\(a_{n}=n^{2}\\) é limitada?", correct: "não", reason: "Ela cresce sem limite.", distractors: []string{"sim"}},
		{question: "Uma sequência limitada é sempre convergente?", correct: "não", reason: "\\((-1)^{n}\\) é limitada, mas oscila: a limitação é necessária, não suficiente.", distractors: []string{"sim"}},
	}
	return conceptPickMC(append(claims, computedConceptClaims("calc.seq.bounded")...))
}

type convergenceGen struct{}

func (g *convergenceGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*4)
	type entry struct {
		q, a, e string
	}
	tableEasy := []entry{
		{"A integral \\(\\int_{1}^{\\infty} \\frac{\\sin x}{x^{2}} \\, dx\\) converge absolutamente, condicionalmente ou diverge? (digite absoluta, condicional ou diverge)", "absolute", "Para \\(p=2>1\\), \\(|\\sin x|/x^{2} \\le 1/x^{2}\\) e a p-integral converge: convergência absoluta."},
		{"A integral \\(\\int_{1}^{\\infty} \\frac{\\sin x}{\\sqrt{x}} \\, dx\\) converge absolutamente, condicionalmente ou diverge? (digite absoluta, condicional ou diverge)", "conditional", "Dirichlet: \\(\\int_{1}^{t}\\sin x\\,dx\\) é limitada por 2 e \\(x^{-1/2}\\) decresce para 0, então ela converge; mas \\(p=1/2<1\\), então a integral do valor absoluto diverge."},
		{"A integral \\(\\int_{1}^{\\infty} \\sin x \\, dx\\) converge absolutamente, condicionalmente ou diverge? (digite absoluta, condicional ou diverge)", "diverges", "Aqui \\(p=0\\le 0\\): o critério de Cauchy falha nas lombas \\(I_{k}=[2k\\pi+\\pi/6,2k\\pi+5\\pi/6]\\), cada uma contribuindo com pelo menos \\(\\pi/3\\)."},
		{"O que limita \\(\\left|\\int_{1}^{t} \\sin x \\, dx\\right|\\) para todo \\(t\\)? (digite um número)", "2", "\\(\\left|\\int_{1}^{t}\\sin x\\,dx\\right| = |\\cos 1 - \\cos t| \\le 2\\): a acumulação limitada de que o teste de Dirichlet precisa."},
		{"Qual é o valor principal de Cauchy de \\(\\int_{-\\infty}^{\\infty} \\frac{2x}{1+x^{2}} \\, dx\\)? (digite um número)", "0", "Limites simétricos dão \\(\\int_{-R}^{R} = 0\\) para esta função ímpar, então o valor principal é 0 (a própria integral imprópria diverge)."},
	}
	tableHard := []entry{
		{"A integral de \\(|\\sin x|/x^{p}\\) em \\([1,\\infty)\\) converge para \\(p\\) acima de qual limiar? (digite um número)", "1", "A convergência absoluta exige \\(p>1\\) por comparação com \\(1/x^{p}\\); em \\(p\\le 1\\) a separação do seno ao quadrado mostra divergência."},
		{"No teste de Abel, \\(g\\) deve ser monótona e o quê? (digite limitada ou tendendo a zero)", "bounded", "Abel abandona a condição \\(g\\to 0\\) de Dirichlet, mas mantém a monotonicidade e acrescenta a limitação, escrevendo \\(g = h + L\\) com \\(h\\to 0\\)."},
		{"A integral de Fresnel \\(\\int_{0}^{\\infty} \\sin(x^{2}) \\, dx\\) converge absolutamente ou condicionalmente? (digite absoluta ou condicional)", "conditional", "Com \\(t=x^{2}\\) ela se torna metade da família do seno com \\(p=1/2\\): convergente, mas a integral absoluta diverge."},
	}
	pool := tableEasy
	if scale > 3 {
		pool = append(tableEasy, tableHard...)
	}
	e := pool[rand.Intn(len(pool))]
	return generator.Problem{Question: e.q, Answer: e.a, Explanation: e.e}
}

type irrationalIntegralGen struct{}

func (g *irrationalIntegralGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*4)
	type entry struct {
		q, a, e string
	}
	tableEasy := []entry{
		{"Qual substituição racionaliza \\(\\int \\frac{dx}{\\sqrt{x}+\\sqrt[3]{x}}\\)? (digite como x = ...)", "x = t^6", "Os índices 2 e 3 têm mmc 6: com \\(x=t^{6}\\), \\(\\sqrt{x}=t^{3}\\) e \\(\\sqrt[3]{x}=t^{2}\\), e \\(dx=6t^{5}dt\\)."},
		{"Com \\(x=t^{6}\\), \\(dx\\) é igual a quê? (digite em termos de t, com dt)", "6t^5 dt", "Derivando \\(x=t^{6}\\) obtém-se \\(dx = 6t^{5}dt\\)."},
		{"Qual expoente \\(m\\) racionaliza \\(\\sqrt{ax+b}\\) e \\(\\sqrt[3]{ax+b}\\) juntos? (digite um número)", "6", "Tome \\(m\\) como o mmc dos índices: \\(m=6\\) torna ambas as raízes potências inteiras de \\(t\\)."},
		{"Qual substituição de Euler se aplica quando \\(a>0\\)? (digite primeira, segunda ou terceira)", "first", "Para \\(a>0\\), faça \\(\\sqrt{ax^{2}+bx+c} = t - x\\sqrt{a}\\): ao elevar ao quadrado, \\(ax^{2}\\) se cancela e \\(x\\) fica racional em \\(t\\)."},
	}
	tableHard := []entry{
		{"Qual substituição de Euler exige \\(c>0\\)? (digite primeira, segunda ou terceira)", "second", "Para \\(c>0\\), faça \\(\\sqrt{ax^{2}+bx+c} = xt+\\sqrt{c}\\): ao elevar ao quadrado, o termo constante se cancela."},
		{"Qual substituição de Euler exige duas raízes reais distintas? (digite primeira, segunda ou terceira)", "third", "Com raízes \\(\\alpha,\\beta\\), faça \\(\\sqrt{ax^{2}+bx+c} = t(x-\\alpha)\\): dividindo por \\(x-\\alpha\\), obtém-se uma equação do primeiro grau."},
		{"Qual é a primitiva de \\(\\frac{1}{\\sqrt{x^{2}+1}}\\)? (digite-a)", "ln(x+sqrt(x^2+1))", "A fórmula de completar quadrados para \\(a>0\\) dá \\(\\ln|x+\\sqrt{x^{2}+1}|\\)."},
		{"Para \\(\\int \\frac{x^{2}}{\\sqrt{x^{2}+1}} \\, dx\\), o polinômio de coeficientes a determinar \\(S_{1}(x)\\) tem qual grau? (digite um número)", "1", "A forma proposta é \\(S_{n-1}\\sqrt{Q} + \\lambda\\int dx/\\sqrt{Q}\\): para numerador de grau 2, \\(S_{1}(x)=Ax+B\\) tem grau 1."},
	}
	pool := tableEasy
	if scale > 3 {
		pool = append(tableEasy, tableHard...)
	}
	e := pool[rand.Intn(len(pool))]
	return generator.Problem{Question: e.q, Answer: e.a, Explanation: e.e}
}

type strategyGen struct{}

func (g *strategyGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*4)
	type entry struct {
		q, a, e string
	}
	tableEasy := []entry{
		{"Qual técnica para \\(\\int x e^{x^{2}} \\, dx\\)? (digite substituição, partes ou frações-parciais)", "substitution", "O integrando é \\(f(g)g'\\): \\(u=x^{2}\\) dá \\(\\int e^{u}du/2\\). Uma função interna com sua derivada indica substituição."},
		{"Qual técnica para \\(\\int x e^{x} \\, dx\\)? (digite substituição, partes ou frações-parciais)", "parts", "Um produto de famílias não relacionadas (algébrica vezes exponencial) sem derivada de composta: LIATE escolhe \\(u=x\\)."},
		{"Qual técnica para \\(\\int \\frac{1}{x(x+1)} \\, dx\\)? (digite substituição, partes ou frações-parciais)", "frações-parciais", "Uma função racional própria: separe \\(1/(x(x+1)) = 1/x - 1/(x+1)\\) e integre termo a termo."},
		{"Qual técnica para \\(\\int \\sin^{3}x \\cos x \\, dx\\)? (digite substituição, partes ou frações-parciais)", "substitution", "Forma de potência composta: \\(u=\\sin x\\) dá \\(\\int u^{3}du = \\sin^{4}x/4\\)."},
	}
	tableHard := []entry{
		{"Qual técnica para \\(\\int \\arctan x \\, dx\\)? (digite substituição, partes ou frações-parciais)", "parts", "Um único fator trigonométrico inverso é um produto com 1: tome \\(u=\\arctan x\\), \\(dv=dx\\)."},
		{"Qual técnica para \\(\\int \\frac{x+5}{x^{2}-x-6} \\, dx\\)? (digite substituição, partes ou frações-parciais)", "frações-parciais", "O denominador fatora como \\((x-3)(x+2)\\) com discriminante positivo: dois termos logarítmicos."},
		{"Qual técnica para \\(\\int \\frac{e^{\\arctan x}}{1+x^{2}} \\, dx\\)? (digite substituição, partes ou frações-parciais)", "substitution", "A derivada de \\(\\arctan x\\) está presente: \\(\\int e^{u}du = e^{u}\\) com \\(u=\\arctan x\\)."},
	}
	pool := tableEasy
	if scale > 3 {
		pool = append(tableEasy, tableHard...)
	}
	e := pool[rand.Intn(len(pool))]
	return generator.Problem{Question: e.q, Answer: e.a, Explanation: e.e}
}

type reductionGen struct{}

func (g *reductionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*4)
	type entry struct {
		q, a, e string
	}
	tableEasy := []entry{
		{"A recorrência \\(J_{n} = \\frac{x^{n}e^{ax}}{a} - \\frac{n}{a}J_{n-1}\\) reduz \\(n\\) em quanto? (digite um número)", "1", "Cada integração por partes deriva \\(x^{n}\\) uma vez: o índice cai em 1 até \\(J_{0}=e^{ax}/a\\)."},
		{"A recorrência \\(S_{n} = -\\frac{\\sin^{n-1}x\\cos x}{n} + \\frac{n-1}{n}S_{n-2}\\) reduz \\(n\\) em quanto? (digite um número)", "2", "A identidade trigonométrica reconecta a família dois índices abaixo; as cadeias par e ímpar terminam em \\(S_{0}=x\\) e \\(S_{1}=-\\cos x\\)."},
		{"Quanto é \\(S_{0} = \\int \\sin^{0}x \\, dx\\)? (digite)", "x", "O produto vazio integra para \\(x\\): caso base da cadeia par do seno."},
		{"Quanto é \\(T_{1} = \\int \\tan x \\, dx\\)? (digite)", "-ln|cos(x)|", "Caso base da cadeia ímpar da tangente: \\(\\int\\tan x\\,dx = -\\ln|\\cos x|\\)."},
	}
	tableHard := []entry{
		{"Calcule \\(\\int_{0}^{\\pi/2} \\sin^{4}x \\, dx\\). (digite em termos de pi)", "3*pi/16", "Recorrência de Wallis: \\(\\frac{3}{4}\\cdot\\frac{1}{2}\\cdot\\frac{\\pi}{2} = 3\\pi/16\\)."},
		{"Calcule \\(\\int_{0}^{\\pi/2} \\sin^{5}x \\, dx\\). (digite uma fração)", "8/15", "Recorrência de Wallis ao longo da cadeia ímpar: \\(\\frac{4}{5}\\cdot\\frac{2}{3} = 8/15\\)."},
		{"Quanto é \\(I_{1} = \\int \\frac{dx}{x^{2}+a^{2}}\\)? (digite em termos de arctan)", "(1/a)*arctan(x/a)", "Caso base da família de denominador quadrático: \\(I_{1} = \\frac{1}{a}\\arctan\\frac{x}{a}\\)."},
	}
	pool := tableEasy
	if scale > 3 {
		pool = append(tableEasy, tableHard...)
	}
	e := pool[rand.Intn(len(pool))]
	return generator.Problem{Question: e.q, Answer: e.a, Explanation: e.e}
}

type discMethodGen struct{}

func (g *discMethodGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*4)
	if scale <= 3 {
		switch rand.Intn(6) {
		case 0:
			r := rand.Intn(4) + 1
			h := rand.Intn(5) + 1
			return generator.Problem{
				Question:    fmt.Sprintf("A região sob \\(y=%d\\) de \\(x=0\\) a \\(x=%d\\) gira em torno do eixo \\(x\\) (um cilindro). Quanto é \\(V/\\pi\\)? (digite um número)", r, h),
				Answer:      fmt.Sprintf("%d", r*r*h),
				Explanation: fmt.Sprintf("O raio do disco %d dá V = π∫₀^%d %d²dx = π·%d·%d, logo V/π = %d.", r, h, r, r*r, h, r*r*h),
			}
		case 1:
			b := (rand.Intn(3) + 1) * 2
			return generator.Problem{
				Question:    fmt.Sprintf("A região sob \\(y=\\sqrt{x}\\) de \\(x=0\\) a \\(x=%d\\) gira em torno do eixo \\(x\\). Quanto é \\(V/\\pi\\)? (digite um número)", b),
				Answer:      fmt.Sprintf("%d", b*b/2),
				Explanation: fmt.Sprintf("V = π∫₀^%d x\\,dx = π[%d²/2] = π·%d, logo V/π = %d.", b, b, b*b/2, b*b/2),
			}
		case 2:
			n := rand.Intn(5) + 1
			return generator.Problem{
				Question:    fmt.Sprintf("Método dos discos com \\(f(x)=x^{2}\\). Qual é o raio do disco em \\(x=%d\\)? (digite um número)", n),
				Answer:      fmt.Sprintf("%d", n*n),
				Explanation: fmt.Sprintf("O raio é f(%d) = %d² = %d.", n, n, n*n),
			}
		case 3:
			r := rand.Intn(6) + 1
			return generator.Problem{
				Question:    fmt.Sprintf("Uma seção transversal pelo método dos discos tem raio %d. Qual é a sua área dividida por \\(\\pi\\)? (digite um número)", r),
				Answer:      fmt.Sprintf("%d", r*r),
				Explanation: fmt.Sprintf("Área πr² com r=%d dá área/π = %d² = %d.", r, r, r*r),
			}
		case 4:
			c := rand.Intn(4) + 1
			h := rand.Intn(4) + 1
			return generator.Problem{
				Question:    fmt.Sprintf("O segmento \\(x=%d\\) para \\(0 \\leq y \\leq %d\\) gira em torno do eixo \\(y\\). Quanto é \\(V/\\pi\\)? (digite um número)", c, h),
				Answer:      fmt.Sprintf("%d", c*c*h),
				Explanation: fmt.Sprintf("Discos de raio %d empilhados ao longo da altura %d: V = π·%d²·%d, logo V/π = %d.", c, h, c, h, c*c*h),
			}
		default:
			c := rand.Intn(5) + 1
			l := rand.Intn(4) + 1
			return generator.Problem{
				Question:    fmt.Sprintf("A região sob \\(f(x)=-%d\\) de \\(x=0\\) a \\(x=%d\\) gira em torno do eixo \\(x\\). Quanto é \\(V/\\pi\\)? (digite um número)", c, l),
				Answer:      fmt.Sprintf("%d", c*c*l),
				Explanation: fmt.Sprintf("O raio é |f| = %d, logo V = π·%d²·%d e V/π = %d.", c, c, l, c*c*l),
			}
		}
	}
	type entry struct {
		q, a, e string
	}
	c := rand.Intn(3) + 1
	tableHard := []entry{
		{"Gire \\(y=x^{2}\\) de \\(x=0\\) a \\(x=2\\) em torno do eixo \\(x\\). Quanto é \\(V/\\pi\\)? (digite uma fração)", "32/5", "V = π∫₀²x⁴dx = π[32/5], logo V/π = 32/5."},
		{"Gire \\(y=x^{3}\\) de \\(x=0\\) a \\(x=1\\) em torno do eixo \\(x\\). Qual é \\(V/\\pi\\)? (insira uma fração)", "1/7", "V = π∫₀¹x⁶dx = π[1/7], então V/π = 1/7."},
		{fmt.Sprintf("A região sob \\(y=x+%d\\) de \\(x=0\\) a \\(x=1\\) gira em torno do eixo \\(x\\). Qual é \\(V/\\pi\\)? (insira uma fração)", c), fmt.Sprintf("%d/3", (c+1)*(c+1)*(c+1)-c*c*c), fmt.Sprintf("Raio x+%d: V = π∫₀¹(x+%d)²dx = π((%d)³-(%d)³)/3 = %d/3.", c, c, c+1, c, (c+1)*(c+1)*(c+1)-c*c*c)},
	}
	e := tableHard[rand.Intn(len(tableHard))]
	return generator.Problem{Question: e.q, Answer: e.a, Explanation: e.e}
}

type washerMethodGen struct{}

func (g *washerMethodGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*4)
	if scale <= 3 {
		switch rand.Intn(6) {
		case 0:
			bigR := rand.Intn(4) + 2
			smallR := rand.Intn(bigR-1) + 1
			l := rand.Intn(4) + 1
			return generator.Problem{
				Question:    fmt.Sprintf("Os anéis têm raio externo %d, raio interno %d, ao longo do comprimento %d. Qual é \\(V/\\pi\\)? (insira um número)", bigR, smallR, l),
				Answer:      fmt.Sprintf("%d", (bigR*bigR-smallR*smallR)*l),
				Explanation: fmt.Sprintf("V = π(%d²-%d²)·%d = π·%d, então V/π = %d.", bigR, smallR, l, (bigR*bigR-smallR*smallR)*l, (bigR*bigR-smallR*smallR)*l),
			}
		case 1:
			bigR := rand.Intn(5) + 2
			smallR := rand.Intn(bigR-1) + 1
			return generator.Problem{
				Question:    fmt.Sprintf("Um anel tem raio externo %d e raio interno %d. Qual é a sua área dividida por \\(\\pi\\)? (insira um número)", bigR, smallR),
				Answer:      fmt.Sprintf("%d", bigR*bigR-smallR*smallR),
				Explanation: fmt.Sprintf("Coroa circular π(%d²-%d²) = π·%d, então área/π = %d.", bigR, smallR, bigR*bigR-smallR*smallR, bigR*bigR-smallR*smallR),
			}
		case 2:
			return generator.Problem{
				Question:    "Gire a região entre \\(y=x\\) e \\(y=x^{2}\\) em \\([0,1]\\) em torno do eixo \\(x\\). Qual é \\(V/\\pi\\)? (insira uma fração)",
				Answer:      "2/15",
				Explanation: "V = π∫₀¹(x²-x⁴)dx = π(1/3-1/5) = 2π/15, então V/π = 2/15.",
			}
		case 3:
			n := rand.Intn(3) + 2
			return generator.Problem{
				Question:    fmt.Sprintf("Os anéis usam externo \\(f(x)=x^{2}\\) e interno \\(g(x)=x\\). Qual é \\(f^{2}-g^{2}\\) em \\(x=%d\\)? (insira um número)", n),
				Answer:      fmt.Sprintf("%d", n*n*n*n-n*n),
				Explanation: fmt.Sprintf("f(%d)²-g(%d)² = %d⁴-%d² = %d-%d = %d.", n, n, n, n, n*n*n*n, n*n, n*n*n*n-n*n),
			}
		case 4:
			h := 2
			ans := "4/3"
			if rand.Intn(2) == 0 {
				h = 4
				ans = "32/3"
			}
			return generator.Problem{
				Question:    fmt.Sprintf("Um anel esférico de guardanapo tem altura %d. Seu volume é \\(\\pi h^{3}/6\\). Qual é \\(V/\\pi\\)? (insira uma fração)", h),
				Answer:      ans,
				Explanation: fmt.Sprintf("V/π = %d³/6 = %s.", h, ans),
			}
		default:
			bigR := rand.Intn(5) + 1
			l := rand.Intn(4) + 1
			return generator.Problem{
				Question:    fmt.Sprintf("Anéis com raio interno 0 (um disco), raio externo %d, ao longo do comprimento %d. Qual é \\(V/\\pi\\)? (insira um número)", bigR, l),
				Answer:      fmt.Sprintf("%d", bigR*bigR*l),
				Explanation: fmt.Sprintf("Raio interno 0 degenera em um disco: V = π·%d²·%d, então V/π = %d.", bigR, l, bigR*bigR*l),
			}
		}
	}
	type entry struct {
		q, a, e string
	}
	c := rand.Intn(3) + 1
	tableHard := []entry{
		{"Rotacione a região entre \\(y=x\\) e \\(y=x^{2}\\) em \\([0,1]\\) em torno da reta \\(y=-1\\). Qual é \\(V/\\pi\\)? (insira uma fração)", "7/15", "Externo x+1, interno x²+1: V = π∫₀¹((x+1)²-(x²+1)²)dx = 7π/15, então V/π = 7/15."},
		{fmt.Sprintf("Rotacione a região entre \\(y=x+%d\\) e \\(y=x\\) em \\([0,1]\\) em torno do eixo \\(x\\). Qual é \\(V/\\pi\\)? (insira um número)", c), fmt.Sprintf("%d", c+c*c), fmt.Sprintf("Externo (x+%d)² menos interno x² = %dx+%d: V = π∫₀¹(%dx+%d)dx = π(%d), então V/π = %d.", c, 2*c, c*c, 2*c, c*c, c+c*c, c+c*c)},
		{"Descreva \\(x=y\\) e \\(x=y^{2}\\) em \\([0,1]\\) rotacionados em torno do eixo \\(y\\) com anéis. Qual é \\(V/\\pi\\)? (insira uma fração)", "2/15", "V = π∫₀¹(y²-(y²)²)dy = π(1/3-1/5) = 2π/15, então V/π = 2/15."},
	}
	e := tableHard[rand.Intn(len(tableHard))]
	return generator.Problem{Question: e.q, Answer: e.a, Explanation: e.e}
}

type shellMethodGen struct{}

func (g *shellMethodGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*4)
	if scale <= 3 {
		switch rand.Intn(6) {
		case 0:
			c := rand.Intn(4) + 1
			a := rand.Intn(3)
			b := a + rand.Intn(3) + 1
			return generator.Problem{
				Question:    fmt.Sprintf("A região sob \\(y=%d\\) em \\([%d,%d]\\) gira em torno do eixo \\(y\\) (cascas). Qual é \\(V/\\pi\\)? (insira um número)", c, a, b),
				Answer:      fmt.Sprintf("%d", c*(b*b-a*a)),
				Explanation: fmt.Sprintf("V = 2π∫_{%d}^{%d} x·%d\\,dx = 2π·%d·(%d-%d)/2 = π·%d, então V/π = %d.", a, b, c, c, b*b, a*a, c*(b*b-a*a), c*(b*b-a*a)),
			}
		case 1:
			n := rand.Intn(4) + 1
			num := n * n * n * n
			ans := fmt.Sprintf("%d", num/2)
			if num%2 == 1 {
				ans = fmt.Sprintf("%d/2", num)
			}
			return generator.Problem{
				Question:    fmt.Sprintf("A região sob \\(y=x^{2}\\) em \\([0,%d]\\) gira em torno do eixo \\(y\\) (cascas). Qual é \\(V/\\pi\\)? (insira uma fração)", n),
				Answer:      ans,
				Explanation: fmt.Sprintf("V = 2π∫₀^%d x³\\,dx = 2π·%d⁴/4 = π·%d⁴/2, então V/π = %s.", n, n, n, ans),
			}
		case 2:
			r := rand.Intn(5) + 1
			h := rand.Intn(5) + 1
			return generator.Problem{
				Question:    fmt.Sprintf("Uma casca cilíndrica tem raio %d e altura %d. Qual é \\(dV/(\\pi\\,dx)\\)? (insira um número)", r, h),
				Answer:      fmt.Sprintf("%d", 2*r*h),
				Explanation: fmt.Sprintf("dV = 2π·raio·altura·dx = 2π·%d·%d·dx, então dV/(π\\,dx) = %d.", r, h, 2*r*h),
			}
		case 3:
			a := rand.Intn(5) + 1
			return generator.Problem{
				Question:    fmt.Sprintf("A faixa vertical em \\(x=%d\\) vai de \\(y=x\\) até \\(y=4x\\). Qual é a sua altura? (insira um número)", a),
				Answer:      fmt.Sprintf("%d", 3*a),
				Explanation: fmt.Sprintf("Altura = topo menos base = 4·%d-%d = %d.", a, a, 3*a),
			}
		case 4:
			return generator.Problem{
				Question:    "Gire a região entre \\(y=x\\) e \\(y=x^{2}\\) em \\([0,1]\\) em torno do eixo \\(y\\) (cascas). Qual é \\(V/\\pi\\)? (insira uma fração)",
				Answer:      "1/6",
				Explanation: "V = 2π∫₀¹x(x-x²)dx = 2π(1/3-1/4) = π/6, então V/π = 1/6.",
			}
		default:
			a := rand.Intn(5) + 2
			return generator.Problem{
				Question:    fmt.Sprintf("Uma faixa vertical em \\(x=%d\\) gira em torno do eixo \\(y\\). Qual é o raio da casca? (insira um número)", a),
				Answer:      fmt.Sprintf("%d", a),
				Explanation: fmt.Sprintf("O raio da casca é a distância da faixa ao eixo: %d.", a),
			}
		}
	}
	type entry struct {
		q, a, e string
	}
	c := rand.Intn(3) + 2
	tableHard := []entry{
		{"Rotacione a região entre \\(y=x\\) e \\(y=x^{2}\\) em \\([0,1]\\) em torno da reta \\(x=2\\) (cascas). Qual é \\(V/\\pi\\)? (insira uma fração)", "1/2", "Raio 2-x: V = 2π∫₀¹(2-x)(x-x²)dx = π/2, então V/π = 1/2."},
		{"Rotacione a região sob \\(y=2x^{2}-x^{3}\\) em \\([0,2]\\) em torno do eixo \\(y\\) (cascas). Qual é \\(V/\\pi\\)? (insira uma fração)", "16/5", "V = 2π∫₀²x(2x²-x³)dx = 2π(8-32/5) = 16π/5, então V/π = 16/5."},
		{fmt.Sprintf("Uma faixa vertical em \\(x=1\\) gira em torno da reta \\(x=%d\\) (cascas). Qual é o raio da casca? (digite um número)", c), fmt.Sprintf("%d", c-1), fmt.Sprintf("O raio é a distância %d-1 = %d.", c, c-1)},
	}
	e := tableHard[rand.Intn(len(tableHard))]
	return generator.Problem{Question: e.q, Answer: e.a, Explanation: e.e}
}
