package thermostatmech

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// 31. thermo.kin.kinetic_pressure

func genKinPressureKP1(cid string, kp int) generator.Problem {
	// Kinetic pressure P = (1/3) * rho * v_rms^2 in kPa.
	rho := float64(limit(4, 30)) / 10.0 // 0.4 to 3.0 kg/m^3
	vRms := 20 * limit(15, 45)          // 300 to 900 m/s
	pKPa := (rho * float64(vRms*vRms) / 3.0) / 1000.0
	ans := fmtFloat2(pKPa)
	q := fmt.Sprintf(
		"Um gás ideal tem densidade de massa %s kg/m³ e velocidade quadrática média molecular %d m/s. Usando a relação cinética de pressão $P = \\frac{1}{3}\\rho v_{\\text{rms}}^2$, encontre a pressão do gás em kPa. Arredonde para 2 casas decimais.",
		fmtClean(rho), vRms,
	)
	ex := fmt.Sprintf(
		"Substituindo, obtém-se $P = \\frac{1}{3}(%s)(%d^2) / 1000 = %s$ kPa.",
		fmtClean(rho), vRms, ans,
	)
	return mkProblem(cid, "kin_pressure_rho_vrms", kp, q, ans, ex, physMeta{
		unit:           "kPa",
		dimension:      "M L^-1 T^-2",
		signConvention: "pressão cinética isotrópica positiva P > 0",
		coordinates:    "(rho, v_rms)",
		modelValidity:  "gás ideal diluído e isotrópico sofrendo colisões elásticas com a parede",
		limitingCase:   "v_rms -> 0 leva a pressão cinética P -> 0",
	}, map[string]string{
		"rho":  fmtClean(rho),
		"vrms": strconv.Itoa(vRms),
	})
}

func genKinPressureKP2(cid string, kp int) generator.Problem {
	// Total translational kinetic energy U_tr = (3/2) n R T in kJ.
	n := limit(2, 18)
	tK := 10 * limit(20, 65)
	uKJ := 1.5 * float64(n) * gasR * float64(tK) / 1000.0
	ans := fmtFloat2(uKJ)
	q := fmt.Sprintf(
		"Encontre a energia cinética translacional total $U_{\\text{tr}} = \\frac{3}{2}nRT$ em kJ de %d mol de um gás ideal a %d K. Use $R = 8.314$ J/(mol·K) e arredonde para 2 casas decimais.",
		n, tK,
	)
	ex := fmt.Sprintf(
		"Calculando $U_{\\text{tr}} = 1.5 \\times %d \\times 8.314 \\times %d / 1000 = %s$ kJ.",
		n, tK, ans,
	)
	return mkProblem(cid, "kin_trans_energy", kp, q, ans, ex, physMeta{
		unit:           "kJ",
		dimension:      "M L^2 T^-2",
		signConvention: "energia cinética translacional positiva U_tr > 0",
		coordinates:    "(n, T)",
		modelValidity:  "gás ideal clássico em equilíbrio térmico 3D",
		limitingCase:   "T -> 0 leva a energia translacional clássica a 0",
	}, map[string]string{
		"n": strconv.Itoa(n),
		"T": strconv.Itoa(tK),
	})
}

func genKinPressureKP3(cid string, kp int) generator.Problem {
	// Root-mean-square speed v_rms = sqrt(3 R T / M) in m/s (M in g/mol -> M/1000 kg/mol).
	mG := limit(4, 64)       // g/mol
	tK := 10 * limit(20, 65) // K
	vRms := math.Sqrt(3.0 * gasR * float64(tK) / (float64(mG) / 1000.0))
	ans := fmtFloat2(vRms)
	q := fmt.Sprintf(
		"Calcule a velocidade quadrática média $v_{\\text{rms}} = \\sqrt{3RT/M}$ em m/s para moléculas de gás ideal de massa molar %d g/mol a %d K. Use $R = 8.314$ J/(mol·K) e arredonde para 2 casas decimais.",
		mG, tK,
	)
	ex := fmt.Sprintf(
		"Convertendo $M = %s$ kg/mol, obtém-se $v_{\\text{rms}} = \\sqrt{\\frac{3(8.314)(%d)}{%s}} = %s$ m/s.",
		fmtClean(float64(mG)/1000.0), tK, fmtClean(float64(mG)/1000.0), ans,
	)
	return mkProblem(cid, "kin_vrms", kp, q, ans, ex, physMeta{
		unit:           "m/s",
		dimension:      "L T^-1",
		signConvention: "velocidade molecular positiva v_rms > 0",
		coordinates:    "(M, T)",
		modelValidity:  "gás ideal clássico não relativístico",
		limitingCase:   "massa molar M maior reduz v_rms como M^(-1/2)",
	}, map[string]string{
		"mG": strconv.Itoa(mG),
		"T":  strconv.Itoa(tK),
	})
}

// 32. thermo.kin.maxwell_boltzmann

func genMBDistKP1(cid string, kp int) generator.Problem {
	// Most probable speed v_p = sqrt(2 R T / M) in m/s.
	mG := limit(4, 68)
	tK := 10 * limit(22, 65)
	vP := math.Sqrt(2.0 * gasR * float64(tK) / (float64(mG) / 1000.0))
	ans := fmtFloat2(vP)
	q := fmt.Sprintf(
		"Um gás ideal de massa molar %d g/mol está em equilíbrio térmico a %d K. Usando $R = 8.314$ J/(mol·K), encontre sua velocidade mais provável $v_p = \\sqrt{2RT/M}$ em m/s. Arredonde para 2 casas decimais.",
		mG, tK,
	)
	ex := fmt.Sprintf(
		"Com $M = %s$ kg/mol, $v_p = \\sqrt{\\frac{2(8.314)(%d)}{%s}} = %s$ m/s.",
		fmtClean(float64(mG)/1000.0), tK, fmtClean(float64(mG)/1000.0), ans,
	)
	return mkProblem(cid, "mb_vp", kp, q, ans, ex, physMeta{
		unit:           "m/s",
		dimension:      "L T^-1",
		signConvention: "pico de velocidade positiva v_p < <v> < v_rms",
		coordinates:    "(M, T)",
		modelValidity:  "gás ideal clássico de Maxwell-Boltzmann 3D",
		limitingCase:   "T -> 0 colapsa v_p -> 0",
	}, map[string]string{
		"mG": strconv.Itoa(mG),
		"T":  strconv.Itoa(tK),
	})
}

