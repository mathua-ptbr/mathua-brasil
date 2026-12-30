# Variable-mass systems and the Tsiolkovsky rocket equation

How does a spacecraft accelerate in the vacuum of deep space with nothing to push against? It pushes against its own propellant, hurling hot exhaust gas backward at high relative speed so that momentum conservation drives the remaining hull forward. Because the rocket's mass steadily shrinks as fuel burns, a constant thrust produces ever-larger acceleration, leading to Konstantin Tsiolkovsky's logarithmic rocket equation—the foundational law of spaceflight and variable-mass mechanics.

## Definition

Consider a rocket of instantaneous mass $m(t) > 0$ ($\text{kg}$) moving at velocity $v(t)$ ($\text{m/s}$) in an inertial frame while ejecting exhaust backward at constant relative speed $u_{\text{ex}} > 0$ ($\text{m/s}$) with respect to the rocket. The mass burn rate is $R = -dm/dt \ge 0$ ($\text{kg/s}$, dimension $[M][T]^{-1}$). Initial wet mass is $m_0$ and final dry mass is $m_f$ ($0 < m_f \le m_0$), with dimensionless mass ratio $m_0/m_f \ge 1$. Thrust is $F_{\text{thrust}} = u_{\text{ex}} R = -u_{\text{ex}}(dm/dt)$ ($\text{N}$).

## Rocket thrust and instantaneous acceleration

In free space ($F_{\text{ext}} = 0$), the rocket's equation of motion is
$$m\frac{dv}{dt} = u_{\text{ex}} R = -u_{\text{ex}}\frac{dm}{dt}.$$
In a uniform vertical gravitational field $g$ during liftoff ($+y$ upward), $m\,dv/dt = u_{\text{ex}} R - mg$. Liftoff occurs only if initial thrust exceeds initial weight: $u_{\text{ex}} R > m_0 g$.

## Tsiolkovsky rocket equation and mass ratios

Integrating $dv = -u_{\text{ex}}\,dm/m$ in free space from $(m_0, v_0)$ to $(m_f, v_f)$ yields the Tsiolkovsky rocket equation:
$$\Delta v = v_f - v_0 = u_{\text{ex}}\ln\!\left(\frac{m_0}{m_f}\right) \iff \frac{m_0}{m_f} = e^{\Delta v / u_{\text{ex}}}.$$
Because the required mass ratio grows exponentially with $\Delta v / u_{\text{ex}}$, doubling exhaust velocity is exponentially more effective than piling on extra fuel.

## Gravity losses and continuous mass accretion

During a vertical burn of duration $t_b$ in uniform gravity $g$, integrating $dv/dt = -(u_{\text{ex}}/m)(dm/dt) - g$ adds a negative gravity-loss term:
$$\Delta v = u_{\text{ex}}\ln\!\left(\frac{m_0}{m_f}\right) - g t_b.$$
In the opposite variable-mass process—such as sand falling vertically ($v_{\text{in},x} = 0$) onto a conveyor belt moving horizontally at constant speed $v$—keeping $v$ constant requires external horizontal force $F_{\text{ext}} = v(dm/dt)$.

## Derivation

At time $t$, the rocket has mass $m$ and velocity $v$, giving momentum $p(t) = mv$. Over an infinitesimal interval $dt$, it ejects exhaust mass $dm_{\text{ex}} = -dm > 0$ at inertial-frame velocity $v - u_{\text{ex}}$, leaving rocket mass $m + dm$ moving at $v + dv$. The final momentum of the closed system (rocket plus ejected gas) is
$$p(t + dt) = (m + dm)(v + dv) + (-dm)(v - u_{\text{ex}}) = mv + m\,dv + u_{\text{ex}}\,dm + dm\,dv.$$
Dropping the second-order term $dm\,dv$ and setting $dp/dt = F_{\text{ext}}$ yields $m\,dv/dt + u_{\text{ex}}\,dm/dt = F_{\text{ext}}$, so $m\,dv/dt = F_{\text{ext}} - u_{\text{ex}}\,dm/dt$. Setting $F_{\text{ext}} = 0$ and integrating from $m_0$ to $m_f$ produces $\Delta v = u_{\text{ex}}\ln(m_0/m_f)$.

## Worked example

A deep-space probe of initial wet mass $m_0 = 800\text{ kg}$ fires a thruster with exhaust speed $u_{\text{ex}} = 2500\text{ m/s}$ and constant burn rate $R = 4\text{ kg/s}$ until its final mass drops to $m_f = 200\text{ kg}$ in gravity-free space. Find the thrust, initial acceleration, burn duration and total velocity gain $\Delta v$.

Thrust is $F_{\text{thrust}} = u_{\text{ex}} R = (2500\text{ m/s})(4\text{ kg/s}) = 10000\text{ N}$. Initial acceleration is $a_0 = F_{\text{thrust}}/m_0 = 10000 / 800 = 12.5\text{ m/s}^2$ (rising to $10000 / 200 = 50\text{ m/s}^2$ just before burnout). Total propellant burned is $800 - 200 = 600\text{ kg}$, so burn time is $t_b = 600 / 4 = 150\text{ s}$. By Tsiolkovsky's equation with $m_0/m_f = 4$:
$$\Delta v = 2500\ln(4) \approx 2500(1.3863) \approx 3465.74\text{ m/s}.$$
Dimensional check: $\ln(m_0/m_f)$ is dimensionless, so $\Delta v$ carries the units of $u_{\text{ex}}$ ($\text{m/s}$).

## Limiting cases and validity

When $m_f = m_0$ (no fuel burned), $\ln(1) = 0$ and $\Delta v = 0$. For a small burn $\Delta m = m_0 - m_f \ll m_0$, $\ln(m_0/m_f) \approx \Delta m / m_0$, recovering the constant-mass impulse $\Delta v \approx u_{\text{ex}}\Delta m / m_0$. The classical rocket equation neglects aerodynamic drag, gravity-turn pitch angles and relativistic corrections (which replace $\Delta v$ by rapidity $c\,\text{arctanh}(\Delta v/c) = u_{\text{ex}}\ln(m_0/m_f)$ when $u_{\text{ex}}$ approaches $c$).

### Common mistake

Students frequently apply $F_{\text{ext}} = d(mv)/dt = m\,dv/dt + v\,dm/dt$ blindly to a rocket in empty space. That expression is NOT Galilean-invariant because it omits the momentum carried away by the exhaust gas; the correct term multiplies $dm/dt$ by the relative exhaust velocity $-u_{\text{ex}}$, never by the absolute velocity $v$.

## Related concepts

This lesson builds on Linear momentum and impulse and Separable differential equations. It connects to Newton's second law and equation of motion and Special relativity and Lorentz transformations.
