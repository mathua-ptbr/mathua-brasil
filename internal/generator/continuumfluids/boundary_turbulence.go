package continuumfluids

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// 41. fluids.bt.buckingham_pi

func genBuckinghamKP1(cid string, kp int) generator.Problem {
	// Drag coefficient C_D = 8 F / (pi rho U^2 d^2).
	fHund := limit(100, 10000)
	rho := limit(700, 1300)
	uHund := limit(100, 2000)
	dMm := limit(5, 300)
	F := float64(fHund) / 100.0
	U := float64(uHund) / 100.0
	d := float64(dMm) / 1000.0
	cd := 8.0 * F / (math.Pi * float64(rho) * U * U * d * d)
	ans := fmt3(cd)
	q := fmt.Sprintf("A sphere of diameter %d mm experiences a drag force of %s N in a flow of density %d kg/m³ and speed %s m/s. Using the Buckingham-Pi drag coefficient $C_D = 2F/(\\rho U^2 A)$ with $A = \\pi d^2/4$, compute $C_D$.", dMm, fmt2(F), rho, fmt2(U))
	ex := fmt.Sprintf("Substituting the frontal area gives $C_D = 8F/(\\pi\\rho U^2 d^2) = %s$.", ans)
	return mkProblem(cid, "bt_buckingham_drag_coefficient", kp, q, ans, ex, meta("1", "dimensionless", "positive drag coefficient", "sphere in uniform approach flow", "steady incompressible flow with form and skin drag lumped into the drag coefficient", "zero force gives zero drag coefficient"), map[string]string{
		"F_N":      fmt2(F),
		"rho_kgm3": strconv.Itoa(rho),
		"U_ms":     fmt2(U),
		"d_mm":     strconv.Itoa(dMm),
	})
}

func genBuckinghamKP2(cid string, kp int) generator.Problem {
	// Strouhal number St = f L / U.
	fHz := limit(1, 500)
	lMm := limit(10, 1000)
	uHund := limit(100, 3000)
	L := float64(lMm) / 1000.0
	U := float64(uHund) / 100.0
	st := float64(fHz) * L / U
	ans := fmt3(st)
	q := fmt.Sprintf("A vortex street sheds at %d Hz behind a body of characteristic length %d mm in a flow of speed %s m/s. Compute the dimensionless Strouhal number $St = fL/U$.", fHz, lMm, fmt2(U))
	ex := fmt.Sprintf("The Strouhal number formed by dimensional analysis is $St = fL/U = %s$.", ans)
	return mkProblem(cid, "bt_buckingham_strouhal", kp, q, ans, ex, meta("1", "dimensionless", "positive shedding frequency ratio", "body of characteristic length L in uniform flow", "periodic vortex shedding with incompressible flow", "f -> 0 gives St -> 0"), map[string]string{
		"f_Hz": strconv.Itoa(fHz),
		"L_mm": strconv.Itoa(lMm),
		"U_ms": fmt2(U),
	})
}

func genBuckinghamKP3(cid string, kp int) generator.Problem {
	// Euler number Eu = delta p / (rho U^2).
	dpKPa := limit(1, 500)
	rho := limit(700, 1300)
	uHund := limit(100, 2000)
	U := float64(uHund) / 100.0
	eu := float64(dpKPa) * 1000.0 / (float64(rho) * U * U)
	ans := fmt3(eu)
	q := fmt.Sprintf("A flow of density %d kg/m³ and speed %s m/s suffers a pressure loss of %d kPa. Compute the dimensionless Euler number $Eu = \\Delta p/(\\rho U^2)$.", rho, fmt2(U), dpKPa)
	ex := fmt.Sprintf("The pressure loss scales as dynamic pressure $\\rho U^2$, giving $Eu = %s$.", ans)
	return mkProblem(cid, "bt_buckingham_euler_number", kp, q, ans, ex, meta("1", "dimensionless", "positive pressure loss coefficient", "uniform flow through a device", "incompressible flow with dynamic pressure scaling", "delta p = 0 gives Eu = 0"), map[string]string{
		"dp_kPa":   strconv.Itoa(dpKPa),
		"rho_kgm3": strconv.Itoa(rho),
		"U_ms":     fmt2(U),
	})
}

// 42. fluids.bt.reynolds_mach_froude

func genSimilarityKP1(cid string, kp int) generator.Problem {
	// Reynolds number Re = rho U L / mu.
	rho := limit(700, 1300)
	uHund := limit(10, 3000)
	lMm := limit(1, 1000)
	muMPas := limit(1, 500)
	U := float64(uHund) / 100.0
	L := float64(lMm)
	re := float64(rho) * U * L / float64(muMPas)
	ans := fmt2(re)
	q := fmt.Sprintf("A fluid of density %d kg/m³ and viscosity %d mPa s moves at %s m/s past a body of length %d mm. Compute the Reynolds number using $Re = \\rho U L/\\mu$.", rho, muMPas, fmt2(U), lMm)
	ex := fmt.Sprintf("With $L = %d$ mm and $\\mu = %d$ mPa s, $Re = \\rho U L/\\mu = %s$.", lMm, muMPas, ans)
	return mkProblem(cid, "bt_similarity_reynolds", kp, q, ans, ex, meta("1", "dimensionless", "positive Reynolds number", "body length L in uniform flow", "incompressible flow with constant density and viscosity", "U -> 0 gives Re -> 0"), map[string]string{
		"rho_kgm3": strconv.Itoa(rho),
		"U_ms":     fmt2(U),
		"L_mm":     strconv.Itoa(lMm),
		"mu_mPas":  strconv.Itoa(muMPas),
	})
}

