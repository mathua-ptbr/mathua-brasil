package functionalanalysis

import (
	"fmt"
	"math"

	"github.com/chuma-beep/mathua/internal/generator"
)

// ---- fa.compact_fredholm.compact_operators ----

func genCompactOperators(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(1, 20)
		k := limit(1, 20)
		ans := fmt2(float64(a) / float64(k+1))
		q := fmt.Sprintf("A compact diagonal operator on $\\ell^2$ has singular values $a/n$ with $a=%d$. Compute the error of its best rank-$k$ approximation at $k=%d$, rounded to two decimal places.", a, k)
		ex := fmt.Sprintf("The singular values decrease to 0, so the best rank-%d approximation error is the next singular value $a/(k+1)=%d/%d$, which rounds to %s.", k, a, k+1, ans)
		return mkProblem("compact_diag_approx_error", kp, q, ans, ex, map[string]int{"a": a, "k": k})
	case 2:
		a := limit(1, 20)
		n := limit(2, 20)
		ans := fmt2(float64(a) / float64(n*n))
		q := fmt.Sprintf("For the compact diagonal operator with singular values $a/n^2$ and $a=%d$, compute the singular value at index $n=%d$ rounded to two decimal places.", a, n)
		ex := fmt.Sprintf("The $n$-th singular value is $a/n^2=%d/%d^2=%d/%d$, which rounds to %s.", a, n, a, n*n, ans)
		return mkProblem("compact_singular_value", kp, q, ans, ex, map[string]int{"a": a, "n": n})
	default:
		a := limit(1, 15)
		d := limit(3, 35)
		ans := d - 1
		q := fmt.Sprintf("A compact diagonal operator has singular values $a/n$ with $a=%d$. Compute the number of singular values strictly greater than the threshold $a/d$ with $d=%d$.", a, d)
		ex := fmt.Sprintf("The inequality $a/n>a/%d$ is equivalent to $n<%d$. The positive integer indices are $n=1$ through %d, giving %d singular values.", d, d, d-1, ans)
		return mkProblem("compact_eigenvalue_count", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "d": d})
	}
}

// ---- fa.compact_fredholm.finite_rank ----

func genFiniteRank(kp int) generator.Problem {
	switch kp {
	case 1:
		r := limit(1, 20)
		s := limit(1, 20)
		ans := minInt(r, s)
		q := fmt.Sprintf("A finite-rank operator $A$ has rank $r=%d$ and a bounded operator $B$ has rank $s=%d$. Compute the sharp universal upper bound $\\min(r,s)$ on the rank of the product $AB$.", r, s)
		ex := fmt.Sprintf("The image of $AB$ lies in the image of $A$, so $\\operatorname{rank}(AB)\\le \\operatorname{rank}(A)=%d$. The image also lies in the image of $B$ repackaged by $A$, so $\\operatorname{rank}(AB)\\le \\operatorname{rank}(B)=%d$. Hence $\\operatorname{rank}(AB)\\le \\min(%d,%d)=%d$.", r, s, r, s, ans)
		return mkProblem("fr_product_rank_bound", kp, q, fmt.Sprint(ans), ex, map[string]int{"r": r, "s": s})
	case 2:
		n := limit(5, 30)
		r := limit(1, 15)
		s := limit(1, 15)
		ans := minInt(n, r+s)
		q := fmt.Sprintf("On an $n$-dimensional space with $n=%d$, finite-rank operators $A$ and $B$ have ranks $r=%d$ and $s=%d$. Compute the sharp universal upper bound $\\min(n,r+s)$ on $\\operatorname{rank}(A+B)$.", n, r, s)
		ex := fmt.Sprintf("The image of $A+B$ is contained in the sum of the images, whose dimension is at most $r+s=%d$. It also lies in the ambient space of dimension $n=%d$. Therefore $\\operatorname{rank}(A+B)\\le \\min(%d,%d)=%d$.", r+s, n, r+s, n, ans)
		return mkProblem("fr_sum_rank_bound", kp, q, fmt.Sprint(ans), ex, map[string]int{"n": n, "r": r, "s": s})
	default:
		sc := limit(1, 12)
		p, qLeg, h := pythagoreanLegs()
		t := limit(1, 12)
		ans := sc * h * t
		// Ensure the leg values appear explicitly in the stem.
		q := fmt.Sprintf("The rank-one operator $T(x)=\\langle x,u\\rangle v$ has $u=s\\cdot(p,q)$ with scale $s=%d$ and integer leg pair $p=%d$, $q=%d$; $v$ has length $t=%d$. Compute the operator norm of $T$.", sc, p, qLeg, t)
		ex := fmt.Sprintf("For a rank-one operator the operator norm is $\\|u\\|\\cdot\\|v\\|$. Here $\\|u\\|=%d\\sqrt{%d^2+%d^2}=%d\\cdot %d=%d$, so the norm is $%d\\cdot %d=%d$.", sc, p, qLeg, sc, h, sc*h, sc*h, t, ans)
		return mkProblem("fr_rank1_norm", kp, q, fmt.Sprint(ans), ex, map[string]int{"s": sc, "p": p, "q": qLeg, "t": t})
	}
}