func genMBDistKP2(cid string, kp int) generator.Problem {
	// Mean speed from v_p or scaled temperature: <v> = v_p * (2 / sqrt(pi)) * sqrt(T2 / T1).
	vP1 := 10 * limit(20, 65) // m/s at T1
	t1 := 10 * limit(22, 42)
	t2 := 10 * limit(25, 75)
	for t2 == t1 {
		t2 += 20
	}
	vAvg2 := float64(vP1) * (2.0 / math.Sqrt(math.Pi)) * math.Sqrt(float64(t2)/float64(t1))
	ans := fmtFloat2(vAvg2)
	q := fmt.Sprintf(
		"Um gás ideal clássico tem velocidade mais provável $v_p = %d$ m/s a %d K. Usando $\\langle v \\rangle / v_p = 2/\\sqrt{\\pi}$ e $v \\propto \\sqrt{T}$, encontre sua velocidade média $\\langle v \\rangle$ em m/s quando aquecido ou resfriado a %d K. Arredonde para 2 casas decimais.",
		vP1, t1, t2,
	)
	ex := fmt.Sprintf(
		"Escalando $v_p$ por $\\sqrt{%d/%d}$ e multiplicando por $2/\\sqrt{\\pi}$, obtém-se $\\langle v \\rangle = %s$ m/s.",
		t2, t1, ans,
	)
	return mkProblem(cid, "mb_vavg_scale", kp, q, ans, ex, physMeta{
		unit:           "m/s",
		dimension:      "L T^-1",
		signConvention: "velocidade média positiva <v> = (2/sqrt(pi)) v_p",
		coordinates:    "(v_p, T_1, T_2)",
		modelValidity:  "gás de Maxwell-Boltzmann com massa molar fixa",
		limitingCase:   "T2 = T1 recupera <v> = 1.1284 v_p",
	}, map[string]string{
		"vp1": strconv.Itoa(vP1),
		"T1":  strconv.Itoa(t1),
		"T2":  strconv.Itoa(t2),
	})
}

func genMBDistKP3(cid string, kp int) generator.Problem {
	// Ratio of speed density f(k * v_p) / f(v_p) = k^2 * exp(1 - k^2).
	// Parameterize by rational k = num / 10 in [0.4..2.4] excluding 1.0, or evaluate ratio f(v)/f(v_p) at v and v_p.
	vP := 10 * limit(25, 65)
	kIdx := limit(4, 24)
	if kIdx == 10 {
		kIdx = 15
	}
	v := vP * kIdx / 10
	// Use exact ratio u = float64(v) / float64(vP)
	u := float64(v) / float64(vP)
	ratio := u * u * math.Exp(1.0-u*u)
	ans := fmtFloat2(ratio)
	q := fmt.Sprintf(
		"Em uma distribuição de velocidades de Maxwell-Boltzmann 3D com velocidade mais provável $v_p = %d$ m/s, encontre a razão de densidade de probabilidade relativa $f(v)/f(v_p) = (v/v_p)^2 e^{1 - (v/v_p)^2}$ na velocidade $v = %d$ m/s. Arredonde para 2 casas decimais.",
		vP, v,
	)
	ex := fmt.Sprintf(
		"Com $u = v/v_p = %d/%d = %s$, $f(v)/f(v_p) = u^2 e^{1 - u^2} = %s$.",
		v, vP, fmtClean(u), ans,
	)
	return mkProblem(cid, "mb_density_ratio", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "0 < f(v)/f(v_p) <= 1 com máximo 1 em v = v_p",
		coordinates:    "(v, v_p)",
		modelValidity:  "densidade de velocidade de Maxwell-Boltzmann 3D",
		limitingCase:   "v -> 0 ou v -> infinito resulta em f(v)/f(v_p) -> 0",
	}, map[string]string{
		"vp": strconv.Itoa(vP),
		"v":  strconv.Itoa(v),
	})
}

// 33. thermo.kin.mean_free_path

func genMFPKP1(cid string, kp int) generator.Problem {
	// Mean free path lambda = 1 / (sqrt(2) * n * pi * d^2) in nm.
	// n in 10^25 m^-3 (0.5 to 5.0), d in 10^-10 m = Angstrom (2.0 to 5.0).
	// 1 / (sqrt(2) * (n25 * 1e25) * pi * (dA * 1e-10)^2) = 1e-5 / (sqrt(2)*pi*n25*dA^2) m = 1e4 / (sqrt(2)*pi*n25*dA^2) nm!
	n25 := float64(limit(5, 50)) / 10.0
	dA := float64(limit(20, 52)) / 10.0
	lamNm := 1e4 / (math.Sqrt2 * math.Pi * n25 * dA * dA)
	ans := fmtFloat2(lamNm)
	q := fmt.Sprintf(
		"Um gás de esferas rígidas tem densidade numérica $n = %s \\times 10^{25}$ m⁻³ e diâmetro molecular $d = %s \\times 10^{-10}$ m. Calcule seu caminho livre médio $\\lambda = 1 / (\\sqrt{2}\\,n\\pi d^2)$ em nm. Arredonde para 2 casas decimais.",
		fmtClean(n25), fmtClean(dA),
	)
	ex := fmt.Sprintf(
		"Calculando $\\lambda = \\frac{1}{\\sqrt{2}(%s \\times 10^{25})\\pi(%s \\times 10^{-10})^2} = %s$ nm.",
		fmtClean(n25), fmtClean(dA), ans,
	)
	return mkProblem(cid, "mfp_lambda", kp, q, ans, ex, physMeta{
		unit:           "nm",
		dimension:      "L",
		signConvention: "caminho livre médio positivo lambda > 0",
		coordinates:    "(n, d)",
		modelValidity:  "gás de esferas rígidas diluído com colisões elásticas binárias",
		limitingCase:   "n -> 0 leva lambda -> infinito (fluxo molecular livre)",
	}, map[string]string{
		"n25": fmtClean(n25),
		"dA":  fmtClean(dA),
	})
}

func genMFPKP2(cid string, kp int) generator.Problem {
	// Collision frequency z = <v> / lambda in GHz (10^9 s^-1), with <v> in m/s and lambda in nm!
	// Wait: (m/s) / (nm) = (m/s) / (10^-9 m) = 10^9 s^-1 = GHz directly! So z_GHz = vAvg / lamNm!
	vAvg := 10 * limit(25, 85) // 250 to 850 m/s
	lamNm := limit(40, 220)    // nm
	zGHz := float64(vAvg) / float64(lamNm)
	ans := fmtFloat2(zGHz)
	q := fmt.Sprintf(
		"Moléculas de gás se movem com velocidade média %d m/s com caminho livre médio %d nm. Calcule a frequência média de colisão $z = \\langle v \\rangle / \\lambda$ em unidades de $10^9$ s⁻¹ (GHz). Arredonde para 2 casas decimais.",
		vAvg, lamNm,
	)
	ex := fmt.Sprintf(
		"Com $\\lambda = %d \\times 10^{-9}$ m, $z = \\frac{%d}{%d \\times 10^{-9}} = %s \\times 10^9$ s⁻¹.",
		lamNm, vAvg, lamNm, ans,
	)
	return mkProblem(cid, "mfp_collision_freq", kp, q, ans, ex, physMeta{
		unit:           "GHz",
		dimension:      "T^-1",
		signConvention: "taxa média de colisão positiva z = 1/tau > 0",
		coordinates:    "(<v>, lambda)",
		modelValidity:  "gás diluído em equilíbrio térmico",
		limitingCase:   "lambda -> infinito resulta em z -> 0",
	}, map[string]string{
		"vavg":  strconv.Itoa(vAvg),
		"lamNm": strconv.Itoa(lamNm),
	})
}

