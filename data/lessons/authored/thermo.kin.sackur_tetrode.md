# Classical ideal gas partition function and Gibbs paradox

Computing the partition function of a classical monatomic ideal gas looks straightforward until one checks extensivity: treating $N$ identical atoms as distinguishable gives $Z_N = Z_1^N$, which falsely predicts a positive entropy jump of $2Nk_B \ln 2$ when a partition between two chambers of the *same* gas is removed — the **Gibbs paradox**. Dividing $Z_1^N$ by $N!$ to reflect quantum indistinguishability restores extensivity and yields the celebrated **Sackur-Tetrode equation** for absolute gas entropy.

## Thermal de Broglie wavelength and quantum concentration

Integrating the single-particle Boltzmann factor over phase space in units of $h^3$ yields $Z_1 = V / \lambda_T^3 = V n_Q$, where the **thermal de Broglie wavelength** $\lambda_T$ and **quantum concentration** $n_Q$ are
$$\lambda_T = \frac{h}{\sqrt{2\pi m k_B T}}, \qquad n_Q = \frac{1}{\lambda_T^3} = \left(\frac{2\pi m k_B T}{h^2}\right)^{3/2}.$$
The gas behaves classically whenever $n_{\text{num}} \lambda_T^3 \ll 1$ (interparticle spacing far exceeds $\lambda_T$).

## Indistinguishable 1/N! factor and Gibbs paradox resolution

Because permuting $N$ identical atoms leaves the quantum state unchanged (and multiple occupancy of a single state is negligible when $n_{\text{num}}\lambda_T^3 \ll 1$), the $N$-particle canonical partition function is
$$Z_N = \frac{Z_1^N}{N!} = \frac{1}{N!}\left(\frac{V}{\lambda_T^3}\right)^N.$$
With $1/N!$, Stirling's formula turns $V^N/N!$ into $(e V / N)^N$, making $S$ depend only on intensive $V/N$ and giving $\Delta S_{\text{mix}} = 0$ for identical gases.

## Sackur-Tetrode entropy and scaling with T, V and m

From $F = -k_B T \ln Z_N = -N k_B T [\ln(V/(N\lambda_T^3)) + 1]$, differentiating gives the **Sackur-Tetrode equation** and chemical potential:
$$S = N k_B \left[\ln\!\left(\frac{V}{N\lambda_T^3}\right) + \frac{5}{2}\right], \qquad \mu = k_B T \ln(n_{\text{num}}\lambda_T^3).$$

## Definition

**Thermal de Broglie wavelength** $\lambda_T$ has SI unit $\text{m}$, **quantum concentration** $n_Q = \lambda_T^{-3}$ has unit $\text{m}^{-3}$, $h = 6.626 \times 10^{-34}\text{ J}\cdot\text{s}$ and absolute entropy $S$ has unit $\text{J/K}$.

## Derivation

For one free atom of mass $m$ in volume $V$, the semiclassical partition function is
$$Z_1 = \frac{1}{h^3}\int_V d^3r \int_{\mathbb{R}^3} e^{-p^2/(2m k_B T)}\,d^3p = \frac{V}{h^3}\left(\sqrt{2\pi m k_B T}\right)^3 = \frac{V}{\lambda_T^3}.$$
Dividing $Z_1^N$ by $N!$ and applying Stirling's formula $\ln(N!) \approx N\ln N - N$ gives
$$\ln Z_N = N\ln\!\left(\frac{V}{\lambda_T^3}\right) - N\ln N + N = N\left[\ln\!\left(\frac{V}{N\lambda_T^3}\right) + 1\right].$$
Since $F = -k_B T \ln Z_N$ and $\lambda_T^{-3} \propto T^{3/2}$, taking $S = -(\partial F/\partial T)_{V,N}$ adds $\frac{3}{2}N k_B$ to $N k_B[\ln(V/(N\lambda_T^3)) + 1]$, yielding $S = N k_B[\ln(V/(N\lambda_T^3)) + \frac{5}{2}]$.

## Worked example

A monatomic ideal gas has $n_{\text{num}} \lambda_T^3 = e^{-15}$ (so $V/(N\lambda_T^3) = e^{15}$). Compute its dimensionless molar entropy $S/(nR)$ and its dimensionless chemical potential $\mu/(k_B T)$.

Substitute $V/(N\lambda_T^3) = e^{15}$ into the Sackur-Tetrode formula:
$$\frac{S}{nR} = \frac{S}{N k_B} = \ln(e^{15}) + \frac{5}{2} = 15 + 2.5 = 17.5.$$
Using $R = 8.314\text{ J/(mol}\cdot\text{K)}$, $S_m = 17.5 \times 8.314 = 145.5\text{ J/(mol}\cdot\text{K)}$. The chemical potential is
$$\frac{\mu}{k_B T} = \ln(n_{\text{num}}\lambda_T^3) = \ln(e^{-15}) = -15.0.$$
Dimensional check: $V/(N\lambda_T^3)$ is dimensionless, and $\mu < 0$ confirms the classical dilute regime.

## Limiting cases and validity

As $T \to \infty$ or $V/N \to \infty$, $n_{\text{num}}\lambda_T^3 \to 0$, so $S > 0$ grows logarithmically and $\mu \to -\infty$. As $T \to 0$ at fixed density, $V/(N\lambda_T^3) \propto T^{3/2} \to 0$, causing the Sackur-Tetrode entropy to turn unphysically negative when $n_{\text{num}}\lambda_T^3 \gtrsim e^{5/2}$ — signaling the exact onset of quantum degeneracy where Fermi-Dirac or Bose-Einstein statistics replace $Z_1^N/N!$.

### Common mistake

Treating $N!$ as an ad hoc classical trick rather than a dilute-limit consequence of quantum exchange symmetry leads to confusion when $n_{\text{num}}\lambda_T^3 \sim 1$. Even with $1/N!$, the classical formula breaks down once wavepackets overlap.

## Related concepts

This lesson builds on Canonical partition function and free energy and Microstates, multiplicity and Boltzmann entropy.
