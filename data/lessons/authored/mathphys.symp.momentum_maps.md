# Hamiltonian group actions and equivariant momentum maps

Noether's theorem in symplectic geometry takes a remarkably clean geometric form: a continuous symmetry group $G$ acting by symplectomorphisms generates a conserved vector-valued observable $\mu \colon M \to \mathfrak{g}^{*}$ called the momentum map. Linear momentum arises from translations, angular momentum from $\mathrm{SO}(3)$ rotations and electric charge from $\mathrm{U}(1)$ phase rotations. Requiring the momentum map to be equivariant with respect to the coadjoint action ensures that its components realize the Lie algebra $\mathfrak{g}$ faithfully inside the Poisson algebra of phase-space observables without anomalous central terms.

## Symplectic actions and infinitesimal generators

Let a Lie group $G$ with Lie algebra $\mathfrak{g}$ act smoothly on $(M, \omega)$ by diffeomorphisms $\Psi_g \colon M \to M$. The action is **symplectic** if $\Psi_g^{*}\omega = \omega$ for all $g \in G$. Every Lie algebra element $\xi \in \mathfrak{g}$ generates a fundamental vector field $\xi_M \in \mathfrak{X}(M)$ defined by $\xi_M(x) = \left.\frac{d}{dt}\right|_{t=0} \Psi_{\exp(t\xi)}(x)$. Because $\Psi_{\exp(t\xi)}$ preserves $\omega$, we have $\mathcal{L}_{\xi_M}\omega = 0$, so the one-form $\iota_{\xi_M}\omega$ is closed; the action is **Hamiltonian** when $\iota_{\xi_M}\omega$ is globally exact and equals $d\langle \mu, \xi \rangle$ for a smooth map $\mu \colon M \to \mathfrak{g}^{*}$ that intertwines $G$-actions.

## Equivariance and comomentum Lie algebra homomorphisms

A momentum map $\mu \colon M \to \mathfrak{g}^{*}$ is **$\mathrm{Ad}^{*}$-equivariant** if $\mu(\Psi_g(x)) = \mathrm{Ad}^{*}_g(\mu(x))$ for all $g \in G$ and $x \in M$, where $\langle \mathrm{Ad}^{*}_g \nu, \xi \rangle = \langle \nu, \mathrm{Ad}_{g^{-1}}\xi \rangle$. Equivalently, for connected $G$, the comomentum map $\mu^{*} \colon \mathfrak{g} \to C^{\infty}(M)$ given by $\mu^{*}(\xi)(x) = \langle \mu(x), \xi \rangle$ is a Lie algebra homomorphism: $\{\mu^{*}(\xi), \mu^{*}(\eta)\} = \mu^{*}([\xi, \eta])$ (under our sign convention where $\xi_M = X_{\mu^{*}(\xi)}$ satisfies $[\xi_M, \eta_M] = -[\xi, \eta]_M$). For $\mathrm{SO}(3)$ acting on $T^{*}\mathbb{R}^3$, this recovers the angular momentum bracket $\{L_i, L_j\} = \varepsilon_{ijk} L_k$.

## Symplectic Noether theorem and cotangent lifts

If a Hamiltonian $H \in C^{\infty}(M)$ is $G$-invariant ($H \circ \Psi_g = H$), then every component $\mu^{*}(\xi)$ is conserved along the flow of $X_H$. Moreover, every smooth action of $G$ on a configuration manifold $Q$ lifts canonically to a Hamiltonian action on $T^{*}Q$ with explicit equivariant momentum map $\langle \mu(q, p), \xi \rangle = \langle p, \xi_Q(q) \rangle$, instantly reproducing both linear and angular momentum formulas from a single identity.

## Definition

A symplectic action $\Psi \colon G \times M \to M$ on $(M, \omega)$ is **Hamiltonian** if there exists a smooth **momentum map** $\mu \colon M \to \mathfrak{g}^{*}$ such that:
1. For every $\xi \in \mathfrak{g}$, the component $\mu^{\xi}(x) = \langle \mu(x), \xi \rangle$ satisfies $\iota_{\xi_M}\omega = d\mu^{\xi}$ (i.e., $X_{\mu^\xi} = \xi_M$);
2. $\mu$ is **equivariant**: $\mu(\Psi_g(x)) = \mathrm{Ad}^{*}_g(\mu(x))$ for all $g \in G$ and $x \in M$.

## Theorem

**Symplectic Noether Theorem.** Let $\Psi \colon G \times M \to M$ be a Hamiltonian action on $(M, \omega)$ with momentum map $\mu \colon M \to \mathfrak{g}^{*}$. If $H \in C^{\infty}(M)$ is $G$-invariant ($H \circ \Psi_g = H$ for all $g \in G$), then $\mu$ is constant along every integral curve of $X_H$.

