# System type and steady-state tracking errors

Steady-state tracking error measures how closely a stable feedback loop follows polynomial reference commands after transients decay. The final value theorem converts the error transfer function into error constants determined by the number of open-loop integrators. System type organizes step, ramp and parabolic reference tracking into a compact classification.

## Definition

For a stable unity-feedback loop with open-loop transfer function $G(s)$, the error is $E(s)=R(s)/(1+G(s))$ and steady-state error is $e_{ss}=\lim_{s\to0}sE(s)$ provided all closed-loop poles lie strictly in the left half-plane. The system type is the integer $n$ equal to the number of poles of $G(s)$ at $s=0$. Position, velocity and acceleration error constants are $K_p=\lim_{s\to0}G(s)$, $K_v=\lim_{s\to0}sG(s)$ and $K_a=\lim_{s\to0}s^2G(s)$. For a step of height $A$, $e_{ss}=A/(1+K_p)$ when $n=0$; for a ramp $Rt$, $e_{ss}=R/K_v$ when $n=1$; for $Ct^2/2$, $e_{ss}=C/K_a$ when $n=2$.

## Type 0 and step tracking

A type-0 plant has a finite nonzero DC gain $K_p$. Its step response settles with a nonzero position error $e_{ss}=A/(1+K_p)$. Adding an integrator in the loop makes the system type at least one and drives the step error to zero. The error constant increases with plant gain, but finite gain alone never eliminates type-0 step error completely.

## Type 1 and ramp tracking

A type-1 open-loop transfer function has one pole at the origin, for example $G(s)=K/[s(\tau s+1)]$. Then $K_v=K/\tau$ in general and $K_v=K$ when $\tau=1$, so a ramp of slope $R$ leaves a constant velocity error $R/K_v$. A step input leaves zero steady-state error. Increasing velocity gain reduces ramp lag at the cost of smaller phase margin and more overshoot.

## Type 2 and parabolic tracking

A type-2 loop has two open-loop poles at the origin and finite acceleration constant $K_a$. For the parabolic input $Ct^2/2$, the steady-state error is $C/K_a$. A type-2 system tracks constant and ramp inputs with zero error and only lags an accelerating reference by a constant amount. Higher-order reference inputs beyond the loop type produce unbounded error as time grows.

## Derivation

Apply the final value theorem to $E(s)=R(s)/(1+G(s))$. For a unit step $R(s)=1/s$, $e_{ss}=\lim_{s\to0}1/(1+G(s))=1/(1+K_p)$ when $G(0)$ is finite and nonzero; scaling by $A$ multiplies the result. For a ramp $R(s)=1/s^2$, the limit is $\lim_{s\to0}1/(s(1+G(s)))=1/\lim_{s\to0}sG(s)=1/K_v$ when $K_v$ is finite and nonzero. For a parabola $R(s)=1/s^3$, the limit gives $1/K_a$. Each formula requires the closed-loop characteristic polynomial to be Hurwitz so that the final value theorem applies.

## Worked example

A type-0 plant $G(s)=9/(s+1)$ driven by a step of height 5 has $K_p=9$ and error $5/(1+9)=0.50$. A type-1 plant $G(s)=25/[s(s+1)]$ driven by a ramp $r(t)=5t$ has $K_v=25$ and error $5/25=0.20$. A type-2 plant $G(s)=50/[s^2(s+1)]$ driven by $r(t)=10t^2/2$ has $K_a=50$ and error $10/50=0.20$.

## Counterexample

The final value theorem cannot be applied blindly to an unstable closed loop. Take a plant $G(s)=K/(s-1)$ with unity negative feedback and $K=0.5$. The characteristic polynomial is $s-1+0.5=s-0.5$ with a right-half-plane pole at 0.5, so the step response diverges. The algebraic expression $K_p=-0.5$ would suggest a finite error $1/(1-0.5)=2$, but the true error is unbounded because the limit $e(\infty)$ does not exist.

### Common mistake

Frequent mistakes include counting the controller integrator twice, applying ramp and parabola error constants to the wrong system type and using the final value theorem without checking closed-loop stability. Also remember that system type is defined by open-loop poles at the origin in the loop transfer function, not by the number of integrators in an individual block alone.

## Related concepts

This lesson builds on Closed-loop feedback, sensitivity and disturbance rejection. It prepares Routh-Hurwitz algebraic stability criterion, PID control architecture and tuning tradeoffs and Gain margin, phase margin and robustness.
