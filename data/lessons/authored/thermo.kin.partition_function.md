# Canonical partition function and free energy

The normalization denominator $Z = \sum_i e^{-\beta E_i}$ in the Boltzmann distribution looks like mere bookkeeping, yet it is the master generating function of equilibrium statistical mechanics. Once $Z(T, V, N)$ is known, Helmholtz free energy follows immediately from $F = -k_B T \ln Z$ and every macroscopic observable — internal energy, entropy, pressure and heat capacity — falls out by simple differentiation without ever summing probabilities explicitly again.

## Canonical partition function Z and Helmholtz free energy

Summing Boltzmann weights over all microstates (or energy levels with degeneracy $g_i$) yields the **canonical partition function** and **Helmholtz free energy**:
$$Z(T, V, N) = \sum_{\text{states } i} e^{-\beta E_i} = \sum_{\text{levels } n} g_n e^{-\beta E_n}, \qquad F = -k_B T \ln Z.$$

## Mean energy and entropy from ln Z derivatives

Differentiating $\ln Z$ with respect to $\beta = 1/(k_B T)$ or $V$ yields exact thermodynamic averages:
$$U = \langle E \rangle = -\left(\frac{\partial \ln Z}{\partial \beta}\right)_{V,N} = k_B T^2 \left(\frac{\partial \ln Z}{\partial T}\right)_{V,N},$$
$$P = k_B T \left(\frac{\partial \ln Z}{\partial V}\right)_{T,N}, \qquad S = -\left(\frac{\partial F}{\partial T}\right)_{V,N} = \frac{U - F}{T} = k_B \ln Z + \frac{U}{T}.$$

## Factorization of Z for independent subsystems

If a composite Hamiltonian splits into non-interacting parts $H = H_A + H_B$, its partition function factorizes:
$$Z_{AB} = Z_A Z_B \implies F_{AB} = F_A + F_B, \quad U_{AB} = U_A + U_B.$$
For $N$ distinguishable non-interacting units, $Z_N = Z_1^N$; for $N$ indistinguishable dilute classical particles, $Z_N = Z_1^N / N!$.

## Definition

The **canonical partition function** $Z(T, V, N)$ is dimensionless; **Helmholtz free energy** $F = -k_B T \ln Z$ and **mean energy** $U$ have SI units $\text{J}$; **entropy** $S$ has units $\text{J/K}$. Standard sign conventions $dF = -S\,dT - P\,dV + \mu\,dN$ hold.

## Derivation

Differentiate $\ln Z = \ln \sum_i e^{-\beta E_i}$ with respect to $\beta$:
$$-\frac{\partial \ln Z}{\partial \beta} = -\frac{1}{Z}\sum_i (-E_i)e^{-\beta E_i} = \sum_i E_i P_i = \langle E \rangle = U.$$
Next compute the Gibbs-Shannon entropy $S = -k_B \sum_i P_i \ln P_i$ using $\ln P_i = -\beta E_i - \ln Z$:
$$S = -k_B \sum_i P_i (-\beta E_i - \ln Z) = k_B \beta \sum_i P_i E_i + k_B \ln Z = \frac{U}{T} + k_B \ln Z.$$
Rearranging gives $U - TS = -k_B T \ln Z$, establishing the bridge identity $F = -k_B T \ln Z$.

## Worked example

A single quantum harmonic oscillator has energy levels $E_n = (n + \frac{1}{2})\hbar\omega$ ($n = 0, 1, 2, \dots$). Compute $Z$ and $U$ when $\beta \hbar \omega = \ln 3$.

Summing the geometric series gives
$$Z = \sum_{n=0}^\infty e^{-\beta \hbar\omega (n + 1/2)} = \frac{e^{-\beta\hbar\omega/2}}{1 - e^{-\beta\hbar\omega}}.$$
With $x = e^{-\beta\hbar\omega} = e^{-\ln 3} = 1/3$ and $x^{1/2} = 1/\sqrt{3}$:
$$Z = \frac{1/\sqrt{3}}{1 - 1/3} = \frac{3}{2\sqrt{3}} = \frac{\sqrt{3}}{2} \approx 0.866.$$
Differentiating $\ln Z = -\frac{1}{2}\beta\hbar\omega - \ln(1 - e^{-\beta\hbar\omega})$ gives
$$U = -\frac{\partial \ln Z}{\partial \beta} = \hbar\omega\left(\frac{1}{2} + \frac{1}{e^{\beta\hbar\omega} - 1}\right) = \hbar\omega\left(\frac{1}{2} + \frac{1}{3 - 1}\right) = 1.00\,\hbar\omega.$$
Dimensional check: $Z$ is dimensionless and $U$ has energy units of $\hbar\omega$.

## Limiting cases and validity

As $T \to 0$ ($\beta \to \infty$), $Z \approx g_0 e^{-\beta E_0}$ so $F \to E_0 - k_B T \ln g_0$ and $U \to E_0$ (for the oscillator, zero-point energy $\frac{1}{2}\hbar\omega$). As $T \to \infty$ ($\beta\hbar\omega \ll 1$), $e^{\beta\hbar\omega} - 1 \approx \beta\hbar\omega$, so $U \to k_B T$, recovering classical equipartition! Factorization $Z_{AB} = Z_A Z_B$ breaks down whenever interaction terms couple subsystems $A$ and $B$.

### Common mistake

Applying $Z_N = Z_1^N$ without dividing by $N!$ for indistinguishable gas molecules produces non-extensive entropy (the Gibbs paradox). Only distinguishable lattice sites or localized oscillators obey $Z_N = Z_1^N$ without $1/N!$.

## Related concepts

This lesson builds on Canonical ensemble and Boltzmann weights. It directly supports Energy fluctuations and heat capacity in canonical ensembles, Grand canonical ensemble and grand potential, Classical ideal gas partition function and Gibbs paradox, Equipartition theorem and its quantum failure and Existence of the thermodynamic limit for free energy.
