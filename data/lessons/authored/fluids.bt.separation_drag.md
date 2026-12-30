# Adverse pressure gradients and flow separation

A boundary layer can remain attached only while the external pressure gradient is favourable or weakly adverse. When pressure rises strongly in the flow direction, the low-momentum fluid near the wall decelerates to rest and reverses, detaching from the surface. Separation creates a wake with large energy loss and pressure drag, making bluff bodies dominated by form drag rather than skin friction. Drag coefficients, wake momentum deficit and pressure-gradient estimates connect external inviscid flow to boundary-layer behavior and practical drag predictions.

## Adverse pressure gradient from the Euler equation

Outside the boundary layer, inviscid flow along a streamline obeys $dp/dx = -\rho U\,dU/dx$. A decelerating external flow ($dU/dx < 0$) produces a positive pressure gradient $dp/dx > 0$, called adverse because it opposes the boundary-layer momentum. With water density $\rho = 1000\text{ kg/m}^3$, external speed $U = 10\text{ m/s}$ and deceleration $dU/dx = -2.0\text{ s}^{-1}$, $dp/dx = -1000(10)(-2.0) = 20\,000\text{ Pa/m}$. Pressure rises downstream and the wall-near fluid loses momentum rapidly, increasing the risk of separation on the rear of a body. A favourable gradient with $dU/dx > 0$ gives $dp/dx < 0$ and thins the boundary layer.

## Form drag from the drag coefficient

Drag on a bluff body is commonly written
$$F = \frac{1}{2}\rho U^2 C_D A,$$
where $A$ is a reference area, usually frontal area $\pi d^2/4$ for a sphere or cylinder. With air density $\rho = 1.2\text{ kg/m}^3$, speed $U = 20\text{ m/s}$, diameter $d = 0.10\text{ m}$ and drag coefficient $C_D = 0.50$, $A = \pi(0.10)^2/4 = 7.854\times10^{-3}\text{ m}^2$ and
$$F = \frac{1}{2}(1.2)(400)(0.50)(7.854\times10^{-3}) = 0.942\text{ N}.$$
At high Reynolds numbers, separation makes $C_D$ of a sphere approximately constant near 0.47 over a broad range, so drag scales with speed squared and frontal area. Streamlining delays separation and lowers $C_D$ dramatically.

## Wake momentum deficit and drag per span

Integrating momentum across a wake behind a two-dimensional body gives the drag force per unit span as
$$F_D' = \rho U^2\theta,$$
where $\theta = \int (u/U)(1 - u/U)\,dy$ is the momentum thickness of the wake. With air density $1.2\text{ kg/m}^3$, freestream speed $U = 20\text{ m/s}$ and wake momentum thickness $\theta = 5.0\text{ mm} = 0.0050\text{ m}$, $F_D' = 1.2(400)(0.0050) = 2.40\text{ N/m}$. Measuring the velocity deficit profile downstream and integrating gives a direct momentum-based drag measurement, avoiding surface pressure taps. The relation assumes steady incompressible flow with uniform static pressure across the wake at the measurement station and negligible streamwise turbulence transport.

## Definitions and governing equations

Inside a laminar boundary layer with external speed $U_e(x)$, the wall shear stress begins positive, decreases under an adverse pressure gradient $dp/dx > 0$, reaches zero at separation and becomes negative in the reversed-flow region. At the wall $u = v = 0$, the boundary-layer momentum equation reduces to $\mu(\partial^2 u/\partial y^2)_{y=0} = dp/dx$. When $dp/dx > 0$, the second derivative is positive and the velocity profile near the wall is concave upward; as the layer thickens the inflection point moves and wall shear vanishes. Separation is often defined by $\tau_w = 0$ and occurs when the external deceleration is strong enough that the low-momentum near-wall fluid cannot overcome the rising pressure. After separation a free shear layer and recirculating wake form. The wake momentum thickness $\theta$ measures integrated momentum loss; applying a control-volume momentum balance between upstream and downstream stations where pressure is uniform gives drag per unit span $F_D' = \rho U^2\theta$ plus a small pressure term if the wake is not far enough downstream. For a bluff body at high Reynolds number, pressure forces over the separated rear dominate total drag, so $C_D$ is set mainly by separation location and wake width rather than wall skin friction. Streamlined bodies delay separation to near the trailing edge, shrink the wake and lower $C_D$ by an order of magnitude.

