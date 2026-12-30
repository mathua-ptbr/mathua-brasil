package functionalanalysis

import (
	"fmt"
	"math"

	"github.com/chuma-beep/mathua/internal/generator"
)

// ---- fa.distributions_sobolev.test_functions ----

func genTestFunctions(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(0, 40)
		b := a + limit(1, 25)
		ans := b - a
		q := fmt.Sprintf("A test function in $C_c^\\infty(\\mathbb{R})$ is supported in the compact interval $[a,b]$ with $a=%d$ and $b=%d$. Compute the length of its support interval.", a, b)
		ex := fmt.Sprintf("The interval length is $b-a=%d-%d=%d$.", b, a, ans)
		return mkProblem("tf_support_length", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b})
	case 2:
		a := limit(1, 8)
		b := limit(1, 8)
		e := limit(1, 6)
		ans := 4 * a * b * e * e
		q := fmt.Sprintf("A mollifier support box $[-a,a]\\times[-b,b]$ has $a=%d$ and $b=%d$; it is rescaled by factor $e=%d$ in the plane. Compute the area of the rescaled support box $[-e a,e a]\\times[-e b,e b]$.", a, b, e)
		ex := fmt.Sprintf("The rescaled half-widths are $e a=%d$ and $e b=%d$, so the box area is $(2e a)(2e b)=4\\cdot %d\\cdot %d\\cdot %d^2=%d$.", e*a, e*b, a, b, e, ans)
		return mkProblem("tf_mollifier_volume", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "e": e})
	default:
		e := limit(2, 5)
		n := limit(2, 3)
		k := limit(1, 20)
		peak := k * ipow(e, n)
		ans := peak / ipow(e, n)
		q := fmt.Sprintf("In $\\mathbb{R}^n$ with $n=%d$ a mollifier has unscaled peak $A=%d$ at the origin and is rescaled by factor $e=%d$ as $\\eta_e(x)=e^{-n}\\eta(x/e)$. Compute its new peak at the origin.", n, peak, e)
		ex := fmt.Sprintf("Rescaling multiplies the peak by $e^{-n}$, so the new peak is $A/e^n=%d/%d^%d=%d$.", peak, e, n, ans)
		return mkProblem("tf_mollifier_peak", kp, q, fmt.Sprint(ans), ex, map[string]int{"peak": peak, "e": e, "n": n})
	}
}

// ---- fa.distributions_sobolev.distributions ----

func genDistributions(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(1, 9)
		b := limit(1, 9)
		c := limit(-10, 10)
		ans := a*c + b*(1+c)
		q := fmt.Sprintf("The distribution $T=a\\delta_0+b\\delta_1$ has $a=%d$ and $b=%d$. Evaluate $T$ on the test function $\\phi(x)=x^2+c$ with $c=%d$.", a, b, c)
		ex := fmt.Sprintf("Evaluation gives $T(\\phi)=a\\phi(0)+b\\phi(1)=%d\\cdot %d+%d(1+%d)=%d$.", a, c, b, c, ans)
		return mkProblem("dist_linear_combination_eval", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c})
	case 2:
		k1 := limit(0, 20)
		k2 := limit(0, 20)
		ans := k1 + k2
		q := fmt.Sprintf("In $\\mathbb{R}^2$ a partial derivative of the Dirac distribution has multi-index $(k_1,k_2)=(%d,%d)$. Compute the order of the resulting distributional derivative $D^{(k_1,k_2)}\\delta$.", k1, k2)
		ex := fmt.Sprintf("Each partial derivative raises the distribution order by one, so the total order is $k_1+k_2=%d+%d=%d$.", k1, k2, ans)
		return mkProblem("dist_multiindex_order", kp, q, fmt.Sprint(ans), ex, map[string]int{"k1": k1, "k2": k2})
	default:
		a := limit(-8, 8)
		b := limit(-12, 12)
		c := limit(-12, 12)
		ans := -b
		q := fmt.Sprintf("Evaluate the distribution $\\delta'$ on the test function $\\phi(x)=a x^2+b x+c$ with $a=%d$, $b=%d$ and $c=%d$.", a, b, c)
		ex := fmt.Sprintf("By definition $\\langle \\delta',\\phi\\rangle=-\\phi'(0)$. Here $\\phi'(x)=2a x+b$ with $a=%d$, so $\\phi'(0)=%d$ and the value is $-(%d)=%d$.", a, b, b, ans)
		return mkProblem("dist_delta_prime_eval", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c})
	}
}

