# Elastic collisions in one and two dimensions

Billiard balls clicking across a felt table, steel spheres in a Newton's cradle and ideal gas molecules bouncing in a vessel exemplify elastic collisions: brief interactions where both total linear momentum and total mechanical kinetic energy are conserved. Combining the linear momentum equation with the quadratic energy equation fixes both final velocities uniquely in one dimension and imposes striking geometric constraints—such as the famous $90^\circ$ opening angle for equal-mass glancing collisions—in two dimensions.

## Definition

An isolated two-body collision between masses $m_1, m_2 > 0$ ($\text{kg}$) with initial velocities $\mathbf{v}_{1i}, \mathbf{v}_{2i}$ and final velocities $\mathbf{v}_{1f}, \mathbf{v}_{2f}$ ($\text{m/s}$) is elastic if both total linear momentum ($\text{kg}\cdot\text{m/s}$) and total kinetic energy ($\text{J}$) are conserved:
$$m_1\mathbf{v}_{1i} + m_2\mathbf{v}_{2i} = m_1\mathbf{v}_{1f} + m_2\mathbf{v}_{2f}, \qquad \frac{1}{2}m_1 v_{1i}^2 + \frac{1}{2}m_2 v_{2i}^2 = \frac{1}{2}m_1 v_{1f}^2 + \frac{1}{2}m_2 v_{2f}^2.$$

## Relative-velocity reversal in 1D elastic impacts

In one dimension, dividing the kinetic energy conservation equation by the momentum conservation equation yields a linear shortcut: the relative velocity of separation equals the negative of the relative velocity of approach,
$$v_{1i} - v_{2i} = -(v_{1f} - v_{2f}) \iff v_{1i} + v_{1f} = v_{2i} + v_{2f}.$$
Solving this linear pair avoids quadratic equations completely.

## Closed-form 1D final velocities and mass limits

Solving momentum conservation alongside relative-velocity reversal gives the exact final velocities:
$$v_{1f} = \frac{m_1 - m_2}{m_1 + m_2}v_{1i} + \frac{2m_2}{m_1 + m_2}v_{2i}, \qquad v_{2f} = \frac{2m_1}{m_1 + m_2}v_{1i} + \frac{m_2 - m_1}{m_1 + m_2}v_{2i}.$$
When $m_2$ starts at rest ($v_{2i} = 0$), the fraction of kinetic energy transferred to $m_2$ is $4m_1 m_2/(m_1 + m_2)^2$, which peaks at $100\%$ when $m_1 = m_2$.

## Two-dimensional glancing elastic collisions

In 2D, conserving $p_x$, $p_y$ and $K$ gives three scalar equations for four final velocity components, so specifying one scattering angle fixes the remaining speeds and angle. When two equal masses ($m_1 = m_2$) collide elastically with $m_2$ initially at rest, $\mathbf{v}_{1i} = \mathbf{v}_{1f} + \mathbf{v}_{2f}$ and $v_{1i}^2 = v_{1f}^2 + v_{2f}^2$, which forces $\mathbf{v}_{1f}\cdot\mathbf{v}_{2f} = 0$: the outgoing paths separate at exactly $90^\circ$ whenever neither final speed vanishes.

## Derivation

In 1D, rewrite momentum conservation as $m_1(v_{1i} - v_{1f}) = m_2(v_{2f} - v_{2i})$ and kinetic energy conservation (multiplying by 2) as
$$m_1(v_{1i} - v_{1f})(v_{1i} + v_{1f}) = m_2(v_{2f} - v_{2i})(v_{2f} + v_{2i}).$$
For any nontrivial collision ($v_{1f} \neq v_{1i}$), divide the second identity by the first to obtain $v_{1i} + v_{1f} = v_{2i} + v_{2f}$, hence $v_{2f} = v_{1i} + v_{1f} - v_{2i}$. Substituting into $m_1 v_{1f} + m_2 v_{2f} = m_1 v_{1i} + m_2 v_{2i}$ gives $(m_1 + m_2)v_{1f} = (m_1 - m_2)v_{1i} + 2m_2 v_{2i}$, establishing the closed-form 1D formulas.

## Worked example

A glider of mass $m_1 = 2\text{ kg}$ travels at $v_{1i} = 9\text{ m/s}$ along a frictionless air track and collides head-on elastically with a glider of mass $m_2 = 4\text{ kg}$ initially at rest ($v_{2i} = 0$). Compute $v_{1f}$, $v_{2f}$ and verify total kinetic energy conservation.

Apply the 1D elastic formulas with $m_1 + m_2 = 6\text{ kg}$:
$$v_{1f} = \frac{2 - 4}{6}(9) = -3\text{ m/s}, \qquad v_{2f} = \frac{2(2)}{6}(9) = +6\text{ m/s}.$$
Check momentum: $p_i = 2(9) = 18\text{ kg}\cdot\text{m/s}$, $p_f = 2(-3) + 4(6) = -6 + 24 = 18\text{ kg}\cdot\text{m/s}$. Check kinetic energy: $K_i = \frac{1}{2}(2)(81) = 81\text{ J}$, $K_f = \frac{1}{2}(2)(9) + \frac{1}{2}(4)(36) = 9 + 72 = 81\text{ J}$. Check relative speed: $v_{2f} - v_{1f} = 6 - (-3) = 9 = v_{1i} - v_{2i}$.

## Limiting cases and validity

When $m_1 = m_2$, the gliders swap velocities cleanly ($v_{1f} = v_{2i}$, $v_{2f} = v_{1i}$). When $m_2 \gg m_1$ with $v_{2i} = 0$ (ping-pong ball hitting a wall), $v_{1f} \to -v_{1i}$ and $v_{2f} \to 0$. When $m_1 \gg m_2$ with $v_{2i} = 0$ (bowling ball hitting a pin), $v_{1f} \to v_{1i}$ and $v_{2f} \to 2v_{1i}$. Real macroscopic impacts always lose some energy to sound and deformation, so pure elasticity is an idealization best met by hardened steel spheres or atomic scattering below excitation thresholds.

### Common mistake

Students often set $v_{2f} = v_{1i}$ when a very heavy body strikes a tiny stationary target, forgetting that elastic relative-velocity reversal kicks the light target forward at nearly twice the striker's speed ($v_{2f} \approx 2v_{1i}$).

## Related concepts

This lesson builds on Linear momentum and impulse and Conservation of mechanical energy and turning points. It directly supports Center-of-mass frame collision analysis and Kinetic theory of ideal gas pressure and temperature.
