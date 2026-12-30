package quantummechanics

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func foundationsConcepts() []qmGen {
	return []qmGen{
		{id: "qm.found.photoelectric", label: "Quanta of light and the photoelectric effect", gen: genPhotoelectric},
		{id: "qm.found.compton_scattering", label: "Compton scattering and photon momentum", gen: genComptonScattering},
		{id: "qm.found.de_broglie", label: "de Broglie matter waves and electron diffraction", gen: genDeBroglie},
		{id: "qm.found.wave_packets", label: "Gaussian wave packets and dispersion", gen: genWavePackets},
		{id: "qm.found.heisenberg_uncertainty", label: "Heisenberg position-momentum uncertainty relation", gen: genHeisenbergUncertainty},
		{id: "qm.found.born_rule", label: "Wavefunctions and the Born probability interpretation", gen: genBornRule},
		{id: "qm.found.tdse", label: "Time-dependent Schrodinger equation", gen: genTDSE},
		{id: "qm.found.tise_stationary", label: "Stationary states and the time-independent Schrodinger equation", gen: genTISEStationary},
		{id: "qm.found.probability_current", label: "Probability current and local conservation", gen: genProbabilityCurrent},
		{id: "qm.found.ehrenfest", label: "Expectation values and Ehrenfest's theorem", gen: genEhrenfest},
	}
}

func photonEnergyEV(lambdaNm float64) float64 {
	return (constH * constC) / (lambdaNm * 1e-9 * constEV)
}

func genPhotoelectric(kp int) generator.Problem {
	switch kp {
	case 1:
		lambda := randRange(200, 1000)
		energy := photonEnergyEV(float64(lambda))
		ans := fmt2(energy)
		return makeProblem("pe_photon_energy", kp,
			fmt.Sprintf(`A monochromatic light beam has vacuum wavelength $\lambda = %d\,\text{nm}$. Compute the energy of a single photon $E = hc/\lambda$ in electronvolts using $hc = 1.240\,\mu\text{eV}\cdot\text{m}$ with the standard constants. Round to 2 decimal places.`, lambda),
			ans,
			fmt.Sprintf(`Use $E = hc/\lambda$ with $\lambda = %d \times 10^{-9}$ m. Converting joules to electronvolts gives $E = %s$ eV.`, lambda, ans),
			physicsMeta{
				unit: "eV", dimension: "M L^2 T^-2",
				signConvention: "positive photon energy proportional to frequency and inversely proportional to wavelength",
				coordinates:    "free-space plane wave with specified vacuum wavelength",
				modelValidity:  "quantum photon picture of monochromatic electromagnetic radiation",
				limitingCase:   "E -> 0 as wavelength -> infinity; E grows linearly with frequency",
			},
			map[string]string{"lambda_nm": strconv.Itoa(lambda)},
		)
	case 2:
		phi := fmtDec(randRange(150, 600), 2)
		phiF, _ := strconv.ParseFloat(phi, 64)
		lambda0 := constH * constC / (phiF * constEV) * 1e9
		ans := fmt2(lambda0)
		return makeProblem("pe_threshold_wl", kp,
			fmt.Sprintf(`A metal has work function $\phi = %s\,\text{eV}$. Compute the photoelectric threshold wavelength $\lambda_0 = hc/\phi$ in nm. Round to 2 decimal places.`, phi),
			ans,
			fmt.Sprintf(`The threshold condition is $hc/\lambda_0 = \phi$. Solving for wavelength with $\phi = %s$ eV yields $\lambda_0 = %s$ nm.`, phi, ans),
			physicsMeta{
				unit: "nm", dimension: "L",
				signConvention: "longest wavelength capable of ejecting an electron at zero kinetic energy",
				coordinates:    "vacuum wavelength axis of incident illumination",
				modelValidity:  "ideal metal surface with a single-electron work function and no band bending",
				limitingCase:   "lambda_0 -> 0 as work function -> infinity; larger phi requires shorter wavelength",
			},
			map[string]string{"phi_eV": phi},
		)
	default:
		lambda := randRange(180, 500)
		phi := fmtDec(randRange(150, 350), 2)
		phiF, _ := strconv.ParseFloat(phi, 64)
		energy := photonEnergyEV(float64(lambda))
		for energy <= phiF+0.1 {
			lambda = randRange(180, 500)
			energy = photonEnergyEV(float64(lambda))
		}
		v0 := energy - phiF
		ans := fmt2(v0)
		return makeProblem("pe_stopping", kp,
			fmt.Sprintf(`Light of wavelength $\lambda = %d\,\text{nm}$ strikes a metal with work function $\phi = %s\,\text{eV}$. Compute the stopping potential $V_0 = (hc/\lambda - \phi)/e$ in volts. Round to 2 decimal places.`, lambda, phi),
			ans,
			fmt.Sprintf(`The photon energy is $hc/\lambda = %s$ eV. Subtracting $\phi = %s$ eV gives $K_{\max} = %s$ eV, so the stopping potential is $V_0 = %s$ V because one electron volt is the kinetic energy gained across one volt.`, fmt2(energy), phi, ans, ans),
			physicsMeta{
				unit: "V", dimension: "M L^2 T^-3 I^-1",
				signConvention: "positive retarding potential that brings the fastest emitted photoelectron to rest",
				coordinates:    "1D collection gap between photocathode and anode along the retarding field",
				modelValidity:  "Einstein photoelectric model with photon energy above work function and negligible space charge",
				limitingCase:   "V_0 -> 0 as photon energy approaches the work function",
			},
			map[string]string{"lambda_nm": strconv.Itoa(lambda), "phi_eV": phi},
		)
	}
}

