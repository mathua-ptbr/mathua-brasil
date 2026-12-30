package quantummechanics

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func oneDConcepts() []qmGen {
	return []qmGen{
		{id: "qm.oned.infinite_well", label: "Infinite square well and quantized energies", gen: genInfiniteWell},
		{id: "qm.oned.finite_well", label: "Finite square well and bound-state parity", gen: genFiniteWell},
		{id: "qm.oned.step_potential", label: "Step potentials, reflection and transmission", gen: genStepPotential},
		{id: "qm.oned.tunneling", label: "Potential barriers and quantum tunneling", gen: genTunneling},
		{id: "qm.oned.delta_potential", label: "Delta-function well and barrier potentials", gen: genDeltaPotential},
		{id: "qm.oned.qho_analytic", label: "Quantum harmonic oscillator analytic eigenfunctions", gen: genQHOAnalytic},
		{id: "qm.oned.qho_ladder", label: "Creation and annihilation ladder operators", gen: genQHOLadder},
		{id: "qm.oned.coherent_states", label: "Coherent states of the harmonic oscillator", gen: genCoherentStates},
		{id: "qm.oned.scattering_matrix", label: "One-dimensional scattering and transfer matrices", gen: genScatteringMatrix},
		{id: "qm.oned.double_well", label: "Double-well tunneling and level splitting", gen: genDoubleWell},
	}
}

func wellEnergyEV(n float64, mRatio float64, lengthM float64) float64 {
	return math.Pow(math.Pi*constHBAR*n, 2) / (2.0 * mRatio * constMe * lengthM * lengthM) / constEV
}

func genInfiniteWell(kp int) generator.Problem {
	switch kp {
	case 1:
		n := randRange(1, 8)
		mRatio := randRange(1, 4)
		lPm := randRange(100, 800)
		energy := wellEnergyEV(float64(n), float64(mRatio), float64(lPm)*1e-12)
		ans := fmt2(energy)
		return makeProblem("iw_energy", kp,
			fmt.Sprintf(`A particle of mass $m = %d\,m_e$ is confined to an infinite square well of width $L = %d\,\text{pm}$. Compute the energy eigenvalue $E_n = n^2\pi^2\hbar^2/(2mL^2)$ for $n = %d$ in eV. Round to 2 decimal places.`, mRatio, lPm, n),
			ans,
			fmt.Sprintf(`The infinite-well energy formula gives $E_%d = %d^2\pi^2\hbar^2/[2(%d \times %s)(%s)^2]$. Converting from joules to electronvolts yields $%s$ eV.`, n, n, mRatio, fmt2(constMe), fmt2(float64(lPm)*1e-12), ans),
			physicsMeta{
				unit: "eV", dimension: "M L^2 T^-2",
				signConvention: "positive bound-state energy measured from the well bottom",
				coordinates:    "1D well of width L with rigid walls at x = 0 and x = L",
				modelValidity:  "infinite-depth square well with nonrelativistic particle",
				limitingCase:   "E_n scales as n^2 and as 1/(mL^2); ground state has no node",
			},
			map[string]string{"n": strconv.Itoa(n), "m_ratio": strconv.Itoa(mRatio), "L_pm": strconv.Itoa(lPm)},
		)
	case 2:
		lNm := randRange(1, 10)
		n := randRange(2, 8)
		x := float64(lNm) / float64(n)
		ans := fmt2(x)
		return makeProblem("iw_first_node", kp,
			fmt.Sprintf(`A particle occupies eigenstate $n = %d$ of an infinite square well of width $L = %d\,\text{nm}$. Compute the position of the first interior node from the left wall in nm. Round to 2 decimal places.`, n, lNm),
			ans,
			fmt.Sprintf(`The eigenfunction is proportional to $\sin(n\pi x/L)$, whose interior zeros occur at $x_j = jL/n$ for $j = 1, \ldots, n-1$. The first is $x_1 = L/n = %d/%d = %s$ nm.`, lNm, n, ans),
			physicsMeta{
				unit: "nm", dimension: "L",
				signConvention: "position measured from the left wall at x = 0",
				coordinates:    "1D well interval 0 <= x <= L",
				modelValidity:  "stationary eigenfunction of the 1D infinite square well",
				limitingCase:   "first node approaches the wall as n grows and approaches L/2 for n = 2",
			},
			map[string]string{"L_nm": strconv.Itoa(lNm), "n": strconv.Itoa(n)},
		)
	default:
		n := randRange(1, 8)
		k := randRange(3, 10)
		prob := 1.0/float64(k) - math.Sin(2.0*math.Pi*float64(n)/float64(k))/(2.0*math.Pi*float64(n))
		ans := fmt2(prob)
		return makeProblem("iw_interval_prob", kp,
			fmt.Sprintf(`A particle is in eigenstate $n = %d$ of an infinite square well of width $L$. Compute the probability of finding it in the left interval $0 \le x \le L/%d$. Round to 2 decimal places.`, n, k),
			ans,
			fmt.Sprintf(`Integrate $(2/L)\sin^2(n\pi x/L)$ from $0$ to $L/%d$: $P = 1/%d - \sin(2\pi n/%d)/(2\pi n)$. Substituting $n = %d$ gives $%s$.`, k, k, k, n, ans),
			physicsMeta{
				unit: "1 (probability)", dimension: "1",
				signConvention: "nonnegative probability for the interval from the left wall",
				coordinates:    "1D well coordinate x in [0, L]",
				modelValidity:  "normalized infinite-well eigenstate with uniform normalization 2/L",
				limitingCase:   "probability approaches 1/k for high n as the density becomes classical",
			},
			map[string]string{"n": strconv.Itoa(n), "k": strconv.Itoa(k)},
		)
	}
}

