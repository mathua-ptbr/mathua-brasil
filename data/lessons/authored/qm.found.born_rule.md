# Wavefunctions and the Born probability interpretation

What physical quantity oscillates in a quantum matter wave? Max Born resolved this question in 1926 by interpreting the complex wavefunction $\psi(x,t)$ as a probability amplitude rather than a smeared mass or charge density: its squared modulus $|\psi(x,t)|^2 = \psi^*(x,t)\psi(x,t)$ equals the probability density for detecting the particle at position $x$ and time $t$. Single-electron double-slit experiments confirm this directly as individual point impacts gradually assemble the continuous interference fringe distribution predicted by $|\psi|^2$.

## Normalization of continuous wavefunctions

Because a bound particle exists somewhere upon detection, every physical state in $L^2(\mathbb{R})$ must satisfy $\int_{-\infty}^\infty |\psi(x,t)|^2\,\mathrm{d}x = 1$. Multiplying $\psi$ by a global constant phase $e^{i\gamma}$ ($\gamma \in \mathbb{R}$) leaves $|\psi|^2$ and all observable probabilities invariant.

## Interval detection probabilities

Detection probability inside an interval $[a, b]$ is $P(a \le x \le b) = \int_a^b |\psi(x,t)|^2\,\mathrm{d}x$. For a tiny detector width $\Delta x$ centered at $x_0$, $P \approx |\psi(x_0, t)|^2\Delta x$, while probability at an exact point is zero.

## Discrete basis expansion and Born rule

Expanding a normalized state $|\psi\rangle = \sum_n c_n |\phi_n\rangle$ in an orthonormal eigenbasis $\{|\phi_n\rangle\}$ yields outcome probability $P_n = |c_n|^2$ with $\sum_n |c_n|^2 = 1$. Relative phases between distinct $c_n$ produce interference when measuring incompatible observables.

## Definition

In 1D, $\psi(x,t) \in L^2(\mathbb{R})$ carries SI unit $\mathrm{m^{-1/2}}$ (dimension $L^{-1/2}$) so probability density $\rho(x,t) = |\psi(x,t)|^2$ carries $\mathrm{m^{-1}}$ (in 3D, $\psi$ carries $\mathrm{m^{-3/2}}$ and $|\psi|^2$ carries $\mathrm{m^{-3}}$). The Born rule states
$$\int_{-\infty}^\infty |\psi(x,t)|^2\,\mathrm{d}x = 1, \qquad P(a \le x \le b) = \int_a^b |\psi(x,t)|^2\,\mathrm{d}x \in [0, 1], \qquad P_n = |c_n|^2.$$

## Derivation

Given unnormalized $\tilde{\psi}(x) = A f(x)$ with finite integral $I = \int_{-\infty}^\infty |f(x)|^2\,\mathrm{d}x > 0$, enforcing $\int |A f(x)|^2\,\mathrm{d}x = |A|^2 I = 1$ fixes $|A| = I^{-1/2}$ (conventionally real positive $A = I^{-1/2}$). For a superposition $\psi = \sum_n c_n \phi_n$ of orthonormal states ($\int \phi_m^*\phi_n\,\mathrm{d}x = \delta_{mn}$):
$$1 = \int |\psi|^2\,\mathrm{d}x = \sum_{m,n} c_m^* c_n \int \phi_m^*\phi_n\,\mathrm{d}x = \sum_{m,n} c_m^* c_n \delta_{mn} = \sum_n |c_n|^2,$$
confirming that $\{|c_n|^2\}$ forms a valid normalized discrete probability distribution.

## Worked example

Consider $\psi(x) = A(1 - |x|/L)$ on $[-L, L]$ (0 outside) with $L = 6\,\mathrm{nm}$. Find $A$ and $P(|x| \le L/2)$.

1. Normalization by even symmetry:
$$1 = 2 A^2\int_0^L\left(1 - \frac{x}{L}\right)^2\mathrm{d}x = \frac{2}{3}A^2 L \implies A = \sqrt{\frac{3}{2L}} = \sqrt{\frac{3}{12\,\mathrm{nm}}} = 0.50\,\mathrm{nm^{-1/2}}.$$
Unit check: $A^2 L$ is dimensionless.
2. Middle-half probability:
$$P\left(|x| \le \frac{L}{2}\right) = 2 A^2\int_0^{L/2}\left(1 - \frac{x}{L}\right)^2\mathrm{d}x = 1 - \left(\frac{1}{2}\right)^3 = \frac{7}{8} = 0.875.$$

## Limiting cases and validity

As $[a, b] \to (-\infty, \infty)$, $P \to 1$; as $b \to a$, $P \to 0$. Infinite plane waves $e^{ikx}$ are not square-integrable and must be normalized by probability flux or box periodicity. In relativistic regimes where particle number changes, multi-particle quantum fields replace single-particle wavefunctions.

### Common mistake

A frequent error is omitting complex conjugation by computing $\psi^2$ instead of $\psi^*\psi$ when $\psi$ is complex, or integrating $\psi(x)$ rather than $|\psi(x)|^2$ during normalization. Probability densities must always be real and nonnegative.

## Related concepts

This lesson builds on Gaussian wave packets and dispersion and Modulus of a complex number. It leads directly to Time-dependent Schrodinger equation.