func genMFPKP3(cid string, kp int) generator.Problem {
	// Kinetic shear viscosity eta = (1/3) * rho * <v> * lambda in microPa*s (10^-6 Pa*s).
	// rho in kg/m^3, <v> in m/s, lambda in nm (10^-9 m) => eta_Pa_s = (1/3) * rho * vAvg * lamNm * 1e-9
	// => eta_uPa_s = (1/3) * rho * vAvg * lamNm * 1e-3!
	rho := float64(limit(5, 30)) / 10.0
	vAvg := 10 * limit(30, 75)
	lamNm := limit(50, 200)
	etaMicro := (rho * float64(vAvg) * float64(lamNm) / 3.0) * 1e-3
	ans := fmtFloat2(etaMicro)
	q := fmt.Sprintf(
		"Um gás diluído tem densidade de massa %s kg/m³, velocidade molecular média %d m/s e caminho livre médio %d nm. Usando teoria cinética elementar $\\eta = \\frac{1}{3}\\rho \\langle v \\rangle \\lambda$, estime sua viscosidade de cisalhamento em $\\mu$Pa·s ($10^{-6}$ Pa·s). Arredonde para 2 casas decimais.",
		fmtClean(rho), vAvg, lamNm,
	)
	ex := fmt.Sprintf(
		"Calculando $\\eta = \\frac{1}{3}(%s)(%d)(%d \\times 10^{-9}) = %s \\times 10^{-6}$ Pa·s.",
		fmtClean(rho), vAvg, lamNm, ans,
	)
	return mkProblem(cid, "mfp_viscosity", kp, q, ans, ex, physMeta{
		unit:           "uPa*s",
		dimension:      "M L^-1 T^-1",
		signConvention: "viscosidade dinâmica positiva eta > 0 independente da pressão no regime diluído",
		coordinates:    "(rho, <v>, lambda)",
		modelValidity:  "teoria de transporte elementar de caminho livre médio para Kn << 1",
		limitingCase:   "rho * lambda = const torna eta independente de P a T fixo",
	}, map[string]string{
		"rho":   fmtClean(rho),
		"vavg":  strconv.Itoa(vAvg),
		"lamNm": strconv.Itoa(lamNm),
	})
}

// 34. thermo.kin.microstates_boltzmann

func genMicrostatesKP1(cid string, kp int) generator.Problem {
	// Binomial multiplicity Omega(N, k) = C(N, k) for N spin-1/2 dipoles with k spins up.
	n := limit(7, 18)
	k := limit(2, min(6, n-2))
	omega := chooseInt(n, k)
	ans := strconv.Itoa(omega)
	q := fmt.Sprintf(
		"Um paramagneto consiste em %d dipolos de spin-1/2 distinguíveis em campo magnético nulo. Qual é a multiplicidade $\\Omega(N, k) = \\binom{N}{k}$ do macroestado com exatamente %d spins apontando para cima?",
		n, k,
	)
	ex := fmt.Sprintf(
		"Escolher quais %d dos %d dipolos apontam para cima resulta em $\\Omega = \\binom{%d}{%d} = %s$.",
		k, n, n, k, ans,
	)
	return mkProblem(cid, "micro_spin_binom", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "contagem de microestados inteira positiva Omega >= 1",
		coordinates:    "(N, k)",
		modelValidity:  "spins de dois estados distinguíveis não interagentes",
		limitingCase:   "k = 0 ou k = N resulta em microestado único Omega = 1",
	}, map[string]string{
		"N": strconv.Itoa(n),
		"k": strconv.Itoa(k),
	})
}

func genMicrostatesKP2(cid string, kp int) generator.Problem {
	// Dimensionless Boltzmann entropy S / k_B = ln(Omega_A * Omega_B) for two independent subsystems.
	omA := limit(5, 60)
	omB := limit(5, 60)
	sOverK := math.Log(float64(omA) * float64(omB))
	ans := fmtFloat2(sOverK)
	q := fmt.Sprintf(
		"Dois subsistemas independentes têm multiplicidades de microestados acessíveis $\\Omega_A = %d$ e $\\Omega_B = %d$. Usando a fórmula de Boltzmann $S = k_B \\ln \\Omega$, calcule a entropia adimensional combinada $S_{AB} / k_B$. Arredonde para 2 casas decimais.",
		omA, omB,
	)
	ex := fmt.Sprintf(
		"As multiplicidades se multiplicam ($\\Omega_{AB} = %d \\times %d = %d$), então $S_{AB}/k_B = \\ln(%d) = %s$.",
		omA, omB, omA*omB, omA*omB, ans,
	)
	return mkProblem(cid, "micro_boltzmann_s", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "S/k_B = ln Omega >= 0 aditivo entre sistemas independentes",
		coordinates:    "(Omega_A, Omega_B)",
		modelValidity:  "sistema composto isolado com microestados igualmente prováveis",
		limitingCase:   "Omega = 1 resulta em S = 0",
	}, map[string]string{
		"omA": strconv.Itoa(omA),
		"omB": strconv.Itoa(omB),
	})
}

func genMicrostatesKP3(cid string, kp int) generator.Problem {
	// Einstein solid multiplicity Omega(N, q) = C(q + N - 1, q).
	n := limit(3, 12)
	qQuanta := limit(2, 7)
	// Keep binomial manageable
	for qQuanta+n-1 > 17 {
		qQuanta--
	}
	omega := chooseInt(qQuanta+n-1, qQuanta)
	ans := strconv.Itoa(omega)
	q := fmt.Sprintf(
		"Um sólido de Einstein tem %d osciladores harmônicos distinguíveis compartilhando %d quanta de energia indistinguíveis. Calcule sua multiplicidade de microestados $\\Omega(N, q) = \\binom{q + N - 1}{q}$.",
		n, qQuanta,
	)
	ex := fmt.Sprintf(
		"A contagem de estrelas-e-barras dá $\\Omega(%d, %d) = \\binom{%d}{%d} = %s$.",
		n, qQuanta, qQuanta+n-1, qQuanta, ans,
	)
	return mkProblem(cid, "micro_einstein_solid", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "multiplicidade de inteiro positivo Omega(N, q) >= 1",
		coordinates:    "(N, q)",
		modelValidity:  "modelo de Einstein de N osciladores harmônicos idênticos com espaçamento quântico igual",
		limitingCase:   "q = 0 dá estado fundamental único Omega = 1",
	}, map[string]string{
		"N": strconv.Itoa(n),
		"q": strconv.Itoa(qQuanta),
	})
}