func genFiniteWell(kp int) generator.Problem {
	switch kp {
	case 1:
		v0 := randRange(2, 20)
		e := randRange(1, v0-1)
		mRatio := randRange(1, 4)
		kappa := math.Sqrt(2.0*float64(mRatio)*constMe*float64(v0-e)*constEV) / constHBAR
		depthPm := 1.0 / kappa * 1e12
		ans := fmt2(depthPm)
		return makeProblem("fw_penetration", kp,
			fmt.Sprintf(`A particle of mass $m = %d\,m_e$ has bound energy $E = %d\,\text{eV}$ in a finite square well of depth $V_0 = %d\,\text{eV}$. Compute the evanescent penetration depth $1/\kappa$ outside the well in pm, where $\kappa = \sqrt{2m(V_0-E)}/\hbar$. Round to 2 decimal places.`, mRatio, e, v0),
			ans,
			fmt.Sprintf(`The decay constant is $\kappa = \sqrt{2(%d \times %s)(%d - %d)\,\text{eV}}/\hbar$. Its reciprocal is $1/\kappa = %s$ pm.`, mRatio, fmt2(constMe), v0, e, ans),
			physicsMeta{
				unit: "pm", dimension: "L",
				signConvention: "positive evanescent decay length into a classically forbidden region",
				coordinates:    "1D barrier coordinate measured outward from the well edge",
				modelValidity:  "nonrelativistic finite square well with E below the barrier height",
				limitingCase:   "penetration depth -> infinity as E approaches V0; shrinks as mass or barrier height grows",
			},
			map[string]string{"V0_eV": strconv.Itoa(v0), "E_eV": strconv.Itoa(e), "m_ratio": strconv.Itoa(mRatio)},
		)
	case 2:
		aPm := randRange(50, 500)
		mRatio := randRange(1, 4)
		v0 := randRange(1, 20)
		z0 := float64(aPm) * 1e-12 * math.Sqrt(2.0*float64(mRatio)*constMe*float64(v0)*constEV) / constHBAR
		ans := fmt2(z0)
		return makeProblem("fw_z0", kp,
			fmt.Sprintf(`A finite square well of half-width $a = %d\,\text{pm}$ and depth $V_0 = %d\,\text{eV}$ holds a particle of mass $m = %d\,m_e$. Compute the dimensionless well strength $z_0 = a\sqrt{2mV_0}/\hbar$. Round to 2 decimal places.`, aPm, v0, mRatio),
			ans,
			fmt.Sprintf(`Substitute $a = %s$ m and $V_0 = %s$ J into $z_0 = a\sqrt{2mV_0}/\hbar$. With $m = %d \times %s$ kg this gives $z_0 = %s$.`, fmt2(float64(aPm)*1e-12), fmt2(float64(v0)*constEV), mRatio, fmt2(constMe), ans),
			physicsMeta{
				unit: "1 (dimensionless)", dimension: "1",
				signConvention: "positive well strength for attractive finite square well depth V0 > 0",
				coordinates:    "1D symmetric well with half-width a and compact support [-a, a]",
				modelValidity:  "nonrelativistic symmetric finite square well with constant depth",
				limitingCase:   "z0 -> 0 as well shrinks or deepens to zero; large z0 approaches infinite well",
			},
			map[string]string{"a_pm": strconv.Itoa(aPm), "m_ratio": strconv.Itoa(mRatio), "V0_eV": strconv.Itoa(v0)},
		)
	default:
		aPm := randRange(50, 500)
		mRatio := randRange(1, 4)
		v0 := randRange(1, 20)
		var z0 float64
		var ratio float64
		for {
			z0 = float64(aPm) * 1e-12 * math.Sqrt(2.0*float64(mRatio)*constMe*float64(v0)*constEV) / constHBAR
			ratio = 2.0 * z0 / math.Pi
			if math.Abs(ratio-math.Round(ratio)) > 1e-4 {
				break
			}
			aPm = randRange(50, 500)
			v0 = randRange(1, 20)
		}
		count := int(math.Ceil(ratio))
		ans := strconv.Itoa(count)
		return makeProblem("fw_count", kp,
			fmt.Sprintf(`A finite square well of half-width $a = %d\,\text{pm}$ and depth $V_0 = %d\,\text{eV}$ holds a particle of mass $m = %d\,m_e$. With $z_0 = a\sqrt{2mV_0}/\hbar$, compute the total number of bound states $N = \lceil 2z_0/\pi \rceil$. Enter an integer.`, aPm, v0, mRatio),
			ans,
			fmt.Sprintf(`Compute $z_0 = %s$ from the given half-width, depth and mass. Then $2z_0/\pi = %s$, whose ceiling is $%s$ bound states.`, fmt2(z0), fmt2(ratio), ans),
			physicsMeta{
				unit: "1 (count)", dimension: "1",
				signConvention: "integer count of bound states below V0 including both parities",
				coordinates:    "1D symmetric finite square well [-a, a]",
				modelValidity:  "nonrelativistic 1D finite square well with depth V0 > 0",
				limitingCase:   "N = 1 for weak wells with z0 < pi/2; N grows linearly with sqrt(m V0) a",
			},
			map[string]string{"a_pm": strconv.Itoa(aPm), "m_ratio": strconv.Itoa(mRatio), "V0_eV": strconv.Itoa(v0)},
		)
	}
}

