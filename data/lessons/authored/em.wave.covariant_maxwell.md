# Covariant Maxwell equations and field invariants

Writing Maxwell's equations in terms of the Faraday tensor $F^{\mu\nu}$, its Hodge dual $G^{\mu\nu}$ and the four-current $J^\mu = (c\rho, \mathbf{J})$ collapses all eight scalar differential equations into just two manifestly Lorentz-covariant tensor equations. This formulation proves directly that Maxwell's electromagnetism takes the exact same mathematical form in every inertial reference frame without needing a luminiferous aether. Even better, contracting $F^{\mu\nu}$ with itself and with its dual produces two **Lorentz invariants**—combinations of $\mathbf{E}$ and $\mathbf{B}$ that every inertial observer measures identically—allowing instant classification of whether a field can be transformed into a purely electric or purely magnetic field.

## First Lorentz invariant from E and B fields

Contracting the Faraday tensor with itself forms the scalar Lorentz invariant
$$\frac{1}{2} F_{\mu\nu} F^{\mu\nu} = B^2 - \frac{E^2}{c^2} = \text{invariant}$$
(equivalently $I_1 = E^2/c^2 - B^2$ has the identical value in every inertial frame). If $E > c B$ in one frame ($B^2 - E^2/c^2 < 0$), then $E' > c B'$ in *every* inertial frame: no boost can eliminate the electric field. Conversely, if $c B > E$, no boost can eliminate the magnetic field.

## Second pseudoscalar Lorentz invariant E dot B

Contracting $F^{\mu\nu}$ with its dual tensor $G_{\mu\nu} = \frac{1}{2}\epsilon_{\mu\nu\alpha\beta} F^{\alpha\beta}$ yields a second Lorentz invariant (strictly a pseudoscalar, flipping sign under spatial parity reflection):
$$\frac{1}{4} G_{\mu\nu} F^{\mu\nu} = -\frac{\mathbf{E}\cdot\mathbf{B}}{c} \implies I_2 = \mathbf{E}\cdot\mathbf{B} = \text{invariant}.$$
If $\mathbf{E}$ and $\mathbf{B}$ are perpendicular ($\mathbf{E}\cdot\mathbf{B} = 0$) in one inertial frame, they remain perpendicular in every frame! For a vacuum plane wave, *both* invariants vanish identically: $E^2/c^2 - B^2 = 0$ and $\mathbf{E}\cdot\mathbf{B} = 0$.

## Four-current continuity and boost transformation of charge density

Charge density $\rho$ and current density $\mathbf{J}$ combine into the **four-current** $J^\mu = (c\rho, J_x, J_y, J_z)$, turning charge conservation into the covariant scalar equation $\partial_\mu J^\mu = \frac{\partial\rho}{\partial t} + \nabla\cdot\mathbf{J} = 0$. Under a Lorentz boost at speed $v = \beta c$ along $+x$:
$$\rho' = \gamma\left(\rho - \frac{v}{c^2} J_x\right), \qquad J_x' = \gamma(J_x - v\rho).$$
Thus a neutral wire ($\rho = 0, J_x \neq 0$) acquires a nonzero net charge density $\rho' = -\gamma v J_x / c^2$ in a moving frame, directly explaining magnetic forces on moving charges as relativistic electrostatics!

## Definition

With metric $\eta_{\mu\nu} = \operatorname{diag}(-1, +1, +1, +1)$, the two **covariant Maxwell equations** are
$$\partial_\mu F^{\mu\nu} = \mu_0 J^\nu \quad (\text{inhomogeneous}), \qquad \partial_\mu G^{\mu\nu} = 0 \quad (\text{homogeneous, equivalently } \partial_\lambda F_{\mu\nu} + \partial_\mu F_{\nu\lambda} + \partial_\nu F_{\lambda\mu} = 0).$$
Here $J^\mu = (c\rho, \mathbf{J})$ has SI unit $\text{A/m}^2$ ($\text{I}\cdot\text{L}^{-2}$). First invariant $B^2 - E^2/c^2$ has SI unit $\text{T}^2$; second invariant $\mathbf{E}\cdot\mathbf{B}$ has SI unit $\text{V}\cdot\text{T/m}$. Both invariants are strictly unchanged under all proper Lorentz boosts and spatial rotations.

## Derivation

