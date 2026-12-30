# Traction vector and Cauchy stress tensor

Internal forces in a continuum act across surfaces as well as through volumes. At a point, the force per unit area across a plane with unit normal $\mathbf{n}$ is the traction vector $\mathbf{t}(\mathbf{n})$. Cauchy's theorem states that $\mathbf{t} = \boldsymbol{\sigma}\mathbf{n}$ for a symmetric stress tensor $\boldsymbol{\sigma}$, so nine components of stress encode the contact forces in every possible direction through a point. Pressure is the isotropic compressive part of stress.

## Traction vector from Cauchy stress

For a stress tensor $\boldsymbol{\sigma}$ and unit normal $\mathbf{n}$, the traction is $\mathbf{t} = \boldsymbol{\sigma}\mathbf{n}$. In plane stress with $\sigma_{xx} = 60\text{ MPa}$, $\sigma_{yy} = 40\text{ MPa}$ and $\sigma_{xy} = 20\text{ MPa}$, and a plane whose normal makes $30^\circ$ with the x axis, $\mathbf{n} = (\cos 30^\circ, \sin 30^\circ)$. Then $t_x = 60(0.866) + 20(0.5) = 61.96\text{ MPa}$ and $t_y = 20(0.866) + 40(0.5) = 37.32\text{ MPa}$. The traction magnitude is
$$|\mathbf{t}| = \sqrt{t_x^2 + t_y^2} = 72.33\text{ MPa}.$$
Units are consistent because each stress component has units of force per area.

## Normal and shear traction components

Traction on a plane decomposes into a normal stress $\sigma_n = \mathbf{t}\cdot\mathbf{n} = \mathbf{n}\cdot\boldsymbol{\sigma}\mathbf{n}$ and a shear traction perpendicular to $\mathbf{n}$. With $\sigma_{xx} = 60\text{ MPa}$, $\sigma_{yy} = 40\text{ MPa}$, $\sigma_{xy} = 20\text{ MPa}$ and $\theta = 30^\circ$,
$$\sigma_n = \sigma_{xx}\cos^2\theta + 2\sigma_{xy}\sin\theta\cos\theta + \sigma_{yy}\sin^2\theta = 45 + 17.32 + 10 = 72.32\text{ MPa}.$$
The remaining shear magnitude is $\sqrt{|\mathbf{t}|^2 - \sigma_n^2} = 7.42\text{ MPa}$. The normal stress formula is the plane-stress transformation used on Mohr's circle.

## Hydrostatic pressure and mean stress

For a stress state with normal components $\sigma_{xx}$, $\sigma_{yy}$ and $\sigma_{zz}$ and zero shear, the mechanical pressure is the negative mean normal stress:
$$p = -\frac{1}{3}(\sigma_{xx} + \sigma_{yy} + \sigma_{zz}).$$
With principal stresses $-80\text{ kPa}$, $-50\text{ kPa}$ and $-30\text{ kPa}$, all compressive, $p = -(-160)/3 = 53.33\text{ kPa}$. If the stress is purely isotropic, $\boldsymbol{\sigma} = -p\mathbf{I}$, every plane carries the same normal traction $-p$ and no shear traction. The sign convention here is tension positive, so compressive pressure carries a minus sign.

## Definitions and governing equations

The traction vector $\mathbf{t}^{(\mathbf{n})}$ on a plane with unit normal $\mathbf{n}$ is the force per unit area exerted by the material on the positive side of the plane on the negative side. Cauchy's stress theorem asserts the existence of a second-order tensor $\sigma_{ij}$ such that $t_i = \sigma_{ij}n_j$, with $\sigma_{ij}$ the traction component in direction $i$ on a plane with normal $j$. Angular momentum balance makes $\sigma_{ij} = \sigma_{ji}$ in the absence of body couples or couple stresses. On a plane with normal $\mathbf{n}$, the normal stress is $\sigma_n = t_i n_i = \sigma_{ij}n_i n_j$ and the shear traction is $\mathbf{t} - \sigma_n\mathbf{n}$ with magnitude $\sqrt{|\mathbf{t}|^2 - \sigma_n^2}$. The mechanical pressure is $p = -\frac{1}{3}\sigma_{kk}$, defined so ordinary compression gives positive $p$.

## Derivation

Consider a small triangular material element with faces normal to $x$, normal to $y$ and an inclined face with unit normal $\mathbf{n} = (n_x,n_y)$. Force equilibrium on the shrinking element shows that the area of the inclined face times its traction equals the sum of the tractions on the coordinate faces times their projected areas. Dividing by the inclined area gives $\mathbf{t} = \sigma_{xx}n_x\mathbf{e}_x + \sigma_{xy}n_x\mathbf{e}_y + \sigma_{yx}n_y\mathbf{e}_x + \sigma_{yy}n_y\mathbf{e}_y$, which is $\boldsymbol{\sigma}\mathbf{n}$. Inverting $\mathbf{n}$ reverses the traction sign, consistent with action-reaction. In matrix form $\mathbf{t} = [[\sigma_{xx},\sigma_{xy}],[\sigma_{xy},\sigma_{yy}]]\mathbf{n}$; projecting onto $\mathbf{n}$ gives the quadratic form $\sigma_{xx}n_x^2 + 2\sigma_{xy}n_xn_y + \sigma_{yy}n_y^2$. Taking the trace with a minus sign gives pressure, and isotropic stress $\sigma_{ij} = -p\delta_{ij}$ satisfies $\sigma_n = -p$ for every $\mathbf{n}$.

## Worked example

A plane stress state has $\sigma_{xx} = 60\text{ MPa}$, $\sigma_{yy} = 40\text{ MPa}$ and $\sigma_{xy} = 20\text{ MPa}$. Find traction magnitude and normal stress on a plane with normal at $30^\circ$ to the x axis, and pressure for the principal stresses $(-80, -50, -30)\text{ kPa}$.
1. Unit normal: $(\cos 30^\circ, \sin 30^\circ) = (0.866, 0.500)$.
2. Traction components: $t_x = 60(0.866) + 20(0.5) = 61.96\text{ MPa}$, $t_y = 20(0.866) + 40(0.5) = 37.32\text{ MPa}$.
3. Traction magnitude: $\sqrt{61.96^2 + 37.32^2} = 72.33\text{ MPa}$.
4. Normal stress: $\sigma_n = t_x(0.866) + t_y(0.5) = 53.66 + 18.66 = 72.32\text{ MPa}$.
5. Pressure: $p = -(-80 - 50 - 30)/3 = 53.33\text{ kPa}$.

## Counterexample

For an isotropic stress state $\boldsymbol{\sigma} = -p\mathbf{I}$ the traction on every plane is $-p\mathbf{n}$, purely normal and of the same magnitude. A student who thinks every stress field produces shear because it has a matrix representation is refuted by this state; the off-diagonal entries are zero and every rotated representation remains diagonal. Likewise, on a plane whose normal is a principal direction, the shear traction vanishes even when the other normal stresses differ.

## Common mistake

Two sign and convention mistakes dominate. Treating compressive pressure p as positive in the stress tensor and then computing p = -tr(sigma)/3 gives a negative pressure; keep tension positive and pressure positive with the minus sign. Another error is to project traction with the tangent vector instead of the normal when asked for normal stress, or to forget that the traction magnitude includes both normal and shear parts.

## Related concepts

This lesson builds on Reynolds transport theorem and Free-body diagrams and Newton's second law. It provides the foundation for the Cauchy momentum equation, principal stresses and the constitutive laws of fluids and solids.
