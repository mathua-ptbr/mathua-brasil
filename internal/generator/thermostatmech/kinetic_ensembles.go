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
		"An ideal gas has mass density %s kg/m³ and root-mean-square molecular speed %d m/s. Using the kinetic pressure relation $P = \\frac{1}{3}\\rho v_{\\text{rms}}^2$, find the gas pressure in kPa. Round to 2 decimal places.",
		fmtClean(rho), vRms,
	)
	ex := fmt.Sprintf(
		"Substituting gives $P = \\frac{1}{3}(%s)(%d^2) / 1000 = %s$ kPa.",
		fmtClean(rho), vRms, ans,
	)
	return mkProblem(cid, "kin_pressure_rho_vrms", kp, q, ans, ex, physMeta{
		unit:           "kPa",
		dimension:      "M L^-1 T^-2",
		signConvention: "positive isotropic kinetic pressure P > 0",
		coordinates:    "(rho, v_rms)",
		modelValidity:  "dilute isotropic ideal gas undergoing elastic wall collisions",
		limitingCase:   "v_rms -> 0 sends kinetic pressure P -> 0",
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
		"Find the total translational kinetic energy $U_{\\text{tr}} = \\frac{3}{2}nRT$ in kJ of %d mol of an ideal gas at %d K. Use $R = 8.314$ J/(mol·K) and round to 2 decimal places.",
		n, tK,
	)
	ex := fmt.Sprintf(
		"Evaluating $U_{\\text{tr}} = 1.5 \\times %d \\times 8.314 \\times %d / 1000 = %s$ kJ.",
		n, tK, ans,
	)
	return mkProblem(cid, "kin_trans_energy", kp, q, ans, ex, physMeta{
		unit:           "kJ",
		dimension:      "M L^2 T^-2",
		signConvention: "positive translational kinetic energy U_tr > 0",
		coordinates:    "(n, T)",
		modelValidity:  "classical ideal gas in 3D thermal equilibrium",
		limitingCase:   "T -> 0 sends classical translational energy to 0",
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
		"Calculate the root-mean-square speed $v_{\\text{rms}} = \\sqrt{3RT/M}$ in m/s for ideal gas molecules of molar mass %d g/mol at %d K. Use $R = 8.314$ J/(mol·K) and round to 2 decimal places.",
		mG, tK,
	)
	ex := fmt.Sprintf(
		"Converting $M = %s$ kg/mol gives $v_{\\text{rms}} = \\sqrt{\\frac{3(8.314)(%d)}{%s}} = %s$ m/s.",
		fmtClean(float64(mG)/1000.0), tK, fmtClean(float64(mG)/1000.0), ans,
	)
	return mkProblem(cid, "kin_vrms", kp, q, ans, ex, physMeta{
		unit:           "m/s",
		dimension:      "L T^-1",
		signConvention: "positive molecular speed v_rms > 0",
		coordinates:    "(M, T)",
		modelValidity:  "non-relativistic classical ideal gas",
		limitingCase:   "heavier molar mass M reduces v_rms as M^(-1/2)",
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
		"An ideal gas of molar mass %d g/mol is in thermal equilibrium at %d K. Using $R = 8.314$ J/(mol·K), find its most probable speed $v_p = \\sqrt{2RT/M}$ in m/s. Round to 2 decimal places.",
		mG, tK,
	)
	ex := fmt.Sprintf(
		"With $M = %s$ kg/mol, $v_p = \\sqrt{\\frac{2(8.314)(%d)}{%s}} = %s$ m/s.",
		fmtClean(float64(mG)/1000.0), tK, fmtClean(float64(mG)/1000.0), ans,
	)
	return mkProblem(cid, "mb_vp", kp, q, ans, ex, physMeta{
		unit:           "m/s",
		dimension:      "L T^-1",
		signConvention: "positive speed peak v_p < <v> < v_rms",
		coordinates:    "(M, T)",
		modelValidity:  "3D Maxwell-Boltzmann classical ideal gas",
		limitingCase:   "T -> 0 collapses v_p -> 0",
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
		"A classical ideal gas has most probable speed $v_p = %d$ m/s at %d K. Using $\\langle v \\rangle / v_p = 2/\\sqrt{\\pi}$ and $v \\propto \\sqrt{T}$, find its mean speed $\\langle v \\rangle$ in m/s when heated or cooled to %d K. Round to 2 decimal places.",
		vP1, t1, t2,
	)
	ex := fmt.Sprintf(
		"Scaling $v_p$ by $\\sqrt{%d/%d}$ and multiplying by $2/\\sqrt{\\pi}$ yields $\\langle v \\rangle = %s$ m/s.",
		t2, t1, ans,
	)
	return mkProblem(cid, "mb_vavg_scale", kp, q, ans, ex, physMeta{
		unit:           "m/s",
		dimension:      "L T^-1",
		signConvention: "positive mean speed <v> = (2/sqrt(pi)) v_p",
		coordinates:    "(v_p, T_1, T_2)",
		modelValidity:  "Maxwell-Boltzmann gas at fixed molar mass",
		limitingCase:   "T2 = T1 recovers <v> = 1.1284 v_p",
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
		"In a 3D Maxwell-Boltzmann speed distribution with most probable speed $v_p = %d$ m/s, find the relative probability density ratio $f(v)/f(v_p) = (v/v_p)^2 e^{1 - (v/v_p)^2}$ at speed $v = %d$ m/s. Round to 2 decimal places.",
		vP, v,
	)
	ex := fmt.Sprintf(
		"With $u = v/v_p = %d/%d = %s$, $f(v)/f(v_p) = u^2 e^{1 - u^2} = %s$.",
		v, vP, fmtClean(u), ans,
	)
	return mkProblem(cid, "mb_density_ratio", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "0 < f(v)/f(v_p) <= 1 with maximum 1 at v = v_p",
		coordinates:    "(v, v_p)",
		modelValidity:  "3D Maxwell-Boltzmann speed density",
		limitingCase:   "v -> 0 or v -> infinity gives f(v)/f(v_p) -> 0",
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
		"A hard-sphere gas has number density $n = %s \\times 10^{25}$ m⁻³ and molecular diameter $d = %s \\times 10^{-10}$ m. Compute its mean free path $\\lambda = 1 / (\\sqrt{2}\\,n\\pi d^2)$ in nm. Round to 2 decimal places.",
		fmtClean(n25), fmtClean(dA),
	)
	ex := fmt.Sprintf(
		"Evaluating $\\lambda = \\frac{1}{\\sqrt{2}(%s \\times 10^{25})\\pi(%s \\times 10^{-10})^2} = %s$ nm.",
		fmtClean(n25), fmtClean(dA), ans,
	)
	return mkProblem(cid, "mfp_lambda", kp, q, ans, ex, physMeta{
		unit:           "nm",
		dimension:      "L",
		signConvention: "positive mean free path lambda > 0",
		coordinates:    "(n, d)",
		modelValidity:  "dilute hard-sphere gas with binary elastic collisions",
		limitingCase:   "n -> 0 sends lambda -> infinity (free molecular flow)",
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
		"Gas molecules move at mean speed %d m/s with mean free path %d nm. Calculate the mean collision frequency $z = \\langle v \\rangle / \\lambda$ in units of $10^9$ s⁻¹ (GHz). Round to 2 decimal places.",
		vAvg, lamNm,
	)
	ex := fmt.Sprintf(
		"With $\\lambda = %d \\times 10^{-9}$ m, $z = \\frac{%d}{%d \\times 10^{-9}} = %s \\times 10^9$ s⁻¹.",
		lamNm, vAvg, lamNm, ans,
	)
	return mkProblem(cid, "mfp_collision_freq", kp, q, ans, ex, physMeta{
		unit:           "GHz",
		dimension:      "T^-1",
		signConvention: "positive mean collision rate z = 1/tau > 0",
		coordinates:    "(<v>, lambda)",
		modelValidity:  "dilute gas in thermal equilibrium",
		limitingCase:   "lambda -> infinity gives z -> 0",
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
		"A dilute gas has mass density %s kg/m³, mean molecular speed %d m/s and mean free path %d nm. Using elementary kinetic theory $\\eta = \\frac{1}{3}\\rho \\langle v \\rangle \\lambda$, estimate its shear viscosity in $\\mu$Pa·s ($10^{-6}$ Pa·s). Round to 2 decimal places.",
		fmtClean(rho), vAvg, lamNm,
	)
	ex := fmt.Sprintf(
		"Evaluating $\\eta = \\frac{1}{3}(%s)(%d)(%d \\times 10^{-9}) = %s \\times 10^{-6}$ Pa·s.",
		fmtClean(rho), vAvg, lamNm, ans,
	)
	return mkProblem(cid, "mfp_viscosity", kp, q, ans, ex, physMeta{
		unit:           "uPa*s",
		dimension:      "M L^-1 T^-1",
		signConvention: "positive dynamic viscosity eta > 0 independent of pressure in dilute regime",
		coordinates:    "(rho, <v>, lambda)",
		modelValidity:  "elementary mean-free-path transport theory for Kn << 1",
		limitingCase:   "rho * lambda = const makes eta independent of P at fixed T",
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
		"A paramagnet consists of %d distinguishable spin-1/2 dipoles in zero magnetic field. What is the multiplicity $\\Omega(N, k) = \\binom{N}{k}$ of the macrostate with exactly %d spins pointing up?",
		n, k,
	)
	ex := fmt.Sprintf(
		"Choosing which %d of the %d dipoles point up yields $\\Omega = \\binom{%d}{%d} = %s$.",
		k, n, n, k, ans,
	)
	return mkProblem(cid, "micro_spin_binom", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "positive integer microstate count Omega >= 1",
		coordinates:    "(N, k)",
		modelValidity:  "non-interacting distinguishable two-state spins",
		limitingCase:   "k = 0 or k = N gives unique microstate Omega = 1",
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
		"Two independent subsystems have accessible microstate multiplicities $\\Omega_A = %d$ and $\\Omega_B = %d$. Using Boltzmann's formula $S = k_B \\ln \\Omega$, compute the combined dimensionless entropy $S_{AB} / k_B$. Round to 2 decimal places.",
		omA, omB,
	)
	ex := fmt.Sprintf(
		"Multiplicities multiply ($\\Omega_{AB} = %d \\times %d = %d$), so $S_{AB}/k_B = \\ln(%d) = %s$.",
		omA, omB, omA*omB, omA*omB, ans,
	)
	return mkProblem(cid, "micro_boltzmann_s", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "S/k_B = ln Omega >= 0 additive across independent systems",
		coordinates:    "(Omega_A, Omega_B)",
		modelValidity:  "isolated composite system with equally probable microstates",
		limitingCase:   "Omega = 1 yields S = 0",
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
		"An Einstein solid has %d distinguishable harmonic oscillators sharing %d indistinguishable energy quanta. Calculate its microstate multiplicity $\\Omega(N, q) = \\binom{q + N - 1}{q}$.",
		n, qQuanta,
	)
	ex := fmt.Sprintf(
		"Stars-and-bars counting gives $\\Omega(%d, %d) = \\binom{%d}{%d} = %s$.",
		n, qQuanta, qQuanta+n-1, qQuanta, ans,
	)
	return mkProblem(cid, "micro_einstein_solid", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "positive integer multiplicity Omega(N, q) >= 1",
		coordinates:    "(N, q)",
		modelValidity:  "Einstein model of N identical harmonic oscillators with equal quantum spacing",
		limitingCase:   "q = 0 gives unique ground state Omega = 1",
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
		"In the semiclassical limit, a collection of %d distinguishable 1D harmonic oscillators of frequency $\\omega$ has cumulative phase-space state count $\\Sigma(E) = \\frac{1}{f!}\\left(\\frac{E}{\\hbar\\omega}\\right)^f$. Compute $\\Sigma(E)$ when $E/(\\hbar\\omega) = %d$. Round to 2 decimal places.",
		f, ratio,
	)
	ex := fmt.Sprintf(
		"Substituting $f = %d$ and $E/(\\hbar\\omega) = %d$ gives $\\Sigma(E) = \\frac{%d^{%d}}{%d!} = %s$.",
		f, ratio, ratio, f, f, ans,
	)
	return mkProblem(cid, "microcan_phase_vol", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "positive semiclassical phase-space count Gamma(E) / h^f",
		coordinates:    "(E, f)",
		modelValidity:  "high-energy semiclassical regime E >> f hbar omega",
		limitingCase:   "f = 1 recovers 1D oscillator ellipse area / h = E / (hbar omega)",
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
		"An isolated system has microcanonical multiplicity $\\Omega(E) = C E^{%d}$. Using $\\frac{1}{k_B T} = \\frac{\\partial \\ln \\Omega}{\\partial E}$, calculate the thermal energy $k_B T$ in meV when the total energy is $E = %d$ meV. Round to 2 decimal places.",
		alpha, eMeV,
	)
	ex := fmt.Sprintf(
		"Differentiating $\\ln \\Omega = \\ln C + %d \\ln E$ gives $\\frac{1}{k_B T} = \\frac{%d}{E}$, so $k_B T = \\frac{%d}{%d} = %s$ meV.",
		alpha, alpha, eMeV, alpha, ans,
	)
	return mkProblem(cid, "microcan_temp", kp, q, ans, ex, physMeta{
		unit:           "meV",
		dimension:      "M L^2 T^-2",
		signConvention: "1/(k_B T) = d(ln Omega)/dE > 0 for unbounded power-law Omega",
		coordinates:    "(E, alpha)",
		modelValidity:  "microcanonical power-law density of states in thermodynamic scaling",
		limitingCase:   "ideal gas alpha = 3N/2 yields E = (3/2) N k_B T",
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
		"Two isolated subsystems with multiplicities $\\Omega_1 \\propto E_1^{%d}$ and $\\Omega_2 \\propto E_2^{%d}$ are placed in thermal contact with fixed total energy $E_{\\text{tot}} = %d$ J. Maximizing $\\Omega_1(E_1)\\Omega_2(E_{\\text{tot}} - E_1)$, find the equilibrium energy $E_1$ in J. Round to 2 decimal places.",
		a1, a2, eTot,
	)
	ex := fmt.Sprintf(
		"Equating $\\frac{%d}{E_1} = \\frac{%d}{E_{\\text{tot}} - E_1}$ gives $E_1 = %d \\times \\frac{%d}{%d + %d} = %s$ J.",
		a1, a2, eTot, a1, a1, a2, ans,
	)
	return mkProblem(cid, "microcan_eq_split", kp, q, ans, ex, physMeta{
		unit:           "J",
		dimension:      "M L^2 T^-2",
		signConvention: "E_1 + E_2 = E_tot > 0 maximizing joint multiplicity",
		coordinates:    "(E_1, E_2)",
		modelValidity:  "weakly coupled isolated subsystems in microcanonical equilibrium",
		limitingCase:   "a1 = a2 splits energy equally",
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
		"Two non-degenerate microstates of a canonical system differ in energy by $\\Delta E = %d$ meV at thermal energy $k_B T = %d$ meV. Compute the Boltzmann probability ratio $P_2 / P_1 = e^{-\\Delta E / (k_B T)}$. Round to 2 decimal places.",
		dE, kBT,
	)
	ex := fmt.Sprintf(
		"Substituting gives $P_2 / P_1 = e^{-%d/%d} = %s$.",
		dE, kBT, ans,
	)
	return mkProblem(cid, "canon_boltzmann_ratio", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "0 < P_2 / P_1 < 1 for E_2 > E_1 and T > 0",
		coordinates:    "(Delta E, k_B T)",
		modelValidity:  "canonical equilibrium with thermal bath at positive temperature T",
		limitingCase:   "k_B T >> Delta E gives P_2 / P_1 -> 1; T -> 0 gives 0",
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
		"A canonical two-level system has non-degenerate energies 0 and $\\Delta = %d$ meV at thermal energy $k_B T = %d$ meV. Compute its mean energy $\\langle E \\rangle = \\frac{\\Delta}{e^{\\Delta/(k_B T)} + 1}$ in meV. Round to 2 decimal places.",
		delta, kBT,
	)
	ex := fmt.Sprintf(
		"Evaluating $\\langle E \\rangle = \\frac{%d}{e^{%d/%d} + 1} = %s$ meV.",
		delta, delta, kBT, ans,
	)
	return mkProblem(cid, "canon_two_level_e", kp, q, ans, ex, physMeta{
		unit:           "meV",
		dimension:      "M L^2 T^-2",
		signConvention: "0 < <E> < Delta/2 for T > 0",
		coordinates:    "(Delta, k_B T)",
		modelValidity:  "non-degenerate two-state canonical system",
		limitingCase:   "T -> infinity gives <E> -> Delta / 2; T -> 0 gives 0",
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
		"An atom has a ground level ($E_1 = 0$, degeneracy $g_1 = %d$) and one excited level ($E_2 = %d$ meV, degeneracy $g_2 = %d$). At thermal energy $k_B T = %d$ meV, find the canonical probability $P(E_2)$ of occupying the excited level. Round to 2 decimal places.",
		g1, dE, g2, kBT,
	)
	ex := fmt.Sprintf(
		"With $Z = %d + %d e^{-%d/%d}$, the excited-level probability is $P(E_2) = \\frac{%d e^{-%d/%d}}{Z} = %s$.",
		g1, g2, dE, kBT, g2, dE, kBT, ans,
	)
	return mkProblem(cid, "canon_degen_prob", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "0 < P(E_2) < g_2 / (g_1 + g_2) < 1",
		coordinates:    "(g_1, g_2, E_2, k_B T)",
		modelValidity:  "two-level canonical system with level degeneracies",
		limitingCase:   "T -> infinity gives P(E_2) -> g_2 / (g_1 + g_2)",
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
		"A canonical system has three non-degenerate levels at 0, %d meV and %d meV in equilibrium at $k_B T = %d$ meV. Compute its Helmholtz free energy $F = -k_B T \\ln Z$ in meV. Round to 2 decimal places.",
		e1, e2, kBT,
	)
	ex := fmt.Sprintf(
		"First $Z = 1 + e^{-%d/%d} + e^{-%d/%d} = %s$; then $F = -(%d)\\ln Z = %s$ meV.",
		e1, kBT, e2, kBT, fmtFloat2(z), kBT, ans,
	)
	return mkProblem(cid, "part_func_f", kp, q, ans, ex, physMeta{
		unit:           "meV",
		dimension:      "M L^2 T^-2",
		signConvention: "F = -k_B T ln Z < 0 when ground energy is 0 and Z > 1",
		coordinates:    "(E_1, E_2, k_B T)",
		modelValidity:  "discrete 3-level canonical ensemble",
		limitingCase:   "T -> 0 gives Z -> 1 and F -> 0",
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
		"A 1D quantum harmonic oscillator has level spacing $\\hbar\\omega = %d$ meV at thermal energy $k_B T = %d$ meV. Using $U = -\\partial(\\ln Z)/\\partial\\beta = \\hbar\\omega\\left(\\frac{1}{2} + \\frac{1}{e^{\\hbar\\omega/(k_B T)} - 1}\\right)$, find its mean energy $U$ in meV. Round to 2 decimal places.",
		hw, kBT,
	)
	ex := fmt.Sprintf(
		"Substituting gives $U = %d\\left(0.5 + \\frac{1}{e^{%d/%d} - 1}\\right) = %s$ meV.",
		hw, hw, kBT, ans,
	)
	return mkProblem(cid, "part_func_qho_u", kp, q, ans, ex, physMeta{
		unit:           "meV",
		dimension:      "M L^2 T^-2",
		signConvention: "U >= (1/2) hbar omega (zero-point energy floor)",
		coordinates:    "(hbar omega, k_B T)",
		modelValidity:  "single quantum harmonic oscillator in canonical equilibrium",
		limitingCase:   "k_B T >> hbar omega recovers classical U -> k_B T; T -> 0 gives (1/2) hbar omega",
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
		"A crystal contains %d independent distinguishable lattice sites, each with single-site partition function $Z_1 = %s$ at $k_B T = %d$ meV. Using $Z_N = Z_1^N$, compute the total Helmholtz free energy $F_N = -k_B T \\ln Z_N$ in meV. Round to 2 decimal places.",
		nSys, fmtClean(z1), kBT,
	)
	ex := fmt.Sprintf(
		"Because $\\ln Z_N = N\\ln Z_1$, $F_N = -%d(%d)\\ln(%s) = %s$ meV.",
		nSys, kBT, fmtClean(z1), ans,
	)
	return mkProblem(cid, "part_func_factor", kp, q, ans, ex, physMeta{
		unit:           "meV",
		dimension:      "M L^2 T^-2",
		signConvention: "extensive F_N = N F_1 for distinguishable independent sites",
		coordinates:    "(N, Z_1, k_B T)",
		modelValidity:  "non-interacting distinguishable lattice sites",
		limitingCase:   "Z_1 = 1 gives F_N = 0",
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
		"A nanoscale canonical system has dimensionless heat capacity $C_V / k_B = %d$ at thermal energy $k_B T = %d$ meV. Using $\\sigma_E^2 = k_B T^2 C_V$, calculate the root-mean-square energy fluctuation $\\sigma_E$ in meV. Round to 2 decimal places.",
		cvOverK, kBT,
	)
	ex := fmt.Sprintf(
		"Writing $\\sigma_E = (k_B T)\\sqrt{C_V / k_B} = %d\\sqrt{%d} = %s$ meV.",
		kBT, cvOverK, ans,
	)
	return mkProblem(cid, "fluct_sigma_e", kp, q, ans, ex, physMeta{
		unit:           "meV",
		dimension:      "M L^2 T^-2",
		signConvention: "sigma_E = sqrt(<(Delta E)^2>) >= 0",
		coordinates:    "(C_V / k_B, k_B T)",
		modelValidity:  "canonical fluctuation-dissipation theorem",
		limitingCase:   "C_V -> 0 eliminates energy fluctuations",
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
		"A canonical ideal gas of %d molecules, each having %d active quadratic degrees of freedom ($U = \\frac{f}{2}Nk_B T$, $C_V = \\frac{f}{2}Nk_B$), equilibrates with a bath. Find the relative energy fluctuation $\\sigma_E / U$ expressed as a percentage. Round to 2 decimal places.",
		n, f,
	)
	ex := fmt.Sprintf(
		"Using $\\frac{\\sigma_E}{U} = \\sqrt{\\frac{2}{fN}} = \\sqrt{\\frac{2}{%d \\times %d}}$, multiplying by 100 gives %s%%.",
		f, n, ans,
	)
	return mkProblem(cid, "fluct_rel_pct", kp, q, ans, ex, physMeta{
		unit:           "%",
		dimension:      "1",
		signConvention: "positive relative standard deviation sigma_E / U",
		coordinates:    "(N, f)",
		modelValidity:  "canonical ideal gas with constant active degrees of freedom",
		limitingCase:   "N -> infinity drives sigma_E / U -> 0 as N^(-1/2)",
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
		"A canonical two-level system has energy gap $\\Delta = %d$ meV at thermal energy $k_B T = %d$ meV. Using the Schottky formula $C_V / k_B = x^2 e^x / (e^x + 1)^2$ with $x = \\Delta/(k_B T)$, compute $C_V / k_B$. Round to 2 decimal places.",
		delta, kBT,
	)
	ex := fmt.Sprintf(
		"With $x = %d/%d = %s$, $C_V / k_B = \\frac{x^2 e^x}{(e^x + 1)^2} = %s$.",
		delta, kBT, fmtFloat2(x), ans,
	)
	return mkProblem(cid, "fluct_schottky_cv", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "0 <= C_V / k_B <= 0.4392 for a single two-level unit",
		coordinates:    "(Delta, k_B T)",
		modelValidity:  "non-degenerate two-state canonical system",
		limitingCase:   "x -> 0 or x -> infinity sends C_V -> 0",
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
		"An adsorption site can be empty ($N = 0$, $E = 0$) or hold one molecule in %d degenerate orientations at energy $\\varepsilon$ with $\\varepsilon - \\mu = %d$ meV and $k_B T = %d$ meV. Compute its grand partition function $\\Xi = 1 + g e^{-(\\varepsilon - \\mu)/(k_B T)}$. Round to 2 decimal places.",
		g, diff, kBT,
	)
	ex := fmt.Sprintf(
		"Substituting gives $\\Xi = 1 + %d e^{-(%d)/%d} = %s$.",
		g, diff, kBT, ans,
	)
	return mkProblem(cid, "grand_can_xi", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "Xi > 1 for positive Gibbs weights",
		coordinates:    "(g, eps - mu, k_B T)",
		modelValidity:  "single site holding at most one particle in grand canonical bath",
		limitingCase:   "mu -> -infinity gives Xi -> 1 (empty site)",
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
		"A catalyst surface has %d independent binding sites, each holding 0 or 1 gas molecule with $\\varepsilon - \\mu = %d$ meV at $k_B T = %d$ meV. Using the Langmuir isotherm $\\langle n \\rangle = [1 + e^{(\\varepsilon - \\mu)/(k_B T)}]^{-1}$, find the mean number of adsorbed molecules $\\langle N \\rangle$. Round to 2 decimal places.",
		mSites, diff, kBT,
	)
	ex := fmt.Sprintf(
		"Per-site occupancy is $\\theta = \\frac{1}{1 + e^{(%d)/%d}}$, giving $\\langle N \\rangle = %d\\theta = %s$.",
		diff, kBT, mSites, ans,
	)
	return mkProblem(cid, "grand_can_langmuir", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "0 < <N> < M for M single-occupancy sites",
		coordinates:    "(M, eps - mu, k_B T)",
		modelValidity:  "non-interacting Langmuir adsorption sites in grand canonical equilibrium",
		limitingCase:   "eps = mu gives exact half-filling <N> = M / 2",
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
		"An open fluid subvolume in grand canonical equilibrium contains on average $\\langle N \\rangle = %d$ particles and has dimensionless compressibility factor $n k_B T \\kappa_T = %s$. Using $\\sigma_N^2 = \\langle N \\rangle (n k_B T \\kappa_T)$, find the root-mean-square particle number fluctuation $\\sigma_N$. Round to 2 decimal places.",
		nMean, fmtClean(chiT),
	)
	ex := fmt.Sprintf(
		"Evaluating $\\sigma_N = \\sqrt{%d \\times %s} = %s$.",
		nMean, fmtClean(chiT), ans,
	)
	return mkProblem(cid, "grand_can_fluct_n", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "sigma_N = sqrt(<(Delta N)^2>) > 0",
		coordinates:    "(<N>, n k_B T kappa_T)",
		modelValidity:  "grand canonical fluctuation-compressibility relation away from critical divergence",
		limitingCase:   "ideal gas has n k_B T kappa_T = 1 giving Poisson sigma_N = sqrt(<N>)",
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
		"Atoms of mass %d u at %d K have thermal de Broglie wavelength $\\lambda_T = %d$ pm. Using $\\lambda_T = h/\\sqrt{2\\pi m k_B T}$, find $\\lambda_T$ in pm for atoms of mass %d u at %d K. Round to 2 decimal places.",
		m1, t1, lam1, m2, t2,
	)
	ex := fmt.Sprintf(
		"Since $\\lambda_T \\propto (mT)^{-1/2}$, $\\lambda_{T,2} = %d\\sqrt{\\frac{%d \\times %d}{%d \\times %d}} = %s$ pm.",
		lam1, m1, t1, m2, t2, ans,
	)
	return mkProblem(cid, "st_de_broglie_scale", kp, q, ans, ex, physMeta{
		unit:           "pm",
		dimension:      "L",
		signConvention: "positive thermal wavelength lambda_T > 0",
		coordinates:    "(m, T)",
		modelValidity:  "non-relativistic ideal monatomic gas",
		limitingCase:   "T -> infinity sends lambda_T -> 0 (classical point-particle limit)",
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
		"A dilute monatomic ideal gas has quantum-to-actual concentration ratio $V / (N\\lambda_T^3) = %s \\times 10^{%d}$. Using the Sackur-Tetrode equation $S_m = R[\\ln(V/(N\\lambda_T^3)) + 5/2]$ with $R = 8.314$ J/(mol·K), find its molar entropy in J/(mol·K). Round to 2 decimal places.",
		fmtClean(c), kPow,
	)
	ex := fmt.Sprintf(
		"Evaluating $\\ln(%s \\times 10^{%d}) + 2.5$ and multiplying by 8.314 gives $S_m = %s$ J/(mol·K).",
		fmtClean(c), kPow, ans,
	)
	return mkProblem(cid, "st_molar_entropy", kp, q, ans, ex, physMeta{
		unit:           "J/(mol*K)",
		dimension:      "M L^2 T^-2 N^-1 Theta^-1",
		signConvention: "positive extensive absolute entropy in classical dilute regime",
		coordinates:    "(V / (N lambda_T^3))",
		modelValidity:  "classical dilute monatomic ideal gas (n lambda_T^3 << 1)",
		limitingCase:   "n lambda_T^3 -> e^(5/2) signals breakdown of classical Sackur-Tetrode",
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
		"A classical monatomic ideal gas at $k_B T = %d$ meV has degeneracy parameter $n\\lambda_T^3 = %s \\times 10^{-%d}$. Using $\\mu = k_B T \\ln(n\\lambda_T^3)$, compute its chemical potential $\\mu$ in meV. Round to 2 decimal places.",
		kBT, fmtClean(c), kPow,
	)
	ex := fmt.Sprintf(
		"Evaluating $\\mu = (%d)\\ln(%s \\times 10^{-%d}) = %s$ meV (negative, as required in the dilute classical regime).",
		kBT, fmtClean(c), kPow, ans,
	)
	return mkProblem(cid, "st_chem_potential", kp, q, ans, ex, physMeta{
		unit:           "meV",
		dimension:      "M L^2 T^-2",
		signConvention: "mu < 0 in classical dilute gas where n lambda_T^3 << 1",
		coordinates:    "(k_B T, n lambda_T^3)",
		modelValidity:  "indistinguishable dilute classical gas with 1/N! Gibbs factor",
		limitingCase:   "n lambda_T^3 -> 0 sends mu -> -infinity",
	}, map[string]string{
		"kBT":  strconv.Itoa(kBT),
		"c":    fmtClean(c),
		"kPow": strconv.Itoa(kPow),
	})
}
