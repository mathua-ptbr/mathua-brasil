# Lagrangian mechanics for physical systems

Joseph-Louis Lagrange reformulated all of classical mechanics around one scalar function—the Lagrangian $L = T - U$, kinetic energy minus potential energy—eliminating vector free-body diagrams and unknown constraint forces in a single stroke. Whether you are deriving the motion of a pendulum hanging from a moving cart, a bead on a spinning cone or a planetary orbit in polar coordinates, the Euler-Lagrange equations take the exact same coordinate-invariant form in every generalized coordinate system.

## Definition

For a holonomic conservative mechanical system with $n$ generalized coordinates $q = (q_1, \dots, q_n)$ and generalized velocities $\dot{q} = (\dot{q}_1, \dots, \dot{q}_n)$, the Lagrangian ($\text{J}$, dimension $[M][L]^2[T]^{-2}$) is $L(q, \dot{q}, t) = T(q, \dot{q}, t) - U(q, t)$. The action functional is $S[q] = \int_{t_1}^{t_2} L(q, \dot{q}, t)\,dt$ ($\text{J}\cdot\text{s}$). Hamilton's principle ($\delta S = 0$ with fixed endpoints) yields the Euler-Lagrange equations:
$$\frac{d}{dt}\!\left(\frac{\partial L}{\partial \dot{q}_j}\right) - \frac{\partial L}{\partial q_j} = 0 \qquad (j = 1, \dots, n).$$
Here $p_j = \partial L/\partial \dot{q}_j$ is the generalized (canonical) momentum conjugate to $q_j$.

## Building the Lagrangian in generalized coordinates

Writing $L = T - U$ requires only scalar speeds squared (never accelerations!) and scalar potential energies. In polar coordinates, $L = \frac{1}{2}m(\dot{r}^2 + r^2\dot{\theta}^2) - U(r, \theta)$. For a compound system such as an Atwood machine with coordinate $x$, $L = \frac{1}{2}(m_1 + m_2)\dot{x}^2 + (m_2 - m_1)gx$.

## Canonical momenta and Euler-Lagrange equations of motion

Differentiating $L$ with respect to $\dot{q}_j$ yields canonical momentum $p_j$ (linear momentum $m\dot{x}$ for Cartesian $x$, angular momentum $mr^2\dot{\theta}$ for polar $\theta$). Applying $\frac{d}{dt}(\partial L/\partial \dot{q}_j) = \partial L/\partial q_j$ directly outputs the exact second-order equations of motion without drawing a single reaction force.

## Coupled constrained systems without reaction forces

For a pendulum of mass $m$ and length $\ell$ hanging from a frictionless cart of mass $M$ at position $x$, writing $T$ and $U$ in $(x, \theta)$ gives the coupled acceleration equations automatically—solving in five lines what takes pages of tension-elimination in Newtonian force diagrams.

## Derivation

Vary the action $S[q] = \int_{t_1}^{t_2} L(q, \dot{q}, t)\,dt$ by $q_j(t) \to q_j(t) + \delta q_j(t)$ with fixed endpoints $\delta q_j(t_1) = \delta q_j(t_2) = 0$:
$$\delta S = \int_{t_1}^{t_2} \sum_{j=1}^{n} \left(\frac{\partial L}{\partial q_j}\delta q_j + \frac{\partial L}{\partial \dot{q}_j}\delta\dot{q}_j\right)dt.$$
Integrate the second term by parts using $\delta\dot{q}_j = d(\delta q_j)/dt$; the boundary term $[\frac{\partial L}{\partial \dot{q}_j}\delta q_j]_{t_1}^{t_2}$ vanishes:
$$\delta S = \int_{t_1}^{t_2} \sum_{j=1}^{n} \left(\frac{\partial L}{\partial q_j} - \frac{d}{dt}\frac{\partial L}{\partial \dot{q}_j}\right)\delta q_j\,dt = 0.$$
Since the $\delta q_j(t)$ are independent and arbitrary on $(t_1, t_2)$, each integrand bracket must vanish identically.

## Worked example

Consider an Atwood machine with masses $m_1 = 4\text{ kg}$ and $m_2 = 6\text{ kg}$ ($g = 10\text{ m/s}^2$) parameterized by the downward displacement $x$ of $m_2$ (so $m_1$ moves upward by $x$). Construct $L(x, \dot{x})$, find the canonical momentum $p_x$ and derive $\ddot{x}$.

Kinetic energy is $T = \frac{1}{2}m_1\dot{x}^2 + \frac{1}{2}m_2\dot{x}^2 = \frac{1}{2}(4 + 6)\dot{x}^2 = 5\dot{x}^2$. Potential energy is $U = m_1 g x - m_2 g x = (4 - 6)(10)x = -20x$. Thus $L = T - U = 5\dot{x}^2 + 20x$. Compute derivatives:
$$p_x = \frac{\partial L}{\partial\dot{x}} = 10\dot{x}, \qquad \frac{\partial L}{\partial x} = 20\text{ N}.$$
The Euler-Lagrange equation gives $\frac{d}{dt}(10\dot{x}) = 20 \implies 10\ddot{x} = 20 \implies \ddot{x} = 2\text{ m/s}^2$, matching $g(m_2 - m_1)/(m_1 + m_2) = 10(2)/10 = 2\text{ m/s}^2$ without ever introducing tension $T$.

## Limiting cases and validity

Adding any total time derivative $dF(q, t)/dt$ to $L$ changes the action only by a constant boundary term $F(t_2) - F(t_1)$ and leaves the Euler-Lagrange equations completely unchanged. When nonconservative generalized forces $Q_j^{\text{nc}}$ act, the right-hand side becomes $\frac{d}{dt}(\partial L/\partial \dot{q}_j) - \partial L/\partial q_j = Q_j^{\text{nc}}$.

### Common mistake

Students frequently write $L = T + U$ (total mechanical energy) instead of $L = T - U$, flipping the sign of every conservative force and turning a restoring harmonic oscillator into an exponentially exploding runaway! Always check $L = T - U$ on a 1D spring: $\frac{d}{dt}(m\dot{x}) - (-kx) = m\ddot{x} + kx = 0$.

## Related concepts

This lesson builds on Generalized coordinates and virtual work and The variational Euler-Lagrange equation. It prepares Cyclic coordinates and physical conservation laws and Hamiltonian dynamics and phase space.
