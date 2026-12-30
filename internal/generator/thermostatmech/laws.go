package thermostatmech

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// 1. thermo.laws.zeroth_temperature

func genZerothKP1(cid string, kp int) generator.Problem {
	// Linear empirical thermometer interpolation between 0 C and 100 C.
	r0 := limit(50, 140)
	span := pickInt([]int{20, 25, 40, 50, 80, 100})
	tC := limit(10, 90)
	// Ensure clean decimal R = r0 + span * tC / 100
	rVal := float64(r0) + float64(span)*float64(tC)/100.0
	r100 := r0 + span
	ans := strconv.Itoa(tC)
	rStr := fmtClean(rVal)
	q := fmt.Sprintf(
		"A resistance thermometer reads %d ohms at 0 °C and %d ohms at 100 °C. Assuming a linear empirical scale, what temperature in °C corresponds to a reading of %s ohms?",
		r0, r100, rStr,
	)
	ex := fmt.Sprintf(
		"Interpolating linearly gives $t = 100 \\times \\frac{%s - %d}{%d - %d} = %s$ °C.",
		rStr, r0, r100, r0, ans,
	)
	return mkProblem(cid, "zeroth_linear_interp", kp, q, ans, ex, physMeta{
		unit:           "degC",
		dimension:      "Theta",
		signConvention: "empirical Celsius scale anchored at 0 and 100",
		coordinates:    "(X, t)",
		modelValidity:  "monotonic linear thermometric response in thermal equilibrium",
		limitingCase:   "X -> X0 gives t -> 0 degC; X -> X100 gives t -> 100 degC",
	}, map[string]string{
		"r0":   strconv.Itoa(r0),
		"r100": strconv.Itoa(r100),
		"r":    rStr,
	})
}

func genZerothKP2(cid string, kp int) generator.Problem {
	// Kelvin from Fahrenheit conversion across a wide 500-value range for high variety.
	tF := limit(-40, 460)
	tC := float64(tF-32) * 5.0 / 9.0
	tK := tC + 273.15
	ans := fmtFloat2(tK)
	q := fmt.Sprintf(
		"Two bodies reach thermal equilibrium at %d °F. What is their common absolute temperature in K? Use $T = \\frac{5}{9}(t_F - 32) + 273.15$ and round to 2 decimal places.",
		tF,
	)
	ex := fmt.Sprintf(
		"Converting to Celsius gives $t_C = \\frac{5}{9}(%d - 32) = %s$ °C. Adding 273.15 yields $T = %s$ K.",
		tF, fmtFloat2(tC), ans,
	)
	return mkProblem(cid, "zeroth_f_to_k", kp, q, ans, ex, physMeta{
		unit:           "K",
		dimension:      "Theta",
		signConvention: "absolute Kelvin scale T > 0",
		coordinates:    "(t_F, T)",
		modelValidity:  "exact scale conversion for equilibrium temperatures above 0 K",
		limitingCase:   "t_F = 32 degF gives T = 273.15 K",
	}, map[string]string{
		"tF": strconv.Itoa(tF),
	})
}

func genZerothKP3(cid string, kp int) generator.Problem {
	// Constant-volume ideal gas thermometer: T = T_tr * (P / P_tr).
	pTr := limit(20, 65) // kPa
	p := limit(30, 140)  // kPa
	for p == pTr {
		p = limit(30, 140)
	}
	tK := 273.16 * float64(p) / float64(pTr)
	ans := fmtFloat2(tK)
	q := fmt.Sprintf(
		"A constant-volume ideal-gas thermometer registers %d kPa at the triple point of water (273.16 K) and %d kPa when equilibrated with a thermal bath. Find the bath temperature in K. Round to 2 decimal places.",
		pTr, p,
	)
	ex := fmt.Sprintf(
		"Using $T = 273.16 \\times \\frac{P}{P_{\\text{tr}}} = 273.16 \\times \\frac{%d}{%d} = %s$ K.",
		p, pTr, ans,
	)
	return mkProblem(cid, "zeroth_gas_thermometer", kp, q, ans, ex, physMeta{
		unit:           "K",
		dimension:      "Theta",
		signConvention: "absolute gas thermometry T > 0",
		coordinates:    "(P, T) at fixed V",
		modelValidity:  "low-density ideal-gas limit P_tr -> 0",
		limitingCase:   "P -> P_tr recovers T = 273.16 K",
	}, map[string]string{
		"p_tr": strconv.Itoa(pTr),
		"p":    strconv.Itoa(p),
	})
}

// 2. thermo.laws.ideal_gas

func genIdealGasKP1(cid string, kp int) generator.Problem {
	// Solve PV = nRT for P in kPa.
	n := limit(2, 15)
	tK := 20 * limit(12, 35) // 240 to 700 K
	vL := limit(10, 60)      // liters (0.010 to 0.060 m^3); P_kPa = n * R * T / vL
	pKPa := float64(n) * gasR * float64(tK) / float64(vL)
	ans := fmtFloat2(pKPa)
	q := fmt.Sprintf(
		"A rigid tank of volume %d L holds %d mol of an ideal gas at %d K. Using $R = 8.314$ J/(mol·K), find the gas pressure in kPa. Round to 2 decimal places.",
		vL, n, tK,
	)
	ex := fmt.Sprintf(
		"With $V = %d\\text{ L} = %s\\text{ m}^3$, $P = \\frac{nRT}{V} = \\frac{%d \\times 8.314 \\times %d}{%d} = %s$ kPa.",
		vL, fmtClean(float64(vL)/1000.0), n, tK, vL, ans,
	)
	return mkProblem(cid, "ideal_gas_pressure", kp, q, ans, ex, physMeta{
		unit:           "kPa",
		dimension:      "M L^-1 T^-2",
		signConvention: "positive absolute pressure P > 0",
		coordinates:    "(P, V, T, n)",
		modelValidity:  "dilute classical gas with negligible molecular volume and attractions",
		limitingCase:   "V -> infinity gives P -> 0",
	}, map[string]string{
		"n":  strconv.Itoa(n),
		"T":  strconv.Itoa(tK),
		"vL": strconv.Itoa(vL),
	})
}

