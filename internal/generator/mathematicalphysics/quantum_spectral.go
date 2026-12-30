package mathematicalphysics

import (
	"fmt"
	"math"
	"math/rand"
	"sort"

	"github.com/chuma-beep/mathua/internal/generator"
)

func quantumSpectralConcepts() []mpGen {
	return []mpGen{
		{id: "mathphys.qs.hilbert_axioms", label: "Dirac-von Neumann Hilbert-space axioms of quantum mechanics", gen: genHilbertAxioms},
		{id: "mathphys.qs.stone_unitary", label: "Stone's theorem and strongly continuous unitary groups", gen: genStoneUnitary},
		{id: "mathphys.qs.deficiency_indices", label: "Symmetric extensions and von Neumann deficiency indices", gen: genDeficiencyIndices},
		{id: "mathphys.qs.kato_rellich", label: "Relative boundedness and the Kato-Rellich theorem", gen: genKatoRellich},
		{id: "mathphys.qs.schrodinger_spectrum", label: "Discrete and essential spectrum of Schrodinger operators", gen: genSchrodingerSpectrum},
		{id: "mathphys.qs.minmax_courant", label: "Courant-Fischer min-max principle for eigenvalues", gen: genMinmaxCourant},
		{id: "mathphys.qs.quadratic_forms", label: "Friedrichs extension and semibounded quadratic forms", gen: genQuadraticForms},
		{id: "mathphys.qs.moller_scattering", label: "Scattering theory, Moller wave operators and S-matrix", gen: genMollerScattering},
		{id: "mathphys.qs.wiener_feynman_kac", label: "Wiener measure and the Feynman-Kac formula", gen: genWienerFeynmanKac},
		{id: "mathphys.qs.path_integrals", label: "Trotter product formula and Feynman path integrals", gen: genPathIntegrals},
	}
}

func genHilbertAxioms(kp int) generator.Problem {
	switch kp {
	case 1:
		d := limit(3, 30)
		m := limit(1, d-1)
		p := float64(m) / float64(d)
		ans := p*p + (1-p)*(1-p)
		return mkProblem("hilbert_purity", kp,
			fmt.Sprintf(`A two-level density operator is diagonal in an orthonormal basis with eigenvalue $p = %d/%d$ on the first state and $1-p$ on the second. Compute the purity $\operatorname{Tr}(\rho^2)$. Round to 4 decimal places.`, m, d),
			fmtFloat4(ans),
			fmt.Sprintf(`For a diagonal state the purity is $p^2 + (1-p)^2 = (%d/%d)^2 + (%d/%d)^2 = %s$.`, m, d, d-m, d, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "trace of squared density operator",
				signConvention: "positive density matrix with trace one",
				coordinates:    "two-dimensional complex Hilbert space",
				modelValidity:  "orthogonal pure-state decomposition with probabilities in [0,1]",
				limitingCase:   "purity equals 1 for a pure state and 1/2 for the maximally mixed qubit",
			},
			pfacts("d", d, "m", m))
	case 2:
		a := limit(1, 20)
		b := limit(1, 20)
		c := limit(1, 20)
		ans := float64(a+b) / float64(a+b+c)
		return mkProblem("hilbert_born_prob", kp,
			fmt.Sprintf(`A mixed state on a three-dimensional Hilbert space is diagonal with unnormalized weights $%d$, $%d$ and $%d$. For the spectral projection onto the first two basis states, compute the Born probability $\operatorname{Tr}(\rho P)$ rounded to 4 decimal places.`, a, b, c),
			fmtFloat4(ans),
			fmt.Sprintf(`Normalizing gives $Z = %d + %d + %d = %d$. The projection keeps the first two weights, so the probability is $(%d + %d)/%d = %s$.`, a, b, c, a+b+c, a, b, a+b+c, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "probability",
				signConvention: "positive weights and orthogonal rank-two spectral projection",
				coordinates:    "diagonal density operator on C^3",
				modelValidity:  "finite-dimensional density operator and projection-valued spectral measure",
				limitingCase:   "probability tends to 1 when the third weight is negligible and to 0 when the projection is trivial",
			},
			pfacts("a", a, "b", b, "c", c))
	default:
		d := limit(3, 40)
		m := limit(1, d-1)
		p := float64(m) / float64(d)
		ans := p * (1 - p)
		return mkProblem("hilbert_variance", kp,
			fmt.Sprintf(`For the two-level state $\rho = \operatorname{diag}(%d/%d, %d/%d)$ and the observable $Z = \operatorname{diag}(1,-1)$, compute the variance $(\Delta Z)^2$. Round to 4 decimal places.`, m, d, d-m, d),
			fmtFloat4(ans),
			fmt.Sprintf(`Here $p = %d/%d$, so $(\Delta Z)^2 = p(1-p) = %d \cdot %d / %d^2 = %s$.`, m, d, m, d-m, d, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "squared observable spread",
				signConvention: "variance of a Hermitian operator in a normalized state",
				coordinates:    "Bloch z-axis representation of a diagonal qubit state",
				modelValidity:  "finite-dimensional density matrix with eigenvalues in [0,1]",
				limitingCase:   "variance vanishes for pure eigenstates and is maximal at p = 1/2",
			},
			pfacts("d", d, "m", m))
	}
}

