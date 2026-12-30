package thermostatmech

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// 11. thermo.ent.second_law

func genSecondLawKP1(cid string, kp int) generator.Problem {
	// Heat engine efficiency eta = (Q_H - Q_C) / Q_H.
	qH := 50 * limit(10, 40) // 500 to 2000 J
	qC := 25 * limit(4, qH/25-2)
	eta := float64(qH-qC) / float64(qH)
	ans := fmtFloat2(eta)
	q := fmt.Sprintf(
		"A cyclic heat engine absorbs %d J from a hot reservoir and rejects %d J to a cold reservoir each cycle. Calculate its thermal efficiency $\\eta = W / Q_H$. Round to 2 decimal places.",
		qH, qC,
	)
	ex := fmt.Sprintf(
		"Net work is $W = Q_H - Q_C = %d - %d = %d$ J, so $\\eta = \\frac{%d}{%d} = %s$.",
		qH, qC, qH-qC, qH-qC, qH, ans,
	)
	return mkProblem(cid, "second_law_eta", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "Q_H > Q_C > 0, W = Q_H - Q_C > 0, 0 < eta < 1",
		coordinates:    "(Q_H, Q_C)",
		modelValidity:  "cyclic heat engine obeying first and second laws",
		limitingCase:   "Kelvin-Planck forbids Q_C = 0 so eta < 1 strictly",
	}, map[string]string{
		"QH": strconv.Itoa(qH),
		"QC": strconv.Itoa(qC),
	})
}

func genSecondLawKP2(cid string, kp int) generator.Problem {
	// Rejected heat Q_C = W * (1 - eta) / eta given W and percentage efficiency.
	etaPct := limit(15, 65) // %
	wJ := 40 * limit(5, 35) // 200 to 1400 J
	eta := float64(etaPct) / 100.0
	qC := float64(wJ) * (1.0 - eta) / eta
	ans := fmtFloat2(qC)
	q := fmt.Sprintf(
		"A heat engine has thermal efficiency %d%% and delivers %d J of net mechanical work per cycle. How much waste heat $Q_C$ in J does it reject to the cold reservoir per cycle? Round to 2 decimal places.",
		etaPct, wJ,
	)
	ex := fmt.Sprintf(
		"Since $Q_H = W / \\eta = %d / %s$, rejected heat is $Q_C = Q_H - W = W(1 - \\eta)/\\eta = %s$ J.",
		wJ, fmtFloat2(eta), ans,
	)
	return mkProblem(cid, "second_law_rejected", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "positive heat rejection magnitude Q_C = Q_H - W",
		coordinates:    "(W, eta)",
		modelValidity:  "cyclic engine constrained by Kelvin-Planck bound eta < 1",
		limitingCase:   "as eta -> 0, Q_C diverges for fixed W",
	}, map[string]string{
		"etaPct": strconv.Itoa(etaPct),
		"W":      strconv.Itoa(wJ),
	})
}

func genSecondLawKP3(cid string, kp int) generator.Problem {
	// Spontaneous conduction entropy change Delta S = Q * (1/T_C - 1/T_H).
	qJ := 100 * limit(6, 40) // 600 to 4000 J
	tC := 20 * limit(12, 22) // 240 to 440 K
	tH := tC + 20*limit(4, 20)
	dS := float64(qJ) * (1.0/float64(tC) - 1.0/float64(tH))
	ans := fmtFloat2(dS)
	q := fmt.Sprintf(
		"Heat $Q = %d$ J flows spontaneously from a reservoir at %d K to a cooler reservoir at %d K. Compute the total entropy change $\\Delta S_{\\text{tot}}$ of the two reservoirs in J/K. Round to 2 decimal places.",
		qJ, tH, tC,
	)
	ex := fmt.Sprintf(
		"Using $\\Delta S_{\\text{tot}} = Q\\left(\\frac{1}{T_C} - \\frac{1}{T_H}\\right) = %d\\left(\\frac{1}{%d} - \\frac{1}{%d}\\right) = %s$ J/K.",
		qJ, tC, tH, ans,
	)
	return mkProblem(cid, "second_law_spont_ds", kp, q, ans, ex, physMeta{
		unit:           "J/K",
		dimension:      "M L^2 T^-2 Theta^-1",
		signConvention: "Delta S_tot > 0 for spontaneous flow from T_H to T_C < T_H",
		coordinates:    "(Q, T_H, T_C)",
		modelValidity:  "two constant-temperature thermal reservoirs exchanging heat directly",
		limitingCase:   "T_C -> T_H gives Delta S_tot -> 0 (reversible limit)",
	}, map[string]string{
		"Q":  strconv.Itoa(qJ),
		"TH": strconv.Itoa(tH),
		"TC": strconv.Itoa(tC),
	})
}

// 12. thermo.ent.carnot_cycle

func genCarnotKP1(cid string, kp int) generator.Problem {
	// Carnot efficiency eta_C = 1 - T_C / T_H.
	tC := 10 * limit(22, 42) // 220 to 420 K
	tH := tC + 10*limit(10, 55)
	eta := 1.0 - float64(tC)/float64(tH)
	ans := fmtFloat2(eta)
	q := fmt.Sprintf(
		"A reversible Carnot engine operates between a hot reservoir at %d K and a cold reservoir at %d K. Calculate its Carnot efficiency $\\eta_C = 1 - T_C/T_H$. Round to 2 decimal places.",
		tH, tC,
	)
	ex := fmt.Sprintf(
		"Substituting Kelvin temperatures gives $\\eta_C = 1 - \\frac{%d}{%d} = %s$.",
		tC, tH, ans,
	)
	return mkProblem(cid, "carnot_efficiency", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "0 < eta_C < 1 with 0 < T_C < T_H",
		coordinates:    "(T_H, T_C)",
		modelValidity:  "reversible Carnot cycle between two thermal baths",
		limitingCase:   "T_C -> T_H gives eta_C -> 0; T_C -> 0 gives eta_C -> 1",
	}, map[string]string{
		"TH": strconv.Itoa(tH),
		"TC": strconv.Itoa(tC),
	})
}