func genSimilarityKP2(cid string, kp int) generator.Problem {
	// Mach number M = U / sqrt(1.4 * 287 * T).
	uHund := limit(100, 20000)
	tK := limit(200, 600)
	U := float64(uHund) / 100.0
	c := math.Sqrt(1.4 * 287.0 * float64(tK))
	mach := U / c
	ans := fmt3(mach)
	q := fmt.Sprintf("A gas stream moves at %s m/s through air at %d K. Using $c = \\sqrt{\\gamma R T}$ with $\\gamma = 1.4$ and $R = 287$ J/(kg K), compute the Mach number.", fmt2(U), tK)
	ex := fmt.Sprintf("The sound speed is $c = \\sqrt{1.4 \\times 287 \\times %d} = %s$ m/s, so $M = U/c = %s$.", tK, fmt2(c), ans)
	return mkProblem(cid, "bt_similarity_mach", kp, q, ans, ex, meta("1", "dimensionless", "positive Mach number", "ideal gas stream at temperature T", "calorically perfect gas with gamma = 1.4", "T -> 0 gives c -> 0 and M -> infinity"), map[string]string{
		"U_ms": fmt2(U),
		"T_K":  strconv.Itoa(tK),
	})
}

func genSimilarityKP3(cid string, kp int) generator.Problem {
	// Froude number Fr = U / sqrt(g h).
	uHund := limit(100, 5000)
	hMm := limit(10, 1000)
	U := float64(uHund) / 100.0
	h := float64(hMm) / 1000.0
	fr := U / math.Sqrt(gravity*h)
	ans := fmt3(fr)
	q := fmt.Sprintf("Open-channel flow moves at %s m/s with depth %d mm. Using $g = 9.81$ m/s², compute the Froude number $Fr = U/\\sqrt{gh}$.", fmt2(U), hMm)
	ex := fmt.Sprintf("The gravity wave speed is $\\sqrt{gh} = %s$ m/s, so $Fr = %s$.", fmt2(math.Sqrt(gravity*h)), ans)
	return mkProblem(cid, "bt_similarity_froude", kp, q, ans, ex, meta("1", "dimensionless", "positive Froude number", "free-surface open-channel flow", "shallow-water gravity waves with constant depth", "h -> infinity gives Fr -> 0"), map[string]string{
		"U_ms": fmt2(U),
		"h_mm": strconv.Itoa(hMm),
	})
}

// 43. fluids.bt.prandtl_boundary_layer

func genPrandtlKP1(cid string, kp int) generator.Problem {
	// Blasius scaling delta = 5 x / sqrt(Re_x).
	uHund := limit(10, 2000)
	xMm := limit(1, 500)
	nuMm2 := limit(1, 500)
	U := float64(uHund) / 100.0
	ReX := U * float64(xMm) * 1000.0 / float64(nuMm2)
	delta := 5.0 * float64(xMm) / math.Sqrt(ReX)
	ans := fmt3(delta)
	q := fmt.Sprintf("A boundary layer grows on a flat plate in flow of speed %s m/s with kinematic viscosity %d mm²/s. Compute the laminar boundary-layer thickness estimate $\\delta = 5x/\\sqrt{Re_x}$ at x = %d mm, in mm.", fmt2(U), nuMm2, xMm)
	ex := fmt.Sprintf("Here $Re_x = Ux/\\nu = %s$, so $\\delta = 5x/\\sqrt{Re_x} = %s$ mm.", fmt2(ReX), ans)
	return mkProblem(cid, "bt_prandtl_thickness_scaling", kp, q, ans, ex, meta("mm", "L", "positive boundary-layer thickness", "streamwise distance x along flat plate", "laminar zero-pressure-gradient boundary layer below transition", "x -> 0 gives delta -> 0"), map[string]string{
		"U_ms":    fmt2(U),
		"x_mm":    strconv.Itoa(xMm),
		"nu_mm2s": strconv.Itoa(nuMm2),
	})
}

func genPrandtlKP2(cid string, kp int) generator.Problem {
	// Skin friction coefficient C_f = 0.664/sqrt(Re_x), ask 1000 C_f.
	uHund := limit(10, 2000)
	xMm := limit(1, 500)
	nuMm2 := limit(1, 500)
	U := float64(uHund) / 100.0
	ReX := U * float64(xMm) * 1000.0 / float64(nuMm2)
	cf1000 := 664.0 / math.Sqrt(ReX)
	ans := fmt3(cf1000)
	q := fmt.Sprintf("Laminar flow of speed %s m/s and kinematic viscosity %d mm²/s passes a flat plate. Using the Blasius skin-friction result $C_f = 0.664/\\sqrt{Re_x}$, compute $1000 C_f$ at x = %d mm.", fmt2(U), nuMm2, xMm)
	ex := fmt.Sprintf("The local Reynolds number is $Re_x = %s$, giving $1000 C_f = 664/\\sqrt{Re_x} = %s$.", fmt2(ReX), ans)
	return mkProblem(cid, "bt_prandtl_skin_friction", kp, q, ans, ex, meta("1", "dimensionless", "positive skin friction coefficient", "flat-plate streamwise coordinate x", "laminar flat-plate boundary layer with zero pressure gradient", "x -> 0 gives unbounded local skin friction"), map[string]string{
		"U_ms":    fmt2(U),
		"x_mm":    strconv.Itoa(xMm),
		"nu_mm2s": strconv.Itoa(nuMm2),
	})
}

