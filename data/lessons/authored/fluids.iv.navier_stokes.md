# Newtonian fluids and the Navier-Stokes equations

For a Newtonian fluid, viscous stress is linearly proportional to the rate-of-strain tensor: $\boldsymbol{\tau} = 2\mu\mathbf{D}$ plus a bulk viscosity term for compressible flow. Substituting this into Cauchy momentum yields the Navier-Stokes equations, which balance inertia, pressure gradient, viscous diffusion and body force. The equations contain two transport coefficients, dynamic viscosity $\mu$ and density $\rho$, whose ratio is the kinematic viscosity $\nu$ governing momentum diffusion. Exact solutions and scaling arguments build directly on this balance.

## Momentum equation for Newtonian flow

For incompressible Newtonian flow, the Navier-Stokes momentum equation is
$$\rho\frac{D\mathbf{u}}{Dt} = -\nabla p + \mu\nabla^2\mathbf{u} + \rho\mathbf{g}.$$
In a one-dimensional shear flow, the x component is $a_x = -(1/\rho)dp/dx + (\mu/\rho)d^2u/dy^2$. With $\rho = 1000\text{ kg/m}^3$, $dp/dx = 1000\text{ Pa/m}$, $\mu = 1.0\text{ Pa s}$ and $d^2u/dy^2 = 2000\text{ m}^{-1}\text{s}^{-1}$, $a_x = -1.0 + 1.0(2000)/1000 = 1.0\text{ m/s}^2$. Pressure gradient and viscous diffusion can act in the same or opposite directions depending on signs; the equation says acceleration is their density-weighted net.

## Dynamic and kinematic viscosity

Dynamic viscosity $\mu$ has units of Pa s, while kinematic viscosity $\nu = \mu/\rho$ has units of m²/s and measures momentum diffusivity. A liquid with dynamic viscosity $5\text{ mPa s} = 5\times10^{-3}\text{ Pa s}$ and density $1000\text{ kg/m}^3$ has
$$\nu = \frac{5\times10^{-3}}{1000} = 5.00\times10^{-6}\text{ m}^2/\text{s} = 5.00\text{ mm}^2/\text{s}.$$
Water near room temperature has $\nu \approx 1\text{ mm}^2/\text{s}$, air has $\nu \approx 15\text{ mm}^2/\text{s}$ despite much smaller dynamic viscosity, because air's density is about one thousand times smaller. Kinematic viscosity appears in the Reynolds number and in vorticity diffusion.

## Viscosity from shear stress and shear rate

For Newtonian simple shear, $\tau = \mu\dot\gamma$, so $\mu = \tau/\dot\gamma$ and $\nu = \tau/(\rho\dot\gamma)$. If a fluid of density $800\text{ kg/m}^3$ carries shear stress $2.0\text{ Pa}$ at shear rate $500\text{ s}^{-1}$, its dynamic viscosity is $\mu = 2.0/500 = 4.00\times10^{-3}\text{ Pa s}$, and its kinematic viscosity is
$$\nu = \frac{4.00\times10^{-3}}{800} = 5.00\times10^{-6}\text{ m}^2/\text{s} = 5.00\text{ mm}^2/\text{s}.$$
The linear relation between stress and shear rate is the defining property of a Newtonian fluid; non-Newtonian fluids have apparent viscosity that depends on shear rate or time. The relation assumes laminar steady shear with temperature held constant.

## Definitions and governing equations

For a compressible Newtonian fluid, the viscous stress is $\tau_{ij} = \mu(\partial_i u_j + \partial_j u_i - \frac{2}{3}\delta_{ij}\partial_k u_k) + \zeta\delta_{ij}\partial_k u_k$, where $\mu$ is dynamic shear viscosity and $\zeta$ is bulk viscosity. For incompressible flow $\partial_k u_k = 0$ and the stress simplifies to $2\mu D_{ij}$. Substituting into Cauchy momentum $\rho Du_i/Dt = \partial_j\sigma_{ij} + \rho b_i$ with $\sigma_{ij} = -p\delta_{ij} + \tau_{ij}$ and constant $\mu$ gives the incompressible Navier-Stokes equation $\rho D\mathbf{u}/Dt = -\nabla p + \mu\nabla^2\mathbf{u} + \rho\mathbf{b}$. Momentum diffusivity is $\nu = \mu/\rho$, so dividing by density gives $D\mathbf{u}/Dt = -(1/\rho)\nabla p + \nu\nabla^2\mathbf{u} + \mathbf{b}$. The nonlinear convective acceleration makes the equations difficult despite their simple parabolic diffusion structure. Existence and smoothness of general three-dimensional solutions remains an open mathematical problem, but exact solutions exist for special geometries such as plane Couette flow, plane Poiseuille flow, Hagen-Poiseuille pipe flow and Stokes flow around a sphere.

