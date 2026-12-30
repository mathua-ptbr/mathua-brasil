package thermostatmech

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// 41. thermo.qstat.equipartition

func genEquipartitionKP1(cid string, kp int) generator.Problem {
	// Equipartition total internal energy U = (f/2) n R T in kJ.
	f := pickInt([]int{3, 5, 6, 7, 8, 9, 10, 12})
	n := limit(2, 14)
	tK := 10 * limit(25, 65)
	uKJ := (float64(f) / 2.0) * float64(n) * gasR * float64(tK) / 1000.0
	ans := fmtFloat2(uKJ)
	q := fmt.Sprintf(
		"Cada molécula de um gás ideal clássico tem %d graus de liberdade quadráticos ativos. Usando o teorema da equipartição $U = \\frac{f}{2}nRT$ com $R = 8.314$ J/(mol·K), encontre a energia interna em kJ de %d mol a %d K. Arredonde para 2 casas decimais.",
		f, n, tK,
	)
	ex := fmt.Sprintf(
		"Substituindo, obtém-se $U = \\frac{%d}{2}(%d)(8.314)(%d)/1000 = %s$ kJ.",
		f, n, tK, ans,
	)
	return mkProblem(cid, "equip_energy", kp, q, ans, ex, physMeta{
		unit:           "kJ",
		dimension:      "M L^2 T^-2",
		signConvention: "energia térmica positiva U = (f/2) n R T",
		coordinates:    "(f, n, T)",
		modelValidity:  "limite clássico de alta temperatura k_B T >> Delta E para f modos ativos",
		limitingCase:   "T -> 0 causa congelamento quântico e quebra da equipartição clássica",
	}, map[string]string{
		"f": strconv.Itoa(f),
		"n": strconv.Itoa(n),
		"T": strconv.Itoa(tK),
	})
}

func genEquipartitionKP2(cid string, kp int) generator.Problem {
	// Classical polyatomic gas molar heat capacity C_V = (f/2) R from (trans, rot, vib) counts: f = tr + rot + 2*vib.
	tr := 3
	rot := pickInt([]int{2, 3})
	vib := limit(1, 6)
	n := limit(1, 10)
	f := tr + rot + 2*vib
	cTot := float64(n) * (float64(f) / 2.0) * gasR
	ans := fmtFloat2(cTot)
	q := fmt.Sprintf(
		"A alta temperatura, uma molécula de gás ideal poliatômico tem %d modos translacionais, %d rotacionais e %d modos vibracionais totalmente ativos (cada modo vibracional contribui com 2 termos quadráticos). Usando $R = 8.314$ J/(mol·K), encontre a capacidade térmica total $C_V$ em J/K de %d mol desse gás. Arredonde para 2 casas decimais.",
		tr, rot, vib, n,
	)
	ex := fmt.Sprintf(
		"Os graus de liberdade quadráticos totais são $f = %d + %d + 2(%d) = %d$, então $C_V = %d \\times \\frac{%d}{2}(8.314) = %s$ J/K.",
		tr, rot, vib, f, n, f, ans,
	)
	return mkProblem(cid, "equip_cv_modes", kp, q, ans, ex, physMeta{
		unit:           "J/K",
		dimension:      "M L^2 T^-2 Theta^-1",
		signConvention: "C_V = n (f/2) R > 0",
		coordinates:    "(tr, rot, vib, n)",
		modelValidity:  "regime de equipartição harmônica de alta temperatura",
		limitingCase:   "vib = 0 recupera a capacidade térmica do rotor rígido",
	}, map[string]string{
		"tr":  strconv.Itoa(tr),
		"rot": strconv.Itoa(rot),
		"vib": strconv.Itoa(vib),
		"n":   strconv.Itoa(n),
	})
}

func genEquipartitionKP3(cid string, kp int) generator.Problem {
	// Einstein vibrational contribution to molar C_V / R = x^2 e^x / (e^x - 1)^2 where x = Theta_vib / T.
	// Combine with rigid diatomic baseline 5/2 R: C_V = R * (2.5 + x^2 e^x / (e^x - 1)^2) in J/(mol*K).
	thetaVib := 100 * limit(10, 45) // 1000 to 4500 K
	tK := 50 * limit(6, 40)         // 300 to 2000 K
	x := float64(thetaVib) / float64(tK)
	exVal := math.Exp(x)
	cvVibOverR := x * x * exVal / ((exVal - 1.0) * (exVal - 1.0))
	cvM := gasR * (2.5 + cvVibOverR)
	ans := fmtFloat2(cvM)
	q := fmt.Sprintf(
		"Um gás diatômico tem temperatura vibracional $\\Theta_{\\text{vib}} = %d$ K a $T = %d$ K. Somando a equipartição translacional e rotacional ($\\frac{5}{2}R$) à contribuição vibracional quântica $R\\frac{x^2 e^x}{(e^x - 1)^2}$ ($x = \\Theta_{\\text{vib}}/T$, $R = 8.314$ J/(mol·K)), encontre $C_V$ em J/(mol·K). Arredonde para 2 casas decimais.",
		thetaVib, tK,
	)
	ex := fmt.Sprintf(
		"Com $x = %d/%d = %s$, o termo vibracional é $%s R$, resultando em $C_V = 8.314(2.5 + %s) = %s$ J/(mol·K).",
		thetaVib, tK, fmtFloat2(x), fmtFloat2(cvVibOverR), fmtFloat2(cvVibOverR), ans,
	)
	return mkProblem(cid, "equip_quantum_freezeout", kp, q, ans, ex, physMeta{
		unit:           "J/(mol*K)",
		dimension:      "M L^2 T^-2 N^-1 Theta^-1",
		signConvention: "2.5 R < C_V < 3.5 R conforme a vibração descongela",
		coordinates:    "(Theta_vib, T)",
		modelValidity:  "gás ideal diatômico acima do congelamento rotacional com vibração harmônica quântica",
		limitingCase:   "T << Theta_vib dá C_V -> 2.5 R; T >> Theta_vib dá C_V -> 3.5 R",
	}, map[string]string{
		"ThetaVib": strconv.Itoa(thetaVib),
		"T":        strconv.Itoa(tK),
	})
}

// 42. thermo.qstat.density_of_states

func genDOSKP1(cid string, kp int) generator.Problem {
	// 3D k-space state count N(k) = g_s * V * k^3 / (6 pi^2).
	// Use dimensionless k*L = M (where V = L^3, so V*k^3 = M^3!) => N = g_s * M^3 / (6 pi^2).
	gS := pickInt([]int{1, 2, 3, 4})
	mVal := limit(10, 65) // k * L
	nStates := float64(gS) * float64(mVal*mVal*mVal) / (6.0 * math.Pi * math.Pi)
	ans := fmtFloat2(nStates)
	q := fmt.Sprintf(
		"Uma caixa cúbica 3D de lado $L$ contém partículas quânticas com degenerescência de spin $g_s = %d$. Usando $N(k) = \\frac{g_s V k^3}{6\\pi^2}$ com $V = L^3$, calcule o número semiclássico de estados de partícula única com corte adimensional $k L = %d$. Arredonde para 2 casas decimais.",
		gS, mVal,
	)
	ex := fmt.Sprintf(
		"Substituindo $V k^3 = (kL)^3 = %d^3$, obtém-se $N = \\frac{%d \\times %d^3}{6\\pi^2} = %s$.",
		mVal, gS, mVal, ans,
	)
	return mkProblem(cid, "dos_k_count", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "contagem cumulativa de estados positiva N(k) > 0",
		coordinates:    "(g_s, kL)",
		modelValidity:  "aproximação de contínuo no espaço k para kL >> 1",
		limitingCase:   "k -> 0 leva N(k) -> 0",
	}, map[string]string{
		"gs": strconv.Itoa(gS),
		"kL": strconv.Itoa(mVal),
	})
}