func genPrandtlKP3(cid string, kp int) generator.Problem {
	// Wall shear stress tau_w = 0.332 rho U^2 / sqrt(Re_x).
	rho := limit(700, 1300)
	uHund := limit(10, 2000)
	xMm := limit(1, 500)
	nuMm2 := limit(1, 500)
	U := float64(uHund) / 100.0
	ReX := U * float64(xMm) * 1000.0 / float64(nuMm2)
	tau := 0.332 * float64(rho) * U * U / math.Sqrt(ReX)
	ans := fmt3(tau)
	q := fmt.Sprintf("A flat-plate boundary layer develops in fluid of density %d kg/m³, speed %s m/s and kinematic viscosity %d mm²/s. Using $\\tau_w = 0.332\\rho U^2/\\sqrt{Re_x}$, compute the wall shear stress in Pa at x = %d mm.", rho, fmt2(U), nuMm2, xMm)
	ex := fmt.Sprintf("With $Re_x = %s$, the wall shear stress is %s Pa.", fmt2(ReX), ans)
	return mkProblem(cid, "bt_prandtl_wall_shear", kp, q, ans, ex, meta("Pa", "M L^-1 T^-2", "positive wall shear on fluid", "flat-plate streamwise coordinate x", "laminar boundary layer with zero pressure gradient", "x -> 0 gives infinite wall shear in the similarity limit"), map[string]string{
		"rho_kgm3": strconv.Itoa(rho),
		"U_ms":     fmt2(U),
		"x_mm":     strconv.Itoa(xMm),
		"nu_mm2s":  strconv.Itoa(nuMm2),
	})
}

// 44. fluids.bt.blasius_solution

func genBlasiusKP1(cid string, kp int) generator.Problem {
	// Blasius similarity variable eta = y sqrt(U/(nu x)).
	uHund := limit(10, 2000)
	yMm := limit(1, 100)
	xMm := limit(1, 500)
	nuMm2 := limit(1, 500)
	U := float64(uHund) / 100.0
	nu := float64(nuMm2) * 1e-6
	x := float64(xMm) * 1e-3
	y := float64(yMm) * 1e-3
	eta := y * math.Sqrt(U/(nu*x))
	ans := fmt3(eta)
	q := fmt.Sprintf("A laminar boundary layer has freestream speed %s m/s and kinematic viscosity %d mm²/s. Compute the Blasius similarity variable $\\eta = y\\sqrt{U/(\\nu x)}$ at x = %d mm and y = %d mm.", fmt2(U), nuMm2, xMm, yMm)
	ex := fmt.Sprintf("Substituting SI lengths gives $\\eta = %s$.", ans)
	return mkProblem(cid, "bt_blasius_similarity_eta", kp, q, ans, ex, meta("1", "dimensionless", "nonnegative similarity coordinate", "flat-plate streamwise and normal coordinates", "laminar flat-plate boundary layer similarity region", "y = 0 gives eta = 0"), map[string]string{
		"U_ms":    fmt2(U),
		"y_mm":    strconv.Itoa(yMm),
		"x_mm":    strconv.Itoa(xMm),
		"nu_mm2s": strconv.Itoa(nuMm2),
	})
}

func genBlasiusKP2(cid string, kp int) generator.Problem {
	// Blasius wall shear: tau_w = 0.332 rho U^2 / sqrt(Re_x).
	rho := limit(700, 1300)
	uHund := limit(10, 2000)
	xMm := limit(1, 500)
	nuMm2 := limit(1, 500)
	U := float64(uHund) / 100.0
	ReX := U * float64(xMm) * 1000.0 / float64(nuMm2)
	tau := 0.332 * float64(rho) * U * U / math.Sqrt(ReX)
	ans := fmt3(tau)
	q := fmt.Sprintf("Using the Blasius flat-plate solution, compute the wall shear stress in Pa at x = %d mm for a fluid of density %d kg/m³, speed %s m/s and kinematic viscosity %d mm²/s.", xMm, rho, fmt2(U), nuMm2)
	ex := fmt.Sprintf("The Blasius wall gradient gives $\\tau_w = 0.332\\rho U^2/\\sqrt{Re_x}$; with $Re_x = %s$ this is %s Pa.", fmt2(ReX), ans)
	return mkProblem(cid, "bt_blasius_wall_shear", kp, q, ans, ex, meta("Pa", "M L^-1 T^-2", "positive wall shear on fluid", "flat-plate streamwise coordinate x", "laminar Blasius boundary layer with zero pressure gradient", "x -> 0 increases shear as x^-1/2"), map[string]string{
		"rho_kgm3": strconv.Itoa(rho),
		"U_ms":     fmt2(U),
		"x_mm":     strconv.Itoa(xMm),
		"nu_mm2s":  strconv.Itoa(nuMm2),
	})
}

