# Faraday's law of electromagnetic induction

Static magnetic fields never generate electric currents on their own, yet whenever the magnetic flux threading a conducting loop changes in time—whether because the field strengthens, weakens, rotates or the loop moves—an electromotive force drives current around the circuit. Faraday's law reveals something even deeper than circuit induction: a time-varying magnetic field creates a curling, non-conservative electric field throughout surrounding space, even in vacuum with no wire present. This coupling of time-varying magnetism to space-varying electricity powers electrical generators, transformers, induction cooktops and the propagation of light itself.

## Magnetic flux through an oriented coil

For a flat planar loop of area $A$ with unit normal $\hat{\mathbf{n}}$ in a uniform magnetic field $\mathbf{B}$, the magnetic flux through one turn is
$$\Phi_B = \int_S \mathbf{B}\cdot d\mathbf{A} = B A \cos\theta,$$
where $\theta$ is the angle between $\mathbf{B}$ and $\hat{\mathbf{n}}$. For a tightly wound coil of $N$ identical turns, the total flux linkage is $\Lambda_B = N \Phi_B$.

## Induced EMF from a time-varying magnetic field

Faraday's law states that the induced electromotive force around a closed circuit of $N$ turns equals the negative time rate of change of total magnetic flux linkage:
$$\mathcal{E} = \oint_C \mathbf{E}\cdot d\mathbf{l} = -N \frac{d\Phi_B}{dt}.$$
When a flat coil of area $A$ sits at fixed angle $\theta$ in a uniformly changing field $B(t)$, this reduces to $\mathcal{E} = -N A \cos\theta\,(dB/dt)$. The minus sign encodes Lenz's law: the induced current opposes the change in flux.

## Induced non-conservative electric field around a changing solenoid

Inside an infinitely long cylindrical solenoid of radius $R$ whose uniform axial magnetic field ramps at constant rate $dB/dt$, cylindrical symmetry forces the induced electric field $\mathbf{E}$ to form concentric circles around the axis. Applying $\oint \mathbf{E}\cdot d\mathbf{l} = -d\Phi_B/dt$ to circles of radius $r$ gives
$$E_\phi(r) = -\frac{r}{2}\frac{dB}{dt} \quad (r \le R), \qquad E_\phi(r) = -\frac{R^2}{2r}\frac{dB}{dt} \quad (r > R).$$
Notice that outside the solenoid ($r > R$), $\mathbf{B} = \mathbf{0}$ locally, yet the induced electric field is strictly nonzero!

## Definition

Magnetic flux $\Phi_B = \int_S \mathbf{B}\cdot d\mathbf{A}$ has SI unit weber ($\text{Wb} = \text{T}\cdot\text{m}^2 = \text{V}\cdot\text{s}$, dimension $\text{M}\cdot\text{L}^2\cdot\text{T}^{-2}\cdot\text{I}^{-1}$). Electromotive force $\mathcal{E}$ has SI unit volt ($\text{V} = \text{Wb/s}$). Orientation follows the right-hand rule: curling the right-hand fingers along the chosen loop direction $d\mathbf{l}$ defines the positive surface normal $\hat{\mathbf{n}}$; a positive $\mathcal{E}$ drives current along $d\mathbf{l}$. In differential form, Faraday's law is $\nabla \times \mathbf{E} = -\partial\mathbf{B}/\partial t$.

## Derivation

Start from the integral law $\oint_C \mathbf{E}\cdot d\mathbf{l} = -\frac{d}{dt}\int_S \mathbf{B}\cdot d\mathbf{A}$ for a stationary closed contour $C = \partial S$. Because $S$ does not move in time, the time derivative passes inside the surface integral as a partial derivative:
$$\oint_C \mathbf{E}\cdot d\mathbf{l} = -\int_S \frac{\partial \mathbf{B}}{\partial t}\cdot d\mathbf{A}.$$
Applying Stokes' theorem $\oint_C \mathbf{E}\cdot d\mathbf{l} = \int_S (\nabla\times\mathbf{E})\cdot d\mathbf{A}$ gives
$$\int_S \left(\nabla\times\mathbf{E} + \frac{\partial\mathbf{B}}{\partial t}\right)\cdot d\mathbf{A} = 0.$$
Because $S$ is arbitrary, the local differential form $\nabla\times\mathbf{E} = -\partial\mathbf{B}/\partial t$ must hold everywhere. Unlike electrostatics ($\nabla\times\mathbf{E} = \mathbf{0}$), a changing magnetic field makes $\mathbf{E}$ non-conservative, so no single-valued scalar potential $V$ can describe the induced loop voltage.

## Worked example

A circular coil of $N = 50$ turns and radius $R = 0.20\text{ m}$ sits perpendicular ($\theta = 0^\circ$) to a uniform magnetic field that increases linearly from $B_1 = 0.15\text{ T}$ to $B_2 = 0.65\text{ T}$ in $\Delta t = 0.25\text{ s}$. Find the magnitude of the induced EMF $|\mathcal{E}|$ and the induced electric field magnitude $E$ along the wire loop.

1. Rate of field change: $dB/dt = (0.65 - 0.15)/0.25 = 2.0\text{ T/s}$.
2. Area of one turn: $A = \pi R^2 = \pi(0.20)^2 = 0.04\pi \approx 0.12566\text{ m}^2$.
3. Induced EMF magnitude:
$$|\mathcal{E}| = N A \left|\frac{dB}{dt}\right| = (50)(0.04\pi\text{ m}^2)(2.0\text{ T/s}) = 4\pi \approx 12.57\text{ V}.$$
4. Tangential induced electric field along the wire ($E \cdot 2\pi R = |\mathcal{E}|/N$):
$$E = \frac{R}{2}\left|\frac{dB}{dt}\right| = \frac{0.20\text{ m}}{2}(2.0\text{ T/s}) = 0.20\text{ V/m}.$$
Unit check: $\text{m}^2\cdot(\text{T/s}) = \text{Wb/s} = \text{V}$, and $\text{m}\cdot(\text{T/s}) = \text{V/m}$.

## Limiting cases and validity

- **Static limit ($\partial\mathbf{B}/\partial t \to \mathbf{0}$):** $\nabla\times\mathbf{E} = \mathbf{0}$ and $\mathcal{E} = 0$, recovering conservative electrostatics and standard Kirchhoff loop rules.
- **High-frequency eddy-current limit:** In thick conductors at high frequency, induced currents create secondary magnetic fields opposing the applied flux change, restricting flux penetration to the skin depth $\delta$.

### Common mistake

Thinking that a huge *constant* magnetic flux generates a large induced EMF (only the *rate of change* $d\Phi_B/dt$ induces EMF), or assigning a unique scalar potential difference between two points on a loop enclosing changing magnetic flux when two voltmeters routed on opposite sides of the solenoid actually read different voltages.

## Related concepts

This lesson builds on Ampere's circuital law and magnetostatic curl and The curl of a planar field. It provides the foundation for Lenz's law and motional EMF, Self-inductance and magnetic field energy and Maxwell equations in differential form.
