# Principal bundles, gauge potentials and covariant derivatives

Electromagnetism and the Standard Model of particle physics share a single geometric language: **gauge theory on principal $G$-bundles**. A matter field such as a quark or electron does not take values in a fixed global copy of $\mathbb{C}^N$; rather, its internal phase or color space is a fiber attached to each spacetime point $x \in M$; comparing values at neighboring points requires a **connection** (gauge potential) $A_\mu$ valued in the Lie algebra $\mathfrak{g}$ of the structure group $G$ ($\mathrm{U}(1)$, $\mathrm{SU}(2)$ or $\mathrm{SU}(3)$). Local gauge transformations are simply changes of local trivialization (bundle sections), explaining why $A_\mu$ transforms **inhomogeneously** while the **gauge covariant derivative** $D_\mu\psi = (\partial_\mu + A_\mu)\psi$ transforms strictly homogeneously!

## Principal G-bundles, local sections and transition functions

A **principal $G$-bundle** $\pi \colon P \to M$ is a smooth manifold $P$ equipped with a free right action of a Lie group $G$ whose orbits are the fibers $P_x = \pi^{-1}(x) \cong G$ over spacetime $M$. Over an open cover $\{U_\alpha\}$ of $M$, choosing local sections $s_\alpha \colon U_\alpha \to P$ identifies $\pi^{-1}(U_\alpha) \cong U_\alpha \times G$. On overlaps $U_\alpha \cap U_\beta$, two sections are related by a smooth **transition function** (gauge transformation) $g_{\alpha\beta} \colon U_\alpha \cap U_\beta \to G$ via $s_\beta(x) = s_\alpha(x)\cdot g_{\alpha\beta}(x)$, obeying the cocycle identity $g_{\alpha\beta}g_{\beta\gamma} = g_{\alpha\gamma}$. Matter fields in a representation $\rho \colon G \to \mathrm{GL}(V)$ are sections of the **associated vector bundle** $E = P \times_\rho V$, represented locally by $V$-valued functions $\psi_\alpha \colon U_\alpha \to V$ glued by $\psi_\beta = \rho(g_{\alpha\beta})^{-1}\psi_\alpha$ (or $g\psi$ under active left conventions).

## Connection one-forms and inhomogeneous gauge transformations

An **Ehresmann connection** on $P$ is a $\mathfrak{g}$-valued one-form $\omega \in \Omega^1(P; \mathfrak{g})$ satisfying equivariance $R_g^{*}\omega = \mathrm{Ad}_{g^{-1}}\omega$ and reproducing vertical generators $\omega(\xi_P) = \xi$. Pulling $\omega$ down to spacetime $U_\alpha$ via a local section $s_\alpha$ defines the **local gauge potential** $A_\alpha = s_\alpha^{*}\omega \in \Omega^1(U_\alpha; \mathfrak{g})$ (in physics notation with coupling $g_s$ and Hermitian generators, $A^{\mathrm{math}} = -i g_s A^{\mathrm{phys}}_\mu dx^\mu$; here we use the anti-Hermitian mathematical convention $D_\mu = \partial_\mu + A_\mu$ so no extraneous $i$ factors clutter the identities). Under a local gauge transformation $g \colon U \to G$ sending $s \mapsto s' = s\cdot g$, the gauge potential transforms **inhomogeneously**:
$$A' = g^{-1} A g + g^{-1} dg.$$
For abelian $G = \mathrm{U}(1)$ with $g = e^{i\chi(x)}$ and $A = -i e A^{\mathrm{EM}}$, this reduces directly to Maxwell's familiar gauge shift $(A^{\mathrm{EM}})'_\mu = A^{\mathrm{EM}}_\mu - \frac{1}{e}\partial_\mu\chi$!

## Covariant derivatives and parallel transport (Wilson lines)