func genStoneUnitary(kp int) generator.Problem {
	switch kp {
	case 1:
		E := limit(1, 20)
		t := limit(1, 20)
		ans := 2 * math.Abs(math.Sin(float64(E*t)/2.0))
		return mkProblem("stone_norm_distance", kp,
			fmt.Sprintf(`A unitary group has the single eigenphase $U(t) = e^{-i(%d)t}$ with $\hbar = 1$ on a one-dimensional invariant subspace. Compute the operator norm distance $\|U(t)-I\|$ at $t = %d$. Round to 4 decimal places.`, E, t),
			fmtFloat4(ans),
			fmt.Sprintf(`The difference is $e^{-iEt} - 1$, whose modulus is $2|\sin(Et/2)| = 2|\sin(%d/2)| = %s$. This is the strong-continuity scale of an unbounded generator group.`, E*t, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "operator norm",
				signConvention: "unitary evolution phase e^{-iEt} with hbar = 1",
				coordinates:    "spectral representation of a one-parameter unitary group",
				modelValidity:  "one-dimensional spectral subspace of a self-adjoint Hamiltonian",
				limitingCase:   "distance vanishes at t = 0 and is bounded above by 2 for all times",
			},
			pfacts("E", E, "t", t))
	case 2:
		E1 := limit(1, 40)
		E2 := E1 + limit(1, 30)
		ans := E2 - E1
		return mkProblem("stone_bohr_frequency", kp,
			fmt.Sprintf(`Two spectral energies of a Hamiltonian are $E_1 = %d$ and $E_2 = %d$ in units with $\hbar = 1$. Compute the Bohr angular frequency $\omega = E_2 - E_1$ of the unitary evolution phase.`, E1, E2),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`The phase difference evolves as $e^{-i(E_2-E_1)t}$, so $\omega = E_2 - E_1 = %d - %d = %d$.`, E2, E1, ans),
			physMeta{
				unit: "dimensionless", dimension: "angular frequency",
				signConvention: "hbar = 1 and positive frequency for E2 > E1",
				coordinates:    "discrete two-level spectral basis",
				modelValidity:  "unitary group generated by a self-adjoint operator on its domain",
				limitingCase:   "frequency vanishes at a degeneracy E2 = E1 and is linear in the gap",
			},
			pfacts("E1", E1, "E2", E2))
	default:
		E1 := limit(1, 30)
		E2 := limit(1, 30)
		a := limit(-10, 10)
		if a == 0 {
			a = 3
		}
		ans := (E1 - E2) * a
		return mkProblem("stone_commutator_matrix", kp,
			fmt.Sprintf(`Let $H = \operatorname{diag}(%d, %d)$ and $A = \begin{pmatrix} 0 & %d \\ %d & 0 \end{pmatrix}$ in units $\hbar = 1$. Compute the $(1,2)$ matrix element of $[H,A]$.`, E1, E2, a, a),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Multiplying matrices gives $(HA-AH)_{12} = E_1 A_{12} - A_{12} E_2 = (E_1-E_2)a = (%d-%d)(%d) = %d$.`, E1, E2, a, ans),
			physMeta{
				unit: "dimensionless", dimension: "energy",
				signConvention: "[H,A] = HA - AH with hbar = 1",
				coordinates:    "two-dimensional energy eigenbasis",
				modelValidity:  "finite-dimensional Hermitian matrices with smooth unitary dynamics",
				limitingCase:   "commutator vanishes at degeneracy or when the off-diagonal coupling vanishes",
			},
			pfacts("E1", E1, "E2", E2, "a", a))
	}
}

func genDeficiencyIndices(kp int) generator.Problem {
	switch kp {
	case 1:
		uL := limit(-10, 10)
		vL := limit(-10, 10)
		u0 := limit(-10, 10)
		v0 := limit(-10, 10)
		ans := uL*vL - u0*v0
		return mkProblem("deficiency_boundary_form", kp,
			fmt.Sprintf(`For the momentum operator $p = -i\,d/dx$ on $[0,L]$, real boundary values are $u(L)=%d$, $v(L)=%d$, $u(0)=%d$ and $v(0)=%d$. Compute the real coefficient of $i$ in the boundary form $\langle pu,v\rangle - \langle u,pv\rangle$.`, uL, vL, u0, v0),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Integration by parts gives $\langle pu,v\rangle-\langle u,pv\rangle = i(u(L)v(L)-u(0)v(0))$. Substituting gives $i(%d \cdot %d - (%d) \cdot %d) = i(%d)$.`, uL, vL, u0, v0, ans),
			physMeta{
				unit: "dimensionless", dimension: "boundary-form coefficient",
				signConvention: "p = -i d/dx and boundary form i(u(L)v(L)-u(0)v(0))",
				coordinates:    "compact interval [0,L] with endpoint values",
				modelValidity:  "real-valued boundary data in the maximal domain of the momentum operator",
				limitingCase:   "boundary form vanishes for periodic or Dirichlet-matched endpoint conditions",
			},
			pfacts("uL", uL, "vL", vL, "u0", u0, "v0", v0))
	case 2:
		d := limit(1, 30)
		a := limit(0, 5)
		b := limit(0, 5)
		ans := d + a + b
		return mkProblem("deficiency_neumann_dimension", kp,
			fmt.Sprintf(`A densely defined closed symmetric operator has $\dim D(T) = %d$, deficiency dimensions $\dim K_+ = %d$ and $\dim K_- = %d$. Use the first von Neumann decomposition to compute $\dim D(T^*)$.`, d, a, b),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`The orthogonal decomposition $D(T^*) = D(T) \oplus K_+ \oplus K_-$ adds the dimensions, so $\dim D(T^*) = %d + %d + %d = %d$.`, d, a, b, ans),
			physMeta{
				unit: "dimensionless", dimension: "Hilbert-space dimension",
				signConvention: "orthogonal direct sum of deficiency subspaces",
				coordinates:    "closure of operator domain and deficiency subspaces",
				modelValidity:  "closed symmetric operator with finite deficiency indices",
				limitingCase:   "self-adjoint closure corresponds to a = b = 0",
			},
			pfacts("d", d, "a", a, "b", b))
	default:
		n1 := limit(1, 30)
		n2 := limit(1, 30)
		ans := n1*n1 + n2*n2
		return mkProblem("deficiency_unitary_dimension", kp,
			fmt.Sprintf(`A block direct sum of symmetric operators has deficiency indices $(%d,%d)$ on the first block and $(%d,%d)$ on the second. Compute the real dimension of the unitary group $U(%d)\times U(%d)$ parameterizing its self-adjoint extensions.`, n1, n1, n2, n2, n1, n2),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`The group of self-adjoint extension parameters is $U(n_1)\times U(n_2)$. Since $\dim_{\mathbb{R}} U(n) = n^2$, the total real dimension is $%d^2 + %d^2 = %d$.`, n1, n2, ans),
			physMeta{
				unit: "dimensionless", dimension: "real manifold dimension",
				signConvention: "unitary matrices with positive determinant-free U(n) convention",
				coordinates:    "space of self-adjoint extension boundary conditions",
				modelValidity:  "equal deficiency indices on each direct-sum block",
				limitingCase:   "the U(1) phase circle has real dimension 1 when n = 1",
			},
			pfacts("n1", n1, "n2", n2))
	}
}

