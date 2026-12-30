package quantummechanics

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func spinConcepts() []qmGen {
	return []qmGen{
		{id: "qm.spin.spin_pauli", label: "Electron spin-half and Pauli matrices", gen: genSpinPauli},
		{id: "qm.spin.stern_gerlach", label: "Stern-Gerlach quantization and sequential measurement", gen: genSternGerlach},
		{id: "qm.spin.addition_angmom", label: "Addition of angular momentum and Clebsch-Gordan series", gen: genAdditionAngMom},
		{id: "qm.spin.identical_particles", label: "Identical particles, bosons, fermions and Pauli exclusion", gen: genIdenticalParticles},
		{id: "qm.spin.perturbation_nondeg", label: "Time-independent nondegenerate perturbation theory", gen: genPerturbationNondeg},
		{id: "qm.spin.perturbation_deg", label: "Degenerate perturbation theory and fine structure", gen: genPerturbationDeg},
		{id: "qm.spin.variational_principle", label: "Rayleigh-Ritz variational principle", gen: genVariationalPrinciple},
		{id: "qm.spin.wkb_approximation", label: "WKB semiclassical approximation and quantization", gen: genWKBApproximation},
		{id: "qm.spin.fermi_golden_rule", label: "Time-dependent perturbations and Fermi's golden rule", gen: genFermiGoldenRule},
		{id: "qm.spin.entanglement_bell", label: "Quantum entanglement and Bell inequalities", gen: genEntanglementBell},
	}
}

func genSpinPauli(kp int) generator.Problem {
	switch kp {
	case 1:
		a := randRange(1, 8)
		bx := randRange(-5, 5)
		by := randRange(-5, 5)
		bz := randRange(-5, 5)
		det := a*a - (bx*bx + by*by + bz*bz)
		ans := strconv.Itoa(det)
		return makeProblem("sp_det", kp,
			fmt.Sprintf(`A two-level operator is $M = %d\,I + (%d)\sigma_x + (%d)\sigma_y + (%d)\sigma_z$. Using the Pauli algebra $\sigma_i^2 = I$ and $\sigma_i\sigma_j = i\epsilon_{ijk}\sigma_k$ for $i \neq j$, compute $\det M$. Enter an integer.`, a, bx, by, bz),
			ans,
			fmt.Sprintf(`The matrix $M$ has eigenvalues $a \pm |\mathbf{b}|$, so $\det M = a^2 - (b_x^2 + b_y^2 + b_z^2) = %d^2 - (%d^2 + %d^2 + %d^2) = %s$.`, a, bx, by, bz, ans),
			physicsMeta{
				unit: "1 (determinant)", dimension: "1",
				signConvention: "signed determinant; negative when the vector part dominates the scalar part",
				coordinates:    "2x2 complex matrix basis spanned by I and the Pauli matrices",
				modelValidity:  "spin-half operator algebra with Hermitian Pauli matrices",
				limitingCase:   "det = a^2 when vector coefficients vanish; det = -|b|^2 for a = 0",
			},
			map[string]string{"a": strconv.Itoa(a), "bx": strconv.Itoa(bx), "by": strconv.Itoa(by), "bz": strconv.Itoa(bz)},
		)
	case 2:
		theta := randRange(5, 175)
		probPct := 100.0 * math.Pow(math.Cos(deg2rad(float64(theta))/2.0), 2)
		ans := fmt2(probPct)
		return makeProblem("sp_prob_theta", kp,
			fmt.Sprintf(`An electron is in the spin-up state along $+z$. A Stern-Gerlach analyzer is oriented at angle $\theta = %d^\circ$ from $+z$. Compute the probability of measuring spin $+\hbar/2$ along the analyzer axis as a percentage. Round to 2 decimal places.`, theta),
			ans,
			fmt.Sprintf(`The spin-up eigenstate overlap has squared modulus $\cos^2(\theta/2)$. For $\theta = %d^\circ$ this is $%s$ percent. Note the half-angle dependence, unlike Malus law for classical polarization.`, theta, ans),
			physicsMeta{
				unit: "percent", dimension: "1",
				signConvention: "nonnegative projection probability onto the +hbar/2 eigenstate of n.S",
				coordinates:    "Bloch sphere with polar angle theta from the z-axis",
				modelValidity:  "spin-half projective measurement along a unit analyzer axis n",
				limitingCase:   "probability is 100 percent at theta = 0 and 0 percent at theta = 180 degrees",
			},
			map[string]string{"theta_deg": strconv.Itoa(theta)},
		)
	default:
		alpha := randRange(5, 355)
		ratio := math.Cos(deg2rad(float64(alpha)))
		ans := fmt2(ratio)
		return makeProblem("sp_rotation", kp,
			fmt.Sprintf(`The spin-up state along $+z$ is rotated about the x-axis by angle $\alpha = %d^\circ$ using the SU(2) operator $U_x(\alpha) = \cos(\alpha/2)I - i\sin(\alpha/2)\sigma_x$. Compute the resulting expectation ratio $\langle S_z\rangle/(\hbar/2)$. Round to 2 decimal places.`, alpha),
			ans,
			fmt.Sprintf(`The rotated Bloch vector has z-component $\cos\alpha$. For $\alpha = %d^\circ$ this gives $\langle S_z\rangle/(\hbar/2) = %s$. A full $360^\circ$ rotation returns the spinor only up to a minus sign.`, alpha, ans),
			physicsMeta{
				unit: "1 (ratio to hbar/2)", dimension: "1",
				signConvention: "signed projection on +z; positive for spin aligned partly upward",
				coordinates:    "Bloch sphere rotated about the x-axis by angle alpha",
				modelValidity:  "SU(2) spin-half rotation with double-cover periodicity 4pi",
				limitingCase:   "ratio is +1 at alpha = 0 and 360 degrees; -1 at alpha = 180 degrees",
			},
			map[string]string{"alpha_deg": strconv.Itoa(alpha)},
		)
	}
}

