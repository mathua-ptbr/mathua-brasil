# Prandtl boundary-layer approximation

Near a solid wall a viscous boundary layer forms where velocity changes rapidly from zero at the no-slip surface to the external inviscid speed. Prandtl showed that for high Reynolds number the layer is thin compared with the body length, and that a systematic asymptotic reduction of the Navier-Stokes equations keeps only the dominant viscous terms. The resulting boundary-layer equations are parabolic in the streamwise direction and predict thickness, skin friction and separation. Outside the thin layer, inviscid potential flow gives the pressure distribution that drives the boundary layer.

## Boundary-layer thickness scaling

For a laminar boundary layer on a flat plate at zero pressure gradient, the thickness grows as
$$\delta \approx 5\frac{x}{\sqrt{Re_x}},\qquad Re_x = \frac{Ux}{\nu}.$$
With water-like flow $U = 0.50\text{ m/s}$, distance $x = 1.0\text{ m}$ and kinematic viscosity $\nu = 1.0\text{ mm}^2/\text{s} = 1.0\times10^{-6}\text{ m}^2/\text{s}$, $Re_x = 0.50(1.0)/(1.0\times10^{-6}) = 5.00\times10^5$. Then $\delta \approx 5(1.0)/\sqrt{5.00\times10^5} = 2.24\times10^{-3}\text{ m} = 2.24\text{ mm}$. The factor 5 is an engineering estimate for the 99 percent boundary-layer thickness; the exact Blasius similarity solution gives about 5.0 for the same convention. Thickness scales as $x^{1/2}$ at fixed $U$ and $U^{-1/2}$ at fixed $x$, because higher speed thins the viscous layer.

## Skin-friction coefficient from Blasius scaling

The local skin-friction coefficient for a laminar flat-plate boundary layer is
$$C_f = \frac{0.664}{\sqrt{Re_x}}.$$
For $U = 0.50\text{ m/s}$, $x = 1.0\text{ m}$ and $\nu = 1.0\text{ mm}^2/\text{s}$, $Re_x = 5.00\times10^5$ and $1000 C_f = 664/\sqrt{5.00\times10^5} = 0.939$. Thus $C_f = 9.39\times10^{-4}$. Skin friction coefficient is dimensionless and gives wall shear stress through $\tau_w = \frac{1}{2}\rho U^2 C_f$ (some conventions define $C_f$ with a different factor of one half; the formula here uses $\tau_w/(\frac{1}{2}\rho U^2)$ consistently). The $Re_x^-0.5$ decay means skin friction decreases downstream as the boundary layer thickens and velocity gradients at the wall weaken.

## Wall shear stress from the boundary layer

Combining the Blasius wall gradient with the definition of skin friction gives the wall shear stress
$$\tau_w = \frac{0.332\,\rho U^2}{\sqrt{Re_x}}.$$
For water of density $1000\text{ kg/m}^3$, $U = 0.50\text{ m/s}$, $x = 1.0\text{ m}$ and $\nu = 1.0\text{ mm}^2/\text{s}$, $Re_x = 5.00\times10^5$ and $\tau_w = 0.332(1000)(0.25)/\sqrt{5.00\times10^5} = 0.1174\text{ Pa}$. The constant 0.332 comes from the Blasius similarity solution for the wall derivative $f''(0) = 0.332$. Since $\tau_w$ depends on $\rho$ unlike kinematic-scaled $C_f$, changing fluid density at fixed $\nu$ changes wall shear and momentum deficit even when the dimensionless velocity field is unchanged.

## Definitions and governing equations

Prandtl's boundary-layer approximation starts from the incompressible two-dimensional Navier-Stokes equations for steady flow over a surface of characteristic length $L$. Let $x$ be along the wall, $y$ normal to it, and thickness scale $\delta$ with $\delta \ll L$. Balance continuity $\partial_x u + \partial_y v = 0$ gives normal velocity $v \sim U\delta/L$. In the x-momentum equation, the viscous term $\nu\partial_{xx}u$ scales as $\nu U/L^2$ while $\nu\partial_{yy}u$ scales as $\nu U/\delta^2$. Keeping the normal viscous derivative and requiring the viscous term to balance inertia $U\partial_x u \sim U^2/L$ gives $\nu U/\delta^2 \sim U^2/L$, hence $\delta/L \sim Re_L^{-1/2}$. The normal momentum equation shows that pressure variation across the boundary layer is $O(\delta/L)$ times the streamwise variation and is neglected, so $p(x)$ is imposed by the external inviscid flow. The resulting Prandtl boundary-layer equations are $\partial_x u + \partial_y v = 0$ and $u\partial_x u + v\partial_y u = -(1/\rho)dp/dx + \nu\partial_{yy}u$, solved with no-slip and no-penetration at $y = 0$ and $u \to U_e(x)$ as $y \to \infty$. For a flat plate at zero pressure gradient, $dp/dx = 0$ and similarity reduces the PDE to the Blasius ODE $f''' + \frac{1}{2}ff'' = 0$ for the stream function in similarity variable $\eta = y\sqrt{U/(\nu x)}$. Numerical solution gives $f''(0) = 0.332$, from which $\tau_w = \mu U\sqrt{U/(\nu x)}f''(0) = 0.332\rho U^2/\sqrt{Re_x}$ and $\delta_{99} \approx 5x/\sqrt{Re_x}$.

