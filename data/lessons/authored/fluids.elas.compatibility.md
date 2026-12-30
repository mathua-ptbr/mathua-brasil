# Saint-Venant strain compatibility conditions

A strain field cannot be prescribed arbitrarily: it must come from a single-valued continuous displacement field, at least on a simply connected body. The Saint-Venant compatibility equations are differential constraints that the six independent strain components of a three-dimensional small-strain field must satisfy so that displacements can be integrated from strains. In plane problems they reduce to a single compatibility equation. Compatibility is distinct from equilibrium; both must hold in an elastic boundary-value problem.

## Saint-Venant compatibility residual in two dimensions

For a plane infinitesimal strain field, compatibility requires
$$\frac{\partial^2\varepsilon_{xx}}{\partial y^2} + \frac{\partial^2\varepsilon_{yy}}{\partial x^2} = 2\frac{\partial^2\varepsilon_{xy}}{\partial x\partial y}.$$
For the polynomial field $\varepsilon_{xx} = ay^2$, $\varepsilon_{yy} = bx^2$ and $\varepsilon_{xy} = cxy$, the residual is $2a + 2b - 2c$. With $a = 0.2\text{ m}^{-2}$, $b = 0.1\text{ m}^{-2}$ and $c = 0.4\text{ m}^{-2}$, the residual is $0.4 + 0.2 - 0.8 = -0.2\text{ m}^{-2}$. A nonzero residual proves the strain field cannot be integrated to a single-valued displacement on a simply connected domain.

## Axisymmetric strain and compatibility

For an axisymmetric radial displacement $u_r(r)$, the radial and hoop strains are $\varepsilon_{rr} = du_r/dr$ and $\varepsilon_{\theta\theta} = u_r/r$. Differentiating the hoop strain relation gives the axisymmetric compatibility identity
$$\frac{d(r\varepsilon_{\theta\theta})}{dr} = \varepsilon_{rr}.$$
For $u_r = ar + b/r$ with $a = 0.05$ and $b = 2\text{ m}^2$, $\varepsilon_{\theta\theta} = a + b/r^2$. At $r = 2\text{ m}$, $\varepsilon_{\theta\theta} = 0.05 + 2/4 = 0.55$. The displacement is single-valued and smooth away from $r = 0$; the $b/r$ term would give an infinite hoop strain at the origin, so the domain must exclude the axis if $b$ is nonzero.

## Strain field from a compatible displacement

Given a displacement field, strains follow by differentiation. For $u_x = axy^2$ and $u_y = bx^2y$ with $a = 0.1\text{ m}^{-2}$ and $b = 0.2\text{ m}^{-2}$, $\partial_y u_x = 2axy$, $\partial_x u_y = 2bxy$ and $\varepsilon_{xx} = ay^2$, $\varepsilon_{yy} = bx^2$. The engineering shear strain is
$$\gamma_{xy} = \partial_y u_x + \partial_x u_y = 2(a+b)xy.$$
At $x = 2\text{ m}$ and $y = 3\text{ m}$, $\gamma_{xy} = 2(0.3)(2)(3) = 3.60$. Because these strains came from a single-valued displacement, they automatically satisfy Saint-Venant compatibility; the compatibility equation is an identity when strains are built from displacements.

## Definitions and governing equations

Let $\mathbf{u}(\mathbf{x})$ be a small displacement field and $\varepsilon_{ij} = \frac{1}{2}(\partial_i u_j + \partial_j u_i)$ its infinitesimal strain tensor. Given a strain field, recovering $\mathbf{u}$ requires integrating six component expressions, which imposes integrability conditions. Eliminating the three displacement components from the six strain components yields the Saint-Venant compatibility equations $\varepsilon_{ij,kl} + \varepsilon_{kl,ij} - \varepsilon_{ik,jl} - \varepsilon_{jl,ik} = 0$ with appropriate index symmetries. In the plane case the single independent condition is $\varepsilon_{xx,yy} + \varepsilon_{yy,xx} = 2\varepsilon_{xy,xy}$. A compatible strain field on a simply connected domain determines $\mathbf{u}$ up to an infinitesimal rigid-body motion (translation and rotation). On a multiply connected domain additional integral conditions around holes may be required. In terms of the Airy stress function, compatibility combined with isotropic Hooke's law yields the biharmonic equation for the stress field in the absence of body forces.

