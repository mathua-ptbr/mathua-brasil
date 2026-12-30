# Yang-Mills curvature, action and field equations

In 1954 Chen-Ning Yang and Robert Mills generalized Maxwell's $\mathrm{U}(1)$ electrodynamics to non-abelian gauge groups $G = \mathrm{SU}(N)$, creating the dynamical backbone of the electroweak and strong nuclear forces. Because the non-abelian curvature two-form $F = dA + A \wedge A$ contains the quadratic commutator $[A_\mu, A_\nu]$, the Yang-Mills action $S_{\mathrm{YM}}[A] = -\frac{1}{2g^2}\int \operatorname{Tr}(F \wedge \star F)$ contains cubic and quartic self-interactions of the gauge field! Unlike electrically neutral photons that pass through each other linearly, non-abelian gluons carry color charge and interact nonlinearly with themselves, obeying the covariant Yang-Mills equations $D_\mu F^{\mu\nu} = J^\nu$ alongside the geometric Bianchi identity $D_\mu \tilde{F}^{\mu\nu} = 0$.

## Curvature two-form and the Bianchi identity

For a local $\mathfrak{g}$-valued gauge potential $A = A_\mu dx^\mu$ on an oriented 4D spacetime $(M, g)$ with Hodge star $\star$, the **curvature two-form** is $F = dA + A \wedge A = \frac{1}{2}F_{\mu\nu}dx^\mu \wedge dx^\nu$, where $F_{\mu\nu} = \partial_\mu A_\nu - \partial_\nu A_\mu + [A_\mu, A_\nu]$. Taking the exterior covariant derivative $d_A \eta = d\eta + [A \wedge \eta]$ of $F$ gives the **Bianchi identity** $d_A F = 0$ (equivalently $D_\lambda F_{\mu\nu} + D_\mu F_{\nu\lambda} + D_\nu F_{\lambda\mu} = 0$ or $D_\mu(\star F)^{\mu\nu} = 0$), which generalizes the homogeneous Maxwell equations $\nabla\cdot\mathbf{B} = 0$ and $\nabla\times\mathbf{E} + \partial_t\mathbf{B} = 0$ to arbitrary non-abelian Lie groups!

## Yang-Mills action and scaling in dimension d

Choose an $\mathrm{Ad}$-invariant negative-definite inner product on a compact Lie algebra $\mathfrak{g}$ (for $\mathfrak{su}(N)$ with anti-Hermitian matrices $T_a$ normalized by $\operatorname{Tr}(T_a T_b) = -\frac{1}{2}\delta_{ab}$, or Hermitian physics generators $t_a$ with $\operatorname{Tr}(t_a t_b) = \frac{1}{2}\delta_{ab}$). On Euclidean $\mathbb{R}^d$ (or Minkowski $\mathbb{R}^{1, d-1}$ with appropriate sign), the **Yang-Mills action** is
$$S_{\mathrm{YM}}[A] = -\frac{1}{2g^2}\int_M \operatorname{Tr}(F \wedge \star F) = \frac{1}{4g^2}\int_M F_{\mu\nu}^a F^{a\mu\nu}\sqrt{|g|}\,d^d x.$$
Because $F_{\mu\nu}$ scales as $L^{-2}$ and $d^d x$ scales as $L^d$, under a spatial dilation $x \mapsto \lambda x$ ($A_\mu(x) \mapsto \lambda A_\mu(\lambda x)$) the action scales as $S_{\mathrm{YM}} \mapsto \lambda^{4 - d} S_{\mathrm{YM}}$! In **$d = 4$ dimensions** — and ONLY in $d = 4$ — the Yang-Mills action is **conformally invariant** ($\lambda^0 = 1$) and the coupling constant $g$ is dimensionless!

## Nonlinear Yang-Mills field equations and covariant current conservation

