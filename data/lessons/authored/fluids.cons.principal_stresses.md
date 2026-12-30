# Principal stresses and stress invariants

A stress tensor depends on the orientation of the coordinate axes used to describe it, but the physical state at a point does not. Rotating the axes can eliminate all shear components on three mutually perpendicular planes. The normal stresses on those planes are the principal stresses, the eigenvalues of the symmetric Cauchy stress tensor. Trace, determinant and a second invariant are unchanged by rotation and characterise the state independently of coordinates.

## Principal stresses in two dimensions

For a symmetric plane stress tensor $\boldsymbol{\sigma} = [[\sigma_{xx},\sigma_{xy}],[\sigma_{xy},\sigma_{yy}]]$, the eigenvalues solve $\det(\boldsymbol{\sigma}-\lambda\mathbf{I}) = 0$. In closed form,
$$\lambda_{1,2} = \frac{\sigma_{xx}+\sigma_{yy}}{2} \pm \sqrt{\left(\frac{\sigma_{xx}-\sigma_{yy}}{2}\right)^2 + \sigma_{xy}^2}.$$
For $\sigma_{xx} = 80\text{ MPa}$, $\sigma_{yy} = 20\text{ MPa}$ and $\sigma_{xy} = 30\text{ MPa}$, the mean is $50\text{ MPa}$ and the radius is $\sqrt{30^2+30^2} = 42.43\text{ MPa}$. The largest principal stress is $\lambda_1 = 50 + 42.43 = 92.43\text{ MPa}$ and the smallest is $7.57\text{ MPa}$.

## Stress invariants and the determinant

The trace $I_1 = \sigma_{xx} + \sigma_{yy} + \sigma_{zz}$ and determinant $I_3 = \det\boldsymbol{\sigma}$ are invariant under orthogonal rotations of the coordinate axes. In two dimensions the second invariant is $I_2 = \det\boldsymbol{\sigma} = \sigma_{xx}\sigma_{yy} - \sigma_{xy}^2$. For $\sigma_{xx} = 80\text{ MPa}$, $\sigma_{yy} = 20\text{ MPa}$ and $\sigma_{xy} = 30\text{ MPa}$, $I_2 = (80)(20) - 30^2 = 1600 - 900 = 700\text{ MPa}^2$. A positive determinant for a symmetric $2\times2$ tensor means both principal stresses have the same sign; if the determinant is negative the principal stresses have opposite signs.

## Maximum shear stress and Mohr circle

The maximum in-plane shear stress is half the difference of the two in-plane principal stresses, which equals the radius of Mohr's circle:
$$\tau_{\max} = \sqrt{\left(\frac{\sigma_{xx}-\sigma_{yy}}{2}\right)^2 + \sigma_{xy}^2}.$$
For the same state with $80\text{ MPa}$, $20\text{ MPa}$ and $30\text{ MPa}$, $\tau_{\max} = \sqrt{30^2 + 30^2} = 42.43\text{ MPa}$. It acts on planes rotated $45^\circ$ from the principal axes. In three dimensions the absolute maximum shear stress is half the largest difference among all three principal stresses, so plane-stress studies must check the out-of-plane zero principal stress as well.

## Definitions and governing equations

Let $\boldsymbol{\sigma}$ be a real symmetric $3\times3$ Cauchy stress tensor. By the spectral theorem it has real eigenvalues $\sigma_1,\sigma_2,\sigma_3$ and an orthonormal basis of eigenvectors. Principal directions $\mathbf{n}_k$ satisfy $\boldsymbol{\sigma}\mathbf{n}_k = \sigma_k\mathbf{n}_k$, so traction on a principal plane is purely normal with no shear. The characteristic equation is $\lambda^3 - I_1\lambda^2 + I_2\lambda - I_3 = 0$, where $I_1 = \operatorname{tr}\boldsymbol{\sigma}$, $I_2 = \frac{1}{2}[(\operatorname{tr}\boldsymbol{\sigma})^2 - \operatorname{tr}\boldsymbol{\sigma}^2]$ and $I_3 = \det\boldsymbol{\sigma}$. In two dimensions $I_2 = \det\boldsymbol{\sigma} = \sigma_{xx}\sigma_{yy} - \sigma_{xy}^2$. The maximum shear magnitude on any plane is $\tau_{\max} = (\sigma_{\max} - \sigma_{\min})/2$, attained on planes bisecting the directions of maximum and minimum principal stresses. In plane stress one principal stress is zero, so the in-plane radius may not be the absolute maximum if $\sigma_1$ and $\sigma_2$ have the same sign.

