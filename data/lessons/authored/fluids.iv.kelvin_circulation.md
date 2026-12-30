# Kelvin's circulation theorem and Helmholtz vorticity

Kelvin's circulation theorem states that circulation around a material closed curve is conserved in inviscid barotropic flow under conservative body forces. Helmholtz's vortex theorems are the local consequences: vortex lines move with the fluid, vortex tubes preserve their strength and in incompressible flow stretching a vortex tube intensifies its vorticity. Together these results explain why vorticity is generated mainly at boundaries and by baroclinic pressure-density misalignment, not spontaneously in the interior.

## Kelvin circulation conservation under area change

Kelvin's theorem says $d\Gamma/dt = 0$ for a material loop when viscosity is absent, density depends only on pressure (barotropic), and body forces are conservative. For a small loop enclosing uniform vorticity $\omega$ over area $A$, $\Gamma = \omega A$ is preserved, so $\omega_2 = \omega_1 A_1/A_2$. If a fluid loop of area $100\text{ cm}^2$ with vorticity $100\text{ s}^{-1}$ is compressed incompressibly to area $50\text{ cm}^2$, the new vorticity is $100(100/50) = 200\text{ s}^{-1}$. Contracting a vortex increases its spin, the same mechanism that spins a figure skater faster when arms are pulled in.

## Helmholtz vortex tube stretching

Helmholtz's second theorem states that vortex lines are material lines in inviscid flow. For an incompressible vortex tube of length $L$ and cross-sectional area $A$, volume conservation along the tube gives $AL = \text{const}$, while Kelvin's theorem gives $\omega A = \text{const}$. Eliminating area yields $\omega_2/\omega_1 = L_2/L_1$. If a vortex tube of vorticity $100\text{ s}^{-1}$ and length $1.0\text{ m}$ stretches to $3.0\text{ m}$, its new vorticity is $100(3.0/1.0) = 300\text{ s}^{-1}$. This mechanism converts large-scale strain into small-scale intense vorticity in turbulent flows and tornadoes.

## Baroclinic generation of circulation

When density and pressure gradients are not parallel, for example across a shock or a heated interface, the baroclinic term in the vorticity equation can create circulation. For a material loop of area $A$, the circulation generation rate is
$$\frac{d\Gamma}{dt} = A\frac{|\nabla\rho\times\nabla p|}{\rho^2} = A\frac{|\nabla\rho||\nabla p|\sin\theta}{\rho^2}.$$
With $|\nabla\rho| = 10\text{ kg/m}^4$, $|\nabla p| = 1000\text{ Pa/m}$, angle $\theta = 30^\circ$, density $1000\text{ kg/m}^3$ and area $1\text{ m}^2$, the generation magnitude is $10(1000)(0.5)/10^6 = 0.0050\text{ m}^2/\text{s}^2$. Parallel gradients give zero baroclinic source; barotropic flow is precisely the case where density is a function of pressure alone so the cross product vanishes.

## Definitions and governing equations

Let $C(t)$ be a material closed curve moving with an inviscid fluid. Circulation is $\Gamma(t) = \oint_{C(t)}\mathbf{u}\cdot d\mathbf{l}$. Differentiating with the Leibniz rule and using the Euler equation $\partial_t\mathbf{u} + (\mathbf{u}\cdot\nabla)\mathbf{u} = -\nabla p/\rho - \nabla\Phi_g$ gives $d\Gamma/dt = \oint_{C(t)}[-\nabla p/\rho - \nabla\Phi_g]\cdot d\mathbf{l} + \oint \mathbf{u}\cdot d(\partial_t\mathbf{x} + \dots)$. The body force term vanishes because the loop integral of $\nabla\Phi_g$ is zero. The pressure term is $-\oint (1/\rho)\nabla p\cdot d\mathbf{l}$. If $\rho$ is a function of $p$ alone (barotropic), then $(1/\rho)\nabla p = \nabla\int dp/\rho$ is a gradient and its loop integral vanishes, so $d\Gamma/dt = 0$. If density depends on another variable such as entropy or composition, the integrand is not a gradient; by Stokes' theorem the source is $\int (\nabla\rho\times\nabla p)/\rho^2\cdot d\mathbf{A}$ with sign depending on orientation. Helmholtz's theorems follow from applying Kelvin's theorem to tiny material loops: if a loop encloses no vorticity initially it continues to enclose none, so vortex lines are material; and circulation $\omega A$ around a vortex tube is constant, while incompressibility $AL = \text{const}$ links stretching to vorticity growth.

