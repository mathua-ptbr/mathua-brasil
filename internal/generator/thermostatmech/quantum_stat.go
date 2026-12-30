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
		"Each molecule of a classical ideal gas has %d active quadratic degrees of freedom. Using the equipartition theorem $U = \\frac{f}{2}nRT$ with $R = 8.314$ J/(mol·K), find the internal energy in kJ of %d mol at %d K. Round to 2 decimal places.",
		f, n, tK,
	)
	ex := fmt.Sprintf(
		"Substituting gives $U = \\frac{%d}{2}(%d)(8.314)(%d)/1000 = %s$ kJ.",
		f, n, tK, ans,
	)
	return mkProblem(cid, "equip_energy", kp, q, ans, ex, physMeta{
		unit:           "kJ",
		dimension:      "M L^2 T^-2",
		signConvention: "positive thermal energy U = (f/2) n R T",
		coordinates:    "(f, n, T)",
		modelValidity:  "classical high-temperature limit k_B T >> Delta E for f active modes",
		limitingCase:   "T -> 0 causes quantum freeze-out and breakdown of classical equipartition",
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
		"At high temperature, a polyatomic ideal gas molecule has %d translational, %d rotational and %d fully active vibrational modes (each vibrational mode contributes 2 quadratic terms). Using $R = 8.314$ J/(mol·K), find the total heat capacity $C_V$ in J/K of %d mol of this gas. Round to 2 decimal places.",
		tr, rot, vib, n,
	)
	ex := fmt.Sprintf(
		"Total quadratic degrees of freedom are $f = %d + %d + 2(%d) = %d$, so $C_V = %d \\times \\frac{%d}{2}(8.314) = %s$ J/K.",
		tr, rot, vib, f, n, f, ans,
	)
	return mkProblem(cid, "equip_cv_modes", kp, q, ans, ex, physMeta{
		unit:           "J/K",
		dimension:      "M L^2 T^-2 Theta^-1",
		signConvention: "C_V = n (f/2) R > 0",
		coordinates:    "(tr, rot, vib, n)",
		modelValidity:  "high-temperature harmonic equipartition regime",
		limitingCase:   "vib = 0 recovers rigid-rotor heat capacity",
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
		"A diatomic gas has vibrational temperature $\\Theta_{\\text{vib}} = %d$ K at $T = %d$ K. Adding translational and rotational equipartition ($\\frac{5}{2}R$) to the quantum vibrational contribution $R\\frac{x^2 e^x}{(e^x - 1)^2}$ ($x = \\Theta_{\\text{vib}}/T$, $R = 8.314$ J/(mol·K)), find $C_V$ in J/(mol·K). Round to 2 decimal places.",
		thetaVib, tK,
	)
	ex := fmt.Sprintf(
		"With $x = %d/%d = %s$, the vibrational term is $%s R$, giving $C_V = 8.314(2.5 + %s) = %s$ J/(mol·K).",
		thetaVib, tK, fmtFloat2(x), fmtFloat2(cvVibOverR), fmtFloat2(cvVibOverR), ans,
	)
	return mkProblem(cid, "equip_quantum_freezeout", kp, q, ans, ex, physMeta{
		unit:           "J/(mol*K)",
		dimension:      "M L^2 T^-2 N^-1 Theta^-1",
		signConvention: "2.5 R < C_V < 3.5 R as vibration unfreezes",
		coordinates:    "(Theta_vib, T)",
		modelValidity:  "diatomic ideal gas above rotational freeze-out with quantum harmonic vibration",
		limitingCase:   "T << Theta_vib gives C_V -> 2.5 R; T >> Theta_vib gives C_V -> 3.5 R",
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
		"A 3D cubic box of side $L$ holds quantum particles of spin degeneracy $g_s = %d$. Using $N(k) = \\frac{g_s V k^3}{6\\pi^2}$ with $V = L^3$, calculate the semiclassical number of single-particle states with dimensionless cutoff $k L = %d$. Round to 2 decimal places.",
		gS, mVal,
	)
	ex := fmt.Sprintf(
		"Substituting $V k^3 = (kL)^3 = %d^3$ gives $N = \\frac{%d \\times %d^3}{6\\pi^2} = %s$.",
		mVal, gS, mVal, ans,
	)
	return mkProblem(cid, "dos_k_count", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "positive cumulative state count N(k) > 0",
		coordinates:    "(g_s, kL)",
		modelValidity:  "continuum k-space approximation for kL >> 1",
		limitingCase:   "k -> 0 sends N(k) -> 0",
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
		"For a 3D non-relativistic free particle gas ($g(E) \\propto V E^{1/2}$), the density of states at $E_1 = %d$ eV is $g_1 = %d \\times 10^{21}$ eV⁻¹. If the box volume is scaled by a factor of %s and energy changes to $E_2 = %d$ eV, find $g_2$ in units of $10^{21}$ eV⁻¹. Round to 2 decimal places.",
		e1, g1, fmtClean(vRatio), e2,
	)
	ex := fmt.Sprintf(
		"Scaling gives $g_2 = %d \\times %s \\times \\sqrt{%d/%d} = %s$ (in units of $10^{21}$ eV⁻¹).",
		g1, fmtClean(vRatio), e2, e1, ans,
	)
	return mkProblem(cid, "dos_3d_scale", kp, q, ans, ex, physMeta{
		unit:           "1e21 eV^-1",
		dimension:      "M^-1 L^-2 T^2",
		signConvention: "g(E) >= 0 scaling as V E^(1/2) in 3D",
		coordinates:    "(E, V)",
		modelValidity:  "3D non-relativistic quadratic dispersion E = hbar^2 k^2 / (2m)",
		limitingCase:   "E -> 0 gives g_3D(E) -> 0",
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
		"A 3D gas of massless relativistic bosons ($E = \\hbar c k$, so $g(E) \\propto V E^2$) has density of states $g_1 = %d \\times 10^{20}$ eV⁻¹ at $E_1 = %d$ eV. Find $g_2$ in units of $10^{20}$ eV⁻¹ at $E_2 = %d$ eV if the cavity volume is multiplied by %s. Round to 2 decimal places.",
		g1, e1, e2, fmtClean(vRatio),
	)
	ex := fmt.Sprintf(
		"Because $g(E) \\propto V E^2$, $g_2 = %d \\times %s \\times (%d/%d)^2 = %s$ (in units of $10^{20}$ eV⁻¹).",
		g1, fmtClean(vRatio), e2, e1, ans,
	)
	return mkProblem(cid, "dos_rel_scale", kp, q, ans, ex, physMeta{
		unit:           "1e20 eV^-1",
		dimension:      "M^-1 L^-2 T^2",
		signConvention: "g(E) proportional to V E^2 for 3D linear dispersion",
		coordinates:    "(E, V)",
		modelValidity:  "3D massless relativistic dispersion E = pc",
		limitingCase:   "E -> 0 gives g(E) -> 0 quadratically",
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
		"A single bosonic orbital has $\\varepsilon - \\mu = %d$ meV at thermal energy $k_B T = %d$ meV. Compute its grand canonical partition function $\\Xi_B = [1 - e^{-(\\varepsilon - \\mu)/(k_B T)}]^{-1}$. Round to 2 decimal places.",
		diff, kBT,
	)
	ex := fmt.Sprintf(
		"Summing the geometric series gives $\\Xi_B = \\frac{1}{1 - e^{-%d/%d}} = %s$.",
		diff, kBT, ans,
	)
	return mkProblem(cid, "qocc_boson_xi", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "Xi_B > 1 requires eps - mu > 0 for convergence",
		coordinates:    "(eps - mu, k_B T)",
		modelValidity:  "single non-interacting bosonic orbital",
		limitingCase:   "(eps - mu) >> k_B T gives Xi_B -> 1",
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
		"For an orbital with $\\varepsilon - \\mu = %d$ meV at $k_B T = %d$ meV, compute the ratio of Bose-Einstein to Fermi-Dirac mean occupation $\\langle n_{\\text{BE}} \\rangle / \\langle n_{\\text{FD}} \\rangle$. Round to 2 decimal places.",
		diff, kBT,
	)
	ex := fmt.Sprintf(
		"With $x = %d/%d$, $\\frac{\\langle n_{\\text{BE}} \\rangle}{\\langle n_{\\text{FD}} \\rangle} = \\frac{e^x + 1}{e^x - 1} = %s$.",
		diff, kBT, ans,
	)
	return mkProblem(cid, "qocc_be_fd_ratio", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "ratio strictly > 1 for all eps > mu (bosonic bunching vs Pauli exclusion)",
		coordinates:    "(eps - mu, k_B T)",
		modelValidity:  "ideal Bose and Fermi gases at identical (eps - mu) / (k_B T) > 0",
		limitingCase:   "x -> infinity sends ratio -> 1 (classical Maxwell-Boltzmann limit)",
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
		"An orbital has $\\varepsilon - \\mu = %d$ meV at $k_B T = %d$ meV. Compute the percentage overestimate $100 \\times (n_{\\text{MB}} - n_{\\text{FD}}) / n_{\\text{MB}}$ made by approximating Fermi-Dirac occupation with Maxwell-Boltzmann $n_{\\text{MB}} = e^{-(\\varepsilon - \\mu)/(k_B T)}$. Round to 2 decimal places.",
		diff, kBT,
	)
	ex := fmt.Sprintf(
		"Simplifying gives $100 \\times \\frac{1}{e^x + 1}$ with $x = %d/%d$, yielding %s%%.",
		diff, kBT, ans,
	)
	return mkProblem(cid, "qocc_classical_err", kp, q, ans, ex, physMeta{
		unit:           "%",
		dimension:      "1",
		signConvention: "positive percentage overestimate since n_MB > n_FD",
		coordinates:    "(eps - mu, k_B T)",
		modelValidity:  "comparison of Maxwell-Boltzmann and Fermi-Dirac orbital occupancies",
		limitingCase:   "x >> 1 drives the error exponentially to zero",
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
		"Electrons in a metal have chemical potential $\\mu = %s$ eV at $k_B T = %d$ meV. Calculate the Fermi-Dirac occupation probability $f(\\varepsilon)$ for a state shifted by $\\varepsilon - \\mu = %d$ meV. Round to 2 decimal places.",
		fmtClean(mu), kBTMeV, shiftMeV,
	)
	ex := fmt.Sprintf(
		"Evaluating $f(\\varepsilon) = \\frac{1}{e^{(%d)/%d} + 1} = %s$.",
		shiftMeV, kBTMeV, ans,
	)
	return mkProblem(cid, "fd_occupation", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "0 < f(E) < 1 with f(mu) = 0.5",
		coordinates:    "(eps - mu, k_B T)",
		modelValidity:  "ideal Fermi-Dirac gas at positive temperature",
		limitingCase:   "eps = mu gives f = 0.5; T -> 0 gives step function",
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
		"A 3D spin-1/2 non-relativistic Fermi gas has Fermi energy $\\varepsilon_{F,1} = %s$ eV. Using $\\varepsilon_F \\propto n^{2/3}$, find the new Fermi energy in eV if the particle number density $n$ is multiplied by %s at constant particle mass. Round to 2 decimal places.",
		fmtClean(ef1), fmtClean(nRatio),
	)
	ex := fmt.Sprintf(
		"Scaling gives $\\varepsilon_{F,2} = %s \\times (%s)^{2/3} = %s$ eV.",
		fmtClean(ef1), fmtClean(nRatio), ans,
	)
	return mkProblem(cid, "fd_ef_scale", kp, q, ans, ex, physMeta{
		unit:           "eV",
		dimension:      "M L^2 T^-2",
		signConvention: "positive Fermi energy E_F > 0",
		coordinates:    "(E_F1, n2/n1)",
		modelValidity:  "3D non-relativistic spin-1/2 Fermi gas at T = 0",
		limitingCase:   "n -> 0 sends E_F -> 0",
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
		"In a Fermi gas at $k_B T = %d$ meV, at what energy offset $\\varepsilon - \\mu$ in meV does the Fermi-Dirac occupation probability equal $f(\\varepsilon) = %s$? Round to 2 decimal places.",
		kBT, fmtFloat2(fVal),
	)
	ex := fmt.Sprintf(
		"Inverting $f = [e^{(\\varepsilon - \\mu)/(k_B T)} + 1]^{-1}$ gives $\\varepsilon - \\mu = k_B T \\ln\\left(\\frac{1 - f}{f}\\right) = %d \\ln\\left(\\frac{%s}{%s}\\right) = %s$ meV.",
		kBT, fmtFloat2(1.0-fVal), fmtFloat2(fVal), ans,
	)
	return mkProblem(cid, "fd_invert_offset", kp, q, ans, ex, physMeta{
		unit:           "meV",
		dimension:      "M L^2 T^-2",
		signConvention: "positive offset when f < 0.5, negative offset when f > 0.5",
		coordinates:    "(f, k_B T)",
		modelValidity:  "Fermi-Dirac occupation with particle-hole symmetry",
		limitingCase:   "f = 0.5 yields eps - mu = 0",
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
		"A degenerate 3D electron gas has number density $n = %s \\times 10^{28}$ m⁻³ and Fermi energy $\\varepsilon_F = %s$ eV. Using $P_0 = \\frac{2}{5} n \\varepsilon_F$ and $1\\text{ eV} = 1.602 \\times 10^{-19}$ J, find the zero-temperature degeneracy pressure $P_0$ in GPa. Round to 2 decimal places.",
		fmtClean(n28), fmtClean(ef),
	)
	ex := fmt.Sprintf(
		"Evaluating $P_0 = 0.4(%s \\times 10^{28})(%s \\times 1.602 \\times 10^{-19}) / 10^9 = %s$ GPa.",
		fmtClean(n28), fmtClean(ef), ans,
	)
	return mkProblem(cid, "degen_fermi_p0", kp, q, ans, ex, physMeta{
		unit:           "GPa",
		dimension:      "M L^-1 T^-2",
		signConvention: "positive Pauli degeneracy pressure P_0 > 0 at T = 0",
		coordinates:    "(n, E_F)",
		modelValidity:  "3D non-relativistic ideal Fermi gas at T << T_F",
		limitingCase:   "P_0 stays strictly positive as T -> 0 unlike classical P = n k_B T -> 0",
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
		"A non-relativistic degenerate Fermi gas has initial degeneracy pressure $P_0 = %s$ GPa. Using $B_0 = \\frac{5}{3}P_0$ and $P_0 \\propto n^{5/3}$, find its zero-temperature bulk modulus $B_0$ in GPa after compressing the density by a factor of %s. Round to 2 decimal places.",
		fmtClean(p0GPa), fmtClean(r),
	)
	ex := fmt.Sprintf(
		"Compressing density by %s multiplies pressure and bulk modulus by $(%s)^{5/3}$, giving $B_0 = \\frac{5}{3}(%s)(%s)^{5/3} = %s$ GPa.",
		fmtClean(r), fmtClean(r), fmtClean(p0GPa), fmtClean(r), ans,
	)
	return mkProblem(cid, "degen_fermi_bulk_mod", kp, q, ans, ex, physMeta{
		unit:           "GPa",
		dimension:      "M L^-1 T^-2",
		signConvention: "positive bulk modulus B_0 = -V (dP_0/dV) = (5/3) P_0",
		coordinates:    "(P_0, n2/n1)",
		modelValidity:  "3D non-relativistic degenerate Fermi gas",
		limitingCase:   "r = 1 recovers B_0 = (5/3) P_0",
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
		"Conduction electrons in a metal have Fermi temperature $T_F = %d$ K. Using the Sommerfeld expansion $C_V = \\frac{\\pi^2}{2} R (T / T_F)$ with $R = 8.314$ J/(mol·K), find the molar electronic heat capacity at %d K in mJ/(mol·K). Round to 2 decimal places.",
		tF, tK,
	)
	ex := fmt.Sprintf(
		"Evaluating $C_V = \\frac{\\pi^2}{2}(8.314)\\frac{%d}{%d} \\times 10^3 = %s$ mJ/(mol·K).",
		tK, tF, ans,
	)
	return mkProblem(cid, "degen_fermi_sommerfeld", kp, q, ans, ex, physMeta{
		unit:           "mJ/(mol*K)",
		dimension:      "M L^2 T^-2 N^-1 Theta^-1",
		signConvention: "positive linear electronic heat capacity C_V proportional to T",
		coordinates:    "(T, T_F)",
		modelValidity:  "degenerate Fermi gas in Sommerfeld regime T << T_F",
		limitingCase:   "T -> 0 gives C_V -> 0 linearly (third law)",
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
		"A bosonic orbital lies at $\\varepsilon - \\mu = %d$ meV above the chemical potential at $k_B T = %d$ meV. Calculate its Bose-Einstein mean occupation $n_{\\text{BE}} = [e^{(\\varepsilon - \\mu)/(k_B T)} - 1]^{-1}$. Round to 2 decimal places.",
		diff, kBT,
	)
	ex := fmt.Sprintf(
		"Substituting gives $n_{\\text{BE}} = \\frac{1}{e^{%d/%d} - 1} = %s$.",
		diff, kBT, ans,
	)
	return mkProblem(cid, "be_occupation", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "n_BE > 0 requiring strict bound mu < eps_0",
		coordinates:    "(eps - mu, k_B T)",
		modelValidity:  "non-interacting Bose gas with mu < eps",
		limitingCase:   "eps - mu -> 0+ diverges as k_B T / (eps - mu)",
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
		"An ideal Bose gas with ground-state energy $\\varepsilon_0 = 0$ has ground-state occupancy $N_0 = %d$ at thermal energy $k_B T = %d$ $\\mu$eV. Using $N_0 = [e^{-\\mu/(k_B T)} - 1]^{-1}$, find its chemical potential $\\mu$ in $\\mu$eV. Round to 2 decimal places.",
		n0, kBT,
	)
	ex := fmt.Sprintf(
		"Inverting gives $\\mu = -k_B T \\ln(1 + 1/N_0) = -%d \\ln(1 + 1/%d) = %s$ $\\mu$eV.",
		kBT, n0, ans,
	)
	return mkProblem(cid, "be_mu_from_n0", kp, q, ans, ex, physMeta{
		unit:           "ueV",
		dimension:      "M L^2 T^-2",
		signConvention: "mu < 0 strictly for finite ground-state occupancy N_0",
		coordinates:    "(N_0, k_B T)",
		modelValidity:  "ideal Bose gas with ground energy eps_0 = 0",
		limitingCase:   "N_0 -> infinity pins mu -> 0-",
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
		"A Bose gas has phase-space density $n\\lambda_T^3 = %s$ at %d K. If its number density is multiplied by %s and its temperature changes to %d K, calculate the new phase-space density $n\\lambda_T^3$ (recall $\\lambda_T \\propto T^{-1/2}$). Round to 2 decimal places.",
		fmtFloat2(d1), t1, fmtClean(nRatio), t2,
	)
	ex := fmt.Sprintf(
		"Because $n\\lambda_T^3 \\propto n T^{-3/2}$, the new value is $(%s)(%s)(%d/%d)^{3/2} = %s$.",
		fmtFloat2(d1), fmtClean(nRatio), t1, t2, ans,
	)
	return mkProblem(cid, "be_phase_density", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "positive dimensionless degeneracy parameter n lambda_T^3",
		coordinates:    "(n lambda_T^3, T)",
		modelValidity:  "3D ideal Bose gas (onset of BEC at n lambda_T^3 = 2.612)",
		limitingCase:   "T -> infinity gives n lambda_T^3 -> 0 (classical limit)",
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
		"A uniform 3D ideal Bose gas has critical condensation temperature $T_{c,1} = %d$ nK. Using $T_c \\propto n^{2/3}/m$, find $T_{c,2}$ in nK if the number density is multiplied by %s and the atomic mass is multiplied by %s. Round to 2 decimal places.",
		tc1, fmtClean(nRatio), fmtClean(mRatio),
	)
	ex := fmt.Sprintf(
		"Scaling gives $T_{c,2} = %d \\times \\frac{(%s)^{2/3}}{%s} = %s$ nK.",
		tc1, fmtClean(nRatio), fmtClean(mRatio), ans,
	)
	return mkProblem(cid, "bec_tc_scale", kp, q, ans, ex, physMeta{
		unit:           "nK",
		dimension:      "Theta",
		signConvention: "positive BEC critical temperature T_c > 0",
		coordinates:    "(T_c, n, m)",
		modelValidity:  "3D uniform box ideal Bose gas",
		limitingCase:   "n -> 0 sends T_c -> 0",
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
		"A uniform 3D ideal Bose gas with critical temperature $T_c = %d$ nK is cooled to $T = %d$ nK. Calculate the ground-state condensate fraction $N_0 / N = 1 - (T/T_c)^{3/2}$. Round to 2 decimal places.",
		tc, t,
	)
	ex := fmt.Sprintf(
		"Substituting $T/T_c = %d/%d$ yields $N_0 / N = 1 - (%d/%d)^{3/2} = %s$.",
		t, tc, t, tc, ans,
	)
	return mkProblem(cid, "bec_condensate_frac", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "0 <= N_0 / N <= 1 for 0 <= T <= T_c",
		coordinates:    "(T, T_c)",
		modelValidity:  "uniform 3D ideal Bose gas below T_c",
		limitingCase:   "T -> 0 gives N_0/N -> 1; T -> T_c gives N_0/N -> 0",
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
		"Below $T_c = %d$ nK, an ideal 3D Bose gas has pressure $P_c = %s$ nPa at $T_c$ and obeys $P(T) = P_c (T/T_c)^{5/2}$ independent of volume. Find its pressure in nPa at $T = %d$ nK. Round to 2 decimal places.",
		tc, fmtClean(pC), t,
	)
	ex := fmt.Sprintf(
		"Evaluating $P(%d\\text{ nK}) = (%s)(%d/%d)^{5/2} = %s$ nPa.",
		t, fmtClean(pC), t, tc, ans,
	)
	return mkProblem(cid, "bec_pressure_scale", kp, q, ans, ex, physMeta{
		unit:           "nPa",
		dimension:      "M L^-1 T^-2",
		signConvention: "positive vapor-like thermal pressure from excited atoms only",
		coordinates:    "(P_c, T, T_c)",
		modelValidity:  "3D uniform ideal Bose gas at T <= T_c (condensate contributes zero pressure)",
		limitingCase:   "T -> 0 gives P -> 0",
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
		"A surface of area %s m² and emissivity $\\varepsilon = %s$ is heated to %d K inside large walls at %d K. Using $\\dot{Q}_{\\text{net}} = \\varepsilon \\sigma A (T^4 - T_0^4)$ with $\\sigma = 5.67 \\times 10^{-8}$ W/(m²·K⁴), find the net radiated power in W. Round to 2 decimal places.",
		fmtFloat2(aVal), fmtClean(eps), tK, t0,
	)
	ex := fmt.Sprintf(
		"Substituting gives $\\dot{Q}_{\\text{net}} = (%s)(5.67 \\times 10^{-8})(%s)(%d^4 - %d^4) = %s$ W.",
		fmtClean(eps), fmtFloat2(aVal), tK, t0, ans,
	)
	return mkProblem(cid, "planck_stefan_boltzmann", kp, q, ans, ex, physMeta{
		unit:           "W",
		dimension:      "M L^2 T^-3",
		signConvention: "positive net outward radiated power for T > T_0",
		coordinates:    "(eps, A, T, T_0)",
		modelValidity:  "gray-body radiator enclosed in an isothermal cavity",
		limitingCase:   "T -> T_0 gives Qdot_net -> 0 (detailed balance)",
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
		"A blackbody radiator has surface temperature %d K. Using Wien's displacement law $\\lambda_{\\max} T = 2898$ $\\mu$m·K, calculate its peak emission wavelength $\\lambda_{\\max}$ in $\\mu$m. Round to 2 decimal places.",
		tK,
	)
	ex := fmt.Sprintf(
		"Dividing gives $\\lambda_{\\max} = \\frac{2898}{%d} = %s$ $\\mu$m.",
		tK, ans,
	)
	return mkProblem(cid, "planck_wien_peak", kp, q, ans, ex, physMeta{
		unit:           "um",
		dimension:      "L",
		signConvention: "positive peak wavelength lambda_max > 0",
		coordinates:    "(T, lambda_max)",
		modelValidity:  "ideal blackbody Planck spectrum in wavelength representation",
		limitingCase:   "higher T shifts lambda_max inversely toward shorter wavelengths",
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
		"A blackbody photon gas initially at %d K expands reversibly and adiabatically (conserving photon entropy $S \\propto V T^3$) so that its volume increases by a factor of %s. Find its final temperature in K. Round to 2 decimal places.",
		t1, fmtClean(vRatio),
	)
	ex := fmt.Sprintf(
		"From $V_1 T_1^3 = V_2 T_2^3$, we get $T_2 = %d \\times (%s)^{-1/3} = %s$ K.",
		t1, fmtClean(vRatio), ans,
	)
	return mkProblem(cid, "planck_adiabatic_photon", kp, q, ans, ex, physMeta{
		unit:           "K",
		dimension:      "Theta",
		signConvention: "isentropic cooling T2 < T1 for volume expansion V2 > V1",
		coordinates:    "(V, T)",
		modelValidity:  "reversible adiabatic photon gas with mu = 0 and P = u/3",
		limitingCase:   "V2 -> V1 recovers T2 -> T1",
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
		"A monatomic crystal has Debye temperature $\\Theta_{D,1} = %d$ K. Using $\\Theta_D = \\frac{\\hbar c_s}{k_B}(6\\pi^2 n)^{1/3}$, find the Debye temperature in K of a crystal whose sound speed is %s times larger and whose atomic number density is %s times larger. Round to 2 decimal places.",
		td1, fmtClean(cRatio), fmtClean(nRatio),
	)
	ex := fmt.Sprintf(
		"Scaling gives $\\Theta_{D,2} = %d \\times %s \\times (%s)^{1/3} = %s$ K.",
		td1, fmtClean(cRatio), fmtClean(nRatio), ans,
	)
	return mkProblem(cid, "debye_theta_scale", kp, q, ans, ex, physMeta{
		unit:           "K",
		dimension:      "Theta",
		signConvention: "positive Debye cutoff temperature Theta_D > 0",
		coordinates:    "(c_s, n)",
		modelValidity:  "isotropic 3D Debye acoustic-phonon model",
		limitingCase:   "stiffer crystal (higher c_s) increases Theta_D linearly",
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
		"An insulating monatomic crystal has Debye temperature $\\Theta_D = %d$ K. Using the low-temperature Debye law $C_V = \\frac{12\\pi^4}{5} R (T/\\Theta_D)^3$ with $R = 8.314$ J/(mol·K), calculate its molar heat capacity at %d K in mJ/(mol·K). Round to 2 decimal places.",
		td, tK,
	)
	ex := fmt.Sprintf(
		"Evaluating $\\frac{12\\pi^4}{5}(8.314)(%d/%d)^3 \\times 10^3 = %s$ mJ/(mol·K).",
		tK, td, ans,
	)
	return mkProblem(cid, "debye_t3_cv", kp, q, ans, ex, physMeta{
		unit:           "mJ/(mol*K)",
		dimension:      "M L^2 T^-2 N^-1 Theta^-1",
		signConvention: "positive cubic phonon heat capacity C_V proportional to T^3",
		coordinates:    "(T, Theta_D)",
		modelValidity:  "low-temperature Debye limit T << Theta_D",
		limitingCase:   "T -> 0 sends C_V -> 0 as T^3 (third law)",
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
		"Calculate the lattice zero-point vibrational energy $U_{\\text{zp}} = \\frac{9}{8} n R \\Theta_D$ in kJ for %d mol of a Debye solid with Debye temperature $\\Theta_D = %d$ K. Use $R = 8.314$ J/(mol·K) and round to 2 decimal places.",
		n, td,
	)
	ex := fmt.Sprintf(
		"Substituting gives $U_{\\text{zp}} = \\frac{9}{8}(%d)(8.314)(%d)/1000 = %s$ kJ.",
		n, td, ans,
	)
	return mkProblem(cid, "debye_zero_point", kp, q, ans, ex, physMeta{
		unit:           "kJ",
		dimension:      "M L^2 T^-2",
		signConvention: "positive zero-point vibrational energy at T = 0",
		coordinates:    "(n, Theta_D)",
		modelValidity:  "3D Debye phonon spectrum with 3N modes up to omega_D",
		limitingCase:   "hbar -> 0 (classical limit) sends Theta_D -> 0 and U_zp -> 0",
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
		"A ferromagnetic Ising lattice with coordination number $z = %d$, nearest-neighbor exchange $J = %s$ meV and external field energy $h = %s$ meV starts with all spins aligned ($s_i = +1$). Compute the energy cost $\\Delta E = 2zJ + 2h$ in meV to flip one interior spin from $+1$ to $-1$. Round to 2 decimal places.",
		z, fmtClean(jVal), fmtClean(hVal),
	)
	ex := fmt.Sprintf(
		"Flipping one spin reverses %d aligned bonds ($+2zJ$) and the field term ($+2h$), giving $\\Delta E = 2(%d)(%s) + 2(%s) = %s$ meV.",
		z, z, fmtClean(jVal), fmtClean(hVal), ans,
	)
	return mkProblem(cid, "ising_flip_cost", kp, q, ans, ex, physMeta{
		unit:           "meV",
		dimension:      "M L^2 T^-2",
		signConvention: "H = -J sum s_i s_j - h sum s_i with J > 0 ferromagnetic",
		coordinates:    "(z, J, h)",
		modelValidity:  "classical nearest-neighbor Ising model on a z-coordinated lattice",
		limitingCase:   "h = 0 gives Delta E = 2 z J",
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
		"An Ising ferromagnet on a lattice with coordination number $z = %d$ has exchange coupling $J / k_B = %s$ K. Calculate its mean-field critical temperature $T_c = z J / k_B$ in K. Round to 2 decimal places.",
		z, fmtClean(jOverK),
	)
	ex := fmt.Sprintf(
		"Mean-field self-consistency gives $T_c = z(J/k_B) = %d(%s) = %s$ K.",
		z, fmtClean(jOverK), ans,
	)
	return mkProblem(cid, "ising_mf_tc", kp, q, ans, ex, physMeta{
		unit:           "K",
		dimension:      "Theta",
		signConvention: "positive mean-field Curie temperature T_c > 0 for J > 0",
		coordinates:    "(z, J / k_B)",
		modelValidity:  "Weiss mean-field approximation neglecting spatial spin fluctuations",
		limitingCase:   "J -> 0 sends T_c -> 0 (pure paramagnet)",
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
		"A mean-field Ising ferromagnet has critical temperature $T_c = %d$ K in zero external field. Using the near-critical expansion $m \\approx \\sqrt{3(1 - T/T_c)}$, calculate its spontaneous order parameter $m$ at $T = %d$ K. Round to 2 decimal places.",
		tC, tK,
	)
	ex := fmt.Sprintf(
		"With $1 - T/T_c = 1 - %d/%d$, we obtain $m = \\sqrt{3(1 - %d/%d)} = %s$.",
		tK, tC, tK, tC, ans,
	)
	return mkProblem(cid, "ising_mf_order_param", kp, q, ans, ex, physMeta{
		unit:           "1",
		dimension:      "1",
		signConvention: "positive spontaneous magnetization branch 0 < m < 1 for T < T_c",
		coordinates:    "(T, T_c)",
		modelValidity:  "Landau mean-field expansion close below T_c (beta = 1/2)",
		limitingCase:   "T -> T_c- sends m -> 0 continuously",
	}, map[string]string{
		"Tc": strconv.Itoa(tC),
		"T":  strconv.Itoa(tK),
	})
}
