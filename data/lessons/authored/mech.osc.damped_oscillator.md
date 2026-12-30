# Damped harmonic oscillators

Real car shock absorbers, musical strings and galvanometer needles never oscillate forever: viscous fluid drag or internal friction steadily removes mechanical energy, causing the amplitude to decay toward equilibrium. Depending on the competition between the damping rate and the natural spring frequency, the system exhibits three qualitatively distinct behaviors—oscillating underdamped decay, razor-sharp critical damping (fastest non-oscillatory return) or sluggish overdamped creep.

## Definition

A mass $m > 0$ ($\text{kg}$) attached to spring stiffness $k > 0$ ($\text{N/m}$) and linear viscous damper $b \ge 0$ ($\text{kg/s}$) obeys
$$m\ddot{x} + b\dot{x} + kx = 0 \iff \ddot{x} + 2\gamma\dot{x} + \omega_0^2 x = 0,$$
where natural frequency is $\omega_0 = \sqrt{k/m}$ ($\text{rad/s}$), damping rate is $\gamma = b/(2m)$ ($\text{s}^{-1}$, dimension $[T]^{-1}$) and dimensionless damping ratio is $\zeta = \gamma/\omega_0 = b/(2\sqrt{km})$.

## Three damping regimes and critical damping

The characteristic polynomial $r^2 + 2\gamma r + \omega_0^2 = 0$ has roots $r = -\gamma \pm \sqrt{\gamma^2 - \omega_0^2}$, separating three regimes:
- Underdamped ($\gamma < \omega_0$, $\zeta < 1$): oscillates with shifted frequency $\omega_d = \sqrt{\omega_0^2 - \gamma^2}$ inside an exponential envelope $A_0 e^{-\gamma t}$.
- Critically damped ($\gamma = \omega_0$, $b_c = 2\sqrt{km}$): returns to equilibrium in minimum time without overshooting ($x(t) = (C_1 + C_2 t)e^{-\omega_0 t}$).
- Overdamped ($\gamma > \omega_0$, $\zeta > 1$): decays monotonically as two real exponentials, slower than critical damping because the root $-\gamma + \sqrt{\gamma^2 - \omega_0^2}$ approaches zero slowly.

## Underdamped frequency shift and energy decay

In the underdamped regime, the quasi-period $T_d = 2\pi/\omega_d$ is slightly longer than $T_0 = 2\pi/\omega_0$. Because energy is proportional to amplitude squared ($E \propto A^2$), mechanical energy decays twice as fast as amplitude:
$$A(t) = A_0 e^{-\gamma t}, \qquad E(t) \approx E_0 e^{-2\gamma t} = E_0 e^{-t/\tau_E}, \qquad \tau_E = \frac{1}{2\gamma} = \frac{m}{b}.$$

## Quality factor and logarithmic decrement

The dimensionless quality factor $Q = \omega_0/(2\gamma) = \sqrt{km}/b$ measures how lightly damped an oscillator is (number of radians over which energy falls by $1/e$). Over one oscillation period $T_d$, the logarithmic decrement is $\delta = \ln(A(t)/A(t + T_d)) = \gamma T_d \approx \pi/Q$ for $Q \gg 1$.

## Derivation

Substitute $x(t) = e^{rt}$ into $\ddot{x} + 2\gamma\dot{x} + \omega_0^2 x = 0$ to obtain $r^2 + 2\gamma r + \omega_0^2 = 0$, so $r = -\gamma \pm \sqrt{\gamma^2 - \omega_0^2}$. When $\gamma < \omega_0$, write $\omega_d = \sqrt{\omega_0^2 - \gamma^2}$, giving $x(t) = A_0 e^{-\gamma t}\cos(\omega_d t + \phi)$. Differentiating total energy $E = \frac{1}{2}m\dot{x}^2 + \frac{1}{2}kx^2$ yields
$$\frac{dE}{dt} = \dot{x}(m\ddot{x} + kx) = \dot{x}(-b\dot{x}) = -b\dot{x}^2 \le 0,$$
proving mechanical energy decreases monotonically whenever the mass moves.

## Worked example

A suspension strut has mass $m = 2\text{ kg}$, spring stiffness $k = 50\text{ N/m}$ and damper $b = 12\text{ kg/s}$. Find $\omega_0$, $\gamma$, the critical damping coefficient $b_c$, the damped frequency $\omega_d$ and the quality factor $Q$.

Compute $\omega_0 = \sqrt{50/2} = 5\text{ rad/s}$ and $\gamma = b/(2m) = 12/4 = 3\text{ s}^{-1}$. Critical damping requires $b_c = 2\sqrt{km} = 2\sqrt{100} = 20\text{ kg/s}$. Since $b = 12 < 20$ ($\gamma < \omega_0$), the strut is underdamped with
$$\omega_d = \sqrt{\omega_0^2 - \gamma^2} = \sqrt{5^2 - 3^2} = \sqrt{16} = 4\text{ rad/s}.$$
The quality factor is $Q = \omega_0/(2\gamma) = 5 / 6 \approx 0.83$. Dimensional check: $\gamma = (\text{kg/s})/\text{kg} = \text{s}^{-1}$, matching $\omega_0$.

## Limiting cases and validity

As $b \to 0$, $\gamma \to 0$, $\omega_d \to \omega_0$ and $Q \to \infty$, recovering undamped SHM. As $\gamma \to \omega_0^-$, $\omega_d \to 0$ and the quasi-period diverges as oscillations cease. Linear viscous damping fails for dry sliding friction (Coulomb damping, where amplitude decays linearly rather than exponentially and motion halts permanently in finite time) or high-speed turbulent drag ($-c|v|v$).

### Common mistake

Students frequently report $E(t) = E_0 e^{-\gamma t}$ instead of $E_0 e^{-2\gamma t}$, forgetting that energy scales with the SQUARE of amplitude. Similarly, many forget the factor of 2 in $\gamma = b/(2m)$ and $b_c = 2\sqrt{km}$.

## Related concepts

This lesson builds on Simple harmonic oscillator dynamics and Linear and quadratic fluid drag. It prepares Driven oscillators and resonance and RLC transient response and damping.
