# Fermi-Dirac statistics and Fermi energy

Even at absolute zero, conduction electrons in a metal or neutrons in a neutron star cannot all collapse into the lowest kinetic state: the Pauli exclusion principle forces them to stack up one per spin orbital until they fill a dense momentum sphere up to a huge cutoff — the **Fermi energy** $\varepsilon_F$. Because typical metallic Fermi temperatures exceed $10^4\text{ K}$, room-temperature electrons form a deeply degenerate quantum fluid whose thermal activity is confined to a thin shell of width $\sim k_B T$ around $\varepsilon_F$.

## Fermi-Dirac occupation probability around mu

The probability that a single-particle orbital of energy $\varepsilon$ is occupied at temperature $T$ and chemical potential $\mu$ is
$$f(\varepsilon) = \frac{1}{e^{(\varepsilon - \mu)/(k_B T)} + 1}.$$
At $\varepsilon = \mu$, $f(\mu) = 1/2$ for every $T > 0$. As $T \to 0$, $f(\varepsilon)$ sharpens into a step function: 1 for $\varepsilon < \varepsilon_F$ and 0 for $\varepsilon > \varepsilon_F$, where $\varepsilon_F = \mu(0)$.

## Zero-temperature Fermi wavevector and Fermi energy

Filling all spin-$1/2$ ($g_s = 2$) orbitals inside the Fermi sphere of radius $k_F$ up to particle density $n = N/V$ gives
$$k_F = (3\pi^2 n)^{1/3}, \qquad \varepsilon_F = \frac{\hbar^2 k_F^2}{2m} = \frac{\hbar^2}{2m}(3\pi^2 n)^{2/3}.$$
Doubling the electron density raises $\varepsilon_F$ by $2^{2/3} \approx 1.587$; heavier fermions have smaller $\varepsilon_F$ at fixed $n$.

## Fermi temperature and particle-hole symmetry

The **Fermi temperature** $T_F = \varepsilon_F / k_B$ sets the crossover between quantum degeneracy ($T \ll T_F$) and classical behavior ($T \gg T_F$). Furthermore, the Fermi-Dirac function obeys exact **particle-hole symmetry** around $\mu$:
$$f(\mu + \Delta) + f(\mu - \Delta) = 1,$$
so the probability of an empty hole $\Delta$ below $\mu$ equals the probability of an excited electron $\Delta$ above $\mu$.

## Definition

**Fermi energy** $\varepsilon_F = \mu(T = 0)$ has SI unit $\text{J}$ (commonly expressed in $\text{eV}$), **Fermi wavevector** $k_F$ has unit $\text{m}^{-1}$, **Fermi temperature** $T_F = \varepsilon_F / k_B$ has unit $\text{K}$ and occupation $f(\varepsilon) \in [0, 1]$ is dimensionless.

## Derivation

At $T = 0$, every spin-$1/2$ orbital ($g_s = 2$) with $|\mathbf{k}| \le k_F$ is occupied ($f = 1$) and all others are empty ($f = 0$). Using the 3D momentum-space state count $N(k_F) = g_s \frac{V k_F^3}{6\pi^2}$ with $g_s = 2$ gives
$$N = \frac{V k_F^3}{3\pi^2} \implies k_F = (3\pi^2 n)^{1/3}.$$
Substituting $k_F$ into $\varepsilon_F = \hbar^2 k_F^2/(2m)$ yields $\varepsilon_F = \frac{\hbar^2}{2m}(3\pi^2 n)^{2/3}$. For particle-hole symmetry,
$$f(\mu + \Delta) + f(\mu - \Delta) = \frac{1}{e^{\beta\Delta} + 1} + \frac{1}{e^{-\beta\Delta} + 1} = \frac{1}{e^{\beta\Delta} + 1} + \frac{e^{\beta\Delta}}{1 + e^{\beta\Delta}} = 1.$$

## Worked example

An electron gas has chemical potential $\mu = 5.00\text{ eV}$ at temperature $T$ where $k_B T = 0.025\text{ eV}$. Find $f(\varepsilon)$ at $\varepsilon = 5.00\text{ eV} + (0.025\text{ eV})\ln 9$, and find the Fermi energy if density $n$ increases by a factor of 8 from an initial $\varepsilon_{F,1} = 3.0\text{ eV}$.

At $\varepsilon - \mu = k_B T \ln 9$, $e^{\beta(\varepsilon - \mu)} = 9$, so
$$f(\varepsilon) = \frac{1}{9 + 1} = 0.10, \qquad f(\mu - \Delta) = 1 - 0.10 = 0.90.$$
Since $\varepsilon_F \propto n^{2/3}$, increasing density by a factor of 8 gives
$$\varepsilon_{F,2} = \varepsilon_{F,1} \cdot 8^{2/3} = 3.0\text{ eV} \times 4 = 12.0\text{ eV}.$$
Dimensional check: $n_2/n_1$ and $f(\varepsilon)$ are dimensionless, preserving $\text{eV}$.

## Limiting cases and validity

For $T \ll T_F$, $\mu(T) \approx \varepsilon_F[1 - \frac{\pi^2}{12}(T/T_F)^2]$ stays nearly pinned at $\varepsilon_F$. For $T \gg T_F$, $\mu(T)$ turns strongly negative and $f(\varepsilon) \to e^{-\beta(\varepsilon - \mu)}$ recovers the classical Maxwell-Boltzmann gas. For ultra-relativistic electrons in massive white dwarfs ($\varepsilon = \hbar c k$), $\varepsilon_F = \hbar c (3\pi^2 n)^{1/3} \propto n^{1/3}$ instead of $n^{2/3}$.

### Common mistake

Equating the *chemical potential* $\mu(T)$ with the *Fermi energy* $\varepsilon_F$ at high temperatures ($T \gtrsim T_F$) is wrong: $\varepsilon_F$ is a fixed density-dependent constant defined at $T = 0$, whereas $\mu(T)$ decreases with temperature and becomes negative in the classical limit.

## Related concepts

This lesson builds on Indistinguishable bosons and fermions in grand canonical ensembles. It leads directly to Degenerate Fermi gas and Sommerfeld expansion.