func genCarnotKP2(cid string, kp int) generator.Problem {
	// Carnot maximum work output W = Q_H * (1 - T_C / T_H).
	tC := 20 * limit(12, 22) // 240 to 440 K
	tH := tC + 20*limit(6, 28)
	qH := 50 * limit(10, 45) // 500 to 2250 J
	wMax := float64(qH) * (1.0 - float64(tC)/float64(tH))
	ans := fmtFloat2(wMax)
	q := fmt.Sprintf(
		"A reversible Carnot engine absorbs %d J of heat per cycle at %d K and rejects heat to a sink at %d K. What is the maximum work output in J per cycle? Round to 2 decimal places.",
		qH, tH, tC,
	)
	ex := fmt.Sprintf(
		"The maximum work is $W_{\\max} = Q_H\\left(1 - \\frac{T_C}{T_H}\\right) = %d\\left(1 - \\frac{%d}{%d}\\right) = %s$ J.",
		qH, tC, tH, ans,
	)
	return mkProblem(cid, "carnot_work", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "W_max > 0 done by engine with Q_H > 0 absorbed",
		coordinates:    "(Q_H, T_H, T_C)",
		modelValidity:  "completely reversible cycle between two reservoirs",
		limitingCase:   "T_C -> T_H yields W_max -> 0",
	}, map[string]string{
		"QH": strconv.Itoa(qH),
		"TH": strconv.Itoa(tH),
		"TC": strconv.Itoa(tC),
	})
}

func genCarnotKP3(cid string, kp int) generator.Problem {
	// Cascaded Carnot engines: intermediate T_M = sqrt(T_H * T_C) for equal efficiencies.
	tC := 10 * limit(20, 45) // 200 to 450 K
	tH := tC + 10*limit(15, 65)
	tM := math.Sqrt(float64(tH) * float64(tC))
	ans := fmtFloat2(tM)
	q := fmt.Sprintf(
		"Two reversible Carnot engines operate in series between %d K and %d K via an intermediate reservoir at temperature $T_M$. Find $T_M$ in K so that both engines have the same efficiency. Round to 2 decimal places.",
		tH, tC,
	)
	ex := fmt.Sprintf(
		"Equal efficiencies require $1 - T_M/T_H = 1 - T_C/T_M$, so $T_M = \\sqrt{T_H T_C} = \\sqrt{%d \\times %d} = %s$ K.",
		tH, tC, ans,
	)
	return mkProblem(cid, "carnot_cascade_tm", kp, q, ans, ex, physMeta{
		unit:           "K",
		dimension:      "Theta",
		signConvention: "T_C < T_M < T_H on absolute Kelvin scale",
		coordinates:    "(T_H, T_M, T_C)",
		modelValidity:  "two reversible Carnot engines coupled in series without heat loss",
		limitingCase:   "T_C -> T_H gives T_M -> T_H",
	}, map[string]string{
		"TH": strconv.Itoa(tH),
		"TC": strconv.Itoa(tC),
	})
}

// 13. thermo.ent.refrigerators_pumps

func genRefrigPumpKP1(cid string, kp int) generator.Problem {
	// Refrigerator COP_R = Q_C / (Q_H - Q_C).
	qC := 40 * limit(6, 30)  // 240 to 1200 J
	wIn := 20 * limit(3, 18) // 60 to 360 J
	qH := qC + wIn
	copR := float64(qC) / float64(qH-qC)
	ans := fmtFloat2(copR)
	q := fmt.Sprintf(
		"A refrigerator extracts %d J from its cold interior and rejects %d J to the warm kitchen each cycle. Compute its coefficient of performance $\\text{COP}_R = Q_C / W$. Round to 2 decimal places.",
		qC, qH,
	)
	ex := fmt.Sprintf(
		"Work input is $W = Q_H - Q_C = %d - %d = %d$ J, giving $\\text{COP}_R = \\frac{%d}{%d} = %s$.",
		qH, qC, wIn, qC, wIn, ans,
	)
	return mkProblem(cid, "refrig_cop_r", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "Q_H = Q_C + W_in with all magnitudes positive",
		coordinates:    "(Q_C, Q_H)",
		modelValidity:  "cyclic vapor-compression or gas refrigerator",
		limitingCase:   "W_in -> 0 makes COP_R diverge (zero temperature lift limit)",
	}, map[string]string{
		"QC": strconv.Itoa(qC),
		"QH": strconv.Itoa(qH),
	})
}

func genRefrigPumpKP2(cid string, kp int) generator.Problem {
	// Heat pump COP_HP = T_H / (T_H - T_C) -> heat delivered Q_H = W * COP_HP.
	tC := 5 * limit(46, 57) // 230 to 285 K
	tH := tC + 5*limit(4, 18)
	wIn := 20 * limit(5, 30) // 100 to 600 J
	qH := float64(wIn) * float64(tH) / float64(tH-tC)
	ans := fmtFloat2(qH)
	q := fmt.Sprintf(
		"A reversible Carnot heat pump moves heat from outdoors at %d K into a house at %d K using %d J of electrical work. How much heat $Q_H$ in J does it deliver into the house? Round to 2 decimal places.",
		tC, tH, wIn,
	)
	ex := fmt.Sprintf(
		"The Carnot heat pump has $\\text{COP}_{\\text{HP}} = \\frac{T_H}{T_H - T_C} = \\frac{%d}{%d - %d}$, so $Q_H = W \\cdot \\text{COP}_{\\text{HP}} = %s$ J.",
		tH, tH, tC, ans,
	)
	return mkProblem(cid, "heat_pump_qh", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "Q_H = W_in * COP_HP > W_in",
		coordinates:    "(T_C, T_H, W_in)",
		modelValidity:  "reversible Carnot heat pump between two constant-temperature reservoirs",
		limitingCase:   "T_C -> 0 K gives COP_HP -> 1 and Q_H -> W_in",
	}, map[string]string{
		"TC": strconv.Itoa(tC),
		"TH": strconv.Itoa(tH),
		"W":  strconv.Itoa(wIn),
	})
}

func genRefrigPumpKP3(cid string, kp int) generator.Problem {
	// Minimum cooling power P_min = Qdot_C * (T_H - T_C) / T_C.
	tC := 5 * limit(40, 55) // 200 to 275 K
	tH := tC + 5*limit(6, 22)
	qDotC := 50 * limit(4, 30) // 200 to 1500 W
	pMin := float64(qDotC) * float64(tH-tC) / float64(tC)
	ans := fmtFloat2(pMin)
	q := fmt.Sprintf(
		"A freezer must remove heat at a steady rate of %d W from an interior at %d K while rejecting heat to a room at %d K. Find the minimum mechanical power input in W allowed by the second law. Round to 2 decimal places.",
		qDotC, tC, tH,
	)
	ex := fmt.Sprintf(
		"Using $\\text{COP}_{R,\\max} = \\frac{T_C}{T_H - T_C}$, minimum power is $\\dot{W}_{\\min} = \\dot{Q}_C\\frac{T_H - T_C}{T_C} = %d\\frac{%d - %d}{%d} = %s$ W.",
		qDotC, tH, tC, tC, ans,
	)
	return mkProblem(cid, "refrig_min_power", kp, q, ans, ex, physMeta{
		unit:           "W",
		dimension:      "M L^2 T^-3",
		signConvention: "positive power input into reversed cycle",
		coordinates:    "(Qdot_C, T_C, T_H)",
		modelValidity:  "Carnot upper bound on refrigerator performance",
		limitingCase:   "T_H -> T_C sends minimum power to zero",
	}, map[string]string{
		"QdotC": strconv.Itoa(qDotC),
		"TC":    strconv.Itoa(tC),
		"TH":    strconv.Itoa(tH),
	})
}

