package functionalanalysis

import (
	"fmt"

	"github.com/chuma-beep/mathua/internal/generator"
)

// ---- fa.spectral_theory.adjoint_operator ----

func genAdjointOperator(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(-6, 6)
		b := limit(-6, 6)
		c := limit(-6, 6)
		d := limit(-6, 6)
		u := limit(-6, 6)
		v := limit(-6, 6)
		r := limit(-6, 6)
		s := limit(-6, 6)
		ax1 := a*u + b*v
		ax2 := c*u + d*v
		ans := ax1*r + ax2*s
		q := fmt.Sprintf("A 2 by 2 matrix $A$ has entries $a=%d$, $b=%d$, $c=%d$ and $d=%d$. For $x=(%d,%d)$ and $y=(%d,%d)$ compute the inner product $\\langle Ax,y\\rangle$ to verify the adjoint identity $\\langle Ax,y\\rangle=\\langle x,A^*y\\rangle$.", a, b, c, d, u, v, r, s)
		ex := fmt.Sprintf("First $Ax=(%d\\cdot %d+%d\\cdot %d,%d\\cdot %d+%d\\cdot %d)=(%d,%d)$. Pairing with $y=(%d,%d)$ gives $%d\\cdot %d+%d\\cdot %d=%d$, which equals $\\langle x,A^*y\\rangle$.", a, u, b, v, c, u, d, v, ax1, ax2, r, s, ax1, r, ax2, s, ans)
		return mkProblem("adj_inner_product_identity", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c, "d": d, "u": u, "v": v, "r": r, "s": s})
	case 2:
		m := limit(3, 25)
		n := limit(3, 25)
		r := limit(1, minInt(m, n))
		ans := m - r
		q := fmt.Sprintf("An operator $A$ from $\\mathbb{C}^n$ to $\\mathbb{C}^m$ has $n=%d$, $m=%d$ and rank $r=%d$. Compute the dimension of the kernel of the adjoint $A^*$ by the annihilator identity $\\ker A^*=(\\operatorname{ran} A)^\\perp$.", n, m, r)
		ex := fmt.Sprintf("The adjoint $A^*$ maps $\\mathbb{C}^%d$ to $\\mathbb{C}^%d$ with the same rank %d. By rank-nullity its kernel dimension is $m-r=%d-%d=%d$.", m, n, r, m, r, ans)
		return mkProblem("adj_kernel_dim", kp, q, fmt.Sprint(ans), ex, map[string]int{"m": m, "n": n, "r": r})
	default:
		r := limit(1, 100)
		ans := r * r
		q := fmt.Sprintf("A bounded operator $A$ has norm $\\|A\\|=r=%d$. Using the adjoint identity $\\|A^*A\\|=\\|A\\|^2$ compute $\\|A^*A\\|$.", r)
		ex := fmt.Sprintf("The operator norm satisfies $\\|A^*A\\|=\\|A\\|^2$, so with $r=%d$ the value is $%d^2=%d$.", r, r, ans)
		return mkProblem("adj_norm_square", kp, q, fmt.Sprint(ans), ex, map[string]int{"r": r})
	}
}

// ---- fa.spectral_theory.self_adjoint ----