func genDOSKP2(cid string, kp int) generator.Problem {
	// 3D non-relativistic DOS scaling: g(E2, V2) = g(E1, V1) * (V2/V1) * sqrt(E2/E1).
	g1 := limit(10, 90)                     // in 10^21 eV^-1
	e1 := limit(2, 16)                      // eV
	e2 := limit(3, 36)                      // eV
	vRatio := float64(limit(10, 45)) / 10.0 // V2 / V1
	for e2 == e1 && vRatio == 1.0 {
		e2 += 3
	}
	g2 := float64(g1) * vRatio * math.Sqrt(float64(e2)/float64(e1))
	ans := fmtFloat2(g2)
	q := fmt.Sprintf(
		"Para um gás 3D de partículas livres não relativísticas ($g(E) \\propto V E^{1/2}$), a densidade de estados em $E_1 = %d$ eV é $g_1 = %d \\times 10^{21}$ eV⁻¹. Se o volume da caixa for multiplicado por um fator de %s e a energia mudar para $E_2 = %d$ eV, encontre $g_2$ em unidades de $10^{21}$ eV⁻¹. Arredonde para 2 casas decimais.",
		e1, g1, fmtClean(vRatio), e2,
	)
	ex := fmt.Sprintf(
		"A escala dá $g_2 = %d \\times %s \\times \\sqrt{%d/%d} = %s$ (em unidades de $10^{21}$ eV⁻¹).",
		g1, fmtClean(vRatio), e2, e1, ans,
	)
	return mkProblem(cid, "dos_3d_scale", kp, q, ans, ex, physMeta{
		unit:           "1e21 eV^-1",
		dimension:      "M^-1 L^-2 T^2",
		signConvention: "g(E) >= 0 escalando como V E^(1/2) em 3D",
		coordinates:    "(E, V)",
		modelValidity:  "dispersão quadrática não relativística 3D E = hbar^2 k^2 / (2m)",
		limitingCase:   "E -> 0 dá g_3D(E) -> 0",
	}, map[string]string{
		"g1":     strconv.Itoa(g1),
		"E1":     strconv.Itoa(e1),
		"E2":     strconv.Itoa(e2),
		"vRatio": fmtClean(vRatio),
	})
}

func genDOSKP3(cid string, kp int) generator.Problem {
	// Ultra-relativistic / photon 3D DOS scaling: g(E) proportional to g_s * V * E^2.
	g1 := limit(5, 60) // in 10^20 eV^-1
	e1 := limit(2, 12) // eV
	e2 := limit(3, 24) // eV
	for e2 == e1 {
		e2 += 2
	}
	vRatio := float64(limit(10, 40)) / 10.0
	g2 := float64(g1) * vRatio * math.Pow(float64(e2)/float64(e1), 2.0)
	ans := fmtFloat2(g2)
	q := fmt.Sprintf(
		"Um gás 3D de bósons relativísticos sem massa ($E = \\hbar c k$, então $g(E) \\propto V E^2$) tem densidade de estados $g_1 = %d \\times 10^{20}$ eV⁻¹ em $E_1 = %d$ eV. Encontre $g_2$ em unidades de $10^{20}$ eV⁻¹ em $E_2 = %d$ eV se o volume da cavidade for multiplicado por %s. Arredonde para 2 casas decimais.",
		g1, e1, e2, fmtClean(vRatio),
	)
	ex := fmt.Sprintf(
		"Como $g(E) \\propto V E^2$, $g_2 = %d \\times %s \\times (%d/%d)^2 = %s$ (em unidades de $10^{20}$ eV⁻¹).",
		g1, fmtClean(vRatio), e2, e1, ans,
	)
	return mkProblem(cid, "dos_rel_scale", kp, q, ans, ex, physMeta{
		unit:           "1e20 eV^-1",
		dimension:      "M^-1 L^-2 T^2",
		signConvention: "g(E) proporcional a V E^2 para dispersão linear em 3D",
		coordinates:    "(E, V)",
		modelValidity:  "dispersão relativística sem massa em 3D E = pc",
		limitingCase:   "E -> 0 dá g(E) -> 0 quadraticamente",
	}, map[string]string{
		"g1":     strconv.Itoa(g1),
		"E1":     strconv.Itoa(e1),
		"E2":     strconv.Itoa(e2),
		"vRatio": fmtClean(vRatio),
	})
}

// 43. thermo.qstat.quantum_occupations

func genQuantumOccKP1(cid string, kp int) generator.Problem {
	// Single-orbital grand partition function for bosons: Xi_B = 1 / (1 - exp(-beta(eps - mu))).
	diff := limit(6, 75) // eps - mu > 0 in meV
	kBT := limit(15, 75) // meV
	xiB := 1.0 / (1.0 - math.Exp(-float64(diff)/float64(kBT)))
	ans := fmtFloat2(xiB)
	q := fmt.Sprintf(
		"Um único orbital bosônico tem $\\varepsilon - \\mu = %d$ meV na energia térmica $k_B T = %d$ meV. Calcule sua função de partição do ensemble grão-canônico $\\Xi_B = [1 - e^{-(\\varepsilon - \\mu)/(k_B T)}]^{-1}$. Arredonde para 2 casas decimais.",
		diff, kBT,
	)
	ex := fmt.Sprintf(
		"Somando a série geométrica obtém-se $\\Xi_B = \\frac{1}{1 - e^{-%d/%d}} = %s$.",
		diff, kBT, ans,
	)
	return mkProblem(cid, "qocc_boson_xi", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "Xi_B > 1 exige eps - mu > 0 para convergência",
		coordinates:    "(eps - mu, k_B T)",
		modelValidity:  "orbital bosônico único não interagente",
		limitingCase:   "(eps - mu) >> k_B T dá Xi_B -> 1",
	}, map[string]string{
		"diff": strconv.Itoa(diff),
		"kBT":  strconv.Itoa(kBT),
	})
}