// 14. thermo.ent.clausius_theorem

func genClausiusKP1(cid string, kp int) generator.Problem {
	// Discrete 3-reservoir Clausius sum sum(Q_i / T_i) <= 0.
	t1 := 50 * limit(10, 16) // 500 to 800 K
	t2 := 50 * limit(7, 10)  // 350 to 500 K
	t3 := 50 * limit(4, 6)   // 200 to 300 K
	q1 := 100 * limit(8, 22)
	q2 := 100 * limit(3, 12)
	// Choose negative q3 so Clausius sum <= 0
	minQ3 := int(math.Ceil(float64(t3)*(float64(q1)/float64(t1)+float64(q2)/float64(t2))/100.0)) * 100
	q3 := -(minQ3 + 100*limit(1, 8))
	sumVal := float64(q1)/float64(t1) + float64(q2)/float64(t2) + float64(q3)/float64(t3)
	ans := fmtFloat2(sumVal)
	q := fmt.Sprintf(
		"During one cycle, a system exchanges signed heats $Q_1 = %d$ J at %d K, $Q_2 = %d$ J at %d K and $Q_3 = %d$ J at %d K. Compute the Clausius sum $\\sum_i Q_i / T_i$ in J/K. Round to 2 decimal places.",
		q1, t1, q2, t2, q3, t3,
	)
	ex := fmt.Sprintf(
		"Evaluating $\\frac{%d}{%d} + \\frac{%d}{%d} + \\frac{%d}{%d} = %s$ J/K (negative, confirming an irreversible cycle).",
		q1, t1, q2, t2, q3, t3, ans,
	)
	return mkProblem(cid, "clausius_sum", kp, q, ans, ex, physMeta{
		unit:           "J/K",
		dimension:      "M L^2 T^-2 Theta^-1",
		signConvention: "Q_i > 0 into system, Q_i < 0 out of system; sum <= 0",
		coordinates:    "(Q_i, T_i)",
		modelValidity:  "closed cycle interacting with discrete constant-T reservoirs",
		limitingCase:   "reversible cycle yields Clausius sum = 0",
	}, map[string]string{
		"Q1": strconv.Itoa(q1),
		"T1": strconv.Itoa(t1),
		"Q2": strconv.Itoa(q2),
		"T2": strconv.Itoa(t2),
		"Q3": strconv.Itoa(q3),
		"T3": strconv.Itoa(t3),
	})
}

func genClausiusKP2(cid string, kp int) generator.Problem {
	// Phase-change isothermal entropy Delta S = m * L / T in J/K.
	mKg := float64(limit(2, 25)) / 10.0 // 0.2 to 2.5 kg
	lKJ := 10 * limit(15, 65)           // 150 to 650 kJ/kg
	tK := 5 * limit(50, 90)             // 250 to 450 K
	dS := mKg * float64(lKJ) * 1000.0 / float64(tK)
	ans := fmtFloat2(dS)
	q := fmt.Sprintf(
		"A sample of mass %s kg melts reversibly at constant temperature %d K with specific latent heat of fusion %d kJ/kg. Find its entropy change $\\Delta S$ in J/K. Round to 2 decimal places.",
		fmtClean(mKg), tK, lKJ,
	)
	ex := fmt.Sprintf(
		"Along a reversible isothermal phase transition, $\\Delta S = \\frac{mL}{T} = \\frac{%s \\times %d \\times 10^3}{%d} = %s$ J/K.",
		fmtClean(mKg), lKJ, tK, ans,
	)
	return mkProblem(cid, "clausius_phase_ds", kp, q, ans, ex, physMeta{
		unit:           "J/K",
		dimension:      "M L^2 T^-2 Theta^-1",
		signConvention: "Delta S > 0 for melting/vaporization (heat absorbed)",
		coordinates:    "(m, L, T)",
		modelValidity:  "reversible first-order phase transition at constant T and P",
		limitingCase:   "m -> 0 gives Delta S -> 0",
	}, map[string]string{
		"m":   fmtClean(mKg),
		"LkJ": strconv.Itoa(lKJ),
		"T":   strconv.Itoa(tK),
	})
}

func genClausiusKP3(cid string, kp int) generator.Problem {
	// Universe entropy change when hot object of mass m drops into reservoir or melting ice in warm room.
	// Ice melting at T_m = 273 K absorbing Q_rev = Q from room at T_room > 273 K: Delta S_univ = Q(1/T_m - 1/T_room).
	tM := 10 * limit(25, 34) // 250 to 340 K
	tR := tM + 5*limit(4, 24)
	qKJ := limit(10, 85) // kJ
	dS := float64(qKJ) * 1000.0 * (1.0/float64(tM) - 1.0/float64(tR))
	ans := fmtFloat2(dS)
	q := fmt.Sprintf(
		"A solid melts at %d K by absorbing %d kJ of heat from surrounding room air maintained at %d K. Compute the net entropy change of the universe (solid plus air) in J/K. Round to 2 decimal places.",
		tM, qKJ, tR,
	)
	ex := fmt.Sprintf(
		"The solid gains $Q/T_m$ while the air loses $Q/T_{\\text{room}}$, so $\\Delta S_{\\text{univ}} = %d \\times 10^3\\left(\\frac{1}{%d} - \\frac{1}{%d}\\right) = %s$ J/K.",
		qKJ, tM, tR, ans,
	)
	return mkProblem(cid, "clausius_univ_ds", kp, q, ans, ex, physMeta{
		unit:           "J/K",
		dimension:      "M L^2 T^-2 Theta^-1",
		signConvention: "Delta S_univ = Delta S_sys + Delta S_surr >= 0",
		coordinates:    "(Q, T_m, T_room)",
		modelValidity:  "constant-temperature phase change coupled to constant-T room bath",
		limitingCase:   "T_room -> T_m makes melting reversible with Delta S_univ -> 0",
	}, map[string]string{
		"Tm":  strconv.Itoa(tM),
		"Tr":  strconv.Itoa(tR),
		"QkJ": strconv.Itoa(qKJ),
	})
}

// 15. thermo.ent.entropy_changes

