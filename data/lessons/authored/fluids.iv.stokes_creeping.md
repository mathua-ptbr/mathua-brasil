# Low-Reynolds Stokes flow and Stokes drag

When the Reynolds number is much less than one, viscous forces dominate inertia and the Navier-Stokes equations reduce to the linear Stokes equations. Creeping flow is reversible in the sense that reversing boundary motion reverses the flow, and geometry determines drag remarkably simply. For a sphere in an unbounded quiescent fluid, Stokes found the drag $F = 6\pi\mu R U$, a foundational result for sedimentation, aerosol transport and microfluidic devices. The creeping-flow assumption fails as Reynolds number approaches order one, when wake inertia and nonlinear terms become significant.

## Stokes drag on a sphere

A rigid sphere of radius $R$ translating at speed $U$ through an unbounded quiescent Newtonian fluid of viscosity $\mu$ in the creeping-flow limit experiences drag
$$F = 6\pi\mu R U.$$
With viscosity $\mu = 10\text{ mPa s} = 10^{-2}\text{ Pa s}$, radius $R = 1\text{ mm} = 10^{-3}\text{ m}$ and speed $U = 1\text{ mm/s} = 10^{-3}\text{ m/s}$, $F = 6\pi(10^{-2})(10^{-3})(10^{-3}) = 1.885\times10^{-7}\text{ N} = 188.50\text{ nN}$. The drag is proportional to viscosity, radius and speed, not to speed squared; this linearity is the hallmark of creeping flow and means energy dissipation per distance is $F$.

## Terminal settling velocity

A small sphere of density excess $\Delta\rho = \rho_p - \rho_f$ settling in creeping flow reaches terminal speed when buoyant weight balances Stokes drag:
$$\frac{4}{3}\pi R^3\Delta\rho g = 6\pi\mu R U_t \quad\Rightarrow\quad U_t = \frac{2R^2\Delta\rho g}{9\mu}.$$
With radius $R = 0.10\text{ mm}$, density excess $1000\text{ kg/m}^3$ and viscosity $10\text{ mPa s}$, $U_t = 2(1.0\times10^{-4})^2(1000)(9.81)/[9(0.010)] = 2.18\times10^{-3}\text{ m/s} = 2.18\text{ mm/s}$. Settling speed scales with radius squared, so doubling particle size quadruples terminal speed in the Stokes regime. The result assumes the particle is isolated, spherical and small enough that the particle Reynolds number remains well below one.

## Creeping flow around a sphere

In Stokes flow past a sphere of radius $R$ held fixed in a uniform stream $U$ along the axis, the radial velocity component is
$$u_r(r,\theta) = U\cos\theta\left(1 - \frac{3R}{2r} + \frac{R^3}{2r^3}\right).$$
For $U = 10\text{ mm/s}$, $R = 1\text{ mm}$, $r = 2\text{ mm}$ and $\theta = 60^\circ$, $R/r = 0.5$ and the bracket is $1 - 0.75 + 0.0625 = 0.3125$. Thus $u_r = 10(0.5)(0.3125) = 1.56\text{ mm/s}$. At the sphere surface $r = R$ the bracket vanishes for all angles, satisfying no penetration; far away $r\to\infty$ the bracket tends to one and the flow recovers the uniform stream. The tangential component vanishes at the surface too, enforcing no-slip in the full Stokes solution.

## Definitions and governing equations

For steady incompressible flow of a Newtonian fluid with constant density and viscosity, the Navier-Stokes momentum equation is $\rho(\mathbf{u}\cdot\nabla)\mathbf{u} = -\nabla p + \mu\nabla^2\mathbf{u}$. Non-dimensionalising with velocity scale $U$ and length scale $L$ shows that the ratio of inertial to viscous terms is the Reynolds number $Re = \rho U L/\mu$. When $Re \ll 1$, neglect of the inertial term is asymptotically justified and the Stokes equations $0 = -\nabla p + \mu\nabla^2\mathbf{u}$ with $\nabla\cdot\mathbf{u} = 0$ govern the flow. Taking the divergence of the Stokes equation gives $\nabla^2 p = 0$, so pressure is harmonic; the velocity field satisfies the biharmonic equation. Because the equations are linear and reversible, Stokes flow has no wake asymmetry in the streamline topology for an isolated body in an unbounded fluid (though streamline arrows reverse). Solving the biharmonic stream function for a sphere in uniform flow with no-slip and far-field conditions yields the velocity field beginning with $u_r = U\cos\theta(1 - 3R/(2r) + R^3/(2r^3))$ and drag $F = 6\pi\mu R U$. Integrating stress over the sphere surface gives one-third of the drag from pressure and two-thirds from viscous shear stress. For terminal settling, balance the submerged weight $(4/3)\pi R^3\Delta\rho g$ against this drag and solve for $U_t$.

