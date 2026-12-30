# Electromagnetic momentum and Maxwell stress tensor

Electromagnetic fields carry not only energy but also linear momentum and angular momentum. Whenever light strikes a surface, it transfers momentum and exerts measurable radiation pressure—pushing comet tails away from the Sun, levitating microscopic beads in optical tweezers and propelling solar sails. Even in static systems, Newton's third law can appear temporarily violated between two moving charges unless the momentum stored directly inside the electromagnetic field is included in the total momentum budget. The Maxwell stress tensor $\mathbf{T}$ quantifies the flux of electromagnetic momentum across surfaces, expressing total electromagnetic force on a body purely as a surface integral around it.

## Electromagnetic momentum density and radiation flux

In vacuum, the electromagnetic linear momentum density $\mathbf{g}$ (momentum per unit volume) is strictly proportional to the Poynting vector $\mathbf{S}$:
$$\mathbf{g} = \frac{\mathbf{S}}{c^2} = \varepsilon_0 (\mathbf{E} \times \mathbf{B}).$$
Because $c^2 = 1/(\mu_0\varepsilon_0) \approx 9 \times 10^{16}\text{ m}^2/\text{s}^2$ is huge, macroscopic fields carry very modest linear momentum compared to their energy, yet at optical and laser intensities that momentum produces dramatic accelerations on low-mass targets.

## Radiation pressure on absorbing and reflecting surfaces

A plane electromagnetic wave of average intensity $I = \langle S \rangle$ striking a flat surface at normal incidence delivers momentum flux $I/c$:
- **Perfect absorber:** all incident momentum is transferred to the surface, exerting radiation pressure
$$P_{\text{abs}} = \frac{I}{c}, \qquad F_{\text{abs}} = \frac{I A}{c} = \frac{P_{\text{beam}}}{c}.$$
- **Perfect mirror (reflector):** reversing the photon momentum doubles the impulse, exerting twice the radiation pressure
$$P_{\text{ref}} = \frac{2I}{c}, \qquad F_{\text{ref}} = \frac{2 I A}{c} = \frac{2 P_{\text{beam}}}{c}.$$

## Normal electromagnetic stress tensor pressure on a surface

The Maxwell stress tensor components are
$$T_{ij} = \varepsilon_0\left(E_i E_j - \frac{1}{2}\delta_{ij} E^2\right) + \frac{1}{\mu_0}\left(B_i B_j - \frac{1}{2}\delta_{ij} B^2\right).$$
Along the field direction ($\mathbf{E} = E\hat{\mathbf{z}}$), $T_{zz} = +\frac{1}{2}\varepsilon_0 E^2$ describes an outward tension (pulling a charged conductor surface outward at electrostatic pressure $\frac{1}{2}\varepsilon_0 E^2 = \sigma^2/(2\varepsilon_0)$). Perpendicular to a magnetic field ($\mathbf{B} = B\hat{\mathbf{x}}$), $-T_{zz} = +\frac{1}{2\mu_0} B^2$ describes an outward **magnetic pressure** pushing against solenoid walls or confining fusion plasma.

## Definition

Electromagnetic momentum density $\mathbf{g} = \varepsilon_0(\mathbf{E}\times\mathbf{B})$ has SI unit $\text{kg}/(\text{m}^2\cdot\text{s}) = \text{N}\cdot\text{s/m}^3$ (dimension $\text{M}\cdot\text{L}^{-2}\cdot\text{T}^{-1}$). The Maxwell stress tensor $T_{ij}$ has SI unit pascal ($\text{Pa} = \text{N/m}^2 = \text{J/m}^3$, dimension $\text{M}\cdot\text{L}^{-1}\cdot\text{T}^{-2}$). Sign convention: $T_{ij}$ equals the $i$-th component of force per unit area acting on a surface with outward normal along $+\hat{\mathbf{x}}_j$, so momentum conservation reads $\frac{d}{dt}(\mathbf{p}_{\text{mech}} + \mathbf{p}_{\text{field}}) = \oint_{\partial\mathcal{V}} \mathbf{T}\cdot d\mathbf{A}$.

## Derivation

