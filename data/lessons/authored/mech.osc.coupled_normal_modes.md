# Coupled oscillators and normal modes

Connect two pendulums with a light spring and pull one aside: it swings for a few cycles, slows to a complete halt as its energy drains into the second pendulum, then steals the energy right back in mesmerizing beats! Though individual coordinates look complicated, every linear coupled system decomposes into a set of independent collective motions called normal modes, where every mass oscillates sinusoidally at one shared normal frequency with fixed amplitude ratios.

## Definition

For $N$ coupled masses with displacement vector $\mathbf{x} = (x_1, \dots, x_N)^T$ ($\text{m}$), symmetric positive-definite mass matrix $\mathbf{M}$ ($\text{kg}$) and symmetric stiffness matrix $\mathbf{K}$ ($\text{N/m}$), the linearized equations of motion are $\mathbf{M}\ddot{\mathbf{x}} + \mathbf{K}\mathbf{x} = \mathbf{0}$. Trying a normal mode $\mathbf{x}(t) = \mathbf{a}\cos(\omega t + \phi)$ yields the generalized eigenvalue problem
$$(\mathbf{K} - \omega^2\mathbf{M})\mathbf{a} = \mathbf{0}, \qquad \det(\mathbf{K} - \omega^2\mathbf{M}) = 0.$$
Each eigenvalue $\omega_\alpha^2 \ge 0$ gives a normal frequency $\omega_\alpha$ ($\text{rad/s}$), and its eigenvector $\mathbf{a}_\alpha$ specifies the relative displacements in mode $\alpha$.

## Two-mass symmetric coupled oscillator

Two identical masses $m$ connected to fixed walls by outer springs $k$ and to each other by a central coupling spring $k_c$ obey $m\ddot{x}_1 = -kx_1 - k_c(x_1 - x_2)$ and $m\ddot{x}_2 = -kx_2 - k_c(x_2 - x_1)$. Adding and subtracting decouples the system into two normal modes:
- Symmetric in-phase mode ($x_1 = x_2$, central spring unstretched): $\omega_1 = \sqrt{k/m}$.
- Antisymmetric out-of-phase mode ($x_1 = -x_2$, central spring doubly compressed): $\omega_2 = \sqrt{(k + 2k_c)/m}$.

## Normal coordinates, superposition and beat frequency

Defining normal coordinates $q_1 = (x_1 + x_2)/\sqrt{2}$ and $q_2 = (x_1 - x_2)/\sqrt{2}$ turns the coupled system into two uncoupled 1D oscillators: $\ddot{q}_1 + \omega_1^2 q_1 = 0$ and $\ddot{q}_2 + \omega_2^2 q_2 = 0$. Releasing mass 1 from $x_1(0) = A, x_2(0) = 0$ excites both modes equally, producing energy-exchange beats at envelope beat frequency $\omega_{\text{beat}} = |\omega_2 - \omega_1|$ (full energy transfer in time $t_{\text{transfer}} = \pi/|\omega_2 - \omega_1|$).

## Free molecular modes and zero-frequency translation

For a free diatomic molecule (two masses $m_1, m_2$ joined by spring $k$ with no walls), $\det(\mathbf{K} - \omega^2\mathbf{M}) = 0$ yields one zero-frequency rigid translation mode ($\omega_1 = 0$, $x_1 = x_2$) and one internal stretch mode with reduced mass $\mu = m_1 m_2/(m_1 + m_2)$:
$$\omega_2 = \sqrt{\frac{k}{\mu}} = \sqrt{k\left(\frac{1}{m_1} + \frac{1}{m_2}\right)}.$$

## Derivation

For two equal masses $m$ with wall springs $k$ and coupling spring $k_c$, the matrices are $\mathbf{M} = m\mathbf{1}$ and $\mathbf{K} = \begin{pmatrix} k + k_c & -k_c \\ -k_c & k + k_c \end{pmatrix}$. Setting $\det(\mathbf{K} - m\omega^2\mathbf{1}) = 0$ gives
$$(k + k_c - m\omega^2)^2 - k_c^2 = 0 \implies k + k_c - m\omega^2 = \pm k_c.$$
Choosing $+k_c$ gives $m\omega_1^2 = k$ with eigenvector $(1, 1)^T$; choosing $-k_c$ gives $m\omega_2^2 = k + 2k_c$ with eigenvector $(1, -1)^T$. Since $\mathbf{K}$ is symmetric, distinct eigenvectors are strictly orthogonal under $\mathbf{M}$ ($\mathbf{a}_1^T\mathbf{M}\mathbf{a}_2 = 0$).

## Worked example

Two identical carts of mass $m = 2\text{ kg}$ are tied to walls by outer springs $k = 18\text{ N/m}$ and linked by a center spring $k_c = 16\text{ N/m}$. Find both normal frequencies $\omega_1$ and $\omega_2$ and the beat transfer time $t_{\text{transfer}}$ when one cart is pulled aside and released from rest.

Compute the symmetric mode frequency: $\omega_1 = \sqrt{k/m} = \sqrt{18/2} = \sqrt{9} = 3\text{ rad/s}$. Compute the antisymmetric mode frequency:
$$\omega_2 = \sqrt{\frac{k + 2k_c}{m}} = \sqrt{\frac{18 + 32}{2}} = \sqrt{25} = 5\text{ rad/s}.$$
The beat difference is $\omega_2 - \omega_1 = 5 - 3 = 2\text{ rad/s}$, so complete energy transfer from cart 1 to cart 2 occurs at $t_{\text{transfer}} = \pi/(\omega_2 - \omega_1) = \pi/2 \approx 1.57\text{ s}$. Dimensional check: $\sqrt{(\text{N/m})/\text{kg}} = \text{rad/s}$.

## Limiting cases and validity

When $k_c \to 0$, $\omega_2 \to \omega_1 = \sqrt{k/m}$ and the two oscillators become independent (infinite transfer time). When $k \to 0$ (no walls), $\omega_1 = 0$ (free center-of-mass drift) and $\omega_2 = \sqrt{2k_c/m}$ (free two-mass stretch). Normal-mode superposition assumes linear restoring forces (small amplitudes) and negligible damping; strong nonlinear coupling mixes modes and leads to energy sharing (Fermi-Pasta-Ulam-Tsingou dynamics).

### Common mistake

Students often write $\omega_2 = \sqrt{(k + k_c)/m}$ for the antisymmetric mode instead of $\sqrt{(k + 2k_c)/m}$. When mass 1 moves $+a$ and mass 2 moves $-a$, the coupling spring changes length by $2a$, doubling its restoring force on each mass.

## Related concepts

This lesson builds on Simple harmonic oscillator dynamics and Eigenvalues and eigenvectors concept. It prepares Phonons and the Debye model of solids and Lagrangian mechanics for physical systems.
