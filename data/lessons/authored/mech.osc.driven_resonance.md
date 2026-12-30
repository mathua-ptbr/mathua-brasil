# Driven oscillators and resonance

Push a playground swing in rhythm with its natural period and tiny taps build a towering arc; push far too fast or too slow and the swing barely budges. Driving a damped harmonic oscillator with a periodic external force creates a transient response that dies away, leaving a steady-state oscillation locked strictly to the driving frequency. Near the system's natural frequency, amplitude and absorbed power surge sharply—a universal phenomenon called resonance that governs radio tuners, optical cavities, earthquake engineering and MRI machines.

## Definition

A mass $m > 0$ ($\text{kg}$) with spring $k > 0$ ($\text{N/m}$) and damper $b > 0$ ($\text{kg/s}$) driven by sinusoidal force $F(t) = F_0\cos(\omega t)$ ($F_0 > 0$ in $\text{N}$, drive frequency $\omega > 0$ in $\text{rad/s}$) obeys
$$m\ddot{x} + b\dot{x} + kx = F_0\cos(\omega t) \iff \ddot{x} + 2\gamma\dot{x} + \omega_0^2 x = f_0\cos(\omega t),$$
where $\omega_0 = \sqrt{k/m}$, $\gamma = b/(2m)$ and $f_0 = F_0/m$ ($\text{m/s}^2$). In steady state, $x(t) = A(\omega)\cos(\omega t - \delta)$, where $A(\omega) > 0$ ($\text{m}$) is amplitude and $\delta \in [0, \pi]$ is phase lag behind the drive.

## Steady-state amplitude and phase lag

Solving the driven ODE yields the exact steady-state amplitude and phase lag:
$$A(\omega) = \frac{F_0/m}{\sqrt{(\omega_0^2 - \omega^2)^2 + (2\gamma\omega)^2}}, \qquad \tan\delta = \frac{2\gamma\omega}{\omega_0^2 - \omega^2}.$$
At $\omega \ll \omega_0$, the oscillator moves in phase with the drive ($\delta \to 0$); at $\omega = \omega_0$, it lags by $\delta = \pi/2$; at $\omega \gg \omega_0$, inertia dominates and it moves $180^\circ$ out of phase ($\delta \to \pi$).

## Amplitude resonance versus velocity resonance

Differentiating the denominator of $A(\omega)$ shows displacement amplitude peaks slightly below $\omega_0$ at
$$\omega_{\text{res}} = \sqrt{\omega_0^2 - 2\gamma^2} \quad (\text{for } \omega_0 > \sqrt{2}\gamma),$$
whereas velocity amplitude $v_{\max}(\omega) = \omega A(\omega)$ peaks at $\omega = \omega_0$ identically! At $\omega = \omega_0$, $A(\omega_0) = F_0/(b\omega_0) = Q(F_0/k)$, proving $Q$ equals the resonance amplification factor over static deflection $F_0/k$.

## Power absorption and resonance bandwidth

Time-averaged power absorbed from the driver (and dissipated in the damper) is
$$\langle P \rangle = \frac{1}{2}b\omega^2 A(\omega)^2 = \frac{F_0^2}{2m}\frac{2\gamma\omega^2}{(\omega_0^2 - \omega^2)^2 + (2\gamma\omega)^2}.$$
Power peaks strictly at $\omega = \omega_0$ with $\langle P \rangle_{\max} = F_0^2/(2b)$, and the full width at half-maximum (FWHM) of the power resonance peak is exactly $\Delta\omega = 2\gamma = \omega_0/Q$.

## Derivation

Promote the drive to complex form $f_0 e^{i\omega t}$ and try $z(t) = \tilde{A} e^{i\omega t}$ in $\ddot{z} + 2\gamma\dot{z} + \omega_0^2 z = f_0 e^{i\omega t}$:
$$(-\omega^2 + 2i\gamma\omega + \omega_0^2)\tilde{A} = f_0 \implies \tilde{A} = \frac{f_0}{(\omega_0^2 - \omega^2) + 2i\gamma\omega}.$$
Taking modulus and argument gives $A(\omega) = |\tilde{A}| = f_0/\sqrt{(\omega_0^2 - \omega^2)^2 + (2\gamma\omega)^2}$ and $\delta = -\arg(\tilde{A}) = \text{atan2}(2\gamma\omega, \omega_0^2 - \omega^2)$. Taking the real part recovers $x(t) = A(\omega)\cos(\omega t - \delta)$.

## Worked example

A driven oscillator has $m = 2\text{ kg}$, $k = 50\text{ N/m}$ ($\omega_0 = 5\text{ rad/s}$), $b = 4\text{ kg/s}$ ($\gamma = 1\text{ s}^{-1}$) and driving amplitude $F_0 = 40\text{ N}$. Find the static deflection $A(0)$, the steady-state amplitude at $\omega = \omega_0 = 5\text{ rad/s}$, the maximum absorbed power $\langle P \rangle_{\max}$ and the power bandwidth $\Delta\omega$.

Static deflection is $A(0) = F_0/k = 40/50 = 0.8\text{ m}$. At $\omega = \omega_0 = 5\text{ rad/s}$, $\omega_0^2 - \omega^2 = 0$, so
$$A(\omega_0) = \frac{F_0}{b\omega_0} = \frac{40\text{ N}}{(4\text{ kg/s})(5\text{ rad/s})} = 2\text{ m},$$
matching $Q\cdot A(0) = (5/2)(0.8) = 2\text{ m}$. Maximum average power is $\langle P \rangle_{\max} = F_0^2/(2b) = 1600 / 8 = 200\text{ W}$, and FWHM bandwidth is $\Delta\omega = 2\gamma = 2\text{ rad/s}$. Dimensional check: $\text{N}^2/(\text{kg/s}) = \text{kg}\cdot\text{m}^2/\text{s}^3 = \text{W}$.

## Limiting cases and validity

As $\omega \to 0$, $A(\omega) \to F_0/k$ (Hooke's law static stretch). As $\omega \to \infty$, $A(\omega) \approx F_0/(m\omega^2) \to 0$ (inertia filters out high-frequency vibrations). As $\gamma \to 0$ at $\omega = \omega_0$, $A(\omega_0) \to \infty$ and amplitude grows linearly in time ($x \propto t\sin(\omega_0 t)$) until nonlinear stiffness or structural failure halts the growth.

### Common mistake

Students frequently assume the steady-state oscillation runs at the natural frequency $\omega_0$ or damped frequency $\omega_d$. Once transients decay ($t \gg 1/\gamma$), the oscillator vibrates exclusively at the external driving frequency $\omega$, never at $\omega_0$ or $\omega_d$.

## Related concepts

This lesson builds on Damped harmonic oscillators and Non-homogeneous second-order ODEs. It prepares Electromagnetic resonant cavities and quality factor.
