package functionalanalysis

import (
	"fmt"

	"github.com/chuma-beep/mathua/internal/generator"
)

// ---- fa.topological_vs.locally_convex ----

func genLocallyConvex(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(1, 9)
		b := limit(1, 9)
		u := limit(-12, 12)
		v := limit(-12, 12)
		ans := maxInt(iabs(u), iabs(v))
		q := fmt.Sprintf("In $\\mathbb{R}^2$ with the box seminorm $p(x,y)=\\max(|x|/a,|y|/b)$, where $a=%d$ and $b=%d$, evaluate the Minkowski functional of the unit box at $(x,y)=(%d,%d)$ in scaled coordinates $(x,y)=(a\\cdot %d,b\\cdot %d)$. Compute the gauge value.", a, b, a*u, b*v, u, v)
		ex := fmt.Sprintf("The Minkowski functional of the box $|x|\\le %d$ and $|y|\\le %d$ is $p(x,y)=\\max(|x|/%d,|y|/%d)$. At $(%d,%d)$ this is $\\max(%d,%d)=%d$.", a, b, a, b, a*u, b*v, iabs(u), iabs(v), ans)
		return mkProblem("lc_box_gauge", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "u": u, "v": v})
	case 2:
		a := limit(1, 8)
		b := limit(1, 8)
		p, q, h := pythagoreanLegs()
		ans := h
		x := a * p
		y := b * q
		qq := fmt.Sprintf("For the ellipsoidal unit ball $x^2/a^2+y^2/b^2\\le 1$ with semi-axes $a=%d$ and $b=%d$, compute the Minkowski functional at the point $(x,y)=(a\\cdot %d,b\\cdot %d)$, which equals $(%d,%d)$.", a, b, p, q, x, y)
		ex := fmt.Sprintf("The gauge of the ellipsoid is $\\sqrt{x^2/a^2+y^2/b^2}$. Substituting $x=%d$ and $y=%d$ gives $\\sqrt{%d^2+%d^2}=%d$.", x, y, p, q, ans)
		return mkProblem("lc_ellipse_gauge", kp, qq, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "p": p, "q": q})
	default:
		a := limit(1, 9)
		b := limit(1, 9)
		u := limit(-12, 12)
		v := limit(-12, 12)
		ans := iabs(u) + iabs(v)
		q := fmt.Sprintf("For the weighted diamond $|x|/a+|y|/b\\le 1$ with $a=%d$ and $b=%d$, compute the Minkowski functional at the scaled point $(x,y)=(a\\cdot u,b\\cdot v)$ with $u=%d$ and $v=%d$, namely $(%d,%d)$.", a, b, u, v, a*u, b*v)
		ex := fmt.Sprintf("The gauge of the weighted diamond is $|x|/%d+|y|/%d$. At the scaled point this becomes $|%d|+|%d|=%d$.", a, b, u, v, ans)
		return mkProblem("lc_diamond_gauge", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "u": u, "v": v})
	}
}

// ---- fa.topological_vs.seminorms ----

func genSeminorms(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(2, 9)
		u := limit(-10, 10)
		v := limit(-12, 12)
		raw := a*u - v
		ans := iabs(raw)
		q := fmt.Sprintf("The function $p(x,y)=|a x-y|$ on $\\mathbb{R}^2$ is a seminorm when $a=%d$. Evaluate $p$ at the point $(x,y)=(%d,%d)$.", a, u, v)
		ex := fmt.Sprintf("Compute $a x-y = %d\\cdot %d-%d = %d$, so $p=|%d|=%d$.", a, u, v, raw, raw, ans)
		return mkProblem("sem_linear_eval", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "u": u, "v": v})
	case 2:
		a := limit(1, 9)
		b := limit(1, 9)
		u := limit(-10, 10)
		v := limit(-10, 10)
		ans := maxInt(iabs(u), iabs(v))
		q := fmt.Sprintf("A seminorm on $\\mathbb{R}^2$ is the gauge $p(x,y)=\\max(|x|/a,|y|/b)$ of the weighted box with $a=%d$ and $b=%d$. Evaluate it at the scaled point $(x,y)=(a\\cdot u,b\\cdot v)$ with $u=%d$ and $v=%d$, namely $(%d,%d)$.", a, b, u, v, a*u, b*v)
		ex := fmt.Sprintf("Substitute the scaled coordinates: $|x|/%d=|%d|$ and $|y|/%d=|%d|$. Their maximum is %d.", a, u, b, v, ans)
		return mkProblem("sem_weighted_box_gauge", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "u": u, "v": v})
	default:
		a := limit(2, 8)
		b := limit(2, 8)
		u := limit(-12, 12)
		v := limit(-12, 12)
		ans := a*iabs(u) + b*iabs(v)
		q := fmt.Sprintf("On $\\mathbb{R}^2$ define the weighted $\\ell^1$ seminorm $p(x,y)=a|x|+b|y|$ with $a=%d$ and $b=%d$. Compute $p$ at $(x,y)=(%d,%d)$.", a, b, u, v)
		ex := fmt.Sprintf("The values are $a|x|=%d\\cdot %d=%d$ and $b|y|=%d\\cdot %d=%d$. Adding them gives %d.", a, iabs(u), a*iabs(u), b, iabs(v), b*iabs(v), ans)
		return mkProblem("sem_weighted_l1_gauge", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "u": u, "v": v})
	}
}