## Derivation

For a plane displacement field, $\varepsilon_{xx} = u_{x,x}$, $\varepsilon_{yy} = u_{y,y}$ and $2\varepsilon_{xy} = u_{x,y} + u_{y,x}$. Differentiate $\varepsilon_{xx}$ twice with respect to y and $\varepsilon_{yy}$ twice with respect to x: $\varepsilon_{xx,yy} = u_{x,xyy}$ and $\varepsilon_{yy,xx} = u_{y,yxx}$. Add them to get $\partial_{xy}(u_{x,y} + u_{y,x}) = 2\varepsilon_{xy,xy}$ because mixed partial derivatives commute for smooth displacements. This proves necessity of the plane compatibility condition. For the polynomial example, differentiation gives $2a + 2b - 2c$; if this vanishes identically the strain field is compatible and one may integrate $u_{x,x} = ay^2$ to $u_x = ay^2x + f(y)$, then use $u_{y,y} = bx^2$ and the shear relation to solve for $f$ and the y displacement. For axisymmetric displacement, direct differentiation of $\varepsilon_{\theta\theta} = u_r/r$ and use of $\varepsilon_{rr} = du_r/dr$ gives $d(r\varepsilon_{\theta\theta})/dr = du_r/dr = \varepsilon_{rr}$.

## Worked example

A plane strain field has $\varepsilon_{xx} = 0.2y^2$, $\varepsilon_{yy} = 0.1x^2$ and $\varepsilon_{xy} = 0.4xy$ with all coefficients in 1/m². Check compatibility and evaluate the hoop strain for $u_r = 0.05r + 2/r$ at $r = 2\text{ m}$, plus the engineering shear strain for $u_x = 0.1xy^2$, $u_y = 0.2x^2y$ at $(2,3)\text{ m}$.
1. Compatibility residual: $\partial_{yy}\varepsilon_{xx} + \partial_{xx}\varepsilon_{yy} - 2\partial_{xy}\varepsilon_{xy} = 2(0.2) + 2(0.1) - 2(0.4) = -0.2\text{ m}^{-2}$. The field is incompatible.
2. Axisymmetric hoop strain: $\varepsilon_{\theta\theta} = 0.05 + 2/4 = 0.55$.
3. Engineering shear: $\gamma_{xy} = 2(0.1+0.2)(2)(3) = 3.60$.

## Counterexample

Suppose a student assigns a constant nonzero shear strain $\varepsilon_{xy} = \text{const}$ and zero normal strains everywhere. The compatibility residual is zero, so this is locally compatible and corresponds to uniform shear displacement $u_x = \gamma y$, $u_y = 0$ up to rotation. But if the student instead prescribes $\varepsilon_{xx} = 0$, $\varepsilon_{yy} = 0$ and $\varepsilon_{xy} = xy$ in a way that violates the mixed derivative condition, the residual $2\partial_{xy}\varepsilon_{xy} = 2$ cannot vanish, and no single-valued displacement exists. The failure is not a matter of insufficient boundary conditions; the field itself is incompatible.

## Common mistake

Forgetting the factor of two between tensor shear strain $\varepsilon_{xy}$ and engineering shear $\gamma_{xy}$ changes the compatibility residual by a factor of two and can make a compatible field look incompatible. Another common error is to assume an equilibrium stress field is automatically compatible; equilibrium determines how stress diverges, while compatibility constrains how strain can vary, and both are required together. Finally, checking compatibility only in a subregion ignores additional integral conditions around holes in multiply connected bodies.

## Related concepts

This lesson builds on Finite and infinitesimal strain tensors and Navier-Cauchy equations of elastodynamics. It provides the foundation for the Airy stress function, plane elasticity boundary-value problems and Saint-Venant torsion.
