# Circulation and the Kutta-Joukowski lift theorem

A lifting wing in inviscid flow requires circulation around its section. The Kutta-Joukowski theorem states that the lift per unit span on a two-dimensional body in steady incompressible flow is the product of fluid density, freestream speed and circulation. The circulation is not arbitrary for a real wing with a sharp trailing edge: the Kutta condition selects the value that keeps the flow smooth at that edge, which is how viscosity in a thin boundary layer sets the effective inviscid circulation. Lift therefore emerges from the coupling of circulation, angle of attack and trailing-edge smoothness.

## Kutta-Joukowski lift per unit span

For a two-dimensional lifting body with circulation $\Gamma$ in uniform incompressible flow of speed $U$ and density $\rho$, the lift force per unit span is
$$L' = \rho U \Gamma.$$
With air density $1.2\text{ kg/m}^3$, speed $50\text{ m/s}$ and circulation $20\text{ m}^2/\text{s}$, $L' = 1.2(50)(20) = 1200\text{ N/m}$. The formula is independent of airfoil shape and thickness once circulation is known; it assumes steady two-dimensional incompressible inviscid flow with no shock waves. The sign follows the circulation orientation convention: positive counterclockwise circulation around a body in flow along positive x gives upward lift by the Kutta-Joukowski theorem.

## Kutta condition for a circular cylinder

For potential flow past a circular cylinder of radius $R$ in a uniform stream $U$ at angle of attack $\alpha$, the complex potential includes a vortex term $i\Gamma/(2\pi)\ln z$. The tangential velocity on the surface has stagnation points where the circulation and angle of attack cancel the oncoming flow. The Kutta condition places the rear stagnation point at the trailing point selected by the circle orientation, which yields
$$\Gamma = 4\pi U R\sin\alpha.$$
With $U = 10\text{ m/s}$, $R = 1.0\text{ m}$ and $\alpha = 10^\circ$, $\Gamma = 4\pi(10)(1)(0.1736) = 21.82\text{ m}^2/\text{s}$. At zero incidence the circulation vanishes and stagnation points sit symmetrically at front and rear; increasing incidence moves circulation and lifts the cylinder.

## Thin-airfoil lift and angle of attack

For a thin symmetric airfoil at small angle of attack $\alpha$ in radians, thin-airfoil theory gives lift coefficient $C_L = 2\pi\sin\alpha \approx 2\pi\alpha$, so lift per unit span is
$$L' = \frac{1}{2}\rho U^2 c\, C_L = \pi\rho U^2 c\sin\alpha.$$
With air density $1.2\text{ kg/m}^3$, speed $50\text{ m/s}$, chord $c = 2.0\text{ m}$ and $\alpha = 5^\circ$, $L' = \pi(1.2)(2500)(2.0)(0.08716) = 1643\text{ N/m}$. The lift slope is $2\pi$ per radian relative to chord in this ideal thin-airfoil model, valid at small angles before stall. Real airfoils have camber, finite thickness and viscous stall limits that shift zero-lift angle and reduce maximum lift.

## Definitions and governing equations

The Kutta-Joukowski theorem follows from integrating pressure around a closed contour enclosing a lifting body in steady incompressible potential flow. By Bernoulli, $p = p_\infty + \frac{1}{2}\rho U^2 - \frac{1}{2}\rho|\mathbf{u}|^2$; the net force per span is $\mathbf{L}' = -\oint p\,\mathbf{n}\,ds$. Decomposing the velocity into uniform stream and disturbance potential terms and using the residue theorem for a complex potential with circulation gives $L' = \rho U\Gamma$ perpendicular to the freestream, with drag identically zero. The theorem is a global result about the far-field circulation; it does not by itself determine $\Gamma$ for a given body. For a circular cylinder, the complex potential is $W(z) = U(z + R^2/z) + i(\Gamma/(2\pi))\ln z$; the tangential surface velocity is $v_\theta = -2U\sin\theta - \Gamma/(2\pi R)$ (with sign convention), which has stagnation points where $v_\theta = 0$. Shifting the rear stagnation point by the angle of attack places it at $\theta = \pi + \alpha$ for a cylinder whose incidence is simulated by the Kutta condition, yielding $\Gamma = 4\pi U R\sin\alpha$. For a thin cambered or symmetric airfoil, conformal mapping and thin-airfoil theory distribute bound vorticity along the chord such that the trailing-edge singularity vanishes; the integrated circulation gives $C_L = 2\pi\alpha$ relative to the zero-lift line, and lift per span follows from $L' = \frac{1}{2}\rho U^2 c C_L$.

