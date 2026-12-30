# Magnetic vector potential and Coulomb gauge

Because magnetic monopoles have never been observed, magnetic field lines never begin or end—expressed mathematically by the universal Gauss law for magnetism, $\nabla \cdot \mathbf{B} = 0$. Vector calculus guarantees that any divergence-free vector field can be written as the curl of another vector field $\mathbf{A}$, called the magnetic vector potential. Unlike the scalar electric potential, $\mathbf{A}$ is not unique: adding the gradient of any smooth scalar function leaves $\mathbf{B} = \nabla \times \mathbf{A}$ untouched. Fixing this freedom with the Coulomb gauge condition $\nabla \cdot \mathbf{A} = 0$ turns Ampere's law into a clean vector Poisson equation directly analogous to electrostatics.

## Computing magnetic field from the curl of vector potential

Given a magnetic vector potential $\mathbf{A}(x, y, z) = (A_x, A_y, A_z)$ in Cartesian coordinates, the magnetic field is obtained by taking its curl:
$$\mathbf{B} = \nabla \times \mathbf{A} = \left(\frac{\partial A_z}{\partial y} - \frac{\partial A_y}{\partial z}\right)\hat{\mathbf{x}} + \left(\frac{\partial A_x}{\partial z} - \frac{\partial A_z}{\partial x}\right)\hat{\mathbf{y}} + \left(\frac{\partial A_y}{\partial x} - \frac{\partial A_x}{\partial y}\right)\hat{\mathbf{z}}.$$
For a planar potential $\mathbf{A} = (A_x(x,y), A_y(x,y), 0)$, the magnetic field points purely along $\hat{\mathbf{z}}$ with $B_z = \partial A_y/\partial x - \partial A_x/\partial y$.

## Magnetic flux via Stokes' theorem on the vector potential

Integrating $\mathbf{B} = \nabla \times \mathbf{A}$ over any open surface $S$ bounded by closed contour $C = \partial S$ and applying Stokes' theorem converts magnetic flux into a closed line integral of $\mathbf{A}$:
$$\Phi_B = \int_S \mathbf{B} \cdot d\mathbf{A} = \oint_C \mathbf{A} \cdot d\mathbf{l}.$$
This shows that even outside a long ideal solenoid where $\mathbf{B} = \mathbf{0}$, the vector potential $\mathbf{A}$ remains nonzero ($A_\phi = \Phi_B/(2\pi r)$), producing observable quantum phase shifts in the Aharonov-Bohm effect.

## Uniform-field vector potential and Coulomb gauge check

A uniform magnetic field $\mathbf{B} = B_0 \hat{\mathbf{z}}$ can be represented in the symmetric Coulomb gauge by
$$\mathbf{A} = \frac{1}{2}(\mathbf{B} \times \mathbf{r}) = -\frac{1}{2} B_0 y\,\hat{\mathbf{x}} + \frac{1}{2} B_0 x\,\hat{\mathbf{y}} = \frac{1}{2} B_0 r\,\hat{\boldsymbol{\phi}},$$
or in the Landau gauge by $\mathbf{A}' = B_0 x\,\hat{\mathbf{y}}$. Both satisfy $\nabla \times \mathbf{A} = B_0 \hat{\mathbf{z}}$ and the Coulomb gauge condition $\nabla \cdot \mathbf{A} = 0$, differing only by the gradient of $\Lambda = \frac{1}{2} B_0 x y$.

## Definition

The magnetic vector potential $\mathbf{A}(\mathbf{r})$ is any vector field satisfying $\mathbf{B} = \nabla \times \mathbf{A}$. Its SI unit is tesla-meter ($\text{T}\cdot\text{m} = \text{Wb/m} = \text{V}\cdot\text{s/m} = \text{kg}\cdot\text{m}/(\text{A}\cdot\text{s}^2)$, dimension $\text{M}\cdot\text{L}\cdot\text{T}^{-2}\cdot\text{I}^{-1}$). A **magnetostatic gauge transformation** $\mathbf{A}' = \mathbf{A} + \nabla\Lambda$ leaves $\mathbf{B}$ unchanged because $\nabla\times(\nabla\Lambda) \equiv \mathbf{0}$. The **Coulomb gauge** imposes $\nabla\cdot\mathbf{A} = 0$.

## Derivation

