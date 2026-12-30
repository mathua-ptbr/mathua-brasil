# Vorticity transport, stretching and viscous diffusion

Taking the curl of the Navier-Stokes momentum equation yields the vorticity transport equation. Vorticity moves with the fluid, is stretched and tilted by velocity gradients, can be generated baroclinically, and diffuses by viscosity. In two-dimensional flow the stretching term vanishes and vorticity behaves like a diffusing scalar, while in three dimensions vortex stretching can amplify vorticity and drive the energy cascade. Vortex stretching and viscous diffusion set the range of scales in turbulent flow.

## Vorticity stretching by velocity gradients

The vorticity equation for incompressible constant-viscosity flow is
$$\frac{D\boldsymbol{\omega}}{Dt} = (\boldsymbol{\omega}\cdot\nabla)\mathbf{u} + \nu\nabla^2\boldsymbol{\omega}.$$
The stretching term $(\boldsymbol{\omega}\cdot\nabla)\mathbf{u}$ amplifies and tilts vorticity. For a vortex tube aligned with z having $\omega_z = 100\text{ s}^{-1}$ and axial strain $\partial w/\partial z = 5\text{ s}^{-1}$, the stretching contribution to the material derivative is $\omega_z\partial w/\partial z = 100(5) = 500\text{ s}^{-2}$. Positive axial strain stretches the tube and increases its vorticity; incompressibility requires radial contraction to balance $\partial w/\partial z$, concentrating the vortex core.

## Viscous diffusion of a vorticity mode

In the absence of stretching, vorticity diffuses according to $\partial_t\omega = \nu\nabla^2\omega$. A sinusoidal Fourier mode $\omega = \omega_0\sin(ky)$ decays as $\omega/\omega_0 = \exp(-\nu k^2 t)$. With kinematic viscosity $\nu = 15\text{ mm}^2/\text{s} = 15\times10^{-6}\text{ m}^2/\text{s}$, wavenumber $k = 40\text{ m}^{-1}$ and time $t = 0.200\text{ s}$, the exponent is $-\nu k^2 t = -(15\times10^{-6})(1600)(0.200) = -0.0048$, leaving $100e^{-0.0048} = 99.52\%$ of the initial vorticity. Higher wavenumbers decay much faster because the decay rate scales as $k^2$, so viscosity selectively smooths the smallest scales.

## Viscous vorticity diffusion time

A shear layer or vortex structure of characteristic length $L$ loses its vorticity by viscous diffusion on the time scale $\tau_\nu \sim L^2/\nu$. With $L = 10\text{ mm}$ and $\nu = 15\text{ mm}^2/\text{s}$, using consistent millimetre units gives
$$\tau_\nu = \frac{L^2}{\nu} = \frac{(10\text{ mm})^2}{15\text{ mm}^2/\text{s}} = 6.67\text{ s}.$$
This estimate ignores stretching and boundary sources and is order-of-magnitude accurate. In water with $\nu = 1\text{ mm}^2/\text{s}$, the same $10\text{ mm}$ structure diffuses in about $100\text{ s}$, explaining why small vortices persist longer in low-viscosity liquids than naive intuition suggests.

## Definitions and governing equations

For an incompressible Newtonian fluid with constant density and viscosity, the momentum equation is $\partial_t\mathbf{u} + (\mathbf{u}\cdot\nabla)\mathbf{u} = -(1/\rho)\nabla p + \nu\nabla^2\mathbf{u}$. Taking the curl and using $\nabla\times(\mathbf{u}\cdot\nabla\mathbf{u}) = (\mathbf{u}\cdot\nabla)\boldsymbol{\omega} - (\boldsymbol{\omega}\cdot\nabla)\mathbf{u}$ together with the incompressibility identity $\nabla\times(\nabla\times\mathbf{u}) = -\nabla^2\mathbf{u}$ yields the vorticity transport equation $\partial_t\boldsymbol{\omega} + (\mathbf{u}\cdot\nabla)\boldsymbol{\omega} = (\boldsymbol{\omega}\cdot\nabla)\mathbf{u} + \nu\nabla^2\boldsymbol{\omega}$, or $D\boldsymbol{\omega}/Dt = (\boldsymbol{\omega}\cdot\nabla)\mathbf{u} + \nu\nabla^2\boldsymbol{\omega}$. The pressure gradient disappears because the curl of a gradient is zero for constant density, so pressure cannot generate vorticity in the interior of an incompressible fluid; vorticity comes from boundaries, initial conditions or body-force curls. In two-dimensional flow $\boldsymbol{\omega}$ is perpendicular to the plane and $\nabla\mathbf{u}$ lies in the plane, so $(\boldsymbol{\omega}\cdot\nabla)\mathbf{u} = 0$ and vorticity satisfies a pure advection-diffusion equation. In three dimensions the stretching and tilting term can amplify vorticity and is the mechanism behind vortex stretching in turbulence. The viscous term $\nu\nabla^2\boldsymbol{\omega}$ spreads vorticity into neighbouring fluid at rate proportional to $\nu$, giving a diffusive time scale $L^2/\nu$.

