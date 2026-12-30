# Parity, charge conjugation and time-reversal symmetries

Beyond continuous Poincare transformations, relativistic physics admits three fundamental discrete symmetries: spatial inversion **parity** $\mathcal{P}$ ($\mathbf{x} \mapsto -\mathbf{x}$), particle-antiparticle exchange **charge conjugation** $\mathcal{C}$ and motion reversal **time reversal** $\mathcal{T}$ ($t \mapsto -t$). While the weak interaction famously violates $\mathcal{P}$, $\mathcal{C}$ and even their product $\mathcal{CP}$, the **CPT theorem** proves that every local, Lorentz-invariant, Hermitian quantum field theory is strictly invariant under the combined antiunitary symmetry $\Theta = \mathcal{C}\mathcal{P}\mathcal{T}$, forcing exact equality of masses and lifetimes between particles and antiparticles.

## Discrete operators on Dirac spinors and bilinears

In the Dirac representation (with metric $\eta = \operatorname{diag}(+1, -1, -1, -1)$), parity acts unitarily on the Dirac field as $\mathcal{P}\psi(t, \mathbf{x})\mathcal{P}^{-1} = \eta_P \gamma^0 \psi(t, -\mathbf{x})$ ($|\eta_P| = 1$). Because $\gamma^0 \gamma_5 \gamma^0 = -\gamma_5$, parity swaps left- and right-handed Weyl spinors ($\psi_L \leftrightarrow \psi_R$) and multiplies Dirac bilinears by definite intrinsic parities: scalar $\bar{\psi}\psi$ ($+1$), pseudoscalar $i\bar{\psi}\gamma_5\psi$ ($-1$), vector $\bar{\psi}\gamma^\mu\psi$ ($+1$ for $\mu=0$, $-1$ for spatial $\mu=i$) and axial vector $\bar{\psi}\gamma^\mu\gamma_5\psi$ ($-1$ for $\mu=0$, $+1$ for $\mu=i$). Notably, an antifermion carries the **opposite** intrinsic parity to its fermion ($\eta_{\bar{f}} = -\eta_f$), so a fermion-antifermion pair with orbital angular momentum $L$ has total parity $P = (-1)^{L+1}$!

## Charge conjugation and antiunitary time reversal

Charge conjugation $\mathcal{C}$ is a unitary operator on Fock space swapping particles and antiparticles while reversing electric charge $Q \mapsto -Q$; on the classical Dirac spinor it acts as $\psi^c = C\bar{\psi}^T$ where $C\gamma^\mu C^{-1} = -(\gamma^\mu)^T$ (in the Dirac basis, $C = i\gamma^2\gamma^0$). A **Majorana fermion** satisfies the self-conjugate condition $\psi^c = \psi$. By contrast, Wigner's theorem forces time reversal $\mathcal{T}$ to be **antiunitary**: $\mathcal{T} i \mathcal{T}^{-1} = -i$, flipping momentum $\mathbf{p} \mapsto -\mathbf{p}$ and spin $\mathbf{J} \mapsto -\mathbf{J}$ while preserving position $\mathbf{x}$ and energy $H$.

## Kramers degeneracy and the CPT theorem

For any spin-$s$ system, applying time reversal twice yields $\mathcal{T}^2 = (-1)^{2s} I$: $\mathcal{T}^2 = +I$ for integer spin (bosons) and $\mathcal{T}^2 = -I$ for half-integer spin (fermions). Whenever $\mathcal{T}^2 = -I$ and $[H, \mathcal{T}] = 0$, **Kramers' theorem** guarantees that every energy level is at least doubly degenerate! Combining all three symmetries gives the antiunitary operator $\Theta = \mathcal{C}\mathcal{P}\mathcal{T}$, which reverses all four spacetime coordinates $x^\mu \mapsto -x^\mu$ — a transformation smoothly reachable by complexified Lorentz transformations in $\mathrm{SO}(4, \mathbb{C})$ — guaranteeing exact $\mathcal{CPT}$ symmetry for every local Lorentz-invariant QFT.

## Definition

On a quantum Hilbert space $\mathcal{H}$ with Hamiltonian $H$, charge $Q$, position $\mathbf{X}$, momentum $\mathbf{P}$ and angular momentum $\mathbf{J}$:
1. **Parity** $\mathcal{P}$ is unitary with $\mathcal{P}(\mathbf{X}, \mathbf{P}, \mathbf{J})\mathcal{P}^{-1} = (-\mathbf{X}, -\mathbf{P}, +\mathbf{J})$.
2. **Charge conjugation** $\mathcal{C}$ is unitary with $\mathcal{C}Q\mathcal{C}^{-1} = -Q$ and leaves $(\mathbf{X}, \mathbf{P}, \mathbf{J})$ invariant.
3. **Time reversal** $\mathcal{T}$ is antiunitary with $\mathcal{T}(\mathbf{X}, \mathbf{P}, \mathbf{J}, H)\mathcal{T}^{-1} = (+\mathbf{X}, -\mathbf{P}, -\mathbf{J}, +H)$ and $\mathcal{T}^2 = (-1)^{2s} I$ on spin-$s$ states.

## Theorem

