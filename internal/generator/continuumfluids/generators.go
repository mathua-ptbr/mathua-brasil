// Package continuumfluids generates concept-specific continuum mechanics and
// fluid dynamics problems for the 50 concepts and 150 knowledge points in the
// continuum_fluid_mechanics domain. Every family computes a dimensional
// quantity with explicit SI or stated engineering units, metadata describing
// the physical regime and a complete answer key stored in Facts.
package continuumfluids

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

type kpFunc func(cid string, kp int) generator.Problem

type waveGen struct {
	id    string
	label string
	kps   [3]kpFunc
}

type fluidMeta struct {
	unit           string
	dimension      string
	signConvention string
	coordinates    string
	modelValidity  string
	limitingCase   string
}

func meta(unit, dim, sign, coords, validity, lim string) fluidMeta {
	return fluidMeta{unit: unit, dimension: dim, signConvention: sign, coordinates: coords, modelValidity: validity, limitingCase: lim}
}

var waveConcepts = []waveGen{
	// Subdomain 1: fluids.kinematics
	{id: "fluids.kin.continuum_hypothesis", label: "Hipótese do contínuo e número de Knudsen", kps: [3]kpFunc{genContinuumKP1, genContinuumKP2, genContinuumKP3}},
	{id: "fluids.kin.lagrangian_eulerian", label: "Descrições lagrangiana e euleriana do escoamento", kps: [3]kpFunc{genLagEulerKP1, genLagEulerKP2, genLagEulerKP3}},
	{id: "fluids.kin.material_derivative", label: "Derivada material e aceleração convectiva", kps: [3]kpFunc{genMaterialKP1, genMaterialKP2, genMaterialKP3}},
	{id: "fluids.kin.streamlines_pathlines", label: "Linhas de corrente, trajetórias e linhas de emissão", kps: [3]kpFunc{genStreamlineKP1, genStreamlineKP2, genStreamlineKP3}},
	{id: "fluids.kin.deformation_gradient", label: "Gradiente de deformação e variação de volume pelo jacobiano", kps: [3]kpFunc{genDeformationKP1, genDeformationKP2, genDeformationKP3}},
	{id: "fluids.kin.strain_tensors", label: "Tensores de deformação finita e infinitesimal", kps: [3]kpFunc{genStrainKP1, genStrainKP2, genStrainKP3}},
	{id: "fluids.kin.rate_of_strain", label: "Gradiente de velocidade, taxa de deformação e tensor de rotação", kps: [3]kpFunc{genRateStrainKP1, genRateStrainKP2, genRateStrainKP3}},
	{id: "fluids.kin.vorticity", label: "Campo de vorticidade e escoamento irrotacional", kps: [3]kpFunc{genVorticityKP1, genVorticityKP2, genVorticityKP3}},
	{id: "fluids.kin.circulation", label: "Circulação de fluido e teorema de Stokes", kps: [3]kpFunc{genCirculationKP1, genCirculationKP2, genCirculationKP3}},
	{id: "fluids.kin.stream_function", label: "Função corrente incompressível em duas dimensões", kps: [3]kpFunc{genStreamFunctionKP1, genStreamFunctionKP2, genStreamFunctionKP3}},

	// Subdomain 2: fluids.conservation
	{id: "fluids.cons.reynolds_transport", label: "Teorema de transporte de Reynolds", kps: [3]kpFunc{genReynoldsTransportKP1, genReynoldsTransportKP2, genReynoldsTransportKP3}},
	{id: "fluids.cons.mass_continuity", label: "Equação da continuidade para conservação de massa", kps: [3]kpFunc{genMassContinuityKP1, genMassContinuityKP2, genMassContinuityKP3}},
	{id: "fluids.cons.cauchy_stress", label: "Vetor de tração e tensor de tensões de Cauchy", kps: [3]kpFunc{genCauchyStressKP1, genCauchyStressKP2, genCauchyStressKP3}},
	{id: "fluids.cons.cauchy_momentum", label: "Equação de movimento de Cauchy", kps: [3]kpFunc{genCauchyMomentumKP1, genCauchyMomentumKP2, genCauchyMomentumKP3}},
	{id: "fluids.cons.angular_symmetry", label: "Balanço de momento angular e simetria das tensões", kps: [3]kpFunc{genAngularSymKP1, genAngularSymKP2, genAngularSymKP3}},
	{id: "fluids.cons.principal_stresses", label: "Tensões principais e invariantes de tensão", kps: [3]kpFunc{genPrincipalStressKP1, genPrincipalStressKP2, genPrincipalStressKP3}},
	{id: "fluids.cons.hydrostatics", label: "Equilíbrio hidrostático e empuxo", kps: [3]kpFunc{genHydrostaticsKP1, genHydrostaticsKP2, genHydrostaticsKP3}},
	{id: "fluids.cons.energy_balance", label: "Energia interna do contínuo e dissipação viscosa", kps: [3]kpFunc{genEnergyBalanceKP1, genEnergyBalanceKP2, genEnergyBalanceKP3}},
	{id: "fluids.cons.constitutive_objectivity", label: "Modelagem constitutiva e indiferença à referência", kps: [3]kpFunc{genObjectivityKP1, genObjectivityKP2, genObjectivityKP3}},
	{id: "fluids.cons.surface_tension", label: "Tensão superficial e salto de Young-Laplace", kps: [3]kpFunc{genSurfaceTensionKP1, genSurfaceTensionKP2, genSurfaceTensionKP3}},

	// Subdomain 3: fluids.elasticity
	{id: "fluids.elas.hookes_law", label: "Elasticidade linear isotrópica e lei de Hooke", kps: [3]kpFunc{genHookeKP1, genHookeKP2, genHookeKP3}},
	{id: "fluids.elas.lame_moduli", label: "Parâmetros de Lamé, módulo de Young e coeficiente de Poisson", kps: [3]kpFunc{genLameKP1, genLameKP2, genLameKP3}},
	{id: "fluids.elas.navier_cauchy", label: "Equações de Navier-Cauchy da elastodinâmica", kps: [3]kpFunc{genNavierCauchyKP1, genNavierCauchyKP2, genNavierCauchyKP3}},
	{id: "fluids.elas.compatibility", label: "Condições de compatibilidade de deformação de Saint-Venant", kps: [3]kpFunc{genCompatibilityKP1, genCompatibilityKP2, genCompatibilityKP3}},
	{id: "fluids.elas.airy_stress", label: "Tensão plana, deformação plana e função de tensão de Airy", kps: [3]kpFunc{genAiryKP1, genAiryKP2, genAiryKP3}},
	{id: "fluids.elas.euler_bernoulli_beam", label: "Flexão de vigas de Euler-Bernoulli", kps: [3]kpFunc{genBeamKP1, genBeamKP2, genBeamKP3}},
	{id: "fluids.elas.saint_venant_torsion", label: "Torção elástica de eixos e função de tensão de Prandtl", kps: [3]kpFunc{genTorsionKP1, genTorsionKP2, genTorsionKP3}},
	{id: "fluids.elas.strain_energy", label: "Energia de deformação elástica e reciprocidade de Betti", kps: [3]kpFunc{genStrainEnergyKP1, genStrainEnergyKP2, genStrainEnergyKP3}},
	{id: "fluids.elas.elastic_waves", label: "Ondas P longitudinais e ondas S transversais", kps: [3]kpFunc{genElasticWavesKP1, genElasticWavesKP2, genElasticWavesKP3}},
	{id: "fluids.elas.buckling_euler", label: "Instabilidade elástica e flambagem de coluna de Euler", kps: [3]kpFunc{genBucklingKP1, genBucklingKP2, genBucklingKP3}},

	// Subdomain 4: fluids.inviscid_viscous
	{id: "fluids.iv.euler_equations", label: "Escoamento invíscido e as equações de Euler", kps: [3]kpFunc{genEulerKP1, genEulerKP2, genEulerKP3}},
	{id: "fluids.iv.bernoulli", label: "Equação de Bernoulli ao longo de linhas de corrente", kps: [3]kpFunc{genBernoulliKP1, genBernoulliKP2, genBernoulliKP3}},
	{id: "fluids.iv.kelvin_circulation", label: "Teorema da circulação de Kelvin e vorticidade de Helmholtz", kps: [3]kpFunc{genKelvinKP1, genKelvinKP2, genKelvinKP3}},
	{id: "fluids.iv.potential_flow", label: "Potenciais de velocidade e escoamento de Laplace", kps: [3]kpFunc{genPotentialKP1, genPotentialKP2, genPotentialKP3}},
	{id: "fluids.iv.complex_potential", label: "Potenciais complexos e mapeamento conforme de aerofólios", kps: [3]kpFunc{genComplexPotentialKP1, genComplexPotentialKP2, genComplexPotentialKP3}},
	{id: "fluids.iv.kutta_joukowski", label: "Circulação e o teorema da sustentação de Kutta-Joukowski", kps: [3]kpFunc{genKuttaKP1, genKuttaKP2, genKuttaKP3}},
	{id: "fluids.iv.navier_stokes", label: "Fluidos newtonianos e as equações de Navier-Stokes", kps: [3]kpFunc{genNavierStokesKP1, genNavierStokesKP2, genNavierStokesKP3}},
	{id: "fluids.iv.couette_poiseuille", label: "Soluções viscosas exatas: escoamentos de Couette e de Poiseuille", kps: [3]kpFunc{genCouettePoiseuilleKP1, genCouettePoiseuilleKP2, genCouettePoiseuilleKP3}},
	{id: "fluids.iv.vorticity_transport", label: "Transporte de vorticidade, estiramento e difusão viscosa", kps: [3]kpFunc{genVorticityTransportKP1, genVorticityTransportKP2, genVorticityTransportKP3}},
	{id: "fluids.iv.stokes_creeping", label: "Escoamento de Stokes a baixo Reynolds e arrasto de Stokes", kps: [3]kpFunc{genStokesKP1, genStokesKP2, genStokesKP3}},

	// Subdomain 5: fluids.boundary_turbulence
	{id: "fluids.bt.buckingham_pi", label: "Análise dimensional e teorema Pi de Buckingham", kps: [3]kpFunc{genBuckinghamKP1, genBuckinghamKP2, genBuckinghamKP3}},
	{id: "fluids.bt.reynolds_mach_froude", label: "Números de similaridade de Reynolds, Mach e Froude", kps: [3]kpFunc{genSimilarityKP1, genSimilarityKP2, genSimilarityKP3}},
	{id: "fluids.bt.prandtl_boundary_layer", label: "Aproximação da camada limite de Prandtl", kps: [3]kpFunc{genPrandtlKP1, genPrandtlKP2, genPrandtlKP3}},
	{id: "fluids.bt.blasius_solution", label: "Solução de similaridade de Blasius para placa plana", kps: [3]kpFunc{genBlasiusKP1, genBlasiusKP2, genBlasiusKP3}},
	{id: "fluids.bt.separation_drag", label: "Gradientes adversos de pressão e separação do escoamento", kps: [3]kpFunc{genSeparationKP1, genSeparationKP2, genSeparationKP3}},
	{id: "fluids.bt.hydrodynamic_stability", label: "Estabilidade hidrodinâmica linear: Rayleigh e Orr-Sommerfeld", kps: [3]kpFunc{genStabilityKP1, genStabilityKP2, genStabilityKP3}},
	{id: "fluids.bt.compressible_isentropic", label: "Dinâmica de gases compressíveis e velocidade do som", kps: [3]kpFunc{genCompressibleKP1, genCompressibleKP2, genCompressibleKP3}},
	{id: "fluids.bt.normal_shocks", label: "Relações de salto de Rankine-Hugoniot e choques normais", kps: [3]kpFunc{genShocksKP1, genShocksKP2, genShocksKP3}},
	{id: "fluids.bt.reynolds_averaging", label: "Decomposição de Reynolds e tensão de Reynolds", kps: [3]kpFunc{genReynoldsAvgKP1, genReynoldsAvgKP2, genReynoldsAvgKP3}},
	{id: "fluids.bt.kolmogorov_cascade", label: "Cascata de energia e escala de Kolmogorov", kps: [3]kpFunc{genKolmogorovKP1, genKolmogorovKP2, genKolmogorovKP3}},
}

