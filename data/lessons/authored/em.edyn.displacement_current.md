# Maxwell's displacement current

Before Maxwell, Ampere's circuital law $\nabla\times\mathbf{B} = \mu_0\mathbf{J}$ suffered a fatal mathematical contradiction whenever charge accumulated over time—for instance, on the plates of a charging capacitor. Taking the divergence of Ampere's law forced $\nabla\cdot\mathbf{J} = 0$, violating charge conservation $\nabla\cdot\mathbf{J} = -\partial\rho/\partial t$. Maxwell resolved this paradox by adding the **displacement current** term $\varepsilon_0\,\partial\mathbf{E}/\partial t$, proving that a changing electric field creates a curling magnetic field even across empty vacuum with zero moving charges. That single theoretical addition completed Maxwell's equations and predicted self-sustaining electromagnetic waves traveling at the speed of light.

## Displacement current density from a changing electric field

In vacuum, a time-varying electric field $\mathbf{E}(\mathbf{r}, t)$ acts as an effective **displacement current density**
$$\mathbf{J}_d = \varepsilon_0 \frac{\partial \mathbf{E}}{\partial t}.$$
In a linear dielectric of permittivity $\varepsilon = \kappa\varepsilon_0$, $\mathbf{J}_d = \partial\mathbf{D}/\partial t = \varepsilon\,\partial\mathbf{E}/\partial t$. Although no physical charge crosses vacuum, $\mathbf{J}_d$ has exact current-density units ($\text{A/m}^2$) and generates magnetic fields identically to conduction current density $\mathbf{J}$.

## Total displacement current inside a charging capacitor

Integrating $\mathbf{J}_d$ across an open surface $S$ gives the total displacement current
$$I_d = \int_S \mathbf{J}_d \cdot d\mathbf{A} = \varepsilon_0 \frac{d\Phi_E}{dt}.$$
Between the parallel plates of an ideal vacuum capacitor of capacitance $C$ charging with wire current $I(t) = dQ/dt$, electric flux is $\Phi_E = E A = Q/\varepsilon_0$, so
$$I_d = \varepsilon_0 \frac{d}{dt}\left(\frac{Q}{\varepsilon_0}\right) = \frac{dQ}{dt} = C\frac{dV}{dt} = I(t).$$
Thus total current $I + I_d$ is continuous everywhere around the circuit, bridging the vacuum gap seamlessly.

## Induced magnetic field inside a circular charging capacitor

Between two circular parallel plates of radius $R$ carrying uniform charging current $I$ (and uniform $dE/dt = I/(\varepsilon_0 \pi R^2)$), applying the Ampere-Maxwell law $\oint \mathbf{B}\cdot d\mathbf{l} = \mu_0 I_{d,\text{enc}}$ to a concentric circle of radius $r \le R$ encloses $I_{d,\text{enc}} = I(r^2/R^2)$, giving
$$B(r) = \frac{\mu_0 I r}{2\pi R^2} = \frac{1}{2}\mu_0 \varepsilon_0 r \frac{dE}{dt} \qquad (r \le R).$$
Outside the gap ($r > R$, neglecting fringing), $I_{d,\text{enc}} = I$ and $B(r) = \mu_0 I / (2\pi r)$, matching the field around the connecting wire.

## Definition

Displacement current density in vacuum is $\mathbf{J}_d = \varepsilon_0\,\partial\mathbf{E}/\partial t$ (SI unit $\text{A/m}^2$, dimension $\text{I}\cdot\text{L}^{-2}$); total displacement current through surface $S$ is $I_d = \varepsilon_0\,d\Phi_E/dt$ (SI unit $\text{A}$). The complete **Ampere-Maxwell law** is
$$\nabla \times \mathbf{B} = \mu_0 \mathbf{J} + \mu_0\varepsilon_0 \frac{\partial\mathbf{E}}{\partial t}, \qquad \oint_C \mathbf{B}\cdot d\mathbf{l} = \mu_0\left(I_{\text{enc}} + \varepsilon_0 \frac{d\Phi_E}{dt}\right).$$
Orientation uses the right-hand rule relating loop traversal $d\mathbf{l}$ to surface normal $d\mathbf{A}$.

