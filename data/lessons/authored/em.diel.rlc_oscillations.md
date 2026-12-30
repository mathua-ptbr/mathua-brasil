# RLC transient response and damping

Adding an inductor $L$ to a series $RC$ circuit introduces electromagnetic inertia: the inductor opposes sudden changes in current while the capacitor opposes sudden changes in voltage. Energy can now slosh back and forth between the capacitor's electric field and the inductor's magnetic field, just as mechanical energy oscillates between a spring and a mass. Resistance $R$ plays the exact role of viscous friction, draining energy via Joule heating and dividing transient dynamics into three distinct regimes: underdamped ringing, critically damped fastest non-oscillatory return and overdamped sluggish decay.

## Undamped LC natural angular frequency and period

When resistance vanishes ($R = 0$), the ideal $LC$ loop executes simple harmonic oscillation of charge and current at the natural angular frequency
$$\omega_0 = \frac{1}{\sqrt{L C}}, \qquad f_0 = \frac{\omega_0}{2\pi} = \frac{1}{2\pi\sqrt{LC}}, \qquad T_0 = 2\pi\sqrt{LC}.$$
Maximum electric energy $\frac{1}{2}Q_0^2/C$ equals maximum magnetic energy $\frac{1}{2}L I_0^2$, so peak current is $I_0 = \omega_0 Q_0$.

## Critical resistance and damping ratio in series RLC

In a series $RLC$ circuit, the decay rate is $\gamma = R/(2L)$ and the dimensionless damping ratio is $\zeta = \gamma/\omega_0 = \frac{R}{2}\sqrt{C/L}$. Critical damping ($\zeta = 1$, $\gamma = \omega_0$) occurs at the **critical resistance**
$$R_c = 2\sqrt{\frac{L}{C}}.$$
- **Underdamped ($R < R_c$, $\zeta < 1$):** decays while oscillating.
- **Critically damped ($R = R_c$, $\zeta = 1$):** returns to equilibrium fastest without overshoot.
- **Overdamped ($R > R_c$, $\zeta > 1$):** decays monotonically as a sum of two real exponentials.

## Underdamped RLC oscillation frequency

When $R < R_c$, the charge oscillates with exponentially decaying envelope $e^{-\gamma t}$ at the shifted damped angular frequency
$$\omega_d = \sqrt{\omega_0^2 - \gamma^2} = \sqrt{\frac{1}{LC} - \left(\frac{R}{2L}\right)^2}.$$
The quality factor $Q = \omega_0 / (2\gamma) = \frac{1}{R}\sqrt{L/C}$ measures how sharply peaked the oscillation is; high-$Q$ circuits complete many cycles before amplitude drops by $1/e$.

## Definition

In a series $RLC$ loop, inductance $L$ has SI unit henry ($\text{H} = \text{V}\cdot\text{s/A} = \Omega\cdot\text{s}$), capacitance $C$ has unit farad ($\text{F} = \text{s}/\Omega$) and resistance $R$ has unit ohm ($\Omega$). Therefore $\sqrt{LC}$ has unit $\text{s}$, $\omega_0 = 1/\sqrt{LC}$ and $\gamma = R/(2L)$ both have unit $\text{rad/s}$ (or $\text{s}^{-1}$, dimension $\text{T}^{-1}$); $\sqrt{L/C}$ has unit $\Omega$. Sign convention around the source-free loop sets $V_L + V_R + V_C = 0$ with $I = dq/dt$.

## Derivation

Apply Kirchhoff's loop rule to a source-free series $RLC$ circuit with capacitor charge $q(t)$ and current $I = \dot{q}$:
$$L \frac{d^2 q}{dt^2} + R \frac{dq}{dt} + \frac{1}{C} q = 0 \implies \ddot{q} + 2\gamma\dot{q} + \omega_0^2 q = 0,$$
where $\gamma = R/(2L)$ and $\omega_0 = 1/\sqrt{LC}$. Substituting the exponential ansatz $q(t) = A e^{st}$ gives the characteristic quadratic equation $s^2 + 2\gamma s + \omega_0^2 = 0$, whose roots are
$$s_\pm = -\gamma \pm \sqrt{\gamma^2 - \omega_0^2}.$$
The discriminant vanishes when $\gamma = \omega_0$, i.e., $R/(2L) = 1/\sqrt{LC} \implies R_c = 2\sqrt{L/C}$. For $R < R_c$, the roots are complex conjugates $s_\pm = -\gamma \pm i\omega_d$ with $\omega_d = \sqrt{\omega_0^2 - \gamma^2}$, yielding $q(t) = A e^{-\gamma t}\cos(\omega_d t + \phi)$.

## Worked example

A series $RLC$ circuit has $L = 25\text{ mH} = 0.025\text{ H}$, $C = 10\,\mu\text{F} = 1.0 \times 10^{-5}\text{ F}$ and $R = 60\,\Omega$. Find the undamped angular frequency $\omega_0$, critical resistance $R_c$ and damped angular frequency $\omega_d$.

1. Natural angular frequency:
$$\omega_0 = \frac{1}{\sqrt{LC}} = \frac{1}{\sqrt{(0.025)(1.0 \times 10^{-5})}} = \frac{1}{\sqrt{2.5 \times 10^{-7}}} = 2000\text{ rad/s}.$$
2. Critical resistance:
$$R_c = 2\sqrt{\frac{L}{C}} = 2\sqrt{\frac{0.025}{1.0 \times 10^{-5}}} = 2\sqrt{2500} = 100\,\Omega.$$
Since $R = 60\,\Omega < 100\,\Omega$, the circuit is underdamped.
3. Damping rate $\gamma = R/(2L) = 60/(0.050) = 1200\text{ s}^{-1}$, so
$$\omega_d = \sqrt{2000^2 - 1200^2} = \sqrt{4 \times 10^6 - 1.44 \times 10^6} = \sqrt{2.56 \times 10^6} = 1600\text{ rad/s}.$$
Unit check: $\sqrt{\text{H/F}} = \sqrt{(\Omega\cdot\text{s})/(\text{s}/\Omega)} = \Omega$, and $1/\sqrt{\text{H}\cdot\text{F}} = \text{s}^{-1}$.

## Limiting cases and validity

- **Zero-damping limit ($R \to 0$):** $\gamma \to 0$, $Q \to \infty$ and $\omega_d \to \omega_0$, giving perpetual harmonic oscillation.
- **High-damping limit ($R \gg R_c$):** The two real decay rates separate into a fast inductive mode ($s_- \approx -R/L$) and a slow capacitive mode ($s_+ \approx -1/(RC)$), recovering standard $RC$ discharging.
- **Parasitic effects:** Real inductors carry winding resistance and inter-turn capacitance, limiting achievable $Q$ and creating self-resonance at high frequencies.

### Common mistake

Confusing linear frequency $f_0 = \omega_0/(2\pi)$ (in $\text{Hz}$) with angular frequency $\omega_0 = 1/\sqrt{LC}$ (in $\text{rad/s}$), or writing $\gamma = R/L$ instead of $\gamma = R/(2L)$, which misses the factor of 2 in $R_c = 2\sqrt{L/C}$.

## Related concepts

This lesson builds on RC charging and discharging transients and Damped harmonic oscillators. It provides the foundation for Phasors and AC complex impedance.
