# Simple harmonic oscillator dynamics

From a quartz wristwatch crystal vibrating thousands of times per second to a pendulum ticking in a clock tower or a molecule stretching its chemical bond, almost every physical system gently nudged from a stable equilibrium executes simple harmonic motion (SHM). Whenever a restoring force grows linearly with displacement, the resulting oscillation is purely sinusoidal with a period that is completely independent of amplitude—a property called isochronism that forms the foundation of timekeeping, acoustics and quantum mechanics.

## Definition

Consider a mass $m > 0$ ($\text{kg}$) displaced by $x(t)$ ($\text{m}$, $+x$ rightward from equilibrium $x = 0$) under linear restoring force $F = -kx$, where spring constant $k > 0$ has SI unit $\text{N/m} = \text{kg/s}^2$ and dimension $[M][T]^{-2}$. Angular frequency is $\omega = \sqrt{k/m}$ ($\text{rad/s}$), period is $T = 2\pi/\omega$ ($\text{s}$), frequency is $f = 1/T = \omega/(2\pi)$ ($\text{Hz}$), amplitude is $A \ge 0$ ($\text{m}$) and initial phase is $\phi$ (radians).

## Sinusoidal trajectory and phase kinematics

The general solution of $\ddot{x} + \omega^2 x = 0$ is $x(t) = A\cos(\omega t + \phi)$, giving velocity $v(t) = -\omega A\sin(\omega t + \phi)$ and acceleration $a(t) = -\omega^2 A\cos(\omega t + \phi) = -\omega^2 x(t)$. Maximum speed $v_{\max} = \omega A$ occurs at $x = 0$, while maximum acceleration $a_{\max} = \omega^2 A$ occurs at the turning points $x = \pm A$.

## Energy exchange and phase-space ellipses

Mechanical energy stays constant at $E = \frac{1}{2}m v^2 + \frac{1}{2}k x^2 = \frac{1}{2}k A^2 = \frac{1}{2}m v_{\max}^2$. Solving for speed at arbitrary displacement gives $v(x) = \pm\omega\sqrt{A^2 - x^2}$. Plotting $v$ against $x$ traces a closed ellipse, and averaged over one full cycle, $\langle K \rangle = \langle U \rangle = E/2$.

## Pendula and compound harmonic systems

For small angles ($|\theta| \ll 1\text{ rad}$), $\sin\theta \approx \theta$ turns a simple pendulum of length $\ell$ into SHM with $\omega = \sqrt{g/\ell}$ (independent of mass) and turns a physical pendulum of inertia $I$ and pivot-to-CM distance $d$ into SHM with $\omega = \sqrt{mgd/I}$.

## Derivation

Newton's second law $m\ddot{x} = -kx$ gives $\ddot{x} + \omega^2 x = 0$ with $\omega^2 = k/m$. Trying $x(t) = e^{\lambda t}$ yields $\lambda^2 + \omega^2 = 0 \implies \lambda = \pm i\omega$. Real linear combinations give $x(t) = C_1\cos(\omega t) + C_2\sin(\omega t) = A\cos(\omega t + \phi)$, where $A = \sqrt{x_0^2 + (v_0/\omega)^2}$ from initial data $(x_0, v_0)$. Multiplying $\ddot{x} + \omega^2 x = 0$ by $m\dot{x}$ gives $\frac{d}{dt}(\frac{1}{2}m\dot{x}^2 + \frac{1}{2}kx^2) = 0$.

## Worked example

A block of mass $m = 2\text{ kg}$ on a frictionless table connects to a spring of stiffness $k = 50\text{ N/m}$. At $t = 0$ it is at $x_0 = 0.3\text{ m}$ with velocity $v_0 = 2\text{ m/s}$. Find $\omega$, amplitude $A$, total energy $E$ and maximum speed $v_{\max}$.

Compute $\omega = \sqrt{k/m} = \sqrt{50/2} = 5\text{ rad/s}$. Find amplitude:
$$A = \sqrt{x_0^2 + (v_0/\omega)^2} = \sqrt{0.3^2 + (2/5)^2} = \sqrt{0.09 + 0.16} = \sqrt{0.25} = 0.5\text{ m}.$$
Total energy is $E = \frac{1}{2}k A^2 = \frac{1}{2}(50)(0.25) = 6.25\text{ J}$ (check: $\frac{1}{2}(2)(4) + \frac{1}{2}(50)(0.09) = 4 + 2.25 = 6.25\text{ J}$). Maximum speed is $v_{\max} = \omega A = 5(0.5) = 2.5\text{ m/s}$. Dimensional check: $\sqrt{(\text{N/m})/\text{kg}} = \text{s}^{-1}$.

## Limiting cases and validity

As $k \to 0$, $\omega \to 0$ and the block drifts freely. For a hanging vertical spring, gravity shifts equilibrium by $y_{\text{eq}} = mg/k$ without altering $\omega = \sqrt{k/m}$. SHM breaks down at large spring stretches (anharmonicity or plastic yield) and for large pendulum swings where $\sin\theta < \theta$ lengthens the period by $1 + \theta_0^2/16$.

### Common mistake

Students frequently assume a larger amplitude produces a longer oscillation period in a spring-mass oscillator. In linear SHM, doubling $A$ doubles both the path length and the peak speed $v_{\max} = \omega A$, leaving $T = 2\pi\sqrt{m/k}$ completely unchanged.

## Related concepts

This lesson builds on Equilibria and potential-energy stability and Homogeneous second-order ODEs. It prepares Damped harmonic oscillators, Coupled oscillators and normal modes and Quantum harmonic oscillator analytic eigenfunctions.