## Proof

Let $\phi_t$ be the flow of $X_H$ and fix an arbitrary $\xi \in \mathfrak{g}$. Since $H$ is $G$-invariant, differentiating $H(\Psi_{\exp(s\xi)}(x)) = H(x)$ at $s = 0$ yields $dH(\xi_M) = 0$. Now differentiate the component $\mu^{\xi}(\phi_t(x))$ with respect to $t$:
$$\frac{d}{dt}\mu^{\xi}(\phi_t(x)) = d\mu^{\xi}(X_H) = \omega(X_{\mu^\xi}, X_H) = \omega(\xi_M, X_H) = -\omega(X_H, \xi_M) = -dH(\xi_M) = 0,$$
where we used $\iota_{\xi_M}\omega = d\mu^{\xi}$, skew-symmetry of $\omega$ and $\iota_{X_H}\omega = dH$. Because $\frac{d}{dt}\langle \mu(\phi_t(x)), \xi \rangle = 0$ for every $\xi \in \mathfrak{g}$, the full $\mathfrak{g}^{*}$-valued map $\mu(\phi_t(x)) = \mu(x)$ is invariant along the flow.

## Worked example

Consider the rotation group $G = \mathrm{SO}(3)$ acting on $Q = \mathbb{R}^3$ and lifted to $T^{*}\mathbb{R}^3 \cong \mathbb{R}^6$. Identifying $\mathfrak{so}(3) \cong \mathbb{R}^3$ via $\xi \mapsto \boldsymbol{\omega} \times (\cdot)$, the fundamental vector field on $Q$ is $\xi_Q(\mathbf{q}) = \boldsymbol{\omega} \times \mathbf{q}$. The cotangent-lift momentum map evaluates to
$$\langle \mu(\mathbf{q}, \mathbf{p}), \boldsymbol{\omega} \rangle = \mathbf{p} \cdot (\boldsymbol{\omega} \times \mathbf{q}) = \boldsymbol{\omega} \cdot (\mathbf{q} \times \mathbf{p}),$$
so $\mu(\mathbf{q}, \mathbf{p}) = \mathbf{L} = \mathbf{q} \times \mathbf{p}$. At $\mathbf{q} = (2, -1, 3)$ and $\mathbf{p} = (4, 1, -2)$, the momentum map value is
$$\mathbf{L} = ((-1)(-2) - 3(1),\; 3(4) - 2(-2),\; 2(1) - (-1)(4)) = (-1, 16, 6).$$
For any central-force Hamiltonian $H(\mathbf{q}, \mathbf{p}) = \frac{|\mathbf{p}|^2}{2m} + V(|\mathbf{q}|)$, $\mathrm{SO}(3)$-invariance guarantees all three components $(-1, 16, 6)$ remain constant.

## Counterexample

Not every symplectic action admits a momentum map, and not every momentum map is equivariant. First, let $G = S^1$ act on the symplectic torus $(T^2, d\theta^1 \wedge d\theta^2)$ by translations $\Psi_\alpha(\theta^1, \theta^2) = (\theta^1 + \alpha, \theta^2)$. The action is symplectic with generator $\xi_M = \partial_{\theta^1}$ and $\iota_{\xi_M}\omega = d\theta^2$, which is closed yet not exact on $T^2$ (since $\oint d\theta^2 = 2\pi \neq 0$), so no global momentum map exists. Second, let $G = \mathbb{R}^2$ act on $(\mathbb{R}^2, dq \wedge dp)$ by phase-space translations $\Psi_{(a, b)}(q, p) = (q + a, p + b)$. The momentum map $\mu(q, p) = (p, -q)$ satisfies $\iota_{\xi_M}\omega = d\mu^\xi$, yet $\{\mu^{(1,0)}, \mu^{(0,1)}\} = \{p, -q\} = 1 \neq 0 = \mu^{[(1,0),(0,1)]}$; this non-equivariance is measured by a nontrivial Lie algebra 2-cocycle $c \in H^2(\mathbb{R}^2, \mathbb{R})$.

### Common mistake

Learners often assume that a symplectic action of a connected Lie group automatically has a conserved momentum map. Two separate obstructions exist: first cohomology $H^1_{\mathrm{dR}}(M)$ can block the existence of $\mu$ (as on $T^2$), and second Lie algebra cohomology $H^2(\mathfrak{g}, \mathbb{R})$ can block equivariance of $\mu$ (as for phase-space translations on $\mathbb{R}^2$).

## Related concepts

This lesson builds on Poisson brackets and Poisson manifolds and Adjoint and coadjoint representations. It provides the foundation for Marsden-Weinstein symplectic reduction.
