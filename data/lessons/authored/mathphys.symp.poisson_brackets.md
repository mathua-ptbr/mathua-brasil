# Poisson brackets and Poisson manifolds

Hamiltonian mechanics does not require an ambient nondegenerate two-form to write down equations of motion for observables: the essential algebraic object is the Poisson bracket $\{f, g\}$, which turns the algebra of smooth observables $C^{\infty}(M)$ into a Lie algebra that simultaneously acts as a derivation in each argument. On a symplectic manifold, the bracket is induced directly by $\omega$; more generally, Poisson manifolds allow degenerate brackets whose rank varies from point to point, encompassing rigid-body Euler equations on $\mathfrak{so}(3)^{*}$ and Lie-Poisson systems where symplectic structures cannot exist globally.

## Algebraic axioms and the Leibniz rule

A Poisson bracket on $C^{\infty}(M)$ is a bilinear map $\{\cdot, \cdot\} \colon C^{\infty}(M) \times C^{\infty}(M) \to C^{\infty}(M)$ satisfying skew-symmetry, the Jacobi identity and the Leibniz derivation rule $\{f, gh\} = \{f, g\}h + g\{f, h\}$. Because the bracket is a derivation in each argument, $\{f, g\}(x)$ depends only on the first derivatives $df_x$ and $dg_x$, so every Poisson bracket is encoded by a contravariant skew-symmetric bivector field $\Pi \in \Gamma(\bigwedge^2 TM)$ via $\{f, g\} = \Pi(df, dg)$. Under the canonical mechanics convention $\iota_{X_f}\omega = df$, we fix $\{f, g\} = \omega(X_f, X_g) = X_g(f)$ so that $\{q^i, p_j\} = \delta^i_j$.

## Symplectic Poisson bracket and Lie algebra homomorphism

Let $\omega = \sum_{i=1}^n dq^i \wedge dp_i$ and $\iota_{X_f}\omega = df$, so $X_f = \sum_i ((\partial f/\partial p_i)\partial_{q^i} - (\partial f/\partial q^i)\partial_{p_i})$. Then for $f = q^i$ and $g = p_j$, we have $X_{q^i} = -\partial_{p_i}$ and $X_{p_j} = \partial_{q^j}$. Therefore $\omega(X_{q^i}, X_{p_j}) = \omega(-\partial_{p_i}, \partial_{q^j}) = \delta^i_j$, while $X_g(f) = X_{p_j}(q^i) = \delta^i_j$ and $-X_f(g) = \delta^i_j$. Thus defining $\{f, g\} = \omega(X_f, X_g) = \sum_{i=1}^n (\frac{\partial f}{\partial q^i}\frac{\partial g}{\partial p_i} - \frac{\partial f}{\partial p_i}\frac{\partial g}{\partial q^i})$ gives $\{q^i, p_j\} = \delta^i_j$ and $\dot{f} = X_H(f) = \{f, H\}$. With this sign convention, the map $f \mapsto -X_f$ (or $f \mapsto X_f$ with the opposite bracket order) is a Lie algebra homomorphism from $(C^{\infty}(M), \{\cdot, \cdot\})$ to $(\mathfrak{X}(M), [\cdot, \cdot])$: specifically $[X_f, X_g] = -X_{\{f, g\}}$.

## Degenerate Poisson manifolds and Casimir functions

When the bivector $\Pi$ drops rank, the bracket is still a valid Poisson structure provided the Schouten-Nijenhuis bracket $[\Pi, \Pi] = 0$, which is equivalent to the Jacobi identity. The canonical example is the Lie-Poisson bracket on the dual $\mathfrak{g}^{*}$ of a Lie algebra $\mathfrak{g}$, defined for $f, g \in C^{\infty}(\mathfrak{g}^{*})$ by $\{f, g\}(\mu) = \langle \mu, [df_\mu, dg_\mu] \rangle$. Non-constant functions $C \in C^{\infty}(M)$ satisfying $\{C, f\} = 0$ for all $f$ are called **Casimir functions**; they remain conserved for every Hamiltonian on $M$, such as total squared angular momentum $C(\mathbf{L}) = L_1^2 + L_2^2 + L_3^2$ on $\mathfrak{so}(3)^{*}$.

## Definition

A **Poisson manifold** is a smooth manifold $M$ equipped with an $\mathbb{R}$-bilinear bracket $\{\cdot, \cdot\} \colon C^{\infty}(M) \times C^{\infty}(M) \to C^{\infty}(M)$ such that for all $f, g, h \in C^{\infty}(M)$:
1. **Skew-symmetry**: $\{f, g\} = -\{g, f\}$.
2. **Jacobi identity**: $\{f, \{g, h\}\} + \{g, \{h, f\}\} + \{h, \{f, g\}\} = 0$.
3. **Leibniz rule**: $\{f, gh\} = \{f, g\}h + g\{f, h\}$.

On a symplectic manifold $(M, \omega)$ with $\iota_{X_f}\omega = df$, the induced **symplectic Poisson bracket** is $\{f, g\} = \omega(X_f, X_g) = X_g(f)$.

## Theorem

Let $(M, \omega)$ be a symplectic manifold with $\iota_{X_f}\omega = df$ and $\{f, g\} = \omega(X_f, X_g)$. Then:
1. $[X_f, X_g] = -X_{\{f, g\}}$ for all $f, g \in C^{\infty}(M)$, and
2. $\{\cdot, \cdot\}$ satisfies the Jacobi identity because $d\omega = 0$.