func genIdealGasKP2(cid string, kp int) generator.Problem {
	// Combined gas law: P2 = P1 * (V1 / V2) * (T2 / T1).
	p1 := 10 * limit(8, 30)  // 80 to 300 kPa
	v1 := limit(4, 24)       // L
	v2 := limit(3, 20)       // L
	t1 := 25 * limit(10, 20) // 250 to 500 K
	t2 := 25 * limit(11, 28) // 275 to 700 K
	for v1 == v2 && t1 == t2 {
		t2 += 25
	}
	p2 := float64(p1) * float64(v1) * float64(t2) / (float64(v2) * float64(t1))
	ans := fmtFloat2(p2)
	q := fmt.Sprintf(
		"A fixed sample of ideal gas starts at %d kPa, %d L and %d K. It transitions to a new equilibrium state at %d L and %d K. What is the final pressure in kPa? Round to 2 decimal places.",
		p1, v1, t1, v2, t2,
	)
	ex := fmt.Sprintf(
		"From $\\frac{P_1 V_1}{T_1} = \\frac{P_2 V_2}{T_2}$, $P_2 = %d \\times \\frac{%d}{%d} \\times \\frac{%d}{%d} = %s$ kPa.",
		p1, v1, v2, t2, t1, ans,
	)
	return mkProblem(cid, "ideal_gas_combined", kp, q, ans, ex, physMeta{
		unit:           "kPa",
		dimension:      "M L^-1 T^-2",
		signConvention: "positive absolute pressure and Kelvin temperature",
		coordinates:    "(P, V, T) at fixed n",
		modelValidity:  "closed ideal gas sample transitioning between equilibrium states",
		limitingCase:   "T2 = T1 recovers Boyle's law P1 V1 = P2 V2",
	}, map[string]string{
		"P1": strconv.Itoa(p1),
		"V1": strconv.Itoa(v1),
		"T1": strconv.Itoa(t1),
		"V2": strconv.Itoa(v2),
		"T2": strconv.Itoa(t2),
	})
}

func genIdealGasKP3(cid string, kp int) generator.Problem {
	// Dalton's law of partial pressures for a two-gas mixture.
	n1 := limit(2, 18)
	n2 := limit(2, 18)
	pTot := 10 * limit(10, 45) // kPa
	p1 := float64(pTot) * float64(n1) / float64(n1+n2)
	ans := fmtFloat2(p1)
	q := fmt.Sprintf(
		"A vessel holds a non-reacting ideal gas mixture of %d mol of helium and %d mol of argon at a total pressure of %d kPa. What is the partial pressure of helium in kPa? Round to 2 decimal places.",
		n1, n2, pTot,
	)
	ex := fmt.Sprintf(
		"The mole fraction of helium is $x_1 = \\frac{%d}{%d + %d}$, so $P_1 = x_1 P_{\\text{tot}} = \\frac{%d}{%d} \\times %d = %s$ kPa.",
		n1, n1, n2, n1, n1+n2, pTot, ans,
	)
	return mkProblem(cid, "ideal_gas_dalton", kp, q, ans, ex, physMeta{
		unit:           "kPa",
		dimension:      "M L^-1 T^-2",
		signConvention: "positive partial pressures summing to total pressure",
		coordinates:    "(n_1, n_2, P_tot)",
		modelValidity:  "non-interacting ideal gas mixture in thermal equilibrium",
		limitingCase:   "n2 -> 0 gives P1 -> P_tot",
	}, map[string]string{
		"n1":   strconv.Itoa(n1),
		"n2":   strconv.Itoa(n2),
		"Ptot": strconv.Itoa(pTot),
	})
}

// 3. thermo.laws.van_der_waals

func genVDWKP1(cid string, kp int) generator.Problem {
	// Compute van der Waals pressure P (in MPa) for 1 mol with given v, T, a, b.
	// v in L/mol (1.0 to 3.0), b in L/mol (0.03 to 0.08), a in Pa*m^6/mol^2 (0.15 to 0.60), T in K (300 to 600).
	// Note: 1 L = 1e-3 m^3, so v_m3 = vL * 1e-3, b_m3 = bL * 1e-3.
	vIdx := limit(10, 30) // 1.0 to 3.0 L/mol
	vL := float64(vIdx) / 10.0
	bIdx := limit(3, 8) // 0.03 to 0.08 L/mol
	bL := float64(bIdx) / 100.0
	aIdx := limit(15, 55) // 0.15 to 0.55 Pa*m^6/mol^2
	aVal := float64(aIdx) / 100.0
	tK := 20 * limit(15, 32) // 300 to 640 K
	vM3 := vL * 1e-3
	bM3 := bL * 1e-3
	pPa := gasR*float64(tK)/(vM3-bM3) - aVal/(vM3*vM3)
	pMPa := pPa / 1e6
	ans := fmtFloat2(pMPa)
	q := fmt.Sprintf(
		"One mole of a van der Waals gas with $a = %s$ Pa·m⁶/mol² and $b = %s$ L/mol occupies molar volume $v = %s$ L/mol at %d K. Using $R = 8.314$ J/(mol·K), find the pressure in MPa. Round to 2 decimal places.",
		fmtFloat2(aVal), fmtFloat2(bL), fmtClean(vL), tK,
	)
	ex := fmt.Sprintf(
		"Converting $v = %s \\times 10^{-3}\\text{ m}^3/\\text{mol}$ and $b = %s \\times 10^{-3}\\text{ m}^3/\\text{mol}$, $P = \\frac{RT}{v - b} - \\frac{a}{v^2} = %s$ MPa.",
		fmtClean(vL), fmtFloat2(bL), ans,
	)
	return mkProblem(cid, "vdw_pressure", kp, q, ans, ex, physMeta{
		unit:           "MPa",
		dimension:      "M L^-1 T^-2",
		signConvention: "positive fluid pressure P > 0 with v > b",
		coordinates:    "(P, v, T)",
		modelValidity:  "mean-field real gas above the two-phase dome",
		limitingCase:   "a -> 0 and b -> 0 recovers ideal gas P = RT/v",
	}, map[string]string{
		"a":  fmtFloat2(aVal),
		"bL": fmtFloat2(bL),
		"vL": fmtClean(vL),
		"T":  strconv.Itoa(tK),
	})
}

