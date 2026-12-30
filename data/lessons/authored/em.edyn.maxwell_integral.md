# Maxwell equations in integral form and media

When electromagnetic fields interact with dielectrics, magnetic cores and metallic interfaces, tracking every microscopic bound charge and atomic current loop explicitly is impractical. Expressing Maxwell's equations in terms of the macroscopic fields $\mathbf{E}, \mathbf{B}, \mathbf{D}, \mathbf{H}$ separates externally controlled free sources ($\rho_f, \mathbf{J}_f$) from material responses ($\mathbf{P}, \mathbf{M}$). Converting those equations into integral form via the divergence and Stokes theorems remains valid even across sharp material discontinuities where spatial derivatives diverge, giving engineers direct control over flux, circulation and interface jump conditions in real devices.

## Macroscopic Gauss flux for free charge and magnetic flux closure

Over any closed oriented surface $S$ enclosing free charge $Q_{f,\text{enc}}$, the two macroscopic flux laws are
$$\oint_S \mathbf{D} \cdot d\mathbf{A} = Q_{f,\text{enc}}, \qquad \oint_S \mathbf{B} \cdot d\mathbf{A} = 0.$$
Notice that $\mathbf{D}$ responds exclusively to free charge while $\mathbf{B}$ (not $\mathbf{H}$!) always has zero net flux through every closed surface.

## Faraday circulation around a loop enclosing time-varying flux

Around any stationary closed contour $C$ bounding open surface $S$, Faraday's integral law takes the exact same form in matter as in vacuum:
$$\oint_C \mathbf{E} \cdot d\mathbf{l} = -\frac{d}{dt}\int_S \mathbf{B} \cdot d\mathbf{A} = -\frac{d\Phi_B}{dt}.$$
Because bound polarization and magnetization currents do not add magnetic monopoles, $\mathbf{E}$ and $\mathbf{B}$ enter Faraday's law directly without material constants.

## Macroscopic Ampere-Maxwell circulation in a dielectric medium

Around a stationary closed loop $C = \partial S$, the circulation of auxiliary field $\mathbf{H}$ equals enclosed free conduction current plus the rate of change of electric displacement flux:
$$\oint_C \mathbf{H} \cdot d\mathbf{l} = I_{f,\text{enc}} + \frac{d}{dt}\int_S \mathbf{D} \cdot d\mathbf{A} = I_{f,\text{enc}} + \frac{d\Phi_D}{dt}.$$
In a linear isotropic medium ($\mathbf{D} = \varepsilon\mathbf{E}$, $\mathbf{B} = \mu\mathbf{H}$), the displacement flux rate $d\Phi_D/dt = \kappa\varepsilon_0\,d\Phi_E/dt$ scales up by the dielectric constant $\kappa$, slowing electromagnetic waves to speed $v = 1/\sqrt{\mu\varepsilon} = c/\sqrt{\mu_r\kappa}$.

## Definition

The four macroscopic Maxwell equations in matter combine the universal field definitions $\mathbf{D} = \varepsilon_0\mathbf{E} + \mathbf{P}$ ($\text{C/m}^2$) and $\mathbf{H} = \mathbf{B}/\mu_0 - \mathbf{M}$ ($\text{A/m}$) with free sources $\rho_f$ ($\text{C/m}^3$) and $\mathbf{J}_f$ ($\text{A/m}^2$). Total bound current in time-varying media includes both magnetization current $\mathbf{J}_b = \nabla\times\mathbf{M}$ and **polarization current** $\mathbf{J}_p = \partial\mathbf{P}/\partial t$. Constitutive relations for linear isotropic homogeneous media are $\mathbf{D} = \varepsilon\mathbf{E}$, $\mathbf{B} = \mu\mathbf{H}$ and $\mathbf{J}_f = \sigma\mathbf{E}$.

## Derivation