func genSelfAdjoint(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(-15, 15)
		b := limit(-15, 15)
		d := limit(-15, 15)
		ans := a + d
		q := fmt.Sprintf("The self-adjoint 2 by 2 matrix $A=\\begin{pmatrix}a&b\\\\b&d\\end{pmatrix}$ has $a=%d$, $b=%d$ and $d=%d$. Compute the trace of $A$, which equals the sum of its real eigenvalues.", a, b, d)
		ex := fmt.Sprintf("The trace is the sum of the diagonal entries $a+d=%d+%d=%d$. It equals the sum of the two real eigenvalues.", a, d, ans)
		return mkProblem("sa_trace_eigenvalues", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "d": d})
	case 2:
		a := limit(-6, 6)
		b := limit(-6, 6)
		d := limit(-6, 6)
		u := limit(-6, 6)
		v := limit(-6, 6)
		ans := a*u*u + 2*b*u*v + d*v*v
		q := fmt.Sprintf("For the self-adjoint matrix $A=\\begin{pmatrix}a&b\\\\b&d\\end{pmatrix}$ with $a=%d$, $b=%d$ and $d=%d$, compute the quadratic form $\\langle Ax,x\\rangle$ at $x=(%d,%d)$.", a, b, d, u, v)
		ex := fmt.Sprintf("Expanding $\\langle Ax,x\\rangle=a u^2+2b u v+d v^2$ gives $%d\\cdot %d^2+2\\cdot %d\\cdot %d\\cdot %d+%d\\cdot %d^2=%d$.", a, u, b, u, v, d, v, ans)
		return mkProblem("sa_quadratic_form", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "d": d, "u": u, "v": v})
	default:
		a := limit(-25, 25)
		b := limit(-25, 25)
		c := limit(-25, 25)
		ans := maxAbs3(a, b, c)
		q := fmt.Sprintf("A diagonal self-adjoint operator has eigenvalues $a=%d$, $b=%d$ and $c=%d$. Compute its operator norm, which equals the spectral radius.", a, b, c)
		ex := fmt.Sprintf("A self-adjoint operator has norm equal to the largest absolute spectral value: $\\max(|%d|,|%d|,|%d|)=%d$.", a, b, c, ans)
		return mkProblem("sa_norm_max_abs", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c})
	}
}

// ---- fa.spectral_theory.normal_operators ----

func genNormalOperators(kp int) generator.Problem {
	switch kp {
	case 1:
		s := limit(1, 20)
		p, qLeg, h := pythagoreanLegs()
		ans := s * h
		q := fmt.Sprintf("The real matrix $\\begin{pmatrix}a&b\\\\-b&a\\end{pmatrix}$ is normal with $a=s p$, $b=s q$ where $s=%d$, $p=%d$ and $q=%d$. Compute its operator norm.", s, p, qLeg)
		ex := fmt.Sprintf("The matrix is $s$ times a rotation-scaling with $a^2+b^2=s^2(p^2+q^2)$. Its norm is $s\\sqrt{%d^2+%d^2}=%d\\cdot %d=%d$.", p, qLeg, s, h, ans)
		return mkProblem("normal_norm_pythagorean", kp, q, fmt.Sprint(ans), ex, map[string]int{"s": s, "p": p, "q": qLeg})
	case 2:
		r := limit(2, 20)
		c := limit(2, 15)
		k := limit(2, 6)
		ans := c * ipow(r, k)
		q := fmt.Sprintf("A normal operator $T$ has norm $\\|T\\|=r=%d$ and scalar $c=%d$. Using $\\|T^k\\|=\\|T\\|^k$ compute the norm of $c T^k$ at $k=%d$.", r, c, k)
		ex := fmt.Sprintf("Normality makes the spectral radius equal to the norm, so $\\|T^k\\|=\\|T\\|^k=%d^%d=%d$. Scaling by $c=%d$ gives $%d\\cdot %d=%d$.", r, k, ipow(r, k), c, c, ipow(r, k), ans)
		return mkProblem("normal_power_norm", kp, q, fmt.Sprint(ans), ex, map[string]int{"r": r, "c": c, "k": k})
	default:
		a := limit(-25, 25)
		b := limit(-25, 25)
		ans := 2 * (a*a + b*b)
		q := fmt.Sprintf("The normal matrix $\\begin{pmatrix}a&b\\\\-b&a\\end{pmatrix}$ has $a=%d$ and $b=%d$. Compute the square of its Frobenius norm, which equals the sum of squared eigenvalue moduli.", a, b)
		ex := fmt.Sprintf("The Frobenius norm squared is the sum of squares of all four entries: $2a^2+2b^2=2(%d^2+%d^2)=%d$.", a, b, ans)
		return mkProblem("normal_frobenius_sq", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b})
	}
}

// ---- fa.spectral_theory.unitary_operators ----