func genVDWKP2(cid string, kp int) generator.Problem {
	// Compressibility factor Z = v/(v - b) - a/(R T v).
	vIdx := limit(10, 35) // 1.0 to 3.5 L/mol
	vL := float64(vIdx) / 10.0
	bIdx := limit(3, 8) // 0.03 to 0.08 L/mol
	bL := float64(bIdx) / 100.0
	aIdx := limit(10, 50) // 0.10 to 0.50 Pa*m^6/mol^2
	aVal := float64(aIdx) / 100.0
	tK := 25 * limit(12, 30) // 300 to 750 K
	vM3 := vL * 1e-3
	bM3 := bL * 1e-3
	zVal := vM3/(vM3-bM3) - aVal/(gasR*float64(tK)*vM3)
	ans := fmtFloat2(zVal)
	q := fmt.Sprintf(
		"Calculate the compressibility factor $Z = \\frac{Pv}{RT}$ of a van der Waals gas with $a = %s$ Pa·m⁶/mol² and $b = %s$ L/mol at $v = %s$ L/mol and %d K. Use $R = 8.314$ J/(mol·K) and round to 2 decimal places.",
		fmtFloat2(aVal), fmtFloat2(bL), fmtClean(vL), tK,
	)
	ex := fmt.Sprintf(
		"Evaluate $Z = \\frac{v}{v - b} - \\frac{a}{RTv}$ with $v = %s \\times 10^{-3}\\text{ m}^3/\\text{mol}$ and $b = %s \\times 10^{-3}\\text{ m}^3/\\text{mol}$, giving $Z = %s$.",
		fmtClean(vL), fmtFloat2(bL), ans,
	)
	return mkProblem(cid, "vdw_compressibility", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "Z = 1 ideal, Z < 1 attraction-dominated, Z > 1 repulsion-dominated",
		coordinates:    "(v, T)",
		modelValidity:  "single-phase van der Waals fluid with v > b",
		limitingCase:   "v -> infinity gives Z -> 1",
	}, map[string]string{
		"a":  fmtFloat2(aVal),
		"bL": fmtFloat2(bL),
		"vL": fmtClean(vL),
		"T":  strconv.Itoa(tK),
	})
}

func genVDWKP3(cid string, kp int) generator.Problem {
	// Boyle temperature T_B = a / (R * b).
	aIdx := limit(10, 65) // 0.10 to 0.65 Pa*m^6/mol^2
	aVal := float64(aIdx) / 100.0
	bIdx := limit(20, 80) // 2.0 to 8.0 x 10^-5 m^3/mol (0.020 to 0.080 L/mol)
	bL := float64(bIdx) / 1000.0
	bM3 := bL * 1e-3
	tB := aVal / (gasR * bM3)
	ans := fmtFloat2(tB)
	q := fmt.Sprintf(
		"A real gas has van der Waals constants $a = %s$ Pa·m⁶/mol² and $b = %s$ L/mol. Using $R = 8.314$ J/(mol·K), find its Boyle temperature $T_B = \\frac{a}{Rb}$ in K. Round to 2 decimal places.",
		fmtFloat2(aVal), fmtClean(bL),
	)
	ex := fmt.Sprintf(
		"With $b = %s \\times 10^{-3}\\text{ m}^3/\\text{mol}$, $T_B = \\frac{%s}{8.314 \\times %s \\times 10^{-3}} = %s$ K.",
		fmtClean(bL), fmtFloat2(aVal), fmtClean(bL), ans,
	)
	return mkProblem(cid, "vdw_boyle_temp", kp, q, ans, ex, physMeta{
		unit:           "K",
		dimension:      "Theta",
		signConvention: "positive Kelvin temperature where second virial coefficient B_2(T_B) = 0",
		coordinates:    "(a, b)",
		modelValidity:  "low-density virial expansion of van der Waals fluid",
		limitingCase:   "T > T_B gives B_2 > 0; T < T_B gives B_2 < 0",
	}, map[string]string{
		"a":  fmtFloat2(aVal),
		"bL": fmtClean(bL),
	})
}

// 4. thermo.laws.quasistatic_work

func genQuasistaticWorkKP1(cid string, kp int) generator.Problem {
	// Isobaric work W = P * (V2 - V1) in J (P in kPa, V in L => P_kPa * dV_L = J!).
	pKPa := 10 * limit(8, 35) // 80 to 350 kPa
	v1 := limit(5, 30)        // L
	v2 := limit(5, 45)        // L
	for v2 == v1 {
		v2 = limit(5, 45)
	}
	wJ := pKPa * (v2 - v1)
	ans := strconv.Itoa(wJ)
	q := fmt.Sprintf(
		"A gas undergoes a quasistatic isobaric process at constant pressure %d kPa as its volume changes from %d L to %d L. Find the work $W = P\\Delta V$ done by the gas in J.",
		pKPa, v1, v2,
	)
	ex := fmt.Sprintf(
		"Since $1\\text{ kPa}\\cdot\\text{L} = 1\\text{ J}$, $W = %d \\times (%d - %d) = %s$ J.",
		pKPa, v2, v1, ans,
	)
	return mkProblem(cid, "work_isobaric", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "W = int P dV > 0 for expansion, W < 0 for compression",
		coordinates:    "(P, V)",
		modelValidity:  "quasistatic mechanical equilibrium at constant pressure",
		limitingCase:   "V2 -> V1 gives W -> 0",
	}, map[string]string{
		"P":  strconv.Itoa(pKPa),
		"V1": strconv.Itoa(v1),
		"V2": strconv.Itoa(v2),
	})
}

func genQuasistaticWorkKP2(cid string, kp int) generator.Problem {
	// Linear P-V path trapezoidal work W = 0.5 * (P1 + P2) * (V2 - V1) in J.
	p1 := 10 * limit(6, 30)
	p2 := 10 * limit(6, 36)
	for p2 == p1 {
		p2 += 20
	}
	v1 := limit(4, 24)
	v2 := v1 + 2*limit(2, 16) // even dV so integer J
	wJ := (p1 + p2) * (v2 - v1) / 2
	ans := strconv.Itoa(wJ)
	q := fmt.Sprintf(
		"Along a straight line on a $P$-$V$ indicator diagram, a gas expands quasistatically from (%d L, %d kPa) to (%d L, %d kPa). Compute the work done by the gas in J.",
		v1, p1, v2, p2,
	)
	ex := fmt.Sprintf(
		"The trapezoidal area gives $W = \\frac{1}{2}(%d + %d)(%d - %d) = %s$ J.",
		p1, p2, v2, v1, ans,
	)
	return mkProblem(cid, "work_linear_pv", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "W = int P dV > 0 for expansion",
		coordinates:    "(P, V)",
		modelValidity:  "quasistatic linear path between equilibrium states",
		limitingCase:   "P1 = P2 reduces to isobaric work P Delta V",
	}, map[string]string{
		"P1": strconv.Itoa(p1),
		"P2": strconv.Itoa(p2),
		"V1": strconv.Itoa(v1),
		"V2": strconv.Itoa(v2),
	})
}

