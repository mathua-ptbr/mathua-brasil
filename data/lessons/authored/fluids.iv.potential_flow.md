# Velocity potentials and Laplace flow

Irrotational flow on a simply connected region admits a scalar velocity potential whose gradient is the velocity field. Incompressibility then makes the potential harmonic, so potential flow problems reduce to solving Laplace's equation with boundary conditions. Superposition of elementary potentials such as uniform streams, sources, sinks, doublets and vortices produces rich flow patterns, including flow past a cylinder. Potential flow neglects viscosity and cannot enforce no-slip, but it accurately predicts pressure and lift outside thin viscous layers.

## Velocity potential and Laplace equation

If $\mathbf{u} = \nabla\phi$ and the flow is incompressible, then $\nabla\cdot\mathbf{u} = \nabla^2\phi = 0$. For a planar potential $\phi = A(x^2 - y^2) + Bxy$ with $A = 2\text{ m/s}$ and $B = 3\text{ m/s}$ (units chosen so coefficients carry dimensions per metre), $u = \partial_x\phi = 2Ax + By$. At $x = 1\text{ m}$ and $y = 2\text{ m}$, $u = 2(2)(1) + 3(2) = 10\text{ m/s}$. The potential is harmonic because the $x^2$ and $y^2$ terms cancel in $\nabla^2\phi$. Curl of $\nabla\phi$ is identically zero, so the flow is irrotational.

## Superposition of uniform flow and a point source

Potential flow is linear, so velocities from elementary potentials add. A uniform stream $U$ along x plus a point source of strength $m$ at the origin has velocity potential $\phi = Ux + (m/(2\pi))\ln r$ and horizontal velocity $u = U + (m/(2\pi))x/r^2$. With $U = 10\text{ m/s}$, $m = 20\text{ m}^2/\text{s}$, $x = 2\text{ m}$ and $y = 1\text{ m}$, $r^2 = 5$, so $u = 10 + 20(2)/(2\pi(5)) = 11.27\text{ m/s}$. The source injects volume radially, and the combined flow has a stagnation point upstream where source velocity cancels the uniform stream. The source strength $m$ equals the volume flux per unit depth through a circle around the origin.

## Flow past a circular cylinder

For uniform potential flow of speed $U$ past a circular cylinder of radius $R$ centered at the origin, the radial and tangential velocity components outside the cylinder are
$$v_r = U\left(1 - \frac{R^2}{r^2}\right)\cos\theta,\qquad v_\theta = -U\left(1 + \frac{R^2}{r^2}\right)\sin\theta.$$
At the surface $r = R$, $v_r = 0$ and $v_\theta = -2U\sin\theta$, so the surface speed is twice the freestream speed at the top and bottom and zero at the front and rear stagnation points. For $U = 10\text{ m/s}$, $R = 1\text{ m}$, $r = 2\text{ m}$ and $\theta = 30^\circ$, $v_r = 10(0.75)(0.866) = 6.495\text{ m/s}$ and $v_\theta = -10(1.25)(0.5) = -6.25\text{ m/s}$, giving speed $\sqrt{v_r^2+v_\theta^2} = 9.01\text{ m/s}$. The potential flow has zero net drag on the cylinder by d'Alembert's paradox because pressure is symmetric fore and aft.

## Definitions and governing equations

Potential flow requires an irrotational velocity field $\nabla\times\mathbf{u} = \mathbf{0}$ on a simply connected domain and constant density for incompressibility. Irrotationality allows introducing a scalar velocity potential $\phi$ with $\mathbf{u} = \nabla\phi$; the curl of a gradient is zero. Continuity $\nabla\cdot\mathbf{u} = 0$ then gives Laplace's equation $\nabla^2\phi = 0$. Boundary conditions for inviscid flow are no penetration, $\mathbf{u}\cdot\mathbf{n} = \partial\phi/\partial n = U_n$, on solid surfaces, and far-field match to the prescribed uniform stream. Because Laplace's equation is linear, potentials superpose. Elementary solutions include uniform flow $\phi = Ux = Ur\cos\theta$, point source or sink $\phi = (m/(2\pi))\ln r$ with radial velocity $v_r = m/(2\pi r)$, doublet $\phi = \kappa\cos\theta/r$, and point vortex $\phi = (\Gamma/(2\pi))\theta$ with $v_\theta = \Gamma/(2\pi r)$. For flow past a cylinder, superpose uniform flow $Ur\cos\theta$ and a doublet $\kappa\cos\theta/r$ with $\kappa = UR^2$; the radial velocity is $U(1 - R^2/r^2)\cos\theta$, which vanishes at $r = R$. The tangential velocity follows from $v_\theta = (1/r)\partial\phi/\partial\theta = -U(1 + R^2/r^2)\sin\theta$.