func genQuantumOccKP2(cid string, kp int) generator.Problem {
	// Ratio of bosonic to fermionic occupation: n_BE / n_FD = (e^x + 1) / (e^x - 1) = coth(x/2) where x = (eps - mu)/(k_B T).
	diff := limit(8, 70)
	kBT := limit(12, 70)
	x := float64(diff) / float64(kBT)
	exVal := math.Exp(x)
	ratio := (exVal + 1.0) / (exVal - 1.0)
	ans := fmtFloat2(ratio)
	q := fmt.Sprintf(
		"Para um orbital com $\\varepsilon - \\mu = %d$ meV a $k_B T = %d$ meV, calcule a razão entre a ocupação média de Bose-Einstein e a de Fermi-Dirac $\\langle n_{\\text{BE}} \\rangle / \\langle n_{\\text{FD}} \\rangle$. Arredonde para 2 casas decimais.",
		diff, kBT,
	)
	ex := fmt.Sprintf(
		"Com $x = %d/%d$, $\\frac{\\langle n_{\\text{BE}} \\rangle}{\\langle n_{\\text{FD}} \\rangle} = \\frac{e^x + 1}{e^x - 1} = %s$.",
		diff, kBT, ans,
	)
	return mkProblem(cid, "qocc_be_fd_ratio", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "razão estritamente > 1 para todo eps > mu (aglomeração bosônica vs exclusão de Pauli)",
		coordinates:    "(eps - mu, k_B T)",
		modelValidity:  "gases ideais de Bose e Fermi com o mesmo (eps - mu) / (k_B T) > 0",
		limitingCase:   "x -> infinito leva a razão -> 1 (limite clássico de Maxwell-Boltzmann)",
	}, map[string]string{
		"diff": strconv.Itoa(diff),
		"kBT":  strconv.Itoa(kBT),
	})
}

func genQuantumOccKP3(cid string, kp int) generator.Problem {
	// Classical Maxwell-Boltzmann occupation vs Fermi-Dirac: percent difference (n_MB - n_FD) / n_MB * 100 = 100 / (e^x + 1).
	diff := limit(15, 95)
	kBT := limit(10, 55)
	x := float64(diff) / float64(kBT)
	nMB := math.Exp(-x)
	nFD := 1.0 / (math.Exp(x) + 1.0)
	pctDiff := 100.0 * (nMB - nFD) / nMB
	ans := fmtFloat2(pctDiff)
	q := fmt.Sprintf(
		"Um orbital tem $\\varepsilon - \\mu = %d$ meV a $k_B T = %d$ meV. Calcule a porcentagem de superestimação $100 \\times (n_{\\text{MB}} - n_{\\text{FD}}) / n_{\\text{MB}}$ feita ao aproximar a ocupação de Fermi-Dirac pela de Maxwell-Boltzmann $n_{\\text{MB}} = e^{-(\\varepsilon - \\mu)/(k_B T)}$. Arredonde para 2 casas decimais.",
		diff, kBT,
	)
	ex := fmt.Sprintf(
		"Simplificando obtém-se $100 \\times \\frac{1}{e^x + 1}$ com $x = %d/%d$, resultando em %s%%.",
		diff, kBT, ans,
	)
	return mkProblem(cid, "qocc_classical_err", kp, q, ans, ex, physMeta{
		unit:           "%",
		dimension:      "1",
		signConvention: "porcentagem de superestimação positiva, pois n_MB > n_FD",
		coordinates:    "(eps - mu, k_B T)",
		modelValidity:  "comparação das ocupações orbitais de Maxwell-Boltzmann e Fermi-Dirac",
		limitingCase:   "x >> 1 leva o erro exponencialmente a zero",
	}, map[string]string{
		"diff": strconv.Itoa(diff),
		"kBT":  strconv.Itoa(kBT),
	})
}

// 44. thermo.qstat.fermi_dirac

func genFermiDiracKP1(cid string, kp int) generator.Problem {
	// Fermi-Dirac occupation f(E) = 1 / (exp((E - mu)/(k_B T)) + 1).
	mu := float64(limit(20, 80)) / 10.0 // 2.0 to 8.0 eV
	shiftMeV := limit(-80, 80)          // meV
	if shiftMeV == 0 {
		shiftMeV = 35
	}
	kBTMeV := limit(15, 65)
	fVal := 1.0 / (math.Exp(float64(shiftMeV)/float64(kBTMeV)) + 1.0)
	ans := fmtFloat2(fVal)
	q := fmt.Sprintf(
		"Elétrons em um metal têm potencial químico $\\mu = %s$ eV a $k_B T = %d$ meV. Calcule a probabilidade de ocupação de Fermi-Dirac $f(\\varepsilon)$ para um estado deslocado por $\\varepsilon - \\mu = %d$ meV. Arredonde para 2 casas decimais.",
		fmtClean(mu), kBTMeV, shiftMeV,
	)
	ex := fmt.Sprintf(
		"Calculando $f(\\varepsilon) = \\frac{1}{e^{(%d)/%d} + 1} = %s$.",
		shiftMeV, kBTMeV, ans,
	)
	return mkProblem(cid, "fd_occupation", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "0 < f(E) < 1 com f(mu) = 0,5",
		coordinates:    "(eps - mu, k_B T)",
		modelValidity:  "gás ideal de Fermi-Dirac a temperatura positiva",
		limitingCase:   "eps = mu dá f = 0,5; T -> 0 dá função degrau",
	}, map[string]string{
		"mu":    fmtClean(mu),
		"shift": strconv.Itoa(shiftMeV),
		"kBT":   strconv.Itoa(kBTMeV),
	})
}

func genFermiDiracKP2(cid string, kp int) generator.Problem {
	// Fermi energy scaling E_F2 = E_F1 * (n2 / n1)^(2/3) * (m1 / m2) in eV.
	ef1 := float64(limit(15, 95)) / 10.0 // 1.5 to 9.5 eV
	nRatio := float64(limit(5, 60)) / 10.0
	if nRatio == 1.0 {
		nRatio = 2.5
	}
	ef2 := ef1 * math.Pow(nRatio, 2.0/3.0)
	ans := fmtFloat2(ef2)
	q := fmt.Sprintf(
		"Um gás de Fermi não relativístico com spin 1/2 em 3D tem energia de Fermi $\\varepsilon_{F,1} = %s$ eV. Usando $\\varepsilon_F \\propto n^{2/3}$, encontre a nova energia de Fermi em eV se a densidade numérica de partículas $n$ for multiplicada por %s com massa da partícula constante. Arredonde para 2 casas decimais.",
		fmtClean(ef1), fmtClean(nRatio),
	)
	ex := fmt.Sprintf(
		"A escala dá $\\varepsilon_{F,2} = %s \\times (%s)^{2/3} = %s$ eV.",
		fmtClean(ef1), fmtClean(nRatio), ans,
	)
	return mkProblem(cid, "fd_ef_scale", kp, q, ans, ex, physMeta{
		unit:           "eV",
		dimension:      "M L^2 T^-2",
		signConvention: "energia de Fermi positiva E_F > 0",
		coordinates:    "(E_F1, n2/n1)",
		modelValidity:  "gás de Fermi não relativístico com spin 1/2 em 3D a T = 0",
		limitingCase:   "n -> 0 leva E_F -> 0",
	}, map[string]string{
		"EF1":    fmtClean(ef1),
		"nRatio": fmtClean(nRatio),
	})
}