func genBlasiusKP3(cid string, kp int) generator.Problem {
	// Laminar flat-plate drag per unit width: F_D' = 0.664 rho U^2 L / sqrt(Re_L).
	rho := limit(700, 1300)
	uHund := limit(10, 2000)
	lMm := limit(1, 1000)
	nuMm2 := limit(1, 500)
	U := float64(uHund) / 100.0
	L := float64(lMm) * 1e-3
	nu := float64(nuMm2) * 1e-6
	ReL := U * L / nu
	fd := 0.664 * float64(rho) * U * U * L / math.Sqrt(ReL)
	ans := fmt3(fd)
	q := fmt.Sprintf("A flat plate of length %d mm is aligned with a flow of density %d kg/m³, speed %s m/s and kinematic viscosity %d mm²/s. Using the Blasius laminar drag result, compute the total drag force per unit width in N/m.", lMm, rho, fmt2(U), nuMm2)
	ex := fmt.Sprintf("With $Re_L = %s$, the integrated drag is $F_D' = 0.664\\rho U^2 L/\\sqrt{Re_L} = %s$ N/m.", fmt2(ReL), ans)
	return mkProblem(cid, "bt_blasius_plate_drag", kp, q, ans, ex, meta("N/m", "M T^-2", "positive drag along flow", "flat plate of length L aligned with stream", "laminar Blasius boundary layer over both plate surfaces", "L -> 0 gives zero drag"), map[string]string{
		"rho_kgm3": strconv.Itoa(rho),
		"U_ms":     fmt2(U),
		"L_mm":     strconv.Itoa(lMm),
		"nu_mm2s":  strconv.Itoa(nuMm2),
	})
}

// 45. fluids.bt.separation_drag

func genSeparationKP1(cid string, kp int) generator.Problem {
	// Adverse pressure gradient from Euler: dp/dx = -rho U dU/dx.
	rho := limit(700, 1300)
	uHund := limit(100, 2000)
	duHund := limit(-500, 500)
	U := float64(uHund) / 100.0
	dudx := float64(duHund) / 100.0
	dpdx := -float64(rho) * U * dudx
	ans := fmt2(dpdx)
	q := fmt.Sprintf("Along a diffuser streamline a fluid of density %d kg/m³ moves at %s m/s and decelerates with $dU/dx = %s$ 1/s. Compute the pressure gradient $dp/dx$ in Pa/m from the inviscid streamline equation; a positive value is adverse.", rho, fmt2(U), fmt2(dudx))
	ex := fmt.Sprintf("Euler's equation along the streamline gives $dp/dx = -\\rho U\\,dU/dx = %s$ Pa/m.", ans)
	return mkProblem(cid, "bt_separation_adverse_gradient", kp, q, ans, ex, meta("Pa/m", "M L^-2 T^-2", "positive adverse pressure gradient", "streamwise coordinate in a diffuser", "steady inviscid external flow along a streamline", "dU/dx = 0 gives zero gradient"), map[string]string{
		"rho_kgm3":  strconv.Itoa(rho),
		"U_ms":      fmt2(U),
		"dUdx_invs": fmt2(dudx),
	})
}

func genSeparationKP2(cid string, kp int) generator.Problem {
	// Drag from coefficient: F = 0.5 rho U^2 C_D A, A = pi d^2/4.
	rho := limit(700, 1300)
	uHund := limit(100, 2000)
	dMm := limit(5, 300)
	cdHund := limit(20, 150)
	U := float64(uHund) / 100.0
	d := float64(dMm) / 1000.0
	cd := float64(cdHund) / 100.0
	F := 0.5 * float64(rho) * U * U * cd * math.Pi * d * d / 4.0
	ans := fmt4(F)
	q := fmt.Sprintf("A sphere of diameter %d mm with drag coefficient %s moves through fluid of density %d kg/m³ at %s m/s. Compute the drag force in N.", dMm, fmt2(cd), rho, fmt2(U))
	ex := fmt.Sprintf("The frontal area is $A = \\pi d^2/4$, so $F = \\frac{1}{2}\\rho U^2 C_D A = %s$ N.", ans)
	return mkProblem(cid, "bt_separation_drag_force", kp, q, ans, ex, meta("N", "M L T^-2", "positive drag opposite motion", "sphere of diameter d in uniform flow", "incompressible flow with specified drag coefficient", "U = 0 gives zero drag"), map[string]string{
		"rho_kgm3": strconv.Itoa(rho),
		"U_ms":     fmt2(U),
		"d_mm":     strconv.Itoa(dMm),
		"CD":       fmt2(cd),
	})
}

func genSeparationKP3(cid string, kp int) generator.Problem {
	// Wake momentum deficit drag per span: F_D' = rho U^2 theta.
	rho := limit(700, 1300)
	uHund := limit(100, 3000)
	thetaMm := limit(1, 100)
	U := float64(uHund) / 100.0
	theta := float64(thetaMm) / 1000.0
	fd := float64(rho) * U * U * theta
	ans := fmt2(fd)
	q := fmt.Sprintf("A separated wake behind a body in flow of density %d kg/m³ and speed %s m/s has momentum thickness %d mm. Compute the drag force per unit span in N/m.", rho, fmt2(U), thetaMm)
	ex := fmt.Sprintf("Integrating momentum across the wake gives $F_D' = \\rho U^2\\theta = %s$ N/m.", ans)
	return mkProblem(cid, "bt_separation_momentum_deficit", kp, q, ans, ex, meta("N/m", "M T^-2", "positive drag along flow", "transverse wake momentum thickness", "steady wake with negligible static pressure variation", "theta -> 0 gives zero drag"), map[string]string{
		"rho_kgm3": strconv.Itoa(rho),
		"U_ms":     fmt2(U),
		"theta_mm": strconv.Itoa(thetaMm),
	})
}

