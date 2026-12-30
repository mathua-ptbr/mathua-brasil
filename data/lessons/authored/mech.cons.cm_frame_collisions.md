# Center-of-mass frame collision analysis

In the laboratory frame, a collision between two moving particles looks asymmetric and algebraically heavy. Stepping into the center-of-mass (CM) inertial frame—moving steadily at $\mathbf{V}_{\text{cm}}$—transforms every two-body collision into an effortlessly symmetric picture: total momentum is identically zero before and after impact, so the two particles always move in strictly opposite directions with equal momentum magnitudes. In 1D, an elastic impact simply flips both CM velocities in sign and a restitution impact merely scales both by $-e$.

## Definition

For two particles of masses $m_1, m_2 > 0$ ($\text{kg}$) with laboratory velocities $\mathbf{v}_1, \mathbf{v}_2$ ($\text{m/s}$), the center-of-mass velocity is $\mathbf{V}_{\text{cm}} = (m_1\mathbf{v}_1 + m_2\mathbf{v}_2)/(m_1 + m_2)$. Primed velocities denote motion in the CM frame:
$$\mathbf{v}_1' = \mathbf{v}_1 - \mathbf{V}_{\text{cm}} = \frac{m_2}{m_1 + m_2}(\mathbf{v}_1 - \mathbf{v}_2), \qquad \mathbf{v}_2' = \mathbf{v}_2 - \mathbf{V}_{\text{cm}} = -\frac{m_1}{m_1 + m_2}(\mathbf{v}_1 - \mathbf{v}_2).$$
Because the collision is isolated, $\mathbf{V}_{\text{cm}}$ is constant before and after impact and total CM momentum vanishes identically: $m_1\mathbf{v}_1' + m_2\mathbf{v}_2' = \mathbf{0}$.

## Transforming velocities between lab and CM frames

Given laboratory velocities, shifting by $-\mathbf{V}_{\text{cm}}$ puts both particles into the CM frame where their speeds stand in the inverse ratio of their masses: $|v_1'|/|v_2'| = m_2/m_1$. After resolving the collision in the CM frame, adding $+\mathbf{V}_{\text{cm}}$ back recovers the exact laboratory final velocities $\mathbf{v}_{1f} = \mathbf{v}_{1f}' + \mathbf{V}_{\text{cm}}$ and $\mathbf{v}_{2f} = \mathbf{v}_{2f}' + \mathbf{V}_{\text{cm}}$.

## Velocity reflection and scaling in the CM frame

In a 1D collision with coefficient of restitution $e \in [0, 1]$, every velocity in the CM frame obeys one compact law:
$$v_{1f}' = -e v_{1i}', \qquad v_{2f}' = -e v_{2i}'.$$
For an elastic collision ($e = 1$), both particles simply bounce straight back with the exact same CM speeds ($v_{1f}' = -v_{1i}'$, $v_{2f}' = -v_{2i}'$). For a perfectly inelastic collision ($e = 0$), both particles come to complete rest in the CM frame ($v_{1f}' = v_{2f}' = 0$).

## Available kinetic energy and 2D CM scattering angles

Total laboratory kinetic energy splits cleanly into locked CM bulk energy and available internal CM energy:
$$K_{\text{lab}} = K_{\text{cm}} + K' = \frac{1}{2}(m_1 + m_2)V_{\text{cm}}^2 + \frac{1}{2}\mu v_{\text{rel}}^2, \qquad \mu = \frac{m_1 m_2}{m_1 + m_2}.$$
Only $K'$ can be dissipated into heat or used to drive endothermic reactions. In a 2D elastic collision, the CM velocity vectors simply rotate rigidly by a single CM scattering angle $\theta^*$ without changing length ($\|\mathbf{v}_{1f}'\| = \|\mathbf{v}_{1i}'\|$).

## Derivation

In the CM frame, zero total momentum requires $\mathbf{p}_2' = -\mathbf{p}_1'$ both before and after impact. Hence $K' = \frac{p_1'^2}{2m_1} + \frac{p_2'^2}{2m_2} = \frac{p_1'^2}{2}\left(\frac{1}{m_1} + \frac{1}{m_2}\right) = \frac{p_1'^2}{2\mu}$. In an elastic impact, $K_f' = K_i'$ forces $\|\mathbf{p}_{1f}'\| = \|\mathbf{p}_{1i}'\|$, so $\|\mathbf{v}_{1f}'\| = \|\mathbf{v}_{1i}'\|$ and $\|\mathbf{v}_{2f}'\| = \|\mathbf{v}_{2i}'\|$. In 1D, reversing direction gives $v_{1f}' = -v_{1i}'$; transforming back to the lab frame yields $v_{1f} = -v_{1i}' + V_{\text{cm}} = 2V_{\text{cm}} - v_{1i}$, which expands identically to the standard 1D elastic formula.

## Worked example

Two pucks of masses $m_1 = 3\text{ kg}$ and $m_2 = 5\text{ kg}$ travel along a smooth 1D line with lab velocities $v_{1i} = +10\text{ m/s}$ and $v_{2i} = +2\text{ m/s}$, then collide elastically ($e = 1$). Find $V_{\text{cm}}$, the CM initial velocities, the available CM kinetic energy $K'$ and the final lab velocities.

Compute the center-of-mass velocity:
$$V_{\text{cm}} = \frac{3(10) + 5(2)}{3 + 5} = \frac{40}{8} = 5\text{ m/s}.$$
Transform to the CM frame: $v_{1i}' = 10 - 5 = +5\text{ m/s}$ and $v_{2i}' = 2 - 5 = -3\text{ m/s}$ (check: $3(5) + 5(-3) = 0$). Available CM kinetic energy is $K' = \frac{1}{2}(3)(25) + \frac{1}{2}(5)(9) = 37.5 + 22.5 = 60\text{ J}$ (matching $\frac{1}{2}\mu v_{\text{rel}}^2 = \frac{1}{2}(15/8)(8)^2 = 60\text{ J}$). Elastic reflection flips both CM velocities: $v_{1f}' = -5\text{ m/s}$ and $v_{2f}' = +3\text{ m/s}$. Transform back to the lab frame:
$$v_{1f} = -5 + 5 = 0\text{ m/s}, \qquad v_{2f} = 3 + 5 = +8\text{ m/s}.$$
Dimensional check: all velocities are in $\text{m/s}$ and $K'$ is in joules.

## Limiting cases and validity

When $m_2 \gg m_1$ with $v_{2i} = 0$, $V_{\text{cm}} \to 0$, so the CM frame coincides with the lab frame and $K' \to K_{\text{lab}}$. When $m_1 = m_2$ with $v_{2i} = 0$, $V_{\text{cm}} = v_{1i}/2$, so exactly half the lab kinetic energy sits in $K_{\text{cm}}$ and cannot be dissipated in any isolated collision. Non-relativistic Galilean transformation $\mathbf{v}' = \mathbf{v} - \mathbf{V}_{\text{cm}}$ breaks down at high-energy collider speeds where Lorentz boosts to the center-of-momentum frame are required.

### Common mistake

Students often forget to add $V_{\text{cm}}$ back after reversing the CM velocities, reporting $v_{1f}'$ as the final lab velocity. Always verify lab momentum conservation $m_1 v_{1f} + m_2 v_{2f} = (m_1 + m_2)V_{\text{cm}}$ as a final check.

## Related concepts

This lesson builds on Elastic collisions in one and two dimensions and Center of mass of particle systems. It prepares Central-force reduction and effective potential and Relativistic energy and four-momentum.