func genFermiDiracKP3(cid string, kp int) generator.Problem {
	// Solve for energy offset E - mu = k_B T ln((1 - f)/f) in meV from target occupation f in (0, 1).
	fPct := limit(5, 95)
	if fPct == 50 {
		fPct = 20
	}
	fVal := float64(fPct) / 100.0
	kBT := limit(12, 65) // meV
	offset := float64(kBT) * math.Log((1.0-fVal)/fVal)
	ans := fmtFloat2(offset)
	q := fmt.Sprintf(
		"Em um gás de Fermi a $k_B T = %d$ meV, em qual deslocamento de energia $\\varepsilon - \\mu$ em meV a probabilidade de ocupação de Fermi-Dirac é igual a $f(\\varepsilon) = %s$? Arredonde para 2 casas decimais.",
		kBT, fmtFloat2(fVal),
	)
	ex := fmt.Sprintf(
		"Invertendo $f = [e^{(\\varepsilon - \\mu)/(k_B T)} + 1]^{-1}$ obtém-se $\\varepsilon - \\mu = k_B T \\ln\\left(\\frac{1 - f}{f}\\right) = %d \\ln\\left(\\frac{%s}{%s}\\right) = %s$ meV.",
		kBT, fmtFloat2(1.0-fVal), fmtFloat2(fVal), ans,
	)
	return mkProblem(cid, "fd_invert_offset", kp, q, ans, ex, physMeta{
		unit:           "meV",
		dimension:      "M L^2 T^-2",
		signConvention: "deslocamento positivo quando f < 0,5, deslocamento negativo quando f > 0,5",
		coordinates:    "(f, k_B T)",
		modelValidity:  "ocupação de Fermi-Dirac com simetria partícula-buraco",
		limitingCase:   "f = 0,5 resulta em eps - mu = 0",
	}, map[string]string{
		"f":   fmtFloat2(fVal),
		"kBT": strconv.Itoa(kBT),
	})
}

// 45. thermo.qstat.degenerate_fermi_gas

func genDegenFermiKP1(cid string, kp int) generator.Problem {
	// Zero-temperature degeneracy pressure P_0 = (2/5) n E_F in GPa.
	// n in 10^28 m^-3 (1.0 to 12.0), E_F in eV (2.0 to 12.0), 1 eV = 1.602e-19 J.
	// P_0 in Pa = 0.4 * (n28 * 1e28) * (ef * 1.602e-19) = 0.4 * n28 * ef * 1.602e9 Pa = 0.4 * 1.602 * n28 * ef GPa!
	n28 := float64(limit(10, 120)) / 10.0
	ef := float64(limit(20, 120)) / 10.0
	p0GPa := 0.4 * 1.602 * n28 * ef
	ans := fmtFloat2(p0GPa)
	q := fmt.Sprintf(
		"Um gás de elétrons 3D degenerado tem densidade numérica $n = %s \\times 10^{28}$ m⁻³ e energia de Fermi $\\varepsilon_F = %s$ eV. Usando $P_0 = \\frac{2}{5} n \\varepsilon_F$ e $1\\text{ eV} = 1.602 \\times 10^{-19}$ J, encontre a pressão de degenerescência a temperatura zero $P_0$ em GPa. Arredonde para 2 casas decimais.",
		fmtClean(n28), fmtClean(ef),
	)
	ex := fmt.Sprintf(
		"Calculando $P_0 = 0,4(%s \\times 10^{28})(%s \\times 1.602 \\times 10^{-19}) / 10^9 = %s$ GPa.",
		fmtClean(n28), fmtClean(ef), ans,
	)
	return mkProblem(cid, "degen_fermi_p0", kp, q, ans, ex, physMeta{
		unit:           "GPa",
		dimension:      "M L^-1 T^-2",
		signConvention: "pressão de degenerescência de Pauli positiva P_0 > 0 em T = 0",
		coordinates:    "(n, E_F)",
		modelValidity:  "gás de Fermi ideal 3D não relativístico em T << T_F",
		limitingCase:   "P_0 permanece estritamente positivo quando T -> 0, ao contrário do clássico P = n k_B T -> 0",
	}, map[string]string{
		"n28": fmtClean(n28),
		"EF":  fmtClean(ef),
	})
}

func genDegenFermiKP2(cid string, kp int) generator.Problem {
	// Ground-state bulk modulus B_0 = (5/3) P_0 = (2/3) n E_F, or scaling B_0 proportional to n^(5/3).
	// Compute B_0 in GPa from P_0 and compression density factor r: B_new = (5/3) P_0 * r^(5/3).
	p0GPa := float64(limit(50, 350)) / 10.0 // 5.0 to 35.0 GPa
	r := float64(limit(11, 40)) / 10.0      // density multiplier 1.1 to 4.0
	bNew := (5.0 / 3.0) * p0GPa * math.Pow(r, 5.0/3.0)
	ans := fmtFloat2(bNew)
	q := fmt.Sprintf(
		"Um gás de Fermi degenerado não relativístico tem pressão de degenerescência inicial $P_0 = %s$ GPa. Usando $B_0 = \\frac{5}{3}P_0$ e $P_0 \\propto n^{5/3}$, encontre seu módulo de compressibilidade a temperatura zero $B_0$ em GPa após comprimir a densidade por um fator de %s. Arredonde para 2 casas decimais.",
		fmtClean(p0GPa), fmtClean(r),
	)
	ex := fmt.Sprintf(
		"Comprimir a densidade por %s multiplica a pressão e o módulo de compressibilidade por $(%s)^{5/3}$, resultando em $B_0 = \\frac{5}{3}(%s)(%s)^{5/3} = %s$ GPa.",
		fmtClean(r), fmtClean(r), fmtClean(p0GPa), fmtClean(r), ans,
	)
	return mkProblem(cid, "degen_fermi_bulk_mod", kp, q, ans, ex, physMeta{
		unit:           "GPa",
		dimension:      "M L^-1 T^-2",
		signConvention: "módulo de compressibilidade positivo B_0 = -V (dP_0/dV) = (5/3) P_0",
		coordinates:    "(P_0, n2/n1)",
		modelValidity:  "gás de Fermi degenerado 3D não relativístico",
		limitingCase:   "r = 1 recupera B_0 = (5/3) P_0",
	}, map[string]string{
		"P0": fmtClean(p0GPa),
		"r":  fmtClean(r),
	})
}

