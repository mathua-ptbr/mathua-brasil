# Canonical ensemble and Boltzmann weights

Most physical systems are not isolated at fixed energy; they exchange heat freely with a large reservoir held at fixed temperature $T$. In this **canonical ensemble**, the probability of finding the small system in any microstate $i$ of energy $E_i$ drops exponentially with energy via the **Boltzmann factor** $e^{-E_i / (k_B T)}$. That single exponential weight governs atomic spectroscopy, paramagnetism, chemical activation rates and every finite-temperature statistical model.

## Boltzmann factor and relative state probabilities

For a system in thermal equilibrium with a reservoir at temperature $T$ ($\beta = 1/(k_B T)$), the probability of microstate $i$ with energy $E_i$ is
$$P_i = \frac{e^{-\beta E_i}}{Z}, \qquad Z = \sum_j e^{-\beta E_j}, \qquad \frac{P_2}{P_1} = \exp\!\left(-\frac{E_2 - E_1}{k_B T}\right).$$

## Two-level system thermal populations and Schottky energy

Consider a two-state system with energies 0 and $\Delta > 0$. Its partition function is $Z = 1 + e^{-\beta \Delta}$, giving excited probability and mean energy
$$P_{\text{exc}} = \frac{e^{-\beta \Delta}}{1 + e^{-\beta \Delta}} = \frac{1}{e^{\beta \Delta} + 1}, \qquad \langle E \rangle = \frac{\Delta}{e^{\beta \Delta} + 1}.$$
For symmetric levels $-\varepsilon$ and $+\varepsilon$ (a spin-$1/2$ dipole in a magnetic field), $\langle E \rangle = -\varepsilon \tanh(\beta \varepsilon)$.

## Degenerate energy level occupation ratios

When energy level $E_i$ comprises $g_i$ distinct microstates of identical energy, summing equal Boltzmann weights gives the level population ratio
$$\frac{P(E_2)}{P(E_1)} = \frac{g_2}{g_1}\exp\!\left(-\frac{E_2 - E_1}{k_B T}\right).$$
If $g_2 > g_1$ and $k_B T$ is large enough that $g_2 e^{-\beta \Delta E} > g_1$, the higher energy *level* can hold more total population than the ground level even though each individual excited microstate remains less probable.

## Definition

The **canonical ensemble** fixes $(T, V, N)$ with inverse temperature $\beta = 1/(k_B T)$ (SI unit $\text{J}^{-1}$). The **Boltzmann factor** $e^{-\beta E_i}$, **degeneracy** $g_i$ and **probability** $P_i$ are dimensionless, with $\sum_i P_i = 1$. In atomic physics, $k_B \approx 8.617 \times 10^{-5}\text{ eV/K}$ allows energies in $\text{eV}$.

## Derivation

Place a small system $S$ in thermal contact with a huge reservoir $R$ so that $E_{\text{tot}} = E_S + E_R$ is fixed. By the microcanonical postulate, the probability $P_i$ of $S$ occupying a single microstate of energy $E_i$ is proportional to the reservoir's remaining multiplicity $\Omega_R(E_{\text{tot}} - E_i) = \exp[S_R(E_{\text{tot}} - E_i)/k_B]$. Since $E_i \ll E_{\text{tot}}$, Taylor-expand $S_R$ to first order:
$$S_R(E_{\text{tot}} - E_i) \approx S_R(E_{\text{tot}}) - \left(\frac{\partial S_R}{\partial E_R}\right)_{V,N} E_i = S_R(E_{\text{tot}}) - \frac{E_i}{T}.$$
Exponentiating yields $P_i \propto \Omega_R(E_{\text{tot}}) e^{-E_i/(k_B T)}$. Normalizing $\sum_i P_i = 1$ gives $P_i = e^{-\beta E_i}/Z$.

## Worked example

An atom has a non-degenerate ground state ($g_1 = 1$, $E_1 = 0$) and a triply degenerate excited state ($g_2 = 3$, $E_2 = \Delta$). At temperature $T$ where $\beta \Delta = \ln 6$, find the population ratio $P(E_2)/P(E_1)$ and the excited-level probability $P(E_2)$.

Evaluate $e^{-\beta \Delta} = e^{-\ln 6} = 1/6$. Including degeneracies:
$$\frac{P(E_2)}{P(E_1)} = \frac{g_2}{g_1}e^{-\beta \Delta} = \frac{3}{1}\cdot\frac{1}{6} = \frac{1}{2} = 0.50.$$
The partition function is $Z = 1 + 3(1/6) = 3/2 = 1.50$, so
$$P(E_2) = \frac{3(1/6)}{1.50} = \frac{0.50}{1.50} = \frac{1}{3} \approx 0.333.$$
Dimensional check: $\beta \Delta$ is dimensionless, and $P(E_1) + P(E_2) = 2/3 + 1/3 = 1$.

## Limiting cases and validity

As $T \to 0$ ($\beta \to \infty$), $e^{-\beta \Delta} \to 0$ and the system freezes into its ground state ($P_1 \to 1$, $\langle E \rangle \to 0$). As $T \to \infty$ ($\beta \to 0$), all Boltzmann factors approach 1 and every microstate becomes equally likely ($P_{\text{exc}} \to g_2/(g_1 + g_2)$). The derivation assumes the bath is far larger than the system ($E_i \ll E_{\text{tot}}$) and interactions across the boundary are weak.

### Common mistake

Forgetting to multiply by level degeneracy $g_i$ when comparing *energy levels* (such as hydrogen $n = 2$ with $g_2 = 8$ versus $n = 1$ with $g_1 = 2$) undercounts the excited level population by $g_2/g_1$. Always check whether a problem specifies a single microstate or a degenerate energy level.

## Related concepts

This lesson builds on Microcanonical ensemble and phase-space volume and Helmholtz free energy and constant-T equilibrium. It prepares directly for Canonical partition function and free energy and Ising model and mean-field phase transitions.
