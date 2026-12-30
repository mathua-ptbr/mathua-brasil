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
	{id: "fluids.kin.continuum_hypothesis", label: "Continuum hypothesis and Knudsen number", kps: [3]kpFunc{genContinuumKP1, genContinuumKP2, genContinuumKP3}},
	{id: "fluids.kin.lagrangian_eulerian", label: "Lagrangian and Eulerian flow descriptions", kps: [3]kpFunc{genLagEulerKP1, genLagEulerKP2, genLagEulerKP3}},
	{id: "fluids.kin.material_derivative", label: "Material derivative and convective acceleration", kps: [3]kpFunc{genMaterialKP1, genMaterialKP2, genMaterialKP3}},
	{id: "fluids.kin.streamlines_pathlines", label: "Streamlines, pathlines and streaklines", kps: [3]kpFunc{genStreamlineKP1, genStreamlineKP2, genStreamlineKP3}},
	{id: "fluids.kin.deformation_gradient", label: "Deformation gradient and Jacobian volume change", kps: [3]kpFunc{genDeformationKP1, genDeformationKP2, genDeformationKP3}},
	{id: "fluids.kin.strain_tensors", label: "Finite and infinitesimal strain tensors", kps: [3]kpFunc{genStrainKP1, genStrainKP2, genStrainKP3}},
	{id: "fluids.kin.rate_of_strain", label: "Velocity gradient, rate of strain and spin tensor", kps: [3]kpFunc{genRateStrainKP1, genRateStrainKP2, genRateStrainKP3}},
	{id: "fluids.kin.vorticity", label: "Vorticity field and irrotational flow", kps: [3]kpFunc{genVorticityKP1, genVorticityKP2, genVorticityKP3}},
	{id: "fluids.kin.circulation", label: "Fluid circulation and Stokes' theorem", kps: [3]kpFunc{genCirculationKP1, genCirculationKP2, genCirculationKP3}},
	{id: "fluids.kin.stream_function", label: "Incompressible stream function in two dimensions", kps: [3]kpFunc{genStreamFunctionKP1, genStreamFunctionKP2, genStreamFunctionKP3}},

	// Subdomain 2: fluids.conservation
	{id: "fluids.cons.reynolds_transport", label: "Reynolds transport theorem", kps: [3]kpFunc{genReynoldsTransportKP1, genReynoldsTransportKP2, genReynoldsTransportKP3}},
	{id: "fluids.cons.mass_continuity", label: "Continuity equation for mass conservation", kps: [3]kpFunc{genMassContinuityKP1, genMassContinuityKP2, genMassContinuityKP3}},
	{id: "fluids.cons.cauchy_stress", label: "Traction vector and Cauchy stress tensor", kps: [3]kpFunc{genCauchyStressKP1, genCauchyStressKP2, genCauchyStressKP3}},
	{id: "fluids.cons.cauchy_momentum", label: "Cauchy momentum equation", kps: [3]kpFunc{genCauchyMomentumKP1, genCauchyMomentumKP2, genCauchyMomentumKP3}},
	{id: "fluids.cons.angular_symmetry", label: "Angular momentum balance and stress symmetry", kps: [3]kpFunc{genAngularSymKP1, genAngularSymKP2, genAngularSymKP3}},
	{id: "fluids.cons.principal_stresses", label: "Principal stresses and stress invariants", kps: [3]kpFunc{genPrincipalStressKP1, genPrincipalStressKP2, genPrincipalStressKP3}},
	{id: "fluids.cons.hydrostatics", label: "Hydrostatic equilibrium and buoyancy", kps: [3]kpFunc{genHydrostaticsKP1, genHydrostaticsKP2, genHydrostaticsKP3}},
	{id: "fluids.cons.energy_balance", label: "Continuum internal energy and viscous dissipation", kps: [3]kpFunc{genEnergyBalanceKP1, genEnergyBalanceKP2, genEnergyBalanceKP3}},
	{id: "fluids.cons.constitutive_objectivity", label: "Constitutive modeling and frame indifference", kps: [3]kpFunc{genObjectivityKP1, genObjectivityKP2, genObjectivityKP3}},
	{id: "fluids.cons.surface_tension", label: "Surface tension and Young-Laplace jump", kps: [3]kpFunc{genSurfaceTensionKP1, genSurfaceTensionKP2, genSurfaceTensionKP3}},

	// Subdomain 3: fluids.elasticity
	{id: "fluids.elas.hookes_law", label: "Isotropic linear elasticity and Hooke's law", kps: [3]kpFunc{genHookeKP1, genHookeKP2, genHookeKP3}},
	{id: "fluids.elas.lame_moduli", label: "Lame parameters, Young's modulus and Poisson's ratio", kps: [3]kpFunc{genLameKP1, genLameKP2, genLameKP3}},
	{id: "fluids.elas.navier_cauchy", label: "Navier-Cauchy equations of elastodynamics", kps: [3]kpFunc{genNavierCauchyKP1, genNavierCauchyKP2, genNavierCauchyKP3}},
	{id: "fluids.elas.compatibility", label: "Saint-Venant strain compatibility conditions", kps: [3]kpFunc{genCompatibilityKP1, genCompatibilityKP2, genCompatibilityKP3}},
	{id: "fluids.elas.airy_stress", label: "Plane stress, plane strain and Airy stress function", kps: [3]kpFunc{genAiryKP1, genAiryKP2, genAiryKP3}},
	{id: "fluids.elas.euler_bernoulli_beam", label: "Euler-Bernoulli beam bending", kps: [3]kpFunc{genBeamKP1, genBeamKP2, genBeamKP3}},
	{id: "fluids.elas.saint_venant_torsion", label: "Elastic torsion of shafts and Prandtl stress function", kps: [3]kpFunc{genTorsionKP1, genTorsionKP2, genTorsionKP3}},
	{id: "fluids.elas.strain_energy", label: "Elastic strain energy and Betti reciprocity", kps: [3]kpFunc{genStrainEnergyKP1, genStrainEnergyKP2, genStrainEnergyKP3}},
	{id: "fluids.elas.elastic_waves", label: "Longitudinal P-waves and transverse S-waves", kps: [3]kpFunc{genElasticWavesKP1, genElasticWavesKP2, genElasticWavesKP3}},
	{id: "fluids.elas.buckling_euler", label: "Elastic instability and Euler column buckling", kps: [3]kpFunc{genBucklingKP1, genBucklingKP2, genBucklingKP3}},

	// Subdomain 4: fluids.inviscid_viscous
	{id: "fluids.iv.euler_equations", label: "Inviscid flow and the Euler equations", kps: [3]kpFunc{genEulerKP1, genEulerKP2, genEulerKP3}},
	{id: "fluids.iv.bernoulli", label: "Bernoulli's equation along streamlines", kps: [3]kpFunc{genBernoulliKP1, genBernoulliKP2, genBernoulliKP3}},
	{id: "fluids.iv.kelvin_circulation", label: "Kelvin's circulation theorem and Helmholtz vorticity", kps: [3]kpFunc{genKelvinKP1, genKelvinKP2, genKelvinKP3}},
	{id: "fluids.iv.potential_flow", label: "Velocity potentials and Laplace flow", kps: [3]kpFunc{genPotentialKP1, genPotentialKP2, genPotentialKP3}},
	{id: "fluids.iv.complex_potential", label: "Complex potentials and conformal airfoil mapping", kps: [3]kpFunc{genComplexPotentialKP1, genComplexPotentialKP2, genComplexPotentialKP3}},
	{id: "fluids.iv.kutta_joukowski", label: "Circulation and the Kutta-Joukowski lift theorem", kps: [3]kpFunc{genKuttaKP1, genKuttaKP2, genKuttaKP3}},
	{id: "fluids.iv.navier_stokes", label: "Newtonian fluids and the Navier-Stokes equations", kps: [3]kpFunc{genNavierStokesKP1, genNavierStokesKP2, genNavierStokesKP3}},
	{id: "fluids.iv.couette_poiseuille", label: "Exact viscous solutions: Couette and Poiseuille flows", kps: [3]kpFunc{genCouettePoiseuilleKP1, genCouettePoiseuilleKP2, genCouettePoiseuilleKP3}},
	{id: "fluids.iv.vorticity_transport", label: "Vorticity transport, stretching and viscous diffusion", kps: [3]kpFunc{genVorticityTransportKP1, genVorticityTransportKP2, genVorticityTransportKP3}},
	{id: "fluids.iv.stokes_creeping", label: "Low-Reynolds Stokes flow and Stokes drag", kps: [3]kpFunc{genStokesKP1, genStokesKP2, genStokesKP3}},

	// Subdomain 5: fluids.boundary_turbulence
	{id: "fluids.bt.buckingham_pi", label: "Dimensional analysis and Buckingham Pi theorem", kps: [3]kpFunc{genBuckinghamKP1, genBuckinghamKP2, genBuckinghamKP3}},
	{id: "fluids.bt.reynolds_mach_froude", label: "Reynolds, Mach and Froude similarity numbers", kps: [3]kpFunc{genSimilarityKP1, genSimilarityKP2, genSimilarityKP3}},
	{id: "fluids.bt.prandtl_boundary_layer", label: "Prandtl boundary-layer approximation", kps: [3]kpFunc{genPrandtlKP1, genPrandtlKP2, genPrandtlKP3}},
	{id: "fluids.bt.blasius_solution", label: "Blasius flat-plate similarity solution", kps: [3]kpFunc{genBlasiusKP1, genBlasiusKP2, genBlasiusKP3}},
	{id: "fluids.bt.separation_drag", label: "Adverse pressure gradients and flow separation", kps: [3]kpFunc{genSeparationKP1, genSeparationKP2, genSeparationKP3}},
	{id: "fluids.bt.hydrodynamic_stability", label: "Linear hydrodynamic stability: Rayleigh and Orr-Sommerfeld", kps: [3]kpFunc{genStabilityKP1, genStabilityKP2, genStabilityKP3}},
	{id: "fluids.bt.compressible_isentropic", label: "Compressible gas dynamics and sound speed", kps: [3]kpFunc{genCompressibleKP1, genCompressibleKP2, genCompressibleKP3}},
	{id: "fluids.bt.normal_shocks", label: "Rankine-Hugoniot jump relations and normal shocks", kps: [3]kpFunc{genShocksKP1, genShocksKP2, genShocksKP3}},
	{id: "fluids.bt.reynolds_averaging", label: "Reynolds decomposition and Reynolds stress", kps: [3]kpFunc{genReynoldsAvgKP1, genReynoldsAvgKP2, genReynoldsAvgKP3}},
	{id: "fluids.bt.kolmogorov_cascade", label: "Energy cascade and Kolmogorov scaling", kps: [3]kpFunc{genKolmogorovKP1, genKolmogorovKP2, genKolmogorovKP3}},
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