// 35. thermo.kin.microcanonical

func genMicrocanonicalKP1(cid string, kp int) generator.Problem {
	// Semiclassical microstate count Sigma(E) = E / (hbar omega) for a 1D harmonic oscillator -> or ratio (E2/E1)^f for f oscillators!
	// Let's compute Sigma(E) = E / (hbar*omega) given E in meV and hbar*omega in meV, or ratio for N oscillators.
	// Wait: phase-space volume ratio Gamma(E2, V2) / Gamma(E1, V1) = (V2/V1)^N * (E2/E1)^(3N/2) for N monatomic atoms!
	// Or 1D harmonic oscillator phase-space ellipse area Gamma(E) = 2 pi E / omega (in 10^-34 J*s, or direct state count Sigma = E / (hbar omega)).
	// Let's use clean direct 1D oscillator semiclassical state count Sigma(E) = E / (h * f) = E_meV / hw_meV? Wait: that's just a division, maybe too simple.
	// Better: f-oscillator phase-space state count Sigma(E) = (E / hw)^f / f! for small f in [2..5] and E/hw in [4..18]!
	f := limit(2, 5)
	ratio := limit(4, 16)
	fact := 1
	for i := 2; i <= f; i++ {
		fact *= i
	}
	sigma := math.Pow(float64(ratio), float64(f)) / float64(fact)
	ans := fmtFloat2(sigma)
	q := fmt.Sprintf(
		"No limite semiclássico, uma coleção de %d osciladores harmônicos unidimensionais distinguíveis de frequência $\\omega$ tem contagem cumulativa de estados no espaço de fases $\\Sigma(E) = \\frac{1}{f!}\\left(\\frac{E}{\\hbar\\omega}\\right)^f$. Calcule $\\Sigma(E)$ quando $E/(\\hbar\\omega) = %d$. Arredonde para 2 casas decimais.",
		f, ratio,
	)
	ex := fmt.Sprintf(
		"Substituindo $f = %d$ e $E/(\\hbar\\omega) = %d$ obtém-se $\\Sigma(E) = \\frac{%d^{%d}}{%d!} = %s$.",
		f, ratio, ratio, f, f, ans,
	)
	return mkProblem(cid, "microcan_phase_vol", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "contagem semiclássica positiva no espaço de fases Gamma(E) / h^f",
		coordinates:    "(E, f)",
		modelValidity:  "regime semiclássico de alta energia E >> f hbar omega",
		limitingCase:   "f = 1 recupera a área da elipse do oscilador 1D / h = E / (hbar omega)",
	}, map[string]string{
		"f":     strconv.Itoa(f),
		"ratio": strconv.Itoa(ratio),
	})
}

func genMicrocanonicalKP2(cid string, kp int) generator.Problem {
	// Microcanonical temperature: Omega(E) = C * E^alpha => k_B T = E / alpha (in eV or meV).
	alpha := limit(12, 95)
	eMeV := 10 * limit(10, 80) // meV
	kBT := float64(eMeV) / float64(alpha)
	ans := fmtFloat2(kBT)
	q := fmt.Sprintf(
		"Um sistema isolado tem multiplicidade microcanônica $\\Omega(E) = C E^{%d}$. Usando $\\frac{1}{k_B T} = \\frac{\\partial \\ln \\Omega}{\\partial E}$, calcule a energia térmica $k_B T$ em meV quando a energia total é $E = %d$ meV. Arredonde para 2 casas decimais.",
		alpha, eMeV,
	)
	ex := fmt.Sprintf(
		"Diferenciando $\\ln \\Omega = \\ln C + %d \\ln E$ obtém-se $\\frac{1}{k_B T} = \\frac{%d}{E}$, logo $k_B T = \\frac{%d}{%d} = %s$ meV.",
		alpha, alpha, eMeV, alpha, ans,
	)
	return mkProblem(cid, "microcan_temp", kp, q, ans, ex, physMeta{
		unit:           "meV",
		dimension:      "M L^2 T^-2",
		signConvention: "1/(k_B T) = d(ln Omega)/dE > 0 para Omega de lei de potência ilimitado",
		coordinates:    "(E, alpha)",
		modelValidity:  "densidade de estados microcanônica de lei de potência em escala termodinâmica",
		limitingCase:   "gás ideal alpha = 3N/2 dá E = (3/2) N k_B T",
	}, map[string]string{
		"alpha": strconv.Itoa(alpha),
		"E":     strconv.Itoa(eMeV),
	})
}

func genMicrocanonicalKP3(cid string, kp int) generator.Problem {
	// Joint multiplicity maximization: Omega_1 ~ E_1^a1, Omega_2 ~ E_2^a2 => E1 = E_tot * a1 / (a1 + a2).
	a1 := limit(10, 60)
	a2 := limit(10, 60)
	eTot := 20 * limit(15, 80) // J
	e1 := float64(eTot) * float64(a1) / float64(a1+a2)
	ans := fmtFloat2(e1)
	q := fmt.Sprintf(
		"Dois subsistemas isolados com multiplicidades $\\Omega_1 \\propto E_1^{%d}$ e $\\Omega_2 \\propto E_2^{%d}$ são colocados em contato térmico com energia total fixa $E_{\\text{tot}} = %d$ J. Maximizando $\\Omega_1(E_1)\\Omega_2(E_{\\text{tot}} - E_1)$, encontre a energia de equilíbrio $E_1$ em J. Arredonde para 2 casas decimais.",
		a1, a2, eTot,
	)
	ex := fmt.Sprintf(
		"Igualando $\\frac{%d}{E_1} = \\frac{%d}{E_{\\text{tot}} - E_1}$ obtém-se $E_1 = %d \\times \\frac{%d}{%d + %d} = %s$ J.",
		a1, a2, eTot, a1, a1, a2, ans,
	)
	return mkProblem(cid, "microcan_eq_split", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "E_1 + E_2 = E_tot > 0 maximizando a multiplicidade conjunta",
		coordinates:    "(E_1, E_2)",
		modelValidity:  "subsistemas isolados fracamente acoplados em equilíbrio microcanônico",
		limitingCase:   "a1 = a2 divide a energia igualmente",
	}, map[string]string{
		"a1":   strconv.Itoa(a1),
		"a2":   strconv.Itoa(a2),
		"Etot": strconv.Itoa(eTot),
	})
}

// 36. thermo.kin.canonical_boltzmann

