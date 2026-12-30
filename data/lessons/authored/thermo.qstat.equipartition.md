# Equipartition theorem and its quantum failure

In classical statistical mechanics, every independent quadratic term in a system's Hamiltonian — whether translational momentum $p_x^2/(2m)$, rotational angular momentum $L_x^2/(2I)$ or harmonic spring potential $\frac{1}{2}kx^2$ — carries the exact same average energy $\frac{1}{2}k_B T$. This **equipartition theorem** effortlessly predicts ideal-gas heat capacities and the Dulong-Petit law for solids, yet its spectacular failure at low temperatures provided one of the earliest experimental proofs that energy is quantized.

## Quadratic degrees of freedom and mean energy

If a classical Hamiltonian contains $f$ independent quadratic terms $c_j \xi_j^2$, then in canonical equilibrium at temperature $T$, each contributes $\frac{1}{2}k_B T$ to the average energy:
$$\langle E \rangle = \frac{f}{2} k_B T, \qquad U = \frac{f}{2} nRT.$$

## Molar heat capacities of gases and Dulong-Petit solids

Differentiating $U = \frac{f}{2}nRT$ gives the classical molar heat capacities and adiabatic index:
$$C_V = \frac{f}{2}R, \qquad C_P = \left(\frac{f}{2} + 1\right)R, \qquad \gamma = 1 + \frac{2}{f}.$$
Monatomic gases have $f = 3$ ($C_V = \frac{3}{2}R$, $\gamma = 5/3$); rigid linear diatomic gases add two rotational axes giving $f = 5$ ($C_V = \frac{5}{2}R$, $\gamma = 7/5$); a 3D crystal of $N$ atoms has 3 kinetic plus 3 elastic quadratic terms per atom ($f = 6$), yielding the **Dulong-Petit law** $C_V = 3R \approx 24.94\text{ J/(mol}\cdot\text{K)}$.

## Quantum freeze-out of rotational and vibrational modes

A quantum mode with level spacing $\Delta E$ freezes out whenever $k_B T \ll \Delta E$, contributing exponentially little heat capacity ($\propto e^{-\Delta E/(k_B T)}$). For $\text{H}_2$ gas, rotational levels freeze out below $\Theta_{\text{rot}} \approx 85\text{ K}$ ($C_V \to \frac{3}{2}R$), while vibration remains frozen until $\Theta_{\text{vib}} \approx 6100\text{ K}$ ($C_V \to \frac{7}{2}R$).

## Definition

**Equipartition theorem**: for any canonical coordinate $\xi$ appearing in $H$ solely as $c \xi^2$ ($c > 0$), $\langle c\xi^2 \rangle = \frac{1}{2}k_B T$ ($\text{J}$). Active degree count $f$ is dimensionless, $C_V$ has unit $\text{J/(mol}\cdot\text{K)}$ and $\Theta_{\text{vib}} = \hbar\omega/k_B$ has unit $\text{K}$.

## Derivation

Consider a quadratic Hamiltonian term $\varepsilon(\xi) = c\xi^2$ integrated over $(-\infty, \infty)$. Its canonical factor in $Z$ is $Z_\xi = \int_{-\infty}^{\infty} e^{-\beta c \xi^2}\,d\xi = \sqrt{\pi/(\beta c)} \propto \beta^{-1/2}$. Differentiating $\ln Z_\xi = -\frac{1}{2}\ln\beta + \text{const}$ yields
$$\langle c\xi^2 \rangle = -\frac{\partial \ln Z_\xi}{\partial \beta} = \frac{1}{2\beta} = \frac{1}{2}k_B T.$$
Summing over $f$ independent quadratic terms gives $U = \frac{f}{2}Nk_B T$ and $C_V = \frac{f}{2}R$.

## Worked example

A nonlinear triatomic ideal gas molecule (like $\text{H}_2\text{O}$) at moderate temperature has 3 translational modes, 3 rotational modes and 1 active vibrational mode (2 quadratic terms: kinetic plus potential). Find $f$, $C_V$, $C_P$ and $\gamma$ using $R = 8.314\text{ J/(mol}\cdot\text{K)}$.

Counting quadratic terms gives $f = 3 + 3 + 2 = 8$. Therefore:
$$C_V = \frac{8}{2}R = 4R = 33.26\text{ J/(mol}\cdot\text{K)}, \qquad C_P = 5R = 41.57\text{ J/(mol}\cdot\text{K)}, \qquad \gamma = \frac{5}{4} = 1.25.$$
Dimensional check: $R$ carries $\text{J/(mol}\cdot\text{K)}$ and $\gamma$ is dimensionless.

## Limiting cases and validity

In the high-temperature classical limit $k_B T \gg \Delta E$, discrete sums approximate Gaussian integrals and equipartition holds accurately. In the low-temperature limit $T \to 0$, every discrete mode freezes out and $C_V \to 0$, curing classical equipartition's violation of the third law and the blackbody ultraviolet catastrophe. For non-quadratic potentials $V(x) = c|x|^p$, the generalized theorem gives $\langle V \rangle = k_B T / p$.

### Common mistake

Assigning $\frac{1}{2}k_B T$ instead of $k_B T$ to each active *vibrational* mode forgets that a harmonic oscillator has *two* quadratic terms — kinetic energy $p^2/(2m)$ and potential energy $\frac{1}{2}m\omega^2 x^2$ — contributing $2 \times \frac{1}{2}k_B T = k_B T$ per vibrational mode.

## Related concepts

This lesson builds on Canonical partition function and free energy and Heat capacities at constant volume and pressure.
