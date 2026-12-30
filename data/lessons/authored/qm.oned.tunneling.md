# Potential barriers and quantum tunneling

When a classically forbidden potential barrier of height $V_0 > E$ has finite width $a$, the evanescent wavefunction does not decay completely to zero before reaching the far boundary. Emerging into the lower potential region $x > a$, the surviving amplitude resumes oscillating as a transmitted traveling wave. Quantum tunneling drives radioactive alpha decay, solar nuclear fusion, scanning tunneling microscopy (STM) and solid-state tunnel diodes.

## Exact rectangular barrier transmission ($E < V_0$)

For barrier height $V_0$, width $a$ and $0 < E < V_0$ with $\kappa = \sqrt{2m(V_0 - E)}/\hbar$, matching $\psi$ and $\psi'$ at $x = 0$ and $x = a$ gives $T = [1 + \frac{V_0^2}{4 E(V_0 - E)}\sinh^2(\kappa a)]^{-1}$. Rapid growth of $\sinh(\kappa a)$ makes tunneling exquisitely sensitive to barrier width and particle mass.

## Thick-barrier exponential tunneling approximation

When $\kappa a \gg 1$, $\sinh(\kappa a) \approx \frac{1}{2}e^{\kappa a}$ yields $T \approx \frac{16 E(V_0 - E)}{V_0^2}e^{-2\kappa a}$. Changing an STM gap by just $0.1\,\mathrm{nm}$ changes tunneling current by roughly an order of magnitude.

## Above-barrier transmission resonances ($E > V_0$)

For $E > V_0$ with interior wavenumber $k_2 = \sqrt{2m(E - V_0)}/\hbar$, $T = [1 + \frac{V_0^2}{4 E(E - V_0)}\sin^2(k_2 a)]^{-1}$. Whenever $k_2 a = n\pi$ ($n \in \mathbb{Z}^+$), front and back reflections cancel destructively to give $T = 1$ (Ramsauer-Townsend resonance).

## Definition

For $V(x) = V_0 > 0$ on $[0, a]$ ($a > 0$, unit $\mathrm{m}$) and 0 elsewhere, with $\kappa = \sqrt{2m(V_0 - E)}/\hbar$ ($E < V_0$) and $k_2 = \sqrt{2m(E - V_0)}/\hbar$ ($E > V_0$) in $\mathrm{m^{-1}}$, the dimensionless transmission probability $T \in (0, 1]$ is
$$T = \left[1 + \frac{V_0^2}{4 E(V_0 - E)}\sinh^2(\kappa a)\right]^{-1} \quad (E < V_0),$$
$$T = \left[1 + \frac{V_0^2}{4 E(E - V_0)}\sin^2(k_2 a)\right]^{-1} \quad (E > V_0),$$
with $R = 1 - T$ and thick-barrier limit $T \approx [16 E(V_0 - E)/V_0^2]e^{-2\kappa a}$.

## Derivation

For $E < V_0$, write $\psi = e^{ikx} + r e^{-ikx}$ ($x < 0$), $C e^{\kappa x} + D e^{-\kappa x}$ ($0 \le x \le a$) and $t e^{ikx}$ ($x > a$). Matching $\psi$ and $\psi'$ at $x = 0$ and $x = a$ eliminates $r, C, D$ to yield
$$\frac{1}{t} = e^{ika}\left[\cosh(\kappa a) + \frac{i(\kappa^2 - k^2)}{2 k\kappa}\sinh(\kappa a)\right].$$
Taking $|1/t|^2$ with $\cosh^2 = 1 + \sinh^2$ and $1 + (\kappa^2 - k^2)^2/(4k^2\kappa^2) = (\kappa^2 + k^2)^2/(4k^2\kappa^2) = V_0^2/[4E(V_0 - E)]$ yields $T = |t|^2 = [1 + \frac{V_0^2}{4E(V_0 - E)}\sinh^2(\kappa a)]^{-1}$. Substituting $\kappa \to i k_2$ gives the $E > V_0$ formula.

## Worked example

A particle ($E = 2.0\,\mathrm{eV}$) encounters a barrier ($V_0 = 6.0\,\mathrm{eV}$) with dimensionless opacity $\kappa a = 2.0$ ($\sinh 2.0 \approx 3.627$). Compute exact $T$ and thick-barrier $T_{\text{approx}}$.

1. Prefactor: $V_0^2/[4E(V_0 - E)] = 36/[4(2)(4)] = 1.125$ (dimensionless).
2. Exact: $T = [1 + 1.125(3.6269)^2]^{-1} = 1/15.798 \approx 0.0633$.
3. Thick-barrier: $T_{\text{approx}} = (32/9)e^{-4.0} \approx (3.556)(0.01832) \approx 0.0651$.

## Limiting cases and validity

As $a \to 0$ or $V_0 \to 0$, $T \to 1$. At exact threshold $E \to V_0$, $\sinh(\kappa a)/\kappa \to a$ yields finite $T(V_0) = [1 + m V_0 a^2/(2\hbar^2)]^{-1}$. In the classical limit $\hbar \to 0$, $\kappa \to \infty$ drives $T \to 0$ for all $E < V_0$. Smooth barriers generalize $2\kappa a$ to the WKB integral $2\int \kappa(x)\,\mathrm{d}x$.

### Common mistake

Students often drop the factor of 2 in the exponent and write $T \propto e^{-\kappa a}$. Because wavefunction amplitude decays as $e^{-\kappa a}$, probability flux proportional to $|\psi|^2$ decays as $e^{-2\kappa a}$.

## Related concepts

This lesson builds on Step potentials, reflection and transmission. It leads directly to One-dimensional scattering and transfer matrices, Double-well tunneling and level splitting and WKB semiclassical approximation and quantization.