func genKatoRellich(kp int) generator.Problem {
	switch kp {
	case 1:
		a10 := limit(1, 9)
		b := limit(1, 50)
		mu := limit(1, 30)
		ans := float64(a10)/10.0 + float64(b)/float64(mu)
		return mkProblem("kato_rellich_resolvent_bound", kp,
			fmt.Sprintf(`For a self-adjoint operator $A \ge 0$ and a perturbation satisfying $\|B\psi\| \le a\|A\psi\| + b\|\psi\|$ with $a = %d/10$ and $b = %d$, use $\|A(A+i\mu)^{-1}\|\le 1$ and $\|(A+i\mu)^{-1}\|\le 1/\mu$ to compute the resulting upper bound $a + b/\mu$ at $\mu = %d$. Round to 4 decimal places.`, a10, b, mu),
			fmtFloat4(ans),
			fmt.Sprintf(`Substituting $a = %d/10$, $b = %d$ and $\mu = %d$ gives $a + b/\mu = %d/10 + %d/%d = %s$.`, a10, b, mu, a10, b, mu, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "resolvent norm bound",
				signConvention: "nonnegative self-adjoint reference operator A >= 0",
				coordinates:    "spectral representation of A with spectral parameter i mu",
				modelValidity:  "A-bounded perturbation with relative bound a < 1 and lower bound b",
				limitingCase:   "bound decreases to a as mu -> infinity and increases as mu -> 0",
			},
			pfacts("a10", a10, "b", b, "mu", mu))
	case 2:
		a10 := limit(1, 9)
		b := limit(1, 50)
		ans := -10.0 * float64(b) / float64(10-a10)
		return mkProblem("kato_rellich_lower_bound", kp,
			fmt.Sprintf(`Let $A \ge 0$ and $B$ satisfy $\|B\psi\| \le a\|A\psi\| + b\|\psi\|$ with $a = %d/10$ and $b = %d$. Compute the Kato-Rellich lower spectral bound $-b/(1-a)$ of $A+B$. Round to 2 decimal places.`, a10, b),
			fmtFloat2(ans),
			fmt.Sprintf(`Since $1-a = 1-%d/10 = %d/10$, the lower bound is $-b/(1-a) = -%d/(%d/10) = %s$.`, a10, 10-a10, b, 10-a10, fmtFloat2(ans)),
			physMeta{
				unit: "dimensionless", dimension: "energy spectral bound",
				signConvention: "lower bound of the spectrum, negative when perturbation lowers energies",
				coordinates:    "spectral line with bounded-relative perturbation",
				modelValidity:  "relative bound a < 1 with finite b and A self-adjoint >= 0",
				limitingCase:   "bound tends to minus infinity as a approaches 1 from below",
			},
			pfacts("a10", a10, "b", b))
	default:
		Z := limit(1, 30)
		n := limit(1, 12)
		ans := float64(Z*Z) / float64(2*n*n)
		return mkProblem("kato_rellich_hydrogen_energy", kp,
			fmt.Sprintf(`In Hartree atomic units ($\hbar = m_e = e = 1$), consider the Coulomb Hamiltonian $H = -\frac{1}{2}\nabla^2 - %d/r$ on $\mathbb{R}^3$. Compute the binding energy magnitude $|E_n| = Z^2/(2n^2)$ of the level with principal quantum number $n = %d$. Round to 4 decimal places.`, Z, n),
			fmtFloat4(ans),
			fmt.Sprintf(`With $Z = %d$ and $n = %d$, $|E_n| = Z^2/(2n^2) = %d/(2 \cdot %d) = %s$ Hartree. The Coulomb potential is infinitesimally $H^2$-bounded so the domain stays $H^2(\mathbb{R}^3)$.`, Z, n, Z*Z, n*n, fmtFloat4(ans)),
			physMeta{
				unit: "Hartree", dimension: "energy",
				signConvention: "binding energy magnitude positive while E_n = -Z^2/(2n^2)",
				coordinates:    "spherical radius r > 0 in three spatial dimensions",
				modelValidity:  "point Coulomb potential is infinitesimally Laplacian-bounded",
				limitingCase:   "binding energy vanishes as n -> infinity and scales as Z^2",
			},
			pfacts("Z", Z, "n", n))
	}
}