## Proof

For any smooth functions $f, g, h \in C^{\infty}(M)$, recall the exterior derivative formula for a two-form $\omega$ applied to three vector fields $X_f, X_g, X_h$:
$$d\omega(X_f, X_g, X_h) = X_f(\omega(X_g, X_h)) - X_g(\omega(X_f, X_h)) + X_h(\omega(X_f, X_g)) - \omega([X_f, X_g], X_h) + \omega([X_f, X_h], X_g) - \omega([X_g, X_h], X_f).$$
First verify (1) using Cartan's identity $\iota_{[X_f, X_g]}\omega = \mathcal{L}_{X_f}\iota_{X_g}\omega - \iota_{X_g}\mathcal{L}_{X_f}\omega$. Since $\mathcal{L}_{X_f}\omega = 0$ and $\iota_{X_g}\omega = dg$, we obtain
$$\iota_{[X_f, X_g]}\omega = \mathcal{L}_{X_f}(dg) = d(\mathcal{L}_{X_f}g) = d(X_f(g)) = d(-\{f, g\}) = \iota_{-X_{\{f, g\}}}\omega.$$
By nondegeneracy of $\omega$, $[X_f, X_g] = -X_{\{f, g\}}$.

For (2), substitute $\omega(X_g, X_h) = \{g, h\}$ and $[X_f, X_g] = -X_{\{f, g\}}$ into the expansion of $d\omega(X_f, X_g, X_h)$. Note that $X_f(\{g, h\}) = -\{f, \{g, h\}\}$ and $-\omega([X_f, X_g], X_h) = \omega(X_{\{f, g\}}, X_h) = \{\{f, g\}, h\} = -\{h, \{f, g\}\}$. Combining all six terms yields
$$d\omega(X_f, X_g, X_h) = -2\bigl(\{f, \{g, h\}\} + \{g, \{h, f\}\} + \{h, \{f, g\}\}\bigr).$$
Because $d\omega = 0$, the Jacobi sum vanishes identically.

## Worked example

On $\mathbb{R}^4$ with canonical coordinates $(q^1, q^2, p_1, p_2)$ and $\{q^i, p_j\} = \delta^i_j$, compute $\{f, g\}$ for $f = 2q^1 p_2 - 3q^2 p_1$ and $g = (q^1)^2 + p_1^2 + 4q^2 p_2$ at $(q^1, q^2, p_1, p_2) = (1, 2, -1, 3)$.
Compute partial derivatives:
- $\partial f/\partial q^1 = 2p_2 = 6$, $\partial f/\partial p_1 = -3q^2 = -6$, $\partial f/\partial q^2 = -3p_1 = 3$, $\partial f/\partial p_2 = 2q^1 = 2$.
- $\partial g/\partial q^1 = 2q^1 = 2$, $\partial g/\partial p_1 = 2p_1 = -2$, $\partial g/\partial q^2 = 4p_2 = 12$, $\partial g/\partial p_2 = 4q^2 = 8$.

Substitute into $\{f, g\} = \sum_{i=1}^2 (\frac{\partial f}{\partial q^i}\frac{\partial g}{\partial p_i} - \frac{\partial f}{\partial p_i}\frac{\partial g}{\partial q^i})$:
$$\{f, g\} = (6(-2) - (-6)(2)) + (3(8) - 2(12)) = (-12 + 12) + (24 - 24) = 0.$$
The two observables are in involution at $(1, 2, -1, 3)$.

## Counterexample

Skew-symmetry and the Leibniz rule do not force the Jacobi identity. On $\mathbb{R}^3$ with coordinates $(x, y, z)$, define a bracket via the skew-symmetric bivector $\tilde{\Pi} = \partial_x \wedge \partial_y + y\,\partial_y \wedge \partial_z + y\,\partial_z \wedge \partial_x$, giving $\{x, y\} = 1$, $\{y, z\} = y$ and $\{z, x\} = y$. Checking the Jacobi sum on $(x, y, z)$ yields
$$\{x, \{y, z\}\} + \{y, \{z, x\}\} + \{z, \{x, y\}\} = \{x, y\} + \{y, y\} + \{z, 1\} = 1 + 0 + 0 = 1 \neq 0.$$
Thus $\tilde{\Pi}$ is skew-symmetric and a biderivation yet violates the Jacobi identity, so it fails to define a Poisson manifold.

### Common mistake

Many students confuse the sign between $\dot{f} = \{f, H\}$ and $\dot{f} = \{H, f\}$ when switching between conventions $\iota_{X_H}\omega = dH$ and $\iota_{X_H}\omega = -dH$. Always check the sign on the canonical coordinates $f = q$ with $H = p^2/(2m)$: physically $\dot{q} = p/m = \partial H/\partial p$, so if $\{q, p\} = +1$ then $\{q, H\} = +p/m = \dot{q}$.

## Related concepts

This lesson builds on Hamiltonian vector fields and Liouville volume and Lie algebras and Lie bracket. It provides the foundation for Symplectomorphisms and generating functions, Liouville-Arnold integrability and invariant tori and Hamiltonian group actions and equivariant momentum maps.