func genStepPotential(kp int) generator.Problem {
	switch kp {
	case 1:
		e := randRange(2, 80)
		v0 := randRange(1, e-1)
		ratio := math.Sqrt(float64(e-v0) / float64(e))
		r := math.Pow((1.0-ratio)/(1.0+ratio), 2)
		ans := fmt2(r * 100.0)
		return makeProblem("step_R", kp,
			fmt.Sprintf(`A particle of energy $E = %d\,\text{eV}$ encounters an upward potential step of height $V_0 = %d\,\text{eV}$ with $E > V_0$. Compute the reflection probability $R = [(k_1-k_2)/(k_1+k_2)]^2$ as a percentage. Round to 2 decimal places.`, e, v0),
			ans,
			fmt.Sprintf(`For $E > V_0$, $k_2/k_1 = \sqrt{(E-V_0)/E} = %s$. Substituting into $R = ((1-k_2/k_1)/(1+k_2/k_1))^2$ gives $R = %s$, which is %s percent.`, fmt2(ratio), fmt2(r), ans),
			physicsMeta{
				unit: "percent", dimension: "1",
				signConvention: "nonnegative reflection probability for incidence from the left",
				coordinates:    "1D potential step at x = 0 with incident wave from x < 0",
				modelValidity:  "stationary scattering from an abrupt 1D potential step with E > V0",
				limitingCase:   "R -> 0 as E >> V0 or V0 -> 0; R -> 1 as E approaches V0 from above",
			},
			map[string]string{"E_eV": strconv.Itoa(e), "V0_eV": strconv.Itoa(v0)},
		)
	case 2:
		e := randRange(2, 80)
		v0 := randRange(1, e-1)
		ratio := math.Sqrt(float64(e-v0) / float64(e))
		tAmp := 2.0 / (1.0 + ratio)
		ans := fmt2(tAmp)
		return makeProblem("step_t_amp", kp,
			fmt.Sprintf(`A particle of energy $E = %d\,\text{eV}$ crosses an upward potential step of height $V_0 = %d\,\text{eV}$. Compute the transmitted wave amplitude ratio $t = 2k_1/(k_1+k_2)$ at the step. Round to 2 decimal places.`, e, v0),
			ans,
			fmt.Sprintf(`Divide numerator and denominator by $k_1$ to get $t = 2/(1 + k_2/k_1)$, with $k_2/k_1 = \sqrt{(E-V_0)/E} = %s$. Hence $t = %s$.`, fmt2(ratio), ans),
			physicsMeta{
				unit: "1 (amplitude ratio)", dimension: "1",
				signConvention: "positive transmitted amplitude coefficient relative to incident amplitude",
				coordinates:    "1D potential step at x = 0 with transmitted wave for x > 0",
				modelValidity:  "stationary matching of psi and psi-prime across a potential step with E > V0",
				limitingCase:   "t -> 2 at a downward step with k2 >> k1; t -> 1 as V0 -> 0",
			},
			map[string]string{"E_eV": strconv.Itoa(e), "V0_eV": strconv.Itoa(v0)},
		)
	default:
		v0 := randRange(2, 80)
		e := randRange(1, v0-1)
		delta := -2.0 * math.Atan(math.Sqrt(float64(v0-e)/float64(e))) * 180.0 / math.Pi
		ans := fmt2(delta)
		return makeProblem("step_phase", kp,
			fmt.Sprintf(`A particle of energy $E = %d\,\text{eV}$ encounters a potential step of height $V_0 = %d\,\text{eV}$ with $E < V_0$. Compute the reflected-wave phase shift $\delta = -2\arctan(\kappa/k_1)$ in degrees, where $\kappa/k_1 = \sqrt{(V_0-E)/E}$. Round to 2 decimal places.`, e, v0),
			ans,
			fmt.Sprintf(`The ratio is $\kappa/k_1 = \sqrt{(%d-%d)/%d} = %s$. Thus $\delta = -2\arctan(%s) = %s^\circ$.`, v0, e, e, fmt2(math.Sqrt(float64(v0-e)/float64(e))), fmt2(math.Sqrt(float64(v0-e)/float64(e))), ans),
			physicsMeta{
				unit: "deg", dimension: "1 (angle)",
				signConvention: "negative phase shift for total reflection below an upward step",
				coordinates:    "1D step at x = 0 with total reflection on the incident side",
				modelValidity:  "stationary below-step scattering with evanescent tail and unit reflectance",
				limitingCase:   "delta -> 0 as E approaches V0; delta approaches -180 degrees as E -> 0",
			},
			map[string]string{"E_eV": strconv.Itoa(e), "V0_eV": strconv.Itoa(v0)},
		)
	}
}