func genSchrodingerSpectrum(kp int) generator.Problem {
	switch kp {
	case 1:
		n := limit(1, 15)
		L := limit(1, 15)
		ans := math.Pi * math.Pi * float64(n*n) / float64(L*L)
		return mkProblem("schrod_box_energy", kp,
			fmt.Sprintf(`For the Dirichlet Laplacian $H = -d^2/dx^2$ on $[0,%d]$ in units $\hbar^2/(2m)=1$, compute the $n$-th eigenvalue with $n = %d$: $E_n = n^2\pi^2/L^2$. Round to 4 decimal places.`, L, n),
			fmtFloat4(ans),
			fmt.Sprintf(`Substituting $L = %d$ and $n = %d$ gives $E_n = %d \pi^2 / %d = %s$. These discrete eigenvalues accumulate only at infinity so the essential spectrum is empty.`, L, n, n*n, L*L, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "energy in units hbar^2/(2m L^2)",
				signConvention: "positive Dirichlet eigenvalues with zero energy reference",
				coordinates:    "interval [0,L] with vanishing endpoint wavefunctions",
				modelValidity:  "one-dimensional infinite square well and compact resolvent",
				limitingCase:   "E_n scales as n^2 and decreases as L grows; levels are simple and discrete",
			},
			pfacts("n", n, "L", L))
	case 2:
		n := limit(0, 10)
		B := limit(1, 20)
		ans := (float64(n) + 0.5) * float64(B)
		return mkProblem("schrod_landau_level", kp,
			fmt.Sprintf(`In a 2D uniform magnetic field with dimensionless field strength $B = %d$ (units $\hbar = q = m = 1$), the Landau levels are $E_n = (n+\frac{1}{2})B$. Compute $E_n$ for $n = %d$. Round to 2 decimal places.`, B, n),
			fmtFloat2(ans),
			fmt.Sprintf(`Substituting gives $E_n = (%d + 1/2)(%d) = %s$. Each Landau level has infinite multiplicity, so every such eigenvalue belongs to the essential spectrum.`, n, B, fmtFloat2(ans)),
			physMeta{
				unit: "dimensionless", dimension: "energy in units hbar omega_c",
				signConvention: "positive Landau ladder with zero-point energy B/2",
				coordinates:    "planar Landau gauge or symmetric gauge magnetic orbitals",
				modelValidity:  "nonrelativistic charged particle in a uniform magnetic field with no electric field",
				limitingCase:   "zero-point energy tends to zero as B -> 0 and level spacing grows linearly in B",
			},
			pfacts("n", n, "B", B))
	default:
		N := limit(0, 20)
		d := limit(1, 8)
		ans := chooseInt(N+d-1, d-1)
		return mkProblem("schrod_osc_degeneracy", kp,
			fmt.Sprintf(`A $d$-dimensional isotropic harmonic oscillator with $d = %d$ has excitation level $N = %d$. Compute the degeneracy $(N+d-1)!/(N!(d-1)!)$ in units where the eigenvalues depend only on $N$.`, d, N),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Distributing $N$ quanta among $d$ oscillator modes gives $\binom{N+d-1}{d-1} = \binom{%d}{%d} = %d$. Confinement makes the spectrum purely discrete with compact resolvent.`, N+d-1, d-1, ans),
			physMeta{
				unit: "dimensionless", dimension: "state degeneracy",
				signConvention: "nonnegative excitation numbers summing to N",
				coordinates:    "Cartesian normal modes of a d-dimensional harmonic trap",
				modelValidity:  "isotropic confining quadratic potential with compact resolvent",
				limitingCase:   "degeneracy is one for N = 0 and grows polynomially in N",
			},
			pfacts("N", N, "d", d))
	}
}

func genMinmaxCourant(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(1, 20)
		b := limit(1, 20)
		c := limit(-10, 10)
		u := limit(-6, 6)
		v := limit(-6, 6)
		if u == 0 && v == 0 {
			u = 1
		}
		num := a*u*u + 2*c*u*v + b*v*v
		den := u*u + v*v
		ans := float64(num) / float64(den)
		return mkProblem("minmax_rayleigh_2d", kp,
			fmt.Sprintf(`For the quadratic form of $H = \begin{pmatrix} %d & %d \\ %d & %d \end{pmatrix}$ and trial vector $\psi = (%d, %d)^T$, compute the Rayleigh quotient $\langle\psi,H\psi\rangle/\langle\psi,\psi\rangle$. Round to 4 decimal places.`, a, c, c, b, u, v),
			fmtFloat4(ans),
			fmt.Sprintf(`Expanding gives $\langle\psi,H\psi\rangle = %d \cdot %d^2 + 2(%d)(%d)(%d) + %d \cdot %d^2 = %d$, while $\langle\psi,\psi\rangle = %d$. The ratio is $%s$.`, a, u, c, u, v, b, v, num, den, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "energy quotient",
				signConvention: "Hermitian 2x2 matrix with real off-diagonal entry",
				coordinates:    "two-dimensional trial-vector space",
				modelValidity:  "nontrivial trial vector with positive norm denominator",
				limitingCase:   "eigenvectors saturate extremal Rayleigh quotients; any trial value bounds the ground energy from above",
			},
			pfacts("a", a, "b", b, "c", c, "u", u, "v", v))
	case 2:
		e1 := limit(-5, 5)
		e2 := e1 + limit(1, 6)
		e3 := e2 + limit(1, 6)
		e4 := e3 + limit(1, 6)
		vals := []int{e1, e2, e3, e4}
		rand.Shuffle(len(vals), func(i, j int) { vals[i], vals[j] = vals[j], vals[i] })
		k := limit(1, 4)
		sorted := append([]int(nil), vals...)
		sort.Ints(sorted)
		ans := sorted[k-1]
		return mkProblem("minmax_ordered_eigenvalue", kp,
			fmt.Sprintf(`A finite-dimensional Hamiltonian has four distinct eigenvalues $%d$, $%d$, $%d$ and $%d$. Use the min-max characterization to identify $\mu_k(H)$ for $k = %d$.`, vals[0], vals[1], vals[2], vals[3], k),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`The min-max principle states that $\mu_k(H)$ is the $k$-th eigenvalue in increasing order. Sorting $%d, %d, %d, %d$ and selecting position $k = %d$ gives $%d$.`, vals[0], vals[1], vals[2], vals[3], k, ans),
			physMeta{
				unit: "dimensionless", dimension: "energy",
				signConvention: "eigenvalues ordered increasingly with multiplicity counted",
				coordinates:    "finite-dimensional spectral basis",
				modelValidity:  "self-adjoint operator with discrete eigenvalues and distinct values",
				limitingCase:   "mu_1 is the ground energy and mu_k approaches the essential-spectrum threshold as k grows",
			},
			pfacts("e1", e1, "e2", e2, "e3", e3, "e4", e4, "k", k))
	default:
		n1 := limit(1, 8)
		n2 := limit(1, 8)
		n3 := limit(1, 8)
		L := limit(1, 12)
		ans := math.Pi * math.Pi * float64(n1*n1+n2*n2+n3*n3) / float64(L*L)
		return mkProblem("minmax_box_3d_energy", kp,
			fmt.Sprintf(`For the Dirichlet Laplacian on a cube of side $L = %d$ in units $\hbar^2/(2m)=1$, compute the eigenvalue labeled by $(n_1,n_2,n_3) = (%d, %d, %d)$ from $E = \pi^2(n_1^2+n_2^2+n_3^2)/L^2$. Round to 4 decimal places.`, L, n1, n2, n3),
			fmtFloat4(ans),
			fmt.Sprintf(`The sum of squares is $%d + %d + %d = %d$. Thus $E = \pi^2 \cdot %d / %d = %s$. Enlarging the box lowers every Dirichlet eigenvalue by domain monotonicity.`, n1*n1, n2*n2, n3*n3, n1*n1+n2*n2+n3*n3, n1*n1+n2*n2+n3*n3, L*L, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "energy in units hbar^2/(2m)",
				signConvention: "positive Dirichlet eigenvalues with n_i >= 1",
				coordinates:    "cubic box [0,L]^3 with Dirichlet faces",
				modelValidity:  "free particle confined to a three-dimensional Dirichlet cube",
				limitingCase:   "eigenvalues decrease as the domain expands and increase with excitation quantum numbers",
			},
			pfacts("n1", n1, "n2", n2, "n3", n3, "L", L))
	}
}

func genQuadraticForms(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(1, 20)
		b := limit(-10, 10)
		c := limit(1, 20)
		u := limit(-8, 8)
		v := limit(-8, 8)
		ans := a*u*u + 2*b*u*v + c*v*v
		return mkProblem("quadform_semibounded", kp,
			fmt.Sprintf(`Evaluate the symmetric quadratic form $q(u,v) = %d u^2 + 2(%d)uv + %d v^2$ at $(u,v) = (%d, %d)$.`, a, b, c, u, v),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Substituting gives $q = %d \cdot %d^2 + 2(%d)(%d)(%d) + %d \cdot %d^2 = %d$. Semiboundedness follows when the symmetric coefficient matrix is positive semidefinite.`, a, u, b, u, v, c, v, ans),
			physMeta{
				unit: "dimensionless", dimension: "quadratic-form value",
				signConvention: "symmetric form q(u,v) = u^T A u with off-diagonal coefficient 2b",
				coordinates:    "finite-dimensional model of a Sobolev form domain",
				modelValidity:  "real symmetric coefficient matrix with a,c > 0",
				limitingCase:   "form vanishes at the origin and is bounded below when eigenvalues of A are bounded below",
			},
			pfacts("a", a, "b", b, "c", c, "u", u, "v", v))
	case 2:
		a10 := limit(1, 9)
		m := limit(-30, 30)
		b := limit(1, 40)
		ans := float64(10-a10)*float64(m)/10.0 - float64(b)
		return mkProblem("quadform_kmln_bound", kp,
			fmt.Sprintf(`A nonnegative reference form satisfies $q_0(\psi,\psi) \ge m\|\psi\|^2$ with $m = %d$. A KLMN perturbation obeys $|\beta(\psi,\psi)| \le a q_0(\psi,\psi) + b\|\psi\|^2$ with $a = %d/10$ and $b = %d$. Compute the resulting lower bound coefficient $(1-a)m - b$ for $q_0 + \beta$. Round to 2 decimal places.`, m, a10, b),
			fmtFloat2(ans),
			fmt.Sprintf(`Using $q_0 + \beta \ge (1-a)q_0 - b\|\psi\|^2$ and $q_0 \ge m\|\psi\|^2$ gives the lower bound $(1-%d/10)(%d) - %d = %s$.`, a10, m, b, fmtFloat2(ans)),
			physMeta{
				unit: "dimensionless", dimension: "energy lower bound coefficient",
				signConvention: "KLMN relative form bound with a < 1 preserves semiboundedness",
				coordinates:    "quadratic-form domain with Sobolev-type norm",
				modelValidity:  "closed semibounded reference form and relatively form-bounded perturbation",
				limitingCase:   "bound stays finite as a approaches 1 only if b is controlled; for a = 0 it reduces to m - b",
			},
			pfacts("a10", a10, "m", m, "b", b))
	default:
		c := limit(1, 10)
		alpha := limit(1, 30)
		ans := -float64(alpha*alpha) / (4.0 * float64(c))
		return mkProblem("quadform_delta_bound_state", kp,
			fmt.Sprintf(`For the one-dimensional Friedrichs form of $H = -%d\,d^2/dx^2 - %d\,\delta(x)$, compute its bound-state energy $E_0 = -\alpha^2/(4c)$ with $c = %d$ and $\alpha = %d$. Round to 2 decimal places.`, c, alpha, c, alpha),
			fmtFloat2(ans),
			fmt.Sprintf(`The matching condition gives $E_0 = -\alpha^2/(4c) = -%d^2/(4 \cdot %d) = %s$. The form is closable and semibounded below, so its Friedrichs extension is the self-adjoint delta Hamiltonian.`, alpha, c, fmtFloat2(ans)),
			physMeta{
				unit: "dimensionless", dimension: "energy",
				signConvention: "attractive delta coupling alpha > 0 gives negative bound-state energy",
				coordinates:    "real line with point interaction at the origin",
				modelValidity:  "closable kinetic-plus-delta quadratic form on H^1(R)",
				limitingCase:   "E_0 tends to minus infinity as alpha -> infinity and to zero as alpha -> 0",
			},
			pfacts("c", c, "alpha", alpha))
	}
}