func genEntropyChangesKP1(cid string, kp int) generator.Problem {
	// Ideal gas Delta S = n C_V ln(T2/T1) + n R ln(V2/V1).
	n := limit(2, 12)
	t1 := 20 * limit(12, 20)
	t2 := 20 * limit(15, 34)
	v1 := limit(4, 16)
	v2 := limit(6, 36)
	for t1 == t2 && v1 == v2 {
		v2 += 4
	}
	cvFactor := pickFloat([]float64{1.5, 2.5}) // C_V / R
	cvLabel := "monatomic"
	if cvFactor == 2.5 {
		cvLabel = "rigid diatomic"
	}
	dS := float64(n) * gasR * (cvFactor*math.Log(float64(t2)/float64(t1)) + math.Log(float64(v2)/float64(v1)))
	ans := fmtFloat2(dS)
	q := fmt.Sprintf(
		"A %s ideal gas ($C_V = %s R$) of %d mol changes state from (%d K, %d L) to (%d K, %d L). Using $R = 8.314$ J/(mol·K), find its entropy change $\\Delta S$ in J/K. Round to 2 decimal places.",
		cvLabel, fmtClean(cvFactor), n, t1, v1, t2, v2,
	)
	ex := fmt.Sprintf(
		"Using $\\Delta S = n C_V \\ln(T_2/T_1) + n R \\ln(V_2/V_1) = %d(8.314)[%s\\ln(%d/%d) + \\ln(%d/%d)] = %s$ J/K.",
		n, fmtClean(cvFactor), t2, t1, v2, v1, ans,
	)
	return mkProblem(cid, "entropy_ideal_gas", kp, q, ans, ex, physMeta{
		unit:           "J/K",
		dimension:      "M L^2 T^-2 Theta^-1",
		signConvention: "state function Delta S independent of process reversibility",
		coordinates:    "(T, V, n)",
		modelValidity:  "ideal gas with constant molar heat capacity C_V",
		limitingCase:   "reversible adiabat T2/T1 = (V1/V2)^(R/C_V) yields Delta S = 0",
	}, map[string]string{
		"n":   strconv.Itoa(n),
		"cvf": fmtClean(cvFactor),
		"T1":  strconv.Itoa(t1),
		"V1":  strconv.Itoa(v1),
		"T2":  strconv.Itoa(t2),
		"V2":  strconv.Itoa(v2),
	})
}

func genEntropyChangesKP2(cid string, kp int) generator.Problem {
	// Equilibration of two identical blocks of heat capacity C at T1 and T2: Delta S_tot = C ln((T1+T2)^2 / (4 T1 T2)).
	cJK := 25 * limit(4, 30) // 100 to 750 J/K
	t1 := 10 * limit(24, 36)
	t2 := t1 + 10*limit(6, 30)
	tF := float64(t1+t2) / 2.0
	dS := float64(cJK) * math.Log((tF*tF)/(float64(t1)*float64(t2)))
	ans := fmtFloat2(dS)
	q := fmt.Sprintf(
		"Two identical metal blocks, each of constant heat capacity %d J/K, are initially at %d K and %d K and equilibrate thermally inside an insulated container. Compute the total entropy change $\\Delta S_{\\text{tot}}$ in J/K. Round to 2 decimal places.",
		cJK, t1, t2,
	)
	ex := fmt.Sprintf(
		"The equilibrium temperature is $T_f = \\frac{%d + %d}{2} = %s$ K, giving $\\Delta S_{\\text{tot}} = C\\ln\\left(\\frac{T_f^2}{T_1 T_2}\\right) = %s$ J/K.",
		t1, t2, fmtClean(tF), ans,
	)
	return mkProblem(cid, "entropy_two_blocks", kp, q, ans, ex, physMeta{
		unit:           "J/K",
		dimension:      "M L^2 T^-2 Theta^-1",
		signConvention: "Delta S_tot > 0 strictly when T1 != T2 by AM-GM inequality",
		coordinates:    "(C, T_1, T_2)",
		modelValidity:  "constant heat capacity solids in an adiabatic enclosure",
		limitingCase:   "T1 -> T2 gives Delta S_tot -> 0",
	}, map[string]string{
		"C":  strconv.Itoa(cJK),
		"T1": strconv.Itoa(t1),
		"T2": strconv.Itoa(t2),
	})
}

func genEntropyChangesKP3(cid string, kp int) generator.Problem {
	// Entropy of mixing of two distinct ideal gases: Delta S_mix = -R (n1 ln x1 + n2 ln x2).
	n1 := limit(2, 16)
	n2 := limit(2, 16)
	tot := float64(n1 + n2)
	x1 := float64(n1) / tot
	x2 := float64(n2) / tot
	dS := -gasR * (float64(n1)*math.Log(x1) + float64(n2)*math.Log(x2))
	ans := fmtFloat2(dS)
	q := fmt.Sprintf(
		"Two distinct ideal gases, %d mol of neon and %d mol of krypton, are initially separated at the same temperature and pressure and then allowed to mix isothermally. Using $R = 8.314$ J/(mol·K), calculate the entropy of mixing $\\Delta S_{\\text{mix}}$ in J/K. Round to 2 decimal places.",
		n1, n2,
	)
	ex := fmt.Sprintf(
		"With mole fractions $x_1 = %d/%d$ and $x_2 = %d/%d$, $\\Delta S_{\\text{mix}} = -R(n_1\\ln x_1 + n_2\\ln x_2) = %s$ J/K.",
		n1, n1+n2, n2, n1+n2, ans,
	)
	return mkProblem(cid, "entropy_mixing", kp, q, ans, ex, physMeta{
		unit:           "J/K",
		dimension:      "M L^2 T^-2 Theta^-1",
		signConvention: "Delta S_mix > 0 for distinguishable ideal gases",
		coordinates:    "(n_1, n_2)",
		modelValidity:  "distinct non-reacting ideal gases at equal initial T and P",
		limitingCase:   "identical gases give Delta S_mix = 0",
	}, map[string]string{
		"n1": strconv.Itoa(n1),
		"n2": strconv.Itoa(n2),
	})
}

// 16. thermo.ent.irreversibility_exergy

