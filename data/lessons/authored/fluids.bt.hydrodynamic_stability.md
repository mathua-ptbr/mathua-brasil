# Linear hydrodynamic stability: Rayleigh and Orr-Sommerfeld

Hydrodynamic stability asks whether a laminar flow remains smooth or grows into turbulence when perturbed. Linear stability theory superimposes small normal-mode disturbances on a base flow and determines whether their amplitude grows or decays. For inviscid parallel shear flows Rayleigh's equation yields the inflection-point criterion for instability, while the viscous Orr-Sommerfeld equation includes viscosity and predicts Tollmien-Schlichting waves and critical Reynolds numbers. The theory explains transition but is limited to infinitesimal disturbances and simplified base flows.

## Normal-mode growth and decay

In linear stability a disturbance grows or decays exponentially in time at fixed spatial location: amplitude evolves as $A(t) = A_0 e^{\sigma t}$, where $\sigma$ is the growth rate. With initial amplitude $A_0 = 10\,\mu\text{m}$, growth rate $\sigma = 0.50\text{ s}^{-1}$ and elapsed time $t = 2.0\text{ s}$, $A = 10 e^{1.0} = 27.18\,\mu\text{m}$. Positive $\sigma$ means the mode is unstable and grows, negative $\sigma$ means decay and zero $\sigma$ is neutral. Linear theory remains valid only while the disturbance amplitude stays small compared with the base-flow length scale; once nonlinear saturation sets in, this exponential prediction ceases to describe the finite-amplitude state.

## Temporal growth rate from complex phase speed

A normal-mode disturbance is written with complex phase speed $c = c_r + i c_i$ and streamwise wavenumber $k$. The temporal frequency is $\omega_r = k c_r$ and the growth rate is $\omega_i = k c_i$ because the factor $e^{ik(x-ct)} = e^{ik(x-c_r t)}e^{k c_i t}$. For $k = 100\text{ m}^{-1}$, $c_r = 2.0\text{ m/s}$ and $c_i = 0.05\text{ m/s}$, the phase speed gives a wave frequency $\omega_r = 200\text{ s}^{-1}$ and growth rate $\omega_i = 100(0.05) = 5.0\text{ s}^{-1}$. Positive $c_i$ yields growth in time at a fixed x; the spatial growth rate for fixed frequency would instead be $-k_i$. The distinction between temporal and spatial stability depends on which quantity is held real in the dispersion relation.

## Rayleigh inflection-point criterion

For inviscid parallel shear flow with velocity profile $U(y)$, Rayleigh's equation is $(U - c)(\phi'' - k^2\phi) - U''\phi = 0$ for disturbance stream function. A necessary condition for instability is that $U''(y)$ changes sign somewhere in the domain, i.e. the profile has an inflection point. For $U(y) = ay + by^2 + cy^3$ with $a = 0.2\text{ s}^{-1}$, $b = 0.3\text{ (m s)}^{-1}$ and $c = 0.5\text{ (m}^2\text{s)}^{-1}$, $U''(y) = 2b + 6cy = 0$ gives $y = -b/(3c) = -0.200\text{ m}$. If this point lies inside the physical shear layer, the flow can support inviscid instability modes; if $b = 0$ the inflection is at $y = 0$ and the cubic profile has a symmetric inflection there.

## Definitions and governing equations

Consider a steady parallel base flow $\mathbf{U} = (U(y),0,0)$ in two dimensions and superpose a small two-dimensional disturbance stream function $\psi'(x,y,t) = \phi(y)e^{i\alpha(x - ct)}$ with wavenumber $\alpha$ and complex phase speed $c = c_r + i c_i$. Linearising the vorticity equation about the base flow yields the Orr-Sommerfeld equation
$$(U - c)(D^2 - \alpha^2)\phi - U''\phi = \frac{1}{i\alpha Re}(D^2 - \alpha^2)^2\phi,$$
where $D = d/dy$ and $Re$ is based on a characteristic velocity and length. For inviscid flow ($Re \to \infty$) the right side vanishes and gives Rayleigh's equation $(U-c)(\phi'' - \alpha^2\phi) - U''\phi = 0$. Multiplying by the complex conjugate $\phi^*$, integrating across the layer and taking the imaginary part shows that a growing mode with $c_i \ne 0$ requires the integral of $U''|\phi|^2/(U-c)$ to vanish in a way that is impossible if $U''$ does not change sign, proving the inflection-point necessary condition. The viscous term is fourth order and requires four boundary conditions, typically no-slip and impermeability at solid walls. Viscosity is destabilising in some shear flows through the Orr-Sommerfeld dynamics even though it damps short waves; for plane Poiseuille flow the critical Reynolds number is about 5772 and for Blasius boundary layer about 520 with Tollmien-Schlichting waves amplifying before nonlinear breakdown. Normal-mode growth is $e^{i\alpha(x-ct)} = e^{i\alpha(x-c_r t)}e^{\alpha c_i t}$, so positive $\alpha c_i$ gives temporal growth.