func genCanonicalKP1(cid string, kp int) generator.Problem {
	// Boltzmann probability ratio P2 / P1 = exp(-DeltaE / k_B T) given DeltaE in meV and k_B T in meV.
	dE := limit(5, 80)   // meV
	kBT := limit(10, 60) // meV
	ratio := math.Exp(-float64(dE) / float64(kBT))
	ans := fmtFloat2(ratio)
	q := fmt.Sprintf(
		"Dois microestados não degenerados de um sistema canônico diferem em energia por $\\Delta E = %d$ meV na energia térmica $k_B T = %d$ meV. Calcule a razão de probabilidade de Boltzmann $P_2 / P_1 = e^{-\\Delta E / (k_B T)}$. Arredonde para 2 casas decimais.",
		dE, kBT,
	)
	ex := fmt.Sprintf(
		"Substituindo obtém-se $P_2 / P_1 = e^{-%d/%d} = %s$.",
		dE, kBT, ans,
	)
	return mkProblem(cid, "canon_boltzmann_ratio", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "0 < P_2 / P_1 < 1 para E_2 > E_1 e T > 0",
		coordinates:    "(Delta E, k_B T)",
		modelValidity:  "equilíbrio canônico com banho térmico a temperatura positiva T",
		limitingCase:   "k_B T >> Delta E dá P_2 / P_1 -> 1; T -> 0 dá 0",
	}, map[string]string{
		"dE":  strconv.Itoa(dE),
		"kBT": strconv.Itoa(kBT),
	})
}

func genCanonicalKP2(cid string, kp int) generator.Problem {
	// Two-level system mean energy <E> = Delta / (exp(Delta / k_B T) + 1) in meV.
	delta := limit(10, 90) // meV
	kBT := limit(10, 75)   // meV
	meanE := float64(delta) / (math.Exp(float64(delta)/float64(kBT)) + 1.0)
	ans := fmtFloat2(meanE)
	q := fmt.Sprintf(
		"Um sistema canônico de dois níveis tem energias não degeneradas 0 e $\\Delta = %d$ meV na energia térmica $k_B T = %d$ meV. Calcule sua energia média $\\langle E \\rangle = \\frac{\\Delta}{e^{\\Delta/(k_B T)} + 1}$ em meV. Arredonde para 2 casas decimais.",
		delta, kBT,
	)
	ex := fmt.Sprintf(
		"Calculando $\\langle E \\rangle = \\frac{%d}{e^{%d/%d} + 1} = %s$ meV.",
		delta, delta, kBT, ans,
	)
	return mkProblem(cid, "canon_two_level_e", kp, q, ans, ex, physMeta{
		unit:           "meV",
		dimension:      "M L^2 T^-2",
		signConvention: "0 < <E> < Delta/2 para T > 0",
		coordinates:    "(Delta, k_B T)",
		modelValidity:  "sistema canônico de dois estados não degenerados",
		limitingCase:   "T -> infinito dá <E> -> Delta / 2; T -> 0 dá 0",
	}, map[string]string{
		"Delta": strconv.Itoa(delta),
		"kBT":   strconv.Itoa(kBT),
	})
}

func genCanonicalKP3(cid string, kp int) generator.Problem {
	// Degenerate level excited probability P(E2) = g2 exp(-dE/kBT) / (g1 + g2 exp(-dE/kBT)).
	g1 := limit(1, 4)
	g2 := limit(2, 9)
	dE := limit(8, 70)
	kBT := limit(12, 65)
	w2 := float64(g2) * math.Exp(-float64(dE)/float64(kBT))
	p2 := w2 / (float64(g1) + w2)
	ans := fmtFloat2(p2)
	q := fmt.Sprintf(
		"Um átomo tem um nível fundamental ($E_1 = 0$, degenerescência $g_1 = %d$) e um nível excitado ($E_2 = %d$ meV, degenerescência $g_2 = %d$). Na energia térmica $k_B T = %d$ meV, encontre a probabilidade canônica $P(E_2)$ de ocupar o nível excitado. Arredonde para 2 casas decimais.",
		g1, dE, g2, kBT,
	)
	ex := fmt.Sprintf(
		"Com $Z = %d + %d e^{-%d/%d}$, a probabilidade do nível excitado é $P(E_2) = \\frac{%d e^{-%d/%d}}{Z} = %s$.",
		g1, g2, dE, kBT, g2, dE, kBT, ans,
	)
	return mkProblem(cid, "canon_degen_prob", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "0 < P(E_2) < g_2 / (g_1 + g_2) < 1",
		coordinates:    "(g_1, g_2, E_2, k_B T)",
		modelValidity:  "sistema canônico de dois níveis com degenerescências de nível",
		limitingCase:   "T -> infinito dá P(E_2) -> g_2 / (g_1 + g_2)",
	}, map[string]string{
		"g1":  strconv.Itoa(g1),
		"g2":  strconv.Itoa(g2),
		"dE":  strconv.Itoa(dE),
		"kBT": strconv.Itoa(kBT),
	})
}

// 37. thermo.kin.partition_function

func genPartitionKP1(cid string, kp int) generator.Problem {
	// Helmholtz free energy F = -k_B T ln Z for a 3-level system (0, E1, E2) in meV.
	e1 := limit(10, 45)
	e2 := e1 + limit(10, 50)
	kBT := limit(15, 65)
	z := 1.0 + math.Exp(-float64(e1)/float64(kBT)) + math.Exp(-float64(e2)/float64(kBT))
	fVal := -float64(kBT) * math.Log(z)
	ans := fmtFloat2(fVal)
	q := fmt.Sprintf(
		"Um sistema canônico tem três níveis não degenerados em 0, %d meV e %d meV em equilíbrio a $k_B T = %d$ meV. Calcule sua energia livre de Helmholtz $F = -k_B T \\ln Z$ em meV. Arredonde para 2 casas decimais.",
		e1, e2, kBT,
	)
	ex := fmt.Sprintf(
		"Primeiro $Z = 1 + e^{-%d/%d} + e^{-%d/%d} = %s$; depois $F = -(%d)\\ln Z = %s$ meV.",
		e1, kBT, e2, kBT, fmtFloat2(z), kBT, ans,
	)
	return mkProblem(cid, "part_func_f", kp, q, ans, ex, physMeta{
		unit:           "meV",
		dimension:      "M L^2 T^-2",
		signConvention: "F = -k_B T ln Z < 0 quando a energia do estado fundamental é 0 e Z > 1",
		coordinates:    "(E_1, E_2, k_B T)",
		modelValidity:  "conjunto canônico discreto de 3 níveis",
		limitingCase:   "T -> 0 dá Z -> 1 e F -> 0",
	}, map[string]string{
		"E1":  strconv.Itoa(e1),
		"E2":  strconv.Itoa(e2),
		"kBT": strconv.Itoa(kBT),
	})
}

