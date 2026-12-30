package thermostatmech

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// 21. thermo.pot.helmholtz

func genHelmholtzKP1(cid string, kp int) generator.Problem {
	// Delta F = Delta U - T Delta S at constant T.
	tK := 10 * limit(25, 55) // 250 to 550 K
	dU := 100 * limit(-40, 60)
	if dU == 0 {
		dU = 1200
	}
	dS := limit(-45, 55) // J/K
	if dS == 0 {
		dS = 15
	}
	dF := dU - tK*dS
	ans := strconv.Itoa(dF)
	q := fmt.Sprintf(
		"At constant temperature %d K, a process in a rigid vessel has $\\Delta U = %d$ J and $\\Delta S = %d$ J/K. Compute the Helmholtz free energy change $\\Delta F = \\Delta U - T\\Delta S$ in J.",
		tK, dU, dS,
	)
	ex := fmt.Sprintf(
		"Substituting gives $\\Delta F = %d - (%d)(%d) = %s$ J.",
		dU, tK, dS, ans,
	)
	return mkProblem(cid, "helmholtz_delta_f", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "Delta F < 0 indicates spontaneous evolution at constant T and V",
		coordinates:    "(T, V, N)",
		modelValidity:  "closed system at constant temperature",
		limitingCase:   "T -> 0 gives Delta F -> Delta U",
	}, map[string]string{
		"T":  strconv.Itoa(tK),
		"dU": strconv.Itoa(dU),
		"dS": strconv.Itoa(dS),
	})
}

func genHelmholtzKP2(cid string, kp int) generator.Problem {
	// Maximum isothermal work W_max = -Delta F = n R T ln(V2 / V1) for ideal gas.
	n := limit(2, 14)
	tK := 10 * limit(25, 60)
	v1 := limit(3, 18)
	v2 := v1 + limit(4, 36)
	wMax := float64(n) * gasR * float64(tK) * math.Log(float64(v2)/float64(v1))
	ans := fmtFloat2(wMax)
	q := fmt.Sprintf(
		"A sample of %d mol of ideal gas at %d K expands isothermally from %d L to %d L. Using $W_{\\max} = -\\Delta F = nRT\\ln(V_2/V_1)$ with $R = 8.314$ J/(mol·K), find the maximum extractable work in J. Round to 2 decimal places.",
		n, tK, v1, v2,
	)
	ex := fmt.Sprintf(
		"Because $\\Delta U = 0$ for an ideal gas isotherm, $W_{\\max} = -\\Delta F = %d(8.314)(%d)\\ln(%d/%d) = %s$ J.",
		n, tK, v2, v1, ans,
	)
	return mkProblem(cid, "helmholtz_max_work", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "W_max = -Delta F > 0 for isothermal expansion",
		coordinates:    "(n, T, V_1, V_2)",
		modelValidity:  "isothermal ideal gas coupled to a single reservoir at T",
		limitingCase:   "V2 -> V1 yields W_max -> 0",
	}, map[string]string{
		"n":  strconv.Itoa(n),
		"T":  strconv.Itoa(tK),
		"V1": strconv.Itoa(v1),
		"V2": strconv.Itoa(v2),
	})
}

func genHelmholtzKP3(cid string, kp int) generator.Problem {
	// Extract P = -(dF/dV)_T from F(T, V) = -a T^2 V - b T ln(V) => P = a T^2 + b T / V (in kPa, V in L => b in J/K, a in J/(L*K^2)).
	// Cleaner: F(T, V) = -c1 T ln(V) + c2 / V (in J, V in L) => P = -(dF/dV)_T = c1 T / V + c2 / V^2 (in kPa since 1 J/L = 1 kPa!).
	c1 := limit(10, 45)      // J/(K)
	c2 := 10 * limit(4, 30)  // J*L
	tK := 10 * limit(25, 50) // K
	vL := limit(5, 25)       // L
	pKPa := float64(c1*tK)/float64(vL) + float64(c2)/float64(vL*vL)
	ans := fmtFloat2(pKPa)
	q := fmt.Sprintf(
		"A fluid has Helmholtz free energy $F(T, V) = -%d T \\ln(V/V_0) + %d/V$ (in J with $T$ in K and $V$ in L). Using $P = -(\\partial F/\\partial V)_T$ (where 1 J/L = 1 kPa), find the pressure in kPa at $T = %d$ K and $V = %d$ L. Round to 2 decimal places.",
		c1, c2, tK, vL,
	)
	ex := fmt.Sprintf(
		"Differentiating gives $P = \\frac{%d T}{V} + \\frac{%d}{V^2} = \\frac{%d(%d)}{%d} + \\frac{%d}{%d^2} = %s$ kPa.",
		c1, c2, c1, tK, vL, c2, vL, ans,
	)
	return mkProblem(cid, "helmholtz_pressure_deriv", kp, q, ans, ex, physMeta{
		unit:           "kPa",
		dimension:      "M L^-1 T^-2",
		signConvention: "P = -(dF/dV)_T > 0",
		coordinates:    "(T, V)",
		modelValidity:  "differentiable Helmholtz potential F(T, V)",
		limitingCase:   "c2 = 0 recovers ideal-gas scaling P proportional to T/V",
	}, map[string]string{
		"c1": strconv.Itoa(c1),
		"c2": strconv.Itoa(c2),
		"T":  strconv.Itoa(tK),
		"V":  strconv.Itoa(vL),
	})
}

// 22. thermo.pot.gibbs

func genGibbsKP1(cid string, kp int) generator.Problem {
	// Delta G = Delta H - T Delta S (Delta H in kJ, Delta S in J/K -> Delta G in kJ).
	dhKJ := limit(-80, 120)
	if dhKJ == 0 {
		dhKJ = 45
	}
	dS := 5 * limit(-24, 36)
	if dS == 0 {
		dS = 60
	}
	tK := 10 * limit(25, 65)
	dgKJ := float64(dhKJ) - float64(tK*dS)/1000.0
	ans := fmtFloat2(dgKJ)
	q := fmt.Sprintf(
		"A constant-pressure process at %d K has $\\Delta H = %d$ kJ and $\\Delta S = %d$ J/K. Calculate the Gibbs free energy change $\\Delta G = \\Delta H - T\\Delta S$ in kJ. Round to 2 decimal places.",
		tK, dhKJ, dS,
	)
	ex := fmt.Sprintf(
		"Converting $T\\Delta S = %d(%d)/1000 = %s$ kJ gives $\\Delta G = %d - (%s) = %s$ kJ.",
		tK, dS, fmtFloat2(float64(tK*dS)/1000.0), dhKJ, fmtFloat2(float64(tK*dS)/1000.0), ans,
	)
	return mkProblem(cid, "gibbs_delta_g", kp, q, ans, ex, physMeta{
		unit:           "kJ",
		dimension:      "M L^2 T^-2",
		signConvention: "Delta G < 0 spontaneous at constant T and P",
		coordinates:    "(T, P, N)",
		modelValidity:  "constant-T, constant-P transformation",
		limitingCase:   "T -> 0 gives Delta G -> Delta H",
	}, map[string]string{
		"T":    strconv.Itoa(tK),
		"dHkJ": strconv.Itoa(dhKJ),
		"dS":   strconv.Itoa(dS),
	})
}

