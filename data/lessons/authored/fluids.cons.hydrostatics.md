# Hydrostatic equilibrium and buoyancy

A fluid at rest cannot support shear stress, so its stress tensor is isotropic pressure and the momentum equation reduces to a balance between pressure gradient and gravity. Pressure increases linearly with depth in a uniform-density liquid. Integrating pressure over a submerged surface yields the buoyant force, which by Archimedes' principle equals the weight of displaced fluid and acts through the centroid of the displaced volume.

## Hydrostatic pressure with depth

For a static incompressible fluid of density $\rho$ under gravity $g$, $dp/dz = -\rho g$ with z upward. At depth $h$ below a free surface at pressure $p_0$, $p = p_0 + \rho g h$. With surface pressure $101.3\text{ kPa}$, density $1000\text{ kg/m}^3$, depth $5\text{ m}$ and $g = 9.81\text{ m/s}^2$,
$$p = 101.3\text{ kPa} + \frac{1000 \times 9.81 \times 5}{1000}\text{ kPa} = 101.3 + 49.05 = 150.35\text{ kPa}.$$
Pressure depends only on depth in a connected static fluid of constant density; the shape of the container does not matter, which is the hydrostatic paradox.

## Buoyant force and displaced volume

Archimedes' principle states that the buoyant force on a submerged body equals the weight of the fluid displaced: $F_b = \rho_f g V_{\mathrm{sub}}$. For a rectangular block of dimensions $0.2\text{ m}$, $0.3\text{ m}$ and $0.5\text{ m}$ with half its volume submerged in water of density $1000\text{ kg/m}^3$, the displaced volume is $V_{\mathrm{sub}} = 0.5(0.2)(0.3)(0.5) = 0.015\text{ m}^3$. Hence
$$F_b = 1000 \times 9.81 \times 0.015 = 147.15\text{ N}.$$
Buoyancy acts upward through the centroid of the displaced fluid volume, not necessarily through the body's own center of mass.

## Floating equilibrium and submerged depth

A freely floating body displaces exactly its own weight: $\rho_b g V_b = \rho_f g V_{\mathrm{sub}}$. For a vertical prism of height $h$ and cross-sectional area $A$ floating upright, $V_b = Ah$ and $V_{\mathrm{sub}} = Ah_{\mathrm{sub}}$, so the submerged depth is
$$h_{\mathrm{sub}} = h\frac{\rho_b}{\rho_f}.$$
With $h = 10\text{ cm}$, body density $600\text{ kg/m}^3$ and fluid density $1000\text{ kg/m}^3$, $h_{\mathrm{sub}} = 10(0.6) = 6.00\text{ cm}$. Stability against tipping also requires the metacentric height to be positive, which depends on the shape and the center of gravity, not only on density ratio.

## Definitions and governing equations

For a static fluid, velocity is zero and the Cauchy stress tensor has no shear, so $\sigma_{ij} = -p\delta_{ij}$. The momentum equation $0 = \nabla\cdot\boldsymbol{\sigma} + \rho\mathbf{g}$ becomes $-\nabla p + \rho\mathbf{g} = 0$. With gravity $\mathbf{g} = -g\hat{\mathbf{k}}$ and constant density, $\partial p/\partial x = \partial p/\partial y = 0$ and $dp/dz = -\rho g$; integration gives $p(z) = p_0 - \rho g z$, or $p = p_0 + \rho g h$ at depth $h$ below a reference surface. For a submerged body, the net pressure force is $\mathbf{F}_b = -\oint_{\partial V}p\mathbf{n}\,dA$. Using the divergence theorem and $\nabla p = \rho_f\mathbf{g}$, this equals $-\int_V \rho_f\mathbf{g}\,dV = -\rho_f\mathbf{g}V$, an upward force of magnitude $\rho_f g V$ equal to the weight of displaced fluid. Its line of action passes through the centroid of the displaced volume, the center of buoyancy. Floating equilibrium balances this upward force against the body weight $\rho_b g V_b$.

## Derivation

Begin with hydrostatic equilibrium $0 = -\nabla p + \rho\mathbf{g}$. Taking the z axis upward, the vector equation has one nontrivial component $dp/dz = -\rho g$. Separating variables and integrating from a reference level $z_0$ where pressure is $p_0$ to depth $z = z_0 - h$ gives $p = p_0 + \rho g h$. For a body of volume $V$ entirely submerged, break the surface integral into pressure forces; the divergence theorem converts $\oint p\mathbf{n}\,dA$ to $\int\nabla p\,dV = \rho_f\mathbf{g}V$. The force on the body is opposite to the outward normal pressure, so it points upward with magnitude $\rho_f gV$ and acts at the centroid of $V$ because the pressure gradient is uniform. For partial submersion, apply the same argument only to the displaced volume $V_{\mathrm{sub}}$ below the free surface. Floating equilibrium sets $\rho_b g V_b = \rho_f g V_{\mathrm{sub}}$, which gives the submerged fraction $V_{\mathrm{sub}}/V_b = \rho_b/\rho_f$.

## Worked example

Water of density $1000\text{ kg/m}^3$ sits under $101.3\text{ kPa}$ surface pressure. Find pressure at $5\text{ m}$ depth, then the buoyant force on a block $0.2\text{ m} \times 0.3\text{ m} \times 0.5\text{ m}$ half submerged by water, and the submerged depth of a $10\text{ cm}$ prism with density $600\text{ kg/m}^3$ in water.
1. Hydrostatic pressure: $p = 101.3 + (1000)(9.81)(5)/1000 = 150.35\text{ kPa}$.
2. Displaced volume: $0.5(0.2)(0.3)(0.5) = 0.015\text{ m}^3$.
3. Buoyant force: $F_b = 1000 \times 9.81 \times 0.015 = 147.15\text{ N}$.
4. Floating depth: $h_{\mathrm{sub}} = 10 \times 600/1000 = 6.00\text{ cm}$.
All three results use static equilibrium; the buoyant force in Step 3 equals the weight of the displaced water.

## Counterexample

A student places a block of density $800\text{ kg/m}^3$ in water and predicts that it sinks because the block itself weighs more than a liter of air. The relevant displaced fluid is water, not air; the block floats with $80\%$ of its volume submerged because $800/1000 = 0.8$. A second counterexample is a helium balloon in air: it rises even though the gas inside has mass because the displaced air weight exceeds the balloon weight. Buoyancy depends on the density of the displaced fluid and the displaced volume, not on the body's own weight alone.

## Common mistake

Forgetting to convert from gauge to absolute pressure adds or omits the $101.3\text{ kPa}$ atmospheric term when the problem asks for absolute pressure. Another common error is to use the body volume instead of the submerged volume in $F_b = \rho_f g V_{\mathrm{sub}}$, which overstates buoyancy for a floating body. Finally, treating density in kg/L as kg/m³ without a factor of 1000 shifts every hydrostatic pressure by three orders of magnitude.

## Related concepts

This lesson builds on Cauchy momentum equation and Newton's second law. It provides the foundation for buoyancy-driven flows, pressure measurement and the Young-Laplace equation for curved interfaces.