func genQuasistaticWorkKP3(cid string, kp int) generator.Problem {
	// Rectangular cycle net work on a P-V diagram (clockwise or counterclockwise).
	pLo := 10 * limit(5, 20)
	pHi := pLo + 10*limit(5, 25)
	vLo := limit(4, 20)
	vHi := vLo + limit(4, 24)
	cw := limit(0, 1) // 1 = clockwise (+), 0 = counterclockwise (-)
	area := (pHi - pLo) * (vHi - vLo)
	dir := "clockwise"
	wNet := area
	if cw == 0 {
		dir = "counterclockwise"
		wNet = -area
	}
	ans := strconv.Itoa(wNet)
	q := fmt.Sprintf(
		"A gas executes a %s rectangular cycle on a $P$-$V$ diagram bounded by pressures %d kPa and %d kPa and volumes %d L and %d L. Find the net work $W_{\\text{cycle}}$ done by the gas per cycle in J.",
		dir, pLo, pHi, vLo, vHi,
	)
	ex := fmt.Sprintf(
		"The enclosed area is $(%d - %d)(%d - %d) = %d$ J. Because the loop runs %s, $W_{\\text{cycle}} = %s$ J.",
		pHi, pLo, vHi, vLo, area, dir, ans,
	)
	return mkProblem(cid, "work_cycle_rect", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "W_cycle = oint P dV > 0 clockwise, < 0 counterclockwise",
		coordinates:    "(P, V)",
		modelValidity:  "closed quasistatic cycle on an indicator diagram",
		limitingCase:   "zero enclosed area yields W_cycle = 0",
	}, map[string]string{
		"Plo": strconv.Itoa(pLo),
		"Phi": strconv.Itoa(pHi),
		"Vlo": strconv.Itoa(vLo),
		"Vhi": strconv.Itoa(vHi),
		"cw":  strconv.Itoa(cw),
	})
}

// 5. thermo.laws.heat_first_law

func genFirstLawKP1(cid string, kp int) generator.Problem {
	// Delta U = Q - W directly.
	qVal := 25 * limit(-20, 40)
	if qVal == 0 {
		qVal = 150
	}
	wVal := 25 * limit(-18, 30)
	if wVal == 0 || wVal == qVal {
		wVal = 100
	}
	dU := qVal - wVal
	ans := strconv.Itoa(dU)
	q := fmt.Sprintf(
		"During a thermodynamic process, a closed system has heat transfer $Q = %d$ J (positive into the system) and performs work $W = %d$ J (positive by the system). Using $\\Delta U = Q - W$, find $\\Delta U$ in J.",
		qVal, wVal,
	)
	ex := fmt.Sprintf(
		"Substituting into the first law gives $\\Delta U = Q - W = %d - (%d) = %s$ J.",
		qVal, wVal, ans,
	)
	return mkProblem(cid, "first_law_balance", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "Delta U = Q - W (Q in, W by system)",
		coordinates:    "(U, Q, W)",
		modelValidity:  "closed macroscopic system (reversible or irreversible)",
		limitingCase:   "Q = 0 gives Delta U = -W; W = 0 gives Delta U = Q",
	}, map[string]string{
		"Q": strconv.Itoa(qVal),
		"W": strconv.Itoa(wVal),
	})
}

func genFirstLawKP2(cid string, kp int) generator.Problem {
	// Path independence: Q_B = Q_A - W_A + W_B.
	qA := 20 * limit(15, 60)
	wA := 20 * limit(5, 35)
	wB := 20 * limit(4, 40)
	for wB == wA {
		wB += 20
	}
	qB := qA - wA + wB
	ans := strconv.Itoa(qB)
	q := fmt.Sprintf(
		"Along path A from state 1 to state 2, a gas absorbs %d J of heat and does %d J of work. Along path B between the same two states, the gas does %d J of work. How much heat $Q_B$ in J does the gas absorb along path B?",
		qA, wA, wB,
	)
	ex := fmt.Sprintf(
		"Internal energy is path independent, so $\\Delta U = %d - %d = %d$ J. Then $Q_B = \\Delta U + W_B = %d + %d = %s$ J.",
		qA, wA, qA-wA, qA-wA, wB, ans,
	)
	return mkProblem(cid, "first_law_path_indep", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "Delta U = Q - W with state-function U",
		coordinates:    "(Q_A, W_A, W_B)",
		modelValidity:  "any two paths sharing identical initial and final equilibrium states",
		limitingCase:   "W_B = W_A implies Q_B = Q_A",
	}, map[string]string{
		"QA": strconv.Itoa(qA),
		"WA": strconv.Itoa(wA),
		"WB": strconv.Itoa(wB),
	})
}

func genFirstLawKP3(cid string, kp int) generator.Problem {
	// Closed 3-step cycle: Q1 + Q2 + Q3 = W_net => solve for Q3.
	q1 := 50 * limit(8, 30)
	q2 := 50 * limit(-15, 15)
	if q2 == 0 {
		q2 = -100
	}
	wNet := 50 * limit(2, 20)
	q3 := wNet - q1 - q2
	ans := strconv.Itoa(q3)
	q := fmt.Sprintf(
		"A closed three-step thermodynamic cycle produces net work $W_{\\text{net}} = %d$ J. The heat transfers during the first two steps are $Q_1 = %d$ J and $Q_2 = %d$ J. Find the third-step heat transfer $Q_3$ in J.",
		wNet, q1, q2,
	)
	ex := fmt.Sprintf(
		"Over a closed cycle $\\Delta U_{\\text{cycle}} = 0$, so $Q_1 + Q_2 + Q_3 = W_{\\text{net}}$. Hence $Q_3 = %d - %d - (%d) = %s$ J.",
		wNet, q1, q2, ans,
	)
	return mkProblem(cid, "first_law_cycle", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "sum Q_i = W_net over a closed cycle",
		coordinates:    "(Q_1, Q_2, W_net)",
		modelValidity:  "any closed cycle returning to its initial equilibrium state",
		limitingCase:   "W_net = 0 requires sum Q_i = 0",
	}, map[string]string{
		"Q1":   strconv.Itoa(q1),
		"Q2":   strconv.Itoa(q2),
		"Wnet": strconv.Itoa(wNet),
	})
}

// 6. thermo.laws.heat_capacities

func genHeatCapKP1(cid string, kp int) generator.Problem {
	// Isobaric heat Q_P = n * C_P * dT for monatomic (C_P = 5/2 R) or diatomic (C_P = 7/2 R).
	n := limit(2, 14)
	dT := 5 * limit(4, 30) // 20 to 150 K
	mode := pickInt([]int{5, 7})
	gasName := "monatomic"
	if mode == 7 {
		gasName = "rigid diatomic"
	}
	qP := float64(n) * (float64(mode) / 2.0) * gasR * float64(dT)
	ans := fmtFloat2(qP)
	q := fmt.Sprintf(
		"A sample of %d mol of a %s ideal gas ($C_P = \\frac{%d}{2}R$) is heated at constant pressure by $\\Delta T = %d$ K. Using $R = 8.314$ J/(mol·K), find the heat absorbed $Q_P$ in J. Round to 2 decimal places.",
		n, gasName, mode, dT,
	)
	ex := fmt.Sprintf(
		"At constant pressure, $Q_P = n C_P \\Delta T = %d \\times \\frac{%d}{2}(8.314) \\times %d = %s$ J.",
		n, mode, dT, ans,
	)
	return mkProblem(cid, "heat_cap_isobaric", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "Q_P > 0 for heating (Delta T > 0)",
		coordinates:    "(n, C_P, Delta T)",
		modelValidity:  "ideal gas with constant molar heat capacity over Delta T",
		limitingCase:   "Delta T -> 0 gives Q_P -> 0",
	}, map[string]string{
		"n":    strconv.Itoa(n),
		"mode": strconv.Itoa(mode),
		"dT":   strconv.Itoa(dT),
	})
}

