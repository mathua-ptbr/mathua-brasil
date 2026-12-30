# Blasius flat-plate similarity solution

The Blasius solution is the exact similarity solution of the laminar boundary-layer equations for steady incompressible flow over a flat plate at zero pressure gradient. It reduces the two-dimensional partial differential equations to a single nonlinear ordinary differential equation in the similarity variable $\eta$, with no length scale remaining except through the combination $y\sqrt{U/(\nu x)}$. Its numerical constants give boundary-layer thickness, wall shear stress and total drag on a finite plate. The solution assumes constant properties, zero pressure gradient and a sharp leading edge.

## Blasius similarity variable

The similarity variable that collapses velocity profiles at different streamwise stations is
$$\eta = y\sqrt{\frac{U}{\nu x}}.$$
For air-like flow $U = 5.0\text{ m/s}$, $x = 0.20\text{ m}$, $y = 2.0\text{ mm}$ and $\nu = 15\text{ mm}^2/\text{s} = 15\times10^{-6}\text{ m}^2/\text{s}$, $\nu x = 3.0\times10^{-6}\text{ m}^2/\text{s}$, so $U/(\nu x) = 1.667\times10^6\text{ m}^{-2}$ and $\sqrt{U/(\nu x)} = 1291\text{ m}^{-1}$. Hence $\eta = 0.002(1291) = 2.58$. At a fixed physical height $y$, $\eta$ decreases downstream because the boundary layer thickens, so the same $y$ samples a smaller fraction of the boundary-layer thickness further downstream.

## Wall shear stress from the Blasius solution

At the wall the similarity function has constant second derivative $f''(0) = 0.332$, giving local wall shear stress
$$\tau_w = \frac{0.332\,\rho U^2}{\sqrt{Re_x}}.$$
For air with $\rho = 1.2\text{ kg/m}^3$, $U = 5.0\text{ m/s}$, $x = 0.20\text{ m}$ and $\nu = 15\text{ mm}^2/\text{s}$, $Re_x = Ux/\nu = 5.0(0.20)/(15\times10^{-6}) = 6.667\times10^4$ and $\sqrt{Re_x} = 258.2$. Then $\tau_w = 0.332(1.2)(25)/258.2 = 0.0386\text{ Pa}$. This local shear stress is highest at the leading edge where the boundary layer is thinnest and decreases like $x^{-1/2}$ downstream along a laminar flat plate.

## Laminar flat-plate drag

Integrating local wall shear over both sides of a flat plate of length $L$ and unit width gives total laminar drag
$$F_D' = 0.664\,\rho U^2 L\,/\sqrt{Re_L}.$$
For air with $\rho = 1.2\text{ kg/m}^3$, $U = 5.0\text{ m/s}$, $L = 0.50\text{ m}$ and $\nu = 15\text{ mm}^2/\text{s}$, $Re_L = UL/\nu = 1.667\times10^5$ and $\sqrt{Re_L} = 408.2$. Then $F_D' = 0.664(1.2)(25)(0.50)/408.2 = 0.0244\text{ N/m}$. The average drag coefficient over the plate is $C_D = 1.328/\sqrt{Re_L}$, twice the local $C_f$ at the trailing edge because shear is larger upstream; both assume laminar flow from the leading edge.

## Definitions and governing equations

