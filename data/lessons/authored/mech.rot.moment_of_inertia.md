# Moment of inertia and parallel-axis theorem

A hollow metal hoop and a solid wooden cylinder of identical mass and radius respond very differently to the same twist: the hoop is twice as hard to spin up because all of its mass sits at the outer rim rather than near the axle. Moment of inertia quantifies this rotational resistance by weighting each element of mass by the square of its perpendicular distance from the spin axis. Computing moments for discrete assemblies, standard continuous solids and shifted pivots via Steiner's parallel-axis theorem unlocks rigid-body dynamics.

## Definition

For a rigid body spinning about a fixed axis, the moment of inertia ($\text{kg}\cdot\text{m}^2$, dimension $[M][L]^2$) is
$$I = \sum_{i=1}^{N} m_i r_{\perp,i}^2 \quad (\text{discrete}), \qquad I = \int_V r_\perp^2\,\rho(\mathbf{r})\,dV \quad (\text{continuous}),$$
where $r_\perp \ge 0$ ($\text{m}$) is the perpendicular distance from mass element $dm$ ($\text{kg}$) to the rotation axis. Rotational kinetic energy about a fixed axis at angular speed $\omega$ ($\text{rad/s}$) is $K_{\text{rot}} = \frac{1}{2}I\omega^2$ ($\text{J}$), and angular momentum along the axis is $L = I\omega$.

## Discrete assemblies and standard solid shapes

Standard moments of inertia about a symmetry axis through the center of mass of mass $M$ are: thin ring or cylindrical shell $I = MR^2$; uniform solid disk or cylinder $I = \frac{1}{2}MR^2$; solid sphere $I = \frac{2}{5}MR^2$; hollow spherical shell $I = \frac{2}{3}MR^2$; thin uniform rod of length $L$ perpendicular through its center $I = \frac{1}{12}ML^2$ (and through one end $I = \frac{1}{3}ML^2$). By linearity of integration, moments of composite bodies about the same axis simply add.

## Parallel-axis theorem (Steiner's theorem)

If $I_{\text{cm}}$ is the moment of inertia about an axis passing through the center of mass, then the moment of inertia about any parallel axis displaced by perpendicular distance $d$ ($\text{m}$) is
$$I = I_{\text{cm}} + M d^2.$$
Because $Md^2 \ge 0$, the center-of-mass axis always yields the strictly smallest moment of inertia among all parallel axes.

## Perpendicular-axis theorem for planar laminas

For any thin flat plate (lamina) lying entirely in the $xy$-plane ($z = 0$), the moment of inertia about the perpendicular $z$-axis equals the sum of the moments about two orthogonal in-plane axes meeting at the same origin:
<!-- verify: subscripted moments I_x, I_y and I_z collapse to one symbol in the scalar parser; perpendicular-axis theorem holds for planar laminas -->
$$I_z = I_x + I_y.$$

## Derivation

Align the $z$-axis with a parallel axis shifted by $(d, 0)$ from the center of mass (so $x_i = x_i' + d$ and $y_i = y_i'$ where $\sum m_i x_i' = 0$):
$$I = \sum_i m_i[(x_i' + d)^2 + (y_i')^2] = \sum_i m_i(x_i'^2 + y_i'^2) + 2d\sum_i m_i x_i' + d^2\sum_i m_i.$$
The cross term vanishes identically by definition of the center of mass, leaving $I = I_{\text{cm}} + M d^2$. For a uniform rod along $[-L/2, L/2]$ with density $\lambda = M/L$, $I_{\text{cm}} = \int_{-L/2}^{L/2} x^2(M/L)\,dx = \frac{1}{12}ML^2$ and shifting by $d = L/2$ to one end gives $I_{\text{end}} = \frac{1}{12}ML^2 + M(L/2)^2 = \frac{1}{3}ML^2$.

## Worked example

A uniform solid disk of mass $M = 6\text{ kg}$ and radius $R = 0.5\text{ m}$ is mounted on a pivot pin located at its outer rim ($d = R = 0.5\text{ m}$) parallel to its symmetry axis. Find the moment of inertia about the rim pin and the rotational kinetic energy when $\omega = 4\text{ rad/s}$.

About its center, $I_{\text{cm}} = \frac{1}{2}MR^2 = \frac{1}{2}(6)(0.5)^2 = 0.75\text{ kg}\cdot\text{m}^2$. By the parallel-axis theorem with $d = 0.5\text{ m}$:
$$I_{\text{rim}} = I_{\text{cm}} + M d^2 = 0.75 + 6(0.5)^2 = 0.75 + 1.50 = 2.25\text{ kg}\cdot\text{m}^2 = \frac{3}{2}MR^2.$$
At $\omega = 4\text{ rad/s}$, $K_{\text{rot}} = \frac{1}{2}I_{\text{rim}}\omega^2 = \frac{1}{2}(2.25)(16) = 18\text{ J}$. Dimensional check: $(\text{kg}\cdot\text{m}^2)(\text{s}^{-2}) = \text{J}$.

## Limiting cases and validity

As $d \to 0$, $I \to I_{\text{cm}}$ smoothly. When $d \gg R$, $I \approx Md^2$, so a distant rigid body behaves like a point mass at its center of mass. The perpendicular-axis theorem $I_z = I_x + I_y$ holds strictly for zero-thickness planar laminas and fails for 3D solids like spheres or thick cylinders.

### Common mistake

Students frequently apply $I_2 = I_1 + M d^2$ directly between two non-CM axes (for example shifting from one end of a rod to a point $L/4$ away). Steiner's theorem always requires $I_{\text{cm}}$ on the right-hand side; to shift between two non-CM axes, first subtract $Md_1^2$ to reach $I_{\text{cm}}$ and then add $Md_2^2$.

## Related concepts

This lesson builds on Torque and angular momentum of a particle and Triple integrals over a box. It prepares Rigid-body rotation and rolling without slipping and Inertia tensor and principal axes.
