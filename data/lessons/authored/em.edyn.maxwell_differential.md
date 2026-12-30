# Maxwell equations in differential form

The four differential Maxwell equations compress the entirety of classical electricity, magnetism and optics into four local partial differential relations satisfied at every point $(\mathbf{r}, t)$ in spacetime. Two divergence equations fix the sources of $\mathbf{E}$ and $\mathbf{B}$ locally, while two curl equations couple spatial circulation of each field to the time variation of the other. Together with the Lorentz force law $\mathbf{F} = q(\mathbf{E} + \mathbf{v}\times\mathbf{B})$, they govern every classical electromagnetic phenomenon from atomic polarizability and microchips to radio broadcasting and relativistic astrophysics, remaining exact down to scales where quantum electrodynamics takes over.

## Local charge density and solenoidality from divergence equations

The two divergence equations of Maxwell's system in vacuum are
$$\nabla \cdot \mathbf{E} = \frac{\rho}{\varepsilon_0}, \qquad \nabla \cdot \mathbf{B} = 0.$$
Gauss's law maps the local outward spread of $\mathbf{E}$ directly to volume charge density $\rho$. Gauss's law for magnetism forbids magnetic monopoles: any physically valid magnetic field $\mathbf{B}(x, y, z, t)$ must satisfy $\partial B_x/\partial x + \partial B_y/\partial y + \partial B_z/\partial z = 0$ identically everywhere.

## Faraday curl linking spatial E variation to time-varying B

Faraday's law in differential form couples the spatial curl of the electric field to the negative time derivative of the magnetic field:
$$\nabla \times \mathbf{E} = -\frac{\partial \mathbf{B}}{\partial t}.$$
For a transverse wave or ramping field such as $\mathbf{E} = E_y(x, t)\hat{\mathbf{y}}$, the curl reduces to $(\partial E_y/\partial x)\hat{\mathbf{z}} = -\partial B_z/\partial t\,\hat{\mathbf{z}}$, tightly locking spatial gradients of $\mathbf{E}$ to temporal changes in $\mathbf{B}$.

## Ampere-Maxwell curl combining conduction and displacement currents

The Ampere-Maxwell law couples the spatial curl of $\mathbf{B}$ to both conduction current density $\mathbf{J}$ and vacuum displacement current density $\varepsilon_0\,\partial\mathbf{E}/\partial t$:
$$\nabla \times \mathbf{B} = \mu_0 \mathbf{J} + \mu_0 \varepsilon_0 \frac{\partial \mathbf{E}}{\partial t}.$$
Notice the constant $\mu_0\varepsilon_0 = 1/c^2$, where $c \approx 2.998 \times 10^8\text{ m/s}$ is the vacuum speed of light. In source-free space ($\rho = 0, \mathbf{J} = \mathbf{0}$), the two curl equations are completely symmetric up to the minus sign and factor $1/c^2$.

## Definition

In SI units, the differential Maxwell equations in vacuum are:
1. $\nabla\cdot\mathbf{E} = \rho/\varepsilon_0$ (units $\text{V/m}^2$)
2. $\nabla\cdot\mathbf{B} = 0$ (units $\text{T/m}$)
3. $\nabla\times\mathbf{E} = -\partial\mathbf{B}/\partial t$ (units $\text{V/m}^2 = \text{T/s}$)
4. $\nabla\times\mathbf{B} = \mu_0\mathbf{J} + \mu_0\varepsilon_0\,\partial\mathbf{E}/\partial t$ (units $\text{T/m}$)
where $\mathbf{E}$ is in $\text{V/m}$, $\mathbf{B}$ in $\text{T}$, $\rho$ in $\text{C/m}^3$, $\mathbf{J}$ in $\text{A/m}^2$, $\varepsilon_0 = 8.854 \times 10^{-12}\text{ F/m}$ and $\mu_0 = 4\pi \times 10^{-7}\text{ H/m}$. Coordinates follow a right-handed Cartesian frame.

## Derivation

