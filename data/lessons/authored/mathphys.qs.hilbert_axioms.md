# Dirac-von Neumann Hilbert-space axioms of quantum mechanics

Classical mechanics represents states as points in a symplectic manifold and observables as smooth functions, leaving probability purely epistemic. Quantum mechanics replaces phase space with a separable complex Hilbert space $\mathcal{H}$ where pure states are unit rays, general mixed states are positive trace-class density operators and physical observables are self-adjoint (not merely symmetric) linear operators. This axiomatic framework, established by Dirac and made rigorous by von Neumann, guarantees real measurement outcomes, normalized Born probabilities and well-posed unitary dynamics via the spectral theorem.

## Pure rays, density operators and convex state space

A pure quantum state is a one-dimensional subspace (ray) $[\psi] = \{c\psi : c \in \mathbb{C}\setminus\{0\}\}$ represented by any unit vector $\psi \in \mathcal{H}$ with $\|\psi\| = 1$ (inner product $\langle \phi, \psi \rangle$ linear in the second slot, physics convention). Equivalently, $[\psi]$ corresponds uniquely to the rank-one orthogonal projection $P_\psi = |\psi\rangle\langle\psi|$. More generally, a statistical mixture of quantum states is described by a **density operator** $\rho \in \mathcal{B}(\mathcal{H})$ satisfying $\rho = \rho^{*}$, $\rho \ge 0$ and $\operatorname{Tr}(\rho) = 1$. The purity $\operatorname{Tr}(\rho^2) \in (0, 1]$ distinguishes pure states ($\operatorname{Tr}(\rho^2) = 1$) from mixed states ($\operatorname{Tr}(\rho^2) < 1$).

## Self-adjoint observables and spectral measures

Every physical observable corresponds to a densely defined self-adjoint operator $A \colon \mathcal{D}(A) \subset \mathcal{H} \to \mathcal{H}$ with $A = A^{*}$. By the spectral theorem, $A$ admits a unique projection-valued measure (PVM) $E_A$ on the Borel subsets $\mathcal{B}(\mathbb{R})$ such that $A = \int_{\mathbb{R}} \lambda\,dE_A(\lambda)$. Unbounded observables such as position $Q$ and momentum $P = -i\hbar\frac{d}{dx}$ cannot be defined on all of $L^2(\mathbb{R})$ by the Hellinger-Toeplitz theorem, so specifying the domain $\mathcal{D}(A)$ is part of the observable itself.

## Born rule, expectation values and uncertainty bounds

When a system in state $\rho$ undergoes a measurement of observable $A$, the probability of finding an outcome in a Borel set $\Delta \subset \mathbb{R}$ is $\mathbb{P}_\rho(A \in \Delta) = \operatorname{Tr}(\rho E_A(\Delta))$. For a pure state $\psi \in \mathcal{D}(A)$, the expectation value is $\langle A \rangle_\psi = \langle \psi, A\psi \rangle$ and the variance is $(\Delta_\psi A)^2 = \|(A - \langle A \rangle_\psi)\psi\|^2$. Noncommuting self-adjoint operators obey the Robertson uncertainty relation $\Delta_\psi A\,\Delta_\psi B \ge \frac{1}{2}|\langle \psi, [A, B]\psi \rangle|$ on their common invariant domain.

## Definition

In the **Dirac-von Neumann formulation**, a quantum system is specified by a separable complex Hilbert space $\mathcal{H}$ together with:
1. **States**: positive trace-class operators $\rho \in \mathcal{S}_1(\mathcal{H})$ with $\rho \ge 0$ and $\operatorname{Tr}(\rho) = 1$ (pure states satisfy $\rho^2 = \rho$).
2. **Observables**: densely defined self-adjoint operators $A = A^{*}$ on $\mathcal{D}(A) \subset \mathcal{H}$ with spectral measure $E_A$.
3. **Born probability law**: $\mathbb{P}_\rho(A \in \Delta) = \operatorname{Tr}(\rho E_A(\Delta))$ for every Borel set $\Delta \subset \mathbb{R}$.

## Theorem

**Robertson Uncertainty Relation.** Let $A$ and $B$ be self-adjoint operators on $\mathcal{H}$ and let $\psi \in \mathcal{D}(AB) \cap \mathcal{D}(BA)$ be a unit vector ($\|\psi\| = 1$). Then
$$\Delta_\psi A \cdot \Delta_\psi B \ge \frac{1}{2}\bigl|\langle \psi, [A, B]\psi \rangle\bigr|.$$

