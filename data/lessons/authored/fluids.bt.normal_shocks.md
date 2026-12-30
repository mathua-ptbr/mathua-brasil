# Rankine-Hugoniot jump relations and normal shocks

A normal shock is a thin discontinuity across which a supersonic flow decelerates to subsonic flow with abrupt increases in pressure, density and temperature. Conservation of mass, momentum and energy across the shock yields the Rankine-Hugoniot jump relations, which determine downstream states from upstream Mach number and gas properties. The second law of thermodynamics requires entropy to increase across a shock, which selects compression shocks with upstream Mach number above one and forbids expansion shocks. Shock thickness is of order molecular mean free path, so the discontinuity is a useful continuum approximation for larger-scale flow.

## Downstream Mach number across a normal shock

For a calorically perfect gas with ratio of specific heats $\gamma$, the downstream Mach number $M_2$ behind a normal shock is related to upstream $M_1 > 1$ by
$$M_2^2 = \frac{1 + \frac{\gamma-1}{2}M_1^2}{\gamma M_1^2 - \frac{\gamma-1}{2}}.$$
With $\gamma = 1.4$ and $M_1 = 2.00$, the numerator is $1 + 0.2(4) = 1.8$ and the denominator is $1.4(4) - 0.2 = 5.4$, so $M_2^2 = 0.3333$ and $M_2 = 0.577$. The downstream flow is always subsonic for a finite upstream Mach number; as $M_1 \to \infty$, $M_2 \to \sqrt{(\gamma-1)/(2\gamma)}$, about 0.378 for air. As $M_1 \to 1$, $M_2 \to 1$ and the shock becomes a weak acoustic wave.

## Rankine-Hugoniot pressure ratio

The pressure ratio across a normal shock is
$$\frac{p_2}{p_1} = 1 + \frac{2\gamma}{\gamma+1}(M_1^2 - 1).$$
For $\gamma = 1.4$, $M_1 = 2.00$ and upstream pressure $p_1 = 100\text{ kPa}$, the coefficient is $2.8/2.4 = 1.1667$ and $M_1^2 - 1 = 3$, so $p_2/p_1 = 1 + 3.5 = 4.5$ and $p_2 = 450.0\text{ kPa}$. Pressure rises across the shock in proportion to upstream dynamic pressure. The corresponding density ratio is
$$\frac{\rho_2}{\rho_1} = \frac{(\gamma+1)M_1^2}{(\gamma-1)M_1^2 + 2},$$
which approaches $(\gamma+1)/(\gamma-1) = 6$ for air as $M_1 \to \infty$; density compression is bounded even as pressure and temperature keep rising.

## Normal shock entropy rise

Across an adiabatic normal shock the stagnation temperature is constant, but entropy increases because pressure and density jump irreversibly. With ideal-gas relations, $c_p = \gamma R/(\gamma-1)$, pressure ratio $r_p$ and density ratio $r_\rho$ give temperature ratio $r_T = r_p/r_\rho$, and
$$\Delta s = c_p\ln r_T - R\ln r_p.$$
For air with $\gamma = 1.4$, $R = 287\text{ J/(kg K)}$ and $M_1 = 2.00$, $r_p = 4.5$, $r_\rho = (2.4)(4)/(0.4(4)+2) = 9.6/3.6 = 2.667$, $r_T = 1.6875$, and $\Delta s = 1004.5\ln(1.6875) - 287\ln(4.5) = 93.9\text{ J/(kg K)}$. The entropy rise is positive for $M_1 > 1$ and vanishes at $M_1 = 1$; an expansion shock with $M_1 < 1$ would give negative entropy production and is thermodynamically forbidden.

## Definitions and governing equations

Consider a steady one-dimensional normal shock in a calorically perfect ideal gas. Let state 1 be upstream and state 2 downstream in a frame moving with the shock. Conservation of mass gives $\rho_1 u_1 = \rho_2 u_2 = \dot m/A$. Conservation of momentum in the shock frame gives $p_1 + \rho_1 u_1^2 = p_2 + \rho_2 u_2^2$. Conservation of energy for adiabatic flow with no work gives $h_1 + \frac{1}{2}u_1^2 = h_2 + \frac{1}{2}u_2^2$, which with $h = c_p T$ says stagnation temperature is constant. These three jump conditions, together with the ideal-gas equation of state and constant $\gamma$, determine all downstream properties as functions of upstream state and normal velocity. Solving algebraically in terms of upstream Mach $M_1 = u_1/\sqrt{\gamma R T_1}$ yields the standard normal-shock relations for $M_2^2$, $p_2/p_1$ and $\rho_2/\rho_1$ quoted above. Temperature ratio follows from the ideal gas law $T_2/T_1 = (p_2/p_1)/(\rho_2/\rho_1)$. Entropy change follows from the Gibbs relation for an ideal gas $ds = c_p\,dT/T - R\,dp/p$, integrated from state 1 to state 2 as $\Delta s = c_p\ln(T_2/T_1) - R\ln(p_2/p_1)$. Substituting the jump formulas shows $\Delta s > 0$ exactly when $M_1 > 1$, so the second law selects compression shocks. The shock thickness is set by viscosity and heat conduction in the Navier-Stokes equations and is of order the molecular mean free path, small enough that the jump idealization is excellent for macro-scale aerodynamics.

