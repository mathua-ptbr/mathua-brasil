# Lagrangian and Eulerian flow descriptions

Fluid motion can be observed by following labelled material particles or by watching fixed spatial locations. The Lagrangian description tracks $\mathbf{x}(\mathbf{X},t)$ of each material label $\mathbf{X}$, while the Eulerian description supplies the velocity field $\mathbf{u}(\mathbf{x},t)$ at each point in space. The two descriptions are related by an invertible map with smooth Jacobian, and a material derivative converts changes along a particle path into Eulerian derivatives.

## Lagrangian description and particle paths

In a Lagrangian description a material label $\mathbf{X}$ identifies each particle for all time. Its position is $\mathbf{x}(\mathbf{X},t)$, its velocity is $\mathbf{u} = \partial\mathbf{x}/\partial t|_X$ and its acceleration is $\partial^2\mathbf{x}/\partial t^2|_X$. For the one-dimensional linear velocity field $u(x) = U_0 + cx$ with $x_0 = 1\text{ m}$ at $t = 0$, $U_0 = 2\text{ m/s}$, $c = 0.5\text{ s}^{-1}$ and $t = 1\text{ s}$, solving $dx/dt = U_0 + cx$ gives $x(1) = 4.24\text{ m}$. The path is curved in spacetime because the velocity depends on position.

## Eulerian field and local acceleration

The Eulerian description assigns $\mathbf{u}(\mathbf{x},t)$ to every spatial point. A scalar or vector field is evaluated at a fixed coordinate rather than along a trajectory, so the local time derivative $\partial/\partial t|_x$ measures change at a fixed point. For a steady field $u(x) = ax + b$ with $a = 2\text{ s}^{-1}$, $b = 3\text{ m/s}$ and $x = 4\text{ m}$, the Eulerian velocity at that point is $u = 2(4) + 3 = 11\text{ m/s}$. The local time derivative is zero because $u$ has no explicit time dependence.

## Lagrangian-to-Eulerian map and inverse

A smooth motion maps labels to positions by $x = x(X,t)$. If the map is invertible then the Eulerian velocity is $u(x,t) = \partial x/\partial t$ evaluated at $X = X(x,t)$. For the affine map $x = X(1 + ct)$ with $c > -1/t$, the inverse is $X = x/(1 + ct)$ and the Eulerian velocity is $u = cX = cx/(1 + ct)$. With $c = 0.1\text{ s}^{-1}$, $t = 2\text{ s}$ and $x = 1\text{ m}$, this gives $u = 0.0833\text{ m/s}$. The Jacobian $\partial x/\partial X = 1 + ct$ must stay positive so the map remains one-to-one.

## Definitions and governing equations

Let $\mathbf{X}$ be a material label in a reference configuration and $\mathbf{x}(\mathbf{X},t)$ its current position. The Lagrangian velocity is $\mathbf{V}(\mathbf{X},t) = \partial\mathbf{x}/\partial t|_X$. The map is admissible when $J = \det(\partial\mathbf{x}/\partial\mathbf{X}) > 0$ and smooth, so $\mathbf{X}(\mathbf{x},t)$ exists locally. The Eulerian velocity field is $\mathbf{u}(\mathbf{x},t) = \mathbf{V}(\mathbf{X}(\mathbf{x},t),t)$. For steady flow $u(x)$, particle trajectories are solutions of $dx/dt = u(x)$; field lines are level curves of the same ODE in space. The two viewpoints coincide only when the field is steady, in which case streamlines and pathlines coincide.

## Derivation

Differentiate the inverse map $\mathbf{X}(\mathbf{x},t)$ along a particle path. Since $X(x(X,t),t) = X$ is constant for a fixed label, the chain rule gives $\partial_t X|_x + (\mathbf{u}\cdot\nabla)X = 0$. Applying this identity to any Lagrangian velocity component yields the material derivative $D\mathbf{u}/Dt = \partial_t\mathbf{u} + (\mathbf{u}\cdot\nabla)\mathbf{u}$ in Eulerian variables. For $u(x) = U_0 + cx$, separating variables in $dx/(U_0 + cx) = dt$ gives $\ln((U_0+cx)/(U_0+cx_0)) = ct$, which is the exponential path used above. For the affine map $x = X(1+ct)$ direct differentiation gives $u = \partial_t x|_X = cX$ and eliminating $X$ gives $u = cx/(1+ct)$.

## Worked example

A particle released at $x_0 = 1\text{ m}$ moves in the steady field $u(x) = 2 + 0.5x$ with $u$ in m/s and $x$ in m. Find its position and velocity at $t = 1\text{ s}$ and the Eulerian velocity at that position.
1. Lagrangian path: $x(t) = (x_0 + U_0/c)e^{ct} - U_0/c = (1 + 2/0.5)e^{0.5} - 4 = 4.24\text{ m}$.
2. Lagrangian velocity: $u = 2 + 0.5(4.24) = 4.12\text{ m/s}$.
3. Eulerian evaluation: inserting $x = 4.24\text{ m}$ into $u(x)$ gives the same $4.12\text{ m/s}$, as it must because the field is steady.

## Counterexample

An Eulerian field $u(x,t) = 2t$ has no spatial dependence. A student who treats $u$ as constant along a particle and writes $x = (2t)t = 2t^2$ gets the right answer here, but repeating the method for $u(x,t) = 2xt$ fails because the particle moves through a changing velocity field. Treating a fixed Eulerian field as a Lagrangian velocity without solving $dx/dt = u(x,t)$ is the counterexample to careless substitution.

## Common mistake

The most common confusion is to read $\partial u/\partial t$ at a fixed point as the particle acceleration. In unsteady or spatially varying flow the particle also moves to locations with different velocity, so the total acceleration is $\partial_t\mathbf{u} + (\mathbf{u}\cdot\nabla)\mathbf{u}$, not just the local Eulerian derivative.

## Related concepts

This lesson builds on The continuum hypothesis and Knudsen number and Position, velocity and acceleration. It provides the foundation for the material derivative and for streamlines, pathlines and streaklines.