## Derivation

Apply Bernoulli on a closed contour far from the body where disturbance velocities decay as $1/r$. Let $\phi = Ux + \phi_d$ and write complex velocity $u - iv = U + dW_d/dz$. Pressure is $p_\infty - \rho U u_d - \frac{1}{2}\rho|\mathbf{u}_d|^2$ because the $U^2$ terms cancel. Integrating pressure normal over a large circle, the doubleplet and higher multipole terms vanish by angular integration, while the circulation term $\Gamma/(2\pi r)$ contributes a net force $\rho U\Gamma$ perpendicular to the stream. This proves Kutta-Joukowski without assuming a particular body shape. For the cylinder, setting the tangential surface velocity to zero at the trailing stagnation angle directly solves for $\Gamma$. The Kutta condition is physically imposed by viscosity at a sharp trailing edge: the boundary layer cannot turn around the sharp corner smoothly with infinite velocity, so the circulation adjusts until the rear stagnation point sits at the edge, making the inviscid outer flow compatible with a viscous wake.

## Worked example

Air of density $1.2\text{ kg/m}^3$ flows at $50\text{ m/s}$ past a cylinder of radius $1\text{ m}$ at $10^\circ$ incidence, and past a thin airfoil of chord $2\text{ m}$ at $5^\circ$. Find the lift per unit span in each case and the cylinder circulation.
1. Cylinder circulation: $\Gamma = 4\pi U R\sin\alpha = 4\pi(50)(1)(\sin 10^\circ) = 109.1\text{ m}^2/\text{s}$ for $U = 50\text{ m/s}$; for $U = 10\text{ m/s}$ it is $21.82\text{ m}^2/\text{s}$.
2. Cylinder lift at $U = 50\text{ m/s}$: $L' = \rho U\Gamma = 1.2(50)(109.1) = 6546\text{ N/m}$.
3. Thin airfoil: $L' = \pi\rho U^2 c\sin\alpha = \pi(1.2)(2500)(2)(\sin 5^\circ) = 1643\text{ N/m}$.
The two shapes differ because their circulation formulas differ; Kutta-Joukowski then converts each circulation to lift.

## Counterexample

A student claims that any circulation can be assigned to a sharp-trailing-edge airfoil and Kutta-Joukowski will give the corresponding lift. In inviscid potential flow, arbitrary circulation produces a flow with infinite velocity around the sharp trailing edge, which is physically unacceptable; only the circulation satisfying the Kutta condition removes the trailing-edge singularity. Conversely, for a symmetric airfoil at zero angle of attack, a nonzero circulation would move the rear stagnation point off the trailing edge and again violate smooth trailing flow; the observed zero lift at zero incidence is consistent with zero selected circulation. Ignoring the Kutta condition overpredicts or misplaces lift and gives no way to pick circulation from shape and incidence.

## Common mistake

Treating $\Gamma$ as an independent parameter for a lifting airfoil ignores the Kutta condition that fixes it from geometry and angle of attack. Confusing angle of attack in degrees with radians in $C_L = 2\pi\alpha$ inflates lift by a factor of about $180/\pi \approx 57$. Using dynamic pressure $\frac{1}{2}\rho U^2$ without chord length in $L' = \frac{1}{2}\rho U^2 c C_L$ leaves units of force per length missing. Finally, applying Kutta-Joukowski with compressible supersonic flow without shock corrections gives wrong lift because the incompressible potential assumptions no longer hold.

## Related concepts

This lesson builds on Complex potentials and conformal airfoil mapping and Fluid circulation and Stokes' theorem. It provides the foundation for airfoil design, wing lifting-line theory and the role of the Kutta condition in aerodynamic computation.