func genComptonScattering(kp int) generator.Problem {
	switch kp {
	case 1:
		energyKeV := randRange(10, 1000)
		p := (float64(energyKeV) * 1e3 * constEV / constC) * 1e24
		ans := fmt2(p)
		return makeProblem("compton_momentum", kp,
			fmt.Sprintf(`An X-ray photon has energy $E = %d\,\text{keV}$. Compute its momentum magnitude $p = E/c$ in units of $10^{-24}\,\text{kg}\cdot\text{m/s}$. Round to 2 decimal places.`, energyKeV),
			ans,
			fmt.Sprintf(`Convert $E = %d\,\text{keV}$ to $%s \times 10^{-15}$ J and divide by $c$. This gives $p = %s \times 10^{-24}\,\text{kg}\cdot\text{m/s}$.`, energyKeV, fmt2(float64(energyKeV)*1e3*constEV*1e15), ans),
			physicsMeta{
				unit: "10^-24 kg m/s", dimension: "M L T^-1",
				signConvention: "positive momentum magnitude along the photon propagation direction",
				coordinates:    "free-space photon momentum vector aligned with its wavevector",
				modelValidity:  "relativistic massless photon with p = E/c in vacuum",
				limitingCase:   "p -> 0 as photon energy -> 0; no rest mass term appears",
			},
			map[string]string{"E_keV": strconv.Itoa(energyKeV)},
		)
	case 2:
		theta := fmtDec(randRange(10, 1790), 1)
		th, _ := strconv.ParseFloat(theta, 64)
		lambdaC := constH / (constMe * constC) * 1e12
		shift := lambdaC * (1.0 - math.Cos(deg2rad(th)))
		ans := fmt2(shift)
		return makeProblem("compton_shift", kp,
			fmt.Sprintf(`An X-ray photon scatters from a stationary electron through angle $\theta = %s^\circ$. Using the electron Compton wavelength $\lambda_C = h/(m_e c)$, compute the wavelength shift $\Delta\lambda = \lambda_C(1-\cos\theta)$ in pm. Round to 2 decimal places.`, theta),
			ans,
			fmt.Sprintf(`The Compton wavelength of the electron is $\lambda_C = %s$ pm. Then $\Delta\lambda = \lambda_C(1-\cos %s^\circ) = %s$ pm.`, fmt2(lambdaC), theta, ans),
			physicsMeta{
				unit: "pm", dimension: "L",
				signConvention: "positive wavelength increase for scattering angle theta between 0 and 180 degrees",
				coordinates:    "scattering plane with angle theta between incident and outgoing photon directions",
				modelValidity:  "relativistic Klein-Nishina kinematics with a stationary free electron",
				limitingCase:   "shift is zero at theta = 0 and reaches 2 lambda_C at backscattering theta = 180 degrees",
			},
			map[string]string{"theta_deg": theta},
		)
	default:
		energyKeV := randRange(50, 500)
		theta := fmtDec(randRange(10, 1790), 1)
		th, _ := strconv.ParseFloat(theta, 64)
		restKeV := constElectronRestEV / 1000.0
		ePrime := float64(energyKeV) / (1.0 + (float64(energyKeV)/restKeV)*(1.0-math.Cos(deg2rad(th))))
		ans := fmt2(ePrime)
		return makeProblem("compton_scatter_E", kp,
			fmt.Sprintf(`An X-ray photon of energy $E = %d\,\text{keV}$ scatters through angle $\theta = %s^\circ$ from a stationary electron. Using $m_e c^2 = 511\,\text{keV}$, compute the scattered photon energy $E' = E/[1 + (E/m_ec^2)(1-\cos\theta)]$ in keV. Round to 2 decimal places.`, energyKeV, theta),
			ans,
			fmt.Sprintf(`With $E = %d$ keV, $m_ec^2 = 511$ keV and $\theta = %s^\circ$, the denominator is $1 + (E/m_ec^2)(1-\cos\theta)$, giving $E' = %s$ keV. The remaining energy becomes electron recoil kinetic energy.`, energyKeV, theta, ans),
			physicsMeta{
				unit: "keV", dimension: "M L^2 T^-2",
				signConvention: "scattered photon energy is positive and less than incident energy for theta > 0",
				coordinates:    "lab frame with electron initially at rest and photon deflected by angle theta",
				modelValidity:  "special-relativistic Compton kinematics with a free electron",
				limitingCase:   "E' -> E as theta -> 0; E' -> E/(1 + 2E/(m_ec^2)) at backscattering",
			},
			map[string]string{"E_keV": strconv.Itoa(energyKeV), "theta_deg": theta},
		)
	}
}

