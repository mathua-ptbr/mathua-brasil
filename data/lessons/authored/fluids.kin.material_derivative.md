# Material derivative and convective acceleration

A fluid particle changes a property because time passes at fixed position and because the particle moves into regions where the property differs. The material derivative combines both effects: $D/Dt = \partial/\partial t + (\mathbf{u}\cdot\nabla)$. Applied to velocity, it produces the acceleration that enters Newton's second law for a continuum and the Cauchy momentum equation.

## Material derivative of a scalar field

For a scalar field $\phi(\mathbf{x},t)$ the material derivative is
$$\frac{D\phi}{Dt} = \frac{\partial\phi}{\partial t} + \mathbf{u}\cdot\nabla\phi.$$
The first term is the local rate at a fixed point and the second is the convective rate caused by motion through the spatial gradient. In one dimension with $\phi(x,t) = Ax + Bt$, $A = 3\text{ kg/m}^4$, $B = 4\text{ kg/(m}^3\text{s)}$ and $u = 5\text{ m/s}$, the material derivative is $D\phi/Dt = B + uA = 4 + 15 = 19\text{ kg/(m}^3\text{s)}$.

## Convective acceleration in a steady flow

For steady flow the material derivative of velocity reduces to the convective acceleration
$$\mathbf{a} = (\mathbf{u}\cdot\nabla)\mathbf{u}.$$
In one dimension this is $a = u\,du/dx$. For $u(x) = ax + b$ with $a = 0.5\text{ s}^{-1}$, $b = 2\text{ m/s}$ and $x = 4\text{ m}$, $du/dx = a = 0.5\text{ s}^{-1}$ and $u = 4\text{ m/s}$, so $a_c = u\,du/dx = 2.00\text{ m/s}^2$. Even though the velocity field is steady, individual particles accelerate as they move into faster regions.

## Material acceleration in two and three dimensions

In several dimensions each component satisfies $a_i = \partial_t u_i + u_j\,\partial_j u_i$ with the summation convention over repeated indices. For the incompressible planar stagnation flow $\mathbf{u} = (ax, -ay)$ with $a = 0.2\text{ s}^{-1}$, the components are $a_x = a^2 x$ and $a_y = a^2 y$, so at $(x,y) = (3,4)\text{ m}$ the acceleration magnitude is $a^2\sqrt{x^2+y^2} = 0.20\text{ m/s}^2$. The flow is irrotational and steady, yet its acceleration points radially outward with constant magnitude on circles.

## Definitions and governing equations

Write $\mathbf{x}(\mathbf{X},t)$ for particle position and $\phi(\mathbf{x}(\mathbf{X},t),t)$ for a property carried by that particle. Differentiating with respect to time at fixed material label $\mathbf{X}$ gives $D\phi/Dt = \partial_t\phi + (\partial\phi/\partial x_i)(\partial x_i/\partial t) = \partial_t\phi + u_i\partial_i\phi$. For velocity components, $a_i = Du_i/Dt = \partial_t u_i + u_j\partial_j u_i$. The local term $\partial_t u_i$ is measured by a fixed probe; the convective term accounts for motion through a spatially varying field. For incompressible stagnation flow $u_x = ax$ and $u_y = -ay$, continuity demands $\partial_x u_x + \partial_y u_y = a - a = 0$, and the acceleration reduces to $(a^2x, a^2y)$.

## Derivation

Apply the product rule to the time derivative along a path parameterised by $t$: $d\phi/dt = \phi_t + \phi_x\dot x + \phi_y\dot y + \phi_z\dot z$. Because $\dot{\mathbf{x}} = \mathbf{u}$, this is exactly the material derivative. For the linear one-dimensional field $u = ax + b$, particle acceleration is $du/dt = (du/dx)(dx/dt) = a(ax+b)$, which follows either from the chain rule or from integrating the path. In vector form the convective acceleration $(\mathbf{u}\cdot\nabla)\mathbf{u}$ is nonlinear in the velocity, which is why even steady Euler and Navier-Stokes equations remain nonlinear.

## Worked example

A steady velocity field is $u(x) = 0.5x + 2$ with $x$ in m and $u$ in m/s. Find the acceleration of a particle at $x = 4\text{ m}$ and compare with the local derivative measured by a fixed probe.
1. Velocity at the point: $u = 0.5(4) + 2 = 4\text{ m/s}$.
2. Velocity gradient: $du/dx = 0.5\text{ s}^{-1}$.
3. Convective acceleration: $a = u\,du/dx = 4 \times 0.5 = 2\text{ m/s}^2$.
4. Local derivative: $\partial u/\partial t = 0$ because the field is steady. The particle still accelerates by $2\text{ m/s}^2$ while moving toward larger $x$.

## Counterexample

For the field $\phi(x,t) = 3x + 4t$ with uniform $u = 5\text{ m/s}$, evaluating $\partial\phi/\partial t = 4$ alone gives only the local rate. Along a particle path $x = x_0 + 5t$, the total rate is $d\phi/dt = 3(5) + 4 = 19\text{ kg/(m}^3\text{s)}$, which is not 4. Treating the partial derivative as the material derivative is a counterexample whenever $u\,\nabla\phi \ne 0$.

## Common mistake

Students often add the convective term $u\,\partial u/\partial x$ to the local acceleration even when the flow is one-dimensional and steady, where the local term is zero, or they forget that the convective acceleration is nonlinear and therefore requires the velocity at the point being evaluated. In multiple dimensions, dropping either component of $\mathbf{u}\cdot\nabla$ loses real acceleration.

## Related concepts

This lesson builds on Lagrangian and Eulerian flow descriptions and Multivariable chain rule. It provides the foundation for the Reynolds transport theorem, the Cauchy momentum equation and the Euler and Navier-Stokes equations.