func genUnitaryOperators(kp int) generator.Problem {
	switch kp {
	case 1:
		s := limit(1, 12)
		p, qLeg, h := pythagoreanLegs()
		ans := s * h
		q := fmt.Sprintf("A unitary operator $U$ acts on the vector $x=s\\cdot(p,q)$ with $s=%d$, $p=%d$ and $q=%d$. Compute $\\|Ux\\|$, which equals $\\|x\\|$.", s, p, qLeg)
		ex := fmt.Sprintf("Unitary operators preserve norms, so $\\|Ux\\|=\\|x\\|=s\\sqrt{%d^2+%d^2}=%d\\cdot %d=%d$.", p, qLeg, s, h, ans)
		return mkProblem("uni_norm_preserve", kp, q, fmt.Sprint(ans), ex, map[string]int{"s": s, "p": p, "q": qLeg})
	case 2:
		k := limit(1, 8)
		n := limit(2, 40)
		ans := k * n * n
		q := fmt.Sprintf("The unitary group $U(n)$ has real dimension $n^2$. Compute the real dimension of the direct product of $k=%d$ copies of $U(n)$ with $n=%d$.", k, n)
		ex := fmt.Sprintf("Each copy $U(%d)$ has real dimension $%d^2=%d$, so $k=%d$ copies have dimension $%d\\cdot %d=%d$.", n, n, n*n, k, k, n*n, ans)
		return mkProblem("uni_group_dim", kp, q, fmt.Sprint(ans), ex, map[string]int{"k": k, "n": n})
	default:
		n := limit(5, 40)
		m := limit(1, n-1)
		ans := n - m
		q := fmt.Sprintf("A unitary operator $U$ on $\\mathbb{C}^n$ with $n=%d$ has eigenvalue 1 of multiplicity $m=%d$. Compute the dimension of the range of $U-I$, which is the orthogonal complement of the fixed subspace.", n, m)
		ex := fmt.Sprintf("The fixed subspace of $U$ has dimension %d. Its orthogonal complement in the %d-dimensional space has dimension $%d-%d=%d$; $U-I$ maps onto it.", m, n, n, m, ans)
		return mkProblem("uni_moving_subspace_dim", kp, q, fmt.Sprint(ans), ex, map[string]int{"n": n, "m": m})
	}
}

// ---- fa.spectral_theory.symmetric_domain ----

func genSymmetricDomain(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(-10, 10)
		b := limit(-10, 10)
		c := limit(-10, 10)
		d := limit(-10, 10)
		ans := a*b - c*d
		q := fmt.Sprintf("For the derivative operator $d/dx$ on $L^2(0,1)$ integration by parts produces the boundary term $f(1)g(1)-f(0)g(0)$. Evaluate it for $f(1)=a=%d$, $g(1)=b=%d$, $f(0)=c=%d$ and $g(0)=d=%d$.", a, b, c, d)
		ex := fmt.Sprintf("Substituting the boundary values gives $ab-cd=%d\\cdot %d-%d\\cdot %d=%d$.", a, b, c, d, ans)
		return mkProblem("sd_boundary_term", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c, "d": d})
	case 2:
		m := limit(1, 30)
		n := limit(1, 30)
		ans := m + n
		q := fmt.Sprintf("A closed symmetric operator has deficiency indices $m=%d$ and $n=%d$. Compute the dimension of the quotient $\\operatorname{dom}(T^*)/\\operatorname{dom}(T)$.", m, n)
		ex := fmt.Sprintf("For a closed symmetric operator the quotient $\\operatorname{dom}(T^*)/\\operatorname{dom}(T)$ has dimension equal to the sum of the deficiency indices: $%d+%d=%d$.", m, n, ans)
		return mkProblem("sd_domain_quotient_dim", kp, q, fmt.Sprint(ans), ex, map[string]int{"m": m, "n": n})
	default:
		m := limit(1, 30)
		n := limit(1, 30)
		p := m + n
		ans := p * p
		q := fmt.Sprintf("A symmetric operator has deficiency indices $(m+n,m+n)$ where $m=%d$ and $n=%d$. Compute the real dimension of the space of its self-adjoint extensions, which is parametrized by $U(m+n)$.", m, n)
		ex := fmt.Sprintf("The total deficiency index is $p=m+n=%d+%d=%d$. Self-adjoint extensions are parametrized by the unitary group $U(%d)$, whose real dimension is $p^2=%d^2=%d$.", m, n, p, p, p, ans)
		return mkProblem("sd_extension_dim", kp, q, fmt.Sprint(ans), ex, map[string]int{"m": m, "n": n})
	}
}