func genDeBroglie(kp int) generator.Problem {
	switch kp {
	case 1:
		mRatio := randRange(1, 8)
		v1e5 := randRange(5, 100)
		lambdaPm := constH / (float64(mRatio) * constMe * float64(v1e5) * 1e5) * 1e12
		ans := fmt2(lambdaPm)
		return makeProblem("db_wavelength", kp,
			fmt.Sprintf(`A particle of mass $m = %d\,m_e$ moves at speed $v = %d \times 10^5\,\text{m/s}$. Compute its de Broglie wavelength $\lambda = h/(mv)$ in pm. Round to 2 decimal places.`, mRatio, v1e5),
			ans,
			fmt.Sprintf(`Substitute $m = %d \times %s$ kg and $v = %d \times 10^5$ m/s into $\lambda = h/(mv)$. This gives $\lambda = %s$ pm.`, mRatio, fmt2(constMe), v1e5, ans),
			physicsMeta{
				unit: "pm", dimension: "L",
				signConvention: "positive matter wavelength associated with momentum magnitude",
				coordinates:    "free-particle plane wave propagating along the velocity vector",
				modelValidity:  "nonrelativistic massive particle described by a de Broglie plane wave",
				limitingCase:   "lambda -> 0 as momentum -> infinity; lambda grows without bound as v -> 0",
			},
			map[string]string{"m_ratio": strconv.Itoa(mRatio), "v_1e5": strconv.Itoa(v1e5)},
		)
	case 2:
		voltage := randRange(200, 5000)
		lambdaPm := constH / math.Sqrt(2.0*constMe*constEV*float64(voltage)) * 1e12
		ans := fmt2(lambdaPm)
		return makeProblem("db_voltage", kp,
			fmt.Sprintf(`An electron is accelerated from rest through a potential difference $V = %d\,\text{V}$. Using the nonrelativistic relation $\lambda = h/\sqrt{2m_e e V}$, compute its de Broglie wavelength in pm. Round to 2 decimal places.`, voltage),
			ans,
			fmt.Sprintf(`The kinetic energy is $eV = %d$ eV. Substituting $m_e$ and $e$ gives $\lambda = %s$ pm. The nonrelativistic approximation is valid because $eV$ is far below $m_ec^2$.`, voltage, ans),
			physicsMeta{
				unit: "pm", dimension: "L",
				signConvention: "electron kinetic energy positive and equal to eV in the accelerating region",
				coordinates:    "1D acceleration axis aligned with the final electron velocity",
				modelValidity:  "nonrelativistic electron accelerated through a potential well below about 50 kV",
				limitingCase:   "lambda -> 0 as accelerating voltage grows; wavelength scales as 1/sqrt(V)",
			},
			map[string]string{"V_V": strconv.Itoa(voltage)},
		)
	default:
		n := randRange(1, 3)
		dPm := randRange(100, 500)
		theta := randRange(10, 70)
		lambdaPm := 2.0 * float64(dPm) * math.Sin(deg2rad(float64(theta))) / float64(n)
		ans := fmt2(lambdaPm)
		return makeProblem("db_bragg", kp,
			fmt.Sprintf(`Electrons of wavelength $\lambda$ illuminate a crystal with interplanar spacing $d = %d\,\text{pm}$. The $n = %d$ Bragg reflection appears at grazing angle $\theta = %d^\circ$. Compute the de Broglie wavelength $\lambda = 2d\sin\theta/n$ in pm. Round to 2 decimal places.`, dPm, n, theta),
			ans,
			fmt.Sprintf(`Solve $2d\sin\theta = n\lambda$ for wavelength: $\lambda = 2(%d)\sin(%d^\circ)/%d = %s$ pm.`, dPm, theta, n, ans),
			physicsMeta{
				unit: "pm", dimension: "L",
				signConvention: "positive wavelength satisfying constructive Bragg interference at order n",
				coordinates:    "crystal planes with grazing angle theta measured from the plane surface",
				modelValidity:  "Bragg kinematic diffraction from periodic crystal planes with elastic scattering",
				limitingCase:   "higher order n requires shorter wavelength; maximum order satisfies n lambda <= 2d",
			},
			map[string]string{"n": strconv.Itoa(n), "d_pm": strconv.Itoa(dPm), "theta_deg": strconv.Itoa(theta)},
		)
	}
}

func genWavePackets(kp int) generator.Problem {
	switch kp {
	case 1:
		sigmaX := randRange(1, 200)
		sigmaP := constHBAR / (2.0 * float64(sigmaX) * 1e-9) * 1e26
		ans := fmt2(sigmaP)
		return makeProblem("wp_momentum_spread", kp,
			fmt.Sprintf(`An unchirped Gaussian wave packet has initial position uncertainty $\sigma_x = %d\,\text{nm}$. Compute its minimum momentum uncertainty $\sigma_p = \hbar/(2\sigma_x)$ in units of $10^{-26}\,\text{kg}\cdot\text{m/s}$. Round to 2 decimal places.`, sigmaX),
			ans,
			fmt.Sprintf(`Convert $\sigma_x = %d\,\text{nm}$ to %s m and evaluate $\sigma_p = \hbar/(2\sigma_x)$. This gives $%s \times 10^{-26}\,\text{kg}\cdot\text{m/s}$.`, sigmaX, fmt2(float64(sigmaX)*1e-9), ans),
			physicsMeta{
				unit: "10^-26 kg m/s", dimension: "M L T^-1",
				signConvention: "positive momentum spread for the minimum-uncertainty Gaussian packet",
				coordinates:    "1D position-momentum conjugate pair with Gaussian envelope",
				modelValidity:  "minimum-uncertainty Gaussian state with no position-momentum correlations",
				limitingCase:   "sigma_p -> 0 as sigma_x -> infinity; narrower packets require larger momentum spread",
			},
			map[string]string{"sigma_x_nm": strconv.Itoa(sigmaX)},
		)
	case 2:
		sigma0 := randRange(1, 20)
		t := randRange(1, 200)
		tau := randRange(1, 200)
		width := float64(sigma0) * math.Sqrt(1.0+math.Pow(float64(t)/float64(tau), 2))
		ans := fmt2(width)
		return makeProblem("wp_width_evolve", kp,
			fmt.Sprintf(`A free Gaussian wave packet has initial width $\sigma_0 = %d\,\text{nm}$ and dispersion timescale $\tau = %d\,\text{fs}$. At time $t = %d\,\text{fs}$ compute its position width $\sigma_x(t) = \sigma_0\sqrt{1 + (t/\tau)^2}$ in nm. Round to 2 decimal places.`, sigma0, tau, t),
			ans,
			fmt.Sprintf(`The packet width grows quadratically in the ratio $t/\tau$: $\sigma_x = %d\sqrt{1 + (%d/%d)^2} = %s$ nm.`, sigma0, t, tau, ans),
			physicsMeta{
				unit: "nm", dimension: "L",
				signConvention: "positive root-mean-square width centered on the moving packet centroid",
				coordinates:    "1D free-space propagation coordinate x at time t",
				modelValidity:  "freely propagating Gaussian wave packet with quadratic dispersion",
				limitingCase:   "sigma_x approaches sigma_0 at t = 0 and grows linearly as sigma_0 t/tau at large t",
			},
			map[string]string{"sigma0_nm": strconv.Itoa(sigma0), "t_fs": strconv.Itoa(t), "tau_fs": strconv.Itoa(tau)},
		)
	default:
		mRatio := randRange(1, 5)
		sigma0 := randRange(1, 20)
		tauFs := 2.0 * (float64(mRatio) * constMe) * math.Pow(float64(sigma0)*1e-9, 2) / constHBAR * 1e15
		ans := fmt2(tauFs)
		return makeProblem("wp_spread_time", kp,
			fmt.Sprintf(`A Gaussian wave packet of mass $m = %d\,m_e$ has initial position width $\sigma_0 = %d\,\text{nm}$. Compute its spreading timescale $\tau = 2m\sigma_0^2/\hbar$ in fs. Round to 2 decimal places.`, mRatio, sigma0),
			ans,
			fmt.Sprintf(`Substitute $m = %d \times %s$ kg and $\sigma_0 = %s$ m into $\tau = 2m\sigma_0^2/\hbar$. This gives $\tau = %s$ fs.`, mRatio, fmt2(constMe), fmt2(float64(sigma0)*1e-9), ans),
			physicsMeta{
				unit: "fs", dimension: "T",
				signConvention: "positive characteristic dispersion time for a free Gaussian packet",
				coordinates:    "1D free-space packet centered at rest in the chosen frame",
				modelValidity:  "nonrelativistic free Schrodinger evolution with quadratic kinetic dispersion",
				limitingCase:   "tau grows linearly with mass and quadratically with initial width",
			},
			map[string]string{"m_ratio": strconv.Itoa(mRatio), "sigma0_nm": strconv.Itoa(sigma0)},
		)
	}
}

