# Surface tension and Young-Laplace jump

At a liquid-gas or liquid-liquid interface, molecules experience unequal attractive forces from the two sides, creating a surface tension that resists increasing interfacial area. A curved interface supports a pressure jump between the two sides, with magnitude set by surface tension and principal curvatures through the Young-Laplace equation. Surface tension also drives capillary rise in narrow tubes and sets the excess pressure of droplets and bubbles.

## Young-Laplace pressure jump across a spherical interface

For a spherical interface of radius $R$ with surface tension $\gamma$, the Young-Laplace equation gives the pressure jump
$$\Delta p = p_{\mathrm{inside}} - p_{\mathrm{outside}} = \frac{2\gamma}{R}.$$
The pressure is higher on the concave side, which for a droplet is the inside. With $\gamma = 70\text{ mN/m}$ and $R = 1.0\text{ mm}$, $\Delta p = 2(0.070)/(0.001) = 140\text{ Pa}$. Smaller droplets sustain larger pressure jumps; doubling the radius halves the jump. Surface tension has units of N/m, equivalent to energy per area J/m².

## Capillary rise in a circular tube

When a wetting liquid rises in a tube of radius $r$, the vertical force from surface tension around the contact line is $2\pi r\gamma\cos\theta$, where $\theta$ is the contact angle. It balances the weight of the liquid column $\pi r^2 h\rho g$, giving
$$h = \frac{2\gamma\cos\theta}{\rho g r}.$$
For water with $\gamma = 70\text{ mN/m}$, $\theta = 0^\circ$, $\rho = 1000\text{ kg/m}^3$ and $r = 0.5\text{ mm}$, $h = 2(0.070)(1)/(1000(9.81)(0.0005)) = 0.0285\text{ m} = 28.5\text{ mm}$. Narrower tubes raise the liquid higher; a nonwetting contact angle above $90^\circ$ gives capillary depression.

## Excess pressure of a soap bubble

A soap bubble has two interfaces, an inner and an outer surface, so the total pressure jump across the film is twice that of a single droplet:
$$\Delta p = \frac{4\gamma}{R}.$$
For a soap bubble of radius $R = 2.0\text{ mm}$ with surface tension $30\text{ mN/m}$, $\Delta p = 4(0.030)/(0.002) = 60\text{ Pa}$. The formula treats the film as having the same surface tension on both faces and neglects the small thickness of the film. If the bubble is connected to the atmosphere through a valve, air flows out until internal pressure matches ambient plus the required jump.

## Definitions and governing equations

Let $\Sigma$ be a smooth interface separating two fluids with surface tension $\gamma$ (energy per unit area or force per unit length). The mechanical traction balance across the interface gives the Young-Laplace equation $\Delta p = \gamma(1/R_1 + 1/R_2)$, where $R_1$ and $R_2$ are the principal radii of curvature with signs chosen so a convex interface enclosing the higher-pressure side has positive curvature. For a sphere both radii equal $R$, giving $\Delta p = 2\gamma/R$; for a cylindrical interface one radius is infinite and $\Delta p = \gamma/R$. For a soap film with two surfaces the jump doubles to $4\gamma/R$. In a vertical capillary tube of radius $r$, the contact line has length $2\pi r$ and the vertical component of surface tension force is $2\pi r\gamma\cos\theta$. Static vertical force balance equates this with the weight of the raised column $\rho g\pi r^2 h$, neglecting the meniscus volume and the small air density.

## Derivation

Consider a spherical droplet cut in half by a plane through its center. The net pressure force pushing the two hemispheres apart is $\Delta p$ times the projected circular area $\pi R^2$, because pressure over the spherical cap integrates to the same force as over its equatorial projection. The surface tension around the equator pulls the two halves together with force $\gamma$ per unit length times circumference $2\pi R$, giving $\Delta p\,\pi R^2 = 2\pi R\gamma$ and hence $\Delta p = 2\gamma/R$. For a general curved surface the same force balance on a small patch gives $\Delta p = \gamma(1/R_1 + 1/R_2)$ from the two principal curvatures. For a soap bubble, cut it through the film: the cut exposes two surfaces each of length $2\pi R$, so the surface tension force is $4\pi R\gamma$ and $\Delta p\,\pi R^2 = 4\pi R\gamma$ yields $4\gamma/R$. For capillary rise, balance vertical surface tension force $2\pi r\gamma\cos\theta$ against column weight $\pi r^2 h\rho g$; solving gives the rise formula.

## Worked example

A water droplet has $\gamma = 70\text{ mN/m}$ and radius $1.0\text{ mm}$. Find its internal-over-external pressure difference. A soap bubble has $\gamma = 30\text{ mN/m}$ and radius $2.0\text{ mm}$; find its excess pressure. Also find capillary rise for water in a tube of radius $0.5\text{ mm}$ with contact angle $0^\circ$.
1. Droplet: $\Delta p = 2\gamma/R = 2(0.070)/(0.001) = 140\text{ Pa}$.
2. Soap bubble: $\Delta p = 4\gamma/R = 4(0.030)/(0.002) = 60\text{ Pa}$.
3. Capillary rise: $h = 2\gamma\cos\theta/(\rho g r) = 2(0.070)(1)/((1000)(9.81)(0.0005)) = 0.0285\text{ m} = 28.5\text{ mm}$.
The bubble value uses the two-surface factor of four; using two gamma/R for a soap bubble would understate its pressure by a factor of two.

## Counterexample

A student applies the droplet formula $2\gamma/R$ to a soap bubble and obtains half the correct pressure jump. A soap film has two interfaces, so a virtual cut through the bubble exposes two tension lines and the jump is $4\gamma/R$. Another counterexample is a liquid with contact angle $120^\circ$ in a capillary tube: the cosine is negative and the liquid is depressed rather than raised, so the rise formula gives a negative height and a sign interpretation is required.

## Common mistake

Mixing the single-interface factor of two with the soap-bubble factor of four is the most frequent error. Another mistake is to use the tube diameter in place of radius in the capillary formula, which halves the predicted rise. Forgetting to convert surface tension from mN/m to N/m causes a factor of one thousand error in pressure and height. Finally, assuming a contact angle of zero is only justified for a perfectly wetting liquid on a clean surface.

## Related concepts

This lesson builds on Hydrostatic equilibrium and buoyancy and Curvature of curves and surfaces. It provides the foundation for droplet breakup, wetting, capillary-driven flow and multiphase fluid mechanics.
