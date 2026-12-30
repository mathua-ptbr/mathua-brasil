# SU(2) double cover of SO(3) and spinor representations

A three-dimensional rotation through $2\pi$ returns every classical vector to itself, yet a spin-$1/2$ electron wavefunction picks up a minus sign under a $2\pi$ rotation and requires a $4\pi$ rotation to return to its initial vector. This physical phenomenon is a direct consequence of topology: the rotation group $\mathrm{SO}(3)$ is not simply connected ($\pi_1(\mathrm{SO}(3)) \cong \mathbb{Z}_2$); its simply connected universal double cover is $\mathrm{SU}(2) \cong S^3$. By Bargmann's theorem, projective unitary representations of $\mathrm{SO}(3)$ correspond exactly to ordinary unitary representations of $\mathrm{SU}(2)$, indexed by integer and half-integer spin $j \in \{0, \frac{1}{2}, 1, \frac{3}{2}, \dots\}$.

## Adjoint action on traceless Hermitian matrices

Identify $\mathbb{R}^3$ with the three-dimensional real vector space $\mathcal{H}_0 = \{X \in M_2(\mathbb{C}) : X^{*} = X,\; \operatorname{Tr}(X) = 0\}$ via $\mathbf{x} = (x_1, x_2, x_3) \mapsto X(\mathbf{x}) = \mathbf{x}\cdot\boldsymbol{\sigma} = \begin{pmatrix} x_3 & x_1 - ix_2 \\ x_1 + ix_2 & -x_3 \end{pmatrix}$, where $\sigma_1, \sigma_2, \sigma_3$ are the Pauli matrices. Notice that $\det X(\mathbf{x}) = -(x_1^2 + x_2^2 + x_3^2) = -|\mathbf{x}|^2$. For any $U \in \mathrm{SU}(2)$, conjugation $X \mapsto U X U^{-1}$ preserves Hermiticity, tracelessness and determinant, so it induces a linear isometry $\Phi(U) \in \mathrm{SO}(3)$ with kernel $\{I, -I\}$.

## Irreducible representations of SU(2) and Casimir eigenvalues

Because $\mathrm{SU}(2)$ is compact and simply connected, its finite-dimensional irreducible unitary representations $D^{(j)}$ are classified by a single half-integer **spin** $j \in \frac{1}{2}\mathbb{Z}_{\ge 0}$, realized explicitly on homogeneous polynomials of degree $2j$ in two complex variables $(z_1, z_2)$ with dimension $\dim D^{(j)} = 2j + 1$. The angular momentum generators $J_1, J_2, J_3$ satisfy $[J_a, J_b] = i\varepsilon_{abc} J_c$ (in units $\hbar = 1$); the quadratic **Casimir operator** $J^2 = J_1^2 + J_2^2 + J_3^2$ acts on $D^{(j)}$ as the scalar $j(j+1)I$, while $J_3$ has spectrum $m \in \{-j, -j+1, \dots, j\}$.

## Single-valued tensor versus double-valued spinor representations

Evaluating $D^{(j)}$ at the central element $-I = e^{-2\pi i J_3} \in \mathrm{SU}(2)$ gives $D^{(j)}(-I) = (-1)^{2j} I$. When $j$ is an integer, $D^{(j)}(-I) = +I$, so $D^{(j)}$ descends to a genuine single-valued representation of $\mathrm{SO}(3)$ (scalars, vectors, tensors). When $j$ is a half-integer ($j = 1/2, 3/2, \dots$), $D^{(j)}(-I) = -I$, producing a **spinor representation** that is strictly projective on $\mathrm{SO}(3)$ and requires a $4\pi$ rotation to act as the identity.

## Definition

The **special unitary group** $\mathrm{SU}(2) = \{U \in M_2(\mathbb{C}) : U^{*}U = I,\; \det U = 1\}$ is diffeomorphic to the three-sphere $S^3$ via $U = \begin{pmatrix} \alpha & -\bar{\beta} \\ \beta & \bar{\alpha} \end{pmatrix}$ with $|\alpha|^2 + |\beta|^2 = 1$. The **double covering homomorphism** $\Phi \colon \mathrm{SU}(2) \to \mathrm{SO}(3)$ is defined by
$$U(\mathbf{x}\cdot\boldsymbol{\sigma})U^{-1} = \bigl(\Phi(U)\mathbf{x}\bigr)\cdot\boldsymbol{\sigma}.$$

## Theorem

**Universal Double Cover Theorem.** The map $\Phi \colon \mathrm{SU}(2) \to \mathrm{SO}(3)$ is a surjective Lie group homomorphism with $\ker(\Phi) = \{I, -I\} \cong \mathbb{Z}_2$, inducing a Lie algebra isomorphism $\mathfrak{su}(2) \cong \mathfrak{so}(3)$. Consequently $\mathrm{SO}(3) \cong \mathrm{SU}(2)/\{\pm I\} \cong \mathbb{RP}^3$ and $\pi_1(\mathrm{SO}(3)) \cong \mathbb{Z}_2$.

## Proof