func genMollerScattering(kp int) generator.Problem {
	switch kp {
	case 1:
		N := limit(5, 60)
		r := limit(0, N)
		ans := N - r
		return mkProblem("moller_isometry_codim", kp,
			fmt.Sprintf(`A Moller wave operator $\Omega_-$ is an isometry whose range has dimension $r = %d$ inside a target Hilbert space of dimension $N = %d$. Compute the dimension of the orthogonal complement of $\operatorname{Ran}\Omega_-$.`, r, N),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`The isometry identity $\Omega_-^*\Omega_- = I$ preserves inner products, and decomposing the target gives $\dim(\operatorname{Ran}\Omega_-)^\perp = N - r = %d - %d = %d$.`, N, r, ans),
			physMeta{
				unit: "dimensionless", dimension: "Hilbert-space dimension",
				signConvention: "isometric wave operator with Omega*Omega = I",
				coordinates:    "asymptotic scattering subspace inside the full Hilbert space",
				modelValidity:  "complete short-range scattering with pure absolutely continuous wave operators",
				limitingCase:   "codimension equals the bound-state subspace dimension and vanishes when scattering is complete",
			},
			pfacts("N", N, "r", r))
	case 2:
		C := limit(1, 20)
		R := limit(2, 6)
		alpha := limit(2, 5)
		ans := float64(C) * math.Pow(float64(R), float64(1-alpha))
		return mkProblem("moller_cook_integrand", kp,
			fmt.Sprintf(`For a short-range potential $V(r) = -%d r^{-%d}$ in three dimensions, the radial Cook integrand is $r|V(r)| = %d r^{1-%d}$. Evaluate this integrand at $R = %d$. Round to 4 decimal places.`, C, alpha, C, alpha, R),
			fmtFloat4(ans),
			fmt.Sprintf(`The Cook integral $\int r|V(r)|\,dr$ converges when $\alpha > 1$. At $R = %d$ the integrand equals $%d \cdot %d^{%d} = %s$.`, R, C, R, 1-alpha, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "Cook integrand",
				signConvention: "positive radial integrand r|V(r)| for an attractive short-range tail",
				coordinates:    "spherical radius r > 0 in three spatial dimensions",
				modelValidity:  "power-law potential with integrable Cook tail alpha > 1",
				limitingCase:   "Cook integral diverges at alpha = 1 and decays faster as alpha increases",
			},
			pfacts("C", C, "R", R, "alpha", alpha))
	default:
		k := limit(1, 10)
		l := limit(0, 5)
		deg := limit(10, 170)
		delta := float64(deg) * math.Pi / 180.0
		ans := (4.0 * math.Pi / float64(k*k)) * float64(2*l+1) * math.Sin(delta) * math.Sin(delta)
		return mkProblem("moller_partial_cross_section", kp,
			fmt.Sprintf(`A partial-wave scattering phase shift for angular momentum $l = %d$ is $\delta_l = %d^\circ$ at wavenumber $k = %d$. Compute the partial-wave cross section $\sigma_l = (4\pi/k^2)(2l+1)\sin^2\delta_l$. Round to 4 decimal places.`, l, deg, k),
			fmtFloat4(ans),
			fmt.Sprintf(`Converting $\delta_l = %d^\circ$ to radians and substituting gives $\sigma_l = (4\pi/%d)(2 \cdot %d + 1)\sin^2(%d^\circ) = %s$. Unitarity of the S-matrix requires $0 \le \sin^2\delta_l \le 1$.`, deg, k*k, l, deg, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "area in units hbar = 1",
				signConvention: "attractive positive phase shift with cross section proportional to sin^2(delta)",
				coordinates:    "partial-wave decomposition in spherical coordinates",
				modelValidity:  "elastic single-channel partial wave with real unitary S = exp(2i delta)",
				limitingCase:   "cross section vanishes at delta = 0 and is maximal at delta = 90 degrees",
			},
			pfacts("k", k, "l", l, "deg", deg))
	}
}

