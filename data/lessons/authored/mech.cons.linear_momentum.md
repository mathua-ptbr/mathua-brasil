# Linear momentum and impulse

A baseball bat strikes a pitched ball for barely a millisecond, exerting a wildly spiking contact force whose exact peak is almost impossible to measure—yet the total change in the ball's velocity is governed cleanly by the time integral of that force, called impulse. Together with Newton's third law, the impulse-momentum relation explains why total linear momentum of any isolated system stays strictly constant across collisions, recoils and explosions even when kinetic energy is lost as heat or sound.

## Definition

The linear momentum of a particle of mass $m > 0$ ($\text{kg}$) and velocity $\mathbf{v}$ ($\text{m/s}$) is $\mathbf{p} = m\mathbf{v}$, with dimension $[M][L][T]^{-1}$ and SI unit $\text{kg}\cdot\text{m/s} = \text{N}\cdot\text{s}$. The impulse delivered by a force $\mathbf{F}(t)$ over $[t_1, t_2]$ is $\mathbf{J} = \int_{t_1}^{t_2} \mathbf{F}(t)\,dt = \mathbf{F}_{\text{avg}}\Delta t$ (also in $\text{N}\cdot\text{s}$). Total momentum of an $N$-particle system is $\mathbf{P} = \sum_{i=1}^N m_i \mathbf{v}_i$. Along one axis, direction is encoded strictly by the sign of $v_x$ and $J_x$.

## Impulse-momentum theorem and average impact force

Integrating $\mathbf{F}_{\text{net}} = d\mathbf{p}/dt$ yields the impulse-momentum theorem:
$$\mathbf{J} = \Delta\mathbf{p} = \mathbf{p}_2 - \mathbf{p}_1 = m(\mathbf{v}_2 - \mathbf{v}_1).$$
Knowing the contact duration $\Delta t$ fixes the average impact force $\mathbf{F}_{\text{avg}} = \Delta\mathbf{p}/\Delta t$. Crumple zones and airbags preserve the same $\Delta\mathbf{p}$ while lengthening $\Delta t$, lowering peak force on passengers.

## Momentum conservation in isolated recoils

When net external impulse vanishes ($\mathbf{J}_{\text{ext}} = \mathbf{0}$), total linear momentum is conserved:
$$\sum_{i} m_i \mathbf{v}_{i,\text{initial}} = \sum_{i} m_i \mathbf{v}_{i,\text{final}}.$$
For an initially stationary two-body recoil (cannon and shell, astronaut and tool), $m_1 v_1 + m_2 v_2 = 0$, so $v_1 = -(m_2/m_1)v_2$.

## Variable force-time profiles and vector rebounds

For a triangular or trapezoidal impact pulse $F(t)$, the impulse equals the signed geometric area under the $F(t)$ graph. When a ball bounces off a wall at velocity $-v_2$ after approaching at $+v_1$ (with $v_1, v_2 > 0$), the momentum change magnitude is $m(v_1 + v_2)$—not $m(v_1 - v_2)$—because reversing velocity requires stopping the ball first and then accelerating it backward.

## Derivation

Start from Newton's second law for an $N$-particle system, $\mathbf{F}_{\text{ext}}(t) = d\mathbf{P}/dt$, where all internal forces already cancel in action-reaction pairs. Integrate both sides from $t_1$ to $t_2$:
$$\mathbf{J}_{\text{ext}} = \int_{t_1}^{t_2} \mathbf{F}_{\text{ext}}(t)\,dt = \int_{t_1}^{t_2} \frac{d\mathbf{P}}{dt}\,dt = \mathbf{P}(t_2) - \mathbf{P}(t_1).$$
Setting $\mathbf{F}_{\text{ext}} = \mathbf{0}$ (or taking the impulse approximation $\Delta t \to 0$ during a brief collision where finite external gravity contributes negligible impulse $mg\Delta t \approx 0$) yields $\mathbf{P}(t_2) = \mathbf{P}(t_1)$.

## Worked example

A rubber ball of mass $m = 0.4\text{ kg}$ strikes a rigid wall perpendicularly at $v_1 = +15\text{ m/s}$ ($+x$ toward the wall) and rebounds at $v_2 = -10\text{ m/s}$ after a contact duration of $\Delta t = 0.02\text{ s}$. Find the impulse delivered by the wall and the average force exerted on the ball.

Compute the momentum change with signs:
$$J_x = m(v_2 - v_1) = 0.4(-10 - 15) = 0.4(-25) = -10\text{ N}\cdot\text{s}.$$
Divide by contact time to obtain the average force:
$$F_{\text{avg},x} = \frac{J_x}{\Delta t} = \frac{-10\text{ N}\cdot\text{s}}{0.02\text{ s}} = -500\text{ N}.$$
The minus sign confirms the wall pushes in the $-x$ direction away from the wall. Dimensional check: $(\text{kg}\cdot\text{m/s})/\text{s} = \text{N}$.

## Limiting cases and validity

If the ball sticks to the wall ($v_2 = 0$), $|J_x| = m v_1 = 6\text{ N}\cdot\text{s}$, strictly smaller than the rebounding impulse $10\text{ N}\cdot\text{s}$; an elastic rebound ($v_2 = -v_1$) doubles the impulse to $2 m v_1$. Momentum conservation fails for a chosen subsystem whenever an unmodeled external impulse (such as wall friction or a pivot pin) acts during $\Delta t$ and at speeds near $c$ momentum becomes $\gamma m\mathbf{v}$.

### Common mistake

Students routinely subtract speeds instead of signed velocities on a rebound, writing $m(15 - 10) = 2\text{ N}\cdot\text{s}$ instead of $m(-10 - 15) = -10\text{ N}\cdot\text{s}$. Always pick a positive axis and keep explicit signs on every velocity vector before subtracting.

## Related concepts

This lesson builds on Internal forces and many-particle dynamics and Definite integrals and area. It supports Elastic collisions in one and two dimensions, Inelastic collisions and restitution, Variable-mass systems and the Tsiolkovsky rocket equation and Relativistic energy and four-momentum.
