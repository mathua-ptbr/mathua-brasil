# Poynting vector and electromagnetic energy balance

How does electrical energy travel from a power plant to a light bulb, or from the Sun to Earth across empty space? Not inside the copper electrons themselves—which drift at millimeters per second—but through the surrounding electric and magnetic fields! Poynting's theorem expresses local conservation of electromagnetic energy: the rate at which field energy stored inside a volume decreases equals the Joule work done on interior charges plus the net electromagnetic energy flux escaping through the boundary surface. That directional energy flux is given by the Poynting vector $\mathbf{S} = (\mathbf{E}\times\mathbf{B})/\mu_0$, which points perpendicular to both $\mathbf{E}$ and $\mathbf{B}$ along the flow of energy.

## Instantaneous Poynting energy flux magnitude

At any point in vacuum (or non-magnetic linear medium), the instantaneous electromagnetic power crossing a unit area perpendicular to energy flow is given by the Poynting vector
$$\mathbf{S} = \frac{1}{\mu_0}(\mathbf{E} \times \mathbf{B}) = \mathbf{E} \times \mathbf{H}.$$
When $\mathbf{E}$ and $\mathbf{B}$ are perpendicular (as in plane waves or outside a straight DC wire), its magnitude simplifies to $S = E B / \mu_0 = E H$, with direction given by the right-hand rule from $\mathbf{E}$ to $\mathbf{B}$.

## Time-averaged wave intensity and RMS field amplitude

For a sinusoidal plane electromagnetic wave in vacuum with electric field amplitude $E_0$ and magnetic amplitude $B_0 = E_0/c$, the time-averaged energy flux (irradiance or intensity $I = \langle S \rangle$) averages $\cos^2(kz - \omega t)$ to $\frac{1}{2}$:
$$I = \langle S \rangle = \frac{E_0 B_0}{2\mu_0} = \frac{E_0^2}{2\mu_0 c} = \frac{E_{\text{rms}}^2}{Z_0},$$
where $Z_0 = \mu_0 c = \sqrt{\mu_0/\varepsilon_0} \approx 376.73\,\Omega$ is the **impedance of free space** and $E_{\text{rms}} = E_0/\sqrt{2}$.

## Poynting energy inflow into a Joule-heating cylindrical resistor

Consider a uniform cylindrical wire of radius $a$, length $L$ and resistance $R$ carrying steady current $I$ under voltage $V = I R$. On its cylindrical surface, the axial electric field is $E = V/L$ and the azimuthal magnetic field is $B = \mu_0 I/(2\pi a)$. The Poynting vector $\mathbf{S} = (\mathbf{E}\times\mathbf{B})/\mu_0$ points radially *inward* into the wire with magnitude $S = E B/\mu_0 = V I/(2\pi a L)$. Multiplying by the wire's lateral surface area $2\pi a L$ gives total power flowing in from the surrounding fields:
$$P_{\text{in}} = S (2\pi a L) = V I = I^2 R,$$
matching the exact Joule heating rate!

## Definition

The Poynting vector $\mathbf{S} = \frac{1}{\mu_0}\mathbf{E}\times\mathbf{B}$ has SI unit watt per square meter ($\text{W/m}^2 = \text{J/(s}\cdot\text{m}^2)$, dimension $\text{M}\cdot\text{T}^{-3}$). Total electromagnetic energy density in vacuum is $u = u_E + u_B = \frac{1}{2}(\varepsilon_0 E^2 + B^2/\mu_0)$ ($\text{J/m}^3$). Poynting's theorem in differential and integral forms is
$$\frac{\partial u}{\partial t} + \nabla\cdot\mathbf{S} = -\mathbf{J}\cdot\mathbf{E}, \qquad -\frac{d}{dt}\int_{\mathcal{V}} u\,d\tau = \int_{\mathcal{V}} \mathbf{J}\cdot\mathbf{E}\,d\tau + \oint_{\partial\mathcal{V}} \mathbf{S}\cdot d\mathbf{A}.$$
Here $d\mathbf{A}$ points outward, so $\oint \mathbf{S}\cdot d\mathbf{A} > 0$ represents net power leaving volume $\mathcal{V}$.

## Derivation

