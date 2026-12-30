# Generalized coordinates and virtual work

Newton's second law forces you to track unknown tension and normal forces along every wire, hinge and rolling contact even when you never want to know them. Analytical mechanics bypasses constraint forces completely by choosing independent generalized coordinates $q_1, \dots, q_n$ that satisfy all holonomic constraints automatically, then projecting active forces through d'Alembert's principle of virtual work—where ideal constraint forces vanish identically because they act perpendicular to every allowed virtual displacement.

## Definition

For a system with $n = dN - m$ degrees of freedom, generalized coordinates $q_1, \dots, q_n$ uniquely specify every particle's position $\mathbf{r}_\alpha = \mathbf{r}_\alpha(q_1, \dots, q_n, t)$ (coordinates need not have length units: angles are dimensionless, areas have $[L]^2$). A virtual displacement $\delta\mathbf{r}_\alpha = \sum_{j=1}^n \frac{\partial\mathbf{r}_\alpha}{\partial q_j}\delta q_j$ is an infinitesimal configuration shift consistent with constraints at frozen time ($\delta t = 0$). The virtual work of active forces is $\delta W = \sum_\alpha \mathbf{F}_\alpha\cdot\delta\mathbf{r}_\alpha = \sum_{j=1}^n Q_j\delta q_j$, defining the generalized force
$$Q_j = \sum_{\alpha=1}^{N} \mathbf{F}_\alpha \cdot \frac{\partial\mathbf{r}_\alpha}{\partial q_j}.$$

## Independent generalized coordinates and velocity mapping

Differentiating $\mathbf{r}_\alpha(q, t)$ via the chain rule expresses every particle velocity in terms of generalized velocities $\dot{q}_j$:
$$\mathbf{v}_\alpha = \sum_{j=1}^{n} \frac{\partial\mathbf{r}_\alpha}{\partial q_j}\dot{q}_j + \frac{\partial\mathbf{r}_\alpha}{\partial t}.$$
For example, a planar double pendulum uses just two angles $(\theta_1, \theta_2)$ instead of four Cartesian coordinates $(x_1, y_1, x_2, y_2)$ and two rod tensions.

## Generalized forces and dimensional matching

Because $Q_j\delta q_j$ always has units of energy ($\text{J}$), the SI unit of $Q_j$ depends on $q_j$: if $q_j$ is a length ($\text{m}$), $Q_j$ is a force ($\text{N}$); if $q_j$ is an angle (rad), $Q_j$ is a torque ($\text{N}\cdot\text{m}$). For conservative forces deriving from $U(q_1, \dots, q_n)$, $Q_j = -\partial U/\partial q_j$ automatically.

## Principle of virtual work for static equilibrium

For any system with ideal (frictionless, rigid) constraints in static equilibrium, constraint forces do zero virtual work ($\sum_\alpha \mathbf{R}_\alpha\cdot\delta\mathbf{r}_\alpha = 0$), so equilibrium holds if and only if $\delta W = 0$ for every independent $\delta q_j$—equivalently, $Q_j = 0$ for all $j = 1, \dots, n$.

## Derivation

At static equilibrium, total force on each particle vanishes: $\mathbf{F}_\alpha^{\text{act}} + \mathbf{R}_\alpha = \mathbf{0}$. Dotting with any constraint-respecting virtual displacement $\delta\mathbf{r}_\alpha$ and summing over $\alpha$ gives
$$\sum_\alpha \mathbf{F}_\alpha^{\text{act}}\cdot\delta\mathbf{r}_\alpha + \sum_\alpha \mathbf{R}_\alpha\cdot\delta\mathbf{r}_\alpha = 0.$$
Ideal constraints (smooth rails, taut inextensible ropes, rolling without slip) satisfy $\sum_\alpha \mathbf{R}_\alpha\cdot\delta\mathbf{r}_\alpha = 0$. Substituting $\delta\mathbf{r}_\alpha = \sum_j (\partial\mathbf{r}_\alpha/\partial q_j)\delta q_j$ yields $\sum_{j=1}^n Q_j\delta q_j = 0$. Because the $\delta q_j$ are independent, every $Q_j$ must vanish separately.

## Worked example

Two blocks of mass $m_1 = 5\text{ kg}$ (on a smooth ramp at $\sin\theta = 3/5$) and $m_2$ (hanging vertically) are joined by a taut cord over a pulley ($g = 10\text{ m/s}^2$). Use the single generalized coordinate $s$ (distance $m_1$ moves up the ramp) and virtual work to find the equilibrium mass $m_2$, and also compute the generalized force $Q_\theta$ on a pendulum of mass $m = 3\text{ kg}$, length $\ell = 2\text{ m}$ at $\sin\theta = 1/2$.

For the ramp-pulley pair, a virtual displacement $\delta s$ lifts $m_1$ by $\delta y_1 = \delta s\sin\theta$ and lowers $m_2$ by $\delta y_2 = -\delta s$. Virtual work is $\delta W = (-m_1 g\sin\theta + m_2 g)\delta s = 0$, giving $m_2 = m_1\sin\theta = 5(3/5) = 3\text{ kg}$ without ever solving for cord tension! For the pendulum, $U(\theta) = -mg\ell\cos\theta$, so
$$Q_\theta = -\frac{\partial U}{\partial\theta} = -mg\ell\sin\theta = -(3)(10)(2)(1/2) = -30\text{ N}\cdot\text{m}.$$
Dimensional check: $Q_\theta\delta\theta$ has units $(\text{N}\cdot\text{m})(1) = \text{J}$.

## Limiting cases and validity

When $q_1 = x, q_2 = y, q_3 = z$ (unconstrained Cartesian coordinates), $Q_x = F_x, Q_y = F_y, Q_z = F_z$. Virtual work drops sliding friction only when the constraint is ideal; if kinetic friction acts along a guide rail, friction does nonzero virtual work and must be included inside the active generalized force $Q_j$.

### Common mistake

Students often confuse a virtual displacement $\delta\mathbf{r}$ with the actual displacement $d\mathbf{r} = \mathbf{v}\,dt$ when a constraint moves in time (like a rising elevator floor). Real normal force does work along $d\mathbf{r}$, whereas virtual displacement freezes time ($\delta t = 0$), keeping $\mathbf{R}\cdot\delta\mathbf{r} = 0$.

## Related concepts

This lesson builds on Kinematic constraints and degrees of freedom and Mechanical work and the work-energy theorem. It leads directly to Lagrangian mechanics for physical systems.
