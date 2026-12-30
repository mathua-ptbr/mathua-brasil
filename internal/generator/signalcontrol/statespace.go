package signalcontrol

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// 41. sigctrl.ss.realizations

func genRealizationsKP1(cid string, kp int) generator.Problem {
	decay := limit(1, 5)
	tT := limit(1, 10)
	x0 := limit(1, 50)
	val := float64(x0) * math.Exp(-float64(decay*tT))
	ans := fmt2(val)
	q := fmt.Sprintf("A scalar state equation is $\\dot{x} = -%d x$ with initial state $x(0) = %d$. Using the matrix exponential $e^{At}$, find $x(%d)$ rounded to 2 decimal places.", decay, x0, tT)
	ex := fmt.Sprintf("Here $A = -%d$, so $e^{At} = e^{-%d t}$. At $t = %d$ the state is $%d e^{-%d} = %s$.", decay, decay, tT, x0, decay*tT, ans)
	return mkProblem(cid, "ss_scalar_decay", kp, q, ans, ex, meta("state units", "state", "continuous state transition x(t) = exp(At) x(0)", "(t, x(t))", "autonomous stable scalar linear system", "larger decay rate drives the state to zero faster"), map[string]string{"a": strconv.Itoa(decay), "T": strconv.Itoa(tT), "x0": strconv.Itoa(x0)})
}

func genRealizationsKP2(cid string, kp int) generator.Problem {
	x0 := limit(1, 50)
	w := limit(1, 10)
	tT := limit(1, 10)
	val := float64(x0) * math.Cos(float64(w*tT))
	ans := fmt2(val)
	q := fmt.Sprintf("A state-space oscillator has $A = \\begin{pmatrix}0 & 1 \\\\ -%d^2 & 0\\end{pmatrix}$ and initial state $x(0) = [%d, 0]^T$. Find the first state component $x_1(%d)$ rounded to 2 decimal places.", w, x0, tT)
	ex := fmt.Sprintf("The matrix exponential of this oscillator is $\\begin{pmatrix}\\cos(%d t) & \\sin(%d t)/%d \\\\ -%d\\sin(%d t) & \\cos(%d t)\\end{pmatrix}$. Thus $x_1(%d) = %d\\cos(%d \\times %d) = %s$.", w, w, w, w, w, w, tT, x0, w, tT, ans)
	return mkProblem(cid, "ss_oscillator_cos", kp, q, ans, ex, meta("state units", "state", "harmonic state matrix rotates the phase plane", "(t, x(t))", "undamped linear oscillator with zero initial velocity", "at t = 0 the value equals the initial position"), map[string]string{"x0": strconv.Itoa(x0), "w": strconv.Itoa(w), "T": strconv.Itoa(tT)})
}

func genRealizationsKP3(cid string, kp int) generator.Problem {
	a := limit(1, 20)
	b := limit(1, 20)
	c := limit(1, 20)
	level := limit(1, 20)
	val := float64(c*b*level) / float64(a)
	ans := fmt2(val)
	q := fmt.Sprintf("A state-space model is $\\dot{x} = -%d x + %d u$ with output $y = %d x$. For a constant input $u = %d$, find the steady-state output rounded to 2 decimal places.", a, b, c, level)
	ex := fmt.Sprintf("Steady state requires $\\dot{x} = 0$, so $x_{ss} = \\frac{%d \\times %d}{%d} = %s$. The output is $y_{ss} = %d x_{ss} = %s$.", b, level, a, fmtClean(float64(b*level)/float64(a)), c, ans)
	return mkProblem(cid, "ss_dc_gain", kp, q, ans, ex, meta("output units", "output amplitude", "constant steady state solves 0 = Ax + Bu", "(t, x(t))", "stable linear state equation with constant input", "zero feedthrough puts all DC output through the state"), map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "u": strconv.Itoa(level)})
}

// 42. sigctrl.ss.similarity_canonical

func genSimilarityKP1(cid string, kp int) generator.Problem {
	a := limit(-10, 15)
	b := limit(-10, 15)
	c := limit(-10, 15)
	d := limit(-10, 15)
	tr := a + d
	det := a*d - b*c
	ans := tr*tr - 2*det
	q := fmt.Sprintf("A $2 \\times 2$ state matrix is $A = \\begin{pmatrix}%d & %d \\\\ %d & %d\\end{pmatrix}$. Find the trace of $A^2$, which is invariant under similarity transformations.", a, b, c, d)
	ex := fmt.Sprintf("For any $2 \\times 2$ matrix, $\\operatorname{tr}(A^2) = (\\operatorname{tr} A)^2 - 2\\det A$. Here $\\operatorname{tr} A = %d$ and $\\det A = %d\\times%d - %d\\times%d = %d$, so $\\operatorname{tr}(A^2) = %d^2 - 2(%d) = %d$.", tr, a, d, b, c, det, tr, det, ans)
	return mkProblem(cid, "sim_trace_a2", kp, q, strconv.Itoa(ans), ex, meta("trace", "dimensionless", "trace of A^2 equals sum of squared eigenvalues", "(state space)", "real 2x2 state matrix under similarity", "a diagonal matrix gives the sum of squared diagonal entries"), map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "d": strconv.Itoa(d)})
}