func genHeisenbergUncertainty(kp int) generator.Problem {
	switch kp {
	case 1:
		mRatio := randRange(1, 5)
		sigmaX := randRange(1, 100)
		sigmaV := constHBAR / (2.0 * float64(mRatio) * constMe * float64(sigmaX) * 1e-9) / 1000.0
		ans := fmt2(sigmaV)
		return makeProblem("heis_velocity", kp,
			fmt.Sprintf(`A particle of mass $m = %d\,m_e$ is localized with position uncertainty $\sigma_x = %d\,\text{nm}$. Compute the minimum velocity uncertainty $\sigma_v = \hbar/(2m\sigma_x)$ in km/s. Round to 2 decimal places.`, mRatio, sigmaX),
			ans,
			fmt.Sprintf(`From $\sigma_p = \hbar/(2\sigma_x)$ and $\sigma_v = \sigma_p/m$, substitute $m = %d \times %s$ kg and $\sigma_x = %s$ m. This gives $\sigma_v = %s$ km/s.`, mRatio, fmt2(constMe), fmt2(float64(sigmaX)*1e-9), ans),
			physicsMeta{
				unit: "km/s", dimension: "L T^-1",
				signConvention: "positive minimum speed uncertainty from the canonical position-momentum commutator",
				coordinates:    "1D canonical position and momentum degrees of freedom",
				modelValidity:  "Kennard-Robertson minimum-uncertainty bound for a nonrelativistic particle",
				limitingCase:   "sigma_v -> 0 as sigma_x -> infinity; tighter localization forces larger velocity spread",
			},
			map[string]string{"m_ratio": strconv.Itoa(mRatio), "sigma_x_nm": strconv.Itoa(sigmaX)},
		)
	case 2:
		mRatio := randRange(1, 4)
		sigmaPm := randRange(10, 500)
		kMin := constHBAR * constHBAR / (8.0 * float64(mRatio) * constMe * math.Pow(float64(sigmaPm)*1e-12, 2)) / constEV
		ans := fmt2(kMin)
		return makeProblem("heis_confinement", kp,
			fmt.Sprintf(`An electron-like particle of mass $m = %d\,m_e$ is confined to a region of position uncertainty $\sigma_x = %d\,\text{pm}$. Compute the minimum confinement kinetic energy $K_{\min} = \hbar^2/(8m\sigma_x^2)$ in eV. Round to 2 decimal places.`, mRatio, sigmaPm),
			ans,
			fmt.Sprintf(`Insert $m = %d \times %s$ kg and $\sigma_x = %s$ m into $K_{\min} = \hbar^2/(8m\sigma_x^2)$. Converting the result to electronvolts gives $%s$ eV.`, mRatio, fmt2(constMe), fmt2(float64(sigmaPm)*1e-12), ans),
			physicsMeta{
				unit: "eV", dimension: "M L^2 T^-2",
				signConvention: "positive kinetic energy cost of spatial localization",
				coordinates:    "1D confined region centered on the probability distribution",
				modelValidity:  "nonrelativistic uncertainty estimate for a Gaussian minimum-uncertainty state",
				limitingCase:   "K_min grows as 1/sigma_x^2 and shrinks as mass grows",
			},
			map[string]string{"m_ratio": strconv.Itoa(mRatio), "sigma_pm": strconv.Itoa(sigmaPm)},
		)
	default:
		tau := fmtDec(randRange(100, 50000), 2)
		tauF, _ := strconv.ParseFloat(tau, 64)
		dfTHz := 1000.0 / (4.0 * math.Pi * tauF)
		ans := fmt2(dfTHz)
		return makeProblem("heis_linewidth", kp,
			fmt.Sprintf(`An excited atomic state has lifetime $\tau = %s\,\text{fs}$. Using $\Delta E\,\tau \sim \hbar/2$, compute the natural frequency linewidth $\Delta f = \Delta E/h = 1/(4\pi\tau)$ in THz. Round to 2 decimal places.`, tau),
			ans,
			fmt.Sprintf(`With $\Delta E = \hbar/(2\tau)$ and $\Delta f = \Delta E/h$, the bandwidth is $\Delta f = 1/(4\pi\tau)$. For $\tau = %s$ fs this is $%s$ THz.`, tau, ans),
			physicsMeta{
				unit: "THz", dimension: "T^-1",
				signConvention: "positive natural linewidth for exponential excited-state decay",
				coordinates:    "frequency-domain spectrum of the decaying two-level transition",
				modelValidity:  "uncertainty relation for an exponentially decaying state with lifetime tau",
				limitingCase:   "Delta f -> 0 as lifetime -> infinity; short-lived states have broad lines",
			},
			map[string]string{"tau_fs": tau},
		)
	}
}

