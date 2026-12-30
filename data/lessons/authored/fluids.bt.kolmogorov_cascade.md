# Energy cascade and Kolmogorov scaling

Turbulent kinetic energy is produced by mean shear at large scales and transferred through a cascade of vortex stretching toward smaller scales, where viscosity dissipates it into internal energy. Kolmogorov's 1941 similarity hypotheses state that at sufficiently high Reynolds number small-scale statistics depend only on kinematic viscosity and the mean dissipation rate. Dimensional analysis then fixes the dissipation length, time and velocity scales and predicts the inertial-range energy spectrum. These scaling laws explain why turbulence spans a wide range of scales and why resolving every eddy in direct simulation is expensive.

## Kolmogorov dissipation scales

Kolmogorov's hypotheses imply that the smallest dissipative scales depend only on kinematic viscosity $\nu$ (m²/s) and dissipation rate $\varepsilon$ (m²/s³). Dimensional analysis gives the Kolmogorov length, time and velocity scales
$$\eta = \left(\frac{\nu^3}{\varepsilon}\right)^{1/4},\qquad \tau_\eta = \left(\frac{\nu}{\varepsilon}\right)^{1/2},\qquad u_\eta = (\nu\varepsilon)^{1/4}.$$
For air with $\nu = 15\text{ mm}^2/\text{s} = 15\times10^{-6}\text{ m}^2/\text{s}$ and $\varepsilon = 0.10\text{ m}^2/\text{s}^3$, $\eta = [(15\times10^{-6})^3/0.10]^{1/4} = 0.4286\text{ mm}$. The Reynolds number of the dissipation scales, $u_\eta\eta/\nu$, is order one by construction, which is why viscous and inertial effects balance there.

## Kolmogorov energy spectrum in the inertial range

Between the large energy-containing scales and the dissipative Kolmogorov scale lies an inertial subrange in which energy transfers through eddies without significant production or dissipation. Kolmogorov dimensional analysis gives the energy spectrum
$$E(k) = C_K\,\varepsilon^{2/3}k^{-5/3},$$
with $C_K \approx 1.5$ for three-dimensional turbulence. With $\varepsilon = 0.10\text{ m}^2/\text{ s}^3$ and wavenumber $k = 10\text{ m}^{-1}$, $E(k) = 1.5(0.10)^{2/3}(10)^{-5/3} = 0.00696\text{ m}^3/\text{ s}^2$. The five-thirds power law is the signature of forward energy cascade; a log-log plot of $E(k)$ against $k$ has slope $-5/3$ in the inertial range. The spectrum must be cut off in the dissipation range at $k \sim 1/\eta$, where viscosity removes energy rapidly.

## Kolmogorov velocity and time scales

The small-scale velocity and time follow directly from the same dimensional balance. With the same air properties $\nu = 15\text{ mm}^2/\text{s}$ and $\varepsilon = 0.10\text{ m}^2/\text{s}^3$, the velocity scale is
$$u_\eta = (\nu\varepsilon)^{1/4} = [(15\times10^{-6})(0.10)]^{1/4} = 0.0350\text{ m/s} = 35.00\text{ mm/s},$$
and the time scale is $\tau_\eta = (\nu/\varepsilon)^{1/2} = (1.5\times10^{-4})^{1/2} = 0.0122\text{ s}$. The smallest eddies turn over very rapidly and contain tiny energy because most turbulent kinetic energy resides at large scales. The ratio of large-eddy length $L$ to $\eta$ grows as $Re_L^{3/4}$, so at high Reynolds number direct numerical simulation must resolve an enormous range of scales.

## Definitions and governing equations

Turbulent flow at high Reynolds number contains eddies over a broad range of scales. Kinetic energy enters at the large integral scale $L$ where mean shear drives velocity fluctuations of order $u_L = k^{1/2}$. In the energy cascade, nonlinear vortex stretching transfers energy from large to small scales with a flux $\varepsilon$ (energy per mass per time) that is approximately constant across the inertial range, because dissipation is negligible at large scales and production is negligible at small scales. In statistically steady homogeneous turbulence the mean dissipation rate equals the production rate set by large scales, $\varepsilon \sim u_L^3/L$. At the smallest scales, viscosity $\nu$ must enter to dissipate energy. Kolmogorov's first similarity hypothesis states that at sufficiently high Reynolds number the small-scale statistics are uniquely determined by $\nu$ and $\varepsilon$ and are universal. Dimensional analysis then fixes the only length, time and velocity combinations built from these two quantities: $\eta = (\nu^3/\varepsilon)^{1/4}$, $\tau_\eta = (\nu/\varepsilon)^{1/2}$ and $u_\eta = (\nu\varepsilon)^{1/4}$. The corresponding Reynolds number $u_\eta\eta/\nu = 1$. The second hypothesis states that in the inertial subrange $\eta \ll 1/k \ll L$, the energy spectrum depends only on $\varepsilon$ and $k$; the only dimensionally consistent combination is $E(k) \propto \varepsilon^{2/3}k^{-5/3}$, with a universal Kolmogorov constant $C_K$. The dissipation length relative to integral scale satisfies $L/\eta \sim Re_L^{3/4}$ using $\varepsilon \sim u_L^3/L$ and $Re_L = u_L L/\nu$. Small-scale time $\tau_\eta = \sqrt{\nu/\varepsilon}$ follows from balancing viscous diffusion time $\eta^2/\nu$ with eddy turnover time $\eta/u_\eta$.

