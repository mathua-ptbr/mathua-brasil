# Finite and infinitesimal strain tensors

Strain measures how much a deformation changes distances and angles relative to a reference configuration, independent of rigid rotation. The infinitesimal strain tensor linearises the symmetric displacement gradient for small deformations, while the finite Green-Lagrange strain tensor stays exact for arbitrary stretch. Principal strains diagonalise the strain tensor and give the extreme extensions along material directions.

## Infinitesimal strain and engineering shear

For a small displacement field $\mathbf{u}(\mathbf{x})$, the infinitesimal strain tensor is $\varepsilon_{ij} = \frac{1}{2}(\partial u_i/\partial x_j + \partial u_j/\partial x_i)$. For a linear planar displacement $u_x = ax + by$ and $u_y = cx + dy$ with $a = 0.05$, $b = 0.02$, $c = -0.01$ and $d = 0.03$, the off-diagonal strain is $\varepsilon_{xy} = (b+c)/2 = 0.005$. Engineering shear strain is twice the tensor component, $\gamma_{xy} = 0.01$. Antisymmetric parts of the displacement gradient are rigid rotations, not strain.

## Finite Green-Lagrange strain

When gradients are not small, squared length change uses the Green-Lagrange tensor $\mathbf{E} = \frac{1}{2}(\mathbf{F}^T\mathbf{F} - \mathbf{I})$. In one dimension with $x(X) = (1+s)X + aX^2$, the deformation gradient is $F = dx/dX = 1 + s + 2aX$ and $E = (F^2 - 1)/2$. For $s = 0.10$, $a = 0.05\text{ m}^{-1}$ and $X = 2\text{ m}$, $F = 1.1 + 0.2 = 1.3$ and $E = (1.3^2 - 1)/2 = 0.345$. The linear strain $s + 2aX$ would give 0.30 and miss the quadratic correction for this large extension.

## Principal strains and invariants

The principal strains are eigenvalues of the symmetric strain tensor; along those directions the shear component vanishes. For $\varepsilon = [[0.02, 0.01], [0.01, -0.01]]$, the eigenvalues are
$$\varepsilon_{1,2} = \frac{a+b}{2} \pm \sqrt{\left(\frac{a-b}{2}\right)^2 + c^2} = 0.005 \pm \sqrt{0.015^2 + 0.01^2} = 0.0230,\; -0.0130.$$
The maximum principal strain is 0.0230. Its trace $a+b = 0.01$ equals the sum of principal strains and measures volumetric strain in small deformation.

## Definitions and governing equations

Let $\mathbf{u} = \mathbf{x} - \mathbf{X}$ be the displacement. The infinitesimal strain tensor is $\boldsymbol{\varepsilon} = \frac{1}{2}(\nabla\mathbf{u} + \nabla\mathbf{u}^T)$ with components $\varepsilon_{ij} = \frac{1}{2}(\partial_j u_i + \partial_i u_j)$. It assumes $|\nabla\mathbf{u}| \ll 1$. The finite Green-Lagrange tensor is $\mathbf{E} = \frac{1}{2}(\mathbf{F}^T\mathbf{F} - \mathbf{I})$ with $\mathbf{F} = \mathbf{I} + \nabla\mathbf{u}$, which for small gradients expands to $\boldsymbol{\varepsilon}$ plus quadratic terms. In three dimensions volumetric strain is $\varepsilon_{kk} = \operatorname{tr}\boldsymbol{\varepsilon} = \Delta V/V_0$ to first order. For a symmetric two-dimensional tensor $[[a,c],[c,b]]$ eigenvalues solve $\lambda^2 - (a+b)\lambda + (ab - c^2) = 0$, giving the principal-strain formula used above.

## Derivation

Expand the current squared length of a material line: $|d\mathbf{x}|^2 - |d\mathbf{X}|^2 = d\mathbf{X}^T(\mathbf{F}^T\mathbf{F} - \mathbf{I})d\mathbf{X} = 2\,d\mathbf{X}^T\mathbf{E}\,d\mathbf{X}$. Defining $\mathbf{F} = \mathbf{I} + \nabla\mathbf{u}$ and dropping terms quadratic in the displacement gradient leaves $d\mathbf{X}^T(\nabla\mathbf{u} + \nabla\mathbf{u}^T)d\mathbf{X} = 2\,d\mathbf{X}^T\boldsymbol{\varepsilon}\,d\mathbf{X}$. The antisymmetric rotation tensor drops out because it contributes a purely skew quadratic form. Diagonalising the symmetric matrix $\boldsymbol{\varepsilon}$ by an orthogonal rotation eliminates the off-diagonal shear and yields the principal values; invariance of trace and determinant follows from similarity of the matrix.

## Worked example

A one-dimensional bar deforms as $x(X) = 1.10X + 0.05X^2$ with $x$ and $X$ in m. At $X = 2\text{ m}$, compute $F$, $E$ and the maximum principal strain of the plane state $\varepsilon = [[0.02, 0.01], [0.01, -0.01]]$.
1. Deformation gradient: $F = 1.10 + 2(0.05)(2) = 1.30$.
2. Green-Lagrange strain: $E = (1.30^2 - 1)/2 = 0.69/2 = 0.345$, dimensionless.
3. Principal strain: mean $= 0.005$, radius $= \sqrt{0.015^2 + 0.01^2} = 0.0180$, so $\varepsilon_{max} = 0.0230$.
The linear approximation to Step 2 would be $1.30 - 1 = 0.30$, an underestimate of 13 percent because the strain is finite.

## Counterexample

The displacement field $u_x = -\omega y$, $u_y = \omega x$ has $b = -\omega$ and $c = \omega$, hence $\varepsilon_{xy} = (b+c)/2 = 0$. Though every point moves, the material undergoes only rigid rotation with zero strain. Applying the linear strain formula blindly to a small deformation still recovers this cancellation; a finite rotation, however, produces nonzero displacement gradients but must not be assigned nonzero Green-Lagrange strain because $\mathbf{F}^T\mathbf{F} = \mathbf{I}$.

## Common mistake

Confusing tensor shear strain $\varepsilon_{xy}$ with engineering shear strain $\gamma_{xy} = 2\varepsilon_{xy}$ causes factor-of-two errors in stress-strain relations. Another common mistake is using the small-strain approximation when deformations are large; the cable stretch or polymer extension may be tens of percent and the quadratic term in $E$ then matters.

## Related concepts

This lesson builds on Deformation gradient and Jacobian volume change and Matrix multiplication. It provides the foundation for the rate-of-strain tensor and for Saint-Venant strain compatibility conditions.