func genGibbsKP2(cid string, kp int) generator.Problem {
	// Equilibrium crossover temperature T_eq = Delta H / Delta S (Delta H in kJ, Delta S in J/K).
	dhKJ := limit(15, 110)
	dS := 5 * limit(8, 50) // 40 to 250 J/K
	tEq := float64(dhKJ) * 1000.0 / float64(dS)
	ans := fmtFloat2(tEq)
	q := fmt.Sprintf(
		"A chemical reaction at constant pressure has $\\Delta H = %d$ kJ and $\\Delta S = %d$ J/K (assumed temperature independent). Find the equilibrium crossover temperature $T_{\\text{eq}}$ in K where $\\Delta G = 0$. Round to 2 decimal places.",
		dhKJ, dS,
	)
	ex := fmt.Sprintf(
		"Setting $\\Delta G = \\Delta H - T_{\\text{eq}}\\Delta S = 0$ gives $T_{\\text{eq}} = \\frac{%d \\times 10^3}{%d} = %s$ K.",
		dhKJ, dS, ans,
	)
	return mkProblem(cid, "gibbs_crossover_temp", kp, q, ans, ex, physMeta{
		unit:           "K",
		dimension:      "Theta",
		signConvention: "positive Kelvin crossover temperature when Delta H and Delta S share sign",
		coordinates:    "(Delta H, Delta S)",
		modelValidity:  "constant enthalpy and entropy changes over temperature",
		limitingCase:   "T > T_eq gives Delta G < 0 when Delta H > 0 and Delta S > 0",
	}, map[string]string{
		"dHkJ": strconv.Itoa(dhKJ),
		"dS":   strconv.Itoa(dS),
	})
}

func genGibbsKP3(cid string, kp int) generator.Problem {
	// Isothermal pressure shift of Gibbs free energy for an ideal gas: Delta G = n R T ln(P2 / P1).
	n := limit(2, 12)
	tK := 10 * limit(26, 60)
	p1 := 10 * limit(5, 25)
	p2 := 10 * limit(6, 45)
	for p2 == p1 {
		p2 += 20
	}
	dG := float64(n) * gasR * float64(tK) * math.Log(float64(p2)/float64(p1))
	ans := fmtFloat2(dG)
	q := fmt.Sprintf(
		"A sample of %d mol of an ideal gas at constant temperature %d K changes pressure from %d kPa to %d kPa. Using $\\Delta G = nRT\\ln(P_2/P_1)$ with $R = 8.314$ J/(mol·K), find $\\Delta G$ in J. Round to 2 decimal places.",
		n, tK, p1, p2,
	)
	ex := fmt.Sprintf(
		"Integrating $dG = V\\,dP = (nRT/P)\\,dP$ gives $\\Delta G = %d(8.314)(%d)\\ln(%d/%d) = %s$ J.",
		n, tK, p2, p1, ans,
	)
	return mkProblem(cid, "gibbs_pressure_shift", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "Delta G > 0 upon isothermal compression (P2 > P1)",
		coordinates:    "(T, P, n)",
		modelValidity:  "isothermal ideal gas with dG = V dP",
		limitingCase:   "P2 -> P1 gives Delta G -> 0",
	}, map[string]string{
		"n":  strconv.Itoa(n),
		"T":  strconv.Itoa(tK),
		"P1": strconv.Itoa(p1),
		"P2": strconv.Itoa(p2),
	})
}

// 23. thermo.pot.maxwell_relations

func genMaxwellKP1(cid string, kp int) generator.Problem {
	// Isothermal compression entropy shift of a solid via Maxwell relation: Delta S = -alpha * V * Delta P.
	// alpha in 10^-5 K^-1 (2 to 15), V in L (0.5 to 5.0 => 10^-3 m^3), Delta P in MPa (20 to 250 => 10^6 Pa).
	// Notice: (10^-5) * (10^-3) * (10^6) = 10^-2 J/K!
	alpha5 := limit(2, 18) // x 10^-5 K^-1
	vIdx := limit(5, 45)   // 0.5 to 4.5 L
	vL := float64(vIdx) / 10.0
	dPMPa := 10 * limit(2, 25) // 20 to 250 MPa
	dS := -(float64(alpha5) * 1e-5) * (vL * 1e-3) * (float64(dPMPa) * 1e6)
	ans := fmtFloat2(dS)
	q := fmt.Sprintf(
		"A metal block of volume %s L has isobaric volume expansivity $\\alpha = %d \\times 10^{-5}$ K⁻¹. Its pressure is increased isothermally by %d MPa. Using the Maxwell relation $(\\partial S/\\partial P)_T = -\\alpha V$, estimate $\\Delta S$ in J/K. Round to 2 decimal places.",
		fmtClean(vL), alpha5, dPMPa,
	)
	ex := fmt.Sprintf(
		"With $V = %s \\times 10^{-3}$ m³, $\\Delta S \\approx -(%d \\times 10^{-5})(%s \\times 10^{-3})(%d \\times 10^6) = %s$ J/K.",
		fmtClean(vL), alpha5, fmtClean(vL), dPMPa, ans,
	)
	return mkProblem(cid, "maxwell_solid_ds", kp, q, ans, ex, physMeta{
		unit:           "J/K",
		dimension:      "M L^2 T^-2 Theta^-1",
		signConvention: "(dS/dP)_T = -(dV/dT)_P = -alpha V",
		coordinates:    "(T, P)",
		modelValidity:  "weakly compressible condensed phase with constant alpha and V",
		limitingCase:   "alpha = 0 (water at 4 degC) yields Delta S = 0",
	}, map[string]string{
		"alpha5": strconv.Itoa(alpha5),
		"vL":     fmtClean(vL),
		"dPMPa":  strconv.Itoa(dPMPa),
	})
}

func genMaxwellKP2(cid string, kp int) generator.Problem {
	// Thermodynamic equation of state (dU/dV)_T = T (dP/dT)_V - P for a van der Waals gas => a * n^2 / V^2 (internal pressure in kPa).
	// Compute internal energy change Delta U = a n^2 (1/V1 - 1/V2) in J during isothermal expansion of van der Waals gas.
	n := limit(2, 8)
	aIdx := limit(15, 65) // 0.15 to 0.65 Pa*m^6/mol^2
	aVal := float64(aIdx) / 100.0
	v1L := limit(2, 12) // L
	v2L := v1L + limit(4, 24)
	dU := 1000.0 * aVal * float64(n*n) * float64(v2L-v1L) / float64(v1L*v2L)
	ans := fmtFloat2(dU)
	q := fmt.Sprintf(
		"Using $(\\partial U/\\partial V)_T = T(\\partial P/\\partial T)_V - P = a n^2/V^2$ for a van der Waals gas, find $\\Delta U$ in J when %d mol ($a = %s$ Pa·m⁶/mol²) expands isothermally from %d L to %d L. Round to 2 decimal places.",
		n, fmtFloat2(aVal), v1L, v2L,
	)
	ex := fmt.Sprintf(
		"Integrating $a n^2 / V^2$ from $V_1 = %d \\times 10^{-3}$ m³ to $V_2 = %d \\times 10^{-3}$ m³ yields $\\Delta U = a n^2(1/V_1 - 1/V_2) = %s$ J.",
		v1L, v2L, ans,
	)
	return mkProblem(cid, "maxwell_vdw_du", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "Delta U > 0 during isothermal expansion against attractive forces",
		coordinates:    "(T, V)",
		modelValidity:  "van der Waals gas obeying (dU/dV)_T = a n^2 / V^2",
		limitingCase:   "a -> 0 recovers ideal gas Delta U = 0",
	}, map[string]string{
		"n":   strconv.Itoa(n),
		"a":   fmtFloat2(aVal),
		"V1L": strconv.Itoa(v1L),
		"V2L": strconv.Itoa(v2L),
	})
}

