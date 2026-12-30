# Central-force reduction and effective potential

Two stars orbiting each other in three-dimensional space start with six coupled coordinates, yet central-force reduction collapses the entire problem to a single one-dimensional radial equation! First, transforming to center-of-mass and relative coordinates turns the two-body problem into one effective particle of reduced mass $\mu$ orbiting a fixed center. Next, conservation of angular momentum confines motion to a plane and folds the azimuthal kinetic energy into a repulsive centrifugal barrier $L^2/(2\mu r^2)$, creating an effective 1D potential $U_{\text{eff}}(r)$ that exposes circular radii, apsides and orbital stability at a glance.

## Definition

Two bodies of masses $m_1, m_2 > 0$ ($\text{kg}$) interacting via a central potential $U(r)$ ($\text{J}$) depending only on separation $r = \|\mathbf{r}_1 - \mathbf{r}_2\|$ ($\text{m}$) reduce to one particle of reduced mass $\mu = \frac{m_1 m_2}{m_1 + m_2}$ ($\text{kg}$) moving in a fixed plane with polar coordinates $(r, \theta)$. Conserved angular momentum is $L = \mu r^2 \dot{\theta}$ ($\text{kg}\cdot\text{m}^2/\text{s}$). Total relative energy ($\text{J}$) is
$$E = \frac{1}{2}\mu\dot{r}^2 + U_{\text{eff}}(r), \qquad U_{\text{eff}}(r) = U(r) + \frac{L^2}{2\mu r^2}.$$

## Two-body reduced mass and planar confinement

Because the mutual force $\mathbf{F}_{12} = -U'(r)\hat{\mathbf{r}}$ lies along $\mathbf{r} = \mathbf{r}_1 - \mathbf{r}_2$, the relative torque vanishes ($\mathbf{r} \times \mathbf{F}_{12} = \mathbf{0}$), conserving $\mathbf{L} = \mu\mathbf{r}\times\dot{\mathbf{r}}$. Since $\mathbf{r}\cdot\mathbf{L} = 0$ at all times, the relative trajectory stays permanently in the plane perpendicular to $\mathbf{L}$.

## Effective potential and circular orbit radii

Equilibria of the 1D radial equation $\mu\ddot{r} = -U_{\text{eff}}'(r)$ correspond to circular orbits of constant radius $r_0$ where
$$U_{\text{eff}}'(r_0) = U'(r_0) - \frac{L^2}{\mu r_0^3} = 0 \iff F(r_0) = -\frac{L^2}{\mu r_0^3} = -\frac{\mu v^2}{r_0}.$$
For gravity $U(r) = -k/r$ ($k = G m_1 m_2$), this fixes $r_0 = L^2/(\mu k)$ and $U_{\text{eff}}(r_0) = -\mu k^2/(2L^2)$. Turning points $r_{\min}$ (periapsis) and $r_{\max}$ (apoapsis) satisfy $U_{\text{eff}}(r) = E$.

## Radial stability of circular orbits and Bertrand's test

A circular orbit at $r_0$ is radially stable if and only if $U_{\text{eff}}''(r_0) > 0$. For a power-law attractive force $F(r) = -C r^n$, checking $U_{\text{eff}}''(r_0) > 0$ proves circular orbits are stable if and only if $n > -3$ (so inverse-square $n = -2$ and Hookean $n = +1$ are stable, while inverse-cube $n = -3$ is marginal and inverse-fourth $n = -4$ is unstable). Small radial perturbations around a stable circular orbit oscillate at epicyclic frequency $\omega_r = \sqrt{U_{\text{eff}}''(r_0)/\mu}$.

## Derivation

Write the relative kinetic energy in polar coordinates: $K = \frac{1}{2}\mu(\dot{r}^2 + r^2\dot{\theta}^2)$. Eliminate $\dot{\theta} = L/(\mu r^2)$ using constant angular momentum $L$:
$$K = \frac{1}{2}\mu\dot{r}^2 + \frac{1}{2}\mu r^2\left(\frac{L}{\mu r^2}\right)^2 = \frac{1}{2}\mu\dot{r}^2 + \frac{L^2}{2\mu r^2}.$$
Adding $U(r)$ yields $E = \frac{1}{2}\mu\dot{r}^2 + U_{\text{eff}}(r)$. Differentiating with respect to time gives $\mu\ddot{r} = -U_{\text{eff}}'(r) = F(r) + L^2/(\mu r^3)$. Differentiating again at $r_0$ where $L^2/(\mu r_0^3) = -F(r_0)$ yields
$$U_{\text{eff}}''(r_0) = -F'(r_0) + \frac{3L^2}{\mu r_0^4} = -F'(r_0) - \frac{3F(r_0)}{r_0}.$$
For $F(r) = -C r^n$ ($C > 0$), $U_{\text{eff}}''(r_0) = C(n + 3)r_0^{n-1} > 0 \iff n > -3$.

## Worked example

A particle of mass $\mu = 2\text{ kg}$ moves in an attractive inverse-square potential $U(r) = -16/r$ (joules, $r$ in meters, so $k = 16\text{ J}\cdot\text{m}$) with angular momentum $L = 8\text{ kg}\cdot\text{m}^2/\text{s}$. Find the circular orbit radius $r_0$, the minimum effective potential $U_{\text{eff}}(r_0)$ and the radial oscillation frequency $\omega_r$ around $r_0$.

Write $U_{\text{eff}}(r) = -16/r + 64/(4r^2) = -16/r + 16/r^2$. Set $U_{\text{eff}}'(r) = 16/r^2 - 32/r^3 = 0 \implies r_0 = 2\text{ m}$. At $r_0 = 2\text{ m}$, $U_{\text{eff}}(2) = -16/2 + 16/4 = -8 + 4 = -4\text{ J}$. Compute the second derivative: $U_{\text{eff}}''(r) = -32/r^3 + 96/r^4$, so $U_{\text{eff}}''(2) = -32/8 + 96/16 = -4 + 6 = 2\text{ N/m} > 0$ (stable). Thus
$$\omega_r = \sqrt{\frac{U_{\text{eff}}''(2)}{\mu}} = \sqrt{\frac{2\text{ N/m}}{2\text{ kg}}} = 1\text{ rad/s},$$
which equals the orbital angular speed $\dot{\theta} = L/(\mu r_0^2) = 8/(2\cdot 4) = 1\text{ rad/s}$ (explaining why Kepler orbits close cleanly!).

## Limiting cases and validity

As $m_2 \to \infty$, $\mu = m_1 m_2/(m_1 + m_2) \to m_1$, recovering the fixed-center one-body limit. When $L = 0$, the centrifugal barrier vanishes and the particle plunges straight into the origin. When $L > 0$, the $L^2/(2\mu r^2)$ barrier prevents the particle from ever reaching $r = 0$ in any potential less singular than $-1/r^2$. Central-force reduction assumes strictly isolated pairwise forces; a third gravitating body breaks exact integrability.

### Common mistake

Students frequently confuse the centrifugal potential term $+L^2/(2\mu r^2)$ with a negative sign or mistake reduced mass $\mu$ for the average mass $(m_1 + m_2)/2$. Notice $\mu$ is always strictly smaller than the lighter of the two masses ($\mu < \min(m_1, m_2)$) and equals $m/2$ for two equal masses.

## Related concepts

This lesson builds on Newtonian gravitation and Gauss's law for gravity and Torque and angular momentum of a particle. It leads directly to Kepler's laws and orbital mechanics and Radial Schrodinger equation in central potentials.