## Proof

Define the shifted self-adjoint operators $\tilde{A} = A - \langle A \rangle_\psi I$ and $\tilde{B} = B - \langle B \rangle_\psi I$. Note that $[\tilde{A}, \tilde{B}] = [A, B]$, $\|\tilde{A}\psi\| = \Delta_\psi A$ and $\|\tilde{B}\psi\| = \Delta_\psi B$. By the Cauchy-Schwarz inequality in $\mathcal{H}$,
$$\Delta_\psi A \cdot \Delta_\psi B = \|\tilde{A}\psi\|\,\|\tilde{B}\psi\| \ge \bigl|\langle \tilde{A}\psi, \tilde{B}\psi \rangle\bigr|.$$
Decompose the complex scalar $z = \langle \tilde{A}\psi, \tilde{B}\psi \rangle = \langle \psi, \tilde{A}\tilde{B}\psi \rangle$ into its real and imaginary parts using $\tilde{A}\tilde{B} = \frac{1}{2}\{\tilde{A}, \tilde{B}\} + \frac{1}{2}[\tilde{A}, \tilde{B}]$:
$$\operatorname{Re}(z) = \frac{1}{2}\langle \psi, \{\tilde{A}, \tilde{B}\}\psi \rangle, \qquad \operatorname{Im}(z) = \frac{1}{2i}\langle \psi, [\tilde{A}, \tilde{B}]\psi \rangle.$$
Since $|z|^2 = (\operatorname{Re} z)^2 + (\operatorname{Im} z)^2 \ge (\operatorname{Im} z)^2$, taking square roots gives
$$\Delta_\psi A \cdot \Delta_\psi B \ge |z| \ge |\operatorname{Im} z| = \frac{1}{2}\bigl|\langle \psi, [A, B]\psi \rangle\bigr|.$$

## Worked example

Consider a two-level system on $\mathcal{H} = \mathbb{C}^2$ with density matrix $\rho = \begin{pmatrix} 0.7 & 0.2 \\ 0.2 & 0.3 \end{pmatrix}$ and observable $A = \sigma_z = \operatorname{diag}(1, -1)$. First verify $\rho$ is a valid state: $\rho = \rho^{*}$, $\operatorname{Tr}(\rho) = 0.7 + 0.3 = 1$ and $\det(\rho) = 0.21 - 0.04 = 0.17 > 0$, so both eigenvalues are positive. Its purity is
$$\operatorname{Tr}(\rho^2) = 0.7^2 + 0.3^2 + 2(0.2)^2 = 0.49 + 0.09 + 0.08 = 0.66 < 1,$$
confirming a mixed state. By the Born rule, $\mathbb{P}_\rho(\sigma_z = +1) = \rho_{11} = 0.7$ and $\langle \sigma_z \rangle_\rho = \operatorname{Tr}(\rho\sigma_z) = 0.7 - 0.3 = 0.4$.

## Counterexample

If the self-adjointness axiom $A = A^{*}$ is weakened to mere symmetry ($\langle \phi, A\psi \rangle = \langle A\phi, \psi \rangle$), the spectral theorem and Born probability measure fail. On $\mathcal{H} = L^2(0, \infty)$, let $P = -i\frac{d}{dx}$ on $\mathcal{D}(P) = \{\psi \in H^1(0, \infty) : \psi(0) = 0\}$. Integration by parts shows $P$ is closed and symmetric, yet $P^{*} = -i\frac{d}{dx}$ on all of $H^1(0, \infty)$ has eigenvalue $-i$ with eigenfunction $\psi(x) = e^{-x} \in L^2(0, \infty)$. Consequently $P$ admits no projection-valued spectral measure on $\mathbb{R}$ and cannot generate a unitary translation group on the half-line.

### Common mistake

Students often equate "Hermitian" (symmetric on a dense domain) with "self-adjoint" and ignore operator domains. For bounded operators on $\mathcal{H}$ the two coincide, whereas for unbounded differential operators like momentum or kinetic energy on bounded intervals or half-lines, boundary conditions determine the domain and control whether the operator has real spectral projections at all.

## Related concepts

This lesson builds on Self-adjoint operators and Hermitian operators and spectral measurement. It provides the foundation for Symmetric extensions and von Neumann deficiency indices and Wigner's theorem on symmetry transformations.
