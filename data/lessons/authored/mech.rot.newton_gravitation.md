# Newtonian gravitation and Gauss's law for gravity

Newton unified terrestrial falling apples and celestial planetary orbits with one inverse-square law: every pair of masses attracts along the line joining them with a force proportional to the product of their masses and inversely proportional to the square of their separation. For extended planets, stars and galactic halos, Gauss's law for gravity turns the divergence theorem into an effortless shortcut—proving Newton's shell theorem in three lines and computing gravitational fields both outside and deep inside spherical mass distributions.

## Definition

The gravitational force exerted by point mass $M > 0$ at the origin on point mass $m > 0$ at position $\mathbf{r}$ ($r = \|\mathbf{r}\| > 0$, $\text{m}$) is
$$\mathbf{F}_g = -\frac{GMm}{r^2}\hat{\mathbf{r}} = m\mathbf{g}(\mathbf{r}),$$
where $G \approx 6.674 \times 10^{-11}\text{ N}\cdot\text{m}^2/\text{kg}^2$ ($[M]^{-1}[L]^3[T]^{-2}$) is Newton's gravitational constant and $\mathbf{g}(\mathbf{r})$ ($\text{m/s}^2 = \text{N/kg}$) is the gravitational field. Gravitational potential energy (vanishing at $r \to \infty$) is $U(r) = -GMm/r$ ($\text{J}$), and gravitational potential is $\Phi(r) = U/m = -GM/r$ ($\text{J/kg}$).

## Inverse-square gravitational field and potential

For a point mass or outside a spherically symmetric body of mass $M$, the field magnitude decays as $g(r) = GM/r^2 = g_0 (R/r)^2$, where $g_0 = GM/R^2$ is surface gravity at radius $R$. Doubling the distance from the planet's center cuts gravity to one-quarter. Superposition sums $\mathbf{g}$ vectorially and $\Phi$ scalarly across multiple masses.

## Gauss's law for gravity and Newton's shell theorem

For any closed Gaussian surface $S$ enclosing total mass $M_{\text{enc}}$, the gravitational flux obeys
$$\oint_S \mathbf{g}\cdot d\mathbf{A} = -4\pi G M_{\text{enc}}.$$
By spherical symmetry, a uniform spherical shell exerts zero gravitational field everywhere inside its hollow cavity ($M_{\text{enc}} = 0$) and acts outside exactly as if all its mass were concentrated at the center. Inside a uniform solid sphere of mass $M$ and radius $R$, $M_{\text{enc}}(r) = M(r/R)^3$, so gravity grows linearly with radius:
$$g(r) = \frac{GM}{R^3}r = g_0\frac{r}{R} \quad (0 \le r \le R).$$

## Escape velocity and gravitational binding energy

To escape from radius $r$ to $r \to \infty$ with zero final speed ($E = K + U = 0$), a projectile needs the escape speed
$$v_{\text{esc}} = \sqrt{\frac{2GM}{r}} = \sqrt{2 g(r) r},$$
which is $\sqrt{2}$ times the circular orbital speed at the same radius and strictly independent of the projectile's mass $m$.

## Derivation

Consider a point mass $M$ at the center of a sphere of radius $r$. The radially inward field $\mathbf{g} = -(GM/r^2)\hat{\mathbf{r}}$ has constant magnitude over area $4\pi r^2$, so $\oint \mathbf{g}\cdot d\mathbf{A} = (-GM/r^2)(4\pi r^2) = -4\pi G M$, independent of $r$. By superposition and the divergence theorem, $\nabla\cdot\mathbf{g} = -4\pi G\rho$ locally and $\oint_S \mathbf{g}\cdot d\mathbf{A} = -4\pi G M_{\text{enc}}$ globally. Inside a uniform sphere of density $\rho = 3M/(4\pi R^3)$ at $r < R$, $M_{\text{enc}} = \frac{4}{3}\pi r^3\rho = M(r/R)^3$, so $-g(r)(4\pi r^2) = -4\pi G M r^3/R^3 \implies g(r) = GMr/R^3$.

## Worked example

A uniform spherical planet has radius $R = 4000\text{ km} = 4 \times 10^6\text{ m}$ and surface gravity $g_0 = 9\text{ m/s}^2$. Find: (1) the gravitational field at depth $R/3$ below the surface (i.e., at $r = 2R/3$); (2) the field at altitude $h = 2R$ above the surface ($r = 3R$); and (3) the surface escape speed $v_{\text{esc}}$.

Inside the uniform sphere ($r = 2R/3$), $g(2R/3) = g_0(2/3) = 9(2/3) = 6\text{ m/s}^2$. Outside at $r = 3R$, $g(3R) = g_0(R/(3R))^2 = 9 / 9 = 1\text{ m/s}^2$. For surface escape speed,
$$v_{\text{esc}} = \sqrt{2 g_0 R} = \sqrt{2(9\text{ m/s}^2)(4 \times 10^6\text{ m})} = \sqrt{72 \times 10^6} = 6000\sqrt{2} \approx 8485.28\text{ m/s}.$$
Dimensional check: $\sqrt{(\text{m/s}^2)(\text{m})} = \text{m/s}$.

## Limiting cases and validity

At the planet's center ($r = 0$), $g(0) = 0$ by symmetry even though gravitational potential $\Phi(0) = -\frac{3}{2}GM/R$ is at its deepest negative minimum. As $r \to \infty$, $g(r) \to 0$ and $U(r) \to 0$. Newtonian gravity breaks down in strong gravitational fields where $2GM/(rc^2)$ is not small (black holes, Mercury's perihelion precession, gravitational lensing), where Einstein's general relativity is required.

### Common mistake

Students often plug altitude $h$ above the surface directly into $g = GM/h^2$ instead of distance from the planet's center $r = R + h$, or use $U = mgh$ for spacecraft moving thousands of kilometers away from a planet. Always measure $r$ from the center and use $U = -GMm/r$ whenever $h$ is comparable to $R$.

## Related concepts

This lesson builds on Conservative forces and potential energy and The divergence theorem. It prepares Central-force reduction and effective potential and Kepler's laws and orbital mechanics.