func genTunneling(kp int) generator.Problem {
	switch kp {
	case 1:
		mRatio := randRange(1, 3)
		e := randRange(2, 12)
		v0 := e + randRange(1, 5)
		aPm := randRange(10, 120)
		kappa := math.Sqrt(2.0*float64(mRatio)*constMe*float64(v0-e)*constEV) / constHBAR
		sh := math.Sinh(kappa * float64(aPm) * 1e-12)
		trans := 1.0 / (1.0 + float64(v0*v0)/(4.0*float64(e*(v0-e)))*sh*sh)
		ans := fmt2(trans * 100.0)
		return makeProblem("tun_exact_T", kp,
			fmt.Sprintf(`A particle of mass $m = %d\,m_e$ with energy $E = %d\,\text{eV}$ tunnels through a rectangular barrier of height $V_0 = %d\,\text{eV}$ and width $a = %d\,\text{pm}$. Compute the exact transmission probability as a percentage using $T = [1 + V_0^2\sinh^2(\kappa a)/(4E(V_0-E))]^{-1}$. Round to 2 decimal places.`, mRatio, e, v0, aPm),
			ans,
			fmt.Sprintf(`The decay constant is $\kappa = \sqrt{2m(V_0-E)}/\hbar = %s\,\text{m}^{-1}$, so $\kappa a = %s$. Substituting into the exact rectangular-barrier formula gives $T = %s$ which is %s percent.`, fmt2(kappa), fmt2(kappa*float64(aPm)*1e-12), fmt2(trans), ans),
			physicsMeta{
				unit: "percent", dimension: "1",
				signConvention: "nonnegative transmission probability for barrier incidence from the left",
				coordinates:    "1D rectangular barrier of width a centered on a potential plateau",
				modelValidity:  "exact stationary scattering from a rectangular barrier with E < V0",
				limitingCase:   "T -> 0 as barrier width or height grows; T approaches the threshold formula as E -> V0",
			},
			map[string]string{"m_ratio": strconv.Itoa(mRatio), "E_eV": strconv.Itoa(e), "V0_eV": strconv.Itoa(v0), "a_pm": strconv.Itoa(aPm)},
		)
	case 2:
		mRatio := randRange(1, 3)
		e := randRange(1, 10)
		v0 := e + randRange(1, 4)
		aPm := randRange(10, 80)
		kappa := math.Sqrt(2.0*float64(mRatio)*constMe*float64(v0-e)*constEV) / constHBAR
		ratio := math.Exp(-2.0 * kappa * float64(aPm) * 1e-12)
		ans := fmt2(ratio)
		return makeProblem("tun_thick_ratio", kp,
			fmt.Sprintf(`In the thick-barrier limit $T \propto e^{-2\kappa a}$ a barrier of width $a = %d\,\text{pm}$ has height $V_0 = %d\,\text{eV}$ and a particle of energy $E = %d\,\text{eV}$ and mass $m = %d\,m_e$ tunnels through it. Compute the ratio $T(2a)/T(a)$ of transmissions when the width is doubled. Round to 2 decimal places.`, aPm, v0, e, mRatio),
			ans,
			fmt.Sprintf(`In the exponential approximation the prefactor is unchanged when only the width doubles, so $T(2a)/T(a) = e^{-2\kappa a}$. With $\kappa = \sqrt{2m(V_0-E)}/\hbar = %s\,\text{m}^{-1}$ this ratio is $%s$.`, fmt2(kappa), ans),
			physicsMeta{
				unit: "1 (transmission ratio)", dimension: "1",
				signConvention: "positive ratio less than one for doubled barrier width",
				coordinates:    "1D rectangular barrier with widths a and 2a",
				modelValidity:  "thick-barrier WKB exponential approximation with kappa*a >> 1",
				limitingCase:   "ratio -> 1 as kappa*a -> 0; ratio -> 0 exponentially as barrier widens",
			},
			map[string]string{"m_ratio": strconv.Itoa(mRatio), "E_eV": strconv.Itoa(e), "V0_eV": strconv.Itoa(v0), "a_pm": strconv.Itoa(aPm)},
		)
	default:
		v0 := randRange(1, 20)
		n := randRange(1, 5)
		mRatio := randRange(1, 4)
		aPm := randRange(100, 800)
		kin := wellEnergyEV(float64(n), float64(mRatio), float64(aPm)*1e-12)
		resonance := float64(v0) + kin
		ans := fmt2(resonance)
		return makeProblem("tun_resonant", kp,
			fmt.Sprintf(`A particle of mass $m = %d\,m_e$ moves above a rectangular barrier of height $V_0 = %d\,\text{eV}$ and width $a = %d\,\text{pm}$. Compute the $n = %d$ above-barrier transmission resonance energy $E_n = V_0 + n^2\pi^2\hbar^2/(2ma^2)$ in eV. Round to 2 decimal places.`, mRatio, v0, aPm, n),
			ans,
			fmt.Sprintf(`Transmission reaches unity when the above-barrier wave accumulates an integer number of half-wavelengths. Thus $E_n = %d + %s = %s$ eV.`, v0, fmt2(kin), ans),
			physicsMeta{
				unit: "eV", dimension: "M L^2 T^-2",
				signConvention: "positive resonance energy above the barrier plateau V0",
				coordinates:    "1D rectangular barrier of width a with above-barrier wave k2",
				modelValidity:  "above-barrier scattering with E > V0 and transmission resonances",
				limitingCase:   "resonances approach V0 for wide barriers; spacing grows as 1/(m a^2)",
			},
			map[string]string{"V0_eV": strconv.Itoa(v0), "n": strconv.Itoa(n), "m_ratio": strconv.Itoa(mRatio), "a_pm": strconv.Itoa(aPm)},
		)
	}
}

func genDeltaPotential(kp int) generator.Problem {
	switch kp {
	case 1:
		alpha := randRange(1, 10)
		mRatio := randRange(1, 4)
		coeff := 2.0 * (float64(mRatio) * constMe) * (float64(alpha) * constEV * 1e-9) / (constHBAR * constHBAR) * 1e-10
		ans := fmt2(coeff)
		return makeProblem("delta_jump", kp,
			fmt.Sprintf(`A particle of mass $m = %d\,m_e$ encounters an attractive delta potential of strength $\alpha = %d\,\text{eV}\cdot\text{nm}$. Compute the derivative-jump coefficient $(2m\alpha/\hbar^2)$ in units of $10^{10}\,\text{m}^{-1}$ from $\psi'(0^+)-\psi'(0^-) = (2m\alpha/\hbar^2)\psi(0)$. Round to 2 decimal places.`, mRatio, alpha),
			ans,
			fmt.Sprintf(`Convert $\alpha = %d\,\text{eV}\cdot\text{nm}$ to %s J$\cdot$m. Then $2m\alpha/\hbar^2$ with $m = %d \times %s$ kg equals $%s \times 10^{10}\,\text{m}^{-1}$.`, alpha, fmt2(float64(alpha)*constEV*1e-9), mRatio, fmt2(constMe), ans),
			physicsMeta{
				unit: "10^10 m^-1", dimension: "L^-1",
				signConvention: "positive jump coefficient for attractive delta well with alpha > 0",
				coordinates:    "1D coordinate x with singular potential at x = 0",
				modelValidity:  "zero-range delta potential with continuous psi and finite derivative jump",
				limitingCase:   "coefficient vanishes as alpha -> 0; grows linearly with alpha and mass",
			},
			map[string]string{"alpha_eVnm": strconv.Itoa(alpha), "m_ratio": strconv.Itoa(mRatio)},
		)
	case 2:
		alphaMeVnm := randRange(10, 100)
		mRatio := randRange(1, 4)
		alphaEVnm := float64(alphaMeVnm) * 1e-3
		alphaJm := alphaEVnm * constEV * 1e-9
		ebMeV := (float64(mRatio) * constMe) * alphaJm * alphaJm / (2.0 * constHBAR * constHBAR) / constEV * 1000.0
		ans := fmt2(ebMeV)
		return makeProblem("delta_binding", kp,
			fmt.Sprintf(`An attractive delta well has strength $\alpha = %d\,\text{meV}\cdot\text{nm}$ for a particle of mass $m = %d\,m_e$. Compute its bound-state binding energy magnitude $E_b = m\alpha^2/(2\hbar^2)$ in meV. Round to 2 decimal places.`, alphaMeVnm, mRatio),
			ans,
			fmt.Sprintf(`Convert $\alpha = %d \times 10^{-3}\,\text{eV}\cdot\text{nm}$ to SI units and use $E_b = m\alpha^2/(2\hbar^2)$ with $m = %d \times %s$ kg. Converting the result to meV gives $%s$ meV.`, alphaMeVnm, mRatio, fmt2(constMe), ans),
			physicsMeta{
				unit: "meV", dimension: "M L^2 T^-2",
				signConvention: "positive binding energy magnitude with bound energy E = -E_b below zero",
				coordinates:    "1D symmetric delta well centered at x = 0",
				modelValidity:  "single bound state of an attractive 1D delta potential",
				limitingCase:   "E_b scales as alpha^2 and as mass; no bound state exists for repulsive alpha",
			},
			map[string]string{"alpha_meVnm": strconv.Itoa(alphaMeVnm), "m_ratio": strconv.Itoa(mRatio)},
		)
	default:
		alphaMeVnm := randRange(10, 80)
		eMeV := randRange(1, 200)
		mRatio := randRange(1, 4)
		alphaJm := float64(alphaMeVnm) * 1e-3 * constEV * 1e-9
		ebMeV := (float64(mRatio) * constMe) * alphaJm * alphaJm / (2.0 * constHBAR * constHBAR) / constEV * 1000.0
		trans := float64(eMeV) / (float64(eMeV) + ebMeV)
		ans := fmt2(trans)
		return makeProblem("delta_T", kp,
			fmt.Sprintf(`A particle of mass $m = %d\,m_e$ scatters above a delta potential of strength magnitude $|\alpha| = %d\,\text{meV}\cdot\text{nm}$ at energy $E = %d\,\text{meV}$. With $|E_b| = m\alpha^2/(2\hbar^2)$, compute the transmission probability $T = E/(E + |E_b|)$. Round to 2 decimal places.`, mRatio, alphaMeVnm, eMeV),
			ans,
			fmt.Sprintf(`The binding energy scale is $|E_b| = %s$ meV. Therefore $T = %d/(%d + %s) = %s$. Attractive and repulsive delta potentials of equal magnitude give the same transmission.`, fmt2(ebMeV), eMeV, eMeV, fmt2(ebMeV), ans),
			physicsMeta{
				unit: "1 (probability)", dimension: "1",
				signConvention: "nonnegative transmission probability identical for attractive and repulsive signs",
				coordinates:    "1D delta scatterer at x = 0 with incident wave from the left",
				modelValidity:  "stationary scattering from a zero-range delta potential",
				limitingCase:   "T -> 1 as E >> |E_b|; T -> 0 as E -> 0",
			},
			map[string]string{"alpha_meVnm": strconv.Itoa(alphaMeVnm), "E_meV": strconv.Itoa(eMeV), "m_ratio": strconv.Itoa(mRatio)},
		)
	}
}