// ---- fa.topological_vs.frechet ----

func genFrechet(kp int) generator.Problem {
	switch kp {
	case 1:
		r := limit(2, 9)
		n := limit(2, 12)
		scaled := ipow(r, n) - 1
		q := fmt.Sprintf("In a Frechet space the translation-invariant metric is $d(x,y)=\\sum_{k\\ge 1} r^{-k}\\min(1,p_k(x-y))$ with $r=%d$. If $p_k=1$ for $k=1$ through $n=%d$ and $p_k=0$ for $k>n$, compute $r^n(r-1)$ times the distance $d(x,y)$.", r, n)
		ex := fmt.Sprintf("The distance is the truncated geometric sum $\\sum_{k=1}^{%d} %d^{-k} = (%d^{%d}-1)/(%d^{%d}\\cdot(%d-1))$. Multiplying by $%d^{%d}\\cdot(%d-1)$ leaves $%d^{%d}-1=%d$.", n, r, r, n, r, n, r, r, n, r, r, n, scaled)
		return mkProblem("frechet_scaled_metric", kp, q, fmt.Sprint(scaled), ex, map[string]int{"r": r, "n": n})
	case 2:
		a := limit(-9, 9)
		b := limit(-9, 9)
		c := limit(-9, 9)
		ans := iabs(a) + iabs(b) + iabs(c)
		q := fmt.Sprintf("For the sequence space $s$ with seminorms $p_k(x)=\\sum_{i=1}^k |x_i|$, compute $p_3$ at the vector $x=(%d,%d,%d)$.", a, b, c)
		ex := fmt.Sprintf("The seminorm $p_3$ sums the absolute values of the first three coordinates: $|%d|+|%d|+|%d|=%d$.", a, b, c, ans)
		return mkProblem("frechet_seminorm_p3", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c})
	default:
		d := limit(3, 25)
		k := limit(1, minInt(4, d))
		ans := 1
		for i := 0; i < k; i++ {
			ans *= d - i
		}
		q := fmt.Sprintf("On $C^\\infty([0,1])$ use the derivative seminorms $p_k(f)=\\sup|f^{(k)}|$. For $f(t)=t^d$ with $d=%d$ compute $p_k(f)$ at $k=%d$.", d, k)
		ex := fmt.Sprintf("The $k$-th derivative of $t^%d$ is $%d!/(%d-%d)!$ times $t^{%d-%d}$. Its value at $t=1$ is the falling factorial $%d = %d$.", d, d, d, k, d, k, ans, ans)
		return mkProblem("frechet_deriv_seminorm", kp, q, fmt.Sprint(ans), ex, map[string]int{"d": d, "k": k})
	}
}

// ---- fa.topological_vs.dual_pairs ----