## Derivation

Differentiate $\Gamma = \oint \mathbf{u}\cdot d\mathbf{l}$ along a material loop. The material derivative of the line element is $D(d\mathbf{l})/Dt = (d\mathbf{l}\cdot\nabla)\mathbf{u}$, so $d\Gamma/dt = \oint [D\mathbf{u}/Dt\cdot d\mathbf{l} + \mathbf{u}\cdot(d\mathbf{l}\cdot\nabla)\mathbf{u}] = \oint D\mathbf{u}/Dt\cdot d\mathbf{l}$ because the second term is the loop integral of the gradient of $\frac{1}{2}|\mathbf{u}|^2$. Substituting the Euler equation gives $\oint (-\nabla p/\rho - \nabla\Phi_g)\cdot d\mathbf{l}$. The gravity term integrates to zero. For a barotropic fluid, define $h$ with $\nabla h = \nabla p/\rho$; the pressure term is a gradient and integrates to zero, proving Kelvin's theorem. For a small loop of area $A$ and normal $\mathbf{n}$, Stokes' theorem converts the pressure term to $\int \nabla\times(-\nabla p/\rho)\cdot d\mathbf{A} = \int (\nabla\rho\times\nabla p)/\rho^2\cdot d\mathbf{A}$. Taking magnitudes gives the stated baroclinic rate. For a thin vortex tube of length $L$ and cross-sectional area $A$, Kelvin gives $\Gamma = \omega A$ constant and incompressibility of the tube volume gives $AL$ constant; dividing gives $\omega \propto L/A$ or, eliminating $A$, $\omega_2/\omega_1 = L_2/L_1$.

## Worked example

A vortex tube in inviscid incompressible flow has vorticity $100\text{ s}^{-1}$, length $1\text{ m}$ and area $100\text{ cm}^2$. It stretches to length $3\text{ m}$. Find its new vorticity and area. Also compute baroclinic generation for gradients $10\text{ kg/m}^4$ and $1000\text{ Pa/m}$ at $30^\circ$, density $1000\text{ kg/m}^3$ and area $1\text{ m}^2$.
1. Circulation: $\Gamma = \omega A = 100 \times 0.01 = 1.0\text{ m}^2/\text{s}$.
2. New area from tube volume: $A_2 = A_1(L_1/L_2) = 100/3 = 33.33\text{ cm}^2$.
3. New vorticity from circulation: $\omega_2 = \Gamma/A_2 = 1.0/(33.33\times10^{-4}) = 300\text{ s}^{-1}$, matching $100(3/1)$.
4. Baroclinic rate: $d\Gamma/dt = 1(10)(1000)\sin 30^\circ/1000^2 = 0.0050\text{ m}^2/\text{s}^2$.
The vortex tube result assumes inviscid incompressible flow and a uniform vortex core.

## Counterexample

Kelvin's theorem does not apply in a viscous fluid or across a curved shock. A student who advects a material loop through a stationary wall boundary layer expects its circulation to remain constant, but wall shear and viscosity generate and diffuse vorticity. In a shock wave, the Rankine-Hugoniot jump produces entropy gradients and baroclinic vorticity behind the curved shock even though the upstream flow is uniform and irrotational; assuming zero circulation changes would miss shock-generated vorticity. These are counterexamples to applying Kelvin's conservation law outside its inviscid barotropic smooth-flow hypotheses.

## Common mistake

A common mistake is to state that vorticity is conserved, when the conserved quantity is circulation around a material loop; for a stretching loop, vorticity itself increases even in inviscid flow because the area shrinks. Another error is to apply Kelvin's theorem to a fixed geometric loop rather than a material loop; a fixed loop in unsteady flow can change circulation as vortices pass through it. Finally, ignoring the baroclinic term in non-barotropic flows with density gradients produced by heating or mixing misses an important vorticity source.

## Related concepts

This lesson builds on Euler equations and Fluid circulation and Stokes' theorem. It provides the foundation for inviscid vortex dynamics, turbulent vortex stretching and the vorticity transport equation.