// 46. fluids.bt.hydrodynamic_stability

func genStabilityKP1(cid string, kp int) generator.Problem {
	// Normal-mode amplification A = A0 exp(sigma t).
	a0Um := limit(1, 500)
	sigmaHund := limit(1, 200)
	tHund := limit(1, 300)
	sigma := float64(sigmaHund) / 100.0
	t := float64(tHund) / 100.0
	a := float64(a0Um) * math.Exp(sigma*t)
	ans := fmt2(a)
	q := fmt.Sprintf("A linear instability mode has initial amplitude %d micrometers and temporal growth rate %s 1/s. Compute its amplitude in micrometers after %s s under normal-mode growth $A = A_0 e^{\\sigma t}$.", a0Um, fmt2(sigma), fmt2(t))
	ex := fmt.Sprintf("Exponential normal-mode growth gives $A = A_0 e^{\\sigma t} = %s$ micrometers.", ans)
	return mkProblem(cid, "bt_stability_normal_growth", kp, q, ans, ex, meta("um", "L", "positive amplitude", "temporal normal-mode perturbation", "linearized small-amplitude disturbance with constant growth rate", "t = 0 recovers initial amplitude"), map[string]string{
		"A0_um":      strconv.Itoa(a0Um),
		"sigma_invs": fmt2(sigma),
		"t_s":        fmt2(t),
	})
}

func genStabilityKP2(cid string, kp int) generator.Problem {
	// Temporal growth rate from complex phase speed: omega_i = k c_i.
	k := limit(1, 500)
	crHund := limit(10, 2000)
	ciHund := limit(1, 200)
	cr := float64(crHund) / 100.0
	ci := float64(ciHund) / 100.0
	growth := float64(k) * ci
	ans := fmt2(growth)
	q := fmt.Sprintf("A normal-mode disturbance has streamwise wavenumber %d 1/m and complex phase speed $c = %s + i(%s)$ m/s. Compute the temporal growth rate $\\omega_i = k c_i$ in 1/s.", k, fmt2(cr), fmt2(ci))
	ex := fmt.Sprintf("The imaginary part of the dispersion relation is $\\omega_i = k c_i = %d \\times %s = %s$ 1/s.", k, fmt2(ci), ans)
	return mkProblem(cid, "bt_stability_growth_rate", kp, q, ans, ex, meta("s^-1", "T^-1", "positive growth rate for unstable mode", "streamwise Fourier mode with complex phase speed", "linear parallel shear-flow stability in normal modes", "zero imaginary phase speed gives a neutral mode"), map[string]string{
		"k_invm": strconv.Itoa(k),
		"c_r_ms": fmt2(cr),
		"c_i_ms": fmt2(ci),
	})
}

func genStabilityKP3(cid string, kp int) generator.Problem {
	// Rayleigh inflection point for U = a y + b y^2 + c y^3: U''=0 gives y=-b/(3c).
	aHund := limit(1, 100)
	bHund := limit(-200, 200)
	cHund := limit(1, 100)
	a := float64(aHund) / 100.0
	b := float64(bHund) / 100.0
	c := float64(cHund) / 100.0
	y := -b / (3.0 * c)
	ans := fmt3(y)
	q := fmt.Sprintf("A plane shear flow has velocity profile $U(y) = %s y + %s y^2 + %s y^3$ with y in m and U in m/s. Using Rayleigh's inflection-point criterion $U''(y) = 0$, locate the inflection point in m.", fmt2(a), fmt2(b), fmt2(c))
	ex := fmt.Sprintf("Differentiating twice gives $U'' = 2b + 6cy$, so the inflection point lies at $y = -b/(3c) = %s$ m.", ans)
	return mkProblem(cid, "bt_stability_inflection_point", kp, q, ans, ex, meta("m", "L", "signed transverse location", "parallel shear flow with transverse coordinate y", "inviscid Rayleigh stability criterion for a monotonic profile", "b = 0 places inflection at y = 0"), map[string]string{
		"a_invs":   fmt2(a),
		"b_invms":  fmt2(b),
		"c_invm2s": fmt2(c),
	})
}

// 47. fluids.bt.compressible_isentropic

func genCompressibleKP1(cid string, kp int) generator.Problem {
	// Speed of sound c = sqrt(gamma R T).
	gammaHund := limit(120, 167)
	rGas := limit(200, 600)
	tK := limit(200, 800)
	gamma := float64(gammaHund) / 100.0
	c := math.Sqrt(gamma * float64(rGas) * float64(tK))
	ans := fmt2(c)
	q := fmt.Sprintf("An ideal gas has ratio of specific heats %s, gas constant %d J/(kg K) and temperature %d K. Compute its speed of sound in m/s from $c = \\sqrt{\\gamma R T}$.", fmt2(gamma), rGas, tK)
	ex := fmt.Sprintf("Evaluating $\\sqrt{\\gamma R T}$ gives %s m/s.", ans)
	return mkProblem(cid, "bt_compressible_sound_speed", kp, q, ans, ex, meta("m/s", "L T^-1", "positive sound speed", "quiescent ideal gas at temperature T", "calorically perfect gas with isentropic perturbations", "T -> 0 gives c -> 0"), map[string]string{
		"gamma":  fmt2(gamma),
		"R_JkgK": strconv.Itoa(rGas),
		"T_K":    strconv.Itoa(tK),
	})
}

