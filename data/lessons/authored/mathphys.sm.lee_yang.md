# Lee-Yang circle theorem and analyticity of free energy

A phase transition in statistical mechanics is a point of non-analyticity of the limiting pressure $\psi(\beta, h) = \lim_{|\Lambda| \to \infty} \frac{1}{|\Lambda|}\ln Z_\Lambda(\beta, h)$. Because every finite-volume partition function $Z_\Lambda(\beta, h)$ is a strictly positive polynomial in the fugacity $z = e^{-2\beta h}$ for real $h$, it can never vanish on the positive real axis! In 1952 Lee and Yang explained how sharp singularities still emerge in the thermodynamic limit: the complex zeros of $Z_\Lambda(z)$ accumulate onto the real axis as $|\Lambda| \to \infty$. Astonishingly, for any ferromagnetic Ising model on any finite graph, the **Lee-Yang circle theorem** proves that EVERY complex zero of $Z_\Lambda(z)$ lies strictly on the unit circle $|z| = 1$ — instantly proving that the free energy is real-analytic for all nonzero magnetic fields $h \neq 0$!

## Fugacity polynomials and complex partition-function zeros

Consider a ferromagnetic Ising model on a finite graph $(\Lambda, E)$ with $N = |\Lambda|$ sites, pair couplings $J_{xy} \ge 0$ and uniform magnetic field $h \in \mathbb{C}$ (setting $z = e^{-2\beta h}$). Factoring out the all-plus ground-state weight $e^{\beta h N + \beta \sum J_{xy}}$ converts the partition function into a degree-$N$ **Lee-Yang polynomial** in $z$:
$$P_\Lambda(z) = e^{-\beta h N} Z_\Lambda(\beta, h) = \sum_{S \subset \Lambda} z^{|S|} \exp\!\left(\beta\sum_{\{x,y\} \in E} J_{xy}\sigma_x^{(S)}\sigma_y^{(S)}\right),$$
where $S = \{x \in \Lambda : \sigma_x = -1\}$ is the set of down-spins. By spin-flip symmetry, $P_\Lambda$ is palindromic: $z^N P_\Lambda(1/z) = P_\Lambda(z)$. If a root $z_k$ lies on the unit circle $|z_k| = 1$, then $z_k = e^{i\theta_k}$ corresponds to purely imaginary magnetic field $h_k = -\frac{i\theta_k}{2\beta}$.

## The Lee-Yang circle theorem

The Lee-Yang circle theorem proves that whenever all pair couplings are ferromagnetic ($J_{xy} \ge 0$), every root $z_1, \dots, z_N \in \mathbb{C}$ of the multi-variable polynomial $P_\Lambda(z_1, \dots, z_N)$ (and hence of the univariate polynomial $P_\Lambda(z)$) satisfies $|z_k| = 1$. In particular, $P_\Lambda(z)$ has **zero roots** inside the open unit disk $|z| < 1$ ($\operatorname{Re} h > 0$) and **zero roots** outside the closed unit disk $|z| > 1$ ($\operatorname{Re} h < 0$), uniformly for ALL finite graphs $\Lambda$ and ALL $\beta > 0$!

## Vitali's theorem and analyticity for h != 0

Because $\psi_\Lambda(\beta, h) = \frac{1}{|\Lambda|}\ln Z_\Lambda(\beta, h)$ is a sequence of holomorphic functions on the zero-free right half-plane $\{\operatorname{Re} h > 0\}$ (and left half-plane $\{\operatorname{Re} h < 0\}$) that is locally uniformly bounded and converges on the real axis, **Vitali's convergence theorem** proves that the thermodynamic limit $\psi(\beta, h)$ is **holomorphic** on $\{\operatorname{Re} h \neq 0\}$! Consequently, no ferromagnetic Ising model in ANY dimension can have a phase transition at any nonzero magnetic field $h \neq 0$!

## Definition