func qhoLengthPm(mRatio int, omega1e14 int) float64 {
	return math.Sqrt(constHBAR/(float64(mRatio)*constMe*float64(omega1e14)*1e14)) * 1e12
}

func genQHOAnalytic(kp int) generator.Problem {
	switch kp {
	case 1:
		mRatio := randRange(1, 4)
		omega := randRange(1, 10)
		x0 := qhoLengthPm(mRatio, omega)
		ans := fmt2(x0)
		return makeProblem("qho_x0", kp,
			fmt.Sprintf(`A harmonic oscillator of mass $m = %d\,m_e$ has angular frequency $\omega = %d \times 10^{14}\,\text{rad/s}$. Compute its characteristic length $x_0 = \sqrt{\hbar/(m\omega)}$ in pm. Round to 2 decimal places.`, mRatio, omega),
			ans,
			fmt.Sprintf(`Substitute $m = %d \times %s$ kg and $\omega = %d \times 10^{14}\,\text{rad/s}$ into $x_0 = \sqrt{\hbar/(m\omega)}$. This gives $x_0 = %s$ pm.`, mRatio, fmt2(constMe), omega, ans),
			physicsMeta{
				unit: "pm", dimension: "L",
				signConvention: "positive oscillator length scale from the Gaussian ground state",
				coordinates:    "1D harmonic coordinate x centered at the potential minimum",
				modelValidity:  "nonrelativistic quantum harmonic oscillator with quadratic potential",
				limitingCase:   "x0 shrinks as mass or frequency increases",
			},
			map[string]string{"m_ratio": strconv.Itoa(mRatio), "omega_1e14": strconv.Itoa(omega)},
		)
	case 2:
		mRatio := randRange(1, 4)
		omega := randRange(1, 10)
		xNode := qhoLengthPm(mRatio, omega) * math.Sqrt(1.5)
		ans := fmt2(xNode)
		return makeProblem("qho_H3_node", kp,
			fmt.Sprintf(`A harmonic oscillator of mass $m = %d\,m_e$ has angular frequency $\omega = %d \times 10^{14}\,\text{rad/s}$. Compute the larger positive zero of the $n = 3$ Hermite polynomial in pm, using $H_3(\xi) = 8\xi^3 - 12\xi$ and $x = x_0\xi$. Round to 2 decimal places.`, mRatio, omega),
			ans,
			fmt.Sprintf(`The positive root of $8\xi^3 - 12\xi = 0$ is $\xi = \sqrt{3/2} = %s$. With $x_0 = %s$ pm the node lies at $x = %s$ pm.`, fmt2(math.Sqrt(1.5)), fmt2(qhoLengthPm(mRatio, omega)), ans),
			physicsMeta{
				unit: "pm", dimension: "L",
				signConvention: "positive position of the outer node relative to the well center",
				coordinates:    "1D harmonic coordinate x with dimensionless xi = x/x0",
				modelValidity:  "analytic quantum harmonic oscillator eigenfunction with Hermite-Gauss form",
				limitingCase:   "node positions scale with x0 and vanish as x0 -> 0",
			},
			map[string]string{"m_ratio": strconv.Itoa(mRatio), "omega_1e14": strconv.Itoa(omega)},
		)
	default:
		n := randRange(0, 8)
		mRatio := randRange(1, 4)
		omega := randRange(1, 10)
		xTp := qhoLengthPm(mRatio, omega) * math.Sqrt(float64(2*n+1))
		ans := fmt2(xTp)
		return makeProblem("qho_turning", kp,
			fmt.Sprintf(`A harmonic oscillator of mass $m = %d\,m_e$ and angular frequency $\omega = %d \times 10^{14}\,\text{rad/s}$ is in eigenstate $n = %d$. Compute its classical turning point $x_{\text{tp}} = x_0\sqrt{2n+1}$ in pm. Round to 2 decimal places.`, mRatio, omega, n),
			ans,
			fmt.Sprintf(`With $x_0 = \sqrt{\hbar/(m\omega)} = %s$ pm and $n = %d$, the turning point is $x_{\text{tp}} = x_0\sqrt{%d} = %s$ pm.`, fmt2(qhoLengthPm(mRatio, omega)), n, 2*n+1, ans),
			physicsMeta{
				unit: "pm", dimension: "L",
				signConvention: "positive classical turning point distance from the oscillator center",
				coordinates:    "1D harmonic coordinate x with symmetric turning points +/- x_tp",
				modelValidity:  "quantum harmonic oscillator eigenstate matched to classical energy E_n",
				limitingCase:   "ground-state turning point equals x0; grows as sqrt(2n+1)",
			},
			map[string]string{"n": strconv.Itoa(n), "m_ratio": strconv.Itoa(mRatio), "omega_1e14": strconv.Itoa(omega)},
		)
	}
}