Varying $S_{\mathrm{YM}}[A]$ with respect to $A \to A + \delta A$ yields $\delta F = d_A(\delta A)$, and integrating by parts produces the **Yang-Mills field equations**:
$$d_A(\star F) = 0 \quad (\text{in vacuum}), \qquad D_\mu F^{\mu\nu} = \partial_\mu F^{\mu\nu} + [A_\mu, F^{\mu\nu}] = J^\nu \quad (\text{with source }J^\nu).$$
Because $D_\nu D_\mu F^{\mu\nu} = \frac{1}{2}[D_\nu, D_\mu]F^{\mu\nu} = \frac{1}{2}[F_{\nu\mu}, F^{\mu\nu}] = 0$ identically by antisymmetry, the Yang-Mills equations automatically enforce **covariant current conservation** $D_\nu J^\nu = 0$ (replacing ordinary Maxwell conservation $\partial_\nu J^\nu = 0$).

## Definition

Let $P \to (M^d, g)$ be a principal $G$-bundle with compact structure group $G$ and connection $A \in \Omega^1(U; \mathfrak{g})$ (anti-Hermitian generators $\operatorname{Tr}(T_a T_b) = -\frac{1}{2}\delta_{ab}$). Its **curvature two-form** is $F = dA + A \wedge A$. On a Riemannian $d$-manifold (Euclidean signature), the **Yang-Mills functional** is
$$S_{\mathrm{YM}}[A] = \frac{1}{4g^2}\int_M F_{\mu\nu}^a F^{a\mu\nu}\sqrt{g}\,d^d x = -\frac{1}{2g^2}\int_M \operatorname{Tr}(F \wedge \star F).$$
A connection $A$ is a **Yang-Mills connection** if it is a critical point of $S_{\mathrm{YM}}$, solving $d_A(\star F) = 0$.

## Theorem

**Yang-Mills Euler-Lagrange Equations and Bianchi Identity.** Let $A$ be a smooth connection on a principal $G$-bundle over a compact oriented Riemannian (or Lorentzian) $d$-manifold $(M, g)$ without boundary (or with vanishing variation on $\partial M$).
1. **Bianchi identity**: $d_A F = dF + [A \wedge F] = 0$ holds identically for every connection $A$.
2. **Euler-Lagrange equation**: $A$ is a stationary point of $S_{\mathrm{YM}}[A]$ if and only if $d_A(\star F) = 0$ (in components, $D_\mu F^{\mu\nu} = 0$).
3. **Conformal invariance in $d = 4$**: On a 4-manifold, replacing $g$ by $\tilde{g} = \Omega^2 g$ ($\Omega > 0$) leaves $S_{\mathrm{YM}}[A]$ and the Yang-Mills equations strictly invariant.

## Proof

For (1), compute $dF = d(dA + A \wedge A) = 0 + dA \wedge A - A \wedge dA$ (since $A$ is a one-form). Meanwhile $[A \wedge F] = A \wedge F - F \wedge A$ (for Lie-algebra-valued forms of degrees 1 and 2). Substitute $F = dA + A \wedge A$:
$$d_A F = (dA \wedge A - A \wedge dA) + A \wedge (dA + A \wedge A) - (dA + A \wedge A)\wedge A = A \wedge A \wedge A - A \wedge A \wedge A = 0.$$
Hence $d_A F = 0$ identically!

For (2), vary $A_\epsilon = A + \epsilon \eta$ for any compactly supported $\eta \in \Omega^1(M; \mathrm{ad}\,P)$. The curvature expands as
$$F(A + \epsilon\eta) = d(A + \epsilon\eta) + (A + \epsilon\eta)\wedge(A + \epsilon\eta) = F + \epsilon(d\eta + A \wedge \eta + \eta \wedge A) + O(\epsilon^2) = F + \epsilon\,d_A\eta + O(\epsilon^2).$$
Using symmetry of the inner product $\int \operatorname{Tr}(\alpha \wedge \star \beta) = \int \operatorname{Tr}(\beta \wedge \star \alpha)$ and $\mathrm{Ad}$-invariance $\operatorname{Tr}([A \wedge \eta]\wedge \star F) = -\operatorname{Tr}(\eta \wedge [A \wedge \star F])$:
$$\left.\frac{d}{d\epsilon}\right|_{\epsilon=0} S_{\mathrm{YM}}[A + \epsilon\eta] = -\frac{1}{g^2}\int_M \operatorname{Tr}\bigl((d_A\eta) \wedge \star F\bigr) = -\frac{1}{g^2}\int_M d\operatorname{Tr}(\eta \wedge \star F) + \frac{1}{g^2}\int_M \operatorname{Tr}\bigl(\eta \wedge d_A(\star F)\bigr).$$
The total derivative vanishes by Stokes' theorem. Because $\eta$ is arbitrary and $-\operatorname{Tr}$ is positive definite, $\delta S_{\mathrm{YM}} = 0$ holds if and only if $d_A(\star F) = 0$.