func genBornRule(kp int) generator.Problem {
	switch kp {
	case 1:
		aPm := randRange(100, 1000)
		density := 1000.0 / float64(aPm)
		ans := fmt2(density)
		return makeProblem("born_norm_density", kp,
			fmt.Sprintf(`A normalized 1D wavefunction has the exponential form $\psi(x) = A e^{-|x|/a}$ with decay length $a = %d\,\text{pm}$. Compute the probability density $|\psi(0)|^2$ at the origin in $\text{nm}^{-1}$. Round to 2 decimal places.`, aPm),
			ans,
			fmt.Sprintf(`Normalization requires $\int |A|^2 e^{-2|x|/a}\,dx = |A|^2 a = 1$, so $|\psi(0)|^2 = |A|^2 = 1/a$. With $a = %s$ nm this gives $%s\,\text{nm}^{-1}$.`, fmt2(float64(aPm)/1000.0), ans),
			physicsMeta{
				unit: "nm^-1", dimension: "L^-1",
				signConvention: "nonnegative probability density |psi|^2 at the origin",
				coordinates:    "1D Cartesian coordinate x with symmetric exponential localization",
				modelValidity:  "normalizable bound-state wavefunction on the full real line",
				limitingCase:   "density at the origin approaches zero as decay length grows without bound",
			},
			map[string]string{"a_pm": strconv.Itoa(aPm)},
		)
	case 2:
		a := randRange(1, 20)
		b := randRange(1, 20)
		prob := 1.0 - math.Exp(-2.0*float64(b)/float64(a))
		ans := fmt2(prob)
		return makeProblem("born_exponential_prob", kp,
			fmt.Sprintf(`A normalized 1D state on $[0,\infty)$ has density $|\psi(x)|^2 = (1/a)e^{-2x/a}$ with $a = %d\,\text{nm}$. Compute the probability of detecting the particle in $0 \le x \le %d\,\text{nm}$. Round to 2 decimal places.`, a, b),
			ans,
			fmt.Sprintf(`Integrate the density over the interval: $P = \int_0^{%d} (1/%d)e^{-2x/%d}\,dx = 1 - e^{-2(%d)/(%d)} = %s$.`, b, a, a, b, a, ans),
			physicsMeta{
				unit: "1 (probability)", dimension: "1",
				signConvention: "nonnegative detection probability bounded by one",
				coordinates:    "1D half-line coordinate x with detector interval [0, b]",
				modelValidity:  "Born probability rule for a normalized one-particle wavefunction",
				limitingCase:   "P -> 0 as b -> 0 and P -> 1 as b -> infinity",
			},
			map[string]string{"a_nm": strconv.Itoa(a), "b_nm": strconv.Itoa(b)},
		)
	default:
		c1 := randRange(1, 8)
		c2 := randRange(1, 8)
		e1 := randRange(1, 10)
		e2 := randRange(11, 30)
		avg := float64(e1*c1*c1+e2*c2*c2) / float64(c1*c1+c2*c2)
		ans := fmt2(avg)
		return makeProblem("born_expected_energy", kp,
			fmt.Sprintf(`An orthonormal two-level basis has energies $E_1 = %d\,\text{eV}$ and $E_2 = %d\,\text{eV}$. A state is proportional to $%d|1\rangle + %d|2\rangle$. Compute the expectation value $\langle H\rangle$ in eV from the Born probabilities. Round to 2 decimal places.`, e1, e2, c1, c2),
			ans,
			fmt.Sprintf(`The normalization is $N = %d^2 + %d^2 = %d$. The Born probabilities are $%d/%d$ and $%d/%d$, so $\langle H\rangle = (%d \cdot %d + %d \cdot %d)/%d = %s$ eV.`, c1, c2, c1*c1+c2*c2, c1*c1, c1*c1+c2*c2, c2*c2, c1*c1+c2*c2, e1, c1*c1, e2, c2*c2, c1*c1+c2*c2, ans),
			physicsMeta{
				unit: "eV", dimension: "M L^2 T^-2",
				signConvention: "energy expectation value weighted by nonnegative Born probabilities",
				coordinates:    "discrete orthonormal Hilbert-space basis",
				modelValidity:  "Born rule for a normalized superposition of energy eigenstates",
				limitingCase:   "expectation equals a single eigenenergy when one coefficient dominates",
			},
			map[string]string{"c1": strconv.Itoa(c1), "c2": strconv.Itoa(c2), "E1_eV": strconv.Itoa(e1), "E2_eV": strconv.Itoa(e2)},
		)
	}
}

