# Navier-Cauchy equations of elastodynamics

Combining Cauchy momentum with the isotropic linear elastic constitutive law yields the Navier-Cauchy equations of elastodynamics: a vector wave equation for displacement with two elastic constants and density. In static equilibrium it relates displacement gradients to body forces, and for pure displacement fields it determines the required body force or stress state. The equations reduce to scalar wave equations for longitudinal and transverse elastic waves in unbounded media.

## Navier-Cauchy body force for a quadratic displacement field

The elastodynamic Navier-Cauchy equation is
$$\rho\frac{\partial^2\mathbf{u}}{\partial t^2} = (\lambda+\mu)\nabla(\nabla\cdot\mathbf{u}) + \mu\nabla^2\mathbf{u} + \mathbf{f}.$$
In static equilibrium with displacement $u_x = ax^2$ and $u_y = by^2$, $\nabla\cdot\mathbf{u} = 2ax + 2by$, $\nabla(\nabla\cdot\mathbf{u}) = (2a,2b)$ and $\nabla^2\mathbf{u} = (2a,2b)$. The required body force per volume is $\mathbf{f} = -2(\lambda+\mu)(a,b) - 2\mu(a,b) = -2(\lambda+2\mu)(a,b)$. With $\lambda = 100\text{ GPa}$, $\mu = 80\text{ GPa}$, $a = 0.1\text{ m}^{-1}$ and $b = 0.2\text{ m}^{-1}$, its magnitude is $116.28\text{ GN/m}^3$.

## Static equilibrium for a mixed polynomial displacement

Applying the same operator to $u_x = axy$ and $u_y = bx^2$ gives $\nabla\cdot\mathbf{u} = ay$, $\nabla(\nabla\cdot\mathbf{u}) = (0,a)$ and $\nabla^2\mathbf{u} = (0,2b)$. The x component of the elastostatic resultant is zero and the y component of the required body force is
$$f_y = -[(\lambda+\mu)a + 2\mu b].$$
With $\lambda = 100\text{ GPa}$, $\mu = 80\text{ GPa}$, $a = 0.1\text{ m}^{-1}$ and $b = 0.2\text{ m}^{-1}$, $f_y = -(180\times0.1 + 160\times0.2) = -50.00\text{ GN/m}^3$. A negative value means the body force points opposite to the positive y direction for the prescribed displacement shape.

## Uniaxial constrained stress from Navier-Cauchy

When lateral strain is suppressed, the axial stress is $\sigma = (\lambda+2\mu)\varepsilon$. For $\lambda = 100\text{ GPa}$, $\mu = 80\text{ GPa}$ and axial strain $\varepsilon = 0.001$, the Lame combination is $\lambda+2\mu = 260\text{ GPa}$ and
$$\sigma = (260\times10^9)(0.001) = 260\text{ MPa}.$$
This is larger than the unconstrained uniaxial stress $E\varepsilon$ because lateral expansion is prevented and the material is effectively stiffer in one-dimensional strain. The same modulus $\lambda+2\mu$ governs longitudinal P-wave speed and is called the P-wave modulus or longitudinal modulus.

## Definitions and governing equations

Let $\mathbf{u}(\mathbf{x},t)$ be the displacement field of a homogeneous isotropic linear elastic solid with density $\rho$, Lame parameters $\lambda$ and $\mu$, and body force per volume $\mathbf{f}$. Cauchy momentum gives $\rho\partial^2\mathbf{u}/\partial t^2 = \nabla\cdot\boldsymbol{\sigma} + \mathbf{f}$. Substituting the isotropic law $\sigma_{ij} = \lambda\varepsilon_{kk}\delta_{ij} + 2\mu\varepsilon_{ij}$ with $\varepsilon_{ij} = \frac{1}{2}(\partial_i u_j + \partial_j u_i)$ yields the Navier-Cauchy equation $\rho\mathbf{u}_{tt} = (\lambda+\mu)\nabla(\nabla\cdot\mathbf{u}) + \mu\nabla^2\mathbf{u} + \mathbf{f}$. In static equilibrium the left side is zero and $\mathbf{f}$ must balance the elastic operator. In components $f_i = -(\lambda+\mu)\partial_i\partial_k u_k - \mu\partial_k\partial_k u_i$. A displacement field is admissible if $\mathbf{f}$ is interpreted as the distributed body force required to maintain it. For zero body force, the equilibrium equation $(\lambda+\mu)\nabla(\nabla\cdot\mathbf{u}) + \mu\nabla^2\mathbf{u} = 0$ is the static Navier equation used for boundary-value problems in elasticity.

