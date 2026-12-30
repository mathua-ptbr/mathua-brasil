# Ising model and mean-field phase transitions

Non-interacting particles never undergo a ferromagnetic phase transition on their own; spontaneous alignment requires cooperative interaction among neighbors. The **Ising model** strips ferromagnetism to its mathematical essence: classical spins $s_i = \pm 1$ on a lattice with nearest-neighbor coupling $J > 0$. Replacing each spin's fluctuating neighbors by their average magnetization $m = \langle s_i \rangle$ yields **mean-field theory**, predicting a continuous phase transition at $T_c = zJ/k_B$, spontaneous symmetry breaking below $T_c$ and the Curie-Weiss susceptibility divergence above $T_c$.

## Ising spin Hamiltonian and ground-state exchange energy

On a lattice of $N$ sites each having $z$ nearest neighbors, the Ising Hamiltonian in external field $h$ (in energy units, $h = \mu_B B$) is
$$H = -J \sum_{\langle i,j \rangle} s_i s_j - h \sum_{i=1}^N s_i, \qquad s_i \in \{-1, +1\}.$$
In the ferromagnetic ground state ($J > 0$, all $s_i = +1$), the total energy is $E_0 = -\frac{1}{2}zNJ - Nh$ and flipping one interior spin costs $\Delta E = 2zJ + 2h$.

## Mean-field critical temperature T_c = z J / k_B

Replacing the neighboring spin sum $\sum_{j \in \text{nn}(i)} s_j$ by $z m$ creates an effective field $h_{\text{eff}} = z J m + h$, yielding the **mean-field self-consistency equation**:
$$m = \tanh\!\left[\beta(z J m + h)\right].$$
At $h = 0$, a nonzero spontaneous magnetization $m \neq 0$ appears precisely when the slope at the origin exceeds 1: $\beta z J > 1$, fixing the **mean-field critical temperature**
$$T_c = \frac{z J}{k_B}.$$

## Curie-Weiss paramagnetic susceptibility and order parameter

For $T > T_c$ and small $h$, linearizing $m \approx \beta(zJm + h)$ yields the **Curie-Weiss law**:
$$\chi = \left.\frac{\partial m}{\partial h}\right|_{h=0} = \frac{1}{k_B(T - T_c)} \propto (T - T_c)^{-\gamma}, \qquad \gamma = 1.$$
Just below $T_c$ at $h = 0$, expanding $\tanh(x) \approx x - \frac{1}{3}x^3$ yields
$$m \approx \sqrt{3\left(1 - \frac{T}{T_c}\right)} \propto (T_c - T)^{\beta}, \qquad \beta = \frac{1}{2}.$$

## Definition

**Exchange coupling** $J$ and **magnetic field energy** $h$ have SI unit $\text{J}$; **coordination number** $z$, **order parameter** $m = \langle s_i \rangle \in [-1, 1]$ and critical exponents $\beta, \gamma$ are dimensionless; $T_c = zJ/k_B$ has unit $\text{K}$ and $\chi = \partial m/\partial h$ has unit $\text{J}^{-1}$.

## Derivation

Write each spin as $s_i = m + \delta s_i$ and drop the quadratic fluctuation term $\delta s_i \delta s_j$ in $s_i s_j \approx m(s_i + s_j) - m^2$. Substituting into $H$ decouples the lattice into $N$ independent spins in effective field $h_{\text{eff}} = zJm + h$:
$$H_{\text{MF}} = \frac{1}{2}z N J m^2 - (zJm + h)\sum_{i=1}^N s_i.$$
The canonical average of one decoupled spin gives $m = \langle s_i \rangle = (e^{\beta h_{\text{eff}}} - e^{-\beta h_{\text{eff}}})/(e^{\beta h_{\text{eff}}} + e^{-\beta h_{\text{eff}}}) = \tanh[\beta(zJm + h)]$. Setting $h = 0$ and expanding for small $m$ gives $m = \frac{T_c}{T}m - \frac{1}{3}\left(\frac{T_c}{T}\right)^3 m^3$, whose nonzero root for $T < T_c$ is $m^2 \approx 3(T/T_c)^2(1 - T/T_c) \approx 3(1 - T/T_c)$.

## Worked example

A 3D simple cubic Ising ferromagnet ($z = 6$) has exchange coupling $J / k_B = 50\text{ K}$. Find $T_c$, the spontaneous magnetization $m$ at $T = 288\text{ K}$ via the near-$T_c$ formula and the dimensionless susceptibility $k_B T_c \chi$ at $T = 360\text{ K}$.

The mean-field critical temperature is
$$T_c = z\left(\frac{J}{k_B}\right) = 6 \times 50\text{ K} = 300\text{ K}.$$
At $T = 288\text{ K}$, $1 - T/T_c = 12/300 = 0.04$, giving
$$m \approx \sqrt{3(0.04)} = \sqrt{0.12} \approx 0.346.$$
At $T = 360\text{ K} > T_c$,
$$k_B T_c \chi = \frac{T_c}{T - T_c} = \frac{300}{360 - 300} = 5.0.$$
Dimensional check: $T_c$ is in $\text{K}$, while $m$ and $k_B T_c \chi$ are dimensionless.

## Limiting cases and validity

As $T \to 0$, $\tanh(\beta z J m) \to \pm 1$, saturating to complete alignment $|m| \to 1$. As $T \to \infty$, $T_c/T \to 0$ and Curie-Weiss reduces to non-interacting Curie paramagnetism $\chi \to 1/(k_B T)$. Mean-field theory neglects spatial spin fluctuations, so it overestimates $T_c$ (falsely predicting a transition in 1D where exact $T_c = 0$ and giving $4J/k_B$ instead of Onsager's exact $2.269 J/k_B$ in 2D) and gives exact critical exponents only above the upper critical dimension $d \ge 4$.

### Common mistake

Double-counting nearest-neighbor bonds in the ground-state energy (writing $E_0 = -z N J$ instead of $-\frac{1}{2}z N J$) overestimates the binding energy by a factor of 2, because each bond connects two sites.

## Related concepts

This lesson builds on Canonical ensemble and Boltzmann weights and Phase diagrams, critical points and Maxwell construction. It prepares directly for Lattice spin models and finite-volume Gibbs measures.
