# Equilibria and potential-energy stability

Place a marble at the bottom of a bowl and nudge it slightly: it rolls back and oscillates gently around the minimum. Balance the same marble atop an inverted bowl and the tiniest breath sends it tumbling away forever. Potential-energy analysis classifies every equilibrium point of a one-dimensional conservative system cleanly from its derivatives—and even predicts the exact frequency of small oscillations around any stable minimum without solving the full nonlinear equations.

## Definition

For a particle of mass $m > 0$ ($\text{kg}$) moving in a smooth 1D potential energy $U(x)$ ($\text{J}$), force is $F(x) = -U'(x)$ ($\text{N}$). A point $x_0$ is an equilibrium point if $F(x_0) = -U'(x_0) = 0$. The local curvature $k_{\text{eff}} = U''(x_0)$ has SI unit $\text{N/m} = \text{J/m}^2$ and dimension $[M][T]^{-2}$:
- If $U''(x_0) > 0$ (local minimum), $x_0$ is a stable equilibrium.
- If $U''(x_0) < 0$ (local maximum), $x_0$ is an unstable equilibrium.
- If $U''(x_0) = 0$ identically in a neighborhood (flat plateau), $x_0$ is neutral equilibrium; if $U''(x_0) = 0$ at an isolated point, higher derivatives determine stability.

## Locating equilibria from force zeros

Setting $U'(x) = 0$ finds all stationary points where a particle placed at rest stays at rest. Polynomial, rational and Lennard-Jones potentials often host multiple equilibria separated by potential barriers of height $\Delta U = U(x_{\text{max}}) - U(x_{\text{min}})$, which equals the minimum kinetic energy needed to escape a stable well.

## Second-derivative stability test and escape barriers

Evaluating $U''(x_0)$ classifies each root immediately. For a small displacement $\xi = x - x_0$, the restoring force is $F(\xi) \approx -U''(x_0)\xi$: positive $U''(x_0)$ drives the particle back toward $x_0$ (stable), while negative $U''(x_0)$ pushes it further away (unstable).

## Small-oscillation angular frequency near a minimum

Expanding $U(x)$ to second order around a stable minimum $x_0$ turns any smooth well into an effective harmonic oscillator of spring constant $k_{\text{eff}} = U''(x_0)$, yielding the small-oscillation angular frequency
$$\omega = \sqrt{\frac{U''(x_0)}{m}} \quad (\text{rad/s}).$$

## Derivation

Expand a smooth potential $U(x)$ in a Taylor series around an equilibrium $x_0$ (where $U'(x_0) = 0$) in terms of small displacement $\xi = x - x_0$:
$$U(x_0 + \xi) = U(x_0) + \frac{1}{2}U''(x_0)\xi^2 + O(\xi^3).$$
Differentiating with respect to $\xi$ gives $F = -\frac{dU}{d\xi} = -U''(x_0)\xi + O(\xi^2)$. Substituting into Newton's second law $m\ddot{\xi} = F$ and dropping $O(\xi^2)$ terms yields
$$m\ddot{\xi} + U''(x_0)\xi = 0 \implies \ddot{\xi} + \omega^2 \xi = 0, \qquad \omega = \sqrt{\frac{U''(x_0)}{m}}.$$
For $U''(x_0) > 0$, solutions are bounded sinusoids; for $U''(x_0) < 0$, $\xi(t)$ grows exponentially as $e^{\lambda t}$ with $\lambda = \sqrt{|U''(x_0)|/m}$.

## Worked example

A particle of mass $m = 2\text{ kg}$ moves in the potential $U(x) = x^3 - 12x$ (in joules, $x$ in meters). Find all equilibria, classify each as stable or unstable and compute the small-oscillation angular frequency $\omega$ at the stable minimum.

Differentiate: $U'(x) = 3x^2 - 12 = 0 \implies x^2 = 4 \implies x = -2\text{ m}$ and $x = 2\text{ m}$. Compute the second derivative: $U''(x) = 6x$. At $x = -2\text{ m}$, $U''(-2) = -12\text{ N/m} < 0$, so $x = -2\text{ m}$ is an unstable equilibrium ($U(-2) = 16\text{ J}$). At $x = 2\text{ m}$, $U''(2) = +12\text{ N/m} > 0$, so $x = 2\text{ m}$ is a stable equilibrium ($U(2) = -16\text{ J}$, barrier height $32\text{ J}$). The small-oscillation frequency around $x = 2\text{ m}$ is
$$\omega = \sqrt{\frac{U''(2)}{m}} = \sqrt{\frac{12\text{ N/m}}{2\text{ kg}}} = \sqrt{6} \approx 2.45\text{ rad/s}.$$
Dimensional check: $\sqrt{(\text{kg}\cdot\text{s}^{-2})/\text{kg}} = \text{s}^{-1} = \text{rad/s}$.

## Limiting cases and validity

When $U(x) = \frac{1}{2}kx^2$, higher derivatives vanish identically and $\omega = \sqrt{k/m}$ is exact at all amplitudes. For general nonlinear potentials, the harmonic approximation holds only when $|\xi| \ll |U''(x_0)/U'''(x_0)|$; if $U''(x_0) = 0$ (such as $U(x) = c x^4$), the equilibrium is still stable (quartic minimum) yet $\omega \to 0$ and the period depends strongly on amplitude.

### Common mistake

Students frequently classify stability from the sign of $U(x_0)$ rather than the sign of $U''(x_0)$, assuming a negative potential value means stability. Adding $+100\text{ J}$ makes $U(x_0) > 0$ everywhere without changing a single force or stability property—only the curvature $U''(x_0)$ governs stability.

## Related concepts

This lesson builds on Conservation of mechanical energy and turning points and Applications: velocity and acceleration. It directly motivates Simple harmonic oscillator dynamics.