func genSimilarityKP2(cid string, kp int) generator.Problem {
	a := limit(-10, 15)
	b := limit(-10, 15)
	c := limit(-10, 15)
	d := limit(-10, 15)
	ans := -(a + d)
	q := fmt.Sprintf("A $2 \\times 2$ state matrix is $A = \\begin{pmatrix}%d & %d \\\\ %d & %d\\end{pmatrix}$. Find the coefficient of $s$ in the characteristic polynomial $\\det(sI - A)$.", a, b, c, d)
	ex := fmt.Sprintf("For a $2 \\times 2$ matrix $\\det(sI - A) = s^2 - (\\operatorname{tr} A)s + \\det A$. The coefficient of $s$ is $-(%d + %d) = %d$.", a, d, ans)
	return mkProblem(cid, "sim_char_s_coeff", kp, q, strconv.Itoa(ans), ex, meta("coefficient", "polynomial coefficient", "coefficient of s equals negative trace", "(state space)", "real 2x2 state matrix", "zero trace makes the characteristic polynomial even in s"), map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "d": strconv.Itoa(d)})
}

func genSimilarityKP3(cid string, kp int) generator.Problem {
	a2 := limit(-5, 20)
	a1 := limit(-5, 20)
	a0 := limit(-5, 20)
	ans := -a2
	q := fmt.Sprintf("A third-order controllable canonical realization has characteristic polynomial $s^3 + (%d)s^2 + (%d)s + (%d)$. Its state matrix is the companion matrix with ones on the superdiagonal and negative coefficients in the last row. Find the trace of that state matrix.", a2, a1, a0)
	ex := fmt.Sprintf("The companion matrix has diagonal entries $0$, $0$ and $-(%d)$ because the $s^2$ coefficient enters the last diagonal entry. Hence the trace equals $-(%d) = %d$, matching the invariant negative sum of eigenvalues.", a2, a2, ans)
	return mkProblem(cid, "canon_companion_trace", kp, q, strconv.Itoa(ans), ex, meta("trace", "dimensionless", "companion matrix last row holds negative polynomial coefficients", "(state space)", "monic cubic characteristic polynomial with real coefficients", "the trace always equals negative the quadratic coefficient for any similar realization"), map[string]string{"a2": strconv.Itoa(a2), "a1": strconv.Itoa(a1), "a0": strconv.Itoa(a0)})
}

// 43. sigctrl.ss.controllability

func genControllabilityKP1(cid string, kp int) generator.Problem {
	b1 := pickNonZero(-9, 9)
	b2 := pickNonZero(-9, 9)
	l1 := limit(-5, 5)
	l2 := l1 + limit(1, 8)
	ans := b1 * b2 * (l2 - l1)
	q := fmt.Sprintf("A diagonal two-state system has $A = \\operatorname{diag}(%d, %d)$ and input vector $B = [%d, %d]^T$. Find the determinant of the Kalman controllability matrix $[B\\; AB]$.", l1, l2, b1, b2)
	ex := fmt.Sprintf("Here $AB = [%d \\times %d, %d \\times %d]^T$. The controllability matrix determinant is $%d \\times %d \\times (%d - %d) = %d$.", l1, b1, l2, b2, b1, b2, l2, l1, ans)
	return mkProblem(cid, "ctl_diag_det", kp, q, strconv.Itoa(ans), ex, meta("determinant", "dimensionless", "controllability matrix columns are B, AB", "(state space)", "diagonal system with distinct eigenvalues and nonzero input entries", "a zero input entry makes the determinant vanish and loses a mode"), map[string]string{"b1": strconv.Itoa(b1), "b2": strconv.Itoa(b2), "l1": strconv.Itoa(l1), "l2": strconv.Itoa(l2)})
}

func genControllabilityKP2(cid string, kp int) generator.Problem {
	a := limit(1, 20)
	b := limit(1, 20)
	val := float64(b*b) / float64(2*a)
	ans := fmt2(val)
	q := fmt.Sprintf("A scalar state system has $A = -%d$ and $B = %d$. Find the infinite-horizon controllability Gramian $W_c = \\int_0^{\\infty}e^{At}B^2e^{At}\\,dt$ rounded to 2 decimal places.", a, b)
	ex := fmt.Sprintf("Since $e^{At} = e^{-%d t}$, $W_c = \\int_0^{\\infty}%d^2 e^{-%d t}\\,dt = \\frac{%d}{%d} = %s$.", a, b, 2*a, b*b, 2*a, ans)
	return mkProblem(cid, "ctl_gramian_scalar", kp, q, ans, ex, meta("state^2*time", "gramian", "Gramian measures minimum control energy", "(state space)", "stable scalar continuous system", "larger input gain increases the Gramian quadratically"), map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b)})
}

