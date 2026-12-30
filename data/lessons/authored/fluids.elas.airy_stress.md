# Plane stress, plane strain and Airy stress function

Plane stress and plane strain reduce three-dimensional elasticity to two-dimensional problems by setting one family of stress or strain components to zero. In the absence of body forces, equilibrium in a planar elastic body is satisfied identically by stresses derived from an Airy stress function through second derivatives. Compatibility then requires the Airy function to be biharmonic, so plane elastic problems reduce to a single scalar fourth-order partial differential equation with boundary conditions on traction or displacement.

## Airy stress function and stress components

In planar elasticity without body forces, define stresses from an Airy function $\phi(x,y)$ by
$$\sigma_{xx} = \partial_{yy}\phi,\qquad \sigma_{yy} = \partial_{xx}\phi,\qquad \sigma_{xy} = -\partial_{xy}\phi.$$
These automatically satisfy $\partial_x\sigma_{xx} + \partial_y\sigma_{xy} = 0$ and $\partial_x\sigma_{xy} + \partial_y\sigma_{yy} = 0$. For $\phi = ax^2y + bxy^2$ with $a = 10\text{ N/m}^3$ and $b = 20\text{ N/m}^3$, $\sigma_{xy} = -(2ax + 2by)$. At $x = 2\text{ m}$ and $y = 1\text{ m}$, $\sigma_{xy} = -2[(10)(2) + (20)(1)] = -80\text{ Pa}$. The polynomial has units N/m³ so its quadratic products with coordinates yield stress in Pa.

## Biharmonic condition for Airy stress

Compatibility of the strains derived from isotropic Hooke's law and the Airy stresses requires $\nabla^4\phi = 0$ when body forces are conservative and absent. For $\phi = ax^4 + bx^2y^2 + cy^4$, the fourth derivatives give
$$\nabla^4\phi = 24a + 8b + 24c.$$
With $a = 1$, $b = -2$ and $c = 0.5$ in consistent units, $\nabla^4\phi = 24 - 16 + 12 = 20\text{ N/m}^4$. A non-biharmonic polynomial cannot be an Airy function for a compatible plane elastic stress field unless a body force or thermal strain supplies the missing source term. Biharmonic polynomials such as $ax^3$ and $ay^3$ generate simple bending and pure-shear stress states.

## Plane stress versus plane strain effective modulus

Plane stress assumes $\sigma_{zz} = 0$ and is appropriate for thin plates; plane strain assumes $\varepsilon_{zz} = 0$ and applies to long bodies constrained along z. The in-plane constitutive response in plane strain uses the effective modulus
$$E' = \frac{E}{1-\nu^2},$$
which is larger than $E$ because out-of-plane expansion is suppressed. For $E = 200\text{ GPa}$ and $\nu = 0.30$, $E' = 200/(1 - 0.09) = 219.78\text{ GPa}$. In plane stress the same in-plane relation uses $E$ directly. Poisson's ratio is also modified in plane strain to $\nu' = \nu/(1-\nu)$ for certain transformed formulations, so the two idealisations are not interchangeable.

## Definitions and governing equations

In a plane elastic body with no body forces, equilibrium requires $\partial_x\sigma_{xx} + \partial_y\sigma_{xy} = 0$ and $\partial_x\sigma_{xy} + \partial_y\sigma_{yy} = 0$. Defining an Airy function $\phi$ with $\sigma_{xx} = \phi_{yy}$, $\sigma_{yy} = \phi_{xx}$ and $\sigma_{xy} = -\phi_{xy}$ satisfies both equations identically because mixed third partial derivatives commute. The isotropic elastic stress-strain law with plane stress ($\sigma_{zz}=0$) or plane strain ($\varepsilon_{zz}=0$) expresses strains in terms of the Airy stresses. Substituting those strains into the plane compatibility condition $\varepsilon_{xx,yy} + \varepsilon_{yy,xx} = 2\varepsilon_{xy,xy}$ yields $\nabla^4\phi = 0$ for both plane stress and plane strain in the absence of body forces, because the factor in front of the fourth derivatives is a nonzero isotropic constant. Thus the Airy formulation unifies plane stress and plane strain at the level of the governing equation; boundary conditions and the relation between stresses and out-of-plane strain differ. In polar coordinates the same operator is $\nabla^4\phi = (\partial_{rr} + r^{-1}\partial_r + r^{-2}\partial_{\theta\theta})^2\phi = 0$, which yields Michell and Flamant solutions for disks and wedges.