func genMaxwellKP3(cid string, kp int) generator.Problem {
	// Reversible isothermal heat Q = T Delta S = -T alpha V Delta P for a compressed liquid/solid.
	tK := 10 * limit(27, 45)
	alpha5 := limit(3, 18) // x 10^-5 K^-1
	vIdx := limit(5, 35)   // 0.5 to 3.5 L
	vL := float64(vIdx) / 10.0
	dPMPa := 10 * limit(2, 20)
	qJ := -float64(tK) * (float64(alpha5) * 1e-5) * (vL * 1e-3) * (float64(dPMPa) * 1e6)
	ans := fmtFloat2(qJ)
	q := fmt.Sprintf(
		"A solid sample of volume %s L and thermal expansivity $\\alpha = %d \\times 10^{-5}$ K⁻¹ is compressed reversibly and isothermally at %d K by $\\Delta P = %d$ MPa. Using $Q = T\\Delta S \\approx -T\\alpha V\\Delta P$, find the heat $Q$ absorbed by the solid in J. Round to 2 decimal places.",
		fmtClean(vL), alpha5, tK, dPMPa,
	)
	ex := fmt.Sprintf(
		"Evaluating $Q = -(%d)(%d \\times 10^{-5})(%s \\times 10^{-3})(%d \\times 10^6) = %s$ J (negative means heat is rejected).",
		tK, alpha5, fmtClean(vL), dPMPa, ans,
	)
	return mkProblem(cid, "maxwell_isothermal_q", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "Q > 0 absorbed by system, Q < 0 rejected to bath",
		coordinates:    "(T, P)",
		modelValidity:  "reversible isothermal compression of condensed matter with constant alpha",
		limitingCase:   "dP -> 0 yields Q -> 0",
	}, map[string]string{
		"T":      strconv.Itoa(tK),
		"alpha5": strconv.Itoa(alpha5),
		"vL":     fmtClean(vL),
		"dPMPa":  strconv.Itoa(dPMPa),
	})
}

// 24. thermo.pot.thermodynamic_identities

func genThermoIdentKP1(cid string, kp int) generator.Problem {
	// C_P - C_V = T * V * alpha^2 / kappa_T.
	// T in K (250..500), V in 10^-4 m^3 (1..15), alpha in 10^-5 K^-1 (3..15), kappa_T in 10^-11 Pa^-1 (1..10).
	// T * (V4 * 1e-4) * (alpha5^2 * 1e-10) / (kap11 * 1e-11) = T * V4 * alpha5^2 / kap11 * 1e-3 J/K!
	tK := 10 * limit(25, 50)
	v4 := limit(2, 16)     // x 10^-4 m^3
	alpha5 := limit(4, 16) // x 10^-5 K^-1
	kap11 := limit(1, 9)   // x 10^-11 Pa^-1
	diff := float64(tK*v4*alpha5*alpha5) * 1e-3 / float64(kap11)
	ans := fmtFloat2(diff)
	q := fmt.Sprintf(
		"A crystal of volume $%d \\times 10^{-4}$ m³ at %d K has thermal expansivity $\\alpha = %d \\times 10^{-5}$ K⁻¹ and isothermal compressibility $\\kappa_T = %d \\times 10^{-11}$ Pa⁻¹. Compute $C_P - C_V = T V \\alpha^2 / \\kappa_T$ in J/K. Round to 2 decimal places.",
		v4, tK, alpha5, kap11,
	)
	ex := fmt.Sprintf(
		"Substituting gives $C_P - C_V = \\frac{(%d)(%d \\times 10^{-4})(%d \\times 10^{-5})^2}{%d \\times 10^{-11}} = %s$ J/K.",
		tK, v4, alpha5, kap11, ans,
	)
	return mkProblem(cid, "ident_cp_minus_cv", kp, q, ans, ex, physMeta{
		unit:           "J/K",
		dimension:      "M L^2 T^-2 Theta^-1",
		signConvention: "C_P - C_V >= 0 since kappa_T > 0",
		coordinates:    "(T, V, alpha, kappa_T)",
		modelValidity:  "exact thermodynamic identity for any homogeneous isotropic phase",
		limitingCase:   "alpha -> 0 gives C_P = C_V",
	}, map[string]string{
		"T":      strconv.Itoa(tK),
		"V4":     strconv.Itoa(v4),
		"alpha5": strconv.Itoa(alpha5),
		"kap11":  strconv.Itoa(kap11),
	})
}

func genThermoIdentKP2(cid string, kp int) generator.Problem {
	// Adiabatic compressibility kappa_S = kappa_T * (C_V / C_P) (in 10^-11 Pa^-1).
	kapT := float64(limit(15, 95)) / 10.0 // x 10^-11 Pa^-1
	cV := 5 * limit(10, 45)
	cP := cV + limit(4, 30)
	kapS := kapT * float64(cV) / float64(cP)
	ans := fmtFloat2(kapS)
	q := fmt.Sprintf(
		"A liquid has isothermal compressibility $\\kappa_T = %s \\times 10^{-11}$ Pa⁻¹, $C_V = %d$ J/K and $C_P = %d$ J/K. Using $\\kappa_T / \\kappa_S = C_P / C_V$, find its adiabatic compressibility $\\kappa_S$ in units of $10^{-11}$ Pa⁻¹. Round to 2 decimal places.",
		fmtClean(kapT), cV, cP,
	)
	ex := fmt.Sprintf(
		"From $\\kappa_S = \\kappa_T \\frac{C_V}{C_P} = (%s)\\frac{%d}{%d} = %s$ (in units of $10^{-11}$ Pa⁻¹).",
		fmtClean(kapT), cV, cP, ans,
	)
	return mkProblem(cid, "ident_kappa_s", kp, q, ans, ex, physMeta{
		unit:           "1e-11 Pa^-1",
		dimension:      "M^-1 L T^2",
		signConvention: "0 < kappa_S <= kappa_T because C_P >= C_V",
		coordinates:    "(kappa_T, C_V, C_P)",
		modelValidity:  "exact Jacobian identity for any equilibrium fluid or solid",
		limitingCase:   "C_P -> C_V gives kappa_S -> kappa_T",
	}, map[string]string{
		"kapT": fmtClean(kapT),
		"CV":   strconv.Itoa(cV),
		"CP":   strconv.Itoa(cP),
	})
}

