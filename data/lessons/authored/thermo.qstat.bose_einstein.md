# Bose-Einstein statistics and chemical potential bounds

Unlike fermions, indistinguishable bosons prefer to crowd into the same quantum state. That statistical attraction shows up directly in the minus sign of the **Bose-Einstein distribution** $n_{\text{BE}}(\varepsilon) = [e^{\beta(\varepsilon - \mu)} - 1]^{-1}$. Keeping every orbital occupancy non-negative forces an ironclad upper bound on chemical potential: $\mu$ can never exceed the lowest single-particle energy $\varepsilon_0$. When a gas of conserved bosons cools until $\mu$ pins tightly against $\varepsilon_0$, excited states saturate and macroscopic condensation begins.

## Bose-Einstein occupation and chemical potential bound

For non-interacting bosons with ground-state energy $\varepsilon_0 = 0$ and fugacity $z = e^{\beta\mu}$, the mean occupation of orbital energy $\varepsilon \ge 0$ is
$$n_{\text{BE}}(\varepsilon) = \frac{1}{e^{\beta(\varepsilon - \mu)} - 1} = \frac{1}{z^{-1} e^{\beta\varepsilon} - 1}, \qquad \mu < 0 \iff 0 < z < 1.$$
For the ground state ($\varepsilon = 0$), $N_0 = \frac{z}{1 - z}$, which inverts cleanly to $z = \frac{N_0}{N_0 + 1}$ and $\mu = -k_B T \ln(1 + 1/N_0) \approx -k_B T / N_0$ when $N_0 \gg 1$.

## Low-energy enhancement and thermal phonon-like modes

When $\beta(\varepsilon - \mu) \ll 1$, expanding $e^x - 1 \approx x$ gives $n_{\text{BE}}(\varepsilon) \approx \frac{k_B T}{\varepsilon - \mu} \gg 1$. For non-conserved bosons such as photons or phonons, particle number adjusts freely to minimize Helmholtz free energy, fixing $\mu = 0$ identically and yielding the **Planck distribution** $n(\omega) = [e^{\hbar\omega/(k_B T)} - 1]^{-1}$.

## Quantum degeneracy threshold n lambda_T^3

Integrating $g(\varepsilon) n_{\text{BE}}(\varepsilon)$ over all excited states in 3D ($g_s = 1$) gives
$$n_{\text{exc}}\,\lambda_T^3 = g_{3/2}(z) = \sum_{k=1}^\infty \frac{z^k}{k^{3/2}}, \qquad g_{3/2}(1) = \zeta(3/2) \approx 2.612.$$
For $n\lambda_T^3 \ll 1$, $z \approx n\lambda_T^3 \ll 1$ and the gas is classical; once $n\lambda_T^3$ reaches 2.612, excited states saturate.

## Definition

**Bose-Einstein occupation** $n_{\text{BE}}(\varepsilon) \ge 0$, **fugacity** $z = e^{\beta\mu} \in (0, 1]$ and **phase-space density** $n\lambda_T^3$ are dimensionless; chemical potential $\mu \le \varepsilon_0$ has SI unit $\text{J}$.

## Derivation

In the grand canonical ensemble, the single-orbital sum $\Xi_s = \sum_{n=0}^\infty e^{-n\beta(\varepsilon_s - \mu)}$ converges if and only if $e^{-\beta(\varepsilon_s - \mu)} < 1$, which enforces $\mu < \varepsilon_s$ for every orbital, hence $\mu < \varepsilon_0$. Differentiating $\ln \Xi_s = -\ln[1 - e^{-\beta(\varepsilon_s - \mu)}]$ with respect to $\beta\mu$ yields $n_{\text{BE}}(\varepsilon_s) = [e^{\beta(\varepsilon_s - \mu)} - 1]^{-1}$. Replacing $\sum_{s \neq 0}$ by $\int_0^\infty g(\varepsilon) n_{\text{BE}}(\varepsilon)\,d\varepsilon$ with $g(\varepsilon) = \frac{V}{4\pi^2}(2m/\hbar^2)^{3/2}\varepsilon^{1/2}$ and substituting $x = \beta\varepsilon$ gives
$$n_{\text{exc}} = \frac{2}{\sqrt{\pi}\lambda_T^3}\int_0^\infty \frac{x^{1/2}\,dx}{z^{-1}e^x - 1} = \frac{1}{\lambda_T^3}g_{3/2}(z).$$

## Worked example

First, a bosonic mode with $\mu = 0$ (phonon or photon) has $\beta \varepsilon = \ln 3$. Find its mean occupation $n_{\text{BE}}$. Second, if a Bose gas has ground-state occupancy $N_0 = 999$, find its fugacity $z$ and the ratio $-\mu / (k_B T)$.

For the $\mu = 0$ mode:
$$n_{\text{BE}} = \frac{1}{e^{\ln 3} - 1} = \frac{1}{3 - 1} = 0.50.$$
For the ground state with $N_0 = 999$:
$$z = \frac{N_0}{N_0 + 1} = \frac{999}{1000} = 0.999, \qquad -\frac{\mu}{k_B T} = -\ln(0.999) \approx 0.00100.$$
Dimensional check: $n_{\text{BE}}$, $z$ and $-\mu/(k_B T)$ are dimensionless and $\mu < 0$ respects the bosonic bound.

## Limiting cases and validity

As $z \to 0$ ($T \to \infty$ or $n \to 0$), $g_{3/2}(z) \approx z$, recovering $z = n\lambda_T^3$ and the classical ideal gas. As $z \to 1^-$ in 3D, $g_{3/2}(z)$ stays finite at 2.612, whereas in 1D and 2D the integral diverges as $z \to 1^-$, so an ideal uniform Bose gas exhibits no finite-temperature BEC in 1D or 2D.

### Common mistake

Setting $\mu = 0$ for *conserved* massive bosons (like rubidium or helium-4 atoms) at all temperatures confuses them with photons. Massive bosons have $\mu < 0$ above $T_c$ and approach $\mu \to 0^-$ only at and below $T_c$.

## Related concepts

This lesson builds on Indistinguishable bosons and fermions in grand canonical ensembles. It leads directly to Bose-Einstein condensation and Photon gas and Planck blackbody radiation.
