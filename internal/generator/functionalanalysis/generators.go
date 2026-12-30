// Package functionalanalysis generates concept-specific functional analysis
// problems for all 50 concepts (150 knowledge-point families) in the
// Functional Analysis and Operator Theory domain. Every family computes a
// numeric scalar quantity from explicit finite models, diagonal operators or
// concrete Banach-algebra examples, and records every operand and the answer
// in Facts for independent recomputation.
package functionalanalysis

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

type faGen struct {
	id    string
	label string
	gen   func(kp int) generator.Problem
}

var faConcepts = []faGen{
	// Subdomain 1: fa.topological_vs
	{id: "fa.topological_vs.locally_convex", label: "Locally convex spaces", gen: genLocallyConvex},
	{id: "fa.topological_vs.seminorms", label: "Seminorms and gauges", gen: genSeminorms},
	{id: "fa.topological_vs.frechet", label: "Frechet spaces", gen: genFrechet},
	{id: "fa.topological_vs.dual_pairs", label: "Dual pairs", gen: genDualPairs},
	{id: "fa.topological_vs.weak_topology", label: "Weak topology", gen: genWeakTopology},
	{id: "fa.topological_vs.weak_star_topology", label: "Weak-star topology", gen: genWeakStarTopology},
	{id: "fa.topological_vs.alaoglu", label: "Banach-Alaoglu theorem", gen: genAlaoglu},
	{id: "fa.topological_vs.krein_milman", label: "Krein-Milman theorem", gen: genKreinMilman},
	{id: "fa.topological_vs.extreme_points", label: "Extreme points and faces", gen: genExtremePoints},
	{id: "fa.topological_vs.reflexive", label: "Reflexive Banach spaces", gen: genReflexive},

	// Subdomain 2: fa.banach_algebras
	{id: "fa.banach_algebras.banach_algebra", label: "Banach algebras", gen: genBanachAlgebra},
	{id: "fa.banach_algebras.units_group", label: "Invertible group of a Banach algebra", gen: genUnitsGroup},
	{id: "fa.banach_algebras.spectrum", label: "Spectrum of an element", gen: genSpectrum},
	{id: "fa.banach_algebras.resolvent", label: "Resolvent set and resolvent", gen: genResolvent},
	{id: "fa.banach_algebras.spectral_radius", label: "Spectral radius formula", gen: genSpectralRadius},
	{id: "fa.banach_algebras.gelfand_transform", label: "Gelfand transform", gen: genGelfandTransform},
	{id: "fa.banach_algebras.characters", label: "Characters and maximal ideals", gen: genCharacters},
	{id: "fa.banach_algebras.functional_calculus", label: "Holomorphic functional calculus", gen: genFunctionalCalculus},
	{id: "fa.banach_algebras.cstar_algebra", label: "C-star algebras", gen: genCStarAlgebra},
	{id: "fa.banach_algebras.gelfand_naimark", label: "Gelfand-Naimark theorem", gen: genGelfandNaimark},

	// Subdomain 3: fa.compact_fredholm
	{id: "fa.compact_fredholm.compact_operators", label: "Compact operators", gen: genCompactOperators},
	{id: "fa.compact_fredholm.finite_rank", label: "Finite-rank approximation", gen: genFiniteRank},
	{id: "fa.compact_fredholm.riesz_schauder", label: "Riesz-Schauder theory", gen: genRieszSchauder},
	{id: "fa.compact_fredholm.essential_spectrum", label: "Essential spectrum", gen: genEssentialSpectrum},
	{id: "fa.compact_fredholm.fredholm_operators", label: "Fredholm operators", gen: genFredholmOperators},
	{id: "fa.compact_fredholm.fredholm_index", label: "Fredholm index", gen: genFredholmIndex},
	{id: "fa.compact_fredholm.hilbert_schmidt", label: "Hilbert-Schmidt operators", gen: genHilbertSchmidt},
	{id: "fa.compact_fredholm.trace_class", label: "Trace-class operators", gen: genTraceClass},
	{id: "fa.compact_fredholm.schatten_classes", label: "Schatten classes", gen: genSchattenClasses},
	{id: "fa.compact_fredholm.compact_svd", label: "Singular value decomposition of compact operators", gen: genCompactSVD},

	// Subdomain 4: fa.spectral_theory
	{id: "fa.spectral_theory.adjoint_operator", label: "Adjoint operators", gen: genAdjointOperator},
	{id: "fa.spectral_theory.self_adjoint", label: "Self-adjoint operators", gen: genSelfAdjoint},
	{id: "fa.spectral_theory.normal_operators", label: "Normal operators", gen: genNormalOperators},
	{id: "fa.spectral_theory.unitary_operators", label: "Unitary operators", gen: genUnitaryOperators},
	{id: "fa.spectral_theory.symmetric_domain", label: "Symmetric operators and domain conditions", gen: genSymmetricDomain},
	{id: "fa.spectral_theory.spectral_self_adjoint", label: "Spectral theorem for bounded self-adjoint operators", gen: genSpectralSelfAdjoint},
	{id: "fa.spectral_theory.spectral_normal", label: "Spectral theorem for normal operators", gen: genSpectralNormal},
	{id: "fa.spectral_theory.projection_valued", label: "Projection-valued measures", gen: genProjectionValued},
	{id: "fa.spectral_theory.unbounded_operators", label: "Unbounded operators", gen: genUnboundedOperators},
	{id: "fa.spectral_theory.stone_theorem", label: "Stone's theorem", gen: genStoneTheorem},

	// Subdomain 5: fa.distributions_sobolev
	{id: "fa.distributions_sobolev.test_functions", label: "Test functions", gen: genTestFunctions},
	{id: "fa.distributions_sobolev.distributions", label: "Distributions", gen: genDistributions},
	{id: "fa.distributions_sobolev.distributional_derivative", label: "Distributional derivatives", gen: genDistributionalDerivative},
	{id: "fa.distributions_sobolev.tempered_distributions", label: "Tempered distributions", gen: genTemperedDistributions},
	{id: "fa.distributions_sobolev.fourier_tempered", label: "Fourier transform of tempered distributions", gen: genFourierTempered},
	{id: "fa.distributions_sobolev.sobolev_spaces", label: "Sobolev spaces on domains", gen: genSobolevSpaces},
	{id: "fa.distributions_sobolev.sobolev_embedding", label: "Sobolev embedding theorem", gen: genSobolevEmbedding},
	{id: "fa.distributions_sobolev.rellich_kondrachov", label: "Rellich-Kondrachov theorem", gen: genRellichKondrachov},
	{id: "fa.distributions_sobolev.lax_milgram", label: "Lax-Milgram theorem", gen: genLaxMilgram},
	{id: "fa.distributions_sobolev.semigroups_hille_yosida", label: "Strongly continuous semigroups and Hille-Yosida", gen: genSemigroupsHilleYosida},
}

