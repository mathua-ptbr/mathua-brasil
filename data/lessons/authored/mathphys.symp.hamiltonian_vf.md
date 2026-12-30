# Hamiltonian vector fields and Liouville volume

In Hamiltonian mechanics, every smooth observable $H$ on phase space generates a deterministic dynamical evolution through its Hamiltonian vector field $X_H$. Geometrically, $X_H$ is obtained by dualizing the differential $dH$ through the symplectic two-form rather than through a Riemannian metric. This skew-symmetric dualization produces two universal conservation laws for every autonomous Hamiltonian system: the Hamiltonian itself stays constant along trajectories and the flow preserves both the symplectic form and the Liouville phase-space volume.

## Musical duality and Hamilton's equations

Because $\omega$ is nondegenerate, the contraction map $X \mapsto \iota_X \omega$ is an isomorphism from vector fields to one-forms. Defining $X_H$ by $\iota_{X_H}\omega = dH$ produces an intrinsic coordinate-free formulation of Hamilton's equations. In Darboux coordinates where $\omega = \sum_{i=1}^n dq^i \wedge dp_i$, writing $X_H = \sum_{i=1}^n (\dot{q}^i \partial_{q^i} + \dot{p}_i \partial_{p_i})$ gives $\iota_{X_H}\omega = \sum_{i=1}^n (\dot{q}^i dp_i - \dot{p}_i dq^i)$. Matching coefficients with $dH = \sum_{i=1}^n ((\partial H/\partial q^i)\,dq^i + (\partial H/\partial p_i)\,dp_i)$ yields $\dot{q}^i = \partial H/\partial p_i$ and $\dot{p}_i = -\partial H/\partial q^i$.

## Energy conservation and preservation of the symplectic form

Along any integral curve $\gamma(t)$ of $X_H$, the rate of change of $H$ is $dH(X_H) = \omega(X_H, X_H) = 0$ directly by skew-symmetry of $\omega$. Even more strongly, Cartan's magic formula shows that the Lie derivative of $\omega$ along $X_H$ vanishes identically: $\mathcal{L}_{X_H}\omega = d(\iota_{X_H}\omega) + \iota_{X_H}d\omega = d(dH) + 0 = 0$. Therefore the time-$t$ Hamiltonian flow $\phi_t$ satisfies $\phi_t^{*}\omega = \omega$ wherever it is defined, making every Hamiltonian flow a one-parameter family of symplectomorphisms.

## Liouville's theorem on phase-space volume

Since $\phi_t^{*}\omega = \omega$ and pullback distributes over exterior products, the Liouville volume form $\Omega = \omega^n/n!$ is preserved by the flow: $\phi_t^{*}\Omega = \Omega$. Equivalently, the divergence of $X_H$ with respect to $\Omega$ is zero ($\operatorname{div}_\Omega(X_H) = 0$). In statistical mechanics, Liouville's theorem ensures that a cloud of initial microstates may filament and stretch dramatically in phase space yet maintains its exact $2n$-dimensional volume for all time.

## Definition

Let $(M, \omega)$ be a $2n$-dimensional symplectic manifold and let $H \in C^{\infty}(M)$ be a smooth function (the **Hamiltonian**, with energy units in mechanics). The **Hamiltonian vector field** $X_H \in \mathfrak{X}(M)$ is the unique smooth vector field satisfying
$$\iota_{X_H}\omega = dH$$
(sign convention: $\omega(X_H, Y) = dH(Y)$ for all $Y \in \mathfrak{X}(M)$). The **Liouville volume form** is the nowhere-vanishing $2n$-form
$$\Omega = \frac{1}{n!}\omega^{n} = (-1)^{n(n-1)/2}\,dq^1 \wedge \dots \wedge dq^n \wedge dp_1 \wedge \dots \wedge dp_n.$$

## Theorem

**Liouville's Theorem.** Let $(M, \omega)$ be a $2n$-dimensional symplectic manifold, $H \in C^{\infty}(M)$ and $\phi_t$ the local flow of $X_H$. Then for every $t$ where $\phi_t$ is defined:
1. $H \circ \phi_t = H$ (conservation of energy),
2. $\phi_t^{*}\omega = \omega$ (symplecticity of the flow),
3. $\phi_t^{*}\Omega = \Omega$ and for any measurable phase-space region $D$ with $\phi_t(D)$ defined, $\operatorname{Vol}_\Omega(\phi_t(D)) = \operatorname{Vol}_\Omega(D)$.

