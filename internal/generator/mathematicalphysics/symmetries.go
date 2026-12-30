package mathematicalphysics

import (
	"fmt"
	"math"

	"github.com/chuma-beep/mathua/internal/generator"
)

func symmetriesConcepts() []mpGen {
	return []mpGen{
		{id: "mathphys.sym.wigner_theorem", label: "Wigner's theorem on symmetry transformations", gen: genWignerTheorem},
		{id: "mathphys.sym.projective_reps", label: "Projective representations and central extensions", gen: genProjectiveReps},
		{id: "mathphys.sym.su2_so3_spinors", label: "SU(2) double cover of SO(3) and spinor representations", gen: genSU2SO3},
		{id: "mathphys.sym.wigner_eckart", label: "Spherical tensor operators and the Wigner-Eckart theorem", gen: genWignerEckart},
		{id: "mathphys.sym.lorentz_group", label: "Lorentz group structure and SL(2,C) cover", gen: genLorentzGroup},
		{id: "mathphys.sym.poincare_algebra", label: "Poincare group, Casimir invariants and Lie algebra", gen: genPoincareAlgebra},
		{id: "mathphys.sym.wigner_classification", label: "Induced representations and Wigner's particle classification", gen: genWignerClassification},
		{id: "mathphys.sym.clifford_algebras", label: "Clifford algebras and gamma-matrix representations", gen: genCliffordAlgebras},
		{id: "mathphys.sym.dirac_equation", label: "Dirac equation, spinors and antiparticles", gen: genDiracEquation},
		{id: "mathphys.sym.cpt_discrete", label: "Parity, charge conjugation and time-reversal symmetries", gen: genCPTDiscrete},
	}
}