func genQHOLadder(kp int) generator.Problem {
	switch kp {
	case 1:
		n := randRange(1, 20)
		c1 := randRange(1, 5)
		c2 := randRange(1, 5)
		normSq := c1*c1*n + c2*c2*(n+1)
		ans := strconv.Itoa(normSq)
		return makeProblem("qho_norm_ladder", kp,
			fmt.Sprintf(`For a harmonic oscillator Fock state $|n\rangle$ with $n = %d$, consider the state $(%d\,a + %d\,a^\dagger)|n\rangle$. Compute its squared norm using $a|n\rangle = \sqrt{n}|n-1\rangle$ and $a^\dagger|n\rangle = \sqrt{n+1}|n+1\rangle$. Enter an integer.`, n, c1, c2),
			ans,
			fmt.Sprintf(`The two resulting kets $|n-1\rangle$ and $|n+1\rangle$ are orthogonal, so the squared norm is $%d^2 n + %d^2(n+1) = %d \times %d + %d \times %d = %s$.`, c1, c2, c1*c1, n, c2*c2, n+1, ans),
			physicsMeta{
				unit: "1 (norm squared)", dimension: "1",
				signConvention: "positive squared norm from orthogonal ladder outcomes",
				coordinates:    "discrete Fock basis with number operator N = a^dagger a",
				modelValidity:  "bosonic ladder algebra [a, a^dagger] = 1 on number states",
				limitingCase:   "pure annihilation term contributes n while pure creation contributes n+1",
			},
			map[string]string{"n": strconv.Itoa(n), "c1": strconv.Itoa(c1), "c2": strconv.Itoa(c2)},
		)
	case 2:
		k := randRange(1, 3)
		n := randRange(k, 20)
		normSq := fallingInt(n, k)
		ans := strconv.Itoa(normSq)
		return makeProblem("qho_apply_ak", kp,
			fmt.Sprintf(`A harmonic oscillator is in Fock state $|n\rangle$ with $n = %d$. Apply the annihilation operator $k = %d$ times to form $a^{%d}|n\rangle$. Compute its squared norm $\langle n|(a^\dagger)^{%d}a^{%d}|n\rangle$. Enter an integer.`, n, k, k, k, k),
			ans,
			fmt.Sprintf(`Each application lowers the quantum number and multiplies by its square root: $a^%d|%d\rangle = \sqrt{%d!/(%d-%d)!}|%d-%d\rangle$. Squaring the coefficient gives $%s$.`, k, n, n, n, k, n, k, ans),
			physicsMeta{
				unit: "1 (norm squared)", dimension: "1",
				signConvention: "positive squared norm of the lowered number state",
				coordinates:    "discrete Fock ladder with lowering operator a",
				modelValidity:  "bosonic annihilation operator acting on an occupation-number eigenstate",
				limitingCase:   "norm squared vanishes if k > n; equals n for a single application",
			},
			map[string]string{"n": strconv.Itoa(n), "k": strconv.Itoa(k)},
		)
	default:
		n := randRange(0, 30)
		ratio := 0.75 * float64(2*n*n+2*n+1)
		ans := fmt2(ratio)
		return makeProblem("qho_x4_expect", kp,
			fmt.Sprintf(`For a harmonic oscillator Fock state $|n\rangle$ with $n = %d$, compute the dimensionless ratio $\langle x^4\rangle/x_0^4$, where $x_0 = \sqrt{\hbar/(m\omega)}$. Round to 2 decimal places.`, n),
			ans,
			fmt.Sprintf(`Normal ordering gives $\langle n|(a+a^\dagger)^4|n\rangle = 6n^2+6n+3$ and $x = (x_0/\sqrt{2})(a+a^\dagger)$. Hence $\langle x^4\rangle/x_0^4 = (3/4)(2n^2+2n+1) = %s$ for $n = %d$.`, ans, n),
			physicsMeta{
				unit: "1 (dimensionless)", dimension: "1",
				signConvention: "positive fourth moment of the position operator",
				coordinates:    "1D harmonic oscillator coordinate x scaled by x0",
				modelValidity:  "normal-ordered ladder evaluation in a number eigenstate",
				limitingCase:   "ground state gives 3/4; grows quadratically with n in the classical limit",
			},
			map[string]string{"n": strconv.Itoa(n)},
		)
	}
}