## Proof

For (1), differentiate $H(\phi_t(x))$ with respect to $t$:
$$\frac{d}{dt} H(\phi_t(x)) = dH_{\phi_t(x)}(X_H(\phi_t(x))) = \omega_{\phi_t(x)}(X_H, X_H) = 0$$
because $\omega$ is skew-symmetric.

For (2), compute the time derivative of the pullback $\phi_t^{*}\omega$ using Cartan's magic formula:
$$\frac{d}{dt}(\phi_t^{*}\omega) = \phi_t^{*}(\mathcal{L}_{X_H}\omega) = \phi_t^{*}\!\left(d(\iota_{X_H}\omega) + \iota_{X_H}d\omega\right).$$
Substituting $\iota_{X_H}\omega = dH$ and $d\omega = 0$ gives $d(dH) + 0 = 0$ since $d^2 = 0$. Thus $\phi_t^{*}\omega$ is constant in $t$, and evaluating at $t = 0$ gives $\phi_t^{*}\omega = \phi_0^{*}\omega = \omega$.

For (3), pullback commutes with the wedge product, so
$$\phi_t^{*}\Omega = \frac{1}{n!}(\phi_t^{*}\omega)^n = \frac{1}{n!}\omega^n = \Omega.$$
By the change-of-variables formula for differential forms on oriented manifolds, $\int_{\phi_t(D)} \Omega = \int_D \phi_t^{*}\Omega = \int_D \Omega$.

## Worked example

Let $M = \mathbb{R}^2$ with $\omega = dq \wedge dp$ and an anharmonic oscillator Hamiltonian $H(q, p) = \frac{p^2}{2m} + \frac{1}{2}kq^2 + \frac{1}{4}\lambda q^4$ with $m = 2$, $k = 6$ and $\lambda = 4$. The differential is $dH = (6q + 4q^3)\,dq + \frac{p}{2}\,dp$. Solving $\iota_{X_H}\omega = \dot{q}\,dp - \dot{p}\,dq = dH$ gives
$$X_H(q, p) = \left(\frac{p}{2},\; -(6q + 4q^3)\right).$$
At $(q, p) = (2, 8)$, the velocity vector is $X_H(2, 8) = (4, -(12 + 32)) = (4, -44)$. Checking energy conservation explicitly: $dH(X_H) = (44)(4) + (4)(-44) = 0$. Checking phase-space divergence: $\partial_q(p/2) + \partial_p(-6q - 4q^3) = 0 + 0 = 0$, confirming Liouville volume conservation.

## Counterexample

Not every volume-preserving vector field is Hamiltonian, and not every locally symplectic vector field is globally Hamiltonian. First, on $\mathbb{R}^4$ with $\omega_0 = dq^1 \wedge dp_1 + dq^2 \wedge dp_2$, the linear vector field $V = (q^1, -q^2, p_1, -p_2)$ has divergence $1 - 1 + 1 - 1 = 0$, so its flow preserves the four-dimensional Liouville volume $\Omega$; yet $\mathcal{L}_V\omega_0 = 2\,dq^1 \wedge dp_1 - 2\,dq^2 \wedge dp_2 \neq 0$, so $V$ is not symplectic and cannot be Hamiltonian. Second, on the flat torus $T^2 = \mathbb{R}^2/\mathbb{Z}^2$ with $\omega = d\theta^1 \wedge d\theta^2$, the constant vector field $X = \partial_{\theta^1}$ satisfies $\mathcal{L}_X\omega = 0$ because $\iota_X\omega = d\theta^2$ is closed, yet $d\theta^2$ is not exact on $T^2$ so $X$ has no global Hamiltonian $H \in C^{\infty}(T^2)$.

### Common mistake

A common misconception is to equate Liouville volume preservation ($\operatorname{div} X = 0$) with being a Hamiltonian flow. In two dimensions ($n = 1$), $\Omega = \omega$ so volume preservation coincides with local symplecticity; for $n \ge 2$ ($2n \ge 4$), preserving the $2n$-form $\omega^n$ is strictly weaker than preserving the two-form $\omega$, which is why symplectic capacities such as Gromov's nonsqueezing theorem restrict Hamiltonian flows far more tightly than volume preservation alone.

## Related concepts

This lesson builds on Symplectic manifolds and nondegenerate two-forms. It provides the foundation for Poisson brackets and Poisson manifolds.