func genWignerTheorem(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(-9, 9)
		b := limit(-9, 9)
		c := limit(-9, 9)
		d := limit(-9, 9)
		if a == 0 && b == 0 {
			a = 1
		}
		if c == 0 && d == 0 {
			c = 1
		}
		ip := a*c + b*d
		n1 := a*a + b*b
		n2 := c*c + d*d
		ans := float64(ip*ip) / float64(n1*n2)
		return mkProblem("wigner_ray_probability", kp,
			fmt.Sprintf(`In $\mathbb{C}^2$ (equivalently real $\mathbb{R}^2$ here), rays are represented by $\phi = (%d,%d)$ and $\psi = (%d,%d)$. Compute the ray transition probability $P([\phi],[\psi]) = |\langle\phi,\psi\rangle|^2/(\|\phi\|^2\|\psi\|^2)$. Round to 4 decimal places.`, a, b, c, d),
			fmtFloat4(ans),
			fmt.Sprintf(`The inner product is $%d \cdot %d + %d \cdot %d = %d$. With squared norms $%d$ and $%d$, the probability is $%d^2/(%d \cdot %d) = %s$.`, a, c, b, d, ip, n1, n2, ip, n1, n2, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "transition probability",
				signConvention: "inner product linear in the second argument and conjugate-linear in the first",
				coordinates:    "projective ray space of a two-dimensional Hilbert space",
				modelValidity:  "nonzero state vectors representing rays in finite dimensions",
				limitingCase:   "probability equals 1 for collinear rays and 0 for orthogonal rays",
			},
			pfacts("a", a, "b", b, "c", c, "d", d))
	case 2:
		a := limit(-20, 20)
		b := limit(-20, 20)
		ans := -b
		return mkProblem("wigner_antiunitary_conjugation", kp,
			fmt.Sprintf(`A unitary ray lift sends two states to an inner product $z = %d + (%d)i$. An antiunitary lift $U = VK$ sends the same pair to $\langle U\phi,U\psi\rangle = \overline{\langle\phi,\psi\rangle}$. Compute the imaginary part of the transformed inner product.`, a, b),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Conjugation changes $%d + (%d)i$ into $%d - (%d)i$, so its imaginary part is $%d$. Transition probabilities are unchanged while the phase orientation reverses.`, a, b, a, b, ans),
			physMeta{
				unit: "dimensionless", dimension: "inner-product imaginary part",
				signConvention: "antiunitary maps conjugate inner products and e^{-i omega t} -> e^{+i omega t}",
				coordinates:    "complex Hilbert-space inner-product plane",
				modelValidity:  "Wigner symmetry realized by an antiunitary operator V K",
				limitingCase:   "real inner products are fixed by antiunitary conjugation because b = 0",
			},
			pfacts("a", a, "b", b))
	default:
		a := limit(10, 350)
		b := limit(10, 350)
		c := limit(10, 350)
		ans := modPos(a+b+c, 360)
		return mkProblem("wigner_bargmann_phase", kp,
			fmt.Sprintf(`Three ray-overlap factors in a Bargmann invariant carry phases $\alpha = %d^\circ$, $\beta = %d^\circ$ and $\gamma = %d^\circ$. Compute the reduced phase of the product in degrees in $[0,360)$.`, a, b, c),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`The Bargmann product phase is the sum modulo $360^\circ$: $%d + %d + %d = %d$, and reducing modulo $360$ gives $%d^\circ$. Gauge changes of individual rays cancel in this product.`, a, b, c, a+b+c, ans),
			physMeta{
				unit: "degrees", dimension: "Bargmann phase angle",
				signConvention: "phases add under multiplication of complex overlaps mod 360 degrees",
				coordinates:    "three-ray Bargmann invariant in projective Hilbert space",
				modelValidity:  "nonzero ray representatives with well-defined pairwise overlap phases",
				limitingCase:   "an antiunitary symmetry conjugates and hence reverses the Bargmann phase",
			},
			pfacts("a", a, "b", b, "c", c))
	}
}

func genProjectiveReps(kp int) generator.Problem {
	switch kp {
	case 1:
		N := limit(2, 25)
		a := limit(1, N)
		b := limit(1, N)
		ans := modPos(a*b, N)
		return mkProblem("projective_multiplier_exponent", kp,
			fmt.Sprintf(`A multiplier on the cyclic group $\mathbb{Z}_{%d}$ is $\omega(a,b) = \exp(2\pi i\,ab/%d)$. Compute the numerator residue $ab \bmod %d$ for $a = %d$ and $b = %d$.`, N, N, N, a, b),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`The product is $%d \cdot %d = %d$, whose remainder modulo $%d$ is $%d$. This residue specifies the phase of $\omega(a,b)$.`, a, b, a*b, N, ans),
			physMeta{
				unit: "dimensionless", dimension: "projective phase numerator",
				signConvention: "multiplier phases measured in units of 2pi/N",
				coordinates:    "finite cyclic group Z_N with bilinear cocycle",
				modelValidity:  "two-cocycle condition satisfied by the bilinear multiplier",
				limitingCase:   "residue vanishes for trivial products and the cocycle is periodic modulo N",
			},
			pfacts("N", N, "a", a, "b", b))
	case 2:
		n := limit(2, 40)
		k := limit(2, 20)
		ans := n * k
		return mkProblem("projective_extension_order", kp,
			fmt.Sprintf(`A finite group $G$ of order $n = %d$ has a central extension by a central subgroup of order $k = %d$ with specified two-cocycle. Compute the order of the central extension $G_\omega$.`, n, k),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`As a set the extension has one fiber of size $k$ over each of the $n$ elements of $G$, so $|G_\omega| = k n = %d \cdot %d = %d$.`, k, n, ans),
			physMeta{
				unit: "dimensionless", dimension: "group order",
				signConvention: "central extension multiplication includes cocycle factor omega(g,h)",
				coordinates:    "finite group central extension by a cyclic central subgroup",
				modelValidity:  "finite base group and finite central kernel",
				limitingCase:   "trivial kernel k = 1 recovers the original group order",
			},
			pfacts("n", n, "k", k))
	default:
		N := limit(3, 25)
		a := limit(0, N-1)
		b := limit(0, N-1)
		c := limit(0, N-1)
		d := limit(0, N-1)
		ans := modPos(a*d-b*c, N)
		return mkProblem("projective_weyl_commutator", kp,
			fmt.Sprintf(`On the finite phase space $\mathbb{Z}_{%d}^2$, two translation generators are $g = (%d,%d)$ and $h = (%d,%d)$. Using the Weyl symplectic cocycle with commutator phase $\exp(2\pi i(ad-bc)/%d)$, compute the numerator residue $(ad-bc) \bmod %d$.`, N, a, b, c, d, N, N),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`The symplectic pairing is $ad-bc = (%d)(%d) - (%d)(%d) = %d$, and reducing modulo $%d$ gives $%d$. A nonzero residue signals a nontrivial projective commutator.`, a, d, b, c, a*d-b*c, N, ans),
			physMeta{
				unit: "dimensionless", dimension: "central-charge numerator",
				signConvention: "Weyl commutator phase exp(2pi i (ad-bc)/N)",
				coordinates:    "discrete phase-space torus Z_N x Z_N",
				modelValidity:  "finite Heisenberg-type projective action with a central U(1) extension",
				limitingCase:   "residue vanishes when translation vectors are symplectically orthogonal",
			},
			pfacts("N", N, "a", a, "b", b, "c", c, "d", d))
	}
}

func genSU2SO3(kp int) generator.Problem {
	switch kp {
	case 1:
		theta := limit(0, 360)
		ans := 1.0 + 2.0*math.Cos(float64(theta)*math.Pi/180.0)
		return mkProblem("su2_so3_trace", kp,
			fmt.Sprintf(`An $SO(3)$ rotation about a fixed axis has angle $\theta = %d^\circ$. Compute the trace of its rotation matrix using $\operatorname{Tr} R(\theta) = 1 + 2\cos\theta$. Round to 4 decimal places.`, theta),
			fmtFloat4(ans),
			fmt.Sprintf(`Substituting $\theta = %d^\circ$ gives $\operatorname{Tr} R = 1 + 2\cos(%d^\circ) = %s$. In the $SU(2)$ cover the half-angle matrix has trace $2\cos(\theta/2)$.`, theta, theta, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "representation trace",
				signConvention: "right-handed rotation angle theta with SU(2) half-angle lift",
				coordinates:    "adjoint representation of SU(2) mapping onto SO(3)",
				modelValidity:  "rotation in three-dimensional Euclidean space with unit axis",
				limitingCase:   "trace equals 3 at theta = 0 and equals -1 at theta = 180 degrees",
			},
			pfacts("theta", theta))
	case 2:
		n1 := limit(0, 30)
		n2 := limit(0, 30)
		ans := (float64(n1*(n1+2)) + float64(n2*(n2+2))) / 4.0
		return mkProblem("su2_casimir_sum", kp,
			fmt.Sprintf(`Two irreducible $SU(2)$ representations have labels $2j_1 = %d$ and $2j_2 = %d$. Compute the sum of their Casimir eigenvalues $j_1(j_1+1) + j_2(j_2+1)$. Round to 2 decimal places.`, n1, n2),
			fmtFloat2(ans),
			fmt.Sprintf(`Since $j_1(j_1+1) = n_1(n_1+2)/4$, the sum is $(%d \cdot %d + %d \cdot %d)/4 = %s$.`, n1, n1+2, n2, n2+2, fmtFloat2(ans)),
			physMeta{
				unit: "dimensionless", dimension: "Casimir eigenvalue in units hbar^2",
				signConvention: "positive Casimir j(j+1) for irreducible SU(2) spin-j representation",
				coordinates:    "doubled spin labels n = 2j on the SU(2) weight lattice",
				modelValidity:  "finite-dimensional irreducible representations of su(2)",
				limitingCase:   "Casimir vanishes for the trivial spin-0 representation",
			},
			pfacts("n1", n1, "n2", n2))
	default:
		n := limit(1, 90)
		N := limit(1, 20)
		sign := 1
		if (n*N)%2 == 1 {
			sign = -1
		}
		return mkProblem("su2_rotation_phase", kp,
			fmt.Sprintf(`A state consists of $N = %d$ copies of a spin-$j$ multiplet with doubled label $2j = %d$. Under a full $2\pi$ rotation each spin factor picks up $(-1)^{2j}$. Compute the total phase $(-1)^{2jN}$ as $+1$ or $-1$.`, N, n),
			fmt.Sprintf("%d", sign),
			fmt.Sprintf(`The exponent is $2jN = %d \cdot %d = %d$. Since this exponent is %s, the total phase is $%d$.`, n, N, n*N, map[bool]string{true: "odd", false: "even"}[n*N%2 == 1], sign),
			physMeta{
				unit: "dimensionless", dimension: "phase sign",
				signConvention: "2pi rotation eigenvalue (-1)^{2j} for spin j",
				coordinates:    "tensor product of N SU(2) spin-j representations",
				modelValidity:  "half-integer spin states transforming under the SU(2) double cover",
				limitingCase:   "integer-spin representations return with +1 after 2pi rotation",
			},
			pfacts("n", n, "N", N))
	}
}

func genWignerEckart(kp int) generator.Problem {
	switch kp {
	case 1:
		k := limit(0, 15)
		l := limit(0, 15)
		ans := 2*k + 1 + 2*l + 1
		return mkProblem("wigner_eckart_component_count", kp,
			fmt.Sprintf(`A spherical tensor operator of rank $k = %d$ has $2k+1$ components, and another has rank $l = %d$. Compute the total number of spherical components in the direct sum of the two tensor spaces.`, k, l),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`The component counts are $2(%d)+1 = %d$ and $2(%d)+1 = %d$. Their sum is $%d$.`, k, 2*k+1, l, 2*l+1, ans),
			physMeta{
				unit: "dimensionless", dimension: "component count",
				signConvention: "rank-k spherical tensor has magnetic components q = -k,...,k",
				coordinates:    "irreducible spherical tensor space under SO(3)",
				modelValidity:  "integer-rank spherical tensors in three spatial dimensions",
				limitingCase:   "rank zero has one component and rank one has three vector components",
			},
			pfacts("k", k, "l", l))
	case 2:
		s := limit(0, 20)
		m := limit(-s, s)
		j := float64(s)
		ans := math.Sqrt(j * (j + 1.0))
		return mkProblem("wigner_eckart_reduced_J", kp,
			fmt.Sprintf(`For an angular-momentum multiplet with spin $j = %d$ and fixed magnetic quantum number $m = %d$, compute the reduced matrix element $\langle j\|J\|j\rangle = \sqrt{j(j+1)}$. Round to 4 decimal places.`, s, m),
			fmtFloat4(ans),
			fmt.Sprintf(`The Wigner-Eckart projection theorem gives $\langle j\|J\|j\rangle = \sqrt{j(j+1)} = \sqrt{%d \cdot %d} = %s$, independent of $m = %d$.`, s, s+1, fmtFloat4(ans), m),
			physMeta{
				unit: "dimensionless", dimension: "angular momentum in units hbar",
				signConvention: "reduced matrix element with Wigner-Eckart phase convention",
				coordinates:    "spin-j multiplet magnetic basis |j,m>",
				modelValidity:  "angular momentum operator acting within one irreducible spin-j representation",
				limitingCase:   "reduced matrix element vanishes for j = 0 and grows as sqrt(j(j+1)) for large j",
			},
			pfacts("s", s, "m", m))
	default:
		n := limit(0, 30)
		m := limit(0, 30)
		small := n
		if m < small {
			small = m
		}
		ans := small + 1
		return mkProblem("wigner_eckart_triangle_count", kp,
			fmt.Sprintf(`A spin-$j$ state with $2j = %d$ is acted on by a spherical tensor operator of rank $k$ with $2k = %d$. Count the number of allowed target spins $j'$ satisfying the triangle inequality $|j-k| \le j' \le j+k$ in integer steps.`, n, m),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Doubling the bounds gives $|%d-%d| \le 2j' \le %d+%d$ with step 2. The count is $2\min(j,k)+1 = \min(%d,%d)+1 = %d$.`, n, m, n, m, n, m, ans),
			physMeta{
				unit: "dimensionless", dimension: "number of allowed final spins",
				signConvention: "triangle inequality with doubled half-integer labels",
				coordinates:    "Clebsch-Gordan coupling of SU(2) irreps",
				modelValidity:  "finite-dimensional SU(2) representations with angular-momentum selection rules",
				limitingCase:   "rank-zero tensor allows only the original spin and rank one allows three target spins",
			},
			pfacts("n", n, "m", m))
	}
}