func genThermoIdentKP3(cid string, kp int) generator.Problem {
	// Thermal stress in a rigid container: Delta P = (alpha / kappa_T) * Delta T in MPa.
	// alpha in 10^-5 K^-1 (3..18), kappa_T in 10^-11 Pa^-1 (1..12), Delta T in K (5..45).
	// (alpha5 * 1e-5 / (kap11 * 1e-11)) * dT = (alpha5 / kap11) * dT * 10^6 Pa = (alpha5 * dT / kap11) MPa!
	alpha5 := limit(3, 18)
	kap11 := limit(1, 12)
	dT := limit(5, 45)
	dPMPa := float64(alpha5*dT) / float64(kap11)
	ans := fmtFloat2(dPMPa)
	q := fmt.Sprintf(
		"A confined solid with $\\alpha = %d \\times 10^{-5}$ K⁻¹ and $\\kappa_T = %d \\times 10^{-11}$ Pa⁻¹ is heated at strictly constant volume by $\\Delta T = %d$ K. Using $(\\partial P/\\partial T)_V = \\alpha / \\kappa_T$, estimate the pressure rise $\\Delta P$ in MPa. Round to 2 decimal places.",
		alpha5, kap11, dT,
	)
	ex := fmt.Sprintf(
		"Evaluating $\\Delta P = \\frac{\\alpha}{\\kappa_T}\\Delta T = \\frac{%d \\times 10^{-5}}{%d \\times 10^{-11}}(%d) = %s$ MPa.",
		alpha5, kap11, dT, ans,
	)
	return mkProblem(cid, "ident_thermal_stress", kp, q, ans, ex, physMeta{
		unit:           "MPa",
		dimension:      "M L^-1 T^-2",
		signConvention: "positive thermal pressure rise for alpha > 0 and Delta T > 0",
		coordinates:    "(alpha, kappa_T, Delta T)",
		modelValidity:  "small constant-volume heating of a condensed phase",
		limitingCase:   "Delta T -> 0 gives Delta P -> 0",
	}, map[string]string{
		"alpha5": strconv.Itoa(alpha5),
		"kap11":  strconv.Itoa(kap11),
		"dT":     strconv.Itoa(dT),
	})
}

// 25. thermo.pot.chemical_potential

func genChemPotKP1(cid string, kp int) generator.Problem {
	// Ideal gas chemical potential shift Delta mu = R T ln(P2 / P1) in J/mol.
	tK := 10 * limit(24, 65)
	p1 := 10 * limit(4, 25)
	p2 := 10 * limit(5, 55)
	for p2 == p1 {
		p2 += 10
	}
	dMu := gasR * float64(tK) * math.Log(float64(p2)/float64(p1))
	ans := fmtFloat2(dMu)
	q := fmt.Sprintf(
		"An ideal gas at %d K changes pressure isothermally from %d kPa to %d kPa. Using $\\Delta \\mu = RT\\ln(P_2/P_1)$ with $R = 8.314$ J/(mol·K), calculate the molar chemical potential shift $\\Delta \\mu$ in J/mol. Round to 2 decimal places.",
		tK, p1, p2,
	)
	ex := fmt.Sprintf(
		"Substituting gives $\\Delta \\mu = (8.314)(%d)\\ln(%d/%d) = %s$ J/mol.",
		tK, p2, p1, ans,
	)
	return mkProblem(cid, "chempot_ideal_shift", kp, q, ans, ex, physMeta{
		unit:           "J/mol",
		dimension:      "M L^2 T^-2 N^-1",
		signConvention: "Delta mu > 0 when pressure increases at fixed T",
		coordinates:    "(T, P)",
		modelValidity:  "ideal gas at constant temperature",
		limitingCase:   "P2 = P1 gives Delta mu = 0",
	}, map[string]string{
		"T":  strconv.Itoa(tK),
		"P1": strconv.Itoa(p1),
		"P2": strconv.Itoa(p2),
	})
}

func genChemPotKP2(cid string, kp int) generator.Problem {
	// Diffusive entropy production Delta S = (mu1 - mu2) * dn / T when dn moles cross from chamber 1 to chamber 2.
	tK := 10 * limit(25, 50)
	mu2 := 100 * limit(-30, 10)
	mu1 := mu2 + 100*limit(5, 45)
	dn := float64(limit(5, 45)) / 10.0 // mol
	dS := float64(mu1-mu2) * dn / float64(tK)
	ans := fmtFloat2(dS)
	q := fmt.Sprintf(
		"Two large chambers at %d K have molar chemical potentials $\\mu_1 = %d$ J/mol and $\\mu_2 = %d$ J/mol. If %s mol diffuses spontaneously from chamber 1 to chamber 2, find the total entropy produced $\\Delta S = (\\mu_1 - \\mu_2)\\Delta n / T$ in J/K. Round to 2 decimal places.",
		tK, mu1, mu2, fmtClean(dn),
	)
	ex := fmt.Sprintf(
		"Evaluating $\\Delta S = \\frac{(%d - (%d))(%s)}{%d} = %s$ J/K (positive, confirming flow from higher to lower chemical potential).",
		mu1, mu2, fmtClean(dn), tK, ans,
	)
	return mkProblem(cid, "chempot_diffusive_ds", kp, q, ans, ex, physMeta{
		unit:           "J/K",
		dimension:      "M L^2 T^-2 Theta^-1",
		signConvention: "Delta S > 0 when particles move from higher mu_1 to lower mu_2",
		coordinates:    "(mu_1, mu_2, T, Delta n)",
		modelValidity:  "small particle transfer between reservoirs at constant T",
		limitingCase:   "mu_1 = mu_2 gives diffusive equilibrium with Delta S = 0",
	}, map[string]string{
		"T":   strconv.Itoa(tK),
		"mu1": strconv.Itoa(mu1),
		"mu2": strconv.Itoa(mu2),
		"dn":  fmtClean(dn),
	})
}

func genChemPotKP3(cid string, kp int) generator.Problem {
	// Barometric atmosphere P(z) = P0 * exp(-M g z / (R T)) with g = 9.8 m/s^2.
	p0 := 10 * limit(8, 25)              // kPa
	mG := limit(16, 48)                  // g/mol -> M = mG / 1000 kg/mol
	tK := 10 * limit(24, 36)             // K
	zKm := float64(limit(10, 80)) / 10.0 // 1.0 to 8.0 km -> z = zKm * 1000 m
	// Notice M * z = (mG / 1000) * (zKm * 1000) = mG * zKm!
	pZ := float64(p0) * math.Exp(-(float64(mG)*9.8*zKm)/(gasR*float64(tK)))
	ans := fmtFloat2(pZ)
	q := fmt.Sprintf(
		"An isothermal ideal gas of molar mass %d g/mol sits in uniform gravity ($g = 9.8$ m/s²) at %d K with base pressure %d kPa at $z = 0$. Using $P(z) = P_0 e^{-Mgz/(RT)}$ and $R = 8.314$ J/(mol·K), find the equilibrium pressure in kPa at altitude %s km. Round to 2 decimal places.",
		mG, tK, p0, fmtClean(zKm),
	)
	ex := fmt.Sprintf(
		"The exponent is $-\\frac{(%d \\times 10^{-3})(9.8)(%s \\times 10^3)}{8.314 \\times %d}$, yielding $P(z) = %s$ kPa.",
		mG, fmtClean(zKm), tK, ans,
	)
	return mkProblem(cid, "chempot_barometric", kp, q, ans, ex, physMeta{
		unit:           "kPa",
		dimension:      "M L^-1 T^-2",
		signConvention: "total potential mu_int(z) + M g z = const",
		coordinates:    "(z, P, T)",
		modelValidity:  "isothermal ideal gas in uniform gravitational field",
		limitingCase:   "z -> 0 gives P -> P0; z -> infinity gives P -> 0",
	}, map[string]string{
		"mG":  strconv.Itoa(mG),
		"T":   strconv.Itoa(tK),
		"P0":  strconv.Itoa(p0),
		"zKm": fmtClean(zKm),
	})
}

// 26. thermo.pot.gibbs_duhem