func genTDSE(kp int) generator.Problem {
	switch kp {
	case 1:
		k := randRange(1, 60)
		mRatio := randRange(1, 8)
		omega := constHBAR * math.Pow(float64(k)*1e9, 2) / (2.0 * float64(mRatio) * constMe) * 1e-12
		ans := fmt2(omega)
		return makeProblem("tdse_plane_omega", kp,
			fmt.Sprintf(`A free particle of mass $m = %d\,m_e$ has the plane wave $\psi(x,t) = A e^{i(kx - \omega t)}$ with $k = %d \times 10^9\,\text{m}^{-1}$. Compute the angular frequency $\omega = \hbar k^2/(2m)$ required by the free TDSE in units of $10^{12}\,\text{rad/s}$. Round to 2 decimal places.`, mRatio, k),
			ans,
			fmt.Sprintf(`Substitute $k = %d \times 10^9\,\text{m}^{-1}$ and $m = %d \times %s$ kg into $\omega = \hbar k^2/(2m)$. This gives $%s \times 10^{12}\,\text{rad/s}$.`, k, mRatio, fmt2(constMe), ans),
			physicsMeta{
				unit: "10^12 rad/s", dimension: "T^-1",
				signConvention: "positive frequency with plane-wave phase kx - omega t for free propagation toward +x",
				coordinates:    "1D free-space coordinate x with constant potential V = 0",
				modelValidity:  "nonrelativistic free-particle Schrodinger equation",
				limitingCase:   "omega scales as k^2 for free particles and vanishes at k = 0",
			},
			map[string]string{"k_1e9": strconv.Itoa(k), "m_ratio": strconv.Itoa(mRatio)},
		)
	case 2:
		deltaE := randRange(1, 10)
		t := randRange(1, 100)
		phase := float64(deltaE) * constEV * float64(t) * 1e-15 / constHBAR
		ans := fmt2(phase)
		return makeProblem("tdse_relative_phase", kp,
			fmt.Sprintf(`A two-level superposition contains energy eigenstates separated by $\Delta E = %d\,\text{eV}$. After elapsed time $t = %d\,\text{fs}$ compute the relative phase $|\Delta E|t/\hbar$ in radians. Round to 2 decimal places.`, deltaE, t),
			ans,
			fmt.Sprintf(`Each eigenstate accrues phase $E_n t/\hbar$, so their relative phase is $\Delta E t/\hbar = (%d \times %s)(%d \times 10^{-15})/%s = %s$ rad.`, deltaE, fmt2(constEV), t, fmt2(constHBAR), ans),
			physicsMeta{
				unit: "rad", dimension: "1 (angle)",
				signConvention: "positive accumulated phase magnitude between two eigenstates",
				coordinates:    "two-dimensional energy eigenbasis with time coordinate t",
				modelValidity:  "unitary time evolution under a time-independent two-level Hamiltonian",
				limitingCase:   "phase -> 0 at t = 0 and grows linearly with time",
			},
			map[string]string{"deltaE_eV": strconv.Itoa(deltaE), "t_fs": strconv.Itoa(t)},
		)
	default:
		gamma := randRange(10, 500)
		t := randRange(10, 500)
		exponent := float64(gamma) * 1e-6 * constEV * float64(t) * 1e-15 / constHBAR
		norm := math.Exp(-exponent)
		ans := fmt2(norm)
		return makeProblem("tdse_imag_decay", kp,
			fmt.Sprintf(`A state evolves under an effective complex potential whose imaginary part gives decay rate $\Gamma = %d\,\mu\text{eV}$. Compute the remaining norm probability $N(t) = e^{-\Gamma t/\hbar}$ after $t = %d\,\text{fs}$. Round to 2 decimal places.`, gamma, t),
			ans,
			fmt.Sprintf(`The dimensionless decay exponent is $\Gamma t/\hbar = %s$. Thus $N(t) = e^{-%s} = %s$. Unlike a real potential, an imaginary optical potential removes probability.`, fmt2(exponent), fmt2(exponent), ans),
			physicsMeta{
				unit: "1 (probability)", dimension: "1",
				signConvention: "positive decay rate produces monotone loss of norm probability",
				coordinates:    "absorbing subsystem with effective optical potential",
				modelValidity:  "phenomenological exponential decay of norm for an imaginary optical potential",
				limitingCase:   "N -> 1 as Gamma or t -> 0; N -> 0 at long times",
			},
			map[string]string{"Gamma_ueV": strconv.Itoa(gamma), "t_fs": strconv.Itoa(t)},
		)
	}
}

func genTISEStationary(kp int) generator.Problem {
	switch kp {
	case 1:
		k := randRange(1, 10)
		mRatio := randRange(1, 4)
		energy := math.Pow(constHBAR*float64(k)*1e9, 2) / (2.0 * float64(mRatio) * constMe) / constEV
		ans := fmt2(energy)
		return makeProblem("tise_eigenvalue", kp,
			fmt.Sprintf(`A stationary spatial eigenfunction in a region where $V = 0$ is $\psi(x) \propto e^{ikx}$ with $k = %d \times 10^9\,\text{m}^{-1}$ for a particle of mass $m = %d\,m_e$. Compute the energy eigenvalue $E = \hbar^2 k^2/(2m)$ in eV. Round to 2 decimal places.`, k, mRatio),
			ans,
			fmt.Sprintf(`Apply $-\hbar^2/(2m)d^2/dx^2$ to $e^{ikx}$ to get $E = \hbar^2 k^2/(2m)$. Substituting $k = %d \times 10^9\,\text{m}^{-1}$ and $m = %d \times %s$ kg gives $%s$ eV.`, k, mRatio, fmt2(constMe), ans),
			physicsMeta{
				unit: "eV", dimension: "M L^2 T^-2",
				signConvention: "positive kinetic eigenvalue for a real wavenumber k",
				coordinates:    "1D constant-potential region with spatial coordinate x",
				modelValidity:  "time-independent Schrodinger equation for a free region",
				limitingCase:   "E -> 0 as k -> 0; E grows quadratically with wavenumber",
			},
			map[string]string{"k_1e9": strconv.Itoa(k), "m_ratio": strconv.Itoa(mRatio)},
		)
	case 2:
		e := randRange(2, 20)
		v := randRange(0, e-1)
		mRatio := randRange(1, 4)
		k := math.Sqrt(2.0*float64(mRatio)*constMe*float64(e-v)*constEV) / constHBAR * 1e-10
		ans := fmt2(k)
		return makeProblem("tise_wavenumber", kp,
			fmt.Sprintf(`A particle of mass $m = %d\,m_e$ has energy $E = %d\,\text{eV}$ in a region where the potential is $V = %d\,\text{eV}$. Compute the local wavenumber $k = \sqrt{2m(E-V)}/\hbar$ in units of $10^{10}\,\text{m}^{-1}$. Round to 2 decimal places.`, mRatio, e, v),
			ans,
			fmt.Sprintf(`The kinetic energy is $E - V = %d$ eV. Substituting into $k = \sqrt{2m(E-V)}/\hbar$ with $m = %d \times %s$ kg gives $%s \times 10^{10}\,\text{m}^{-1}$.`, e-v, mRatio, fmt2(constMe), ans),
			physicsMeta{
				unit: "10^10 m^-1", dimension: "L^-1",
				signConvention: "positive local wavenumber in a classically allowed region E > V",
				coordinates:    "1D coordinate x in a constant potential region",
				modelValidity:  "WKB local wavenumber for a particle with E > V",
				limitingCase:   "k -> 0 as E approaches V; becomes imaginary decay constant for E < V",
			},
			map[string]string{"E_eV": strconv.Itoa(e), "V_eV": strconv.Itoa(v), "m_ratio": strconv.Itoa(mRatio)},
		)
	default:
		k1 := randRange(2, 20)
		k2 := randRange(1, 19)
		for k1 == k2 {
			k2 = randRange(1, 19)
		}
		r := float64(k1-k2) / float64(k1+k2)
		ans := fmt2(r)
		return makeProblem("tise_match_r", kp,
			fmt.Sprintf(`A wave crosses a potential step with wavenumber $k_1 = %d \times 10^9\,\text{m}^{-1}$ on the incident side and $k_2 = %d \times 10^9\,\text{m}^{-1}$ on the transmitted side. Using continuity of $\psi$ and $\psi'$, compute the reflection amplitude $r = (k_1 - k_2)/(k_1 + k_2)$. Round to 2 decimal places.`, k1, k2),
			ans,
			fmt.Sprintf(`Matching $\psi$ and $d\psi/dx$ at the step gives $r = (k_1-k_2)/(k_1+k_2) = (%d - %d)/(%d + %d) = %s$.`, k1, k2, k1, k2, ans),
			physicsMeta{
				unit: "1 (amplitude ratio)", dimension: "1",
				signConvention: "positive r means reflected amplitude is in phase with the incident wave",
				coordinates:    "1D potential step with incident wave from the left",
				modelValidity:  "stationary matching of plane waves across an abrupt potential step",
				limitingCase:   "r -> 0 when k1 = k2; r -> 1 for an impenetrable step with k2 -> 0",
			},
			map[string]string{"k1_1e9": strconv.Itoa(k1), "k2_1e9": strconv.Itoa(k2)},
		)
	}
}