func genLorentzGroup(kp int) generator.Problem {
	switch kp {
	case 1:
		r1 := limit(1, 20)
		r2 := limit(1, 20)
		eta := float64(r1+r2) / 10.0
		ans := math.Cosh(eta)
		return mkProblem("lorentz_boost_gamma", kp,
			fmt.Sprintf(`Two collinear Lorentz boosts have rapidities $\eta_1 = %d/10$ and $\eta_2 = %d/10$. Their product is a boost with rapidity $\eta_1+\eta_2$. Compute the resulting Lorentz factor $\gamma = \Lambda^0{}_0 = \cosh(\eta_1+\eta_2)$. Round to 4 decimal places.`, r1, r2),
			fmtFloat4(ans),
			fmt.Sprintf(`The combined rapidity is $(%d+%d)/10 = %s$. Thus $\gamma = \cosh(%s) = %s$, which preserves $\Lambda^T\eta\Lambda = \eta$.`, r1, r2, fmtFloat2(eta), fmtFloat2(eta), fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "rapidity Lorentz factor",
				signConvention: "metric signature (-,+,+,+) with additive collinear rapidities",
				coordinates:    "one boost direction in Minkowski spacetime",
				modelValidity:  "proper orthochronous Lorentz boosts with |v| < c",
				limitingCase:   "gamma equals 1 for zero rapidity and grows as cosh eta for large rapidity",
			},
			pfacts("r1", r1, "r2", r2))
	case 2:
		r := limit(1, 30)
		x0 := limit(-20, 20)
		x3 := limit(-20, 20)
		eta := float64(r) / 10.0
		ans := math.Cosh(eta)*float64(x0) + math.Sinh(eta)*float64(x3)
		return mkProblem("lorentz_sl2c_boost_time", kp,
			fmt.Sprintf(`The $SL(2,\mathbb{C})$ boost $A = \operatorname{diag}(e^{\eta/2},e^{-\eta/2})$ with $\eta = %d/10$ acts by $X \mapsto A X A^\dagger$ on $X = x^0 I + x^3\sigma_3$. For $x^0 = %d$ and $x^3 = %d$, compute the transformed time component $x'^0 = x^0\cosh\eta + x^3\sinh\eta$. Round to 4 decimal places.`, r, x0, x3),
			fmtFloat4(ans),
			fmt.Sprintf(`With $\eta = %s$ and $\cosh\eta$, $\sinh\eta$ from the boost, $x'^0 = (%d)\cosh(%s) + (%d)\sinh(%s) = %s$. The determinant $\det X = (x^0)^2-(x^3)^2$ is preserved.`, fmtFloat2(eta), x0, fmtFloat2(eta), x3, fmtFloat2(eta), fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "time coordinate",
				signConvention: "Hermitian matrix convention X = x0 I + x sigma and signature (+,-,-,-)",
				coordinates:    "one spatial boost direction in SL(2,C) spinor coordinates",
				modelValidity:  "proper orthochronous boost represented in the universal cover SL(2,C)",
				limitingCase:   "eta -> 0 returns x0 and null vectors remain null",
			},
			pfacts("r", r, "x0", x0, "x3", x3))
	default:
		a := limit(0, 30)
		b := limit(0, 30)
		ans := (a + 1) * (b + 1)
		return mkProblem("lorentz_irrep_dimension", kp,
			fmt.Sprintf(`A finite-dimensional irreducible representation of $SL(2,\mathbb{C})$ is labeled by $(j_L,j_R)$ with integer doubled labels $2j_L = %d$ and $2j_R = %d$. Compute its dimension $(2j_L+1)(2j_R+1)$.`, a, b),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`The dimension is $(%d+1)(%d+1) = %d$. Finite-dimensional Lorentz spinors are nonunitary except for the trivial representation because $SO^+(1,3)$ is noncompact.`, a, b, ans),
			physMeta{
				unit: "dimensionless", dimension: "representation dimension",
				signConvention: "doubled left and right spin labels are nonnegative integers",
				coordinates:    "finite-dimensional complex representation of sl(2,C)",
				modelValidity:  "finite-dimensional irreducible representations of the Lorentz Lie algebra",
				limitingCase:   "the scalar (0,0) representation has dimension 1 and Dirac spinor (1/2,0)+(0,1/2) has dimension 4",
			},
			pfacts("a", a, "b", b))
	}
}