func genDegenFermiKP3(cid string, kp int) generator.Problem {
	// Sommerfeld molar electronic heat capacity C_V = (pi^2 / 2) R (T / T_F) in mJ/(mol*K).
	tK := 5 * limit(2, 60)      // 10 to 300 K
	tF := 1000 * limit(20, 120) // 20000 to 120000 K
	cvMJ := (math.Pi * math.Pi / 2.0) * gasR * (float64(tK) / float64(tF)) * 1000.0
	ans := fmtFloat2(cvMJ)
	q := fmt.Sprintf(
		"Elétrons de condução em um metal têm temperatura de Fermi $T_F = %d$ K. Usando a expansão de Sommerfeld $C_V = \\frac{\\pi^2}{2} R (T / T_F)$ com $R = 8.314$ J/(mol·K), encontre a capacidade térmica eletrônica molar a %d K em mJ/(mol·K). Arredonde para 2 casas decimais.",
		tF, tK,
	)
	ex := fmt.Sprintf(
		"Calculando $C_V = \\frac{\\pi^2}{2}(8.314)\\frac{%d}{%d} \\times 10^3 = %s$ mJ/(mol·K).",
		tK, tF, ans,
	)
	return mkProblem(cid, "degen_fermi_sommerfeld", kp, q, ans, ex, physMeta{
		unit:           "mJ/(mol*K)",
		dimension:      "M L^2 T^-2 N^-1 Theta^-1",
		signConvention: "capacidade térmica eletrônica linear positiva C_V proporcional a T",
		coordinates:    "(T, T_F)",
		modelValidity:  "gás de Fermi degenerado no regime de Sommerfeld T << T_F",
		limitingCase:   "T -> 0 resulta em C_V -> 0 linearmente (terceira lei)",
	}, map[string]string{
		"TF": strconv.Itoa(tF),
		"T":  strconv.Itoa(tK),
	})
}

// 46. thermo.qstat.bose_einstein

func genBoseEinsteinKP1(cid string, kp int) generator.Problem {
	// Bose-Einstein occupation n_BE = 1 / (exp((eps - mu)/(k_B T)) - 1).
	diff := limit(5, 70) // meV > 0
	kBT := limit(15, 85) // meV
	nBE := 1.0 / (math.Exp(float64(diff)/float64(kBT)) - 1.0)
	ans := fmtFloat2(nBE)
	q := fmt.Sprintf(
		"Um orbital bosônico está em $\\varepsilon - \\mu = %d$ meV acima do potencial químico a $k_B T = %d$ meV. Calcule sua ocupação média de Bose-Einstein $n_{\\text{BE}} = [e^{(\\varepsilon - \\mu)/(k_B T)} - 1]^{-1}$. Arredonde para 2 casas decimais.",
		diff, kBT,
	)
	ex := fmt.Sprintf(
		"Substituindo, obtém-se $n_{\\text{BE}} = \\frac{1}{e^{%d/%d} - 1} = %s$.",
		diff, kBT, ans,
	)
	return mkProblem(cid, "be_occupation", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "n_BE > 0 exigindo o limite estrito mu < eps_0",
		coordinates:    "(eps - mu, k_B T)",
		modelValidity:  "gás de Bose não interagente com mu < eps",
		limitingCase:   "eps - mu -> 0+ diverge como k_B T / (eps - mu)",
	}, map[string]string{
		"diff": strconv.Itoa(diff),
		"kBT":  strconv.Itoa(kBT),
	})
}

func genBoseEinsteinKP2(cid string, kp int) generator.Problem {
	// Chemical potential from ground-state occupancy N_0: mu = -k_B T ln(1 + 1/N_0) in micro-eV (or neV).
	// Use k_B T in micro-eV (50..500) and N_0 in [20..200] -> mu in micro-eV!
	kBT := 5 * limit(10, 100) // micro-eV
	n0 := limit(10, 150)
	mu := -float64(kBT) * math.Log(1.0+1.0/float64(n0))
	ans := fmtFloat2(mu)
	q := fmt.Sprintf(
		"Um gás de Bose ideal com energia do estado fundamental $\\varepsilon_0 = 0$ tem ocupação do estado fundamental $N_0 = %d$ na energia térmica $k_B T = %d$ $\\mu$eV. Usando $N_0 = [e^{-\\mu/(k_B T)} - 1]^{-1}$, encontre seu potencial químico $\\mu$ em $\\mu$eV. Arredonde para 2 casas decimais.",
		n0, kBT,
	)
	ex := fmt.Sprintf(
		"Invertendo, obtém-se $\\mu = -k_B T \\ln(1 + 1/N_0) = -%d \\ln(1 + 1/%d) = %s$ $\\mu$eV.",
		kBT, n0, ans,
	)
	return mkProblem(cid, "be_mu_from_n0", kp, q, ans, ex, physMeta{
		unit:           "ueV",
		dimension:      "M L^2 T^-2",
		signConvention: "mu < 0 estritamente para ocupação finita do estado fundamental N_0",
		coordinates:    "(N_0, k_B T)",
		modelValidity:  "gás de Bose ideal com energia do estado fundamental eps_0 = 0",
		limitingCase:   "N_0 -> infinito fixa mu -> 0-",
	}, map[string]string{
		"N0":  strconv.Itoa(n0),
		"kBT": strconv.Itoa(kBT),
	})
}

func genBoseEinsteinKP3(cid string, kp int) generator.Problem {
	// Degeneracy parameter n * lambda_T^3 at temperature T2 given initial n1 * lambda_T1^3 = D1 at T1:
	// D2 = D1 * (n2/n1) * (T1/T2)^(3/2).
	d1 := float64(limit(10, 80)) / 100.0 // 0.10 to 0.80
	nRatio := float64(limit(10, 50)) / 10.0
	t1 := 10 * limit(10, 50)
	t2 := 10 * limit(5, 45)
	for nRatio == 1.0 && t1 == t2 {
		t2 += 10
	}
	d2 := d1 * nRatio * math.Pow(float64(t1)/float64(t2), 1.5)
	ans := fmtFloat2(d2)
	q := fmt.Sprintf(
		"Um gás de Bose tem densidade no espaço de fase $n\\lambda_T^3 = %s$ a %d K. Se sua densidade numérica é multiplicada por %s e sua temperatura muda para %d K, calcule a nova densidade no espaço de fase $n\\lambda_T^3$ (lembre-se de que $\\lambda_T \\propto T^{-1/2}$). Arredonde para 2 casas decimais.",
		fmtFloat2(d1), t1, fmtClean(nRatio), t2,
	)
	ex := fmt.Sprintf(
		"Como $n\\lambda_T^3 \\propto n T^{-3/2}$, o novo valor é $(%s)(%s)(%d/%d)^{3/2} = %s$.",
		fmtFloat2(d1), fmtClean(nRatio), t1, t2, ans,
	)
	return mkProblem(cid, "be_phase_density", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "parâmetro de degenerescência adimensional positivo n lambda_T^3",
		coordinates:    "(n lambda_T^3, T)",
		modelValidity:  "gás de Bose ideal 3D (início da CBE em n lambda_T^3 = 2,612)",
		limitingCase:   "T -> infinito resulta em n lambda_T^3 -> 0 (limite clássico)",
	}, map[string]string{
		"D1":     fmtFloat2(d1),
		"nRatio": fmtClean(nRatio),
		"T1":     strconv.Itoa(t1),
		"T2":     strconv.Itoa(t2),
	})
}

// 47. thermo.qstat.bec