func genGibbsDuhemKP1(cid string, kp int) generator.Problem {
	// Euler extensivity: U = T S - P V + mu n -> solve for U in J.
	tK := 10 * limit(25, 50)
	sJK := limit(20, 80)
	pKPa := 10 * limit(8, 30)
	vL := limit(5, 25)
	mu := 50 * limit(-15, 20)
	if mu == 0 {
		mu = 150
	}
	n := limit(2, 10)
	uJ := tK*sJK - pKPa*vL + mu*n
	ans := strconv.Itoa(uJ)
	q := fmt.Sprintf(
		"A homogeneous extensive fluid of %d mol has $T = %d$ K, $S = %d$ J/K, $P = %d$ kPa, $V = %d$ L and molar chemical potential $\\mu = %d$ J/mol. Using Euler's relation $U = TS - PV + \\mu n$, compute its internal energy $U$ in J.",
		n, tK, sJK, pKPa, vL, mu,
	)
	ex := fmt.Sprintf(
		"With $1\\text{ kPa}\\cdot\\text{L} = 1\\text{ J}$, $U = (%d)(%d) - (%d)(%d) + (%d)(%d) = %s$ J.",
		tK, sJK, pKPa, vL, mu, n, ans,
	)
	return mkProblem(cid, "gibbs_duhem_euler", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "Euler extensivity U = TS - PV + mu n",
		coordinates:    "(S, V, n)",
		modelValidity:  "first-order homogeneous extensive thermodynamic system",
		limitingCase:   "scaling (S, V, n) by lambda scales U by lambda",
	}, map[string]string{
		"n":  strconv.Itoa(n),
		"T":  strconv.Itoa(tK),
		"S":  strconv.Itoa(sJK),
		"P":  strconv.Itoa(pKPa),
		"V":  strconv.Itoa(vL),
		"mu": strconv.Itoa(mu),
	})
}

func genGibbsDuhemKP2(cid string, kp int) generator.Problem {
	// Pure-substance Gibbs-Duhem: d mu = -s dT + v dP (s in J/(mol*K), v in L/mol, dP in kPa -> v*dP in J/mol).
	sM := limit(40, 140)
	vL := float64(limit(10, 80)) / 100.0 // 0.10 to 0.80 L/mol
	dT := limit(-15, 25)
	if dT == 0 {
		dT = 10
	}
	dPKPa := 10 * limit(-15, 35)
	if dPKPa == 0 {
		dPKPa = 100
	}
	dMu := -float64(sM*dT) + vL*float64(dPKPa)
	ans := fmtFloat2(dMu)
	q := fmt.Sprintf(
		"A pure substance has molar entropy $s = %d$ J/(mol·K) and molar volume $v = %s$ L/mol. Using the Gibbs-Duhem equation $\\Delta \\mu \\approx -s\\Delta T + v\\Delta P$ (where 1 L·kPa = 1 J), find $\\Delta \\mu$ in J/mol for $\\Delta T = %d$ K and $\\Delta P = %d$ kPa. Round to 2 decimal places.",
		sM, fmtClean(vL), dT, dPKPa,
	)
	ex := fmt.Sprintf(
		"Substituting gives $\\Delta \\mu = -(%d)(%d) + (%s)(%d) = %s$ J/mol.",
		sM, dT, fmtClean(vL), dPKPa, ans,
	)
	return mkProblem(cid, "gibbs_duhem_pure", kp, q, ans, ex, physMeta{
		unit:           "J/mol",
		dimension:      "M L^2 T^-2 N^-1",
		signConvention: "d mu = -s dT + v dP",
		coordinates:    "(T, P)",
		modelValidity:  "small shift within a single phase of a pure substance",
		limitingCase:   "dP = 0 gives d mu / dT = -s < 0",
	}, map[string]string{
		"s":  strconv.Itoa(sM),
		"vL": fmtClean(vL),
		"dT": strconv.Itoa(dT),
		"dP": strconv.Itoa(dPKPa),
	})
}

func genGibbsDuhemKP3(cid string, kp int) generator.Problem {
	// Binary mixture constant T, P: x1 d mu1 + (1 - x1) d mu2 = 0 => d mu2 = -(x1 / (1 - x1)) d mu1.
	x1Pct := limit(10, 85) // mole percent of component 1
	x1 := float64(x1Pct) / 100.0
	x2 := 1.0 - x1
	dMu1 := 10 * limit(-40, 50)
	if dMu1 == 0 {
		dMu1 = 120
	}
	dMu2 := -(x1 / x2) * float64(dMu1)
	ans := fmtFloat2(dMu2)
	q := fmt.Sprintf(
		"In a binary solution at constant $T$ and $P$, component 1 has mole fraction $x_1 = %s$ (and $x_2 = %s$). If a composition change shifts $\\mu_1$ by $\\Delta \\mu_1 = %d$ J/mol, use the Gibbs-Duhem relation $x_1\\Delta\\mu_1 + x_2\\Delta\\mu_2 = 0$ to find $\\Delta \\mu_2$ in J/mol. Round to 2 decimal places.",
		fmtFloat2(x1), fmtFloat2(x2), dMu1,
	)
	ex := fmt.Sprintf(
		"Solving gives $\\Delta \\mu_2 = -\\frac{%s}{%s}(%d) = %s$ J/mol.",
		fmtFloat2(x1), fmtFloat2(x2), dMu1, ans,
	)
	return mkProblem(cid, "gibbs_duhem_binary", kp, q, ans, ex, physMeta{
		unit:           "J/mol",
		dimension:      "M L^2 T^-2 N^-1",
		signConvention: "x_1 d mu_1 + x_2 d mu_2 = 0 so shifts have opposite sign",
		coordinates:    "(x_1, mu_1, mu_2) at fixed T, P",
		modelValidity:  "homogeneous binary mixture at constant temperature and pressure",
		limitingCase:   "x_1 -> 0 gives d mu_2 -> 0 (pure solvent limit)",
	}, map[string]string{
		"x1":   fmtFloat2(x1),
		"dMu1": strconv.Itoa(dMu1),
	})
}

// 27. thermo.pot.phase_coexistence

func genPhaseCoexKP1(cid string, kp int) generator.Problem {
	// Gibbs phase rule with chemical reactions: F = (C - R) - Phi + 2.
	// Vary species S in [2..8], reactions R in [0..2], phases Phi in [1..S-R+1] with F >= 0.
	cSpecies := limit(2, 9)
	rxn := limit(0, min(2, cSpecies-1))
	cEff := cSpecies - rxn
	maxPhi := cEff + 2
	if maxPhi > 6 {
		maxPhi = 6
	}
	phi := limit(1, maxPhi)
	f := cEff - phi + 2
	ans := strconv.Itoa(f)
	q := fmt.Sprintf(
		"A thermodynamic equilibrium system contains %d chemical species subject to %d independent chemical reaction equilibrium constraint(s), coexisting across %d homogeneous phase(s). Using the Gibbs phase rule $F = (S - R) - \\Phi + 2$, how many independent intensive degrees of freedom $F$ does the system possess?",
		cSpecies, rxn, phi,
	)
	ex := fmt.Sprintf(
		"The effective component count is $C = %d - %d = %d$, so $F = %d - %d + 2 = %s$.",
		cSpecies, rxn, cEff, cEff, phi, ans,
	)
	return mkProblem(cid, "phase_gibbs_rule", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "non-negative integer variance F = C - Phi + 2 >= 0",
		coordinates:    "(S, R, Phi)",
		modelValidity:  "bulk phases in thermal, mechanical and diffusive equilibrium without extra fields",
		limitingCase:   "pure triple point (C = 1, Phi = 3) gives F = 0",
	}, map[string]string{
		"S":   strconv.Itoa(cSpecies),
		"R":   strconv.Itoa(rxn),
		"Phi": strconv.Itoa(phi),
	})
}