// ---- fa.distributions_sobolev.distributional_derivative ----

func genDistributionalDerivative(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(-10, 10)
		b := limit(-10, 10)
		c := limit(-10, 10)
		ans := a*a + b*a + c
		q := fmt.Sprintf("The derivative of the shifted Heaviside function $H(x-a)$ is $\\delta_a$. For $a=%d$ evaluate this distributional derivative on $\\phi(x)=x^2+b x+c$ with $b=%d$ and $c=%d$.", a, b, c)
		ex := fmt.Sprintf("The derivative acts by evaluation at $x=a$, so $\\phi(a)=a^2+b a+c=%d^2+%d\\cdot %d+%d=%d$.", a, b, a, c, ans)
		return mkProblem("dd_step_eval", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c})
	case 2:
		a := limit(-10, 10)
		b := limit(-10, 10)
		c := limit(-10, 10)
		ans := 2 * c
		q := fmt.Sprintf("The second distributional derivative of $|x|$ is $2\\delta_0$. Evaluate it on $\\phi(x)=a x^2+b x+c$ with $a=%d$, $b=%d$ and $c=%d$.", a, b, c)
		ex := fmt.Sprintf("The distribution $2\\delta_0$ evaluates $\\phi$ at $0$ and multiplies by $2$, giving $2\\phi(0)=2\\cdot %d=%d$.", c, ans)
		return mkProblem("dd_abs_second", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c})
	default:
		a := limit(-10, 10)
		b := limit(-10, 10)
		c := limit(-10, 10)
		ans := -a * b
		q := fmt.Sprintf("Let $f(x)=x+a$ with $a=%d$. Compute the action of the distributional derivative of $f\\delta_0$ on $\\phi(x)=x^2+b x+c$ with $b=%d$ and $c=%d$.", a, b, c)
		ex := fmt.Sprintf("Multiplication gives $f\\delta_0=f(0)\\delta_0=a\\delta_0$. Its derivative is $a\\delta'$, whose action on $\\phi$ is $-a\\phi'(0)=-a b=-%d\\cdot %d=%d$. The constant $c$ in $\\phi$ drops because only the derivative at 0 is tested.", a, b, ans)
		return mkProblem("dd_product_delta", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c})
	}
}

// ---- fa.distributions_sobolev.tempered_distributions ----

