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
	{id: "fa.topological_vs.locally_convex", label: "Espaços localmente convexos", gen: genLocallyConvex},
	{id: "fa.topological_vs.seminorms", label: "Seminormas e gauges", gen: genSeminorms},
	{id: "fa.topological_vs.frechet", label: "Espaços de Fréchet", gen: genFrechet},
	{id: "fa.topological_vs.dual_pairs", label: "Pares duais", gen: genDualPairs},
	{id: "fa.topological_vs.weak_topology", label: "Topologia fraca", gen: genWeakTopology},
	{id: "fa.topological_vs.weak_star_topology", label: "Topologia fraca-*", gen: genWeakStarTopology},
	{id: "fa.topological_vs.alaoglu", label: "Teorema de Banach-Alaoglu", gen: genAlaoglu},
	{id: "fa.topological_vs.krein_milman", label: "Teorema de Krein-Milman", gen: genKreinMilman},
	{id: "fa.topological_vs.extreme_points", label: "Pontos extremos e faces", gen: genExtremePoints},
	{id: "fa.topological_vs.reflexive", label: "Espaços de Banach reflexivos", gen: genReflexive},

	// Subdomain 2: fa.banach_algebras
	{id: "fa.banach_algebras.banach_algebra", label: "Álgebras de Banach", gen: genBanachAlgebra},
	{id: "fa.banach_algebras.units_group", label: "Grupo invertível de uma álgebra de Banach", gen: genUnitsGroup},
	{id: "fa.banach_algebras.spectrum", label: "Espectro de um elemento", gen: genSpectrum},
	{id: "fa.banach_algebras.resolvent", label: "Conjunto resolvente e resolvente", gen: genResolvent},
	{id: "fa.banach_algebras.spectral_radius", label: "Fórmula do raio espectral", gen: genSpectralRadius},
	{id: "fa.banach_algebras.gelfand_transform", label: "Transformada de Gelfand", gen: genGelfandTransform},
	{id: "fa.banach_algebras.characters", label: "Caracteres e ideais maximais", gen: genCharacters},
	{id: "fa.banach_algebras.functional_calculus", label: "Cálculo funcional holomorfo", gen: genFunctionalCalculus},
	{id: "fa.banach_algebras.cstar_algebra", label: "Álgebras C-*", gen: genCStarAlgebra},
	{id: "fa.banach_algebras.gelfand_naimark", label: "Teorema de Gelfand-Naimark", gen: genGelfandNaimark},

	// Subdomain 3: fa.compact_fredholm
	{id: "fa.compact_fredholm.compact_operators", label: "Operadores compactos", gen: genCompactOperators},
	{id: "fa.compact_fredholm.finite_rank", label: "Aproximação de posto finito", gen: genFiniteRank},
	{id: "fa.compact_fredholm.riesz_schauder", label: "Teoria de Riesz-Schauder", gen: genRieszSchauder},
	{id: "fa.compact_fredholm.essential_spectrum", label: "Espectro essencial", gen: genEssentialSpectrum},
	{id: "fa.compact_fredholm.fredholm_operators", label: "Operadores de Fredholm", gen: genFredholmOperators},
	{id: "fa.compact_fredholm.fredholm_index", label: "Índice de Fredholm", gen: genFredholmIndex},
	{id: "fa.compact_fredholm.hilbert_schmidt", label: "Operadores de Hilbert-Schmidt", gen: genHilbertSchmidt},
	{id: "fa.compact_fredholm.trace_class", label: "Operadores de classe traço", gen: genTraceClass},
	{id: "fa.compact_fredholm.schatten_classes", label: "Classes de Schatten", gen: genSchattenClasses},
	{id: "fa.compact_fredholm.compact_svd", label: "Decomposição em valores singulares de operadores compactos", gen: genCompactSVD},

	// Subdomain 4: fa.spectral_theory
	{id: "fa.spectral_theory.adjoint_operator", label: "Operadores adjuntos", gen: genAdjointOperator},
	{id: "fa.spectral_theory.self_adjoint", label: "Operadores autoadjuntos", gen: genSelfAdjoint},
	{id: "fa.spectral_theory.normal_operators", label: "Operadores normais", gen: genNormalOperators},
	{id: "fa.spectral_theory.unitary_operators", label: "Operadores unitários", gen: genUnitaryOperators},
	{id: "fa.spectral_theory.symmetric_domain", label: "Operadores simétricos e condições de domínio", gen: genSymmetricDomain},
	{id: "fa.spectral_theory.spectral_self_adjoint", label: "Teorema espectral para operadores autoadjuntos limitados", gen: genSpectralSelfAdjoint},
	{id: "fa.spectral_theory.spectral_normal", label: "Teorema espectral para operadores normais", gen: genSpectralNormal},
	{id: "fa.spectral_theory.projection_valued", label: "Medidas a valores de projeção", gen: genProjectionValued},
	{id: "fa.spectral_theory.unbounded_operators", label: "Operadores ilimitados", gen: genUnboundedOperators},
	{id: "fa.spectral_theory.stone_theorem", label: "Teorema de Stone", gen: genStoneTheorem},

	// Subdomain 5: fa.distributions_sobolev
	{id: "fa.distributions_sobolev.test_functions", label: "Funções teste", gen: genTestFunctions},
	{id: "fa.distributions_sobolev.distributions", label: "Distributions", gen: genDistributions},
	{id: "fa.distributions_sobolev.distributional_derivative", label: "Derivadas distribucionais", gen: genDistributionalDerivative},
	{id: "fa.distributions_sobolev.tempered_distributions", label: "Distribuições temperadas", gen: genTemperedDistributions},
	{id: "fa.distributions_sobolev.fourier_tempered", label: "Transformada de Fourier de distribuições temperadas", gen: genFourierTempered},
	{id: "fa.distributions_sobolev.sobolev_spaces", label: "Espaços de Sobolev em domínios", gen: genSobolevSpaces},
	{id: "fa.distributions_sobolev.sobolev_embedding", label: "Teorema de imersão de Sobolev", gen: genSobolevEmbedding},
	{id: "fa.distributions_sobolev.rellich_kondrachov", label: "Teorema de Rellich-Kondrachov", gen: genRellichKondrachov},
	{id: "fa.distributions_sobolev.lax_milgram", label: "Teorema de Lax-Milgram", gen: genLaxMilgram},
	{id: "fa.distributions_sobolev.semigroups_hille_yosida", label: "Semigrupos fortemente contínuos e Hille-Yosida", gen: genSemigroupsHilleYosida},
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
		unit:           "escalar adimensional",
		dimension:      "1",
		signConvention: "aritmética real com sinal padrão com a fórmula enunciada no enunciado",
		coordinates:    "coordenadas explícitas de dimensão finita ou diagonais enunciadas no enunciado",
		modelValidity:  "modelo diagonal de dimensão finita ou explícito sob as hipóteses exatas do enunciado",
		limitingCase:   "parâmetros na fronteira excluída não são gerados",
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