For any $U \in \mathrm{SU}(2)$ and $X = \mathbf{x}\cdot\boldsymbol{\sigma} \in \mathcal{H}_0$, the matrix $U X U^{-1}$ is Hermitian (since $U^{-1} = U^{*}$) and traceless ($\operatorname{Tr}(UXU^{-1}) = \operatorname{Tr}(X) = 0$), so $U X U^{-1} = \mathbf{y}\cdot\boldsymbol{\sigma}$ defines a linear map $\Phi(U) \colon \mathbb{R}^3 \to \mathbb{R}^3$. Because $\det(UXU^{-1}) = \det X$, we have $|\Phi(U)\mathbf{x}|^2 = |\mathbf{x}|^2$, meaning $\Phi(U) \in \mathrm{O}(3)$. Since $\mathrm{SU}(2) \cong S^3$ is connected and $\Phi(I) = I$ has determinant $+1$, continuity forces $\Phi(U) \in \mathrm{SO}(3)$. Also $\Phi(UV) = \Phi(U)\Phi(V)$ because $(UV)X(UV)^{-1} = U(VXV^{-1})U^{-1}$.

To find $\ker(\Phi)$, suppose $U \sigma_a U^{-1} = \sigma_a$ for $a = 1, 2, 3$. Since $\{I, \sigma_1, \sigma_2, \sigma_3\}$ spans $M_2(\mathbb{C})$, $U$ commutes with all $2 \times 2$ matrices, so by Schur's lemma $U = \lambda I$. Requiring $\det U = \lambda^2 = 1$ yields $\lambda = \pm 1$, hence $\ker(\Phi) = \{I, -I\}$.

For surjectivity, compute $\Phi$ on one-parameter subgroups $U_a(\theta) = \exp(-i\frac{\theta}{2}\sigma_a) = \cos(\theta/2)I - i\sin(\theta/2)\sigma_a$. For $a = 3$, using $\sigma_3\sigma_1 = i\sigma_2$:
$$U_3(\theta)\sigma_1 U_3(\theta)^{-1} = \bigl(\cos\tfrac{\theta}{2} - i\sin\tfrac{\theta}{2}\sigma_3\bigr)^2 \sigma_1 = (\cos\theta - i\sin\theta\,\sigma_3)\sigma_1 = \cos\theta\,\sigma_1 + \sin\theta\,\sigma_2,$$
so $\Phi(U_3(\theta))$ is a counterclockwise rotation by $\theta$ around the $z$-axis (and similarly for $x$ and $y$). Because Euler angles generate every element of $\mathrm{SO}(3)$ as a product of rotations about the $z$- and $x$-axes, $\Phi$ is surjective. Since $\mathrm{SU}(2) \cong S^3$ is simply connected and $\ker\Phi \cong \mathbb{Z}_2$ is discrete, $\Phi$ is the universal 2-to-1 cover and $\pi_1(\mathrm{SO}(3)) \cong \mathbb{Z}_2$.

## Worked example

Consider the spin $j = 3/2$ irreducible representation $D^{(3/2)}$ of $\mathrm{SU}(2)$. Its Hilbert-space dimension is $2j + 1 = 2(3/2) + 1 = 4$, with $J_3$ eigenvalues $m \in \{-3/2, -1/2, +1/2, +3/2\}$. Its Casimir eigenvalue is
$$j(j + 1) = \frac{3}{2}\cdot\frac{5}{2} = \frac{15}{4} = 3.75.$$
Under a $2\pi$ rotation around the $z$-axis, $U_3(2\pi) = \exp(-i\pi\sigma_3) = -I$, which acts on $D^{(3/2)}$ as $(-1)^{2(3/2)}I_4 = -I_4$. By contrast, under the tensor product decomposition $D^{(3/2)} \otimes D^{(1/2)} \cong D^{(2)} \oplus D^{(1)}$, the dimensions check as $4 \times 2 = 5 + 3 = 8$; both summands have integer spin so $-I$ acts as $+I$ on the composite two-particle space.

## Counterexample

The covering map $\Phi \colon \mathrm{SU}(2) \to \mathrm{SO}(3)$ does **not** admit a continuous global section $s \colon \mathrm{SO}(3) \to \mathrm{SU}(2)$ with $\Phi \circ s = \mathrm{id}_{\mathrm{SO}(3)}$. If a continuous homomorphism (or even a continuous section) $s$ existed, the induced map $s_* \colon \pi_1(\mathrm{SO}(3)) \to \pi_1(\mathrm{SU}(2)) = 0$ would satisfy $\Phi_* \circ s_* = \mathrm{id}_{\mathbb{Z}_2}$, impossible since $\mathbb{Z}_2$ cannot factor through the trivial group. Consequently, half-integer spin representations can NEVER be converted into continuous single-valued representations of $\mathrm{SO}(3)$ by any clever phase choice.

### Common mistake

Students sometimes think $\mathrm{SU}(2)$ and $\mathrm{SO}(3)$ are isomorphic as Lie groups because their Lie algebras $\mathfrak{su}(2) \cong \mathfrak{so}(3)$ are isomorphic. Local Lie algebra isomorphism determines only the simply connected universal cover; globally $\mathrm{SU}(2) \cong S^3$ has trivial center quotiented by $\mathbb{Z}_2$ to give $\mathrm{SO}(3) \cong \mathbb{RP}^3$, which is why half-integer spins exist for $\mathrm{SU}(2)$ yet only integer spins exist as ordinary representations of $\mathrm{SO}(3)$.

## Related concepts

This lesson builds on Projective representations and central extensions, Electron spin-half and Pauli matrices and Matrix Lie groups. It provides the foundation for Lorentz group structure and SL(2,C) cover and Spherical tensor operators and the Wigner-Eckart theorem.