// Register binds all 50 Functional Analysis generators to reg.
func Register(reg *generator.Registry) {
	for i := range faConcepts {
		g := &faConcepts[i]
		reg.Register(g.id, g)
	}
}

func (g *faGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	p := g.gen(kp)
	p.KPOrdinal = kp
	p.GradingType = "numeric"
	if p.Facts == nil {
		p.Facts = map[string]string{}
	}
	p.Facts["concept"] = g.id
	p.Facts["kp"] = strconv.Itoa(kp)
	p.Facts["answer"] = p.Answer
	return p
}

type faMeta struct {
	unit           string
	dimension      string
	signConvention string
	coordinates    string
	modelValidity  string
	limitingCase   string
}

func defaultMeta() faMeta {
	return faMeta{
		unit:           "dimensionless scalar",
		dimension:      "1",
		signConvention: "standard signed real arithmetic with the formula stated in the stem",
		coordinates:    "explicit finite-dimensional or diagonal coordinates stated in the stem",
		modelValidity:  "finite-dimensional or explicit diagonal model under the exact hypotheses in the stem",
		limitingCase:   "parameters on the excluded boundary are not generated",
	}
}

func mkProblem(kind string, kp int, question, answer, explanation string, params map[string]int) generator.Problem {
	meta := defaultMeta()
	facts := map[string]string{
		"kind":            kind,
		"answer":          answer,
		"unit":            meta.unit,
		"dimension":       meta.dimension,
		"sign_convention": meta.signConvention,
		"coordinates":     meta.coordinates,
		"model_validity":  meta.modelValidity,
		"limiting_case":   meta.limitingCase,
	}
	for k, v := range params {
		facts[k] = strconv.Itoa(v)
	}
	return generator.Problem{
		Question:    question,
		Answer:      answer,
		Explanation: explanation,
		Facts:       facts,
		KPOrdinal:   kp,
		GradingType: "numeric",
	}
}

func limit(lo, hi int) int {
	if hi < lo {
		lo, hi = hi, lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func pickInt(vals []int) int {
	return vals[rand.Intn(len(vals))]
}

func ipow(base, exp int) int {
	out := 1
	for i := 0; i < exp; i++ {
		out *= base
	}
	return out
}

func choose(n, k int) int {
	if k < 0 || k > n {
		return 0
	}
	if k > n-k {
		k = n - k
	}
	out := 1
	for i := 0; i < k; i++ {
		out = out * (n - i) / (i + 1)
	}
	return out
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func maxAbs(a, b int) int {
	return maxInt(absInt(a), absInt(b))
}

func maxAbs3(a, b, c int) int {
	return maxInt(maxInt(absInt(a), absInt(b)), absInt(c))
}

func round2(x float64) float64 {
	r := math.Round(x*100) / 100
	if math.Abs(r) < 0.005 {
		return 0
	}
	return r
}

func fmt2(x float64) string {
	return fmt.Sprintf("%.2f", round2(x))
}

func iabs(x int) int { return absInt(x) }

// pythagoreanLegs returns a nonzero signed leg pair (a,b) with integer hypotenuse h.
func pythagoreanLegs() (int, int, int) {
	triples := [][2]int{
		{3, 4}, {6, 8}, {5, 12}, {8, 15}, {7, 24},
		{9, 12}, {12, 16}, {20, 21}, {9, 40}, {12, 35},
		{11, 60}, {13, 84}, {16, 63}, {28, 45}, {33, 56},
		{36, 77}, {39, 80}, {48, 55}, {65, 72}, {15, 112},
	}
	t := triples[rand.Intn(len(triples))]
	a, b := t[0], t[1]
	if rand.Intn(2) == 0 {
		a = -a
	}
	if rand.Intn(2) == 0 {
		b = -b
	}
	h := int(math.Round(math.Sqrt(float64(a*a + b*b))))
	return a, b, h
}
