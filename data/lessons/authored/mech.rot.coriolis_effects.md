# Coriolis deflection and Foucault motion

Hurricanes spin counterclockwise in the Northern Hemisphere and clockwise in the Southern Hemisphere, long-range artillery shells drift systematically sideways and Leon Foucault's 1851 Paris pendulum steadily rotated its swing plane beneath the dome of the Pantheon—providing the first direct laboratory proof of Earth's rotation without looking at the sky. Every one of these planetary-scale phenomena stems from the horizontal and vertical projections of the Coriolis force on a rotating sphere.

## Definition

On a spherical planet rotating eastward at angular speed $\Omega > 0$ ($\text{rad/s}$; for Earth $\Omega \approx 7.292 \times 10^{-5}\text{ rad/s}$) at geographic latitude $\lambda \in [-\pi/2, \pi/2]$ (positive north, negative south), set local Cartesian axes: $+x$ east, $+y$ north and $+z$ vertically upward. In these coordinates,
$$\boldsymbol{\Omega} = (0, \Omega\cos\lambda, \Omega\sin\lambda).$$
The Coriolis parameter is $f = 2\Omega\sin\lambda$ ($\text{s}^{-1}$, dimension $[T]^{-1}$). For horizontal motion $\mathbf{v}' = (v_E, v_N, 0)$ ($\text{m/s}$), the horizontal Coriolis acceleration components are $a_{\text{Cor},E} = f v_N$ and $a_{\text{Cor},N} = -f v_E$, which always deflect motion to the right in the Northern Hemisphere ($\lambda > 0$) and to the left in the Southern Hemisphere ($\lambda < 0$).

## Horizontal Coriolis deflection and Rossby scale

A projectile launched horizontally at speed $v_0$ over a short flight time $t$ (or distance $d = v_0 t$) experiences an almost constant sideways acceleration $a_\perp = 2\Omega v_0\sin\lambda$, producing a lateral deflection
$$\Delta s = \frac{1}{2}a_\perp t^2 = \Omega v_0 t^2 \sin\lambda = \frac{\Omega d^2\sin\lambda}{v_0}.$$
In ocean and atmosphere dynamics, the dimensionless Rossby number $\text{Ro} = U/(f L)$ compares inertial to Coriolis terms; when $\text{Ro} \ll 1$, pressure gradients balance Coriolis force in geostrophic flow.

## Eastward deflection of a freely falling body

Drop a stone from rest at height $h$ ($\text{m}$) above Earth's surface (neglecting air drag). As it falls downward ($v_z \approx -gt$), the northward component $\Omega_y = \Omega\cos\lambda$ creates an eastward Coriolis acceleration $a_x = 2\Omega\cos\lambda\,(gt)$. Integrating twice over fall time $t = \sqrt{2h/g}$ yields the famous eastward deflection:
$$\Delta x_{\text{east}} = \frac{1}{3}\Omega g t^3 \cos\lambda = \frac{1}{3}\Omega\cos\lambda\sqrt{\frac{8h^3}{g}}.$$

## Foucault pendulum precession rate

For a long pendulum of length $\ell$ oscillating with small horizontal amplitude at latitude $\lambda$, the vertical component $\Omega_z = \Omega\sin\lambda$ slowly rotates the plane of oscillation clockwise in the Northern Hemisphere at angular speed
$$\omega_F = \Omega\sin\lambda, \qquad T_F = \frac{2\pi}{|\Omega\sin\lambda|} = \frac{T_{\text{sidereal}}}{|\sin\lambda|}.$$

## Derivation

Write the horizontal small-angle equations of motion for a Foucault pendulum of natural frequency $\omega_0 = \sqrt{g/\ell} \gg \Omega$:
$$\ddot{x} - 2\Omega_z\dot{y} + \omega_0^2 x = 0, \qquad \ddot{y} + 2\Omega_z\dot{x} + \omega_0^2 y = 0,$$
where $\Omega_z = \Omega\sin\lambda$. Combine into the complex coordinate $u = x + i y$:
$$\ddot{u} + 2i\Omega_z\dot{u} + \omega_0^2 u = 0.$$
Substituting $u(t) = w(t)e^{-i\Omega_z t}$ removes the first-derivative term and yields $\ddot{w} + (\omega_0^2 + \Omega_z^2)w = 0$. Since $\Omega_z \ll \omega_0$, $w(t)$ traces a straight oscillation in the rotating frame while the factor $e^{-i\Omega_z t}$ rotates the swing plane clockwise at rate $\omega_F = \Omega\sin\lambda$.

## Worked example

A planet rotates with angular speed $\Omega = 1.0 \times 10^{-4}\text{ rad/s}$ and gravity $g = 10\text{ m/s}^2$. At latitude $\lambda = 30^\circ$ ($\sin 30^\circ = 0.5$, $\cos 30^\circ \approx 0.866$), find: (1) the horizontal Coriolis acceleration on a wind blowing north at $v_N = 20\text{ m/s}$; (2) the Foucault precession angular speed $\omega_F$; and (3) the eastward deflection of a ball dropped for $t = 6\text{ s}$ at the equator ($\lambda = 0^\circ$).

First, $f = 2\Omega\sin 30^\circ = 2(10^{-4})(0.5) = 1.0 \times 10^{-4}\text{ s}^{-1}$, so $a_{\text{Cor},E} = f v_N = (10^{-4}\text{ s}^{-1})(20\text{ m/s}) = 2.0 \times 10^{-3}\text{ m/s}^2$ eastward. Second, $\omega_F = \Omega\sin 30^\circ = 5.0 \times 10^{-5}\text{ rad/s}$. Third, at the equator ($\cos 0^\circ = 1$),
$$\Delta x_{\text{east}} = \frac{1}{3}(10^{-4})(10)(6)^3 = \frac{1}{3}(10^{-3})(216) = 0.072\text{ m} = 7.2\text{ cm}.$$
Dimensional check: $(\text{s}^{-1})(\text{m/s}^2)(\text{s}^3) = \text{m}$.

## Limiting cases and validity

At the equator ($\lambda = 0^\circ$), $\sin\lambda = 0$, so horizontal Coriolis deflection and Foucault precession vanish ($T_F \to \infty$), whereas the eastward drop deflection peaks ($\cos 0^\circ = 1$). At the poles ($\lambda = \pm 90^\circ$), Foucault precession reaches the full planetary rotation rate ($T_F = T_{\text{sidereal}} \approx 23.93\text{ h}$) while eastward drop deflection vanishes. The first-order formulas neglect $O(\Omega^2)$ corrections, air drag and elliptical pendulum-bob drift.

### Common mistake

Students frequently claim that household sink drains spin opposite ways across the equator because of the Coriolis force. For a $0.3\text{ m}$ basin with $v \sim 0.3\text{ m/s}$, the Rossby number $\text{Ro} = v/(fL) \sim 10^4 \gg 1$: initial swirl and basin geometry overwhelm Earth's Coriolis effect by four orders of magnitude.

## Related concepts

This lesson builds on Rotating reference frames and fictitious forces. It connects to Simple harmonic oscillator dynamics and geophysical fluid dynamics.
