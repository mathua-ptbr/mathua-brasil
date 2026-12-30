# Cauchy momentum equation

Newton's second law applied to a material volume of continuum yields the Cauchy momentum equation, which balances inertia against surface traction and body force. Written in differential form, it states that mass times acceleration equals the divergence of stress plus body force per volume. It is the common parent of the Euler equations for inviscid flow, the Navier-Stokes equations for Newtonian fluids and the Navier-Cauchy equations of elasticity.

## Material form of Cauchy momentum

For a continuum of density $\rho$, the Cauchy momentum equation reads
$$\rho\frac{D\mathbf{u}}{Dt} = \nabla\cdot\boldsymbol{\sigma} + \rho\mathbf{b}.$$
In one dimension with $\sigma_{xx} = -p$ and a body acceleration along x, this becomes $\rho a = -dp/dx + \rho b_x$. With water-like density $1000\text{ kg/m}^3$, body acceleration $9.81\text{ m/s}^2$ and pressure gradient $5000\text{ Pa/m}$ aiding motion? Taking $b = 9.81\text{ m/s}^2$ and $dp/dx = 5000\text{ Pa/m}$ opposing motion gives $a = 9.81 - 5.00 = 4.81\text{ m/s}^2$. The same equation holds for any constitutive stress by retaining the full divergence $\nabla\cdot\boldsymbol{\sigma}$.

## Control-volume momentum balance

Integrating Cauchy momentum over a control volume gives the momentum theorem: net force on the fluid equals the net outflow of momentum minus the net inflow plus accumulation. For steady incompressible flow through a nozzle with $\rho = 1000\text{ kg/m}^3$, $Q = 50\text{ L/s}$, inlet speed $2\text{ m/s}$ and outlet speed $6\text{ m/s}$, the axial force on the fluid is
$$F = \dot m(v_2 - v_1) = 1000(0.050)(6 - 2) = 200\text{ N}.$$
By Newton's third law the fluid exerts $200\text{ N}$ on the nozzle in the direction opposite to the acceleration. This control-volume form needs only inlet and outlet states, not the internal pressure distribution.

## Pressure-gradient acceleration in a conduit

In a horizontal conduit with negligible viscous and body forces, Cauchy momentum reduces to $\rho a = -dp/dx$. For a pressure drop $\Delta p = 100\text{ kPa}$ over a length $L = 10\text{ m}$ and density $\rho = 1000\text{ kg/m}^3$, the acceleration is
$$a = \frac{\Delta p}{\rho L} = \frac{100\times10^3}{1000\times 10} = 10.0\text{ m/s}^2.$$
The sign is positive in the direction of decreasing pressure. In a real viscous pipe a wall shear force opposes this pressure force, so the actual acceleration is lower and vanishes in fully developed flow where pressure drop balances wall shear.

## Definitions and governing equations

Let $V(t)$ be a material volume with boundary $\partial V(t)$ and outward normal $\mathbf{n}$. Conservation of linear momentum in integral form is $d/dt\int_V \rho\mathbf{u}\,dV = \int_{\partial V}\boldsymbol{\sigma}\mathbf{n}\,dA + \int_V\rho\mathbf{b}\,dV$, where $\boldsymbol{\sigma}$ is the Cauchy stress tensor and $\mathbf{b}$ body force per mass. Applying the Reynolds transport theorem to the left side and the divergence theorem to the surface traction gives $\int_V[\partial_t(\rho\mathbf{u}) + \nabla\cdot(\rho\mathbf{u}\otimes\mathbf{u})]\,dV = \int_V[\nabla\cdot\boldsymbol{\sigma} + \rho\mathbf{b}]\,dV$. Expanding the flux term and using mass continuity reduces the local equation to $\rho D\mathbf{u}/Dt = \nabla\cdot\boldsymbol{\sigma} + \rho\mathbf{b}$. In components $\rho(\partial_t u_i + u_j\partial_j u_i) = \partial_j\sigma_{ij} + \rho b_i$.

## Derivation

Start with the material volume balance and use Reynolds transport to move the left derivative inside a fixed control volume. The momentum flux term $\nabla\cdot(\rho\mathbf{u}\otimes\mathbf{u}) = \mathbf{u}\nabla\cdot(\rho\mathbf{u}) + \rho(\mathbf{u}\cdot\nabla)\mathbf{u}$. The continuity equation makes the first part equal to $-\mathbf{u}\partial_t\rho$, so the sum with $\partial_t(\rho\mathbf{u})$ is $\rho(\partial_t\mathbf{u} + (\mathbf{u}\cdot\nabla)\mathbf{u}) = \rho D\mathbf{u}/Dt$. On the right, the traction integral becomes $\int\nabla\cdot\boldsymbol{\sigma}\,dV$ componentwise via $\partial_j\sigma_{ij}$. Dividing by the arbitrary volume gives the differential Cauchy momentum equation. When stress is isotropic pressure $\sigma_{ij} = -p\delta_{ij}$, its divergence is $-\nabla p$. For steady control-volume flow, integrating over a streamtube gives $\sum \dot m_{\mathrm{out}}\mathbf{u}_{\mathrm{out}} - \sum \dot m_{\mathrm{in}}\mathbf{u}_{\mathrm{in}} = \mathbf{F}$.

## Worked example

Water of density $1000\text{ kg/m}^3$ flows steadily at $50\text{ L/s}$ through a nozzle that accelerates it from $2\text{ m/s}$ to $6\text{ m/s}$. Find the force on the fluid and on the nozzle. Then find acceleration in a horizontal pipe with a $100\text{ kPa}$ pressure drop over $10\text{ m}$.
1. Mass flow: $\dot m = \rho Q = 1000(0.050) = 50\text{ kg/s}$.
2. Momentum change: $\dot m(v_2 - v_1) = 50(6 - 2) = 200\text{ N}$ on the fluid in the flow direction.
3. Reaction: the fluid pushes the nozzle with $200\text{ N}$ opposite to flow.
4. Pressure acceleration: $a = \Delta p/(\rho L) = (100\times10^3)/(1000 \times 10) = 10.0\text{ m/s}^2$.
The nozzle result assumes steady incompressible flow with negligible external body force.

## Counterexample

A student computes the force on a pipe bend by multiplying the pressure drop by the pipe cross-sectional area and ignoring momentum flux. For a symmetric $180^\circ$ bend the pressure term alone misses the large momentum change $\dot m(v_{\mathrm{out}} - v_{\mathrm{in}})$ in the axial direction, and the pressure force on the bend has two symmetric components that add to the reaction. Both pressure and momentum flux must be included. A second counterexample is using $F = ma$ with mass inside the control volume for steady flow; the fluid mass inside is constant, yet the force is nonzero because momentum flows across the boundary.

## Common mistake

Forgetting the sign convention of body force and pressure gradient is the most common error: $-\nabla p$ points from high to low pressure while gravity points downward. In control-volume problems, using volumetric flow instead of mass flow omits density, and forgetting that the force calculated on the fluid is opposite to the force on the solid boundary reverses the answer.

## Related concepts

This lesson builds on Cauchy stress tensor and Linear momentum and conservation. It provides the foundation for the Euler equations, the Navier-Stokes equations and the Navier-Cauchy equations of elastodynamics.
