# Method of images in electrostatics

When a point charge approaches a grounded metal surface, free electrons in the conductor redistribute to keep the entire surface at zero potential. Computing the resulting electric field directly from the unknown induced surface charge density is difficult, yet the first uniqueness theorem provides a remarkably elegant shortcut. If we remove the conductor and place a small set of fictitious image charges outside the physical region of interest so that the boundary remains an equipotential at $V = 0$, the resulting potential inside the physical region is guaranteed to be exact. The image construction works only for highly symmetric boundaries such as planes, wedges and spheres.

## Attraction force between a point charge and a grounded plane

Place a point charge $q$ at perpendicular distance $d > 0$ above an infinite grounded conducting plane at $z = 0$. Placing a single image charge $q' = -q$ at $z = -d$ makes $V(x, y, 0) = 0$ identically. For $z > 0$, the real charge experiences the exact same electric field as if $q'$ were present at distance $2d$, yielding an attractive force toward the plane of magnitude
$$F = \frac{1}{4\pi\varepsilon_0}\frac{q^2}{(2d)^2} = \frac{k_e q^2}{4d^2}.$$
The force is always attractive regardless of the sign of $q$.

## Induced surface charge density on a grounded conducting plane

Using $E_z(x, y, 0^+) = -\partial V/\partial z|_{z=0^+}$ and the conductor boundary relation $\sigma = \varepsilon_0 E_z(x, y, 0^+)$, the induced surface charge density at radial distance $r = \sqrt{x^2 + y^2}$ from the foot of the perpendicular is
$$\sigma(r) = -\frac{q d}{2\pi (r^2 + d^2)^{3/2}}.$$
It peaks directly beneath the charge at $r = 0$ with $\sigma(0) = -q/(2\pi d^2)$, and integrating $\sigma(r)$ over the entire plane recovers total induced charge $Q_{\text{ind}} = -q$.

## Image charge and position for a grounded conducting sphere

For a point charge $q$ located at distance $a > R$ from the center of a grounded conducting sphere of radius $R$, a single image charge placed inside the sphere along the line connecting the center and $q$ enforces $V = 0$ on the entire spherical surface:
$$q' = -\frac{R}{a}\,q, \qquad b = \frac{R^2}{a}.$$
Because $a > R$, the image always lies strictly inside the sphere ($b < R$), outside the physical region $r > R$.

## Definition

In the method of images, a physical domain $\Omega$ with specified charge density $\rho$ and Dirichlet boundary condition $V|_{\partial\Omega} = V_0$ is solved by introducing auxiliary image charges strictly outside $\Omega$ (in $\mathbb{R}^3 \setminus \Omega$). Coordinates for the grounded plane put the conductor on $z = 0$ and the physical half-space at $z > 0$, with outward normal $+\hat{\mathbf{z}}$. Image charge $q'$ has SI unit $\text{C}$, image position $b$ has unit $\text{m}$, force $F$ has unit $\text{N}$ and induced surface charge density $\sigma$ has unit $\text{C/m}^2$.

## Derivation

For a charge $q$ at $(0, 0, d)$ above the plane $z = 0$, combine its potential with an image $q' = -q$ at $(0, 0, -d)$:
$$V(x, y, z) = \frac{q}{4\pi\varepsilon_0}\left(\frac{1}{\sqrt{x^2 + y^2 + (z - d)^2}} - \frac{1}{\sqrt{x^2 + y^2 + (z + d)^2}}\right).$$
In the physical half-space $z > 0$, $V$ satisfies Poisson's equation with the single physical source $q$ at $(0, 0, d)$ (the image lies at $z = -d < 0$). On $z = 0$, the two square roots are identical so $V(x, y, 0) = 0$; moreover, $V \to 0$ as $r \to \infty$. By the first uniqueness theorem, $V$ is the exact solution for $z \ge 0$. Differentiating with respect to $z$ at $z = 0^+$ yields
$$\sigma(r) = -\varepsilon_0 \left.\frac{\partial V}{\partial z}\right|_{z=0^+} = -\frac{q}{4\pi}\left(\frac{d}{(r^2 + d^2)^{3/2}} + \frac{d}{(r^2 + d^2)^{3/2}}\right) = -\frac{qd}{2\pi(r^2 + d^2)^{3/2}}.$$

## Worked example

A point charge $q = +6.0\,\mu\text{C}$ is placed at distance $a = 0.50\text{ m}$ from the center of a grounded conducting sphere of radius $R = 0.20\text{ m}$. Find the image charge $q'$, its distance $b$ from the sphere center and the magnitude of the force pulling $q$ toward the sphere ($k_e = 9 \times 10^9\text{ N}\cdot\text{m}^2/\text{C}^2$).

1. Image charge: $q' = -(R/a)q = -(0.20/0.50)(6.0\,\mu\text{C}) = -2.4\,\mu\text{C}$.
2. Image position: $b = R^2/a = (0.20)^2 / 0.50 = 0.04 / 0.50 = 0.08\text{ m}$ from the center.
3. Separation between $q$ and $q'$: $a - b = 0.50 - 0.08 = 0.42\text{ m}$.
4. Attractive force magnitude:
$$F = k_e \frac{|q q'|}{(a - b)^2} = (9 \times 10^9)\frac{(6.0 \times 10^{-6})(2.4 \times 10^{-6})}{(0.42)^2} = \frac{0.1296}{0.1764} \approx 0.735\text{ N}.$$
Unit check: $(\text{N}\cdot\text{m}^2/\text{C}^2)\cdot\text{C}^2/\text{m}^2 = \text{N}$.

## Limiting cases and validity

- **Plane limit of a sphere ($R \to \infty$ with $d = a - R$ fixed):** As $R \to \infty$, $q' = -q R/(R + d) \to -q$ and $a - b = a - R^2/a = (a^2 - R^2)/a \to 2d$, recovering the grounded plane result.
- **No-interior-validity boundary:** The image potential is strictly FALSE inside the conductor ($z < 0$ or $r < R$), where the real potential is identically zero and the real electric field vanishes.
- **Work factor of one-half:** The potential energy of $q$ above a grounded plane is $U = -k_e q^2/(4d)$, half the pair energy of two real charges, because fields exist only in the $z > 0$ half-space.

### Common mistake

Computing the electrostatic energy of a charge above a grounded plane as $-k_e q^2/(2d)$ instead of $-k_e q^2/(4d)$ by treating the image as a real charge whose own field energy resides in the $z < 0$ half-space, or applying the image formula inside the metal where $V$ is actually constant.

## Related concepts

This lesson builds on Uniqueness theorems for electrostatic potentials and The method of images. It provides a core analytical technique for boundary-value problems in electrostatics and capacitance design.
