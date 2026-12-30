# Projective representations and central extensions

Because Wigner's theorem determines the unitary representative $U(g)$ of each symmetry $g \in G$ only up to a phase factor, composing two group elements $g_1$ and $g_2$ need not satisfy the strict group law $U(g_1)U(g_2) = U(g_1 g_2)$: instead it obeys $U(g_1)U(g_2) = \omega(g_1, g_2) U(g_1 g_2)$ for a phase multiplier $\omega(g_1, g_2) \in \mathrm{U}(1)$. Such projective representations are not a mathematical nuisance; they are the exact origin of half-integer spin for $\mathrm{SO}(3)$ and of mass as a central charge in the Galilei group! Classifying them via group cohomology $H^2(G, \mathrm{U}(1))$ and Bargmann's theorem reduces projective representations to ordinary unitary representations of a central extension $\widehat{G}$.

## Multiplier 2-cocycles and projective equivalence

Associativity $(U(g_1)U(g_2))U(g_3) = U(g_1)(U(g_2)U(g_3))$ imposes the **2-cocycle identity** on the phase function $\omega \colon G \times G \to \mathrm{U}(1)$:
$$\omega(g_1, g_2)\,\omega(g_1 g_2, g_3) = \omega(g_1, g_2 g_3)\,\omega(g_2, g_3).$$
Redefining the phases of each representative by $\tilde{U}(g) = \lambda(g) U(g)$ ($\lambda \colon G \to \mathrm{U}(1)$) changes the multiplier by a **2-coboundary**: $\tilde{\omega}(g_1, g_2) = \frac{\lambda(g_1)\lambda(g_2)}{\lambda(g_1 g_2)}\omega(g_1, g_2)$. A projective representation lifts to an ordinary linear representation of $G$ if and only if $\omega$ is a coboundary, i.e., its class $[\omega]$ is trivial in the second cohomology group $H^2(G, \mathrm{U}(1))$.

## Central extensions and lifting to ordinary representations

Every 2-cocycle $\omega$ builds a **central extension** $G_\omega = \mathrm{U}(1) \times_\omega G$ with multiplication $(z_1, g_1)(z_2, g_2) = (z_1 z_2 \omega(g_1, g_2),\, g_1 g_2)$, fitting into the short exact sequence $1 \to \mathrm{U}(1) \to G_\omega \to G \to 1$ with $\mathrm{U}(1)$ inside the center of $G_\omega$. Setting $\widehat{U}(z, g) = z U(g)$ turns the projective representation $U$ of $G$ into an honest unitary representation of $G_\omega$.

## Bargmann's theorem and Lie algebra central charges

For a connected Lie group $G$ with Lie algebra $\mathfrak{g}$, projective obstructions split into two parts: a **topological obstruction** measured by $\pi_1(G)$ (eliminated by passing to the universal covering group $\widetilde{G}$, such as $\mathrm{SU}(2) \to \mathrm{SO}(3)$) and an **algebraic obstruction** measured by Lie algebra cohomology $H^2(\mathfrak{g}, \mathbb{R})$ (central charges in $[X, Y] = Z + c(X, Y)I$, such as $[Q, P] = i\hbar I$ in the Heisenberg algebra or mass $m$ in the Galilei algebra). Bargmann's theorem proves that if $G$ is simply connected and $H^2(\mathfrak{g}, \mathbb{R}) = 0$ (which holds for every semisimple Lie group like $\mathrm{SU}(2)$ and $\mathrm{SL}(2, \mathbb{C})$), every continuous projective representation lifts to an ordinary unitary representation of $G$.

## Definition

A **projective unitary representation** of a group $G$ on a Hilbert space $\mathcal{H}$ is a map $U \colon G \to \mathrm{U}(\mathcal{H})$ such that $U(e) = I$ and
$$U(g_1)U(g_2) = \omega(g_1, g_2) U(g_1 g_2) \qquad \text{for all }g_1, g_2 \in G,$$
where the **2-cocycle** (Schur multiplier) $\omega \colon G \times G \to \mathrm{U}(1)$ satisfies $\omega(g_1, g_2)\omega(g_1 g_2, g_3) = \omega(g_1, g_2 g_3)\omega(g_2, g_3)$. A **central extension** of $G$ by an abelian group $A$ is a group $\widehat{G}$ with exact sequence $1 \to A \xrightarrow{i} \widehat{G} \xrightarrow{\pi} G \to 1$ such that $i(A) \subset Z(\widehat{G})$.

## Theorem

**Central Extension Lifting Theorem (Schur-Bargmann).** Let $U \colon G \to \mathrm{U}(\mathcal{H})$ be a projective unitary representation with 2-cocycle $\omega$. Then:
1. $G_\omega = \mathrm{U}(1) \times G$ with product $(z_1, g_1)\cdot(z_2, g_2) = (z_1 z_2 \omega(g_1, g_2), g_1 g_2)$ is a central extension of $G$ by $\mathrm{U}(1)$ and $\widehat{U}(z, g) = z U(g)$ is an ordinary unitary representation of $G_\omega$.
2. $U$ is phase-equivalent to an ordinary unitary representation of $G$ if and only if there exists $\lambda \colon G \to \mathrm{U}(1)$ with $\omega(g_1, g_2) = \lambda(g_1 g_2)\lambda(g_1)^{-1}\lambda(g_2)^{-1}$.

