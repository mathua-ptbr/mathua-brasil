# Mechanical work and the work-energy theorem

Tracking forces through curved paths and varying speeds often leads to tangled differential equations, yet asking how much energy a force transfers across a displacement cuts straight to the final speed. Mechanical work measures the cumulative component of force acting along a particle's path and the work-energy theorem proves that the net work performed by all forces equals the exact change in the particle's kinetic energy. This scalar integral law applies to conservative and dissipative forces alike in any inertial frame for constant-mass Newtonian bodies.

## Definition

For a particle of mass $m > 0$ ($\text{kg}$) moving along path $C$ from $\mathbf{r}_1$ to $\mathbf{r}_2$ under force $\mathbf{F}(\mathbf{r})$ ($\text{N}$), the mechanical work ($\text{J} = \text{N}\cdot\text{m} = \text{kg}\cdot\text{m}^2/\text{s}^2$, dimension $[M][L]^2[T]^{-2}$) is $W = \int_C \mathbf{F}\cdot d\mathbf{r}$. Kinetic energy is $K = \frac{1}{2}m v^2 \ge 0$ ($\text{J}$). Work is positive when $\mathbf{F}$ has a component along $d\mathbf{r}$, negative when it opposes $d\mathbf{r}$ and zero when $\mathbf{F} \perp d\mathbf{r}$.

## Work by constant and angled forces

When $\mathbf{F}$ is constant across straight displacement $\Delta\mathbf{r}$, the integral simplifies to the dot product $W = \mathbf{F}\cdot\Delta\mathbf{r} = F\Delta r\cos\theta$, where $\theta$ is the angle between $\mathbf{F}$ and $\Delta\mathbf{r}$. Normal forces on stationary surfaces and ideal centripetal forces always sit perpendicular to $d\mathbf{r}$ and therefore perform zero mechanical work.

## Work done by variable forces and springs

When force varies with position along one dimension, $W = \int_{x_1}^{x_2} F_x(x)\,dx$ equals the signed area under the force-displacement curve. For an ideal Hookean spring ($F_s = -kx$ with stiffness $k > 0$ in $\text{N/m}$), the work performed by the spring from $x_1$ to $x_2$ is $W_s = -\frac{1}{2}k(x_2^2 - x_1^2)$.

## Work-energy theorem for net speed change

Summing the work of every force acting on the particle yields the net work $W_{\text{net}} = \sum_i W_i$, which directly fixes the change in kinetic energy:
$$W_{\text{net}} = \Delta K = \frac{1}{2}m v_2^2 - \frac{1}{2}m v_1^2.$$

## Derivation

In an inertial frame, take the dot product of $\mathbf{F}_{\text{net}} = m\,d\mathbf{v}/dt$ with $d\mathbf{r} = \mathbf{v}\,dt$:
$$\mathbf{F}_{\text{net}}\cdot d\mathbf{r} = m\frac{d\mathbf{v}}{dt}\cdot\mathbf{v}\,dt = \frac{1}{2}m\frac{d}{dt}(\mathbf{v}\cdot\mathbf{v})\,dt = d\!\left(\frac{1}{2}m v^2\right).$$
Integrating from state 1 to state 2 yields $W_{\text{net}} = \frac{1}{2}m v_2^2 - \frac{1}{2}m v_1^2 = \Delta K$.

## Worked example

A cargo sled of mass $m = 8\text{ kg}$ starts at $v_1 = 2\text{ m/s}$ along a horizontal floor ($+x$ forward) and slides $\Delta x = 10\text{ m}$ under a horizontal tow force $F = 50\text{ N}$ while kinetic friction exerts $f_k = 26\text{ N}$ backward. Find the net work and final speed $v_2$.

The tow force does $W_F = (50\text{ N})(10\text{ m}) = 500\text{ J}$ and friction does $W_f = (-26\text{ N})(10\text{ m}) = -260\text{ J}$, so $W_{\text{net}} = 500 - 260 = 240\text{ J}$. Initial kinetic energy is $K_1 = \frac{1}{2}(8)(2)^2 = 16\text{ J}$. Thus $K_2 = K_1 + W_{\text{net}} = 16 + 240 = 256\text{ J}$, giving $v_2 = \sqrt{2(256)/8} = \sqrt{64} = 8\text{ m/s}$. Dimensional check: $\sqrt{\text{J}/\text{kg}} = \sqrt{\text{m}^2/\text{s}^2} = \text{m/s}$.

## Limiting cases and validity

If $W_{\text{net}} = 0$, speed stays unchanged ($v_2 = v_1$) even along curved paths where direction turns continuously. If $F_{\text{net}} = 0$ everywhere, $\Delta K = 0$. The point-particle work-energy theorem does not account for internal deformation or thermal heating of deformable bodies and at relativistic speeds $K$ must be replaced by $(\gamma - 1)mc^2$.

### Common mistake

Students often compute work using only the applied pull force and set $W_F = \Delta K$, forgetting negative work done by friction or gravity. The theorem always equates $\Delta K$ to the net work of every force acting on the body.

## Related concepts

This lesson builds on Newton's second law and equation of motion and Line integrals. It prepares Mechanical power and energy transfer rate, Conservative forces and potential energy and Generalized coordinates and virtual work.