## Derivation

Work in the shock-fixed frame. Continuity gives $u_2 = u_1/\rho_r$ where $\rho_r = \rho_2/\rho_1$. Momentum gives $p_2 - p_1 = \rho_1 u_1^2(1 - 1/\rho_r)$. Energy and ideal-gas enthalpy yield the Hugoniot relation between pressure and density ratios: $\frac{p_2}{p_1} = \frac{(\gamma+1)\rho_r - (\gamma-1)}{(\gamma+1) - (\gamma-1)\rho_r}$. Combining with the momentum equation and writing $u_1^2 = M_1^2\gamma p_1/\rho_1$ produces the pressure ratio $p_2/p_1 = 1 + 2\gamma(M_1^2-1)/(\gamma+1)$ and density ratio $\rho_2/\rho_1 = (\gamma+1)M_1^2/[(\gamma-1)M_1^2+2]$. The downstream Mach number follows from $M_2^2 = u_2^2/(\gamma p_2/\rho_2)$; substituting the density and pressure ratios simplifies to the stated formula. For $\gamma = 1.4, M_1 = 2$: $p_r = 4.5$, $\rho_r = 2.6667$, $T_r = 1.6875$, and with $c_p = 1.4(287)/0.4 = 1004.5\text{ J/(kg K)}$, $\Delta s = 1004.5\ln 1.6875 - 287\ln 4.5 = 93.9\text{ J/(kg K)}$.

## Worked example

Air with $\gamma = 1.4$ and $R = 287\text{ J/(kg K)}$ passes through a normal shock at $M_1 = 2.00$ with upstream pressure $100\text{ kPa}$. Find downstream Mach number, pressure and entropy rise.
1. Downstream Mach: $M_2^2 = (1 + 0.2(4))/(1.4(4) - 0.2) = 1.8/5.4 = 0.3333$, so $M_2 = 0.577$.
2. Pressure ratio: $p_2/p_1 = 1 + (2.8/2.4)(4-1) = 1 + 3.5 = 4.5$, so $p_2 = 450.0\text{ kPa}$.
3. Density ratio: $\rho_2/\rho_1 = (2.4)(4)/(0.4(4)+2) = 9.6/3.6 = 2.667$.
4. Temperature ratio: $T_2/T_1 = 4.5/2.667 = 1.6875$.
5. Entropy rise: $\Delta s = 1004.5\ln(1.6875) - 287\ln(4.5) = 93.9\text{ J/(kg K)}$.
Positive entropy rise in Step 5 confirms the shock is physically admissible.

## Counterexample

A student sets $M_1 = 0.5$ in the normal shock jump formulas and obtains a downstream Mach number greater than one with pressure ratio less than one and a negative entropy rise. That solution violates the second law because entropy cannot decrease in an adiabatic shock; it represents an impossible expansion shock. Only compression shocks with $M_1 > 1$ satisfy the entropy inequality. Another counterexample is assuming stagnation pressure is constant across a shock because the flow is adiabatic; stagnation temperature is constant, but viscous and thermal irreversibility inside the shock reduce stagnation pressure, and ignoring that loss mispredicts inlet recovery.

## Common mistake

Plugging $M_1 < 1$ into the formulas without checking entropy or pressure rise produces nonphysical expansion shocks. Mixing stagnation and static temperatures in the Mach definition or using degrees Celsius corrupts every ratio. Using the ratio of specific heats $\gamma$ in both the numerator and denominator without tracking whether the formula already assumes calorically perfect gas can lead to double counting. In entropy calculations, using $R$ for air as 287 kJ/(kg K) instead of J/(kg K) shifts entropy by a factor of one thousand. Finally, forgetting that $M_1$ is upstream normal Mach relative to the shock matters in oblique shocks where only the normal component enters normal-shock relations.

## Related concepts

This lesson builds on Compressible gas dynamics and sound speed and The second law of thermodynamics. It provides the foundation for supersonic inlet design, nozzle flow with shocks and compressible aerodynamic drag.
