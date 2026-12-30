package mathematicalphysics

import (
	"fmt"
	"math"

	"github.com/chuma-beep/mathua/internal/generator"
)

func symplecticConcepts() []mpGen {
	return []mpGen{
		{id: "mathphys.symp.symplectic_manifolds", label: "Symplectic manifolds and nondegenerate two-forms", gen: genSymplecticManifolds},
		{id: "mathphys.symp.darboux_theorem", label: "Darboux's theorem and local canonical coordinates", gen: genDarboux},
		{id: "mathphys.symp.hamiltonian_vf", label: "Hamiltonian vector fields and Liouville volume", gen: genHamiltonianVF},
		{id: "mathphys.symp.poisson_brackets", label: "Poisson brackets and Poisson manifolds", gen: genPoissonBrackets},
		{id: "mathphys.symp.canonical_transforms", label: "Symplectomorphisms and generating functions", gen: genCanonicalTransforms},
		{id: "mathphys.symp.lagrangian_submanifolds", label: "Lagrangian submanifolds and Hamilton-Jacobi geometry", gen: genLagrangianSubmanifolds},
		{id: "mathphys.symp.liouville_integrability", label: "Liouville-Arnold integrability and invariant tori", gen: genLiouvilleIntegrability},
		{id: "mathphys.symp.action_angle", label: "Action-angle coordinates and adiabatic invariants", gen: genActionAngle},
		{id: "mathphys.symp.momentum_maps", label: "Hamiltonian group actions and equivariant momentum maps", gen: genMomentumMaps},
		{id: "mathphys.symp.marsden_weinstein", label: "Marsden-Weinstein symplectic reduction", gen: genMarsdenWeinstein},
	}
}

func genSymplecticManifolds(kp int) generator.Problem {
	switch kp {
	case 1:
		uq := limit(-9, 9)
		up := limit(-9, 9)
		vq := limit(-9, 9)
		vp := limit(-9, 9)
		ans := uq*vp - up*vq
		return mkProblem("symp_man_pairing", kp,
			fmt.Sprintf(`In the symplectic plane with canonical form $\omega = dq \wedge dp$, evaluate $\omega(u,v)$ for the tangent vectors $u = %d\,\partial_q + %d\,\partial_p$ and $v = %d\,\partial_q + %d\,\partial_p$.`, uq, up, vq, vp),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`The canonical pairing is $\omega(u,v) = u_q v_p - u_p v_q = (%d)(%d) - (%d)(%d) = %d$.`, uq, vp, up, vq, ans),
			physMeta{
				unit: "dimensionless", dimension: "symplectic area",
				signConvention: "omega = dq wedge dp gives omega(d_q,d_p) = +1",
				coordinates:    "Darboux coordinates (q,p) on R^2",
				modelValidity:  "constant-coefficient tangent vectors at one point of a symplectic plane",
				limitingCase:   "omega(u,u) = 0 by skew-symmetry and omega is nondegenerate",
			},
			pfacts("uq", uq, "up", up, "vq", vq, "vp", vp))
	case 2:
		a := limit(-8, 8)
		b := limit(-8, 8)
		c := limit(-8, 8)
		ans := a + b + c
		return mkProblem("symp_man_closedness", kp,
			fmt.Sprintf(`On $\mathbb{R}^3$, consider $\omega = %d x\,dy \wedge dz + %d y\,dz \wedge dx + %d z\,dx \wedge dy$. Compute the coefficient of $dx \wedge dy \wedge dz$ in $d\omega$.`, a, b, c),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Exterior differentiation gives $d\omega = (%d + %d + %d)\,dx \wedge dy \wedge dz = %d\,dx \wedge dy \wedge dz$. The form is closed exactly when this coefficient vanishes.`, a, b, c, ans),
			physMeta{
				unit: "dimensionless", dimension: "three-form coefficient",
				signConvention: "orientation dx wedge dy wedge dz positive",
				coordinates:    "Cartesian coordinates on R^3",
				modelValidity:  "smooth constant-coefficient 2-form; closedness is a local condition",
				limitingCase:   "d omega vanishes when the sum of coefficients is zero; closed forms persist under pullback",
			},
			pfacts("a", a, "b", b, "c", c))
	default:
		a := limit(2, 12)
		b := limit(2, 12)
		n := limit(1, 4)
		ans := ipowInt(a*b, n)
		return mkProblem("symp_man_volume", kp,
			fmt.Sprintf(`For the linear map $(q_i,p_i) \mapsto (%d q_i, %d p_i)$ on the $2n$-dimensional symplectic vector space with $n = %d$, compute the factor by which the Liouville volume form $\omega^n/n!$ scales.`, a, b, n),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Each canonical pair contributes a factor $%d \cdot %d = %d$, and $n = %d$ pairs give $(%d)^%d = %d$.`, a, b, a*b, n, a*b, n, ans),
			physMeta{
				unit: "dimensionless", dimension: "volume scaling factor",
				signConvention: "positive orientation preserving scaling",
				coordinates:    "n canonical pairs (q_i,p_i) in R^{2n}",
				modelValidity:  "linear diagonal scaling map on a symplectic vector space",
				limitingCase:   "the map is symplectic when the factor equals 1; volume vanishes only in degenerate limits",
			},
			pfacts("a", a, "b", b, "n", n))
	}
}

