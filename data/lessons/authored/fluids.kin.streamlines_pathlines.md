# Streamlines, pathlines and streaklines

Three families of curves expose different aspects of a velocity field. A streamline is tangent to the instantaneous velocity everywhere, a pathline is the trajectory of one material particle over time and a streakline is the locus of particles released continuously from one point. They coincide in steady flow, but differ when the field changes in time, and each is defined by its own differential equation.

## Streamlines of a steady planar flow

A streamline satisfies $d\mathbf{x}/ds \parallel \mathbf{u}$, so in two dimensions $dy/dx = v/u$. For the steady field $u = U = 2\text{ m/s}$ and $v = ax + b$ with $a = 0.4\text{ s}^{-1}$ and $b = 0.2\text{ m/s}$, integration gives $y = y_0 + ax^2/(2U) + bx/U$. Starting from $y_0 = 0.1\text{ m}$ at $x = 0$, the streamline at $x = 2\text{ m}$ has height $y = 0.1 + 0.4 + 0.2 = 0.70\text{ m}$. Streamlines are instantaneous: in unsteady flow the pattern is redrawn at every instant.

## Pathlines in unsteady flow

A pathline solves $d\mathbf{x}/dt = \mathbf{u}(\mathbf{x},t)$ with the initial position of one particle. For $u = U = 4\text{ m/s}$ and $v = V\cos(\omega t)$ with $V = 3\text{ m/s}$, $\omega = 2\text{ rad/s}$ and the particle starting at the origin, integration gives $x = Ut = 4\text{ m}$ and $y = (V/\omega)\sin(\omega t) = 1.5\sin(2) = 1.36\text{ m}$ at $t = 1\text{ s}$. The distance from the origin is $4.226\text{ m}$. The path crosses the same spatial point only once unless the motion reverses.

## Streaklines and release time

A streakline joins all particles that have passed through a fixed injection point. In a steady flow with $u = 3\text{ m/s}$ and $v = 4\text{ m/s}$, a parcel released at time $\tau$ has travelled for $t - \tau$ at observation time $t$. If $\tau = 2\text{ s}$ and $t = 5\text{ s}$, the elapsed time is $3\text{ s}$ and the parcel lies at distance $\sqrt{3^2+4^2}\times 3 = 15.00\text{ m}$ from the injector. Parking a tracer at the release point would instead mark a single Lagrangian parcel, not the whole streakline.

## Definitions and governing equations

Let $\mathbf{u}(\mathbf{x},t)$ be a differentiable Eulerian velocity field. A streamline is a curve whose tangent is parallel to $\mathbf{u}$ at fixed time, so $d\mathbf{x}/ds \times \mathbf{u} = \mathbf{0}$. A pathline of a material particle satisfies $d\mathbf{x}/dt = \mathbf{u}(\mathbf{x}(t),t)$ with initial condition $\mathbf{x}(0) = \mathbf{x}_0$. A streakline is the set $\mathbf{x}(\tau; t)$ as the release time $\tau$ varies for $0 \le \tau \le t$ at a fixed observation time $t$. In steady flow $u$ has no explicit time dependence, so the streamline ODE and the pathline ODE coincide up to parameterisation, and the streakline also lies along the same curve through the injector. In unsteady flow the instantaneous field changes while a particle travels, so the three curves generally differ.

## Derivation

For a planar steady field $u = U$ and $v = ax + b$, the streamline slope is $dy/dx = (ax+b)/U$. Separating variables and integrating from $x = 0$, $y = y_0$ yields $y = y_0 + ax^2/(2U) + bx/U$. For unsteady $v = V\cos(\omega t)$, integration over time from 0 to $t$ gives $y = (V/\omega)\sin(\omega t)$ while $x = Ut$; eliminating time gives a wavy pathline, not the instantaneous streamline $v/u = (V/U)\cos(\omega t)$. For a steady flow with release time $\tau$, the parcel position is $\mathbf{u}(t-\tau)$, so the streakline is the ray of length $|\mathbf{u}|t$ and a parcel released at $\tau$ sits at $|\mathbf{u}|(t-\tau)$ from the injector.

## Worked example

A steady planar flow has velocity components $u = 2\text{ m/s}$ and $v = 0.4x + 0.2\text{ m/s}$. Find the streamline through $(0, 0.1\text{ m})$ at $x = 2\text{ m}$ and the pathline of a particle released on that streamline.
1. Streamline ODE: $dy/dx = (0.4x + 0.2)/2 = 0.2x + 0.1$.
2. Integrate: $y = 0.1 + 0.1x^2 + 0.1x$, so at $x = 2\text{ m}$, $y = 0.1 + 0.4 + 0.2 = 0.7\text{ m}$.
3. Because the flow is steady, the pathline of a particle released on the streamline $y(0) = 0.1\text{ m}$ is the same curve; at $x = 2\text{ m}$ the particle reaches $y = 0.7\text{ m}$ after $t = x/U = 1\text{ s}$.
The units of $dy/dx = v/u$ are dimensionless, and both velocity components are evaluated at the same point along the streamline.

## Counterexample

Take the unsteady field $u = 0$ and $v = V\cos(\omega t)$ with initial point on the x axis. The instantaneous streamlines at every time are horizontal lines because $u = 0$, yet the particle moves vertically along the y axis. A student who draws a horizontal streamline and calls it the particle path has produced a counterexample: the pathline follows $y = (V/\omega)\sin(\omega t)$ and is perpendicular to the instantaneous streamlines.

## Common mistake

Mixing streamlines and pathlines is the standard error. In an unsteady flow, $dy/dx = v/u$ gives a snapshot curve at one instant, not the trajectory of a particle. Another frequent slip is to forget that a streakline is observed at one time and contains particles of different ages, so its shape is not a single parcel's path unless the flow is steady.

## Related concepts

This lesson builds on Lagrangian and Eulerian flow descriptions and First-order separable differential equations. It provides the foundation for the stream function and for circulation and vorticity in plane flows.