func genSternGerlach(kp int) generator.Problem {
	switch kp {
	case 1:
		grad := randRange(50, 300)
		lCm := randRange(10, 40)
		mAmu := randRange(20, 200)
		v := randRange(300, 1000)
		zUm := constMuB * float64(grad) * math.Pow(float64(lCm)*1e-2, 2) / (2.0 * (float64(mAmu) * constAmp) * float64(v*v)) * 1e6
		ans := fmt2(zUm)
		return makeProblem("sg_deflection", kp,
			fmt.Sprintf(`A silver atom of mass $M = %d\,\text{u}$ travels at $v = %d\,\text{m/s}$ through a Stern-Gerlach magnet of length $L = %d\,\text{cm}$ with field gradient $dB/dz = %d\,\text{T/m}$. Taking magnetic moment $\mu_B$, compute the deflection $z = \mu_B (dB/dz)L^2/(2Mv^2)$ in micrometers. Round to 2 decimal places.`, mAmu, v, lCm, grad),
			ans,
			fmt.Sprintf(`The force is $F_z = \mu_B dB/dz$ and the transit time is $L/v$, so deflection is $\frac{1}{2}(F_z/M)(L/v)^2 = %s\,\mu\text{m}$. Substitute $\mu_B = %s$ J/T and $M = %d \times %s$ kg.`, ans, fmt2(constMuB), mAmu, fmt2(constAmp)),
			physicsMeta{
				unit: "um", dimension: "L",
				signConvention: "positive deflection toward the direction of increasing field for spin projection +hbar/2",
				coordinates:    "transverse z-axis along the inhomogeneous magnetic field gradient",
				modelValidity:  "semiclassical small-deflection beam split with constant field gradient and uniform speed",
				limitingCase:   "deflection vanishes as velocity grows and as beam length shrinks",
			},
			map[string]string{"grad_Tm": strconv.Itoa(grad), "L_cm": strconv.Itoa(lCm), "M_amu": strconv.Itoa(mAmu), "v_ms": strconv.Itoa(v)},
		)
	case 2:
		alpha := randRange(5, 175)
		beta := randRange(5, 175)
		prob := 100.0 * math.Pow(math.Cos(deg2rad(float64(alpha-beta))/2.0), 2)
		ans := fmt2(prob)
		return makeProblem("sg_tilt", kp,
			fmt.Sprintf(`A spin-half beam polarized along an axis at polar angle $\alpha = %d^\circ$ enters an analyzer oriented at polar angle $\beta = %d^\circ$. Compute the transmission probability $(1 + \cos(\alpha-\beta))/2$ as a percentage. Round to 2 decimal places.`, alpha, beta),
			ans,
			fmt.Sprintf(`The overlap between spin coherent directions is $\cos^2((\alpha-\beta)/2)$. With $\alpha-\beta = %d^\circ$ this gives $%s$ percent.`, alpha-beta, ans),
			physicsMeta{
				unit: "percent", dimension: "1",
				signConvention: "nonnegative transmission probability for the chosen analyzer output channel",
				coordinates:    "two analyzer axes in the same polar plane with Bloch angles alpha and beta",
				modelValidity:  "spin-half projective filter transmission with ideal polarizer and analyzer",
				limitingCase:   "probability is 100 percent for parallel axes and 0 percent for antiparallel axes",
			},
			map[string]string{"alpha_deg": strconv.Itoa(alpha), "beta_deg": strconv.Itoa(beta)},
		)
	default:
		theta := randRange(5, 170)
		phi := randRange(5, 170)
		prob := 50.0 * math.Pow(math.Cos(deg2rad(float64(theta))/2.0), 2) * math.Pow(math.Cos(deg2rad(float64(phi-theta))/2.0), 2)
		ans := fmt2(prob)
		return makeProblem("sg_cascade", kp,
			fmt.Sprintf(`An unpolarized spin-half beam passes through three sequential Stern-Gerlach filters whose axes are at angles $0^\circ$, $\theta = %d^\circ$ and $\phi = %d^\circ$. Compute the fraction of the initial beam surviving all three filters as a percentage, using $\frac{1}{2}\cos^2(\theta/2)\cos^2((\phi-\theta)/2)$. Round to 2 decimal places.`, theta, phi),
			ans,
			fmt.Sprintf(`The first filter passes half of an unpolarized beam. The next two project with factors $\cos^2(%d^\circ/2)$ and $\cos^2((%d-%d)^\circ/2)$. Multiplying by 100 gives $%s$ percent.`, theta, phi, theta, ans),
			physicsMeta{
				unit: "percent", dimension: "1",
				signConvention: "nonnegative cumulative survival fraction relative to the unpolarized input beam",
				coordinates:    "sequence of three coplanar analyzer axes at relative Bloch angles",
				modelValidity:  "ideal spin-half projective filters with no decoherence between stages",
				limitingCase:   "survival vanishes for orthogonal consecutive axes and approaches 50 percent when all axes align",
			},
			map[string]string{"theta_deg": strconv.Itoa(theta), "phi_deg": strconv.Itoa(phi)},
		)
	}
}

