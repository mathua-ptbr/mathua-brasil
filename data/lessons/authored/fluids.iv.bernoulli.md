# Bernoulli's equation along streamlines

For steady incompressible inviscid flow with conservative body forces, the Euler equation integrates along a streamline to Bernoulli's equation: pressure energy, kinetic energy and gravitational potential energy per unit volume sum to a constant. The restriction to a single streamline matters when the flow is rotational, because the constant can differ between streamlines. Bernoulli's equation explains Venturi pressure drops, Torricelli efflux and Pitot probes, and it sets the energy budget that viscous losses reduce.

## Bernoulli's equation between two stations

Along a streamline in steady incompressible inviscid flow,
$$p_1 + \frac{1}{2}\rho v_1^2 + \rho g z_1 = p_2 + \frac{1}{2}\rho v_2^2 + \rho g z_2.$$
Solving for downstream pressure gives $p_2 = p_1 + \frac{1}{2}\rho(v_1^2 - v_2^2) - \rho g(z_2 - z_1)$. With water density $1000\text{ kg/m}^3$, $p_1 = 300\text{ kPa}$, $v_1 = 2\text{ m/s}$, $v_2 = 6\text{ m/s}$ and $z_2 - z_1 = 5\text{ m}$, $p_2 = 300 + (500(4-36) - 1000(9.81)(5))/1000 = 300 - 16 - 49.05 = 234.95\text{ kPa}$. Faster flow and higher elevation both reduce pressure.

## Torricelli efflux speed and discharge

For a large tank with free surface at height $h$ above a small orifice, Bernoulli between the surface and the jet gives efflux speed $v = \sqrt{2gh}$. Including a discharge coefficient $C_d$ to account for vena contracta and viscous losses, the flow rate is $Q = C_d A\sqrt{2gh}$ with $A = \pi d^2/4$. With orifice diameter $d = 10\text{ cm} = 0.10\text{ m}$, depth $h = 2.0\text{ m}$ and $C_d = 0.60$, $A = 7.854\times10^{-3}\text{ m}^2$, $\sqrt{2gh} = 6.264\text{ m/s}$ and
$$Q = 0.60(7.854\times10^{-3})(6.264) = 2.95\times10^{-2}\text{ m}^3/\text{s} = 29.52\text{ L/s}.$$
The tank is assumed large so surface velocity is negligible and pressure at both free surfaces is atmospheric.

## Venturi meter flow rate

A Venturi meter narrows a pipe from inlet diameter $d_1$ to throat diameter $d_2$. Bernoulli between inlet and throat plus continuity gives the ideal volumetric flow rate
$$Q = A_2\sqrt{\frac{2\Delta p}{\rho(1-(A_2/A_1)^2)}},\qquad A_i = \frac{\pi d_i^2}{4}.$$
With $d_1 = 100\text{ mm}$, $d_2 = 50\text{ mm}$, $\Delta p = 20\text{ kPa}$ and water density $1000\text{ kg/m}^3$, the area ratio is $A_2/A_1 = (50/100)^2 = 0.25$ and $A_2 = 1.963\times10^{-3}\text{ m}^2$. The ideal flow rate is $12.83\text{ L/s}$. A real meter applies a discharge coefficient below one because of viscous losses and non-uniform profiles.

## Definitions and governing equations

For steady inviscid flow with conservative body force per mass $\mathbf{b} = -\nabla\Phi_g$, the Euler equation along a streamline is $\rho u\,du/ds = -dp/ds - \rho g\,dz/ds$. Dividing by $\rho$ and integrating along the streamline for constant density gives $\frac{1}{2}u^2 + p/\rho + gz = \text{constant}$ on that streamline. Multiplying by $\rho$ gives the familiar pressure form. The equation requires steady flow, incompressibility, inviscid behavior, conservative body forces and integration along a streamline. In irrotational flow the Bernoulli constant is uniform throughout the entire flow field, which makes it possible to relate conditions at different streamlines. For a large open tank with quiescent surface at height $h$ above an orifice, the surface has $v \approx 0$, $p = p_{\mathrm{atm}}$ and elevation $z = h$, while the jet exits at $z = 0$ where pressure equals atmosphere outside the jet; cancellation gives $\frac{1}{2}v^2 = gh$, hence $v = \sqrt{2gh}$. For a Venturi, applying Bernoulli between inlet and throat and substituting continuity $A_1v_1 = A_2v_2$ eliminates the inlet velocity and gives the square-root formula for $Q$.

