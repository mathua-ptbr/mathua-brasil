# Rigid-body rotation and rolling without slipping

Race a solid sphere, a solid cylinder and a hollow hoop down the same ramp from rest: the solid sphere always wins, regardless of mass or radius! Rolling without slipping couples translation of the center of mass to rotation around it, splitting gravitational potential energy between translational and rotational kinetic energy. Objects that pack more of their mass near the center (smaller dimensionless shape factor $\beta = I_{\text{cm}}/(MR^2)$) put a larger share of energy into forward speed and accelerate faster.

## Definition

Consider a symmetric rigid body of mass $M > 0$ ($\text{kg}$), outer radius $R > 0$ ($\text{m}$) and center-of-mass moment of inertia $I_{\text{cm}} = \beta M R^2$ (dimensionless shape factor $\beta$: $2/5$ for solid sphere, $1/2$ for solid cylinder, $2/3$ for hollow sphere, 1 for hoop). Fixed-axis rotational dynamics obeys $\tau_{\text{net}} = I\alpha$ ($\alpha$ in $\text{rad/s}^2$). Rolling without slipping requires zero instantaneous velocity at the ground contact point:
$$v_{\text{cm}} = R\omega, \qquad a_{\text{cm}} = R\alpha.$$

## Fixed-axis rotational dynamics and angular acceleration

For a pulley or flywheel of inertia $I$ and radius $R$ spun by tangential force $F$ (or hanging weight $m$), $\tau_{\text{net}} = I\alpha$. If a hanging mass $m$ unwinds a massless cord from a flywheel of inertia $I$, combining $mg - T = ma$, $TR = I\alpha$ and $a = R\alpha$ yields $a = mg/(m + I/R^2)$.

## Energy partition in pure rolling motion

Total kinetic energy of a rolling body is the sum of translational and rotational parts:
$$K = \frac{1}{2}M v_{\text{cm}}^2 + \frac{1}{2}I_{\text{cm}}\omega^2 = \frac{1}{2}M(1 + \beta)v_{\text{cm}}^2.$$
Rolling down vertical height $h$ from rest without slipping gives final speed $v_{\text{cm}} = \sqrt{\frac{2gh}{1 + \beta}}$, strictly slower than a frictionless sliding block ($\sqrt{2gh}$).

## Rolling down an incline and static friction threshold

On an incline of angle $\theta$, static friction $f_s$ points up the ramp to supply the torque spinning the wheel forward, yet does zero work because the contact point is instantaneously at rest. Newton's translational and rotational laws give
$$a_{\text{cm}} = \frac{g\sin\theta}{1 + \beta}, \qquad f_s = \frac{\beta}{1 + \beta}M g\sin\theta.$$
Pure rolling without slipping holds only if $f_s \le \mu_s Mg\cos\theta$, i.e., $\mu_s \ge \frac{\beta}{1 + \beta}\tan\theta$.

## Derivation

For a round body rolling down a ramp of angle $\theta$ ($+x$ down-ramp, clockwise $\alpha > 0$), write the translational and rotational equations of motion about the center of mass:
$$M g\sin\theta - f_s = M a_{\text{cm}}, \qquad f_s R = I_{\text{cm}}\alpha = (\beta M R^2)\frac{a_{\text{cm}}}{R} = \beta M R a_{\text{cm}}.$$
Dividing the torque equation by $R$ gives $f_s = \beta M a_{\text{cm}}$. Substituting into the force equation produces $M g\sin\theta = M(1 + \beta)a_{\text{cm}}$, hence $a_{\text{cm}} = g\sin\theta/(1 + \beta)$ and $f_s = (\beta/(1 + \beta))M g\sin\theta$.

## Worked example

A uniform solid cylinder ($\beta = 1/2$, $M = 6\text{ kg}$, $R = 0.2\text{ m}$) rolls without slipping from rest down a ramp inclined at $\sin\theta = 3/5$ ($g = 10\text{ m/s}^2$) through a vertical height drop $h = 3\text{ m}$. Find $a_{\text{cm}}$, the required static friction $f_s$ and the bottom speed $v_{\text{cm}}$.

Compute down-ramp acceleration:
$$a_{\text{cm}} = \frac{g\sin\theta}{1 + 1/2} = \frac{10(3/5)}{3/2} = \frac{6}{1.5} = 4\text{ m/s}^2.$$
Compute static friction: $f_s = \frac{1/2}{3/2}M g\sin\theta = \frac{1}{3}(6)(10)(3/5) = 12\text{ N}$. Compute bottom speed via energy conservation:
$$v_{\text{cm}} = \sqrt{\frac{2gh}{1 + 1/2}} = \sqrt{\frac{2(10)(3)}{1.5}} = \sqrt{40} \approx 6.32\text{ m/s}.$$
Cross-check: ramp length is $L = h/\sin\theta = 5\text{ m}$, so $v^2 = 2 a_{\text{cm}} L = 2(4)(5) = 40\text{ m}^2/\text{s}^2$.

## Limiting cases and validity

As $\beta \to 0$ (all mass concentrated at the center), $a_{\text{cm}} \to g\sin\theta$, $f_s \to 0$ and $v_{\text{cm}} \to \sqrt{2gh}$, recovering frictionless sliding. For a thin hoop ($\beta = 1$), $a_{\text{cm}} = \frac{1}{2}g\sin\theta$ and kinetic energy splits 50/50 between translation and rotation. If $\mu_s < \frac{\beta}{1+\beta}\tan\theta$, the wheel slips, $v_{\text{cm}} \neq R\omega$ and kinetic friction $f_k = \mu_k Mg\cos\theta$ dissipates mechanical energy.

### Common mistake

Students frequently set $f_s = \mu_s Mg\cos\theta$ when calculating the rolling acceleration down a ramp. Static friction adjusts to whatever value $\frac{\beta}{1+\beta}Mg\sin\theta$ is needed for pure rolling; it reaches $\mu_s Mg\cos\theta$ only at the exact onset of slipping.

## Related concepts

This lesson builds on Moment of inertia and parallel-axis theorem and Conservation of mechanical energy and turning points. It prepares Inertia tensor and principal axes and Euler equations for rigid-body dynamics.