func genPoincareAlgebra(kp int) generator.Problem {
	switch kp {
	case 1:
		x1 := limit(-20, 20)
		y1 := limit(-20, 20)
		x2 := limit(-20, 20)
		y2 := limit(-20, 20)
		tx := x1 - y2
		ty := y1 + x2
		ans := tx*tx + ty*ty
		return mkProblem("poincare_semidirect_translation", kp,
			fmt.Sprintf(`Two Euclidean Poincare elements are $(a_1,R_1)$ with translation $(%d,%d)$ and zero rotation and $(a_2,R_2)$ with translation $(%d,%d)$ and $R_2(90^\circ)$ rotating $(x,y)\mapsto(-y,x)$. Using $(a_1,R_1)(a_2,R_2) = (a_1 + R_1 a_2, R_1 R_2)$, compute the squared norm of the combined translation.`, x1, y1, x2, y2),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`The rotated second translation is $R_2 a_2 = (%d,%d)$. Adding gives $(%d + %d, %d + %d) = (%d,%d)$, whose squared norm is $%d^2 + %d^2 = %d$.`, -y2, x2, x1, -y2, y1, x2, tx, ty, tx, ty, ans),
			physMeta{
				unit: "dimensionless", dimension: "squared translation norm",
				signConvention: "semidirect product composition with action R_2 of rotation by +90 degrees",
				coordinates:    "Euclidean plane with translation and rotation subgroup",
				modelValidity:  "Poincare group semidirect product structure T^d semidirect SO(d)",
				limitingCase:   "without rotation the translation adds linearly and rotations preserve norm",
			},
			pfacts("x1", x1, "y1", y1, "x2", x2, "y2", y2))
	case 2:
		m := limit(1, 20)
		s := limit(0, 10)
		ans := -m * m * s * (s + 1)
		return mkProblem("poincare_pauli_lubanski_casimir", kp,
			fmt.Sprintf(`In the rest frame of a massive particle of mass $m = %d$ and spin $s = %d$, the Pauli-Lubanski pseudovector satisfies $W^2 = -m^2 s(s+1)$ in metric signature $(-,+,+,+)$. Compute the second Casimir $C_2 = W^2$.`, m, s),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Substituting gives $W^2 = -(%d)^2 \cdot %d \cdot %d = %d$. The first Casimir is $C_1 = P^2 = m^2 = %d$.`, m, s, s+1, ans, m*m),
			physMeta{
				unit: "dimensionless", dimension: "second Poincare Casimir",
				signConvention: "metric (-,+,+,+) with W^2 = -m^2 s(s+1) in the rest frame",
				coordinates:    "rest-frame Pauli-Lubanski pseudovector W^mu",
				modelValidity:  "massive finite-spin irreducible representation of the Poincare group",
				limitingCase:   "C2 vanishes for a spinless particle and scales quadratically with mass",
			},
			pfacts("m", m, "s", s))
	default:
		m := limit(1, 15)
		s := limit(0, 10)
		m2 := m * m
		c2 := -m * m * s * (s + 1)
		ans := 2*s + 1
		return mkProblem("poincare_spin_multiplicity", kp,
			fmt.Sprintf(`A massive representation has Casimirs $C_1 = P^2 = %d$ and $C_2 = W^2 = %d$ in units where $C_2 = -m^2 s(s+1)$. Compute its spin multiplicity $2s+1 = \sqrt{1 - 4C_2/C_1}$.`, m2, c2),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`The ratio $-C_2/C_1 = %d/%d = %d$ equals $s(s+1)$ with $s = %d$. Therefore $2s+1 = %d$.`, -c2, m2, s*(s+1), s, ans),
			physMeta{
				unit: "dimensionless", dimension: "spin state multiplicity",
				signConvention: "Casimir convention C2 = -m^2 s(s+1) and positive multiplicity",
				coordinates:    "irreducible massive Poincare representation labeled by (m,s)",
				modelValidity:  "massive finite-spin unitary representation of the Poincare group",
				limitingCase:   "spin zero gives multiplicity 1 and integer or half-integer spins give odd or even multiplicities",
			},
			pfacts("m2", m2, "c2", c2))
	}
}

func genWignerClassification(kp int) generator.Problem {
	switch kp {
	case 1:
		E := limit(1, 30)
		px := limit(-15, 15)
		py := limit(-15, 15)
		pz := limit(-15, 15)
		ans := E*E - px*px - py*py - pz*pz
		return mkProblem("wigner_momentum_invariant", kp,
			fmt.Sprintf(`A four-momentum is $p^\mu = (%d, %d, %d, %d)$ in signature $(+,-,-,-)$. Compute the Lorentz invariant $p_\mu p^\mu = E^2 - p_x^2 - p_y^2 - p_z^2$ to classify its orbit.`, E, px, py, pz),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Evaluating gives $%d^2 - (%d)^2 - (%d)^2 - (%d)^2 = %d$. Positive values lie on the massive orbit, zero on the massless cone and negative values on tachyonic or spacelike orbits.`, E, px, py, pz, ans),
			physMeta{
				unit: "dimensionless", dimension: "squared mass or four-momentum norm",
				signConvention: "signature (+,-,-,-) with p^2 = E^2 - |p|^2",
				coordinates:    "four-momentum space with Lorentz orbits",
				modelValidity:  "real four-momentum and Lorentz-invariant mass-shell classification",
				limitingCase:   "zero invariant corresponds to the null massless cone",
			},
			pfacts("E", E, "px", px, "py", py, "pz", pz))
	case 2:
		n := limit(0, 80)
		h := limit(0, 20)
		extra := 2
		if h == 0 {
			extra = 1
		}
		ans := n + 1 + extra
		return mkProblem("wigner_polarization_count", kp,
			fmt.Sprintf(`A massive particle of spin $s$ with doubled label $2s = %d$ has $2s+1$ polarization states. A massless particle has helicity $h = %d$; a nonzero helicity has two states while zero helicity has one. Compute the total number of physical polarization states in the direct sum.`, n, h),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`The massive block contributes $2s+1 = %d+1 = %d$ states. The massless block contributes $%d$ states, giving a total of $%d$.`, n, n+1, extra, ans),
			physMeta{
				unit: "dimensionless", dimension: "polarization state count",
				signConvention: "polarization states counted as independent physical helicity or spin states",
				coordinates:    "Wigner little-group representations of massive SU(2) and massless ISO(2) tilde",
				modelValidity:  "finite-spin massive multiplet and finite-helicity massless multiplet",
				limitingCase:   "spin-zero massive particle contributes one state and massless helicity zero contributes one",
			},
			pfacts("n", n, "h", h))
	default:
		m := limit(-90, 90)
		ans := fmtHalf(m)
		return mkProblem("wigner_helicity_value", kp,
			fmt.Sprintf(`A massless little-group representation is labeled by the integer character $m = 2\lambda$ with $m = %d$. Compute the helicity $\lambda$ in units of $\hbar$, rounded to one decimal place.`, m),
			ans,
			fmt.Sprintf(`Dividing by two gives $\lambda = %d/2 = %s$. Half-integer $m$ produces half-integer helicity, which is consistent with the double cover of the massless little group.`, m, ans),
			physMeta{
				unit: "hbar", dimension: "helicity (angular momentum projection)",
				signConvention: "signed helicity along the momentum direction with doubled integer label m = 2lambda",
				coordinates:    "massless momentum orbit and its U(1) little-group character",
				modelValidity:  "finite-helicity massless induced representation of the Poincare group",
				limitingCase:   "parity pairs opposite helicities and zero helicity gives a single helicity state",
			},
			pfacts("m", m))
	}
}