## Derivation

Introduce the stream function in spherical polar coordinates and seek a solution of the biharmonic equation with a uniform stream at infinity, no slip and no penetration at $r = R$. The radial velocity forms from the stream function as $u_r = (1/(r^2\sin\theta))\partial\psi/\partial\theta$, which gives the fall-off terms $1/r$ and $1/r^3$ once the no-slip condition is imposed. Substituting the velocity field into the Newtonian stress tensor and integrating traction over the sphere yields $F = 6\pi\mu R U$; a scaling check shows $\mu$ has units Pa s = kg/(m s), times $R$ in m and $U$ in m/s gives kg m/s² = N. For settling, the net downward force on a sphere of density $\rho_p$ in fluid density $\rho_f$ is weight minus buoyancy $(4/3)\pi R^3(\rho_p - \rho_f)g$. At terminal speed the acceleration vanishes and drag equals this net force. Equating $6\pi\mu R U_t$ to $(4/3)\pi R^3\Delta\rho g$ cancels $\pi$ and one $R$, leaving $U_t = 2R^2\Delta\rho g/(9\mu)$.

## Worked example

A sphere of radius $1\text{ mm}$ moves at $1\text{ mm/s}$ through a fluid with viscosity $10\text{ mPa s}$. Find its Stokes drag. A sphere of radius $0.10\text{ mm}$ has density excess $1000\text{ kg/m}^3$ in a fluid of viscosity $10\text{ mPa s}$; find its terminal settling speed. For $U = 10\text{ mm/s}$, $R = 1\text{ mm}$, find the radial velocity at $r = 2\text{ mm}$ and $\theta = 60^\circ$.
1. Drag: $F = 6\pi(0.010)(0.001)(0.001) = 1.885\times10^{-7}\text{ N} = 188.50\text{ nN}$.
2. Terminal speed: $U_t = 2(1.0\times10^{-4})^2(1000)(9.81)/(9\times0.010) = 2.18\text{ mm/s}$ (when radius is $0.10\text{ mm}$).
3. Stokes sphere radial velocity: $R/r = 0.5$, bracket $= 1 - 0.75 + 0.0625 = 0.3125$, $u_r = 10(0.5)(0.3125) = 1.56\text{ mm/s}$.
For Step 2, $U_t = 2.18\text{ mm/s}$ assumes the particle Reynolds number $Re = \rho U (2R)/\mu \ll 1$; with water-like density it is order $10^{-1}$ or smaller for this micrometre scale.

## Counterexample

A student applies Stokes drag to a $5\text{ mm}$ gravel grain falling at $1\text{ m/s}$ in water and predicts a drag of $6\pi(10^{-3})(0.005)(1) \approx 9.4\times10^{-5}\text{ N}$, whereas the measured drag is much larger. The particle Reynolds number $\rho U(2R)/\mu \approx 1000(1)(0.01)/0.001 = 10^4$, so inertia dominates and the flow separates into a turbulent wake; Stokes drag is invalid and form drag scaling with $\rho U^2 R^2$ applies instead. Another counterexample is a sphere near a wall or another sphere: hydrodynamic interactions increase drag above the isolated-sphere value because no-slip boundaries and narrow gaps add viscous resistance. The unbounded isolated-sphere assumption is essential.

## Common mistake

Using the diameter where Stokes drag requires radius doubles or halves the force depending on the substitution; in $6\pi\mu R U$, $R$ is radius and $U$ is relative speed. Confusing dynamic viscosity in mPa s with Pa s misses a factor of one thousand. In settling, reversing the density excess or forgetting buoyancy and using the particle density instead of the density difference gives wrong terminal speed when fluid density is not negligible. Finally, extending Stokes flow to finite Reynolds number without correction factors ignores the $O(Re)$ inertial drag increase.

## Related concepts

This lesson builds on Navier-Stokes equations for Newtonian fluids and Vorticity transport, stretching and viscous diffusion. It provides the foundation for microhydrodynamics, sedimentation, Brownian particle transport and lubrication approximations.