// ---- fa.spectral_theory.spectral_self_adjoint ----

func genSpectralSelfAdjoint(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(-8, 8)
		b := limit(-8, 8)
		c := limit(-15, 15)
		d := limit(1, 5)
		v1 := d*a*a + c
		v2 := d*b*b + c
		ans := maxInt(iabs(v1), iabs(v2))
		q := fmt.Sprintf("A bounded self-adjoint operator $A$ has eigenvalues $a=%d$ and $b=%d$. For the polynomial $p(t)=d t^2+c$ with $d=%d$ and $c=%d$ compute the norm of $p(A)$ by the continuous functional calculus.", a, b, d, c)
		ex := fmt.Sprintf("The continuous functional calculus gives $\\|p(A)\\|=\\sup |p(\\lambda)|$ over the spectrum. The values are $p(a)=%d$ and $p(b)=%d$, so the norm is $\\max(|%d|,|%d|)=%d$.", v1, v2, v1, v2, ans)
		return mkProblem("ssa_poly_norm", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c, "d": d})
	case 2:
		a := limit(-15, 15)
		b := limit(-15, 15)
		u := limit(-8, 8)
		v := limit(-8, 8)
		ans := a*u*u + b*v*v
		q := fmt.Sprintf("A self-adjoint diagonal operator has eigenvalues $a=%d$ and $b=%d$. For $x=(%d,%d)$ compute the quadratic form $\\langle Ax,x\\rangle$ from the spectral integral.", a, b, u, v)
		ex := fmt.Sprintf("The spectral integral evaluates the identity function against the spectral measure of $x$, giving $a u^2+b v^2=%d\\cdot %d^2+%d\\cdot %d^2=%d$.", a, u, b, v, ans)
		return mkProblem("ssa_quadratic_form", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "u": u, "v": v})
	default:
		a := limit(-15, 15)
		b := limit(-15, 15)
		c := limit(-15, 15)
		ans := a*a + b*b + c*c
		q := fmt.Sprintf("A self-adjoint operator has eigenvalues $a=%d$, $b=%d$ and $c=%d$. Using the spectral theorem for $f(t)=t^2$ compute the trace of $A^2$.", a, b, c)
		ex := fmt.Sprintf("The spectral theorem makes $f(A)$ have eigenvalues $f(%d)$, $f(%d)$ and $f(%d)$. Their sum is $%d^2+%d^2+%d^2=%d$.", a, b, c, a, b, c, ans)
		return mkProblem("ssa_trace_square", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c})
	}
}

// ---- fa.spectral_theory.spectral_normal ----

func genSpectralNormal(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(-20, 20)
		b := limit(-20, 20)
		c := limit(-20, 20)
		ans := maxAbs3(a, b, c)
		q := fmt.Sprintf("A normal diagonal operator has eigenvalues $a=%d$, $b=%d$ and $c=%d$. Compute its norm using the spectral theorem for normal operators.", a, b, c)
		ex := fmt.Sprintf("For a normal operator the norm is the largest modulus in its spectrum: $\\max(|%d|,|%d|,|%d|)=%d$.", a, b, c, ans)
		return mkProblem("sn_spectral_norm_max", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c})
	case 2:
		a := limit(-8, 8)
		b := limit(-8, 8)
		c := limit(-15, 15)
		d := limit(1, 5)
		v1 := d*a*a + c
		v2 := d*b*b + c
		ans := maxInt(iabs(v1), iabs(v2))
		q := fmt.Sprintf("A normal operator $T$ has real eigenvalues $a=%d$ and $b=%d$. For $p(t)=d t^2+c$ with $d=%d$ and $c=%d$ compute $\\|p(T)\\|$ by the spectral theorem for normal operators.", a, b, d, c)
		ex := fmt.Sprintf("The spectral theorem gives $\\|p(T)\\|=\\sup |p(\\lambda)|$. The two spectral values are %d and %d, so the maximum absolute value is %d.", v1, v2, ans)
		return mkProblem("sn_poly_norm", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c, "d": d})
	default:
		a := limit(-15, 15)
		b := limit(-15, 15)
		c := limit(-15, 15)
		ans := a*a + b*b + c*c
		q := fmt.Sprintf("A normal operator has eigenvalues $a=%d$, $b=%d$ and $c=%d$. Compute the square of its Hilbert-Schmidt norm, which equals the sum of squared eigenvalue moduli.", a, b, c)
		ex := fmt.Sprintf("Unitary diagonalization preserves the Hilbert-Schmidt norm, so the squared norm is $a^2+b^2+c^2=%d^2+%d^2+%d^2=%d$.", a, b, c, ans)
		return mkProblem("sn_frobenius_sum", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c})
	}
}

