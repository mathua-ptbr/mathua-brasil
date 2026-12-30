# Reynolds decomposition and Reynolds stress

Turbulent flow is unsteady and three-dimensional even in a statistically steady mean sense. Reynolds decomposition splits instantaneous velocity and pressure into a time or ensemble mean and a fluctuating part. Averaging the Navier-Stokes equations yields the Reynolds-averaged equations, in which fluctuating velocity correlations appear as Reynolds stresses that transport mean momentum. Turbulence intensity, Reynolds shear stress and turbulent kinetic energy are the primary single-point statistics used to characterise turbulence and close turbulence models.

## Reynolds decomposition and turbulence intensity

Reynolds decomposition writes the instantaneous velocity as $u = \bar u + u'$ with $\overline{u'} = 0$. The root-mean-square fluctuation is $u_{\mathrm{rms}} = \sqrt{\overline{u'^2}}$ and turbulence intensity is $Tu = 100\,u_{\mathrm{rms}}/U$ in percent. Equivalently, $u_{\mathrm{rms}} = U\,Tu/100$. With mean speed $U = 10\text{ m/s}$ and turbulence intensity $Tu = 5.0\%$, $u_{\mathrm{rms}} = 10(5.0/100) = 0.50\text{ m/s}$. For a single velocity component a sinusoidal fluctuation $u' = \hat u\sin(\omega t)$ has rms $\hat u/\sqrt{2}$, not its peak amplitude, because most of the time the fluctuation is smaller than its maximum.

## Reynolds shear stress from velocity covariance

Averaging the momentum equation produces the Reynolds stress tensor $\tau_{ij}^{\mathrm{turb}} = -\rho\overline{u'_i u'_j}$. Off-diagonal components represent turbulent momentum transport; for x-y shear the magnitude is $\rho|\overline{u'v'}|$. The covariance can be written $\overline{u'v'} = R_{uv}u_{\mathrm{rms}}v_{\mathrm{rms}}$, where $R_{uv}$ is the correlation coefficient between $-1$ and 1. With density $\rho = 1.2\text{ kg/m}^3$, $u_{\mathrm{rms}} = 0.50\text{ m/s}$, $v_{\mathrm{rms}} = 0.30\text{ m/s}$ and $R_{uv} = 0.40$, the Reynolds shear stress magnitude is
$$\rho R_{uv}u_{\mathrm{rms}}v_{\mathrm{rms}} = 1.2(0.40)(0.50)(0.30) = 0.072\text{ Pa}.$$
In a boundary layer the sign of $-\rho\overline{u'v'}$ provides the apparent shear stress that balances mean momentum and increases wall drag.

## Turbulent kinetic energy per unit mass

Turbulent kinetic energy per unit mass is half the sum of mean-square velocity fluctuations:
$$k = \frac{1}{2}\left(\overline{u'^2} + \overline{v'^2} + \overline{w'^2}\right).$$
With component rms values $0.50\text{ m/s}$, $0.30\text{ m/s}$ and $0.20\text{ m/s}$, $k = \frac{1}{2}(0.25 + 0.09 + 0.04) = 0.190\text{ m}^2/\text{s}^2$. This is the mean kinetic energy per mass contained in turbulent fluctuations; it is dissipated into internal energy by viscosity at the Kolmogorov scale and produced by mean shear. The common measure $k^{1/2}/U$ is an alternative turbulence intensity that includes all three components, whereas the one-component turbulence intensity uses only one rms component. Anisotropic turbulence has unequal rms components; in a boundary layer the streamwise fluctuation is typically largest and the wall-normal fluctuation smallest.

## Definitions and governing equations

Let instantaneous velocity be $\mathbf{u}(\mathbf{x},t) = \bar{\mathbf{u}}(\mathbf{x}) + \mathbf{u}'(\mathbf{x},t)$ and pressure $p = \bar p + p'$, where the overbar denotes a time average at fixed point in statistically stationary flow. Averaging the incompressible continuity equation gives $\nabla\cdot\bar{\mathbf{u}} = 0$ and $\nabla\cdot\mathbf{u}' = 0$. Averaging the nonlinear convective term gives $\overline{u_j\partial_j u_i} = \bar u_j\partial_j\bar u_i + \partial_j\overline{u'_i u'_j}$ because the cross terms $\overline{\bar u_j u'_i}$ and $\overline{u'_j \bar u_i}$ vanish and $\overline{u'_j\partial_j u'_i} = \partial_j\overline{u'_i u'_j}$ by the product rule plus continuity. The Reynolds-averaged Navier-Stokes momentum equation therefore reads $\rho\bar u_j\partial_j\bar u_i = -\partial_i\bar p + \mu\nabla^2\bar u_i + \rho\partial_j(-\overline{u'_i u'_j}) + f_i$. The tensor $-\rho\overline{u'_i u'_j}$ is the Reynolds stress, symmetric with three normal stresses and three shear stresses. The trace half-sum times density gives turbulent kinetic energy per volume $\rho k$. Reynolds stresses are not material properties; they depend on flow history, geometry and distance from walls and must be modelled or measured. Kinematic viscosity dissipates fluctuation energy into heat, while mean shear produces it through $\rho\overline{u'_i u'_j}\partial_j\bar u_i$.

## Derivation

Take the Navier-Stokes equation and split each primitive variable into mean plus fluctuation. The time average of a linear term is the mean of the mean term because $\overline{u'} = 0$. The product term $u_j\partial_j u_i$ expands to $(\bar u_j + u'_j)\partial_j(\bar u_i + u'_i) = \bar u_j\partial_j\bar u_i + \bar u_j\partial_j u'_i + u'_j\partial_j\bar u_i + u'_j\partial_j u'_i$. Averaging kills the two linear cross terms. For the quadratic term use $u'_j\partial_j u'_i = \partial_j(u'_j u'_i) - u'_i\partial_j u'_j$; the second piece vanishes by fluctuating continuity. Hence the average is $\partial_j\overline{u'_i u'_j}$. Moving it to the right side of the momentum equation gives a stress-like term $-\rho\overline{u'_i u'_j}$ that appears with a positive divergence sign like viscous stress. For a single component, $u_{\mathrm{rms}}^2 = \overline{u'^2}$, and if $\overline{u'v'} = R_{uv}u_{\mathrm{rms}}v_{\mathrm{rms}}$ with $|R_{uv}| \le 1$ by the Cauchy-Schwarz inequality, the shear stress magnitude follows. Turbulent kinetic energy is the sum of the three normal Reynolds stresses divided by $2\rho$.

## Worked example

A turbulent airflow has density $1.2\text{ kg/m}^3$, mean speed $10\text{ m/s}$ and turbulence intensity $5.0\%$. Its rms components are $0.50\text{ m/s}$, $0.30\text{ m/s}$ and $0.20\text{ m/s}$, with $u'v'$ correlation coefficient 0.40. Find one-component turbulence intensity rms, Reynolds shear stress magnitude and turbulent kinetic energy per unit mass.
1. Velocity fluctuation: $u_{\mathrm{rms}} = 10(5.0/100) = 0.50\text{ m/s}$.
2. Reynolds shear stress: $\rho R_{uv}u_{\mathrm{rms}}v_{\mathrm{rms}} = 1.2(0.40)(0.50)(0.30) = 0.072\text{ Pa}$.
3. Turbulent kinetic energy: $k = \frac{1}{2}(0.50^2 + 0.30^2 + 0.20^2) = 0.190\text{ m}^2/\text{s}^2$.
The small-scale dissipation rate balancing this energy production is set by large eddies and the energy cascade.

## Counterexample

A student treats turbulence intensity as the peak amplitude of a sinusoidal fluctuation. For a fluctuation $u' = 0.50\sin(\omega t)\text{ m/s}$, the rms is $0.50/\sqrt{2} = 0.354\text{ m/s}$, not 0.50, so using peak amplitude overstates intensity by 41 percent. Another counterexample is assuming Reynolds shear stress is zero whenever mean velocity gradient is nonzero but the flow is laminar; turbulence models must not be applied indiscriminately. Conversely, in isotropic turbulence the normal Reynolds stresses are equal and all shear components vanish, but turbulent kinetic energy is still nonzero; a student who equates the full Reynolds stress tensor with zero when $\overline{u'v'} = 0$ misses the normal stresses entirely.

## Common mistake

Omitting density in $\tau_{ij} = -\rho\overline{u'_i u'_j}$ gives kinematic Reynolds stress in m²/s² instead of stress in Pa. Averaging a product as the product of averages, $\overline{u'v'} = \overline{u'}\overline{v'} = 0$, wrongly eliminates the entire Reynolds stress and all turbulent momentum transport. Using one rms component as the total turbulence intensity or double-counting components in $k$ distorts energy estimates. Finally, confusing the correlation coefficient $R_{uv}$ with the Reynolds stress itself misses the rms normalization.

## Related concepts

This lesson builds on Navier-Stokes equations for Newtonian fluids and Covariance and correlation. It provides the foundation for turbulence modeling, the energy cascade and Kolmogorov microscale scaling.