Compute the contraction $F_{\mu\nu} F^{\mu\nu}$ directly using $F_{0i} = -F^{0i} = -E_i/c$ and $F_{ij} = +F^{ij} = \epsilon_{ijk} B_k$ (since lowering one time index flips sign while lowering two spatial indices preserves sign):
$$F_{\mu\nu} F^{\mu\nu} = 2\sum_{i=1}^3 F_{0i} F^{0i} + \sum_{i,j=1}^3 F_{ij} F^{ij} = -2\frac{E^2}{c^2} + 2 B^2 = 2\left(B^2 - \frac{E^2}{c^2}\right).$$
Because a full tensor contraction with no free indices is a Lorentz scalar, $B^2 - E^2/c^2$ is strictly frame-independent. Similarly, taking $\partial_\nu(\partial_\mu F^{\mu\nu}) = \mu_0 \partial_\nu J^\nu$: since $\partial_\nu \partial_\mu$ is symmetric while $F^{\mu\nu}$ is antisymmetric, the left-hand side vanishes identically, proving covariant charge conservation $\partial_\nu J^\nu = 0$ directly from Maxwell's equations!

## Worked example

In frame $S$, a uniform field has $\mathbf{E} = (6.0 \times 10^8\text{ V/m})\hat{\mathbf{y}}$ and $\mathbf{B} = (2.5\text{ T})\hat{\mathbf{z}}$ (take $c = 3.00 \times 10^8\text{ m/s}$). Compute both invariants $B^2 - E^2/c^2$ and $\mathbf{E}\cdot\mathbf{B}$, decide whether an inertial frame exists where $\mathbf{E}' = \mathbf{0}$ and find the magnetic field $B'$ in that frame.

1. Convert $E/c = (6.0 \times 10^8)/(3.00 \times 10^8) = 2.0\text{ T}$.
2. First invariant: $B^2 - E^2/c^2 = (2.5)^2 - (2.0)^2 = 6.25 - 4.00 = +2.25\text{ T}^2 > 0$.
3. Second invariant: $\mathbf{E}\cdot\mathbf{B} = 0$ (since $\hat{\mathbf{y}} \perp \hat{\mathbf{z}}$).
4. Because $\mathbf{E}\cdot\mathbf{B} = 0$ and $B^2 - E^2/c^2 > 0$, a boost at $v = E/B = (6.0 \times 10^8)/2.5 = 2.4 \times 10^8\text{ m/s} = 0.80 c$ along $+x$ sets $\mathbf{E}' = \mathbf{0}$! In that frame, invariance immediately fixes
$$(B')^2 - 0 = 2.25\text{ T}^2 \implies B' = \sqrt{2.25} = 1.50\text{ T}.$$
Unit check: $E/c$ has unit $(\text{V/m})/(\text{m/s}) = \text{T}$, so $B^2 - E^2/c^2$ has unit $\text{T}^2$ and $B'$ has unit $\text{T}$.

## Limiting cases and validity

- **Null electromagnetic wave ($B^2 - E^2/c^2 = 0$ and $\mathbf{E}\cdot\mathbf{B} = 0$):** Neither field can ever be boosted away; every observer sees a wave with $E' = c B'$ and $\mathbf{E}' \perp \mathbf{B}'$ traveling at speed $c$.
- **Non-orthogonal fields ($\mathbf{E}\cdot\mathbf{B} \neq 0$):** No frame can make either $\mathbf{E}' = \mathbf{0}$ or $\mathbf{B}' = \mathbf{0}$, because $\mathbf{E}'\cdot\mathbf{B}'$ must remain nonzero; the cleanest frame makes $\mathbf{E}'$ and $\mathbf{B}'$ parallel or antiparallel.

### Common mistake

Comparing $E$ and $B$ numerically without dividing $E$ by $c$ (writing $B^2 - E^2$ mixes incompatible SI units $\text{T}^2$ and $\text{V}^2/\text{m}^2$), or assuming that any field with $B > E/c$ can be boosted to $\mathbf{E}' = \mathbf{0}$ without first checking $\mathbf{E}\cdot\mathbf{B} = 0$.

## Related concepts

This lesson builds on Relativistic electromagnetic field tensor and Special relativity and Lorentz transformations. It provides the foundation for Yang-Mills curvature, action and field equations.
