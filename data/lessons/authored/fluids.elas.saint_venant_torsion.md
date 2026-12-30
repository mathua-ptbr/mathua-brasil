# Elastic torsion of shafts and Prandtl stress function

Saint-Venant torsion describes a prismatic elastic bar twisted by end couples. For a circular shaft, plane cross-sections rotate rigidly and shear stress varies linearly with radius, producing closed-form expressions for angle of twist and maximum stress. For non-circular cross-sections the problem is governed by the Prandtl stress function, which satisfies a Poisson equation inside the cross-section with zero boundary values. The membrane analogy visualises the stress function as a deflected membrane under pressure, giving intuition for stiffness and stress concentration.

## Torsional shear stress in a circular shaft

For a solid circular shaft of radius $R$ transmitting torque $T$, the polar second moment of area is $J = \pi R^4/2$ and maximum shear stress occurs at the outer surface:
$$\tau_{\max} = \frac{TR}{J} = \frac{2T}{\pi R^3}.$$
For $T = 1000\text{ N m}$ and $R = 20\text{ mm} = 0.020\text{ m}$, $\tau_{\max} = 2(1000)/[\pi(0.020)^3] = 7.96\times10^7\text{ Pa} = 79.58\text{ MPa}$. Shear stress is zero at the center and linear in radius. The polar moment $J$ differs from the area moment $I$ used in bending; for a circle $J = 2I$.

## Angle of twist of an elastic shaft

The twist angle over a shaft of length $L$ with constant torque $T$ and shear modulus $G$ is
$$\phi = \frac{TL}{GJ},\qquad J = \frac{\pi R^4}{2}.$$
For $T = 1000\text{ N m}$, $L = 2.0\text{ m}$, $G = 80\text{ GPa}$ and $R = 20\text{ mm}$, $J = \pi(0.02)^4/2 = 2.513\times10^{-7}\text{ m}^4$, $GJ = 2.011\times10^4\text{ N m}^2$, and $\phi = 2000/(2.011\times10^4) = 0.0995\text{ rad} = 5.70^\circ$. Twist is proportional to torque and length and inversely proportional to the fourth power of radius, so a shaft of twice the radius twists sixteen times less for the same torque.

## Torsional rigidity and the Prandtl stress function

The product $GJ$ is the torsional rigidity. For a circular cross-section, the Prandtl stress function is $\psi = G\theta(R^2 - r^2)/2$, where $\theta$ is twist per unit length. It vanishes on the boundary $r = R$, satisfies $\nabla^2\psi = -2G\theta$ inside, and the torque is $T = 2\int_A \psi\,dA = G\theta\,\pi R^4/2$. With $G = 80\text{ GPa}$ and $R = 20\text{ mm}$, $GJ = G\pi R^4/2 = 20.11\text{ kN m}^2$. For a non-circular section, the Prandtl function has the same Poisson equation and zero boundary condition, which justifies the membrane analogy and shows that the circular shaft maximises torsional rigidity for a given cross-sectional area.

## Definitions and governing equations

For a prismatic shaft twisted about its axis z, the displacement field is $u_x = -\theta z y$, $u_y = \theta z x$ plus axial warping $u_z = \theta\,\phi(x,y)$ for non-circular sections, where $\theta$ is twist per unit length. For a circular shaft warping is zero, and the only nonzero strain components are $\gamma_{xz} = \partial u_x/\partial z + \partial u_z/\partial x = -\theta y$ and $\gamma_{yz} = \theta x$. Then $\tau_{xz} = -G\theta y$ and $\tau_{yz} = G\theta x$, so $\tau = G\theta r$ with $\tau_{\max} = G\theta R = TR/J$ and $T = \int (x\tau_{yz} - y\tau_{xz})dA = G\theta\int r^2 dA = G\theta J$. For a general cross-section, define the Prandtl stress function $\psi$ so that $\tau_{xz} = \theta\partial\psi/\partial y$ and $\tau_{yz} = -\theta\partial\psi/\partial x$. Equilibrium is satisfied identically, and compatibility yields $\nabla^2\psi = -2G\theta$ inside the cross-section with $\psi = 0$ on its boundary. The torque is $T = 2\int_A\psi\,dA$, so torsional rigidity is $GJ = T/\theta$. The membrane analogy identifies $\psi$ with the transverse deflection of a stretched membrane under uniform pressure whose boundary is clamped to the cross-section contour; the enclosed volume resembles torque and the membrane slope resembles shear stress. Circular sections enclose the largest area for a given perimeter and minimise stress concentration.

