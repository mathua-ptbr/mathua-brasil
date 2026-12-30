# Microstates, multiplicity and Boltzmann entropy

Why does an isolated system evolve irreversibly toward equilibrium? Ludwig Boltzmann discovered the microscopic answer: equilibrium is simply the macrostate realized by overwhelmingly more microscopic configurations (**microstates**) than any other. Taking the logarithm of the microstate count $\Omega$ converts multiplicative probabilities into the additive thermodynamic entropy $S = k_B \ln \Omega$, unifying probability theory with the second law of thermodynamics.

## Multiplicity of two-state and lattice systems

For $N$ distinguishable non-interacting two-state particles (such as spin-$1/2$ dipoles in zero magnetic field) with $k$ spins up and $N - k$ spins down, the **multiplicity** is the binomial coefficient
$$\Omega(N, k) = \binom{N}{k} = \frac{N!}{k!(N - k)!}.$$
For two independent subsystems $A$ and $B$ in specific macrostates, the combined multiplicity multiplies: $\Omega_{AB} = \Omega_A \Omega_B$.

## Boltzmann entropy S = k_B ln Omega

Defining **Boltzmann entropy** by
$$S = k_B \ln \Omega$$
turns multiplicative multiplicities into an extensive, additive state function: $S_{AB} = k_B \ln(\Omega_A \Omega_B) = S_A + S_B$. For $n$ moles of independent units each having $g$ degenerate microstates, $\Omega = g^{n N_A}$ gives $S = n R \ln g$.

## Einstein solid multiplicity and Stirling scaling

In an **Einstein solid** of $N$ distinguishable harmonic oscillators sharing $q$ indistinguishable energy quanta, stars-and-bars combinatorics gives
$$\Omega(N, q) = \binom{q + N - 1}{q} = \frac{(q + N - 1)!}{q!(N - 1)!}.$$
For macroscopic $N \gg 1$, Stirling's formula $\ln(N!) \approx N \ln N - N$ makes $\ln \Omega$ analytical and shows that the multiplicity peak narrows as $1/\sqrt{N}$.

## Definition

A **microstate** specifies the complete microscopic configuration of every particle; a **macrostate** fixes macroscopic observables ($U, V, N$). **Multiplicity** $\Omega \ge 1$ is the dimensionless count of microstates compatible with a macrostate and **Boltzmann entropy** $S = k_B \ln \Omega$ has SI unit $\text{J/K}$ ($k_B = 1.381 \times 10^{-23}\text{ J/K}$).

## Derivation

We seek a smooth function $S(\Omega)$ that is strictly increasing and additive across independent subsystems: $S(\Omega_1 \Omega_2) = S(\Omega_1) + S(\Omega_2)$. Differentiating with respect to $\Omega_1$ gives $\Omega_2 S'(\Omega_1 \Omega_2) = S'(\Omega_1)$. Setting $\Omega_1 = 1$ yields $\Omega_2 S'(\Omega_2) = S'(1) \equiv k$, so $S'(\Omega) = k / \Omega$. Integrating with $S(1) = 0$ (third law for a unique ground state) gives $S(\Omega) = k \ln \Omega$. Comparing the free expansion of an ideal gas ($\Omega_2/\Omega_1 = (V_2/V_1)^N \implies \Delta S = N k \ln(V_2/V_1)$) against Clausius entropy $\Delta S = nR \ln(V_2/V_1)$ fixes $k = R/N_A = k_B$.

## Worked example

An Einstein solid has $N = 4$ oscillators sharing $q = 3$ quanta of energy. Find its multiplicity $\Omega(4, 3)$ and Boltzmann entropy $S/k_B$. Also compute $\Omega(8, 4)$ for an 8-spin paramagnet with 4 spins up.

For the Einstein solid:
$$\Omega(4, 3) = \binom{3 + 4 - 1}{3} = \binom{6}{3} = \frac{6 \times 5 \times 4}{3 \times 2 \times 1} = 20, \qquad \frac{S}{k_B} = \ln 20 \approx 2.996.$$
For the spin system:
$$\Omega(8, 4) = \binom{8}{4} = \frac{8 \times 7 \times 6 \times 5}{24} = 70, \qquad \frac{S}{k_B} = \ln 70 \approx 4.248.$$
Dimensional check: $\Omega$ and $S/k_B$ are dimensionless; multiplying by $k_B = 1.381 \times 10^{-23}\text{ J/K}$ gives $S$ in $\text{J/K}$.

## Limiting cases and validity

When $\Omega = 1$ (a unique ground state at $T = 0$), $S = k_B \ln 1 = 0$, recovering Planck's third law microscopically. In the thermodynamic limit $N \to \infty$, the equilibrium peak becomes arbitrarily sharp (width $\sim 1/\sqrt{N}$), explaining why macroscopic fluctuations away from maximum entropy are never observed. Boltzmann's formula assumes equal a priori probabilities for all accessible microstates of an isolated system.

### Common mistake

Computing the multiplicity of an Einstein solid as $N^q$ treats energy quanta as *distinguishable* labeled balls rather than indistinguishable energy units. Identical quanta obey stars-and-bars $\binom{q + N - 1}{q}$, not $N^q$.

## Related concepts

This lesson builds on Entropy calculation for ideal gases and mixing and Combinations. It prepares directly for Microcanonical ensemble and phase-space volume and Classical ideal gas partition function and Gibbs paradox.