func genHeatCapKP2(cid string, kp int) generator.Problem {
	// Mayer relation & gamma: given C_V (in J/(mol*K), 0.1 resolution), find gamma = (C_V + R) / C_V.
	cvVal := float64(limit(120, 480)) / 10.0 // 12.0 to 48.0 J/(mol*K) -> 361 distinct values
	gamma := (cvVal + gasR) / cvVal
	ans := fmtFloat2(gamma)
	cvStr := fmtClean(cvVal)
	q := fmt.Sprintf(
		"An ideal gas has molar heat capacity at constant volume $C_V = %s$ J/(mol·K). Using Mayer's relation $C_P - C_V = R$ with $R = 8.314$ J/(mol·K), calculate its adiabatic index $\\gamma = C_P / C_V$. Round to 2 decimal places.",
		cvStr,
	)
	ex := fmt.Sprintf(
		"First $C_P = C_V + R = %s + 8.314 = %s$ J/(mol·K). Then $\\gamma = \\frac{C_P}{C_V} = \\frac{%s}{%s} = %s$.",
		cvStr, fmtFloat2(cvVal+gasR), fmtFloat2(cvVal+gasR), cvStr, ans,
	)
	return mkProblem(cid, "heat_cap_mayer_gamma", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "gamma = C_P / C_V > 1 for every ideal gas",
		coordinates:    "(C_V, C_P)",
		modelValidity:  "ideal gas obeying PV = nRT and U = U(T)",
		limitingCase:   "C_V -> infinity gives gamma -> 1",
	}, map[string]string{
		"CV": cvStr,
	})
}

func genHeatCapKP3(cid string, kp int) generator.Problem {
	// Calorimetric thermal mixing of two bodies: T_f = (C1 T1 + C2 T2) / (C1 + C2).
	c1 := 10 * limit(2, 20)
	c2 := 10 * limit(2, 20)
	t1 := 5 * limit(54, 72) // 270 to 360 K
	t2 := t1 + 5*limit(6, 36)
	tF := float64(c1*t1+c2*t2) / float64(c1+c2)
	ans := fmtFloat2(tF)
	q := fmt.Sprintf(
		"Inside an adiabatic calorimeter, body 1 (heat capacity %d J/K at %d K) is placed in thermal contact with body 2 (heat capacity %d J/K at %d K). Find their final equilibrium temperature in K. Round to 2 decimal places.",
		c1, t1, c2, t2,
	)
	ex := fmt.Sprintf(
		"Energy conservation $C_1(T_f - T_1) + C_2(T_f - T_2) = 0$ gives $T_f = \\frac{%d(%d) + %d(%d)}{%d + %d} = %s$ K.",
		c1, t1, c2, t2, c1, c2, ans,
	)
	return mkProblem(cid, "heat_cap_calorimetry", kp, q, ans, ex, physMeta{
		unit:           "K",
		dimension:      "Theta",
		signConvention: "isolated calorimeter Q_ext = 0, W = 0",
		coordinates:    "(C_1, T_1, C_2, T_2)",
		modelValidity:  "constant heat capacities with no phase change or heat leak",
		limitingCase:   "C_2 >> C_1 yields T_f -> T_2 (heat bath limit)",
	}, map[string]string{
		"C1": strconv.Itoa(c1),
		"T1": strconv.Itoa(t1),
		"C2": strconv.Itoa(c2),
		"T2": strconv.Itoa(t2),
	})
}

// 7. thermo.laws.isothermal_process

func genIsothermalKP1(cid string, kp int) generator.Problem {
	// Boyle relation P1 V1 = P2 V2 -> find P2.
	p1 := 10 * limit(8, 35)
	v1 := limit(4, 28)
	v2 := limit(4, 28)
	for v2 == v1 {
		v2 = limit(4, 28)
	}
	p2 := float64(p1*v1) / float64(v2)
	ans := fmtFloat2(p2)
	q := fmt.Sprintf(
		"An ideal gas initially at %d kPa and %d L undergoes a reversible isothermal change to volume %d L. Find the final pressure in kPa. Round to 2 decimal places.",
		p1, v1, v2,
	)
	ex := fmt.Sprintf(
		"Along an isotherm $P_1 V_1 = P_2 V_2$, so $P_2 = \\frac{%d \\times %d}{%d} = %s$ kPa.",
		p1, v1, v2, ans,
	)
	return mkProblem(cid, "isothermal_boyle", kp, q, ans, ex, physMeta{
		unit:           "kPa",
		dimension:      "M L^-1 T^-2",
		signConvention: "positive absolute pressure and volume",
		coordinates:    "(P, V) at fixed T",
		modelValidity:  "ideal gas at constant temperature and mole number",
		limitingCase:   "V2 -> V1 gives P2 -> P1",
	}, map[string]string{
		"P1": strconv.Itoa(p1),
		"V1": strconv.Itoa(v1),
		"V2": strconv.Itoa(v2),
	})
}

func genIsothermalKP2(cid string, kp int) generator.Problem {
	// Reversible isothermal work W = n R T ln(V2 / V1) in J.
	n := limit(2, 12)
	tK := 20 * limit(13, 32) // 260 to 640 K
	v1 := limit(4, 15)
	ratio := pickInt([]int{2, 3, 4, 5, 6})
	v2 := v1 * ratio
	wJ := float64(n) * gasR * float64(tK) * math.Log(float64(v2)/float64(v1))
	ans := fmtFloat2(wJ)
	q := fmt.Sprintf(
		"A sample of %d mol of ideal gas expands reversibly and isothermally at %d K from %d L to %d L. Using $R = 8.314$ J/(mol·K), find the work done by the gas in J. Round to 2 decimal places.",
		n, tK, v1, v2,
	)
	ex := fmt.Sprintf(
		"Reversible isothermal work is $W = nRT\\ln(V_2/V_1) = %d(8.314)(%d)\\ln(%d/%d) = %s$ J.",
		n, tK, v2, v1, ans,
	)
	return mkProblem(cid, "isothermal_work", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "W = Q = n R T ln(V2/V1) > 0 for expansion",
		coordinates:    "(n, T, V_1, V_2)",
		modelValidity:  "reversible isothermal process of an ideal gas (Delta U = 0)",
		limitingCase:   "V2 -> V1 gives W -> 0",
	}, map[string]string{
		"n":  strconv.Itoa(n),
		"T":  strconv.Itoa(tK),
		"V1": strconv.Itoa(v1),
		"V2": strconv.Itoa(v2),
	})
}