func genCliffordAlgebras(kp int) generator.Problem {
	switch kp {
	case 1:
		p := limit(0, 8)
		q := limit(0, 8)
		d := p + q
		k := limit(0, d)
		ans := chooseInt(d, k)
		return mkProblem("clifford_grade_dimension", kp,
			fmt.Sprintf(`For the Clifford algebra $Cl(%d,%d)$ of total dimension $d = %d$, compute the dimension of its grade-%d subspace $\Lambda^%d$, which equals $\binom{%d}{%d}$.`, p, q, d, k, k, d, k),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`The grade-%d subspace is spanned by ordered products of %d distinct generators. Its dimension is $\binom{%d}{%d} = %d$.`, k, k, d, k, ans),
			physMeta{
				unit: "dimensionless", dimension: "vector-space dimension",
				signConvention: "Cl(p,q) with p positive-square and q negative-square generators",
				coordinates:    "graded exterior-power basis of Clifford algebra",
				modelValidity:  "finite-dimensional real Clifford algebra generated by an orthonormal frame",
				limitingCase:   "grade 0 and grade d both have dimension 1 and the sum over grades is 2^d",
			},
			pfacts("p", p, "q", q, "k", k))
	case 2:
		d := limit(1, 20)
		N := limit(1, 10)
		half := d / 2
		ans := N * ipowInt(2, half)
		return mkProblem("clifford_spinor_dimension", kp,
			fmt.Sprintf(`In $d = %d$ spacetime dimensions, an irreducible Dirac spinor has dimension $2^{\lfloor d/2\rfloor}$. For $N = %d$ Dirac fermion flavors, compute the total number of spinor components.`, d, N),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`The single-spinor dimension is $2^{\lfloor %d/2\rfloor} = 2^{%d} = %d$. With $N = %d$ flavors the total is $%d \cdot %d = %d$.`, d, half, ipowInt(2, half), N, N, ipowInt(2, half), ans),
			physMeta{
				unit: "dimensionless", dimension: "spinor component count",
				signConvention: "Dirac spinor dimension 2^{floor(d/2)} in d spacetime dimensions",
				coordinates:    "Clifford module spinor space tensored with flavor space",
				modelValidity:  "finite-dimensional Clifford representation for integer spacetime dimension d >= 1",
				limitingCase:   "d = 1 has one-component spinor and d = 4 has four-component Dirac spinor",
			},
			pfacts("d", d, "N", N))
	default:
		a0 := limit(1, 8)
		b0 := limit(-8, 8)
		b1 := limit(-8, 8)
		c1 := limit(1, 8)
		d0 := limit(-8, 8)
		d1 := limit(-8, 8)
		ab := a0 * b0
		ad := a0 * d0
		bc := b1 * c1
		cd := c1 * d1
		ans := 4 * (ab*cd + ad*bc)
		return mkProblem("clifford_gamma_trace", kp,
			fmt.Sprintf(`In four-dimensional Euclidean Clifford algebra with Hermitian gamma matrices, take $a = (%d,0,0,0)$, $b = (%d,%d,0,0)$, $c = (0,%d,0,0)$ and $d = (%d,%d,0,0)$. Compute $\operatorname{Tr}(\slashed{a}\slashed{b}\slashed{c}\slashed{d}) = 4(a\cdot b\,c\cdot d - a\cdot c\,b\cdot d + a\cdot d\,b\cdot c)$.`, a0, b0, b1, c1, d0, d1),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`The relevant dot products are $a\cdot b = %d$, $a\cdot c = 0$, $a\cdot d = %d$, $b\cdot c = %d$, $c\cdot d = %d$ and $b\cdot d = %d$. Substitution gives $4(%d \cdot %d + %d \cdot %d) = %d$.`, ab, ad, bc, cd, b0*d0+b1*d1, ab, cd, ad, bc, ans),
			physMeta{
				unit: "dimensionless", dimension: "gamma-trace coefficient",
				signConvention: "Euclidean Clifford relation {gamma_i,gamma_j} = 2 delta_ij and Tr(I) = 4",
				coordinates:    "four-dimensional Euclidean spinor representation",
				modelValidity:  "four-component gamma matrices with Euclidean positive metric",
				limitingCase:   "traces of an odd number of gamma matrices vanish and the formula reduces to 4(a.b)(c.d) for orthogonal pairs",
			},
			pfacts("a0", a0, "b0", b0, "b1", b1, "c1", c1, "d0", d0, "d1", d1))
	}
}

