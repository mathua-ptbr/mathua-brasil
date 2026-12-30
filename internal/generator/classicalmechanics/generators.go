// Package classicalmechanics generates physics problems for all 50 concepts
// in the classical_mechanics domain (150 concept-specific KP families).
package classicalmechanics

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

type kpFunc func(conceptID string, kp int) generator.Problem

type physicsConcept struct {
	id    string
	label string
	kps   [3]kpFunc
}

type physicsMeta struct {
	unit           string
	dimension      string
	signConvention string
	coordinates    string
	modelValidity  string
	limitingCase   string
}

var domainConcepts = []physicsConcept{
	// Subdomain 1: Kinematics
	{id: "mech.kin.position_velocity", label: "Position, displacement and velocity in mechanics", kps: [3]kpFunc{kinPosDisp, kinPosAvgInstVel, kinPosIntVel}},
	{id: "mech.kin.acceleration_1d", label: "Acceleration and constant-acceleration kinematics", kps: [3]kpFunc{kinAccAvgInst, kinAccConstKin, kinAccTimeless}},
	{id: "mech.kin.projectile_motion", label: "Projectile motion in uniform gravity", kps: [3]kpFunc{kinProjComponents, kinProjRangeHeight, kinProjTrajectory}},
	{id: "mech.kin.circular_motion", label: "Uniform and nonuniform circular motion", kps: [3]kpFunc{kinCircAngular, kinCircCentripetal, kinCircTotalAcc}},
	{id: "mech.kin.polar_velocity", label: "Velocity in polar and cylindrical coordinates", kps: [3]kpFunc{kinPolVelTransverse, kinPolVelSpeed, kinPolVelCartesian}},
	{id: "mech.kin.polar_acceleration", label: "Acceleration in polar and cylindrical coordinates", kps: [3]kpFunc{kinPolAccRadial, kinPolAccTransverse, kinPolAccMag}},
	{id: "mech.kin.relative_velocity", label: "Galilean relative velocity and frames", kps: [3]kpFunc{kinRel1D, kinRelRiver, kinRelFrameAcc}},
	{id: "mech.kin.intrinsic_coords", label: "Tangential and normal acceleration components", kps: [3]kpFunc{kinIntrTangential, kinIntrNormalRadius, kinIntrPlanarCurv}},
	{id: "mech.kin.dimensional_analysis", label: "Dimensional analysis and physical scaling", kps: [3]kpFunc{kinDimExponents, kinDimScaling, kinDimPiGroup}},
	{id: "mech.kin.kinematic_constraints", label: "Kinematic constraints and degrees of freedom", kps: [3]kpFunc{kinConstDOF, kinConstPulleyAcc, kinConstRolling}},

	// Subdomain 2: Newtonian Mechanics
	{id: "mech.newt.first_law", label: "Inertia and Newton's first law", kps: [3]kpFunc{newtFirstForceFree, newtFirstEquilibrant, newtFirstSteadyCruise}},
	{id: "mech.newt.second_law", label: "Newton's second law and equation of motion", kps: [3]kpFunc{newtSecondVectorAcc, newtSecondTimeVarying, newtSecondElevator}},
	{id: "mech.newt.third_law", label: "Action-reaction pairs and Newton's third law", kps: [3]kpFunc{newtThirdCoupledBlocks, newtThirdRecoilAcc, newtThirdStackedNormal}},
	{id: "mech.newt.free_body", label: "Free-body diagrams and force decomposition", kps: [3]kpFunc{newtFBDIncline, newtFBDAngledPull, newtFBDTwoCable}},
	{id: "mech.newt.static_kinetic_friction", label: "Static and kinetic dry friction", kps: [3]kpFunc{newtFricStaticThresh, newtFricKineticSlide, newtFricBrakingStack}},
	{id: "mech.newt.fluid_drag", label: "Linear and quadratic fluid drag", kps: [3]kpFunc{newtDragLinear, newtDragQuadratic, newtDragInstantAcc}},
	{id: "mech.newt.constrained_pulleys", label: "Atwood machines and constrained dynamics", kps: [3]kpFunc{newtAtwoodStandard, newtAtwoodModified, newtAtwoodMovable}},
	{id: "mech.newt.center_of_mass", label: "Center of mass of particle systems", kps: [3]kpFunc{newtCMDiscrete, newtCMRodCutout, newtCMVelocityShift}},
	{id: "mech.newt.particle_systems", label: "Internal forces and many-particle dynamics", kps: [3]kpFunc{newtSysCMAccel, newtSysFragmentLand, newtSysKoenigKE}},
	{id: "mech.newt.equilibrium_statics", label: "Static equilibrium of rigid assemblies", kps: [3]kpFunc{newtStatBeamSupport, newtStatOverhangTip, newtStatLadderFriction}},

	// Subdomain 3: Conservation Laws
	{id: "mech.cons.work_energy", label: "Mechanical work and the work-energy theorem", kps: [3]kpFunc{consWorkConstant, consWorkSpringVar, consWorkEnergySpeed}},
	{id: "mech.cons.power_efficiency", label: "Mechanical power and energy transfer rate", kps: [3]kpFunc{consPowerAvg, consPowerInstFv, consPowerEfficiency}},
	{id: "mech.cons.conservative_forces", label: "Conservative forces and potential energy", kps: [3]kpFunc{consForceWorkDiff, consForcePotEnergy, consForceGradient}},
	{id: "mech.cons.energy_conservation", label: "Conservation of mechanical energy and turning points", kps: [3]kpFunc{consEnergyTrackSpring, consEnergyTurningPt, consEnergyNonCons}},
	{id: "mech.cons.stability_equilibria", label: "Equilibria and potential-energy stability", kps: [3]kpFunc{consStabEquilBarrier, consStabCurvature, consStabSmallOsc}},
	{id: "mech.cons.linear_momentum", label: "Linear momentum and impulse", kps: [3]kpFunc{consMomImpulseForce, consMomRecoil, consMomPulseRebound}},
	{id: "mech.cons.elastic_collisions", label: "Elastic collisions in one and two dimensions", kps: [3]kpFunc{consElastRelVel, consElast1DFormula, consElast2DGlancing}},
	{id: "mech.cons.inelastic_collisions", label: "Inelastic collisions and restitution", kps: [3]kpFunc{consInelastStickLoss, consInelastRestitution, consInelastBallistic}},
	{id: "mech.cons.cm_frame_collisions", label: "Center-of-mass frame collision analysis", kps: [3]kpFunc{consCMTransform, consCMReflectScale, consCMAvailableKE}},
	{id: "mech.cons.rocket_equation", label: "Variable-mass systems and the Tsiolkovsky rocket equation", kps: [3]kpFunc{consRocketThrust, consRocketDeltaV, consRocketGravConveyor}},

	// Subdomain 4: Rotation and Gravitation
	{id: "mech.rot.torque_angmom", label: "Torque and angular momentum of a particle", kps: [3]kpFunc{rotTorqueCross, rotAngMomParticle, rotAngMomConserved}},
	{id: "mech.rot.moment_of_inertia", label: "Moment of inertia and parallel-axis theorem", kps: [3]kpFunc{rotInertiaDiscrete, rotInertiaParallelAxis, rotInertiaPerpAxis}},
	{id: "mech.rot.rolling_motion", label: "Rigid-body rotation and rolling without slipping", kps: [3]kpFunc{rotRollFixedAxis, rotRollEnergySpeed, rotRollInclineAcc}},
	{id: "mech.rot.inertia_tensor", label: "Inertia tensor and principal axes", kps: [3]kpFunc{rotTensorEntries, rotTensorPrincipal, rotTensorEnergy}},
	{id: "mech.rot.euler_equations", label: "Euler equations for rigid-body dynamics", kps: [3]kpFunc{rotEulerSymPrecess, rotEulerFreeAccel, rotEulerBearingTorque}},
	{id: "mech.rot.noninertial_frames", label: "Rotating reference frames and fictitious forces", kps: [3]kpFunc{rotNonInertCentrifugal, rotNonInertCoriolisEuler, rotNonInertEffPot}},
	{id: "mech.rot.coriolis_effects", label: "Coriolis deflection and Foucault motion", kps: [3]kpFunc{rotCorHorizDeflect, rotCorDropEast, rotCorFoucault}},
	{id: "mech.rot.newton_gravitation", label: "Newtonian gravitation and Gauss's law for gravity", kps: [3]kpFunc{rotGravInverseSq, rotGravGaussInside, rotGravEscapeSpeed}},
	{id: "mech.rot.central_force", label: "Central-force reduction and effective potential", kps: [3]kpFunc{rotCentralReducedMass, rotCentralEffPot, rotCentralStability}},
	{id: "mech.rot.kepler_orbits", label: "Kepler's laws and orbital mechanics", kps: [3]kpFunc{rotKeplerThirdLaw, rotKeplerVisViva, rotKeplerApsidesHohmann}},

	// Subdomain 5: Oscillations, Analytical Mechanics and Special Relativity
	{id: "mech.osc.simple_harmonic", label: "Simple harmonic oscillator dynamics", kps: [3]kpFunc{oscSHMKinematics, oscSHMEnergy, oscSHMPendulum}},
	{id: "mech.osc.damped_oscillator", label: "Damped harmonic oscillators", kps: [3]kpFunc{oscDampCritical, oscDampFreqDecay, oscDampQuality}},
	{id: "mech.osc.driven_resonance", label: "Driven oscillators and resonance", kps: [3]kpFunc{oscDrivAmpRes, oscDrivPeakFreq, oscDrivPowerBand}},
	{id: "mech.osc.coupled_normal_modes", label: "Coupled oscillators and normal modes", kps: [3]kpFunc{oscCoupTwoMass, oscCoupBeats, oscCoupDiatomic}},
	{id: "mech.osc.generalized_coords", label: "Generalized coordinates and virtual work", kps: [3]kpFunc{oscGenCoordKE, oscGenForce, oscGenVirtualWork}},
	{id: "mech.osc.lagrangian_mechanics", label: "Lagrangian mechanics for physical systems", kps: [3]kpFunc{oscLagEval, oscLagMomentumAccel, oscLagCoupled}},
	{id: "mech.osc.symmetries_cyclic", label: "Cyclic coordinates and physical conservation laws", kps: [3]kpFunc{oscSymCyclicMom, oscSymJacobiBead, oscSymNoetherHelix}},
	{id: "mech.osc.hamiltonian_phase_space", label: "Hamiltonian dynamics and phase space", kps: [3]kpFunc{oscHamLegendre, oscHamFlowArea, oscHamPoisson}},
	{id: "mech.osc.lorentz_kinematics", label: "Special relativity and Lorentz transformations", kps: [3]kpFunc{oscLorDilationInterval, oscLorBoostSimult, oscLorVelAdd}},
	{id: "mech.osc.four_momentum", label: "Relativistic energy and four-momentum", kps: [3]kpFunc{oscFourMomEnergy, oscFourMomInvMass, oscFourMomDecay}},
}