The differential system is internally self-consistent and automatically enforces two fundamental conservation laws:
1. **Magnetic divergence preservation:** Taking the divergence of Faraday's law gives $\frac{\partial}{\partial t}(\nabla\cdot\mathbf{B}) = -\nabla\cdot(\nabla\times\mathbf{E}) \equiv 0$. Thus if $\nabla\cdot\mathbf{B} = 0$ initially everywhere, Faraday's law guarantees $\nabla\cdot\mathbf{B} = 0$ for all future times.
2. **Charge conservation:** Taking the divergence of Ampere-Maxwell gives $0 = \nabla\cdot(\nabla\times\mathbf{B}) = \mu_0\nabla\cdot\mathbf{J} + \mu_0\varepsilon_0\frac{\partial}{\partial t}(\nabla\cdot\mathbf{E})$. Substituting $\nabla\cdot\mathbf{E} = \rho/\varepsilon_0$ immediately recovers the continuity equation $\nabla\cdot\mathbf{J} + \partial\rho/\partial t = 0$.

## Worked example

Consider the candidate fields $\mathbf{E}(x, t) = 60 x t\,\hat{\mathbf{y}}\text{ V/m}$ and $\mathbf{B}(x, y, z, t) = \bigl(a x\,\hat{\mathbf{x}} + 4 y\,\hat{\mathbf{y}} + B_z(t)\,\hat{\mathbf{z}}\bigr)\text{ T}$ (coordinates in meters, $t$ in seconds). Determine the constant $a$ required by $\nabla\cdot\mathbf{B} = 0$ and find $\partial B_z/\partial t$ from Faraday's law.

1. Enforce $\nabla\cdot\mathbf{B} = 0$:
$$\frac{\partial(a x)}{\partial x} + \frac{\partial(4y)}{\partial y} + \frac{\partial B_z(t)}{\partial z} = a + 4 + 0 = 0 \implies a = -4\text{ T/m}.$$
2. Compute $\nabla\times\mathbf{E}$ for $\mathbf{E} = (0, 60 x t, 0)$:
$$(\nabla\times\mathbf{E})_z = \frac{\partial E_y}{\partial x} - \frac{\partial E_x}{\partial y} = 60 t\text{ V/m}^2.$$
3. Apply Faraday's law $\partial B_z/\partial t = -(\nabla\times\mathbf{E})_z = -60 t\text{ T/s}$.
At $t = 2.0\text{ s}$, $\partial B_z/\partial t = -120\text{ T/s}$.
Unit check: $\text{V/m}^2 = (\text{Wb/s})/\text{m}^2 = \text{T/s}$.

## Limiting cases and validity

- **Static decoupling ($\partial/\partial t = 0$):** Setting all time derivatives to zero completely decouples electrostatics ($\nabla\cdot\mathbf{E} = \rho/\varepsilon_0, \nabla\times\mathbf{E} = \mathbf{0}$) from magnetostatics ($\nabla\cdot\mathbf{B} = 0, \nabla\times\mathbf{B} = \mu_0\mathbf{J}$).
- **Quantum electrodynamics (QED) boundary:** At extreme fields near the Schwinger limit ($E_S \sim 10^{18}\text{ V/m}$) or single-photon intensities, vacuum polarization and quantization replace classical continuous fields $\mathbf{E}, \mathbf{B}$.

### Common mistake

Treating $\mathbf{E}$ and $\mathbf{B}$ as independent functions that can be chosen arbitrarily—every physical electromagnetic field must simultaneously satisfy all four coupled differential equations, including $\nabla\cdot\mathbf{B} = 0$ and the exact sign of $-\partial\mathbf{B}/\partial t$.

## Related concepts

This lesson builds on Gauss's law for electric flux, Faraday's law of electromagnetic induction and Maxwell's displacement current. It provides the foundation for Maxwell equations in integral form and media, Poynting vector and electromagnetic energy balance, Electrodynamic potentials and Lorenz gauge and Electromagnetic wave equation in vacuum.
