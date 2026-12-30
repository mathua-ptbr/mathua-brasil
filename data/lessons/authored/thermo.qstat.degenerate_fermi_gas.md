# Degenerate Fermi gas and Sommerfeld expansion

Because Pauli exclusion fills every state up to $\varepsilon_F$, a 3D Fermi gas at $T = 0$ retains enormous kinetic energy and exerts a huge outward **degeneracy pressure** even with zero thermal motion — holding up white dwarf stars against gravity and contributing to the stiffness of metals. At low positive temperature $T \ll T_F$, only the tiny fraction $\sim T/T_F$ of electrons near the Fermi surface can absorb heat, explaining why metals have a linear electronic heat capacity $C_V \propto T$ roughly a hundred times smaller than classical equipartition predicts.

## Ground-state mean energy and degeneracy pressure

Integrating $\varepsilon g(\varepsilon)$ from 0 to $\varepsilon_F$ for 3D non-relativistic fermions ($g(\varepsilon) \propto \varepsilon^{1/2}$) yields the $T = 0$ internal energy and degeneracy pressure ($P = \frac{2}{3}U/V$):
$$U_0 = \frac{3}{5} N \varepsilon_F, \qquad P_0 = \frac{2}{3}\frac{U_0}{V} = \frac{2}{5} n \varepsilon_F \propto \frac{n^{5/3}}{m}.$$

## Fermi gas bulk modulus and compressibility

Since $P_0 \propto V^{-5/3}$, differentiating gives the zero-temperature **bulk modulus**:
$$B_0 = -V\left(\frac{\partial P_0}{\partial V}\right)_N = \frac{5}{3} P_0 = \frac{2}{3} n \varepsilon_F.$$
For ultra-relativistic fermions ($\varepsilon = pc$), $U_0 = \frac{3}{4}N\varepsilon_F$ and $P_0 = \frac{1}{3}U_0/V = \frac{1}{4}n\varepsilon_F \propto n^{4/3}$, a softer equation of state that produces the Chandrasekhar mass limit.

## Sommerfeld low-temperature electronic heat capacity

Expanding Fermi integrals in powers of $T/T_F \ll 1$ (the **Sommerfeld expansion**) gives the leading thermal corrections to $\mu(T)$, $U(T)$ and $C_V(T)$:
$$\mu(T) \approx \varepsilon_F\left[1 - \frac{\pi^2}{12}\left(\frac{T}{T_F}\right)^2\right], \qquad C_V \approx \frac{\pi^2}{2} N k_B \frac{T}{T_F} = \frac{\pi^2}{3} g(\varepsilon_F) k_B^2 T.$$

## Definition

**Ground-state energy** $U_0$ ($\text{J}$), **degeneracy pressure** $P_0$ ($\text{Pa}$), **bulk modulus** $B_0$ ($\text{Pa}$) and **electronic heat capacity** $C_V = \gamma_{\text{el}} T$ ($\text{J/K}$, Sommerfeld coefficient $\gamma_{\text{el}}$ in $\text{J/K}^2$) describe a 3D ideal spin-$1/2$ Fermi gas for $T \ll T_F = \varepsilon_F/k_B$.

## Derivation

Write $g(\varepsilon) = \frac{3N}{2\varepsilon_F^{3/2}}\varepsilon^{1/2}$ (normalized so $\int_0^{\varepsilon_F} g(\varepsilon)\,d\varepsilon = N$). At $T = 0$,
$$U_0 = \int_0^{\varepsilon_F} \varepsilon g(\varepsilon)\,d\varepsilon = \frac{3N}{2\varepsilon_F^{3/2}}\int_0^{\varepsilon_F} \varepsilon^{3/2}\,d\varepsilon = \frac{3N}{2\varepsilon_F^{3/2}}\cdot\frac{2}{5}\varepsilon_F^{5/2} = \frac{3}{5}N\varepsilon_F.$$
Because $\varepsilon_F \propto V^{-2/3}$, $P_0 = -(\partial U_0/\partial V)_N = \frac{2}{3}(U_0/V) = \frac{2}{5}n\varepsilon_F$. At small $T > 0$, the Sommerfeld identity $\int_0^\infty H(\varepsilon) f(\varepsilon)\,d\varepsilon \approx \int_0^\mu H(\varepsilon)\,d\varepsilon + \frac{\pi^2}{6}(k_B T)^2 H'(\mu)$ applied to $N$ and $U$ yields $U(T) - U_0 \approx \frac{\pi^2}{4} N k_B T^2 / T_F$, whose derivative is $C_V = \frac{\pi^2}{2} N k_B (T/T_F)$.

## Worked example

A degenerate metal has electron density $n = 5.0 \times 10^{28}\text{ m}^{-3}$ and Fermi energy $\varepsilon_F = 5.0\text{ eV} = 8.0 \times 10^{-19}\text{ J}$ ($T_F = 5.8 \times 10^4\text{ K}$). Compute its zero-temperature degeneracy pressure $P_0$ and bulk modulus $B_0$, plus the ratio $C_V / (\frac{3}{2}Nk_B)$ at $T = 290\text{ K}$ ($T/T_F = 0.0050$).

Evaluate $P_0$ and $B_0$:
$$P_0 = \frac{2}{5} n \varepsilon_F = 0.40 \times (5.0 \times 10^{28}\text{ m}^{-3})(8.0 \times 10^{-19}\text{ J}) = 1.60 \times 10^{10}\text{ Pa} = 16.0\text{ GPa},$$
$$B_0 = \frac{5}{3} P_0 = 26.7\text{ GPa}.$$
The ratio of electronic heat capacity to the classical value $\frac{3}{2}Nk_B$ is
$$\frac{C_V}{\frac{3}{2}Nk_B} = \frac{\pi^2}{3}\frac{T}{T_F} \approx 3.290 \times 0.0050 = 0.0164\text{ (1.64\%)}.$$
Dimensional check: $\text{m}^{-3}\cdot\text{J} = \text{Pa}$.

## Limiting cases and validity

As $T \to 0$, $C_V = \gamma_{\text{el}} T \to 0$ linearly, satisfying the third law while $P_0$ stays large and finite. As $T \gg T_F$, the Sommerfeld series diverges and the gas crosses over smoothly to classical $P = n k_B T$ and $C_V = \frac{3}{2}Nk_B$. In real metals, Coulomb interactions renormalize electron mass to effective mass $m^*$, preserving the linear $C_V \propto T$ law (Landau Fermi-liquid theory).

### Common mistake

Using the classical formula $U = \frac{3}{2}N k_B T$ for conduction electrons in a metal at $300\text{ K}$ predicts an electronic specific heat nearly 100 times larger than measured experimentally. Pauli blocking suppresses $C_V$ by $O(T/T_F)$.

## Related concepts

This lesson builds on Fermi-Dirac statistics and Fermi energy.
