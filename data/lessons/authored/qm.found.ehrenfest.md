# Expectation values and Ehrenfest's theorem

Single quantum measurements return random eigenvalues governed by the Born rule, yet averaging over many identically prepared copies yields deterministic expectation values. In 1927 Paul Ehrenfest proved that quantum averages $\langle x\rangle$ and $\langle p\rangle$ obey equations of motion mirroring Hamilton's and Newton's laws: $\mathrm{d}\langle x\rangle/\mathrm{d}t = \langle p\rangle/m$ and $\mathrm{d}\langle p\rangle/\mathrm{d}t = -\langle V'(x)\rangle$. Ehrenfest's theorem shows how Newtonian trajectories emerge for narrow wave packets and pinpoints when anharmonic potentials produce quantum departures.

## Position and momentum expectation values

In position representation, $\langle f(x)\rangle = \int \psi^* f(x)\psi\,\mathrm{d}x$, $\langle p\rangle = \int \psi^*(-i\hbar\,\partial_x\psi)\,\mathrm{d}x$ and $\langle p^2\rangle = -\hbar^2\int \psi^*\partial_x^2\psi\,\mathrm{d}x$. For any real bound wavefunction, integration by parts forces $\langle p\rangle = 0$.

## Ehrenfest's equations of motion

Differentiating expectation values via the TDSE yields $\mathrm{d}\langle x\rangle/\mathrm{d}t = \langle p\rangle/m$ and $\mathrm{d}\langle p\rangle/\mathrm{d}t = \langle F(x)\rangle = -\langle V'(x)\rangle$. Acceleration tracks the average force $\langle F(x)\rangle$ rather than necessarily the force evaluated at the average position $F(\langle x\rangle)$.

## Virial theorem and stationary averages

In any stationary state, $\mathrm{d}\langle A\rangle/\mathrm{d}t = 0$ for static $\hat{A}$. Setting $\hat{A} = \hat{x}\hat{p}$ gives the quantum virial theorem $2\langle T\rangle = \langle x V'(x)\rangle$. For power-law potentials $V = c x^k$, $\langle T\rangle = \frac{k}{2}\langle V\rangle$ ($\langle T\rangle = \langle V\rangle$ for harmonic; $\langle T\rangle = -\frac{1}{2}\langle V\rangle$ for Coulomb).

## Definition

For normalized $\psi(x,t) \in L^2(\mathbb{R})$, static Hermitian $\hat{A}$ and $\hat{H} = \hat{p}^2/(2m) + V(\hat{x})$, $\langle A\rangle = \langle\psi|\hat{A}|\psi\rangle$ (carrying the unit of $A$) obeys
$$\frac{\mathrm{d}\langle A\rangle}{\mathrm{d}t} = \frac{1}{i\hbar}\langle[\hat{A}, \hat{H}]\rangle + \left\langle\frac{\partial\hat{A}}{\partial t}\right\rangle, \qquad \frac{\mathrm{d}\langle x\rangle}{\mathrm{d}t} = \frac{\langle p\rangle}{m}, \qquad \frac{\mathrm{d}\langle p\rangle}{\mathrm{d}t} = -\langle V'(x)\rangle, \qquad 2\langle T\rangle = \langle x V'(x)\rangle_{\text{stat}}.$$

## Derivation

Differentiating $\langle\psi|\hat{A}|\psi\rangle$ via $i\hbar\partial_t|\psi\rangle = \hat{H}|\psi\rangle$ and $-i\hbar\partial_t\langle\psi| = \langle\psi|\hat{H}$ yields $\frac{\mathrm{d}\langle A\rangle}{\mathrm{d}t} = \frac{1}{i\hbar}\langle[\hat{A}, \hat{H}]\rangle + \langle\partial_t\hat{A}\rangle$. Using $[\hat{x}, \hat{p}^2] = 2i\hbar\hat{p}$ gives $\mathrm{d}\langle x\rangle/\mathrm{d}t = \langle p\rangle/m$; using $[\hat{p}, V(\hat{x})] = -i\hbar V'(\hat{x})$ gives $\mathrm{d}\langle p\rangle/\mathrm{d}t = -\langle V'(\hat{x})\rangle$.

## Worked example

A particle ($m = 2.0\,\mathrm{kg}$) in $V(x) = \frac{1}{2}kx^2$ ($k = 50\,\mathrm{N/m}$) starts at $\langle x\rangle_0 = 0.40\,\mathrm{m}$, $\langle p\rangle_0 = 0$. Separately, a stationary state in $V = c x^4$ has $E = 15.0\,\mathrm{eV}$. Find $\langle x\rangle(\pi/15)$ and quartic $\langle T\rangle, \langle V\rangle$.

1. Harmonic ($\omega = \sqrt{50/2} = 5.0\,\mathrm{rad/s}$): linear $V'(x) = kx$ makes $\langle x\rangle(t) = 0.40\cos(5t)$, so $\langle x\rangle(\pi/15) = 0.40\cos(\pi/3) = 0.20\,\mathrm{m}$.
2. Quartic virial ($k = 4$): $\langle T\rangle = 2\langle V\rangle$ and $\langle T\rangle + \langle V\rangle = 15.0\,\mathrm{eV} \implies \langle V\rangle = 5.0\,\mathrm{eV}$, $\langle T\rangle = 10.0\,\mathrm{eV}$.

## Limiting cases and validity

For any quadratic potential, $\langle V'(x)\rangle = V'(\langle x\rangle)$ holds identically for every packet width. For anharmonic $V$ ($V''' \neq 0$), $\langle V'(x)\rangle \approx V'(\langle x\rangle) + \frac{1}{2}\sigma_x^2 V'''(\langle x\rangle)$ restricts classical motion to narrow packets.

### Common mistake

Students often think Ehrenfest's theorem proves $m\,\mathrm{d}^2\langle x\rangle/\mathrm{d}t^2 = F(\langle x\rangle)$ universally. In anharmonic potentials with broad packets, $\langle F(x)\rangle \neq F(\langle x\rangle)$ causes quantum deviations.

## Related concepts

This lesson builds on Stationary states and the time-independent Schrodinger equation and Newton's second law and equation of motion.
