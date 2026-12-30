# Torque and angular momentum of a particle

Even a particle traveling in a straight line carries angular momentum relative to any pivot off its path, and any force pushing off the radial line twists that angular momentum. Torque is the rotational counterpart of force and angular momentum is the rotational counterpart of linear momentum. Together they satisfy $\boldsymbol{\tau} = d\mathbf{L}/dt$, explaining why central forces conserve angular momentum, why planets sweep equal areas in equal times and why a spinning skater speeds up when pulling in her arms.

## Definition

Relative to a fixed inertial origin $O$, a particle of mass $m > 0$ ($\text{kg}$) at position $\mathbf{r}$ ($\text{m}$) with momentum $\mathbf{p} = m\mathbf{v}$ ($\text{kg}\cdot\text{m/s}$) under force $\mathbf{F}$ ($\text{N}$) has angular momentum $\mathbf{L} = \mathbf{r} \times \mathbf{p}$ ($\text{kg}\cdot\text{m}^2/\text{s} = \text{J}\cdot\text{s}$, dimension $[M][L]^2[T]^{-1}$) and torque $\boldsymbol{\tau} = \mathbf{r} \times \mathbf{F}$ ($\text{N}\cdot\text{m}$, dimension $[M][L]^2[T]^{-2}$). Directions obey the right-hand rule: counterclockwise in the $xy$-plane corresponds to $+\hat{\mathbf{k}}$.

## Cross-product torque and lever arm

The magnitude of torque is $\tau = r F\sin\phi = r_\perp F = r F_\perp$, where $r_\perp = r\sin\phi$ is the perpendicular moment arm from $O$ to the line of action of $\mathbf{F}$. In Cartesian components in the $xy$-plane, $\tau_z = x F_y - y F_x$. Any radial force passing through $O$ has $\mathbf{r} \parallel \mathbf{F}$ and produces zero torque.

## Particle angular momentum and impact parameter

For a particle moving in the $xy$-plane, $L_z = m(x v_y - y v_x) = m r_\perp v$, where $r_\perp$ is the perpendicular distance (impact parameter $b$) from $O$ to the velocity line. In polar coordinates, $L_z = m r^2\dot{\theta}$, linking angular momentum directly to areal velocity $dA/dt = \frac{1}{2}r^2\dot{\theta} = L_z/(2m)$.

## Rotational second law and angular momentum conservation

Differentiating $\mathbf{L}$ gives $\boldsymbol{\tau} = d\mathbf{L}/dt$. Whenever net torque about $O$ vanishes (including every central force $\mathbf{F} = f(r)\hat{\mathbf{r}}$), $\mathbf{L}$ is strictly conserved in magnitude and direction, locking the motion to a fixed plane perpendicular to $\mathbf{L}$.

## Derivation

Differentiate $\mathbf{L} = \mathbf{r} \times \mathbf{p}$ with respect to time in an inertial frame using the product rule:
$$\frac{d\mathbf{L}}{dt} = \frac{d\mathbf{r}}{dt} \times \mathbf{p} + \mathbf{r} \times \frac{d\mathbf{p}}{dt} = \mathbf{v} \times (m\mathbf{v}) + \mathbf{r} \times \mathbf{F}.$$
Because any vector crossed with a scalar multiple of itself vanishes ($\mathbf{v} \times m\mathbf{v} = \mathbf{0}$), the identity reduces cleanly to $\boldsymbol{\tau} = d\mathbf{L}/dt$.

## Worked example

A puck of mass $m = 2\text{ kg}$ glides across a smooth horizontal table ($xy$-plane) and passes through $\mathbf{r} = (4, 3, 0)\text{ m}$ with velocity $\mathbf{v} = (-2, 5, 0)\text{ m/s}$ while a constant horizontal force $\mathbf{F} = (1, 6, 0)\text{ N}$ acts on it. Find $L_z$ and $\tau_z$ about the origin.

Compute $L_z = m(x v_y - y v_x) = 2(4(5) - 3(-2)) = 2(20 + 6) = 52\text{ kg}\cdot\text{m}^2/\text{s}$. Compute $\tau_z = x F_y - y F_x = 4(6) - 3(1) = 24 - 3 = 21\text{ N}\cdot\text{m}$. Dimensional check: $(\text{kg})(\text{m})(\text{m/s}) = \text{kg}\cdot\text{m}^2/\text{s}$, and $dL_z/dt$ has units $\text{kg}\cdot\text{m}^2/\text{s}^2 = \text{N}\cdot\text{m}$.

## Limiting cases and validity

If the particle moves directly toward or away from $O$ ($r_\perp = 0$), $\mathbf{L} = \mathbf{0}$. If $O$ is shifted to a new fixed origin $O'$, both $\mathbf{L}$ and $\boldsymbol{\tau}$ change: $\mathbf{L}' = \mathbf{L} - \mathbf{r}_{O'}\times\mathbf{p}$. The relation $\boldsymbol{\tau} = d\mathbf{L}/dt$ fails if the origin accelerates arbitrarily, except when the origin sits at the system's center of mass or instantaneously accelerates parallel to $\mathbf{r}_{\text{cm}}$.

### Common mistake

Students often claim that a particle moving in a straight line at constant velocity has zero angular momentum. Unless its line of motion passes straight through the chosen pivot ($b = 0$), its angular momentum about $O$ is nonzero and constant: $|\mathbf{L}| = m b v$.

## Related concepts

This lesson builds on Newton's second law and equation of motion and Vectors: magnitude and direction. It underpins Moment of inertia and parallel-axis theorem, Central-force reduction and effective potential, Rotating reference frames and fictitious forces and Orbital angular momentum algebra.