func genAdditionAngMom(kp int) generator.Problem {
	switch kp {
	case 1:
		j1Two := randRange(1, 12)
		j2Two := randRange(1, 12)
		count := j1Two
		if j2Two < count {
			count = j2Two
		}
		count++
		ans := strconv.Itoa(count)
		return makeProblem("add_multiplets", kp,
			fmt.Sprintf(`Two angular momenta have values $j_1 = %d/2$ and $j_2 = %d/2$. Using the triangle rule, compute the number of distinct coupled total-$j$ multiplets $\min(2j_1,2j_2) + 1$ allowed by their addition. Enter an integer.`, j1Two, j2Two),
			ans,
			fmt.Sprintf(`The allowed total quantum numbers run in unit steps from $|j_1-j_2|$ to $j_1+j_2$. Counting them gives $\min(%d,%d)+1 = %s$ multiplets.`, j1Two, j2Two, ans),
			physicsMeta{
				unit: "1 (multiplet count)", dimension: "1",
				signConvention: "nonnegative integer count of allowed total-j multiplets",
				coordinates:    "uncoupled spin basis |j1,m1>|j2,m2> coupled into total J",
				modelValidity:  "quantum angular-momentum addition with nonnegative j1 and j2",
				limitingCase:   "one multiplet when one angular momentum vanishes; count grows with the smaller spin",
			},
			map[string]string{"j1_2": strconv.Itoa(j1Two), "j2_2": strconv.Itoa(j2Two)},
		)
	case 2:
		j1 := randRange(1, 6)
		j2 := randRange(1, 6)
		lo := j1 - j2
		if lo < 0 {
			lo = -lo
		}
		j := randRange(lo, j1+j2)
		eigen := 0.5 * float64(j*(j+1)-j1*(j1+1)-j2*(j2+1))
		ans := fmt2(eigen)
		return makeProblem("add_dot", kp,
			fmt.Sprintf(`Two angular momenta $j_1 = %d$ and $j_2 = %d$ are coupled to total $j = %d$. Compute the eigenvalue of $J_1\cdot J_2$ in units of $\hbar^2$ using $(1/2)[j(j+1) - j_1(j_1+1) - j_2(j_2+1)]$. Round to 2 decimal places.`, j1, j2, j),
			ans,
			fmt.Sprintf(`Substitute $j_1 = %d$, $j_2 = %d$ and $j = %d$: $\langle J_1\cdot J_2\rangle/\hbar^2 = \frac{1}{2}[%d - %d - %d] = %s$.`, j1, j2, j, j*(j+1), j1*(j1+1), j2*(j2+1), ans),
			physicsMeta{
				unit: "hbar^2", dimension: "M^2 L^4 T^-2",
				signConvention: "signed coupling eigenvalue; negative for antiparallel coupling",
				coordinates:    "coupled total-J eigenbasis built from uncoupled |j1,m1>|j2,m2>",
				modelValidity:  "angular-momentum recoupling identity J = J1 + J2 with J1.J2 = (J^2-J1^2-J2^2)/2",
				limitingCase:   "stretched coupling j = j1 + j2 maximizes the dot-product eigenvalue; antiparallel coupling minimizes it",
			},
			map[string]string{"j1": strconv.Itoa(j1), "j2": strconv.Itoa(j2), "j": strconv.Itoa(j)},
		)
	default:
		alpha := randRange(5, 175)
		beta := randRange(5, 175)
		probPct := 50.0 * math.Pow(math.Sin(deg2rad(float64(beta-alpha))/2.0), 2)
		ans := fmt2(probPct)
		return makeProblem("add_singlet_prob", kp,
			fmt.Sprintf(`Two spin-half particles are prepared in product spin states $|\psi_1\rangle = \cos(\theta_1/2)|\uparrow\rangle + \sin(\theta_1/2)|\downarrow\rangle$ with $\theta_1 = %d^\circ$ and $\theta_2 = %d^\circ$. Compute the probability that a total-spin measurement finds the singlet $s = 0$, namely $\frac{1}{2}\sin^2((\theta_2-\theta_1)/2)$, as a percentage. Round to 2 decimal places.`, alpha, beta),
			ans,
			fmt.Sprintf(`The singlet is $(|\uparrow\downarrow\rangle - |\downarrow\uparrow\rangle)/\sqrt{2}$, whose overlap with the product state is $\sin((\theta_2-\theta_1)/2)/\sqrt{2}$. Squaring and converting to percent gives $%s$ percent.`, ans),
			physicsMeta{
				unit: "percent", dimension: "1",
				signConvention: "nonnegative probability of projecting two spin-half particles onto the singlet",
				coordinates:    "product spin basis parameterized by Bloch polar angles theta1 and theta2",
				modelValidity:  "Clebsch-Gordan expansion of two spin-half product states in the coupled basis",
				limitingCase:   "probability vanishes for identical spin orientations and reaches 50 percent for opposite orientations",
			},
			map[string]string{"alpha_deg": strconv.Itoa(alpha), "beta_deg": strconv.Itoa(beta)},
		)
	}
}

func genIdenticalParticles(kp int) generator.Problem {
	switch kp {
	case 1:
		a := randRange(1, 60)
		phase := 1
		if a%2 == 1 {
			phase = -1
		}
		ans := strconv.Itoa(phase)
		return makeProblem("id_exchange_phase", kp,
			fmt.Sprintf(`A composite nucleus contains $A = %d$ nucleons, each treated as a spin-half fermion. Under exchange of two identical nuclei the composite wavefunction acquires the phase $(-1)^A$ from constituent exchange. Compute this exchange eigenvalue as $+1$ or $-1$. Enter an integer.`, a),
			ans,
			fmt.Sprintf(`Exchange of two composites permutes all $A$ constituent pairs, giving $(-1)^%d = %s$. Even $A$ gives a bosonic composite and odd $A$ gives a fermionic composite.`, a, ans),
			physicsMeta{
				unit: "1 (exchange sign)", dimension: "1",
				signConvention: "+1 for symmetric bosonic composites and -1 for antisymmetric fermionic composites",
				coordinates:    "label-exchange operator P12 acting on two identical composites",
				modelValidity:  "spin-statistics theorem for composites of A spin-half fermions",
				limitingCase:   "even A gives +1; odd A gives -1",
			},
			map[string]string{"A_N": strconv.Itoa(a)},
		)
	case 2:
		n := randRange(1, 8)
		mRatio := randRange(1, 4)
		lPm := randRange(100, 500)
		e1 := wellEnergyEV(1, float64(mRatio), float64(lPm)*1e-12)
		total := float64(n*(n+1)*(2*n+1)) / 6.0 * e1
		ans := fmt2(total)
		return makeProblem("id_fermion_well", kp,
			fmt.Sprintf(`$N = %d$ spin-polarized identical fermions of mass $m = %d\,m_e$ occupy the lowest available levels of a 1D infinite square well of width $L = %d\,\text{pm}$. Compute the total ground-state energy in eV using $\sum_{n=1}^{N} n^2 E_1$. Round to 2 decimal places.`, n, mRatio, lPm),
			ans,
			fmt.Sprintf(`Pauli exclusion forces spin-polarized fermions into distinct levels $1, \ldots, %d$. The sum of squares is $%d(%d)(%d)/6 = %d$ and $E_1 = %s$ eV, giving a total of $%s$ eV.`, n, n, n+1, 2*n+1, n*(n+1)*(2*n+1)/6, fmt2(e1), ans),
			physicsMeta{
				unit: "eV", dimension: "M L^2 T^-2",
				signConvention: "positive total kinetic energy above the well bottom",
				coordinates:    "1D infinite well with single-particle levels n = 1,2,...,N",
				modelValidity:  "noninteracting spin-polarized fermions obeying Pauli exclusion in a 1D well",
				limitingCase:   "total energy scales as N^3 for large N; N = 1 gives E_1",
			},
			map[string]string{"N": strconv.Itoa(n), "m_ratio": strconv.Itoa(mRatio), "L_pm": strconv.Itoa(lPm)},
		)
	default:
		n := randRange(1, 15)
		g := randRange(2, 10)
		count := chooseInt(n+g-1, n)
		ans := strconv.Itoa(count)
		return makeProblem("id_boson_count", kp,
			fmt.Sprintf(`$N = %d$ identical bosons are distributed among $g = %d$ single-particle energy levels without restriction on occupation. Compute the number of many-body microstates $\binom{N+g-1}{N}$. Enter an integer.`, n, g),
			ans,
			fmt.Sprintf(`Stars-and-bars counting distributes $%d$ indistinguishable bosons into $%d$ boxes: $\binom{%d+%d-1}{%d} = \binom{%d}{%d} = %s$. Distinguishable particles would instead give $g^N$ states.`, n, g, n, g, n, n+g-1, n, ans),
			physicsMeta{
				unit: "1 (microstate count)", dimension: "1",
				signConvention: "nonnegative integer count of symmetric many-body occupations",
				coordinates:    "occupation-number basis across g single-particle levels",
				modelValidity:  "indistinguishable noninteracting bosons with unlimited per-level occupation",
				limitingCase:   "count grows polynomially in N for bosons unlike exponential g^N for distinguishable particles",
			},
			map[string]string{"N": strconv.Itoa(n), "g": strconv.Itoa(g)},
		)
	}
}

