# Reynolds, Mach and Froude similarity numbers

Dynamic similarity requires that model and prototype have the same values of the dimensionless groups that govern the governing equations. The Reynolds number compares inertia to viscous forces, the Mach number compares flow speed to sound speed and the Froude number compares inertia to gravity-wave forces. Each number identifies which physical effect dominates and which can be neglected in a limiting regime. In many practical problems two similarity parameters cannot both be matched between model and prototype without changing the fluid or gravity, so engineers choose the dominant one.

## Reynolds number and viscous similarity

The Reynolds number is
$$Re = \frac{\rho U L}{\mu} = \frac{UL}{\nu}.$$
For water with density $\rho = 1000\text{ kg/m}^3$, viscosity $\mu = 1\text{ mPa s} = 1.0\times10^{-3}\text{ Pa s}$, speed $U = 2.0\text{ m/s}$ and length $L = 100\text{ mm} = 0.10\text{ m}$, $Re = 1000(2.0)(0.10)/(1.0\times10^{-3}) = 2.00\times10^5$. Values below roughly 2000 in pipe flow suggest laminar behavior, while higher values indicate turbulence; the exact transition depends on disturbance level and geometry. At low $Re$ viscosity dominates and Stokes flow applies, whereas at high $Re$ thin boundary layers and inviscid outer flow appear.

## Mach number and compressibility

The Mach number compares flow speed to the local speed of sound:
$$M = \frac{U}{c},\qquad c = \sqrt{\gamma R T}$$
for a calorically perfect gas with ratio of specific heats $\gamma$ and gas constant $R$. For air at $T = 300\text{ K}$ with $\gamma = 1.4$ and $R = 287\text{ J/(kg K)}$, $c = \sqrt{1.4(287)(300)} = 347.19\text{ m/s}$. At $U = 100\text{ m/s}$, $M = 100/347.19 = 0.288$. Flows with $M < 0.3$ are usually treated as incompressible because density changes are below a few percent, while transonic and supersonic flows near and above $M = 1$ require compressibility, shocks and expansion fans.

## Froude number and free-surface flow

For flows with a free surface, gravity waves provide the restoring mechanism and the Froude number compares inertia to gravity:
$$Fr = \frac{U}{\sqrt{gh}},$$
where $h$ is a characteristic depth. With open-channel speed $U = 3.0\text{ m/s}$ and depth $h = 0.50\text{ m}$, $Fr = 3.0/\sqrt{9.81(0.50)} = 1.36$. Subcritical flow has $Fr < 1$ and gravity waves can travel upstream; supercritical flow has $Fr > 1$ and disturbances cannot propagate upstream without a jump. Critical flow at $Fr = 1$ corresponds to shallow-water wave speed equal to flow speed and is commonly used as a control section in open-channel design.

## Definitions and governing equations

Non-dimensionalise the incompressible Navier-Stokes equation with velocity scale $U$, length scale $L$ and time scale $L/U$. The momentum equation becomes $\partial_t\mathbf{u}^* + (\mathbf{u}^*\cdot\nabla^*)\mathbf{u}^* = -\nabla^* p^* + (1/Re)\nabla^{*2}\mathbf{u}^* + (1/Fr^2)\mathbf{b}^*$ in a gravitational field, where $Re = \rho U L/\mu$ multiplies the viscous term in reciprocal form and $Fr = U/\sqrt{gL}$ multiplies gravity. Two geometrically similar flows with the same Reynolds and Froude numbers satisfy the same dimensionless equation and boundary conditions, so dimensionless force coefficients and flow patterns are identical. Compressibility introduces the Mach number $M = U/c$ because density is no longer constant; the compressible momentum and energy equations in dimensionless form contain $M$ and $Re$, and the speed of sound $c = \sqrt{\gamma R T}$ sets pressure-density coupling. For a free-surface shallow-water flow, $Fr = U/\sqrt{gh}$ is the ratio of flow speed to the wave speed of long gravity waves; if $Fr < 1$ waves can propagate upstream and if $Fr > 1$ they cannot. For gas flow past a body at low Mach number with $\Delta\rho/\rho \sim M^2$, density variations are negligible below about $M = 0.3$, which justifies the incompressible approximation. Matching Re between a water-channel model and a full-scale ship usually requires changing model speed or fluid viscosity, while matching Fr fixes model speed; the two cannot generally be matched simultaneously in the same fluid at different scales, which is why ship models are run at matched Fr and extrapolated for viscous correction using Re.