// ---- fa.spectral_theory.projection_valued ----

func genProjectionValued(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(1, 25)
		b := limit(1, 25)
		ans := a + b
		q := fmt.Sprintf("A projection-valued measure assigns orthogonal projections $P(E)$ and $P(F)$ to disjoint Borel sets $E$ and $F$, with ranks $a=%d$ and $b=%d$. Compute the rank of $P(E\\cup F)$.", a, b)
		ex := fmt.Sprintf("Disjointness gives $P(E\\cup F)=P(E)+P(F)$ with orthogonal summands, so the ranks add: $%d+%d=%d$.", a, b, ans)
		return mkProblem("pvm_rank_union", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b})
	case 2:
		n := limit(2, 40)
		r := limit(1, n)
		ans := n - r
		q := fmt.Sprintf("In $\\mathbb{C}^n$ with $n=%d$ a spectral projection $P(E)$ has rank $r=%d$. Since $P(X\\setminus E)=I-P(E)$ compute the rank of the complementary projection.", n, r)
		ex := fmt.Sprintf("The complement projection is $I-P(E)$, whose rank is $n-r=%d-%d=%d$.", n, r, ans)
		return mkProblem("pvm_rank_complement", kp, q, fmt.Sprint(ans), ex, map[string]int{"n": n, "r": r})
	default:
		var n, a, b, c int
		for {
			n = limit(4, 30)
			a = limit(1, n-1)
			b = limit(1, n-1)
			c = limit(1, minInt(a, b))
			if a+b-c <= n {
				break
			}
		}
		ans := a + b - c
		q := fmt.Sprintf("In $\\mathbb{C}^n$ with $n=%d$ two Borel sets $E$ and $F$ have spectral projections of ranks $a=%d$ and $b=%d$; their intersection has rank $c=%d$. Compute the rank of $P(E\\cup F)$.", n, a, b, c)
		ex := fmt.Sprintf("For a projection-valued measure the projections commute and $P(E\\cup F)=P(E)+P(F)-P(E\\cap F)$. The rank is $%d+%d-%d=%d$, which is at most $n=%d$.", a, b, c, ans, n)
		return mkProblem("pvm_rank_union_intersection", kp, q, fmt.Sprint(ans), ex, map[string]int{"n": n, "a": a, "b": b, "c": c})
	}
}

// ---- fa.spectral_theory.unbounded_operators ----

