# Quantum harmonic oscillator analytic eigenfunctions

Any smooth potential energy minimum $V(x)$ is locally quadratic around equilibrium: $V(x) \approx V(x_0) + \frac{1}{2}m\omega^2(x - x_0)^2$. This universality makes the quantum harmonic oscillator (QHO) the primary model of molecular vibrations, crystal phonons, trapped ions and quantized electromagnetic modes. Solving the TISE via Frobenius power series forces termination into Hermite polynomials $H_n(\xi)$ times a Gaussian envelope, producing equally spaced energy levels $E_n = (n + \frac{1}{2})\hbar\omega$ ($n = 0, 1, 2, \dots$) with irreducible zero-point energy $\frac{1}{2}\hbar\omega$.

## Characteristic length scale and dimensionless TISE

Defining oscillator length $x_0 = \sqrt{\hbar/(m\omega)}$ and $\xi = x/x_0$ casts the TISE as $\psi''(\xi) + (\varepsilon - \xi^2)\psi(\xi) = 0$ with $\varepsilon = 2E/(\hbar\omega)$. Factoring out the asymptotic Gaussian $e^{-\xi^2/2}$ leaves Hermite's equation $h'' - 2\xi h' + (\varepsilon - 1)h = 0$.

## Hermite polynomials, nodes and parity

Normalizability forces $\varepsilon - 1 = 2n$ ($n = 0, 1, 2, \dots$), reducing $h(\xi)$ to the $n$-th Hermite polynomial $H_n(\xi)$ ($H_0 = 1$, $H_1 = 2\xi$, $H_2 = 4\xi^2 - 2$, $H_3 = 8\xi^3 - 12\xi$). Eigenstate $\psi_n$ has parity $(-1)^n$ and exactly $n$ real nodes.

## Equally spaced spectrum and turning points

Every adjacent pair of QHO levels is separated by $\Delta E = \hbar\omega$. Classical turning points where $E_n = \frac{1}{2}m\omega^2 x_{\text{tp}}^2$ sit at $x_{\text{tp}} = \pm x_0\sqrt{2n + 1}$; beyond $|x| > x_{\text{tp}}$, Gaussian tails extend into the classically forbidden region ($15.7\%$ of ground-state probability lies outside $\pm x_0$).

## Definition

For $V(x) = \frac{1}{2}m\omega^2 x^2$ ($m > 0$ in $\mathrm{kg}$; $\omega > 0$ in $\mathrm{rad/s}$), set $x_0 = \sqrt{\hbar/(m\omega)}$ ($\mathrm{m}$, dimension $L$) and $\xi = x/x_0$. For $n = 0, 1, 2, \dots$:
$$E_n = \left(n + \frac{1}{2}\right)\hbar\omega, \qquad \psi_n(x) = \frac{1}{\sqrt{2^n n!\sqrt{\pi}\,x_0}}\,H_n\!\left(\frac{x}{x_0}\right)e^{-x^2/(2x_0^2)},$$
$$x_{\text{tp},n} = x_0\sqrt{2n + 1}, \qquad \sigma_{x,n} = x_0\sqrt{n + \frac{1}{2}}.$$

## Derivation

Substitute $\psi(\xi) = h(\xi)e^{-\xi^2/2}$ into $\psi'' + (\varepsilon - \xi^2)\psi = 0$ to cancel $\xi^2 h$, leaving $h'' - 2\xi h' + (\varepsilon - 1)h = 0$. Expanding $h(\xi) = \sum_{j=0}^\infty a_j \xi^j$ yields the recursion
$$a_{j+2} = \frac{2j + 1 - \varepsilon}{(j + 1)(j + 2)}\,a_j.$$
A non-terminating series obeys $a_{j+2}/a_j \sim 2/j$ like $e^{+\xi^2}$, making $\psi \sim e^{+\xi^2/2}$ diverge. Truncation at degree $n$ demands $\varepsilon = 2n + 1$, fixing $E_n = (n + \frac{1}{2})\hbar\omega$ and yielding $H_n(\xi)$.

## Worked example

A vibrating molecule has $\hbar\omega = 0.24\,\mathrm{eV}$ and $x_0 = 0.010\,\mathrm{nm}$. Find $E_0$, $E_4$, $x_{\text{tp},4}$ and $\sigma_{x,4}$.

1. Zero-point and $n = 4$ energies: $E_0 = 0.5(0.24) = 0.12\,\mathrm{eV}$ and $E_4 = 4.5(0.24) = 1.08\,\mathrm{eV}$. Unit check: $\mathrm{eV}$.
2. Turning point: $x_{\text{tp},4} = 0.010\sqrt{2(4) + 1} = 0.030\,\mathrm{nm}$.
3. Position spread: $\sigma_{x,4} = 0.010\sqrt{4.5} \approx 0.0212\,\mathrm{nm}$.

## Limiting cases and validity

As $n \to \infty$, the envelope of $|\psi_n|^2$ peaks near $\pm x_{\text{tp}}$, matching classical dwell density $[\pi\sqrt{x_{\text{tp}}^2 - x^2}]^{-1}$. As $\hbar \to 0$, $E_0 \to 0$ and the spectrum becomes continuous. Real molecular bonds soften at large stretch (Morse anharmonicity), shrinking high vibrational spacings toward dissociation.

### Common mistake

Students often start the QHO index at $n = 1$ (as in the infinite well) or set $E_0 = 0$. The harmonic oscillator starts at $n = 0$ with 0 nodes and nonzero zero-point energy $\frac{1}{2}\hbar\omega$.

## Related concepts

This lesson builds on Infinite square well and quantized energies and Simple harmonic oscillator dynamics. It leads directly to Creation and annihilation ladder operators.