## Derivation

Take the divergence of the magnetostatic Ampere law $\nabla\times\mathbf{B} = \mu_0\mathbf{J}$. Since the divergence of any curl vanishes identically, $\nabla\cdot(\nabla\times\mathbf{B}) = 0$, requiring $\nabla\cdot\mathbf{J} = 0$, which contradicts the continuity equation $\nabla\cdot\mathbf{J} + \partial\rho/\partial t = 0$ whenever $\partial\rho/\partial t \neq 0$. Substitute Gauss's law $\rho = \varepsilon_0\nabla\cdot\mathbf{E}$ into continuity:
$$\nabla\cdot\mathbf{J} + \frac{\partial}{\partial t}(\varepsilon_0 \nabla\cdot\mathbf{E}) = \nabla\cdot\left(\mathbf{J} + \varepsilon_0 \frac{\partial\mathbf{E}}{\partial t}\right) = 0.$$
Replacing $\mathbf{J}$ by the divergence-free total current density $\mathbf{J}_{\text{tot}} = \mathbf{J} + \varepsilon_0\,\partial\mathbf{E}/\partial t$ restores exact mathematical consistency: $\nabla\times\mathbf{B} = \mu_0\mathbf{J} + \mu_0\varepsilon_0\,\partial\mathbf{E}/\partial t$.

## Worked example

A circular parallel-plate vacuum capacitor of plate radius $R = 0.10\text{ m}$ charges at steady rate $I = 5.0\text{ A}$. Compute the displacement current density $J_d$, the rate of change $dE/dt$ between the plates and the induced magnetic field magnitude $B$ at radial distance $r = 0.060\text{ m}$ inside the gap.

1. Plate area: $A = \pi R^2 = \pi(0.10)^2 = 0.01\pi \approx 0.031416\text{ m}^2$.
2. Displacement current density: $J_d = I/A = 5.0 / 0.031416 \approx 159.15\text{ A/m}^2$.
3. Rate of electric field change ($\varepsilon_0 = 8.854 \times 10^{-12}\text{ F/m}$):
$$\frac{dE}{dt} = \frac{J_d}{\varepsilon_0} = \frac{159.15}{8.854 \times 10^{-12}} \approx 1.798 \times 10^{13}\text{ V/(m}\cdot\text{s)}.$$
4. Magnetic field at $r = 0.060\text{ m}$:
$$B(0.060) = \frac{\mu_0 I r}{2\pi R^2} = \frac{(4\pi \times 10^{-7})(5.0)(0.060)}{2\pi(0.010)} = 6.0 \times 10^{-6}\text{ T} = 6.0\,\mu\text{T}.$$
Unit check: $(\text{C}^2/(\text{N}\cdot\text{m}^2))\cdot(\text{N}/(\text{C}\cdot\text{s})) = \text{C}/(\text{m}^2\cdot\text{s}) = \text{A/m}^2$, and $(\text{T}\cdot\text{m/A})\cdot\text{A}\cdot\text{m}/\text{m}^2 = \text{T}$.

## Limiting cases and validity

- **DC steady-state limit ($\partial\mathbf{E}/\partial t \to \mathbf{0}$):** $J_d \to 0$ and Ampere-Maxwell reduces exactly to magnetostatic Ampere's law.
- **High-frequency crossover in conductors:** In a material of conductivity $\sigma$ and permittivity $\varepsilon$ driven at angular frequency $\omega$, the ratio of displacement to conduction current is $|J_d/J_c| = \omega\varepsilon/\sigma$. Good metals have $\omega\varepsilon/\sigma \ll 1$ up to optical frequencies, whereas dielectrics satisfy $\omega\varepsilon/\sigma \gg 1$.

### Common mistake

Thinking displacement current is an actual stream of electrons jumping across the air gap between capacitor plates, or using $B = \mu_0 I/(2\pi r)$ instead of $B = \mu_0 I r/(2\pi R^2)$ at points $r < R$ inside the circular capacitor gap.

## Related concepts

This lesson builds on Ampere's circuital law and magnetostatic curl and Electric current density and charge continuity. It provides the foundation for Maxwell equations in differential form.
