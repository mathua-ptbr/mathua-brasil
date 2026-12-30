# Center of mass of particle systems

Toss a wrench spinning across a room and every tip and handle traces a dizzying looping curve—except one special point inside the wrench that glides along a clean, simple parabola exactly like a point particle. That point is the center of mass: the mass-weighted average position of every piece of the system. Finding the center of mass reduces the bulk translational motion of arbitrarily complex assemblies, composite plates and continuous solids to a single point coordinate.

## Definition

For a discrete system of $N$ point particles with masses $m_i > 0$ ($\text{kg}$, total mass $M = \sum_{i=1}^N m_i$) at positions $\mathbf{r}_i$ ($\text{m}$) in a chosen Cartesian frame, the center-of-mass position vector ($\text{m}$, dimension $[L]$) is
$$\mathbf{R}_{\text{cm}} = \frac{1}{M}\sum_{i=1}^{N} m_i \mathbf{r}_i.$$
For a continuous body with mass density $\rho(\mathbf{r})$ ($\text{kg/m}^3$) occupying volume $V$, the sum becomes an integral:
$$\mathbf{R}_{\text{cm}} = \frac{1}{M}\int_V \mathbf{r}\,\rho(\mathbf{r})\,dV, \qquad M = \int_V \rho(\mathbf{r})\,dV.$$
The center of mass is an intrinsic geometric-mass property of the body: shifting the coordinate origin by $\mathbf{r}_0$ shifts $\mathbf{R}_{\text{cm}}$ by the same vector, leaving its location on the body unchanged.

## Discrete particle assemblies in one and two dimensions

Evaluating $\mathbf{R}_{\text{cm}}$ coordinate by coordinate yields $X_{\text{cm}} = (\sum m_i x_i)/M$ and $Y_{\text{cm}} = (\sum m_i y_i)/M$. For two masses $m_1$ and $m_2$ separated by distance $d$, the center of mass lies on the line segment between them at distance $m_2 d/(m_1 + m_2)$ from $m_1$—always closer to the heavier mass.

## Continuous rods and composite bodies with cutouts

For a one-dimensional rod of length $L$ along $[0, L]$ with linear mass density $\lambda(x)$ ($\text{kg/m}$), $X_{\text{cm}} = \frac{\int_0^L x\lambda(x)\,dx}{\int_0^L \lambda(x)\,dx}$. For a uniform body composed of simpler shapes, each sub-body can be collapsed to a point mass at its own center of mass. Holes or cutouts are handled by superposition using negative mass:
$$X_{\text{cm}} = \frac{M_{\text{full}} X_{\text{full}} - M_{\text{hole}} X_{\text{hole}}}{M_{\text{full}} - M_{\text{hole}}}.$$

## Center-of-mass velocity and internal-shift invariance

Differentiating $\mathbf{R}_{\text{cm}}$ with respect to time gives the center-of-mass velocity
$$\mathbf{V}_{\text{cm}} = \frac{1}{M}\sum_{i=1}^{N} m_i \mathbf{v}_i = \frac{\mathbf{P}_{\text{tot}}}{M}.$$
If an initially stationary system experiences zero net external force (such as a person walking along a frictionless boat), $\mathbf{V}_{\text{cm}} = \mathbf{0}$ and $\Delta \mathbf{R}_{\text{cm}} = \mathbf{0}$, so $\sum m_i \Delta\mathbf{r}_i = \mathbf{0}$.

## Derivation

Consider a rod along $0 \le x \le L$ whose linear density grows linearly from zero at the left end: $\lambda(x) = \alpha x$ (with $\alpha$ in $\text{kg/m}^2$). Compute the total mass:
$$M = \int_0^L \alpha x\,dx = \frac{1}{2}\alpha L^2.$$
Compute the first mass moment about $x = 0$:
$$\int_0^L x\lambda(x)\,dx = \int_0^L \alpha x^2\,dx = \frac{1}{3}\alpha L^3.$$
Dividing gives $X_{\text{cm}} = (\frac{1}{3}\alpha L^3)/(\frac{1}{2}\alpha L^2) = \frac{2}{3}L$. The constant $\alpha$ cancels, and the center of mass sits two-thirds of the way toward the heavier end, matching the centroid of a right triangle.

## Worked example

Three point masses sit in the $xy$-plane: $m_1 = 2\text{ kg}$ at $(1, 2)\text{ m}$, $m_2 = 3\text{ kg}$ at $(6, 2)\text{ m}$ and $m_3 = 5\text{ kg}$ at $(4, 8)\text{ m}$. Find the center-of-mass coordinates $(X_{\text{cm}}, Y_{\text{cm}})$.

First sum the total mass: $M = 2 + 3 + 5 = 10\text{ kg}$. Compute the $x$-coordinate:
$$X_{\text{cm}} = \frac{2(1) + 3(6) + 5(4)}{10} = \frac{2 + 18 + 20}{10} = \frac{40}{10} = 4\text{ m}.$$
Compute the $y$-coordinate:
$$Y_{\text{cm}} = \frac{2(2) + 3(2) + 5(8)}{10} = \frac{4 + 6 + 40}{10} = \frac{50}{10} = 5\text{ m}.$$
Dimensional check: numerator has units $\text{kg}\cdot\text{m}$ and denominator has units $\text{kg}$, leaving meters. Notice $(4, 5)\text{ m}$ lies inside the triangle formed by the three masses and closer to the heaviest mass $m_3$.

## Limiting cases and validity

If all masses are equal ($m_i = m$), $\mathbf{R}_{\text{cm}}$ reduces to the geometric average $\frac{1}{N}\sum \mathbf{r}_i$. If $m_1 \gg m_2$, $\mathbf{R}_{\text{cm}} \to \mathbf{r}_1$. Note that the center of mass coincides with the center of gravity only in a uniform gravitational field $\mathbf{g}$; for a huge satellite orbiting close to a planet where $\mathbf{g}(\mathbf{r})$ varies across the body, the center of gravity shifts slightly toward the planet relative to the center of mass.

### Common mistake

Students sometimes assume the center of mass must lie inside the solid material of an object, or average the coordinates without weighting by mass. For a hollow ring, a horseshoe or a boomerang, the center of mass sits cleanly in empty space outside the material.

## Related concepts

This lesson builds on Action-reaction pairs and Newton's third law and Mass from a variable density. It prepares Internal forces and many-particle dynamics and Center-of-mass frame collision analysis.