func genPhaseCoexKP2(cid string, kp int) generator.Problem {
	// Coexistence temperature where two linear molar Gibbs functions intersect: mu_A(T) = hA - sA T = hB - sB T = mu_B(T).
	hA := 100 * limit(-50, 20)
	hB := hA + 100*limit(20, 90) // hB > hA (higher enthalpy phase)
	sA := limit(20, 80)
	sB := sA + limit(15, 70) // sB > sA (higher entropy phase)
	tCoex := float64(hB-hA) / float64(sB-sA)
	ans := fmtFloat2(tCoex)
	q := fmt.Sprintf(
		"At fixed pressure, phase $\\alpha$ has molar Gibbs energy $\\mu_\\alpha(T) = %d - %d T$ and phase $\\beta$ has $\\mu_\\beta(T) = %d - %d T$ (in J/mol with $T$ in K). Find their equilibrium coexistence temperature in K where $\\mu_\\alpha = \\mu_\\beta$. Round to 2 decimal places.",
		hA, sA, hB, sB,
	)
	ex := fmt.Sprintf(
		"Equating $\\mu_\\alpha(T) = \\mu_\\beta(T)$ gives $T = \\frac{%d - (%d)}{%d - %d} = %s$ K.",
		hB, hA, sB, sA, ans,
	)
	return mkProblem(cid, "phase_mu_intersect", kp, q, ans, ex, physMeta{
		unit:           "K",
		dimension:      "Theta",
		signConvention: "lowest mu(T, P) is the stable phase; coexistence occurs at equality",
		coordinates:    "(T, mu)",
		modelValidity:  "constant molar enthalpies and entropies near transition temperature",
		limitingCase:   "T < T_coex favors low-enthalpy phase alpha; T > T_coex favors phase beta",
	}, map[string]string{
		"hA": strconv.Itoa(hA),
		"sA": strconv.Itoa(sA),
		"hB": strconv.Itoa(hB),
		"sB": strconv.Itoa(sB),
	})
}

func genPhaseCoexKP3(cid string, kp int) generator.Problem {
	// Lever rule for vapor fraction f_V = (v - vL) / (vV - vL).
	vLIdx := limit(1, 9) // 0.001 to 0.009 m^3/kg
	vL := float64(vLIdx) / 1000.0
	vVIdx := limit(80, 260) // 0.80 to 2.60 m^3/kg
	vV := float64(vVIdx) / 100.0
	// Pick v strictly between vL and vV
	fracPct := limit(12, 88)
	v := round2(vL + (float64(fracPct)/100.0)*(vV-vL))
	if v <= vL {
		v = vL + 0.05
	}
	if v >= vV {
		v = vV - 0.05
	}
	fV := (v - vL) / (vV - vL)
	ans := fmtFloat2(fV)
	q := fmt.Sprintf(
		"Inside a liquid-vapor coexistence dome, saturated liquid has specific volume $v_L = %s$ m³/kg and saturated vapor has $v_V = %s$ m³/kg. If the two-phase mixture has overall specific volume $v = %s$ m³/kg, use the lever rule to find the vapor mass fraction $f_V$. Round to 2 decimal places.",
		fmtClean(vL), fmtFloat2(vV), fmtFloat2(v),
	)
	ex := fmt.Sprintf(
		"By the lever rule, $f_V = \\frac{v - v_L}{v_V - v_L} = \\frac{%s - %s}{%s - %s} = %s$.",
		fmtFloat2(v), fmtClean(vL), fmtFloat2(vV), fmtClean(vL), ans,
	)
	return mkProblem(cid, "phase_lever_rule", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "0 <= f_V <= 1 with f_L + f_V = 1",
		coordinates:    "(v_L, v_V, v)",
		modelValidity:  "two-phase equilibrium mixture at fixed T and P",
		limitingCase:   "v -> v_L gives f_V -> 0; v -> v_V gives f_V -> 1",
	}, map[string]string{
		"vL": fmtClean(vL),
		"vV": fmtFloat2(vV),
		"v":  fmtFloat2(v),
	})
}

// 28. thermo.pot.clausius_clapeyron

func genClausiusClapeyronKP1(cid string, kp int) generator.Problem {
	// Clapeyron slope dP/dT = L / (T * dv) in MPa/K.
	// L in kJ/kg (150..500), T in K (250..450), dv in 10^-5 m^3/kg (-12..-2 or +2..+18).
	// L*10^3 / (T * dv5 * 10^-5) = (L / (T * dv5)) * 10^8 Pa/K = (100 * L / (T * dv5)) MPa/K.
	lKJ := 10 * limit(15, 50)
	tK := 5 * limit(50, 90)
	dv5 := limit(-12, 18)
	if dv5 >= -1 && dv5 <= 1 {
		dv5 = -9
	}
	slopeMPaK := 100.0 * float64(lKJ) / (float64(tK) * float64(dv5))
	ans := fmtFloat2(slopeMPaK)
	q := fmt.Sprintf(
		"A substance melts at %d K with specific latent heat %d kJ/kg and specific volume jump $\\Delta v = %d \\times 10^{-5}$ m³/kg. Using the Clapeyron equation $dP/dT = L/(T\\Delta v)$, compute the coexistence slope in MPa/K. Round to 2 decimal places.",
		tK, lKJ, dv5,
	)
	ex := fmt.Sprintf(
		"Evaluating $\\frac{dP}{dT} = \\frac{%d \\times 10^3}{(%d)(%d \\times 10^{-5})} = %s$ MPa/K.",
		lKJ, tK, dv5, ans,
	)
	return mkProblem(cid, "cc_clapeyron_slope", kp, q, ans, ex, physMeta{
		unit:           "MPa/K",
		dimension:      "M L^-1 T^-2 Theta^-1",
		signConvention: "dP/dT has the same sign as Delta v since L > 0 and T > 0",
		coordinates:    "(P, T)",
		modelValidity:  "exact first-order phase coexistence slope",
		limitingCase:   "Delta s -> 0 as T -> 0 forces dP/dT -> 0",
	}, map[string]string{
		"LkJ": strconv.Itoa(lKJ),
		"T":   strconv.Itoa(tK),
		"dv5": strconv.Itoa(dv5),
	})
}