func genCompressibleKP2(cid string, kp int) generator.Problem {
	// Isentropic stagnation temperature T0 = T (1 + (gamma-1)/2 M^2).
	tK := limit(200, 1000)
	mHund := limit(10, 300)
	gammaHund := limit(120, 167)
	gamma := float64(gammaHund) / 100.0
	mach := float64(mHund) / 100.0
	t0 := float64(tK) * (1.0 + 0.5*(gamma-1.0)*mach*mach)
	ans := fmt2(t0)
	q := fmt.Sprintf("Air at %d K flows isentropically at Mach %s with ratio of specific heats %s. Compute the stagnation temperature in K.", tK, fmt2(mach), fmt2(gamma))
	ex := fmt.Sprintf("The isentropic stagnation relation gives $T_0 = T[1 + (\\gamma-1)M^2/2] = %s$ K.", ans)
	return mkProblem(cid, "bt_compressible_stagnation_temperature", kp, q, ans, ex, meta("K", "Theta", "positive absolute temperature", "streamline stagnation point", "isentropic calorically perfect gas deceleration", "M = 0 gives T0 = T"), map[string]string{
		"T_K":   strconv.Itoa(tK),
		"M":     fmt2(mach),
		"gamma": fmt2(gamma),
	})
}

func genCompressibleKP3(cid string, kp int) generator.Problem {
	// Isentropic stagnation pressure p0 = p (1 + (gamma-1)/2 M^2)^(gamma/(gamma-1)).
	pKPa := limit(20, 500)
	mHund := limit(10, 300)
	gammaHund := limit(120, 167)
	gamma := float64(gammaHund) / 100.0
	mach := float64(mHund) / 100.0
	p0 := float64(pKPa) * math.Pow(1.0+0.5*(gamma-1.0)*mach*mach, gamma/(gamma-1.0))
	ans := fmt2(p0)
	q := fmt.Sprintf("A gas at %d kPa flows isentropically at Mach %s with ratio of specific heats %s. Compute the stagnation pressure in kPa.", pKPa, fmt2(mach), fmt2(gamma))
	ex := fmt.Sprintf("The isentropic relation gives $p_0 = p[1 + (\\gamma-1)M^2/2]^{\\gamma/(\\gamma-1)} = %s$ kPa.", ans)
	return mkProblem(cid, "bt_compressible_stagnation_pressure", kp, q, ans, ex, meta("kPa", "M L^-1 T^-2", "positive absolute stagnation pressure", "streamline stagnation point", "isentropic perfect-gas flow", "M = 0 gives p0 = p"), map[string]string{
		"p_kPa": strconv.Itoa(pKPa),
		"M":     fmt2(mach),
		"gamma": fmt2(gamma),
	})
}

// 48. fluids.bt.normal_shocks

func genShocksKP1(cid string, kp int) generator.Problem {
	// Normal shock downstream Mach number relation.
	m1Hund := limit(105, 500)
	gammaHund := limit(120, 167)
	gamma := float64(gammaHund) / 100.0
	m1 := float64(m1Hund) / 100.0
	m2Sq := (1.0 + 0.5*(gamma-1.0)*m1*m1) / (gamma*m1*m1 - 0.5*(gamma-1.0))
	m2 := math.Sqrt(m2Sq)
	ans := fmt3(m2)
	q := fmt.Sprintf("A normal shock stands in a gas with ratio of specific heats %s. Upstream Mach number is %s. Compute the downstream Mach number $M_2$ from the Rankine-Hugoniot relations.", fmt2(gamma), fmt2(m1))
	ex := fmt.Sprintf("The normal-shock relation gives $M_2^2 = [1 + (\\gamma-1)M_1^2/2]/[\\gamma M_1^2 - (\\gamma-1)/2]$, so $M_2 = %s$.", ans)
	return mkProblem(cid, "bt_shocks_downstream_mach", kp, q, ans, ex, meta("1", "dimensionless", "positive downstream Mach number", "normal shock in one-dimensional flow", "steady ideal-gas normal shock with M1 > 1", "M1 -> 1 gives M2 -> 1"), map[string]string{
		"M1":    fmt2(m1),
		"gamma": fmt2(gamma),
	})
}

func genShocksKP2(cid string, kp int) generator.Problem {
	// Normal shock pressure ratio p2 = p1 [1 + 2 gamma/(gamma+1)(M1^2 - 1)].
	p1 := limit(50, 500)
	m1Hund := limit(105, 500)
	gammaHund := limit(120, 167)
	gamma := float64(gammaHund) / 100.0
	m1 := float64(m1Hund) / 100.0
	ratio := 1.0 + 2.0*gamma/(gamma+1.0)*(m1*m1-1.0)
	p2 := float64(p1) * ratio
	ans := fmt2(p2)
	q := fmt.Sprintf("Air with ratio of specific heats %s passes through a normal shock from upstream pressure %d kPa at Mach %s. Compute the downstream static pressure in kPa.", fmt2(gamma), p1, fmt2(m1))
	ex := fmt.Sprintf("The Rankine-Hugoniot pressure ratio is $p_2/p_1 = 1 + 2\\gamma(M_1^2-1)/(\\gamma+1) = %s$, giving $p_2 = %s$ kPa.", fmt2(ratio), ans)
	return mkProblem(cid, "bt_shocks_pressure_ratio", kp, q, ans, ex, meta("kPa", "M L^-1 T^-2", "positive static pressure rise", "normal shock in one-dimensional flow", "steady ideal-gas normal shock", "M1 = 1 gives p2 = p1"), map[string]string{
		"p1_kPa": strconv.Itoa(p1),
		"M1":     fmt2(m1),
		"gamma":  fmt2(gamma),
	})
}