func genControllabilityKP3(cid string, kp int) generator.Problem {
	a := limit(-5, 8)
	b := limit(-5, 8)
	c := limit(-5, 8)
	p := pickNonZero(-6, 8)
	ans := p * (b - a - c*p)
	q := fmt.Sprintf("A two-state system has $A = \\begin{pmatrix}%d & %d \\\\ 0 & %d\\end{pmatrix}$ and $B = [1, %d]^T$. Find the determinant of the Kalman controllability matrix $[B\\; AB]$ for the rank test.", a, c, b, p)
	ex := fmt.Sprintf("Here $AB = [%d + (%d)(%d), %d \\times %d]^T$. The determinant is $1 \\times (%d)(%d) - (%d)(%d + (%d)(%d)) = %d$.", a, c, p, b, p, b, p, p, a, c, p, ans)
	return mkProblem(cid, "ctl_triangular_det", kp, q, strconv.Itoa(ans), ex, meta("determinant", "dimensionless", "controllability matrix is [B, AB]", "(state space)", "upper triangular state matrix with input vector [1, p]^T", "a zero determinant means the pair fails the rank test"), map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "p": strconv.Itoa(p)})
}

// 44. sigctrl.ss.observability

func genObservabilityKP1(cid string, kp int) generator.Problem {
	c1 := pickNonZero(-9, 9)
	c2 := pickNonZero(-9, 9)
	l1 := limit(-5, 5)
	l2 := l1 + limit(1, 8)
	ans := c1 * c2 * (l2 - l1)
	q := fmt.Sprintf("A diagonal two-state system has $A = \\operatorname{diag}(%d, %d)$ and output row $C = [%d, %d]$. Find the determinant of the observability matrix $[C; CA]$ used in the observability rank test.", l1, l2, c1, c2)
	ex := fmt.Sprintf("The two rows of the observability matrix are $[%d, %d]$ and $[%d \\times %d, %d \\times %d]$. Its determinant is $%d \\times %d \\times (%d - %d) = %d$.", c1, c2, c1, l1, c2, l2, c1, c2, l2, l1, ans)
	return mkProblem(cid, "obs_diag_det", kp, q, strconv.Itoa(ans), ex, meta("determinant", "dimensionless", "observability matrix rows are C and CA", "(state space)", "diagonal system with distinct eigenvalues and nonzero output entries", "a zero output entry makes a mode unobservable"), map[string]string{"c1": strconv.Itoa(c1), "c2": strconv.Itoa(c2), "l1": strconv.Itoa(l1), "l2": strconv.Itoa(l2)})
}

func genObservabilityKP2(cid string, kp int) generator.Problem {
	a := limit(1, 20)
	c := limit(1, 20)
	val := float64(c*c) / float64(2*a)
	ans := fmt2(val)
	q := fmt.Sprintf("A scalar state system has $A = -%d$ and output $y = %d x$. Find the observability Gramian $W_o = \\int_0^{\\infty}e^{A^T t}C^T C e^{At}\\,dt$ rounded to 2 decimal places.", a, c)
	ex := fmt.Sprintf("With $A = -%d$ and $C = %d$, the integrand is $%d^2 e^{-%d t}$. Integrating gives $\\frac{%d}{%d} = %s$.", a, c, c, 2*a, c*c, 2*a, ans)
	return mkProblem(cid, "obs_gramian_scalar", kp, q, ans, ex, meta("state^2*time", "gramian", "observability Gramian is dual to the controllability Gramian", "(state space)", "stable scalar continuous system", "stronger output gain improves observability quadratically"), map[string]string{"a": strconv.Itoa(a), "c": strconv.Itoa(c)})
}

func genObservabilityKP3(cid string, kp int) generator.Problem {
	a := limit(-5, 8)
	b := limit(-5, 8)
	c := limit(-5, 8)
	p := limit(-5, 8)
	qval := pickNonZero(-6, 8)
	ans := qval * (p*(b-a) - qval*c)
	q := fmt.Sprintf("A two-state system has $A = \\begin{pmatrix}%d & 0 \\\\ %d & %d\\end{pmatrix}$ and output row $C = [%d, %d]$. Find the determinant of the observability matrix $[C; CA]$ for the observability rank test.", a, c, b, p, qval)
	ex := fmt.Sprintf("Here $CA = [%d \\times %d + %d \\times %d, %d \\times %d]$. The determinant of the two-row observability matrix is $%d \\times %d \\times (%d - %d) - %d \\times %d \\times %d = %d$.", p, a, qval, c, qval, b, p, qval, b, a, qval, qval, c, ans)
	return mkProblem(cid, "obs_triangular_det", kp, q, strconv.Itoa(ans), ex, meta("determinant", "dimensionless", "observability matrix stacks C and CA", "(state space)", "lower triangular state matrix with two output weights", "zero determinant means an unobservable mode exists"), map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "p": strconv.Itoa(p), "q": strconv.Itoa(qval)})
}

