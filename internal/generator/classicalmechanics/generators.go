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
	{id: "mech.kin.position_velocity", label: "Posição, deslocamento e velocidade em mecânica", kps: [3]kpFunc{kinPosDisp, kinPosAvgInstVel, kinPosIntVel}},
	{id: "mech.kin.acceleration_1d", label: "Aceleração e cinemática de aceleração constante", kps: [3]kpFunc{kinAccAvgInst, kinAccConstKin, kinAccTimeless}},
	{id: "mech.kin.projectile_motion", label: "Lançamento oblíquo em gravidade uniforme", kps: [3]kpFunc{kinProjComponents, kinProjRangeHeight, kinProjTrajectory}},
	{id: "mech.kin.circular_motion", label: "Movimento circular uniforme e não uniforme", kps: [3]kpFunc{kinCircAngular, kinCircCentripetal, kinCircTotalAcc}},
	{id: "mech.kin.polar_velocity", label: "Velocidade em coordenadas polares e cilíndricas", kps: [3]kpFunc{kinPolVelTransverse, kinPolVelSpeed, kinPolVelCartesian}},
	{id: "mech.kin.polar_acceleration", label: "Aceleração em coordenadas polares e cilíndricas", kps: [3]kpFunc{kinPolAccRadial, kinPolAccTransverse, kinPolAccMag}},
	{id: "mech.kin.relative_velocity", label: "Velocidade relativa e referenciais galileanos", kps: [3]kpFunc{kinRel1D, kinRelRiver, kinRelFrameAcc}},
	{id: "mech.kin.intrinsic_coords", label: "Componentes tangencial e normal da aceleração", kps: [3]kpFunc{kinIntrTangential, kinIntrNormalRadius, kinIntrPlanarCurv}},
	{id: "mech.kin.dimensional_analysis", label: "Análise dimensional e escalonamento físico", kps: [3]kpFunc{kinDimExponents, kinDimScaling, kinDimPiGroup}},
	{id: "mech.kin.kinematic_constraints", label: "Vínculos cinemáticos e graus de liberdade", kps: [3]kpFunc{kinConstDOF, kinConstPulleyAcc, kinConstRolling}},

	// Subdomain 2: Newtonian Mechanics
	{id: "mech.newt.first_law", label: "Inércia e a primeira lei de Newton", kps: [3]kpFunc{newtFirstForceFree, newtFirstEquilibrant, newtFirstSteadyCruise}},
	{id: "mech.newt.second_law", label: "Segunda lei de Newton e equação do movimento", kps: [3]kpFunc{newtSecondVectorAcc, newtSecondTimeVarying, newtSecondElevator}},
	{id: "mech.newt.third_law", label: "Pares ação-reação e a terceira lei de Newton", kps: [3]kpFunc{newtThirdCoupledBlocks, newtThirdRecoilAcc, newtThirdStackedNormal}},
	{id: "mech.newt.free_body", label: "Diagramas de corpo livre e decomposição de forças", kps: [3]kpFunc{newtFBDIncline, newtFBDAngledPull, newtFBDTwoCable}},
	{id: "mech.newt.static_kinetic_friction", label: "Atrito seco estático e cinético", kps: [3]kpFunc{newtFricStaticThresh, newtFricKineticSlide, newtFricBrakingStack}},
	{id: "mech.newt.fluid_drag", label: "Arrasto de fluido linear e quadrático", kps: [3]kpFunc{newtDragLinear, newtDragQuadratic, newtDragInstantAcc}},
	{id: "mech.newt.constrained_pulleys", label: "Máquinas de Atwood e dinâmica com vínculos", kps: [3]kpFunc{newtAtwoodStandard, newtAtwoodModified, newtAtwoodMovable}},
	{id: "mech.newt.center_of_mass", label: "Centro de massa de sistemas de partículas", kps: [3]kpFunc{newtCMDiscrete, newtCMRodCutout, newtCMVelocityShift}},
	{id: "mech.newt.particle_systems", label: "Forças internas e dinâmica de muitas partículas", kps: [3]kpFunc{newtSysCMAccel, newtSysFragmentLand, newtSysKoenigKE}},
	{id: "mech.newt.equilibrium_statics", label: "Equilíbrio estático de conjuntos rígidos", kps: [3]kpFunc{newtStatBeamSupport, newtStatOverhangTip, newtStatLadderFriction}},

	// Subdomain 3: Conservation Laws
	{id: "mech.cons.work_energy", label: "Trabalho mecânico e o teorema trabalho-energia", kps: [3]kpFunc{consWorkConstant, consWorkSpringVar, consWorkEnergySpeed}},
	{id: "mech.cons.power_efficiency", label: "Potência mecânica e taxa de transferência de energia", kps: [3]kpFunc{consPowerAvg, consPowerInstFv, consPowerEfficiency}},
	{id: "mech.cons.conservative_forces", label: "Forças conservativas e energia potencial", kps: [3]kpFunc{consForceWorkDiff, consForcePotEnergy, consForceGradient}},
	{id: "mech.cons.energy_conservation", label: "Conservação da energia mecânica e pontos de retorno", kps: [3]kpFunc{consEnergyTrackSpring, consEnergyTurningPt, consEnergyNonCons}},
	{id: "mech.cons.stability_equilibria", label: "Equilíbrios e estabilidade da energia potencial", kps: [3]kpFunc{consStabEquilBarrier, consStabCurvature, consStabSmallOsc}},
	{id: "mech.cons.linear_momentum", label: "Momento linear e impulso", kps: [3]kpFunc{consMomImpulseForce, consMomRecoil, consMomPulseRebound}},
	{id: "mech.cons.elastic_collisions", label: "Colisões elásticas em uma e duas dimensões", kps: [3]kpFunc{consElastRelVel, consElast1DFormula, consElast2DGlancing}},
	{id: "mech.cons.inelastic_collisions", label: "Colisões inelásticas e coeficiente de restituição", kps: [3]kpFunc{consInelastStickLoss, consInelastRestitution, consInelastBallistic}},
	{id: "mech.cons.cm_frame_collisions", label: "Análise de colisões no referencial do centro de massa", kps: [3]kpFunc{consCMTransform, consCMReflectScale, consCMAvailableKE}},
	{id: "mech.cons.rocket_equation", label: "Sistemas de massa variável e a equação do foguete de Tsiolkovsky", kps: [3]kpFunc{consRocketThrust, consRocketDeltaV, consRocketGravConveyor}},

	// Subdomain 4: Rotation and Gravitation
	{id: "mech.rot.torque_angmom", label: "Torque e momento angular de uma partícula", kps: [3]kpFunc{rotTorqueCross, rotAngMomParticle, rotAngMomConserved}},
	{id: "mech.rot.moment_of_inertia", label: "Momento de inércia e teorema dos eixos paralelos", kps: [3]kpFunc{rotInertiaDiscrete, rotInertiaParallelAxis, rotInertiaPerpAxis}},
	{id: "mech.rot.rolling_motion", label: "Rotação de corpo rígido e rolamento sem deslizamento", kps: [3]kpFunc{rotRollFixedAxis, rotRollEnergySpeed, rotRollInclineAcc}},
	{id: "mech.rot.inertia_tensor", label: "Tensor de inércia e eixos principais", kps: [3]kpFunc{rotTensorEntries, rotTensorPrincipal, rotTensorEnergy}},
	{id: "mech.rot.euler_equations", label: "Equações de Euler para a dinâmica de corpos rígidos", kps: [3]kpFunc{rotEulerSymPrecess, rotEulerFreeAccel, rotEulerBearingTorque}},
	{id: "mech.rot.noninertial_frames", label: "Referenciais girantes e forças fictícias", kps: [3]kpFunc{rotNonInertCentrifugal, rotNonInertCoriolisEuler, rotNonInertEffPot}},
	{id: "mech.rot.coriolis_effects", label: "Desvio de Coriolis e movimento de Foucault", kps: [3]kpFunc{rotCorHorizDeflect, rotCorDropEast, rotCorFoucault}},
	{id: "mech.rot.newton_gravitation", label: "Gravitação newtoniana e lei de Gauss para a gravidade", kps: [3]kpFunc{rotGravInverseSq, rotGravGaussInside, rotGravEscapeSpeed}},
	{id: "mech.rot.central_force", label: "Redução de força central e potencial efetivo", kps: [3]kpFunc{rotCentralReducedMass, rotCentralEffPot, rotCentralStability}},
	{id: "mech.rot.kepler_orbits", label: "Leis de Kepler e mecânica orbital", kps: [3]kpFunc{rotKeplerThirdLaw, rotKeplerVisViva, rotKeplerApsidesHohmann}},

	// Subdomain 5: Oscillations, Analytical Mechanics and Special Relativity
	{id: "mech.osc.simple_harmonic", label: "Dinâmica do oscilador harmônico simples", kps: [3]kpFunc{oscSHMKinematics, oscSHMEnergy, oscSHMPendulum}},
	{id: "mech.osc.damped_oscillator", label: "Osciladores harmônicos amortecidos", kps: [3]kpFunc{oscDampCritical, oscDampFreqDecay, oscDampQuality}},
	{id: "mech.osc.driven_resonance", label: "Osciladores forçados e ressonância", kps: [3]kpFunc{oscDrivAmpRes, oscDrivPeakFreq, oscDrivPowerBand}},
	{id: "mech.osc.coupled_normal_modes", label: "Osciladores acoplados e modos normais", kps: [3]kpFunc{oscCoupTwoMass, oscCoupBeats, oscCoupDiatomic}},
	{id: "mech.osc.generalized_coords", label: "Coordenadas generalizadas e trabalho virtual", kps: [3]kpFunc{oscGenCoordKE, oscGenForce, oscGenVirtualWork}},
	{id: "mech.osc.lagrangian_mechanics", label: "Mecânica lagrangiana para sistemas físicos", kps: [3]kpFunc{oscLagEval, oscLagMomentumAccel, oscLagCoupled}},
	{id: "mech.osc.symmetries_cyclic", label: "Coordenadas cíclicas e leis de conservação físicas", kps: [3]kpFunc{oscSymCyclicMom, oscSymJacobiBead, oscSymNoetherHelix}},
	{id: "mech.osc.hamiltonian_phase_space", label: "Dinâmica hamiltoniana e espaço de fase", kps: [3]kpFunc{oscHamLegendre, oscHamFlowArea, oscHamPoisson}},
	{id: "mech.osc.lorentz_kinematics", label: "Relatividade especial e transformações de Lorentz", kps: [3]kpFunc{oscLorDilationInterval, oscLorBoostSimult, oscLorVelAdd}},
	{id: "mech.osc.four_momentum", label: "Energia relativística e quadrimomento", kps: [3]kpFunc{oscFourMomEnergy, oscFourMomInvMass, oscFourMomDecay}},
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