func genPerturbationNondeg(kp int) generator.Problem {
	switch kp {
	case 1:
		n := randRange(0, 6)
		eps := fmtDec(randRange(10, 100), 2)
		epsF, _ := strconv.ParseFloat(eps, 64)
		shift := epsF * 0.75 * float64(2*n*n+2*n+1)
		ans := fmt2(shift)
		return makeProblem("pn_quartic_shift", kp,
			fmt.Sprintf(`A harmonic oscillator in Fock state $|n\rangle$ with $n = %d$ is perturbed by $H' = \epsilon\,\hbar\omega\,(x/x_0)^4$ with $\epsilon = %s$. Compute the first-order energy shift $\langle n|H'|n\rangle/(\hbar\omega)$ using $\langle x^4\rangle/x_0^4 = (3/4)(2n^2+2n+1)$. Round to 2 decimal places.`, n, eps),
			ans,
			fmt.Sprintf(`Substitute $n = %d$ and $\epsilon = %s$: $\Delta E^{(1)}/(\hbar\omega) = %s \times \frac{3}{4} \times %d = %s$.`, n, eps, eps, 2*n*n+2*n+1, ans),
			physicsMeta{
				unit: "1 (ratio to hbar omega)", dimension: "1",
				signConvention: "positive first-order shift for positive quartic perturbation coefficient epsilon",
				coordinates:    "1D harmonic oscillator coordinate x scaled by x0",
				modelValidity:  "nondegenerate first-order perturbation theory for a small quartic perturbation",
				limitingCase:   "ground-state shift is (3/4) epsilon and grows quadratically with n",
			},
			map[string]string{"n": strconv.Itoa(n), "eps": eps},
		)
	case 2:
		delta := randRange(50, 500)
		v := randRange(5, 60)
		shift := -float64(v*v) / float64(delta)
		ans := fmt2(shift)
		return makeProblem("pn_second_order", kp,
			fmt.Sprintf(`A two-level system has unperturbed energy separation $\Delta E = %d\,\text{meV}$ and an off-diagonal perturbation matrix element $V = %d\,\text{meV}$ coupling the ground state to the excited state. Compute the second-order ground-state energy shift $E_0^{(2)} = -V^2/\Delta E$ in meV. Round to 2 decimal places.`, delta, v),
			ans,
			fmt.Sprintf(`For the lower level, $E_0^{(2)} = |V|^2/(E_0 - E_1) = -V^2/\Delta E = -%d^2/%d = %s$ meV. The negative sign reflects level repulsion.`, v, delta, ans),
			physicsMeta{
				unit: "meV", dimension: "M L^2 T^-2",
				signConvention: "negative ground-state shift from level repulsion",
				coordinates:    "two-level energy basis with coupling V between states",
				modelValidity:  "nondegenerate second-order perturbation theory with |V| << Delta E",
				limitingCase:   "shift vanishes as V -> 0 and deepens quadratically in coupling",
			},
			map[string]string{"deltaE_meV": strconv.Itoa(delta), "V_meV": strconv.Itoa(v)},
		)
	default:
		v := randRange(10, 80)
		delta := randRange(100, 500)
		probPct := 100.0 * math.Pow(float64(v)/float64(delta), 2)
		ans := fmt2(probPct)
		return makeProblem("pn_mixing_prob", kp,
			fmt.Sprintf(`A ground state mixes with an excited state under a perturbation with matrix element $V = %d\,\text{meV}$ and energy denominator $\Delta E = %d\,\text{meV}$. Compute the first-order mixing probability $|c|^2 = (V/\Delta E)^2$ as a percentage. Round to 2 decimal places.`, v, delta),
			ans,
			fmt.Sprintf(`The first-order mixing coefficient is $c = V/\Delta E = %d/%d = %s$. Squaring and converting to percent gives $%s$ percent, which is small enough for perturbation theory when well below ten percent.`, v, delta, fmt2(float64(v)/float64(delta)), ans),
			physicsMeta{
				unit: "percent", dimension: "1",
				signConvention: "nonnegative excited-state admixture probability",
				coordinates:    "two-level unperturbed energy basis",
				modelValidity:  "first-order perturbative wavefunction mixing with |V| << |Delta E|",
				limitingCase:   "probability vanishes as coupling -> 0 and perturbation theory breaks down when V approaches Delta E",
			},
			map[string]string{"V_meV": strconv.Itoa(v), "deltaE_meV": strconv.Itoa(delta)},
		)
	}
}

