# Conservation of mechanical energy and turning points

When only conservative forces do work on a system, kinetic energy and potential energy trade back and forth without a single joule vanishing—their sum, total mechanical energy $E = K + U$, remains strictly constant along the entire trajectory. Even without integrating Newton's second law, plotting $U(x)$ against the horizontal line $E$ immediately reveals where the particle moves fastest, where it stops and reverses direction (turning points) and which regions of space are classically forbidden.

## Definition

Total mechanical energy of a particle of mass $m > 0$ ($\text{kg}$) is $E = K + U = \frac{1}{2}m v^2 + U(\mathbf{r})$ ($\text{J}$, dimension $[M][L]^2[T]^{-2}$). When nonconservative work $W_{\text{nc}} = 0$, $E_1 = E_2$, i.e., $K_1 + U_1 = K_2 + U_2$. When friction or an applied thrust acts, $E_2 - E_1 = W_{\text{nc}}$. Because $K = E - U(x) = \frac{1}{2}m v^2 \ge 0$, motion is restricted to classically allowed intervals where $U(x) \le E$ and points where $U(x_t) = E$ ($v = 0$) are classical turning points.

## Conservation of mechanical energy in gravity and springs

A mass $m$ sliding on a smooth curved track from height $y_1$ at speed $v_1$ to height $y_2$ obeys $\frac{1}{2}m v_1^2 + m g y_1 = \frac{1}{2}m v_2^2 + m g y_2$, so $v_2 = \sqrt{v_1^2 + 2g(y_1 - y_2)}$ independent of track shape and mass. Coupling a block to a spring adds $\frac{1}{2}k x^2$ to $U$, letting us find maximum spring compression directly from initial kinetic and gravitational energy.

## Potential energy diagrams and classical turning points

On a 1D potential curve $U(x)$ with fixed total energy $E$, the particle's speed at any allowed position is
$$v(x) = \sqrt{\frac{2}{m}(E - U(x))}.$$
Whenever the particle hits a boundary $x_t$ where $U(x_t) = E$ and $U'(x_t) \neq 0$, its velocity drops to zero while the restoring force $F = -U'(x_t)$ pushes it back into the allowed region. Regions with $U(x) > E$ are classically forbidden.

## Energy balance with nonconservative work

When kinetic friction or an external engine performs work $W_{\text{nc}}$ alongside conservative forces, the extended energy balance reads
$$K_2 + U_2 = K_1 + U_1 + W_{\text{nc}}.$$
Friction always gives $W_{\text{nc}} = -f_k d < 0$, lowering mechanical energy $E$ by converting it into thermal energy.

## Derivation

Split net work in the work-energy theorem into conservative and nonconservative parts: $W_{\text{net}} = W_{\text{c}} + W_{\text{nc}} = \Delta K$. Substituting $W_{\text{c}} = -\Delta U$ gives
$$-\Delta U + W_{\text{nc}} = \Delta K \implies \Delta(K + U) = W_{\text{nc}}.$$
When $W_{\text{nc}} = 0$, $\Delta E = 0$, so $K + U = E$ is an exact constant of motion. Equivalently, differentiating $E = \frac{1}{2}m\dot{x}^2 + U(x)$ gives $dE/dt = \dot{x}(m\ddot{x} + U'(x)) = 0$ by Newton's second law $m\ddot{x} = -U'(x)$.

## Worked example

A block of mass $m = 4\text{ kg}$ slides at $v_1 = 6\text{ m/s}$ along a smooth horizontal track and hits an ideal spring of stiffness $k = 100\text{ N/m}$ fixed to a wall. Find the maximum compression $x_{\max}$ of the spring, and then find how far it compresses if a rough patch of kinetic friction $f_k = 20\text{ N}$ acts only during the compression.

Without friction, $W_{\text{nc}} = 0$ and total energy $E = \frac{1}{2}(4)(6)^2 = 72\text{ J}$. At the turning point ($v_2 = 0$), $\frac{1}{2}k x_{\max}^2 = 72 \implies 50 x_{\max}^2 = 72 \implies x_{\max} = \sqrt{1.44} = 1.2\text{ m}$. With friction $f_k = 20\text{ N}$ over compression $d > 0$, $\frac{1}{2}(100)d^2 = 72 - 20d \implies 50d^2 + 20d - 72 = 0 \implies 25d^2 + 10d - 36 = 0$. The positive root is $d = (-10 + \sqrt{100 + 3600})/50 = (-10 + \sqrt{3700})/50 \approx 1.02\text{ m}$. Dimensional check: $\sqrt{\text{J}/(\text{N/m})} = \text{m}$.

## Limiting cases and validity

When $k \to \infty$ (rigid wall), $x_{\max} = \sqrt{2E/k} \to 0$. When $f_k \to 0$, the quadratic reduces to $50d^2 = 72$, recovering $d = 1.2\text{ m}$. Mechanical energy conservation fails whenever time-dependent external constraints pump energy into the system (such as a moving wall) or inelastic collisions convert bulk kinetic energy into heat.

### Common mistake

Students sometimes equate gravitational potential energy change to $\frac{1}{2}k x^2$ when dropping a block onto a vertical spring, forgetting that the block continues falling an extra distance $x$ while compressing the spring! Total drop height is $h + x$, so $mg(h + x) = \frac{1}{2}k x^2$.

## Related concepts

This lesson builds on Conservative forces and potential energy. It underpins Equilibria and potential-energy stability, Elastic collisions in one and two dimensions, Rigid-body rotation and rolling without slipping and Bernoulli's equation along streamlines.