Because ordinary partial derivatives $\partial_\mu(g^{-1}\psi) = g^{-1}\partial_\mu\psi + (\partial_\mu g^{-1})\psi$ produce an unwanted $\partial_\mu g^{-1}$ term, we replace $\partial_\mu$ by the **covariant derivative** $D_\mu \psi = \partial_\mu \psi + A_\mu \psi$ (in the defining matrix representation). The inhomogeneous $g^{-1}\partial_\mu g$ piece in $A'_\mu$ cancels $(\partial_\mu g^{-1})g$ identically, ensuring $D'_\mu\psi' = g^{-1}(D_\mu\psi)$! Integrating $D_{\dot{\gamma}}\psi = 0$ along a spacetime curve $\gamma \colon [0, 1] \to M$ produces the **parallel transporter (Wilson line)** $W(\gamma) = \mathcal{P}\exp\!\left(-\int_\gamma A\right) \in G$, whose trace around a closed loop $W(C) = \operatorname{Tr}\mathcal{P}\exp(-\oint_C A)$ is strictly gauge-invariant!

## Definition

Let $\pi \colon P \to M$ be a principal $G$-bundle with connection one-form $\omega \in \Omega^1(P; \mathfrak{g})$ and local section $s \colon U \to P$. The **local gauge potential** is $A = s^{*}\omega = A_\mu dx^\mu \in \Omega^1(U; \mathfrak{g})$. For a matter field $\psi \colon U \to V$ in a matrix representation of $G$, the **gauge covariant derivative** is
$$D_\mu \psi = \partial_\mu \psi + A_\mu \psi.$$
A **local gauge transformation** $g \colon U \to G$ acts by $\psi' = g^{-1}\psi$ and $A'_\mu = g^{-1}A_\mu g + g^{-1}\partial_\mu g$ (or equivalently $\psi' = g\psi$ and $A'_\mu = g A_\mu g^{-1} - (\partial_\mu g)g^{-1}$).

## Theorem

**Gauge Covariance of $D_\mu$ and Ricci Identity.** Under a smooth local gauge transformation $g \colon U \to G$ with $\psi' = g^{-1}\psi$ and $A'_\mu = g^{-1}A_\mu g + g^{-1}\partial_\mu g$:
1. $(D'_\mu \psi') = g^{-1}(D_\mu \psi)$ for every smooth matter field $\psi$;
2. The commutator of covariant derivatives is purely algebraic (zeroth-order in $\psi$):
$$[D_\mu, D_\nu]\psi = F_{\mu\nu}\psi, \qquad F_{\mu\nu} = \partial_\mu A_\nu - \partial_\nu A_\mu + [A_\mu, A_\nu],$$
and $F_{\mu\nu}$ transforms **homogeneously** in the adjoint representation: $F'_{\mu\nu} = g^{-1} F_{\mu\nu} g$.

## Proof

For (1), differentiate $g^{-1}g = I$ to obtain $(\partial_\mu g^{-1})g + g^{-1}(\partial_\mu g) = 0$, hence $\partial_\mu g^{-1} = -g^{-1}(\partial_\mu g)g^{-1}$. Now compute $D'_\mu\psi'$ directly:
$$D'_\mu\psi' = \partial_\mu(g^{-1}\psi) + (g^{-1}A_\mu g + g^{-1}\partial_\mu g)(g^{-1}\psi)$$
$$= (\partial_\mu g^{-1})\psi + g^{-1}(\partial_\mu\psi) + g^{-1}A_\mu\psi + g^{-1}(\partial_\mu g)g^{-1}\psi.$$
Using $\partial_\mu g^{-1} + g^{-1}(\partial_\mu g)g^{-1} = 0$, the first and fourth terms cancel identically, leaving
$$D'_\mu\psi' = g^{-1}(\partial_\mu\psi + A_\mu\psi) = g^{-1}(D_\mu\psi).$$