func genDualPairs(kp int) generator.Problem {
	switch kp {
	case 1:
		a1 := limit(-8, 8)
		a2 := limit(-8, 8)
		a3 := limit(-8, 8)
		b1 := limit(-8, 8)
		b2 := limit(-8, 8)
		b3 := limit(-8, 8)
		ans := a1*b1 + a2*b2 + a3*b3
		q := fmt.Sprintf("In the dual pair $(\\mathbb{R}^3,\\mathbb{R}^3)$ with the standard bilinear pairing, evaluate the pairing of $x=(%d,%d,%d)$ and $f=(%d,%d,%d)$.", a1, a2, a3, b1, b2, b3)
		ex := fmt.Sprintf("The pairing is the coordinate sum $%d\\cdot %d+%d\\cdot %d+%d\\cdot %d = %d$.", a1, b1, a2, b2, a3, b3, ans)
		return mkProblem("dual_pairing_value", kp, q, fmt.Sprint(ans), ex, map[string]int{"a1": a1, "a2": a2, "a3": a3, "b1": b1, "b2": b2, "b3": b3})
	case 2:
		a := limit(1, 12)
		b := limit(1, 12)
		u := limit(-10, 10)
		v := limit(-10, 10)
		ans := a*iabs(u) + b*iabs(v)
		q := fmt.Sprintf("Let $A=\\{x\\in\\mathbb{R}^2: |x_1|\\le a,\\ |x_2|\\le b\\}$ with $a=%d$ and $b=%d$. Compute the support function $h_A(f)$ of its polar pairing at $f=(%d,%d)$.", a, b, u, v)
		ex := fmt.Sprintf("The support function of the box is $h_A(f)=%d|f_1|+%d|f_2|$. At the given $f$ this is $%d\\cdot %d+%d\\cdot %d=%d$.", a, b, a, iabs(u), b, iabs(v), ans)
		return mkProblem("dual_polar_support", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "u": u, "v": v})
	default:
		p := limit(2, 9)
		m := limit(2, 20)
		val := float64(m*p) / float64(p-1)
		ans := fmt2(val)
		q := fmt.Sprintf("For the dual exponent $q=p/(p-1)$ with $p=%d$, compute $q$ times %d rounded to two decimal places.", p, m)
		ex := fmt.Sprintf("Substituting $p=%d$ gives $q=%d/%d$. Multiplying by %d yields $%d\\cdot %d/%d$, which rounds to %s.", p, p, p-1, m, m, p, p-1, ans)
		return mkProblem("dual_holder_conjugate", kp, q, ans, ex, map[string]int{"p": p, "m": m})
	}
}

// ---- fa.topological_vs.weak_topology ----

func genWeakTopology(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(-9, 9)
		b := limit(-9, 9)
		c := limit(-9, 9)
		d := limit(-9, 9)
		n := limit(1, 4)
		vals := []int{a, b, c, d}
		ans := iabs(vals[n-1])
		q := fmt.Sprintf("In $\\ell^2$ the standard basis $e_n$ converges weakly to $0$. Against the fixed vector $f=(%d,%d,%d,%d)$, evaluate $|\\langle e_n,f\\rangle|$ at $n=%d$.", a, b, c, d, n)
		ex := fmt.Sprintf("The $n$-th coordinate of $f$ is the $n$-th entry at position %d, so $|\\langle e_%d,f\\rangle|=|%d|=%d$.", n, n, vals[n-1], ans)
		return mkProblem("weak_coord_pairing", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c, "d": d, "n": n})
	case 2:
		a := limit(-6, 6)
		b := limit(-6, 6)
		c := limit(-6, 6)
		d := limit(-6, 6)
		u := limit(-8, 8)
		v := limit(-8, 8)
		f1 := a*u + b*v
		f2 := c*u + d*v
		ans := maxInt(iabs(f1), iabs(f2))
		q := fmt.Sprintf("The weak topology on $\\mathbb{R}^2$ is generated by $f_1(x,y)=a x+b y$ and $f_2(x,y)=c x+d y$ with $a=%d$, $b=%d$, $c=%d$ and $d=%d$. Compute the weak seminorm $\\max(|f_1(x)|,|f_2(x)|)$ at $x=(%d,%d)$.", a, b, c, d, u, v)
		ex := fmt.Sprintf("Evaluate $f_1=%d\\cdot %d+%d\\cdot %d=%d$ and $f_2=%d\\cdot %d+%d\\cdot %d=%d$. The maximum of their absolute values is %d.", a, u, b, v, f1, c, u, d, v, f2, ans)
		return mkProblem("weak_family_seminorm", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c, "d": d, "u": u, "v": v})
	default:
		n := limit(2, 30)
		a := limit(2, 9)
		ans := n
		q := fmt.Sprintf("In finite-dimensional $\\mathbb{R}^n$ the weak topology equals the norm topology. For the vector $x$ with $n=%d$ coordinates all equal to $a=%d$, compute the ratio $(\\|x\\|_1)^2/(\\|x\\|_2)^2$.", n, a)
		ex := fmt.Sprintf("The $\\ell^1$ norm is $%d\\cdot %d=%d$ and the squared $\\ell^2$ norm is $%d\\cdot %d^2$. The squared $\\ell^1$ norm is $%d^2\\cdot %d^2$, so the ratio is %d.", n, a, n*a, n, a, n, a, ans)
		return mkProblem("weak_finite_dim_ratio", kp, q, fmt.Sprint(ans), ex, map[string]int{"n": n, "a": a})
	}
}