## Derivation

Compute the divergence $\nabla\cdot\mathbf{u} = \partial_x u_x + \partial_y u_y + \partial_z u_z$ and then its gradient. The vector Laplacian is the componentwise sum of second partial derivatives, so for polynomial components each term is differentiated twice. For $u_x = ax^2$ and $u_y = by^2$, $\partial_x^2 u_x = 2a$, $\partial_y^2 u_x = 0$ and the y component similarly gives $2b$; the divergence gradient is $(2a,2b)$ and the Laplacian is $(2a,2b)$. Combining gives $\mathbf{f} = -[(\lambda+\mu) + \mu](2a,2b) = -2(\lambda+2\mu)(a,b)$. For $u_x = axy$, $u_y = bx^2$, the divergence is $ay$, its gradient is $(0,a)$, and the vector Laplacian is $(0,2b)$ because $u_x$ is linear in y and u_y has only an $x^2$ second derivative. The x elastic resultant is zero and the y component gives the stated $f_y$. In uniaxial strain only $\varepsilon_{11} \ne 0$, so $\sigma_{11} = \lambda\varepsilon_{11} + 2\mu\varepsilon_{11} = (\lambda+2\mu)\varepsilon_{11}$.

## Worked example

A solid has $\lambda = 100\text{ GPa}$ and $\mu = 80\text{ GPa}$. Find the body force magnitude for $u_x = 0.1x^2$ and $u_y = 0.2y^2$, the y body force for $u_x = 0.1xy$ and $u_y = 0.2x^2$, and the axial stress at uniaxial strain 0.001.
1. Quadratic field: $f = 2(100+160)\sqrt{0.1^2+0.2^2} = 520(0.2236) = 116.27\text{ GN/m}^3$.
2. Mixed field: $f_y = -[(100+80)(0.1) + 2(80)(0.2)] = -(18 + 32) = -50.00\text{ GN/m}^3$.
3. Uniaxial strain stress: $\sigma = (100+160)\times10^9 \times 0.001 = 260\text{ MPa}$.
All moduli were converted from GPa to Pa before combining with strains or gradients in inverse metres.

## Counterexample

A student assumes a displacement field with zero body force must satisfy $\nabla^2\mathbf{u} = 0$ in each component. For the field $u_x = ax^2$, $u_y = 0$, the vector Laplacian is $(2a,0)$ and the divergence gradient is also $(2a,0)$, so the Navier-Cauchy elastic term is $2a(\lambda+2\mu)$ rather than zero. The field is not an equilibrium state without a distributed body force. A harmonic displacement component is not sufficient because the divergence term couples components unless the material is incompressible or the displacement is divergence-free.

## Common mistake

Using $\rho$ in g/cm³ or moduli in GPa without consistent units produces body forces wrong by many orders of magnitude. Another common error is to drop the $(\lambda+\mu)\nabla(\nabla\cdot\mathbf{u})$ term and treat each displacement component as an independent scalar wave equation; that misses longitudinal coupling and gives incorrect wave speeds. Finally, writing the elastic operator with $\mu$ where $\lambda$ belongs swaps shear and compressional stiffness.

## Related concepts

This lesson builds on Lame parameters, Young's modulus and Poisson's ratio and Cauchy momentum equation. It provides the foundation for elastic wave propagation, Saint-Venant compatibility and numerical elastodynamics.