func genPerturbationDeg(kp int) generator.Problem {
	switch kp {
	case 1:
		a := randRange(1, 20)
		b := randRange(1, 20)
		d := randRange(1, 20)
		split := math.Sqrt(float64((a-d)*(a-d) + 4*b*b))
		ans := fmt2(split)
		return makeProblem("pd_secular_split", kp,
			fmt.Sprintf(`Within a degenerate subspace the perturbation matrix is $W = \begin{pmatrix}%d & %d\\ %d & %d\end{pmatrix}$ in meV. Compute the first-order level splitting $\sqrt{(a-d)^2 + 4b^2}$ in meV. Round to 2 decimal places.`, a, b, b, d),
			ans,
			fmt.Sprintf(`The eigenvalues of the 2x2 secular matrix are $(a+d)/2 \pm \sqrt{((a-d)/2)^2 + b^2}$. Their separation is $\sqrt{(%d-%d)^2 + 4(%d)^2} = %s$ meV.`, a, d, b, ans),
			physicsMeta{
				unit: "meV", dimension: "M L^2 T^-2",
				signConvention: "positive magnitude of the difference between the two first-order shifts",
				coordinates:    "two-dimensional degenerate subspace diagonalized by the secular matrix W",
				modelValidity:  "degenerate first-order perturbation theory with Hermitian 2x2 secular matrix",
				limitingCase:   "splitting equals 2|b| at zero diagonal detuning and |a-d| when b = 0",
			},
			map[string]string{"a_meV": strconv.Itoa(a), "b_meV": strconv.Itoa(b), "d_meV": strconv.Itoa(d)},
		)
	case 2:
		z := randRange(1, 4)
		n := randRange(2, 8)
		jTwo := 2*randRange(0, n-1) + 1
		j := float64(jTwo) / 2.0
		eN := -constRydbergEV * float64(z*z) / float64(n*n)
		efs := eN * eN / (2.0 * constElectronRestEV) * (3.0 - 4.0*float64(n)/(j+0.5)) * 1e6
		ans := fmt2(efs)
		return makeProblem("pd_fine_structure", kp,
			fmt.Sprintf(`A hydrogen-like ion with $Z = %d$ has an electron in principal level $n = %d$ and total angular momentum $j = %d/2$. Using $E_n = -13.606 Z^2/n^2$ eV and $E_{\text{fs}} = (E_n^2/(2m_ec^2))[3 - 4n/(j+1/2)]$ with $m_ec^2 = 511\,\text{keV}$, compute the hydrogenic fine-structure shift in micro-electronvolts. Round to 2 decimal places.`, z, n, jTwo),
			ans,
			fmt.Sprintf(`Compute $E_n = %s$ eV. Then $E_{\text{fs}} = (E_n^2/2m_ec^2)[3 - 4(%d)/(%s + 1/2)] = %s\,\mu\text{eV}$.`, fmt2(eN), n, fmt2(j), ans),
			physicsMeta{
				unit: "ueV", dimension: "M L^2 T^-2",
				signConvention: "signed fine-structure shift relative to the nonrelativistic Coulomb level",
				coordinates:    "hydrogenic coupled basis |n,l,j,mj> with j = l +/- 1/2",
				modelValidity:  "relativistic kinetic and spin-orbit fine structure to order alpha^4 m c^2",
				limitingCase:   "shift scales as Z^4/n^3 and vanishes for low Z relative to the Bohr energy",
			},
			map[string]string{"Z": strconv.Itoa(z), "n": strconv.Itoa(n), "j2": strconv.Itoa(jTwo)},
		)
	default:
		b := randRange(10, 100)
		l := randRange(1, 4)
		options := []int{2*l - 1, 2*l + 1}
		jTwo := options[rand.Intn(len(options))]
		m2 := -jTwo + 2*randRange(0, jTwo)
		j := float64(jTwo) / 2.0
		lf := float64(l)
		s2 := 0.75
		gJ := 1.0 + (j*(j+1)+s2-lf*(lf+1))/(2.0*j*(j+1))
		shiftUeV := math.Abs(gJ*constMuB*(float64(b)*1e-3)*(float64(m2)/2.0)) / constEV * 1e6
		ans := fmt2(shiftUeV)
		return makeProblem("pd_zeeman", kp,
			fmt.Sprintf(`A hydrogenic term has orbital quantum number $l = %d$, spin $s = 1/2$ and total angular momentum $j = %d/2$ in a weak magnetic field $B = %d\,\text{mT}$. With magnetic quantum number $m_j = %d/2$, compute the magnitude of the Zeeman shift $|g_J\mu_B B m_j|$ in micro-electronvolts using the Lande formula. Round to 2 decimal places.`, l, jTwo, b, m2),
			ans,
			fmt.Sprintf(`The Lande factor is $g_J = 1 + [j(j+1)+s(s+1)-l(l+1)]/[2j(j+1)] = %s$. Then $|\Delta E_Z| = |g_J \mu_B (%s\,\text{T})(%s)| = %s\,\mu\text{eV}$.`, fmt2(gJ), fmt2(float64(b)*1e-3), fmt2(float64(m2)/2.0), ans),
			physicsMeta{
				unit: "ueV", dimension: "M L^2 T^-2",
				signConvention: "magnitude of the weak-field Zeeman shift; signed shift carries sign of g_J m_j",
				coordinates:    "coupled angular-momentum basis |l,s,j,mj> with field along z",
				modelValidity:  "weak-field Zeeman effect with spin-orbit coupling dominating the field",
				limitingCase:   "splitting is linear in B and has 2j+1 magnetic sublevels",
			},
			map[string]string{"B_mT": strconv.Itoa(b), "l": strconv.Itoa(l), "j2": strconv.Itoa(jTwo), "m2": strconv.Itoa(m2)},
		)
	}
}

