# Atwood machines and constrained dynamics

When two or more blocks are linked by taut ropes draped over pulleys, no block can accelerate on its own—each responds both to gravity and to the internal tension enforcing the rope constraint. George Atwood built his famous two-mass pulley apparatus in 1784 to slow down free fall by a controllable ratio $(m_2 - m_1)/(m_2 + m_1)$ so gravity could be measured accurately with mechanical clocks. Today, Atwood machines, modified half-Atwood tables and movable-pulley hoists are the canonical proving ground for combining free-body diagrams with kinematic constraints.

## Definition

In an ideal pulley system, ropes are massless and inextensible and pulleys are massless and frictionless, so tension $T \ge 0$ ($\text{N}$) is uniform throughout any single continuous cord. For a standard Atwood machine, masses $m_1 > 0$ and $m_2 > 0$ ($\text{kg}$) hang from opposite ends of a cord over a fixed ceiling pulley in uniform gravity $g > 0$ ($\text{m/s}^2$). Choosing $+y_1$ upward for $m_1$ and $+y_2$ downward for $m_2$ aligns the rope constraint so both share one scalar acceleration $a = a_1 = a_2$.

## Ideal Atwood machine acceleration and tension

Writing Newton's second law for each hanging block ($T - m_1 g = m_1 a$ and $m_2 g - T = m_2 a$) and solving simultaneously yields
$$a = \frac{m_2 - m_1}{m_1 + m_2}g, \qquad T = \frac{2m_1 m_2}{m_1 + m_2}g.$$
Notice that the tension is the harmonic mean of the two weights: it always lies strictly between $m_1 g$ and $m_2 g$ whenever $m_1 \neq m_2$, pulling the lighter mass upward while slowing the heavier mass's descent.

## Modified Atwood machine on horizontal and inclined planes

When block $m_1$ slides along a horizontal table (with kinetic friction coefficient $\mu_k$, or smooth if $\mu_k = 0$) and connects over a corner pulley to hanging mass $m_2$, the rope forces equal acceleration magnitudes $a$ for both blocks:
$$a = \frac{m_2 - \mu_k m_1}{m_1 + m_2}g \quad (\text{for } m_2 > \mu_s m_1), \qquad T = m_2(g - a) = \frac{m_1 m_2 (1 + \mu_k)}{m_1 + m_2}g.$$
If $m_1$ instead rests on a frictionless ramp of angle $\theta$, the driving term becomes $(m_2 - m_1\sin\theta)g/(m_1 + m_2)$.

## Movable pulleys with unequal accelerations

When a single rope wraps around a movable pulley carrying mass $m_2$ while its other end attaches to mass $m_1$ (constraint $y_1 + 2y_2 = L_{\text{eff}}$), the accelerations satisfy $a_1 = -2a_2$, while the massless movable pulley enforces a force balance of $2T$ upward on $m_2$ against $T$ upward on $m_1$. Combining Newton's second law on both blocks with the 2:1 kinematic ratio solves both accelerations and $T$ directly.

## Derivation

For the standard Atwood machine with $m_2 > m_1$, take $+y$ upward on $m_1$ and downward on $m_2$. The two equations of motion are
$$T - m_1 g = m_1 a, \qquad m_2 g - T = m_2 a.$$
Adding them eliminates $T$: $(m_2 - m_1)g = (m_1 + m_2)a \implies a = g(m_2 - m_1)/(m_1 + m_2)$. Substituting $a$ back into the first equation yields
$$T = m_1(g + a) = m_1 g\left(1 + \frac{m_2 - m_1}{m_1 + m_2}\right) = \frac{2m_1 m_2}{m_1 + m_2}g.$$
The ceiling support must balance two downward rope strands, so the ceiling hook bears $F_{\text{hook}} = 2T = 4m_1 m_2 g/(m_1 + m_2) \le (m_1 + m_2)g$.

## Worked example

An ideal Atwood machine suspends $m_1 = 3\text{ kg}$ and $m_2 = 7\text{ kg}$ over a frictionless massless pulley with $g = 10\text{ m/s}^2$. Find the acceleration magnitude $a$, the rope tension $T$ and the upward force supported by the ceiling hook.

Compute the acceleration:
$$a = \frac{m_2 - m_1}{m_1 + m_2}g = \frac{7 - 3}{3 + 7}(10\text{ m/s}^2) = \frac{4}{10}(10) = 4\text{ m/s}^2.$$
Compute the tension:
$$T = \frac{2m_1 m_2}{m_1 + m_2}g = \frac{2(3)(7)}{10}(10) = 42\text{ N}.$$
Verify with each block separately: for $m_1$, $T - m_1 g = 42 - 30 = 12 = 3(4)\text{ N}$; for $m_2$, $m_2 g - T = 70 - 42 = 28 = 7(4)\text{ N}$. The ceiling hook supports $2T = 84\text{ N}$, which is strictly less than the static total weight $(3 + 7)(10) = 100\text{ N}$ because the system's center of mass accelerates downward.

## Limiting cases and validity

When $m_1 = m_2 = m$, $a = 0$, $T = mg$ and $F_{\text{hook}} = 2mg$. When $m_2 \gg m_1$, $a \to g$ (free fall of $m_2$) and $T \to 2m_1 g$ (twice the lighter block's weight, since $m_1$ accelerates upward at $g$). If the pulley has non-negligible rotational inertia $I$ and radius $R$, the two tensions differ ($T_2 - T_1 = I a / R^2$), adding an effective mass $I/R^2$ to the denominator of $a$.

### Common mistake

Students frequently set the tension in a modified Atwood machine equal to the hanging weight $T = m_2 g$. If $T$ equaled $m_2 g$, the hanging block would have zero net force and could never accelerate downward! Whenever $m_2$ accelerates downward at $a > 0$, tension is strictly smaller: $T = m_2(g - a) < m_2 g$.

## Related concepts

This lesson builds on Free-body diagrams and force decomposition and Kinematic constraints and degrees of freedom. It connects directly to Rigid-body rotation and rolling without slipping and Lagrangian mechanics for physical systems.