## Derivation

Linearize the two-dimensional vorticity equation. Base vorticity is $-U'(y)$, and perturbation vorticity is $-\nabla^2\psi' = -(D^2-\alpha^2)\phi e^{i\alpha(x-ct)}$. Total vorticity transport includes advection by base flow $U\partial_x\omega'$ and advection of base vorticity $v'\,d\omega_0/dy = v'(-U'')$; viscous diffusion adds $\nu\nabla^2\omega'$. Collecting terms and canceling $e^{i\alpha(x-ct)}$ gives the Orr-Sommerfeld equation after multiplying by $Re$ and using $v' = -i\alpha\phi$. Setting the viscous coefficient to infinity or zero gives Rayleigh's inviscid equation. For the inflection criterion, multiply Rayleigh's equation by $\phi^*$ and integrate from wall to wall: $\int[(U-c)(|\phi'|^2+\alpha^2|\phi|^2)+U''|\phi|^2]dy = 0$ after integration by parts if $\phi$ vanishes at walls. Taking the imaginary part gives $c_i\int(|\phi'|^2+\alpha^2|\phi|^2)dy = 0$ unless the integral diverges at a critical layer where $U = c_r$; a discrete unstable mode with $c_i > 0$ therefore requires a critical layer or an inflection point where $U''$ changes sign to satisfy the real part. For a cubic profile, differentiating twice gives $U'' = 2b + 6cy$; solving yields the inflection point.

## Worked example

A disturbance with initial amplitude $10\,\mu\text{m}$ grows at $0.50\text{ s}^{-1}$ for $2.0\text{ s}$. Find its final amplitude. A mode with $k = 100\text{ m}^{-1}$ and complex phase speed $c_r = 2.0\text{ m/s}$, $c_i = 0.05\text{ m/s}$ has what temporal growth rate? Locate the inflection point of $U(y) = 0.2y + 0.3y^2 + 0.5y^3$.
1. Growth: $A = 10e^{0.5(2.0)} = 10e^{1.0} = 27.18\,\mu\text{m}$.
2. Growth rate: $\omega_i = k c_i = 100(0.05) = 5.0\text{ s}^{-1}$, while frequency $\omega_r = k c_r = 200\text{ s}^{-1}$.
3. Inflection: $U'' = 2(0.3) + 6(0.5)y = 0$ gives $y = -0.3/3.0 = -0.200\text{ m}$.
The second derivative changes sign at $-0.20\text{ m}$, satisfying the necessary Rayleigh condition if that point lies in the shear layer.

## Counterexample

A student reads that an inflection point is necessary for inviscid instability and concludes that any shear profile with an inflection point must be unstable. The criterion is only necessary, not sufficient: a profile with an inflection point may still be stable if the eigenvalue problem has no growing modes, for example because the disturbance boundary conditions or vorticity distribution suppress them. Another counterexample is assuming viscosity always stabilises: the Orr-Sommerfeld operator is non-self-adjoint, and viscosity can destabilise certain shear flows even though it damps small disturbances in quiescent fluid. Finally, applying inviscid Rayleigh criterion to a wall-bounded viscous flow where critical layers and viscosity set the instability threshold misses Tollmien-Schlichting modes.

## Common mistake

Dropping the factor of wavenumber in $\omega_i = k c_i$ or confusing $c_i$ with growth rate makes growth predictions dimensionally inconsistent and off by $k$. Treating the inflection point as sufficient rather than necessary overpredicts instability. In the Orr-Sommerfeld equation, using slip boundary conditions at walls instead of no-slip removes boundary-layer physics and changes critical Reynolds numbers. Finally, assuming a linearly growing mode remains exponential indefinitely ignores nonlinear saturation and transition; linear theory only describes initial growth from infinitesimal perturbations.

## Related concepts

This lesson builds on Navier-Stokes equations for Newtonian fluids and Stability of ordinary differential equations. It provides the foundation for laminar-to-turbulent transition, Tollmien-Schlichting waves and turbulent boundary-layer modeling.
