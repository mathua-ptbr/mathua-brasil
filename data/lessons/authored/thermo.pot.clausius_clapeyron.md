# Clausius-Clapeyron coexistence slope

Raise the pressure on boiling water inside a pressure cooker and its boiling point climbs; squeeze ice under high pressure and its melting point drops slightly. The **Clapeyron equation** explains both effects quantitatively from one principle: moving along a phase-coexistence curve must keep the chemical potentials of both phases equal. Combining that exact slope with the ideal-gas approximation for vapor produces the **Clausius-Clapeyron equation**, governing exponential vapor pressure curves across physics, chemistry and meteorology.

## Coexistence slope dP/dT from latent heat and volume jump

Along any first-order phase boundary between phases 1 and 2 at temperature $T$ with molar (or specific) latent heat $L = T(s_2 - s_1) = \Delta h > 0$ and volume jump $\Delta v = v_2 - v_1$, the coexistence curve $P(T)$ has exact slope
$$\frac{dP}{dT} = \frac{\Delta s}{\Delta v} = \frac{L}{T\,\Delta v}.$$
When $\Delta v > 0$ (most melting and all vaporization transitions), $dP/dT > 0$; when $\Delta v < 0$ (as when ice melts into denser liquid water), $dP/dT < 0$.

## Integrated vapor pressure curve for ideal vapor

For liquid-vapor or solid-vapor coexistence far below the critical point, $v_{\text{gas}} \gg v_{\text{cond}}$ so $\Delta v \approx v_{\text{gas}} = RT/P$. Substituting into the Clapeyron equation gives
$$\frac{d(\ln P)}{dT} = \frac{L_m}{R T^2}.$$
Assuming constant molar latent heat $L_m$ integrates to the **Clausius-Clapeyron relation**:
$$\ln\!\left(\frac{P_2}{P_1}\right) = -\frac{L_m}{R}\left(\frac{1}{T_2} - \frac{1}{T_1}\right).$$

## Pressure shift of melting and boiling points

For solid-liquid transitions where $\Delta v$ is small and nearly constant, inverting the Clapeyron slope yields the linear melting-point shift under pressure change $\Delta P$:
$$\Delta T_m \approx \frac{T_m\,\Delta v}{L}\,\Delta P.$$

## Definition

The **Clapeyron equation** is $dP/dT = L/(T\Delta v)$, where $dP/dT$ has SI units $\text{Pa/K}$, molar latent heat $L_m = \Delta h$ has units $\text{J/mol}$ (or specific latent heat $\ell$ in $\text{J/kg}$), $T$ is in $\text{K}$ and $\Delta v$ has matching units $\text{m}^3/\text{mol}$ (or $\text{m}^3/\text{kg}$).

## Derivation

Along the coexistence curve between phases $\alpha$ and $\beta$, $\mu^{\alpha}(T, P) = \mu^{\beta}(T, P)$ at $(T, P)$ and also at $(T + dT, P + dP)$. Therefore $d\mu^{\alpha} = d\mu^{\beta}$. By the single-component Gibbs-Duhem relation $d\mu = -s\,dT + v\,dP$, equating differentials gives
$$-s^{\alpha}\,dT + v^{\alpha}\,dP = -s^{\beta}\,dT + v^{\beta}\,dP \implies (v^{\beta} - v^{\alpha})\,dP = (s^{\beta} - s^{\alpha})\,dT.$$
Solving for $dP/dT$ and substituting $s^{\beta} - s^{\alpha} = L/T$ yields $dP/dT = L/(T\Delta v)$. Setting $\Delta v \approx RT/P$ for an ideal vapor gives $(1/P)\,dP/dT = L_m/(RT^2)$, which integrates directly to $\ln(P_2/P_1) = -(L_m/R)(1/T_2 - 1/T_1)$.

## Worked example

At $T_m = 273\text{ K}$, ice melts with specific latent heat $\ell = 3.34 \times 10^5\text{ J/kg}$ and specific volume change $\Delta v = v_{\text{liq}} - v_{\text{ice}} = -9.1 \times 10^{-5}\text{ m}^3/\text{kg}$. Find $dP/dT$ and the melting-point shift when pressure increases by $\Delta P = 1.0 \times 10^7\text{ Pa}$ ($10\text{ MPa}$).

Evaluate the exact Clapeyron slope:
$$\frac{dP}{dT} = \frac{\ell}{T_m\,\Delta v} = \frac{3.34 \times 10^5\text{ J/kg}}{(273\text{ K})(-9.1 \times 10^{-5}\text{ m}^3/\text{kg})} = -1.34 \times 10^7\text{ Pa/K}.$$
Thus a $10\text{ MPa}$ pressure increase shifts the melting temperature by
$$\Delta T_m \approx \frac{\Delta P}{dP/dT} = \frac{1.0 \times 10^7\text{ Pa}}{-1.34 \times 10^7\text{ Pa/K}} = -0.74\text{ K}.$$
Dimensional check: $(\text{J/kg})/[(\text{K})(\text{m}^3/\text{kg})] = \text{J}/(\text{K}\cdot\text{m}^3) = \text{Pa/K}$.

## Limiting cases and validity

As $T \to 0\text{ K}$, the third law forces $\Delta s \to 0$ while $\Delta v$ stays finite, so $dP/dT \to 0$: every coexistence curve approaches $T = 0$ horizontally (observed dramatically in liquid helium). Near the liquid-vapor critical point $T \to T_c$, both $L \to 0$ and $\Delta v \to 0$ while their ratio stays finite, but the ideal-vapor Clausius-Clapeyron approximation fails badly there because $v_L \approx v_V$ and the gas is highly non-ideal.

### Common mistake

Using the integrated Clausius-Clapeyron formula $\ln(P_2/P_1) = -(L_m/R)(1/T_2 - 1/T_1)$ for *solid-liquid melting* fails completely because neither phase is an ideal gas and $v_{\text{liq}}$ is not negligible compared to $v_{\text{solid}}$. Use the exact Clapeyron slope $L/(T\Delta v)$ for melting.

## Related concepts

This lesson builds on Phase coexistence and Gibbs phase rule and Enthalpy and Joule-Thomson throttling. It leads directly to Phase diagrams, critical points and Maxwell construction.