## Derivation

Show each scaling by dimensional analysis in mass-length-time units. Viscosity has dimensions $L^2/T$ and dissipation $\varepsilon$ has $L^2/T^3$. Seek length $\eta \propto \nu^a\varepsilon^b$. Length dimensions give $2a+2b = 1$ and time dimensions give $-a-3b = 0$. Solving gives $a=3/4, b=-1/4$, so $\eta = (\nu^3/\varepsilon)^{1/4}$. For time $\tau \propto \nu^c\varepsilon^d$: length $2c+2d=0$ and time $-c-3d=1$, giving $c=1/2, d=-1/2$, so $\tau_\eta = (\nu/\varepsilon)^{1/2}$. For velocity $u = \eta/\tau = (\nu\varepsilon)^{1/4}$. The energy spectrum has dimensions of energy per mass per wavenumber: $L^3/T^2$. With $\varepsilon$ of dimension $L^2/T^3$ and $k$ of dimension $1/L$, the product $\varepsilon^{2/3}k^{-5/3}$ has dimensions $(L^{4/3}/T^2)(L^{5/3}) = L^3/T^2$, matching the spectrum. In the inertial range the only available quantities are $\varepsilon$ and $k$ because neither large-scale forcing nor viscosity affects energy transfer there; the proportionality constant $C_K$ is fixed by experiment and phenomenology to about 1.5. The cascade rate identity $\varepsilon \sim u_L^3/L$ implies $L/\eta \sim (u_L L/\nu)^{3/4} = Re_L^{3/4}$.

## Worked example

Turbulent air has $\nu = 15\text{ mm}^2/\text{ s}$ and dissipation rate $\varepsilon = 0.10\text{ m}^2/\text{ s}^3$. Find the Kolmogorov length scale, velocity scale and energy spectrum at $k = 10\text{ m}^{-1}$.
1. Kolmogorov length: $\eta = ((15\times10^{-6})^3/0.10)^{1/4} = 0.4286\text{ mm}$.
2. Kolmogorov velocity: $u_\eta = ((15\times10^{-6})(0.10))^{1/4} = 0.0350\text{ m/s} = 35.00\text{ mm/s}$.
3. Time scale: $\tau_\eta = ((15\times10^{-6})/0.10)^{1/2} = 0.0122\text{ s}$.
4. Spectrum: $E(10) = 1.5(0.10)^{2/3}(10)^{-5/3} = 0.00696\text{ m}^3/\text{ s}^2$.
The length scale is sub-millimetre while the time scale is milliseconds, showing how small and fast dissipative eddies are compared with laboratory-scale flow.

## Counterexample

A student uses the Kolmogorov five-thirds spectrum to predict the energy spectrum at wavenumbers comparable to the dissipation wavenumber $1/\eta$ and expects the same power law all the way to $k \to \infty$. In reality the spectrum curves downward and falls exponentially in the dissipation range because viscosity drains energy from those modes; the inertial-range power law applies only between $1/L$ and $1/\eta$. Another counterexample is applying homogeneous isotropic Kolmogorov scaling to a wall-bounded flow very close to a wall, where anisotropy, mean shear production and wall blocking dominate and the local equilibrium assumptions fail. The scaling hypotheses require high Reynolds number and scale separation $\eta \ll L$.

## Common mistake

Omitting the fourth root or cubing the wrong quantity in $\eta = (\nu^3/\varepsilon)^{1/4}$ shifts the dissipation scale by large factors. Mixing kinematic viscosity in mm²/s with dissipation rate in m²/s³ without converting to consistent units changes $\eta$ by a factor of $10^{3/4}$. Reading the spectrum slope as $-3/2$ or $-4/3$ instead of $-5/3$ misidentifies the inertial-range scaling. Finally, assuming $\eta$ depends on the large-eddy velocity independently of viscosity contradicts Kolmogorov's first similarity hypothesis; once $\nu$ and $\varepsilon$ are given, $\eta$ is determined.

## Related concepts

This lesson builds on Reynolds decomposition and Reynolds stress and Dimensional analysis and Buckingham Pi theorem. It provides the foundation for turbulence modeling, large-eddy simulation and the Reynolds-number scaling of computational cost.