// 45. sigctrl.ss.kalman_decomp

func genKalmanDecompKP1(cid string, kp int) generator.Problem {
	a := limit(1, 10)
	b := a + limit(1, 10)
	m := limit(1, 4)
	k := m + limit(1, 4)
	l := limit(1, 4)
	ans := k - m + l
	q := fmt.Sprintf("A transfer function has the factored form $H(s) = \\frac{(s + %d)^%d}{(s + %d)^%d(s + %d)^%d}$ with distinct positive numbers %d and %d. After cancelling common factors, find the order of a minimal realization.", a, m, a, k, b, l, a, b)
	ex := fmt.Sprintf("The common factor $(s + %d)$ cancels to leave $(s + %d)^{%d}$ in the denominator plus $(s + %d)^{%d}$. The minimal order is $(%d - %d) + %d = %d$.", a, a, k-m, b, l, k, m, l, ans)
	return mkProblem(cid, "kd_pole_cancel_order", kp, q, strconv.Itoa(ans), ex, meta("states", "order", "minimal order counts uncancelled denominator factors", "(s, H(s))", "scalar rational transfer function with repeated real factors", "all cancellable factors removed yields the McMillan degree"), map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "m": strconv.Itoa(m), "k": strconv.Itoa(k), "l": strconv.Itoa(l)})
}

func genKalmanDecompKP2(cid string, kp int) generator.Problem {
	n := limit(2, 12)
	r := limit(1, n-1)
	ans := n - r
	q := fmt.Sprintf("A linear system has state dimension $n = %d$ and observability matrix rank $r = %d$. Find the dimension of the unobservable subspace in its Kalman decomposition.", n, r)
	ex := fmt.Sprintf("The observability matrix maps the state space to output history. Its kernel has dimension $n - r = %d - %d = %d$, which is the unobservable subspace.", n, r, ans)
	return mkProblem(cid, "kd_unobs_dim", kp, q, strconv.Itoa(ans), ex, meta("states", "count", "unobservable subspace is the nullspace of the observability matrix", "(state space)", "finite-dimensional linear system with state dimension n", "full observability rank r = n leaves zero unobservable states"), map[string]string{"n": strconv.Itoa(n), "r": strconv.Itoa(r)})
}

func genKalmanDecompKP3(cid string, kp int) generator.Problem {
	b1 := limit(-3, 3)
	b2 := limit(-3, 3)
	b3 := limit(-3, 3)
	b4 := limit(-3, 3)
	c1 := limit(-3, 3)
	c2 := limit(-3, 3)
	c3 := limit(-3, 3)
	c4 := limit(-3, 3)
	count := 0
	if b1 != 0 && c1 != 0 {
		count++
	}
	if b2 != 0 && c2 != 0 {
		count++
	}
	if b3 != 0 && c3 != 0 {
		count++
	}
	if b4 != 0 && c4 != 0 {
		count++
	}
	q := fmt.Sprintf("A diagonal four-state realization has $A = \\operatorname{diag}(-1, -2, -3, -4)$, input vector $B = [%d, %d, %d, %d]^T$ and output row $C = [%d, %d, %d, %d]$. Find the order of its minimal realization.", b1, b2, b3, b4, c1, c2, c3, c4)
	ex := fmt.Sprintf("Each diagonal mode $i$ appears in the transfer function only when both $b_i$ and $c_i$ are nonzero. Modes 1 through 4 have products %d, %d, %d and %d, so the minimal order is %d.", b1*c1, b2*c2, b3*c3, b4*c4, count)
	return mkProblem(cid, "kd_diag_minimal_modes", kp, q, strconv.Itoa(count), ex, meta("states", "order", "minimal order counts controllable and observable modes", "(state space)", "diagonal distinct-pole realization with scalar input and output", "a mode with zero input or zero output disappears from the transfer function"), map[string]string{"b1": strconv.Itoa(b1), "b2": strconv.Itoa(b2), "b3": strconv.Itoa(b3), "b4": strconv.Itoa(b4), "c1": strconv.Itoa(c1), "c2": strconv.Itoa(c2), "c3": strconv.Itoa(c3), "c4": strconv.Itoa(c4)})
}

// 46. sigctrl.ss.pole_placement