**Kramers Degeneracy Theorem.** Let $\mathcal{T}$ be an antiunitary time-reversal operator on $\mathcal{H}$ satisfying $\mathcal{T}^2 = -I$, and let $H$ be a self-adjoint Hamiltonian commuting with $\mathcal{T}$ ($H\mathcal{T} = \mathcal{T}H$). Then for every eigenstate $\psi$ of $H$ with eigenvalue $E$, the state $\mathcal{T}\psi$ is an eigenstate with the same energy $E$ that is strictly orthogonal to $\psi$: $\langle \psi, \mathcal{T}\psi \rangle = 0$. Consequently every eigenvalue of $H$ has **even** multiplicity.

## Proof

Let $H\psi = E\psi$ with $\|\psi\| = 1$. Since $E \in \mathbb{R}$ and $H\mathcal{T} = \mathcal{T}H$, applying $\mathcal{T}$ yields
$$H(\mathcal{T}\psi) = \mathcal{T}(H\psi) = \mathcal{T}(E\psi) = \bar{E}(\mathcal{T}\psi) = E(\mathcal{T}\psi),$$
so $\mathcal{T}\psi$ lies in the same eigenspace $\mathcal{H}_E$ and has norm $\|\mathcal{T}\psi\| = \|\psi\| = 1$. To prove orthogonality, use the antiunitary identity $\langle \mathcal{T}\phi, \mathcal{T}\chi \rangle = \langle \chi, \phi \rangle$ with $\phi = \psi$ and $\chi = \mathcal{T}\psi$:
$$\langle \psi, \mathcal{T}\psi \rangle = \langle \mathcal{T}(\mathcal{T}\psi), \mathcal{T}\psi \rangle = \langle \mathcal{T}^2\psi, \mathcal{T}\psi \rangle = \langle -\psi, \mathcal{T}\psi \rangle = -\langle \psi, \mathcal{T}\psi \rangle.$$
Therefore $2\langle \psi, \mathcal{T}\psi \rangle = 0$, giving $\langle \psi, \mathcal{T}\psi \rangle = 0$. Since $\psi$ and $\mathcal{T}\psi$ are orthonormal vectors in $\mathcal{H}_E$, repeating the argument on the $\mathcal{T}$-invariant orthogonal complement $\{\psi, \mathcal{T}\psi\}^{\perp} \cap \mathcal{H}_E$ decomposes every finite-dimensional eigenspace into orthogonal Kramers pairs, proving $\dim \mathcal{H}_E$ is even.

## Worked example

Consider positronium (an $e^- e^+$ bound state of two spin-$1/2$ fermions) in orbital angular momentum state $L$ and total spin $S \in \{0, 1\}$. Compute its parity $P$ and charge-conjugation eigenvalue $C$:
- Parity includes the opposite intrinsic parity $(-1)$ of the antifermion times the spatial spherical harmonic parity $(-1)^L$: $P = (-1)^{L+1}$.
- Charge conjugation swaps the $e^-$ and $e^+$ labels, which by Fermi-Dirac antisymmetry equals $(-1)$ times the spin exchange $(-1)^{S+1}$ times spatial exchange $(-1)^L$: $C = (-1)^{L+S}$.

For parapositronium ($^1 S_0$: $L = 0, S = 0$), $P = (-1)^1 = -1$ and $C = (-1)^0 = +1$, allowing decay into 2 photons (since $C(\gamma) = -1$ gives $C(n\gamma) = (-1)^n = +1$ for $n = 2$). For orthopositronium ($^3 S_1$: $L = 0, S = 1$), $P = -1$ and $C = -1$, forbidding $2\gamma$ decay and forcing decay into at least 3 photons!

## Counterexample

Both hypotheses of Kramers' theorem — **half-integer spin** ($\mathcal{T}^2 = -I$) and **time-reversal invariance** ($[H, \mathcal{T}] = 0$) — are strictly necessary. First, for an integer-spin system such as a spin-1 particle ($\mathcal{T}^2 = +I$), the proof yields $\langle \psi, \mathcal{T}\psi \rangle = +\langle \psi, \mathcal{T}\psi \rangle$, giving no contradiction; indeed $H = D J_z^2$ ($D > 0$) commutes with $\mathcal{T}$ yet has a **nondegenerate** ground state $|j=1, m=0\rangle$ of energy 0. Second, adding an external magnetic field $H_Z = -\mu B_z \sigma_z$ to a spin-$1/2$ particle breaks time-reversal symmetry ($\mathcal{T}H_Z\mathcal{T}^{-1} = -H_Z \neq H_Z$) and immediately splits the Kramers doublet into two nondegenerate levels $\pm\mu B_z$ (Zeeman splitting).

### Common mistake

Students frequently treat $\mathcal{C}\mathcal{P}\mathcal{T}$ invariance as implying that $\mathcal{P}$, $\mathcal{C}$ and $\mathcal{T}$ must each be conserved individually or think that electric fields lift Kramers degeneracy. In fact, an arbitrary electrostatic crystal field $V(\mathbf{x})$ commutes with $\mathcal{T}$ and can NEVER split a Kramers doublet of an odd-electron ion; only a magnetic field (breaking $\mathcal{T}$) can lift Kramers degeneracy.

## Related concepts

This lesson builds on Dirac equation, spinors and antiparticles and Wigner's theorem on symmetry transformations. It provides key constraints for topological insulators, particle decay selection rules and quantum field theory.