func genBECKP1(cid string, kp int) generator.Problem {
	// BEC critical temperature scaling T_c2 = T_c1 * (n2/n1)^(2/3) * (m1/m2) in nK.
	tc1 := 10 * limit(10, 80) // 100 to 800 nK
	nRatio := float64(limit(10, 60)) / 10.0
	mRatio := float64(limit(5, 30)) / 10.0 // m2 / m1
	for nRatio == 1.0 && mRatio == 1.0 {
		nRatio = 2.0
	}
	tc2 := float64(tc1) * math.Pow(nRatio, 2.0/3.0) / mRatio
	ans := fmtFloat2(tc2)
	q := fmt.Sprintf(
		"Um gás de Bose ideal 3D uniforme tem temperatura crítica de condensação $T_{c,1} = %d$ nK. Usando $T_c \\propto n^{2/3}/m$, encontre $T_{c,2}$ em nK se a densidade numérica é multiplicada por %s e a massa atômica é multiplicada por %s. Arredonde para 2 casas decimais.",
		tc1, fmtClean(nRatio), fmtClean(mRatio),
	)
	ex := fmt.Sprintf(
		"A escala fornece $T_{c,2} = %d \\times \\frac{(%s)^{2/3}}{%s} = %s$ nK.",
		tc1, fmtClean(nRatio), fmtClean(mRatio), ans,
	)
	return mkProblem(cid, "bec_tc_scale", kp, q, ans, ex, physMeta{
		unit:           "nK",
		dimension:      "Theta",
		signConvention: "temperatura crítica positiva do CBE T_c > 0",
		coordinates:    "(T_c, n, m)",
		modelValidity:  "gás de Bose ideal em caixa uniforme 3D",
		limitingCase:   "n -> 0 leva T_c -> 0",
	}, map[string]string{
		"Tc1":    strconv.Itoa(tc1),
		"nRatio": fmtClean(nRatio),
		"mRatio": fmtClean(mRatio),
	})
}

func genBECKP2(cid string, kp int) generator.Problem {
	// Condensate fraction N_0 / N = 1 - (T / T_c)^(3/2) for 0 < T < T_c.
	tc := 10 * limit(20, 95) // 200 to 950 nK
	t := 10 * limit(4, tc/10-3)
	frac := 1.0 - math.Pow(float64(t)/float64(tc), 1.5)
	ans := fmtFloat2(frac)
	q := fmt.Sprintf(
		"Um gás de Bose ideal uniforme 3D com temperatura crítica $T_c = %d$ nK é resfriado até $T = %d$ nK. Calcule a fração de condensado no estado fundamental $N_0 / N = 1 - (T/T_c)^{3/2}$. Arredonde para 2 casas decimais.",
		tc, t,
	)
	ex := fmt.Sprintf(
		"Substituindo $T/T_c = %d/%d$ obtém-se $N_0 / N = 1 - (%d/%d)^{3/2} = %s$.",
		t, tc, t, tc, ans,
	)
	return mkProblem(cid, "bec_condensate_frac", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "0 <= N_0 / N <= 1 para 0 <= T <= T_c",
		coordinates:    "(T, T_c)",
		modelValidity:  "gás de Bose ideal uniforme 3D abaixo de T_c",
		limitingCase:   "T -> 0 dá N_0/N -> 1; T -> T_c dá N_0/N -> 0",
	}, map[string]string{
		"Tc": strconv.Itoa(tc),
		"T":  strconv.Itoa(t),
	})
}

func genBECKP3(cid string, kp int) generator.Problem {
	// Below T_c, ideal Bose gas pressure scales as P(T) = P_c * (T / T_c)^(5/2) independent of volume!
	pC := float64(limit(10, 95)) / 10.0 // nPa
	tc := 10 * limit(20, 90)
	t := 10 * limit(5, tc/10-3)
	pT := pC * math.Pow(float64(t)/float64(tc), 2.5)
	ans := fmtFloat2(pT)
	q := fmt.Sprintf(
		"Abaixo de $T_c = %d$ nK, um gás de Bose ideal 3D tem pressão $P_c = %s$ nPa em $T_c$ e obedece $P(T) = P_c (T/T_c)^{5/2}$ independentemente do volume. Encontre sua pressão em nPa em $T = %d$ nK. Arredonde para 2 casas decimais.",
		tc, fmtClean(pC), t,
	)
	ex := fmt.Sprintf(
		"Calculando $P(%d\\text{ nK}) = (%s)(%d/%d)^{5/2} = %s$ nPa.",
		t, fmtClean(pC), t, tc, ans,
	)
	return mkProblem(cid, "bec_pressure_scale", kp, q, ans, ex, physMeta{
		unit:           "nPa",
		dimension:      "M L^-1 T^-2",
		signConvention: "pressão térmica positiva tipo vapor apenas dos átomos excitados",
		coordinates:    "(P_c, T, T_c)",
		modelValidity:  "gás de Bose ideal uniforme 3D em T <= T_c (o condensado contribui com pressão zero)",
		limitingCase:   "T -> 0 dá P -> 0",
	}, map[string]string{
		"Pc": fmtClean(pC),
		"Tc": strconv.Itoa(tc),
		"T":  strconv.Itoa(t),
	})
}

// 48. thermo.qstat.planck_blackbody

func genPlanckKP1(cid string, kp int) generator.Problem {
	// Stefan-Boltzmann net radiated power Qdot = eps * sigma * A * (T^4 - T0^4) in W.
	// Use sigma = 5.67e-8 W/(m^2 K^4), eps in [0.4..1.0], A in [0.1..1.2] m^2, T in [400..1100] K, T0 in [250..350] K.
	eps := float64(limit(4, 10)) / 10.0
	aVal := float64(limit(10, 120)) / 100.0
	t0 := 10 * limit(25, 34)
	tK := t0 + 50*limit(3, 15)
	const sigmaSB = 5.67e-8
	qDot := eps * sigmaSB * aVal * (math.Pow(float64(tK), 4) - math.Pow(float64(t0), 4))
	ans := fmtFloat2(qDot)
	q := fmt.Sprintf(
		"Uma superfície de área %s m² e emissividade $\\varepsilon = %s$ é aquecida até %d K dentro de paredes grandes a %d K. Usando $\\dot{Q}_{\\text{net}} = \\varepsilon \\sigma A (T^4 - T_0^4)$ com $\\sigma = 5.67 \\times 10^{-8}$ W/(m²·K⁴), encontre a potência líquida irradiada em W. Arredonde para 2 casas decimais.",
		fmtFloat2(aVal), fmtClean(eps), tK, t0,
	)
	ex := fmt.Sprintf(
		"Substituindo obtém-se $\\dot{Q}_{\\text{net}} = (%s)(5.67 \\times 10^{-8})(%s)(%d^4 - %d^4) = %s$ W.",
		fmtClean(eps), fmtFloat2(aVal), tK, t0, ans,
	)
	return mkProblem(cid, "planck_stefan_boltzmann", kp, q, ans, ex, physMeta{
		unit:           "W",
		dimension:      "M L^2 T^-3",
		signConvention: "potência líquida irradiada para fora positiva para T > T_0",
		coordinates:    "(eps, A, T, T_0)",
		modelValidity:  "corpo cinza radiador encerrado em cavidade isotérmica",
		limitingCase:   "T -> T_0 dá Qdot_net -> 0 (equilíbrio detalhado)",
	}, map[string]string{
		"eps": fmtClean(eps),
		"A":   fmtFloat2(aVal),
		"T":   strconv.Itoa(tK),
		"T0":  strconv.Itoa(t0),
	})
}