func genPolePlacementKP1(cid string, kp int) generator.Problem {
	a := limit(1, 15)
	b := limit(1, 10)
	p := a + limit(1, 15)
	val := float64(p-a) / float64(b)
	ans := fmt2(val)
	q := fmt.Sprintf("A scalar state system is $\\dot{x} = -%d x + %d u$ with state feedback $u = -k x$. Find the feedback gain $k$ that places the closed-loop pole at $s = -%d$ rounded to 2 decimal places.", a, b, p)
	ex := fmt.Sprintf("The closed-loop pole satisfies $-(%d + %d k) = -%d$. Solving gives $k = \\frac{%d - %d}{%d} = %s$.", a, b, p, p, a, b, ans)
	return mkProblem(cid, "pp_scalar_gain", kp, q, ans, ex, meta("gain", "input/state", "state feedback uses u = -k x", "(t, x(t))", "controllable scalar continuous system", "pole placement requires a nonzero input gain b"), map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "p": strconv.Itoa(p)})
}

func genPolePlacementKP2(cid string, kp int) generator.Problem {
	a0 := limit(1, 20)
	a1 := limit(1, 20)
	p1 := limit(1, 10)
	p2 := limit(1, 10)
	ans := p1*p2 - a0
	q := fmt.Sprintf("A controllable canonical system has $A = \\begin{pmatrix}0 & 1 \\\\ -%d & -%d\\end{pmatrix}$ and $B = [0, 1]^T$. State feedback $u = -k_1 x_1 - k_2 x_2$ must place the closed-loop poles at $s = -%d$ and $s = -%d$. Find $k_1$.", a0, a1, p1, p2)
	ex := fmt.Sprintf("The desired characteristic polynomial is $(s + %d)(s + %d) = s^2 + %ds + %d$. Matching the constant term to $%d + k_1$ gives $k_1 = %d - %d = %d$.", p1, p2, p1+p2, p1*p2, a0, p1*p2, a0, ans)
	return mkProblem(cid, "pp_companion_k1", kp, q, strconv.Itoa(ans), ex, meta("gain", "input/state", "state feedback subtracts K from the companion last row", "(state space)", "controllable companion pair with desired real stable poles", "setting desired poles to the open-loop values returns k1 and k2 to zero"), map[string]string{"a0": strconv.Itoa(a0), "a1": strconv.Itoa(a1), "p1": strconv.Itoa(p1), "p2": strconv.Itoa(p2)})
}

func genPolePlacementKP3(cid string, kp int) generator.Problem {
	a0 := limit(1, 20)
	a1 := limit(1, 20)
	p1 := limit(1, 10)
	p2 := limit(1, 10)
	ans := p1 + p2 - a1
	q := fmt.Sprintf("A controllable canonical system has $A = \\begin{pmatrix}0 & 1 \\\\ -%d & -%d\\end{pmatrix}$ and $B = [0, 1]^T$. State feedback $u = -k_1 x_1 - k_2 x_2$ must place the closed-loop poles at $s = -%d$ and $s = -%d$. Find $k_2$.", a0, a1, p1, p2)
	ex := fmt.Sprintf("The desired characteristic polynomial is $s^2 + %ds + %d$. Matching the linear coefficient to $%d + k_2$ gives $k_2 = %d - %d = %d$.", p1+p2, p1*p2, a1, p1+p2, a1, ans)
	return mkProblem(cid, "pp_companion_k2", kp, q, strconv.Itoa(ans), ex, meta("gain", "input/state", "state feedback shifts the companion matrix trace by k2", "(state space)", "controllable companion pair with desired real stable poles", "a larger desired decay sum increases k2"), map[string]string{"a0": strconv.Itoa(a0), "a1": strconv.Itoa(a1), "p1": strconv.Itoa(p1), "p2": strconv.Itoa(p2)})
}

// 47. sigctrl.ss.luenberger_observer

func genLuenbergerKP1(cid string, kp int) generator.Problem {
	a := limit(1, 15)
	c := limit(1, 10)
	p := a + limit(1, 15)
	val := float64(p-a) / float64(c)
	ans := fmt2(val)
	q := fmt.Sprintf("A scalar plant has $\\dot{x} = -%d x + b u$ and measurement $y = %d x$. A Luenberger observer uses gain $L = l$. Find $l$ so the estimation-error pole is at $s = -%d$ rounded to 2 decimal places.", a, c, p)
	ex := fmt.Sprintf("The error dynamics have rate $-(%d + %d l)$. Setting $%d + %d l = %d$ gives $l = \\frac{%d - %d}{%d} = %s$.", a, c, a, c, p, p, a, c, ans)
	return mkProblem(cid, "obs_scalar_gain", kp, q, ans, ex, meta("gain", "observer correction", "error dynamics are A - LC", "(state space)", "observable scalar plant with nonzero output gain", "a faster error pole requires a larger observer gain"), map[string]string{"a": strconv.Itoa(a), "c": strconv.Itoa(c), "p": strconv.Itoa(p)})
}