func genDarboux(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(2, 20)
		b := limit(2, 20)
		ans := 2 * a * b
		return mkProblem("darboux_volume_two_form", kp,
			fmt.Sprintf(`On $\mathbb{R}^4$ consider the constant two-form $\omega = %d\,dx_1 \wedge dx_2 + %d\,dx_3 \wedge dx_4$. Compute the coefficient of $dx_1 \wedge dx_2 \wedge dx_3 \wedge dx_4$ in $\omega \wedge \omega$.`, a, b),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Since $\omega$ is a two-form, $\omega \wedge \omega = 2(%d\,dx_1 \wedge dx_2) \wedge (%d\,dx_3 \wedge dx_4) = %d\,dx_1 \wedge dx_2 \wedge dx_3 \wedge dx_4$. Nonvanishing confirms local nondegeneracy and Darboux applicability.`, a, b, ans),
			physMeta{
				unit: "dimensionless", dimension: "four-form coefficient",
				signConvention: "orientation dx1 wedge dx2 wedge dx3 wedge dx4 positive",
				coordinates:    "Darboux-style coordinates on R^4",
				modelValidity:  "constant 2-form on R^4; nondegeneracy is a pointwise open condition",
				limitingCase:   "coefficient vanishes if either a or b vanishes and the form degenerates",
			},
			pfacts("a", a, "b", b))
	case 2:
		a := limit(2, 30)
		b := limit(1, a-1)
		ans := float64(a) / float64(a-b)
		return mkProblem("darboux_moser_critical", kp,
			fmt.Sprintf(`Let $\omega_t = (%d + t(%d - %d))\,dx \wedge dy$ be the linear Moser homotopy between two constant symplectic forms on $\mathbb{R}^2$. At what value of $t$ does the form become degenerate? Round to 2 decimal places.`, a, b, a),
			fmtFloat2(ans),
			fmt.Sprintf(`The coefficient is $%d + t(%d - %d)$. Setting it to zero gives $t = %d / %d = %s$.`, a, b, a, a, a-b, fmtFloat2(ans)),
			physMeta{
				unit: "dimensionless", dimension: "homotopy parameter",
				signConvention: "t runs from 0 to 1 between the endpoint forms",
				coordinates:    "1D interpolation parameter t on R^2",
				modelValidity:  "constant-coefficient symplectic forms on a contractible neighborhood",
				limitingCase:   "t = 0 recovers the first form and t = 1 the second; degeneracy occurs at the computed parameter",
			},
			pfacts("a", a, "b", b))
	default:
		c := limit(2, 40)
		a := limit(2, 20)
		ans := float64(c) / float64(a)
		return mkProblem("darboux_canonical_chart", kp,
			fmt.Sprintf(`On $\mathbb{R}^2$ a two-form is $\omega = %d\,dx \wedge dy$. A local Darboux chart is taken as $q = %d x$ and $p = b y$. Compute $b$ so that $dq \wedge dp = \omega$. Round to 2 decimal places.`, c, a),
			fmtFloat2(ans),
			fmt.Sprintf(`The pullback is $dq \wedge dp = (%d)(b)\,dx \wedge dy$, so $b = %d / %d = %s$.`, a, c, a, fmtFloat2(ans)),
			physMeta{
				unit: "dimensionless", dimension: "coordinate scale",
				signConvention: "dq wedge dp taken with positive orientation",
				coordinates:    "linear canonical chart (q,p) over (x,y)",
				modelValidity:  "constant positive symplectic density on R^2",
				limitingCase:   "b -> 0 would make the chart degenerate; b = 1 when c = a",
			},
			pfacts("c", c, "a", a))
	}
}

func genHamiltonianVF(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(1, 7)
		b := limit(1, 7)
		c := limit(-7, 7)
		q := limit(-6, 6)
		p := limit(-6, 6)
		if q == 0 && p == 0 {
			q = 1
		}
		qdot := 2*b*p + c*q
		pdot := -(2*a*q + c*p)
		ans := math.Hypot(float64(qdot), float64(pdot))
		return mkProblem("ham_vf_magnitude", kp,
			fmt.Sprintf(`For the Hamiltonian $H = %d q^2 + %d p^2 + (%d) q p$ in Darboux coordinates $(q,p)$, compute the magnitude $|X_H|$ of the Hamiltonian vector field $X_H = (\partial_p H, -\partial_q H)$ at $(q,p) = (%d, %d)$. Round to 2 decimal places.`, a, b, c, q, p),
			fmtFloat2(ans),
			fmt.Sprintf(`Here $\dot q = \partial_p H = %d p + (%d) q = %d$ and $\dot p = -\partial_q H = -%d q - (%d) p = %d$. Thus $|X_H| = \sqrt{%d^2 + (%d)^2} = %s$.`, 2*b, c, qdot, 2*a, c, pdot, qdot, pdot, fmtFloat2(ans)),
			physMeta{
				unit: "dimensionless", dimension: "energy per canonical pair",
				signConvention: "X_H = (dH/dp, -dH/dq) from omega = dq wedge dp",
				coordinates:    "Darboux coordinates (q,p)",
				modelValidity:  "smooth quadratic Hamiltonian with unit symplectic form",
				limitingCase:   "X_H vanishes at a critical point of H; flow preserves H and omega",
			},
			pfacts("a", a, "b", b, "c", c, "q", q, "p", p))
	case 2:
		a := limit(-15, 15)
		b := limit(-15, 15)
		c := limit(-15, 15)
		d := limit(-15, 15)
		ans := a + d
		return mkProblem("ham_vf_divergence", kp,
			fmt.Sprintf(`A planar vector field has components $F_q = %d q + %d p$ and $F_p = %d q + %d p$. Compute its divergence $\partial_q F_q + \partial_p F_p$ to test phase-space volume preservation.`, a, b, c, d),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`The partial derivatives are $\partial_q F_q = %d$ and $\partial_p F_p = %d$, so the divergence is $%d + %d = %d$. It vanishes exactly when the field preserves area.`, a, d, a, d, ans),
			physMeta{
				unit: "dimensionless", dimension: "inverse time",
				signConvention: "positive divergence means phase-space area expands",
				coordinates:    "Cartesian phase-plane coordinates (q,p)",
				modelValidity:  "linear autonomous vector field on R^2",
				limitingCase:   "vanishing divergence is the infinitesimal Liouville condition; Hamiltonian fields have zero divergence",
			},
			pfacts("a", a, "b", b, "c", c, "d", d))
	default:
		a := limit(1, 20)
		b := limit(1, 20)
		E := limit(1, 30)
		ans := 2.0 * math.Pi * float64(E) / math.Sqrt(float64(a*b))
		return mkProblem("ham_vf_ellipse_area", kp,
			fmt.Sprintf(`For $H(q,p) = \frac{1}{2}(%d q^2 + %d p^2)$, compute the phase-space area enclosed by the energy level $H = %d$ in one degree of freedom used by Liouville volume. Round to 2 decimal places.`, a, b, E),
			fmtFloat2(ans),
			fmt.Sprintf(`The level set is an ellipse with semi-axes $\sqrt{2E/%d}$ and $\sqrt{2E/%d}$, so its area is $\pi \sqrt{2E/%d}\sqrt{2E/%d} = 2\pi E/\sqrt{ab} = %s$.`, a, b, a, b, fmtFloat2(ans)),
			physMeta{
				unit: "dimensionless", dimension: "phase-space area",
				signConvention: "counterclockwise orientation in (q,p) plane",
				coordinates:    "Darboux coordinates (q,p) with omega = dq wedge dp",
				modelValidity:  "positive-definite quadratic Hamiltonian with E > 0",
				limitingCase:   "area vanishes as E -> 0 and grows linearly in E",
			},
			pfacts("a", a, "b", b, "E", E))
	}
}

func genPoissonBrackets(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(1, 8)
		b := limit(1, 8)
		if b%2 == 0 {
			a = limit(1, 8)
		}
		q := limit(1, 6)
		p := limit(1, 6)
		ans := 3 * a * b * q * q * p * p
		return mkProblem("poisson_polynomial", kp,
			fmt.Sprintf(`Using the canonical bracket $\{q,p\} = 1$, evaluate $\{ %d q^2 p, %d q p^2 \}$ at $(q,p) = (%d, %d)$.`, a, b, q, p),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`By the Leibniz rule, $\{a q^2 p, b q p^2\} = ab(2q p \cdot 2q p - q^2 \cdot p^2) = 3ab q^2 p^2$. Substituting gives $3(%d)(%d)(%d)^2(%d)^2 = %d$.`, a, b, q, p, ans),
			physMeta{
				unit: "dimensionless", dimension: "observable product rate",
				signConvention: "{q,p} = +1 in Darboux coordinates",
				coordinates:    "phase plane (q,p)",
				modelValidity:  "polynomial observables and the standard symplectic Poisson structure",
				limitingCase:   "bracket vanishes on the axes q = 0 or p = 0 and is antisymmetric",
			},
			pfacts("a", a, "b", b, "q", q, "p", p))
	case 2:
		a := limit(1, 10)
		b := limit(1, 10)
		q := limit(1, 8)
		p := limit(1, 8)
		ans := 2 * (a*p*p - b*q*q)
		return mkProblem("poisson_evolution", kp,
			fmt.Sprintf(`For $f(q,p) = q p$ and $H(q,p) = %d p^2 + %d q^2$ with $\{q,p\} = 1$, compute the initial time derivative $\{f,H\}$ at $(q,p) = (%d, %d)$.`, a, b, q, p),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`The bracket is $\{qp,H\} = p(2 \cdot %d p) - q(2 \cdot %d q) = %d p^2 - %d q^2$. At $(%d,%d)$ this gives %d.`, a, b, 2*a, 2*b, q, p, ans),
			physMeta{
				unit: "dimensionless", dimension: "energy",
				signConvention: "df/dt = {f,H} for omega = dq wedge dp",
				coordinates:    "Darboux coordinates (q,p)",
				modelValidity:  "canonical Hamiltonian flow with smooth quadratic Hamiltonian",
				limitingCase:   "bracket vanishes at zero momentum or at a turning point where a p^2 = b q^2",
			},
			pfacts("a", a, "b", b, "q", q, "p", p))
	default:
		a := limit(-8, 8)
		b := limit(-8, 8)
		c := limit(-8, 8)
		d := limit(-8, 8)
		Lz := limit(-10, 10)
		ans := (a*d - b*c) * Lz
		return mkProblem("poisson_lie_poisson", kp,
			fmt.Sprintf(`On $\mathfrak{so}(3)^*$ with Lie-Poisson bracket $\{L_x,L_y\}=L_z$ and cyclic brackets, evaluate $\{ %d L_x + (%d) L_y, %d L_x + (%d) L_y \}$ at $L_z = %d$.`, a, b, c, d, Lz),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Bilinearity and antisymmetry give $(%d \cdot %d - (%d) \cdot %d)L_z = %d L_z$. At $L_z = %d$ the value is %d.`, a, d, b, c, a*d-b*c, Lz, ans),
			physMeta{
				unit: "dimensionless", dimension: "angular momentum squared",
				signConvention: "{L_x,L_y} = L_z with cyclic symmetry",
				coordinates:    "linear coordinates on the dual Lie algebra so(3)*",
				modelValidity:  "linear functions in a Lie-Poisson structure with Casimir L^2",
				limitingCase:   "bracket vanishes for Casimir functions and on proportional linear combinations",
			},
			pfacts("a", a, "b", b, "c", c, "d", d, "Lz", Lz))
	}
}

