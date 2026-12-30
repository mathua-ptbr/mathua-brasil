# Wiener measure and the Feynman-Kac formula

While the real-time Feynman path integral $\int e^{iS[x]/\hbar}\mathcal{D}x$ lacks a countably additive complex measure on path space, rotating time to the imaginary (Euclidean) axis $t \mapsto -i\beta$ converts the oscillatory unitary group $e^{-itH}$ into the heat-type contraction semigroup $e^{-\beta H}$. On the Euclidean side, the kinetic factor $\exp(-\frac{1}{2}\int_0^\beta |\dot{\omega}(s)|^2\,ds)\,\mathcal{D}\omega$ is rigorously realized as **Wiener measure** — the probability law of Brownian motion. The Feynman-Kac formula expresses the entire quantum Euclidean propagator $(e^{-\beta(-\frac{1}{2}\Delta + V)}\psi)(x)$ as an exact expectation over Brownian paths weighted by the potential functional $\exp(-\int_0^\beta V(\omega(s))\,ds)$.

## Wiener measure and the free heat kernel

For $H_0 = -\frac{1}{2}\Delta$ on $L^2(\mathbb{R}^d)$, the semigroup $e^{-\beta H_0}$ ($\beta > 0$) has integral kernel equal to the Gaussian transition density of $d$-dimensional standard Brownian motion:
$$p_\beta(x, y) = (2\pi\beta)^{-d/2}\exp\!\left(-\frac{|x - y|^2}{2\beta}\right).$$
Wiener's theorem constructs a unique Borel probability measure $\mathbb{P}_x$ on the path space $C([0, \infty), \mathbb{R}^d)$ of continuous trajectories $\omega$ starting at $\omega(0) = x$ whose finite-dimensional distributions at $0 < t_1 < \dots < t_n$ are the products $\prod_{j=1}^n p_{t_j - t_{j-1}}(x_{j-1}, x_j)$. Almost every Brownian path is continuous yet nowhere differentiable, with quadratic variation $\mathbb{E}_x[|\omega(t) - x|^2] = d\cdot t$.

## Feynman-Kac path integral representation

Adding a real potential $V$ bounded below (for instance, continuous and bounded below or in Kato class) modifies the free heat semigroup $e^{-\beta H_0}$ by weighting each Brownian trajectory $\omega$ starting at $x$ by $\exp(-\int_0^\beta V(\omega(s))\,ds)$:
$$\bigl(e^{-\beta(-\frac{1}{2}\Delta + V)}\psi\bigr)(x) = \mathbb{E}_x\!\left[\exp\!\left(-\int_0^\beta V(\omega(s))\,ds\right)\psi(\omega(\beta))\right].$$
Intuitively, paths visiting regions of high potential $V$ are exponentially suppressed, while paths lingering near potential minima dominate the expectation as $\beta \to \infty$.

## Positivity improving, ground-state energy and diamagnetic bounds

Because the integrand $\exp(-\int_0^\beta V(\omega(s))\,ds)$ is strictly positive, the kernel of $e^{-\beta H}$ is strictly positive everywhere on $\mathbb{R}^d \times \mathbb{R}^d$. By the Perron-Frobenius theorem, this immediately implies that if $H$ has a ground-state eigenvalue $E_0 = \inf\sigma(H)$, then $E_0$ is **nondegenerate** and its ground-state eigenfunction $\psi_0$ can be chosen strictly positive ($\psi_0(x) > 0$ everywhere). Moreover, extracting the large-$\beta$ decay rate recovers $E_0 = -\lim_{\beta \to \infty} \frac{1}{\beta}\ln \langle \psi, e^{-\beta H}\psi \rangle$ for any nonnegative test function $\psi \not\equiv 0$.

## Definition

Let $\Omega_x = \{\omega \in C([0, \infty), \mathbb{R}^d) : \omega(0) = x\}$. **Wiener measure** $\mathbb{P}_x$ is the unique probability measure on $\Omega_x$ under which the coordinate process $B_t(\omega) = \omega(t)$ has independent Gaussian increments $B_t - B_s \sim \mathcal{N}(0, (t-s)I_d)$ for $0 \le s < t$. The **Feynman-Kac semigroup** for $H = -\frac{1}{2}\Delta + V$ at Euclidean time $\beta > 0$ is
$$(T_\beta \psi)(x) = \mathbb{E}_x\!\left[\exp\!\left(-\int_0^\beta V(B_s)\,ds\right)\psi(B_\beta)\right].$$

## Theorem

**Feynman-Kac Formula.** Let $V \in C(\mathbb{R}^d, \mathbb{R})$ be continuous and bounded from below ($V(x) \ge -M$); let $H = -\frac{1}{2}\Delta + V$ be the self-adjoint Schrodinger operator on $L^2(\mathbb{R}^d)$. Then for every $\beta > 0$ and every $\psi \in L^2(\mathbb{R}^d)$,
$$\bigl(e^{-\beta H}\psi\bigr)(x) = \mathbb{E}_x\!\left[\exp\!\left(-\int_0^\beta V(B_s)\,ds\right)\psi(B_\beta)\right] \qquad \text{for almost every }x \in \mathbb{R}^d.$$

## Proof