func genVariationalPrinciple(kp int) generator.Problem {
	switch kp {
	case 1:
		u := fmtDec(randRange(10, 300), 2)
		uf, _ := strconv.ParseFloat(u, 64)
		ratio := 0.25 * (uf + 1.0/uf)
		ans := fmt2(ratio)
		return makeProblem("var_gaussian", kp,
			fmt.Sprintf(`For a Gaussian trial state of a 1D harmonic oscillator, the Rayleigh quotient is $E/(\hbar\omega) = \frac{1}{4}(u + 1/u)$ where $u = \alpha x_0^2$ is the dimensionless width parameter. Evaluate this quotient for $u = %s$. Round to 2 decimal places.`, u),
			ans,
			fmt.Sprintf(`Substitute $u = %s$ into $(u + 1/u)/4$: the kinetic term gives $u/4$ and the potential term gives $1/(4u)$, summing to $%s$. The minimum is one half at $u = 1$.`, u, ans),
			physicsMeta{
				unit: "1 (ratio to hbar omega)", dimension: "1",
				signConvention: "nonnegative variational energy ratio bounded below by the exact ground energy 1/2",
				coordinates:    "one-parameter family of normalized Gaussian trial functions",
				modelValidity:  "Rayleigh-Ritz upper bound for the harmonic oscillator ground state",
				limitingCase:   "quotient diverges as u -> 0 or u -> infinity and reaches 1/2 at u = 1",
			},
			map[string]string{"u": u},
		)
	case 2:
		a := randRange(5, 80)
		b := randRange(10, 300)
		alpha := math.Pow(3.0*float64(b)/float64(a), 0.25)
		ans := fmt2(alpha)
		return makeProblem("var_optimize", kp,
			fmt.Sprintf(`A variational trial energy has the parametric form $E(\alpha) = A\alpha + B\alpha^{-3}$ with $A = %d\,\text{meV}$ and $B = %d\,\text{meV}$ for $\alpha > 0$. Compute the optimal scale parameter $\alpha^* = (3B/A)^{1/4}$ that minimizes the energy. Round to 2 decimal places.`, a, b),
			ans,
			fmt.Sprintf(`Differentiate $E(\alpha)$: $dE/d\alpha = A - 3B\alpha^{-4} = 0$, so $\alpha^* = (3B/A)^{1/4} = [3(%d)/(%d)]^{1/4} = %s$.`, b, a, ans),
			physicsMeta{
				unit: "1 (scale parameter)", dimension: "1",
				signConvention: "positive minimizing scale for A > 0 and B > 0",
				coordinates:    "one-parameter variational scale family of localized trial states",
				modelValidity:  "Rayleigh-Ritz scale optimization of a quartic or anharmonic trial energy",
				limitingCase:   "optimal scale grows as B^(1/4) and shrinks as A^(1/4) grows",
			},
			map[string]string{"A_meV": strconv.Itoa(a), "B_meV": strconv.Itoa(b)},
		)
	default:
		h11 := randRange(1, 20)
		h22 := randRange(1, 20)
		h12 := randRange(1, 20)
		lower := 0.5*float64(h11+h22) - math.Sqrt(math.Pow(0.5*float64(h11-h22), 2)+float64(h12*h12))
		ans := fmt2(lower)
		return makeProblem("var_rayleigh", kp,
			fmt.Sprintf(`A two-function orthonormal Rayleigh-Ritz basis gives the Hamiltonian matrix $H = \begin{pmatrix}%d & %d\\ %d & %d\end{pmatrix}$ in eV. Compute the lowest variational energy eigenvalue in eV. Round to 2 decimal places.`, h11, h12, h12, h22),
			ans,
			fmt.Sprintf(`The lower eigenvalue of the 2x2 Rayleigh-Ritz matrix is $(H_{11}+H_{22})/2 - \sqrt{((H_{11}-H_{22})/2)^2 + H_{12}^2}$. Substituting the entries gives $%s$ eV, which is an upper bound on the exact ground energy.`, ans),
			physicsMeta{
				unit: "eV", dimension: "M L^2 T^-2",
				signConvention: "lowest variational eigenvalue, an upper bound to the true ground-state energy",
				coordinates:    "two-dimensional orthonormal trial subspace with overlap matrix S = I",
				modelValidity:  "Rayleigh-Ritz variational method with orthonormal finite basis",
				limitingCase:   "eigenvalue approaches the exact ground energy as the trial basis is enlarged",
			},
			map[string]string{"H11_eV": strconv.Itoa(h11), "H22_eV": strconv.Itoa(h22), "H12_eV": strconv.Itoa(h12)},
		)
	}
}