func genLuenbergerKP2(cid string, kp int) generator.Problem {
	e0 := limit(1, 50)
	lam := limit(1, 6)
	tT := limit(1, 6)
	val := float64(e0) * math.Exp(-float64(lam*tT))
	ans := fmt2(val)
	q := fmt.Sprintf("A Luenberger observer has initial estimation error %d and error decay rate %d per second. Find the error magnitude at time %d s rounded to 2 decimal places.", e0, lam, tT)
	ex := fmt.Sprintf("The estimation error evolves as $e(t) = %d e^{-%d t}$. At $t = %d$ s this gives $%d e^{-%d} = %s$.", e0, lam, tT, e0, lam*tT, ans)
	return mkProblem(cid, "obs_error_decay", kp, q, ans, ex, meta("state units", "estimation error", "observer error decays exponentially when A - LC is stable", "(t, e(t))", "stable observer error dynamics with decoupled scalar rate", "faster decay reduces the error toward zero sooner"), map[string]string{"e0": strconv.Itoa(e0), "lam": strconv.Itoa(lam), "T": strconv.Itoa(tT)})
}

func genLuenbergerKP3(cid string, kp int) generator.Problem {
	a0 := limit(1, 15)
	a1 := limit(1, 15)
	p1 := limit(1, 10)
	p2 := limit(1, 10)
	l1 := p1 + p2 - a1
	ans := p1*p2 - a0 - l1*a1
	q := fmt.Sprintf("A companion plant has $A = \\begin{pmatrix}0 & 1 \\\\ -%d & -%d\\end{pmatrix}$ and $C = [1, 0]$. A Luenberger observer with gain $L = [l_1, l_2]^T$ must place the error poles at $s = -%d$ and $s = -%d$. Find $l_2$.", a0, a1, p1, p2)
	ex := fmt.Sprintf("The error characteristic polynomial is $s^2 + (%d + l_1)s + l_1 \\times %d + %d + l_2$. Matching gives $l_1 = %d + %d - %d = %d$, then $l_2 = %d \\times %d - %d - %d \\times %d = %d$.", a1, a1, a0, p1, p2, a1, l1, p1, p2, a0, l1, a1, ans)
	return mkProblem(cid, "obs_companion_l2", kp, q, strconv.Itoa(ans), ex, meta("gain", "observer correction", "observer gain places poles of A - LC", "(state space)", "observable companion plant with measurement at first state", "an observer with poles at plant poles reduces the correction to zero"), map[string]string{"a0": strconv.Itoa(a0), "a1": strconv.Itoa(a1), "p1": strconv.Itoa(p1), "p2": strconv.Itoa(p2)})
}

// 48. sigctrl.ss.separation_principle

func genSeparationKP1(cid string, kp int) generator.Problem {
	p1 := limit(1, 15)
	p2 := limit(1, 15)
	q1 := limit(1, 15)
	q2 := limit(1, 15)
	ans := -(p1 + p2 + q1 + q2)
	q := fmt.Sprintf("By the separation principle, state feedback places controller poles at $s = -%d$ and $s = -%d$ while an observer places estimation-error poles at $s = -%d$ and $s = -%d$. Find the sum of all four closed-loop eigenvalues.", p1, p2, q1, q2)
	ex := fmt.Sprintf("The combined characteristic polynomial is the product $(s + %d)(s + %d)(s + %d)(s + %d)$. Its eigenvalues are $- %d$, $- %d$, $- %d$ and $- %d$, whose sum is $%d$.", p1, p2, q1, q2, p1, p2, q1, q2, ans)
	return mkProblem(cid, "sep_pole_sum", kp, q, strconv.Itoa(ans), ex, meta("eigenvalue sum", "1/s", "eigenvalues are the negatives of the listed decay rates", "(state space)", "controller and observer designed independently for the same plant", "the combined spectrum is the union of controller and observer spectra"), map[string]string{"p1": strconv.Itoa(p1), "p2": strconv.Itoa(p2), "q1": strconv.Itoa(q1), "q2": strconv.Itoa(q2)})
}

func genSeparationKP2(cid string, kp int) generator.Problem {
	p1 := limit(1, 15)
	p2 := limit(1, 15)
	q1 := limit(1, 15)
	q2 := limit(1, 15)
	minRate := p1
	if p2 < minRate {
		minRate = p2
	}
	if q1 < minRate {
		minRate = q1
	}
	if q2 < minRate {
		minRate = q2
	}
	q := fmt.Sprintf("An output-feedback controller places state-feedback poles at $s = -%d$ and $s = -%d$ and observer poles at $s = -%d$ and $s = -%d$. Find the smallest distance in 1/s from any combined closed-loop eigenvalue to the imaginary axis.", p1, p2, q1, q2)
	ex := fmt.Sprintf("The combined poles are the union of the two sets by the separation principle. The smallest decay rate among %d, %d, %d and %d is %d, giving distance %d from the imaginary axis.", p1, p2, q1, q2, minRate, minRate)
	return mkProblem(cid, "sep_margin_min", kp, q, strconv.Itoa(minRate), ex, meta("1/s", "decay rate", "distance to imaginary axis is the least pole magnitude", "(state space)", "stable controller and observer spectra designed separately", "the slowest pole determines the asymptotic settling rate"), map[string]string{"p1": strconv.Itoa(p1), "p2": strconv.Itoa(p2), "q1": strconv.Itoa(q1), "q2": strconv.Itoa(q2)})
}

