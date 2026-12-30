# Incompressible stream function in two dimensions

For incompressible planar flow the continuity equation $\partial u/\partial x + \partial v/\partial y = 0$ guarantees a scalar stream function $\psi(x,y)$ with $u = \partial\psi/\partial y$ and $v = -\partial\psi/\partial x$. Streamlines are level curves $\psi = \text{const}$, the difference in $\psi$ between two streamlines equals the volume flow rate per unit depth, and the vorticity is $-\nabla^2\psi$. The stream function exists in two dimensions and in axisymmetric flow with an appropriate swirl convention, but not generally in three dimensions.

## Stream function and velocity components

The signs in $u = \partial\psi/\partial y$, $v = -\partial\psi/\partial x$ ensure that $\partial u/\partial x + \partial v/\partial y = \partial^2\psi/\partial x\partial y - \partial^2\psi/\partial x\partial y = 0$ identically. For $\psi = 2xy + 0.5y^2$ in m²/s with $x,y$ in m, $u = 2x + y$, so at $(x,y) = (1,2)\text{ m}$ the horizontal velocity is $u = 2 + 2 = 4\text{ m/s}$. The vertical component is $v = -2y = -4\text{ m/s}$ at the same point. Every level set of $\psi$ is tangent to the velocity because $\mathbf{u}\cdot\nabla\psi = u(\partial_x\psi) + v(\partial_y\psi) = -uv + vu = 0$.

## Flow rate between streamlines

The volume flux per unit depth across a curve joining two points A and B is $Q = |\psi_B - \psi_A|$, because the flux through a small segment equals the change in stream function along it. For $\psi = ay + by^2$ with $a = 3\text{ m/s}$ and $b = 0.5\text{ s}^{-1}$, the flow between $y_1 = 1\text{ m}$ and $y_2 = 3\text{ m}$ is
$$Q = |\psi(y_2) - \psi(y_1)| = |3(3-1) + 0.5(9-1)| = |6 + 4| = 10\text{ m}^2/\text{s}.$$
The absolute value gives the flux magnitude; the sign of the difference records flow direction relative to the chosen orientation.

## Stream function in polar coordinates

In polar coordinates $v_r = (1/r)\partial\psi/\partial\theta$ and $v_\theta = -\partial\psi/\partial r$. The superposition of a uniform stream along x and a point source at the origin has $\psi = Ur\sin\theta + (m/(2\pi))\theta$, where $m$ is the source strength in m²/s. Then $v_r = U\cos\theta + m/(2\pi r)$. For $U = 10\text{ m/s}$, $m = 20\text{ m}^2/\text{s}$, $r = 2\text{ m}$ and $\theta = 60^\circ$, $v_r = 10(0.5) + 20/(4\pi) = 6.59\text{ m/s}$. The logarithmic angle term is multi-valued around the origin, which is how a point source injects volume.

## Definitions and governing equations

For a two-dimensional incompressible velocity field $\mathbf{u} = (u,v)$, the stream function $\psi$ satisfies $u = \partial\psi/\partial y$ and $v = -\partial\psi/\partial x$. Its existence follows from the pointwise identity $\nabla\cdot(\partial_y\psi, -\partial_x\psi) = 0$, and conversely any smooth divergence-free planar field on a simply connected domain admits such a $\psi$ up to an additive constant. Level sets $\psi = c$ are streamlines. The difference $\psi(x_2,y_2) - \psi(x_1,y_1)$ equals the integrated flux per unit depth through any curve joining the two points; for a horizontal segment from $y_1$ to $y_2$ at fixed x this reduces to $\int u\,dy$. Vorticity is $\omega_z = \partial v/\partial x - \partial u/\partial y = -\nabla^2\psi$, so irrotational flow is harmonic $\nabla^2\psi = 0$. In polar coordinates the chain rule gives $v_r = (1/r)\partial_\theta\psi$ and $v_\theta = -\partial_r\psi$.

## Derivation

Differentiate $\psi(x,y)$ by the total differential $d\psi = \psi_x dx + \psi_y dy = -v\,dx + u\,dy$. Along a streamline $d\psi = 0$ gives $dy/dx = v/u$, which is the streamline slope equation. Across a curve $C$ from A to B, the flux through the curve is $\int_C (u\,n_x + v\,n_y)\,ds$ with outward normal $(n_x,n_y) = (dy,-dx)/ds$ for an oriented curve. Substituting $u = \psi_y$ and $v = -\psi_x$ gives integrand $\psi_y\,dy + \psi_x\,dx = d\psi$, so the integral is $\psi_B - \psi_A$. Applying the same derivatives in polar coordinates to $\psi(r,\theta)$ yields $v_r = (1/r)\psi_\theta$ and $v_\theta = -\psi_r$, and computing the curl of that field gives $\omega_z = -(1/r)[\partial_r(r\psi_r) + (1/r)\psi_{\theta\theta}]$.

## Worked example

An incompressible planar flow has stream function $\psi = 2xy + 0.5y^2$ in m²/s. Find the velocity at $(1,2)\text{ m}$ and the flow rate per unit depth between the streamlines $y = 1\text{ m}$ and $y = 3\text{ m}$ for the companion stream function $\psi_1 = 3y + 0.5y^2$.
1. Velocity components: $u = \partial_y\psi = 2x + y = 2(1) + 2 = 4\text{ m/s}$ and $v = -\partial_x\psi = -2y = -4\text{ m/s}$.
2. Flow rate: $\psi_1(3) = 9 + 4.5 = 13.5\text{ m}^2/\text{s}$ and $\psi_1(1) = 3 + 0.5 = 3.5\text{ m}^2/\text{s}$, so $Q = |13.5 - 3.5| = 10\text{ m}^2/\text{s}$.
3. Continuity check: $\partial_x u + \partial_y v = 0 - 0 = 0$ for $\psi_1$.
The units of stream function and of flux per unit depth agree, namely length squared per time.

## Counterexample

Take $\psi = x^2$ in a planar flow. It defines $u = 0$ and $v = -2x$, which is divergence-free and therefore a valid incompressible field; the streamlines are vertical lines $x = \text{const}$. A student who claims every stream function must be harmonic is refuted because $\nabla^2\psi = 2 \ne 0$, so this flow is rotational with $\omega_z = -2\text{ s}^{-1}$. Stream function existence needs incompressibility, not irrotationality; harmonicity is the extra condition for irrotational flow.

## Common mistake

Forgetting the minus sign in $v = -\partial\psi/\partial x$ reverses the vertical velocity and changes the circulation sign. Another common error is to subtract stream-function values without taking an absolute value when a signed flux is not requested, or to forget that $\psi$ has units of area per time and that the flux formula gives flow per unit depth in 2D. A stream function cannot be constructed for a general three-dimensional flow because a single scalar cannot encode two independent divergence constraints.

## Related concepts

This lesson builds on Streamlines, pathlines and streaklines and Divergence of a vector field. It provides the foundation for potential flow, complex potentials and the vorticity-stream function formulation.
