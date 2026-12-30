# Hamiltonian dynamics and phase space

Whereas Lagrange described a system by $n$ second-order equations in positions and velocities $(q, \dot{q})$, William Rowan Hamilton transformed mechanics via a Legendre transform into $2n$ first-order symmetric equations in positions and canonical momenta $(q, p)$. In this $2n$-dimensional phase space, trajectories never cross, Hamiltonian flow preserves phase-space volume strictly (Liouville's theorem) and Poisson brackets provide the exact classical bridge to quantum commutators and statistical mechanics.

## Definition

Given Lagrangian $L(q, \dot{q}, t)$ and canonical momenta $p_j = \partial L/\partial \dot{q}_j$ (inverted to express $\dot{q}_j(q, p, t)$), the Hamiltonian ($\text{J}$, dimension $[M][L]^2[T]^{-2}$) is the Legendre transform
$$H(q, p, t) = \sum_{j=1}^{n} p_j\dot{q}_j - L(q, \dot{q}, t).$$
Hamilton's canonical equations of motion are
$$\dot{q}_j = \frac{\partial H}{\partial p_j}, \qquad \dot{p}_j = -\frac{\partial H}{\partial q_j} \qquad (j = 1, \dots, n).$$
For any two phase-space functions $f(q, p)$ and $g(q, p)$, the canonical Poisson bracket is $\{f, g\} = \sum_j\left(\frac{\partial f}{\partial q_j}\frac{\partial g}{\partial p_j} - \frac{\partial f}{\partial p_j}\frac{\partial g}{\partial q_j}\right)$.

## Legendre transform from Lagrangian to Hamiltonian

To form $H(q, p)$, every velocity $\dot{q}_j$ must be eliminated in favor of $p_j$. For a 1D particle with $L = \frac{1}{2}m\dot{x}^2 - U(x)$, $p = m\dot{x} \implies \dot{x} = p/m$, giving $H = p^2/(2m) + U(x)$. In polar coordinates, $p_r = m\dot{r}$ and $p_\theta = m r^2\dot{\theta}$, giving
$$H(r, \theta, p_r, p_\theta) = \frac{p_r^2}{2m} + \frac{p_\theta^2}{2mr^2} + U(r, \theta).$$

## Hamilton's equations and phase-space portraits

Hamilton's equations directly produce the vector field $(\dot{q}, \dot{p})$ at every point of phase space. For a harmonic oscillator $H = p^2/(2m) + \frac{1}{2}kq^2$, constant-$H$ contours are ellipses of semi-axes $a_q = \sqrt{2E/k}$ and $a_p = \sqrt{2mE}$, enclosing phase-space area $\mathcal{A} = \pi a_q a_p = 2\pi E/\omega$ (an adiabatic invariant!).

## Poisson brackets and Liouville's volume theorem

Any observable $f(q, p, t)$ evolves according to $df/dt = \{f, H\} + \partial f/\partial t$, so a time-independent $f$ is conserved if and only if $\{f, H\} = 0$. Because the phase-space velocity field $\mathbf{u} = (\dot{q}, \dot{p})$ is divergence-free:
$$\nabla_{q,p}\cdot\mathbf{u} = \sum_{j=1}^{n}\left(\frac{\partial\dot{q}_j}{\partial q_j} + \frac{\partial\dot{p}_j}{\partial p_j}\right) = \sum_{j=1}^{n}\left(\frac{\partial^2 H}{\partial q_j\partial p_j} - \frac{\partial^2 H}{\partial p_j\partial q_j}\right) = 0,$$
Liouville's theorem proves that the phase-space volume of any ensemble of states remains strictly incompressible under Hamiltonian flow.

## Derivation

Take the total differential of $H = \sum_j p_j\dot{q}_j - L(q, \dot{q}, t)$:
$$dH = \sum_j \left(p_j d\dot{q}_j + \dot{q}_j dp_j - \frac{\partial L}{\partial q_j}dq_j - \frac{\partial L}{\partial \dot{q}_j}d\dot{q}_j\right) - \frac{\partial L}{\partial t}dt.$$
Since $p_j = \partial L/\partial \dot{q}_j$, the $d\dot{q}_j$ terms cancel identically and the Euler-Lagrange equation replaces $\partial L/\partial q_j$ by $\dot{p}_j$:
$$dH = \sum_j (\dot{q}_j dp_j - \dot{p}_j dq_j) - \frac{\partial L}{\partial t}dt.$$
Comparing against $dH = \sum_j(\frac{\partial H}{\partial q_j}dq_j + \frac{\partial H}{\partial p_j}dp_j) + \frac{\partial H}{\partial t}dt$ immediately yields $\dot{q}_j = \partial H/\partial p_j$, $\dot{p}_j = -\partial H/\partial q_j$ and $\partial H/\partial t = -\partial L/\partial t$.

## Worked example

A particle of mass $m = 2\text{ kg}$ moves in 1D with Hamiltonian $H(q, p) = \frac{p^2}{4} + 9q^2$ (joules, so $k = 18\text{ N/m}$ and $\omega = \sqrt{18/2} = 3\text{ rad/s}$). Evaluate $(\dot{q}, \dot{p})$ at $(q, p) = (2\text{ m}, 8\text{ kg}\cdot\text{m/s})$, compute the total energy $E$ and find the phase-space area $\mathcal{A}$ enclosed by this trajectory.

Apply Hamilton's equations:
$$\dot{q} = \frac{\partial H}{\partial p} = \frac{p}{2} = \frac{8}{2} = 4\text{ m/s}, \qquad \dot{p} = -\frac{\partial H}{\partial q} = -18q = -18(2) = -36\text{ N}.$$
Evaluate energy: $E = 8^2/4 + 9(2)^2 = 16 + 36 = 52\text{ J}$. The enclosed phase-space area is
$$\mathcal{A} = \frac{2\pi E}{\omega} = \frac{2\pi(52)}{3} = \frac{104\pi}{3} \approx 108.91\text{ J}\cdot\text{s}.$$
Dimensional check: $q\cdot p$ has units $(\text{m})(\text{kg}\cdot\text{m/s}) = \text{J}\cdot\text{s}$, matching $E/\omega$.

## Limiting cases and validity

If $q_k$ is cyclic in $H$ ($\partial H/\partial q_k = 0$), $\dot{p}_k = 0$ immediately. When $\partial H/\partial t = 0$, $dH/dt = \{H, H\} = 0$ so $H$ is conserved. Note that the Legendre transform fails when the Hessian $\det(\partial^2 L/\partial \dot{q}_i\partial \dot{q}_j) = 0$ (singular Lagrangians, such as gauge theories, which require Dirac's constraint formalism) and Liouville volume conservation fails in dissipative damped systems where phase-space volume shrinks at rate $-2\gamma$.

### Common mistake

Students frequently leave velocities $\dot{q}$ inside $H(q, p)$ before differentiating, writing $\partial H/\partial q$ incorrectly when $p$ depends on $q$ (as in $p_\theta = m r^2\dot{\theta}$). Always express $H$ strictly as a function of $(q, p)$ alone before applying Hamilton's equations!

## Related concepts

This lesson builds on Lagrangian mechanics for physical systems and Hamilton's equations. It directly supports Symplectic manifolds and nondegenerate two-forms and Microcanonical ensemble and phase-space volume.