func genExergyKP1(cid string, kp int) generator.Problem {
	// Steady-state entropy production rate Sdot_gen = Qdot * (1/T_C - 1/T_H).
	qDot := 50 * limit(4, 36) // 200 to 1800 W
	tC := 10 * limit(26, 40)
	tH := tC + 10*limit(6, 35)
	sDot := float64(qDot) * (1.0/float64(tC) - 1.0/float64(tH))
	ans := fmtFloat2(sDot)
	q := fmt.Sprintf(
		"A thermal bridge conducts heat steadily at %d W from a furnace at %d K to a cooling block at %d K. Compute the steady-state entropy production rate $\\dot{S}_{\\text{gen}}$ in W/K. Round to 2 decimal places.",
		qDot, tH, tC,
	)
	ex := fmt.Sprintf(
		"The entropy generation rate is $\\dot{S}_{\\text{gen}} = \\dot{Q}\\left(\\frac{1}{T_C} - \\frac{1}{T_H}\\right) = %d\\left(\\frac{1}{%d} - \\frac{1}{%d}\\right) = %s$ W/K.",
		qDot, tC, tH, ans,
	)
	return mkProblem(cid, "exergy_sdot_gen", kp, q, ans, ex, physMeta{
		unit:           "W/K",
		dimension:      "M L^2 T^-3 Theta^-1",
		signConvention: "Sdot_gen > 0 for steady conduction down a temperature gradient",
		coordinates:    "(Qdot, T_H, T_C)",
		modelValidity:  "steady-state heat conduction between constant-T boundaries",
		limitingCase:   "T_H -> T_C sends Sdot_gen -> 0",
	}, map[string]string{
		"Qdot": strconv.Itoa(qDot),
		"TH":   strconv.Itoa(tH),
		"TC":   strconv.Itoa(tC),
	})
}

func genExergyKP2(cid string, kp int) generator.Problem {
	// Gouy-Stodola lost work W_lost = T_0 * Q * (1/T_C - 1/T_H).
	t0 := 10 * limit(27, 31) // 270 to 310 K
	tC := t0 + 10*limit(4, 15)
	tH := tC + 10*limit(8, 35)
	qJ := 100 * limit(8, 45)
	wLost := float64(t0) * float64(qJ) * (1.0/float64(tC) - 1.0/float64(tH))
	ans := fmtFloat2(wLost)
	q := fmt.Sprintf(
		"Heat $Q = %d$ J transfers irreversibly from %d K to %d K in an environment at dead-state temperature $T_0 = %d$ K. Using the Gouy-Stodola theorem $W_{\\text{lost}} = T_0 S_{\\text{gen}}$, find the lost work in J. Round to 2 decimal places.",
		qJ, tH, tC, t0,
	)
	ex := fmt.Sprintf(
		"First $S_{\\text{gen}} = %d(1/%d - 1/%d)$ J/K; multiplying by $T_0 = %d$ K yields $W_{\\text{lost}} = %s$ J.",
		qJ, tC, tH, t0, ans,
	)
	return mkProblem(cid, "exergy_lost_work", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "W_lost = T_0 S_gen >= 0",
		coordinates:    "(Q, T_H, T_C, T_0)",
		modelValidity:  "Gouy-Stodola theorem relative to an ambient reservoir at T_0",
		limitingCase:   "S_gen = 0 gives W_lost = 0",
	}, map[string]string{
		"Q":  strconv.Itoa(qJ),
		"TH": strconv.Itoa(tH),
		"TC": strconv.Itoa(tC),
		"T0": strconv.Itoa(t0),
	})
}

func genExergyKP3(cid string, kp int) generator.Problem {
	// Finite body thermal exergy W_max = C * ((T1 - T0) - T0 * ln(T1 / T0)).
	cJK := 20 * limit(5, 35) // 100 to 700 J/K
	t0 := 10 * limit(28, 31)
	t1 := t0 + 20*limit(5, 25)
	wMax := float64(cJK) * (float64(t1-t0) - float64(t0)*math.Log(float64(t1)/float64(t0)))
	ans := fmtFloat2(wMax)
	q := fmt.Sprintf(
		"A hot solid of constant heat capacity %d J/K at initial temperature %d K sits in an ambient bath at %d K. Compute its thermal exergy (maximum reversible work) $W_{\\max} = C[(T_1 - T_0) - T_0\\ln(T_1/T_0)]$ in J. Round to 2 decimal places.",
		cJK, t1, t0,
	)
	ex := fmt.Sprintf(
		"Evaluating $W_{\\max} = %d[(%d - %d) - %d\\ln(%d/%d)] = %s$ J.",
		cJK, t1, t0, t0, t1, t0, ans,
	)
	return mkProblem(cid, "exergy_finite_body", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "W_max >= 0 extractable by reversible Carnot cooling to T_0",
		coordinates:    "(C, T_1, T_0)",
		modelValidity:  "constant heat capacity body equilibrating with an infinite bath at T_0",
		limitingCase:   "T_1 -> T_0 gives W_max -> C (T_1 - T_0)^2 / (2 T_0) -> 0",
	}, map[string]string{
		"C":  strconv.Itoa(cJK),
		"T1": strconv.Itoa(t1),
		"T0": strconv.Itoa(t0),
	})
}

// 17. thermo.ent.fundamental_relation

func genFundRelKP1(cid string, kp int) generator.Problem {
	// Differential energy shift dU = T dS - P dV (P in kPa, dV in L => kPa*L = J).
	tK := 10 * limit(25, 55) // 250 to 550 K
	dS := float64(limit(10, 60)) / 10.0
	pKPa := 10 * limit(8, 30)
	dVL := float64(limit(-15, 25)) / 10.0
	if dVL == 0 {
		dVL = 1.5
	}
	dU := float64(tK)*dS - float64(pKPa)*dVL
	ans := fmtFloat2(dU)
	q := fmt.Sprintf(
		"Near an equilibrium state at %d K and %d kPa, a closed system undergoes small state shifts $\\Delta S = %s$ J/K and $\\Delta V = %s$ L. Using the fundamental identity $\\Delta U \\approx T\\Delta S - P\\Delta V$, find $\\Delta U$ in J. Round to 2 decimal places.",
		tK, pKPa, fmtClean(dS), fmtClean(dVL),
	)
	ex := fmt.Sprintf(
		"With $1\\text{ kPa}\\cdot\\text{L} = 1\\text{ J}$, $\\Delta U = (%d)(%s) - (%d)(%s) = %s$ J.",
		tK, fmtClean(dS), pKPa, fmtClean(dVL), ans,
	)
	return mkProblem(cid, "fund_rel_du", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "dU = T dS - P dV",
		coordinates:    "(S, V)",
		modelValidity:  "linearized equilibrium shift between neighboring closed-system states",
		limitingCase:   "dS = 0 gives dU = -P dV (isentropic)",
	}, map[string]string{
		"T":   strconv.Itoa(tK),
		"P":   strconv.Itoa(pKPa),
		"dS":  fmtClean(dS),
		"dVL": fmtClean(dVL),
	})
}

