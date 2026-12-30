# Rotating reference frames and fictitious forces

Stand on a spinning merry-go-round and release a ball: an observer on the ground sees the ball glide straight at constant velocity, yet from your rotating vantage point it appears to swerve outward and sideways as if pushed by invisible hands. Applying Newton's laws inside a noninertial frame rotating at angular velocity $\boldsymbol{\Omega}$ introduces exact inertial (fictitious) forces—centrifugal, Coriolis and Euler forces—that account completely for the frame's own acceleration.

## Definition

Let frame $S$ be inertial and frame $S'$ share the same origin while rotating at angular velocity $\boldsymbol{\Omega}(t)$ ($\text{rad/s}$, dimension $[T]^{-1}$). For any vector $\mathbf{Q}$, the transport theorem links its time derivatives in $S$ and $S'$:
$$\left(\frac{d\mathbf{Q}}{dt}\right)_{S} = \left(\frac{d\mathbf{Q}}{dt}\right)_{S'} + \boldsymbol{\Omega} \times \mathbf{Q}.$$
For a particle of mass $m > 0$ ($\text{kg}$) at position $\mathbf{r}$ ($\text{m}$) with rotating-frame velocity $\mathbf{v}' = (d\mathbf{r}/dt)_{S'}$ ($\text{m/s}$) and rotating-frame acceleration $\mathbf{a}' = (d\mathbf{v}'/dt)_{S'}$ ($\text{m/s}^2$), the effective equation of motion in $S'$ is
$$m\mathbf{a}' = \mathbf{F}_{\text{real}} - 2m(\boldsymbol{\Omega} \times \mathbf{v}') - m\boldsymbol{\Omega} \times (\boldsymbol{\Omega} \times \mathbf{r}) - m(\dot{\boldsymbol{\Omega}} \times \mathbf{r}).$$

## Centrifugal force and effective gravity

The outward centrifugal force is $\mathbf{F}_{\text{cf}} = -m\boldsymbol{\Omega} \times (\boldsymbol{\Omega} \times \mathbf{r}) = m\Omega^2 \mathbf{r}_\perp$, where $\mathbf{r}_\perp$ points radially outward perpendicular to the rotation axis. It acts even on a particle at rest in $S'$ ($\mathbf{v}' = \mathbf{0}$), derives from the centrifugal potential $U_{\text{cf}} = -\frac{1}{2}m\Omega^2 r_\perp^2$ and reduces apparent gravity at Earth's equator by $\Omega^2 R_E \approx 0.034\text{ m/s}^2$.

## Coriolis and Euler fictitious forces

The Coriolis force $\mathbf{F}_{\text{Cor}} = -2m(\boldsymbol{\Omega} \times \mathbf{v}')$ acts only on particles moving relative to the rotating frame and sits strictly perpendicular to $\mathbf{v}'$, so it performs zero work in $S'$ ($\mathbf{F}_{\text{Cor}}\cdot\mathbf{v}' = 0$). Whenever the frame's rotation rate itself changes ($\dot{\boldsymbol{\Omega}} \neq \mathbf{0}$), the tangential Euler (azimuthal) force $\mathbf{F}_{\text{Euler}} = -m(\dot{\boldsymbol{\Omega}} \times \mathbf{r})$ also appears.

## Effective potential and equilibrium on rotating tracks

In a steadily rotating frame ($\dot{\boldsymbol{\Omega}} = \mathbf{0}$), adding $U_{\text{cf}} = -\frac{1}{2}m\Omega^2 r_\perp^2$ to real conservative potentials yields the effective potential $U_{\text{eff}}$. A bead on a smooth rotating vertical hoop or parabolic bowl sits in equilibrium where $\nabla U_{\text{eff}} = \mathbf{0}$ and a liquid spinning in a bucket takes the parabolic surface $z(r) = z_0 + \Omega^2 r^2/(2g)$.

## Derivation

Apply the transport theorem to the position vector $\mathbf{r}$:
$$\mathbf{v}_S = \mathbf{v}' + \boldsymbol{\Omega} \times \mathbf{r}.$$
Apply the transport theorem a second time to $\mathbf{v}_S$:
$$\mathbf{a}_S = \left(\frac{d}{dt}\right)_{S'}(\mathbf{v}' + \boldsymbol{\Omega}\times\mathbf{r}) + \boldsymbol{\Omega}\times(\mathbf{v}' + \boldsymbol{\Omega}\times\mathbf{r}) = \mathbf{a}' + 2\boldsymbol{\Omega}\times\mathbf{v}' + \boldsymbol{\Omega}\times(\boldsymbol{\Omega}\times\mathbf{r}) + \dot{\boldsymbol{\Omega}}\times\mathbf{r}.$$
Substituting $\mathbf{F}_{\text{real}} = m\mathbf{a}_S$ and moving the three frame-acceleration terms to the right-hand side yields the exact rotating-frame equation of motion for $m\mathbf{a}'$.

## Worked example

A turntable spins steadily counterclockwise about the vertical $+z$-axis at $\boldsymbol{\Omega} = (0, 0, 3)\text{ rad/s}$ ($\dot{\boldsymbol{\Omega}} = \mathbf{0}$). A puck of mass $m = 2\text{ kg}$ sits at $\mathbf{r} = (4, 0, 0)\text{ m}$ and moves radially outward across the turntable at $\mathbf{v}' = (5, 0, 0)\text{ m/s}$. Find the centrifugal force and the Coriolis force in the turntable frame.

Compute the centrifugal force: $\mathbf{F}_{\text{cf}} = m\Omega^2\mathbf{r}_\perp = (2\text{ kg})(3\text{ rad/s})^2(4\hat{\mathbf{i}}\text{ m}) = 72\hat{\mathbf{i}}\text{ N}$ (outward). Compute the Coriolis force: $\boldsymbol{\Omega}\times\mathbf{v}' = (3\hat{\mathbf{k}})\times(5\hat{\mathbf{i}}) = 15\hat{\mathbf{j}}\text{ m/s}^2$, so
$$\mathbf{F}_{\text{Cor}} = -2m(\boldsymbol{\Omega}\times\mathbf{v}') = -2(2)(15\hat{\mathbf{j}}) = -60\hat{\mathbf{j}}\text{ N}.$$
Dimensional check: $(\text{kg})(\text{s}^{-1})(\text{m/s}) = \text{kg}\cdot\text{m/s}^2 = \text{N}$.

## Limiting cases and validity

When $\boldsymbol{\Omega} = \mathbf{0}$ and $\dot{\boldsymbol{\Omega}} = \mathbf{0}$, all three fictitious forces vanish and Newton's inertial law $m\mathbf{a}' = \mathbf{F}_{\text{real}}$ returns. If $\mathbf{v}' = \mathbf{0}$, $\mathbf{F}_{\text{Cor}} = \mathbf{0}$ while $\mathbf{F}_{\text{cf}}$ remains active. Fictitious forces have no physical source body and therefore have no Newton's third-law reaction partner; if the origin of $S'$ also translates with acceleration $\mathbf{A}_0$, an extra uniform term $-m\mathbf{A}_0$ must be included.

### Common mistake

Students often draw both an inward centripetal force and an outward centrifugal force on the same free-body diagram. Never mix frames: in the inertial frame, real inward forces produce $m a_c$ (no centrifugal force); in the rotating frame, $a' = 0$ for a co-rotating body because real inward forces balance the outward centrifugal force.

## Related concepts

This lesson builds on Acceleration in polar and cylindrical coordinates and Torque and angular momentum of a particle. It directly prepares Coriolis deflection and Foucault motion.