// ---- fa.compact_fredholm.riesz_schauder ----

func genRieszSchauder(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(1, 20)
		d := limit(2, 30)
		ans := int(math.Floor(math.Sqrt(float64(a*d)) + 1e-9))
		q := fmt.Sprintf("A compact self-adjoint operator has eigenvalues $a/n^2$ with $a=%d$. Compute the number of eigenvalues with magnitude at least $1/d$ for $d=%d$.", a, d)
		ex := fmt.Sprintf("The condition $a/n^2\\ge 1/%d$ is equivalent to $n^2\\le %d\\cdot %d=%d$. The number of positive integer solutions is $\\lfloor\\sqrt{%d}\\rfloor=%d$.", d, a, d, a*d, a*d, ans)
		return mkProblem("rs_spectrum_threshold_count", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "d": d})
	case 2:
		d := limit(3, 60)
		ans := d * (d + 1)
		q := fmt.Sprintf("A compact operator $K$ has nonzero eigenvalues $1/n$. For $\\lambda=1/d$ with $d=%d$ compute the reciprocal of the distance from $\\lambda$ to the nearest nonzero spectral point.", d)
		ex := fmt.Sprintf("The nearest nonzero eigenvalues to $1/%d$ are $1/(%d-1)$ and $1/(%d+1)$. The closer one is $1/(%d+1)$. The gap is $1/%d-1/(%d+1)=1/(%d\\cdot(%d+1))$, whose reciprocal is $%d\\cdot %d=%d$.", d, d, d, d, d, d+1, d, d, d, d+1, ans)
		return mkProblem("rs_resolvent_gap_reciprocal", kp, q, fmt.Sprint(ans), ex, map[string]int{"d": d})
	default:
		a := limit(1, 10)
		d := limit(1, 18)
		m := a * d
		ans := m * (m + 1) / 2
		q := fmt.Sprintf("A compact self-adjoint operator has eigenvalue $a/n$ with $a=%d$ repeated $n$ times for every positive integer $n$. Compute the total multiplicity of eigenvalues at least $1/d$ for $d=%d$.", a, d)
		ex := fmt.Sprintf("The value $a/n$ is at least $1/%d$ precisely when $n\\le %d\\cdot %d=%d$. Summing the multiplicities $n$ over $n=1$ through %d gives $%d\\cdot %d/2=%d$.", d, a, d, m, m, m, m+1, ans)
		return mkProblem("rs_multiplicity_sum", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "d": d})
	}
}

// ---- fa.compact_fredholm.essential_spectrum ----

func genEssentialSpectrum(kp int) generator.Problem {
	switch kp {
	case 1:
		c := limit(1, 12)
		m := limit(1, 20)
		ans := c * m
		q := fmt.Sprintf("On $\\ell^2$ consider the diagonal operator $A$ with entries $a+c/n$ where $c=%d$. For the point $a$ compute the smallest index $n$ such that $\\|(A-a)e_n\\|\\le 1/m$ with $m=%d$, producing a Weyl sequence for the essential spectrum.", c, m)
		ex := fmt.Sprintf("The vector $e_n$ has $\\|(A-a)e_n\\|=c/n=%d/n$. Requiring $%d/n\\le 1/%d$ is equivalent to $n\\ge %d\\cdot %d=%d$, so the smallest index is %d.", c, c, m, c, m, ans, ans)
		return mkProblem("es_weyl_min_index", kp, q, fmt.Sprint(ans), ex, map[string]int{"c": c, "m": m})
	case 2:
		k := limit(2, 45)
		r := limit(1, k-1)
		ans := k - r
		q := fmt.Sprintf("The essential spectrum of $r$ times the unilateral shift $S$ with $r=%d$ is the circle of radius $r$ in $\\mathbb{C}$. Compute the distance from the real point $k=%d$ to this essential spectrum.", r, k)
		ex := fmt.Sprintf("The distance from the real point %d to the circle of radius %d centered at 0 is $%d-%d=%d$.", k, r, k, r, ans)
		return mkProblem("es_shift_distance", kp, q, fmt.Sprint(ans), ex, map[string]int{"k": k, "r": r})
	default:
		a := limit(1, 12)
		d := limit(1, 20)
		ans := a * d
		q := fmt.Sprintf("A diagonal operator has each value $a/k$ with $a=%d$ repeated infinitely many times for $k=1,2,3$ and so on. Compute the number of points of its essential spectrum that are at least $1/d$ for $d=%d$.", a, d)
		ex := fmt.Sprintf("Infinite multiplicity places every $a/k$ in the essential spectrum. The condition $a/k\\ge 1/%d$ is equivalent to $k\\le %d\\cdot %d=%d$, so there are %d such points.", d, a, d, ans, ans)
		return mkProblem("es_infinite_mult_count", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "d": d})
	}
}