func genFundRelKP2(cid string, kp int) generator.Problem {
	// Extract T from S(U, V) = A * U^alpha * V^beta -> 1/T = (dS/dU)_V = alpha * S / U => T = U / (alpha * S).
	alphaNum := limit(2, 9) // alpha = alphaNum / 10 (0.2 to 0.9)
	alpha := float64(alphaNum) / 10.0
	uJ := 100 * limit(10, 60) // 1000 to 6000 J
	sJK := limit(10, 45)      // J/K
	tK := float64(uJ) / (alpha * float64(sJK))
	ans := fmtFloat2(tK)
	q := fmt.Sprintf(
		"A simple thermodynamic system has entropy scaling $S(U, V) = c U^{%s} V^{0.4}$. At a state where $U = %d$ J and $S = %d$ J/K, use $1/T = (\\partial S/\\partial U)_V$ to find its absolute temperature $T$ in K. Round to 2 decimal places.",
		fmtClean(alpha), uJ, sJK,
	)
	ex := fmt.Sprintf(
		"Differentiating gives $\\frac{1}{T} = \\frac{%s S}{U}$, so $T = \\frac{U}{%s S} = \\frac{%d}{%s \\times %d} = %s$ K.",
		fmtClean(alpha), fmtClean(alpha), uJ, fmtClean(alpha), sJK, ans,
	)
	return mkProblem(cid, "fund_rel_temp_deriv", kp, q, ans, ex, physMeta{
		unit:           "K",
		dimension:      "Theta",
		signConvention: "1/T = (dS/dU)_V > 0",
		coordinates:    "(U, V)",
		modelValidity:  "smooth fundamental entropy relation S(U, V)",
		limitingCase:   "U -> 0 sends T -> 0",
	}, map[string]string{
		"alpha": fmtClean(alpha),
		"U":     strconv.Itoa(uJ),
		"S":     strconv.Itoa(sJK),
	})
}

func genFundRelKP3(cid string, kp int) generator.Problem {
	// Open system dU = T dS - P dV + mu dn.
	tK := 10 * limit(26, 45)
	pKPa := 10 * limit(8, 25)
	dS := float64(limit(5, 35)) / 10.0
	dVL := float64(limit(2, 20)) / 10.0
	mu := 50 * limit(-12, 20) // J/mol
	if mu == 0 {
		mu = 200
	}
	dn := float64(limit(2, 15)) / 10.0 // mol
	dU := float64(tK)*dS - float64(pKPa)*dVL + float64(mu)*dn
	ans := fmtFloat2(dU)
	q := fmt.Sprintf(
		"An open equilibrium system at %d K, %d kPa and molar chemical potential $\\mu = %d$ J/mol undergoes small shifts $\\Delta S = %s$ J/K, $\\Delta V = %s$ L and $\\Delta n = %s$ mol. Using $\\Delta U \\approx T\\Delta S - P\\Delta V + \\mu\\Delta n$, find $\\Delta U$ in J. Round to 2 decimal places.",
		tK, pKPa, mu, fmtClean(dS), fmtClean(dVL), fmtClean(dn),
	)
	ex := fmt.Sprintf(
		"Evaluating $\\Delta U = (%d)(%s) - (%d)(%s) + (%d)(%s) = %s$ J.",
		tK, fmtClean(dS), pKPa, fmtClean(dVL), mu, fmtClean(dn), ans,
	)
	return mkProblem(cid, "fund_rel_open", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "dU = T dS - P dV + mu dn",
		coordinates:    "(S, V, n)",
		modelValidity:  "open single-component equilibrium system",
		limitingCase:   "dn = 0 recovers the closed-system identity",
	}, map[string]string{
		"T":   strconv.Itoa(tK),
		"P":   strconv.Itoa(pKPa),
		"mu":  strconv.Itoa(mu),
		"dS":  fmtClean(dS),
		"dVL": fmtClean(dVL),
		"dn":  fmtClean(dn),
	})
}

// 18. thermo.ent.third_law

func genThirdLawKP1(cid string, kp int) generator.Problem {
	// Low-T entropy S(T) = int_0^T (gamma T' + beta T'^3)/T' dT' = gamma T + (1/3) beta T^3 (in mJ/(mol*K)).
	gammaMJ := float64(limit(5, 30)) / 10.0 // mJ/(mol*K^2)
	betaMJ := float64(limit(3, 24)) / 100.0 // mJ/(mol*K^4)
	tK := limit(2, 12)
	sMJ := gammaMJ*float64(tK) + (betaMJ/3.0)*float64(tK*tK*tK)
	ans := fmtFloat2(sMJ)
	q := fmt.Sprintf(
		"Near absolute zero, a metal has molar heat capacity $C_V(T) = \\gamma T + \\beta T^3$ with $\\gamma = %s$ mJ/(mol·K²) and $\\beta = %s$ mJ/(mol·K⁴). Assuming $S(0) = 0$, compute its molar entropy at %d K in mJ/(mol·K). Round to 2 decimal places.",
		fmtClean(gammaMJ), fmtClean(betaMJ), tK,
	)
	ex := fmt.Sprintf(
		"Integrating $C_V(T')/T'$ from 0 to $T$ gives $S(T) = \\gamma T + \\frac{1}{3}\\beta T^3 = (%s)(%d) + \\frac{1}{3}(%s)(%d^3) = %s$ mJ/(mol·K).",
		fmtClean(gammaMJ), tK, fmtClean(betaMJ), tK, ans,
	)
	return mkProblem(cid, "third_law_low_t_s", kp, q, ans, ex, physMeta{
		unit:           "mJ/(mol*K)",
		dimension:      "M L^2 T^-2 N^-1 Theta^-1",
		signConvention: "Planck third law S(0) = 0",
		coordinates:    "(T, gamma, beta)",
		modelValidity:  "cryogenic metal T << Theta_D and T << T_F",
		limitingCase:   "T -> 0 gives S(T) -> 0 linearly",
	}, map[string]string{
		"gamma": fmtClean(gammaMJ),
		"beta":  fmtClean(betaMJ),
		"T":     strconv.Itoa(tK),
	})
}