## Derivation

Decompose the velocity gradient into symmetric and antisymmetric parts. The viscous stress is symmetric $2\mu D_{ij}$; contracting its divergence with the momentum equation gives $\partial_j(2\mu D_{ij}) = \mu(\partial_j\partial_i u_j + \partial_j\partial_j u_i)$. For incompressible flow $\partial_j u_j = 0$ eliminates the first term, leaving $\mu\partial_j\partial_j u_i = \mu\nabla^2 u_i$. Pressure is isotropic and contributes $-\partial_i p$. For one-dimensional shear flow with only $u_x(y)$, the convective acceleration in the steady fully developed limit vanishes and the balance reduces to $\mu\,d^2u/dy^2 = dp/dx$; integrating twice with no-slip boundary conditions yields Couette or Poiseuille profiles depending on boundary conditions. For a Newtonian fluid in simple shear, $D_{xy} = \dot\gamma/2$, so $\tau_{xy} = 2\mu D_{xy} = \mu\dot\gamma$. Kinematic viscosity enters when the equation is divided by $\rho$; it has dimensions of length squared per time because $\nu\nabla^2\mathbf{u}$ must match acceleration.

## Worked example

A fluid of density $1000\text{ kg/m}^3$ and viscosity $1.0\text{ Pa s}$ has pressure gradient $dp/dx = 1000\text{ Pa/m}$ and velocity curvature $d^2u/dy^2 = 2000\text{ m}^{-1}\text{s}^{-1}$. Find its acceleration. Then find kinematic viscosity of a liquid with $\mu = 5\text{ mPa s}$ and $\rho = 1000\text{ kg/m}^3$, and of a fluid with $\tau = 2\text{ Pa}$, $\dot\gamma = 500\text{ s}^{-1}$ and $\rho = 800\text{ kg/m}^3$.
1. Acceleration: $a = -1000/1000 + (1.0/1000)(2000) = -1.0 + 2.0 = 1.0\text{ m/s}^2$.
2. Liquid kinematic viscosity: $\nu = 5\times10^{-3}/1000 = 5.00\times10^{-6}\text{ m}^2/\text{s} = 5.00\text{ mm}^2/\text{s}$.
3. Stress-derived viscosity: $\mu = 2/500 = 4.00\times10^{-3}\text{ Pa s}$.
4. Kinematic viscosity: $\nu = 4.00\times10^{-3}/800 = 5.00\times10^{-6}\text{ m}^2/\text{s} = 5.00\text{ mm}^2/\text{s}$.
The sign of the pressure term in Step 1 is negative because the pressure decreases along x, so the pressure force accelerates in +x while the pressure gradient is positive.

## Counterexample

A student treats a non-Newtonian polymer solution with shear-thinning viscosity as having constant $\mu$ equal to its zero-shear value and uses Navier-Stokes to predict pressure drop at high shear rate. Measured pressure drop is lower because apparent viscosity decreases with shear rate; the Newtonian stress-shear-rate linearity fails. Another counterexample is using $\mu = 0$ in the Navier-Stokes equation and then imposing a no-slip boundary condition: inviscid Euler flow cannot satisfy no-slip, so dropping the viscous term removes the very mechanism that enforces wall adherence. Viscosity and no-slip are a coupled pair in boundary-layer modeling.

## Common mistake

Dropping the density factor when converting dynamic to kinematic viscosity or when computing acceleration from $\mu\nabla^2\mathbf{u}$ is a common error. In the viscous term, using first derivatives instead of the Laplacian or omitting the factor of two between $2\mu D_{ij}$ and $\mu\dot\gamma$ changes stress by halves or doubles. Confusing bulk viscosity with shear viscosity in compressible flow mishandles the divergence term. Finally, ignoring the convective acceleration $(\mathbf{u}\cdot\nabla)\mathbf{u}$ in high-Reynolds-number flow leads to creeping-flow conclusions that fail badly.

## Related concepts

This lesson builds on Cauchy momentum equation and Constitutive modeling and frame indifference. It provides the foundation for exact Couette and Poiseuille solutions, vorticity transport, Stokes flow and boundary-layer theory.