For (3), on a $d$-manifold the Hodge star on $p$-forms scales under $\tilde{g} = \Omega^2 g$ by $\tilde{\star}\alpha = \Omega^{d - 2p}\star\alpha$. For the curvature two-form ($p = 2$), $\tilde{\star}F = \Omega^{d - 4}\star F$. When $d = 4$, $\Omega^{4 - 4} = 1$, so $\tilde{\star}F = \star F$ identically, leaving both $S_{\mathrm{YM}}$ and $d_A(\star F) = 0$ conformally invariant!

## Worked example

Consider an $\mathrm{SU}(2)$ gauge field in Euclidean $\mathbb{R}^4$ with coupling $g = 2$ and uniform constant field strength components $F_{12}^3 = 4$, $F_{34}^3 = 3$ (all other $F_{\mu\nu}^a = 0$ for $\mu < \nu$). Remembering that the sum $F_{\mu\nu}^a F^{a\mu\nu}$ runs over ALL ordered pairs $(\mu, \nu)$, each unordered pair $\mu < \nu$ enters twice:
$$F_{\mu\nu}^a F^{a\mu\nu} = 2\bigl((F_{12}^3)^2 + (F_{34}^3)^2\bigr) = 2(16 + 9) = 50.$$
Thus the Euclidean Yang-Mills action density is
$$\mathcal{L}_{\mathrm{YM}} = \frac{1}{4g^2}F_{\mu\nu}^a F^{a\mu\nu} = \frac{50}{4(4)} = \frac{50}{16} = 3.125.$$
Over a four-dimensional box of volume $V_4 = 8$, the total action is $S_{\mathrm{YM}} = 3.125 \times 8 = 25$.

## Counterexample

In any dimension $d \neq 4$, the Yang-Mills functional is **NOT conformally invariant** and **Derrick's scaling theorem** forbids finite-action nontrivial static/Euclidean Yang-Mills solutions on $\mathbb{R}^d$! Under $A_\lambda(x) = \lambda A(\lambda x)$, $S_{\mathrm{YM}}[A_\lambda] = \lambda^{4-d} S_{\mathrm{YM}}[A]$. Differentiating at $\lambda = 1$ gives $\left.\frac{d}{d\lambda}\right|_{\lambda=1} S_{\mathrm{YM}}[A_\lambda] = (4 - d)S_{\mathrm{YM}}[A] = 0$ for any finite-action critical point! When $d \neq 4$, this forces $S_{\mathrm{YM}}[A] = 0$, hence $F \equiv 0$ (pure gauge)! Only at the critical dimension $d = 4$ (where $4 - d = 0$) can nontrivial finite-action Yang-Mills instantons exist!

### Common mistake

Students often forget the factor of 2 between summing over all ordered index pairs $\sum_{\mu, \nu} F_{\mu\nu}^a F^{a\mu\nu}$ and unordered pairs $\sum_{\mu < \nu} (F_{\mu\nu}^a)^2$, writing $\frac{1}{4g^2}\sum_{\mu < \nu} (F_{\mu\nu}^a)^2$ instead of $\frac{1}{2g^2}\sum_{\mu < \nu}(F_{\mu\nu}^a)^2$. Because $F_{\mu\nu} = -F_{\nu\mu}$, each independent field component ($\mathbf{E}^a$ and $\mathbf{B}^a$) appears twice in $\frac{1}{4}F_{\mu\nu}^a F^{a\mu\nu} = \frac{1}{2}(|\mathbf{B}^a|^2 - |\mathbf{E}^a|^2)$ in Minkowski space (or $+\frac{1}{2}(|\mathbf{B}^a|^2 + |\mathbf{E}^a|^2)$ in Euclidean space).

## Related concepts

This lesson builds on Principal bundles, gauge potentials and covariant derivatives, Curvature forms on bundles and Covariant Maxwell equations and field invariants. It provides the foundation for Self-dual Yang-Mills fields and BPST instantons.