For (2), expand $[D_\mu, D_\nu]\psi = (\partial_\mu + A_\mu)(\partial_\nu\psi + A_\nu\psi) - (\mu \leftrightarrow \nu)$:
$$D_\mu D_\nu\psi = \partial_\mu\partial_\nu\psi + (\partial_\mu A_\nu)\psi + A_\nu\partial_\mu\psi + A_\mu\partial_\nu\psi + A_\mu A_\nu\psi.$$
Subtracting the $(\mu \leftrightarrow \nu)$ expression cancels $\partial_\mu\partial_\nu\psi$ and both first-derivative terms $A_\nu\partial_\mu\psi + A_\mu\partial_\nu\psi$ identically, leaving
$$[D_\mu, D_\nu]\psi = \bigl(\partial_\mu A_\nu - \partial_\nu A_\mu + A_\mu A_\nu - A_\nu A_\mu\bigr)\psi = F_{\mu\nu}\psi.$$
Finally, because $D'_\mu\psi' = g^{-1}D_\mu\psi$, applying $D'_\nu$ twice gives $F'_{\mu\nu}\psi' = [D'_\mu, D'_\nu](g^{-1}\psi) = g^{-1}[D_\mu, D_\nu]\psi = g^{-1}F_{\mu\nu}\psi = (g^{-1}F_{\mu\nu}g)\psi'$ for all $\psi$, proving $F'_{\mu\nu} = g^{-1}F_{\mu\nu}g$.

## Worked example

Consider an $\mathrm{SU}(2)$ gauge theory ($\dim \mathfrak{su}(2) = 3$) with anti-Hermitian basis $T_a = -\frac{i}{2}\sigma_a$ satisfying $[T_a, T_b] = \varepsilon_{abc} T_c$ (so $T_1 T_2 - T_2 T_1 = T_3$). Take a **constant** (spatially uniform!) non-abelian gauge potential $A_1 = 2 T_1$, $A_2 = 3 T_2$ and $A_0 = A_3 = 0$. Even though ALL partial derivatives $\partial_\mu A_\nu = 0$ vanish identically, compute the field strength $F_{12}$:
$$F_{12} = \partial_1 A_2 - \partial_2 A_1 + [A_1, A_2] = 0 - 0 + [2T_1, 3T_2] = 6[T_1, T_2] = 6 T_3 \neq 0!$$
Now consider a **pure gauge** potential $A_\mu = g^{-1}\partial_\mu g$ for any smooth $g \colon \mathbb{R}^4 \to \mathrm{SU}(2)$: because $A$ is the gauge transform of $A_0 = 0$, the homogeneous law immediately gives $F_{\mu\nu} = g^{-1}(0)g = 0$ identically!

## Counterexample

If a gauge potential is transformed **homogeneously** ($A'_\mu = g^{-1}A_\mu g$, omitting the inhomogeneous $g^{-1}\partial_\mu g$ term), then $D'_\mu\psi' = g^{-1}D_\mu\psi + (\partial_\mu g^{-1})\psi$ fails gauge covariance whenever $g(x)$ is non-constant (local gauge symmetry breaks down to global rigid symmetry)! Furthermore, while in abelian $\mathrm{U}(1)$ electromagnetism any spatially constant $A_\mu$ has $F_{\mu\nu} = 0$ and is pure gauge, in **non-abelian** $\mathrm{SU}(N)$ ($N \ge 2$) the worked example above ($A_1 = 2T_1, A_2 = 3T_2$) has $F_{12} = 6T_3 \neq 0$ and is NOT gauge-equivalent to $A = 0$!

### Common mistake

Students frequently assume that a principal $G$-bundle $P \to M$ is globally a product $M \times G$, so a single smooth gauge potential $A_\mu$ covers all of $M$. On a base manifold with nontrivial topology such as $S^2$ (Dirac magnetic monopole) or $S^4$ (Yang-Mills instanton), a nontrivial principal bundle admits **no global section**: $A_\mu$ must be defined separately on patches $U_N, U_S$ and glued on the equator by a topologically nontrivial transition function $g_{NS}$!

## Related concepts

This lesson builds on Ehresmann connections on principal bundles and Relativistic electromagnetic field tensor. It provides the foundation for Yang-Mills curvature, action and field equations.