func genPlanckKP2(cid string, kp int) generator.Problem {
	// Wien displacement law: lambda_max = b / T in micrometers (b = 2898 um*K).
	tK := 25 * limit(16, 260) // 400 to 6500 K
	lamUm := 2898.0 / float64(tK)
	ans := fmtFloat2(lamUm)
	q := fmt.Sprintf(
		"Um corpo negro radiador tem temperatura superficial %d K. Usando a lei do deslocamento de Wien $\\lambda_{\\max} T = 2898$ $\\mu$m·K, calcule seu comprimento de onda de emissão de pico $\\lambda_{\\max}$ em $\\mu$m. Arredonde para 2 casas decimais.",
		tK,
	)
	ex := fmt.Sprintf(
		"Dividindo obtém-se $\\lambda_{\\max} = \\frac{2898}{%d} = %s$ $\\mu$m.",
		tK, ans,
	)
	return mkProblem(cid, "planck_wien_peak", kp, q, ans, ex, physMeta{
		unit:           "um",
		dimension:      "L",
		signConvention: "comprimento de onda de pico positivo lambda_max > 0",
		coordinates:    "(T, lambda_max)",
		modelValidity:  "espectro de Planck de corpo negro ideal na representação em comprimento de onda",
		limitingCase:   "T maior desloca lambda_max inversamente para comprimentos de onda menores",
	}, map[string]string{
		"T": strconv.Itoa(tK),
	})
}

func genPlanckKP3(cid string, kp int) generator.Problem {
	// Adiabatic expansion of a photon gas (CMB cooling): V1 T1^3 = V2 T2^3 => T2 = T1 * (V1/V2)^(1/3).
	t1 := 20 * limit(10, 120)                // 200 to 2400 K
	vRatio := float64(limit(15, 120)) / 10.0 // V2 / V1
	t2 := float64(t1) * math.Pow(1.0/vRatio, 1.0/3.0)
	ans := fmtFloat2(t2)
	q := fmt.Sprintf(
		"Um gás de fótons de corpo negro inicialmente a %d K se expande reversível e adiabaticamente (conservando a entropia dos fótons $S \\propto V T^3$) de modo que seu volume aumenta por um fator de %s. Encontre sua temperatura final em K. Arredonde para 2 casas decimais.",
		t1, fmtClean(vRatio),
	)
	ex := fmt.Sprintf(
		"De $V_1 T_1^3 = V_2 T_2^3$, obtém-se $T_2 = %d \\times (%s)^{-1/3} = %s$ K.",
		t1, fmtClean(vRatio), ans,
	)
	return mkProblem(cid, "planck_adiabatic_photon", kp, q, ans, ex, physMeta{
		unit:           "K",
		dimension:      "Theta",
		signConvention: "resfriamento isentrópico T2 < T1 para expansão de volume V2 > V1",
		coordinates:    "(V, T)",
		modelValidity:  "gás de fótons adiabático reversível com mu = 0 e P = u/3",
		limitingCase:   "V2 -> V1 recupera T2 -> T1",
	}, map[string]string{
		"T1":     strconv.Itoa(t1),
		"vRatio": fmtClean(vRatio),
	})
}

// 49. thermo.qstat.debye_solids

func genDebyeKP1(cid string, kp int) generator.Problem {
	// Debye temperature scaling: Theta_D proportional to c_s * n^(1/3).
	td1 := 10 * limit(15, 65) // 150 to 650 K
	cRatio := float64(limit(6, 30)) / 10.0
	nRatio := float64(limit(5, 35)) / 10.0
	for cRatio == 1.0 && nRatio == 1.0 {
		cRatio = 1.5
	}
	td2 := float64(td1) * cRatio * math.Pow(nRatio, 1.0/3.0)
	ans := fmtFloat2(td2)
	q := fmt.Sprintf(
		"Um cristal monoatômico tem temperatura de Debye $\\Theta_{D,1} = %d$ K. Usando $\\Theta_D = \\frac{\\hbar c_s}{k_B}(6\\pi^2 n)^{1/3}$, encontre a temperatura de Debye em K de um cristal cuja velocidade do som é %s vezes maior e cuja densidade numérica atômica é %s vezes maior. Arredonde para 2 casas decimais.",
		td1, fmtClean(cRatio), fmtClean(nRatio),
	)
	ex := fmt.Sprintf(
		"Escalando obtém-se $\\Theta_{D,2} = %d \\times %s \\times (%s)^{1/3} = %s$ K.",
		td1, fmtClean(cRatio), fmtClean(nRatio), ans,
	)
	return mkProblem(cid, "debye_theta_scale", kp, q, ans, ex, physMeta{
		unit:           "K",
		dimension:      "Theta",
		signConvention: "temperatura de corte de Debye positiva Theta_D > 0",
		coordinates:    "(c_s, n)",
		modelValidity:  "modelo acústico-fônon de Debye isotrópico 3D",
		limitingCase:   "cristal mais rígido (maior c_s) aumenta Theta_D linearmente",
	}, map[string]string{
		"Td1":    strconv.Itoa(td1),
		"cRatio": fmtClean(cRatio),
		"nRatio": fmtClean(nRatio),
	})
}

func genDebyeKP2(cid string, kp int) generator.Problem {
	// Low-temperature Debye T^3 molar heat capacity: C_V = (12 pi^4 / 5) R (T / Theta_D)^3 in mJ/(mol*K).
	td := 20 * limit(10, 45) // 200 to 900 K
	tK := limit(4, td/10)    // strictly T <= Theta_D / 10
	cvMJ := (12.0 * math.Pow(math.Pi, 4) / 5.0) * gasR * math.Pow(float64(tK)/float64(td), 3.0) * 1000.0
	ans := fmtFloat2(cvMJ)
	q := fmt.Sprintf(
		"Um cristal monoatômico isolante tem temperatura de Debye $\\Theta_D = %d$ K. Usando a lei de Debye de baixa temperatura $C_V = \\frac{12\\pi^4}{5} R (T/\\Theta_D)^3$ com $R = 8.314$ J/(mol·K), calcule sua capacidade térmica molar a %d K em mJ/(mol·K). Arredonde para 2 casas decimais.",
		td, tK,
	)
	ex := fmt.Sprintf(
		"Calculando $\\frac{12\\pi^4}{5}(8.314)(%d/%d)^3 \\times 10^3 = %s$ mJ/(mol·K).",
		tK, td, ans,
	)
	return mkProblem(cid, "debye_t3_cv", kp, q, ans, ex, physMeta{
		unit:           "mJ/(mol*K)",
		dimension:      "M L^2 T^-2 N^-1 Theta^-1",
		signConvention: "capacidade térmica de fônons cúbica positiva C_V proporcional a T^3",
		coordinates:    "(T, Theta_D)",
		modelValidity:  "limite de Debye de baixa temperatura T << Theta_D",
		limitingCase:   "T -> 0 leva C_V -> 0 como T^3 (terceira lei)",
	}, map[string]string{
		"Td": strconv.Itoa(td),
		"T":  strconv.Itoa(tK),
	})
}