## Derivation

Scale the Navier-Stokes equations systematically. Continuity gives $\partial u/\partial x \sim U/L$ and therefore $\partial v/\partial y \sim U/L$; with $y$-thickness $\delta$, $v \sim U\delta/L$. The convective x-acceleration is $u\partial_x u + v\partial_y u \sim U^2/L$ because both terms scale the same way (noting $v\partial_y u \sim (U\delta/L)(U/\delta) = U^2/L$). The viscous term is $\nu(\partial_{xx}u + \partial_{yy}u) \sim \nu(U/L^2 + U/\delta^2)$, dominated by the normal derivative when $\delta \ll L$. Balancing $U^2/L$ against $\nu U/\delta^2$ yields $\delta^2/L^2 \sim \nu/(UL) = 1/Re_L$. In the normal momentum equation, the convective and viscous terms are smaller by $\delta/L$ compared with the pressure gradient, so $\partial p/\partial y \approx 0$ and $p = p_e(x)$. The Blasius ODE uses $u = \partial\psi/\partial y$, $v = -\partial\psi/\partial x$ and similarity $\psi = \sqrt{\nu U x}f(\eta)$; substituting gives $f''' + \frac{1}{2}ff'' = 0$ with $f(0) = f'(0) = 0$ and $f'(\infty) = 1$. Wall shear is $\tau_w = \mu(\partial u/\partial y)_0 = \mu U\sqrt{U/(\nu x)}f''(0)$, and $C_f = \tau_w/(\frac{1}{2}\rho U^2) = 2 f''(0)/\sqrt{Re_x}$ with numerical $2f''(0) = 0.664$.

## Worked example

Water at $\rho = 1000\text{ kg/m}^3$ and $\nu = 1\text{ mm}^2/\text{s}$ flows at $0.50\text{ m/s}$ over a flat plate. At $x = 1.0\text{ m}$, find $Re_x$, boundary-layer thickness, skin-friction coefficient and wall shear stress.
1. Reynolds number: $Re_x = UL/\nu = 0.50(1.0)/(1.0\times10^{-6}) = 5.00\times10^5$.
2. Thickness: $\delta \approx 5x/\sqrt{Re_x} = 5/707.1 = 2.24\text{ mm}$.
3. Skin-friction coefficient: $C_f = 0.664/\sqrt{5.00\times10^5} = 9.39\times10^{-4}$.
4. Wall shear: $\tau_w = 0.332\rho U^2/\sqrt{Re_x} = 0.332(1000)(0.25)/707.1 = 0.1174\text{ Pa}$.
The boundary layer is only 2.24 mm thick at 1 m downstream, much thinner than the plate length, which validates the thin-layer approximation.

## Counterexample

A student applies flat-plate Blasius boundary-layer formulas to a stream with an imposed strong adverse pressure gradient and predicts that thickness grows only as $x^{1/2}$ and wall shear stays positive. In an adverse pressure gradient $dp/dx > 0$, the boundary layer thickens faster, wall shear drops toward zero and eventually the flow separates with reverse flow near the wall. The zero-pressure-gradient Blasius solution does not apply; boundary-layer separation requires the pressure-gradient term and is a counterexample to using flat-plate correlations indiscriminately. Similarly, at low Reynolds number $Re_L \sim 1$ the assumption $\delta \ll L$ fails because the viscous layer fills the domain and the full Navier-Stokes equations are needed.

## Common mistake

Omitting the density factor in $\tau_w = 0.332\rho U^2/\sqrt{Re_x}$ or using $C_f$ and $\tau_w$ interchangeably confuses a dimensionless coefficient with a dimensional stress. In $Re_x = Ux/\nu$, mixing $x$ in millimetres with $\nu$ in m²/s shifts the Reynolds number by one thousand and therefore boundary-layer thickness by about 31.6. Finally, treating the boundary layer as laminar beyond the critical transition Reynolds number (of order $5\times10^5$ for a smooth flat plate) underestimates wall shear and thickness compared with turbulent boundary-layer scalings, which have weaker $Re_x$ dependence.

## Related concepts

This lesson builds on Reynolds, Mach and Froude similarity numbers and Asymptotic boundary-layer analysis. It provides the foundation for the Blasius similarity solution, separation and drag and turbulent boundary layers.