func genWKBApproximation(kp int) generator.Problem {
	switch kp {
	case 1:
		e := randRange(5, 30)
		v1 := randRange(0, e-1)
		v2 := randRange(0, e-1)
		for v1 == v2 {
			v2 = randRange(0, e-1)
		}
		ratio := math.Sqrt(float64(e-v2) / float64(e-v1))
		ans := fmt2(ratio)
		return makeProblem("wkb_amplitude_ratio", kp,
			fmt.Sprintf(`A particle of energy $E = %d\,\text{eV}$ moves in a smooth potential with $V(x_1) = %d\,\text{eV}$ and $V(x_2) = %d\,\text{eV}$. Using the WKB amplitude relation $|\psi(x_1)/\psi(x_2)|^2 = p(x_2)/p(x_1)$, compute this probability-density ratio. Round to 2 decimal places.`, e, v1, v2),
			ans,
			fmt.Sprintf(`The local momentum is $p(x) = \sqrt{2m(E-V(x))}$. Therefore $|\psi(x_1)|^2/|\psi(x_2)|^2 = \sqrt{(E-V_2)/(E-V_1)} = \sqrt{(%d-%d)/(%d-%d)} = %s$.`, e, v2, e, v1, ans),
			physicsMeta{
				unit: "1 (density ratio)", dimension: "1",
				signConvention: "positive ratio of WKB probability densities at two allowed-region points",
				coordinates:    "1D slowly varying potential with positions x1 and x2 in classically allowed region",
				modelValidity:  "WKB approximation away from turning points where p(x) is slowly varying",
				limitingCase:   "ratio equals inverse momentum ratio; equals one in a constant potential",
			},
			map[string]string{"E_eV": strconv.Itoa(e), "V1_eV": strconv.Itoa(v1), "V2_eV": strconv.Itoa(v2)},
		)
	case 2:
		n := randRange(0, 20)
		omega := randRange(1, 20)
		energy := (float64(n) + 0.5) * constHBAR * float64(omega) * 1e14 / constEV
		ans := fmt2(energy)
		return makeProblem("wkb_qho_energy", kp,
			fmt.Sprintf(`A 1D harmonic oscillator has angular frequency $\omega = %d \times 10^{14}\,\text{rad/s}$. Using the Bohr-Sommerfeld WKB quantization condition with soft turning points giving $E_n = (n + 1/2)\hbar\omega$, compute the energy for $n = %d$ in eV. Round to 2 decimal places.`, omega, n),
			ans,
			fmt.Sprintf(`The WKB action quantization for two smooth turning points yields $E_n = (n+1/2)\hbar\omega$. Substituting $n = %d$ and $\omega = %d \times 10^{14}\,\text{rad/s}$ gives $%s$ eV.`, n, omega, ans),
			physicsMeta{
				unit: "eV", dimension: "M L^2 T^-2",
				signConvention: "positive oscillator energy with zero-point offset one half",
				coordinates:    "1D harmonic potential with two smooth classical turning points",
				modelValidity:  "Bohr-Sommerfeld WKB quantization with Maslov phase 1/2 for smooth turning points",
				limitingCase:   "exact harmonic spectrum for all n; spacing between levels is hbar omega",
			},
			map[string]string{"n": strconv.Itoa(n), "omega_1e14": strconv.Itoa(omega)},
		)
	default:
		mRatio := randRange(1, 4)
		deltaE := randRange(1, 5)
		slope := randRange(1, 10)
		dEJ := float64(deltaE) * constEV
		fN := float64(slope) * constEV * 1e9
		gamma := (2.0 / 3.0) * math.Sqrt(2.0*float64(mRatio)*constMe*dEJ) * dEJ / (constHBAR * fN)
		exponent := 2.0 * gamma
		ans := fmt2(exponent)
		return makeProblem("wkb_gamow_exponent", kp,
			fmt.Sprintf(`A particle of mass $m = %d\,m_e$ tunnels through a triangular barrier whose potential energy decreases linearly with slope $F = %d\,\text{eV/nm}$ from height $\Delta E = %d\,\text{eV}$ down to the particle energy. Compute the Gamow exponent $2\gamma$ in $T \approx e^{-2\gamma}$, where $\gamma = \int \sqrt{2m(V-E)}\,dx/\hbar$. Round to 2 decimal places.`, mRatio, slope, deltaE),
			ans,
			fmt.Sprintf(`For a triangular barrier the turning-point width is $\Delta E/F$ and the integral gives $\gamma = \frac{2}{3}\sqrt{2m}\,\Delta E^{3/2}/(\hbar F)$. Converting $\Delta E = %s$ J and $F = %s$ N gives $\gamma = %s$, so $2\gamma = %s$.`, fmt2(dEJ), fmt2(fN), fmt2(gamma), ans),
			physicsMeta{
				unit: "1 (dimensionless exponent)", dimension: "1",
				signConvention: "positive Gamow exponent so transmission exp(-2 gamma) is less than one",
				coordinates:    "1D triangular barrier between the classical turning point and the barrier edge",
				modelValidity:  "WKB tunneling through a smooth linear potential barrier",
				limitingCase:   "exponent vanishes as barrier height or width goes to zero and grows with sqrt(m)",
			},
			map[string]string{"m_ratio": strconv.Itoa(mRatio), "deltaE_eV": strconv.Itoa(deltaE), "F_eVnm": strconv.Itoa(slope)},
		)
	}
}

func genFermiGoldenRule(kp int) generator.Problem {
	switch kp {
	case 1:
		v := randRange(3, 20)
		t := randRange(5, 30)
		amp := (float64(v) * 1e-6) * (float64(t) * 1e-15) / (constHBAR / constEV)
		probPct := 100.0 * amp * amp
		ans := fmt2(probPct)
		return makeProblem("fg_resonant_P", kp,
			fmt.Sprintf(`A two-level atom is driven resonantly by a constant perturbation of matrix element $|V_{fi}| = %d\,\mu\text{eV}$ for a pulse duration $t = %d\,\text{fs}$. Compute the first-order resonant transition probability $P = |V_{fi}|^2 t^2/\hbar^2$ as a percentage. Round to 2 decimal places.`, v, t),
			ans,
			fmt.Sprintf(`The dimensionless pulse area is $V_{fi}t/\hbar = %s$. Squaring and converting to percent gives $P = %s$ percent, which lies in the perturbative short-pulse regime.`, fmt2(amp), ans),
			physicsMeta{
				unit: "percent", dimension: "1",
				signConvention: "nonnegative transition probability in the weak-coupling first-order regime",
				coordinates:    "two-level system with resonant driving pulse of duration t",
				modelValidity:  "first-order time-dependent perturbation theory with V t << hbar",
				limitingCase:   "P scales as t^2 at short times and as |V|^2 at fixed duration",
			},
			map[string]string{"V_ueV": strconv.Itoa(v), "t_fs": strconv.Itoa(t)},
		)
	case 2:
		v := randRange(1, 50)
		rho := randRange(1, 100)
		hbarEV := constHBAR / constEV
		rate1e6 := (2.0 * math.Pi / hbarEV) * math.Pow(float64(v)*1e-6, 2) * float64(rho) * 1e-6
		ans := fmt2(rate1e6)
		return makeProblem("fg_rate", kp,
			fmt.Sprintf(`Fermi's golden rule gives $W = (2\pi/\hbar)|V_{fi}|^2\rho(E_f)$. A transition has matrix element $|V_{fi}| = %d\,\mu\text{eV}$ and final density of states $\rho(E_f) = %d\,\text{eV}^{-1}$. Compute the transition rate $W$ in units of $10^6\,\text{s}^{-1}$. Round to 2 decimal places.`, v, rho),
			ans,
			fmt.Sprintf(`Convert $V_{fi} = %d \times 10^{-6}$ eV and use $\hbar = %s$ eV$\cdot$s. Then $W = (2\pi/\hbar)(%s^2)(%d) = %s \times 10^6\,\text{s}^{-1}$.`, v, fmt2(hbarEV), fmt2(float64(v)*1e-6), rho, ans),
			physicsMeta{
				unit: "10^6 s^-1", dimension: "T^-1",
				signConvention: "nonnegative transition rate per unit time into the continuum",
				coordinates:    "initial discrete state coupled to a continuum density of final states",
				modelValidity:  "Fermi golden rule for weak constant coupling to a dense continuum",
				limitingCase:   "rate vanishes as V or density of states -> 0 and scales as |V|^2 rho",
			},
			map[string]string{"V_ueV": strconv.Itoa(v), "rho_per_eV": strconv.Itoa(rho)},
		)
	default:
		w1 := randRange(1, 100)
		w2 := randRange(1, 100)
		branch := 100.0 * float64(w1) / float64(w1+w2)
		ans := fmt2(branch)
		return makeProblem("fg_branching", kp,
			fmt.Sprintf(`An excited state decays through two channels with partial rates $W_1 = %d \times 10^6\,\text{s}^{-1}$ and $W_2 = %d \times 10^6\,\text{s}^{-1}$. Compute the branching ratio $W_1/(W_1+W_2)$ as a percentage. Round to 2 decimal places.`, w1, w2),
			ans,
			fmt.Sprintf(`The total decay rate is $W_{\text{tot}} = (%d + %d) \times 10^6\,\text{s}^{-1}$. The branching ratio into channel 1 is $100 \times %d/(%d+%d) = %s$ percent.`, w1, w2, w1, w1, w2, ans),
			physicsMeta{
				unit: "percent", dimension: "1",
				signConvention: "nonnegative branching fraction for channel 1 bounded by 100 percent",
				coordinates:    "sum of competing decay channels from one excited state",
				modelValidity:  "independent statistical decay channels with total rate equal to the sum",
				limitingCase:   "branching approaches 0 or 100 percent as one channel dominates",
			},
			map[string]string{"W1_1e6": strconv.Itoa(w1), "W2_1e6": strconv.Itoa(w2)},
		)
	}
}