func genClausiusClapeyronKP2(cid string, kp int) generator.Problem {
	// Vapor pressure P2 = P1 * exp(-(Lm / R) * (1/T2 - 1/T1)) in kPa.
	p1 := 10 * limit(5, 18)   // kPa
	lmKJ := limit(20, 52)     // kJ/mol
	t1 := 5 * limit(56, 76)   // 280 to 380 K
	t2 := t1 + 5*limit(2, 10) // slightly warmer so P2 stays moderate
	p2 := float64(p1) * math.Exp(-(float64(lmKJ)*1000.0/gasR)*(1.0/float64(t2)-1.0/float64(t1)))
	ans := fmtFloat2(p2)
	q := fmt.Sprintf(
		"A liquid with constant molar enthalpy of vaporization $L_m = %d$ kJ/mol has vapor pressure %d kPa at %d K. Using the Clausius-Clapeyron equation $\\ln(P_2/P_1) = -(L_m/R)(1/T_2 - 1/T_1)$ with $R = 8.314$ J/(mol·K), find its vapor pressure in kPa at %d K. Round to 2 decimal places.",
		lmKJ, p1, t1, t2,
	)
	ex := fmt.Sprintf(
		"Computing $P_2 = %d \\exp\\left[-\\frac{%d \\times 10^3}{8.314}\\left(\\frac{1}{%d} - \\frac{1}{%d}\\right)\\right] = %s$ kPa.",
		p1, lmKJ, t2, t1, ans,
	)
	return mkProblem(cid, "cc_vapor_pressure", kp, q, ans, ex, physMeta{
		unit:           "kPa",
		dimension:      "M L^-1 T^-2",
		signConvention: "P2 > P1 when T2 > T1 since L_m > 0",
		coordinates:    "(P, T)",
		modelValidity:  "ideal vapor far below critical point with constant L_m and v_vap >> v_liq",
		limitingCase:   "T2 -> T1 recovers P2 -> P1",
	}, map[string]string{
		"LmkJ": strconv.Itoa(lmKJ),
		"P1":   strconv.Itoa(p1),
		"T1":   strconv.Itoa(t1),
		"T2":   strconv.Itoa(t2),
	})
}

func genClausiusClapeyronKP3(cid string, kp int) generator.Problem {
	// Pressure shift of melting point: Delta T = (T_m * dv / L) * Delta P.
	tM := 5 * limit(50, 95)
	lKJ := 10 * limit(15, 50)
	dv5 := limit(-12, 16)
	if dv5 >= -1 && dv5 <= 1 {
		dv5 = 8
	}
	dPMPa := 10 * limit(5, 50) // 50 to 500 MPa
	// Delta T = T_m * (dv5 * 1e-5) * (dPMPa * 1e6) / (lKJ * 1e3) = T_m * dv5 * dPMPa / (100 * lKJ)
	dT := float64(tM*dv5*dPMPa) / (100.0 * float64(lKJ))
	ans := fmtFloat2(dT)
	q := fmt.Sprintf(
		"A crystal melts at %d K with latent heat %d kJ/kg and specific volume change $\\Delta v = %d \\times 10^{-5}$ m³/kg. Estimate the melting-point shift $\\Delta T_m \\approx (T_m \\Delta v / L)\\Delta P$ in K when pressure rises by %d MPa. Round to 2 decimal places.",
		tM, lKJ, dv5, dPMPa,
	)
	ex := fmt.Sprintf(
		"Substituting gives $\\Delta T_m = \\frac{(%d)(%d \\times 10^{-5})(%d \\times 10^6)}{%d \\times 10^3} = %s$ K.",
		tM, dv5, dPMPa, lKJ, ans,
	)
	return mkProblem(cid, "cc_melt_shift", kp, q, ans, ex, physMeta{
		unit:           "K",
		dimension:      "Theta",
		signConvention: "Delta T_m < 0 for anomalous melting (Delta v < 0), > 0 for normal melting",
		coordinates:    "(T_m, P)",
		modelValidity:  "linear Clapeyron approximation for moderate pressure changes on solid-liquid equilibrium",
		limitingCase:   "Delta P -> 0 gives Delta T_m -> 0",
	}, map[string]string{
		"Tm":    strconv.Itoa(tM),
		"LkJ":   strconv.Itoa(lKJ),
		"dv5":   strconv.Itoa(dv5),
		"dPMPa": strconv.Itoa(dPMPa),
	})
}

// 29. thermo.pot.critical_points

func genCriticalPtsKP1(cid string, kp int) generator.Problem {
	// Van der Waals critical temperature T_c = 8a / (27 R b).
	aIdx := limit(10, 68) // 0.10 to 0.68 Pa*m^6/mol^2
	aVal := float64(aIdx) / 100.0
	bIdx := limit(20, 85) // 0.020 to 0.085 L/mol
	bL := float64(bIdx) / 1000.0
	tC := 8.0 * aVal / (27.0 * gasR * bL * 1e-3)
	ans := fmtFloat2(tC)
	q := fmt.Sprintf(
		"A van der Waals fluid has constants $a = %s$ Pa·m⁶/mol² and $b = %s$ L/mol. Using $R = 8.314$ J/(mol·K), calculate its critical temperature $T_c = \\frac{8a}{27Rb}$ in K. Round to 2 decimal places.",
		fmtFloat2(aVal), fmtClean(bL),
	)
	ex := fmt.Sprintf(
		"With $b = %s \\times 10^{-3}$ m³/mol, $T_c = \\frac{8(%s)}{27(8.314)(%s \\times 10^{-3})} = %s$ K.",
		fmtClean(bL), fmtFloat2(aVal), fmtClean(bL), ans,
	)
	return mkProblem(cid, "crit_vdw_tc", kp, q, ans, ex, physMeta{
		unit:           "K",
		dimension:      "Theta",
		signConvention: "positive critical Kelvin temperature T_c > 0",
		coordinates:    "(a, b)",
		modelValidity:  "van der Waals critical inflection point (dP/dv)_T = (d^2 P/dv^2)_T = 0",
		limitingCase:   "a -> 0 sends T_c -> 0 (no liquefaction without attraction)",
	}, map[string]string{
		"a":  fmtFloat2(aVal),
		"bL": fmtClean(bL),
	})
}

func genCriticalPtsKP2(cid string, kp int) generator.Problem {
	// Law of corresponding states: reduced pressure P_r = 8 T_r / (3 v_r - 1) - 3 / v_r^2.
	tR := float64(limit(105, 250)) / 100.0 // 1.05 to 2.50 (supercritical)
	vR := float64(limit(80, 320)) / 100.0  // 0.80 to 3.20 (> 1/3)
	pR := 8.0*tR/(3.0*vR-1.0) - 3.0/(vR*vR)
	ans := fmtFloat2(pR)
	q := fmt.Sprintf(
		"According to the van der Waals law of corresponding states, $(P_r + 3/v_r^2)(3v_r - 1) = 8T_r$. Find the reduced pressure $P_r$ at reduced temperature $T_r = %s$ and reduced molar volume $v_r = %s$. Round to 2 decimal places.",
		fmtFloat2(tR), fmtFloat2(vR),
	)
	ex := fmt.Sprintf(
		"Solving for $P_r$ gives $P_r = \\frac{8(%s)}{3(%s) - 1} - \\frac{3}{(%s)^2} = %s$.",
		fmtFloat2(tR), fmtFloat2(vR), fmtFloat2(vR), ans,
	)
	return mkProblem(cid, "crit_reduced_pr", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "dimensionless reduced coordinates P_r = P/P_c, T_r = T/T_c, v_r = v/v_c",
		coordinates:    "(P_r, v_r, T_r)",
		modelValidity:  "supercritical van der Waals fluid T_r > 1, v_r > 1/3",
		limitingCase:   "T_r = 1, v_r = 1 gives P_r = 1 exactly",
	}, map[string]string{
		"Tr": fmtFloat2(tR),
		"vr": fmtFloat2(vR),
	})
}

