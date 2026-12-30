# Continuum internal energy and viscous dissipation

The first law of thermodynamics applied to a material volume gives the continuum energy equation. Mechanical work by stress, heat conduction and internal energy change are balanced locally, and the irreversible part of the stress work converts kinetic energy into internal energy at the viscous dissipation rate. For Newtonian fluids, dissipation is proportional to viscosity and the square of velocity gradients, and it raises temperature whenever heat cannot escape.

## Internal energy balance with heat and work

For a continuum the local internal energy equation is
$$\rho\frac{De}{Dt} = \boldsymbol{\sigma}:\nabla\mathbf{u} - \nabla\cdot\mathbf{q} + \rho r,$$
where $e$ is specific internal energy, $\mathbf{q}$ heat flux and $r$ body heating per mass. The stress power splits into reversible pressure work and irreversible viscous dissipation $\Phi = \boldsymbol{\tau}:\nabla\mathbf{u}$. For incompressible simple shear with velocity gradient $\partial u/\partial y = \dot\gamma$, $\Phi = \mu\dot\gamma^2$. With viscosity $500\text{ mPa s}$ and shear rate $100\text{ s}^{-1}$, $\Phi = 0.5(100)^2 = 5000\text{ W/m}^3$. The units are energy per volume per time.

## Hydraulic power and pump efficiency

For steady incompressible flow through a pump that raises pressure head by $H$, the useful hydraulic power is $P_{\mathrm{hyd}} = \rho g Q H$. The shaft power input is larger when pump efficiency $\eta < 1$, so $P_{\mathrm{shaft}} = \rho g Q H/\eta$. With water density $1000\text{ kg/m}^3$, $Q = 20\text{ L/s} = 0.020\text{ m}^3/\text{s}$, $H = 10\text{ m}$ and $\eta = 0.80$,
$$P_{\mathrm{shaft}} = \frac{1000 \times 9.81 \times 0.020 \times 10}{0.80} = 2452.5\text{ W}.$$
The remaining $490.5\text{ W}$ is lost to irreversibility and heating in the pump and motor.

## Viscous dissipation in pipe flow

In fully developed laminar flow through a circular pipe of radius $R$ driven by pressure gradient $G = -dp/dx$, the Hagen-Poiseuille flow rate is $Q = \pi R^4 G/(8\mu)$. Multiplying pressure drop per length by flow rate gives dissipation per unit length:
$$\mathcal{D}' = QG = \frac{\pi R^4 G^2}{8\mu}.$$
For a pipe of radius $50\text{ mm}$, pressure gradient $1000\text{ Pa/m}$ and viscosity $1\text{ mPa s}$, the dissipation rate per unit length is $\pi(0.05)^4(1000)^2/(8\times10^{-3}) = 2.45\times10^4\text{ W/m}$. In laminar flow the dissipation grows with the fourth power of radius and the square of pressure gradient.

## Definitions and governing equations

Let $e$ be specific internal energy, $\mathbf{u}$ velocity, $\boldsymbol{\sigma}$ Cauchy stress, $\mathbf{q}$ heat flux and $r$ specific body heating. Conservation of total energy for a material volume gives $\rho D(e + \frac{1}{2}|\mathbf{u}|^2)/Dt = \nabla\cdot(\boldsymbol{\sigma}\mathbf{u}) - \nabla\cdot\mathbf{q} + \rho\mathbf{b}\cdot\mathbf{u} + \rho r$. Dotting Cauchy momentum with $\mathbf{u}$ and subtracting produces the mechanical energy balance $\rho D(\frac{1}{2}|\mathbf{u}|^2)/Dt = \mathbf{u}\cdot(\nabla\cdot\boldsymbol{\sigma}) + \rho\mathbf{b}\cdot\mathbf{u}$. The difference is the internal energy equation $\rho De/Dt = \boldsymbol{\sigma}:\nabla\mathbf{u} - \nabla\cdot\mathbf{q} + \rho r$. Decomposing $\boldsymbol{\sigma} = -p\mathbf{I} + \boldsymbol{\tau}$ gives $\boldsymbol{\sigma}:\nabla\mathbf{u} = -p\nabla\cdot\mathbf{u} + \boldsymbol{\tau}:\nabla\mathbf{u}$. For an incompressible Newtonian fluid $\boldsymbol{\tau} = 2\mu\mathbf{D}$ and $\boldsymbol{\tau}:\nabla\mathbf{u} = 2\mu\mathbf{D}:\mathbf{D} = \Phi \ge 0$, the viscous dissipation function.

