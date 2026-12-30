# Symplectic manifolds and nondegenerate two-forms

Classical Hamiltonian mechanics takes place on a phase space of generalized positions and conjugate momenta where areas in position-momentum planes remain invariant under time evolution. A symplectic manifold isolates the exact geometric structure behind this conservation law: a smooth manifold equipped with a closed nondegenerate differential two-form. Unlike a Riemannian metric that measures lengths and angles symmetrically, a symplectic form pairs tangent vectors skew-symmetrically and forces the ambient dimension to be even while canonically identifying tangent vectors with covectors.

## Skew-symmetric pairings and even dimension

On any finite-dimensional real vector space $V$, a skew-symmetric bilinear form $\omega \colon V \times V \to \mathbb{R}$ satisfies $\omega(u, v) = -\omega(v, u)$ and is nondegenerate when $\omega(u, v) = 0$ for all $v \in V$ implies $u = 0$. Representing $\omega$ in a basis yields a real skew-symmetric matrix $A = -A^{T}$ whose determinant satisfies $\det(A) = \det(A^{T}) = (-1)^{\dim V} \det(A)$. When $\dim V$ is odd, $\det(A) = 0$ identically, so nondegeneracy forces $\dim V = 2n$. The standard symplectic space $(\mathbb{R}^{2n}, \omega_0)$ uses coordinates $(q^1, \dots, q^n, p_1, \dots, p_n)$ with $\omega_0 = \sum_{i=1}^n dq^i \wedge dp_i$ (the canonical mechanics sign convention).

## Closedness and the cotangent bundle prototype

Passing from a vector space to a smooth manifold $M$ requires both pointwise nondegeneracy and the differential closure condition $d\omega = 0$. The primary physical prototype is the cotangent bundle $M = T^{*}Q$ of an $n$-dimensional configuration manifold $Q$. It carries the canonical tautological one-form $\theta = \sum_{i=1}^n p_i\,dq^i$ (with units of action, $\text{J}\cdot\text{s}$); its exterior derivative defines the canonical symplectic form $\omega = -d\theta = \sum_{i=1}^n dq^i \wedge dp_i$ (some texts use $+d\theta = \sum dp_i \wedge dq^i$; signs must be fixed consistently). Closedness ensures that symplectic area around a contractible loop depends only on the enclosed homology class and underlies the Jacobi identity for Poisson brackets.

## Symplectic linear algebra and volume forms

Nondegeneracy induces the musical isomorphism $\flat \colon TM \to T^{*}M$ given by $v \mapsto \iota_v \omega = \omega(v, \cdot)$. Raising the two-form to the $n$-th exterior power yields the Liouville volume form $\Omega = \omega^{n}/n!$, which vanishes nowhere on a $2n$-dimensional symplectic manifold. Consequently every symplectic manifold is automatically orientable and carries a canonical measure independent of any choice of Riemannian metric.

## Definition

A **symplectic manifold** is a pair $(M, \omega)$ consisting of a smooth manifold $M$ of even dimension $2n$ and a smooth two-form $\omega \in \Omega^{2}(M)$ such that:
1. **Closedness**: $d\omega = 0$.
2. **Nondegeneracy**: for every $x \in M$ and every $u \in T_x M$, if $\omega_x(u, v) = 0$ for all $v \in T_x M$, then $u = 0$.

On $\mathbb{R}^{2n}$ with Darboux coordinates $(q, p)$, we adopt the convention $\omega_0 = \sum_{i=1}^n dq^i \wedge dp_i$, represented by the block matrix $J = \begin{pmatrix} 0 & I_n \\ -I_n & 0 \end{pmatrix}$ so that $\omega_0(u, v) = u^{T} J v$.

## Theorem

Let $(M, \omega)$ be a smooth $2n$-dimensional symplectic manifold. Then the $2n$-form $\omega^{n} = \omega \wedge \dots \wedge \omega$ ($n$ factors) is nowhere vanishing on $M$; in particular, $M$ is orientable and if $M$ is compact without boundary then the de Rham cohomology class $[\omega] \in H^{2}_{\mathrm{dR}}(M)$ is nonzero.