Substitute $\mathbf{B} = \nabla \times \mathbf{A}$ into the differential form of Ampere's law $\nabla \times \mathbf{B} = \mu_0 \mathbf{J}$ and use the vector identity $\nabla \times (\nabla \times \mathbf{A}) = \nabla(\nabla \cdot \mathbf{A}) - \nabla^2 \mathbf{A}$:
$$\nabla(\nabla \cdot \mathbf{A}) - \nabla^2 \mathbf{A} = \mu_0 \mathbf{J}.$$
Choosing a scalar gauge function $\Lambda$ solving $\nabla^2 \Lambda = -\nabla\cdot\mathbf{A}_{\text{old}}$ produces a new potential $\mathbf{A} = \mathbf{A}_{\text{old}} + \nabla\Lambda$ satisfying the Coulomb gauge $\nabla\cdot\mathbf{A} = 0$. The first term drops out completely, leaving three decoupled scalar Poisson equations:
$$\nabla^2 \mathbf{A} = -\mu_0 \mathbf{J}.$$
For localized currents vanishing at infinity, the unique decaying solution mirrors the electrostatic potential integral component by component:
$$\mathbf{A}(\mathbf{r}) = \frac{\mu_0}{4\pi} \int \frac{\mathbf{J}(\mathbf{r}')}{|\mathbf{r} - \mathbf{r}'|}\,d\tau'.$$

## Worked example

In a region of space, the vector potential is $\mathbf{A}(x, y, z) = (-3 y + 2 z)\hat{\mathbf{x}} + (5 x)\hat{\mathbf{y}}\text{ mT}\cdot\text{m}$ (with coordinates in meters). Check whether $\mathbf{A}$ satisfies the Coulomb gauge and compute $\mathbf{B} = \nabla \times \mathbf{A}$, plus the magnetic flux through a $2.0\text{ m} \times 3.0\text{ m}$ rectangle in the $xy$-plane.

1. Divergence check: $\nabla\cdot\mathbf{A} = \partial(-3y + 2z)/\partial x + \partial(5x)/\partial y + 0 = 0$, so $\mathbf{A}$ satisfies the Coulomb gauge.
2. Curl components:
$$B_x = 0 - 0 = 0, \qquad B_y = \frac{\partial(-3y + 2z)}{\partial z} - 0 = 2\text{ mT}, \qquad B_z = \frac{\partial(5x)}{\partial x} - \frac{\partial(-3y + 2z)}{\partial y} = 5 - (-3) = 8\text{ mT}.$$
3. Flux through the $xy$-plane rectangle ($d\mathbf{A} = dA\,\hat{\mathbf{z}}$, area $A = 6.0\text{ m}^2$):
$$\Phi_B = B_z A = (8\text{ mT})(6.0\text{ m}^2) = 48\text{ mWb} = 0.048\text{ Wb}.$$
Unit check: $(\text{mT}\cdot\text{m})/\text{m} = \text{mT}$, and $\text{mT}\cdot\text{m}^2 = \text{mWb}$.

## Limiting cases and validity

- **Zero-flux exterior check:** Outside an infinite solenoid of radius $R$ carrying interior flux $\Phi_B$, $A_\phi = \Phi_B/(2\pi r)$ satisfies $\nabla\times\mathbf{A} = \frac{1}{r}\frac{\partial(r A_\phi)}{\partial r}\hat{\mathbf{z}} = \mathbf{0}$ for $r > R$ even though $A_\phi \neq 0$.
- **Time-varying electrodynamic regime:** When fields vary rapidly in time, $\mathbf{E} = -\nabla V - \partial\mathbf{A}/\partial t$ couples the potentials; the relativistic Lorenz gauge $\nabla\cdot\mathbf{A} + \frac{1}{c^2}\frac{\partial V}{\partial t} = 0$ is typically preferred over the Coulomb gauge.

### Common mistake

Assuming $\mathbf{A} = \mathbf{0}$ wherever $\mathbf{B} = \mathbf{0}$, or reversing the subtraction order in $B_z = \partial A_y/\partial x - \partial A_x/\partial y$ and thereby flipping the sign of the magnetic field.

## Related concepts

This lesson builds on Ampere's circuital law and magnetostatic curl and Divergence. It provides the foundation for Magnetic dipole moments and far fields and Electrodynamic potentials and Lorenz gauge.