func genProbabilityCurrent(kp int) generator.Problem {
	switch kp {
	case 1:
		in := randRange(10, 200)
		out := randRange(10, 200)
		for in == out {
			out = randRange(10, 200)
		}
		rate := float64(in - out)
		ans := fmt2(rate)
		return makeProblem("cur_accum", kp,
			fmt.Sprintf(`In a 1D region probability enters at the left boundary with current $J_{\text{in}} = %d \times 10^6\,\text{s}^{-1}$ and leaves at the right boundary with $J_{\text{out}} = %d \times 10^6\,\text{s}^{-1}$. Compute the net rate of probability accumulation $dP/dt = J_{\text{in}} - J_{\text{out}}$ in units of $10^6\,\text{s}^{-1}$. Round to 2 decimal places.`, in, out),
			ans,
			fmt.Sprintf(`By the 1D continuity equation, $dP/dt = J(a) - J(b)$. Substituting gives $(%d - %d) \times 10^6\,\text{s}^{-1} = %s \times 10^6\,\text{s}^{-1}$.`, in, out, ans),
			physicsMeta{
				unit: "10^6 s^-1", dimension: "T^-1",
				signConvention: "positive when net probability flows into the region",
				coordinates:    "1D interval with boundary currents at x = a and x = b",
				modelValidity:  "unitary 1D Schrodinger evolution conserving total probability",
				limitingCase:   "dP/dt = 0 for equal inflow and outflow in a stationary state",
			},
			map[string]string{"J_in_1e6": strconv.Itoa(in), "J_out_1e6": strconv.Itoa(out)},
		)
	case 2:
		k := randRange(1, 10)
		mRatio := randRange(1, 4)
		dens := randRange(1, 20)
		j := (constHBAR * float64(k) * 1e9 / (float64(mRatio) * constMe)) * (float64(dens) * 1e6) * 1e-10
		ans := fmt2(j)
		return makeProblem("cur_plane", kp,
			fmt.Sprintf(`A 1D traveling plane wave $A e^{ikx}$ has probability density $|A|^2 = %d \times 10^6\,\text{m}^{-1}$ and wavenumber $k = %d \times 10^9\,\text{m}^{-1}$ for a particle of mass $m = %d\,m_e$. Compute the probability current $J = \hbar k|A|^2/m$ in units of $10^{10}\,\text{s}^{-1}$. Round to 2 decimal places.`, dens, k, mRatio),
			ans,
			fmt.Sprintf(`Substitute $|A|^2 = %d \times 10^6\,\text{m}^{-1}$, $k = %d \times 10^9\,\text{m}^{-1}$ and $m = %d \times %s$ kg into $J = \hbar k|A|^2/m$. This gives $%s \times 10^{10}\,\text{s}^{-1}$.`, dens, k, mRatio, fmt2(constMe), ans),
			physicsMeta{
				unit: "10^10 s^-1", dimension: "T^-1",
				signConvention: "positive current for right-moving plane wave with k > 0",
				coordinates:    "1D space with plane wave of definite wavenumber k",
				modelValidity:  "stationary free-particle plane wave in one dimension",
				limitingCase:   "J = 0 at k = 0; current reverses sign when k changes sign",
			},
			map[string]string{"k_1e9": strconv.Itoa(k), "m_ratio": strconv.Itoa(mRatio), "dens_1e6": strconv.Itoa(dens)},
		)
	default:
		k := randRange(1, 10)
		mRatio := randRange(1, 4)
		a2 := randRange(1, 20)
		b2 := randRange(1, 20)
		for a2 == b2 {
			b2 = randRange(1, 20)
		}
		j := (constHBAR * float64(k) * 1e9 / (float64(mRatio) * constMe)) * float64(a2-b2) * 1e6 * 1e-10
		ans := fmt2(j)
		return makeProblem("cur_net", kp,
			fmt.Sprintf(`A 1D superposition of counter-propagating plane waves has probability density $|A|^2 = %d \times 10^6\,\text{m}^{-1}$ for the right-moving component and $|B|^2 = %d \times 10^6\,\text{m}^{-1}$ for the left-moving component at $k = %d \times 10^9\,\text{m}^{-1}$ with mass $m = %d\,m_e$. Compute the net probability current $J = (\hbar k/m)(|A|^2 - |B|^2)$ in units of $10^{10}\,\text{s}^{-1}$. Round to 2 decimal places.`, a2, b2, k, mRatio),
			ans,
			fmt.Sprintf(`Use $J = (\hbar k/m)(|A|^2 - |B|^2)$ with $\hbar k/m$ for a mass of $%d \times %s$ kg. The two contributions subtract, giving $%s \times 10^{10}\,\text{s}^{-1}$.`, mRatio, fmt2(constMe), ans),
			physicsMeta{
				unit: "10^10 s^-1", dimension: "T^-1",
				signConvention: "positive net current for stronger right-moving component",
				coordinates:    "1D counter-propagating plane-wave superposition",
				modelValidity:  "stationary superposition of free plane waves with real amplitudes",
				limitingCase:   "J = 0 for equal counter-propagating amplitudes or a real standing wave",
			},
			map[string]string{"k_1e9": strconv.Itoa(k), "m_ratio": strconv.Itoa(mRatio), "A2_1e6": strconv.Itoa(a2), "B2_1e6": strconv.Itoa(b2)},
		)
	}
}

