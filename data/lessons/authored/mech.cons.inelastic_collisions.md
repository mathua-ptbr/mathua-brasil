# Inelastic collisions and restitution

Most macroscopic collisions—coupling railroad cars, catching a football, bouncing a basketball or firing a dart into a ballistic pendulum—dissipate part of the initial kinetic energy into permanent deformation, sound and heat. Linear momentum remains strictly conserved across the brief isolated impact, while kinetic energy drops by an amount controlled by the dimensionless coefficient of restitution $e$, which smoothly bridges perfectly inelastic sticking ($e = 0$) and perfectly elastic rebounding ($e = 1$).

## Definition

For a one-dimensional head-on collision of masses $m_1, m_2 > 0$ ($\text{kg}$) with initial velocities $v_{1i}, v_{2i}$ and final velocities $v_{1f}, v_{2f}$ ($\text{m/s}$, $v_{1i} \neq v_{2i}$), Newton's coefficient of restitution $e$ (dimensionless, $0 \le e \le 1$) is
$$e = -\frac{v_{2f} - v_{1f}}{v_{2i} - v_{1i}} = \frac{v_{2f} - v_{1f}}{v_{1i} - v_{2i}}.$$
Momentum conservation $m_1 v_{1i} + m_2 v_{2i} = m_1 v_{1f} + m_2 v_{2f}$ always holds in an isolated impact. The kinetic energy lost is $\Delta K_{\text{loss}} = K_i - K_f \ge 0$ ($\text{J}$).

## Perfectly inelastic collisions and energy dissipation

When $e = 0$, the two bodies stick together and move at one common final velocity
$$v_f = \frac{m_1 v_{1i} + m_2 v_{2i}}{m_1 + m_2}.$$
This maximizes kinetic energy loss among all momentum-conserving outcomes; when $m_2$ starts at rest, the fraction of kinetic energy lost equals $m_2/(m_1 + m_2)$.

## Coefficient of restitution and partial bounce

For arbitrary $0 \le e \le 1$, solving momentum conservation together with $v_{2f} - v_{1f} = e(v_{1i} - v_{2i})$ yields
$$v_{1f} = \frac{(m_1 - e m_2)v_{1i} + m_2(1 + e)v_{2i}}{m_1 + m_2}, \qquad v_{2f} = \frac{m_1(1 + e)v_{1i} + (m_2 - e m_1)v_{2i}}{m_1 + m_2}.$$
For a ball dropped from height $h_0$ onto a massive floor, $v_i = \sqrt{2gh_0}$ and rebound speed $v_f = e v_i$, so the rebound height is $h_1 = e^2 h_0$ and $e = \sqrt{h_1/h_0}$.

## Ballistic pendulum two-stage analysis

In a ballistic pendulum, a projectile of mass $m$ at speed $v_0$ embeds into a suspended block of mass $M$ and the combined assembly swings upward by height $h$. Stage 1 (impact) conserves momentum only: $m v_0 = (m + M)v_f$. Stage 2 (swing) conserves mechanical energy: $\frac{1}{2}(m + M)v_f^2 = (m + M)gh$, giving $v_0 = \frac{m + M}{m}\sqrt{2gh}$.

## Derivation

Express total kinetic energy via Koenig's theorem using center-of-mass velocity $V_{\text{cm}} = (m_1 v_{1i} + m_2 v_{2i})/(m_1 + m_2)$, reduced mass $\mu = m_1 m_2/(m_1 + m_2)$ and relative speed $v_{\text{rel}} = v_{1} - v_{2}$:
$$K = \frac{1}{2}(m_1 + m_2)V_{\text{cm}}^2 + \frac{1}{2}\mu v_{\text{rel}}^2.$$
Because $V_{\text{cm}}$ is strictly unchanged by the collision and $|v_{\text{rel},f}| = e|v_{\text{rel},i}|$, subtracting $K_f$ from $K_i$ cancels the center-of-mass term immediately:
$$\Delta K_{\text{loss}} = K_i - K_f = \frac{1}{2}\mu(1 - e^2)(v_{1i} - v_{2i})^2.$$

## Worked example

A freight car of mass $m_1 = 4\text{ kg}$ moving at $v_{1i} = 10\text{ m/s}$ strikes a stationary car of mass $m_2 = 6\text{ kg}$ ($v_{2i} = 0$) in a partially inelastic impact with $e = 0.5$. Find $v_{1f}$, $v_{2f}$ and the kinetic energy lost $\Delta K_{\text{loss}}$.

Compute the final velocities with $m_1 + m_2 = 10\text{ kg}$:
$$v_{1f} = \frac{(4 - 0.5 \times 6)(10)}{10} = 1\text{ m/s}, \qquad v_{2f} = \frac{4(1 + 0.5)(10)}{10} = 6\text{ m/s}.$$
Check momentum: $p_i = 4(10) = 40\text{ kg}\cdot\text{m/s}$, $p_f = 4(1) + 6(6) = 40\text{ kg}\cdot\text{m/s}$. Check restitution: $(6 - 1)/(10 - 0) = 0.5$. Compute energy loss via reduced mass $\mu = (4)(6)/10 = 2.4\text{ kg}$:
$$\Delta K_{\text{loss}} = \frac{1}{2}(2.4)(1 - 0.25)(10)^2 = 1.2(0.75)(100) = 90\text{ J}.$$
Direct check: $K_i = 200\text{ J}$, $K_f = \frac{1}{2}(4)(1) + \frac{1}{2}(6)(36) = 2 + 108 = 110\text{ J}$, difference $90\text{ J}$.

## Limiting cases and validity

Setting $e = 1$ gives $\Delta K_{\text{loss}} = 0$ and recovers the elastic collision equations. Setting $e = 0$ gives $v_{1f} = v_{2f} = V_{\text{cm}}$ and maximum energy loss $\frac{1}{2}\mu v_{\text{rel},i}^2$. Values $e > 1$ correspond to superelastic impacts (internal energy release such as a triggered spring or explosion). In real materials, $e$ is not a strict material constant; it depends weakly on impact speed, temperature and geometry.

### Common mistake

Students frequently equate initial bullet kinetic energy $\frac{1}{2}m v_0^2$ directly to $(m + M)gh$ in a ballistic pendulum, ignoring the huge kinetic energy dissipated when the bullet embeds into the wood block. Energy is conserved only during the upward swing after the inelastic collision finishes.

## Related concepts

This lesson builds on Linear momentum and impulse and contrasts directly with Elastic collisions in one and two dimensions and Center-of-mass frame collision analysis.