// ---- fa.compact_fredholm.fredholm_operators ----

func genFredholmOperators(kp int) generator.Problem {
	switch kp {
	case 1:
		k := limit(1, 100)
		ans := -k
		q := fmt.Sprintf("The unilateral shift $S$ on $\\ell^2$ is Fredholm of index -1. Compute the Fredholm index of the $k$-th power $S^k$ with $k=%d$.", k)
		ex := fmt.Sprintf("The index is additive under composition, so $\\operatorname{index}(S^k)=k\\operatorname{index}(S)=%d\\cdot(-1)=%d$.", k, ans)
		return mkProblem("fo_shift_power_index", kp, q, fmt.Sprint(ans), ex, map[string]int{"k": k})
	case 2:
		a := limit(0, 40)
		b := limit(0, 40)
		ans := b - a
		q := fmt.Sprintf("On $\\ell^2$ take the direct sum of $a=%d$ copies of the unilateral shift $S$ and $b=%d$ copies of its adjoint $S^*$. Compute the Fredholm index of this direct sum.", a, b)
		ex := fmt.Sprintf("The index of a direct sum is the sum of indices. Since $S$ has index -1 and $S^*$ has index +1, the total is $-%d+%d=%d$.", a, b, ans)
		return mkProblem("fo_direct_sum_index", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b})
	default:
		a := limit(-20, 20)
		b := limit(-20, 20)
		ans := a + b
		q := fmt.Sprintf("Fredholm operators $T$ and $S$ have indices $a=%d$ and $b=%d$. By Atkinson's theorem compute the index of the product $TS$.", a, b)
		ex := fmt.Sprintf("The Fredholm index is additive under composition, so $\\operatorname{index}(TS)=\\operatorname{index}(T)+\\operatorname{index}(S)=%d+%d=%d$.", a, b, ans)
		return mkProblem("fo_product_index", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b})
	}
}

// ---- fa.compact_fredholm.fredholm_index ----

func genFredholmIndex(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(0, 25)
		b := limit(0, 25)
		ans := a - b
		q := fmt.Sprintf("A Fredholm operator has kernel dimension $a=%d$ and cokernel dimension $b=%d$. Compute its Fredholm index $\\dim\\ker - \\dim\\operatorname{coker}$.", a, b)
		ex := fmt.Sprintf("The Fredholm index is $\\dim\\ker - \\dim\\operatorname{coker}=%d-%d=%d$.", a, b, ans)
		return mkProblem("fi_kernel_cokernel", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b})
	case 2:
		m := limit(3, 25)
		n := limit(3, 25)
		r := limit(1, minInt(m, n))
		ans := m - n
		q := fmt.Sprintf("A linear operator $T$ from $V$ to $W$ has $\\dim V=m=%d$, $\\dim W=n=%d$ and rank $r=%d$. Compute its Fredholm index.", m, n, r)
		ex := fmt.Sprintf("The rank-nullity theorem gives $\\dim\\ker T=%d-%d$ and $\\dim\\operatorname{coker} T=%d-%d$. Taking the difference cancels the rank: $(%d-%d)-(%d-%d)=%d-%d=%d$.", m, r, n, r, m, r, n, r, m, n, ans)
		return mkProblem("fi_dims_rank", kp, q, fmt.Sprint(ans), ex, map[string]int{"m": m, "n": n, "r": r})
	default:
		a := limit(2, 25)
		c := limit(-8, a)
		ans := a - c
		q := fmt.Sprintf("A Fredholm operator has kernel dimension $a=%d$ and index $c=%d$. Compute the dimension of its cokernel.", a, c)
		ex := fmt.Sprintf("The index satisfies $\\operatorname{index}=\\dim\\ker - \\dim\\operatorname{coker}$, so $\\dim\\operatorname{coker}=\\dim\\ker - \\operatorname{index}=%d-%d=%d$.", a, c, ans)
		return mkProblem("fi_nullity_corank", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "c": c})
	}
}