## Derivation

For a circular shaft, begin with the small-strain displacement $u_x = -\theta z y$, $u_y = \theta z x$. Compute $\gamma_{xz} = \partial_z u_x + \partial_x u_z$; for a circle warping $u_z = 0$ gives $\gamma_{xz} = -\theta y$ and $\gamma_{yz} = \theta x$. The shear stress components are $\tau_{xz} = G\gamma_{xz}$ and $\tau_{yz} = G\gamma_{yz}$, with magnitude $\tau = G\theta\sqrt{x^2+y^2} = G\theta r$. The resultant torque about the axis is $T = \int_A (x\tau_{yz} - y\tau_{xz})dA = G\theta\int_A (x^2+y^2)dA = G\theta J$; for a disk $J = \int_0^R r^2(2\pi r\,dr) = \pi R^4/2$. Dividing by $\theta$ gives $GJ = G\pi R^4/2$. At the outer fiber $r = R$, $\tau_{\max} = G\theta R = (T/J)R = 2T/(\pi R^3)$. The twist over length $L$ is $\phi = \theta L = TL/(GJ)$. For a general section, define stresses through $\psi$ so equilibrium is automatic, and substitute into strain compatibility to obtain the Poisson equation $\nabla^2\psi = -2G\theta$ with zero boundary data; the Prandtl membrane analogy then follows from the membrane deflection equation $\nabla^2 w = -p/\sigma$ with clamped edge.

## Worked example

A solid circular shaft of radius $20\text{ mm}$ and length $2.0\text{ m}$ with $G = 80\text{ GPa}$ carries a torque of $1000\text{ N m}$. Find maximum shear stress, angle of twist and torsional rigidity.
1. Polar moment: $J = \pi(0.020)^4/2 = 2.513\times10^{-7}\text{ m}^4$.
2. Maximum shear stress: $\tau_{\max} = 2T/(\pi R^3) = 2000/(\pi \times 8\times10^{-6}) = 79.58\text{ MPa}$.
3. Torsional rigidity: $GJ = (80\times10^9)(2.513\times10^{-7}) = 2.011\times10^4\text{ N m}^2 = 20.11\text{ kN m}^2$.
4. Angle of twist: $\phi = TL/(GJ) = (1000)(2.0)/(2.011\times10^4) = 0.0995\text{ rad} = 5.70^\circ$.
The twist is well below one radian, consistent with small-strain linear elasticity.

## Counterexample

A student applies the circular-shaft formula $\tau_{\max} = TR/J$ to a thin-walled square tube using the polar moment $J$ of a circle of the same area and predicts uniform shear. In a non-circular tube, warping and shear stress concentration invalidate the circular solution; shear stress vanishes at the corners of a square section in the Prandtl solution and peaks at the midpoints of the sides, so the circular formula misplaces both magnitude and location. Similarly, a circular shaft loaded by torsion has no axial normal stress; in a rectangular shaft constrained against warping, restrained torsion can generate normal stresses that Saint-Venant free-warping torsion ignores.

## Common mistake

Using the bending second moment $I = \pi R^4/4$ instead of the polar second moment $J = \pi R^4/2$ halves the predicted twist and doubles the predicted stress. Forgetting to convert twist per unit length to total twist over length L, or mixing seconds of arc, radians and degrees in the same formula, produces unit errors. For a hollow shaft, using outer radius alone overestimates $J$; the correct expression is $J = \pi(R_o^4 - R_i^4)/2$. Finally, the maximum shear stress in a circular shaft is at the surface, not at the center, where it is zero.

## Related concepts

This lesson builds on Airy stress function, plane stress and plane strain and Shear stress-strain relations. It provides the foundation for power transmission shaft design, Prandtl membrane analogy and non-circular torsion problems.
