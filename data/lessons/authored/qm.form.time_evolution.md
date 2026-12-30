# Unitary time evolution and Heisenberg picture

In Schrodinger's picture, state vectors $|\psi(t)\rangle$ rotate through Hilbert space while operators stay fixed. Preserving all inner products $\langle\phi(t)|\psi(t)\rangle = \langle\phi(0)|\psi(0)\rangle$ requires time evolution by a unitary operator $\hat{U}(t) = e^{-i\hat{H}t/\hbar}$ ($\hat{U}^\dagger\hat{U} = \hat{I}$). Werner Heisenberg showed that we can equivalently hold states fixed at $|\psi(0)\rangle$ and rotate the operators via $\hat{A}_H(t) = \hat{U}^\dagger(t)\hat{A}_S\hat{U}(t)$, yielding identical experimental predictions plus operator equations of motion directly paralleling classical mechanics and quantum field theory.

## Unitary time-evolution operator

For time-independent $\hat{H}$, $\hat{U}(t) = \exp(-i\hat{H}t/\hbar) = \sum_n e^{-i E_n t/\hbar}|E_n\rangle\langle E_n|$ maps $|\psi(0)\rangle$ to $|\psi(t)\rangle$. Unitarity $\hat{U}^\dagger\hat{U} = \hat{I}$ enforces norm conservation and exact time reversal $\hat{U}(-t) = \hat{U}^\dagger(t)$.

## Heisenberg picture and operator equations of motion

Defining $\hat{A}_H(t) = \hat{U}^\dagger(t)\hat{A}_S\hat{U}(t)$ leaves all expectation values unchanged and yields $\frac{\mathrm{d}\hat{A}_H}{\mathrm{d}t} = \frac{i}{\hbar}[\hat{H}, \hat{A}_H] + (\frac{\partial\hat{A}}{\partial t})_H$. Every static operator commuting with $\hat{H}$ is an exact constant of motion.

## Exact operator solutions via Baker-Campbell-Hausdorff

Simple Hamiltonians yield closed Heisenberg solutions: free particle $\hat{x}_H(t) = \hat{x}_0 + (\hat{p}_0/m)t$; harmonic oscillator $\hat{a}_H(t) = \hat{a}_0 e^{-i\omega t}$; precessing spin in $\hat{H} = \omega_0\hat{S}_z$ obeys $\hat{S}_{x,H}(t) = \hat{S}_x\cos(\omega_0 t) - \hat{S}_y\sin(\omega_0 t)$.

## Definition

For static Hermitian $\hat{H}$ ($\mathrm{J}$ or $\mathrm{eV}$) and time $t \in \mathbb{R}$ ($\mathrm{s}$), $\hat{U}(t) = e^{-i\hat{H}t/\hbar}$ obeys $\hat{U}^\dagger\hat{U} = \hat{I}$ and
$$|\psi_S(t)\rangle = \hat{U}(t)|\psi_H\rangle, \qquad \hat{A}_H(t) = \hat{U}^\dagger(t)\hat{A}_S\hat{U}(t), \qquad \frac{\mathrm{d}\hat{A}_H}{\mathrm{d}t} = \frac{i}{\hbar}[\hat{H}, \hat{A}_H] + \left(\frac{\partial\hat{A}}{\partial t}\right)_H.$$

## Derivation

Differentiating $\hat{U}(t) = e^{-i\hat{H}t/\hbar}$ yields $i\hbar\dot{\hat{U}} = \hat{H}\hat{U}$ and $-i\hbar\dot{\hat{U}}^\dagger = \hat{U}^\dagger\hat{H}$. Applying the product rule to $\hat{A}_H(t) = \hat{U}^\dagger\hat{A}_S\hat{U}$ with $[\hat{H}, \hat{U}] = 0$ immediately gives $\frac{\mathrm{d}\hat{A}_H}{\mathrm{d}t} = \frac{i}{\hbar}[\hat{H}, \hat{A}_H] + (\partial_t\hat{A})_H$.

## Worked example

A spin-1/2 in $\hat{H} = \omega_0\hat{S}_z$ ($\omega_0 = 4.0 \times 10^8\,\mathrm{rad/s}$) starts in $|+x\rangle$. Find $T_L$, $\langle S_x(t)\rangle/(\hbar/2)$ at $\omega_0 t = \pi/3$ and survival probability $|\langle +x|\psi(t)\rangle|^2$.

1. Larmor period: $T_L = 2\pi/\omega_0 \approx 15.7\,\mathrm{ns}$ (unit $\mathrm{s}$).
2. Precession: $\langle S_x(t)\rangle/(\hbar/2) = \cos(\pi/3) = 0.50$; survival: $\cos^2(\omega_0 t/2) = \cos^2(\pi/6) = 0.75$.

## Limiting cases and validity

As $t \to 0$, $\hat{U}(t) = \hat{I} - \frac{it}{\hbar}\hat{H} + \mathcal{O}(t^2)$ identifies $\hat{H}/\hbar$ as the infinitesimal time-translation generator. When $[\hat{H}(t_1), \hat{H}(t_2)] \neq 0$, a time-ordered Dyson exponential replaces $e^{-i\int\hat{H}\,\mathrm{d}t/\hbar}$; open dissipative systems require non-unitary Lindblad evolution.

### Common mistake

A frequent sign error is writing $\frac{\mathrm{d}\hat{A}_H}{\mathrm{d}t} = -\frac{i}{\hbar}[\hat{H}, \hat{A}_H]$ instead of $+\frac{i}{\hbar}[\hat{H}, \hat{A}_H] = \frac{1}{i\hbar}[\hat{A}_H, \hat{H}]$. Remember $1/i = -i$ and swapping commutator arguments flips sign.

## Related concepts

This lesson builds on Commutators and generalized uncertainty and Time-dependent Schrodinger equation. It leads directly to Time-dependent perturbations and Fermi's golden rule and Stone's theorem and strongly continuous unitary groups.
