# Cyclic coordinates and physical conservation laws

Why are linear momentum, angular momentum and energy conserved across every corner of physics? Emmy Noether's theorem reveals the profound answer: every continuous symmetry of the Lagrangian generates an exact conservation law. Whenever a generalized coordinate $q_k$ does not appear explicitly in $L$ (a cyclic or ignorable coordinate), its conjugate momentum $p_k$ is automatically conserved—immediately reducing the dimensionality of the problem and exposing deep links between space-time geometry and dynamics.

## Definition

A generalized coordinate $q_k$ is cyclic (or ignorable) if $\partial L / \partial q_k = 0$ identically, even though $\dot{q}_k$ appears in $L$. Its conjugate canonical momentum is $p_k = \partial L / \partial \dot{q}_k$. The Jacobi energy function (Hamiltonian in $(q, \dot{q})$ variables, in joules) is
$$h(q, \dot{q}, t) = \sum_{j=1}^{n} \dot{q}_j\frac{\partial L}{\partial \dot{q}_j} - L.$$
When $\partial L / \partial t = 0$ (time-translation symmetry), $h$ is strictly conserved ($dh/dt = 0$).

## Cyclic coordinates and conjugate momentum conservation

From the Euler-Lagrange equation $\frac{d}{dt}(\partial L/\partial \dot{q}_k) = \partial L/\partial q_k = 0$, every cyclic coordinate gives an exact first integral $p_k = \partial L/\partial \dot{q}_k = \text{const}$. Spatial translation symmetry ($x$ cyclic) conserves linear momentum $p_x$; rotational symmetry around an axis ($\theta$ cyclic) conserves angular momentum $p_\theta = m r^2\dot{\theta}$ (or $(m_1 r_1^2 + I)\dot{\theta}$).

## Time-translation symmetry and the Jacobi energy integral

Whenever $L$ has no explicit time dependence ($\partial L/\partial t = 0$), $h = \sum_j \dot{q}_j p_j - L$ is conserved. If $T$ is a homogeneous quadratic function of $\dot{q}$ (scleronomic constraints) and $U$ is velocity-independent, Euler's homogeneous function theorem gives $\sum_j \dot{q}_j(\partial T/\partial \dot{q}_j) = 2T$, so $h = 2T - (T - U) = T + U = E$. For a bead on a steadily rotating wire ($\dot{\Omega} = 0$), $h = \frac{1}{2}m\dot{r}^2 + U - \frac{1}{2}m\Omega^2 r^2$ is conserved even though lab mechanical energy $T + U$ is NOT!

## Noether's theorem and continuous symmetry generators

Under a continuous infinitesimal symmetry $q_j \to q_j + \epsilon\eta_j(q)$ leaving $L$ invariant ($\delta L = 0$), Noether's theorem yields the conserved charge
$$Q_{\text{Noether}} = \sum_{j=1}^{n} \frac{\partial L}{\partial \dot{q}_j}\eta_j(q) = \text{const}.$$
For example, a helical symmetry $z \to z + \epsilon a$, $\phi \to \phi + \epsilon$ conserves the combined screw momentum $a p_z + p_\phi$ even when neither $p_z$ nor $p_\phi$ is conserved alone.

## Derivation

Compute the total time derivative of $h = \sum_j \dot{q}_j (\partial L/\partial \dot{q}_j) - L$:
$$\frac{dh}{dt} = \sum_j \ddot{q}_j\frac{\partial L}{\partial \dot{q}_j} + \sum_j \dot{q}_j\frac{d}{dt}\!\left(\frac{\partial L}{\partial \dot{q}_j}\right) - \sum_j \frac{\partial L}{\partial q_j}\dot{q}_j - \sum_j \frac{\partial L}{\partial \dot{q}_j}\ddot{q}_j - \frac{\partial L}{\partial t}.$$
The first and fourth sums cancel identically. Replacing $\frac{d}{dt}(\partial L/\partial \dot{q}_j)$ with $\partial L/\partial q_j$ by the Euler-Lagrange equations cancels the second and third sums, leaving
$$\frac{dh}{dt} = -\frac{\partial L}{\partial t}.$$
Thus $\partial L/\partial t = 0 \implies dh/dt = 0$.

## Worked example

A particle of mass $m = 2\text{ kg}$ moves on the frictionless surface of a vertical cylinder of radius $R = 3\text{ m}$ under a helical potential $U(\phi, z) = c(z - 2\phi)$ (so $L = \frac{1}{2}m(R^2\dot{\phi}^2 + \dot{z}^2) - c(z - 2\phi)$). At $t = 0$, $\dot{\phi}_0 = 4\text{ rad/s}$ and $\dot{z}_0 = 5\text{ m/s}$. Identify the continuous symmetry, compute the conserved Noether charge $Q$ and find $\dot{\phi}$ at a later instant when $\dot{z} = 14\text{ m/s}$.

Shifting $\phi \to \phi + \epsilon$ and $z \to z + 2\epsilon$ leaves $z - 2\phi$ and $L$ strictly invariant, so $\eta_\phi = 1$ and $\eta_z = 2$. Compute canonical momenta: $p_\phi = m R^2\dot{\phi} = 2(9)\dot{\phi} = 18\dot{\phi}$ and $p_z = m\dot{z} = 2\dot{z}$. The conserved Noether charge is
$$Q = p_\phi(1) + p_z(2) = 18\dot{\phi} + 4\dot{z}.$$
At $t = 0$, $Q = 18(4) + 4(5) = 72 + 20 = 92\text{ kg}\cdot\text{m}^2/\text{s}$. When $\dot{z} = 14\text{ m/s}$, $18\dot{\phi} + 4(14) = 92 \implies 18\dot{\phi} = 36 \implies \dot{\phi} = 2\text{ rad/s}$.

## Limiting cases and validity

If $c = 0$ (free cylinder), both $\phi$ and $z$ are independently cyclic, conserving $p_\phi$ and $p_z$ separately. When $L$ depends explicitly on $t$ (such as a pendulum whose length $\ell(t)$ is being shortened by hand), $\partial L/\partial t \neq 0$ and $h$ is NOT conserved. Notice that canonical momentum $p_j$ does not equal mechanical momentum $m\dot{x}_j$ in the presence of velocity-dependent magnetic potentials ($p_x = m\dot{x} + q A_x$).

### Common mistake

Students frequently assume $h = T + U$ always holds whenever $\partial L/\partial t = 0$. Whenever constraints move steadily in time (such as a bead on a wire rotating at constant $\Omega$), $T$ contains a term independent of $\dot{q}$, so $h = T_2 - T_0 + U \neq T + U$: $h$ is conserved while lab energy $T + U$ varies!

## Related concepts

This lesson builds on Lagrangian mechanics for physical systems and Noether's theorem. It directly connects to Hamiltonian dynamics and phase space and Central-force reduction and effective potential.