func (g *waveGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	p := g.kps[kp-1](g.id, kp)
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

// Register binds all 50 continuum fluid mechanics generators to reg.
func Register(reg *generator.Registry) {
	for i := range waveConcepts {
		g := &waveConcepts[i]
		reg.Register(g.id, g)
	}
}

func limit(lo, hi int) int {
	if hi <= lo {
		return lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func pickInt(vals []int) int {
	return vals[rand.Intn(len(vals))]
}

func roundTo(x float64, places int) float64 {
	p := math.Pow(10, float64(places))
	r := math.Round(x*p) / p
	if r == 0 {
		r = 0
	}
	return r
}

func fmt2(x float64) string { return fmt.Sprintf("%.2f", roundTo(x, 2)) }
func fmt3(x float64) string { return fmt.Sprintf("%.3f", roundTo(x, 3)) }
func fmt4(x float64) string { return fmt.Sprintf("%.4f", roundTo(x, 4)) }

func mkProblem(cid, kind string, kp int, question, answer, explanation string, m fluidMeta, inputs map[string]string) generator.Problem {
	facts := map[string]string{
		"concept":         cid,
		"kp":              strconv.Itoa(kp),
		"kind":            kind,
		"answer":          answer,
		"unit":            m.unit,
		"dimension":       m.dimension,
		"sign_convention": m.signConvention,
		"coordinates":     m.coordinates,
		"model_validity":  m.modelValidity,
		"limiting_case":   m.limitingCase,
	}
	for k, v := range inputs {
		facts[k] = v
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
