# Reynolds transport theorem

For a moving or deforming control volume, the rate of change of an extensive quantity inside the volume differs from the material derivative of the same quantity because fluid crosses the boundary. The Reynolds transport theorem relates the material derivative of a volume integral to the time derivative over a fixed control volume plus a flux integral over its surface. It is the bridge from Lagrangian conservation laws to Eulerian control-volume balances.

## Reynolds transport of a scalar

For an extensive quantity with specific value $\phi$, the theorem states
$$\frac{d}{dt}\int_{V(t)} \rho\phi\,dV = \frac{d}{dt}\int_{CV}\rho\phi\,dV + \oint_{CS}\rho\phi\,\mathbf{u}\cdot\mathbf{n}\,dA.$$
For a steady control volume with uniform inlet and outlet, the stored term vanishes and the net transport out is $\dot m_{\mathrm{out}}\phi_{\mathrm{out}} - \dot m_{\mathrm{in}}\phi_{\mathrm{in}}$. With water density $1000\text{ kg/m}^3$, $Q = 20\text{ L/s}$, $h_{\mathrm{in}} = 200\text{ kJ/kg}$ and $h_{\mathrm{out}} = 150\text{ kJ/kg}$, the net enthalpy transport rate is $1000(0.02)(50) = 1000\text{ kW}$.

## Mass balance for a control volume

Setting $\phi = 1$ in the transport theorem gives the mass balance
$$\frac{d}{dt}\int_{CV}\rho\,dV + \oint_{CS}\rho\,\mathbf{u}\cdot\mathbf{n}\,dA = 0.$$
For a rigid control volume of constant volume filled with incompressible liquid of density $\rho$, this reduces to $dm/dt = \rho(Q_{\mathrm{in}} - Q_{\mathrm{out}})$. With $\rho = 1000\text{ kg/m}^3$, $Q_{\mathrm{in}} = 30\text{ L/s}$ and $Q_{\mathrm{out}} = 25\text{ L/s}$, $dm/dt = 1000(0.030 - 0.025) = 5\text{ kg/s}$. Positive sign means mass accumulates inside the volume.

## Flux through an inclined surface

The flux integral $\oint \mathbf{u}\cdot\mathbf{n}\,dA$ counts only the velocity normal to a surface. For a flat surface of area $A$ with unit normal making angle $\theta$ to a uniform velocity of speed $U$, the volumetric flux is $Q = U A \cos\theta$. With $U = 3\text{ m/s}$, $A = 2\text{ m}^2$ and $\theta = 60^\circ$, $Q = 3(2)(0.5) = 3.00\text{ m}^3/\text{s}$. At $\theta = 90^\circ$ the velocity is tangent to the surface and no fluid crosses it.

## Definitions and governing equations

Let $V(t)$ be a material volume moving with velocity $\mathbf{u}(\mathbf{x},t)$ and let $CV$ be a fixed control volume coinciding with $V$ at the instant considered. For a density field $\rho$ and specific quantity $\phi$, the material rate of change is $d/dt\int_{V(t)}\rho\phi\,dV = \int_{V(t)}\rho\,D\phi/Dt\,dV$. The transport theorem expresses it as $\partial_t\int_{CV}\rho\phi\,dV + \oint_{CS}\rho\phi\,\mathbf{u}\cdot\mathbf{n}\,dA$, where $\mathbf{n}$ is the outward unit normal. Conservation of mass has $\phi = 1$ and zero source; conservation of linear momentum has $\phi = \mathbf{u}$ with surface and body forces as sources; conservation of energy has $\phi = e + \frac{1}{2}|\mathbf{u}|^2 + gz$ with heat and work flux. The sign of the surface term is positive outward, so inflow enters with a negative sign.

## Derivation

Start from the Leibniz rule for a moving domain. The boundary moves with normal velocity $\mathbf{u}\cdot\mathbf{n}$, so the time derivative of $\int_{V(t)} f\,dV$ has a domain term $\int \partial_t f\,dV$ and a boundary term $\oint f (\mathbf{u}\cdot\mathbf{n})\,dA$. Setting $f = \rho\phi$ gives the transport theorem directly. For a fixed control volume the first term is an ordinary partial derivative over fixed coordinates and the boundary integral is the net outward flux. Applying the divergence theorem converts the surface integral to $\int_{CV}\nabla\cdot(\rho\phi\mathbf{u})\,dV$; combining with the local time derivative gives the differential balance. For uniform flow and a flat surface, $\mathbf{u}\cdot\mathbf{n} = U\cos\theta$ is constant, so the surface integral is simply $UA\cos\theta$.

## Worked example

Water of density $1000\text{ kg/m}^3$ enters a steady control volume at $20\text{ L/s}$ with specific enthalpy $200\text{ kJ/kg}$ and leaves at the same rate with $150\text{ kJ/kg}$. Find the net transport rate and the flux through a $2\text{ m}^2$ surface at $60^\circ$ to a $3\text{ m/s}$ stream.
1. Mass flow: $\dot m = \rho Q = 1000 \times 0.020 = 20\text{ kg/s}$.
2. Enthalpy transport: $\dot m(h_{in} - h_{out}) = 20 \times (200 - 150) = 1000\text{ kW}$.
3. Inclined flux: $Q = UA\cos\theta = 3 \times 2 \times \cos 60^\circ = 3.00\text{ m}^3/\text{s}$.
4. Check units: $\text{kg/m}^3 \times \text{m}^3/\text{s} \times \text{kJ/kg} = \text{kJ/s} = \text{kW}$.

## Counterexample

A control volume has equal inlet and outlet flow rates of $10\text{ L/s}$, so a student concludes the net transport of every quantity is zero. For a passive scalar with equal inlet and outlet concentrations this holds, but if the inlet temperature is $80\,^\circ\text{C}$ and the outlet temperature is $20\,^\circ\text{C}$, the net enthalpy transport is $\rho Q c_p(60\,\text{K})$ and is not zero. Equal mass flow does not imply equal transport of every specific quantity. Conversely, a closed tank with zero throughflow can still change internal mass or energy through boundary work or heat.

## Common mistake

Dropping the cosine factor in an inclined flux or reversing the outward normal sign are common errors. Another mistake is to use the material derivative inside a fixed control volume without the surface flux; that omits the fluid crossing the boundary. In steady flow, confusing the volumetric flow rate $Q$ with the mass flow rate $\rho Q$ makes every energy or momentum balance miss the density factor.

## Related concepts

This lesson builds on Material derivative and convective acceleration and The divergence theorem. It provides the foundation for the continuity equation, the Cauchy momentum equation and control-volume balances for mass, momentum and energy.