## Proof

Fix $x \in M$. Because $\omega_x$ is a skew-symmetric nondegenerate bilinear form on $T_x M$, Gram-Schmidt-style symplectic reduction produces a basis $(e_1, \dots, e_n, f_1, \dots, f_n)$ of $T_x M$ with dual basis $(\alpha^1, \dots, \alpha^n, \beta^1, \dots, \beta^n)$ in which $\omega_x = \sum_{i=1}^n \alpha^i \wedge \beta^i$. Expanding the $n$-th wedge power, every term repeating an index vanishes by skew-symmetry, while the $n!$ permutations of the pairs $(\alpha^i \wedge \beta^i)$ each contribute the same sign because two-forms commute under the wedge product. Thus
$$\omega_x^{n} = n!\,\alpha^1 \wedge \beta^1 \wedge \dots \wedge \alpha^n \wedge \beta^n \neq 0.$$
Since $\omega^{n}$ is a global nowhere-vanishing top form, $M$ is orientable with $\int_M \omega^{n} > 0$ when $M$ is compact without boundary. If $\omega = d\eta$ were exact for a global one-form $\eta$, then $\omega^{n} = d(\eta \wedge \omega^{n-1})$ because $d\omega = 0$; Stokes' theorem on a compact manifold without boundary would force $\int_M \omega^{n} = 0$, contradicting positivity. Hence $[\omega] \neq 0$ in $H^{2}_{\mathrm{dR}}(M)$.

## Worked example

Consider $(\mathbb{R}^4, \omega_0)$ with $\omega_0 = dq^1 \wedge dp_1 + dq^2 \wedge dp_2$ and tangent vectors $u = (2, -1, 3, 4)$ and $v = (5, 2, -2, 1)$ ordered as $(q^1, q^2, p_1, p_2)$. Evaluating the canonical skew pairing gives:
$$\omega_0(u, v) = (u_{q^1} v_{p_1} - u_{p_1} v_{q^1}) + (u_{q^2} v_{p_2} - u_{p_2} v_{q^2})$$
$$= (2(-2) - 3(5)) + ((-1)(1) - 4(2)) = (-4 - 15) + (-1 - 8) = -28.$$
Checking skew-symmetry, $\omega_0(v, u) = (5(3) - (-2)(2)) + (2(4) - 1(-1)) = 19 + 9 = 28 = -\omega_0(u, v)$.

## Counterexample

The four-sphere $S^4$ is compact, orientable and even-dimensional, yet it admits no symplectic structure. Its second de Rham cohomology vanishes ($H^{2}_{\mathrm{dR}}(S^4) = 0$), so every closed two-form on $S^4$ is exact; by the theorem above, any exact two-form satisfies $\int_{S^4} \omega^2 = 0$ and cannot be nowhere degenerate. Likewise, on $\mathbb{R}^4$ the nondegenerate two-form $\tilde{\omega} = e^{q^2} dq^1 \wedge dp_1 + dq^2 \wedge dp_2$ fails closedness because $d\tilde{\omega} = e^{q^2} dq^2 \wedge dq^1 \wedge dp_1 \neq 0$, which breaks both Stokes' area invariance and the Jacobi identity.

### Common mistake

Learners often treat nondegeneracy on an even-dimensional manifold as sufficient for a symplectic structure and overlook closedness $d\omega = 0$ (an almost symplectic form). Pointwise nondegeneracy still yields a nowhere-vanishing top form $\omega^n$, so an almost symplectic form defines an orientation; however, without $d\omega = 0$ there are no local canonical Darboux coordinates and the induced bracket fails the Jacobi identity.

## Related concepts

This lesson builds on Tensor bundles and differential forms and Hamiltonian dynamics and phase space. It provides the foundation for Darboux's theorem and local canonical coordinates and Hamiltonian vector fields and Liouville volume.
