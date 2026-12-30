# Poisson and Laplace equations in electrostatics

In real electrostatic engineering, charge distributions on conductors are rarely known beforehand; instead, we know the voltages held on metallic boundaries and want to determine the potential throughout the intervening space. Combining Gauss's law with the gradient relation between field and potential produces Poisson's equation, a second-order elliptic partial differential equation linking the curvature of $V$ directly to the local volume charge density. In charge-free regions it reduces to Laplace's equation, whose harmonic solutions possess remarkable smoothness and cannot sustain local maxima or minima in the interior.

## Charge density from a polynomial potential via Poisson's equation

Given an explicit potential $V(x, y, z)$ in a region, Poisson's equation $\nabla^2 V = -\rho/\varepsilon_0$ acts in reverse to determine the volume charge density required to sustain it:
$$\rho(x, y, z) = -\varepsilon_0 \left(\frac{\partial^2 V}{\partial x^2} + \frac{\partial^2 V}{\partial y^2} + \frac{\partial^2 V}{\partial z^2}\right).$$
Positive charge density makes the Laplacian negative (concave-down potential peak), whereas negative charge density produces positive curvature.

## One-dimensional Laplace solution between parallel plates

When potential varies along a single coordinate $x$ in a charge-free gap between parallel conducting plates at $x = 0$ (potential $V_1$) and $x = d$ (potential $V_2$), Laplace's equation simplifies to $d^2 V/dx^2 = 0$. Integrating twice gives the linear profile
$$V(x) = V_1 + \frac{V_2 - V_1}{d}\,x,$$
which corresponds to a constant electric field $E_x = -(V_2 - V_1)/d$ across the gap.

## Harmonicity check and coefficient balancing in two dimensions

A two-dimensional potential $V(x, y)$ in a charge-free region must satisfy Laplace's equation $\partial^2 V/\partial x^2 + \partial^2 V/\partial y^2 = 0$. For a quadratic form $V(x, y) = a x^2 + b y^2 + c x y + d x + e y + f$, computing second derivatives gives $\nabla^2 V = 2a + 2b$. Therefore the potential is harmonic if and only if $b = -a$, producing saddle-shaped equipotentials (the geometry of a quadrupole ion trap) rather than bowls or peaks.

## Definition

Poisson's equation in electrostatics is
$$\nabla^2 V = -\frac{\rho}{\varepsilon_0},$$
where $\nabla^2 = \nabla \cdot \nabla$ is the scalar Laplacian operator (SI unit $\text{m}^{-2}$), $V$ is electric potential ($\text{V}$), $\rho$ is volume charge density ($\text{C/m}^3$, dimension $\text{I}\cdot\text{T}\cdot\text{L}^{-3}$) and $\varepsilon_0$ is vacuum permittivity. Where $\rho = 0$, this reduces to Laplace's equation $\nabla^2 V = 0$. In spherical symmetry depending only on $r$, $\nabla^2 V = \frac{1}{r^2}\frac{d}{dr}\left(r^2\frac{dV}{dr}\right)$; in cylindrical symmetry depending only on $s$, $\nabla^2 V = \frac{1}{s}\frac{d}{ds}\left(s\frac{dV}{ds}\right)$.

## Derivation

Start from the differential form of Gauss's law ($\nabla \cdot \mathbf{E} = \rho/\varepsilon_0$) together with the conservative electrostatic relation $\mathbf{E} = -\nabla V$ guaranteed by $\nabla \times \mathbf{E} = \mathbf{0}$. Substituting $\mathbf{E} = -\nabla V$ into Gauss's law gives
$$\nabla \cdot (-\nabla V) = \frac{\rho}{\varepsilon_0} \implies \nabla^2 V = -\frac{\rho}{\varepsilon_0}.$$
In Cartesian coordinates, expanding the divergence of the gradient yields $\partial_x^2 V + \partial_y^2 V + \partial_z^2 V = -\rho/\varepsilon_0$. Setting $\rho = 0$ in source-free space immediately produces Laplace's equation $\nabla^2 V = 0$. Because the Laplacian measures the difference between $V(\mathbf{r})$ and its average on an infinitesimal surrounding sphere, $\nabla^2 V = 0$ forces every interior point to equal the average of its neighbors, forbidding strict interior extrema (Earnshaw's theorem).

## Worked example

Inside a semiconductor depletion layer of width $d$, the electrostatic potential is $V(x, y) = 400 x^2 - 150 y^2 + 60 xy$ (volts, with $x, y$ in meters). Compute $\nabla^2 V$ and the corresponding charge density $\rho/\varepsilon_0$ in $\text{V/m}^2$.

1. Differentiate twice in each coordinate:
$$\frac{\partial^2 V}{\partial x^2} = 800\text{ V/m}^2, \qquad \frac{\partial^2 V}{\partial y^2} = -300\text{ V/m}^2, \qquad \frac{\partial^2 V}{\partial z^2} = 0.$$
2. Sum to obtain the Laplacian:
$$\nabla^2 V = 800 - 300 = 500\text{ V/m}^2.$$
3. Apply Poisson's equation $\rho/\varepsilon_0 = -\nabla^2 V = -500\text{ V/m}^2$, so $\rho = -500\varepsilon_0 \approx -4.43\text{ nC/m}^3$.
Unit check: $\varepsilon_0 \nabla^2 V$ has units $(\text{C}^2/(\text{N}\cdot\text{m}^2))(\text{N}\cdot\text{m}/(\text{C}\cdot\text{m}^2)) = \text{C/m}^3$.

## Limiting cases and validity

- **Zero charge limit ($\rho \to 0$):** Poisson's equation continuously reduces to Laplace's equation, and any non-zero Laplacian indicates space charge must exist in that region.
- **Curvilinear coordinate pitfall:** In cylindrical or spherical coordinates, $d^2 V/dr^2 = 0$ is NOT Laplace's equation; one must include the metric factors giving $V(s) = A\ln s + B$ (cylindrical) and $V(r) = A/r + B$ (spherical).
- **Static regime:** At high frequencies where displacement current matters, the scalar potential satisfies the inhomogeneous wave equation $\nabla^2 V - \frac{1}{c^2}\frac{\partial^2 V}{\partial t^2} = -\rho/\varepsilon_0$ (in Lorenz gauge) rather than Poisson's equation.

### Common mistake

Writing $\nabla^2 V = +\rho/\varepsilon_0$ without the minus sign, or applying the one-dimensional Cartesian formula $d^2 V/dr^2 = 0$ to spherical or cylindrical coaxial geometries instead of using the full curvilinear Laplacian.

## Related concepts

This lesson builds on Gauss's law for electric flux, Electric potential and conservative electrostatic fields and Laplace equation. It provides the foundation for Uniqueness theorems for electrostatic potentials.