func genPartitionKP2(cid string, kp int) generator.Problem {
	// Quantum harmonic oscillator mean energy U = hw * (1/2 + 1/(exp(hw/kBT) - 1)) in meV.
	hw := limit(12, 85)  // meV
	kBT := limit(12, 95) // meV
	uVal := float64(hw) * (0.5 + 1.0/(math.Exp(float64(hw)/float64(kBT))-1.0))
	ans := fmtFloat2(uVal)
	q := fmt.Sprintf(
		"Um oscilador harmônico quântico unidimensional tem espaçamento entre níveis $\\hbar\\omega = %d$ meV à energia térmica $k_B T = %d$ meV. Usando $U = -\\partial(\\ln Z)/\\partial\\beta = \\hbar\\omega\\left(\\frac{1}{2} + \\frac{1}{e^{\\hbar\\omega/(k_B T)} - 1}\\right)$, encontre sua energia média $U$ em meV. Arredonde para 2 casas decimais.",
		hw, kBT,
	)
	ex := fmt.Sprintf(
		"Substituindo, obtém-se $U = %d\\left(0.5 + \\frac{1}{e^{%d/%d} - 1}\\right) = %s$ meV.",
		hw, hw, kBT, ans,
	)
	return mkProblem(cid, "part_func_qho_u", kp, q, ans, ex, physMeta{
		unit:           "meV",
		dimension:      "M L^2 T^-2",
		signConvention: "U >= (1/2) hbar omega (piso da energia de ponto zero)",
		coordinates:    "(hbar omega, k_B T)",
		modelValidity:  "oscilador harmônico quântico único em equilíbrio canônico",
		limitingCase:   "k_B T >> hbar omega recupera o clássico U -> k_B T; T -> 0 dá (1/2) hbar omega",
	}, map[string]string{
		"hw":  strconv.Itoa(hw),
		"kBT": strconv.Itoa(kBT),
	})
}

func genPartitionKP3(cid string, kp int) generator.Problem {
	// Factorization of Z for N distinguishable subsystems: F_N = -N k_B T ln Z_1 in J (or meV).
	nSys := limit(4, 35)
	z1 := float64(limit(15, 85)) / 10.0 // 1.5 to 8.5
	kBT := limit(10, 50)                // meV
	fTot := -float64(nSys*kBT) * math.Log(z1)
	ans := fmtFloat2(fTot)
	q := fmt.Sprintf(
		"Um cristal contém %d sítios de rede distinguíveis e independentes, cada um com função de partição de sítio único $Z_1 = %s$ a $k_B T = %d$ meV. Usando $Z_N = Z_1^N$, calcule a energia livre de Helmholtz total $F_N = -k_B T \\ln Z_N$ em meV. Arredonde para 2 casas decimais.",
		nSys, fmtClean(z1), kBT,
	)
	ex := fmt.Sprintf(
		"Como $\\ln Z_N = N\\ln Z_1$, $F_N = -%d(%d)\\ln(%s) = %s$ meV.",
		nSys, kBT, fmtClean(z1), ans,
	)
	return mkProblem(cid, "part_func_factor", kp, q, ans, ex, physMeta{
		unit:           "meV",
		dimension:      "M L^2 T^-2",
		signConvention: "F_N extensivo = N F_1 para sítios distinguíveis e independentes",
		coordinates:    "(N, Z_1, k_B T)",
		modelValidity:  "sítios de rede distinguíveis e não interagentes",
		limitingCase:   "Z_1 = 1 dá F_N = 0",
	}, map[string]string{
		"N":   strconv.Itoa(nSys),
		"Z1":  fmtClean(z1),
		"kBT": strconv.Itoa(kBT),
	})
}

// 38. thermo.kin.energy_fluctuations

func genEnergyFluctKP1(cid string, kp int) generator.Problem {
	// Dimensionless RMS energy fluctuation sigma_E / (k_B T) = sqrt(C_V / k_B), or sigma_E in units of 10^-18 J.
	// Wait: sigma_E = T * sqrt(k_B * C_V). To avoid messy 10^-23, express C_V in units of k_B and k_B T in meV:
	// sigma_E = (k_B T) * sqrt(C_V / k_B)! Clean and exact!
	cvOverK := limit(16, 400) // C_V / k_B
	kBT := limit(10, 60)      // meV
	sigmaE := float64(kBT) * math.Sqrt(float64(cvOverK))
	ans := fmtFloat2(sigmaE)
	q := fmt.Sprintf(
		"Um sistema canônico em nanoescala tem capacidade térmica adimensional $C_V / k_B = %d$ à energia térmica $k_B T = %d$ meV. Usando $\\sigma_E^2 = k_B T^2 C_V$, calcule a flutuação de energia quadrática média $\\sigma_E$ em meV. Arredonde para 2 casas decimais.",
		cvOverK, kBT,
	)
	ex := fmt.Sprintf(
		"Escrevendo $\\sigma_E = (k_B T)\\sqrt{C_V / k_B} = %d\\sqrt{%d} = %s$ meV.",
		kBT, cvOverK, ans,
	)
	return mkProblem(cid, "fluct_sigma_e", kp, q, ans, ex, physMeta{
		unit:           "meV",
		dimension:      "M L^2 T^-2",
		signConvention: "sigma_E = sqrt(<(Delta E)^2>) >= 0",
		coordinates:    "(C_V / k_B, k_B T)",
		modelValidity:  "teorema de flutuação-dissipação canônico",
		limitingCase:   "C_V -> 0 elimina as flutuações de energia",
	}, map[string]string{
		"CVk": strconv.Itoa(cvOverK),
		"kBT": strconv.Itoa(kBT),
	})
}

func genEnergyFluctKP2(cid string, kp int) generator.Problem {
	// Relative fluctuation sigma_E / U = sqrt(2 / (f * N)) in percent for N particles with f quadratic degrees of freedom.
	f := pickInt([]int{3, 5, 6, 7})
	n := 25 * limit(4, 80) // 100 to 2000 particles
	relPct := 100.0 * math.Sqrt(2.0/float64(f*n))
	ans := fmtFloat2(relPct)
	q := fmt.Sprintf(
		"Um gás ideal canônico de %d moléculas, cada uma com %d graus de liberdade quadráticos ativos ($U = \\frac{f}{2}Nk_B T$, $C_V = \\frac{f}{2}Nk_B$), entra em equilíbrio com um banho. Encontre a flutuação relativa de energia $\\sigma_E / U$ expressa como porcentagem. Arredonde para 2 casas decimais.",
		n, f,
	)
	ex := fmt.Sprintf(
		"Usando $\\frac{\\sigma_E}{U} = \\sqrt{\\frac{2}{fN}} = \\sqrt{\\frac{2}{%d \\times %d}}$, multiplicando por 100 obtém-se %s%%.",
		f, n, ans,
	)
	return mkProblem(cid, "fluct_rel_pct", kp, q, ans, ex, physMeta{
		unit:           "%",
		dimension:      "1",
		signConvention: "desvio padrão relativo positivo sigma_E / U",
		coordinates:    "(N, f)",
		modelValidity:  "gás ideal canônico com graus de liberdade ativos constantes",
		limitingCase:   "N -> infinito leva sigma_E / U -> 0 como N^(-1/2)",
	}, map[string]string{
		"N": strconv.Itoa(n),
		"f": strconv.Itoa(f),
	})
}