func genSeparationKP3(cid string, kp int) generator.Problem {
	p1 := limit(1, 15)
	p2 := limit(1, 15)
	q1 := limit(1, 15)
	q2 := limit(1, 15)
	ans := p1 * p2 * q1 * q2
	q := fmt.Sprintf("An output-feedback system combines state-feedback poles at $s = -%d$ and $s = -%d$ with observer poles at $s = -%d$ and $s = -%d$. Find the constant term of the combined fourth-order characteristic polynomial.", p1, p2, q1, q2)
	ex := fmt.Sprintf("The combined polynomial is $(s + %d)(s + %d)(s + %d)(s + %d)$. Its constant term is the product $%d \\times %d \\times %d \\times %d = %d$.", p1, p2, q1, q2, p1, p2, q1, q2, ans)
	return mkProblem(cid, "sep_char_constant", kp, q, strconv.Itoa(ans), ex, meta("constant term", "1/s^4", "constant term equals product of pole magnitudes", "(state space)", "output feedback with independently placed controller and observer poles", "all poles on the imaginary axis makes the constant term zero"), map[string]string{"p1": strconv.Itoa(p1), "p2": strconv.Itoa(p2), "q1": strconv.Itoa(q1), "q2": strconv.Itoa(q2)})
}

// 49. sigctrl.ss.lyapunov_control

func genLyapunovKP1(cid string, kp int) generator.Problem {
	a := limit(1, 20)
	q := limit(1, 30)
	val := float64(q) / float64(2*a)
	ans := fmt2(val)
	qstr := fmt.Sprintf("A scalar stable system has $A = -%d$. Solve the continuous Lyapunov equation $A^T P + P A = -Q$ for $P$ when $Q = %d > 0$, rounded to 2 decimal places.", a, q)
	ex := fmt.Sprintf("With scalar quantities, $-2 \\times %d P = -%d$, so $P = \\frac{%d}{2 \\times %d} = %s$.", a, q, q, a, ans)
	return mkProblem(cid, "lyap_scalar_p", kp, qstr, ans, ex, meta("solution matrix", "state^2", "positive definite P certifies asymptotic stability", "(state space)", "stable scalar continuous system with positive Q", "larger Q or weaker damping increases the Lyapunov solution P"), map[string]string{"a": strconv.Itoa(a), "q": strconv.Itoa(q)})
}

func genLyapunovKP2(cid string, kp int) generator.Problem {
	a := limit(1, 15)
	b := limit(1, 15)
	q1 := limit(1, 20)
	q2 := limit(1, 20)
	val := float64(q1)/float64(2*a) + float64(q2)/float64(2*b)
	ans := fmt2(val)
	q := fmt.Sprintf("A diagonal stable system has $A = \\operatorname{diag}(-%d, -%d)$ and $Q = \\operatorname{diag}(%d, %d)$ in $A^T P + P A = -Q$. Find the trace of the symmetric solution matrix $P$ rounded to 2 decimal places.", a, b, q1, q2)
	ex := fmt.Sprintf("The diagonal entries solve $P_{11} = \\frac{%d}{2 \\times %d}$ and $P_{22} = \\frac{%d}{2 \\times %d}$. Their sum is $%s$.", q1, a, q2, b, ans)
	return mkProblem(cid, "lyap_diag_trace", kp, q, ans, ex, meta("solution matrix", "state^2", "P is symmetric and positive definite for stable diagonal A", "(state space)", "decoupled stable two-state system with diagonal Q", "a mode with zero weight q leaves its diagonal entry zero"), map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "q1": strconv.Itoa(q1), "q2": strconv.Itoa(q2)})
}

func genLyapunovKP3(cid string, kp int) generator.Problem {
	anum := limit(1, 9)
	a := float64(anum) / 10.0
	aStr := fmtClean(a)
	q := limit(1, 40)
	val := float64(q) / (1.0 - a*a)
	ans := fmt2(val)
	qstr := fmt.Sprintf("A scalar discrete-time system has $A = %s$ with $|A| < 1$. Solve the discrete Lyapunov equation $A P A^T - P = -Q$ for $P$ when $Q = %d > 0$, rounded to 2 decimal places.", aStr, q)
	ex := fmt.Sprintf("The scalar equation gives $(%s^2 - 1)P = -%d$, so $P = \\frac{%d}{1 - %s^2} = %s$.", aStr, q, q, aStr, ans)
	return mkProblem(cid, "lyap_discrete_p", kp, qstr, ans, ex, meta("solution matrix", "state^2", "discrete Lyapunov equation uses A P A^T - P = -Q", "(state space)", "stable discrete-time scalar system with |A| < 1", "A approaching one makes the solution P diverge"), map[string]string{"a": aStr, "q": strconv.Itoa(q)})
}

