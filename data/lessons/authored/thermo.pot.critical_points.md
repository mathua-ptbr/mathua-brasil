# Phase diagrams, critical points and Maxwell construction

Follow a liquid-vapor boiling curve upward in temperature and pressure and it does not continue forever: at the **critical point** $(T_c, P_c, v_c)$, the density gap between liquid and vapor shrinks to zero, latent heat vanishes and the two phases merge into a single supercritical fluid. Below $T_c$, mean-field equations like van der Waals develop an unphysical S-shaped loop that violates mechanical stability; replacing that loop with a flat horizontal tie line via the **Maxwell equal-area construction** restores exact chemical-potential equality.

## Van der Waals critical constants T_c, P_c and v_c

At the critical isotherm $T = T_c$, the liquid and vapor extrema coalesce into a horizontal inflection point defined by $(\partial P/\partial v)_T = 0$ and $(\partial^2 P/\partial v^2)_T = 0$. Solving these for $P = RT/(v - b) - a/v^2$ yields
$$v_c = 3b, \qquad T_c = \frac{8a}{27Rb}, \qquad P_c = \frac{a}{27b^2}.$$

## Critical compressibility factor and law of corresponding states

Combining the critical constants eliminates $a$ and $b$ completely, giving the dimensionless universal van der Waals **critical compressibility factor**:
$$Z_c = \frac{P_c v_c}{R T_c} = \frac{3}{8} = 0.375.$$
Defining reduced coordinates $P_r = P/P_c$, $v_r = v/v_c$ and $T_r = T/T_c$ transforms the van der Waals equation into the parameter-free **law of corresponding states**:
$$\left(P_r + \frac{3}{v_r^2}\right)(3v_r - 1) = 8 T_r.$$

## Spinodal instability and Maxwell equal-area construction

For $T < T_c$, the van der Waals isotherm contains a **spinodal region** where $(\partial P/\partial v)_T > 0$ ($\kappa_T < 0$, mechanically unstable). Equilibrium replaces the loop between saturated liquid $v_L$ and vapor $v_V$ with a horizontal pressure $P_{\text{coex}}$ such that the areas above and below the line cancel:
$$\int_{v_L}^{v_V} \left[P(v, T) - P_{\text{coex}}\right] dv = 0.$$

## Definition

The **critical point** $(T_c, P_c, v_c)$ is the terminus of the first-order liquid-vapor coexistence curve where $(\partial P/\partial v)_T = (\partial^2 P/\partial v^2)_T = 0$ and $\kappa_T \to \infty$. Reduced coordinates $P_r, v_r, T_r$ and $Z_c$ are dimensionless, while $T_c$ ($\text{K}$), $P_c$ ($\text{Pa}$) and $v_c$ ($\text{m}^3/\text{mol}$) carry standard SI units.

## Derivation

Differentiate the van der Waals isotherm $P = RT/(v - b) - a/v^2$ twice with respect to $v$ at fixed $T = T_c$:
$$\left(\frac{\partial P}{\partial v}\right)_T = -\frac{RT_c}{(v_c - b)^2} + \frac{2a}{v_c^3} = 0, \qquad \left(\frac{\partial^2 P}{\partial v^2}\right)_T = \frac{2RT_c}{(v_c - b)^3} - \frac{6a}{v_c^4} = 0.$$
Moving the negative terms to the right and dividing the first equation by the second yields $(v_c - b)/2 = v_c / 3$, which solves immediately to $v_c = 3b$. Substituting $v_c = 3b$ back into the first equation gives $RT_c/(4b^2) = 2a/(27b^3) \implies T_c = 8a/(27Rb)$ and substituting both into $P$ yields $P_c = a/(27b^2)$. For the Maxwell construction, phase equilibrium demands $\mu(v_V) = \mu(v_L)$. Integrating $d\mu = v\,dP$ along the continuous isotherm and integrating by parts gives $0 = \int_{v_L}^{v_V} v\,dP = P_{\text{coex}}(v_V - v_L) - \int_{v_L}^{v_V} P\,dv$, proving the equal-area rule.

## Worked example

A real gas is modeled by van der Waals constants $a = 0.270\text{ Pa}\cdot\text{m}^6/\text{mol}^2$ and $b = 4.00 \times 10^{-5}\text{ m}^3/\text{mol}$, with $R = 8.314\text{ J/(mol}\cdot\text{K)}$. Calculate $v_c$, $P_c$, $T_c$ and verify $Z_c$.

Substitute directly into the critical formulas:
$$v_c = 3b = 1.20 \times 10^{-4}\text{ m}^3/\text{mol},$$
$$P_c = \frac{a}{27 b^2} = \frac{0.270}{27(4.00 \times 10^{-5})^2} = \frac{0.010}{1.60 \times 10^{-9}} = 6.25 \times 10^6\text{ Pa} = 6.25\text{ MPa},$$
$$T_c = \frac{8a}{27Rb} = \frac{8(0.270)}{27(8.314)(4.00 \times 10^{-5})} = 240.6\text{ K}.$$
Checking the critical compressibility factor gives $Z_c = (6.25 \times 10^6)(1.20 \times 10^{-4}) / (8.314 \times 240.6) = 750 / 2000 = 0.375 = 3/8$. Dimensional check: all SI units match identically.

## Limiting cases and validity

For $T > T_c$ ($T_r > 1$), $(\partial P/\partial v)_T < 0$ everywhere and no phase separation occurs at any pressure. As $T \to T_c^-$, the coexistence density difference vanishes as $(T_c - T)^{\beta}$ with mean-field exponent $\beta = 1/2$, whereas real three-dimensional fluids exhibit $\beta \approx 0.326$ and $Z_c \approx 0.27$ to 0.30 due to long-wavelength critical fluctuations ignored by mean-field theory.

### Common mistake

Assuming the horizontal tie line in the Maxwell construction passes through the midpoint of the pressure maximum and minimum of the van der Waals loop is wrong because the loop is asymmetric in $v$. Equal chemical potential requires equal *areas* in the $P$-$v$ plane, not equal vertical heights.

## Related concepts

This lesson builds on Clausius-Clapeyron coexistence slope and Real gases and the van der Waals equation. It leads directly to Ising model and mean-field phase transitions.