## Derivation

From the inviscid streamline equation along the external flow, $dp/dx = -\rho U_e\,dU_e/dx$. A diffuser has $dU_e/dx < 0$, hence $dp/dx > 0$. For the boundary layer, consider the integral momentum equation $d/dx(\rho U_e^2\theta) + \rho U_e\delta^*\,dU_e/dx = \tau_w$. With $dU_e/dx < 0$ the second term is negative and increases the rate at which momentum thickness grows; when $\tau_w$ falls to zero the equation predicts rapid growth of $\theta$ and separation follows. For drag from the coefficient, define dynamic pressure $q = \frac{1}{2}\rho U^2$ and multiply by frontal area $A$ and dimensionless $C_D$ measured experimentally or from correlation. For wake momentum thickness, write the mass and momentum flux integrals across a wake profile $u(y)$ relative to freestream $U$; the deficit in momentum flux per unit width and time is $\int \rho u(U-u)\,dy = \rho U^2\int (u/U)(1-u/U)dy = \rho U^2\theta$. Momentum conservation equates this deficit to drag per span in steady flow with uniform pressure.

## Worked example

Air at density $1.2\text{ kg/m}^3$ moves at $20\text{ m/s}$ past a sphere of diameter $0.10\text{ m}$ with $C_D = 0.50$. Find the drag force. In a diffuser the flow decelerates with $dU/dx = -2.0\text{ s}^{-1}$ at $U = 10\text{ m/s}$ in water of density $1000\text{ kg/m}^3$; find the pressure gradient. A wake of momentum thickness $5.0\text{ mm}$ in air at $20\text{ m/s}$ gives what drag per span?
1. Frontal area: $A = \pi(0.10)^2/4 = 7.854\times10^{-3}\text{ m}^2$.
2. Drag force: $F = 0.5(1.2)(20^2)(0.50)(7.854\times10^{-3}) = 0.942\text{ N}$.
3. Pressure gradient: $dp/dx = -\rho U dU/dx = -1000(10)(-2.0) = 20\,000\text{ Pa/m}$ (adverse).
4. Wake drag: $F_D' = \rho U^2\theta = 1.2(400)(0.0050) = 2.40\text{ N/m}$.
The positive pressure gradient in Step 3 signals a decelerating external flow and a boundary layer at risk of separation.

## Counterexample

A student treats a golf ball as a smooth sphere with $C_D \approx 0.47$ and concludes that dimples cannot reduce drag because they add roughness. In fact dimples trip the boundary layer to turbulence, which carries more momentum near the wall and delays separation, shrinking the wake and lowering $C_D$ around typical drive speeds to roughly 0.25. The counterexample shows that separation and wake width, not surface smoothness alone, control bluff-body drag. Another counterexample is applying $F = \frac{1}{2}\rho U^2 C_D A$ with $C_D$ from a streamlined airfoil at zero lift to a flat plate normal to the flow; the separated normal plate has $C_D$ near 1.2, not 0.01, so using the wrong regime coefficient mispredicts drag by two orders of magnitude.

## Common mistake

Using planform or wetted area instead of frontal area in the drag formula gives a numerically different and physically misleading $C_D$ because published drag coefficients are tied to a specific reference area convention. Forgetting to convert drag coefficient correlations between diameter-squared and radius-squared bases introduces a factor of four. Confusing adverse with favourable pressure gradient reverses the sign of $dp/dx$ and mispredicts separation risk. In the wake momentum formula, using the full velocity rather than the deficit integrand $u(U-u)$ overestimates drag.

## Related concepts

This lesson builds on Blasius flat-plate similarity solution and Prandtl boundary-layer approximation. It provides the foundation for bluff-body aerodynamics, drag reduction, diffuser design and wake surveys.