The steady incompressible laminar boundary-layer equations on a flat plate at zero pressure gradient are $\partial_x u + \partial_y v = 0$ and $u\partial_x u + v\partial_y u = \nu\partial_{yy}u$, with boundary conditions $u(x,0) = 0$, $v(x,0) = 0$ and $u(x,\infty) = U$. Blasius introduced the stream function $\psi = \sqrt{\nu U x}f(\eta)$ with similarity variable $\eta = y\sqrt{U/(\nu x)}$. Then $u = \partial\psi/\partial y = Uf'(\eta)$ and $v = -\partial\psi/\partial x = \frac{1}{2}\sqrt{\nu U/x}(\eta f' - f)$. Substituting into the momentum equation yields the Blasius ordinary differential equation $f''' + \frac{1}{2}ff'' = 0$ with boundary conditions $f(0) = 0$, $f'(0) = 0$ and $f'(\infty) = 1$. This ODE has no closed-form elementary solution and is solved numerically by shooting; the wall curvature is $f''(0) = 0.332057$. Wall shear follows from $\tau_w = \mu(\partial u/\partial y)_{y=0} = \mu U\sqrt{U/(\nu x)}f''(0) = 0.332\rho U^2/\sqrt{Re_x}$. The displacement thickness is $\delta^* = 1.7208\,x/\sqrt{Re_x}$ and momentum thickness is $\theta = 0.664\,x/\sqrt{Re_x}$. Since $\tau_w \propto x^{-1/2}$, integrating from 0 to $L$ and multiplying by two sides gives $F_D' = 2\int_0^L \tau_w\,dx = 1.328\rho U^2 L/\sqrt{Re_L}$; for one side the factor is 0.664 and for two sides it is 1.328 The formula quoted above with 0.664 is for one side; problems must state sides explicitly.

## Derivation

Substitute the Blasius ansatz into the boundary-layer equations. Differentiating $\eta = y\sqrt{U/(\nu x)}$ gives $\partial\eta/\partial y = \sqrt{U/(\nu x)}$ and $\partial\eta/\partial x = -\eta/(2x)$. From $\psi = \sqrt{\nu U x}f(\eta)$, compute $u = \psi_y = Uf'(\eta)$ and $v = -\psi_x = \frac{1}{2}\sqrt{\nu U/x}(\eta f' - f)$. Then $u_x = U f''\eta_x = -\frac{U}{2x}\eta f''$, $u_y = U f''\sqrt{U/(\nu x)}$, and $v u_y = \frac{1}{2}\sqrt{\nu U/x}(\eta f' - f) U f'' \sqrt{U/(\nu x)} = \frac{U^2}{2x}f''(\eta f' - f)$. Adding $u u_x + v u_y$ gives $-\frac{U^2}{2x}\eta f'f'' + \frac{U^2}{2x}f''(\eta f' - f) = -\frac{U^2}{2x}ff''$. The viscous term $\nu u_{yy} = \nu U f''' (U/(\nu x)) = \frac{U^2}{x}f'''$. Equating gives $f''' + \frac{1}{2}ff'' = 0$. Boundary $u/U = f'(\eta) = 1$ at infinity and $f'(0) = 0$ matches no-slip at $y=0$. Numerically $f''(0) = 0.332057$ gives the skin friction and integrating wall shear gives the plate drag.

## Worked example

Air at $\rho = 1.2\text{ kg/m}^3$ and $\nu = 15\text{ mm}^2/\text{s}$ flows at $5.0\text{ m/s}$ over a flat plate. At $x = 0.20\text{ m}$ and $y = 2.0\text{ mm}$, find the Blasius similarity variable, wall shear stress and drag per unit width for a $0.50\text{ m}$ plate (one side).
1. Reynolds number at 0.2 m: $Re_x = 5.0(0.20)/(15\times10^{-6}) = 6.667\times10^4$.
2. Similarity variable: $\eta = y\sqrt{U/(\nu x)} = 0.002\sqrt{5.0/(15\times10^{-6}\times0.20)} = 2.582$.
3. Wall shear: $\tau_w = 0.332(1.2)(25)/\sqrt{6.667\times10^4} = 0.0386\text{ Pa}$.
4. Plate drag per width: $Re_L = 5.0(0.50)/(15\times10^{-6}) = 1.667\times10^5$, $F_D' = 0.664(1.2)(25)(0.50)/\sqrt{1.667\times10^5} = 0.0244\text{ N/m}$.
The calculation assumes laminar flow from the leading edge over the entire plate.

## Counterexample

A student applies the Blasius boundary-layer formula to flow behind a roughness trip that has triggered transition to turbulence at $x = 0.05\text{ m}$ and predicts wall shear decreasing as $x^{-1/2}$ for the rest of the plate. In the turbulent region wall shear is higher and decreases roughly as $x^{-1/5}$ for a flat plate, and the boundary layer is thicker; using laminar Blasius correlations underestimates drag. Conversely, at very low Reynolds number $Re_x \lesssim 1$, the boundary layer thickness predicted by $\delta \sim 5x/\sqrt{Re_x}$ becomes comparable to or larger than $x$, violating the thin-layer assumption and requiring the full Stokes or Oseen equations. The Blasius solution requires both laminar flow and high enough Reynolds number for boundary-layer theory.

## Common mistake

Mixing density-dependent wall shear $\tau_w = 0.332\rho U^2/\sqrt{Re_x}$ with kinematic skin friction or omitting $\rho$ gives wrong dimensions. Using diameter or plate width where streamwise distance $x$ belongs, or converting millimetres incorrectly, corrupts the Reynolds number and hence the square-root factors. For total drag, forgetting the factor of two for both sides of a thin plate or using the local shear at the trailing edge instead of integrating over the plate underestimates drag by factors of two. Finally, applying Blasius results to a pressure-gradient flow ignores the pressure term that drives separation.

## Related concepts

This lesson builds on Prandtl boundary-layer approximation and Similarity solutions of ordinary differential equations. It provides the foundation for laminar flat-plate drag, boundary-layer separation and turbulent boundary-layer correlations.
