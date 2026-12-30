# Hermitian operators and spectral measurement

Every measurable physical observable—energy, position, momentum, angular momentum or spin—must yield real numbers in the laboratory and distinguish mutually exclusive outcomes cleanly. In quantum mechanics, observables are represented by Hermitian (self-adjoint) operators $\hat{A} = \hat{A}^\dagger$ on Hilbert space. Hermiticity guarantees real eigenvalues, orthogonal eigenstates for distinct eigenvalues and a complete spectral decomposition determining probabilities, expectation values and post-measurement projection.

## Hermiticity, real eigenvalues and orthogonal eigenstates

The adjoint obeys $\langle\phi|\hat{A}^\dagger\psi\rangle = \langle\hat{A}\phi|\psi\rangle$ (matrix conjugate transpose $(A^\dagger)_{mn} = A_{nm}^*$). When $\hat{A}^\dagger = \hat{A}$, any eigenpair $\hat{A}|a\rangle = a|a\rangle$ has real $a \in \mathbb{R}$ and distinct eigenvalues give $\langle a_1|a_2\rangle = 0$.

## Spectral decomposition and measurement statistics

By the spectral theorem, $\hat{A} = \sum_n a_n \hat{P}_n$ with orthogonal eigenprojectors $\hat{P}_n$. Measuring $\hat{A}$ on normalized $|\psi\rangle$ yields $a_n$ with probability $P(a_n) = \langle\psi|\hat{P}_n|\psi\rangle$, mean $\langle\hat{A}\rangle = \sum_n a_n P(a_n)$ and variance $(\Delta A)^2 = \langle\hat{A}^2\rangle - \langle\hat{A}\rangle^2$.

## Post-measurement projection and repeated measurements

After an ideal measurement returns $a_n$, the state updates to $|\psi'\rangle = \hat{P}_n|\psi\rangle/\sqrt{\langle\psi|\hat{P}_n|\psi\rangle}$. Repeating the same measurement immediately returns $a_n$ with probability 1.

## Definition

A Hermitian operator satisfies $\hat{A} = \hat{A}^\dagger$ ($A_{mn} = A_{nm}^*$). With real eigenvalues $a_n$ (unit of $A$) and projectors $\hat{P}_n$ ($\hat{P}_m\hat{P}_n = \delta_{mn}\hat{P}_n$, $\sum_n\hat{P}_n = \hat{I}$):
$$\hat{A} = \sum_n a_n \hat{P}_n, \qquad P(a_n) = \langle\psi|\hat{P}_n|\psi\rangle, \qquad \langle\hat{A}\rangle = \langle\psi|\hat{A}|\psi\rangle, \qquad \Delta A = \sqrt{\langle\hat{A}^2\rangle - \langle\hat{A}\rangle^2}.$$

## Derivation

For $\hat{A} = \hat{A}^\dagger$ with $\hat{A}|a_j\rangle = a_j|a_j\rangle$, computing $\langle a_1|\hat{A}|a_2\rangle$ acting right and left yields $(a_2 - a_1^*)\langle a_1|a_2\rangle = 0$. Setting $|a_1\rangle = |a_2\rangle \neq 0$ forces $a_1 \in \mathbb{R}$; for $a_1 \neq a_2$ it forces $\langle a_1|a_2\rangle = 0$.

## Worked example

Consider Hermitian $A = \begin{pmatrix} 5 & 4i \\ -4i & 5 \end{pmatrix}\,\mathrm{eV}$ and $|\psi\rangle = \frac{1}{5}\binom{3}{4}$. Find eigenvalues, $\langle A\rangle$ and $\Delta A$.

1. Eigenvalues: $(5 - \lambda)^2 - 16 = 0 \implies \lambda_\pm = 9, 1\,\mathrm{eV}$.
2. Expectation: $A|\psi\rangle = \frac{1}{5}\binom{15 + 16i}{20 - 12i} \implies \langle A\rangle = (45 + 80)/25 = 5.0\,\mathrm{eV}$.
3. Spread: $A^2 = \begin{pmatrix} 41 & 40i \\ -40i & 41 \end{pmatrix}$ gives $\langle A^2\rangle = 41\,\mathrm{eV^2}$ and $\Delta A = \sqrt{41 - 25} = 4.0\,\mathrm{eV}$.

## Limiting cases and validity

In an eigenstate $|a_k\rangle$, $P(a_k) = 1$, $\langle\hat{A}\rangle = a_k$ and $\Delta A = 0$. For degenerate eigenvalues, measurement projects onto the whole eigenspace via $\hat{P}_n$. A product $\hat{A}\hat{B}$ of Hermitian operators is Hermitian iff $[\hat{A}, \hat{B}] = 0$; otherwise form $\frac{1}{2}(\hat{A}\hat{B} + \hat{B}\hat{A})$.

### Common mistake

Students often assume the product $\hat{A}\hat{B}$ of two Hermitian operators is automatically Hermitian. Because $(\hat{A}\hat{B})^\dagger = \hat{B}^\dagger\hat{A}^\dagger = \hat{B}\hat{A}$, non-commuting products are non-Hermitian and cannot represent physical observables.

## Related concepts

This lesson builds on Hilbert space and Dirac bra-ket notation and Matrix diagonalization. It leads directly to Commutators and generalized uncertainty, Time-independent nondegenerate perturbation theory, Rayleigh-Ritz variational principle and Dirac-von Neumann Hilbert-space axioms of quantum mechanics.
