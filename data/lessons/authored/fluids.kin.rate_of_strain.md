# Velocity gradient, rate of strain and spin tensor

Fluid deformation happens continuously in time. The velocity gradient $\mathbf{L} = \nabla\mathbf{u}$ with components $L_{ij} = \partial u_i/\partial x_j$ splits into a symmetric rate-of-strain tensor $\mathbf{D} = (\mathbf{L} + \mathbf{L}^T)/2$ that changes lengths and angles and an antisymmetric spin tensor $\mathbf{\Omega} = (\mathbf{L} - \mathbf{L}^T)/2$ that rigidly rotates fluid elements. The trace of D is the volumetric dilation rate, and D drives Newtonian viscous stress.

## Rate-of-strain tensor from the velocity gradient

The rate-of-strain tensor has components $D_{ij} = \frac{1}{2}(\partial u_i/\partial x_j + \partial u_j/\partial x_i)$ with units of reciprocal seconds. The shear component measures the rate of change of angle between material line elements. For the velocity gradient
$$\mathbf{L} = [[0, 2], [-0.5, 0]]\text{ s}^{-1},$$
$D_{xy} = (L_{xy} + L_{yx})/2 = (2 - 0.5)/2 = 0.75\text{ s}^{-1}$. The diagonal entries measure extension rates along coordinate axes; their sum $D_{xx} + D_{yy} = 0$ here confirms local area preservation in plane incompressible flow.

## Spin tensor and local rotation rate

The spin tensor is the skew part $\Omega_{ij} = \frac{1}{2}(\partial u_i/\partial x_j - \partial u_j/\partial x_i)$. For the same velocity gradient $\mathbf{L} = [[0, 2], [-0.5, 0]]\text{ s}^{-1}$, $\Omega_{xy} = (2 - (-0.5))/2 = 1.25\text{ s}^{-1}$. A fluid element rotates without strain at this rate while its shape changes according to D. In three dimensions the axial vector of $\mathbf{\Omega}$ is one half of the vorticity, $\boldsymbol\omega/2$, so irrotational flow means zero spin everywhere.

## Rate-of-strain magnitude and principal rates

The Frobenius norm $\sqrt{\mathbf{D}:\mathbf{D}} = \sqrt{D_{ij}D_{ij}}$ is a rotationally invariant measure of straining. For a diagonal 3D rate-of-strain tensor $\mathbf{D} = \operatorname{diag}(0.3, -0.2, 0.1)\text{ s}^{-1}$, the sum of squares is $0.09 + 0.04 + 0.01 = 0.14$, so $\sqrt{\mathbf{D}:\mathbf{D}} = 0.374\text{ s}^{-1}$. For incompressible flow $\operatorname{tr}\mathbf{D} = 0$, so principal rates sum to zero and at least one is positive and one is negative unless the flow is unstrained.

## Definitions and governing equations

Let $\mathbf{u}(\mathbf{x},t)$ be a smooth velocity field. The velocity gradient has components $L_{ij} = \partial u_i/\partial x_j$. Its symmetric part $D_{ij} = (L_{ij} + L_{ji})/2$ is the rate-of-strain tensor and its skew part $\Omega_{ij} = (L_{ij} - L_{ji})/2$ is the spin tensor. The trace $\operatorname{tr}\mathbf{D} = \partial u_i/\partial x_i = \nabla\cdot\mathbf{u}$ is the volumetric expansion rate; incompressibility imposes $\nabla\cdot\mathbf{u} = 0$. For incompressible Newtonian fluids, the viscous stress is $\tau_{ij} = 2\mu D_{ij}$, so D is the constitutive workhorse. The spin tensor is antisymmetric with only three independent components, collected in the axial vector $\boldsymbol{\omega} = \nabla\times\mathbf{u}$ through $\Omega_{ij} = -\frac{1}{2}\epsilon_{ijk}\omega_k$, where $\epsilon_{ijk}$ is the alternating tensor.

## Derivation

Take two neighbouring material points separated by $d\mathbf{x}$. Their relative velocity is $d\mathbf{u} = \mathbf{L}\,d\mathbf{x}$. The rate of change of squared separation is $d/dt|d\mathbf{x}|^2 = 2\,d\mathbf{x}^T\mathbf{L}\,d\mathbf{x} = d\mathbf{x}^T(\mathbf{L}+\mathbf{L}^T)d\mathbf{x} = 2\,d\mathbf{x}^T\mathbf{D}\,d\mathbf{x}$ because the skew part contributes zero to the quadratic form. Hence the symmetric part alone stretches material lines. A volume element changes at rate $\nabla\cdot\mathbf{u} = \operatorname{tr}\mathbf{D}$. The skew part satisfies $\Omega_{ij} + \Omega_{ji} = 0$ and represents an infinitesimal rigid rotation; in two dimensions its single independent component is $\Omega_{xy} = (\partial u_x/\partial y - \partial u_y/\partial x)/2 = -\omega_z/2$.

## Worked example

A planar velocity gradient is $\mathbf{L} = [[0, 2], [-0.5, 0]]\text{ s}^{-1}$. Find $\mathbf{D}$, $\mathbf{\Omega}$, the shear rate and the spin rate.
1. Symmetric part: $D_{xy} = (2 + (-0.5))/2 = 0.75\text{ s}^{-1}$, with $D_{xx} = D_{yy} = 0$.
2. Antisymmetric part: $\Omega_{xy} = (2 - (-0.5))/2 = 1.25\text{ s}^{-1}$.
3. Vorticity: $\omega_z = -2\Omega_{xy} = -2.50\text{ s}^{-1}$.
4. Norm for $\mathbf{D} = \operatorname{diag}(0.3, -0.2, 0.1)\text{ s}^{-1}$: $\sqrt{0.3^2 + (-0.2)^2 + 0.1^2} = 0.374\text{ s}^{-1}$.
The element rotates clockwise at the spin rate while shearing at 0.75 reciprocal seconds.

## Counterexample

A velocity field $u = -\Omega y$, $v = \Omega x$ has $L_{xy} = -\Omega$ and $L_{yx} = \Omega$. Then $D_{xy} = 0$ and $\Omega_{xy} = -\Omega$, so the element rotates as a rigid body with zero rate of strain. Applying the shear formula $\partial u/\partial y$ alone would wrongly assign nonzero shear strain rate. This counterexample shows why only the symmetric combination enters D.

## Common mistake

A very common error is to call the full velocity gradient the rate-of-strain tensor. The antisymmetric part does not strain material elements; it only rotates them. Another error is to omit the factor of one half when relating spin to vorticity, or to treat engineering shear rate $\partial u/\partial y + \partial v/\partial x$ as a tensor component without its factor of one half.

## Related concepts

This lesson builds on Finite and infinitesimal strain tensors and Material derivative and convective acceleration. It provides the foundation for vorticity and irrotational flow and for Newtonian constitutive modeling.
