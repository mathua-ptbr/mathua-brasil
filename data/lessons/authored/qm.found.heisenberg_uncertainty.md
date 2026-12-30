# Heisenberg position-momentum uncertainty relation

Classical mechanics allows specifying position and momentum simultaneously to arbitrary precision. In 1927 Werner Heisenberg proved that quantum states obey a fundamental reciprocal bound: across identically prepared ensembles, position and momentum standard deviations always satisfy $\sigma_x \sigma_p \ge \hbar/2$. Rather than an experimental flaw, this inequality is an intrinsic mathematical consequence of Fourier duality and the canonical commutator $[\hat{x}, \hat{p}] = i\hbar$, stabilizing atoms against electrostatic collapse and enforcing zero-point kinetic energy in every confined system.

## Standard deviation bound and minimum-uncertainty states

For any normalized state $\psi(x)$ with $\sigma_x = \sqrt{\langle x^2\rangle - \langle x\rangle^2}$ and $\sigma_p = \sqrt{\langle p^2\rangle - \langle p\rangle^2}$, the Kennard-Heisenberg inequality states $\sigma_x\sigma_p \ge \hbar/2$. Equality holds exclusively for unchirped Gaussian wave packets.

## Zero-point confinement energy estimates

Confining a particle of mass $m$ to scale $\Delta x$ forces $\sigma_p \ge \hbar/(2\Delta x)$ and minimum kinetic energy $K_{\min} \sim \sigma_p^2/(2m) \ge \hbar^2/(8 m\Delta x^2)$. Minimizing $K_{\min} + V(\Delta x)$ gives order-unity estimates for atomic and oscillator ground-state energies.

## Energy-time uncertainty and spectral line broadening

An unstable state decaying with lifetime $\tau$ exhibits a Lorentzian spectral energy width $\Delta E \ge \hbar/(2\tau)$ (FWHM $\Gamma = \hbar/\tau$), directly observed in natural atomic linewidths and short-lived particle resonances.

## Definition

On $L^2(\mathbb{R})$ with $\hat{x}$ ($\mathrm{m}$, dimension $L$), $\hat{p} = -i\hbar\,\mathrm{d}/\mathrm{d}x$ ($\mathrm{kg\cdot m/s}$) and $\hbar = 1.0546 \times 10^{-34}\,\mathrm{J\cdot s} = 6.5821 \times 10^{-16}\,\mathrm{eV\cdot s}$,
$$\sigma_x \sigma_p \ge \frac{\hbar}{2}, \qquad \Delta E\,\Delta t \ge \frac{\hbar}{2},$$
where $\sigma_x \sigma_p$ has units of action ($\mathrm{J\cdot s}$, dimension $M L^2 T^{-1}$).

## Derivation

Shift coordinates so $\langle x\rangle = \langle p\rangle = 0$. For real $\lambda$, nonnegativity gives $0 \le \|(\hat{x} + i\lambda\hat{p})\psi\|^2 = \sigma_p^2\lambda^2 - \hbar\lambda + \sigma_x^2$ (using $[\hat{x}, \hat{p}] = i\hbar$). Its discriminant must satisfy $\hbar^2 - 4\sigma_x^2\sigma_p^2 \le 0$, proving $\sigma_x\sigma_p \ge \hbar/2$, with equality iff $(\hat{x} + i\lambda\hat{p})\psi = 0$ (Gaussian).

## Worked example

An excited atomic level has lifetime $\tau = 2.0\,\mathrm{ns}$; separately a particle is confined to $\sigma_x = 0.50\,\mathrm{nm}$. Using $\hbar = 6.58 \times 10^{-16}\,\mathrm{eV\cdot s}$ and $\hbar c = 197.3\,\mathrm{eV\cdot nm}$, find $\Delta E_{\min}$ and $\sigma_{p,\min}c$.

1. Energy width: $\Delta E_{\min} = \hbar/(2\tau) = (6.58 \times 10^{-16})/(4.0 \times 10^{-9}) = 1.645 \times 10^{-7}\,\mathrm{eV} \approx 0.165\,\mu\mathrm{eV}$. Unit check: $(\mathrm{eV\cdot s})/\mathrm{s} = \mathrm{eV}$.
2. Momentum bound: $\sigma_{p,\min}c = \hbar c/(2\sigma_x) = 197.3/(1.00) = 197.3\,\mathrm{eV}$, so $\sigma_{p,\min} = 197.3\,\mathrm{eV}/c$.

## Limiting cases and validity

In the classical limit $\hbar \to 0$, $\sigma_x\sigma_p \ge 0$ permits sharp simultaneous phase-space points. For a delocalized plane wave ($\sigma_x \to \infty$), $\sigma_p \to 0$. Orthogonal axes decouple completely: $\sigma_x \sigma_{p_y}$ has no nonzero floor because $[\hat{x}, \hat{p}_y] = 0$.

### Common mistake

A persistent misconception claims uncertainty forbids measuring $x$ sharply on a single particle or comes merely from clumsy apparatus kicks. Any single $x$ measurement can be arbitrarily precise; the law constrains the statistical scatter $\sigma_p \ge \hbar/(2\sigma_x)$ of an ensemble prepared with width $\sigma_x$.

## Related concepts

This lesson builds on Gaussian wave packets and dispersion and Variance. It leads directly to Commutators and generalized uncertainty.
