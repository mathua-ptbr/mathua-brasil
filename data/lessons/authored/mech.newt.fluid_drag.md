# Linear and quadratic fluid drag

Unlike dry solid friction, the resistive force exerted by air or liquid on a moving object vanishes at rest and grows rapidly with speed. At low speeds or in viscous fluids—such as a tiny dust mote settling in air or a sphere sinking in oil—drag is proportional to velocity (linear or Stokes drag). At higher speeds and larger scales—such as a skydiver, baseball or vehicle in air—inertial turbulence dominates and drag scales with the square of speed (quadratic drag). In both regimes, a falling object approaches a finite terminal speed where drag balances gravity.

## Definition

Let a body of mass $m > 0$ ($\text{kg}$) move with velocity $\mathbf{v}$ ($\text{m/s}$) through a stationary fluid. Linear drag is modeled by $\mathbf{F}_d = -b\mathbf{v}$, where the linear drag coefficient $b > 0$ has dimension $[M][T]^{-1}$ and SI unit $\text{kg/s} = \text{N}\cdot\text{s/m}$. Quadratic drag is modeled by $\mathbf{F}_d = -c\|\mathbf{v}\|\mathbf{v}$ (magnitude $c v^2$ opposing $\mathbf{v}$), where $c = \frac{1}{2}\rho C_d A > 0$ has dimension $[M][L]^{-1}$ and SI unit $\text{kg/m}$. For vertical fall we choose $+y$ downward, so $m\,dv/dt = mg - F_d(v)$ with $g > 0$.

## Linear drag, relaxation time and exponential approach

For vertical fall from rest ($v(0) = 0$) under linear drag $F_d = bv$, Newton's second law reads $m\,dv/dt = mg - bv$. Setting $dv/dt = 0$ yields the terminal speed and characteristic relaxation time:
$$v_t = \frac{mg}{b}, \qquad \tau = \frac{m}{b}.$$
Integrating gives $v(t) = v_t(1 - e^{-t/\tau})$, while horizontal coasting under linear drag ($g$ absent) decays purely exponentially as $v(t) = v_0 e^{-t/\tau}$ and stops after a finite total distance $x_{\max} = v_0\tau = m v_0 / b$.

## Quadratic drag and terminal velocity

For vertical fall under quadratic drag $F_d = c v^2$, Newton's second law is $m\,dv/dt = mg - c v^2$. Setting $dv/dt = 0$ determines the quadratic terminal speed:
$$v_t = \sqrt{\frac{mg}{c}} = \sqrt{\frac{2mg}{\rho C_d A}}.$$
Because $v_t \propto \sqrt{m/A}$, heavier objects of the same shape fall faster than lighter ones: quadrupling the mass at fixed cross-section doubles the terminal speed.

## Instantaneous acceleration and Reynolds-number regime choice

At any intermediate speed $v$ during downward fall, the net downward acceleration is directly computable without solving the ODE:
$$a = g\left(1 - \frac{v}{v_t}\right) \quad \text{(linear)}, \qquad a = g\left(1 - \frac{v^2}{v_t^2}\right) \quad \text{(quadratic)}.$$
Which drag law applies depends on the dimensionless Reynolds number $\text{Re} = \rho v D / \eta$: linear Stokes drag holds for $\text{Re} \ll 1$, whereas quadratic drag dominates for $\text{Re} \gtrsim 10^3$.

## Derivation

Start from the linear-drag equation $m\,dv/dt = mg - bv$ with $v(0) = 0$. Divide by $m$ and set $\tau = m/b$ and $v_t = mg/b$:
$$\frac{dv}{dt} = \frac{v_t - v}{\tau} \implies \frac{dv}{v_t - v} = \frac{dt}{\tau}.$$
Integrate from $v' = 0$ at $t' = 0$ to $v$ at $t$:
$$-\ln\left(\frac{v_t - v}{v_t}\right) = \frac{t}{\tau} \implies 1 - \frac{v}{v_t} = e^{-t/\tau} \implies v(t) = v_t(1 - e^{-t/\tau}).$$
For horizontal coasting ($m\,dv/dt = -bv$), the same separation gives $v(t) = v_0 e^{-t/\tau}$ and integrating from $t = 0$ to $\infty$ yields finite stopping distance $x_{\max} = \int_0^\infty v_0 e^{-t/\tau}\,dt = v_0\tau$.

## Worked example

A weather sonde of mass $m = 5\text{ kg}$ falls through air ($g = 10\text{ m/s}^2$) under quadratic drag with $c = 0.08\text{ kg/m}$. Find its terminal speed $v_t$ and its downward acceleration at the instant when $v = 15\text{ m/s}$.

Balance weight against quadratic drag:
$$v_t = \sqrt{\frac{mg}{c}} = \sqrt{\frac{(5\text{ kg})(10\text{ m/s}^2)}{0.08\text{ kg/m}}} = \sqrt{\frac{50}{0.08}} = \sqrt{625} = 25\text{ m/s}.$$
Check dimensions: $\sqrt{(\text{kg}\cdot\text{m/s}^2)/(\text{kg/m})} = \sqrt{\text{m}^2/\text{s}^2} = \text{m/s}$. At $v = 15\text{ m/s}$, the drag force is $F_d = c v^2 = 0.08(225) = 18\text{ N}$, so
$$a = \frac{mg - F_d}{m} = \frac{50 - 18}{5} = 6.4\text{ m/s}^2,$$
matching $g(1 - (15/25)^2) = 10(1 - 0.36) = 6.4\text{ m/s}^2$.

## Limiting cases and validity

As $b \to 0$ or $c \to 0$, $v_t \to \infty$ and $a \to g$, recovering vacuum free fall. For linear drag as $t \ll \tau$, Taylor expansion $1 - e^{-t/\tau} \approx t/\tau$ gives $v(t) \approx v_t(t/\tau) = gt$, confirming drag is negligible at early times. Both models assume steady flow in a uniform fluid and break down during rapid acceleration (added-mass effects), near supersonic Mach numbers or in transitional Reynolds regimes where $C_d$ itself varies strongly with speed.

### Common mistake

Students sometimes write quadratic drag as $-cv^2$ in signed one-dimensional equations without reversing its sign when the projectile moves upward versus downward. During an upward throw ($+y$ up), both gravity and drag point downward ($a = -g - (c/m)v^2$); during descent, drag points upward ($a = -g + (c/m)v^2$). Always write $-c|v|v$.

## Related concepts

This lesson builds on Newton's second law and equation of motion and First-order linear ODEs. It prepares Damped harmonic oscillators and connects to Dimensional analysis and physical scaling.