// ---- fa.topological_vs.weak_star_topology ----

func genWeakStarTopology(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(-10, 10)
		b := limit(-10, 10)
		u := limit(-10, 10)
		v := limit(-10, 10)
		ans := a*u + b*v
		q := fmt.Sprintf("The weak-star topology on $(\\mathbb{R}^2)^*$ is generated by point evaluations. Evaluate the functional $f=(%d,%d)$ at the vector $x=(%d,%d)$.", a, b, u, v)
		ex := fmt.Sprintf("Point evaluation gives $f(x)=%d\\cdot %d+%d\\cdot %d=%d$.", a, u, b, v, ans)
		return mkProblem("ws_eval", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "u": u, "v": v})
	case 2:
		a := limit(-8, 8)
		b := limit(-8, 8)
		c := limit(-8, 8)
		val1 := a
		val2 := a*c + b
		ans := maxInt(iabs(val1), iabs(val2))
		q := fmt.Sprintf("On $\\mathbb{R}^2$ use the weak-star evaluation seminorms at $x_1=(1,0)$ and $x_2=(c,1)$ with $c=%d$. For the functional $f=(a,b)$ with $a=%d$ and $b=%d$ compute $\\max(|f(x_1)|,|f(x_2)|)$.", c, a, b)
		ex := fmt.Sprintf("Evaluate $f(x_1)=%d$ and $f(x_2)=%d\\cdot %d+%d=%d$. The maximum of the absolute values is %d.", val1, a, c, b, val2, ans)
		return mkProblem("ws_seminorm_max", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c})
	default:
		n := limit(2, 12)
		m := limit(1, 9)
		ans := ipow(2, n)
		q := fmt.Sprintf("By weak-star compactness the closed ball of radius $m=%d$ in $\\ell_\\infty^n$ with $n=%d$ is compact. Compute the number of extreme points of the unit ball of $\\ell_\\infty^n$ that determine its vertices.", m, n)
		ex := fmt.Sprintf("Each of the %d coordinates of an extreme point must have absolute value 1 with an independent sign, so there are $2^%d=%d$ sign vectors. The radius %d scales their coordinates without changing the count.", n, n, ans, m)
		return mkProblem("ws_extreme_signs", kp, q, fmt.Sprint(ans), ex, map[string]int{"n": n, "m": m})
	}
}

// ---- fa.topological_vs.alaoglu ----

