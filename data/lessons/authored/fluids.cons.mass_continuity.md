# Continuity equation for mass conservation

Mass is neither created nor destroyed in continuum mechanics except at specified sources. Expressing mass conservation for an infinitesimal control volume yields the continuity equation, which relates density changes to the divergence of mass flux. In incompressible flow it reduces to $\nabla\cdot\mathbf{u} = 0$, constraining the velocity field independently of pressure.

## Continuity in one-dimensional steady flow

For steady flow through a streamtube with uniform properties over each cross-section, mass conservation requires $\rho_1 A_1 v_1 = \rho_2 A_2 v_2$. For an incompressible liquid with circular pipe diameters $d_1 = 100\text{ mm}$ and $d_2 = 50\text{ mm}$ and inlet speed $v_1 = 2\text{ m/s}$, the outlet speed is
$$v_2 = v_1\left(\frac{d_1}{d_2}\right)^2 = 2\left(\frac{100}{50}\right)^2 = 8.00\text{ m/s}.$$
Halving the diameter multiplies the speed by four because area scales as diameter squared. This relation assumes steady flow, uniform profiles and negligible branch inflows.

## Continuity equation in differential form

For a compressible fluid the differential continuity equation is
$$\frac{\partial\rho}{\partial t} + \nabla\cdot(\rho\mathbf{u}) = 0.$$
For constant density it becomes $\partial u/\partial x + \partial v/\partial y + \partial w/\partial z = 0$. For a diagonal linear velocity field $u = 0.2x$, $v = -0.1y$ and $w = 0.05z$ with coordinates in m and velocities in m/s, the divergence is $0.2 - 0.1 + 0.05 = 0.15\text{ s}^{-1}$, so a constant-density flow with this field would not be incompressible; a fluid there must expand or decrease in density at that volumetric rate.

## Unsteady continuity and density change

For a well-mixed tank of fixed volume $V$, the integral continuity equation gives $d(\rho V)/dt = \dot m_{\mathrm{in}} - \dot m_{\mathrm{out}}$, hence $d\rho/dt = (\dot m_{\mathrm{in}} - \dot m_{\mathrm{out}})/V$ when $V$ is constant. With $V = 5\text{ m}^3$, $\dot m_{\mathrm{in}} = 2.0\text{ kg/s}$ and $\dot m_{\mathrm{out}} = 1.5\text{ kg/s}$, the density increases at
$$\frac{d\rho}{dt} = \frac{2.0 - 1.5}{5} = 0.100\text{ kg/(m}^3\text{s)}.$$
The relation requires uniform density inside the tank and a rigid wall so the volume term vanishes.

## Definitions and governing equations

Let $\rho(\mathbf{x},t)$ be mass density and $\mathbf{u}(\mathbf{x},t)$ velocity. Conservation of mass in a fixed control volume reads $d/dt\int_V\rho\,dV + \oint_{\partial V}\rho\mathbf{u}\cdot\mathbf{n}\,dA = 0$. Applying the divergence theorem and requiring the result to hold for every small volume yields the local equation $\partial\rho/\partial t + \nabla\cdot(\rho\mathbf{u}) = 0$, or equivalently $D\rho/Dt + \rho\nabla\cdot\mathbf{u} = 0$ using the material derivative. A fluid is incompressible when $D\rho/Dt = 0$, which forces $\nabla\cdot\mathbf{u} = 0$; in that case density is constant along particle paths and, for a homogeneous fluid, constant everywhere. For steady one-dimensional streamtube flow with uniform sections, integration across the tube gives $\rho A v = \text{constant}$.

## Derivation

Start with the integral balance over an arbitrary fixed volume $V$: the rate of change of mass inside plus net outward mass flux is zero. Applying the divergence theorem to the surface integral gives $\int_V[\partial_t\rho + \nabla\cdot(\rho\mathbf{u})]\,dV = 0$. Since $V$ is arbitrary and the integrand is continuous, the bracket must vanish: $\partial_t\rho + \rho\nabla\cdot\mathbf{u} + \mathbf{u}\cdot\nabla\rho = 0$. Expanding the material derivative $D\rho/Dt = \partial_t\rho + \mathbf{u}\cdot\nabla\rho$ gives $D\rho/Dt = -\rho\nabla\cdot\mathbf{u}$, showing that positive divergence dilutes density. For a circular pipe, $A = \pi d^2/4$, so the ratio $A_1/A_2 = (d_1/d_2)^2$ and $v_2 = v_1(d_1/d_2)^2$ for equal density. For a tank with constant volume, the storage term is $V\,d\rho/dt$ and the flux terms are the mass flow rates.

## Worked example

A pipe contracts from diameter $100\text{ mm}$ to $50\text{ mm}$ and carries water at $2\text{ m/s}$. Find the outlet speed. Then evaluate $\nabla\cdot\mathbf{u}$ for $\mathbf{u} = (0.2x, -0.1y, 0.05z)\text{ m/s}$ and the density growth in a $5\text{ m}^3$ tank receiving $2.0\text{ kg/s}$ and discharging $1.5\text{ kg/s}$.
1. Area ratio: $A_1/A_2 = (100/50)^2 = 4$, so $v_2 = 2 \times 4 = 8.00\text{ m/s}$.
2. Divergence: $\partial_x u + \partial_y v + \partial_z w = 0.2 - 0.1 + 0.05 = 0.15\text{ s}^{-1}$.
3. Tank density rate: $d\rho/dt = (2.0 - 1.5)/5 = 0.100\text{ kg/(m}^3\text{s)}$.
The pipe relation uses incompressible flow; the divergence calculation shows the three-dimensional field has nonzero volumetric expansion.

## Counterexample

A gas at low speed can often be treated as incompressible, but a student who applies $A_1v_1 = A_2v_2$ to a supersonic nozzle with large density change gets the wrong exit speed. In a converging-diverging nozzle the density falls with pressure and $\rho A v$ is conserved, not $Av$. The counterexample shows that the incompressible pipe relation is a special case, not a universal continuity statement. Likewise, a velocity field with nonzero divergence cannot describe a constant-density liquid.

## Common mistake

A frequent mistake is to write $\partial\rho/\partial t + \mathbf{u}\cdot\nabla\rho = 0$ and forget the $\rho\nabla\cdot\mathbf{u}$ term. That expression is the material derivative without the expansion term, so it misstates compressible continuity. Another error is to square the diameter ratio instead of the area ratio or to invert the ratio when going from a wide to a narrow section, producing a speed that decreases rather than increases.

## Related concepts

This lesson builds on Reynolds transport theorem and Divergence of a vector field. It provides the foundation for the Cauchy momentum equation, the Euler equations and compressible gas dynamics.