func genCanonicalTransforms(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(2, 12)
		b := limit(-11, 11)
		c := limit(-11, 11)
		d := limit(2, 12)
		ans := a*d - b*c
		return mkProblem("canon_symplectic_entry", kp,
			fmt.Sprintf(`For the linear phase-space map with matrix $S = \begin{pmatrix} %d & %d \\ %d & %d \end{pmatrix}$ and $J = \begin{pmatrix} 0 & 1 \\ -1 & 0 \end{pmatrix}$, compute the $(1,2)$ entry of $S^T J S$.`, a, b, c, d),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Since $S^T J S = (ad-bc)J$, the $(1,2)$ entry is $ad-bc = (%d)(%d) - (%d)(%d) = %d$. The map is symplectic exactly when this equals 1.`, a, d, b, c, ans),
			physMeta{
				unit: "dimensionless", dimension: "symplectic form coefficient",
				signConvention: "J = [[0,1],[-1,0]] with q first and p second",
				coordinates:    "linear phase-space coordinates (q,p)",
				modelValidity:  "linear transformation in one degree of freedom",
				limitingCase:   "entry equals 1 on Sp(2,R) = SL(2,R); degenerate matrices give other values",
			},
			pfacts("a", a, "b", b, "c", c, "d", d))
	case 2:
		a := limit(-6, 6)
		Q := limit(-10, 10)
		P := limit(-10, 10)
		ans := (Q-a*P)*(Q-a*P) + P*P
		return mkProblem("canon_shear_hamiltonian", kp,
			fmt.Sprintf(`The canonical shear $Q = q + (%d) p$ and $P = p$ transforms $H = \frac{1}{2}(q^2 + p^2)$ into $H'(Q,P)$. Compute $2H'(Q,P)$ at $(Q,P) = (%d, %d)$.`, a, Q, P),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Because $q = Q - (%d)P$ and $p = P$, we have $2H' = (Q - (%d)P)^2 + P^2$. Substituting gives $%d$.`, a, a, ans),
			physMeta{
				unit: "dimensionless", dimension: "twice energy",
				signConvention: "canonical convention Q = q + a p, P = p",
				coordinates:    "old and new Darboux coordinates (q,p) and (Q,P)",
				modelValidity:  "linear symplectomorphism preserving {Q,P} = 1",
				limitingCase:   "a = 0 recovers 2H = Q^2 + P^2",
			},
			pfacts("a", a, "Q", Q, "P", P))
	default:
		a := limit(1, 8)
		b := limit(1, 8)
		q := limit(-8, 8)
		P := limit(-8, 8)
		ans := a*P + 2*b*q
		return mkProblem("canon_gen_function", kp,
			fmt.Sprintf(`A type-2 generating function is $F_2(q,P) = %d q P + %d q^2$. With $p = \partial F_2/\partial q$ and $Q = \partial F_2/\partial P$, compute $p$ at $q = %d$ and $P = %d$.`, a, b, q, P),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Differentiating gives $p = %d P + 2 \cdot %d q$ and $Q = %d q$. Substituting $q = %d$ and $P = %d$ yields $p = %d$.`, a, b, a, q, P, ans),
			physMeta{
				unit: "dimensionless", dimension: "canonical momentum",
				signConvention: "type-2 conventions p = dF2/dq and Q = dF2/dP",
				coordinates:    "mixed coordinates (q,P) and canonical pair (Q,P)",
				modelValidity:  "smooth generating function with nonzero mixed Hessian a",
				limitingCase:   "b = 0 gives the point transformation p = a P; a = 1 gives Q = q",
			},
			pfacts("a", a, "b", b, "q", q, "P", P))
	}
}

func genLagrangianSubmanifolds(kp int) generator.Problem {
	switch kp {
	case 1:
		n := limit(2, 30)
		k := limit(1, n)
		ans := 2*n - k
		return mkProblem("lagrangian_complement_dim", kp,
			fmt.Sprintf(`In a $2n$-dimensional symplectic vector space with $n = %d$, a subspace $W$ has dimension $k = %d$. Compute $\dim W^{\omega}$, the dimension of its symplectic orthogonal complement.`, n, k),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Nondegeneracy of $\omega$ gives $\dim W + \dim W^\omega = 2n$. Thus $\dim W^\omega = 2 \cdot %d - %d = %d$.`, n, k, ans),
			physMeta{
				unit: "dimensionless", dimension: "vector-space dimension",
				signConvention: "symplectic orthogonal complement with respect to nondegenerate omega",
				coordinates:    "linear symplectic vector space of dimension 2n",
				modelValidity:  "finite-dimensional nondegenerate skew form",
				limitingCase:   "W is Lagrangian when dim W = n and then W = W^omega",
			},
			pfacts("n", n, "k", k))
	case 2:
		a := limit(-20, 20)
		b := limit(-20, 20)
		ans := a - b
		return mkProblem("lagrangian_exterior_derivative", kp,
			fmt.Sprintf(`Consider the one-form $\alpha = %d q_1\,dq_2 + %d q_2\,dq_1$ on $\mathbb{R}^2$. Compute the coefficient of $dq_1 \wedge dq_2$ in $d\alpha$ to test whether its graph is Lagrangian.`, a, b),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Differentiating gives $d\alpha = %d\,dq_1 \wedge dq_2 + %d\,dq_2 \wedge dq_1 = (%d - %d)\,dq_1 \wedge dq_2 = %d\,dq_1 \wedge dq_2$. The graph is Lagrangian exactly when this vanishes.`, a, b, a, b, ans),
			physMeta{
				unit: "dimensionless", dimension: "two-form coefficient",
				signConvention: "dq1 wedge dq2 orientation positive",
				coordinates:    "base coordinates (q1,q2) of a cotangent bundle",
				modelValidity:  "smooth one-form; its graph is Lagrangian iff d alpha = 0",
				limitingCase:   "closedness fails unless a = b, where alpha is exact",
			},
			pfacts("a", a, "b", b))
	default:
		m := limit(1, 12)
		a := limit(-10, 10)
		b := limit(-10, 10)
		q := limit(-8, 8)
		ans := float64(a*q+b) / float64(m)
		return mkProblem("lagrangian_hj_velocity", kp,
			fmt.Sprintf(`On a Hamilton-Jacobi graph $p = \partial S/\partial q$ with $S(q) = \frac{%d}{2} q^2 + (%d) q$ and kinetic Hamiltonian $H = p^2/(2m)$ with $m = %d$, compute the configuration velocity $\dot q = p/m$ at $q = %d$. Round to 2 decimal places.`, a, b, m, q),
			fmtFloat2(ans),
			fmt.Sprintf(`The graph momentum is $p = %d q + (%d) = %d$ at $q = %d$. Dividing by $m = %d$ gives $\dot q = %d/%d = %s$.`, a, b, a*q+b, q, m, a*q+b, m, fmtFloat2(ans)),
			physMeta{
				unit: "dimensionless", dimension: "velocity",
				signConvention: "p = dS/dq and qdot = dH/dp = p/m",
				coordinates:    "configuration coordinate q with Legendre graph p(q)",
				modelValidity:  "nonrelativistic quadratic kinetic term with positive mass",
				limitingCase:   "velocity is constant for a = 0 and vanishes at the turning point p = 0",
			},
			pfacts("m", m, "a", a, "b", b, "q", q))
	}
}

func genLiouvilleIntegrability(kp int) generator.Problem {
	switch kp {
	case 1:
		n := limit(2, 30)
		m := limit(0, n-1)
		ans := n - m
		return mkProblem("liouville_needed_integrals", kp,
			fmt.Sprintf(`A Hamiltonian system on a $2n$-dimensional phase space has $n = %d$ degrees of freedom and $m = %d$ known independent integrals in involution. How many additional commuting integrals are needed for Liouville integrability?`, n, m),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Liouville integrability on a $2n$-dimensional phase space requires $n$ independent integrals in involution. With $m = %d$ already known, $%d - %d = %d$ more are needed.`, m, n, m, ans),
			physMeta{
				unit: "dimensionless", dimension: "count of integrals",
				signConvention: "positive count of additional independent commuting integrals",
				coordinates:    "2n-dimensional symplectic phase space",
				modelValidity:  "regular Hamiltonian system with functionally independent integrals in involution",
				limitingCase:   "needs zero additional integrals when m = n and the motion is Liouville integrable",
			},
			pfacts("n", n, "m", m))
	case 2:
		n := limit(2, 30)
		m := limit(1, n)
		ans := 2*n - m
		return mkProblem("liouville_level_dimension", kp,
			fmt.Sprintf(`On a $2n$-dimensional symplectic manifold with $n = %d$, let $m = %d$ independent integrals in involution define a regular common level set. Compute the dimension of this level set.`, n, m),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Independence of the $m$ constraints cuts dimension by $m$, so the regular level set has dimension $2n - m = 2 \cdot %d - %d = %d$. When $m = n$ the level set is Lagrangian.`, n, m, ans),
			physMeta{
				unit: "dimensionless", dimension: "manifold dimension",
				signConvention: "codimension equals the number of independent constraints",
				coordinates:    "regular level set of integrals in involution",
				modelValidity:  "regular value where the differentials are linearly independent",
				limitingCase:   "m = n produces an n-dimensional Lagrangian level set",
			},
			pfacts("n", n, "m", m))
	default:
		a := limit(2, 60)
		b := limit(2, 60)
		for a == b {
			b = limit(2, 60)
		}
		g := gcdInt(a, b)
		ans := (a + b) / g
		return mkProblem("liouville_winding_sum", kp,
			fmt.Sprintf(`An orbit on the torus $T^2$ has angular frequencies proportional to $%d$ and $%d$. Its primitive closed orbit has winding numbers $m = a/g$ and $n = b/g$ where $g = \gcd(a,b)$. Compute the total winding number $m + n$.`, a, b),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Dividing by $g = \gcd(%d,%d) = %d$ gives winding numbers $m = %d$ and $n = %d$. Their sum is $%d$.`, a, b, g, a/g, b/g, ans),
			physMeta{
				unit: "dimensionless", dimension: "winding number",
				signConvention: "positive integer winding counts on a two-torus",
				coordinates:    "angle coordinates on T^2 with constant frequencies",
				modelValidity:  "rational frequency ratio producing a closed orbit on an invariant torus",
				limitingCase:   "irrational frequency ratios give dense non-closing orbits instead of a finite winding number",
			},
			pfacts("a", a, "b", b))
	}
}