Start from the rate of electromagnetic work per unit volume done on charges ($\mathbf{J}\cdot\mathbf{E}$); eliminate $\mathbf{J}$ using the Ampere-Maxwell law $\mathbf{J} = \frac{1}{\mu_0}(\nabla\times\mathbf{B}) - \varepsilon_0\,\partial\mathbf{E}/\partial t$:
$$\mathbf{J}\cdot\mathbf{E} = \frac{1}{\mu_0}\mathbf{E}\cdot(\nabla\times\mathbf{B}) - \varepsilon_0 \mathbf{E}\cdot\frac{\partial\mathbf{E}}{\partial t}.$$
Apply the vector identity $\nabla\cdot(\mathbf{E}\times\mathbf{B}) = \mathbf{B}\cdot(\nabla\times\mathbf{E}) - \mathbf{E}\cdot(\nabla\times\mathbf{B})$ and substitute Faraday's law $\nabla\times\mathbf{E} = -\partial\mathbf{B}/\partial t$:
$$\mathbf{J}\cdot\mathbf{E} = -\frac{1}{\mu_0}\nabla\cdot(\mathbf{E}\times\mathbf{B}) - \frac{1}{\mu_0}\mathbf{B}\cdot\frac{\partial\mathbf{B}}{\partial t} - \varepsilon_0\mathbf{E}\cdot\frac{\partial\mathbf{E}}{\partial t} = -\nabla\cdot\mathbf{S} - \frac{\partial}{\partial t}\left(\frac{1}{2}\varepsilon_0 E^2 + \frac{1}{2\mu_0}B^2\right).$$
Rearranging gives $\partial u/\partial t + \nabla\cdot\mathbf{S} = -\mathbf{J}\cdot\mathbf{E}$, and integrating over volume $\mathcal{V}$ via the divergence theorem completes the proof.

## Worked example

A laser beam in vacuum has peak electric field amplitude $E_0 = 600\text{ V/m}$ and cross-sectional area $A = 2.0\text{ mm}^2 = 2.0 \times 10^{-6}\text{ m}^2$. Using $Z_0 = \mu_0 c = 377\,\Omega$ (or $c = 3.0 \times 10^8\text{ m/s}$, $\mu_0 = 4\pi \times 10^{-7}\text{ H/m}$), compute the peak magnetic field $B_0$, the average intensity $I$ and total laser power $P$.

1. Peak magnetic field: $B_0 = E_0 / c = 600 / (3.0 \times 10^8) = 2.0 \times 10^{-6}\text{ T} = 2.0\,\mu\text{T}$.
2. Time-averaged intensity:
$$I = \frac{E_0^2}{2 Z_0} = \frac{600^2}{2(376.73)} = \frac{360000}{753.46} \approx 477.8\text{ W/m}^2.$$
3. Total beam power: $P = I A = (477.8\text{ W/m}^2)(2.0 \times 10^{-6}\text{ m}^2) = 9.56 \times 10^{-4}\text{ W} = 0.956\text{ mW}$.
Unit check: $(\text{V/m})^2 / (\text{V/A}) = \text{V}\cdot\text{A/m}^2 = \text{W/m}^2$, and $(\text{W/m}^2)\cdot\text{m}^2 = \text{W}$.

## Limiting cases and validity

- **Static crossed fields ($\partial u/\partial t = 0, \mathbf{J} = \mathbf{0}$):** A stationary magnet next to a charged sphere produces nonzero $\mathbf{S} = (\mathbf{E}\times\mathbf{B})/\mu_0$ circulating in closed loops ($\nabla\cdot\mathbf{S} = 0$), delivering zero net power into any closed volume.
- **Dispersive and lossy media:** In materials with frequency-dependent $\varepsilon(\omega)$, $\frac{1}{2}\varepsilon E^2$ must be modified to include material dispersion energy, whereas $\mathbf{S} = \mathbf{E}\times\mathbf{H}$ still tracks instantaneous surface energy flux.

### Common mistake

Forgetting the factor of $\frac{1}{2}$ when converting peak field amplitude $E_0$ to average intensity ($I = E_0^2/(2 Z_0)$ versus $E_{\text{rms}}^2/Z_0$), or assuming electrical energy flows lengthwise *inside* the copper wire rather than entering radially through the wire surface from the exterior Poynting field.

## Related concepts

This lesson builds on Maxwell equations in differential form, Electrostatic potential energy and field energy density and Self-inductance and magnetic field energy. It provides the foundation for Electromagnetic momentum and Maxwell stress tensor and Electric dipole radiation and Larmor formula.