## Derivation

For a symmetric $2\times2$ matrix $[[a,b],[b,c]]$, the characteristic equation is $\lambda^2 - (a+c)\lambda + (ac-b^2) = 0$. Its discriminant is $(a+c)^2 - 4(ac-b^2) = (a-c)^2 + 4b^2 \ge 0$, so real eigenvalues always exist. Completing the square gives $\lambda = (a+c)/2 \pm \sqrt{((a-c)/2)^2 + b^2}$, which is the Mohr-circle formula. The eigenvector for $\lambda_1$ satisfies $(a-\lambda_1)v_x + b v_y = 0$, giving the principal direction angle $\tan 2\theta_p = 2b/(a-c)$. Shear stress as a function of plane angle $\theta$ is $\tau(\theta) = -(a-c)\sin(2\theta)/2 + b\cos(2\theta)$; its extreme magnitude is the radius, at $\tan 2\theta_s = -(a-c)/(2b)$, which differs by $45^\circ$ from the principal angle $\theta_p$. Trace and determinant are invariant because they equal sums and products of eigenvalues, which do not depend on the basis used to write the matrix.

## Worked example

A plane stress state has $\sigma_{xx} = 80\text{ MPa}$, $\sigma_{yy} = 20\text{ MPa}$ and $\sigma_{xy} = 30\text{ MPa}$. Find the principal stresses, the determinant invariant and the maximum in-plane shear stress.
1. Mean stress: $(80 + 20)/2 = 50\text{ MPa}$.
2. Mohr radius: $\sqrt{((80-20)/2)^2 + 30^2} = \sqrt{30^2 + 30^2} = 42.43\text{ MPa}$.
3. Principal stresses: $\lambda_1 = 50 + 42.43 = 92.43\text{ MPa}$ and $\lambda_2 = 50 - 42.43 = 7.57\text{ MPa}$.
4. Determinant: $I_2 = (80)(20) - 30^2 = 700\text{ MPa}^2$.
5. Maximum in-plane shear: $\tau_{\max} = 42.43\text{ MPa}$, on planes at $45^\circ$ to the principal axes.

## Counterexample

A hydrostatic stress state $\boldsymbol{\sigma} = -50\text{ MPa}\,\mathbf{I}$ has equal normal components and zero shear. Its Mohr circle collapses to a point at $-50\text{ MPa}$ with radius zero, so no plane carries shear stress even though the stress tensor is nonzero. Conversely, a uniaxial tension $\sigma_{xx} = 100\text{ MPa}$ with all other components zero has principal stresses $100, 0, 0\text{ MPa}$ and a nonzero maximum shear stress $50\text{ MPa}$ in three dimensions even though the in-plane $2\times2$ block has zero radius. Ignoring the out-of-plane zero principal stress would miss the three-dimensional maximum shear.

## Common mistake

A common error is to call $\sigma_{xy}$ the maximum shear stress; the actual maximum in-plane shear is the radius of Mohr's circle, which is always at least $|\sigma_{xy}|$ and equals it only when $\sigma_{xx} = \sigma_{yy}$. Another mistake is to subtract principal stresses without dividing by two, reporting the principal stress difference as maximum shear. Finally, treating characteristic roots as complex for a symmetric real stress tensor is impossible; nonsymmetric tensors can have complex eigenvalues but Cauchy stress is symmetric.

## Related concepts

This lesson builds on Angular momentum balance and stress symmetry and Eigenvalues and diagonalization of symmetric matrices. It provides the foundation for yield criteria, plane stress and plane strain elasticity and the Airy stress function.