func corrSinglet(x, y float64) float64 {
	return -math.Cos(deg2rad(x - y))
}

func genEntanglementBell(kp int) generator.Problem {
	switch kp {
	case 1:
		a := randRange(0, 5)
		b := randRange(0, 5)
		c := randRange(0, 5)
		d := randRange(0, 5)
		for a*a+b*b+c*c+d*d == 0 {
			a = randRange(0, 5)
		}
		conc := 2.0 * math.Abs(float64(a*d-b*c)) / float64(a*a+b*b+c*c+d*d)
		ans := fmt2(conc)
		return makeProblem("ent_concurrence", kp,
			fmt.Sprintf(`A pure two-qubit state has unnormalized amplitudes $|\psi\rangle = %d|00\rangle + %d|01\rangle + %d|10\rangle + %d|11\rangle$. Compute its concurrence $C = 2|c_{00}c_{11} - c_{01}c_{10}|/(|c_{00}|^2+|c_{01}|^2+|c_{10}|^2+|c_{11}|^2)$. Round to 2 decimal places.`, a, b, c, d),
			ans,
			fmt.Sprintf(`The determinant of the coefficient matrix is $c_{00}c_{11}-c_{01}c_{10} = (%d)(%d)-(%d)(%d) = %d$. The squared norm is $%d$, so $C = %s$. Concurrence zero means separability and one means maximal entanglement.`, a, d, b, c, a*d-b*c, a*a+b*b+c*c+d*d, ans),
			physicsMeta{
				unit: "1 (concurrence)", dimension: "1",
				signConvention: "nonnegative concurrence between 0 for product states and 1 for Bell states",
				coordinates:    "two-qubit computational basis {|00>, |01>, |10>, |11>}",
				modelValidity:  "pure two-qubit entanglement characterized by concurrence",
				limitingCase:   "concurrence vanishes when the coefficient determinant is zero",
			},
			map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "d": strconv.Itoa(d)},
		)
	case 2:
		theta := randRange(1, 179)
		corr := corrSinglet(float64(theta), 0)
		ans := fmt2(corr)
		return makeProblem("ent_singlet_corr", kp,
			fmt.Sprintf(`Two observers share a spin-half singlet state and measure along axes separated by angle $\theta = %d^\circ$. Compute the singlet spin correlation $E(\theta) = -\cos\theta$. Round to 2 decimal places.`, theta),
			ans,
			fmt.Sprintf(`For the singlet, opposite outcomes are perfect when axes align and correlation is $E(\theta) = -\cos(%d^\circ) = %s$. The opposite-outcome probability is $\cos^2(\theta/2)$.`, theta, ans),
			physicsMeta{
				unit: "1 (correlation)", dimension: "1",
				signConvention: "negative correlation at zero angle reflecting anti-aligned singlet outcomes",
				coordinates:    "two coplanar analyzer axes separated by angle theta on the Bloch sphere",
				modelValidity:  "spin-half singlet state correlation in the singlet Bell state",
				limitingCase:   "correlation is -1 at theta = 0 and +1 at theta = 180 degrees",
			},
			map[string]string{"theta_deg": strconv.Itoa(theta)},
		)
	default:
		a := randRange(10, 170)
		ap := randRange(10, 170)
		b := randRange(10, 170)
		bp := randRange(10, 170)
		s := corrSinglet(float64(a), float64(b)) - corrSinglet(float64(a), float64(bp)) + corrSinglet(float64(ap), float64(b)) + corrSinglet(float64(ap), float64(bp))
		ans := fmt2(s)
		return makeProblem("ent_chsh", kp,
			fmt.Sprintf(`A singlet Bell pair is measured with coplanar analyzer angles $a = %d^\circ$, $a' = %d^\circ$, $b = %d^\circ$ and $b' = %d^\circ$. Using $E(x,y) = -\cos(x-y)$, compute the CHSH combination $S = E(a,b) - E(a,b') + E(a',b) + E(a',b')$. Round to 2 decimal places.`, a, ap, b, bp),
			ans,
			fmt.Sprintf(`Evaluate the four singlet correlations with $E(x,y) = -\cos(x-y)$: $S = E(%d,%d) - E(%d,%d) + E(%d,%d) + E(%d,%d) = %s$. Local hidden variables obey $|S| \le 2$, while quantum mechanics reaches $2\sqrt{2}$.`, a, b, a, bp, ap, b, ap, bp, ans),
			physicsMeta{
				unit: "1 (CHSH parameter)", dimension: "1",
				signConvention: "signed CHSH combination; violation requires |S| > 2",
				coordinates:    "four coplanar analyzer angles on the Bloch equator",
				modelValidity:  "CHSH Bell inequality for spin-half singlet correlations measured along coplanar axes",
				limitingCase:   "quantum maximum |S| = 2 sqrt(2) at Tsirelson angles; local bound is 2",
			},
			map[string]string{"a_deg": strconv.Itoa(a), "ap_deg": strconv.Itoa(ap), "b_deg": strconv.Itoa(b), "bp_deg": strconv.Itoa(bp)},
		)
	}
}