func genAlaoglu(kp int) generator.Problem {
	switch kp {
	case 1:
		m := limit(1, 25)
		r := limit(1, 25)
		ans := m * r
		q := fmt.Sprintf("Banach-Alaoglu keeps the closed dual ball compact. If $\\|f\\|\\le M=%d$ and $\\|x\\|\\le R=%d$, compute the guaranteed upper bound $M\\cdot R$ on $|f(x)|$.", m, r)
		ex := fmt.Sprintf("By the definition of the dual norm, $|f(x)|\\le \\|f\\|\\cdot\\|x\\|\\le %d\\cdot %d=%d$.", m, r, ans)
		return mkProblem("alaoglu_dual_bound", kp, q, fmt.Sprint(ans), ex, map[string]int{"m": m, "r": r})
	case 2:
		n := limit(2, 12)
		m := limit(1, 9)
		ans := ipow(2, n)
		q := fmt.Sprintf("Consider the closed ball of radius $m=%d$ in the dual of $\\ell^1_n$ with $n=%d$, which is compact by Banach-Alaoglu. Compute the number of extreme points of the unit ball of this dual $\\ell_\\infty^n$ space.", m, n)
		ex := fmt.Sprintf("The extreme points of the unit ball of $\\ell_\\infty^n$ are the %d sign vectors with every coordinate equal to plus or minus one, giving $2^%d=%d$ extreme points. Rescaling by %d does not change their number.", n, n, ans, m)
		return mkProblem("alaoglu_extreme_signs", kp, q, fmt.Sprint(ans), ex, map[string]int{"n": n, "m": m})
	default:
		n := limit(2, 20)
		a := limit(1, 15)
		m := limit(1, 12)
		ans := m * n * a
		q := fmt.Sprintf("Let $x\\in\\ell^1_n$ have $n=%d$ coordinates each equal to $a=%d$. Compute the maximum of $|f(x)|$ over the dual ball $\\|f\\|_\\infty\\le m$ with $m=%d$, whose compactness is the finite-dimensional form of Banach-Alaoglu.", n, a, m)
		ex := fmt.Sprintf("The dual norm of $\\ell^1$ is the $\\ell^\\infty$ norm, so $\\max |f(x)|=\\|f\\|_\\infty\\cdot\\|x\\|_1=%d\\cdot(%d\\cdot %d)=%d$.", m, n, a, ans)
		return mkProblem("alaoglu_support_ones", kp, q, fmt.Sprint(ans), ex, map[string]int{"n": n, "a": a, "m": m})
	}
}

// ---- fa.topological_vs.krein_milman ----

func genKreinMilman(kp int) generator.Problem {
	switch kp {
	case 1:
		n := limit(2, 35)
		r := limit(1, 12)
		ans := 2 * n
		q := fmt.Sprintf("The ball of radius $r=%d$ in $\\ell^1_n$ with $n=%d$ is the closed convex hull of its extreme points. Compute the number of extreme points of that ball.", r, n)
		ex := fmt.Sprintf("The extreme points of the $\\ell^1$ ball are the coordinate vectors plus and minus $r e_i$ for $i=1$ through %d, which gives $2\\cdot %d=%d$. The positive radius $r=%d$ only scales their coordinates.", n, n, ans, r)
		return mkProblem("km_l1_ball_extremes", kp, q, fmt.Sprint(ans), ex, map[string]int{"n": n, "r": r})
	case 2:
		n := limit(2, 35)
		r := limit(1, 12)
		ans := n + 1
		q := fmt.Sprintf("The simplex $\\{x\\in\\mathbb{R}^n: x_i\\ge 0,\\ \\sum x_i\\le r\\}$ has $n=%d$ and $r=%d$. Compute the number of extreme points of this simplex.", n, r)
		ex := fmt.Sprintf("The vertices of the simplex are 0 and the %d vectors $r e_i$, giving $1+%d=%d$ extreme points. The positive radius $r=%d$ does not change the count.", n, n, ans, r)
		return mkProblem("km_simplex_extremes", kp, q, fmt.Sprint(ans), ex, map[string]int{"n": n, "r": r})
	default:
		n := limit(2, 15)
		k := limit(1, n-1)
		a := limit(1, 9)
		b := limit(1, 9)
		ans := k*a + (n-k)*b
		q := fmt.Sprintf("The segment between extreme points $P=(n A,0)$ and $Q=(0,n B)$ with $n=%d$, $A=%d$ and $B=%d$ is a compact convex set. At barycentric weight $k/n$ on $P$ with $k=%d$, compute the sum of the coordinates of the resulting point.", n, a, b, k)
		ex := fmt.Sprintf("The convex combination is $(k A,(n-k)B)=(%d,%d)$. Its coordinate sum is $%d+%d=%d$.", k*a, (n-k)*b, k*a, (n-k)*b, ans)
		return mkProblem("km_segment_combination", kp, q, fmt.Sprint(ans), ex, map[string]int{"n": n, "k": k, "a": a, "b": b})
	}
}

// ---- fa.topological_vs.extreme_points ----

