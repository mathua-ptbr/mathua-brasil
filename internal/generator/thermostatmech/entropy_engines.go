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
		"Uma máquina térmica cíclica absorve %d J de um reservatório quente e rejeita %d J para um reservatório frio a cada ciclo. Calcule seu rendimento térmico $\\eta = W / Q_H$. Arredonde para 2 casas decimais.",
		qH, qC,
	)
	ex := fmt.Sprintf(
		"O trabalho líquido é $W = Q_H - Q_C = %d - %d = %d$ J, então $\\eta = \\frac{%d}{%d} = %s$.",
		qH, qC, qH-qC, qH-qC, qH, ans,
	)
	return mkProblem(cid, "second_law_eta", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "Q_H > Q_C > 0, W = Q_H - Q_C > 0, 0 < eta < 1",
		coordinates:    "(Q_H, Q_C)",
		modelValidity:  "máquina térmica cíclica obedecendo à primeira e à segunda leis",
		limitingCase:   "Kelvin-Planck proíbe Q_C = 0, então eta < 1 estritamente",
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
		"Uma máquina térmica tem rendimento térmico de %d%% e fornece %d J de trabalho mecânico líquido por ciclo. Quanto calor rejeitado $Q_C$ em J ela descarta para o reservatório frio por ciclo? Arredonde para 2 casas decimais.",
		etaPct, wJ,
	)
	ex := fmt.Sprintf(
		"Como $Q_H = W / \\eta = %d / %s$, o calor rejeitado é $Q_C = Q_H - W = W(1 - \\eta)/\\eta = %s$ J.",
		wJ, fmtFloat2(eta), ans,
	)
	return mkProblem(cid, "second_law_rejected", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "magnitude positiva do calor rejeitado Q_C = Q_H - W",
		coordinates:    "(W, eta)",
		modelValidity:  "máquina cíclica limitada pelo limite de Kelvin-Planck eta < 1",
		limitingCase:   "quando eta -> 0, Q_C diverge para W fixo",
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
		"O calor $Q = %d$ J flui espontaneamente de um reservatório a %d K para um reservatório mais frio a %d K. Calcule a variação total de entropia $\\Delta S_{\\text{tot}}$ dos dois reservatórios em J/K. Arredonde para 2 casas decimais.",
		qJ, tH, tC,
	)
	ex := fmt.Sprintf(
		"Usando $\\Delta S_{\\text{tot}} = Q\\left(\\frac{1}{T_C} - \\frac{1}{T_H}\\right) = %d\\left(\\frac{1}{%d} - \\frac{1}{%d}\\right) = %s$ J/K.",
		qJ, tC, tH, ans,
	)
	return mkProblem(cid, "second_law_spont_ds", kp, q, ans, ex, physMeta{
		unit:           "J/K",
		dimension:      "M L^2 T^-2 Theta^-1",
		signConvention: "Delta S_tot > 0 para fluxo espontâneo de T_H para T_C < T_H",
		coordinates:    "(Q, T_H, T_C)",
		modelValidity:  "dois reservatórios térmicos a temperatura constante trocando calor diretamente",
		limitingCase:   "T_C -> T_H dá Delta S_tot -> 0 (limite reversível)",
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
		"Uma máquina de Carnot reversível opera entre um reservatório quente a %d K e um reservatório frio a %d K. Calcule seu rendimento de Carnot $\\eta_C = 1 - T_C/T_H$. Arredonde para 2 casas decimais.",
		tH, tC,
	)
	ex := fmt.Sprintf(
		"Substituindo as temperaturas em Kelvin, obtém-se $\\eta_C = 1 - \\frac{%d}{%d} = %s$.",
		tC, tH, ans,
	)
	return mkProblem(cid, "carnot_efficiency", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "0 < eta_C < 1 com 0 < T_C < T_H",
		coordinates:    "(T_H, T_C)",
		modelValidity:  "ciclo de Carnot reversível entre dois banhos térmicos",
		limitingCase:   "T_C -> T_H dá eta_C -> 0; T_C -> 0 dá eta_C -> 1",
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
		"Uma máquina de Carnot reversível absorve %d J de calor por ciclo a %d K e rejeita calor para um sumidouro a %d K. Qual é o trabalho máximo produzido em J por ciclo? Arredonde para 2 casas decimais.",
		qH, tH, tC,
	)
	ex := fmt.Sprintf(
		"O trabalho máximo é $W_{\\max} = Q_H\\left(1 - \\frac{T_C}{T_H}\\right) = %d\\left(1 - \\frac{%d}{%d}\\right) = %s$ J.",
		qH, tC, tH, ans,
	)
	return mkProblem(cid, "carnot_work", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "W_max > 0 realizado pela máquina com Q_H > 0 absorvido",
		coordinates:    "(Q_H, T_H, T_C)",
		modelValidity:  "ciclo completamente reversível entre dois reservatórios",
		limitingCase:   "T_C -> T_H resulta em W_max -> 0",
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
		"Duas máquinas de Carnot reversíveis operam em série entre %d K e %d K por meio de um reservatório intermediário à temperatura $T_M$. Encontre $T_M$ em K para que ambas as máquinas tenham o mesmo rendimento. Arredonde para 2 casas decimais.",
		tH, tC,
	)
	ex := fmt.Sprintf(
		"Rendimentos iguais exigem $1 - T_M/T_H = 1 - T_C/T_M$, então $T_M = \\sqrt{T_H T_C} = \\sqrt{%d \\times %d} = %s$ K.",
		tH, tC, ans,
	)
	return mkProblem(cid, "carnot_cascade_tm", kp, q, ans, ex, physMeta{
		unit:           "K",
		dimension:      "Theta",
		signConvention: "T_C < T_M < T_H na escala absoluta Kelvin",
		coordinates:    "(T_H, T_M, T_C)",
		modelValidity:  "duas máquinas de Carnot reversíveis acopladas em série sem perda de calor",
		limitingCase:   "T_C -> T_H dá T_M -> T_H",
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
		"Um refrigerador extrai %d J de seu interior frio e rejeita %d J para a cozinha quente a cada ciclo. Calcule seu coeficiente de desempenho $\\text{COP}_R = Q_C / W$. Arredonde para 2 casas decimais.",
		qC, qH,
	)
	ex := fmt.Sprintf(
		"O trabalho fornecido é $W = Q_H - Q_C = %d - %d = %d$ J, resultando em $\\text{COP}_R = \\frac{%d}{%d} = %s$.",
		qH, qC, wIn, qC, wIn, ans,
	)
	return mkProblem(cid, "refrig_cop_r", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "Q_H = Q_C + W_in com todas as magnitudes positivas",
		coordinates:    "(Q_C, Q_H)",
		modelValidity:  "refrigerador cíclico de compressão de vapor ou a gás",
		limitingCase:   "W_in -> 0 faz COP_R divergir (limite de elevação de temperatura zero)",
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
		"Uma bomba de calor de Carnot reversível move calor do exterior a %d K para dentro de uma casa a %d K usando %d J de trabalho elétrico. Quanto calor $Q_H$ em J ela entrega dentro da casa? Arredonde para 2 casas decimais.",
		tC, tH, wIn,
	)
	ex := fmt.Sprintf(
		"A bomba de calor de Carnot tem $\\text{COP}_{\\text{HP}} = \\frac{T_H}{T_H - T_C} = \\frac{%d}{%d - %d}$, então $Q_H = W \\cdot \\text{COP}_{\\text{HP}} = %s$ J.",
		tH, tH, tC, ans,
	)
	return mkProblem(cid, "heat_pump_qh", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "Q_H = W_in * COP_HP > W_in",
		coordinates:    "(T_C, T_H, W_in)",
		modelValidity:  "bomba de calor de Carnot reversível entre dois reservatórios de temperatura constante",
		limitingCase:   "T_C -> 0 K dá COP_HP -> 1 e Q_H -> W_in",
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
		"Um freezer deve remover calor a uma taxa constante de %d W de um interior a %d K enquanto rejeita calor para uma sala a %d K. Encontre a potência mecânica mínima de entrada em W permitida pela segunda lei. Arredonde para 2 casas decimais.",
		qDotC, tC, tH,
	)
	ex := fmt.Sprintf(
		"Usando $\\text{COP}_{R,\\max} = \\frac{T_C}{T_H - T_C}$, a potência mínima é $\\dot{W}_{\\min} = \\dot{Q}_C\\frac{T_H - T_C}{T_C} = %d\\frac{%d - %d}{%d} = %s$ W.",
		qDotC, tH, tC, tC, ans,
	)
	return mkProblem(cid, "refrig_min_power", kp, q, ans, ex, physMeta{
		unit:           "W",
		dimension:      "M L^2 T^-3",
		signConvention: "potência de entrada positiva no ciclo invertido",
		coordinates:    "(Qdot_C, T_C, T_H)",
		modelValidity:  "limite superior de Carnot para o desempenho do refrigerador",
		limitingCase:   "T_H -> T_C leva a potência mínima a zero",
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
		"Durante um ciclo, um sistema troca calores com sinal $Q_1 = %d$ J a %d K, $Q_2 = %d$ J a %d K e $Q_3 = %d$ J a %d K. Calcule a soma de Clausius $\\sum_i Q_i / T_i$ em J/K. Arredonde para 2 casas decimais.",
		q1, t1, q2, t2, q3, t3,
	)
	ex := fmt.Sprintf(
		"Calculando $\\frac{%d}{%d} + \\frac{%d}{%d} + \\frac{%d}{%d} = %s$ J/K (negativo, confirmando um ciclo irreversível).",
		q1, t1, q2, t2, q3, t3, ans,
	)
	return mkProblem(cid, "clausius_sum", kp, q, ans, ex, physMeta{
		unit:           "J/K",
		dimension:      "M L^2 T^-2 Theta^-1",
		signConvention: "Q_i > 0 entrando no sistema, Q_i < 0 saindo do sistema; soma <= 0",
		coordinates:    "(Q_i, T_i)",
		modelValidity:  "ciclo fechado interagindo com reservatórios discretos de T constante",
		limitingCase:   "ciclo reversível resulta em soma de Clausius = 0",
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
		"Uma amostra de massa %s kg funde reversivelmente a temperatura constante %d K com calor latente específico de fusão %d kJ/kg. Encontre sua variação de entropia $\\Delta S$ em J/K. Arredonde para 2 casas decimais.",
		fmtClean(mKg), tK, lKJ,
	)
	ex := fmt.Sprintf(
		"Ao longo de uma transição de fase isotérmica reversível, $\\Delta S = \\frac{mL}{T} = \\frac{%s \\times %d \\times 10^3}{%d} = %s$ J/K.",
		fmtClean(mKg), lKJ, tK, ans,
	)
	return mkProblem(cid, "clausius_phase_ds", kp, q, ans, ex, physMeta{
		unit:           "J/K",
		dimension:      "M L^2 T^-2 Theta^-1",
		signConvention: "Delta S > 0 para fusão/vaporização (calor absorvido)",
		coordinates:    "(m, L, T)",
		modelValidity:  "transição de fase reversível de primeira ordem a T e P constantes",
		limitingCase:   "m -> 0 dá Delta S -> 0",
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
		"Um sólido funde a %d K absorvendo %d kJ de calor do ar da sala ao redor mantido a %d K. Calcule a variação líquida de entropia do universo (sólido mais ar) em J/K. Arredonde para 2 casas decimais.",
		tM, qKJ, tR,
	)
	ex := fmt.Sprintf(
		"O sólido ganha $Q/T_m$ enquanto o ar perde $Q/T_{\\text{room}}$, então $\\Delta S_{\\text{univ}} = %d \\times 10^3\\left(\\frac{1}{%d} - \\frac{1}{%d}\\right) = %s$ J/K.",
		qKJ, tM, tR, ans,
	)
	return mkProblem(cid, "clausius_univ_ds", kp, q, ans, ex, physMeta{
		unit:           "J/K",
		dimension:      "M L^2 T^-2 Theta^-1",
		signConvention: "Delta S_univ = Delta S_sys + Delta S_surr >= 0",
		coordinates:    "(Q, T_m, T_room)",
		modelValidity:  "mudança de fase a temperatura constante acoplada a banho térmico de T constante",
		limitingCase:   "T_room -> T_m torna a fusão reversível com Delta S_univ -> 0",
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
		cvLabel = "diatômico rígido"
	}
	dS := float64(n) * gasR * (cvFactor*math.Log(float64(t2)/float64(t1)) + math.Log(float64(v2)/float64(v1)))
	ans := fmtFloat2(dS)
	q := fmt.Sprintf(
		"Um gás ideal %s ($C_V = %s R$) de %d mol muda de estado de (%d K, %d L) para (%d K, %d L). Usando $R = 8.314$ J/(mol·K), encontre sua variação de entropia $\\Delta S$ em J/K. Arredonde para 2 casas decimais.",
		cvLabel, fmtClean(cvFactor), n, t1, v1, t2, v2,
	)
	ex := fmt.Sprintf(
		"Usando $\\Delta S = n C_V \\ln(T_2/T_1) + n R \\ln(V_2/V_1) = %d(8.314)[%s\\ln(%d/%d) + \\ln(%d/%d)] = %s$ J/K.",
		n, fmtClean(cvFactor), t2, t1, v2, v1, ans,
	)
	return mkProblem(cid, "entropy_ideal_gas", kp, q, ans, ex, physMeta{
		unit:           "J/K",
		dimension:      "M L^2 T^-2 Theta^-1",
		signConvention: "função de estado Delta S independente da reversibilidade do processo",
		coordinates:    "(T, V, n)",
		modelValidity:  "gás ideal com capacidade térmica molar constante C_V",
		limitingCase:   "adiabática reversível T2/T1 = (V1/V2)^(R/C_V) resulta em Delta S = 0",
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
		"Dois blocos de metal idênticos, cada um com capacidade térmica constante de %d J/K, estão inicialmente a %d K e %d K e atingem o equilíbrio térmico dentro de um recipiente isolado. Calcule a variação total de entropia $\\Delta S_{\\text{tot}}$ em J/K. Arredonde para 2 casas decimais.",
		cJK, t1, t2,
	)
	ex := fmt.Sprintf(
		"A temperatura de equilíbrio é $T_f = \\frac{%d + %d}{2} = %s$ K, resultando em $\\Delta S_{\\text{tot}} = C\\ln\\left(\\frac{T_f^2}{T_1 T_2}\\right) = %s$ J/K.",
		t1, t2, fmtClean(tF), ans,
	)
	return mkProblem(cid, "entropy_two_blocks", kp, q, ans, ex, physMeta{
		unit:           "J/K",
		dimension:      "M L^2 T^-2 Theta^-1",
		signConvention: "Delta S_tot > 0 estritamente quando T1 != T2 pela desigualdade MA-MG",
		coordinates:    "(C, T_1, T_2)",
		modelValidity:  "sólidos de capacidade térmica constante em um recipiente adiabático",
		limitingCase:   "T1 -> T2 resulta em Delta S_tot -> 0",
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
		"Dois gases ideais distintos, %d mol de neônio e %d mol de criptônio, estão inicialmente separados à mesma temperatura e pressão e então são misturados isotermicamente. Usando $R = 8.314$ J/(mol·K), calcule a entropia de mistura $\\Delta S_{\\text{mix}}$ em J/K. Arredonde para 2 casas decimais.",
		n1, n2,
	)
	ex := fmt.Sprintf(
		"Com frações molares $x_1 = %d/%d$ e $x_2 = %d/%d$, $\\Delta S_{\\text{mix}} = -R(n_1\\ln x_1 + n_2\\ln x_2) = %s$ J/K.",
		n1, n1+n2, n2, n1+n2, ans,
	)
	return mkProblem(cid, "entropy_mixing", kp, q, ans, ex, physMeta{
		unit:           "J/K",
		dimension:      "M L^2 T^-2 Theta^-1",
		signConvention: "Delta S_mix > 0 para gases ideais distinguíveis",
		coordinates:    "(n_1, n_2)",
		modelValidity:  "gases ideais distintos que não reagem, com T e P iniciais iguais",
		limitingCase:   "gases idênticos resultam em Delta S_mix = 0",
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
		"Uma ponte térmica conduz calor de forma estacionária a %d W de um forno a %d K para um bloco de resfriamento a %d K. Calcule a taxa de produção de entropia em regime estacionário $\\dot{S}_{\\text{gen}}$ em W/K. Arredonde para 2 casas decimais.",
		qDot, tH, tC,
	)
	ex := fmt.Sprintf(
		"A taxa de geração de entropia é $\\dot{S}_{\\text{gen}} = \\dot{Q}\\left(\\frac{1}{T_C} - \\frac{1}{T_H}\\right) = %d\\left(\\frac{1}{%d} - \\frac{1}{%d}\\right) = %s$ W/K.",
		qDot, tC, tH, ans,
	)
	return mkProblem(cid, "exergy_sdot_gen", kp, q, ans, ex, physMeta{
		unit:           "W/K",
		dimension:      "M L^2 T^-3 Theta^-1",
		signConvention: "Sdot_gen > 0 para condução estacionária ao longo de um gradiente de temperatura",
		coordinates:    "(Qdot, T_H, T_C)",
		modelValidity:  "condução de calor em regime estacionário entre fronteiras a T constante",
		limitingCase:   "T_H -> T_C leva Sdot_gen -> 0",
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
		"Calor $Q = %d$ J transfere-se irreversivelmente de %d K para %d K em um ambiente à temperatura de estado morto $T_0 = %d$ K. Usando o teorema de Gouy-Stodola $W_{\\text{lost}} = T_0 S_{\\text{gen}}$, encontre o trabalho perdido em J. Arredonde para 2 casas decimais.",
		qJ, tH, tC, t0,
	)
	ex := fmt.Sprintf(
		"Primeiro $S_{\\text{gen}} = %d(1/%d - 1/%d)$ J/K; multiplicando por $T_0 = %d$ K obtém-se $W_{\\text{lost}} = %s$ J.",
		qJ, tC, tH, t0, ans,
	)
	return mkProblem(cid, "exergy_lost_work", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "W_lost = T_0 S_gen >= 0",
		coordinates:    "(Q, T_H, T_C, T_0)",
		modelValidity:  "teorema de Gouy-Stodola em relação a um reservatório ambiente a T_0",
		limitingCase:   "S_gen = 0 resulta em W_lost = 0",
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
		"Um sólido quente de capacidade térmica constante %d J/K à temperatura inicial %d K encontra-se em um banho ambiente a %d K. Calcule sua exergia térmica (trabalho reversível máximo) $W_{\\max} = C[(T_1 - T_0) - T_0\\ln(T_1/T_0)]$ em J. Arredonde para 2 casas decimais.",
		cJK, t1, t0,
	)
	ex := fmt.Sprintf(
		"Calculando $W_{\\max} = %d[(%d - %d) - %d\\ln(%d/%d)] = %s$ J.",
		cJK, t1, t0, t0, t1, t0, ans,
	)
	return mkProblem(cid, "exergy_finite_body", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "W_max >= 0 extraível por resfriamento reversível de Carnot até T_0",
		coordinates:    "(C, T_1, T_0)",
		modelValidity:  "corpo de capacidade térmica constante equilibrando-se com um banho infinito a T_0",
		limitingCase:   "T_1 -> T_0 resulta em W_max -> C (T_1 - T_0)^2 / (2 T_0) -> 0",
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
		"Próximo a um estado de equilíbrio a %d K e %d kPa, um sistema fechado sofre pequenas variações de estado $\\Delta S = %s$ J/K e $\\Delta V = %s$ L. Usando a identidade fundamental $\\Delta U \\approx T\\Delta S - P\\Delta V$, encontre $\\Delta U$ em J. Arredonde para 2 casas decimais.",
		tK, pKPa, fmtClean(dS), fmtClean(dVL),
	)
	ex := fmt.Sprintf(
		"Com $1\\text{ kPa}\\cdot\\text{L} = 1\\text{ J}$, $\\Delta U = (%d)(%s) - (%d)(%s) = %s$ J.",
		tK, fmtClean(dS), pKPa, fmtClean(dVL), ans,
	)
	return mkProblem(cid, "fund_rel_du", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "dU = T dS - P dV",
		coordinates:    "(S, V)",
		modelValidity:  "deslocamento de equilíbrio linearizado entre estados vizinhos de um sistema fechado",
		limitingCase:   "dS = 0 resulta em dU = -P dV (isentrópico)",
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
		"Um sistema termodinâmico simples tem entropia dada por $S(U, V) = c U^{%s} V^{0.4}$. Em um estado onde $U = %d$ J e $S = %d$ J/K, use $1/T = (\\partial S/\\partial U)_V$ para encontrar sua temperatura absoluta $T$ em K. Arredonde para 2 casas decimais.",
		fmtClean(alpha), uJ, sJK,
	)
	ex := fmt.Sprintf(
		"Derivando, obtém-se $\\frac{1}{T} = \\frac{%s S}{U}$, logo $T = \\frac{U}{%s S} = \\frac{%d}{%s \\times %d} = %s$ K.",
		fmtClean(alpha), fmtClean(alpha), uJ, fmtClean(alpha), sJK, ans,
	)
	return mkProblem(cid, "fund_rel_temp_deriv", kp, q, ans, ex, physMeta{
		unit:           "K",
		dimension:      "Theta",
		signConvention: "1/T = (dS/dU)_V > 0",
		coordinates:    "(U, V)",
		modelValidity:  "relação fundamental suave da entropia S(U, V)",
		limitingCase:   "U -> 0 leva T -> 0",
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
		"Um sistema aberto em equilíbrio a %d K, %d kPa e potencial químico molar $\\mu = %d$ J/mol sofre pequenas variações $\\Delta S = %s$ J/K, $\\Delta V = %s$ L e $\\Delta n = %s$ mol. Usando $\\Delta U \\approx T\\Delta S - P\\Delta V + \\mu\\Delta n$, encontre $\\Delta U$ em J. Arredonde para 2 casas decimais.",
		tK, pKPa, mu, fmtClean(dS), fmtClean(dVL), fmtClean(dn),
	)
	ex := fmt.Sprintf(
		"Calculando $\\Delta U = (%d)(%s) - (%d)(%s) + (%d)(%s) = %s$ J.",
		tK, fmtClean(dS), pKPa, fmtClean(dVL), mu, fmtClean(dn), ans,
	)
	return mkProblem(cid, "fund_rel_open", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "dU = T dS - P dV + mu dn",
		coordinates:    "(S, V, n)",
		modelValidity:  "sistema aberto de um componente em equilíbrio",
		limitingCase:   "dn = 0 recupera a identidade do sistema fechado",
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
		"Próximo do zero absoluto, um metal tem capacidade térmica molar $C_V(T) = \\gamma T + \\beta T^3$ com $\\gamma = %s$ mJ/(mol·K²) e $\\beta = %s$ mJ/(mol·K⁴). Assumindo $S(0) = 0$, calcule sua entropia molar a %d K em mJ/(mol·K). Arredonde para 2 casas decimais.",
		fmtClean(gammaMJ), fmtClean(betaMJ), tK,
	)
	ex := fmt.Sprintf(
		"Integrando $C_V(T')/T'$ de 0 a $T$ obtém-se $S(T) = \\gamma T + \\frac{1}{3}\\beta T^3 = (%s)(%d) + \\frac{1}{3}(%s)(%d^3) = %s$ mJ/(mol·K).",
		fmtClean(gammaMJ), tK, fmtClean(betaMJ), tK, ans,
	)
	return mkProblem(cid, "third_law_low_t_s", kp, q, ans, ex, physMeta{
		unit:           "mJ/(mol*K)",
		dimension:      "M L^2 T^-2 N^-1 Theta^-1",
		signConvention: "terceira lei de Planck S(0) = 0",
		coordinates:    "(T, gamma, beta)",
		modelValidity:  "metal criogênico T << Theta_D e T << T_F",
		limitingCase:   "T -> 0 dá S(T) -> 0 linearmente",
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
		"Um sólido puro atinge entropia molar %d J/(mol·K) em seu ponto de fusão %d K, funde com entalpia molar de fusão %d J/mol e é aquecido como líquido ($C_P = %d$ J/(mol·K)) até %d K. Encontre sua entropia molar absoluta a %d K em J/(mol·K). Arredonde para 2 casas decimais.",
		sSol, tM, dhFus, cLiq, tFinal, tFinal,
	)
	ex := fmt.Sprintf(
		"Somando as contribuições obtém-se $S = %d + \\frac{%d}{%d} + %d\\ln\\left(\\frac{%d}{%d}\\right) = %s$ J/(mol·K).",
		sSol, dhFus, tM, cLiq, tFinal, tM, ans,
	)
	return mkProblem(cid, "third_law_abs_entropy", kp, q, ans, ex, physMeta{
		unit:           "J/(mol*K)",
		dimension:      "M L^2 T^-2 N^-1 Theta^-1",
		signConvention: "entropia molar absoluta ancorada em S(0 K) = 0",
		coordinates:    "(S_sol, Delta H_fus, T_m, C_P, T)",
		modelValidity:  "integração calorimétrica através de fusão reversível e aquecimento do líquido a C_P constante",
		limitingCase:   "T -> T_m remove o logaritmo do aquecimento do líquido",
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
		"Um cristal temperado de %d mol retém %d orientações congeladas igualmente prováveis por molécula quando $T \\to 0$ K. Usando $R = 8.314$ J/(mol·K), calcule sua entropia residual $S_0 = n R \\ln g$ em J/K. Arredonde para 2 casas decimais.",
		n, g,
	)
	ex := fmt.Sprintf(
		"Calculando $S_0 = %d \\times 8.314 \\times \\ln(%d) = %s$ J/K.",
		n, g, ans,
	)
	return mkProblem(cid, "third_law_residual", kp, q, ans, ex, physMeta{
		unit:           "J/K",
		dimension:      "M L^2 T^-2 Theta^-1",
		signConvention: "S_0 >= 0 com S_0 = 0 para estado fundamental único g = 1",
		coordinates:    "(n, g)",
		modelValidity:  "degenerescência orientacional congelada independente por molécula",
		limitingCase:   "g = 1 resulta em S_0 = 0 (terceira lei de Planck)",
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
		"Um ciclo Otto de ar padrão opera com razão de compressão $r = %s$ e índice adiabático $\\gamma = %s$. Calcule sua eficiência térmica $\\eta_{\\text{Otto}} = 1 - r^{1 - \\gamma}$. Arredonde para 2 casas decimais.",
		fmtClean(r), fmtClean(gamma),
	)
	ex := fmt.Sprintf(
		"Substituindo $r = %s$ e $\\gamma = %s$ obtém-se $\\eta_{\\text{Otto}} = 1 - (%s)^{1 - %s} = %s$.",
		fmtClean(r), fmtClean(gamma), fmtClean(r), fmtClean(gamma), ans,
	)
	return mkProblem(cid, "cycle_otto_eta", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "0 < eta_Otto < 1 para r > 1 e gamma > 1",
		coordinates:    "(r, gamma)",
		modelValidity:  "ciclo Otto reversível de ar padrão com gamma constante",
		limitingCase:   "r -> 1 dá eta_Otto -> 0",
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
		"Um ciclo Brayton ideal de turbina a gás opera com razão de pressão do compressor $r_p = %s$ com $\\gamma = %s$. Calcule sua eficiência térmica $\\eta_{\\text{Brayton}} = 1 - r_p^{(1 - \\gamma)/\\gamma}$. Arredonde para 2 casas decimais.",
		fmtClean(rp), fmtClean(gamma),
	)
	ex := fmt.Sprintf(
		"Com expoente $(1 - %s)/%s$, $\\eta_{\\text{Brayton}} = 1 - (%s)^{(1 - %s)/%s} = %s$.",
		fmtClean(gamma), fmtClean(gamma), fmtClean(rp), fmtClean(gamma), fmtClean(gamma), ans,
	)
	return mkProblem(cid, "cycle_brayton_eta", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "0 < eta_Brayton < 1 para r_p > 1 e gamma > 1",
		coordinates:    "(r_p, gamma)",
		modelValidity:  "ciclo de Brayton reversível padrão a ar com gamma constante",
		limitingCase:   "r_p -> 1 dá eta_Brayton -> 0",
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
		"Um ciclo Diesel padrão a ar tem razão de compressão $r = %d$, razão de corte $r_c = %s$ e $\\gamma = %s$. Calcule sua eficiência térmica $\\eta_{\\text{Diesel}} = 1 - r^{1 - \\gamma}\\frac{r_c^\\gamma - 1}{\\gamma(r_c - 1)}$. Arredonde para 2 casas decimais.",
		r, fmtClean(rc), fmtClean(gamma),
	)
	ex := fmt.Sprintf(
		"Avaliando o fator de corte $\\frac{(%s)^{%s} - 1}{%s(%s - 1)}$ e multiplicando por $%d^{1 - %s}$ obtém-se $\\eta_{\\text{Diesel}} = %s$.",
		fmtClean(rc), fmtClean(gamma), fmtClean(gamma), fmtClean(rc), r, fmtClean(gamma), ans,
	)
	return mkProblem(cid, "cycle_diesel_eta", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "0 < eta_Diesel < eta_Otto < 1 para r_c > 1",
		coordinates:    "(r, r_c, gamma)",
		modelValidity:  "ciclo Diesel reversível padrão a ar com gamma constante",
		limitingCase:   "r_c -> 1+ recupera a eficiência de Otto",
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
		"Um recipiente isolado de energia interna total %d J é dividido por uma parede diatérmica fixa em câmara 1 (%d mol) e câmara 2 (%d mol) do mesmo gás ideal. Maximizando a entropia total, encontre a energia interna de equilíbrio $U_1$ da câmara 1 em J. Arredonde para 2 casas decimais.",
		uTot, n1, n2,
	)
	ex := fmt.Sprintf(
		"Maximizar $S_1(U_1) + S_2(U_{\\text{tot}} - U_1)$ iguala as temperaturas $T_1 = T_2$, dando $U_1 = U_{\\text{tot}}\\frac{n_1}{n_1 + n_2} = %d \\times \\frac{%d}{%d} = %s$ J.",
		uTot, n1, n1+n2, ans,
	)
	return mkProblem(cid, "entropy_max_energy", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "U_1 + U_2 = U_tot > 0 com T final igual",
		coordinates:    "(U_1, U_2)",
		modelValidity:  "sistema composto de gás ideal isolado trocando calor através de uma parede fixa",
		limitingCase:   "n1 = n2 divide a energia interna igualmente",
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
		"Um cilindro isolado de volume total %d L é dividido por um pistão diatérmico móvel entre %d mol de gás ideal à esquerda e %d mol à direita. Maximizando a entropia total, encontre o volume de equilíbrio $V_1$ da câmara esquerda em L. Arredonde para 2 casas decimais.",
		vTot, n1, n2,
	)
	ex := fmt.Sprintf(
		"A entropia máxima impõe $T_1 = T_2$ e $P_1 = P_2$, então $V_1 = V_{\\text{tot}}\\frac{n_1}{n_1 + n_2} = %d \\times \\frac{%d}{%d} = %s$ L.",
		vTot, n1, n1+n2, ans,
	)
	return mkProblem(cid, "entropy_max_volume", kp, q, ans, ex, physMeta{
		unit:           "L",
		dimension:      "L^3",
		signConvention: "V_1 + V_2 = V_tot com P_1 = P_2 e T_1 = T_2",
		coordinates:    "(V_1, V_2)",
		modelValidity:  "gás ideal composto isolado com pistão diatérmico móvel sem atrito",
		limitingCase:   "n2 >> n1 comprime V1 -> 0",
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
		"Um sistema em equilíbrio estável a %d K tem capacidade térmica a volume constante $C_V = %d$ J/K. A partir da concavidade da entropia $(\\partial^2 S / \\partial U^2)_V = -1/(T^2 C_V)$, calcule o módulo $|(\\partial^2 S / \\partial U^2)_V|$ em unidades de $10^{-6}$ (J·K)⁻¹. Arredonde para 2 casas decimais.",
		tK, cV,
	)
	ex := fmt.Sprintf(
		"Avaliando $\\frac{10^6}{T^2 C_V} = \\frac{10^6}{%d^2 \\times %d} = %s$ em unidades de $10^{-6}$ (J·K)⁻¹.",
		tK, cV, ans,
	)
	return mkProblem(cid, "entropy_concavity", kp, q, ans, ex, physMeta{
		unit:           "1e-6/(J*K)",
		dimension:      "M^-1 L^-2 T^2 Theta^-1",
		signConvention: "(d^2 S / dU^2)_V <= 0 implica C_V >= 0",
		coordinates:    "(T, C_V)",
		modelValidity:  "sistema extensivo termicamente estável com capacidade térmica positiva",
		limitingCase:   "C_V -> infinito (reservatório térmico) achata a curvatura da entropia para zero",
	}, map[string]string{
		"T":  strconv.Itoa(tK),
		"CV": strconv.Itoa(cV),
	})
}
