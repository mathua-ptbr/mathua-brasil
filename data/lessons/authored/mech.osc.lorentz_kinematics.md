# Special relativity and Lorentz transformations

Maxwell's equations predicted that light travels in vacuum at one universal speed $c$, regardless of how fast the source or observer moves—shattering Galilean velocity addition and absolute Newtonian time. Albert Einstein resolved the paradox in 1905 with two postulates: physical laws take the same form in every inertial frame and $c$ is invariant for every inertial observer. From those two principles emerge the Lorentz transformations, time dilation, length contraction, relativistic velocity addition and the invariant spacetime interval.

## Definition

Let inertial frame $S'$ move at constant velocity $v$ ($|v| < c$) along the $+x$-axis relative to inertial frame $S$, with origins coinciding at $t = t' = 0$. Define dimensionless speed $\beta = v/c$ ($|\beta| < 1$) and Lorentz factor $\gamma = 1/\sqrt{1 - \beta^2} \ge 1$ (dimensionless). In standard configuration (with $c \approx 3.0 \times 10^8\text{ m/s}$ or natural units $c = 1$), the Lorentz transformation between event coordinates $(ct, x, y, z)$ in $S$ and $(ct', x', y', z')$ in $S'$ is
$$x' = \gamma(x - v t), \qquad t' = \gamma\left(t - \frac{v x}{c^2}\right), \qquad y' = y, \qquad z' = z.$$

## Time dilation, length contraction and spacetime intervals

A clock at rest in $S'$ ticks proper time $\Delta\tau = \Delta t'$ at one location ($\Delta x' = 0$); frame $S$ measures a longer dilated time $\Delta t = \gamma\Delta\tau$. A rod of proper rest length $L_0$ aligned along the motion in $S'$ has contracted simultaneous length $L = L_0/\gamma$ in $S$. Every inertial observer agrees identically on the Minkowski spacetime interval:
$$(\Delta s)^2 = (c\Delta t)^2 - (\Delta x)^2 - (\Delta y)^2 - (\Delta z)^2 = (c\Delta t')^2 - (\Delta x')^2 - (\Delta y')^2 - (\Delta z')^2.$$

## Lorentz coordinate boosts and relativity of simultaneity

Two events occurring simultaneously in $S$ ($\Delta t = 0$) at separation $\Delta x \neq 0$ are NOT simultaneous in $S'$: $\Delta t' = -\gamma v\Delta x / c^2$. The inverse transformation from $S'$ back to $S$ simply replaces $v$ by $-v$: $x = \gamma(x' + v t')$, $t = \gamma(t' + v x'/c^2)$.

## Relativistic velocity addition

Differentiating the Lorentz boost equations yields Einstein's collinear velocity composition law connecting velocity $u'$ in $S'$ to velocity $u$ in $S$:
$$u = \frac{u' + v}{1 + u'v/c^2}, \qquad u' = \frac{u - v}{1 - uv/c^2}.$$
Even if $u' = 0.8c$ and $v = 0.8c$, $u = 1.6c / 1.64 \approx 0.976c < c$ and setting $u' = c$ returns $u = c$ identically.

## Derivation

Require linearity, origin coincidence and light-cone invariance $(ct')^2 - x'^2 = (ct)^2 - x^2$ for a boost along $x$ where $x' = 0$ tracks $x = vt$. Write $x' = \gamma(x - vt)$ and $ct' = A ct + B x$. Substituting into $(ct')^2 - x'^2 = (ct)^2 - x^2$ and matching coefficients of $c^2 t^2$, $x^2$ and $ctx$ yields $A^2 - \gamma^2\beta^2 = 1$, $\gamma^2 - B^2 = 1$ and $AB + \gamma^2\beta = 0$. Solving gives $A = \gamma = (1 - \beta^2)^{-1/2}$ and $B = -\gamma\beta$, proving $ct' = \gamma(ct - \beta x)$ and $x' = \gamma(x - \beta ct)$. Dividing $dx = \gamma(dx' + v\,dt')$ by $dt = \gamma(dt' + (v/c^2)dx')$ immediately gives $u = (u' + v)/(1 + u'v/c^2)$.

## Worked example

An unstable muon is produced in the upper atmosphere and travels downward at speed $v = 0.8c$ ($\beta = 4/5$) with proper rest lifetime $\Delta\tau = 2.2\,\mu\text{s}$ ($2.2 \times 10^{-6}\text{ s}$). Find $\gamma$, the dilated lab lifetime $\Delta t$, the lab distance traveled and the contracted distance measured in the muon's own rest frame (use $c = 3 \times 10^8\text{ m/s}$).

Compute the Lorentz factor: $\gamma = 1/\sqrt{1 - (4/5)^2} = 1/\sqrt{9/25} = 5/3 \approx 1.67$. Dilated lab lifetime is $\Delta t = \gamma\Delta\tau = (5/3)(2.2\,\mu\text{s}) \approx 3.67\,\mu\text{s}$. Lab distance traveled is $d_{\text{lab}} = v\Delta t = (0.8 \times 3 \times 10^8)(3.6667 \times 10^{-6}) = 880\text{ m}$. In the muon frame, this slab of atmosphere is length-contracted to $d' = d_{\text{lab}}/\gamma = 880 / (5/3) = 528\text{ m}$, matching $v\Delta\tau = (2.4 \times 10^8)(2.2 \times 10^{-6}) = 528\text{ m}$!

## Limiting cases and validity

As $\beta = v/c \to 0$, $\gamma = 1 + \frac{1}{2}\beta^2 + O(\beta^4) \to 1$, recovering Galilean relativity $x' = x - vt$, $t' = t$ and $u = u' + v$. As $\beta \to 1^-$, $\gamma \to \infty$, time dilation diverges and length contracts to zero. Special relativity holds strictly in flat Minkowski spacetime (inertial frames without strong gravitational curvature); accelerating observers or strong gravity require general relativity.

### Common mistake

Students frequently multiply instead of dividing by $\gamma$ in length contraction, or invert $\Delta\tau$ and $\Delta t$ in time dilation. Anchor both rules with one check: proper time $\Delta\tau$ is always the SHORTEST time between two timelike events (measured by the single clock present at both), while proper length $L_0$ is always the LONGEST length (measured in the rod's rest frame).

## Related concepts

This lesson builds on Galilean relative velocity and frames and Matrix multiplication. It prepares Relativistic energy and four-momentum, Covariant Maxwell equations and field invariants and Lorentz group structure and SL(2,C) cover.
