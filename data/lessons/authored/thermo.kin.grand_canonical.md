# Grand canonical ensemble and grand potential

When a system exchanges both heat *and* particles with a large reservoir at temperature $T$ and chemical potential $\mu$ — such as gas molecules adsorbing on a catalyst surface or electrons occupying orbitals in a metal — particle number $N$ fluctuates alongside energy $E$. The **grand canonical ensemble** replaces fixed $N$ with fixed $\mu$, removing the difficult global constraint $\sum n_k = N$ and enabling exact solutions for quantum Fermi and Bose gases.

## Gibbs factor and grand partition function Xi

Each microstate with particle count $N$ and energy $E_i$ carries the **Gibbs factor** $e^{-\beta(E_i - \mu N)} = z^N e^{-\beta E_i}$, where $z = e^{\beta\mu}$ is the dimensionless **fugacity**. Summing over all $N$ and all $N$-particle microstates defines the **grand partition function**:
$$\Xi(T, V, \mu) = \sum_{N=0}^\infty \sum_i e^{-\beta(E_i - \mu N)} = \sum_{N=0}^\infty z^N Z_N(T, V).$$

## Grand potential Omega_G and mean particle number

The **grand potential** (Landau potential) is $\Omega_G = -k_B T \ln \Xi = F - \mu\langle N \rangle = -PV$, with differential $d\Omega_G = -S\,dT - P\,dV - \langle N \rangle\,d\mu$. Hence
$$\langle N \rangle = -\left(\frac{\partial \Omega_G}{\partial \mu}\right)_{T,V} = k_B T\left(\frac{\partial \ln \Xi}{\partial \mu}\right)_{T,V} = z\left(\frac{\partial \ln \Xi}{\partial z}\right)_{T,V}.$$
For a single adsorption site holding 0 or 1 molecule of energy $\varepsilon$, $\Xi_1 = 1 + e^{-\beta(\varepsilon - \mu)}$ gives the **Langmuir isotherm** $\langle n \rangle = [e^{\beta(\varepsilon - \mu)} + 1]^{-1}$.

## Particle number fluctuations and isothermal compressibility

Differentiating $\langle N \rangle$ once more with respect to $\mu$ yields the particle number variance:
$$\sigma_N^2 = \langle N^2 \rangle - \langle N \rangle^2 = k_B T\left(\frac{\partial \langle N \rangle}{\partial \mu}\right)_{T,V} = \frac{\langle N \rangle^2}{V} k_B T \kappa_T.$$
For a classical ideal gas ($\kappa_T = 1/P$ and $P = \langle N \rangle k_B T/V$), $\sigma_N^2 = \langle N \rangle$ (Poisson fluctuations, $\sigma_N/\langle N \rangle = 1/\sqrt{\langle N \rangle}$).

## Definition

**Grand partition function** $\Xi$ and **fugacity** $z = e^{\beta\mu}$ are dimensionless; **grand potential** $\Omega_G = -k_B T \ln \Xi = -PV$ has SI unit $\text{J}$; chemical potential $\mu$ has unit $\text{J}$ per particle.

## Derivation

Couple system $S$ to a huge reservoir $R$ fixing $E_{\text{tot}} = E_S + E_R$ and $N_{\text{tot}} = N_S + N_R$. Expanding reservoir entropy $S_R(E_{\text{tot}} - E_i, N_{\text{tot}} - N) \approx S_R(E_{\text{tot}}, N_{\text{tot}}) - \frac{E_i}{T} + \frac{\mu N}{T}$ yields $P_{N,i} \propto \exp[-\beta(E_i - \mu N)]$, normalized by $\Xi$. Differentiating $\ln \Xi$ with respect to $\beta\mu$ gives
$$\frac{\partial \ln \Xi}{\partial (\beta\mu)} = \frac{1}{\Xi}\sum_{N,i} N e^{-\beta(E_i - \mu N)} = \langle N \rangle,$$
and a second derivative gives $\langle N^2 \rangle - \langle N \rangle^2 = k_B T (\partial \langle N \rangle/\partial \mu)_{T,V}$. By extensivity $G = \mu N$, so $\Omega_G = U - TS - \mu N = G - PV - \mu N = -PV$.

## Worked example

A single binding site on a protein can hold 0 oxygen molecules ($E = 0$) or 1 oxygen molecule ($E = \varepsilon$). If $\beta(\varepsilon - \mu) = -\ln 4$, compute $\Xi_1$, the mean site occupancy $\langle n \rangle$ and the variance $\sigma_n^2$.

Here $e^{-\beta(\varepsilon - \mu)} = e^{\ln 4} = 4$, so
$$\Xi_1 = 1 + 4 = 5, \qquad \langle n \rangle = \frac{4}{1 + 4} = 0.80.$$
Since $n \in \{0, 1\}$, $n^2 = n$, so $\langle n^2 \rangle = 0.80$ and
$$\sigma_n^2 = \langle n^2 \rangle - \langle n \rangle^2 = 0.80 - 0.64 = 0.16.$$
Dimensional check: $\Xi_1$, $\langle n \rangle$ and $\sigma_n^2$ are dimensionless and $\sigma_n^2 = \langle n \rangle(1 - \langle n \rangle) = 0.80 \times 0.20 = 0.16$ verifies Bernoulli variance.

## Limiting cases and validity

When $\mu \to -\infty$ ($z \to 0$), sites empty out ($\langle n \rangle \approx e^{-\beta(\varepsilon - \mu)} \ll 1$, dilute classical limit). Near a liquid-vapor critical point, $\kappa_T \to \infty$ drives macroscopic density fluctuations ($\sigma_N^2 \gg \langle N \rangle$), producing critical opalescence. For homogeneous systems far from critical points, $\sigma_N/\langle N \rangle \sim N^{-1/2} \to 0$, ensuring equivalence with the canonical ensemble.

### Common mistake

Dropping the minus sign inside the Gibbs exponent $e^{-\beta(E - \mu N)}$ (writing $e^{-\beta(E + \mu N)}$) predicts that raising chemical potential *decreases* particle number. Higher $\mu$ must make larger $N$ more probable, requiring $+\beta\mu N$.

## Related concepts

This lesson builds on Canonical partition function and free energy and Chemical potential and diffusive equilibrium. It prepares directly for Indistinguishable bosons and fermions in grand canonical ensembles.
