# Euler equations for rigid-body dynamics

Toss a hardcover book or tennis racket into the air spinning about each of its three symmetry axes in turn: spins about the longest and shortest axes stay smooth and steady, whereas spinning about the intermediate axis inevitably flips end over end in midair! That dramatic midair flip (the Dzhanibekov or tennis-racket theorem) is governed by Leonhard Euler's coupled nonlinear equations of motion written in the body's own principal-axis frame, where the inertia tensor stays diagonal and constant.

## Definition

In the body-fixed principal-axis frame $(\hat{\mathbf{e}}_1, \hat{\mathbf{e}}_2, \hat{\mathbf{e}}_3)$ with constant principal moments $I_1, I_2, I_3 > 0$ ($\text{kg}\cdot\text{m}^2$), angular velocity components $(\omega_1, \omega_2, \omega_3)$ ($\text{rad/s}$) and external torque components $(\tau_1, \tau_2, \tau_3)$ ($\text{N}\cdot\text{m}$), Euler's rigid-body equations are
$$I_1\dot{\omega}_1 - (I_2 - I_3)\omega_2\omega_3 = \tau_1, \qquad I_2\dot{\omega}_2 - (I_3 - I_1)\omega_3\omega_1 = \tau_2, \qquad I_3\dot{\omega}_3 - (I_1 - I_2)\omega_1\omega_2 = \tau_3.$$

## Torque-free precession of a symmetric top

For a torque-free ($\boldsymbol{\tau} = \mathbf{0}$) symmetric top with $I_1 = I_2 \neq I_3$, the third Euler equation gives $I_3\dot{\omega}_3 = 0$, so $\omega_3$ is constant. The remaining two equations reduce to a harmonic oscillator for $(\omega_1, \omega_2)$: $\boldsymbol{\omega}$ precesses smoothly around the symmetry axis $\hat{\mathbf{e}}_3$ at the body-frame precession frequency
$$\Omega_p = \frac{I_3 - I_1}{I_1}\omega_3 \quad (\text{rad/s}).$$
Earth's slight equatorial bulge gives $(I_3 - I_1)/I_1 \approx 1/305$, predicting a rigid-Earth free precession period of roughly 305 days (extended to $\sim 433$ days—the Chandler wobble—by mantle elasticity and oceans).

## Intermediate-axis instability (tennis-racket theorem)

Consider torque-free motion of an asymmetric rigid body ordered with $I_1 < I_2 < I_3$. Perturbing pure spin $\omega_k = \omega_0$ about axis $k$ yields linearized perturbation frequency squared $\Omega^2 = \frac{(I_k - I_i)(I_k - I_j)}{I_i I_j}\omega_0^2$. For the smallest axis ($k = 1$) and largest axis ($k = 3$), both factors share the same sign, so $\Omega^2 > 0$ (stable oscillations). For the intermediate axis ($k = 2$), $(I_2 - I_1) > 0$ and $(I_2 - I_3) < 0$, so $\Omega^2 < 0$ and perturbations grow exponentially!

## Dynamic bearing torque for forced off-axis spin

If bearings force a rigid body to spin at constant angular velocity $\boldsymbol{\omega}$ ($\dot{\boldsymbol{\omega}} = \mathbf{0}$) along an axis that is NOT a principal axis, Euler's equations give the nonzero steady torque the bearings must exert: $\tau_1 = (I_3 - I_2)\omega_2\omega_3$ (and cyclic permutations).

## Derivation

In the inertial space frame, $\boldsymbol{\tau} = (d\mathbf{L}/dt)_{\text{space}}$. Transforming a vector derivative into the rotating body frame turning at $\boldsymbol{\omega}$ yields
$$\boldsymbol{\tau} = \left(\frac{d\mathbf{L}}{dt}\right)_{\text{body}} + \boldsymbol{\omega} \times \mathbf{L}.$$
In the principal-axis basis, $\mathbf{L} = (I_1\omega_1, I_2\omega_2, I_3\omega_3)$ with constant $I_k$, so $(d\mathbf{L}/dt)_{\text{body}} = (I_1\dot{\omega}_1, I_2\dot{\omega}_2, I_3\dot{\omega}_3)$. Expanding the first component of $\boldsymbol{\omega}\times\mathbf{L}$ gives $\omega_2(I_3\omega_3) - \omega_3(I_2\omega_2) = -(I_2 - I_3)\omega_2\omega_3$, producing $I_1\dot{\omega}_1 - (I_2 - I_3)\omega_2\omega_3 = \tau_1$ and its cyclic partners.

## Worked example

An asymmetric satellite has principal moments $I_1 = 2\text{ kg}\cdot\text{m}^2$, $I_2 = 5\text{ kg}\cdot\text{m}^2$ and $I_3 = 8\text{ kg}\cdot\text{m}^2$. Suppose it rotates torque-free at an instant when $\boldsymbol{\omega} = (4, 3, 2)\text{ rad/s}$. Compute the instantaneous angular accelerations $(\dot{\omega}_1, \dot{\omega}_2, \dot{\omega}_3)$.

Set $\tau_1 = \tau_2 = \tau_3 = 0$ in Euler's equations:
$$\dot{\omega}_1 = \frac{(I_2 - I_3)\omega_2\omega_3}{I_1} = \frac{(5 - 8)(3)(2)}{2} = \frac{-18}{2} = -9\text{ rad/s}^2,$$
$$\dot{\omega}_2 = \frac{(I_3 - I_1)\omega_3\omega_1}{I_2} = \frac{(8 - 2)(2)(4)}{5} = \frac{48}{5} = 9.6\text{ rad/s}^2,$$
$$\dot{\omega}_3 = \frac{(I_1 - I_2)\omega_1\omega_2}{I_3} = \frac{(2 - 5)(4)(3)}{8} = \frac{-36}{8} = -4.5\text{ rad/s}^2.$$
Verify energy conservation ($dK/dt = \sum I_k \omega_k \dot{\omega}_k$): $2(4)(-9) + 5(3)(9.6) + 8(2)(-4.5) = -72 + 144 - 72 = 0$. Dimensional check: $(\text{rad/s})^2 = \text{rad/s}^2$.

## Limiting cases and validity

For a spherical top ($I_1 = I_2 = I_3$), all cross-terms vanish and $\dot{\boldsymbol{\omega}} = \boldsymbol{\tau}/I$, matching scalar fixed-axis rotation. For pure spin along a single principal axis (say $\omega_2 = \omega_3 = 0$), $\boldsymbol{\omega}\times\mathbf{L} = \mathbf{0}$ and zero bearing torque is required. Real satellites with internal fuel sloshing or flexing antennas dissipate kinetic energy $K$ while conserving $L^2$; consequently, even spin about the smallest principal axis ($I_1$, maximum $K$ at fixed $L$) eventually decays into spin about the largest principal axis ($I_3$, minimum $K$ at fixed $L$).

### Common mistake

Students frequently conclude that torque-free motion means $\dot{\boldsymbol{\omega}} = \mathbf{0}$. In reality, $\boldsymbol{\tau} = \mathbf{0}$ conserves $\mathbf{L}$ in the space frame and $L^2$ and $K$ in the body frame, while $\boldsymbol{\omega}$ itself generally varies in time whenever the inertia tensor is not spherical and $\boldsymbol{\omega}$ misses the principal axes.

## Related concepts

This lesson builds on Inertia tensor and principal axes and Systems of differential equations. It connects to Rotating reference frames and fictitious forces and Lagrangian mechanics for physical systems.