## Derivation

Differentiate $\phi$ twice with respect to y for $\sigma_{xx}$, twice with respect to x for $\sigma_{yy}$ and once in each variable with a minus sign for $\sigma_{xy}$. Then $\partial_x\sigma_{xx} + \partial_y\sigma_{xy} = \phi_{yyx} - \phi_{xyy} = 0$ and $\partial_x\sigma_{xy} + \partial_y\sigma_{yy} = -\phi_{xyx} + \phi_{xxy} = 0$. For the quartic polynomial $\phi = ax^4 + bx^2y^2 + cy^4$, compute $\phi_{xxxx} = 24a$, $\phi_{xxyy} = 4b$ and $\phi_{yyyy} = 24c$, so $\nabla^4\phi = 24a + 8b + 24c$ after collecting the mixed term with factor two. Plane strain has $\varepsilon_{zz} = 0$, and Hooke's law gives $\sigma_{zz} = \nu(\sigma_{xx}+\sigma_{yy})$, so the in-plane strains are $\varepsilon_{xx} = [(1-\nu^2)/E]\sigma_{xx} - [\nu(1+\nu)/E]\sigma_{yy}$; inverting yields an effective in-plane modulus $E/(1-\nu^2)$. Plane stress has $\sigma_{zz} = 0$ and $\varepsilon_{xx} = (\sigma_{xx}-\nu\sigma_{yy})/E$.

## Worked example

An Airy function is $\phi = 10x^2y + 20xy^2$ with coefficients in N/m³. Find $\sigma_{xy}$ at $(2,1)\text{ m}$ and the biharmonic residual for $\phi = x^4 - 2x^2y^2 + 0.5y^4$. Then find the plane-strain effective modulus for $E = 200\text{ GPa}$, $\nu = 0.30$.
1. Mixed derivative: $\sigma_{xy} = -\partial_{xy}\phi = -(20x + 40y)$, at $(2,1)$ this is $-80\text{ Pa}$.
2. Biharmonic residual: $\nabla^4\phi = 24(1) + 8(-2) + 24(0.5) = 24 - 16 + 12 = 20\text{ N/m}^4$.
3. Plane-strain modulus: $E' = 200/(1 - 0.09) = 219.78\text{ GPa}$.
A nonzero biharmonic residual in Step 2 means that quartic polynomial is not admissible as an Airy stress function without additional source terms.

## Counterexample

A student takes $\phi = x^2 + y^2$ and claims it solves plane elasticity because its stresses $\sigma_{xx} = 2$, $\sigma_{yy} = 2$ are constant and satisfy equilibrium. Equilibrium is satisfied, but $\nabla^4\phi = 0$ because fourth derivatives of a quadratic vanish, so this biharmonic polynomial is actually admissible and corresponds to equibiaxial tension. A true counterexample is $\phi = x^4$: its stresses vary linearly and satisfy equilibrium, yet $\nabla^4\phi = 24$, so the resulting strains violate compatibility and no single-valued displacement field produces them in an isotropic body. A stress field satisfying equilibrium alone is therefore not necessarily valid.

## Common mistake

The most common error is to forget the minus sign in $\sigma_{xy} = -\phi_{xy}$ and report the wrong shear stress sign. Another mistake is to apply the plane-stress in-plane modulus in a plane-strain problem, underestimating stiffness by $1/(1-\nu^2)$. Finally, using the Airy biharmonic equation when body forces are present or when thermal strains vary spatially requires the full compatibility equation with source terms; the homogeneous biharmonic equation is not valid in those cases.

## Related concepts

This lesson builds on Saint-Venant strain compatibility conditions and Lame parameters, Young's modulus and Poisson's ratio. It provides the foundation for Saint-Venant torsion, elastic stress concentration and two-dimensional elasticity solutions.