func genDebyeKP3(cid string, kp int) generator.Problem {
	// Debye molar zero-point energy U_zp = (9/8) n R Theta_D in kJ.
	n := limit(2, 16)
	td := 10 * limit(12, 85) // 120 to 850 K
	uZpKJ := (9.0 / 8.0) * float64(n) * gasR * float64(td) / 1000.0
	ans := fmtFloat2(uZpKJ)
	q := fmt.Sprintf(
		"Calcule a energia vibracional de ponto zero da rede $U_{\\text{zp}} = \\frac{9}{8} n R \\Theta_D$ em kJ para %d mol de um sólido de Debye com temperatura de Debye $\\Theta_D = %d$ K. Use $R = 8.314$ J/(mol·K) e arredonde para 2 casas decimais.",
		n, td,
	)
	ex := fmt.Sprintf(
		"Substituindo, obtém-se $U_{\\text{zp}} = \\frac{9}{8}(%d)(8.314)(%d)/1000 = %s$ kJ.",
		n, td, ans,
	)
	return mkProblem(cid, "debye_zero_point", kp, q, ans, ex, physMeta{
		unit:           "kJ",
		dimension:      "M L^2 T^-2",
		signConvention: "energia vibracional de ponto zero positiva em T = 0",
		coordinates:    "(n, Theta_D)",
		modelValidity:  "espectro de fônons de Debye 3D com 3N modos até omega_D",
		limitingCase:   "hbar -> 0 (limite clássico) leva Theta_D -> 0 e U_zp -> 0",
	}, map[string]string{
		"n":  strconv.Itoa(n),
		"Td": strconv.Itoa(td),
	})
}

// 50. thermo.qstat.ising_mean_field

func genIsingKP1(cid string, kp int) generator.Problem {
	// Energy cost to flip one spin in a fully aligned ferromagnetic Ising lattice: Delta E = 2 z J + 2 h (in meV).
	z := pickInt([]int{2, 4, 6, 8, 12})
	jVal := float64(limit(5, 65)) / 10.0 // 0.5 to 6.5 meV
	hVal := float64(limit(0, 40)) / 10.0 // 0.0 to 4.0 meV
	dE := 2.0*float64(z)*jVal + 2.0*hVal
	ans := fmtFloat2(dE)
	q := fmt.Sprintf(
		"Uma rede de Ising ferromagnética com número de coordenação $z = %d$, troca entre vizinhos mais próximos $J = %s$ meV e energia de campo externo $h = %s$ meV começa com todos os spins alinhados ($s_i = +1$). Calcule o custo de energia $\\Delta E = 2zJ + 2h$ em meV para inverter um spin interno de $+1$ para $-1$. Arredonde para 2 casas decimais.",
		z, fmtClean(jVal), fmtClean(hVal),
	)
	ex := fmt.Sprintf(
		"Inverter um spin reverte %d ligações alinhadas ($+2zJ$) e o termo de campo ($+2h$), resultando em $\\Delta E = 2(%d)(%s) + 2(%s) = %s$ meV.",
		z, z, fmtClean(jVal), fmtClean(hVal), ans,
	)
	return mkProblem(cid, "ising_flip_cost", kp, q, ans, ex, physMeta{
		unit:           "meV",
		dimension:      "M L^2 T^-2",
		signConvention: "H = -J soma s_i s_j - h soma s_i com J > 0 ferromagnético",
		coordinates:    "(z, J, h)",
		modelValidity:  "modelo de Ising clássico de vizinhos mais próximos em uma rede com coordenação z",
		limitingCase:   "h = 0 resulta em Delta E = 2 z J",
	}, map[string]string{
		"z": strconv.Itoa(z),
		"J": fmtClean(jVal),
		"h": fmtClean(hVal),
	})
}

func genIsingKP2(cid string, kp int) generator.Problem {
	// Mean-field critical temperature T_c = z * (J / k_B) in K.
	z := pickInt([]int{4, 6, 8, 12})
	jOverK := float64(limit(15, 140)) / 2.0 // 7.5 to 70.0 K
	tC := float64(z) * jOverK
	ans := fmtFloat2(tC)
	q := fmt.Sprintf(
		"Um ferromagneto de Ising em uma rede com número de coordenação $z = %d$ tem acoplamento de troca $J / k_B = %s$ K. Calcule sua temperatura crítica de campo médio $T_c = z J / k_B$ em K. Arredonde para 2 casas decimais.",
		z, fmtClean(jOverK),
	)
	ex := fmt.Sprintf(
		"A autoconsistência de campo médio resulta em $T_c = z(J/k_B) = %d(%s) = %s$ K.",
		z, fmtClean(jOverK), ans,
	)
	return mkProblem(cid, "ising_mf_tc", kp, q, ans, ex, physMeta{
		unit:           "K",
		dimension:      "Theta",
		signConvention: "temperatura de Curie de campo médio positiva T_c > 0 para J > 0",
		coordinates:    "(z, J / k_B)",
		modelValidity:  "aproximação de campo médio de Weiss desprezando flutuações espaciais de spin",
		limitingCase:   "J -> 0 leva T_c -> 0 (paramagneto puro)",
	}, map[string]string{
		"z":  strconv.Itoa(z),
		"Jk": fmtClean(jOverK),
	})
}

func genIsingKP3(cid string, kp int) generator.Problem {
	// Near-Tc spontaneous magnetization m = sqrt(3 * (1 - T / T_c)) for 0.70 <= T/T_c <= 0.98.
	tC := 10 * limit(20, 80) // 200 to 800 K
	// Pick T strictly below T_c and close enough for the Landau expansion (75% to 97% of T_c)
	pct := limit(75, 97)
	tK := tC * pct / 100
	if tK >= tC {
		tK = tC - 5
	}
	mVal := math.Sqrt(3.0 * (1.0 - float64(tK)/float64(tC)))
	ans := fmtFloat2(mVal)
	q := fmt.Sprintf(
		"Um ferromagneto de Ising de campo médio tem temperatura crítica $T_c = %d$ K em campo externo nulo. Usando a expansão próxima à criticalidade $m \\approx \\sqrt{3(1 - T/T_c)}$, calcule seu parâmetro de ordem espontâneo $m$ em $T = %d$ K. Arredonde para 2 casas decimais.",
		tC, tK,
	)
	ex := fmt.Sprintf(
		"Com $1 - T/T_c = 1 - %d/%d$, obtemos $m = \\sqrt{3(1 - %d/%d)} = %s$.",
		tK, tC, tK, tC, ans,
	)
	return mkProblem(cid, "ising_mf_order_param", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "ramo de magnetização espontânea positiva 0 < m < 1 para T < T_c",
		coordinates:    "(T, T_c)",
		modelValidity:  "expansão de Landau de campo médio logo abaixo de T_c (beta = 1/2)",
		limitingCase:   "T -> T_c- leva m -> 0 continuamente",
	}, map[string]string{
		"Tc": strconv.Itoa(tC),
		"T":  strconv.Itoa(tK),
	})
}