func genTemperedDistributions(kp int) generator.Problem {
	switch kp {
	case 1:
		n := limit(1, 10)
		k := limit(0, 20)
		ans := n + k
		q := fmt.Sprintf("In $\\mathbb{R}^n$ with $n=%d$ consider the distributional derivative of order $k=%d$ of the Dirac delta. Compute its scaling degree under dilation.", n, k)
		ex := fmt.Sprintf("The delta distribution in $\\mathbb{R}^n$ has scaling degree $n$; each derivative adds one, so the scaling degree is $n+k=%d+%d=%d$.", n, k, ans)
		return mkProblem("td_scaling_degree", kp, q, fmt.Sprint(ans), ex, map[string]int{"n": n, "k": k})
	case 2:
		k := limit(1, 3)
		a := limit(-8, 8)
		b := limit(-8, 8)
		c := limit(-8, 8)
		d := limit(-8, 8)
		ans := 0
		switch k {
		case 1:
			ans = -c
		case 2:
			ans = 2 * b
		case 3:
			ans = -6 * a
		}
		q := fmt.Sprintf("Evaluate the tempered distribution $\\delta^{(k)}$ with $k=%d$ on $\\phi(x)=a x^3+b x^2+c x+d$ with $a=%d$, $b=%d$, $c=%d$ and $d=%d$.", k, a, b, c, d)
		ex := fmt.Sprintf("The $k$-th derivative of delta acts as $(-1)^k\\phi^{(k)}(0)$. For $k=%d$ this gives %d. Check the derivative of the polynomial at 0 before applying the sign.", k, ans)
		return mkProblem("td_delta_deriv_eval", kp, q, fmt.Sprint(ans), ex, map[string]int{"k": k, "a": a, "b": b, "c": c, "d": d})
	default:
		a := limit(0, 12)
		b := limit(0, 12)
		ans := maxInt(a, b)
		q := fmt.Sprintf("A tempered distribution $T$ has order $a=%d$ and another tempered distribution $S$ has order $b=%d$. Compute the order upper bound $\\max(a,b)$ guaranteed for the sum $T+S$.", a, b)
		ex := fmt.Sprintf("Testing $T+S$ on a Schwartz function gives $|(T+S)(\\phi)|\\le C_1 p_a(\\phi)+C_2 p_b(\\phi)$, so the order is at most $\\max(%d,%d)=%d$.", a, b, ans)
		return mkProblem("td_sum_order", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b})
	}
}

// ---- fa.distributions_sobolev.fourier_tempered ----

func genFourierTempered(kp int) generator.Problem {
	switch kp {
	case 1:
		c := limit(1, 9)
		a := limit(1, 8)
		k := limit(1, 4)
		ans := c * ipow(a, k)
		q := fmt.Sprintf("Under the convention $F[T](\\xi)=\\langle T,\\exp(-i x\\xi)\\rangle$, the Fourier transform of $c\\delta^{(k)}$ with $c=%d$ and derivative order $k=%d$ is $c(i\\xi)^k$. Compute its modulus at $\\xi=a=%d$.", c, k, a)
		ex := fmt.Sprintf("The factor $i^k$ has modulus 1, so $|c(i\\xi)^k|=c|\\xi|^k=%d\\cdot %d^%d=%d$.", c, a, k, ans)
		return mkProblem("ft_delta_deriv_magnitude", kp, q, fmt.Sprint(ans), ex, map[string]int{"c": c, "a": a, "k": k})
	case 2:
		a := limit(-20, 20)
		b := limit(-20, 20)
		ans := a + b
		q := fmt.Sprintf("For Dirac distributions the convolution satisfies $\\delta_a * \\delta_b=\\delta_{a+b}$. Compute the location of $\\delta_a * \\delta_b$ when $a=%d$ and $b=%d$.", a, b)
		ex := fmt.Sprintf("The Fourier transform multiplies as $\\exp(-i a\\xi)\\exp(-i b\\xi)=\\exp(-i(a+b)\\xi)$, so the convolution is delta at $(%d+%d)=%d$.", a, b, ans)
		return mkProblem("ft_delta_convolution", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b})
	default:
		a := limit(1, 15)
		c := limit(1, 9)
		ans := 2 * a * c
		q := fmt.Sprintf("Using $F[xT]=i\\,d/d\\xi\\,F[T]$ and $F[\\delta'']=(i\\xi)^2$, compute the modulus at $\\xi=a=%d$ of the Fourier transform of $c x\\delta''$ with $c=%d$.", a, c)
		ex := fmt.Sprintf("$F[c x\\delta'']=c i\\,d/d\\xi(-\\xi^2)=-2i c\\xi$, whose modulus at $\\xi=%d$ is $2\\cdot %d\\cdot %d=%d$.", a, a, c, ans)
		return mkProblem("ft_x_delta_second", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "c": c})
	}
}

// ---- fa.distributions_sobolev.sobolev_spaces ----

