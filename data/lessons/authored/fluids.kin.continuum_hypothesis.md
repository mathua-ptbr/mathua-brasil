# Continuum hypothesis and Knudsen number

The continuum hypothesis replaces discrete molecules with smooth fields of density, velocity, pressure and temperature. It is justified when the molecular mean free path $\lambda$ is much smaller than the macroscopic length $L$ over which those fields vary. Their ratio, the Knudsen number $Kn = \lambda/L$, decides whether the Navier-Stokes equations describe the gas directly, whether a slip boundary condition is needed or whether molecular kinetic theory must be used.

## Mean free path from kinetic theory

For a dilute gas of spherical molecules with diameter $d$, temperature $T$ and pressure $p$, kinetic theory gives the mean distance travelled between collisions as
$$\lambda = \frac{k_B T}{\sqrt{2}\,\pi d^2 p},$$
where $k_B = 1.380649\times 10^{-23}\text{ J/K}$. The formula assumes isolated binary collisions in a dilute gas with $d \ll \lambda$. It decreases with pressure and increases with temperature. For air at $T = 300\text{ K}$, $p = 100\text{ kPa}$ and $d = 0.30\text{ nm}$, the mean free path is $103.59\text{ nm}$.

## Knudsen number regimes

The dimensionless Knudsen number compares the mean free path to the characteristic body or channel length:
$$Kn = \frac{\lambda}{L}.$$
The continuum regime is usually taken as $Kn < 0.01$, the slip-flow regime covers roughly $0.01 < Kn < 0.1$, the transition regime covers $0.1 < Kn < 10$ and free-molecular flow occurs for $Kn > 10$. For example, a mean free path of $100\text{ nm}$ past a body of length $100\,\mu\text{m}$ gives $Kn = 10^{-3}$, safely inside the continuum regime.

## Continuum breakdown pressure

Inverting the mean-free-path formula gives the pressure at which a chosen Knudsen number is first reached:
$$p = \frac{k_B T}{\sqrt{2}\,\pi d^2\, Kn\, L}.$$
Lowering pressure increases $\lambda$ and eventually drives a gas out of the continuum regime. For air with $d = 0.30\text{ nm}$, $T = 300\text{ K}$, $L = 0.10\text{ m}$ and $Kn = 0.01$, the breakdown pressure is $10.36\text{ Pa}$, about $1.0e-04$ of an atmosphere. The continuum hypothesis therefore fails at very low density even on a laboratory-scale body.

## Definitions and governing equations

The continuum description rests on four fields defined at every point: density $\rho(\mathbf{x},t)$, velocity $\mathbf{u}(\mathbf{x},t)$, pressure $p(\mathbf{x},t)$ and specific internal energy $e(\mathbf{x},t)$. The control volume containing many molecules must satisfy $Kn = \lambda/L \ll 1$, so that averages over molecular collisions vary smoothly in space and time. The Knudsen number is formed from $\lambda = k_B T/(\sqrt{2}\pi d^2 p)$ and $L$ the shortest geometric or flow scale. Continuum flow uses no-slip boundaries; the slip regime adds a velocity jump proportional to $\lambda\,\partial u/\partial n$.

## Derivation

Take a gas in equilibrium at temperature $T$ and pressure $p$. The ideal-gas number density is $n = p/(k_B T)$ and the collision cross-section of spheres of diameter $d$ is $\sigma = \pi d^2$. A molecule moving with relative speed $\sqrt{2}\bar c$ sweeps a cylinder of volume $\sqrt{2}\pi d^2 \bar c\,\Delta t$; dividing by the number of collisions $n\sqrt{2}\pi d^2\bar c\,\Delta t$ gives the mean free path $\lambda = 1/(n\sqrt{2}\pi d^2) = k_B T/(\sqrt{2}\pi d^2 p)$. Dividing $\lambda$ by a body dimension $L$ produces the Knudsen number, and rearranging for $p$ gives the breakdown pressure.

## Worked example

A microchannel carries nitrogen at $T = 300\text{ K}$ and $p = 100\text{ kPa}$, with molecular diameter $d = 0.30\text{ nm}$, through a section of width $L = 10\,\mu\text{m}$. Compute $\lambda$, $Kn$ and the pressure at which $Kn$ reaches 0.01.
1. Mean free path: $\lambda = k_B T/(\sqrt{2}\pi d^2 p) = 103.59\text{ nm}$.
2. Knudsen number: $Kn = \lambda/L = (103.59\times 10^{-9})/(10\times 10^{-6}) = 0.0104$.
3. Breakdown pressure at $Kn = 0.01$: $p = k_B T/(\sqrt{2}\pi d^2 Kn L) = 1035.9\text{ Pa}$.
The result is well above the transition regime at atmospheric pressure for a $10\,\mu\text{m}$ channel, so continuum flow with slip enters the discussion near this pressure.

## Counterexample

Consider a satellite in orbit at $150\text{ km}$ altitude where pressure is about $10^{-4}\text{ Pa}$. For a $1\text{{ m}}$ panel and molecular diameter $0.30\text{{ nm}}$ at $300\text{{ K}}$, the mean free path is of order $40\text{{ m}}$, so $Kn \sim 40$. Applying no-slip Navier-Stokes boundary conditions there would be a counterexample to continuum usage: the gas molecules strike the panel individually and the flow is free molecular, not a smooth viscous boundary layer.

## Common mistake

A common error is to compare mean free path with the molecular size $d$ rather than with the macroscopic flow scale $L$, or to leave $\lambda$ in nanometres and $L$ in micrometres without converting. Both mistakes shift $Kn$ by powers of ten and misclassify the regime. Always form $\lambda/L$ in one consistent length unit.

## Related concepts

This lesson builds on Collision cross section, mean free path and transport and Dimensional analysis and physical scaling. It provides the foundation for Lagrangian and Eulerian flow descriptions and for the Reynolds number and Mach number similarity parameters.
