# PID control architecture and tuning tradeoffs

Proportional-integral-derivative control combines three error-driven actions that shape response speed, steady-state accuracy and damping. The parallel PID transfer function sums proportional gain, integral action and derivative action. Tuning trades speed and disturbance rejection against overshoot, noise amplification and actuator limits.

## Definition

In parallel form a PID controller is $C(s)=K_p+\frac{K_i}{s}+K_d s$, where $K_p$ is proportional gain, $K_i$ is integral gain and $K_d$ is derivative gain. A PI controller sets $K_d=0$ and a PD controller sets $K_i=0$. In frequency response at $s=j\omega$ the magnitude is $|C(j\omega)|=\sqrt{K_p^2+(\omega K_d-K_i/\omega)^2}$. The frequency where integral and proportional terms have equal magnitude is $\omega=K_i/K_p$, called the PI break frequency. For a first-order plant $G(s)=1/(\tau s+1)$ under proportional control $K_p$ with unity negative feedback, the closed-loop time constant is $\tau/(1+K_p)$. Practical PID implementations filter the derivative term to avoid amplifying high-frequency sensor noise and use anti-windup to prevent integral accumulation during actuator saturation.

## Parallel PID frequency response

At a frequency $\omega$ the proportional term is real $K_p$, the integral term is purely imaginary $-jK_i/\omega$ and the derivative term is $+j\omega K_d$. Adding the imaginary parts gives $\omega K_d-K_i/\omega$, and the magnitude combines it with $K_p$ through the Pythagorean theorem. When the derivative and integral imaginary parts cancel, the magnitude equals $K_p$ alone.

## Proportional control of a first-order plant

Closing a negative feedback loop with proportional gain $K_p$ around $G(s)=K/(\tau s+1)$ moves the closed-loop pole to $s=-(1+K_pK)/\tau$ when the plant DC gain is $K$. For unit plant gain the closed-loop time constant becomes $\tau/(1+K_p)$. Larger proportional gain makes the response faster and reduces steady-state error, but eventually phase lag and actuator limits cause oscillation or saturation.

## PI break frequency and integral action

For a PI controller the integral term dominates below $\omega=K_i/K_p$ and the proportional term dominates above it. The integral action adds a pole at $s=0$ to the loop, raising the system type by one and eliminating steady-state error to a constant step reference. Too much integral gain adds phase lag near crossover, reduces phase margin and can cause slow oscillation or integral windup during saturation.

## Derivation

Combine the three terms over the common denominator $s$: $C(s)=(K_d s^2+K_p s+K_i)/s$, which shows one pole at the origin and two zeros whose locations depend on the gains. Evaluating on $s=j\omega$ gives $C(j\omega)=K_p+j(\omega K_d-K_i/\omega)$ and taking the modulus gives the stated magnitude formula. For the first-order closed loop, $G(s)=1/(\tau s+1)$ and $T=K_pG/(1+K_pG)=K_p/(\tau s+1+K_p)=[K_p/(1+K_p)]/[\tau s/(1+K_p)+1]$, so the pole time constant is $\tau/(1+K_p)$. Setting $|K_i/(j\omega)|=K_p$ gives $\omega=K_i/K_p$.

## Worked example

For $K_p=4$, $K_i=6$, $K_d=1$ and $\omega=2$ rad/s, the imaginary part is $2\times1-6/2=2-3=-1$, so the magnitude is $\sqrt{4^2+(-1)^2}=\sqrt{17}\approx4.12$. For a plant $1/(10s+1)$ with proportional gain 4, the closed-loop time constant is $10/(1+4)=2.00$ s. For a PI controller with $K_p=5$ and $K_i=20$, the break frequency is $20/5=4.00$ rad/s.

## Counterexample

Ideal derivative action $K_d s$ is often treated as a standard implementable block, but its magnitude grows without bound as $\omega\to\infty$. Any high-frequency measurement noise is therefore amplified arbitrarily in an ideal PID controller, and the control signal can chatter or saturate. Practical derivative action must include a first-order roll-off filter with time constant $T_f$, replacing $K_d s$ by $K_d s/(1+T_f s)$, which limits high-frequency gain.

### Common mistake

A frequent mistake is to assume that increasing proportional gain always improves performance; beyond a point it reduces phase margin and causes overshoot or actuator saturation. Another is to neglect integral windup, where the integrator accumulates error while the actuator is saturated and then causes a large overshoot when the error reverses. Also remember that PID gains in parallel form are not the same as time-constant forms $K_p(1+1/(T_i s)+T_d s)$.

## Related concepts

This lesson builds on System type and steady-state tracking errors and Gain margin, phase margin and robustness. It prepares Time delays and right-half-plane zero limitations and Kalman-Bucy filtering, LQG and H-infinity robustness.