// ---- fa.compact_fredholm.hilbert_schmidt ----

func genHilbertSchmidt(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(1, 15)
		b := limit(1, 15)
		c := limit(1, 15)
		ans := a*a + b*b + c*c
		q := fmt.Sprintf("A Hilbert-Schmidt operator has singular values $a=%d$, $b=%d$ and $c=%d$. Compute the square of its Hilbert-Schmidt norm.", a, b, c)
		ex := fmt.Sprintf("The squared Hilbert-Schmidt norm is the sum of squared singular values: $%d^2+%d^2+%d^2=%d$.", a, b, c, ans)
		return mkProblem("hs_diag_sq", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c})
	case 2:
		s := limit(1, 20)
		t := limit(1, 20)
		ans := s * t
		q := fmt.Sprintf("A bounded operator $S$ has norm $\\|S\\|=%d$ and a Hilbert-Schmidt operator $T$ has Hilbert-Schmidt norm %d. Compute the ideal upper bound $\\|S\\|\\cdot\\|T\\|_{HS}$ on $\\|ST\\|_{HS}$.", s, t)
		ex := fmt.Sprintf("The Hilbert-Schmidt norm is a two-sided ideal norm submultiplicative against the operator norm, so $\\|ST\\|_{HS}\\le \\|S\\|\\cdot\\|T\\|_{HS}=%d\\cdot %d=%d$.", s, t, ans)
		return mkProblem("hs_ideal_bound", kp, q, fmt.Sprint(ans), ex, map[string]int{"s": s, "t": t})
	default:
		a := limit(0, 8)
		b := limit(0, 8)
		c := limit(0, 8)
		d := limit(0, 8)
		ans := a*a + b*b + c*c + d*d
		q := fmt.Sprintf("The 2 by 2 matrix $A=\\begin{pmatrix}a&b\\\\c&d\\end{pmatrix}$ has entries $a=%d$, $b=%d$, $c=%d$ and $d=%d$. Compute the square of its Hilbert-Schmidt norm.", a, b, c, d)
		ex := fmt.Sprintf("The squared Hilbert-Schmidt norm of a matrix is the sum of the squares of all entries: $%d^2+%d^2+%d^2+%d^2=%d$.", a, b, c, d, ans)
		return mkProblem("hs_matrix_sq", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c, "d": d})
	}
}

// ---- fa.compact_fredholm.trace_class ----

func genTraceClass(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(1, 20)
		b := limit(1, 20)
		c := limit(1, 20)
		ans := a + b + c
		q := fmt.Sprintf("A trace-class operator has eigenvalues $a=%d$, $b=%d$ and $c=%d$ with no other nonzero spectral values. Compute its trace.", a, b, c)
		ex := fmt.Sprintf("For a trace-class operator the trace is the sum of its eigenvalues: $%d+%d+%d=%d$.", a, b, c, ans)
		return mkProblem("tc_diag_trace_sum", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c})
	case 2:
		k := limit(2, 6)
		m := limit(1, 30)
		a := (k - 1) * m
		ans := a * k / (k - 1)
		q := fmt.Sprintf("A trace-class diagonal operator has singular values $a$, $a/k$, $a/k^2$ and so on with $a=%d$ and $k=%d$. Compute its trace norm, the sum of all singular values.", a, k)
		ex := fmt.Sprintf("The singular values form a geometric series with ratio $1/%d$, so their sum is $a/(1-1/k)=a k/(k-1)=%d\\cdot %d/%d=%d$.", k, a, k, k-1, ans)
		return mkProblem("tc_geometric_trace_norm", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "k": k})
	default:
		a := limit(-10, 10)
		b := limit(-10, 10)
		c := limit(-10, 10)
		d := limit(-10, 10)
		ans := a*c + b*d
		q := fmt.Sprintf("The rank-one operator $T(x)=\\langle x,u\\rangle v$ has $u=(%d,%d)$ and $v=(%d,%d)$. Compute the trace of $T$ as a trace-class operator.", a, b, c, d)
		ex := fmt.Sprintf("The trace of the rank-one operator $u\\otimes v$ is the inner product $\\langle v,u\\rangle=%d\\cdot %d+%d\\cdot %d=%d$.", a, c, b, d, ans)
		return mkProblem("tc_rank1_trace", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c, "d": d})
	}
}

