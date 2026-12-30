# Deformation gradient and Jacobian volume change

A material body deforms so that nearby points move relative to one another. The deformation gradient $\mathbf{F} = \partial\mathbf{x}/\partial\mathbf{X}$ records the local linear map from reference vectors to current vectors. Its determinant is the Jacobian $J$, which gives the local volume ratio and must stay positive for an admissible deformation. Stretch and the Cauchy-Green tensor follow directly from $\mathbf{F}$.

## Material line stretch under a deformation gradient

An infinitesimal material line $d\mathbf{X}$ becomes $d\mathbf{x} = \mathbf{F}\,d\mathbf{X}$. For a unit initial direction $\mathbf{n}$, the stretch is $\lambda = |\mathbf{F}\mathbf{n}|$. With $\mathbf{F} = [[2, 0.5], [0, 1.5]]$ and a direction at $30^\circ$ to the x axis, $\mathbf{F}\mathbf{n}$ has components $2\cos 30^\circ + 0.5\sin 30^\circ$ and $1.5\sin 30^\circ$, giving a stretch of 2.119. Stretch is a ratio of lengths and is dimensionless and positive.

## Jacobian determinant and volume ratio

In two dimensions the Jacobian determinant of $\mathbf{F} = [[a, b], [c, d]]$ is $J = ad - bc$; in three dimensions it is the triple product determinant. A reference area $dA_0$ maps to $dA = J\,dA_0$, and in three dimensions $dV = J\,dV_0$. For $\mathbf{F} = [[2, 0.3], [0.4, 1.5]]$, $J = 2(1.5) - 0.3(0.4) = 2.88$, so local area or volume expands by 2.88. Material admissibility requires $J > 0$; an isochoric (volume-preserving) motion has $J = 1$ everywhere.

## Cauchy-Green tensor and finite strain

The right Cauchy-Green tensor $\mathbf{C} = \mathbf{F}^T\mathbf{F}$ removes rigid rotations from the deformation and encodes squared stretches. For $\mathbf{F} = [[2, 0.5], [0.25, 1.5]]$, the off-diagonal entry is $C_{12} = ab + cd = 2(0.5) + 0.25(1.5) = 1.375$. Principal stretches are square roots of eigenvalues of $\mathbf{C}$, and $J = \sqrt{\det\mathbf{C}}$. Rigid rotation $\mathbf{F} = \mathbf{R}$ gives $\mathbf{C} = \mathbf{I}$, confirming that C measures deformation rather than orientation.

## Definitions and governing equations

Let $\mathbf{x}(\mathbf{X},t)$ be a smooth motion from reference position $\mathbf{X}$ to current position $\mathbf{x}$. The deformation gradient is $F_{iJ} = \partial x_i/\partial X_J$ with $J = \det\mathbf{F} > 0$ required for orientation preservation. A material line $d\mathbf{X}$ maps to $d\mathbf{x} = \mathbf{F}d\mathbf{X}$. Material area vectors transform by Nanson's formula $d\mathbf{a} = J\mathbf{F}^{-T}d\mathbf{A}$ and volume elements by $dV = J\,dV_0$. Polar decomposition $\mathbf{F} = \mathbf{R}\mathbf{U}$ splits a deformation into a rotation $\mathbf{R}$ and a symmetric stretch tensor $\mathbf{U}$; the right Cauchy-Green tensor $\mathbf{C} = \mathbf{F}^T\mathbf{F} = \mathbf{U}^2$ is invariant under left multiplication by a rotation.

## Derivation

Expand $\mathbf{x}(\mathbf{X}+d\mathbf{X}) - \mathbf{x}(\mathbf{X})$ to first order in $d\mathbf{X}$. The linear term is $\mathbf{F}d\mathbf{X}$ and higher order terms vanish in the local limit. The area of a deformed parallelogram spanned by $\mathbf{F}e_1$ and $\mathbf{F}e_2$ is $|\det\mathbf{F}|$ times the reference area, which proves the Jacobian volume relation in two dimensions and generalises to the Euler-Jacobi formula in three dimensions. Computing $\mathbf{F}^T\mathbf{F}$ componentwise gives $C_{ij} = \sum_k F_{ki}F_{kj}$, so the off-diagonal $C_{12}$ sums the products of column one and column two of $\mathbf{F}$. For a rotation $\mathbf{R}^T\mathbf{R} = \mathbf{I}$ and $\det\mathbf{R} = 1$, so both stretch and volume change disappear.

## Worked example

A planar deformation has $\mathbf{F} = [[2, 0.3], [0.4, 1.5]]$. Find the image of the material line $d\mathbf{X} = (1, 0)^T$, the volume ratio $J$ and $C_{12}$ for the companion matrix $\mathbf{F}' = [[2, 0.5], [0.25, 1.5]]$.
1. Line image: $\mathbf{F}(1,0)^T = (2, 0.4)^T$, so the stretch is $\sqrt{4 + 0.16} = 2.04$.
2. Jacobian: $J = (2)(1.5) - (0.3)(0.4) = 3 - 0.12 = 2.88$, so local volume grows by a factor 2.88.
3. For $\mathbf{F}'$, $C_{12} = (2)(0.5) + (0.25)(1.5) = 1.375$.
All results are dimensionless; $J > 0$ confirms that the deformation does not fold material over itself.

## Counterexample

A pure shear map $x = X + \gamma Y$, $y = Y$ has $\mathbf{F} = [[1, \gamma], [0, 1]]$ and $J = 1$ for every $\gamma$. Someone who argues that any shear must change area is refuted by this deformation: the area is preserved while line stretches and angles change. Conversely, $\mathbf{F} = [[1, 0], [0, -1]]$ has $J = -1$ and is not a physically admissible orientation-preserving motion because it reflects the material.

## Common mistake

A frequent mistake is to identify the deformation gradient with the strain tensor. $\mathbf{F}$ includes rigid rotation, while strain measures such as the Green-Lagrange tensor $\mathbf{E} = (\mathbf{F}^T\mathbf{F} - \mathbf{I})/2$ vanish for a pure rotation. Another error is computing stretch as the diagonal entries of $\mathbf{F}$ without projecting the full matrix onto the material direction.

## Related concepts

This lesson builds on Lagrangian and Eulerian flow descriptions and The Jacobian matrix and change of variables. It provides the foundation for finite and infinitesimal strain tensors and for the rate-of-strain tensor.