func genEhrenfest(kp int) generator.Problem {
	switch kp {
	case 1:
		aCm := randRange(1, 50)
		bCm := aCm + randRange(1, 60)
		variance := math.Pow(float64(bCm-aCm), 2) / 12.0
		ans := fmt2(variance)
		return makeProblem("eh_var_uniform", kp,
			fmt.Sprintf(`A particle has a uniform position probability density on the interval $[%d, %d]\,\text{cm}$. Compute its position variance $\sigma_x^2$ in $\text{cm}^2$. Round to 2 decimal places.`, aCm, bCm),
			ans,
			fmt.Sprintf(`For a uniform distribution on $[a,b]$, $\langle x^2\rangle - \langle x\rangle^2 = (b-a)^2/12$. With $b - a = %d$ cm this gives $\sigma_x^2 = %s\,\text{cm}^2$.`, bCm-aCm, ans),
			physicsMeta{
				unit: "cm^2", dimension: "L^2",
				signConvention: "nonnegative variance of position about its mean",
				coordinates:    "1D interval [a, b] with uniform probability density",
				modelValidity:  "stationary broad wave packet approximated by a uniform density on [a,b]",
				limitingCase:   "variance -> 0 as interval width -> 0 and scales as width squared",
			},
			map[string]string{"a_cm": strconv.Itoa(aCm), "b_cm": strconv.Itoa(bCm)},
		)
	case 2:
		linear := randNonZero(-20, 20)
		quad := randRange(1, 20)
		xCm := randRange(1, 100)
		force := -(float64(linear) + 2.0*float64(quad)*(float64(xCm)/100.0))
		ans := fmt2(force)
		return makeProblem("eh_force_poly", kp,
			fmt.Sprintf(`A particle moves in the potential $V(x) = (%d\,\text{N})x + (%d\,\text{N/m})x^2$ with $x$ in meters. If its position expectation value is $\langle x\rangle = %d\,\text{cm}$, compute the expectation value of the force $\langle F\rangle = -\langle dV/dx\rangle$ in newtons. Round to 2 decimal places.`, linear, quad, xCm),
			ans,
			fmt.Sprintf(`Differentiate the quadratic potential to get $dV/dx = %d + 2(%d)x$. At $x = %s$ m this is $dV/dx = %s$ N, so $\langle F\rangle = -dV/dx = %s$ N.`, linear, quad, fmt2(float64(xCm)/100.0), fmt2(-force), ans),
			physicsMeta{
				unit: "N", dimension: "M L T^-2",
				signConvention: "force points opposite the potential gradient; negative force is toward -x",
				coordinates:    "1D Cartesian coordinate x with polynomial potential V(x)",
				modelValidity:  "Ehrenfest theorem for a narrow packet with negligible position spread in V''",
				limitingCase:   "force is constant -linear when the quadratic coefficient vanishes",
			},
			map[string]string{"A_N": strconv.Itoa(linear), "B_Nm": strconv.Itoa(quad), "x_cm": strconv.Itoa(xCm)},
		)
	default:
		energy := randRange(2, 100)
		k := randRange(2, 6)
		t := float64(k) * float64(energy) / float64(k+2)
		ans := fmt2(t)
		return makeProblem("eh_virial", kp,
			fmt.Sprintf(`A stationary state has total energy $E = %d\,\text{eV}$ in the power-law potential $V(x) = c|x|^%d$. Using the quantum virial theorem $2\langle T\rangle = k\langle V\rangle$, compute the kinetic energy expectation value $\langle T\rangle$ in eV. Round to 2 decimal places.`, energy, k),
			ans,
			fmt.Sprintf(`The virial theorem gives $2\langle T\rangle = %d\langle V\rangle$ and $\langle T\rangle + \langle V\rangle = E$. Solving yields $\langle T\rangle = kE/(k+2) = %d(%d)/(%d+2) = %s$ eV.`, k, k, energy, k, ans),
			physicsMeta{
				unit: "eV", dimension: "M L^2 T^-2",
				signConvention: "positive kinetic energy for a bound stationary state in a power-law well",
				coordinates:    "1D power-law potential symmetric about x = 0",
				modelValidity:  "virial theorem for a stationary eigenstate in a homogeneous power-law potential",
				limitingCase:   "harmonic k = 2 gives equal kinetic and potential energy; hard-well limit k -> infinity gives T -> E",
			},
			map[string]string{"E_eV": strconv.Itoa(energy), "k": strconv.Itoa(k)},
		)
	}
}