First verify the formula for bounded continuous $V \in C_b(\mathbb{R}^d)$ using the Trotter product formula. Since $H_0 = -\frac{1}{2}\Delta \ge 0$ and $V$ is bounded, $H = H_0 + V$ is self-adjoint on $\mathcal{D}(H_0)$ and Trotter's theorem yields strong convergence:
$$e^{-\beta(H_0 + V)}\psi = \lim_{n \to \infty} \bigl(e^{-(\beta/n)H_0} e^{-(\beta/n)V}\bigr)^n \psi \qquad \text{in }L^2(\mathbb{R}^d).$$
Write out the $n$-fold composition using the free Gaussian kernel $p_{\beta/n}(x, y)$:
$$\Bigl(\bigl(e^{-(\beta/n)H_0} e^{-(\beta/n)V}\bigr)^n \psi\Bigr)(x) = \int_{\mathbb{R}^{dn}} \prod_{j=1}^n p_{\beta/n}(x_{j-1}, x_j)\,\exp\!\left(-\frac{\beta}{n}\sum_{j=1}^n V(x_j)\right)\psi(x_n)\,dx_1\cdots dx_n$$
with $x_0 = x$. By the finite-dimensional distribution property of Wiener measure $\mathbb{P}_x$, this $n$-fold integral equals the path-space expectation
$$\mathbb{E}_x\!\left[\exp\!\left(-\frac{\beta}{n}\sum_{j=1}^n V(B_{j\beta/n})\right)\psi(B_\beta)\right].$$
For every continuous Brownian path $s \mapsto B_s$, the Riemann sum $\frac{\beta}{n}\sum_{j=1}^n V(B_{j\beta/n})$ converges pointwise to $\int_0^\beta V(B_s)\,ds$ as $n \to \infty$, while remaining uniformly bounded by $\beta\|V\|_\infty$. By the dominated convergence theorem, the expectation converges to $\mathbb{E}_x[\exp(-\int_0^\beta V(B_s)\,ds)\psi(B_\beta)]$. Since strong $L^2$-convergence implies a.e. convergence along a subsequence, the two sides coincide a.e. Finally, for $V$ bounded below ($V \ge -M$), approximate by truncated potentials $V_R = \min(V, R)$ and pass to the monotone limit $R \to \infty$ using monotone convergence on the expectation and monotone form convergence for $H_R \to H$.

## Worked example

Consider the constant shifted potential $V(x) = V_0$ on $\mathbb{R}$ and a linear potential $V(x) = g x$ on $\mathbb{R}$ (for $g > 0$, on a test function $\psi(x) \equiv 1$ over finite Euclidean time $\beta$). For $V(x) = gx$, the path integral $\int_0^\beta g B_s\,ds$ with $B_0 = x$ is a Gaussian random variable:
$$Y = \int_0^\beta g B_s\,ds = g\beta x + g\int_0^\beta (B_s - x)\,ds.$$
Its mean is $\mu = g\beta x$ and its variance is computed using $\operatorname{Cov}(B_s - x, B_u - x) = \min(s, u)$:
$$\operatorname{Var}(Y) = g^2 \int_0^\beta \int_0^\beta \min(s, u)\,ds\,du = g^2 \cdot 2\int_0^\beta \left(\int_0^u s\,ds\right)du = g^2 \int_0^\beta u^2\,du = \frac{g^2 \beta^3}{3}.$$
Evaluating the moment-generating function $\mathbb{E}[e^{-Y}] = e^{-\mu + \frac{1}{2}\operatorname{Var}(Y)}$ gives the exact Feynman-Kac evolution
$$\bigl(e^{-\beta H} \mathbf{1}\bigr)(x) = \exp\!\left(-g\beta x + \frac{g^2 \beta^3}{6}\right).$$
For $g = 3$, $\beta = 2$ and $x = 1$, the exponent is $-3(2)(1) + \frac{9(8)}{6} = -6 + 12 = 6$, yielding $e^6$.

## Counterexample

If $V(x)$ is unbounded below too violently — for instance $V(x) = -x^4$ on $\mathbb{R}$ — the Feynman-Kac expectation $\mathbb{E}_x[\exp(\int_0^\beta B_s^4\,ds)]$ diverges to $+\infty$ for every $\beta > 0$ because Brownian tails $\mathbb{P}_x(\sup_{s\le\beta}|B_s| > R) \sim e^{-R^2/(2\beta)}$ cannot suppress $e^{+\beta R^4}$. Correspondingly, $H = -\frac{1}{2}\frac{d^2}{dx^2} - x^4$ fails to be essentially self-adjoint on $C_c^{\infty}(\mathbb{R})$ (it has deficiency indices $(2, 2)$ because classical particles reach infinity in finite time!).

### Common mistake

Learners often think that Wiener measure concentrates on smooth (differentiable) paths where the formal action $\int_0^\beta \frac{1}{2}\dot{\omega}(s)^2\,ds$ is finite. In reality, the set of paths differentiable at even a single point has Wiener measure **zero**; the kinetic term $\exp(-\frac{1}{2}\int \dot{\omega}^2\,ds)$ is absorbed entirely into the Gaussian cylinder measure $\mathbb{P}_x$ and cannot be separated from $\mathcal{D}\omega$.

## Related concepts

This lesson builds on Stone's theorem and strongly continuous unitary groups and Brownian motion. It provides the foundation for Trotter product formula and Feynman path integrals.