## Derivation

From $\mathbf{u} = \nabla\phi$, compute the divergence: $\nabla\cdot\mathbf{u} = \partial_i\partial_i\phi = \nabla^2\phi$. Setting it to zero proves Laplace's equation. Conversely, take the curl: $\nabla\times\nabla\phi = 0$ identically, proving irrotationality. For the cylinder, start with $\phi = Ur\cos\theta(1 + R^2/r^2)$. In polar coordinates $v_r = \partial\phi/\partial r = U\cos\theta(1 - R^2/r^2)$ and $v_\theta = (1/r)\partial\phi/\partial\theta = -U\sin\theta(1 + R^2/r^2)$. At $r = R$, $v_r = 0$, so the cylinder contour is a streamline and no fluid crosses the solid. Bernoulli along a surface streamline gives $p = p_\infty + \frac{1}{2}\rho U^2(1 - 4\sin^2\theta)$, which is symmetric under $\theta \to \pi - \theta$ so front and rear pressures cancel and drag is zero. Viscosity breaks this symmetry in real flow and creates a wake and drag.

## Worked example

A planar potential is $\phi = 2(x^2-y^2) + 3xy$ with units arranged so velocities are in m/s. Find $u$ at $(1,2)\text{ m}$. A uniform stream $U = 10\text{ m/s}$ is superposed with a source $m = 20\text{ m}^2/\text{s}$; find $u$ at $(2,1)\text{ m}$. For flow past a cylinder with $U = 10\text{ m/s}$, $R = 1\text{ m}$, find the speed at $r = 2\text{ m}$, $\theta = 30^\circ$.
1. Potential derivative: $u = \partial_x\phi = 2Ax + By = 2(2)(1) + 3(2) = 10\text{ m/s}$.
2. Source superposition: $r^2 = 5$, so $u = 10 + (20)(2)/(2\pi(5)) = 11.27\text{ m/s}$.
3. Cylinder components: $v_r = 10(1-1/4)(0.866) = 6.495\text{ m/s}$, $v_\theta = -10(1+1/4)(0.5) = -6.25\text{ m/s}$.
4. Speed: $\sqrt{6.495^2 + 6.25^2} = 9.01\text{ m/s}$.
The cylinder speed exceeds the freestream because the flow accelerates around the shoulders of the obstacle.

## Counterexample

A student solves Laplace's equation for flow past a cylinder and then imposes no-slip $v_\theta = 0$ at the surface in addition to no penetration. No nonzero potential flow can satisfy both, and with the tangential velocity forced to zero the solution collapses to rest. In reality viscosity creates a thin boundary layer where speed drops from the external potential-flow value to zero at the wall; the external potential solution uses only no penetration. Imposing no-slip on an inviscid potential solution is a category error. Conversely, using potential flow to predict drag on a bluff body gives d'Alembert's zero-drag result, contradicted by measured form drag from separation.

## Common mistake

Using $\nabla\phi$ with the wrong sign or taking $v = -\nabla\phi$ without stating the convention flips every velocity direction. Confusing a source potential $(m/2\pi)\ln r$ with a vortex potential $(\Gamma/2\pi)\theta$ swaps radial inflow for swirl. In polar coordinates, forgetting the $1/r$ factor in $v_\theta = (1/r)\partial\phi/\partial\theta$ makes tangential speeds wrong by a factor of radius. Finally, a potential exists only on a simply connected irrotational domain; a multi-valued angle potential for a vortex describes nonzero circulation around the excluded origin even though the flow is irrotational there.

## Related concepts

This lesson builds on Kelvin circulation theorem and Helmholtz vorticity and Laplace's equation. It provides the foundation for complex potentials, Kutta-Joukowski lift and panel and boundary-element methods.