func genIsothermalKP3(cid string, kp int) generator.Problem {
	// Isothermal compressibility kappa_T = 1/P -> small volume drop |dV| = kappa_T * V * dP.
	pKPa := 10 * limit(10, 40) // 100 to 400 kPa
	vL := limit(10, 60)        // L
	dPKPa := limit(2, 12)      // small pressure increase in kPa
	// Delta V = -(V / P) * Delta P (in L)
	dVL := -float64(vL) * float64(dPKPa) / float64(pKPa)
	ans := fmtFloat2(dVL)
	q := fmt.Sprintf(
		"An ideal gas at %d kPa occupies %d L. Using its isothermal compressibility $\\kappa_T = 1/P$, estimate the linear volume change $\\Delta V \\approx -\\kappa_T V \\Delta P$ in L when pressure increases isothermally by %d kPa. Round to 2 decimal places.",
		pKPa, vL, dPKPa,
	)
	ex := fmt.Sprintf(
		"With $\\kappa_T = 1/%d\\text{ kPa}^{-1}$, $\\Delta V \\approx -\\frac{%d}{%d}(%d) = %s$ L.",
		pKPa, vL, pKPa, dPKPa, ans,
	)
	return mkProblem(cid, "isothermal_compressibility", kp, q, ans, ex, physMeta{
		unit:           "L",
		dimension:      "L^3",
		signConvention: "kappa_T = -(1/V)(dV/dP)_T > 0 so dP > 0 gives dV < 0",
		coordinates:    "(P, V) at fixed T",
		modelValidity:  "small isothermal perturbation dP << P of an ideal gas",
		limitingCase:   "dP -> 0 gives dV -> 0",
	}, map[string]string{
		"P":  strconv.Itoa(pKPa),
		"V":  strconv.Itoa(vL),
		"dP": strconv.Itoa(dPKPa),
	})
}

// 8. thermo.laws.adiabatic_process

func genAdiabaticKP1(cid string, kp int) generator.Problem {
	// Reversible adiabatic final temperature T2 = T1 * (V1 / V2)^(gamma - 1).
	t1 := 20 * limit(15, 40) // 300 to 800 K
	v1 := limit(2, 12)
	v2 := limit(3, 24)
	for v2 == v1 {
		v2 = limit(3, 24)
	}
	gamma := pickFloat([]float64{1.4, 1.67})
	t2 := float64(t1) * math.Pow(float64(v1)/float64(v2), gamma-1.0)
	ans := fmtFloat2(t2)
	gStr := fmtClean(gamma)
	q := fmt.Sprintf(
		"An ideal gas with $\\gamma = %s$ initially at %d K and %d L undergoes a reversible adiabatic process to volume %d L. Find the final temperature in K. Round to 2 decimal places.",
		gStr, t1, v1, v2,
	)
	ex := fmt.Sprintf(
		"Using $T_2 = T_1 (V_1/V_2)^{\\gamma - 1} = %d(%d/%d)^{%s - 1} = %s$ K.",
		t1, v1, v2, gStr, ans,
	)
	return mkProblem(cid, "adiabatic_temp_scale", kp, q, ans, ex, physMeta{
		unit:           "K",
		dimension:      "Theta",
		signConvention: "reversible adiabatic (Q = 0, Delta S = 0)",
		coordinates:    "(T, V)",
		modelValidity:  "reversible adiabatic ideal gas with constant gamma",
		limitingCase:   "gamma -> 1 recovers isothermal T2 = T1",
	}, map[string]string{
		"T1":    strconv.Itoa(t1),
		"V1":    strconv.Itoa(v1),
		"V2":    strconv.Itoa(v2),
		"gamma": gStr,
	})
}

func genAdiabaticKP2(cid string, kp int) generator.Problem {
	// Reversible adiabatic work W = (P1 V1 - P2 V2) / (gamma - 1) in J.
	p1 := 20 * limit(10, 30) // 200 to 600 kPa
	v1 := limit(4, 15)       // L
	p2 := 10 * limit(5, 18)  // 50 to 180 kPa
	v2 := limit(16, 36)      // L
	// Ensure P1 V1 != P2 V2
	for p1*v1 == p2*v2 {
		v2++
	}
	gamma := pickFloat([]float64{1.4, 1.5, 1.6})
	wJ := float64(p1*v1-p2*v2) / (gamma - 1.0)
	ans := fmtFloat2(wJ)
	gStr := fmtClean(gamma)
	q := fmt.Sprintf(
		"An ideal gas with $\\gamma = %s$ undergoes a reversible adiabatic transition from (%d kPa, %d L) to (%d kPa, %d L). Compute the work done by the gas in J. Round to 2 decimal places.",
		gStr, p1, v1, p2, v2,
	)
	ex := fmt.Sprintf(
		"For a reversible adiabat, $W = \\frac{P_1 V_1 - P_2 V_2}{\\gamma - 1} = \\frac{%d(%d) - %d(%d)}{%s - 1} = %s$ J.",
		p1, v1, p2, v2, gStr, ans,
	)
	return mkProblem(cid, "adiabatic_work", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "W = -Delta U > 0 during adiabatic expansion cooling",
		coordinates:    "(P, V)",
		modelValidity:  "adiabatic ideal gas with constant adiabatic index gamma",
		limitingCase:   "P1 V1 = P2 V2 implies Delta T = 0 and W = 0",
	}, map[string]string{
		"P1":    strconv.Itoa(p1),
		"V1":    strconv.Itoa(v1),
		"P2":    strconv.Itoa(p2),
		"V2":    strconv.Itoa(v2),
		"gamma": gStr,
	})
}

