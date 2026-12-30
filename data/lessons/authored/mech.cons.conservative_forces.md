# Conservative forces and potential energy

Gravity and ideal springs share a remarkable book-keeping property: the work they perform between two points depends solely on the start and finish locations, never on the meandering route taken in between. Because work around any closed loop vanishes, we can store that work cleanly as a scalar potential energy function $U(\mathbf{r})$ assigned to each point in space. By contrast, friction and fluid drag dissipate energy around every loop and admit no potential energy function.

## Definition

A force field $\mathbf{F}(\mathbf{r})$ ($\text{N}$) defined on a simply connected region is conservative if $\oint_C \mathbf{F}\cdot d\mathbf{r} = 0$ for every closed loop $C$ (equivalently $\nabla \times \mathbf{F} = \mathbf{0}$). It then derives from a scalar potential energy $U(\mathbf{r})$ ($\text{J}$, dimension $[M][L]^2[T]^{-2}$) via
$$\mathbf{F}(\mathbf{r}) = -\nabla U(\mathbf{r}), \qquad \Delta U = U(\mathbf{r}_2) - U(\mathbf{r}_1) = -\int_{\mathbf{r}_1}^{\mathbf{r}_2} \mathbf{F}\cdot d\mathbf{r}.$$
In one dimension, $F_x(x) = -dU/dx$, so force always points downhill toward lower potential energy. Shifting $U(\mathbf{r})$ by any constant $U_0$ leaves $\mathbf{F}$ and all energy differences $\Delta U$ unchanged.

## Path independence and curl test

For a conservative force, moving a particle along two distinct paths $C_1$ and $C_2$ from $A$ to $B$ yields identical work $W_{C_1} = W_{C_2} = U(A) - U(B)$. In Cartesian coordinates, a smooth planar field $\mathbf{F} = (F_x, F_y)$ is conservative on $\mathbb{R}^2$ if and only if $\partial F_y/\partial x - \partial F_x/\partial y = 0$.

## Gravitational and elastic potential energies

Near Earth's surface ($\mathbf{F}_g = -mg\hat{\mathbf{j}}$), $U_g(y) = mgy$ (choosing $U_g = 0$ at $y = 0$). For a Hookean spring ($F_s = -kx$), $U_s(x) = \frac{1}{2}kx^2$ (with $U_s = 0$ at equilibrium $x = 0$). For universal gravitation ($F_r = -GMm/r^2$), $U_G(r) = -GMm/r$ (choosing $U_G \to 0$ as $r \to \infty$).

## Recovering force from a potential energy gradient

Given any analytical potential $U(x, y, z)$, partial differentiation immediately produces every force component:
$$F_x = -\frac{\partial U}{\partial x}, \qquad F_y = -\frac{\partial U}{\partial y}, \qquad F_z = -\frac{\partial U}{\partial z}.$$

## Derivation

Suppose $\mathbf{F} = -\nabla U$ everywhere in a domain. Along any smooth path $\mathbf{r}(t)$ from $\mathbf{r}_1$ to $\mathbf{r}_2$, the chain rule gives $dU = \nabla U\cdot d\mathbf{r} = -\mathbf{F}\cdot d\mathbf{r}$. Integrating from $\mathbf{r}_1$ to $\mathbf{r}_2$ yields
$$W_{1\to 2} = \int_{\mathbf{r}_1}^{\mathbf{r}_2} \mathbf{F}\cdot d\mathbf{r} = -\int_{\mathbf{r}_1}^{\mathbf{r}_2} dU = U(\mathbf{r}_1) - U(\mathbf{r}_2) = -\Delta U.$$
If $\mathbf{r}_2 = \mathbf{r}_1$ (a closed loop), $W = U(\mathbf{r}_1) - U(\mathbf{r}_1) = 0$. Moreover, for smooth $U$, equality of mixed partials guarantees $(\nabla \times \mathbf{F})_z = \partial_x(-\partial_y U) - \partial_y(-\partial_x U) = 0$.

## Worked example

A particle moves in one dimension under the potential energy $U(x) = 3x^3 - 12x$ (in joules, with $x$ in meters). Find the force $F_x(x)$ at $x = 2\text{ m}$ and the work done by this force as the particle moves from $x_1 = 1\text{ m}$ to $x_2 = 3\text{ m}$.

Differentiate with the minus sign:
$$F_x(x) = -\frac{dU}{dx} = -(9x^2 - 12) = 12 - 9x^2.$$
At $x = 2\text{ m}$, $F_x(2) = 12 - 9(4) = 12 - 36 = -24\text{ N}$ (pointing in the $-x$ direction). Evaluate $U$ at the endpoints: $U(1) = 3(1) - 12(1) = -9\text{ J}$ and $U(3) = 3(27) - 12(3) = 81 - 36 = 45\text{ J}$. The work done by the conservative force is
$$W_{1\to 2} = U(1) - U(3) = -9 - 45 = -54\text{ J}.$$
Dimensional check: $dU/dx$ has units $\text{J}/\text{m} = \text{N}$, and $U(1) - U(3)$ is in joules.

## Limiting cases and validity

Where $U(x)$ is flat ($dU/dx = 0$), the force vanishes ($F_x = 0$). Adding $+100\text{ J}$ to $U(x)$ leaves both $F_x(2) = -24\text{ N}$ and $W_{1\to 2} = -54\text{ J}$ completely unchanged. Velocity-dependent forces (drag, magnetic Lorentz forces) and time-dependent forces cannot be written as $-\nabla U(\mathbf{r})$; on a punctured domain with a hole, $\nabla \times \mathbf{F} = \mathbf{0}$ alone is insufficient if circulation around the hole is nonzero.

### Common mistake

Students frequently omit the minus sign in $F_x = -dU/dx$ or write $W = U_2 - U_1$ instead of $W = U_1 - U_2$. Remember that as a stone falls downward, gravity does positive work while gravitational potential energy decreases ($\Delta U < 0$), confirming $W = -\Delta U$.

## Related concepts

This lesson builds on Mechanical work and the work-energy theorem, Testing a field for a potential and Gradient of a multivariable function. It leads to Conservation of mechanical energy and turning points and Newtonian gravitation and Gauss's law for gravity.