For a finite ferromagnetic Ising model on $\Lambda$ ($|\Lambda| = N$) with $J_{xy} \ge 0$ and $\beta > 0$, set $A_{xy} = e^{-2\beta J_{xy}} \in (0, 1]$ and $z_x = e^{-2\beta h_x} \in \mathbb{C}$. The **Lee-Yang polynomial** is
$$P_\Lambda(z_1, \dots, z_N) = \sum_{S \subset \Lambda} \left(\prod_{x \in S} z_x\right) \left(\prod_{x \in S,\, y \notin S} A_{xy}\right),$$
and its univariate specialization at uniform field $z_x \equiv z$ is $P_\Lambda(z) = \sum_{k=0}^N c_k z^k$.

## Theorem

**Lee-Yang Circle Theorem.** Let $A_{xy} = A_{yx} \in [-1, 1]$ for all $1 \le x < y \le N$ (in particular $A_{xy} = e^{-2\beta J_{xy}} \in (0, 1]$ for ferromagnetic couplings $J_{xy} \ge 0$). Then:
1. If $|z_x| < 1$ for all $x \in \Lambda$ (or $|z_x| > 1$ for all $x$), then $P_\Lambda(z_1, \dots, z_N) \neq 0$.
2. Every root of the univariate polynomial $P_\Lambda(z)$ lies strictly on the unit circle $|z| = 1$.
3. Consequently, for any ferromagnetic Ising model on $\mathbb{Z}^d$, the limiting pressure $\psi(\beta, h)$ is real-analytic in $h$ on $(-\infty, 0) \cup (0, \infty)$ for every $\beta > 0$.

## Proof

We prove (1) for the univariate and multivariate case via Asano's contraction lemma (first proving the key 2-spin base case and contraction step).

*Base case ($N = 2$)*: With a single edge weight $a = A_{12} \in (0, 1]$, $P(z_1, z_2) = 1 + a z_1 + a z_2 + z_1 z_2$. Suppose $P(z_1, z_2) = 0$ with $|z_1| < 1$ and $|z_2| < 1$. Solving for $z_2$ gives
$$z_2 = -\frac{1 + a z_1}{a + z_1}.$$
Because $a \in (0, 1]$, the Mobius transformation $f(w) = -\frac{1 + a w}{a + w}$ maps the unit circle $|w| = 1$ onto the unit circle ($|f(e^{i\theta})| = |e^{-i\theta}\frac{1 + a e^{i\theta}}{1 + a e^{-i\theta}}| = 1$) and maps $w = 0$ to $f(0) = -1/a$ with $|f(0)| = 1/a \ge 1$! By the maximum modulus principle applied to $1/f(w)$, $|w| < 1 \implies |f(w)| \ge 1$ (strictly $> 1$ if $a < 1$ and $= 1$ if $a = 1$). Thus $|z_1| < 1$ forces $|z_2| = |f(z_1)| \ge 1$, contradicting $|z_2| < 1$!

*Induction via Asano contraction*: Start from the disconnected product of edge factors $\prod_{\{x, y\} \in E} (1 + A_{xy} u_{xy} + A_{xy} v_{xy} + u_{xy} v_{xy})$, which by the $N = 2$ case never vanishes when all variables lie in the open unit disk $\mathbb{D}$. Repeatedly contract two variables $u, v$ belonging to the same lattice site $x$ using **Asano's lemma**: if a multi-affine polynomial $Q(u, v) = \alpha + \beta u + \gamma v + \delta uv$ has no zeros in $\mathbb{D} \times \mathbb{D}$, then the contracted polynomial $\tilde{Q}(w) = \alpha + \delta w$ has no zero in $\mathbb{D}$! Proof of Asano's lemma: suppose $\alpha + \delta w = 0$ with $|w| < 1$ ($\delta \neq 0$, so $|\alpha/\delta| = |w| < 1$). Consider the quadratic $Q(\zeta, \zeta) = \delta\zeta^2 + (\beta + \gamma)\zeta + \alpha$. The product of its two roots $\zeta_1, \zeta_2$ satisfies $|\zeta_1 \zeta_2| = |\alpha/\delta| = |w| < 1$, so at least one root satisfies $|\zeta_j| < 1$, giving $Q(\zeta_j, \zeta_j) = 0$ inside $\mathbb{D} \times \mathbb{D}$, contradiction!

