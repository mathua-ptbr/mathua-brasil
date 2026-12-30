# Kepler's laws and orbital mechanics

Johannes Kepler distilled decades of Tycho Brahe's naked-eye planetary sightings into three crisp geometric laws, and Isaac Newton proved they follow inevitably from inverse-square gravitation. Today those same equations govern every satellite, interplanetary transfer and exoplanet survey: the vis-viva equation fixes orbital speed at every point of an ellipse, Kepler's third law links orbital period to semi-major axis and Hohmann transfers hop spacecraft between orbits with minimal fuel.

## Definition

For a small body of mass $m \ll M$ orbiting a central mass $M$ with gravitational parameter $\mu_G = GM$ ($\text{m}^3/\text{s}^2$, dimension $[L]^3[T]^{-2}$), the orbital trajectory in polar coordinates $(r, \theta)$ measured from periapsis is a conic section:
$$r(\theta) = \frac{p}{1 + \varepsilon\cos\theta}, \qquad p = \frac{L^2}{m^2\mu_G},$$
with semi-latus rectum $p > 0$ ($\text{m}$) and dimensionless eccentricity $\varepsilon \ge 0$ ($\varepsilon = 0$ circle, $0 < \varepsilon < 1$ ellipse, $\varepsilon = 1$ parabola, $\varepsilon > 1$ hyperbola). For an ellipse with semi-major axis $a$ ($\text{m}$), periapsis is $r_p = a(1 - \varepsilon)$, apoapsis is $r_a = a(1 + \varepsilon)$ and $a = (r_p + r_a)/2$.

## Kepler's three laws and orbital periods

Kepler's first law states bound orbits are ellipses with $M$ at one focus. The second law states the radius vector sweeps equal areas in equal times ($dA/dt = L/(2m) = \text{const}$), forcing $r_p v_p = r_a v_a$ at the apsides. Kepler's third law relates orbital period $T$ ($\text{s}$) to semi-major axis $a$:
$$T^2 = \frac{4\pi^2}{\mu_G}a^3 \implies \frac{T_2}{T_1} = \left(\frac{a_2}{a_1}\right)^{3/2}.$$

## Vis-viva equation and orbital energy

Total specific orbital energy ($\text{J/kg}$) of an elliptical orbit depends strictly on the semi-major axis $a$, never on eccentricity $\varepsilon$:
$$\frac{E}{m} = \frac{1}{2}v^2 - \frac{\mu_G}{r} = -\frac{\mu_G}{2a} \iff v^2 = \mu_G\left(\frac{2}{r} - \frac{1}{a}\right).$$
For a circular orbit ($r = a$), this reduces to $v_c = \sqrt{\mu_G/r}$, $K = -E$ and $U = 2E$ (the gravitational virial theorem).

## Apsidal speeds and Hohmann orbital transfers

Comparing periapsis and apoapsis gives $v_p / v_a = r_a / r_p = (1 + \varepsilon)/(1 - \varepsilon)$. To transfer between two coplanar circular orbits of radii $r_1 < r_2$, a Hohmann transfer uses an intermediate ellipse with $r_p = r_1$, $r_a = r_2$ and semi-major axis $a_t = (r_1 + r_2)/2$; the required initial burn impulse is $\Delta v_1 = \sqrt{\mu_G(2/r_1 - 1/a_t)} - \sqrt{\mu_G/r_1}$.

## Derivation

At periapsis $r_p$ and apoapsis $r_a$, radial speed vanishes ($\dot{r} = 0$), so angular momentum conservation gives $r_p v_p = r_a v_a$ and energy conservation gives
$$\frac{1}{2}v_p^2 - \frac{\mu_G}{r_p} = \frac{1}{2}v_a^2 - \frac{\mu_G}{r_a}.$$
Substitute $v_a = v_p(r_p/r_a)$ and simplify:
$$\frac{1}{2}v_p^2\frac{r_a^2 - r_p^2}{r_a^2} = \mu_G\frac{r_a - r_p}{r_p r_a} \implies v_p^2 = \frac{2\mu_G r_a}{r_p(r_p + r_a)} = \frac{\mu_G r_a}{a r_p}.$$
Inserting $v_p^2$ back into $E/m$ gives $E/m = \frac{\mu_G}{r_p}\left(\frac{r_a}{2a} - 1\right) = -\frac{\mu_G}{2a}$ since $r_p + r_a = 2a$. For a circular orbit ($r = a$), centripetal balance $v^2/a = \mu_G/a^2$ with $v = 2\pi a/T$ directly gives $T^2 = 4\pi^2 a^3/\mu_G$.

## Worked example

A satellite orbits a planet with gravitational parameter $\mu_G = 1.0 \times 10^{14}\text{ m}^3/\text{s}^2$ in an elliptical orbit with periapsis $r_p = 5 \times 10^6\text{ m}$ and apoapsis $r_a = 15 \times 10^6\text{ m}$. Find the semi-major axis $a$, eccentricity $\varepsilon$, periapsis speed $v_p$ and apoapsis speed $v_a$.

Compute $a = (r_p + r_a)/2 = (5 + 15)/2 \times 10^6 = 10 \times 10^6\text{ m} = 1.0 \times 10^7\text{ m}$. Eccentricity is $\varepsilon = (r_a - r_p)/(r_a + r_p) = 10 / 20 = 0.5$. Apply the vis-viva equation at periapsis:
$$v_p = \sqrt{10^{14}\left(\frac{2}{5 \times 10^6} - \frac{1}{10^7}\right)} = \sqrt{10^{14}(3 \times 10^{-7})} = \sqrt{3 \times 10^7} \approx 5477.23\text{ m/s}.$$
By angular momentum conservation, $v_a = v_p(r_p/r_a) = v_p/3 \approx 1825.74\text{ m/s}$. Dimensional check: $\sqrt{(\text{m}^3/\text{s}^2)/\text{m}} = \text{m/s}$.

## Limiting cases and validity

When $\varepsilon = 0$, $r_p = r_a = a$ and $v_p = v_a = \sqrt{\mu_G/a}$. As $a \to \infty$ ($E \to 0$), the ellipse opens into a parabola with $v = \sqrt{2\mu_G/r} = v_{\text{esc}}$. For binary stars of comparable masses $m_1$ and $m_2$, $\mu_G$ in Kepler's third law must be replaced by $G(m_1 + m_2)$. Atmospheric drag, planetary oblateness ($J_2$) and third-body perturbations gradually alter orbital elements over many revolutions.

### Common mistake

Students frequently assume a satellite speeds up when boosted to a higher circular orbit. Counterintuitively, a higher circular orbit has a LOWER speed ($v_c = \sqrt{\mu_G/r}$) even though it has a HIGHER total energy ($E = -\mu_G m/(2r)$ becomes less negative)—a classic manifestation of negative gravitational heat capacity.

## Related concepts

This lesson builds on Central-force reduction and effective potential and Newtonian gravitation and Gauss's law for gravity. It applies conservation of angular momentum and energy directly to astrophysics and orbital mechanics.