func genSobolevSpaces(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(-10, 10)
		b := limit(-10, 10)
		ans := 4*a*a + 3*a*b + 3*b*b
		q := fmt.Sprintf("On $(0,1)$ the function $u(x)=a x+b$ has $a=%d$ and $b=%d$. Compute three times the square of its $H^1$ norm, that is $3(\\|u\\|_2^2+\\|u'\\|_2^2)$.", a, b)
		ex := fmt.Sprintf("Computing the integrals gives $\\|u\\|_2^2=%d^2/3+%d\\cdot %d+%d^2$ and $\\|u'\\|_2^2=%d^2$. Three times the sum is $4a^2+3ab+3b^2=4\\cdot %d^2+3\\cdot %d\\cdot %d+3\\cdot %d^2=%d$.", a, a, b, b, a, a, a, b, b, ans)
		return mkProblem("sob_h1_sq_scaled", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b})
	case 2:
		c := limit(1, 15)
		a := limit(1, 12)
		ans := c * a * a
		q := fmt.Sprintf("On the interval $(-a,a)$ with $a=%d$ the function $u(x)=c|x|$ has $c=%d$. Its weak derivative is $c\\operatorname{sign}(x)$. Compute the integral of $u'(x)x$ over $(-a,a)$.", a, c)
		ex := fmt.Sprintf("The integrand is $c|x|$, whose integral over $(-%d,%d)$ is $c a^2=%d\\cdot %d^2=%d$.", a, a, c, a, ans)
		return mkProblem("sob_abs_weak_deriv_integral", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "c": c})
	default:
		n := limit(1, 12)
		k := limit(1, 12)
		ans := choose(n+k, k)
		q := fmt.Sprintf("In $\\mathbb{R}^n$ with $n=%d$ the Sobolev norm of order $k=%d$ on $W^{k,p}$ sums over all multi-indices $\\alpha$ with total order at most $k$. Compute the number of such multi-indices.", n, k)
		ex := fmt.Sprintf("The number of weak derivatives in the norm is the stars-and-bars count $C(n+k,k)=C(%d+%d,%d)=%d$.", n, k, k, ans)
		return mkProblem("sob_multiindex_count", kp, q, fmt.Sprint(ans), ex, map[string]int{"n": n, "k": k})
	}
}

// ---- fa.distributions_sobolev.sobolev_embedding ----

func genSobolevEmbedding(kp int) generator.Problem {
	switch kp {
	case 1:
		for {
			n := limit(2, 15)
			k := limit(1, 3)
			p := limit(1, 5)
			if n-k*p <= 0 {
				continue
			}
			ans := fmt2(float64(n*p) / float64(n-k*p))
			q := fmt.Sprintf("For the Sobolev space $W^{k,p}(\\mathbb{R}^n)$ with $n=%d$, $k=%d$ and $p=%d$ satisfying $k p<n$, compute the Sobolev conjugate $p^*=n p/(n-k p)$ rounded to two decimal places.", n, k, p)
			ex := fmt.Sprintf("Substituting the parameters gives $p^*=%d\\cdot %d/(%d-%d\\cdot %d)=%d/%d$, which rounds to %s.", n, p, n, k, p, n*p, n-k*p, ans)
			return mkProblem("se_lebesgue_exponent", kp, q, ans, ex, map[string]int{"n": n, "k": k, "p": p})
		}
	case 2:
		n := limit(1, 15)
		p := n + limit(1, 8)
		ans := fmt2(1.0 - float64(n)/float64(p))
		q := fmt.Sprintf("For $W^{1,p}(\\mathbb{R}^n)$ with $p>n$ the Morrey embedding gives Holder continuity with exponent $\\alpha=1-n/p$. Compute $\\alpha$ rounded to two decimal places for $n=%d$ and $p=%d$.", n, p)
		ex := fmt.Sprintf("Substituting $n=%d$ and $p=%d$ gives $\\alpha=1-%d/%d=%s$ to two decimal places.", n, p, n, p, ans)
		return mkProblem("se_holder_exponent", kp, q, ans, ex, map[string]int{"n": n, "p": p})
	default:
		k := limit(1, 5)
		m := limit(2, 20)
		n := k * m
		ans := n / k
		q := fmt.Sprintf("The critical Sobolev exponent for $W^{k,p}$ embeddings is $p=n/k$. Compute $p$ when $n=%d$ and $k=%d$, so that the critical scaling occurs.", n, k)
		ex := fmt.Sprintf("Dividing $n=%d$ by $k=%d$ gives the critical exponent $p=%d/%d=%d$.", n, k, n, k, ans)
		return mkProblem("se_critical_p", kp, q, fmt.Sprint(ans), ex, map[string]int{"n": n, "k": k})
	}
}

