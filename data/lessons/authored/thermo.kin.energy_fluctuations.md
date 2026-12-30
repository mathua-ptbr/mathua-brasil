# Energy fluctuations and heat capacity in canonical ensembles

In the canonical ensemble, energy is not fixed: random heat exchanges with the reservoir cause a system's instantaneous energy $E$ to fluctuate continuously around its mean $\langle E \rangle = U$. A remarkable theorem links the size of those microscopic fluctuations directly to a macroscopic response function — heat capacity $C_V$. For macroscopic bodies, relative fluctuations shrink as $1/\sqrt{N} \sim 10^{-12}$, proving why the canonical and microcanonical ensembles give identical thermodynamics.

## Energy variance and heat capacity relation

Taking the second derivative of $\ln Z$ with respect to $\beta = 1/(k_B T)$ yields the exact variance of energy:
$$\sigma_E^2 = \langle E^2 \rangle - \langle E \rangle^2 = \left(\frac{\partial^2 \ln Z}{\partial \beta^2}\right)_V = -\left(\frac{\partial U}{\partial \beta}\right)_V = k_B T^2 C_V.$$
Because variance is strictly non-negative, this identity proves microscopically that $C_V \ge 0$ for every canonical system.

## Relative energy fluctuation scaling 1/sqrt(N)

Because both $U \propto N$ and $C_V \propto N$ are extensive, the root-mean-square energy fluctuation scales as $\sigma_E \propto \sqrt{N}$, so the **relative fluctuation** vanishes as $N \to \infty$:
$$\frac{\sigma_E}{U} = \frac{\sqrt{k_B T^2 C_V}}{U} \propto \frac{1}{\sqrt{N}}.$$
For a monatomic ideal gas ($U = \frac{3}{2}Nk_B T$, $C_V = \frac{3}{2}Nk_B$), $\sigma_E / U = \sqrt{2/(3N)}$.

## Discrete two-level energy variance and susceptibility

For a two-level system ($E \in \{0, \Delta\}$) with probabilities $P_0$ and $P_1 = 1 - P_0$, Bernoulli variance gives $\sigma_E^2 = \Delta^2 P_0 P_1$. Dividing by $k_B T^2$ yields the **Schottky heat capacity**:
$$C_V = k_B (\beta \Delta)^2 \frac{e^{\beta \Delta}}{(e^{\beta \Delta} + 1)^2},$$
which peaks near $k_B T \approx 0.42\Delta$ and vanishes at both $T \to 0$ and $T \to \infty$.

## Definition

**Energy variance** $\sigma_E^2 = \langle (E - U)^2 \rangle$ has SI unit $\text{J}^2$, **standard deviation** $\sigma_E$ has unit $\text{J}$, **constant-volume heat capacity** $C_V = (\partial U/\partial T)_V$ has unit $\text{J/K}$ and **relative fluctuation** $\sigma_E / U$ is dimensionless.

## Derivation

Start from $U = -\partial(\ln Z)/\partial\beta = \frac{1}{Z}\sum_i E_i e^{-\beta E_i}$ and differentiate once more with respect to $\beta$:
$$-\frac{\partial U}{\partial \beta} = \frac{1}{Z}\sum_i E_i^2 e^{-\beta E_i} - \left(\frac{1}{Z}\sum_i E_i e^{-\beta E_i}\right)^2 = \langle E^2 \rangle - \langle E \rangle^2 = \sigma_E^2.$$
Using the chain rule $\frac{\partial}{\partial \beta} = \frac{dT}{d\beta}\frac{\partial}{\partial T} = -k_B T^2 \frac{\partial}{\partial T}$ converts $-\partial U/\partial\beta$ into $k_B T^2 (\partial U/\partial T)_V = k_B T^2 C_V$, proving $\sigma_E^2 = k_B T^2 C_V$.

## Worked example

Consider a tiny cluster of $N = 600$ monatomic ideal-gas atoms ($C_V = \frac{3}{2}Nk_B$, $U = \frac{3}{2}Nk_B T$) in thermal contact with a bath at $T = 300\text{ K}$. Find the relative energy fluctuation $\sigma_E / U$ and the ratio $\sigma_E / (k_B T)$.

Substitute $C_V = \frac{3}{2}Nk_B = 900\,k_B$ and $U = 900\,k_B T$:
$$\frac{\sigma_E}{k_B T} = \sqrt{\frac{C_V}{k_B}} = \sqrt{900} = 30.0,$$
$$\frac{\sigma_E}{U} = \sqrt{\frac{2}{3N}} = \sqrt{\frac{2}{1800}} = \sqrt{\frac{1}{900}} = \frac{1}{30} \approx 0.0333\text{ (3.33\%)}.$$
Dimensional check: $\sqrt{k_B T^2 (k_B)} / (k_B T) = 1$, dimensionless. For $N = 6 \times 10^{23}$ atoms, this drops to $1.05 \times 10^{-12}$.

## Limiting cases and validity

As $N \to \infty$ (thermodynamic limit), $\sigma_E/U \to 0$ except right at a second-order critical point where $C_V$ diverges faster than $N$. As $T \to 0$, $C_V \to 0$ by the third law so $\sigma_E \to 0$ faster than $T$. In the canonical ensemble $C_V$ can never be negative, unlike isolated self-gravitating microcanonical clusters.

### Common mistake

Computing $\sigma_E = k_B T^2 C_V$ without taking the square root confuses energy *variance* ($\text{J}^2$) with energy *standard deviation* ($\text{J}$). Always check dimensions: $k_B T^2 C_V$ has units $(\text{J/K})\cdot\text{K}^2\cdot(\text{J/K}) = \text{J}^2$.

## Related concepts

This lesson builds on Canonical partition function and free energy and Variance.