In time-varying matter, total charge density is $\rho = \rho_f + \rho_b = \rho_f - \nabla\cdot\mathbf{P}$; total current density includes free current, magnetization current and polarization current arising from oscillating molecular dipoles: $\mathbf{J} = \mathbf{J}_f + \nabla\times\mathbf{M} + \partial\mathbf{P}/\partial t$. (Checking continuity: $\nabla\cdot\mathbf{J}_p = \partial(\nabla\cdot\mathbf{P})/\partial t = -\partial\rho_b/\partial t$, confirming bound charge conservation!) Substituting into microscopic Ampere-Maxwell $\nabla\times\mathbf{B} = \mu_0\mathbf{J} + \mu_0\varepsilon_0\,\partial\mathbf{E}/\partial t$:
$$\nabla\times\left(\frac{\mathbf{B}}{\mu_0} - \mathbf{M}\right) = \mathbf{J}_f + \frac{\partial}{\partial t}(\varepsilon_0\mathbf{E} + \mathbf{P}) \implies \nabla\times\mathbf{H} = \mathbf{J}_f + \frac{\partial\mathbf{D}}{\partial t}.$$
Integrating over an arbitrary open surface $S$ bounded by $C$ via Stokes' theorem produces $\oint_C \mathbf{H}\cdot d\mathbf{l} = I_{f,\text{enc}} + d\Phi_D/dt$.

## Worked example

A circular Amperian loop of radius $r = 0.050\text{ m}$ lies inside a uniform dielectric ($\kappa = 4.0$, $\mu_r = 1.0$) carrying a uniform free current density $J_f = 200\text{ A/m}^2$ along $+\hat{\mathbf{z}}$ and a parallel electric field ramping at $dE/dt = 5.0 \times 10^{12}\text{ V/(m}\cdot\text{s)}$. Find the total enclosed free current $I_{f,\text{enc}}$, displacement current $I_d = d\Phi_D/dt$ and the azimuthal auxiliary field $H$ on the loop.

1. Loop area: $A = \pi r^2 = \pi(0.050)^2 = 0.0025\pi \approx 7.854 \times 10^{-3}\text{ m}^2$.
2. Enclosed free current: $I_{f,\text{enc}} = J_f A = (200)(7.854 \times 10^{-3}) = 1.571\text{ A}$.
3. Displacement current rate ($\varepsilon = \kappa\varepsilon_0 = 4.0 \times 8.854 \times 10^{-12} = 3.5416 \times 10^{-11}\text{ F/m}$):
$$\frac{d\Phi_D}{dt} = \varepsilon A \frac{dE}{dt} = (3.5416 \times 10^{-11})(7.854 \times 10^{-3})(5.0 \times 10^{12}) = 1.391\text{ A}.$$
4. Total circulation $\oint \mathbf{H}\cdot d\mathbf{l} = 1.571 + 1.391 = 2.962\text{ A}$, giving
$$H = \frac{2.962\text{ A}}{2\pi(0.050\text{ m})} = \frac{2.962}{0.31416} \approx 9.43\text{ A/m}.$$
Unit check: $(\text{F/m})\cdot\text{m}^2\cdot(\text{V/(m}\cdot\text{s)}) = \text{C/s} = \text{A}$, and $\text{A/m}$ for $H$.

## Limiting cases and validity

- **Dispersive and nonlinear media:** Constitutive equations $\mathbf{D} = \varepsilon\mathbf{E}$ and $\mathbf{B} = \mu\mathbf{H}$ assume instantaneous linear response; at optical frequencies $\varepsilon(\omega)$ depends on frequency (dispersion), and in ferromagnets or ferroelectrics hysteresis breaks simple proportionality while the integral Maxwell equations themselves remain strictly exact.
- **Dynamic boundary conditions:** Applying the four integral equations to vanishing pillboxes and loops across any moving or static interface yields universal jump conditions: $D_{2\perp} - D_{1\perp} = \sigma_f$, $B_{2\perp} = B_{1\perp}$, $\mathbf{E}_{2\parallel} = \mathbf{E}_{1\parallel}$ and $\hat{\mathbf{n}}\times(\mathbf{H}_2 - \mathbf{H}_1) = \mathbf{K}_f$.

### Common mistake

Forgetting the polarization current $\mathbf{J}_p = \partial\mathbf{P}/\partial t$ when computing displacement current inside a dielectric (using $\varepsilon_0\,d\Phi_E/dt$ instead of $\kappa\varepsilon_0\,d\Phi_E/dt$). Another pitfall is assuming $\oint \mathbf{H}\cdot d\mathbf{A} = 0$ instead of $\oint \mathbf{B}\cdot d\mathbf{A} = 0$.

## Related concepts

This lesson builds on Maxwell equations in differential form, Electric displacement D and linear dielectrics and Auxiliary magnetic field H and linear media. It forms the foundation for wave propagation and optical boundary analysis in real materials.