Contracting all edge-endpoint variables at each vertex $x$ into a single variable $z_x$ yields $P_\Lambda(z_1, \dots, z_N)$ with no zeros in $\mathbb{D}^N$. By palindromic symmetry $P_\Lambda(z) = z^N P_\Lambda(1/z)$, $P_\Lambda(z)$ also has no zeros in $\{|z| > 1\}$, forcing every root of $P_\Lambda(z)$ onto $|z| = 1$. Finally, Vitali's theorem transfers zero-freeness of $Z_\Lambda$ on $\{\operatorname{Re} h > 0\}$ to holomorphicity of $\psi(\beta, h) = \lim \frac{1}{|\Lambda|}\ln Z_\Lambda$.

## Worked example

Compute the exact Lee-Yang zeros of a two-spin ferromagnetic Ising pair with $\beta J = \frac{1}{2}\ln 2$ (so $a = e^{-2\beta J} = 1/2$). The Lee-Yang polynomial is
$$P(z) = 1 + 2a z + z^2 = z^2 + z + 1 = 0.$$
Its roots are the primitive cube roots of unity
$$z_{\pm} = \frac{-1 \pm i\sqrt{3}}{2} = e^{\pm 2\pi i/3},$$
which satisfy $|z_{\pm}| = \sqrt{(-1/2)^2 + (\sqrt{3}/2)^2} = 1$ strictly on the unit circle! Notice the exact phase angle $\theta = \arccos(-a) = \arccos(-1/2) = 2\pi/3$: as $\beta J \to \infty$ ($a \to 0^+$), the roots move toward $\pm i$; as $\beta J \to 0^+$ ($a \to 1^-$), they collide at $z = -1$, staying strictly away from the real positive axis $z > 0$!

## Counterexample

If the interaction is **antiferromagnetic** ($J < 0$), so $a = e^{-2\beta J} > 1$, the Lee-Yang circle theorem **fails** and zeros leave the unit circle onto the **negative real axis**! Take the two-spin antiferromagnet with $a = e^{2\beta |J|} = 5/4$:
$$P(z) = z^2 + 2a z + 1 = z^2 + \frac{5}{2}z + 1 = (z + 2)\!\left(z + \frac{1}{2}\right) = 0.$$
Its roots are $z_1 = -2$ ($|z_1| = 2 \neq 1$) and $z_2 = -1/2$ ($|z_2| = 0.5 \neq 1$), lying off the unit circle! Physically, an antiferromagnet on $\mathbb{Z}^2$ CAN undergo a phase transition at **nonzero** real magnetic field $h \neq 0$ (the Neel-to-paramagnetic critical curve $h_c(T) > 0$), which would be impossible if Lee-Yang held!

### Common mistake

Students sometimes conclude from the Lee-Yang theorem that a ferromagnetic Ising model has NO phase transitions anywhere in the $(\beta, h)$ plane. In fact, as $N \to \infty$ for $\beta > \beta_c$, the complex zeros on the unit circle $|z| = 1$ pinch the positive real axis right at $z = 1$ ($h = 0$), producing the exact first-order magnetization jump across $h = 0$! The theorem rules out phase transitions ONLY for $h \neq 0$.

## Related concepts

This lesson builds on Existence of the thermodynamic limit for free energy and Analytic functions. It connects statistical mechanics directly to complex analysis, polynomial root geometry and Yang-Lee edge singularities.