func genCoherentStates(kp int) generator.Problem {
	switch kp {
	case 1:
		aRe := randRange(1, 15)
		aIm := randRange(1, 15)
		mean := aRe*aRe + aIm*aIm
		ans := strconv.Itoa(mean)
		return makeProblem("coh_mean_n", kp,
			fmt.Sprintf(`A harmonic-oscillator coherent state has complex amplitude $\alpha = %d + %di$. Compute the mean excitation number $\bar{n} = |\alpha|^2$. Enter an integer.`, aRe, aIm),
			ans,
			fmt.Sprintf(`For a coherent state the photon number follows a Poisson distribution with mean $\bar{n} = |\alpha|^2 = a^2 + b^2 = %d^2 + %d^2 = %s$.`, aRe, aIm, ans),
			physicsMeta{
				unit: "1 (mean excitation number)", dimension: "1",
				signConvention: "nonnegative mean occupation number from squared coherent amplitude",
				coordinates:    "complex alpha-plane of coherent-state amplitudes",
				modelValidity:  "harmonic oscillator coherent state with Poissonian Fock statistics",
				limitingCase:   "vacuum limit alpha = 0 gives zero mean excitation; energy grows as alpha squared",
			},
			map[string]string{"alpha_re": strconv.Itoa(aRe), "alpha_im": strconv.Itoa(aIm)},
		)
	case 2:
		aRe := randRange(1, 8)
		aIm := randRange(1, 8)
		theta := randRange(15, 345)
		ratio := math.Sqrt2 * (float64(aRe)*math.Cos(deg2rad(float64(theta))) + float64(aIm)*math.Sin(deg2rad(float64(theta))))
		ans := fmt2(ratio)
		return makeProblem("coh_x_ratio", kp,
			fmt.Sprintf(`A coherent state has $\alpha = %d + %di$ and evolves as $\alpha(t) = \alpha e^{-i\omega t}$. At phase $\omega t = %d^\circ$, compute $\langle x(t)\rangle/x_0 = \sqrt{2}\,\mathrm{Re}[\alpha e^{-i\omega t}]$. Round to 2 decimal places.`, aRe, aIm, theta),
			ans,
			fmt.Sprintf(`The real part of $\alpha e^{-i\omega t}$ is $a\cos\theta + b\sin\theta$ with $a = %d$, $b = %d$ and $\theta = %d^\circ$. Multiplying by $\sqrt{2}$ gives $%s$.`, aRe, aIm, theta, ans),
			physicsMeta{
				unit: "1 (ratio to x0)", dimension: "1",
				signConvention: "positive displacement toward +x; oscillates sinusoidally with phase omega t",
				coordinates:    "1D harmonic coordinate x scaled by oscillator length x0",
				modelValidity:  "coherent state with minimum uncertainty at every time t",
				limitingCase:   "amplitude grows with |alpha|; trajectory is the classical harmonic orbit",
			},
			map[string]string{"alpha_re": strconv.Itoa(aRe), "alpha_im": strconv.Itoa(aIm), "theta_deg": strconv.Itoa(theta)},
		)
	default:
		dRe := randRange(1, 15)
		dIm := randRange(0, 15)
		prob := math.Exp(-(float64(dRe*dRe+dIm*dIm) / 100.0))
		ans := fmt2(prob)
		return makeProblem("coh_overlap", kp,
			fmt.Sprintf(`Two coherent states have amplitudes that differ by $\Delta\alpha = (%d + %di)/10$. Compute the squared overlap $|\langle\beta|\alpha\rangle|^2 = e^{-|\alpha-\beta|^2}$. Round to 2 decimal places.`, dRe, dIm),
			ans,
			fmt.Sprintf(`The squared amplitude distance is $|\Delta\alpha|^2 = (%d^2 + %d^2)/100 = %s$. Hence the squared overlap is $e^{-%s} = %s$.`, dRe, dIm, fmt2(float64(dRe*dRe+dIm*dIm)/100.0), fmt2(float64(dRe*dRe+dIm*dIm)/100.0), ans),
			physicsMeta{
				unit: "1 (probability)", dimension: "1",
				signConvention: "nonnegative overlap probability in [0,1]",
				coordinates:    "complex alpha-plane with distance between coherent amplitudes",
				modelValidity:  "nonorthogonal coherent states generated by the displacement operator",
				limitingCase:   "overlap equals 1 for identical amplitudes; vanishes for widely separated alpha",
			},
			map[string]string{"d10_re": strconv.Itoa(dRe), "d10_im": strconv.Itoa(dIm)},
		)
	}
}

func genScatteringMatrix(kp int) generator.Problem {
	switch kp {
	case 1:
		rPct := fmtDec(randRange(50, 950), 1)
		r, _ := strconv.ParseFloat(rPct, 64)
		tPct := 100.0 - r
		ans := fmt2(tPct)
		return makeProblem("sm_unitarity", kp,
			fmt.Sprintf(`A one-dimensional lossless scatterer has reflection probability $R = %s$ percent. Using S-matrix unitarity $|r|^2 + |t|^2 = 1$, compute the transmission probability $T$ in percent. Round to 2 decimal places.`, rPct),
			ans,
			fmt.Sprintf(`Unitarity preserves total flux, so $T = 1 - R = 100 - %s = %s$ percent.`, rPct, ans),
			physicsMeta{
				unit: "percent", dimension: "1",
				signConvention: "nonnegative transmission probability complementary to reflection",
				coordinates:    "1D two-port scattering channel with left and right leads",
				modelValidity:  "unitary elastic single-channel scattering without absorption",
				limitingCase:   "T = 1 for a transparent scatterer and T = 0 for a perfect reflector",
			},
			map[string]string{"R_pct": rPct},
		)
	case 2:
		a := randRange(1, 8)
		b := randRange(1, 8)
		c := randRange(1, 8)
		d := randRange(1, 8)
		for a*d-b*c == 0 {
			d = randRange(1, 8)
		}
		det := a*d - b*c
		ans := strconv.Itoa(det)
		return makeProblem("sm_det", kp,
			fmt.Sprintf(`A one-dimensional transfer matrix is $M = \begin{pmatrix}%d & %d\\ %d & %d\end{pmatrix}$. Compute its determinant $\det M = ad - bc$. Enter an integer.`, a, b, c, d),
			ans,
			fmt.Sprintf(`Evaluate $\det M = (%d)(%d) - (%d)(%d) = %s$. For a lossless transfer matrix the determinant equals one in the flux-normalized basis.`, a, d, b, c, ans),
			physicsMeta{
				unit: "1 (determinant)", dimension: "1",
				signConvention: "signed determinant; +1 corresponds to flux-conserving transfer",
				coordinates:    "2x2 transfer-matrix basis linking left and right wave amplitudes",
				modelValidity:  "constant-coefficient 1D scattering composed of drift and barrier segments",
				limitingCase:   "det M = 1 for lossless propagation; det = 0 is singular and noninvertible",
			},
			map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "d": strconv.Itoa(d)},
		)
	default:
		m21 := randRange(1, 50)
		m22 := m21 + randRange(1, 50)
		rPct := 100.0 * float64(m21*m21) / float64(m22*m22)
		ans := fmt2(rPct)
		return makeProblem("sm_reflect_R", kp,
			fmt.Sprintf(`A 1D transfer matrix has magnitude entries $|M_{21}| = %d$ and $|M_{22}| = %d$. Compute the reflection probability $R = |M_{21}|^2/|M_{22}|^2$ as a percentage. Round to 2 decimal places.`, m21, m22),
			ans,
			fmt.Sprintf(`The transfer-matrix relation gives $R = |M_{21}|^2/|M_{22}|^2 = %d^2/%d^2 = %s$ which is %s percent. The transmission probability is $1/|M_{22}|^2$.`, m21, m22, fmt2(float64(m21*m21)/float64(m22*m22)), ans),
			physicsMeta{
				unit: "percent", dimension: "1",
				signConvention: "nonnegative reflection probability for flux-normalized matrix entries",
				coordinates:    "1D scattering with transfer matrix relating left and right traveling amplitudes",
				modelValidity:  "lossless one-channel scattering with |M22|^2 - |M21|^2 >= 1",
				limitingCase:   "R -> 0 when M21 -> 0 for a transparent resonance; R approaches 100 percent as M21 approaches M22",
			},
			map[string]string{"M21": strconv.Itoa(m21), "M22": strconv.Itoa(m22)},
		)
	}
}