// ---- fa.distributions_sobolev.rellich_kondrachov ----

func genRellichKondrachov(kp int) generator.Problem {
	switch kp {
	case 1:
		n := limit(2, 40)
		p := limit(1, n-1)
		pStar := float64(n*p) / float64(n-p)
		ans := int(math.Ceil(pStar)) - 1
		q := fmt.Sprintf("For a bounded Lipschitz domain in $\\mathbb{R}^n$ with $n=%d$, Rellich-Kondrachov gives compact embedding $W^{1,p}$ into $L^q$ for $q<p^*=n p/(n-p)$. Compute the largest integer $q$ that is strictly below $p^*$ when $p=%d$.", n, p)
		ex := fmt.Sprintf("Here $p^*=%d\\cdot %d/(%d-%d)=%d/%d$. The largest integer strictly below $p^*$ is $\\lceil p^*\\rceil-1=%d$.", n, p, n, p, n*p, n-p, ans)
		return mkProblem("rk_max_integer_q", kp, q, fmt.Sprint(ans), ex, map[string]int{"n": n, "p": p})
	case 2:
		n := limit(2, 20)
		p := limit(1, n-1)
		qMax := limit(1, 12)
		pStar := float64(n*p) / float64(n-p)
		upper := int(math.Ceil(pStar)) - 1
		ans := minInt(qMax, upper)
		q := fmt.Sprintf("On a bounded Lipschitz domain in $\\mathbb{R}^n$ with $n=%d$ and $p=%d$, compute the number of integer exponents $q$ in 1 through $Q=%d$ that satisfy $q<p^*$ and hence give compact embedding by Rellich-Kondrachov.", n, p, qMax)
		ex := fmt.Sprintf("The critical exponent is $p^*=%d\\cdot %d/(%d-%d)$. The admissible integers are 1 through %d. Intersecting with 1 through %d leaves %d admissible exponents.", n, p, n, p, upper, qMax, ans)
		return mkProblem("rk_admissible_count", kp, q, fmt.Sprint(ans), ex, map[string]int{"n": n, "p": p, "qMax": qMax})
	default:
		n := limit(2, 40)
		p := limit(1, n-1)
		ans := fmt2(float64(n*p) / float64(n-p))
		q := fmt.Sprintf("At the critical Sobolev exponent $p^*=n p/(n-p)$ the embedding on a bounded domain is continuous but compactness can fail. Compute $p^*$ rounded to two decimal places for $n=%d$ and $p=%d$.", n, p)
		ex := fmt.Sprintf("The critical exponent is $p^*=%d\\cdot %d/(%d-%d)=%d/%d$, which rounds to %s.", n, p, n, p, n*p, n-p, ans)
		return mkProblem("rk_critical_exponent", kp, q, ans, ex, map[string]int{"n": n, "p": p})
	}
}

// ---- fa.distributions_sobolev.lax_milgram ----