## Derivation

Scale each spatial coordinate by $L$, velocity by $U$ and pressure by $\rho U^2$. The material derivative scales as $U^2/L$, the viscous term as $\mu U/(\rho L^2)$ if divided by density, and their ratio is $(U^2/L)/(\nu U/L^2) = UL/\nu = Re$. For a gas, pressure perturbations cause relative density changes of order $(U/c)^2 = M^2$ because the isentropic relation gives $p \propto \rho^\gamma$ and linearized acoustic impedance gives $\delta p \sim \rho c U$; compare dynamic pressure $\rho U^2$ with $\rho c^2$ to see $M^2$. The compression time of a fluid element of size $L$ is $L/U$, while the acoustic transit time is $L/c$; their ratio is $U/c = M$. For open-channel flow, linear gravity waves in shallow water travel at $\sqrt{gh}$ from the shallow-water equations $\partial_t h + \partial_x(hu) = 0$ and $\partial_t u + u\partial_x u + g\partial_x h = 0$. The characteristic speeds are $u \pm \sqrt{gh}$; when $|u| > \sqrt{gh}$ both characteristics have the same sign and information cannot travel upstream. Dividing by wave speed gives $Fr$, as stated.

## Worked example

Water at density $1000\text{ kg/m}^3$ and viscosity $1\text{ mPa s}$ flows at $2\text{ m/s}$ past a $100\text{{ mm}}$ body. Find $Re$. Air at $300\text{ K}$ moves at $100\text{ m/s}$; find its Mach number. An open channel flows at $3\text{ m/s}$ with depth $0.5\text{ m}$; find its Froude number.
1. Reynolds number: $Re = 1000(2.0)(0.10)/10^{-3} = 2.00\times10^5$.
2. Sound speed: $c = \sqrt{1.4(287)(300)} = 347.19\text{ m/s}$, so $M = 100/347.19 = 0.288$.
3. Gravity-wave speed: $\sqrt{gh} = \sqrt{9.81(0.50)} = 2.214\text{ m/s}$, so $Fr = 3.0/2.214 = 1.36$.
The first flow is at high Re, the second is subsonic incompressible-like flow, and the third is supercritical free-surface flow.

## Counterexample

A student matches only the Froude number between a 1:50 ship model and a full-scale ship and assumes viscous drag scales identically. At equal Froude number the model speed is $1/\sqrt{50}$ of full scale, which increases the model Reynolds number ratio and leaves viscous boundary-layer drag relatively more important on the model. Wave drag scales with $Fr$, but viscous drag scales with $Re$; ignoring the Reynolds mismatch mispredicts total resistance. Another counterexample is scaling an airfoil test in a wind tunnel at constant Mach but different Reynolds number; shock positions may match while boundary-layer thickness and transition differ, changing drag and stall behavior.

## Common mistake

Using kinematic viscosity where dynamic viscosity belongs without multiplying by density, or mixing millimetres and metres, shifts $Re$ by powers of ten. For sound speed, forgetting the square root or using degrees Celsius as an absolute temperature produces nonsense; $T$ must be in kelvin. In Froude number, using a length unrelated to depth for open-channel flow or omitting gravity fails the wave-speed interpretation. Finally, treating a Mach 0.8 flow as incompressible because it is subsonic is wrong; compressibility matters well below Mach 1.

## Related concepts

This lesson builds on Dimensional analysis and Buckingham Pi theorem and Navier-Stokes equations for Newtonian fluids. It provides the foundation for boundary-layer theory, compressible gas dynamics and hydraulic model similarity.