// Register adds all 50 classical_mechanics generators to reg.
func Register(reg *generator.Registry) {
	for i := range domainConcepts {
		c := &domainConcepts[i]
		reg.Register(c.id, c)
	}
}

func (c *physicsConcept) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	return c.kps[kp-1](c.id, kp)
}

func rInt(lo, hi int) int {
	if hi < lo {
		lo, hi = hi, lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func rNonZero(lo, hi int) int {
	for {
		v := rInt(lo, hi)
		if v != 0 {
			return v
		}
	}
}

func rPickInt(vals ...int) int {
	return vals[rand.Intn(len(vals))]
}

func rPickFloat(vals ...float64) float64 {
	return vals[rand.Intn(len(vals))]
}

func fmtClean(v float64) string {
	if math.Abs(v) < 1e-12 {
		return "0"
	}
	if math.Abs(v-math.Round(v)) < 1e-9 {
		return strconv.FormatInt(int64(math.Round(v)), 10)
	}
	s := strconv.FormatFloat(v, 'f', 4, 64)
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	if s == "-0" {
		return "0"
	}
	return s
}

func fmtRound2(v float64) string {
	r := math.Round(v*100) / 100
	if math.Abs(r) < 1e-12 {
		r = 0
	}
	return fmt.Sprintf("%.2f", r)
}

func mkProblem(conceptID string, kp int, kind, question, answer, explanation string, inputs map[string]string, meta physicsMeta) generator.Problem {
	facts := make(map[string]string, len(inputs)+10)
	facts["concept"] = conceptID
	facts["kp"] = strconv.Itoa(kp)
	facts["kind"] = kind
	facts["answer"] = answer
	facts["unit"] = meta.unit
	facts["dimension"] = meta.dimension
	facts["sign_convention"] = meta.signConvention
	facts["coordinates"] = meta.coordinates
	facts["model_validity"] = meta.modelValidity
	facts["limiting_case"] = meta.limitingCase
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