Write the Lorentz force density $\mathbf{f} = \rho\mathbf{E} + \mathbf{J}\times\mathbf{B}$ and eliminate $\rho$ and $\mathbf{J}$ via Gauss's law and the Ampere-Maxwell law:
$$\mathbf{f} = \varepsilon_0(\nabla\cdot\mathbf{E})\mathbf{E} + \left(\frac{1}{\mu_0}\nabla\times\mathbf{B} - \varepsilon_0\frac{\partial\mathbf{E}}{\partial t}\right)\times\mathbf{B}.$$
Rewrite $-\varepsilon_0(\partial\mathbf{E}/\partial t)\times\mathbf{B} = -\varepsilon_0\frac{\partial}{\partial t}(\mathbf{E}\times\mathbf{B}) + \varepsilon_0\mathbf{E}\times(\partial\mathbf{B}/\partial t)$ and apply Faraday's law $\partial\mathbf{B}/\partial t = -\nabla\times\mathbf{E}$ together with $\nabla\cdot\mathbf{B} = 0$:
$$\mathbf{f} + \frac{\partial}{\partial t}\bigl(\varepsilon_0\mathbf{E}\times\mathbf{B}\bigr) = \varepsilon_0\bigl[(\nabla\cdot\mathbf{E})\mathbf{E} - \mathbf{E}\times(\nabla\times\mathbf{E})\bigr] + \frac{1}{\mu_0}\bigl[(\nabla\cdot\mathbf{B})\mathbf{B} - \mathbf{B}\times(\nabla\times\mathbf{B})\bigr] = \nabla\cdot\mathbf{T}.$$
Integrating over volume $\mathcal{V}$ gives $\frac{d\mathbf{p}_{\text{mech}}}{dt} + \frac{d\mathbf{p}_{\text{field}}}{dt} = \oint_{\partial\mathcal{V}} \mathbf{T}\cdot d\mathbf{A}$, proving total momentum conservation.

## Worked example

Sunlight at Earth's orbit has average intensity $I = 1350\text{ W/m}^2$. Find the radiation pressure $P_{\text{ref}}$ and total force $F_{\text{ref}}$ exerted on a flat perfectly reflecting solar sail of area $A = 400\text{ m}^2$ facing the Sun at normal incidence ($c = 3.0 \times 10^8\text{ m/s}$), plus the time-averaged momentum density $\langle g \rangle$ of the incident beam.

1. Incident momentum density:
$$\langle g \rangle = \frac{I}{c^2} = \frac{1350\text{ W/m}^2}{(3.0 \times 10^8\text{ m/s})^2} = 1.50 \times 10^{-14}\text{ kg/(m}^2\cdot\text{s)}.$$
2. Reflecting radiation pressure:
$$P_{\text{ref}} = \frac{2 I}{c} = \frac{2(1350\text{ W/m}^2)}{3.0 \times 10^8\text{ m/s}} = 9.0 \times 10^{-6}\text{ Pa} = 9.0\,\mu\text{Pa}.$$
3. Total thrust force: $F_{\text{ref}} = P_{\text{ref}} A = (9.0 \times 10^{-6}\text{ N/m}^2)(400\text{ m}^2) = 3.6 \times 10^{-3}\text{ N} = 3.6\text{ mN}$.
Unit check: $(\text{W/m}^2)/(\text{m/s}) = (\text{N}\cdot\text{m/s})/(\text{m}^3/\text{s}) = \text{N/m}^2 = \text{Pa}$.

## Limiting cases and validity

- **Oblique incidence ($\theta$ from surface normal):** Normal momentum transfer scales as $\cos^2\theta$ for a perfect reflector ($P_{\text{ref}}(\theta) = (2I/c)\cos^2\theta$), because both projected beam area and normal momentum component carry a factor of $\cos\theta$.
- **Partial reflectance ($0 < R < 1$):** For a surface reflecting fraction $R$ and absorbing fraction $1 - R$ at normal incidence, radiation pressure interpolates smoothly as $P = (1 + R)I/c$.

### Common mistake

Omitting the factor of 2 for a perfectly reflecting mirror compared with a black absorber, or computing electrostatic conductor surface pressure as $\varepsilon_0 E^2$ instead of $\frac{1}{2}\varepsilon_0 E^2$ (forgetting that the field averages to $\frac{1}{2}E_{\text{out}}$ across the thin surface charge layer).

## Related concepts

This lesson builds on Poynting vector and electromagnetic energy balance and Linear momentum and impulse. It connects classical electrodynamics directly to optical forces, plasma confinement and relativistic stress-energy conservation.