func genDiracEquation(kp int) generator.Problem {
	switch kp {
	case 1:
		m := limit(1, 20)
		px := limit(-10, 10)
		py := limit(-10, 10)
		pz := limit(-10, 10)
		p2 := px*px + py*py + pz*pz
		ans := math.Sqrt(float64(m*m + p2))
		return mkProblem("dirac_positive_energy", kp,
			fmt.Sprintf(`A free Dirac particle has mass $m = %d$ and momentum components $(p_x,p_y,p_z) = (%d,%d,%d)$ in units $\hbar = c = 1$. Compute the positive energy eigenvalue $E = +\sqrt{m^2 + |p|^2}$. Round to 4 decimal places.`, m, px, py, pz),
			fmtFloat4(ans),
			fmt.Sprintf(`The squared momentum is $%d^2 + (%d)^2 + (%d)^2 = %d$, so $E = \sqrt{%d + %d} = %s$. The negative-energy branch is $-E$ with equal multiplicity.`, px, py, pz, p2, m*m, p2, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "energy in units hbar = c = 1",
				signConvention: "positive energy branch of H_D = alpha.p + beta m",
				coordinates:    "free-particle momentum eigenstate in three spatial dimensions",
				modelValidity:  "free Dirac Hamiltonian with positive mass and real momentum",
				limitingCase:   "E reduces to mass m at zero momentum and to |p| at high momentum",
			},
			pfacts("m", m, "px", px, "py", py, "pz", pz))
	case 2:
		E := limit(1, 30)
		px := limit(-10, 10)
		py := limit(-10, 10)
		pz := limit(-10, 10)
		m := limit(1, 20)
		ans := E*E - px*px - py*py - pz*pz - m*m
		return mkProblem("dirac_onshell_residual", kp,
			fmt.Sprintf(`A candidate plane-wave four-momentum is $(E,p_x,p_y,p_z) = (%d,%d,%d,%d)$ with Dirac mass $m = %d$ in units $\hbar = c = 1$. Compute the on-shell residual $R = E^2 - p_x^2 - p_y^2 - p_z^2 - m^2$.`, E, px, py, pz, m),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Evaluating gives $%d^2 - (%d)^2 - (%d)^2 - (%d)^2 - %d^2 = %d$. The plane wave satisfies the on-shell Dirac equation precisely when $R = 0$.`, E, px, py, pz, m, ans),
			physMeta{
				unit: "dimensionless", dimension: "squared mass residual",
				signConvention: "on-shell condition E^2 = |p|^2 + m^2 with signature (+,-,-,-)",
				coordinates:    "four-momentum space for a Dirac plane wave",
				modelValidity:  "free Dirac dispersion relation with finite mass",
				limitingCase:   "residual vanishes on the mass shell and is positive or negative off shell",
			},
			pfacts("E", E, "px", px, "py", py, "pz", pz, "m", m))
	default:
		E1 := limit(1, 30)
		E2 := limit(1, 30)
		p1 := limit(-15, 15)
		q1 := limit(-15, 15)
		m := limit(1, 20)
		ans := 4 * (E1*E2 - p1*q1 + m*m)
		return mkProblem("dirac_spin_sum_trace", kp,
			fmt.Sprintf(`In 1+1 dimensions with signature $(+,-)$, two on-shell spinors carry momenta $p = (%d,%d)$ and $q = (%d,%d)$ and mass $m = %d$ in units $\hbar = c = 1$. Compute the spin-summed trace $\operatorname{Tr}((\slashed p + m)(\slashed q + m)) = 4(p\cdot q + m^2)$.`, E1, p1, E2, q1, m),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`The dot product is $p\cdot q = %d \cdot %d - (%d) \cdot %d = %d$. Hence the trace is $4(%d + %d^2) = %d$.`, E1, E2, p1, q1, E1*E2-p1*q1, E1*E2-p1*q1, m, ans),
			physMeta{
				unit: "dimensionless", dimension: "spin-summed trace",
				signConvention: "1+1 Minkowski signature (+,-) and standard gamma trace identities",
				coordinates:    "two-dimensional Dirac spinor momentum space",
				modelValidity:  "free spin-1/2 plane waves with mass m and on-shell momenta",
				limitingCase:   "trace reduces to 4m^2 for zero spatial momenta and vanishes for massless orthogonal momenta",
			},
			pfacts("E1", E1, "p1", p1, "E2", E2, "q1", q1, "m", m))
	}
}

func genCPTDiscrete(kp int) generator.Problem {
	switch kp {
	case 1:
		L := limit(0, 20)
		N := limit(1, 20)
		sign := 1
		if (N*(L+1))%2 == 1 {
			sign = -1
		}
		return mkProblem("cpt_total_parity", kp,
			fmt.Sprintf(`Each of $N = %d$ fermion-antifermion bound states has orbital angular momentum $L = %d$ and intrinsic parity $P = (-1)^{L+1}$. Compute the total parity sign $(-1)^{N(L+1)}$ as $+1$ or $-1$.`, N, L),
			fmt.Sprintf("%d", sign),
			fmt.Sprintf(`The total exponent is $N(L+1) = %d \cdot %d = %d$, which is %s. Therefore the total parity is $%d$.`, N, L+1, N*(L+1), map[bool]string{true: "odd", false: "even"}[N*(L+1)%2 == 1], sign),
			physMeta{
				unit: "dimensionless", dimension: "parity sign",
				signConvention: "intrinsic fermion-antifermion parity (-1)^{L+1}",
				coordinates:    "multi-particle internal and orbital quantum numbers",
				modelValidity:  "parity-conserving bound states with definite orbital angular momentum",
				limitingCase:   "even N with even L+1 gives positive parity and odd products give negative parity",
			},
			pfacts("L", L, "N", N))
	case 2:
		Nf := limit(0, 20)
		Nb := limit(0, 20)
		sign := 1
		if Nf%2 == 1 {
			sign = -1
		}
		return mkProblem("cpt_time_reversal_square", kp,
			fmt.Sprintf(`A multi-particle system contains $N_f = %d$ fermionic half-integer-spin constituents and $N_b = %d$ bosonic constituents. Compute the eigenvalue of the squared time-reversal operator $T^2 = (-1)^{N_f}$ as $+1$ or $-1$.`, Nf, Nb),
			fmt.Sprintf("%d", sign),
			fmt.Sprintf(`Each fermion contributes a factor $-1$ to $T^2$ and each boson contributes $+1$. With $N_f = %d$ and $N_b = %d$, the sign is $(-1)^{%d} = %d$.`, Nf, Nb, Nf, sign),
			physMeta{
				unit: "dimensionless", dimension: "antiunitary square sign",
				signConvention: "T is antiunitary with T^2 = (-1)^{2s} per constituent",
				coordinates:    "Fock-space particle content labeled by spin statistics",
				modelValidity:  "time-reversal-invariant multi-particle Hilbert space with definite fermion number",
				limitingCase:   "purely bosonic systems have T^2 = +1 and an odd number of fermions gives T^2 = -1",
			},
			pfacts("Nf", Nf, "Nb", Nb))
	default:
		Nf := limit(0, 20)
		Nb := limit(0, 20)
		deg := 1
		if Nf%2 == 1 {
			deg = 2
		}
		return mkProblem("cpt_kramers_degeneracy", kp,
			fmt.Sprintf(`A time-reversal-invariant system contains $N_f = %d$ fermionic half-integer-spin constituents and $N_b = %d$ bosonic constituents. Using Kramers' theorem, compute the minimum energy degeneracy required by time-reversal symmetry.`, Nf, Nb),
			fmt.Sprintf("%d", deg),
			fmt.Sprintf(`Kramers degeneracy applies when the total T^2 eigenvalue is $-1$, which occurs for odd $N_f$. Here $N_f = %d$ and $N_b = %d$, so the minimum degeneracy is $%d$.`, Nf, Nb, deg),
			physMeta{
				unit: "dimensionless", dimension: "minimum degeneracy",
				signConvention: "Kramers pairs enforced when T^2 = -1 and T commutes with H",
				coordinates:    "time-reversal-invariant energy eigenspace",
				modelValidity:  "nonrelativistic or Lorentz-invariant system with antiunitary time-reversal symmetry",
				limitingCase:   "an external magnetic field can split Kramers pairs while electrostatic perturbations preserve them",
			},
			pfacts("Nf", Nf, "Nb", Nb))
	}
}
