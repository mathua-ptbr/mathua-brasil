# Delta-function well and barrier potentials

A Dirac delta potential $V(x) = \lambda\delta(x)$ (attractive well for $\lambda = -\alpha < 0$; repulsive barrier for $\lambda = +\alpha > 0$) models any short-range interaction whose width is far smaller than the particle's de Broglie wavelength. Because $V = 0$ everywhere away from $x = 0$, the TISE reduces to free-particle segments joined by one slope-jump condition, yielding an exact unique bound state, exact scattering transmission across all energies and the analytically solvable Kronig-Penney crystal band model.

## Derivative discontinuity across a delta spike

Integrating the TISE across $[-\epsilon, +\epsilon]$ as $\epsilon \to 0^+$ leaves $\psi$ continuous at $x = 0$ while imposing a sharp kink $\psi'(0^+) - \psi'(0^-) = (2m\lambda/\hbar^2)\psi(0)$.

## Unique bound state of the attractive delta well

For $V(x) = -\alpha\delta(x)$ ($\alpha > 0$), normalizable decay $\psi(x) = \sqrt{\kappa}\,e^{-\kappa|x|}$ obeys $-2\kappa = -2m\alpha/\hbar^2$, fixing $\kappa = m\alpha/\hbar^2$ uniquely and giving exactly ONE bound state at $E_b = -m\alpha^2/(2\hbar^2)$ for any $\alpha > 0$.

## Scattering reflection and transmission

For $E = \hbar^2 k^2/(2m) > 0$, matching $\psi$ and the slope jump gives $T = [1 + m\alpha^2/(2\hbar^2 E)]^{-1} = E/(E + |E_b|)$ and $R = |E_b|/(E + |E_b|)$. Because only $\alpha^2$ enters, attractive wells and repulsive barriers of equal strength $|\alpha|$ transmit identically.

## Definition

For $V(x) = \lambda\delta(x)$ with strength $\lambda = \pm\alpha$ (unit $\mathrm{J\cdot m}$ or $\mathrm{eV\cdot nm}$, dimension $M L^3 T^{-2}$),
$$\psi(0^+) = \psi(0^-), \qquad \psi'(0^+) - \psi'(0^-) = \frac{2 m \lambda}{\hbar^2}\psi(0).$$
For $\lambda = -\alpha < 0$, the unique bound state has $\kappa = m\alpha/\hbar^2$ ($\mathrm{m^{-1}}$), $\psi(x) = \sqrt{\kappa}\,e^{-\kappa|x|}$ and $E_b = -m\alpha^2/(2\hbar^2)$. For $E > 0$ and either sign of $\lambda = \pm\alpha$:
$$T = \frac{E}{E + |E_b|}, \qquad R = \frac{|E_b|}{E + |E_b|}.$$

## Derivation

Integrate $-\frac{\hbar^2}{2m}\psi'' + \lambda\delta(x)\psi = E\psi$ from $-\epsilon$ to $+\epsilon$ and take $\epsilon \to 0^+$: since $\int_{-\epsilon}^\epsilon E\psi\,\mathrm{d}x \to 0$, we obtain $\psi'(0^+) - \psi'(0^-) = (2m\lambda/\hbar^2)\psi(0)$. For $\psi = A e^{-\kappa|x|}$ with $\lambda = -\alpha$, $-\kappa A - \kappa A = -(2m\alpha/\hbar^2)A \implies \kappa = m\alpha/\hbar^2$, $E_b = -\hbar^2\kappa^2/(2m) = -m\alpha^2/(2\hbar^2)$ and normalization $|A|^2/\kappa = 1$ gives $A = \sqrt{\kappa}$. For scattering ($e^{ikx} + re^{-ikx}$ left, $t e^{ikx}$ right), $1 + r = t$ and $ik(t - 1 + r) = (2m\lambda/\hbar^2)t$ solve to $t = [1 + i m\lambda/(\hbar^2 k)]^{-1}$, giving $T = |t|^2 = E/(E + |E_b|)$.

## Worked example

An attractive delta well has $|E_b| = 4.0\,\mathrm{eV}$ and $\kappa = 5.0\,\mathrm{nm^{-1}}$. Find bound-state $P(|x| \le 0.20\,\mathrm{nm})$ plus scattering $T$ and $R$ at $E = 12.0\,\mathrm{eV}$.

1. Bound interval ($\kappa a = 1.0$): $P(|x| \le 0.20\,\mathrm{nm}) = 2\kappa\int_0^a e^{-2\kappa x}\,\mathrm{d}x = 1 - e^{-2} \approx 0.8647$.
2. Scattering: $T = 12.0/(12.0 + 4.0) = 0.75$ and $R = 1 - T = 0.25$. Unit check: $\mathrm{eV}/\mathrm{eV}$ is dimensionless and $R + T = 1$.

## Limiting cases and validity

For $E \gg |E_b|$, $T \to 1$ and $R \to 0$; as $E \to 0^+$, $T \to 0$ and $R \to 1$ even for an attractive well. Taking a finite well of width $w \to 0$ and depth $V_0 \to \infty$ at fixed area $w V_0 = \alpha$ reproduces the delta well exactly whenever $k w \ll 1$.

### Common mistake

Students frequently impose continuous $\psi'(0)$ (forcing $\psi \equiv 0$) or assume an attractive delta well transmits $100\%$ for all $E > 0$. In quantum scattering, an attractive delta well reflects $R = |E_b|/(E + |E_b|)$ identically to a repulsive barrier of equal $|\alpha|$.

## Related concepts

This lesson builds on Finite square well and bound-state parity and Probability current and local conservation.
