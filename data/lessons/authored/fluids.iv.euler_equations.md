# Inviscid flow and the Euler equations

When viscosity is negligible, the stress tensor reduces to isotropic pressure and Cauchy momentum becomes the Euler equation. The Euler equations combine mass continuity with momentum balance for an inviscid fluid, and they admit Bernoulli integrals along streamlines for steady barotropic flow. They describe smooth large-scale motion, pressure-driven acceleration and curved-streamline pressure gradients, while viscous boundary layers and shocks require additional physics.

## Euler acceleration along a streamline

For one-dimensional steady inviscid flow without body force, the Euler equation is $u\,du/dx = -(1/\rho)dp/dx$. For constant density and a straight streamtube between sections separated by length $L$, integrating gives $a = (p_1 - p_2)/(\rho L)$. With $p_1 = 300\text{ kPa}$, $p_2 = 200\text{ kPa}$, $\rho = 1000\text{ kg/m}^3$ and $L = 10\text{ m}$, $a = (100\times10^3)/(1000\times10) = 10.0\text{ m/s}^2$. Acceleration points from high pressure toward low pressure. The relation neglects viscosity and assumes the stated density and pressure difference act uniformly along the segment.

## Vertical Euler balance with gravity

In a vertical flow with z upward, the Euler equation includes gravity: $a_z = -(1/\rho)dp/dz - g$. With density $\rho = 1000\text{ kg/m}^3$ and vertical pressure gradient $dp/dz = -20\,000\text{ Pa/m}$ (pressure decreases upward), $a_z = -(-20\,000)/1000 - 9.81 = 20.0 - 9.81 = 10.19\text{ m/s}^2$ upward. In free fall with no pressure gradient, $dp/dz = 0$, the fluid accelerates downward at $-9.81\text{ m/s}^2$; a fluid parcel and its container then fall together with zero relative pressure difference. Hydrostatic equilibrium occurs when $dp/dz = -\rho g$ and acceleration vanishes.

## Normal pressure gradient across curved streamlines

In natural streamline coordinates, the normal component of the Euler equation balances centripetal acceleration: $\partial p/\partial n = \rho v^2/R$ with n pointing toward the center of curvature. For a streamline of radius $R = 20\text{ m}$ carrying fluid of density $1000\text{ kg/m}^3$ at $v = 10\text{ m/s}$, the normal pressure gradient magnitude is $\rho v^2/R = 1000(100)/20 = 5000\text{ Pa/m}$. Pressure increases toward the center of curvature, which is why pressure is lower on the inside of a bend and why curved free-surface flows can support a radial pressure gradient.

## Definitions and governing equations

For an inviscid fluid with no viscous stress, the Cauchy stress tensor is $\sigma_{ij} = -p\delta_{ij}$. Substituting into Cauchy momentum gives the Euler momentum equation $\rho(\partial_t\mathbf{u} + (\mathbf{u}\cdot\nabla)\mathbf{u}) = -\nabla p + \rho\mathbf{b}$. Combined with mass continuity $\partial_t\rho + \nabla\cdot(\rho\mathbf{u}) = 0$, this forms the Euler equations. For incompressible flow density is constant and continuity reduces to $\nabla\cdot\mathbf{u} = 0$. In one-dimensional steady flow along a streamline with body force potential, $u\,du/dx + (1/\rho)dp/dx = b_x$. In natural streamline coordinates with tangent s and normal n directed toward the center of curvature, the acceleration has tangential component $u\,du/ds$ and normal component $-u^2/R$ (or $+u^2/R$ toward center depending orientation), so the normal momentum balance gives $\partial p/\partial n = \rho u^2/R$ toward the center; the sign convention must be stated explicitly.

## Derivation

Dot the Euler momentum equation with the unit tangent $\hat{\mathbf{t}}$ to a streamline. Since the convective acceleration $(\mathbf{u}\cdot\nabla)\mathbf{u} = u\,du/ds\,\hat{\mathbf{t}} + u^2/R\,\hat{\mathbf{n}}$, where $\hat{\mathbf{n}}$ points toward the center of curvature, the normal component of pressure gradient must supply the centripetal acceleration: $-\partial p/\partial n = \rho u^2/R$ with n outward, or $+\rho u^2/R$ toward center. In a straight constant-area streamtube, $R \to \infty$ removes the normal term and the tangential equation $u\,du/dx = -(1/\rho)dp/dx$ integrates over a short length to the pressure-difference acceleration $a = (p_1-p_2)/(\rho L)$ when density is constant. With gravity, the body force per mass is $-g\hat{\mathbf{k}}$, so the vertical component becomes $a_z = -dp/dz/\rho - g$. Setting $a_z = 0$ gives the hydrostatic pressure gradient $dp/dz = -\rho g$.

## Worked example

An inviscid liquid of density $1000\text{ kg/m}^3$ accelerates along a horizontal streamline from $300\text{ kPa}$ to $200\text{ kPa}$ over $10\text{ m}$. Find the acceleration, then the vertical acceleration for $dp/dz = -20\,000\text{ Pa/m}$ and the normal pressure gradient for $v = 10\text{ m/s}$ on a streamline of radius $20\text{ m}$.
1. Horizontal acceleration: $a = (300 - 200)\times10^3/(1000\times10) = 10.0\text{ m/s}^2$.
2. Vertical acceleration: $a_z = 20\,000/1000 - 9.81 = 10.19\text{ m/s}^2$ upward.
3. Normal gradient: $|\partial p/\partial n| = \rho v^2/R = 1000(100)/20 = 5000\text{ Pa/m}$.
4. Check limiting case: if $dp/dz = -1000(9.81) = -9810\text{ Pa/m}$, then $a_z = 0$ and the fluid is hydrostatic.

## Counterexample

A student applies the Bernoulli equation across a sudden expansion with strong recirculation and separated eddies and predicts pressure recovery equal to the ideal inviscid value. In fact viscous mixing dissipates mechanical energy in the eddy and the pressure rise is smaller than the inviscid prediction. The Euler equation assumes no viscous stress, but a real separated flow has large velocity gradients and dissipation; applying Euler or Bernoulli across a lossy device without a loss coefficient gives a counterexample to inviscid reasoning. Another counterexample is setting normal pressure gradient to zero in curved pipe flow; the centripetal acceleration requires a radial pressure difference measured in every bend.

## Common mistake

Reversing the sign of gravity or pressure gradient is the most common error; the pressure force points from high to low pressure while gravity points downward. Dropping the density division when computing $dp/dz/\rho$ leaves an acceleration with units of pressure gradient rather than m/s². In curved flow, omitting the radius factor or using curvature $1/R$ as $R$ corrupts the normal gradient by a square. Finally, using Euler equations in a viscous boundary layer where no-slip and shear stress dominate gives wrong wall shear and separation predictions.

## Related concepts

This lesson builds on Cauchy momentum equation and Continuity equation for mass conservation. It provides the foundation for Bernoulli's equation, potential flow and the Navier-Stokes equations.