func genEnergyFluctKP3(cid string, kp int) generator.Problem {
	// Two-level Schottky dimensionless heat capacity C_V / k_B = x^2 * e^x / (e^x + 1)^2 where x = Delta / k_B T.
	delta := limit(10, 80)
	kBT := limit(12, 70)
	x := float64(delta) / float64(kBT)
	exVal := math.Exp(x)
	cvOverK := x * x * exVal / ((exVal + 1.0) * (exVal + 1.0))
	ans := fmtFloat2(cvOverK)
	q := fmt.Sprintf(
		"Um sistema canônico de dois níveis tem gap de energia $\\Delta = %d$ meV à energia térmica $k_B T = %d$ meV. Usando a fórmula de Schottky $C_V / k_B = x^2 e^x / (e^x + 1)^2$ com $x = \\Delta/(k_B T)$, calcule $C_V / k_B$. Arredonde para 2 casas decimais.",
		delta, kBT,
	)
	ex := fmt.Sprintf(
		"Com $x = %d/%d = %s$, $C_V / k_B = \\frac{x^2 e^x}{(e^x + 1)^2} = %s$.",
		delta, kBT, fmtFloat2(x), ans,
	)
	return mkProblem(cid, "fluct_schottky_cv", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "0 <= C_V / k_B <= 0.4392 para uma única unidade de dois níveis",
		coordinates:    "(Delta, k_B T)",
		modelValidity:  "sistema canônico de dois estados não degenerados",
		limitingCase:   "x -> 0 ou x -> infinito leva C_V -> 0",
	}, map[string]string{
		"Delta": strconv.Itoa(delta),
		"kBT":   strconv.Itoa(kBT),
	})
}

// 39. thermo.kin.grand_canonical

func genGrandCanKP1(cid string, kp int) generator.Problem {
	// Single-site grand partition function Xi = 1 + g * exp(-(eps - mu)/kBT) for a site with g internal orientations.
	g := limit(1, 6)
	diff := limit(-30, 45) // eps - mu in meV
	kBT := limit(15, 65)   // meV
	xi := 1.0 + float64(g)*math.Exp(-float64(diff)/float64(kBT))
	ans := fmtFloat2(xi)
	q := fmt.Sprintf(
		"Um sítio de adsorção pode estar vazio ($N = 0$, $E = 0$) ou conter uma molécula em %d orientações degeneradas à energia $\\varepsilon$ com $\\varepsilon - \\mu = %d$ meV e $k_B T = %d$ meV. Calcule sua função de partição grand-canônica $\\Xi = 1 + g e^{-(\\varepsilon - \\mu)/(k_B T)}$. Arredonde para 2 casas decimais.",
		g, diff, kBT,
	)
	ex := fmt.Sprintf(
		"Substituindo, obtém-se $\\Xi = 1 + %d e^{-(%d)/%d} = %s$.",
		g, diff, kBT, ans,
	)
	return mkProblem(cid, "grand_can_xi", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "Xi > 1 para pesos de Gibbs positivos",
		coordinates:    "(g, eps - mu, k_B T)",
		modelValidity:  "sítio único comportando no máximo uma partícula em banho grão-canônico",
		limitingCase:   "mu -> -infinito dá Xi -> 1 (sítio vazio)",
	}, map[string]string{
		"g":    strconv.Itoa(g),
		"diff": strconv.Itoa(diff),
		"kBT":  strconv.Itoa(kBT),
	})
}

func genGrandCanKP2(cid string, kp int) generator.Problem {
	// Langmuir mean occupancy <n> = 1 / (1 + exp((eps - mu) / kBT)) and grand potential Omega_G = -kBT ln(1 + exp(-(eps-mu)/kBT)).
	// Let's ask for mean occupancy <n> in [0, 1] (or total adsorbed molecules N_ads = M * <n> on M sites for high variety!).
	mSites := 10 * limit(5, 40) // 50 to 400 sites
	diff := limit(-35, 35)      // eps - mu in meV
	kBT := limit(15, 65)
	occ := 1.0 / (1.0 + math.Exp(float64(diff)/float64(kBT)))
	nMean := float64(mSites) * occ
	ans := fmtFloat2(nMean)
	q := fmt.Sprintf(
		"Uma superfície catalítica tem %d sítios de ligação independentes, cada um comportando 0 ou 1 molécula de gás com $\\varepsilon - \\mu = %d$ meV a $k_B T = %d$ meV. Usando a isoterma de Langmuir $\\langle n \\rangle = [1 + e^{(\\varepsilon - \\mu)/(k_B T)}]^{-1}$, encontre o número médio de moléculas adsorvidas $\\langle N \\rangle$. Arredonde para 2 casas decimais.",
		mSites, diff, kBT,
	)
	ex := fmt.Sprintf(
		"A ocupação por sítio é $\\theta = \\frac{1}{1 + e^{(%d)/%d}}$, dando $\\langle N \\rangle = %d\\theta = %s$.",
		diff, kBT, mSites, ans,
	)
	return mkProblem(cid, "grand_can_langmuir", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "0 < <N> < M para M sítios de ocupação única",
		coordinates:    "(M, eps - mu, k_B T)",
		modelValidity:  "sítios de adsorção de Langmuir sem interação em equilíbrio grão-canônico",
		limitingCase:   "eps = mu dá exatamente meia-ocupação <N> = M / 2",
	}, map[string]string{
		"M":    strconv.Itoa(mSites),
		"diff": strconv.Itoa(diff),
		"kBT":  strconv.Itoa(kBT),
	})
}

func genGrandCanKP3(cid string, kp int) generator.Problem {
	// Particle number fluctuation sigma_N / <N> = sqrt(n k_B T kappa_T / <N>) -> or Bernoulli variance M * theta * (1 - theta) on M sites.
	// Let's compute compressibility-linked variance <(Delta N)^2> = <N> * (P_ideal / P_real) or directly for a fluid:
	// Given <N>, number density n = <N>/V, T, and dimensionless ratio (n k_B T kappa_T) = chi_T: sigma_N = sqrt(<N> * chi_T).
	nMean := 100 * limit(4, 50)          // 400 to 5000
	chiT := float64(limit(5, 45)) / 10.0 // 0.5 to 4.5 (1.0 for ideal gas)
	sigmaN := math.Sqrt(float64(nMean) * chiT)
	ans := fmtFloat2(sigmaN)
	q := fmt.Sprintf(
		"Um subvolume de fluido aberto em equilíbrio grão-canônico contém em média $\\langle N \\rangle = %d$ partículas e tem fator de compressibilidade adimensional $n k_B T \\kappa_T = %s$. Usando $\\sigma_N^2 = \\langle N \\rangle (n k_B T \\kappa_T)$, encontre a flutuação quadrática média do número de partículas $\\sigma_N$. Arredonde para 2 casas decimais.",
		nMean, fmtClean(chiT),
	)
	ex := fmt.Sprintf(
		"Calculando $\\sigma_N = \\sqrt{%d \\times %s} = %s$.",
		nMean, fmtClean(chiT), ans,
	)
	return mkProblem(cid, "grand_can_fluct_n", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "sigma_N = sqrt(<(Delta N)^2>) > 0",
		coordinates:    "(<N>, n k_B T kappa_T)",
		modelValidity:  "relação flutuação-compressibilidade grão-canônica longe da divergência crítica",
		limitingCase:   "gás ideal tem n k_B T kappa_T = 1 dando Poisson sigma_N = sqrt(<N>)",
	}, map[string]string{
		"Nmean": strconv.Itoa(nMean),
		"chiT":  fmtClean(chiT),
	})
}