// ---- fa.compact_fredholm.schatten_classes ----

func genSchattenClasses(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(1, 25)
		b := limit(1, 25)
		c := limit(1, 25)
		ans := maxInt(a, maxInt(b, c))
		q := fmt.Sprintf("A Schatten-class operator has singular values $a=%d$, $b=%d$ and $c=%d$. Compute its Schatten infinity norm.", a, b, c)
		ex := fmt.Sprintf("The Schatten infinity norm is the operator norm, the supremum of the singular values: $\\max(%d,%d,%d)=%d$.", a, b, c, ans)
		return mkProblem("sc_op_norm_max", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c})
	case 2:
		s := limit(1, 10)
		p, qLeg, h := pythagoreanLegs()
		ans := s * h
		q := fmt.Sprintf("A diagonal operator has singular values $s p$ and $s q$ with scale $s=%d$ and integer legs $p=%d$ and $q=%d$. Compute its Schatten 2-norm.", s, p, qLeg)
		ex := fmt.Sprintf("The Schatten 2-norm is the square root of the sum of squared singular values: $\\sqrt{(%d\\cdot %d)^2+(%d\\cdot %d)^2}=%d\\sqrt{%d^2+%d^2}=%d\\cdot %d=%d$.", s, p, s, qLeg, s, p, qLeg, s, h, ans)
		return mkProblem("sc_hs_norm", kp, q, fmt.Sprint(ans), ex, map[string]int{"s": s, "p": p, "q": qLeg})
	default:
		p := limit(2, 8)
		m := limit(2, 25)
		ans := fmt2(float64(m*p) / float64(p-1))
		q := fmt.Sprintf("The conjugate exponent of a Schatten $p$-class with $p=%d$ is $q=p/(p-1)$. Compute $q$ times %d rounded to two decimal places.", p, m)
		ex := fmt.Sprintf("With $p=%d$ we have $q=%d/%d$. Multiplying by %d gives $%d\\cdot %d/%d$, which rounds to %s.", p, p, p-1, m, m, p, p-1, ans)
		return mkProblem("sc_dual_exponent", kp, q, ans, ex, map[string]int{"p": p, "m": m})
	}
}

// ---- fa.compact_fredholm.compact_svd ----

func genCompactSVD(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(-20, 20)
		b := limit(-20, 20)
		c := limit(-20, 20)
		ans := maxAbs3(a, b, c)
		q := fmt.Sprintf("A diagonal compact operator has diagonal entries $a=%d$, $b=%d$ and $c=%d$. Compute its largest singular value from the singular value decomposition.", a, b, c)
		ex := fmt.Sprintf("The singular values of a diagonal operator are the absolute values of its diagonal entries. The largest is $\\max(|%d|,|%d|,|%d|)=%d$.", a, b, c, ans)
		return mkProblem("svd_max_singular", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c})
	case 2:
		a := limit(0, 9)
		b := limit(0, 9)
		c := limit(0, 9)
		ans := 0
		for _, v := range []int{a, b, c} {
			if v != 0 {
				ans++
			}
		}
		q := fmt.Sprintf("A diagonal compact operator has diagonal entries $a=%d$, $b=%d$ and $c=%d$. Compute the number of nonzero singular values, which equals the rank.", a, b, c)
		ex := fmt.Sprintf("Counting the nonzero entries among %d, %d and %d gives %d, which is the number of nonzero singular values and the rank.", a, b, c, ans)
		return mkProblem("svd_rank_nonzero", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c})
	default:
		a := limit(-15, 15)
		b := limit(-15, 15)
		c := limit(-15, 15)
		ans := iabs(a) + iabs(b) + iabs(c)
		q := fmt.Sprintf("A diagonal compact operator has diagonal entries $a=%d$, $b=%d$ and $c=%d$. Compute its nuclear norm, the sum of its singular values.", a, b, c)
		ex := fmt.Sprintf("The singular values are the absolute values of the diagonal entries, so the nuclear norm is $|%d|+|%d|+|%d|=%d$.", a, b, c, ans)
		return mkProblem("svd_nuclear_sum", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c})
	}
}