## Proof

For (1), check associativity of $G_\omega$:
$$\bigl((z_1, g_1)(z_2, g_2)\bigr)(z_3, g_3) = \bigl(z_1 z_2 z_3\,\omega(g_1, g_2)\omega(g_1 g_2, g_3),\; g_1 g_2 g_3\bigr),$$
$$(z_1, g_1)\bigl((z_2, g_2)(z_3, g_3)\bigr) = \bigl(z_1 z_2 z_3\,\omega(g_2, g_3)\omega(g_1, g_2 g_3),\; g_1 g_2 g_3\bigr).$$
Equality holds for all triples precisely because $\omega$ satisfies the 2-cocycle identity. Since $\omega(e, g) = \omega(g, e) = 1$ (from $U(e) = I$), $(1, e)$ is the identity, $(z, g)^{-1} = (z^{-1}\omega(g, g^{-1})^{-1}, g^{-1})$ and $(z, e)$ commutes with every $(w, g)$, placing $\mathrm{U}(1) \times \{e\}$ in $Z(G_\omega)$. Finally,
$$\widehat{U}(z_1, g_1)\widehat{U}(z_2, g_2) = z_1 z_2 U(g_1)U(g_2) = z_1 z_2 \omega(g_1, g_2) U(g_1 g_2) = \widehat{U}\bigl((z_1, g_1)(z_2, g_2)\bigr),$$
so $\widehat{U}$ is a group homomorphism into $\mathrm{U}(\mathcal{H})$.

For (2), if $\tilde{U}(g) = \lambda(g)U(g)$ is an ordinary representation, then $\lambda(g_1)\lambda(g_2)U(g_1)U(g_2) = \lambda(g_1 g_2)U(g_1 g_2)$; canceling $U(g_1 g_2)$ gives $\omega(g_1, g_2) = \lambda(g_1 g_2)\lambda(g_1)^{-1}\lambda(g_2)^{-1}$. Conversely, multiplying $U(g)$ by $\lambda(g)$ cancels $\omega$ and gives $\tilde{U}(g_1)\tilde{U}(g_2) = \tilde{U}(g_1 g_2)$.

## Worked example

Consider the abelian group $G = \mathbb{Z}_2 \times \mathbb{Z}_2 = \{(a, b) : a, b \in \{0, 1\}\}$ represented on $\mathbb{C}^2$ by the Pauli matrices: $U(0, 0) = I$, $U(1, 0) = \sigma_x$, $U(0, 1) = \sigma_z$ and $U(1, 1) = \sigma_x\sigma_z = -i\sigma_y$. Compute the multiplier $\omega(g_1, g_2)$:
$$U(0, 1)U(1, 0) = \sigma_z \sigma_x = -\sigma_x \sigma_z = -U(1, 1) \implies \omega((0, 1), (1, 0)) = -1,$$
whereas $\omega((1, 0), (0, 1)) = +1$. Notice that for any coboundary $\delta\lambda(g_1, g_2) = \frac{\lambda(g_1)\lambda(g_2)}{\lambda(g_1 g_2)}$ on an *abelian* group $G$, $\delta\lambda(g_1, g_2) = \delta\lambda(g_2, g_1)$ is symmetric! Because $\omega((1, 0), (0, 1)) / \omega((0, 1), (1, 0)) = -1 \neq 1$, no phase redefinition can eliminate $\omega$: the Pauli operators form a genuinely nontrivial projective representation of $\mathbb{Z}_2 \times \mathbb{Z}_2$, lifting to the 8-element dihedral/Pauli central extension.

## Counterexample

For the non-compact abelian group $G = \mathbb{R}^2$ of phase-space translations $(a, b)$ acting on $L^2(\mathbb{R})$ by Weyl operators $W(a, b) = e^{i(aQ + bP)/\hbar}$, we have $W(a_1, b_1)W(a_2, b_2) = \exp\!\left(\frac{i}{2\hbar}(a_1 b_2 - a_2 b_1)\right) W(a_1 + a_2, b_1 + b_2)$. Even though $\mathbb{R}^2$ is **simply connected** ($\pi_1(\mathbb{R}^2) = 0$), $H^2(\mathbb{R}^2, \mathbb{R}) \cong \mathbb{R} \neq 0$, so Bargmann's lifting theorem does NOT trivialize this cocycle: the symplectic multiplier $e^{\frac{i}{2\hbar}(a_1 b_2 - a_2 b_1)}$ is strictly non-trivial and forces the Heisenberg central extension!

### Common mistake

Students often remember only the topological half of Bargmann's theorem ("pass to the universal cover $\widetilde{G}$") and forget the Lie algebra cohomology condition $H^2(\mathfrak{g}, \mathbb{R}) = 0$. The Galilei group and $\mathbb{R}^2$ translations remain obstructed even on their universal covers because their Lie algebras admit nontrivial central charges (mass $m$ and Planck constant $\hbar$, respectively).

## Related concepts

This lesson builds on Wigner's theorem on symmetry transformations and Lie group homomorphisms and Lie functor. It provides the foundation for SU(2) double cover of SO(3) and spinor representations.