func genThirdLawKP2(cid string, kp int) generator.Problem {
	// Absolute molar entropy from solid S_solid + Delta H_fus / T_m + C_liq ln(T / T_m).
	sSol := limit(15, 55)         // J/(mol*K)
	dhFus := 100 * limit(30, 120) // J/mol
	tM := 10 * limit(18, 32)      // 180 to 320 K
	cLiq := limit(30, 85)         // J/(mol*K)
	tFinal := tM + 10*limit(4, 20)
	sAbs := float64(sSol) + float64(dhFus)/float64(tM) + float64(cLiq)*math.Log(float64(tFinal)/float64(tM))
	ans := fmtFloat2(sAbs)
	q := fmt.Sprintf(
		"A pure solid reaches molar entropy %d J/(mol·K) at its melting point %d K, melts with molar enthalpy of fusion %d J/mol and is heated as a liquid ($C_P = %d$ J/(mol·K)) to %d K. Find its absolute molar entropy at %d K in J/(mol·K). Round to 2 decimal places.",
		sSol, tM, dhFus, cLiq, tFinal, tFinal,
	)
	ex := fmt.Sprintf(
		"Summing contributions gives $S = %d + \\frac{%d}{%d} + %d\\ln\\left(\\frac{%d}{%d}\\right) = %s$ J/(mol·K).",
		sSol, dhFus, tM, cLiq, tFinal, tM, ans,
	)
	return mkProblem(cid, "third_law_abs_entropy", kp, q, ans, ex, physMeta{
		unit:           "J/(mol*K)",
		dimension:      "M L^2 T^-2 N^-1 Theta^-1",
		signConvention: "absolute molar entropy anchored at S(0 K) = 0",
		coordinates:    "(S_sol, Delta H_fus, T_m, C_P, T)",
		modelValidity:  "calorimetric integration across reversible melting and constant-C_P liquid heating",
		limitingCase:   "T -> T_m removes the liquid heating logarithm",
	}, map[string]string{
		"Ssol":  strconv.Itoa(sSol),
		"dHfus": strconv.Itoa(dhFus),
		"Tm":    strconv.Itoa(tM),
		"Cliq":  strconv.Itoa(cLiq),
		"T":     strconv.Itoa(tFinal),
	})
}

func genThirdLawKP3(cid string, kp int) generator.Problem {
	// Residual molar entropy S_0 = n * R * ln(g) for g-fold frozen orientational degeneracy.
	n := limit(1, 12)
	g := limit(2, 16)
	s0 := float64(n) * gasR * math.Log(float64(g))
	ans := fmtFloat2(s0)
	q := fmt.Sprintf(
		"A quenched crystal of %d mol retains %d equally probable frozen orientations per molecule as $T \\to 0$ K. Using $R = 8.314$ J/(mol·K), compute its residual entropy $S_0 = n R \\ln g$ in J/K. Round to 2 decimal places.",
		n, g,
	)
	ex := fmt.Sprintf(
		"Evaluating $S_0 = %d \\times 8.314 \\times \\ln(%d) = %s$ J/K.",
		n, g, ans,
	)
	return mkProblem(cid, "third_law_residual", kp, q, ans, ex, physMeta{
		unit:           "J/K",
		dimension:      "M L^2 T^-2 Theta^-1",
		signConvention: "S_0 >= 0 with S_0 = 0 for unique ground state g = 1",
		coordinates:    "(n, g)",
		modelValidity:  "independent frozen orientational degeneracy per molecule",
		limitingCase:   "g = 1 yields S_0 = 0 (Planck third law)",
	}, map[string]string{
		"n": strconv.Itoa(n),
		"g": strconv.Itoa(g),
	})
}

// 19. thermo.ent.engine_cycles

func genEngineCyclesKP1(cid string, kp int) generator.Problem {
	// Otto cycle efficiency eta = 1 - r^(1 - gamma).
	r := float64(limit(50, 140)) / 10.0 // 5.0 to 14.0
	gamma := pickFloat([]float64{1.3, 1.35, 1.4, 1.67})
	eta := 1.0 - math.Pow(r, 1.0-gamma)
	ans := fmtFloat2(eta)
	q := fmt.Sprintf(
		"An air-standard Otto cycle operates with compression ratio $r = %s$ and adiabatic index $\\gamma = %s$. Calculate its thermal efficiency $\\eta_{\\text{Otto}} = 1 - r^{1 - \\gamma}$. Round to 2 decimal places.",
		fmtClean(r), fmtClean(gamma),
	)
	ex := fmt.Sprintf(
		"Substituting $r = %s$ and $\\gamma = %s$ gives $\\eta_{\\text{Otto}} = 1 - (%s)^{1 - %s} = %s$.",
		fmtClean(r), fmtClean(gamma), fmtClean(r), fmtClean(gamma), ans,
	)
	return mkProblem(cid, "cycle_otto_eta", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "0 < eta_Otto < 1 for r > 1 and gamma > 1",
		coordinates:    "(r, gamma)",
		modelValidity:  "air-standard reversible Otto cycle with constant gamma",
		limitingCase:   "r -> 1 gives eta_Otto -> 0",
	}, map[string]string{
		"r":     fmtClean(r),
		"gamma": fmtClean(gamma),
	})
}

func genEngineCyclesKP2(cid string, kp int) generator.Problem {
	// Brayton cycle efficiency eta = 1 - r_p^((1 - gamma)/gamma).
	rp := float64(limit(40, 220)) / 10.0 // 4.0 to 22.0
	gamma := pickFloat([]float64{1.3, 1.35, 1.4, 1.67})
	eta := 1.0 - math.Pow(rp, (1.0-gamma)/gamma)
	ans := fmtFloat2(eta)
	q := fmt.Sprintf(
		"An ideal Brayton gas-turbine cycle runs at compressor pressure ratio $r_p = %s$ with $\\gamma = %s$. Calculate its thermal efficiency $\\eta_{\\text{Brayton}} = 1 - r_p^{(1 - \\gamma)/\\gamma}$. Round to 2 decimal places.",
		fmtClean(rp), fmtClean(gamma),
	)
	ex := fmt.Sprintf(
		"With exponent $(1 - %s)/%s$, $\\eta_{\\text{Brayton}} = 1 - (%s)^{(1 - %s)/%s} = %s$.",
		fmtClean(gamma), fmtClean(gamma), fmtClean(rp), fmtClean(gamma), fmtClean(gamma), ans,
	)
	return mkProblem(cid, "cycle_brayton_eta", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "0 < eta_Brayton < 1 for r_p > 1 and gamma > 1",
		coordinates:    "(r_p, gamma)",
		modelValidity:  "air-standard reversible Brayton cycle with constant gamma",
		limitingCase:   "r_p -> 1 gives eta_Brayton -> 0",
	}, map[string]string{
		"rp":    fmtClean(rp),
		"gamma": fmtClean(gamma),
	})
}