## Derivation

Take the dot product of Cauchy momentum with velocity and integrate over a material volume. The kinetic energy theorem identifies the work of surface traction and body forces as the rate of change of kinetic energy plus viscous loss. Subtract this mechanical balance from total energy conservation to isolate internal energy. The stress power $\boldsymbol{\sigma}:\nabla\mathbf{u} = \sigma_{ij}\partial_j u_i$ expand into pressure part $-p\partial_i u_i$ and deviatoric part $\tau_{ij}\partial_j u_i$. For symmetric $\boldsymbol{\tau} = 2\mu\mathbf{D}$ and antisymmetric velocity gradient part $\mathbf{\Omega}$, the contraction $\mathbf{D}:\mathbf{\Omega} = 0$, so $\boldsymbol{\tau}:\nabla\mathbf{u} = 2\mu\mathbf{D}:\mathbf{D}$. In simple shear $D_{xy} = \dot\gamma/2$, hence $2\mu(D_{ij}D_{ij}) = 2\mu(2(\dot\gamma/2)^2) = \mu\dot\gamma^2$. For pipe flow, $Q = \pi R^4 G/(8\mu)$ follows from integrating the parabolic velocity profile; multiplying by the pressure force per length $G$ gives the dissipation per unit length $QG$, and substitution yields $\pi R^4 G^2/(8\mu)$.

## Worked example

Water flows through a pump at $20\text{ L/s}$, density $1000\text{ kg/m}^3$, against a $10\text{ m}$ head with $80\%$ efficiency. Find shaft power, plus shear dissipation for $\mu = 500\text{ mPa s}$ at $\dot\gamma = 100\text{ s}^{-1}$ and pipe dissipation for $R = 50\text{ mm}$, $G = 1000\text{ Pa/m}$, $\mu = 1\text{ mPa s}$.
1. Shaft power: $P = \rho g Q H/\eta = (1000)(9.81)(0.020)(10)/0.80 = 2452.5\text{ W}$.
2. Shear dissipation: $\Phi = \mu\dot\gamma^2 = 0.5(100)^2 = 5000\text{ W/m}^3$.
3. Pipe flow rate: $Q = \pi(0.05)^4(1000)/(8\times10^{-3}) = 0.0245\text{ m}^3/\text{s}$.
4. Pipe dissipation per length: $QG = 0.0245 \times 1000 = 24.5\text{ kW/m}$.
The pump result includes density because the power is mass flow times gravitational head; missing density would give a value in litres per second times head under different units.

## Counterexample

A student claims that viscous dissipation can be negative in a flow with strong shear because some velocity gradients are negative. For any admissible Newtonian fluid the dissipation function is $\Phi = 2\mu D_{ij}D_{ij} \ge 0$, a sum of squares divided by positive viscosity; negative gradients enter squared. Another counterexample to momentum-only reasoning is adiabatic compression of an ideal gas: mechanical work raises internal energy even with no heat transfer, so the energy equation cannot be replaced by a temperature-only balance without the pressure work term.

## Common mistake

A common mistake is to identify total mechanical energy as conserved in viscous flow; viscosity converts mechanical energy to internal energy, so mechanical energy decreases while total energy is conserved. Another error is to omit density from pump power or to use gauge pressure as an absolute thermodynamic pressure in the internal energy equation. When computing dissipation, dropping the factor of two in $2\mu\mathbf{D}:\mathbf{D}$ gives half the correct heating rate.

## Related concepts

This lesson builds on Cauchy momentum equation and The first law of thermodynamics. It provides the foundation for the Navier-Stokes equations, thermal transport in fluids and the energy equation of compressible gas dynamics.