func genWienerFeynmanKac(kp int) generator.Problem {
	switch kp {
	case 1:
		d := pickInt([]int{1, 2})
		beta := limit(1, 40)
		ans := math.Pow(4.0*math.Pi*float64(beta), -0.5*float64(d))
		return mkProblem("kac_heat_kernel_diag", kp,
			fmt.Sprintf(`For standard Brownian diffusion in $d = %d$ dimensions generated by the Laplacian $\Delta$, the free heat kernel is $p_\beta(x,y) = (4\pi\beta)^{-d/2}\exp(-|x-y|^2/(4\beta))$. Compute the diagonal value $p_\beta(0,0)$ at $\beta = %d$. Round to 4 decimal places.`, d, beta),
			fmtFloat4(ans),
			fmt.Sprintf(`At coincidence $|x-y| = 0$ the exponential is 1, so $p_\beta(0,0) = (4\pi \cdot %d)^{-%d/2} = %s$.`, beta, d, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "inverse volume",
				signConvention: "positive heat kernel normalized to unit total mass",
				coordinates:    "Euclidean space R^d with diffusion time beta > 0",
				modelValidity:  "free Wiener process with generator Delta and beta > 0",
				limitingCase:   "kernel decays as beta^{-d/2} for large beta and diverges as beta -> 0+ at coincidence",
			},
			pfacts("d", d, "beta", beta))
	case 2:
		d := limit(1, 10)
		t := limit(1, 50)
		ans := d * t
		return mkProblem("kac_quadratic_variation", kp,
			fmt.Sprintf(`A standard Brownian motion $B_s$ in $\mathbb{R}^d$ starts at the origin with $d = %d$. Compute the expected squared displacement $\mathbb{E}[|B_t|^2]$ at time $t = %d$, using $\mathbb{E}[|B_t|^2] = d t$.`, d, t),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Each of the $d = %d$ independent coordinates contributes variance $t = %d$, so $\mathbb{E}[|B_t|^2] = dt = %d$.`, d, t, ans),
			physMeta{
				unit: "dimensionless", dimension: "squared length",
				signConvention: "Brownian motion starts at zero with unit diffusion coefficient",
				coordinates:    "d-dimensional Wiener space path B_s",
				modelValidity:  "finite-dimensional marginal of Wiener measure with E[B_t^i B_t^j] = t delta_ij",
				limitingCase:   "expected square displacement is linear in time and vanishes at t = 0",
			},
			pfacts("d", d, "t", t))
	default:
		c := limit(1, 30)
		beta := limit(1, 15)
		ans := c * beta
		return mkProblem("kac_constant_potential_rate", kp,
			fmt.Sprintf(`In the Feynman-Kac representation with constant potential $V = %d$, the expectation is $\mathbb{E}[e^{-\beta V}] = e^{-\beta V}$. Compute the decay rate $-\ln\mathbb{E}[e^{-\beta V}] = \beta V$ at $\beta = %d$.`, c, beta),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`With constant $V = %d$ and $\beta = %d$, $\mathbb{E}[e^{-\beta V}] = e^{-%d}$. Taking minus the natural logarithm gives $%d \cdot %d = %d$.`, c, beta, ans, beta, c, ans),
			physMeta{
				unit: "dimensionless", dimension: "exponential decay rate",
				signConvention: "positive potential V > 0 gives decaying Feynman-Kac weight",
				coordinates:    "Brownian path over time interval [0,beta]",
				modelValidity:  "bounded constant potential with unit diffusion coefficient",
				limitingCase:   "rate vanishes as beta -> 0 or V -> 0 and is linear in both",
			},
			pfacts("c", c, "beta", beta))
	}
}

func genPathIntegrals(kp int) generator.Problem {
	switch kp {
	case 1:
		t := limit(1, 10)
		C := limit(1, 20)
		n := limit(1, 20)
		ans := float64(t*t*C) / (2.0 * float64(n))
		return mkProblem("path_trotter_bound", kp,
			fmt.Sprintf(`For the first-order Trotter product over time $t = %d$ in $n = %d$ slices with commutator norm $\|[A,B]\| = %d$ and $\hbar = 1$, compute the splitting error bound $\frac{t^2\|[A,B]\|}{2n}$. Round to 4 decimal places.`, t, n, C),
			fmtFloat4(ans),
			fmt.Sprintf(`Substituting gives $\frac{%d^2 \cdot %d}{2 \cdot %d} = \frac{%d}{%d} = %s$. The error decreases as $1/n$ for fixed $t$.`, t, C, n, t*t*C, 2*n, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "operator error bound",
				signConvention: "first-order Lie-Trotter product with hbar = 1",
				coordinates:    "finite time interval [0,t] split into n equal slices",
				modelValidity:  "smooth self-adjoint split operators with bounded commutator norm",
				limitingCase:   "bound vanishes as t -> 0 or n -> infinity; Strang splitting improves to O(t^3/n^2)",
			},
			pfacts("t", t, "C", C, "n", n))
	case 2:
		m := limit(1, 20)
		dx := limit(1, 10)
		t := limit(1, 12)
		ans := float64(m*dx*dx) / (2.0 * float64(t))
		return mkProblem("path_free_action", kp,
			fmt.Sprintf(`For a free particle of mass $m = %d$ traveling between $x_i = 0$ and $x_f = %d$ over Euclidean time $t = %d$ (with $\hbar = 1$), compute the classical action $S_{\text{cl}} = m(x_f-x_i)^2/(2t)$. Round to 4 decimal places.`, m, dx, t),
			fmtFloat4(ans),
			fmt.Sprintf(`The free Euclidean propagator carries the phase $e^{-S_{\text{cl}}}$ with $S_{\text{cl}} = %d \cdot (%d)^2/(2 \cdot %d) = %s$.`, m, dx, t, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "action in units hbar = 1",
				signConvention: "Euclidean action positive for real displacement",
				coordinates:    "one-dimensional configuration path from 0 to x_f",
				modelValidity:  "free nonrelativistic particle with constant mass",
				limitingCase:   "action vanishes for zero displacement and diverges as t -> 0",
			},
			pfacts("m", m, "dx", dx, "t", t))
	default:
		m := limit(1, 20)
		dx := limit(1, 10)
		dt := limit(1, 12)
		ans := float64(m*dx*dx) / float64(dt)
		return mkProblem("path_midpoint_excess", kp,
			fmt.Sprintf(`A midpoint path perturbation of a free particle of mass $m = %d$ has deviation $\delta x = %d$ at the midpoint of a slice of duration $\Delta t = %d$ (with $\hbar = 1$). Compute the quadratic action excess $\delta S = m(\delta x)^2/\Delta t$. Round to 4 decimal places.`, m, dx, dt),
			fmtFloat4(ans),
			fmt.Sprintf(`Expanding the action around the classical straight path gives $\delta S = %d \cdot %d^2/%d = %s$. Stationary phase as $\hbar \to 0$ suppresses nonstationary paths by this quadratic factor.`, m, dx, dt, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "action in units hbar = 1",
				signConvention: "positive action excess for a midpoint deviation from the classical path",
				coordinates:    "piecewise-linear path with one midpoint excursion",
				modelValidity:  "quadratic free action and small midpoint perturbation",
				limitingCase:   "excess vanishes for the classical path dx = 0 and grows quadratically in deviation",
			},
			pfacts("m", m, "dx", dx, "dt", dt))
	}
}