## Derivation

Differentiate Bernoulli along the streamline: $\rho u\,du/ds + dp/ds + \rho g\,dz/ds = 0$. Comparing with the tangential Euler equation along a streamline, $\rho u\,du/ds = -dp/ds - \rho g\,dz/ds$, shows the left side is identically zero, so the sum is constant. For Torricelli flow, take station 1 at the free surface and station 2 at the orifice exit. With $v_1 \approx 0$, $p_1 = p_2 = p_{\mathrm{atm}}$ and $z_1 - z_2 = h$, the equation reduces to $\rho gh = \frac{1}{2}\rho v_2^2$, giving $v_2 = \sqrt{2gh}$. Multiply by area $A = \pi d^2/4$ and discharge coefficient $C_d$ to account for contracted jet area and losses. For a Venturi, write $p_1 - p_2 = \frac{1}{2}\rho(v_2^2 - v_1^2)$ and use $v_1 = (A_2/A_1)v_2$; factoring $v_2^2[1 - (A_2/A_1)^2]$ and solving gives the stated $Q = A_2v_2$.

## Worked example

Water of density $1000\text{ kg/m}^3$ flows along a streamline from $300\text{ kPa}$ at $2\text{ m/s}$ to $6\text{ m/s}$ and $5\text{ m}$ higher. Find downstream pressure, then find Torricelli flow from a $10\text{ cm}$ orifice at $2\text{ m}$ depth with $C_d = 0.60$, and Venturi flow for $d_1 = 100\text{ mm}$, $d_2 = 50\text{ mm}$ and $\Delta p = 20\text{ kPa}$.
1. Downstream pressure: $p_2 = 300 + [500(4-36) - 1000(9.81)(5)]/1000 = 234.95\text{ kPa}$.
2. Orifice area: $A = \pi(0.10)^2/4 = 7.854\times10^{-3}\text{ m}^2$; jet speed $\sqrt{2(9.81)(2)} = 6.264\text{ m/s}$.
3. Orifice flow: $Q = 0.60 A (6.264) = 2.952\times10^{-2}\text{ m}^3/\text{s} = 29.52\text{ L/s}$.
4. Venturi: area ratio 0.25, $A_2 = 1.963\times10^{-3}\text{ m}^2$; $Q = A_2\sqrt{2(20000)/(1000(1-0.25^2))} = 28.72\text{ L/s}$.
All calculations assume uniform profiles and no viscous losses except the stated discharge coefficient.

## Counterexample

A student applies a single Bernoulli constant across the entire cross-section of a pipe with fully developed rotational flow and a non-uniform velocity profile, predicting a pressure distribution that contradicts the measured wall pressure. In rotational flow the Bernoulli constant varies across streamlines, so comparing far-apart streamlines with one constant is invalid. Another counterexample is applying Bernoulli across a hydraulic jump or sudden expansion: mechanical energy is dissipated in turbulence and the ideal relation overpredicts downstream pressure. The equation describes reversible streamline mechanics, not lossy internal flows.

## Common mistake

Forgetting that Bernoulli's constant is constant along a streamline rather than between arbitrary points in rotational flow leads to wrong cross-stream comparisons. Mixing gauge and absolute pressures or omitting the density factor in the dynamic term causes unit inconsistency: $\frac{1}{2}\rho v^2$ has units of pressure, while $\frac{1}{2}v^2$ does not. In Venturi formulas, using diameter ratio instead of area ratio in $(A_2/A_1)^2$ gives the wrong denominator, and dropping the square root loses the quadratic velocity-pressure coupling.

## Related concepts

This lesson builds on Euler equations and Continuity equation for mass conservation. It provides the foundation for potential flow, the Kutta-Joukowski lift theorem and flow-measurement devices.