## Derivation

Start from the vector identity for the curl of the convective acceleration. For divergence-free velocity, $\nabla\times(\mathbf{u}\cdot\nabla\mathbf{u}) = (\mathbf{u}\cdot\nabla)\boldsymbol{\omega} - (\boldsymbol{\omega}\cdot\nabla)\mathbf{u}$; subtract this from the curl of $\partial_t\mathbf{u}$ and the viscous term to obtain the material vorticity equation. For a single Fourier mode $\omega = \omega_0 e^{iky - \nu k^2 t}$ of the diffusion equation, each time derivative brings a factor $-\nu k^2$ and each spatial second derivative brings $-k^2$, so the mode decays exponentially with rate $\nu k^2$. A real sinusoidal mode $\sin(ky)$ is the imaginary part of that complex mode and shares the same decay factor. The diffusion time $L^2/\nu$ follows from balancing $\partial_t\omega \sim \omega/\tau$ with $\nu\partial_{yy}\omega \sim \nu\omega/L^2$: setting the two terms equal yields $\tau \sim L^2/\nu$. The exact factor depends on geometry and boundary conditions, but the scaling is robust.

## Worked example

A vortex tube aligned with z has vorticity $100\text{ s}^{-1}$ and axial strain $\partial w/\partial z = 5\text{ s}^{-1}$. Find its stretching contribution. A vorticity mode with $\nu = 15\text{ mm}^2/\text{s}$, $k = 40\text{ m}^{-1}$, $t = 0.200\text{ s}$ decays viscously; find the remaining percentage. Also estimate diffusion time for $L = 10\text{ mm}$ and $\nu = 15\text{ mm}^2/\text{s}$.
1. Stretching: $(\omega\cdot\nabla)\mathbf{u} = \omega_z\partial w/\partial z = 100(5) = 500\text{ s}^{-2}$.
2. Diffusion exponent: $\nu k^2 t = (15\times10^{-6})(40^2)(0.200) = 0.0048$.
3. Remaining fraction: $100e^{-0.0048} = 99.52\%$.
4. Diffusion time: $\tau = L^2/\nu = (10^2)/(15) = 6.67\text{ s}$ with L in mm and nu in mm²/s.
The three calculations separate stretching, diffusion amplitude and diffusion time scale.

## Counterexample

A student claims vorticity is conserved in inviscid flow just like circulation. In a three-dimensional inviscid flow with vortex stretching, a material vortex tube intensifies as it stretches, so vorticity magnitude is not conserved even though circulation around a material loop is. Vorticity as a flux per area grows while the area shrinks. Another counterexample to ignoring boundaries is two-dimensional flow that is initially irrotational: viscous no-slip at a moving wall generates vorticity at the boundary, and that vorticity diffuses into the interior, producing a nonzero vorticity field even without any initial vorticity or body-force curl. Interior vorticity is not spontaneously created in an incompressible fluid, but boundaries can supply it.

## Common mistake

Dropping the stretching term in three-dimensional flow removes the main mechanism for vorticity amplification and misrepresents turbulent energy transfer. Applying two-dimensional intuition that vorticity is a passive scalar in 3D is invalid wherever $\boldsymbol{\omega}\cdot\nabla\mathbf{u} \ne 0$. In the diffusion decay formula, forgetting that wavenumber $k$ enters squared makes decay rates wrong by the wavenumber factor. Using length in millimetres with viscosity in m²/s without converting gives diffusion times off by $10^{-6}$.

## Related concepts

This lesson builds on Vorticity field and irrotational flow and Navier-Stokes equations for Newtonian fluids. It provides the foundation for turbulence theory, vortex dynamics and the enstrophy cascade.
