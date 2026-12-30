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
		"A temperatura constante %d K, um processo em um recipiente rígido tem $\\Delta U = %d$ J e $\\Delta S = %d$ J/K. Calcule a variação da energia livre de Helmholtz $\\Delta F = \\Delta U - T\\Delta S$ em J.",
		tK, dU, dS,
	)
	ex := fmt.Sprintf(
		"Substituindo, obtém-se $\\Delta F = %d - (%d)(%d) = %s$ J.",
		dU, tK, dS, ans,
	)
	return mkProblem(cid, "helmholtz_delta_f", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "Delta F < 0 indica evolução espontânea a T e V constantes",
		coordinates:    "(T, V, N)",
		modelValidity:  "sistema fechado a temperatura constante",
		limitingCase:   "T -> 0 dá Delta F -> Delta U",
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
		"Uma amostra de %d mol de gás ideal a %d K se expande isotermicamente de %d L para %d L. Usando $W_{\\max} = -\\Delta F = nRT\\ln(V_2/V_1)$ com $R = 8.314$ J/(mol·K), encontre o trabalho máximo extraível em J. Arredonde para 2 casas decimais.",
		n, tK, v1, v2,
	)
	ex := fmt.Sprintf(
		"Como $\\Delta U = 0$ para um gás ideal em isoterma, $W_{\\max} = -\\Delta F = %d(8.314)(%d)\\ln(%d/%d) = %s$ J.",
		n, tK, v2, v1, ans,
	)
	return mkProblem(cid, "helmholtz_max_work", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "W_max = -Delta F > 0 para expansão isotérmica",
		coordinates:    "(n, T, V_1, V_2)",
		modelValidity:  "gás ideal isotérmico acoplado a um único reservatório a T",
		limitingCase:   "V2 -> V1 resulta em W_max -> 0",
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
		"Um fluido tem energia livre de Helmholtz $F(T, V) = -%d T \\ln(V/V_0) + %d/V$ (em J com $T$ em K e $V$ em L). Usando $P = -(\\partial F/\\partial V)_T$ (onde 1 J/L = 1 kPa), encontre a pressão em kPa em $T = %d$ K e $V = %d$ L. Arredonde para 2 casas decimais.",
		c1, c2, tK, vL,
	)
	ex := fmt.Sprintf(
		"Derivando, obtém-se $P = \\frac{%d T}{V} + \\frac{%d}{V^2} = \\frac{%d(%d)}{%d} + \\frac{%d}{%d^2} = %s$ kPa.",
		c1, c2, c1, tK, vL, c2, vL, ans,
	)
	return mkProblem(cid, "helmholtz_pressure_deriv", kp, q, ans, ex, physMeta{
		unit:           "kPa",
		dimension:      "M L^-1 T^-2",
		signConvention: "P = -(dF/dV)_T > 0",
		coordinates:    "(T, V)",
		modelValidity:  "potencial de Helmholtz diferenciável F(T, V)",
		limitingCase:   "c2 = 0 recupera a escala de gás ideal P proporcional a T/V",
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
		"Um processo a pressão constante a %d K tem $\\Delta H = %d$ kJ e $\\Delta S = %d$ J/K. Calcule a variação da energia livre de Gibbs $\\Delta G = \\Delta H - T\\Delta S$ em kJ. Arredonde para 2 casas decimais.",
		tK, dhKJ, dS,
	)
	ex := fmt.Sprintf(
		"Convertendo $T\\Delta S = %d(%d)/1000 = %s$ kJ, obtém-se $\\Delta G = %d - (%s) = %s$ kJ.",
		tK, dS, fmtFloat2(float64(tK*dS)/1000.0), dhKJ, fmtFloat2(float64(tK*dS)/1000.0), ans,
	)
	return mkProblem(cid, "gibbs_delta_g", kp, q, ans, ex, physMeta{
		unit:           "kJ",
		dimension:      "M L^2 T^-2",
		signConvention: "Delta G < 0 espontâneo a T e P constantes",
		coordinates:    "(T, P, N)",
		modelValidity:  "transformação a T e P constantes",
		limitingCase:   "T -> 0 dá Delta G -> Delta H",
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
		"Uma reação química a pressão constante tem $\\Delta H = %d$ kJ e $\\Delta S = %d$ J/K (supostos independentes da temperatura). Encontre a temperatura de cruzamento de equilíbrio $T_{\\text{eq}}$ em K onde $\\Delta G = 0$. Arredonde para 2 casas decimais.",
		dhKJ, dS,
	)
	ex := fmt.Sprintf(
		"Fazendo $\\Delta G = \\Delta H - T_{\\text{eq}}\\Delta S = 0$ obtém-se $T_{\\text{eq}} = \\frac{%d \\times 10^3}{%d} = %s$ K.",
		dhKJ, dS, ans,
	)
	return mkProblem(cid, "gibbs_crossover_temp", kp, q, ans, ex, physMeta{
		unit:           "K",
		dimension:      "Theta",
		signConvention: "temperatura de cruzamento em Kelvin positiva quando Delta H e Delta S têm o mesmo sinal",
		coordinates:    "(Delta H, Delta S)",
		modelValidity:  "variações de entalpia e entropia constantes ao longo da temperatura",
		limitingCase:   "T > T_eq dá Delta G < 0 quando Delta H > 0 e Delta S > 0",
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
		"Uma amostra de %d mol de um gás ideal a temperatura constante %d K muda a pressão de %d kPa para %d kPa. Usando $\\Delta G = nRT\\ln(P_2/P_1)$ com $R = 8.314$ J/(mol·K), encontre $\\Delta G$ em J. Arredonde para 2 casas decimais.",
		n, tK, p1, p2,
	)
	ex := fmt.Sprintf(
		"Integrando $dG = V\\,dP = (nRT/P)\\,dP$ obtém-se $\\Delta G = %d(8.314)(%d)\\ln(%d/%d) = %s$ J.",
		n, tK, p2, p1, ans,
	)
	return mkProblem(cid, "gibbs_pressure_shift", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "Delta G > 0 na compressão isotérmica (P2 > P1)",
		coordinates:    "(T, P, n)",
		modelValidity:  "gás ideal isotérmico com dG = V dP",
		limitingCase:   "P2 -> P1 dá Delta G -> 0",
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
		"Um bloco de metal de volume %s L tem expansividade volumétrica isobárica $\\alpha = %d \\times 10^{-5}$ K⁻¹. Sua pressão é aumentada isotermicamente em %d MPa. Usando a relação de Maxwell $(\\partial S/\\partial P)_T = -\\alpha V$, estime $\\Delta S$ em J/K. Arredonde para 2 casas decimais.",
		fmtClean(vL), alpha5, dPMPa,
	)
	ex := fmt.Sprintf(
		"Com $V = %s \\times 10^{-3}$ m³, $\\Delta S \\approx -(%d \\times 10^{-5})(%s \\times 10^{-3})(%d \\times 10^6) = %s$ J/K.",
		fmtClean(vL), alpha5, fmtClean(vL), dPMPa, ans,
	)
	return mkProblem(cid, "maxwell_solid_ds", kp, q, ans, ex, physMeta{
		unit:           "J/K",
		dimension:      "M L^2 T^-2 Theta^-1",
		signConvention: "(dS/dP)_T = -(dV/dT)_P = -alpha V",
		coordinates:    "(T, P)",
		modelValidity:  "fase condensada fracamente compressível com alpha e V constantes",
		limitingCase:   "alpha = 0 (água a 4 °C) resulta em Delta S = 0",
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
		"Usando $(\\partial U/\\partial V)_T = T(\\partial P/\\partial T)_V - P = a n^2/V^2$ para um gás de van der Waals, encontre $\\Delta U$ em J quando %d mol ($a = %s$ Pa·m⁶/mol²) se expande isotermicamente de %d L para %d L. Arredonde para 2 casas decimais.",
		n, fmtFloat2(aVal), v1L, v2L,
	)
	ex := fmt.Sprintf(
		"Integrando $a n^2 / V^2$ de $V_1 = %d \\times 10^{-3}$ m³ a $V_2 = %d \\times 10^{-3}$ m³ obtém-se $\\Delta U = a n^2(1/V_1 - 1/V_2) = %s$ J.",
		v1L, v2L, ans,
	)
	return mkProblem(cid, "maxwell_vdw_du", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "Delta U > 0 durante a expansão isotérmica contra forças atrativas",
		coordinates:    "(T, V)",
		modelValidity:  "gás de van der Waals obedecendo (dU/dV)_T = a n^2 / V^2",
		limitingCase:   "a -> 0 recupera o gás ideal Delta U = 0",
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
		"Uma amostra sólida de volume %s L e expansividade térmica $\\alpha = %d \\times 10^{-5}$ K⁻¹ é comprimida reversível e isotermicamente a %d K por $\\Delta P = %d$ MPa. Usando $Q = T\\Delta S \\approx -T\\alpha V\\Delta P$, encontre o calor $Q$ absorvido pelo sólido em J. Arredonde para 2 casas decimais.",
		fmtClean(vL), alpha5, tK, dPMPa,
	)
	ex := fmt.Sprintf(
		"Calculando $Q = -(%d)(%d \\times 10^{-5})(%s \\times 10^{-3})(%d \\times 10^6) = %s$ J (negativo significa que o calor é rejeitado).",
		tK, alpha5, fmtClean(vL), dPMPa, ans,
	)
	return mkProblem(cid, "maxwell_isothermal_q", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "Q > 0 absorvido pelo sistema, Q < 0 rejeitado para o banho",
		coordinates:    "(T, P)",
		modelValidity:  "compressão isotérmica reversível de matéria condensada com alpha constante",
		limitingCase:   "dP -> 0 resulta em Q -> 0",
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
		"Um cristal de volume $%d \\times 10^{-4}$ m³ a %d K tem expansividade térmica $\\alpha = %d \\times 10^{-5}$ K⁻¹ e compressibilidade isotérmica $\\kappa_T = %d \\times 10^{-11}$ Pa⁻¹. Calcule $C_P - C_V = T V \\alpha^2 / \\kappa_T$ em J/K. Arredonde para 2 casas decimais.",
		v4, tK, alpha5, kap11,
	)
	ex := fmt.Sprintf(
		"Substituindo obtém-se $C_P - C_V = \\frac{(%d)(%d \\times 10^{-4})(%d \\times 10^{-5})^2}{%d \\times 10^{-11}} = %s$ J/K.",
		tK, v4, alpha5, kap11, ans,
	)
	return mkProblem(cid, "ident_cp_minus_cv", kp, q, ans, ex, physMeta{
		unit:           "J/K",
		dimension:      "M L^2 T^-2 Theta^-1",
		signConvention: "C_P - C_V >= 0 pois kappa_T > 0",
		coordinates:    "(T, V, alpha, kappa_T)",
		modelValidity:  "identidade termodinâmica exata para qualquer fase isotrópica homogênea",
		limitingCase:   "alpha -> 0 dá C_P = C_V",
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
		"Um líquido tem compressibilidade isotérmica $\\kappa_T = %s \\times 10^{-11}$ Pa⁻¹, $C_V = %d$ J/K e $C_P = %d$ J/K. Usando $\\kappa_T / \\kappa_S = C_P / C_V$, encontre sua compressibilidade adiabática $\\kappa_S$ em unidades de $10^{-11}$ Pa⁻¹. Arredonde para 2 casas decimais.",
		fmtClean(kapT), cV, cP,
	)
	ex := fmt.Sprintf(
		"De $\\kappa_S = \\kappa_T \\frac{C_V}{C_P} = (%s)\\frac{%d}{%d} = %s$ (em unidades de $10^{-11}$ Pa⁻¹).",
		fmtClean(kapT), cV, cP, ans,
	)
	return mkProblem(cid, "ident_kappa_s", kp, q, ans, ex, physMeta{
		unit:           "1e-11 Pa^-1",
		dimension:      "M^-1 L T^2",
		signConvention: "0 < kappa_S <= kappa_T porque C_P >= C_V",
		coordinates:    "(kappa_T, C_V, C_P)",
		modelValidity:  "identidade jacobiana exata para qualquer fluido ou sólido em equilíbrio",
		limitingCase:   "C_P -> C_V dá kappa_S -> kappa_T",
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
		"Um sólido confinado com $\\alpha = %d \\times 10^{-5}$ K⁻¹ e $\\kappa_T = %d \\times 10^{-11}$ Pa⁻¹ é aquecido a volume estritamente constante por $\\Delta T = %d$ K. Usando $(\\partial P/\\partial T)_V = \\alpha / \\kappa_T$, estime o aumento de pressão $\\Delta P$ em MPa. Arredonde para 2 casas decimais.",
		alpha5, kap11, dT,
	)
	ex := fmt.Sprintf(
		"Calculando $\\Delta P = \\frac{\\alpha}{\\kappa_T}\\Delta T = \\frac{%d \\times 10^{-5}}{%d \\times 10^{-11}}(%d) = %s$ MPa.",
		alpha5, kap11, dT, ans,
	)
	return mkProblem(cid, "ident_thermal_stress", kp, q, ans, ex, physMeta{
		unit:           "MPa",
		dimension:      "M L^-1 T^-2",
		signConvention: "aumento de pressão térmica positivo para alpha > 0 e Delta T > 0",
		coordinates:    "(alpha, kappa_T, Delta T)",
		modelValidity:  "pequeno aquecimento a volume constante de uma fase condensada",
		limitingCase:   "Delta T -> 0 dá Delta P -> 0",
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
		"Um gás ideal a %d K muda de pressão isotermicamente de %d kPa para %d kPa. Usando $\\Delta \\mu = RT\\ln(P_2/P_1)$ com $R = 8.314$ J/(mol·K), calcule a variação do potencial químico molar $\\Delta \\mu$ em J/mol. Arredonde para 2 casas decimais.",
		tK, p1, p2,
	)
	ex := fmt.Sprintf(
		"Substituindo, obtém-se $\\Delta \\mu = (8.314)(%d)\\ln(%d/%d) = %s$ J/mol.",
		tK, p2, p1, ans,
	)
	return mkProblem(cid, "chempot_ideal_shift", kp, q, ans, ex, physMeta{
		unit:           "J/mol",
		dimension:      "M L^2 T^-2 N^-1",
		signConvention: "Delta mu > 0 quando a pressão aumenta a T fixa",
		coordinates:    "(T, P)",
		modelValidity:  "gás ideal a temperatura constante",
		limitingCase:   "P2 = P1 dá Delta mu = 0",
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
		"Duas grandes câmaras a %d K têm potenciais químicos molares $\\mu_1 = %d$ J/mol e $\\mu_2 = %d$ J/mol. Se %s mol difunde espontaneamente da câmara 1 para a câmara 2, encontre a entropia total produzida $\\Delta S = (\\mu_1 - \\mu_2)\\Delta n / T$ em J/K. Arredonde para 2 casas decimais.",
		tK, mu1, mu2, fmtClean(dn),
	)
	ex := fmt.Sprintf(
		"Calculando $\\Delta S = \\frac{(%d - (%d))(%s)}{%d} = %s$ J/K (positivo, confirmando o fluxo do potencial químico maior para o menor).",
		mu1, mu2, fmtClean(dn), tK, ans,
	)
	return mkProblem(cid, "chempot_diffusive_ds", kp, q, ans, ex, physMeta{
		unit:           "J/K",
		dimension:      "M L^2 T^-2 Theta^-1",
		signConvention: "Delta S > 0 quando as partículas se movem de mu_1 maior para mu_2 menor",
		coordinates:    "(mu_1, mu_2, T, Delta n)",
		modelValidity:  "pequena transferência de partículas entre reservatórios a T constante",
		limitingCase:   "mu_1 = mu_2 dá equilíbrio difusivo com Delta S = 0",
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
		"Um gás ideal isotérmico de massa molar %d g/mol está em gravidade uniforme ($g = 9.8$ m/s²) a %d K com pressão na base %d kPa em $z = 0$. Usando $P(z) = P_0 e^{-Mgz/(RT)}$ e $R = 8.314$ J/(mol·K), encontre a pressão de equilíbrio em kPa na altitude %s km. Arredonde para 2 casas decimais.",
		mG, tK, p0, fmtClean(zKm),
	)
	ex := fmt.Sprintf(
		"O expoente é $-\\frac{(%d \\times 10^{-3})(9.8)(%s \\times 10^3)}{8.314 \\times %d}$, resultando em $P(z) = %s$ kPa.",
		mG, fmtClean(zKm), tK, ans,
	)
	return mkProblem(cid, "chempot_barometric", kp, q, ans, ex, physMeta{
		unit:           "kPa",
		dimension:      "M L^-1 T^-2",
		signConvention: "potencial total mu_int(z) + M g z = const",
		coordinates:    "(z, P, T)",
		modelValidity:  "gás ideal isotérmico em campo gravitacional uniforme",
		limitingCase:   "z -> 0 dá P -> P0; z -> infinito dá P -> 0",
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
		"Um fluido extensivo homogêneo de %d mol tem $T = %d$ K, $S = %d$ J/K, $P = %d$ kPa, $V = %d$ L e potencial químico molar $\\mu = %d$ J/mol. Usando a relação de Euler $U = TS - PV + \\mu n$, calcule sua energia interna $U$ em J.",
		n, tK, sJK, pKPa, vL, mu,
	)
	ex := fmt.Sprintf(
		"Com $1\\text{ kPa}\\cdot\\text{L} = 1\\text{ J}$, $U = (%d)(%d) - (%d)(%d) + (%d)(%d) = %s$ J.",
		tK, sJK, pKPa, vL, mu, n, ans,
	)
	return mkProblem(cid, "gibbs_duhem_euler", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "extensividade de Euler U = TS - PV + mu n",
		coordinates:    "(S, V, n)",
		modelValidity:  "sistema termodinâmico extensivo homogêneo de primeira ordem",
		limitingCase:   "escalar (S, V, n) por lambda escala U por lambda",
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
		"Uma substância pura tem entropia molar $s = %d$ J/(mol·K) e volume molar $v = %s$ L/mol. Usando a equação de Gibbs-Duhem $\\Delta \\mu \\approx -s\\Delta T + v\\Delta P$ (onde 1 L·kPa = 1 J), encontre $\\Delta \\mu$ em J/mol para $\\Delta T = %d$ K e $\\Delta P = %d$ kPa. Arredonde para 2 casas decimais.",
		sM, fmtClean(vL), dT, dPKPa,
	)
	ex := fmt.Sprintf(
		"Substituindo, obtém-se $\\Delta \\mu = -(%d)(%d) + (%s)(%d) = %s$ J/mol.",
		sM, dT, fmtClean(vL), dPKPa, ans,
	)
	return mkProblem(cid, "gibbs_duhem_pure", kp, q, ans, ex, physMeta{
		unit:           "J/mol",
		dimension:      "M L^2 T^-2 N^-1",
		signConvention: "d mu = -s dT + v dP",
		coordinates:    "(T, P)",
		modelValidity:  "pequena variação dentro de uma única fase de uma substância pura",
		limitingCase:   "dP = 0 dá d mu / dT = -s < 0",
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
		"Em uma solução binária a $T$ e $P$ constantes, o componente 1 tem fração molar $x_1 = %s$ (e $x_2 = %s$). Se uma mudança de composição desloca $\\mu_1$ em $\\Delta \\mu_1 = %d$ J/mol, use a relação de Gibbs-Duhem $x_1\\Delta\\mu_1 + x_2\\Delta\\mu_2 = 0$ para encontrar $\\Delta \\mu_2$ em J/mol. Arredonde para 2 casas decimais.",
		fmtFloat2(x1), fmtFloat2(x2), dMu1,
	)
	ex := fmt.Sprintf(
		"Resolvendo, obtém-se $\\Delta \\mu_2 = -\\frac{%s}{%s}(%d) = %s$ J/mol.",
		fmtFloat2(x1), fmtFloat2(x2), dMu1, ans,
	)
	return mkProblem(cid, "gibbs_duhem_binary", kp, q, ans, ex, physMeta{
		unit:           "J/mol",
		dimension:      "M L^2 T^-2 N^-1",
		signConvention: "x_1 d mu_1 + x_2 d mu_2 = 0, então os deslocamentos têm sinais opostos",
		coordinates:    "(x_1, mu_1, mu_2) a T, P fixos",
		modelValidity:  "mistura binária homogênea a temperatura e pressão constantes",
		limitingCase:   "x_1 -> 0 dá d mu_2 -> 0 (limite do solvente puro)",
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
		"Um sistema em equilíbrio termodinâmico contém %d espécies químicas sujeitas a %d restrição(ões) independente(s) de equilíbrio de reação química, coexistindo em %d fase(s) homogênea(s). Usando a regra das fases de Gibbs $F = (S - R) - \\Phi + 2$, quantos graus de liberdade intensivos independentes $F$ o sistema possui?",
		cSpecies, rxn, phi,
	)
	ex := fmt.Sprintf(
		"A contagem efetiva de componentes é $C = %d - %d = %d$, então $F = %d - %d + 2 = %s$.",
		cSpecies, rxn, cEff, cEff, phi, ans,
	)
	return mkProblem(cid, "phase_gibbs_rule", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "variância inteira não negativa F = C - Phi + 2 >= 0",
		coordinates:    "(S, R, Phi)",
		modelValidity:  "fases macroscópicas em equilíbrio térmico, mecânico e difusivo sem campos externos",
		limitingCase:   "ponto triplo puro (C = 1, Phi = 3) dá F = 0",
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
		"A pressão fixa, a fase $\\alpha$ tem energia de Gibbs molar $\\mu_\\alpha(T) = %d - %d T$ e a fase $\\beta$ tem $\\mu_\\beta(T) = %d - %d T$ (em J/mol com $T$ em K). Encontre a temperatura de coexistência de equilíbrio em K onde $\\mu_\\alpha = \\mu_\\beta$. Arredonde para 2 casas decimais.",
		hA, sA, hB, sB,
	)
	ex := fmt.Sprintf(
		"Igualando $\\mu_\\alpha(T) = \\mu_\\beta(T)$, obtém-se $T = \\frac{%d - (%d)}{%d - %d} = %s$ K.",
		hB, hA, sB, sA, ans,
	)
	return mkProblem(cid, "phase_mu_intersect", kp, q, ans, ex, physMeta{
		unit:           "K",
		dimension:      "Theta",
		signConvention: "o menor mu(T, P) é a fase estável; a coexistência ocorre na igualdade",
		coordinates:    "(T, mu)",
		modelValidity:  "entalpias e entropias molares constantes próximas à temperatura de transição",
		limitingCase:   "T < T_coex favorece a fase alfa de baixa entalpia; T > T_coex favorece a fase beta",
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
		"Dentro de uma cúpula de coexistência líquido-vapor, o líquido saturado tem volume específico $v_L = %s$ m³/kg e o vapor saturado tem $v_V = %s$ m³/kg. Se a mistura bifásica tem volume específico global $v = %s$ m³/kg, use a regra da alavanca para encontrar a fração mássica de vapor $f_V$. Arredonde para 2 casas decimais.",
		fmtClean(vL), fmtFloat2(vV), fmtFloat2(v),
	)
	ex := fmt.Sprintf(
		"Pela regra da alavanca, $f_V = \\frac{v - v_L}{v_V - v_L} = \\frac{%s - %s}{%s - %s} = %s$.",
		fmtFloat2(v), fmtClean(vL), fmtFloat2(vV), fmtClean(vL), ans,
	)
	return mkProblem(cid, "phase_lever_rule", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "0 <= f_V <= 1 com f_L + f_V = 1",
		coordinates:    "(v_L, v_V, v)",
		modelValidity:  "mistura bifásica em equilíbrio a T e P fixos",
		limitingCase:   "v -> v_L dá f_V -> 0; v -> v_V dá f_V -> 1",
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
		"Uma substância funde a %d K com calor latente específico %d kJ/kg e salto de volume específico $\\Delta v = %d \\times 10^{-5}$ m³/kg. Usando a equação de Clapeyron $dP/dT = L/(T\\Delta v)$, calcule a inclinação de coexistência em MPa/K. Arredonde para 2 casas decimais.",
		tK, lKJ, dv5,
	)
	ex := fmt.Sprintf(
		"Calculando $\\frac{dP}{dT} = \\frac{%d \\times 10^3}{(%d)(%d \\times 10^{-5})} = %s$ MPa/K.",
		lKJ, tK, dv5, ans,
	)
	return mkProblem(cid, "cc_clapeyron_slope", kp, q, ans, ex, physMeta{
		unit:           "MPa/K",
		dimension:      "M L^-1 T^-2 Theta^-1",
		signConvention: "dP/dT tem o mesmo sinal de Delta v, pois L > 0 e T > 0",
		coordinates:    "(P, T)",
		modelValidity:  "inclinação exata de coexistência de fase de primeira ordem",
		limitingCase:   "Delta s -> 0 quando T -> 0 força dP/dT -> 0",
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
		"Um líquido com entalpia molar de vaporização constante $L_m = %d$ kJ/mol tem pressão de vapor %d kPa a %d K. Usando a equação de Clausius-Clapeyron $\\ln(P_2/P_1) = -(L_m/R)(1/T_2 - 1/T_1)$ com $R = 8.314$ J/(mol·K), encontre sua pressão de vapor em kPa a %d K. Arredonde para 2 casas decimais.",
		lmKJ, p1, t1, t2,
	)
	ex := fmt.Sprintf(
		"Calculando $P_2 = %d \\exp\\left[-\\frac{%d \\times 10^3}{8.314}\\left(\\frac{1}{%d} - \\frac{1}{%d}\\right)\\right] = %s$ kPa.",
		p1, lmKJ, t2, t1, ans,
	)
	return mkProblem(cid, "cc_vapor_pressure", kp, q, ans, ex, physMeta{
		unit:           "kPa",
		dimension:      "M L^-1 T^-2",
		signConvention: "P2 > P1 quando T2 > T1, pois L_m > 0",
		coordinates:    "(P, T)",
		modelValidity:  "vapor ideal muito abaixo do ponto crítico com L_m constante e v_vap >> v_liq",
		limitingCase:   "T2 -> T1 recupera P2 -> P1",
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
		"Um cristal funde a %d K com calor latente %d kJ/kg e variação de volume específico $\\Delta v = %d \\times 10^{-5}$ m³/kg. Estime o deslocamento do ponto de fusão $\\Delta T_m \\approx (T_m \\Delta v / L)\\Delta P$ em K quando a pressão aumenta em %d MPa. Arredonde para 2 casas decimais.",
		tM, lKJ, dv5, dPMPa,
	)
	ex := fmt.Sprintf(
		"Substituindo, obtém-se $\\Delta T_m = \\frac{(%d)(%d \\times 10^{-5})(%d \\times 10^6)}{%d \\times 10^3} = %s$ K.",
		tM, dv5, dPMPa, lKJ, ans,
	)
	return mkProblem(cid, "cc_melt_shift", kp, q, ans, ex, physMeta{
		unit:           "K",
		dimension:      "Theta",
		signConvention: "Delta T_m < 0 para fusão anômala (Delta v < 0), > 0 para fusão normal",
		coordinates:    "(T_m, P)",
		modelValidity:  "aproximação linear de Clapeyron para variações moderadas de pressão no equilíbrio sólido-líquido",
		limitingCase:   "Delta P -> 0 resulta em Delta T_m -> 0",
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
		"Um fluido de van der Waals tem constantes $a = %s$ Pa·m⁶/mol² e $b = %s$ L/mol. Usando $R = 8.314$ J/(mol·K), calcule sua temperatura crítica $T_c = \\frac{8a}{27Rb}$ em K. Arredonde para 2 casas decimais.",
		fmtFloat2(aVal), fmtClean(bL),
	)
	ex := fmt.Sprintf(
		"Com $b = %s \\times 10^{-3}$ m³/mol, $T_c = \\frac{8(%s)}{27(8.314)(%s \\times 10^{-3})} = %s$ K.",
		fmtClean(bL), fmtFloat2(aVal), fmtClean(bL), ans,
	)
	return mkProblem(cid, "crit_vdw_tc", kp, q, ans, ex, physMeta{
		unit:           "K",
		dimension:      "Theta",
		signConvention: "temperatura crítica Kelvin positiva T_c > 0",
		coordinates:    "(a, b)",
		modelValidity:  "ponto de inflexão crítico de van der Waals (dP/dv)_T = (d^2 P/dv^2)_T = 0",
		limitingCase:   "a -> 0 leva T_c -> 0 (sem liquefação sem atração)",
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
		"De acordo com a lei dos estados correspondentes de van der Waals, $(P_r + 3/v_r^2)(3v_r - 1) = 8T_r$. Encontre a pressão reduzida $P_r$ na temperatura reduzida $T_r = %s$ e volume molar reduzido $v_r = %s$. Arredonde para 2 casas decimais.",
		fmtFloat2(tR), fmtFloat2(vR),
	)
	ex := fmt.Sprintf(
		"Resolvendo para $P_r$, obtém-se $P_r = \\frac{8(%s)}{3(%s) - 1} - \\frac{3}{(%s)^2} = %s$.",
		fmtFloat2(tR), fmtFloat2(vR), fmtFloat2(vR), ans,
	)
	return mkProblem(cid, "crit_reduced_pr", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "coordenadas reduzidas adimensionais P_r = P/P_c, T_r = T/T_c, v_r = v/v_c",
		coordinates:    "(P_r, v_r, T_r)",
		modelValidity:  "fluido supercrítico de van der Waals T_r > 1, v_r > 1/3",
		limitingCase:   "T_r = 1, v_r = 1 resulta em P_r = 1 exatamente",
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
		"Um gás real tem constantes de van der Waals $a = %s$ Pa·m⁶/mol² e $b = %s$ L/mol. Calcule sua pressão crítica $P_c = \\frac{a}{27b^2}$ em MPa. Arredonde para 2 casas decimais.",
		fmtFloat2(aVal), fmtClean(bL),
	)
	ex := fmt.Sprintf(
		"Com $b = %s \\times 10^{-3}$ m³/mol, $P_c = \\frac{%s}{27(%s \\times 10^{-3})^2} = %s$ MPa.",
		fmtClean(bL), fmtFloat2(aVal), fmtClean(bL), ans,
	)
	return mkProblem(cid, "crit_vdw_pc", kp, q, ans, ex, physMeta{
		unit:           "MPa",
		dimension:      "M L^-1 T^-2",
		signConvention: "pressão crítica positiva P_c > 0",
		coordinates:    "(a, b)",
		modelValidity:  "ponto crítico de van der Waals com v_c = 3b e Z_c = 3/8",
		limitingCase:   "volume excluído b menor eleva P_c como 1/b^2",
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
		"Uma reação em fase gasosa a %d K tem constante de equilíbrio $K = %s$. Usando $\\Delta_r G^0 = -RT\\ln K$ com $R = 8.314$ J/(mol·K), calcule $\\Delta_r G^0$ em kJ/mol. Arredonde para 2 casas decimais.",
		tK, fmtClean(kVal),
	)
	ex := fmt.Sprintf(
		"Calculando $\\Delta_r G^0 = -(8.314)(%d)\\ln(%s)/1000 = %s$ kJ/mol.",
		tK, fmtClean(kVal), ans,
	)
	return mkProblem(cid, "chemeq_dg0", kp, q, ans, ex, physMeta{
		unit:           "kJ/mol",
		dimension:      "M L^2 T^-2 N^-1",
		signConvention: "K > 1 corresponde a Delta_r G^0 < 0",
		coordinates:    "(T, K)",
		modelValidity:  "equilíbrio químico de gás ideal referenciado à pressão padrão P^0",
		limitingCase:   "K = 1 resulta em Delta_r G^0 = 0",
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
		"Para o equilíbrio de dissociação $\\text{A}_2(g) \\rightleftharpoons 2\\text{A}(g)$ referenciado a $P^0 = 1$ bar, a constante de equilíbrio é $K_p = %s$. Se a pressão parcial de equilíbrio de $\\text{A}_2$ é %s bar, encontre a pressão parcial de equilíbrio de A em bar. Arredonde para 2 casas decimais.",
		fmtClean(kpVal), fmtClean(pA2),
	)
	ex := fmt.Sprintf(
		"De $K_p = P_{\\text{A}}^2 / P_{\\text{A}_2}$, obtemos $P_{\\text{A}} = \\sqrt{%s \\times %s} = %s$ bar.",
		fmtClean(kpVal), fmtClean(pA2), ans,
	)
	return mkProblem(cid, "chemeq_mass_action", kp, q, ans, ex, physMeta{
		unit:           "bar",
		dimension:      "M L^-1 T^-2",
		signConvention: "pressões parciais de equilíbrio positivas referenciadas a P^0 = 1 bar",
		coordinates:    "(K_p, P_A2)",
		modelValidity:  "lei de ação das massas para gás ideal a temperatura fixa",
		limitingCase:   "K_p -> 0 resulta em dissociação nula P_A -> 0",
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
		"Uma reação com entalpia padrão constante $\\Delta_r H^0 = %d$ kJ/mol tem constante de equilíbrio $K_1 = %s$ a %d K. Usando a equação de van 't Hoff $\\ln(K_2/K_1) = -(\\Delta_r H^0/R)(1/T_2 - 1/T_1)$ com $R = 8.314$ J/(mol·K), encontre $K_2$ a %d K. Arredonde para 2 casas decimais.",
		dhKJ, fmtClean(k1), t1, t2,
	)
	ex := fmt.Sprintf(
		"Avaliando $K_2 = %s \\exp\\left[-\\frac{%d \\times 10^3}{8.314}\\left(\\frac{1}{%d} - \\frac{1}{%d}\\right)\\right] = %s$.",
		fmtClean(k1), dhKJ, t2, t1, ans,
	)
	return mkProblem(cid, "chemeq_vant_hoff", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "aumentar T aumenta K se Delta H^0 > 0, diminui K se Delta H^0 < 0",
		coordinates:    "(K_1, T_1, T_2, Delta H^0)",
		modelValidity:  "entalpia padrão de reação constante em [T_1, T_2]",
		limitingCase:   "Delta H^0 = 0 deixa K independente da temperatura",
	}, map[string]string{
		"dHkJ": strconv.Itoa(dhKJ),
		"K1":   fmtClean(k1),
		"T1":   strconv.Itoa(t1),
		"T2":   strconv.Itoa(t2),
	})
}
