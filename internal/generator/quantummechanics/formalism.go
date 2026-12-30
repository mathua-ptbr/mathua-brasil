package quantummechanics

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func formalismConcepts() []qmGen {
	return []qmGen{
		{id: "qm.form.dirac_braket", label: "Hilbert space and Dirac bra-ket notation", gen: genDiracBraKet},
		{id: "qm.form.hermitian_observables", label: "Hermitian operators and spectral measurement", gen: genHermitianObservables},
		{id: "qm.form.commutators_uncertainty", label: "Commutators and generalized uncertainty", gen: genCommutatorsUncertainty},
		{id: "qm.form.time_evolution", label: "Unitary time evolution and Heisenberg picture", gen: genTimeEvolution},
		{id: "qm.form.orbital_angmom", label: "Orbital angular momentum algebra", gen: genOrbitalAngMom},
		{id: "qm.form.spherical_harmonics", label: "Spherical harmonics and angular wavefunctions", gen: genSphericalHarmonics},
		{id: "qm.form.central_potentials", label: "Radial Schrodinger equation in central potentials", gen: genCentralPotentials},
		{id: "qm.form.hydrogen_spectrum", label: "Hydrogen atom energy spectrum and degeneracy", gen: genHydrogenSpectrum},
		{id: "qm.form.hydrogen_wavefunctions", label: "Hydrogen radial wavefunctions and orbital nodes", gen: genHydrogenWavefunctions},
		{id: "qm.form.landau_levels", label: "Charged particle in a magnetic field and Landau levels", gen: genLandauLevels},
	}
}

func genDiracBraKet(kp int) generator.Problem {
	switch kp {
	case 1:
		a := randRange(1, 20)
		b := randRange(1, 20)
		normSq := a*a + b*b
		ans := strconv.Itoa(normSq)
		return makeProblem("bra_norm2", kp,
			fmt.Sprintf(`A state vector is $|\psi\rangle = %d|1\rangle + i\,%d|2\rangle$ in an orthonormal basis. Compute its squared norm $\langle\psi|\psi\rangle$. Enter an integer.`, a, b),
			ans,
			fmt.Sprintf(`The dual bra is $\langle\psi| = %d\langle1| - i\,%d\langle2|$. Orthonormality leaves $\langle\psi|\psi\rangle = %d^2 + %d^2 = %s$.`, a, b, a, b, ans),
			physicsMeta{
				unit: "1 (norm squared)", dimension: "1",
				signConvention: "positive Hermitian norm with conjugate bra coefficients",
				coordinates:    "two-dimensional complex Hilbert space with orthonormal basis {|1>, |2>}",
				modelValidity:  "finite-dimensional complex inner-product space with Dirac notation",
				limitingCase:   "norm vanishes only for the zero vector; global phase does not change it",
			},
			map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b)},
		)
	case 2:
		a := randRange(1, 10)
		b := randRange(1, 10)
		c := randRange(1, 10)
		d := randRange(1, 10)
		inner := a*c + b*d
		ans := strconv.Itoa(inner)
		return makeProblem("bra_inner", kp,
			fmt.Sprintf(`In an orthonormal basis two real kets are $|\psi\rangle = %d|1\rangle + %d|2\rangle$ and $|\phi\rangle = %d|1\rangle + %d|2\rangle$. Compute the inner product $\langle\phi|\psi\rangle$. Enter an integer.`, a, b, c, d),
			ans,
			fmt.Sprintf(`Using orthonormality, $\langle\phi|\psi\rangle = (%d)(%d) + (%d)(%d) = %s$. Because all coefficients are real, the inner product is real and symmetric.`, c, a, d, b, ans),
			physicsMeta{
				unit: "1 (inner product)", dimension: "1",
				signConvention: "conjugate-linear in the first argument and linear in the second argument",
				coordinates:    "two-dimensional real subspace of an orthonormal Hilbert basis",
				modelValidity:  "finite-dimensional Hermitian inner product with real components",
				limitingCase:   "inner product is zero for orthogonal kets and equals the squared norm for equal kets",
			},
			map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "d": strconv.Itoa(d)},
		)
	default:
		a := randRange(1, 12)
		b := randRange(1, 12)
		prob := float64(a*a) / float64(a*a+b*b)
		ans := fmt2(prob)
		return makeProblem("bra_proj", kp,
			fmt.Sprintf(`An unnormalized state is $|\psi\rangle = %d|1\rangle + %d|2\rangle$ in an orthonormal basis. Compute the Born probability of projecting onto $|1\rangle$, namely $|c_1|^2/(|c_1|^2 + |c_2|^2)$. Round to 2 decimal places.`, a, b),
			ans,
			fmt.Sprintf(`Normalize by $N = %d^2 + %d^2 = %d$. The projection probability is $|c_1|^2/N = %d/%d = %s$.`, a, b, a*a+b*b, a*a, a*a+b*b, ans),
			physicsMeta{
				unit: "1 (probability)", dimension: "1",
				signConvention: "nonnegative projection probability bounded by one",
				coordinates:    "two-dimensional orthonormal basis with rank-one projector |1><1|",
				modelValidity:  "Born rule and completeness for a normalized finite-dimensional state",
				limitingCase:   "probability approaches one as the second coefficient vanishes",
			},
			map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b)},
		)
	}
}

