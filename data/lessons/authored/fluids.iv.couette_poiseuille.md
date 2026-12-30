# Exact viscous solutions: Couette and Poiseuille flows

A small set of exact solutions illuminates viscous flow because inertia either vanishes or balances pressure in a simple way while viscosity shapes the velocity profile. Plane Couette flow is driven by a moving boundary with no pressure gradient and has a linear profile. Plane Poiseuille flow is driven by pressure between stationary plates and has a parabolic profile. Hagen-Poiseuille flow is the corresponding circular-pipe solution, whose fourth-power radius dependence controls pipe resistance and dissipation.

## Plane Couette velocity profile

For steady incompressible flow between parallel plates separated by gap $h$, with the lower plate stationary and the upper plate moving at speed $U$, the momentum equation reduces to $\mu\,d^2u/dy^2 = 0$. Integrating twice and applying no-slip $u(0) = 0$, $u(h) = U$ gives
$$u(y) = U\frac{y}{h}.$$
With $U = 2.0\text{ m/s}$, $h = 10\text{ mm}$ and $y = 4\text{ mm}$, $u = 2.0(4/10) = 0.80\text{ m/s}$. The shear rate is constant, $du/dy = U/h = 200\text{ s}^{-1}$, and wall shear stress is $\tau_w = \mu U/h$; for $\mu = 1\text{ mPa s}$ this is $0.20\text{ Pa}$. The linear profile has no pressure gradient and neglects entry and end effects.

## Plane Poiseuille maximum velocity

For steady pressure-driven flow between parallel plates separated by $h$ with pressure drop $\Delta p$ over length $L$, the profile is parabolic with maximum at mid-gap:
$$u_{\max} = \frac{h^2\Delta p}{8\mu L}.$$
With $h = 5\text{ mm} = 0.005\text{ m}$, $\Delta p = 2\text{ kPa} = 2000\text{ Pa}$, $\mu = 10\text{ mPa s} = 0.010\text{ Pa s}$ and $L = 1.0\text{ m}$, $u_{\max} = (2.5\times10^{-5})(2000)/[8(0.010)(1.0)] = 0.625\text{ m/s}$. The profile is $u(y) = 4u_{\max}(y/h)(1 - y/h)$ with zero velocity at both walls. Maximum velocity scales with gap squared and pressure drop and inversely with viscosity and length.

## Hagen-Poiseuille pipe flow

For laminar flow through a circular pipe of radius $R$ driven by pressure drop $\Delta p$ over length $L$, integrating the axial momentum equation gives the Hagen-Poiseuille flow rate
$$Q = \frac{\pi R^4\Delta p}{8\mu L}.$$
With diameter $d = 10\text{ mm}$ ($R = 0.005\text{ m}$), $\Delta p = 10\text{ kPa}$, $\mu = 5\text{ mPa s}$ and $L = 2.0\text{ m}$,
$$Q = \frac{\pi(0.005)^4(10\,000)}{8(0.005)(2.0)} = 2.454\times10^{-5}\text{ m}^3/\text{s} = 245.44\text{ mL/s}.$$
The pipe velocity profile is $u(r) = (\Delta p/(4\mu L))(R^2 - r^2)$ and mean speed is $Q/(\pi R^2)$. The flow rate scales as the fourth power of radius, so a 20 percent-radius reduction halves the flow rate for the same pressure drop.

## Definitions and governing equations

For steady, fully developed, incompressible, laminar flow of a Newtonian fluid with constant viscosity, the Navier-Stokes equation reduces to a balance between pressure gradient and viscous diffusion because convective acceleration vanishes. For flow between infinite parallel plates with plates at $y = 0$ and $y = h$, the x-momentum equation is $0 = -(1/\rho)dp/dx + \nu\,d^2u/dy^2$. With constant pressure gradient $dp/dx = -\Delta p/L$ and no-slip conditions $u(0) = 0$, $u(h) = U$ (upper plate moving), integrating twice gives $u(y) = (\Delta p/(2\mu L))y(h-y) + U y/h$. Setting $U = 0$ gives plane Poiseuille flow and setting $\Delta p = 0$ gives plane Couette flow. For a circular pipe with axial flow $u(r)$, the cylindrical Laplacian is $(1/r)d/dr(r\,du/dr)$, so $0 = -(1/\rho)dp/dx + (\mu/\rho)(1/r)d/dr(r\,du/dr)$. Integrating twice with finite velocity at $r = 0$ and $u(R) = 0$ gives $u(r) = (\Delta p/(4\mu L))(R^2 - r^2)$, and integrating over the cross-section gives $Q = \int_0^R u(r)2\pi r\,dr = \pi R^4\Delta p/(8\mu L)$. These solutions require laminar flow below the transition Reynolds number and fully developed conditions away from entrance regions.