func genExtremePoints(kp int) generator.Problem {
	switch kp {
	case 1:
		n := limit(2, 12)
		a := limit(1, 9)
		ans := n * ipow(2, n-1)
		q := fmt.Sprintf("The cube $[0,a]^n$ with $n=%d$ and side length $a=%d$ is a polytope whose faces are determined by its extreme points. Compute the number of edges of this $n$-dimensional cube.", n, a)
		ex := fmt.Sprintf("A cube in dimension %d has $2^%d$ vertices and each vertex has %d incident edges, so the number of edges is $%d\\cdot 2^%d = %d$. The side length %d does not affect the combinatorics.", n, n-1, n, n, n-1, ans, a)
		return mkProblem("ext_cube_edges", kp, q, fmt.Sprint(ans), ex, map[string]int{"n": n, "a": a})
	case 2:
		n := limit(2, 16)
		k := limit(1, n-1)
		a := limit(1, 9)
		ans := n - k
		q := fmt.Sprintf("In the cube $[0,a]^n$ with $n=%d$ and $a=%d$, consider the face obtained by fixing $k=%d$ coordinates at chosen vertices. Compute the dimension of that face.", n, a, k)
		ex := fmt.Sprintf("Fixing %d of the %d coordinates leaves %d free coordinates, so the face has dimension $%d-%d=%d$.", k, n, n-k, n, k, ans)
		return mkProblem("ext_cube_face_dim", kp, q, fmt.Sprint(ans), ex, map[string]int{"n": n, "k": k, "a": a})
	default:
		m := limit(2, 20)
		a := limit(1, 9)
		ans := 4 * m
		q := fmt.Sprintf("Take the product of the $\\ell^1$ unit ball in $\\mathbb{R}^m$ with $m=%d$ and the interval $[0,a]$ with $a=%d$. Compute the number of extreme points of this product convex set.", m, a)
		ex := fmt.Sprintf("The $\\ell^1$ ball in $\\mathbb{R}^%d$ has $2\\cdot %d=%d$ extreme points and the interval has 2 endpoints. The extreme points of the product are pairs of extreme points, giving $2\\cdot %d\\cdot 2=%d$.", m, m, 2*m, m, ans)
		return mkProblem("ext_product_vertices", kp, q, fmt.Sprint(ans), ex, map[string]int{"m": m, "a": a})
	}
}

// ---- fa.topological_vs.reflexive ----

func genReflexive(kp int) generator.Problem {
	switch kp {
	case 1:
		n := limit(2, 60)
		ans := n
		q := fmt.Sprintf("Let $X$ be a finite-dimensional Banach space of dimension $n=%d$ over $\\mathbb{R}$. Compute the dimension of its double dual $X^{**}$ under the canonical evaluation map.", n)
		ex := fmt.Sprintf("A finite-dimensional space is isomorphic to its dual, so $\\dim X^*=\\dim X=%d$ and $\\dim X^{**}=\\dim X^*=%d$. The canonical map is an isomorphism, confirming reflexivity.", n, ans)
		return mkProblem("refl_double_dual_dim", kp, q, fmt.Sprint(ans), ex, map[string]int{"n": n})
	case 2:
		s := limit(1, 12)
		p, qLeg, h := pythagoreanLegs()
		ans := s * h
		y1 := s * p
		y2 := s * qLeg
		q := fmt.Sprintf("In a Hilbert space the Riesz functional $f_y(x)=\\langle x,y\\rangle$ has norm $\\|y\\|$. For the vector $y=(%d,%d)$ written as $s\\cdot(p,q)$ with $s=%d$, $p=%d$ and $q=%d$, compute the norm of $f_y$.", y1, y2, s, p, qLeg)
		ex := fmt.Sprintf("The vector is %d times $(%d,%d)$, whose length is %d. Thus $\\|y\\|=%d\\cdot %d=%d$.", s, p, qLeg, h, s, h, ans)
		return mkProblem("refl_riesz_norm", kp, q, fmt.Sprint(ans), ex, map[string]int{"s": s, "p": p, "q": qLeg})
	default:
		a := limit(-15, 15)
		b := limit(-15, 15)
		ans := maxInt(iabs(a), iabs(b))
		q := fmt.Sprintf("On the reflexive space $\\mathbb{R}^2$ with the $\\ell^1$ norm, consider the linear functional $f(x,y)=a x+b y$ with $a=%d$ and $b=%d$. Compute the dual norm of $f$ in $\\ell^\\infty$.", a, b)
		ex := fmt.Sprintf("The dual norm of a linear functional on $\\ell^1_2$ is the maximum of the absolute values of its coefficients, so $\\max(|%d|,|%d|)=%d$.", a, b, ans)
		return mkProblem("refl_dual_l1_norm", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b})
	}
}
