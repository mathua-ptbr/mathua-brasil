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
		"Um termômetro de resistência lê %d ohms a 0 °C e %d ohms a 100 °C. Supondo uma escala empírica linear, qual temperatura em °C corresponde a uma leitura de %s ohms?",
		r0, r100, rStr,
	)
	ex := fmt.Sprintf(
		"Interpolando linearmente obtém-se $t = 100 \\times \\frac{%s - %d}{%d - %d} = %s$ °C.",
		rStr, r0, r100, r0, ans,
	)
	return mkProblem(cid, "zeroth_linear_interp", kp, q, ans, ex, physMeta{
		unit:           "°C",
		dimension:      "Theta",
		signConvention: "escala Celsius empírica ancorada em 0 e 100",
		coordinates:    "(X, t)",
		modelValidity:  "resposta termométrica linear monotônica em equilíbrio térmico",
		limitingCase:   "X -> X0 dá t -> 0 °C; X -> X100 dá t -> 100 °C",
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
		"Dois corpos atingem o equilíbrio térmico a %d °F. Qual é a temperatura absoluta comum deles em K? Use $T = \\frac{5}{9}(t_F - 32) + 273.15$ e arredonde para 2 casas decimais.",
		tF,
	)
	ex := fmt.Sprintf(
		"Convertendo para Celsius, obtém-se $t_C = \\frac{5}{9}(%d - 32) = %s$ °C. Somando 273,15, obtém-se $T = %s$ K.",
		tF, fmtFloat2(tC), ans,
	)
	return mkProblem(cid, "zeroth_f_to_k", kp, q, ans, ex, physMeta{
		unit:           "K",
		dimension:      "Theta",
		signConvention: "escala Kelvin absoluta T > 0",
		coordinates:    "(t_F, T)",
		modelValidity:  "conversão exata de escala para temperaturas de equilíbrio acima de 0 K",
		limitingCase:   "t_F = 32 °F dá T = 273,15 K",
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
		"Um termômetro de gás ideal a volume constante registra %d kPa no ponto triplo da água (273,16 K) e %d kPa quando equilibrado com um banho térmico. Encontre a temperatura do banho em K. Arredonde para 2 casas decimais.",
		pTr, p,
	)
	ex := fmt.Sprintf(
		"Usando $T = 273.16 \\times \\frac{P}{P_{\\text{tr}}} = 273.16 \\times \\frac{%d}{%d} = %s$ K.",
		p, pTr, ans,
	)
	return mkProblem(cid, "zeroth_gas_thermometer", kp, q, ans, ex, physMeta{
		unit:           "K",
		dimension:      "Theta",
		signConvention: "termometria absoluta de gás T > 0",
		coordinates:    "(P, T) com V fixo",
		modelValidity:  "limite de gás ideal de baixa densidade P_tr -> 0",
		limitingCase:   "P -> P_tr recupera T = 273,16 K",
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
		"Um tanque rígido de volume %d L contém %d mol de um gás ideal a %d K. Usando $R = 8.314$ J/(mol·K), encontre a pressão do gás em kPa. Arredonde para 2 casas decimais.",
		vL, n, tK,
	)
	ex := fmt.Sprintf(
		"Com $V = %d\\text{ L} = %s\\text{ m}^3$, $P = \\frac{nRT}{V} = \\frac{%d \\times 8.314 \\times %d}{%d} = %s$ kPa.",
		vL, fmtClean(float64(vL)/1000.0), n, tK, vL, ans,
	)
	return mkProblem(cid, "ideal_gas_pressure", kp, q, ans, ex, physMeta{
		unit:           "kPa",
		dimension:      "M L^-1 T^-2",
		signConvention: "pressão absoluta positiva P > 0",
		coordinates:    "(P, V, T, n)",
		modelValidity:  "gás clássico diluído com volume molecular e atrações desprezíveis",
		limitingCase:   "V -> infinito dá P -> 0",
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
		"Uma amostra fixa de gás ideal começa a %d kPa, %d L e %d K. Ela transita para um novo estado de equilíbrio a %d L e %d K. Qual é a pressão final em kPa? Arredonde para 2 casas decimais.",
		p1, v1, t1, v2, t2,
	)
	ex := fmt.Sprintf(
		"De $\\frac{P_1 V_1}{T_1} = \\frac{P_2 V_2}{T_2}$, $P_2 = %d \\times \\frac{%d}{%d} \\times \\frac{%d}{%d} = %s$ kPa.",
		p1, v1, v2, t2, t1, ans,
	)
	return mkProblem(cid, "ideal_gas_combined", kp, q, ans, ex, physMeta{
		unit:           "kPa",
		dimension:      "M L^-1 T^-2",
		signConvention: "pressão absoluta positiva e temperatura em Kelvin",
		coordinates:    "(P, V, T) com n fixo",
		modelValidity:  "amostra fechada de gás ideal transitando entre estados de equilíbrio",
		limitingCase:   "T2 = T1 recupera a lei de Boyle P1 V1 = P2 V2",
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
		"Um recipiente contém uma mistura de gás ideal não reativa de %d mol de hélio e %d mol de argônio a uma pressão total de %d kPa. Qual é a pressão parcial do hélio em kPa? Arredonde para 2 casas decimais.",
		n1, n2, pTot,
	)
	ex := fmt.Sprintf(
		"A fração molar do hélio é $x_1 = \\frac{%d}{%d + %d}$, então $P_1 = x_1 P_{\\text{tot}} = \\frac{%d}{%d} \\times %d = %s$ kPa.",
		n1, n1, n2, n1, n1+n2, pTot, ans,
	)
	return mkProblem(cid, "ideal_gas_dalton", kp, q, ans, ex, physMeta{
		unit:           "kPa",
		dimension:      "M L^-1 T^-2",
		signConvention: "pressões parciais positivas somando à pressão total",
		coordinates:    "(n_1, n_2, P_tot)",
		modelValidity:  "mistura de gás ideal não interagente em equilíbrio térmico",
		limitingCase:   "n2 -> 0 dá P1 -> P_tot",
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
		"Um mol de um gás de van der Waals com $a = %s$ Pa·m⁶/mol² e $b = %s$ L/mol ocupa volume molar $v = %s$ L/mol a %d K. Usando $R = 8.314$ J/(mol·K), encontre a pressão em MPa. Arredonde para 2 casas decimais.",
		fmtFloat2(aVal), fmtFloat2(bL), fmtClean(vL), tK,
	)
	ex := fmt.Sprintf(
		"Convertendo $v = %s \\times 10^{-3}\\text{ m}^3/\\text{mol}$ e $b = %s \\times 10^{-3}\\text{ m}^3/\\text{mol}$, $P = \\frac{RT}{v - b} - \\frac{a}{v^2} = %s$ MPa.",
		fmtClean(vL), fmtFloat2(bL), ans,
	)
	return mkProblem(cid, "vdw_pressure", kp, q, ans, ex, physMeta{
		unit:           "MPa",
		dimension:      "M L^-1 T^-2",
		signConvention: "pressão positiva do fluido P > 0 com v > b",
		coordinates:    "(P, v, T)",
		modelValidity:  "gás real de campo médio acima da cúpula bifásica",
		limitingCase:   "a -> 0 e b -> 0 recupera o gás ideal P = RT/v",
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
		"Calcule o fator de compressibilidade $Z = \\frac{Pv}{RT}$ de um gás de van der Waals com $a = %s$ Pa·m⁶/mol² e $b = %s$ L/mol a $v = %s$ L/mol e %d K. Use $R = 8.314$ J/(mol·K) e arredonde para 2 casas decimais.",
		fmtFloat2(aVal), fmtFloat2(bL), fmtClean(vL), tK,
	)
	ex := fmt.Sprintf(
		"Calcule $Z = \\frac{v}{v - b} - \\frac{a}{RTv}$ com $v = %s \\times 10^{-3}\\text{ m}^3/\\text{mol}$ e $b = %s \\times 10^{-3}\\text{ m}^3/\\text{mol}$, obtendo $Z = %s$.",
		fmtClean(vL), fmtFloat2(bL), ans,
	)
	return mkProblem(cid, "vdw_compressibility", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "Z = 1 ideal, Z < 1 domínio de atração, Z > 1 domínio de repulsão",
		coordinates:    "(v, T)",
		modelValidity:  "fluido de van der Waals monofásico com v > b",
		limitingCase:   "v -> infinito resulta em Z -> 1",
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
		"Um gás real tem constantes de van der Waals $a = %s$ Pa·m⁶/mol² e $b = %s$ L/mol. Usando $R = 8.314$ J/(mol·K), encontre sua temperatura de Boyle $T_B = \\frac{a}{Rb}$ em K. Arredonde para 2 casas decimais.",
		fmtFloat2(aVal), fmtClean(bL),
	)
	ex := fmt.Sprintf(
		"Com $b = %s \\times 10^{-3}\\text{ m}^3/\\text{mol}$, $T_B = \\frac{%s}{8.314 \\times %s \\times 10^{-3}} = %s$ K.",
		fmtClean(bL), fmtFloat2(aVal), fmtClean(bL), ans,
	)
	return mkProblem(cid, "vdw_boyle_temp", kp, q, ans, ex, physMeta{
		unit:           "K",
		dimension:      "Theta",
		signConvention: "temperatura Kelvin positiva em que o segundo coeficiente do virial B_2(T_B) = 0",
		coordinates:    "(a, b)",
		modelValidity:  "expansão do virial a baixa densidade do fluido de van der Waals",
		limitingCase:   "T > T_B resulta em B_2 > 0; T < T_B resulta em B_2 < 0",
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
		"Um gás passa por um processo isobárico quase-estático a pressão constante de %d kPa enquanto seu volume varia de %d L para %d L. Encontre o trabalho $W = P\\Delta V$ realizado pelo gás em J.",
		pKPa, v1, v2,
	)
	ex := fmt.Sprintf(
		"Como $1\\text{ kPa}\\cdot\\text{L} = 1\\text{ J}$, $W = %d \\times (%d - %d) = %s$ J.",
		pKPa, v2, v1, ans,
	)
	return mkProblem(cid, "work_isobaric", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "W = int P dV > 0 para expansão, W < 0 para compressão",
		coordinates:    "(P, V)",
		modelValidity:  "equilíbrio mecânico quase-estático a pressão constante",
		limitingCase:   "V2 -> V1 resulta em W -> 0",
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
		"Ao longo de uma reta em um diagrama indicador $P$-$V$, um gás se expande quase-estaticamente de (%d L, %d kPa) para (%d L, %d kPa). Calcule o trabalho realizado pelo gás em J.",
		v1, p1, v2, p2,
	)
	ex := fmt.Sprintf(
		"A área do trapézio dá $W = \\frac{1}{2}(%d + %d)(%d - %d) = %s$ J.",
		p1, p2, v2, v1, ans,
	)
	return mkProblem(cid, "work_linear_pv", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "W = int P dV > 0 para expansão",
		coordinates:    "(P, V)",
		modelValidity:  "caminho linear quase-estático entre estados de equilíbrio",
		limitingCase:   "P1 = P2 reduz ao trabalho isobárico P Delta V",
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
		"Um gás executa um ciclo retangular %s em um diagrama $P$-$V$ limitado pelas pressões %d kPa e %d kPa e pelos volumes %d L e %d L. Encontre o trabalho líquido $W_{\\text{cycle}}$ realizado pelo gás por ciclo em J.",
		dir, pLo, pHi, vLo, vHi,
	)
	ex := fmt.Sprintf(
		"A área delimitada é $(%d - %d)(%d - %d) = %d$ J. Como o ciclo percorre %s, $W_{\\text{cycle}} = %s$ J.",
		pHi, pLo, vHi, vLo, area, dir, ans,
	)
	return mkProblem(cid, "work_cycle_rect", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "W_cycle = oint P dV > 0 no sentido horário, < 0 no sentido anti-horário",
		coordinates:    "(P, V)",
		modelValidity:  "ciclo quase-estático fechado em um diagrama indicador",
		limitingCase:   "área delimitada nula resulta em W_cycle = 0",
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
		"Durante um processo termodinâmico, um sistema fechado tem transferência de calor $Q = %d$ J (positivo para dentro do sistema) e realiza trabalho $W = %d$ J (positivo pelo sistema). Usando $\\Delta U = Q - W$, encontre $\\Delta U$ em J.",
		qVal, wVal,
	)
	ex := fmt.Sprintf(
		"Substituindo na primeira lei, obtém-se $\\Delta U = Q - W = %d - (%d) = %s$ J.",
		qVal, wVal, ans,
	)
	return mkProblem(cid, "first_law_balance", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "Delta U = Q - W (Q entra, W sai do sistema)",
		coordinates:    "(U, Q, W)",
		modelValidity:  "sistema macroscópico fechado (reversível ou irreversível)",
		limitingCase:   "Q = 0 resulta em Delta U = -W; W = 0 resulta em Delta U = Q",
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
		"Ao longo do caminho A do estado 1 ao estado 2, um gás absorve %d J de calor e realiza %d J de trabalho. Ao longo do caminho B entre os mesmos dois estados, o gás realiza %d J de trabalho. Quanto calor $Q_B$ em J o gás absorve ao longo do caminho B?",
		qA, wA, wB,
	)
	ex := fmt.Sprintf(
		"A energia interna é independente do caminho, então $\\Delta U = %d - %d = %d$ J. Logo $Q_B = \\Delta U + W_B = %d + %d = %s$ J.",
		qA, wA, qA-wA, qA-wA, wB, ans,
	)
	return mkProblem(cid, "first_law_path_indep", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "Delta U = Q - W com U função de estado",
		coordinates:    "(Q_A, W_A, W_B)",
		modelValidity:  "quaisquer dois caminhos que compartilham estados de equilíbrio inicial e final idênticos",
		limitingCase:   "W_B = W_A implica Q_B = Q_A",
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
		"Um ciclo termodinâmico fechado de três etapas produz trabalho líquido $W_{\\text{net}} = %d$ J. As transferências de calor durante as duas primeiras etapas são $Q_1 = %d$ J e $Q_2 = %d$ J. Encontre a transferência de calor da terceira etapa $Q_3$ em J.",
		wNet, q1, q2,
	)
	ex := fmt.Sprintf(
		"Em um ciclo fechado $\\Delta U_{\\text{cycle}} = 0$, então $Q_1 + Q_2 + Q_3 = W_{\\text{net}}$. Portanto $Q_3 = %d - %d - (%d) = %s$ J.",
		wNet, q1, q2, ans,
	)
	return mkProblem(cid, "first_law_cycle", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "soma Q_i = W_net em um ciclo fechado",
		coordinates:    "(Q_1, Q_2, W_net)",
		modelValidity:  "qualquer ciclo fechado que retorna ao seu estado de equilíbrio inicial",
		limitingCase:   "W_net = 0 exige soma Q_i = 0",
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
		gasName = "diatômico rígido"
	}
	qP := float64(n) * (float64(mode) / 2.0) * gasR * float64(dT)
	ans := fmtFloat2(qP)
	q := fmt.Sprintf(
		"Uma amostra de %d mol de um gás ideal %s ($C_P = \\frac{%d}{2}R$) é aquecida a pressão constante por $\\Delta T = %d$ K. Usando $R = 8.314$ J/(mol·K), encontre o calor absorvido $Q_P$ em J. Arredonde para 2 casas decimais.",
		n, gasName, mode, dT,
	)
	ex := fmt.Sprintf(
		"A pressão constante, $Q_P = n C_P \\Delta T = %d \\times \\frac{%d}{2}(8.314) \\times %d = %s$ J.",
		n, mode, dT, ans,
	)
	return mkProblem(cid, "heat_cap_isobaric", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "Q_P > 0 para aquecimento (Delta T > 0)",
		coordinates:    "(n, C_P, Delta T)",
		modelValidity:  "gás ideal com capacidade térmica molar constante ao longo de Delta T",
		limitingCase:   "Delta T -> 0 dá Q_P -> 0",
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
		"Um gás ideal tem capacidade térmica molar a volume constante $C_V = %s$ J/(mol·K). Usando a relação de Mayer $C_P - C_V = R$ com $R = 8.314$ J/(mol·K), calcule seu índice adiabático $\\gamma = C_P / C_V$. Arredonde para 2 casas decimais.",
		cvStr,
	)
	ex := fmt.Sprintf(
		"Primeiro $C_P = C_V + R = %s + 8.314 = %s$ J/(mol·K). Então $\\gamma = \\frac{C_P}{C_V} = \\frac{%s}{%s} = %s$.",
		cvStr, fmtFloat2(cvVal+gasR), fmtFloat2(cvVal+gasR), cvStr, ans,
	)
	return mkProblem(cid, "heat_cap_mayer_gamma", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "gamma = C_P / C_V > 1 para todo gás ideal",
		coordinates:    "(C_V, C_P)",
		modelValidity:  "gás ideal obedecendo PV = nRT e U = U(T)",
		limitingCase:   "C_V -> infinito dá gamma -> 1",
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
		"Dentro de um calorímetro adiabático, o corpo 1 (capacidade térmica %d J/K a %d K) é colocado em contato térmico com o corpo 2 (capacidade térmica %d J/K a %d K). Encontre a temperatura de equilíbrio final em K. Arredonde para 2 casas decimais.",
		c1, t1, c2, t2,
	)
	ex := fmt.Sprintf(
		"A conservação de energia $C_1(T_f - T_1) + C_2(T_f - T_2) = 0$ dá $T_f = \\frac{%d(%d) + %d(%d)}{%d + %d} = %s$ K.",
		c1, t1, c2, t2, c1, c2, ans,
	)
	return mkProblem(cid, "heat_cap_calorimetry", kp, q, ans, ex, physMeta{
		unit:           "K",
		dimension:      "Theta",
		signConvention: "calorímetro isolado Q_ext = 0, W = 0",
		coordinates:    "(C_1, T_1, C_2, T_2)",
		modelValidity:  "capacidades térmicas constantes sem mudança de fase ou vazamento de calor",
		limitingCase:   "C_2 >> C_1 resulta em T_f -> T_2 (limite de banho térmico)",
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
		"Um gás ideal inicialmente a %d kPa e %d L sofre uma mudança isotérmica reversível para volume %d L. Encontre a pressão final em kPa. Arredonde para 2 casas decimais.",
		p1, v1, v2,
	)
	ex := fmt.Sprintf(
		"Ao longo de uma isoterma $P_1 V_1 = P_2 V_2$, então $P_2 = \\frac{%d \\times %d}{%d} = %s$ kPa.",
		p1, v1, v2, ans,
	)
	return mkProblem(cid, "isothermal_boyle", kp, q, ans, ex, physMeta{
		unit:           "kPa",
		dimension:      "M L^-1 T^-2",
		signConvention: "pressão absoluta e volume positivos",
		coordinates:    "(P, V) a T fixo",
		modelValidity:  "gás ideal a temperatura e número de mols constantes",
		limitingCase:   "V2 -> V1 dá P2 -> P1",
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
		"Uma amostra de %d mol de gás ideal se expande reversível e isotermicamente a %d K de %d L para %d L. Usando $R = 8.314$ J/(mol·K), encontre o trabalho realizado pelo gás em J. Arredonde para 2 casas decimais.",
		n, tK, v1, v2,
	)
	ex := fmt.Sprintf(
		"O trabalho isotérmico reversível é $W = nRT\\ln(V_2/V_1) = %d(8.314)(%d)\\ln(%d/%d) = %s$ J.",
		n, tK, v2, v1, ans,
	)
	return mkProblem(cid, "isothermal_work", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "W = Q = n R T ln(V2/V1) > 0 para expansão",
		coordinates:    "(n, T, V_1, V_2)",
		modelValidity:  "processo isotérmico reversível de um gás ideal (Delta U = 0)",
		limitingCase:   "V2 -> V1 resulta em W -> 0",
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
		"Um gás ideal a %d kPa ocupa %d L. Usando sua compressibilidade isotérmica $\\kappa_T = 1/P$, estime a variação linear de volume $\\Delta V \\approx -\\kappa_T V \\Delta P$ em L quando a pressão aumenta isotermicamente em %d kPa. Arredonde para 2 casas decimais.",
		pKPa, vL, dPKPa,
	)
	ex := fmt.Sprintf(
		"Com $\\kappa_T = 1/%d\\text{ kPa}^{-1}$, $\\Delta V \\approx -\\frac{%d}{%d}(%d) = %s$ L.",
		pKPa, vL, pKPa, dPKPa, ans,
	)
	return mkProblem(cid, "isothermal_compressibility", kp, q, ans, ex, physMeta{
		unit:           "L",
		dimension:      "L^3",
		signConvention: "kappa_T = -(1/V)(dV/dP)_T > 0, então dP > 0 implica dV < 0",
		coordinates:    "(P, V) a T fixo",
		modelValidity:  "pequena perturbação isotérmica dP << P de um gás ideal",
		limitingCase:   "dP -> 0 implica dV -> 0",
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
		"Um gás ideal com $\\gamma = %s$ inicialmente a %d K e %d L sofre um processo adiabático reversível até o volume de %d L. Encontre a temperatura final em K. Arredonde para 2 casas decimais.",
		gStr, t1, v1, v2,
	)
	ex := fmt.Sprintf(
		"Usando $T_2 = T_1 (V_1/V_2)^{\\gamma - 1} = %d(%d/%d)^{%s - 1} = %s$ K.",
		t1, v1, v2, gStr, ans,
	)
	return mkProblem(cid, "adiabatic_temp_scale", kp, q, ans, ex, physMeta{
		unit:           "K",
		dimension:      "Theta",
		signConvention: "adiabático reversível (Q = 0, Delta S = 0)",
		coordinates:    "(T, V)",
		modelValidity:  "gás ideal adiabático reversível com gama constante",
		limitingCase:   "gama -> 1 recupera o caso isotérmico T2 = T1",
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
		"Um gás ideal com $\\gamma = %s$ sofre uma transição adiabática reversível de (%d kPa, %d L) para (%d kPa, %d L). Calcule o trabalho realizado pelo gás em J. Arredonde para 2 casas decimais.",
		gStr, p1, v1, p2, v2,
	)
	ex := fmt.Sprintf(
		"Para uma adiabática reversível, $W = \\frac{P_1 V_1 - P_2 V_2}{\\gamma - 1} = \\frac{%d(%d) - %d(%d)}{%s - 1} = %s$ J.",
		p1, v1, p2, v2, gStr, ans,
	)
	return mkProblem(cid, "adiabatic_work", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "W = -Delta U > 0 durante o resfriamento por expansão adiabática",
		coordinates:    "(P, V)",
		modelValidity:  "gás ideal adiabático com índice adiabático gama constante",
		limitingCase:   "P1 V1 = P2 V2 implica Delta T = 0 e W = 0",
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
		"Um gás ideal com capacidade térmica molar $C_V = %d$ J/(mol·K) segue um processo politrópico $P V^n = \\text{const}$ com expoente $n = %s$. Usando $R = 8.314$ J/(mol·K), encontre sua capacidade térmica molar politrópica $C_n = C_V + \\frac{R}{1 - n}$ em J/(mol·K). Arredonde para 2 casas decimais.",
		cvInt, nStr,
	)
	ex := fmt.Sprintf(
		"Substituindo, obtém-se $C_n = %d + \\frac{8.314}{1 - %s} = %s$ J/(mol·K).",
		cvInt, nStr, ans,
	)
	return mkProblem(cid, "adiabatic_polytropic_cn", kp, q, ans, ex, physMeta{
		unit:           "J/(mol*K)",
		dimension:      "M L^2 T^-2 N^-1 Theta^-1",
		signConvention: "C_n pode ser negativo quando 1 < n < gama",
		coordinates:    "(C_V, n)",
		modelValidity:  "gás ideal sofrendo caminho politrópico reversível PV^n = const com n != 1",
		limitingCase:   "n = 0 dá C_P; n = gama dá C_n = 0",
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
		"Um sistema termodinâmico transita de (%d kPa, %d L) para (%d kPa, %d L) com uma variação de energia interna $\\Delta U = %d$ J. Calcule sua variação de entalpia $\\Delta H = \\Delta U + \\Delta(PV)$ em J.",
		p1, v1, p2, v2, dU,
	)
	ex := fmt.Sprintf(
		"Como $1\\text{ kPa}\\cdot\\text{L} = 1\\text{ J}$, $\\Delta(PV) = %d(%d) - %d(%d) = %d$ J. Assim, $\\Delta H = %d + (%d) = %s$ J.",
		p2, v2, p1, v1, p2*v2-p1*v1, dU, p2*v2-p1*v1, ans,
	)
	return mkProblem(cid, "enthalpy_delta_h", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "H = U + PV com pressão e volume positivos",
		coordinates:    "(U, P, V)",
		modelValidity:  "qualquer transição de estado de equilíbrio de um fluido hidrostático",
		limitingCase:   "volume e pressão constantes dão Delta H = Delta U",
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
		"Um gás real a %d K e %d MPa é estrangulado adiabaticamente através de um tampão poroso até %d MPa. Seu coeficiente de Joule-Thomson é $\\mu_{\\text{JT}} = %s$ K/MPa. Estime a temperatura final em K usando $\\Delta T \\approx \\mu_{\\text{JT}}\\Delta P$. Arredonde para 2 casas decimais.",
		t1, p1, p2, muStr,
	)
	ex := fmt.Sprintf(
		"Com $\\Delta P = %d - %d = %d$ MPa, $\\Delta T = (%s)(%d) = %s$ K, então $T_2 = %d + (%s) = %s$ K.",
		p2, p1, p2-p1, muStr, p2-p1, fmtFloat2(mu*float64(p2-p1)), t1, fmtFloat2(mu*float64(p2-p1)), ans,
	)
	return mkProblem(cid, "enthalpy_jt_temp", kp, q, ans, ex, physMeta{
		unit:           "K",
		dimension:      "Theta",
		signConvention: "Delta P = P2 - P1 < 0 para estrangulamento; mu_JT > 0 resfria",
		coordinates:    "(T, P) a H constante",
		modelValidity:  "estrangulamento adiabático em regime estacionário com queda de pressão moderada",
		limitingCase:   "gás ideal tem mu_JT = 0, então T2 = T1",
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
		"Um gás de van der Waals tem parâmetros $a = %s$ Pa·m⁶/mol² e $b = %s$ L/mol. Usando $R = 8.314$ J/(mol·K), calcule sua temperatura máxima de inversão de Joule-Thomson $T_{\\text{inv}} = \\frac{2a}{Rb}$ em K. Arredonde para 2 casas decimais.",
		fmtFloat2(aVal), fmtClean(bL),
	)
	ex := fmt.Sprintf(
		"Convertendo $b = %s \\times 10^{-3}\\text{ m}^3/\\text{mol}$, obtém-se $T_{\\text{inv}} = \\frac{2(%s)}{8.314 \\times %s \\times 10^{-3}} = %s$ K.",
		fmtClean(bL), fmtFloat2(aVal), fmtClean(bL), ans,
	)
	return mkProblem(cid, "enthalpy_jt_inversion", kp, q, ans, ex, physMeta{
		unit:           "K",
		dimension:      "Theta",
		signConvention: "T < T_inv resfria ao ser estrangulado, T > T_inv aquece",
		coordinates:    "(a, b)",
		modelValidity:  "limite de inversão de van der Waals a baixa pressão",
		limitingCase:   "T_inv = 2 T_B = (27/4) T_c para gás de van der Waals",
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
		"Uma parede sólida plana de espessura %d cm, área %s m² e condutividade térmica %d W/(m·K) tem faces mantidas a %d K e %d K. Calcule a corrente de calor condutiva em regime estacionário $\\dot{Q}$ em W. Arredonde para 2 casas decimais.",
		lCm, fmtClean(aVal), kVal, t1, t2,
	)
	ex := fmt.Sprintf(
		"Com $L = %s$ m, a lei de Fourier dá $\\dot{Q} = \\frac{kA(T_1 - T_2)}{L} = \\frac{%d(%s)(%d - %d)}{%s} = %s$ W.",
		fmtClean(float64(lCm)/100.0), kVal, fmtClean(aVal), t1, t2, fmtClean(float64(lCm)/100.0), ans,
	)
	return mkProblem(cid, "heat_transfer_fourier", kp, q, ans, ex, physMeta{
		unit:           "W",
		dimension:      "M L^2 T^-3",
		signConvention: "corrente de calor positiva do T1 mais alto para o T2 mais baixo",
		coordinates:    "(x, T)",
		modelValidity:  "condução unidimensional em regime estacionário com k constante e sem fontes internas",
		limitingCase:   "T1 -> T2 dá Qdot -> 0",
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
		"Uma parede de área %s m², espessura %d cm e condutividade %d W/(m·K) tem sua face interna a %d K, enquanto sua face externa perde calor por convecção ($h = %d$ W/(m²·K)) para o ar a %d K. Calcule a taxa de perda de calor em regime estacionário em W. Arredonde para 2 casas decimais.",
		fmtClean(aVal), lCm, kVal, t1, hVal, tInf,
	)
	ex := fmt.Sprintf(
		"A resistência em série por unidade de área é $\\frac{L}{k} + \\frac{1}{h} = \\frac{%s}{%d} + \\frac{1}{%d}$. Dividindo $A(T_1 - T_\\infty)$ por isso, obtém-se $\\dot{Q} = %s$ W.",
		fmtClean(lM), kVal, hVal, ans,
	)
	return mkProblem(cid, "heat_transfer_convection", kp, q, ans, ex, physMeta{
		unit:           "W",
		dimension:      "M L^2 T^-3",
		signConvention: "corrente de calor positiva da parede a T1 para o fluido ambiente a T_inf",
		coordinates:    "(R_cond, R_conv)",
		modelValidity:  "condução e convecção newtoniana em série unidimensional em regime estacionário",
		limitingCase:   "h -> infinito elimina a resistência superficial e recupera a condução pura",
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
		"Uma placa sólida de espessura %d cm tem condutividade térmica %d W/(m·K), densidade %d kg/m³ e calor específico %d J/(kg·K). Calcule o tempo característico de difusão térmica $\\tau = L^2 / \\alpha$ em s, onde $\\alpha = k / (\\rho c_p)$. Arredonde para 2 casas decimais.",
		lCm, kVal, rho, cp,
	)
	ex := fmt.Sprintf(
		"A difusividade é $\\alpha = \\frac{%d}{%d \\times %d}$ m²/s, então $\\tau = \\frac{(%s)^2}{\\alpha} = %s$ s.",
		kVal, rho, cp, fmtClean(lM), ans,
	)
	return mkProblem(cid, "heat_transfer_diffusion_tau", kp, q, ans, ex, physMeta{
		unit:           "s",
		dimension:      "T",
		signConvention: "escala de tempo de equilíbrio positiva tau = L^2 / alpha",
		coordinates:    "(L, alpha)",
		modelValidity:  "sólido difusivo homogêneo obedecendo à equação do calor linear",
		limitingCase:   "L -> 0 dá tau -> 0 quadraticamente",
	}, map[string]string{
		"Lcm": strconv.Itoa(lCm),
		"k":   strconv.Itoa(kVal),
		"rho": strconv.Itoa(rho),
		"cp":  strconv.Itoa(cp),
	})
}