## Derivation

Integrate the plane momentum equation directly. With $d^2u/dy^2 = -(1/\mu)dp/dx = G/\mu$ where $G = \Delta p/L$, one integration gives $du/dy = (G/\mu)y + C_1$ and a second gives $u(y) = (G/(2\mu))y^2 + C_1 y + C_2$. For plane Poiseuille with $u(0) = u(h) = 0$, $C_2 = 0$ and $C_1 = -Gh/(2\mu)$, so $u(y) = (G/(2\mu))y(h-y)$. Its maximum at $y = h/2$ is $u_{\max} = Gh^2/(8\mu) = h^2\Delta p/(8\mu L)$. For Couette flow with $G = 0$, $u'' = 0$ and boundary conditions $u(0) = 0$, $u(h) = U$ give $u = Uy/h$. For a circular pipe, multiply the radial momentum equation $(d/dr)(r\,du/dr) = -(G/\mu)r$ by $r$ and integrate: $r\,du/dr = -Gr^2/(2\mu) + C_1$; finiteness at $r=0$ sets $C_1=0$; integrate again to get $u = -Gr^2/(4\mu) + C_2$; no-slip at $r=R$ gives $C_2 = GR^2/(4\mu)$ and the parabolic profile. The flux integral uses $\int_0^R r(R^2-r^2)dr = R^4/4$, producing $\pi R^4G/(8\mu)$.

## Worked example

A Newtonian liquid between plates $10\text{ mm}$ apart is driven by a moving upper plate at $2.0\text{ m/s}$ with no pressure gradient. Find the velocity at $4\text{ mm}$ from the stationary plate. For a $5\text{ mm}$-gap plate channel with $\Delta p = 2\text{ kPa}$, $\mu = 10\text{ mPa s}$ and $L = 1\text{ m}$, find $u_{\max}$. For a $10\text{ mm}$-diameter pipe with $\Delta p = 10\text{ kPa}$, $\mu = 5\text{ mPa s}$ and $L = 2\text{ m}$, find $Q$.
1. Couette: $u = Uy/h = 2.0(4/10) = 0.80\text{ m/s}$.
2. Plane Poiseuille: $u_{\max} = (0.005)^2(2000)/[8(0.010)(1.0)] = 0.625\text{ m/s}$.
3. Pipe: $R = 0.005\text{ m}$, $Q = \pi(0.005)^4(10000)/[8(0.005)(2.0)] = 2.454\times10^{-5}\text{ m}^3/\text{s} = 24.54\text{ mL/s}$.
The Couette shear rate is $U/h = 200\text{ s}^{-1}$ and the pipe mean velocity is $Q/(\pi R^2) = 0.312\text{ m/s}$ for comparison with $u_{\max} = 2Q/(\pi R^2) = 0.625\text{ m/s}$.

## Counterexample

A student uses the Hagen-Poiseuille formula for turbulent flow at Reynolds number $10^5$ and predicts flow rates lower than measured by a large factor. In turbulent pipe flow the velocity profile is flatter, wall shear follows a different scaling and pressure drop scales roughly with $Q^{1.8}$ rather than linearly with $Q$; the laminar parabolic solution does not apply. Another counterexample is applying plane Poiseuille with no-slip at both walls to a free-surface film flow, where the free surface has zero shear stress rather than zero velocity. The wrong boundary condition gives a profile with zero slope only at the wall and half the correct maximum speed at the surface.

## Common mistake

Using the pipe diameter in place of radius in the fourth-power formula underestimates flow by a factor of sixteen. In plane Poiseuille, confusing full channel height $h$ with half-height overestimates maximum velocity by a factor of four because the formula depends on gap squared. Mixing viscosity in mPa s with pressure in Pa without the $10^{-3}$ conversion shifts flow rates by a factor of one thousand. Finally, adding a moving-wall Couette term and a pressure term without checking signs can make the profiles reinforce or oppose incorrectly.

## Related concepts

This lesson builds on Navier-Stokes equations for Newtonian fluids and Continuity equation for mass conservation. It provides the foundation for laminar pipe resistance, viscous dissipation, boundary layers and lubrication theory.
