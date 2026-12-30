# Electrodynamic potentials and Lorenz gauge

In electrodynamics, $\mathbf{E}$ and $\mathbf{B}$ form six coupled scalar components governed by eight scalar first-order Maxwell equations. Introducing the scalar potential $V(\mathbf{r}, t)$ and magnetic vector potential $\mathbf{A}(\mathbf{r}, t)$ automatically satisfies the two homogeneous Maxwell equations ($\nabla\cdot\mathbf{B} = 0$ and $\nabla\times\mathbf{E} = -\partial\mathbf{B}/\partial t$), reducing the system to four components. Because physical fields are invariant under a simultaneous gauge transformation of both $V$ and $\mathbf{A}$, we are free to impose the **Lorenz gauge** condition—which decouples $V$ and $\mathbf{A}$ completely into four identical inhomogeneous wave equations propagating at speed $c$.

## Electrodynamic electric field from scalar and vector potentials

Because $\nabla\cdot\mathbf{B} = 0$ still holds in electrodynamics, we keep $\mathbf{B} = \nabla\times\mathbf{A}$. Substituting this into Faraday's law $\nabla\times(\mathbf{E} + \partial\mathbf{A}/\partial t) = \mathbf{0}$ shows that $\mathbf{E} + \partial\mathbf{A}/\partial t$ is curl-free and therefore equals $-\nabla V$:
$$\mathbf{E}(\mathbf{r}, t) = -\nabla V(\mathbf{r}, t) - \frac{\partial \mathbf{A}(\mathbf{r}, t)}{\partial t}, \qquad \mathbf{B}(\mathbf{r}, t) = \nabla \times \mathbf{A}(\mathbf{r}, t).$$
Both spatial voltage gradients and time-varying vector potentials now contribute to the physical electric field.

## Gauge transformation preserving physical E and B fields

For any smooth scalar function $\Lambda(\mathbf{r}, t)$, simultaneously transforming
$$\mathbf{A}' = \mathbf{A} + \nabla\Lambda, \qquad V' = V - \frac{\partial\Lambda}{\partial t}$$
leaves both physical fields completely invariant: $\mathbf{B}' = \nabla\times\mathbf{A}' = \mathbf{B}$ and $\mathbf{E}' = -\nabla(V - \partial_t\Lambda) - \partial_t(\mathbf{A} + \nabla\Lambda) = -\nabla V - \partial_t\mathbf{A} = \mathbf{E}$. Only gauge-invariant quantities (like $\mathbf{E}$, $\mathbf{B}$ and closed-loop phases) are directly observable.

## Lorenz gauge condition linking spatial and temporal derivatives

Imposing the **Lorenz gauge** condition
$$\nabla\cdot\mathbf{A} + \frac{1}{c^2}\frac{\partial V}{\partial t} = 0 \qquad \left(\text{equivalently } \nabla\cdot\mathbf{A} + \mu_0\varepsilon_0\frac{\partial V}{\partial t} = 0\right)$$
eliminates all cross-coupling between $V$ and $\mathbf{A}$ in Gauss's law and the Ampere-Maxwell law, producing two completely decoupled wave equations:
$$\nabla^2 V - \frac{1}{c^2}\frac{\partial^2 V}{\partial t^2} = -\frac{\rho}{\varepsilon_0}, \qquad \nabla^2 \mathbf{A} - \frac{1}{c^2}\frac{\partial^2 \mathbf{A}}{\partial t^2} = -\mu_0 \mathbf{J}.$$

## Definition

The electrodynamic scalar potential $V(\mathbf{r}, t)$ has SI unit volt ($\text{V}$), the magnetic vector potential $\mathbf{A}(\mathbf{r}, t)$ has unit $\text{V}\cdot\text{s/m} = \text{T}\cdot\text{m}$ and the gauge scalar $\Lambda(\mathbf{r}, t)$ has SI unit weber ($\text{V}\cdot\text{s} = \text{T}\cdot\text{m}^2$, dimension $\text{M}\cdot\text{L}^2\cdot\text{T}^{-2}\cdot\text{I}^{-1}$). The d'Alembertian wave operator is $\Box = \nabla^2 - \frac{1}{c^2}\frac{\partial^2}{\partial t^2}$ (units $\text{m}^{-2}$). Notice the spelling: Ludvig **Lorenz** (Danish physicist, 1867) formulated the gauge condition, distinct from Hendrik Lorentz of the force law.