func genEngineCyclesKP3(cid string, kp int) generator.Problem {
	// Diesel cycle efficiency eta = 1 - r^(1-gamma) * (r_c^gamma - 1) / (gamma * (r_c - 1)).
	r := limit(12, 24)
	rc := float64(limit(15, 40)) / 10.0 // 1.5 to 4.0
	gamma := pickFloat([]float64{1.35, 1.4})
	factor := (math.Pow(rc, gamma) - 1.0) / (gamma * (rc - 1.0))
	eta := 1.0 - math.Pow(float64(r), 1.0-gamma)*factor
	ans := fmtFloat2(eta)
	q := fmt.Sprintf(
		"An air-standard Diesel cycle has compression ratio $r = %d$, cutoff ratio $r_c = %s$ and $\\gamma = %s$. Compute its thermal efficiency $\\eta_{\\text{Diesel}} = 1 - r^{1 - \\gamma}\\frac{r_c^\\gamma - 1}{\\gamma(r_c - 1)}$. Round to 2 decimal places.",
		r, fmtClean(rc), fmtClean(gamma),
	)
	ex := fmt.Sprintf(
		"Evaluating the cutoff factor $\\frac{(%s)^{%s} - 1}{%s(%s - 1)}$ and multiplying by $%d^{1 - %s}$ gives $\\eta_{\\text{Diesel}} = %s$.",
		fmtClean(rc), fmtClean(gamma), fmtClean(gamma), fmtClean(rc), r, fmtClean(gamma), ans,
	)
	return mkProblem(cid, "cycle_diesel_eta", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "0 < eta_Diesel < eta_Otto < 1 for r_c > 1",
		coordinates:    "(r, r_c, gamma)",
		modelValidity:  "air-standard reversible Diesel cycle with constant gamma",
		limitingCase:   "r_c -> 1+ recovers the Otto efficiency",
	}, map[string]string{
		"r":     strconv.Itoa(r),
		"rc":    fmtClean(rc),
		"gamma": fmtClean(gamma),
	})
}

// 20. thermo.ent.entropy_maximum

func genEntropyMaxKP1(cid string, kp int) generator.Problem {
	// Equilibrium energy partition between two isolated ideal gas chambers (n1, n2 moles, same C_V) at total energy U_tot.
	n1 := limit(2, 16)
	n2 := limit(2, 16)
	uTot := 100 * limit(10, 45) // J
	u1 := float64(uTot) * float64(n1) / float64(n1+n2)
	ans := fmtFloat2(u1)
	q := fmt.Sprintf(
		"An isolated container of total internal energy %d J is divided by a fixed diathermal wall into chamber 1 (%d mol) and chamber 2 (%d mol) of the same ideal gas. Maximizing total entropy, find the equilibrium internal energy $U_1$ of chamber 1 in J. Round to 2 decimal places.",
		uTot, n1, n2,
	)
	ex := fmt.Sprintf(
		"Maximizing $S_1(U_1) + S_2(U_{\\text{tot}} - U_1)$ equates temperatures $T_1 = T_2$, giving $U_1 = U_{\\text{tot}}\\frac{n_1}{n_1 + n_2} = %d \\times \\frac{%d}{%d} = %s$ J.",
		uTot, n1, n1+n2, ans,
	)
	return mkProblem(cid, "entropy_max_energy", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "U_1 + U_2 = U_tot > 0 with equal final T",
		coordinates:    "(U_1, U_2)",
		modelValidity:  "isolated composite ideal-gas system sharing heat through a fixed wall",
		limitingCase:   "n1 = n2 splits internal energy equally",
	}, map[string]string{
		"Utot": strconv.Itoa(uTot),
		"n1":   strconv.Itoa(n1),
		"n2":   strconv.Itoa(n2),
	})
}

func genEntropyMaxKP2(cid string, kp int) generator.Problem {
	// Movable diathermal piston volume partition V1 = V_tot * n1 / (n1 + n2).
	n1 := limit(2, 18)
	n2 := limit(2, 18)
	vTot := limit(20, 120) // L
	v1 := float64(vTot) * float64(n1) / float64(n1+n2)
	ans := fmtFloat2(v1)
	q := fmt.Sprintf(
		"An isolated cylinder of total volume %d L is split by a movable diathermal piston between %d mol of ideal gas on the left and %d mol on the right. Maximizing total entropy, find the equilibrium left-chamber volume $V_1$ in L. Round to 2 decimal places.",
		vTot, n1, n2,
	)
	ex := fmt.Sprintf(
		"Maximum entropy enforces $T_1 = T_2$ and $P_1 = P_2$, so $V_1 = V_{\\text{tot}}\\frac{n_1}{n_1 + n_2} = %d \\times \\frac{%d}{%d} = %s$ L.",
		vTot, n1, n1+n2, ans,
	)
	return mkProblem(cid, "entropy_max_volume", kp, q, ans, ex, physMeta{
		unit:           "L",
		dimension:      "L^3",
		signConvention: "V_1 + V_2 = V_tot with P_1 = P_2 and T_1 = T_2",
		coordinates:    "(V_1, V_2)",
		modelValidity:  "isolated composite ideal gas with frictionless movable diathermal piston",
		limitingCase:   "n2 >> n1 compresses V1 -> 0",
	}, map[string]string{
		"Vtot": strconv.Itoa(vTot),
		"n1":   strconv.Itoa(n1),
		"n2":   strconv.Itoa(n2),
	})
}

func genEntropyMaxKP3(cid string, kp int) generator.Problem {
	// Concavity of S(U): (d^2 S / dU^2)_V = -1 / (T^2 C_V). Ask for C_V = -1 / (T^2 * s2) or compute |d^2 S / dU^2| * 10^6.
	// Better: ask for C_V in J/K from T and curvature magnitude K = |d^2 S / dU^2| in 10^-8 (J*K)^-1!
	// Even cleaner: compute |d^2 S / dU^2| in 10^-6 (J*K)^-1 = 10^6 / (T^2 * C_V).
	tK := 10 * limit(10, 40) // 100 to 400 K
	cV := 5 * limit(4, 30)   // 20 to 150 J/K
	curvMicro := 1e6 / (float64(tK*tK) * float64(cV))
	ans := fmtFloat2(curvMicro)
	q := fmt.Sprintf(
		"A stable equilibrium system at %d K has constant-volume heat capacity $C_V = %d$ J/K. From entropy concavity $(\\partial^2 S / \\partial U^2)_V = -1/(T^2 C_V)$, compute the magnitude $|(\\partial^2 S / \\partial U^2)_V|$ in units of $10^{-6}$ (J·K)⁻¹. Round to 2 decimal places.",
		tK, cV,
	)
	ex := fmt.Sprintf(
		"Evaluating $\\frac{10^6}{T^2 C_V} = \\frac{10^6}{%d^2 \\times %d} = %s$ in units of $10^{-6}$ (J·K)⁻¹.",
		tK, cV, ans,
	)
	return mkProblem(cid, "entropy_concavity", kp, q, ans, ex, physMeta{
		unit:           "1e-6/(J*K)",
		dimension:      "M^-1 L^-2 T^2 Theta^-1",
		signConvention: "(d^2 S / dU^2)_V <= 0 implies C_V >= 0",
		coordinates:    "(T, C_V)",
		modelValidity:  "thermally stable extensive system with positive heat capacity",
		limitingCase:   "C_V -> infinity (heat bath) flattens entropy curvature to zero",
	}, map[string]string{
		"T":  strconv.Itoa(tK),
		"CV": strconv.Itoa(cV),
	})
}