func genShocksKP3(cid string, kp int) generator.Problem {
	// Entropy rise across normal shock: ds = cp ln(T2/T1) - R ln(p2/p1).
	m1Hund := limit(105, 500)
	gammaHund := limit(120, 167)
	gamma := float64(gammaHund) / 100.0
	m1 := float64(m1Hund) / 100.0
	rGas := 287.0
	cp := gamma * rGas / (gamma - 1.0)
	pr := 1.0 + 2.0*gamma/(gamma+1.0)*(m1*m1-1.0)
	dr := (gamma + 1.0) * m1 * m1 / ((gamma-1.0)*m1*m1 + 2.0)
	tr := pr / dr
	ds := cp*math.Log(tr) - rGas*math.Log(pr)
	ans := fmt2(ds)
	q := fmt.Sprintf("A normal shock in air with ratio of specific heats %s has upstream Mach number %s. Using $R = 287$ J/(kg K), compute the specific entropy rise across the shock in J/(kg K).", fmt2(gamma), fmt2(m1))
	ex := fmt.Sprintf("The Rankine-Hugoniot density and pressure ratios give temperature ratio %s, and $\\Delta s = c_p\\ln(T_2/T_1) - R\\ln(p_2/p_1) = %s$ J/(kg K).", fmt2(tr), ans)
	return mkProblem(cid, "bt_shocks_entropy_rise", kp, q, ans, ex, meta("J/(kg K)", "L² T^-2 Theta^-1", "positive entropy rise for M1 > 1", "normal shock with uniform upstream and downstream states", "adiabatic ideal-gas shock satisfying the second law", "M1 -> 1 gives zero entropy rise"), map[string]string{
		"M1":    fmt2(m1),
		"gamma": fmt2(gamma),
	})
}

// 49. fluids.bt.reynolds_averaging

func genReynoldsAvgKP1(cid string, kp int) generator.Problem {
	// u_rms = U Tu/100.
	uHund := limit(100, 5000)
	tuTenth := limit(1, 500)
	U := float64(uHund) / 100.0
	tu := float64(tuTenth) / 10.0
	urms := U * tu / 100.0
	ans := fmt4(urms)
	q := fmt.Sprintf("A turbulent flow has mean speed %s m/s and turbulence intensity %s percent. Compute the root-mean-square velocity fluctuation $u_{rms} = TU_m/100$ in m/s.", fmt2(U), fmt2(tu))
	ex := fmt.Sprintf("Reynolds decomposition writes $u = \\bar u + u'$, and the turbulence intensity gives $u_{rms} = U(Tu/100) = %s$ m/s.", ans)
	return mkProblem(cid, "bt_reynolds_avg_rms_velocity", kp, q, ans, ex, meta("m/s", "L T^-1", "positive fluctuation magnitude", "single-point Eulerian velocity time average", "stationary turbulent flow with Reynolds decomposition", "Tu = 0 gives zero fluctuation"), map[string]string{
		"U_ms":   fmt2(U),
		"Tu_pct": fmt2(tu),
	})
}

func genReynoldsAvgKP2(cid string, kp int) generator.Problem {
	// Reynolds shear stress magnitude = rho R_uv u_rms v_rms.
	rho := limit(800, 1300)
	uHund := limit(1, 200)
	vHund := limit(1, 200)
	rHund := limit(10, 90)
	uRms := float64(uHund) / 100.0
	vRms := float64(vHund) / 100.0
	rCorr := float64(rHund) / 100.0
	tau := float64(rho) * rCorr * uRms * vRms
	ans := fmt3(tau)
	q := fmt.Sprintf("In a turbulent shear flow of density %d kg/m³, the velocity fluctuations have rms values %s m/s and %s m/s with correlation coefficient %s. Compute the magnitude of the Reynolds shear stress $-\\rho\\langle u'v'\\rangle$ in Pa.", rho, fmt2(uRms), fmt2(vRms), fmt2(rCorr))
	ex := fmt.Sprintf("The covariance is $\\langle u'v'\\rangle = R_{uv} u_{rms} v_{rms}$, so the Reynolds stress magnitude is %s Pa.", ans)
	return mkProblem(cid, "bt_reynolds_avg_shear_stress", kp, q, ans, ex, meta("Pa", "M L^-1 T^-2", "positive Reynolds stress magnitude", "statistically stationary turbulent shear flow", "Reynolds-averaged Navier-Stokes with isotropic density", "zero correlation gives zero Reynolds stress"), map[string]string{
		"rho_kgm3": strconv.Itoa(rho),
		"u_rms_ms": fmt2(uRms),
		"v_rms_ms": fmt2(vRms),
		"R_uv":     fmt2(rCorr),
	})
}