func genUnboundedOperators(kp int) generator.Problem {
	switch kp {
	case 1:
		s := limit(1, 10)
		p, qLeg, h := pythagoreanLegs()
		ans := s * h
		q := fmt.Sprintf("In the graph inner product of an unbounded operator $T$, a vector satisfies $\\|x\\|=s p$ and $\\|Tx\\|=s q$ with $s=%d$, $p=%d$ and $q=%d$. Compute the graph norm $\\|x\\|_G=\\sqrt{\\|x\\|^2+\\|Tx\\|^2}$.", s, p, qLeg)
		ex := fmt.Sprintf("The graph norm is $s\\sqrt{p^2+q^2}=%d\\sqrt{%d^2+%d^2}=%d\\cdot %d=%d$.", s, p, qLeg, s, h, ans)
		return mkProblem("uo_graph_norm", kp, q, fmt.Sprint(ans), ex, map[string]int{"s": s, "p": p, "q": qLeg})
	case 2:
		a := limit(1, 25)
		b := limit(1, 25)
		ans := a * b
		q := fmt.Sprintf("Consider the multiplication operator by the function $f(t)=a t$ on $L^2(0,b)$ with $a=%d$ and $b=%d$. Compute its operator norm, which is the essential supremum of $|f|$ on the interval.", a, b)
		ex := fmt.Sprintf("The function $a t$ is increasing and reaches its maximum at $t=%d$, so the essential supremum is $%d\\cdot %d=%d$.", b, a, b, ans)
		return mkProblem("uo_mult_norm_product", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b})
	default:
		k := limit(1, 20)
		n := limit(1, 12)
		ans := 2 * k * n
		q := fmt.Sprintf("Take the direct sum of $k=%d$ copies of the minimal operator $d^n/dx^n$ on an interval with domain $C_c^\\infty$, where $n=%d$. Compute the sum of its deficiency indices.", k, n)
		ex := fmt.Sprintf("Each copy of $d^n/dx^n$ with $n=%d$ has deficiency indices $(%d,%d)$, whose sum is %d. With $k=%d$ copies the total deficiency sum is $%d\\cdot %d=%d$.", n, n, n, 2*n, k, k, 2*n, ans)
		return mkProblem("uo_deficiency_sum", kp, q, fmt.Sprint(ans), ex, map[string]int{"k": k, "n": n})
	}
}

// ---- fa.spectral_theory.stone_theorem ----

func genStoneTheorem(kp int) generator.Problem {
	switch kp {
	case 1:
		t := limit(1, 20)
		g := limit(1, 20)
		ans := t * g
		q := fmt.Sprintf("A strongly continuous unitary group $U(t)=\\exp(i t A)$ has generator $A$. For $t=%d$ and a vector with $\\|A x\\|=%d$ compute the Stone displacement upper bound $|t|\\|A x\\|$ on $\\|U(t)x-x\\|$.", t, g)
		ex := fmt.Sprintf("Integrating the derivative of $U(s)x$ from 0 to $t$ gives $\\|U(%d)x-x\\|\\le |%d|\\|A x\\|=%d\\cdot %d=%d$.", t, t, t, g, ans)
		return mkProblem("stone_displacement_bound", kp, q, fmt.Sprint(ans), ex, map[string]int{"t": t, "g": g})
	case 2:
		lam := limit(-20, 20)
		mu := limit(-20, 20)
		ans := lam + mu
		q := fmt.Sprintf("Two strongly continuous unitary groups have commuting self-adjoint generators $A$ and $B$. On a vector $x$ with $Ax=\\lambda x$ at $\\lambda=%d$ and $Bx=\\mu x$ at $\\mu=%d$, compute the eigenvalue of $A+B$.", lam, mu)
		ex := fmt.Sprintf("The generators commute and act diagonally on a common eigenvector, so $(A+B)x=(\\lambda+\\mu)x=(%d+%d)x=%d x$.", lam, mu, ans)
		return mkProblem("stone_generator_sum", kp, q, fmt.Sprint(ans), ex, map[string]int{"lam": lam, "mu": mu})
	default:
		a := limit(-20, 20)
		b := limit(-20, 20)
		c := limit(-20, 20)
		ans := maxAbs3(a, b, c)
		q := fmt.Sprintf("A self-adjoint generator $A$ of a unitary group has eigenvalues $a=%d$, $b=%d$ and $c=%d$. Compute the norm of $A$, the supremum of the moduli in its spectrum.", a, b, c)
		ex := fmt.Sprintf("Stone's theorem identifies $A$ as self-adjoint, so its norm is the spectral radius: $\\max(|%d|,|%d|,|%d|)=%d$.", a, b, c, ans)
		return mkProblem("stone_generator_norm", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c})
	}
}