func genAdiabaticKP3(cid string, kp int) generator.Problem {
	// Polytropic molar heat capacity C_n = C_V + R / (1 - n).
	cvInt := pickInt([]int{12, 15, 18, 20, 21, 24, 25, 28, 30})
	nPoly := pickFloat([]float64{1.2, 1.25, 1.3, 1.5, 1.8, 2.0, 2.5, 3.0, 0.5, 0.6, 0.8})
	cN := float64(cvInt) + gasR/(1.0-nPoly)
	ans := fmtFloat2(cN)
	nStr := fmtClean(nPoly)
	q := fmt.Sprintf(
		"An ideal gas with molar heat capacity $C_V = %d$ J/(mol·K) follows a polytropic process $P V^n = \\text{const}$ with exponent $n = %s$. Using $R = 8.314$ J/(mol·K), find its polytropic molar heat capacity $C_n = C_V + \\frac{R}{1 - n}$ in J/(mol·K). Round to 2 decimal places.",
		cvInt, nStr,
	)
	ex := fmt.Sprintf(
		"Substituting gives $C_n = %d + \\frac{8.314}{1 - %s} = %s$ J/(mol·K).",
		cvInt, nStr, ans,
	)
	return mkProblem(cid, "adiabatic_polytropic_cn", kp, q, ans, ex, physMeta{
		unit:           "J/(mol*K)",
		dimension:      "M L^2 T^-2 N^-1 Theta^-1",
		signConvention: "C_n can be negative when 1 < n < gamma",
		coordinates:    "(C_V, n)",
		modelValidity:  "ideal gas undergoing reversible polytropic path PV^n = const with n != 1",
		limitingCase:   "n = 0 gives C_P; n = gamma gives C_n = 0",
	}, map[string]string{
		"CV": strconv.Itoa(cvInt),
		"n":  nStr,
	})
}

// 9. thermo.laws.enthalpy_throttling

func genEnthalpyKP1(cid string, kp int) generator.Problem {
	// Enthalpy change Delta H = Delta U + P2 V2 - P1 V1 in J.
	dU := 50 * limit(-10, 30)
	p1 := 10 * limit(8, 28)
	v1 := limit(4, 18)
	p2 := 10 * limit(8, 32)
	v2 := limit(4, 24)
	dH := dU + p2*v2 - p1*v1
	ans := strconv.Itoa(dH)
	q := fmt.Sprintf(
		"A thermodynamic system transitions from (%d kPa, %d L) to (%d kPa, %d L) with an internal energy change $\\Delta U = %d$ J. Compute its enthalpy change $\\Delta H = \\Delta U + \\Delta(PV)$ in J.",
		p1, v1, p2, v2, dU,
	)
	ex := fmt.Sprintf(
		"Since $1\\text{ kPa}\\cdot\\text{L} = 1\\text{ J}$, $\\Delta(PV) = %d(%d) - %d(%d) = %d$ J. Thus $\\Delta H = %d + (%d) = %s$ J.",
		p2, v2, p1, v1, p2*v2-p1*v1, dU, p2*v2-p1*v1, ans,
	)
	return mkProblem(cid, "enthalpy_delta_h", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "H = U + PV with positive pressure and volume",
		coordinates:    "(U, P, V)",
		modelValidity:  "any equilibrium state transition of a hydrostatic fluid",
		limitingCase:   "constant volume and pressure gives Delta H = Delta U",
	}, map[string]string{
		"dU": strconv.Itoa(dU),
		"P1": strconv.Itoa(p1),
		"V1": strconv.Itoa(v1),
		"P2": strconv.Itoa(p2),
		"V2": strconv.Itoa(v2),
	})
}

func genEnthalpyKP2(cid string, kp int) generator.Problem {
	// Isenthalpic Joule-Thomson temperature change: T2 = T1 + mu_JT * (P2 - P1).
	// mu_JT in K/MPa (e.g. -1.5 to 4.5), P1 > P2 in MPa.
	t1 := 10 * limit(22, 42) // 220 to 420 K
	p1 := limit(4, 15)       // MPa
	p2 := limit(1, p1-1)     // MPa
	muIdx := limit(-12, 35)  // -1.2 to 3.5 K/MPa
	if muIdx == 0 {
		muIdx = 15
	}
	mu := float64(muIdx) / 10.0
	t2 := float64(t1) + mu*float64(p2-p1)
	ans := fmtFloat2(t2)
	muStr := fmtClean(mu)
	q := fmt.Sprintf(
		"A real gas at %d K and %d MPa is throttled adiabatically through a porous plug to %d MPa. Its Joule-Thomson coefficient is $\\mu_{\\text{JT}} = %s$ K/MPa. Estimate the final temperature in K using $\\Delta T \\approx \\mu_{\\text{JT}}\\Delta P$. Round to 2 decimal places.",
		t1, p1, p2, muStr,
	)
	ex := fmt.Sprintf(
		"With $\\Delta P = %d - %d = %d$ MPa, $\\Delta T = (%s)(%d) = %s$ K, so $T_2 = %d + (%s) = %s$ K.",
		p2, p1, p2-p1, muStr, p2-p1, fmtFloat2(mu*float64(p2-p1)), t1, fmtFloat2(mu*float64(p2-p1)), ans,
	)
	return mkProblem(cid, "enthalpy_jt_temp", kp, q, ans, ex, physMeta{
		unit:           "K",
		dimension:      "Theta",
		signConvention: "Delta P = P2 - P1 < 0 for throttling; mu_JT > 0 cools",
		coordinates:    "(T, P) at constant H",
		modelValidity:  "steady adiabatic throttling over a moderate pressure drop",
		limitingCase:   "ideal gas has mu_JT = 0 so T2 = T1",
	}, map[string]string{
		"T1": strconv.Itoa(t1),
		"P1": strconv.Itoa(p1),
		"P2": strconv.Itoa(p2),
		"mu": muStr,
	})
}

func genEnthalpyKP3(cid string, kp int) generator.Problem {
	// Van der Waals inversion temperature T_inv = 2a / (R b).
	aIdx := limit(10, 65) // 0.10 to 0.65 Pa*m^6/mol^2
	aVal := float64(aIdx) / 100.0
	bIdx := limit(20, 80) // 0.020 to 0.080 L/mol
	bL := float64(bIdx) / 1000.0
	tInv := 2.0 * aVal / (gasR * bL * 1e-3)
	ans := fmtFloat2(tInv)
	q := fmt.Sprintf(
		"A van der Waals gas has parameters $a = %s$ Pa·m⁶/mol² and $b = %s$ L/mol. Using $R = 8.314$ J/(mol·K), calculate its maximum Joule-Thomson inversion temperature $T_{\\text{inv}} = \\frac{2a}{Rb}$ in K. Round to 2 decimal places.",
		fmtFloat2(aVal), fmtClean(bL),
	)
	ex := fmt.Sprintf(
		"Converting $b = %s \\times 10^{-3}\\text{ m}^3/\\text{mol}$ gives $T_{\\text{inv}} = \\frac{2(%s)}{8.314 \\times %s \\times 10^{-3}} = %s$ K.",
		fmtClean(bL), fmtFloat2(aVal), fmtClean(bL), ans,
	)
	return mkProblem(cid, "enthalpy_jt_inversion", kp, q, ans, ex, physMeta{
		unit:           "K",
		dimension:      "Theta",
		signConvention: "T < T_inv cools upon throttling, T > T_inv warms",
		coordinates:    "(a, b)",
		modelValidity:  "low-pressure van der Waals inversion limit",
		limitingCase:   "T_inv = 2 T_B = (27/4) T_c for van der Waals gas",
	}, map[string]string{
		"a":  fmtFloat2(aVal),
		"bL": fmtClean(bL),
	})
}

