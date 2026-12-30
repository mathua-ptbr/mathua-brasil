# Microcanonical ensemble and phase-space volume

An isolated mechanical system with fixed energy $E$, volume $V$ and particle number $N$ evolves along a constant-energy hypersurface in $6N$-dimensional phase space. The **microcanonical ensemble** embodies the fundamental postulate of statistical mechanics: every accessible microstate in a thin energy shell $[E, E + \Delta E]$ is equally probable. Measuring the phase-space volume of that shell in units of Planck's cell $h^{3N}$ yields the entropy $S(E, V, N)$ and derives temperature and pressure purely from geometry.

## Phase-space volume of an ideal gas and harmonic oscillator

A classical system with $f$ degrees of freedom has semiclassical state count $\Sigma(E) = \Gamma(E)/h^f$, where $\Gamma(E) = \int_{H \le E} d^f q\,d^f p$. For a 1D harmonic oscillator $H = p^2/(2m) + \frac{1}{2}m\omega^2 q^2 \le E$, the phase-space ellipse has semi-axes $q_{\max} = \sqrt{2E/(m\omega^2)}$ and $p_{\max} = \sqrt{2mE}$, giving area $\Gamma(E) = 2\pi E/\omega$ and $\Sigma(E) = E/(\hbar\omega)$. For $N$ ideal monatomic particles in volume $V$, the momentum sphere radius is $\sqrt{2mE}$ in $3N$ dimensions, giving scaling $\Omega \propto V^N E^{3N/2}$.

## Microcanonical temperature from d(ln Omega)/dE

From $S = k_B \ln \Omega$ and $1/T = (\partial S/\partial E)_{V,N}$, the microcanonical temperature satisfies
$$\frac{1}{k_B T} = \left(\frac{\partial \ln \Omega}{\partial E}\right)_{V,N}.$$
If $\Omega(E) \propto E^{\alpha}$ with $\alpha \gg 1$, then $1/(k_B T) = \alpha / E$, yielding $E = \alpha k_B T$ immediately (so $\alpha = 3N/2$ gives $E = \frac{3}{2}Nk_B T$).

## Thermal equilibrium from maximizing joint multiplicity

When two isolated subsystems exchange energy at fixed $E_{\text{tot}} = E_1 + E_2$, the combined multiplicity $\Omega_{\text{tot}}(E_1) = \Omega_1(E_1)\Omega_2(E_{\text{tot}} - E_1)$ is maximized when $\partial \ln \Omega_{\text{tot}} / \partial E_1 = 0$:
$$\frac{\partial \ln \Omega_1}{\partial E_1} = \frac{\partial \ln \Omega_2}{\partial E_2} \implies T_1 = T_2.$$
Similarly, $P/T = k_B (\partial \ln \Omega / \partial V)_{E,N}$ recovers $PV = Nk_B T$ from $\Omega \propto V^N$.

## Definition

The **microcanonical ensemble** describes an isolated $(E, V, N)$ system with uniform probability density $\rho(\mathbf{q}, \mathbf{p}) = 1/\Omega$ over the accessible shell $[E, E + \Delta E]$. Phase-space volume $\Gamma$ has SI units $(\text{J}\cdot\text{s})^f$ matching $h^f$ ($h = 6.626 \times 10^{-34}\text{ J}\cdot\text{s}$), making $\Omega$ dimensionless.

## Derivation

For $N$ free particles in volume $V$, the accessible coordinate volume is $V^N$ and the momentum condition $\sum_{j=1}^{3N} p_j^2 \le 2mE$ defines a $3N$-dimensional ball of radius $R = \sqrt{2mE}$ whose volume is $V_{3N}(R) = \frac{\pi^{3N/2}}{\Gamma(3N/2 + 1)} R^{3N}$. Thus $\Sigma(E, V, N) \propto V^N E^{3N/2}$. Differentiating $\ln \Sigma = N \ln V + \frac{3N}{2}\ln E + \text{const}$ yields
$$\frac{1}{k_B T} = \left(\frac{\partial \ln \Sigma}{\partial E}\right)_{V,N} = \frac{3N}{2E} \implies E = \frac{3}{2}Nk_B T,$$
$$\frac{P}{k_B T} = \left(\frac{\partial \ln \Sigma}{\partial V}\right)_{E,N} = \frac{N}{V} \implies PV = Nk_B T.$$
Because $N \sim 10^{23}$, using the thin shell $\Omega = (\partial \Sigma/\partial E)\Delta E$ versus the full ball $\Sigma$ changes $\ln \Omega$ by only $O(\ln N)$, completely negligible compared to $O(N)$.

## Worked example

A classical system of $f = 60$ quadratic degrees of freedom has phase-space multiplicity scaling $\Omega(E, V) = C V^{20} E^{30}$. Find its microcanonical energy $E$ at $T = 400\text{ K}$ in units of $k_B T$ and find $PV/(k_B T)$.

Differentiating $\ln \Omega = \ln C + 20\ln V + 30\ln E$:
$$\frac{1}{k_B T} = \frac{\partial \ln \Omega}{\partial E} = \frac{30}{E} \implies E = 30\,k_B T,$$
$$\frac{P}{k_B T} = \frac{\partial \ln \Omega}{\partial V} = \frac{20}{V} \implies \frac{PV}{k_B T} = 20.$$
Dimensional check: $E/(k_B T) = 30$ and $PV/(k_B T) = 20$ are pure dimensionless numbers matching $N = 20$ molecules with 3 translational modes each.

## Limiting cases and validity

In high dimensions ($N \to \infty$), nearly all volume of a $3N$-ball concentrates inside an exponentially thin skin at its boundary, explaining why $\ln \Sigma(E)$ and $\ln \Omega(E, \Delta E)$ produce identical thermodynamics. For spin systems with an upper energy bound, $\Omega(E)$ decreases above the midpoint energy, making $\partial \ln \Omega / \partial E < 0$ — physically realized as **negative absolute spin temperatures** that are *hotter* than $+\infty\text{ K}$ because they dump energy into any positive-temperature system.

### Common mistake

Thinking that a negative microcanonical spin temperature is colder than $0\text{ K}$ gets the thermal ordering backward. Because heat flows from lower $1/T$ to higher $1/T$, negative $T$ ($1/T < 0$) is strictly hotter than positive $T$ ($1/T > 0$).

## Related concepts

This lesson builds on Microstates, multiplicity and Boltzmann entropy and Hamiltonian dynamics and phase space. It leads directly to Canonical ensemble and Boltzmann weights and Quantum density of states in momentum space.