func genReynoldsAvgKP3(cid string, kp int) generator.Problem {
	// Turbulent kinetic energy per mass k = 0.5 (u^2+v^2+w^2).
	uHund := limit(1, 500)
	vHund := limit(1, 500)
	wHund := limit(1, 500)
	u := float64(uHund) / 100.0
	v := float64(vHund) / 100.0
	w := float64(wHund) / 100.0
	k := 0.5 * (u*u + v*v + w*w)
	ans := fmt4(k)
	q := fmt.Sprintf("A turbulent flow has fluctuation rms components %s m/s, %s m/s and %s m/s along x, y and z. Compute the turbulent kinetic energy per unit mass $k = \\frac{1}{2}(\\overline{u'^2}+\\overline{v'^2}+\\overline{w'^2})$ in m²/s².", fmt2(u), fmt2(v), fmt2(w))
	ex := fmt.Sprintf("Summing half the mean-square fluctuations gives $k = %s$ m²/s².", ans)
	return mkProblem(cid, "bt_reynolds_avg_tke", kp, q, ans, ex, meta("m²/s²", "L² T^-2", "nonnegative turbulent kinetic energy", "three-component velocity fluctuation statistics", "statistically homogeneous turbulent flow with zero mean fluctuations", "all zero rms gives zero TKE"), map[string]string{
		"u_rms_ms": fmt2(u),
		"v_rms_ms": fmt2(v),
		"w_rms_ms": fmt2(w),
	})
}

// 50. fluids.bt.kolmogorov_cascade

func genKolmogorovKP1(cid string, kp int) generator.Problem {
	// Kolmogorov length eta = (nu^3/eps)^(1/4), in mm.
	nuHund := limit(1, 1000)
	epsMilli := limit(1, 100000)
	nu := float64(nuHund) * 1e-8 // mm^2/s to m^2/s
	eps := float64(epsMilli) / 1000.0
	etaMm := math.Pow(nu*nu*nu/eps, 0.25) * 1000.0
	ans := fmt4(etaMm)
	q := fmt.Sprintf("A turbulent flow has kinematic viscosity %s mm²/s and dissipation rate %s m²/s³. Compute the Kolmogorov length scale $\\eta = (\\nu^3/\\varepsilon)^{1/4}$ in mm.", fmt2(float64(nuHund)/100.0), fmt3(eps))
	ex := fmt.Sprintf("Converting viscosity to SI and evaluating $(\\nu^3/\\varepsilon)^{1/4}$ gives %s mm.", ans)
	return mkProblem(cid, "bt_kolmogorov_dissipation_scale", kp, q, ans, ex, meta("mm", "L", "positive dissipation length scale", "homogeneous isotropic turbulence", "fully developed high-Reynolds-number turbulence with local isotropy", "eps -> infinity gives eta -> 0"), map[string]string{
		"nu_mm2s":  fmt2(float64(nuHund) / 100.0),
		"eps_m2s3": fmt3(eps),
	})
}

func genKolmogorovKP2(cid string, kp int) generator.Problem {
	// Inertial-range energy spectrum E(k) = 1.5 eps^(2/3) k^(-5/3).
	epsHund := limit(10, 10000)
	k := limit(1, 100)
	eps := float64(epsHund) / 100.0
	Ek := 1.5 * math.Pow(eps, 2.0/3.0) * math.Pow(float64(k), -5.0/3.0)
	ans := fmt4(Ek)
	q := fmt.Sprintf("In the inertial subrange a turbulent flow has dissipation rate %s m²/s³. Using the Kolmogorov spectrum $E(k) = 1.5\\varepsilon^{2/3}k^{-5/3}$, compute E(k) in m³/s² at wavenumber %d 1/m.", fmt2(eps), k)
	ex := fmt.Sprintf("Evaluating the Kolmogorov five-thirds spectrum gives $E(k) = %s$ m³/s².", ans)
	return mkProblem(cid, "bt_kolmogorov_energy_spectrum", kp, q, ans, ex, meta("m³/s²", "L³ T^-2", "positive spectral energy density", "inertial-range Fourier wavenumber k", "homogeneous isotropic turbulence with Kolmogorov constant 1.5", "k -> infinity gives E -> 0"), map[string]string{
		"eps_m2s3": fmt2(eps),
		"k_invm":   strconv.Itoa(k),
	})
}

func genKolmogorovKP3(cid string, kp int) generator.Problem {
	// Kolmogorov velocity scale u_eta = (nu eps)^(1/4), in mm/s.
	nuHund := limit(1, 1000)
	epsHund := limit(10, 10000)
	nuMm2 := float64(nuHund) / 100.0
	eps := float64(epsHund) / 100.0
	nu := nuMm2 * 1e-6
	uEtaMm := math.Pow(nu*eps, 0.25) * 1000.0
	ans := fmt2(uEtaMm)
	q := fmt.Sprintf("A turbulent flow has kinematic viscosity %s mm²/s and dissipation rate %s m²/s³. Compute the Kolmogorov velocity scale $u_\\eta = (\\nu\\varepsilon)^{1/4}$ in mm/s.", fmt2(nuMm2), fmt2(eps))
	ex := fmt.Sprintf("Evaluating $(\\nu\\varepsilon)^{1/4}$ in SI and converting to mm/s gives %s mm/s.", ans)
	return mkProblem(cid, "bt_kolmogorov_velocity_scale", kp, q, ans, ex, meta("mm/s", "L T^-1", "positive microscale velocity", "Kolmogorov dissipation range", "locally isotropic turbulence with constant dissipation rate", "dissipation rate going to zero gives zero microscale velocity"), map[string]string{
		"nu_mm2s":  fmt2(nuMm2),
		"eps_m2s3": fmt2(eps),
	})
}