// 50. sigctrl.ss.kalman_hinf

func genKalmanHinfKP1(cid string, kp int) generator.Problem {
	a := limit(1, 10)
	b := limit(1, 10)
	q := limit(1, 20)
	r := limit(1, 20)
	val := (float64(r) / float64(b*b)) * (-float64(a) + math.Sqrt(float64(a*a)+float64(b*b*q)/float64(r)))
	ans := fmt2(val)
	qstr := fmt.Sprintf("A scalar continuous-time LQR problem has $A = -%d$, $B = %d$, state weight $Q = %d$ and control weight $R = %d$. Solve the scalar algebraic Riccati equation $-2 \\times %d P - \\frac{%d^2}{%d}P^2 + %d = 0$ for its positive solution $P$ rounded to 2 decimal places.", a, b, q, r, a, b, r, q)
	ex := fmt.Sprintf("The positive root is $P = \\frac{R}{B^2}\\left(-A + \\sqrt{A^2 + \\frac{B^2 Q}{R}}\\right) = \\frac{%d}{%d}\\left(%d + \\sqrt{%d + \\frac{%d \\times %d}{%d}}\\right) = %s$.", r, b*b, a, a*a, b*b, q, r, ans)
	return mkProblem(cid, "hinf_care_scalar", kp, qstr, ans, ex, meta("Riccati solution", "cost-to-go weight", "positive stabilizing solution of the algebraic Riccati equation", "(state space)", "scalar LQR with positive state and control weights", "increasing control weight R lowers the Riccati solution"), map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "q": strconv.Itoa(q), "r": strconv.Itoa(r)})
}

func genKalmanHinfKP2(cid string, kp int) generator.Problem {
	a := limit(1, 10)
	c := limit(1, 10)
	q := limit(1, 20)
	r := limit(1, 20)
	val := (float64(r) / float64(c*c)) * (-float64(a) + math.Sqrt(float64(a*a)+float64(c*c*q)/float64(r)))
	ans := fmt2(val)
	qstr := fmt.Sprintf("A scalar continuous-time Kalman-Bucy filter has plant $A = -%d$, measurement gain $C = %d$, process-noise intensity $Q = %d$ and measurement-noise intensity $R = %d$. Solve the steady-state Riccati equation $-2 \\times %d P - \\frac{%d^2}{%d}P^2 + %d = 0$ for the estimation-error variance $P$ rounded to 2 decimal places.", a, c, q, r, a, c, r, q)
	ex := fmt.Sprintf("The positive steady-state variance is $P = \\frac{R}{C^2}\\left(-A + \\sqrt{A^2 + \\frac{C^2 Q}{R}}\\right) = \\frac{%d}{%d}\\left(%d + \\sqrt{%d + \\frac{%d \\times %d}{%d}}\\right) = %s$.", r, c*c, a, a*a, c*c, q, r, ans)
	return mkProblem(cid, "hinf_kalman_var", kp, qstr, ans, ex, meta("variance", "state^2", "steady-state estimation error variance solves the filter Riccati equation", "(state space)", "linear Gaussian plant with white process and measurement noise", "lower measurement noise R lowers the error variance"), map[string]string{"a": strconv.Itoa(a), "c": strconv.Itoa(c), "q": strconv.Itoa(q), "r": strconv.Itoa(r)})
}

func genKalmanHinfKP3(cid string, kp int) generator.Problem {
	ms10 := limit(11, 50)
	ms := float64(ms10) / 10.0
	msStr := fmtClean(ms)
	val := 1.0 / ms
	ans := fmt2(val)
	q := fmt.Sprintf("A feedback loop has peak sensitivity magnitude $M_s = %s$. By the small-gain robustness condition, find the largest multiplicative uncertainty norm that guarantees robust stability, rounded to 2 decimal places.", msStr)
	ex := fmt.Sprintf("Robust stability requires the uncertainty norm to stay below $1/M_s$, so the bound is $1/%s = %s$.", msStr, ans)
	return mkProblem(cid, "hinf_uncertainty_limit", kp, q, ans, ex, meta("gain", "dimensionless", "small-gain theorem bounds uncertainty by reciprocal of closed-loop gain", "(omega, M_s)", "stable nominal loop with bounded peak sensitivity", "a larger peak sensitivity permits less model uncertainty"), map[string]string{"Ms": msStr})
}