func genCriticalPtsKP3(cid string, kp int) generator.Problem {
	// Van der Waals critical pressure P_c = a / (27 b^2) in MPa.
	aIdx := limit(10, 68) // 0.10 to 0.68 Pa*m^6/mol^2
	aVal := float64(aIdx) / 100.0
	bIdx := limit(20, 80) // 0.020 to 0.080 L/mol
	bL := float64(bIdx) / 1000.0
	bM3 := bL * 1e-3
	pCMPa := (aVal / (27.0 * bM3 * bM3)) / 1e6
	ans := fmtFloat2(pCMPa)
	q := fmt.Sprintf(
		"A real gas has van der Waals constants $a = %s$ Pa·m⁶/mol² and $b = %s$ L/mol. Compute its critical pressure $P_c = \\frac{a}{27b^2}$ in MPa. Round to 2 decimal places.",
		fmtFloat2(aVal), fmtClean(bL),
	)
	ex := fmt.Sprintf(
		"With $b = %s \\times 10^{-3}$ m³/mol, $P_c = \\frac{%s}{27(%s \\times 10^{-3})^2} = %s$ MPa.",
		fmtClean(bL), fmtFloat2(aVal), fmtClean(bL), ans,
	)
	return mkProblem(cid, "crit_vdw_pc", kp, q, ans, ex, physMeta{
		unit:           "MPa",
		dimension:      "M L^-1 T^-2",
		signConvention: "positive critical pressure P_c > 0",
		coordinates:    "(a, b)",
		modelValidity:  "van der Waals critical point with v_c = 3b and Z_c = 3/8",
		limitingCase:   "smaller excluded volume b raises P_c as 1/b^2",
	}, map[string]string{
		"a":  fmtFloat2(aVal),
		"bL": fmtClean(bL),
	})
}

// 30. thermo.pot.chemical_equilibrium

func genChemEqKP1(cid string, kp int) generator.Problem {
	// Delta_r G^0 = -R T ln K in kJ/mol.
	tK := 10 * limit(25, 70)
	kIdx := limit(2, 50) // K from 0.2 to 50 or clean decimals
	kVal := float64(kIdx) / 2.0
	if kVal == 1.0 {
		kVal = 2.5
	}
	dg0KJ := -gasR * float64(tK) * math.Log(kVal) / 1000.0
	ans := fmtFloat2(dg0KJ)
	q := fmt.Sprintf(
		"A gas-phase reaction at %d K has equilibrium constant $K = %s$. Using $\\Delta_r G^0 = -RT\\ln K$ with $R = 8.314$ J/(mol·K), calculate $\\Delta_r G^0$ in kJ/mol. Round to 2 decimal places.",
		tK, fmtClean(kVal),
	)
	ex := fmt.Sprintf(
		"Evaluating $\\Delta_r G^0 = -(8.314)(%d)\\ln(%s)/1000 = %s$ kJ/mol.",
		tK, fmtClean(kVal), ans,
	)
	return mkProblem(cid, "chemeq_dg0", kp, q, ans, ex, physMeta{
		unit:           "kJ/mol",
		dimension:      "M L^2 T^-2 N^-1",
		signConvention: "K > 1 corresponds to Delta_r G^0 < 0",
		coordinates:    "(T, K)",
		modelValidity:  "ideal-gas chemical equilibrium referenced to standard pressure P^0",
		limitingCase:   "K = 1 gives Delta_r G^0 = 0",
	}, map[string]string{
		"T": strconv.Itoa(tK),
		"K": fmtClean(kVal),
	})
}

func genChemEqKP2(cid string, kp int) generator.Problem {
	// Law of mass action for A2(g) <=> 2 A(g): K_p = P_A^2 / P_A2 => find P_A = sqrt(K_p * P_A2) in bar.
	kpVal := float64(limit(5, 95)) / 10.0 // 0.5 to 9.5
	pA2 := float64(limit(4, 40)) / 10.0   // 0.4 to 4.0 bar
	pA := math.Sqrt(kpVal * pA2)
	ans := fmtFloat2(pA)
	q := fmt.Sprintf(
		"For the dissociation equilibrium $\\text{A}_2(g) \\rightleftharpoons 2\\text{A}(g)$ referenced to $P^0 = 1$ bar, the equilibrium constant is $K_p = %s$. If the equilibrium partial pressure of $\\text{A}_2$ is %s bar, find the equilibrium partial pressure of A in bar. Round to 2 decimal places.",
		fmtClean(kpVal), fmtClean(pA2),
	)
	ex := fmt.Sprintf(
		"From $K_p = P_{\\text{A}}^2 / P_{\\text{A}_2}$, we obtain $P_{\\text{A}} = \\sqrt{%s \\times %s} = %s$ bar.",
		fmtClean(kpVal), fmtClean(pA2), ans,
	)
	return mkProblem(cid, "chemeq_mass_action", kp, q, ans, ex, physMeta{
		unit:           "bar",
		dimension:      "M L^-1 T^-2",
		signConvention: "positive equilibrium partial pressures referenced to P^0 = 1 bar",
		coordinates:    "(K_p, P_A2)",
		modelValidity:  "ideal-gas law of mass action at fixed temperature",
		limitingCase:   "K_p -> 0 gives zero dissociation P_A -> 0",
	}, map[string]string{
		"Kp":  fmtClean(kpVal),
		"PA2": fmtClean(pA2),
	})
}

func genChemEqKP3(cid string, kp int) generator.Problem {
	// Van 't Hoff equation: K2 = K1 * exp(-(dH0 / R) * (1/T2 - 1/T1)).
	k1 := float64(limit(5, 45)) / 10.0 // 0.5 to 4.5
	dhKJ := limit(-45, 55)
	if dhKJ >= -5 && dhKJ <= 5 {
		dhKJ = 25
	}
	t1 := 10 * limit(30, 50)
	t2 := t1 + 10*limit(3, 15)
	k2 := k1 * math.Exp(-(float64(dhKJ)*1000.0/gasR)*(1.0/float64(t2)-1.0/float64(t1)))
	ans := fmtFloat2(k2)
	q := fmt.Sprintf(
		"A reaction with constant standard enthalpy $\\Delta_r H^0 = %d$ kJ/mol has equilibrium constant $K_1 = %s$ at %d K. Using the van 't Hoff equation $\\ln(K_2/K_1) = -(\\Delta_r H^0/R)(1/T_2 - 1/T_1)$ with $R = 8.314$ J/(mol·K), find $K_2$ at %d K. Round to 2 decimal places.",
		dhKJ, fmtClean(k1), t1, t2,
	)
	ex := fmt.Sprintf(
		"Evaluating $K_2 = %s \\exp\\left[-\\frac{%d \\times 10^3}{8.314}\\left(\\frac{1}{%d} - \\frac{1}{%d}\\right)\\right] = %s$.",
		fmtClean(k1), dhKJ, t2, t1, ans,
	)
	return mkProblem(cid, "chemeq_vant_hoff", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "raising T increases K if Delta H^0 > 0, decreases K if Delta H^0 < 0",
		coordinates:    "(K_1, T_1, T_2, Delta H^0)",
		modelValidity:  "constant standard reaction enthalpy over [T_1, T_2]",
		limitingCase:   "Delta H^0 = 0 leaves K independent of temperature",
	}, map[string]string{
		"dHkJ": strconv.Itoa(dhKJ),
		"K1":   fmtClean(k1),
		"T1":   strconv.Itoa(t1),
		"T2":   strconv.Itoa(t2),
	})
}