## Derivation

Substitute $\mathbf{E} = -\nabla V - \partial\mathbf{A}/\partial t$ and $\mathbf{B} = \nabla\times\mathbf{A}$ into the two inhomogeneous Maxwell equations:
1. Gauss's law: $-\nabla^2 V - \frac{\partial}{\partial t}(\nabla\cdot\mathbf{A}) = \rho/\varepsilon_0$.
2. Ampere-Maxwell law (using $\nabla\times(\nabla\times\mathbf{A}) = \nabla(\nabla\cdot\mathbf{A}) - \nabla^2\mathbf{A}$):
$$\nabla\left(\nabla\cdot\mathbf{A} + \frac{1}{c^2}\frac{\partial V}{\partial t}\right) - \nabla^2\mathbf{A} + \frac{1}{c^2}\frac{\partial^2\mathbf{A}}{\partial t^2} = \mu_0\mathbf{J}.$$
Now impose the Lorenz gauge $\nabla\cdot\mathbf{A} = -\frac{1}{c^2}\frac{\partial V}{\partial t}$. The gradient term in Ampere-Maxwell vanishes identically, leaving $\Box\mathbf{A} = -\mu_0\mathbf{J}$, while Gauss's law immediately becomes $\nabla^2 V - \frac{1}{c^2}\frac{\partial^2 V}{\partial t^2} = -\rho/\varepsilon_0$. Furthermore, under Lorentz boosts, $\partial_\mu A^\mu = \frac{1}{c^2}\partial_t V + \nabla\cdot\mathbf{A} = 0$ is manifestly relativistically invariant!

## Worked example

Consider electrodynamic potentials $V(x, t) = 30 x - 12 t$ (volts) and $\mathbf{A}(x, t) = (5 x + 8 t)\hat{\mathbf{x}}\text{ V}\cdot\text{s/m}$ (with $x$ in meters, $t$ in seconds). Perform a gauge transformation with $\Lambda(x, t) = 4 x t\text{ V}\cdot\text{s}$. Compute $E_x$ before and after the transformation.

1. Original electric field:
$$E_x = -\frac{\partial V}{\partial x} - \frac{\partial A_x}{\partial t} = -30 - 8 = -38\text{ V/m}.$$
2. Transformed potentials:
$$V' = V - \frac{\partial\Lambda}{\partial t} = (30x - 12t) - 4x = 26x - 12t, \qquad A_x' = A_x + \frac{\partial\Lambda}{\partial x} = (5x + 8t) + 4t = 5x + 12t.$$
3. Transformed electric field:
$$E_x' = -\frac{\partial V'}{\partial x} - \frac{\partial A_x'}{\partial t} = -26 - 12 = -38\text{ V/m},$$
confirming exact gauge invariance.
Unit check: $\partial V/\partial x$ has unit $\text{V/m}$, and $\partial A_x/\partial t$ has unit $(\text{V}\cdot\text{s/m})/\text{s} = \text{V/m}$.

## Limiting cases and validity

- **Static limit ($\partial/\partial t \to 0$):** $\mathbf{E} = -\nabla V$, the Lorenz gauge reduces to the Coulomb gauge $\nabla\cdot\mathbf{A} = 0$ and the wave equations reduce to Poisson equations.
- **Coulomb versus Lorenz gauge trade-off:** In the Coulomb gauge ($\nabla\cdot\mathbf{A} = 0$), $V$ satisfies instantaneous Poisson's equation $\nabla^2 V = -\rho/\varepsilon_0$ (convenient for non-relativistic atomic physics), whereas the Lorenz gauge keeps causality and relativistic symmetry manifest, making it the standard choice for radiation and covariant electrodynamics.

### Common mistake

Applying the electrostatic formula $\mathbf{E} = -\nabla V$ without the $-\partial\mathbf{A}/\partial t$ term in time-varying problems, or changing $\mathbf{A} \to \mathbf{A} + \nabla\Lambda$ without making the paired opposite-sign change $V \to V - \partial\Lambda/\partial t$ (which alters the physical electric field).

## Related concepts

This lesson builds on Magnetic vector potential and Coulomb gauge and Maxwell equations in differential form. It provides the foundation for Retarded potentials and causal propagation and Relativistic electromagnetic field tensor.