func genHermitianObservables(kp int) generator.Problem {
	switch kp {
	case 1:
		a := randRange(1, 20)
		b := randRange(1, 20)
		d := randRange(1, 20)
		lower := 0.5*float64(a+d) - math.Sqrt(math.Pow(0.5*float64(a-d), 2)+float64(b*b))
		ans := fmt2(lower)
		return makeProblem("herm_eigen", kp,
			fmt.Sprintf(`A two-level observable is represented in eV by the Hermitian matrix $A = \begin{pmatrix}%d & %d\\ %d & %d\end{pmatrix}$. Compute its lower eigenvalue in eV. Round to 2 decimal places.`, a, b, b, d),
			ans,
			fmt.Sprintf(`For a real symmetric 2x2 matrix the eigenvalues are $(a+d)/2 \pm \sqrt{((a-d)/2)^2 + b^2}$. Here the lower eigenvalue is $\frac{%d+%d}{2} - \sqrt{\frac{(%d-%d)^2}{4} + %d^2} = %s$ eV.`, a, d, a, d, b, ans),
			physicsMeta{
				unit: "eV", dimension: "M L^2 T^-2",
				signConvention: "lower real eigenvalue of a Hermitian observable; eigenvalue order is algebraic",
				coordinates:    "two-dimensional Hilbert space with Hermitian matrix basis",
				modelValidity:  "Hermitian finite-dimensional observable with real spectrum",
				limitingCase:   "eigenvalues coincide when (a-d)^2/4 + b^2 = 0; off-diagonal b splits degeneracy",
			},
			map[string]string{"a_eV": strconv.Itoa(a), "b_eV": strconv.Itoa(b), "d_eV": strconv.Itoa(d)},
		)
	case 2:
		a := randRange(1, 20)
		d := randRange(1, 20)
		c1 := randRange(1, 8)
		c2 := randRange(1, 8)
		avg := float64(a*c1*c1+d*c2*c2) / float64(c1*c1+c2*c2)
		ans := fmt2(avg)
		return makeProblem("herm_expect", kp,
			fmt.Sprintf(`An observable has diagonal matrix elements $A_{11} = %d\,\text{eV}$ and $A_{22} = %d\,\text{eV}$ in an orthonormal basis. A state is proportional to $%d|1\rangle + %d|2\rangle$. Compute the expectation value $\langle A\rangle$ in eV. Round to 2 decimal places.`, a, d, c1, c2),
			ans,
			fmt.Sprintf(`With normalization $N = %d^2 + %d^2 = %d$, the expectation value is $\langle A\rangle = (%d \cdot %d + %d \cdot %d)/%d = %s$ eV.`, c1, c2, c1*c1+c2*c2, a, c1*c1, d, c2*c2, c1*c1+c2*c2, ans),
			physicsMeta{
				unit: "eV", dimension: "M L^2 T^-2",
				signConvention: "real expectation value weighted by Born probabilities",
				coordinates:    "two-level orthonormal basis with diagonal observable",
				modelValidity:  "spectral decomposition of a Hermitian observable in a normalized state",
				limitingCase:   "expectation equals an eigenvalue when the state is an eigenvector",
			},
			map[string]string{"a_eV": strconv.Itoa(a), "d_eV": strconv.Itoa(d), "c1": strconv.Itoa(c1), "c2": strconv.Itoa(c2)},
		)
	default:
		a1 := randRange(1, 10)
		a2 := randRange(11, 25)
		c1 := randRange(1, 8)
		c2 := randRange(1, 8)
		variance := math.Pow(float64(a1-a2), 2) * float64(c1*c1*c2*c2) / math.Pow(float64(c1*c1+c2*c2), 2)
		ans := fmt2(variance)
		return makeProblem("herm_variance", kp,
			fmt.Sprintf(`An observable has eigenvalues %d eV and %d eV. In an orthonormal eigenbasis a state is proportional to $%d|1\rangle + %d|2\rangle$. Compute the measurement variance $\sigma_A^2$ in $\text{eV}^2$. Round to 2 decimal places.`, a1, a2, c1, c2),
			ans,
			fmt.Sprintf(`The outcome probabilities are $p_1 = %d/%d$ and $p_2 = %d/%d$. For two outcomes, variance is $p_1p_2(a_1-a_2)^2 = %s\,\text{eV}^2$.`, c1*c1, c1*c1+c2*c2, c2*c2, c1*c1+c2*c2, ans),
			physicsMeta{
				unit: "eV^2", dimension: "M^2 L^4 T^-4",
				signConvention: "nonnegative variance of a Hermitian observable in a pure state",
				coordinates:    "two-dimensional eigenspace with projectors onto outcomes 1 and 2",
				modelValidity:  "Born statistics for a two-outcome projective measurement",
				limitingCase:   "variance vanishes when the state is an eigenstate of the observable",
			},
			map[string]string{"a1_eV": strconv.Itoa(a1), "a2_eV": strconv.Itoa(a2), "c1": strconv.Itoa(c1), "c2": strconv.Itoa(c2)},
		)
	}
}