func genActionAngle(kp int) generator.Problem {
	switch kp {
	case 1:
		E := limit(1, 30)
		a := limit(1, 20)
		b := limit(1, 20)
		ans := float64(E) / math.Sqrt(float64(a*b))
		return mkProblem("action_angle_action", kp,
			fmt.Sprintf(`A one-dimensional oscillator has Hamiltonian $H(q,p) = \frac{1}{2}(%d q^2 + %d p^2)$. Compute the action variable $I = \frac{1}{2\pi}\oint p\,dq$ on the orbit $H = %d$. Round to 2 decimal places.`, a, b, E),
			fmtFloat2(ans),
			fmt.Sprintf(`The phase-space area of the orbit ellipse is $2\pi E/\sqrt{ab}$, so $I = \text{area}/(2\pi) = E/\sqrt{ab} = %d/\sqrt{%d \cdot %d} = %s$.`, E, a, b, fmtFloat2(ans)),
			physMeta{
				unit: "dimensionless", dimension: "action",
				signConvention: "I = (1/2pi) closed integral of p dq with positive orientation",
				coordinates:    "action-angle coordinates (I,theta) for one degree of freedom",
				modelValidity:  "closed positive-energy orbit of a nondegenerate quadratic oscillator",
				limitingCase:   "I -> 0 as E -> 0 at the equilibrium point",
			},
			pfacts("E", E, "a", a, "b", b))
	case 2:
		a := limit(1, 20)
		b := limit(-20, 20)
		I := limit(1, 30)
		ans := 2*a*I + b
		return mkProblem("action_angle_frequency", kp,
			fmt.Sprintf(`A one-degree-of-freedom integrable Hamiltonian in action variables is $H(I) = %d I^2 + (%d) I$. Compute the angular frequency $\omega = dH/dI$ at $I = %d$.`, a, b, I),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Differentiating gives $dH/dI = 2 \cdot %d I + (%d)$. At $I = %d$ this equals $%d$.`, a, b, I, ans),
			physMeta{
				unit: "dimensionless", dimension: "angular frequency",
				signConvention: "omega = dH/dI with theta periodic modulo 2pi",
				coordinates:    "action-angle coordinates (I,theta)",
				modelValidity:  "integrable one-degree-of-freedom Hamiltonian smooth in I > 0",
				limitingCase:   "b shifts the frequency and a = 0 gives uniform rotation",
			},
			pfacts("a", a, "b", b, "I", I))
	default:
		p1 := limit(1, 30)
		L1 := limit(2, 30)
		L2 := limit(2, 30)
		for L2 == L1 {
			L2 = limit(2, 30)
		}
		ans := float64(p1*L1) / float64(L2)
		return mkProblem("action_angle_adiabatic_box", kp,
			fmt.Sprintf(`A particle in a slowly expanding one-dimensional box has action $I = pL/\pi$. If the box length changes from $L_1 = %d$ to $L_2 = %d$ and the initial momentum is $p_1 = %d$, compute the final momentum $p_2$ under adiabatic invariance. Round to 2 decimal places.`, L1, L2, p1),
			fmtFloat2(ans),
			fmt.Sprintf(`Adiabatic invariance keeps $I = pL/\pi$ constant, so $p_2 L_2 = p_1 L_1$. Therefore $p_2 = %d \cdot %d / %d = %s$.`, p1, L1, L2, fmtFloat2(ans)),
			physMeta{
				unit: "dimensionless", dimension: "momentum",
				signConvention: "positive momentum magnitude and positive box length",
				coordinates:    "box coordinate x in [0,L] with action I = pL/pi",
				modelValidity:  "adiabatic slow variation of the wall away from resonances",
				limitingCase:   "p_2 = p_1 when L_2 = L_1 and p_2 decreases as the box expands",
			},
			pfacts("p1", p1, "L1", L1, "L2", L2))
	}
}

func genMomentumMaps(kp int) generator.Problem {
	switch kp {
	case 1:
		p1 := limit(-40, 40)
		p2 := limit(-40, 40)
		ans := p1 + p2
		return mkProblem("momentum_map_translation", kp,
			fmt.Sprintf(`For two particles on the line with momenta $p_1 = %d$ and $p_2 = %d$, the cotangent lift of simultaneous spatial translations has momentum map $\mu = p_1 \xi^1 + p_2 \xi^2$ with generator components $\xi^1 = \xi^2 = 1$. Compute $\mu$.`, p1, p2),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`The generator is the same unit translation for both particles, so $\mu = p_1 + p_2 = %d + (%d) = %d$.`, p1, p2, ans),
			physMeta{
				unit: "dimensionless", dimension: "linear momentum",
				signConvention: "translation generator xi = +1 along the coordinate axis",
				coordinates:    "cotangent bundle T*R^2 with positions and momenta",
				modelValidity:  "cotangent lift of an abelian translation action",
				limitingCase:   "momentum map vanishes when momenta cancel and is additive across particles",
			},
			pfacts("p1", p1, "p2", p2))
	case 2:
		a := limit(-20, 20)
		b := limit(-20, 20)
		ans := a * b
		return mkProblem("momentum_map_comomentum", kp,
			fmt.Sprintf(`On a symplectic plane with $\{q,p\} = 1$, two Hamiltonian generators have momentum maps $\mu^{\xi} = %d q$ and $\mu^{\eta} = %d p$. Compute the bracket $\{\mu^{\xi},\mu^{\eta}\}$.`, a, b),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Using $\{q,p\} = 1$ gives $\{%d q, %d p\} = (%d)(%d)\{q,p\} = %d$. Equivariance identifies this with the momentum map of the Lie bracket of generators.`, a, b, a, b, ans),
			physMeta{
				unit: "dimensionless", dimension: "momentum-map bracket",
				signConvention: "{q,p} = +1 and equivariance {mu^xi,mu^eta} = mu^[xi,eta]",
				coordinates:    "Darboux coordinates (q,p) with linear generators",
				modelValidity:  "linear generators with globally defined momentum maps",
				limitingCase:   "bracket vanishes when either generator is trivial or the maps are proportional",
			},
			pfacts("a", a, "b", b))
	default:
		q1 := limit(-12, 12)
		q2 := limit(-12, 12)
		p1 := limit(-12, 12)
		p2 := limit(-12, 12)
		ans := q1*p2 - q2*p1
		return mkProblem("momentum_map_rotation", kp,
			fmt.Sprintf(`On $T^*\mathbb{R}^2$ with canonical rotation action, the $U(1)$ momentum map is $\mu = q_1 p_2 - q_2 p_1$. At $(q_1,q_2,p_1,p_2) = (%d, %d, %d, %d)$, compute $\mu$.`, q1, q2, p1, p2),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Evaluating the quadratic momentum map gives $%d \cdot %d - (%d) \cdot %d = %d$.`, q1, p2, q2, p1, ans),
			physMeta{
				unit: "dimensionless", dimension: "angular momentum",
				signConvention: "counterclockwise rotation momentum map q1 p2 - q2 p1",
				coordinates:    "cotangent coordinates (q1,q2,p1,p2)",
				modelValidity:  "cotangent lift of planar rotations about the origin",
				limitingCase:   "mu = 0 for radial motion and mu is conserved under rotationally invariant Hamiltonians",
			},
			pfacts("q1", q1, "q2", q2, "p1", p1, "p2", p2))
	}
}

func genMarsdenWeinstein(kp int) generator.Problem {
	switch kp {
	case 1:
		n := limit(3, 30)
		g := limit(1, 6)
		h := limit(1, g)
		if 2*n-g-h < 0 {
			h = 1
		}
		ans := 2*n - g - h
		return mkProblem("marsden_reduced_dimension", kp,
			fmt.Sprintf(`A Hamiltonian action of a Lie group with $\dim G = %d$ acts on a symplectic manifold of dimension $2n = %d$ with $n = %d$. At a regular momentum value the coadjoint isotropy subgroup has dimension $h = %d$. Compute the Marsden-Weinstein reduced dimension $\dim M - \dim G - \dim G_\nu$.`, g, 2*n, n, h),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`The regular level set has dimension $\dim M - \dim G = %d - %d = %d$. Quotienting by the isotropy subgroup of dimension $%d$ gives $%d - %d = %d$.`, 2*n, g, 2*n-g, h, 2*n-g, h, ans),
			physMeta{
				unit: "dimensionless", dimension: "manifold dimension",
				signConvention: "positive reduced dimension for a regular coadjoint orbit value",
				coordinates:    "momentum level set modulo coadjoint isotropy",
				modelValidity:  "regular value of an equivariant momentum map with clean quotient",
				limitingCase:   "free abelian reduction with dim G_nu = dim G gives dim M - 2 dim G",
			},
			pfacts("g", g, "n", n, "h", h))
	case 2:
		L := limit(2, 40)
		r := limit(0, L-1)
		ans := L - r
		return mkProblem("marsden_kernel_dimension", kp,
			fmt.Sprintf(`On a regular momentum level set of dimension $L = %d$, the restricted two-form $i^*\omega$ has rank $r = %d$. Compute the dimension of its null distribution $\ker(i^*\omega)$.`, L, r),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`The rank-nullity theorem gives $\dim \ker(i^*\omega) = L - r = %d - %d = %d$. This kernel is spanned by tangents to isotropy orbits.`, L, r, ans),
			physMeta{
				unit: "dimensionless", dimension: "dimension of kernel",
				signConvention: "rank of a skew two-form is even and nonnegative",
				coordinates:    "tangent bundle restricted to a regular level set",
				modelValidity:  "constant rank restricted two-form on a smooth level set",
				limitingCase:   "kernel vanishes on a symplectic quotient when r = L",
			},
			pfacts("L", L, "r", r))
	default:
		n1 := limit(2, 30)
		n2 := limit(2, 30)
		ans := 2 * (n1 + n2 - 2)
		return mkProblem("marsden_cp_product_dim", kp,
			fmt.Sprintf(`Reducing $\mathbb{C}^{%d}$ by $S^1$ at a regular nonzero level gives $\mathbb{CP}^{%d-1}$, and reducing $\mathbb{C}^{%d}$ by $S^1$ gives $\mathbb{CP}^{%d-1}$. Compute the real dimension of the product reduced space.`, n1, n1, n2, n2),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Each reduction has real dimension $2(n-1)$, so the product has $2(%d-1) + 2(%d-1) = %d$.`, n1, n2, ans),
			physMeta{
				unit: "dimensionless", dimension: "real manifold dimension",
				signConvention: "complex dimension n-1 gives real dimension 2n-2",
				coordinates:    "product of complex projective reduced spaces",
				modelValidity:  "regular nonzero U(1) levels with free circle action",
				limitingCase:   "at the origin the quotient is singular; n = 1 gives a point of dimension zero",
			},
			pfacts("n1", n1, "n2", n2))
	}
}