func genDoubleWell(kp int) generator.Problem {
	switch kp {
	case 1:
		e0 := randRange(10, 200)
		delta := randRange(1, 40)
		eMinus := float64(e0) + float64(delta)/2.0
		ans := fmt2(eMinus)
		return makeProblem("dw_antisym", kp,
			fmt.Sprintf(`A symmetric double-well system has mean level energy $E_0 = %d\,\text{meV}$ and tunnel splitting $\Delta = %d\,\text{meV}$, with energies $E_\pm = E_0 \mp \Delta/2$. Compute the antisymmetric level energy $E_-$ in meV. Round to 2 decimal places.`, e0, delta),
			ans,
			fmt.Sprintf(`The antisymmetric combination has one more node and lies higher: $E_- = E_0 + \Delta/2 = %d + %d/2 = %s$ meV.`, e0, delta, ans),
			physicsMeta{
				unit: "meV", dimension: "M L^2 T^-2",
				signConvention: "antisymmetric state lies above the symmetric state by Delta",
				coordinates:    "two-state tunneling basis with left and right localized wells",
				modelValidity:  "two-state tunneling model for a symmetric double well with small splitting",
				limitingCase:   "Delta -> 0 restores exact degeneracy of isolated wells",
			},
			map[string]string{"E0_meV": strconv.Itoa(e0), "Delta_meV": strconv.Itoa(delta)},
		)
	case 2:
		delta := randRange(10, 200)
		t := randRange(10, 200)
		arg := float64(delta) * 1e-6 * float64(t) * 1e-12 / (2.0 * (constHBAR / constEV))
		prob := math.Pow(math.Cos(arg), 2)
		ans := fmt2(prob)
		return makeProblem("dw_osc_prob", kp,
			fmt.Sprintf(`A particle starts in the left well of a symmetric double well with tunnel splitting $\Delta = %d\,\mu\text{eV}$. At time $t = %d\,\text{ps}$ compute the left-well probability $P_L(t) = \cos^2(\Delta t/(2\hbar))$. Round to 2 decimal places.`, delta, t),
			ans,
			fmt.Sprintf(`The phase argument is $\Delta t/(2\hbar) = %s$ rad. Squaring its cosine gives $P_L = %s$. The particle oscillates coherently between the two wells.`, fmt2(arg), ans),
			physicsMeta{
				unit: "1 (probability)", dimension: "1",
				signConvention: "nonnegative left-well occupation probability starting at P_L(0) = 1",
				coordinates:    "two-dimensional left-right localized basis of the double well",
				modelValidity:  "coherent two-state Rabi oscillation with negligible decoherence",
				limitingCase:   "P_L oscillates between 1 and 0 with period 2pi hbar/Delta",
			},
			map[string]string{"Delta_ueV": strconv.Itoa(delta), "t_ps": strconv.Itoa(t)},
		)
	default:
		delta := randRange(1, 30)
		bias := randRange(1, 30)
		pmax := float64(delta*delta) / float64(bias*bias+delta*delta)
		ans := fmt2(pmax)
		return makeProblem("dw_transfer_max", kp,
			fmt.Sprintf(`An asymmetric double well has tunnel coupling $\Delta = %d\,\text{meV}$ and energy bias $\delta = %d\,\text{meV}$ between the wells. Compute the maximum right-well transfer probability $P_{R,\max} = \Delta^2/(\delta^2 + \Delta^2)$ starting from the left well. Round to 2 decimal places.`, delta, bias),
			ans,
			fmt.Sprintf(`Detuning suppresses complete transfer, giving $P_{R,\max} = %d^2/(%d^2 + %d^2) = %s$. The splitting is $\sqrt{\delta^2+\Delta^2}$.`, delta, bias, delta, ans),
			physicsMeta{
				unit: "1 (probability)", dimension: "1",
				signConvention: "nonnegative maximum transfer probability bounded by one",
				coordinates:    "two-level left-right basis with detuning delta and coupling Delta",
				modelValidity:  "two-state avoided-crossing model with constant tunnel coupling",
				limitingCase:   "P_max = 1 at zero bias and vanishes as |delta| >> Delta",
			},
			map[string]string{"coupling_meV": strconv.Itoa(delta), "bias_meV": strconv.Itoa(bias)},
		)
	}
}