// 40. thermo.kin.sackur_tetrode

func genSackurTetrodeKP1(cid string, kp int) generator.Problem {
	// Thermal de Broglie wavelength scaling: lambda_T2 = lambda_T1 * sqrt((m1 T1) / (m2 T2)) in pm.
	lam1 := limit(15, 95)    // pm
	m1 := limit(2, 40)       // amu
	m2 := limit(2, 40)       // amu
	t1 := 10 * limit(15, 45) // K
	t2 := 10 * limit(15, 60) // K
	for m1 == m2 && t1 == t2 {
		t2 += 20
	}
	lam2 := float64(lam1) * math.Sqrt(float64(m1*t1)/float64(m2*t2))
	ans := fmtFloat2(lam2)
	q := fmt.Sprintf(
		"Átomos de massa %d u a %d K têm comprimento de onda térmico de de Broglie $\\lambda_T = %d$ pm. Usando $\\lambda_T = h/\\sqrt{2\\pi m k_B T}$, encontre $\\lambda_T$ em pm para átomos de massa %d u a %d K. Arredonde para 2 casas decimais.",
		m1, t1, lam1, m2, t2,
	)
	ex := fmt.Sprintf(
		"Como $\\lambda_T \\propto (mT)^{-1/2}$, $\\lambda_{T,2} = %d\\sqrt{\\frac{%d \\times %d}{%d \\times %d}} = %s$ pm.",
		lam1, m1, t1, m2, t2, ans,
	)
	return mkProblem(cid, "st_de_broglie_scale", kp, q, ans, ex, physMeta{
		unit:           "pm",
		dimension:      "L",
		signConvention: "comprimento de onda térmico positivo lambda_T > 0",
		coordinates:    "(m, T)",
		modelValidity:  "gás ideal monoatômico não relativístico",
		limitingCase:   "T -> infinito leva lambda_T -> 0 (limite clássico de partícula pontual)",
	}, map[string]string{
		"lam1": strconv.Itoa(lam1),
		"m1":   strconv.Itoa(m1),
		"T1":   strconv.Itoa(t1),
		"m2":   strconv.Itoa(m2),
		"T2":   strconv.Itoa(t2),
	})
}

func genSackurTetrodeKP2(cid string, kp int) generator.Problem {
	// Sackur-Tetrode molar entropy S_m = R * [ln(v / lambda_T^3) + 5/2] given dimensionless X = ln(V / (N lambda_T^3)) or direct ratio R_q = n_Q / n.
	// Let's give n_Q / n = V / (N * lambda_T^3) as c * 10^k (with c in [1.0..9.5], k in [4..10]) and find S_m in J/(mol*K).
	c := float64(limit(10, 95)) / 10.0
	kPow := limit(4, 10)
	ratio := c * math.Pow(10.0, float64(kPow))
	sM := gasR * (math.Log(ratio) + 2.5)
	ans := fmtFloat2(sM)
	q := fmt.Sprintf(
		"Um gás ideal monoatômico diluído tem razão de concentração quântica para real $V / (N\\lambda_T^3) = %s \\times 10^{%d}$. Usando a equação de Sackur-Tetrode $S_m = R[\\ln(V/(N\\lambda_T^3)) + 5/2]$ com $R = 8.314$ J/(mol·K), encontre sua entropia molar em J/(mol·K). Arredonde para 2 casas decimais.",
		fmtClean(c), kPow,
	)
	ex := fmt.Sprintf(
		"Calculando $\\ln(%s \\times 10^{%d}) + 2.5$ e multiplicando por 8.314 dá $S_m = %s$ J/(mol·K).",
		fmtClean(c), kPow, ans,
	)
	return mkProblem(cid, "st_molar_entropy", kp, q, ans, ex, physMeta{
		unit:           "J/(mol*K)",
		dimension:      "M L^2 T^-2 N^-1 Theta^-1",
		signConvention: "entropia absoluta extensiva positiva no regime clássico diluído",
		coordinates:    "(V / (N lambda_T^3))",
		modelValidity:  "gás ideal monoatômico clássico diluído (n lambda_T^3 << 1)",
		limitingCase:   "n lambda_T^3 -> e^(5/2) sinaliza colapso do Sackur-Tetrode clássico",
	}, map[string]string{
		"c":    fmtClean(c),
		"kPow": strconv.Itoa(kPow),
	})
}

func genSackurTetrodeKP3(cid string, kp int) generator.Problem {
	// Classical ideal-gas chemical potential mu / (k_B T) = ln(n * lambda_T^3) = -ln(n_Q / n), or mu in meV given k_B T.
	c := float64(limit(10, 95)) / 10.0
	kPow := limit(3, 9)  // n * lambda_T^3 = c * 10^(-kPow) << 1
	kBT := limit(15, 55) // meV
	muVal := float64(kBT) * math.Log(c*math.Pow(10.0, -float64(kPow)))
	ans := fmtFloat2(muVal)
	q := fmt.Sprintf(
		"Um gás ideal monoatômico clássico a $k_B T = %d$ meV tem parâmetro de degenerescência $n\\lambda_T^3 = %s \\times 10^{-%d}$. Usando $\\mu = k_B T \\ln(n\\lambda_T^3)$, calcule seu potencial químico $\\mu$ em meV. Arredonde para 2 casas decimais.",
		kBT, fmtClean(c), kPow,
	)
	ex := fmt.Sprintf(
		"Calculando $\\mu = (%d)\\ln(%s \\times 10^{-%d}) = %s$ meV (negativo, como exigido no regime clássico diluído).",
		kBT, fmtClean(c), kPow, ans,
	)
	return mkProblem(cid, "st_chem_potential", kp, q, ans, ex, physMeta{
		unit:           "meV",
		dimension:      "M L^2 T^-2",
		signConvention: "mu < 0 no gás clássico diluído onde n lambda_T^3 << 1",
		coordinates:    "(k_B T, n lambda_T^3)",
		modelValidity:  "gás clássico diluído de partículas indistinguíveis com fator de Gibbs 1/N!",
		limitingCase:   "n lambda_T^3 -> 0 leva mu -> -infinito",
	}, map[string]string{
		"kBT":  strconv.Itoa(kBT),
		"c":    fmtClean(c),
		"kPow": strconv.Itoa(kPow),
	})
}