// 10. thermo.laws.heat_transfer_modes

func genHeatTransferKP1(cid string, kp int) generator.Problem {
	// Steady Fourier conduction through a slab: Qdot = k A (T1 - T2) / L.
	kVal := 10 * limit(2, 35) // 20 to 350 W/(m*K)
	aIdx := limit(2, 20)      // 0.2 to 2.0 m^2
	aVal := float64(aIdx) / 10.0
	lCm := limit(2, 25) // cm -> L = lCm / 100 m
	t2 := 10 * limit(27, 33)
	t1 := t2 + 5*limit(4, 24)
	qDot := float64(kVal) * aVal * float64(t1-t2) / (float64(lCm) / 100.0)
	ans := fmtFloat2(qDot)
	q := fmt.Sprintf(
		"A flat solid wall of thickness %d cm, area %s m² and thermal conductivity %d W/(m·K) has faces maintained at %d K and %d K. Compute the steady conductive heat current $\\dot{Q}$ in W. Round to 2 decimal places.",
		lCm, fmtClean(aVal), kVal, t1, t2,
	)
	ex := fmt.Sprintf(
		"With $L = %s$ m, Fourier's law gives $\\dot{Q} = \\frac{kA(T_1 - T_2)}{L} = \\frac{%d(%s)(%d - %d)}{%s} = %s$ W.",
		fmtClean(float64(lCm)/100.0), kVal, fmtClean(aVal), t1, t2, fmtClean(float64(lCm)/100.0), ans,
	)
	return mkProblem(cid, "heat_transfer_fourier", kp, q, ans, ex, physMeta{
		unit:           "W",
		dimension:      "M L^2 T^-3",
		signConvention: "positive heat current from higher T1 to lower T2",
		coordinates:    "(x, T)",
		modelValidity:  "1D steady-state conduction with constant k and no internal sources",
		limitingCase:   "T1 -> T2 gives Qdot -> 0",
	}, map[string]string{
		"k":   strconv.Itoa(kVal),
		"A":   fmtClean(aVal),
		"Lcm": strconv.Itoa(lCm),
		"T1":  strconv.Itoa(t1),
		"T2":  strconv.Itoa(t2),
	})
}

func genHeatTransferKP2(cid string, kp int) generator.Problem {
	// Series conduction + convection: Qdot = A * (T1 - Tinf) / (L/k + 1/h).
	kVal := limit(10, 80)    // W/(m*K)
	hVal := 5 * limit(2, 20) // 10 to 100 W/(m^2*K)
	lCm := limit(4, 30)      // cm
	aIdx := limit(5, 30)     // 0.5 to 3.0 m^2
	aVal := float64(aIdx) / 10.0
	tInf := 10 * limit(28, 31)
	t1 := tInf + 5*limit(6, 28)
	lM := float64(lCm) / 100.0
	rPerA := lM/float64(kVal) + 1.0/float64(hVal)
	qDot := aVal * float64(t1-tInf) / rPerA
	ans := fmtFloat2(qDot)
	q := fmt.Sprintf(
		"A wall of area %s m², thickness %d cm and conductivity %d W/(m·K) has its inner face at %d K while its outer face loses heat by convection ($h = %d$ W/(m²·K)) to air at %d K. Compute the steady heat loss rate in W. Round to 2 decimal places.",
		fmtClean(aVal), lCm, kVal, t1, hVal, tInf,
	)
	ex := fmt.Sprintf(
		"Series resistance per unit area is $\\frac{L}{k} + \\frac{1}{h} = \\frac{%s}{%d} + \\frac{1}{%d}$. Dividing $A(T_1 - T_\\infty)$ by this gives $\\dot{Q} = %s$ W.",
		fmtClean(lM), kVal, hVal, ans,
	)
	return mkProblem(cid, "heat_transfer_convection", kp, q, ans, ex, physMeta{
		unit:           "W",
		dimension:      "M L^2 T^-3",
		signConvention: "positive heat current from wall at T1 to ambient fluid at T_inf",
		coordinates:    "(R_cond, R_conv)",
		modelValidity:  "steady 1D series conduction and Newtonian convection",
		limitingCase:   "h -> infinity eliminates surface resistance and recovers pure conduction",
	}, map[string]string{
		"A":    fmtClean(aVal),
		"Lcm":  strconv.Itoa(lCm),
		"k":    strconv.Itoa(kVal),
		"h":    strconv.Itoa(hVal),
		"T1":   strconv.Itoa(t1),
		"Tinf": strconv.Itoa(tInf),
	})
}

func genHeatTransferKP3(cid string, kp int) generator.Problem {
	// Thermal diffusion timescale tau = L^2 / alpha = L^2 * rho * cp / k.
	kVal := 10 * limit(4, 30)  // 40 to 300 W/(m*K)
	rho := 200 * limit(10, 45) // 2000 to 9000 kg/m^3
	cp := 50 * limit(6, 20)    // 300 to 1000 J/(kg*K)
	lCm := limit(2, 18)        // cm
	lM := float64(lCm) / 100.0
	alpha := float64(kVal) / (float64(rho) * float64(cp))
	tau := lM * lM / alpha
	ans := fmtFloat2(tau)
	q := fmt.Sprintf(
		"A solid plate of thickness %d cm has thermal conductivity %d W/(m·K), density %d kg/m³ and specific heat %d J/(kg·K). Compute the characteristic thermal diffusion time $\\tau = L^2 / \\alpha$ in s, where $\\alpha = k / (\\rho c_p)$. Round to 2 decimal places.",
		lCm, kVal, rho, cp,
	)
	ex := fmt.Sprintf(
		"The diffusivity is $\\alpha = \\frac{%d}{%d \\times %d}$ m²/s, so $\\tau = \\frac{(%s)^2}{\\alpha} = %s$ s.",
		kVal, rho, cp, fmtClean(lM), ans,
	)
	return mkProblem(cid, "heat_transfer_diffusion_tau", kp, q, ans, ex, physMeta{
		unit:           "s",
		dimension:      "T",
		signConvention: "positive equilibration timescale tau = L^2 / alpha",
		coordinates:    "(L, alpha)",
		modelValidity:  "homogeneous diffusive solid obeying the linear heat equation",
		limitingCase:   "L -> 0 gives tau -> 0 quadratically",
	}, map[string]string{
		"Lcm": strconv.Itoa(lCm),
		"k":   strconv.Itoa(kVal),
		"rho": strconv.Itoa(rho),
		"cp":  strconv.Itoa(cp),
	})
}