func genCommutatorsUncertainty(kp int) generator.Problem {
	switch kp {
	case 1:
		x0 := randRange(1, 50)
		mag := 2.0 * constHBAR * float64(x0) * 1e-9 * 1e43
		ans := fmt2(mag)
		return makeProblem("comm_x2p", kp,
			fmt.Sprintf(`Using the canonical commutator $[x,p] = i\hbar$, the identity $[x^2,p] = 2i\hbar x$ holds. For a state with $\langle x\rangle = %d\,\text{nm}$, compute the magnitude $|\langle[x^2,p]\rangle|$ in units of $10^{-43}\,\text{J}\cdot\text{s}\cdot\text{m}$. Round to 2 decimal places.`, x0),
			ans,
			fmt.Sprintf(`The magnitude is $2\hbar|\langle x\rangle|$. With $\langle x\rangle = %d \times 10^{-9}$ m and $\hbar = %s$ J$\cdot$s this equals $%s \times 10^{-43}$ J$\cdot$s$\cdot$m.`, x0, fmt2(constHBAR), ans),
			physicsMeta{
				unit: "10^-43 J s m", dimension: "M L^3 T^-1",
				signConvention: "positive magnitude of the commutator expectation value",
				coordinates:    "1D canonical coordinate x and momentum p",
				modelValidity:  "canonical commutation relation with self-adjoint x and p on Schwartz states",
				limitingCase:   "commutator vanishes for states localized at x = 0 or with zero <x>",
			},
			map[string]string{"x0_nm": strconv.Itoa(x0)},
		)
	case 2:
		p := randRange(1, 20)
		mRatio := randRange(1, 4)
		v := (float64(p) * 1e-24) / (float64(mRatio) * constMe) / 1e5
		ans := fmt2(v)
		return makeProblem("comm_velocity", kp,
			fmt.Sprintf(`For a 1D Hamiltonian $H = p^2/(2m) + V(x)$, the commutator $[H,x] = -i\hbar p/m$ gives $d\langle x\rangle/dt = \langle p\rangle/m$. A particle of mass $m = %d\,m_e$ has $\langle p\rangle = %d \times 10^{-24}\,\text{kg}\cdot\text{m/s}$. Compute $|d\langle x\rangle/dt|$ in units of $10^5\,\text{m/s}$. Round to 2 decimal places.`, mRatio, p),
			ans,
			fmt.Sprintf(`Evaluate $\langle p\rangle/m = (%d \times 10^{-24})/(%d \times %s)$ kg m/s divided by kg. Converting to $10^5$ m/s gives $%s$.`, p, mRatio, fmt2(constMe), ans),
			physicsMeta{
				unit: "10^5 m/s", dimension: "L T^-1",
				signConvention: "positive speed magnitude from the sign convention of [H,x] = -i hbar p/m",
				coordinates:    "1D coordinate x with translation generator momentum p",
				modelValidity:  "Ehrenfest relation for a real potential and normalizable wave packet",
				limitingCase:   "velocity vanishes when mean momentum is zero; momentum is conserved for free motion",
			},
			map[string]string{"p_1e24": strconv.Itoa(p), "m_ratio": strconv.Itoa(mRatio)},
		)
	default:
		l := randRange(1, 6)
		m := randNonZero(-l, l)
		bound := float64(absInt(m)) / 2.0
		ans := fmt2(bound)
		return makeProblem("comm_robertson", kp,
			fmt.Sprintf(`An angular-momentum eigenstate is $|l=%d, m=%d\rangle$. For the Robertson inequality $\sigma_{L_x}\sigma_{L_y} \ge (\hbar/2)|\langle L_z\rangle|$, compute the dimensionless lower bound in units of $\hbar^2$. Round to 2 decimal places.`, l, m),
			ans,
			fmt.Sprintf(`Here $\langle L_z\rangle = %d\hbar$, so the bound is $(\hbar/2)|%d\hbar| = %s\,\hbar^2$. Thus $\sigma_{L_x}\sigma_{L_y} \ge %s\,\hbar^2$.`, m, m, ans, ans),
			physicsMeta{
				unit: "hbar^2", dimension: "M^2 L^4 T^-2",
				signConvention: "nonnegative lower bound from absolute value of m",
				coordinates:    "spherical angular-momentum eigenbasis |l,m>",
				modelValidity:  "Robertson uncertainty relation from [Lx,Ly] = i hbar Lz",
				limitingCase:   "bound vanishes for m = 0 where <Lz> is zero",
			},
			map[string]string{"l": strconv.Itoa(l), "m": strconv.Itoa(m)},
		)
	}
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func genTimeEvolution(kp int) generator.Problem {
	switch kp {
	case 1:
		dE := randRange(1, 500)
		tPs := 2.0 * math.Pi * (constHBAR / constEV) / (float64(dE) * 1e-3) * 1e12
		ans := fmt2(tPs)
		return makeProblem("te_revival", kp,
			fmt.Sprintf(`A two-level system has an energy splitting $\Delta E = %d\,\text{meV}$. Compute the full revival time of the relative phase, $T = 2\pi\hbar/\Delta E$, in ps. Round to 2 decimal places.`, dE),
			ans,
			fmt.Sprintf(`Use $\hbar = %s$ eV$\cdot$s and $\Delta E = %d \times 10^{-3}$ eV. Then $T = 2\pi\hbar/\Delta E = %s$ ps.`, fmt2(constHBAR/constEV), dE, ans),
			physicsMeta{
				unit: "ps", dimension: "T",
				signConvention: "positive period for a full 2pi phase revival",
				coordinates:    "relative phase between two energy eigenstates",
				modelValidity:  "unitary two-level evolution under a time-independent Hamiltonian",
				limitingCase:   "revival time diverges as splitting -> 0 and shortens as splitting grows",
			},
			map[string]string{"deltaE_meV": strconv.Itoa(dE)},
		)
	case 2:
		p := randRange(1, 10)
		mRatio := randRange(1, 4)
		t := randRange(1, 50)
		dx := (float64(p) * 1e-24 / (float64(mRatio) * constMe)) * float64(t) * 1e-15 * 1e9
		ans := fmt2(dx)
		return makeProblem("te_heisenberg_disp", kp,
			fmt.Sprintf(`In the Heisenberg picture a free particle satisfies $x_H(t) = x_0 + (p_0/m)t$. A particle of mass $m = %d\,m_e$ has $p_0 = %d \times 10^{-24}\,\text{kg}\cdot\text{m/s}$. Compute its displacement $(p_0/m)t$ after $t = %d\,\text{fs}$ in nm. Round to 2 decimal places.`, mRatio, p, t),
			ans,
			fmt.Sprintf(`Displacement is $p_0 t/m$. Substituting $p_0 = %d \times 10^{-24}$ kg$\cdot$m/s, $m = %d \times %s$ kg and $t = %s$ s gives $%s$ nm.`, p, mRatio, fmt2(constMe), fmt2(float64(t)*1e-15), ans),
			physicsMeta{
				unit: "nm", dimension: "L",
				signConvention: "positive displacement along the direction of positive initial momentum",
				coordinates:    "1D free-particle coordinate x in the Heisenberg picture",
				modelValidity:  "free-particle Heisenberg operator evolution without external force",
				limitingCase:   "displacement grows linearly with time and vanishes at t = 0",
			},
			map[string]string{"p_1e24": strconv.Itoa(p), "m_ratio": strconv.Itoa(mRatio), "t_fs": strconv.Itoa(t)},
		)
	default:
		b := randRange(10, 200)
		t := randRange(1, 100)
		phase := constQE * (float64(b) * 1e-3) / constMe * (float64(t) * 1e-9)
		sx := math.Cos(phase)
		ans := fmt2(sx)
		return makeProblem("te_larmor", kp,
			fmt.Sprintf(`An electron spin starts in the $+x$ state and precesses about a uniform magnetic field $B = %d\,\text{mT}$ with Larmor frequency $\omega_L = g\mu_B B/\hbar = eB/m_e$ for $g = 2$. After $t = %d\,\text{ns}$, compute $\langle S_x(t)\rangle/(\hbar/2) = \cos(\omega_L t)$. Round to 2 decimal places.`, b, t),
			ans,
			fmt.Sprintf(`Compute $\omega_L t = (e/m_e)Bt = %s$ rad for $B = %s$ T and $t = %s$ s. Then $\langle S_x\rangle/(\hbar/2) = \cos(%s) = %s$.`, fmt2(phase), fmt2(float64(b)*1e-3), fmt2(float64(t)*1e-9), fmt2(phase), ans),
			physicsMeta{
				unit: "1 (ratio to hbar/2)", dimension: "1",
				signConvention: "positive along +x; precession rotates spin in the xy-plane about B along z",
				coordinates:    "spin vector in the xy-plane with static magnetic field along z",
				modelValidity:  "spin-half Larmor precession with g = 2 and static uniform B field",
				limitingCase:   "ratio oscillates between +1 and -1 with period 2pi/omega_L",
			},
			map[string]string{"B_mT": strconv.Itoa(b), "t_ns": strconv.Itoa(t)},
		)
	}
}

func genOrbitalAngMom(kp int) generator.Problem {
	switch kp {
	case 1:
		l := randRange(1, 6)
		m1 := randRange(-l, l)
		m2 := randRange(-l, l)
		for m1 == m2 {
			m2 = randRange(-l, l)
		}
		lz := float64(m1+m2) / 2.0
		ans := fmt2(lz)
		return makeProblem("oa_lz_expect", kp,
			fmt.Sprintf(`An orbital state is the equal superposition $(|l=%d, m_1=%d\rangle + |l=%d, m_2=%d\rangle)/\sqrt{2}$. Compute the expectation value $\langle L_z\rangle$ in units of $\hbar$. Round to 2 decimal places.`, l, m1, l, m2),
			ans,
			fmt.Sprintf(`Each eigenket has $L_z$ eigenvalue $m\hbar$. The equal weights give $\langle L_z\rangle/\hbar = (m_1+m_2)/2 = (%d + %d)/2 = %s$.`, m1, m2, ans),
			physicsMeta{
				unit: "hbar", dimension: "M L^2 T^-1",
				signConvention: "positive angular momentum about +z for positive m",
				coordinates:    "spherical angular-momentum eigenbasis |l,m> on the sphere",
				modelValidity:  "linear superposition of orbital angular-momentum eigenstates with common l",
				limitingCase:   "expectation reduces to a single m when one coefficient dominates",
			},
			map[string]string{"l": strconv.Itoa(l), "m1": strconv.Itoa(m1), "m2": strconv.Itoa(m2)},
		)
	case 2:
		l := randRange(1, 8)
		m := randRange(-l, l-1)
		coeff := math.Sqrt(float64(l*(l+1) - m*(m+1)))
		ans := fmt2(coeff)
		return makeProblem("oa_ladder_coeff", kp,
			fmt.Sprintf(`For the angular-momentum eigenstate $|l=%d, m=%d\rangle$, compute the ladder coefficient $c_+ = \sqrt{l(l+1)-m(m+1)}$ in $L_+|l,m\rangle = c_+\hbar|l,m+1\rangle$. Round to 2 decimal places.`, l, m),
			ans,
			fmt.Sprintf(`Substitute $l = %d$ and $m = %d$: $c_+ = \sqrt{%d(%d) - %d(%d)}$. Evaluating the radical gives $c_+ = %s$.`, l, m, l, l+1, m, m+1, ans),
			physicsMeta{
				unit: "hbar", dimension: "M L^2 T^-1",
				signConvention: "positive real rising-ladder coefficient for m below l",
				coordinates:    "spherical angular-momentum eigenbasis |l,m>",
				modelValidity:  "angular-momentum ladder algebra with L_+ = L_x + iL_y",
				limitingCase:   "coefficient vanishes at the top state m = l; grows near the middle of the multiplet",
			},
			map[string]string{"l": strconv.Itoa(l), "m": strconv.Itoa(m)},
		)
	default:
		l := randRange(1, 8)
		m := randRange(0, l)
		angle := rad2deg(math.Acos(float64(m) / math.Sqrt(float64(l*(l+1)))))
		ans := fmt2(angle)
		return makeProblem("oa_cone_angle", kp,
			fmt.Sprintf(`For an angular-momentum eigenstate $|l=%d, m=%d\rangle$, compute the minimum polar cone angle $\theta = \arccos[m/\sqrt{l(l+1)}]$ between the angular momentum vector and the z-axis in degrees. Round to 2 decimal places.`, l, m),
			ans,
			fmt.Sprintf(`The cosine is $m/\sqrt{l(l+1)} = %d/\sqrt{%d} = %s$. Taking the arccosine gives $\theta = %s^\circ$.`, m, l*(l+1), fmt2(float64(m)/math.Sqrt(float64(l*(l+1)))), ans),
			physicsMeta{
				unit: "deg", dimension: "1 (angle)",
				signConvention: "polar angle from +z for nonnegative magnetic quantum number m",
				coordinates:    "spherical polar angle on the angular-momentum cone",
				modelValidity:  "semiclassical vector-cone picture of an |l,m> eigenstate",
				limitingCase:   "angle is 90 degrees at m = 0 and approaches a small angle for stretched large-l states",
			},
			map[string]string{"l": strconv.Itoa(l), "m": strconv.Itoa(m)},
		)
	}
}

func genSphericalHarmonics(kp int) generator.Problem {
	switch kp {
	case 1:
		l1 := randRange(1, 4)
		l2 := l1 + randRange(1, 3)
		c1 := randRange(1, 5)
		c2 := randRange(1, 5)
		avg := float64(c1*c1*l1*(l1+1)+c2*c2*l2*(l2+1)) / float64(c1*c1+c2*c2)
		ans := fmt2(avg)
		return makeProblem("sh_l2_expect", kp,
			fmt.Sprintf(`An angular state is proportional to $%d\,Y_{%d}^{0}(\theta,\phi) + %d\,Y_{%d}^{0}(\theta,\phi)$. Using orthonormality of spherical harmonics, compute the expectation value $\langle L^2\rangle/\hbar^2$. Round to 2 decimal places.`, c1, l1, c2, l2),
			ans,
			fmt.Sprintf(`Normalize by $N = %d^2 + %d^2 = %d$. The $L^2$ eigenvalues are $\hbar^2 l(l+1)$, so $\langle L^2\rangle/\hbar^2 = (%d \cdot %d + %d \cdot %d)/%d = %s$.`, c1, c2, c1*c1+c2*c2, c1*c1, l1*(l1+1), c2*c2, l2*(l2+1), c1*c1+c2*c2, ans),
			physicsMeta{
				unit: "1 (ratio to hbar^2)", dimension: "1",
				signConvention: "positive expectation value from nonnegative l(l+1) weights",
				coordinates:    "spherical coordinates theta and phi on the unit sphere",
				modelValidity:  "orthonormal spherical-harmonic expansion with fixed azimuthal m = 0",
				limitingCase:   "expectation equals l1(l1+1) when the first coefficient dominates",
			},
			map[string]string{"l1": strconv.Itoa(l1), "l2": strconv.Itoa(l2), "c1": strconv.Itoa(c1), "c2": strconv.Itoa(c2)},
		)
	case 2:
		l := randRange(1, 10)
		m := randRange(-l, l)
		nodes := l - absInt(m)
		ans := strconv.Itoa(nodes)
		return makeProblem("sh_polar_nodes", kp,
			fmt.Sprintf(`A spherical harmonic $Y_l^m(\theta,\phi)$ has $l = %d$ and $m = %d$. Compute the number of polar conical angular nodes $l - |m|$. Enter an integer.`, l, m),
			ans,
			fmt.Sprintf(`The angular function has $|m|$ azimuthal planar nodes and $l - |m|$ polar nodes. Here $%d - |%d| = %s$.`, l, m, ans),
			physicsMeta{
				unit: "1 (node count)", dimension: "1",
				signConvention: "nonnegative integer count of polar nodal cones from theta dependence",
				coordinates:    "spherical angular coordinates theta and phi on S^2",
				modelValidity:  "associated Legendre structure of the spherical harmonics with |m| <= l",
				limitingCase:   "nodeless polar profile for stretched states with |m| = l; l polar nodes at m = 0",
			},
			map[string]string{"l": strconv.Itoa(l), "m": strconv.Itoa(m)},
		)
	default:
		c1 := randRange(1, 10)
		c2 := randRange(1, 10)
		prob := float64(c1*c1) / float64(c1*c1+c2*c2)
		ans := fmt2(prob)
		return makeProblem("sh_prob_l1", kp,
			fmt.Sprintf(`A normalized angular state is built from an orthonormal combination proportional to $%d\,Y_1^0 + %d\,Y_2^0$. Compute the probability of measuring orbital angular momentum quantum number $l = 1$. Round to 2 decimal places.`, c1, c2),
			ans,
			fmt.Sprintf(`Orthonormality makes the squared amplitudes additive: $P(l=1) = %d^2/(%d^2 + %d^2) = %s$.`, c1, c1, c2, ans),
			physicsMeta{
				unit: "1 (probability)", dimension: "1",
				signConvention: "nonnegative Born probability for the l = 1 subspace",
				coordinates:    "orthonormal spherical-harmonic basis on S^2",
				modelValidity:  "Born rule on a finite orthonormal superposition of angular eigenfunctions",
				limitingCase:   "probability approaches one as the second coefficient vanishes",
			},
			map[string]string{"c1": strconv.Itoa(c1), "c2": strconv.Itoa(c2)},
		)
	}
}

func genCentralPotentials(kp int) generator.Problem {
	switch kp {
	case 1:
		n := randRange(1, 8)
		mRatio := randRange(1, 4)
		aPm := randRange(100, 800)
		energy := wellEnergyEV(float64(n), float64(mRatio), float64(aPm)*1e-12)
		ans := fmt2(energy)
		return makeProblem("cp_sphere_well", kp,
			fmt.Sprintf(`A particle of mass $m = %d\,m_e$ is confined in a 3D infinite spherical well of radius $a = %d\,\text{pm}$ in an $l = 0$ state with radial quantum number $n = %d$. Using $u(r) = rR(r)$ with $u(0) = u(a) = 0$, compute its energy in eV. Round to 2 decimal places.`, mRatio, aPm, n),
			ans,
			fmt.Sprintf(`The reduced radial function $u(r) = rR(r)$ obeys a 1D infinite-well equation on $[0,a]$, so $E_n = n^2\pi^2\hbar^2/(2ma^2)$. Substituting the given mass and radius gives $%s$ eV.`, ans),
			physicsMeta{
				unit: "eV", dimension: "M L^2 T^-2",
				signConvention: "positive energy measured from zero potential inside the sphere",
				coordinates:    "spherical radius r with l = 0 s-wave reduced radial coordinate u(r)",
				modelValidity:  "infinite spherical well with Dirichlet boundary condition at r = a",
				limitingCase:   "E_n scales as n^2 and 1/(m a^2); l = 0 ground state is nodeless",
			},
			map[string]string{"n": strconv.Itoa(n), "m_ratio": strconv.Itoa(mRatio), "a_pm": strconv.Itoa(aPm)},
		)
	case 2:
		l := randRange(1, 5)
		mRatio := randRange(1, 4)
		rPm := randRange(50, 500)
		vCent := constHBAR * constHBAR * float64(l*(l+1)) / (2.0 * float64(mRatio) * constMe * math.Pow(float64(rPm)*1e-12, 2)) / constEV
		ans := fmt2(vCent)
		return makeProblem("cp_centrifugal", kp,
			fmt.Sprintf(`A particle of mass $m = %d\,m_e$ has orbital angular momentum $l = %d$ at radius $r = %d\,\text{pm}$. Compute the centrifugal potential $V_{\text{cent}} = \hbar^2 l(l+1)/(2mr^2)$ in eV. Round to 2 decimal places.`, mRatio, l, rPm),
			ans,
			fmt.Sprintf(`Substitute $l = %d$, $r = %s$ m and $m = %d \times %s$ kg into $V_{\text{cent}} = \hbar^2 l(l+1)/(2mr^2)$. Converting to eV gives $%s$ eV.`, l, fmt2(float64(rPm)*1e-12), mRatio, fmt2(constMe), ans),
			physicsMeta{
				unit: "eV", dimension: "M L^2 T^-2",
				signConvention: "positive repulsive centrifugal barrier in the effective radial potential",
				coordinates:    "spherical radial coordinate r from the potential center",
				modelValidity:  "3D central potential separated in spherical harmonics with angular quantum number l",
				limitingCase:   "centrifugal barrier vanishes for l = 0 and diverges as r -> 0 for l > 0",
			},
			map[string]string{"l": strconv.Itoa(l), "m_ratio": strconv.Itoa(mRatio), "r_pm": strconv.Itoa(rPm)},
		)
	default:
		n := randRange(1, 10)
		l := randRange(0, n-1)
		z := randRange(1, 6)
		meanPm := constA0 * 1e12 / (2.0 * float64(z)) * float64(3*n*n-l*(l+1))
		ans := fmt2(meanPm)
		return makeProblem("cp_mean_radius", kp,
			fmt.Sprintf(`A hydrogen-like ion has nuclear charge $Z = %d$ and an electron in state $n = %d$, $l = %d$. Compute the mean radius $\langle r\rangle_{nl} = (a_0/(2Z))[3n^2 - l(l+1)]$ in pm. Round to 2 decimal places.`, z, n, l),
			ans,
			fmt.Sprintf(`With $a_0 = %s$ pm, $Z = %d$, $n = %d$ and $l = %d$, the bracket is $3(%d) - %d(%d) = %d$. Dividing by $2Z$ and multiplying by $a_0$ gives $%s$ pm.`, fmt2(constA0*1e12), z, n, l, n*n, l, l+1, 3*n*n-l*(l+1), ans),
			physicsMeta{
				unit: "pm", dimension: "L",
				signConvention: "positive expectation value of radial distance from the nucleus",
				coordinates:    "spherical radial coordinate r with hydrogenic |n,l,m> wavefunction",
				modelValidity:  "Coulomb central potential with hydrogenic radial eigenfunctions",
				limitingCase:   "mean radius grows as n^2/Z and decreases with larger l at fixed n",
			},
			map[string]string{"n": strconv.Itoa(n), "l": strconv.Itoa(l), "Z": strconv.Itoa(z)},
		)
	}
}

func genHydrogenSpectrum(kp int) generator.Problem {
	switch kp {
	case 1:
		z := randRange(1, 8)
		n := randRange(1, 10)
		energy := -constRydbergEV * float64(z*z) / float64(n*n)
		ans := fmt2(energy)
		return makeProblem("hspec_energy", kp,
			fmt.Sprintf(`A hydrogen-like ion has nuclear charge $Z = %d$ and the electron occupies principal quantum number $n = %d$. Compute the bound-state energy $E_n = -13.606\,Z^2/n^2\,\text{eV}$ in eV. Round to 2 decimal places.`, z, n),
			ans,
			fmt.Sprintf(`Substitute $Z = %d$ and $n = %d$ into $E_n = -13.606 Z^2/n^2$. This gives $E_n = %s$ eV. The negative sign denotes a bound state relative to free-electron zero.`, z, n, ans),
			physicsMeta{
				unit: "eV", dimension: "M L^2 T^-2",
				signConvention: "negative bound-state energy with zero at the ionization threshold",
				coordinates:    "spherical Coulomb potential centered on the nucleus",
				modelValidity:  "nonrelativistic hydrogenic atom with infinite nuclear mass",
				limitingCase:   "E_n -> 0 as n -> infinity and deepens as Z grows",
			},
			map[string]string{"Z": strconv.Itoa(z), "n": strconv.Itoa(n)},
		)
	case 2:
		z := randRange(1, 4)
		nf := randRange(1, 4)
		ni := randRange(5, 12)
		deltaE := constRydbergEV * float64(z*z) * (1.0/float64(nf*nf) - 1.0/float64(ni*ni))
		lambdaNm := constH * constC / (deltaE * constEV) * 1e9
		ans := fmt2(lambdaNm)
		return makeProblem("hspec_transition", kp,
			fmt.Sprintf(`An electron in a hydrogen-like ion with $Z = %d$ falls from $n_i = %d$ to $n_f = %d$. Compute the emitted photon wavelength in nm using $\Delta E = 13.606 Z^2(1/n_f^2 - 1/n_i^2)$ eV and $\lambda = hc/\Delta E$. Round to 2 decimal places.`, z, ni, nf),
			ans,
			fmt.Sprintf(`The transition energy is $\Delta E = 13.606(%d)^2(1/%d^2 - 1/%d^2) = %s$ eV. Converting through $\lambda = hc/\Delta E$ gives $%s$ nm.`, z, nf, ni, fmt2(deltaE), ans),
			physicsMeta{
				unit: "nm", dimension: "L",
				signConvention: "positive emitted wavelength for downward transition n_i > n_f",
				coordinates:    "spherical hydrogenic levels labeled by principal quantum number n",
				modelValidity:  "electric-dipole Rydberg transition in a hydrogen-like ion with infinite nuclear mass",
				limitingCase:   "wavelength approaches the series limit as n_i -> infinity",
			},
			map[string]string{"Z": strconv.Itoa(z), "nf": strconv.Itoa(nf), "ni": strconv.Itoa(ni)},
		)
	default:
		n := randRange(1, 60)
		cap := 2 * n * n
		ans := strconv.Itoa(cap)
		return makeProblem("hspec_degeneracy", kp,
			fmt.Sprintf(`For a hydrogenic principal shell with $n = %d$, compute the spin-included electron capacity $2n^2$ counting orbital and spin degrees of freedom. Enter an integer.`, n),
			ans,
			fmt.Sprintf(`For principal level $n$ the orbital states number $n^2$ and each admits two spin projections. Thus the shell capacity is $2n^2 = 2(%d)^2 = %s$.`, n, ans),
			physicsMeta{
				unit: "1 (state count)", dimension: "1",
				signConvention: "nonnegative integer degeneracy including electron spin",
				coordinates:    "hydrogen-like energy-level manifold labeled by (n,l,m,s)",
				modelValidity:  "Coulomb accidental l-degeneracy with spin degeneracy in the nonrelativistic atom",
				limitingCase:   "n = 1 capacity is 2 electrons; degeneracy grows quadratically with n",
			},
			map[string]string{"n": strconv.Itoa(n)},
		)
	}
}

func genHydrogenWavefunctions(kp int) generator.Problem {
	switch kp {
	case 1:
		z := randRange(1, 10)
		n := randRange(1, 10)
		a0Nm := constA0 * 1e9
		density := float64(z*z*z) / (math.Pi * math.Pow(float64(n)*a0Nm, 3) * 1000.0)
		ans := fmt2(density)
		return makeProblem("hwf_nuclear_density", kp,
			fmt.Sprintf(`A hydrogen-like ion has nuclear charge $Z = %d$ and the electron occupies an ns orbital with principal quantum number $n = %d$. Compute the probability density at the nucleus $|\psi_{n00}(0)|^2 = Z^3/(\pi n^3 a_0^3)$ in units of $10^3\,\text{nm}^{-3}$. Round to 2 decimal places.`, z, n),
			ans,
			fmt.Sprintf(`With $a_0 = %s$ nm, $Z = %d$ and $n = %d$, evaluate $Z^3/(\pi n^3 a_0^3)$ and express the result in $10^3\,\text{nm}^{-3}$. This gives $%s$.`, fmt2(a0Nm), z, n, ans),
			physicsMeta{
				unit: "10^3 nm^-3", dimension: "L^-3",
				signConvention: "nonnegative probability density at r = 0 for s orbitals",
				coordinates:    "spherical radius r with origin at the nucleus",
				modelValidity:  "hydrogenic s-state wavefunction with point nucleus and infinite nuclear mass",
				limitingCase:   "density scales as Z^3/n^3 and vanishes for states with l > 0",
			},
			map[string]string{"Z": strconv.Itoa(z), "n": strconv.Itoa(n)},
		)
	case 2:
		n := randRange(2, 20)
		l := randRange(0, n-1)
		nodes := n - l - 1
		ans := strconv.Itoa(nodes)
		return makeProblem("hwf_radial_nodes", kp,
			fmt.Sprintf(`A hydrogenic orbital is labeled by principal quantum number $n = %d$ and orbital quantum number $l = %d$. Compute its number of finite radial nodes $n - l - 1$. Enter an integer.`, n, l),
			ans,
			fmt.Sprintf(`Radial nodes are zeros of the radial wavefunction at finite positive r. The count is $n - l - 1 = %d - %d - 1 = %s$.`, n, l, ans),
			physicsMeta{
				unit: "1 (node count)", dimension: "1",
				signConvention: "nonnegative integer count of finite radial zeros",
				coordinates:    "spherical radial coordinate r > 0",
				modelValidity:  "hydrogenic radial wavefunction R_nl(r) with associated Laguerre polynomial",
				limitingCase:   "nodeless circular orbitals have l = n - 1; s states have n - 1 radial nodes",
			},
			map[string]string{"n": strconv.Itoa(n), "l": strconv.Itoa(l)},
		)
	default:
		n := randRange(1, 10)
		l := randRange(0, n-1)
		z := randRange(1, 6)
		meanPm := constA0 * 1e12 / (2.0 * float64(z)) * float64(3*n*n-l*(l+1))
		ans := fmt2(meanPm)
		return makeProblem("hwf_mean_radius", kp,
			fmt.Sprintf(`A hydrogenic electron occupies state $n = %d$, $l = %d$ around a nucleus of charge $Z = %d$. Compute the mean radius $\langle r\rangle = (a_0/(2Z))[3n^2 - l(l+1)]$ in pm. Round to 2 decimal places.`, n, l, z),
			ans,
			fmt.Sprintf(`With $a_0 = %s$ pm, insert $Z = %d$, $n = %d$ and $l = %d$ into the hydrogenic expectation formula. The bracket is $%d$ and $\langle r\rangle = %s$ pm.`, fmt2(constA0*1e12), z, n, l, 3*n*n-l*(l+1), ans),
			physicsMeta{
				unit: "pm", dimension: "L",
				signConvention: "positive mean radial distance from the nucleus",
				coordinates:    "spherical radial coordinate r for hydrogenic |n,l,m> states",
				modelValidity:  "Coulomb hydrogenic radial distribution with l <= n-1",
				limitingCase:   "outer shells have larger mean radius; more eccentric l has smaller <r> at fixed n",
			},
			map[string]string{"n": strconv.Itoa(n), "l": strconv.Itoa(l), "Z": strconv.Itoa(z)},
		)
	}
}

func genLandauLevels(kp int) generator.Problem {
	switch kp {
	case 1:
		k := randRange(1, 20)
		b := randRange(10, 200)
		x0Nm := constHBAR * float64(k) * 1e8 / (constQE * float64(b) * 1e-3) * 1e9
		ans := fmt2(x0Nm)
		return makeProblem("landau_guiding", kp,
			fmt.Sprintf(`A charged particle moves in a uniform magnetic field $B = %d\,\text{mT}$ with Landau-gauge wavevector $k_y = %d \times 10^8\,\text{m}^{-1}$. Compute the guiding-center coordinate $x_0 = \hbar k_y/(qB)$ in nm for $|q| = e$. Round to 2 decimal places.`, b, k),
			ans,
			fmt.Sprintf(`Use $x_0 = \hbar k_y/(eB)$ with $k_y = %d \times 10^8\,\text{m}^{-1}$ and $B = %s$ T. This gives $x_0 = %s$ nm.`, k, fmt2(float64(b)*1e-3), ans),
			physicsMeta{
				unit: "nm", dimension: "L",
				signConvention: "positive guiding-center coordinate for positive ky and positive B along +z",
				coordinates:    "Landau gauge A = (0, Bx, 0) with y-momentum plane waves",
				modelValidity:  "2D charged particle in a uniform perpendicular magnetic field in Landau gauge",
				limitingCase:   "x0 -> 0 as ky -> 0 and shifts inversely with magnetic field",
			},
			map[string]string{"k_y_1e8": strconv.Itoa(k), "B_mT": strconv.Itoa(b)},
		)
	case 2:
		b := randRange(1, 20)
		n := randRange(0, 6)
		lB := math.Sqrt(constHBAR/(constQE*float64(b))) * 1e9
		rN := lB * math.Sqrt(float64(2*n+1))
		ans := fmt2(rN)
		return makeProblem("landau_orbit_radius", kp,
			fmt.Sprintf(`An electron occupies Landau level $n = %d$ in a magnetic field $B = %d\,\text{T}$. Compute the cyclotron orbit radius $r_n = l_B\sqrt{2n+1}$ in nm, where $l_B = \sqrt{\hbar/(eB)}$. Round to 2 decimal places.`, n, b),
			ans,
			fmt.Sprintf(`The magnetic length is $l_B = \sqrt{\hbar/(e \cdot %d)} = %s$ nm. Multiplying by $\sqrt{2(%d)+1}$ gives $r_n = %s$ nm.`, b, fmt2(lB), n, ans),
			physicsMeta{
				unit: "nm", dimension: "L",
				signConvention: "positive cyclotron orbit radius from the magnetic length scale",
				coordinates:    "2D plane perpendicular to the magnetic field B along z",
				modelValidity:  "nonrelativistic charged particle in a uniform magnetic field with Landau quantization",
				limitingCase:   "radius grows as sqrt(n) and shrinks as sqrt(B) increases",
			},
			map[string]string{"B_T": strconv.Itoa(b), "n": strconv.Itoa(n)},
		)
	default:
		density := randRange(1, 20)
		b := randRange(1, 10)
		nu := 4.135667696 * float64(density) / float64(b)
		ans := fmt2(nu)
		return makeProblem("landau_filling", kp,
			fmt.Sprintf(`A two-dimensional electron gas has areal density $n_e = %d \times 10^{11}\,\text{cm}^{-2}$ in a perpendicular magnetic field $B = %d\,\text{T}$. Compute the Landau filling factor $\nu = n_e h/(eB)$. Round to 2 decimal places.`, density, b),
			ans,
			fmt.Sprintf(`Convert $n_e$ to $%d \times 10^{15}\,\text{m}^{-2}$. Then $\nu = n_e h/(eB) = (h/e)(%d \times 10^{15})/%d = %s$.`, density, density, b, ans),
			physicsMeta{
				unit: "1 (filling factor)", dimension: "1",
				signConvention: "nonnegative dimensionless filling factor counting filled Landau levels",
				coordinates:    "2D electron plane perpendicular to uniform magnetic field B",
				modelValidity:  "2D degenerate electron gas in the integer quantum Hall single-particle picture",
				limitingCase:   "nu is integer at filled Landau levels and grows linearly with density or inverse B",
			},
			map[string]string{"n_e_1e11": strconv.Itoa(density), "B_T": strconv.Itoa(b)},
		)
	}
}