func genLaxMilgram(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(1, 30)
		d := limit(1, 20)
		ans := a * d
		q := fmt.Sprintf("A continuous coercive bilinear form has coercivity constant $\\alpha=1/d$ with $d=%d$ and the linear functional has norm $\\|f\\|=a=%d$. By Lax-Milgram compute the stability bound $\\|f\\|/\\alpha$ on the solution norm.", d, a)
		ex := fmt.Sprintf("Lax-Milgram gives $\\|u\\|\\le \\|f\\|/\\alpha=a d=%d\\cdot %d=%d$.", a, d, ans)
		return mkProblem("lm_stability_bound", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "d": d})
	case 2:
		b := limit(1, 40)
		c := limit(2, 15)
		ans := fmt2(float64(b*b) / float64(c))
		q := fmt.Sprintf("On $\\mathbb{R}$ the symmetric coercive form $B(u,v)=c u v$ has $c=%d$ and the bounded functional is $f(v)=b v$ with $b=%d$. Compute the energy $B(u,u)$ of the Lax-Milgram solution $u$ rounded to two decimal places.", c, b)
		ex := fmt.Sprintf("The solution satisfies $c u=b$, so $u=b/c=%d/%d$. Its energy is $B(u,u)=c u^2=b^2/c=%d^2/%d$, which rounds to %s.", b, c, b, c, ans)
		return mkProblem("lm_energy_identity", kp, q, ans, ex, map[string]int{"b": b, "c": c})
	default:
		a := limit(1, 10)
		d := limit(1, 10)
		k := limit(-9, 9)
		m := limit(-9, 9)
		r := a * k
		s := d * m
		ans := k + m
		q := fmt.Sprintf("For the positive definite diagonal form with diagonal entries $a=%d$ and $d=%d$, the right-hand side is $(r,s)=(%d,%d)$. Compute the sum of the two components of the Lax-Milgram solution $u$.", a, d, r, s)
		ex := fmt.Sprintf("The diagonal system gives $u=(r/a,s/d)=(%d/%d,%d/%d)=(%d,%d)$. The sum of the components is $%d+%d=%d$.", r, a, s, d, k, m, k, m, ans)
		return mkProblem("lm_diag_solution", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "d": d, "r": r, "s": s})
	}
}

// ---- fa.distributions_sobolev.semigroups_hille_yosida ----

func genSemigroupsHilleYosida(kp int) generator.Problem {
	switch kp {
	case 1:
		m := limit(1, 25)
		d := limit(1, 20)
		ans := fmt2(float64(m) / float64(d))
		q := fmt.Sprintf("A strongly continuous semigroup satisfies the Hille-Yosida resolvent bound $\\|(\\lambda I-A)^{-1}\\|\\le M/(\\lambda-\\omega)$. For $M=%d$ and $\\lambda-\\omega=d=%d$ compute this bound rounded to two decimal places.", m, d)
		ex := fmt.Sprintf("Substituting $M=%d$ and $\\lambda-\\omega=%d$ gives the bound $%d/%d$, which rounds to %s.", m, d, m, d, ans)
		return mkProblem("hy_resolvent_bound", kp, q, ans, ex, map[string]int{"m": m, "d": d})
	case 2:
		a := limit(-15, 15)
		b := limit(-15, 15)
		ans := maxInt(a, b)
		q := fmt.Sprintf("A strongly continuous semigroup is generated by the diagonal operator with eigenvalues $a=%d$ and $b=%d$. Compute the exponential growth bound $\\omega=\\max(a,b)$ of the semigroup.", a, b)
		ex := fmt.Sprintf("The growth bound is the supremum of the real parts of the spectrum, so $\\max(%d,%d)=%d$.", a, b, ans)
		return mkProblem("hy_growth_bound", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b})
	default:
		a := limit(1, 25)
		b := limit(1, 25)
		ans := minInt(a, b)
		q := fmt.Sprintf("A contraction semigroup is generated by the diagonal operator with eigenvalues $-a$ and $-b$ where $a=%d$ and $b=%d$. Compute its exponential decay rate, the negative of the growth bound.", a, b)
		ex := fmt.Sprintf("The growth bound is $\\max(-%d,-%d)=-%d$, so the decay rate is $\\min(%d,%d)=%d$.", a, b, minInt(a, b), a, b, ans)
		return mkProblem("hy_decay_rate", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b})
	}
}
