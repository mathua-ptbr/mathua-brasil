# Enthalpy and Joule-Thomson throttling

Most laboratory chemical reactions, phase transitions and open-flow devices operate at constant pressure rather than constant volume. Because part of the heat supplied at constant pressure goes into pushing back the atmosphere ($P\Delta V$), combining internal energy with the flow-work term $PV$ produces a state function — enthalpy $H$ — whose change equals heat directly at constant pressure. Equally important, steady adiabatic throttling of a real gas through a valve or porous plug conserves enthalpy and underpins industrial gas liquefaction.

## Enthalpy definition and constant-pressure heat

Enthalpy is defined by $H = U + PV$. Taking a differential gives $dH = dU + P\,dV + V\,dP$. Using the first law $dU = \delta Q - P\,dV$ (for $P\,dV$ work only) yields
$$dH = \delta Q + V\,dP.$$
At constant pressure ($dP = 0$), $\Delta H = Q_P$. For an ideal gas, $H = U + nRT$ depends only on temperature, so $\Delta H = n C_P \Delta T$ for every process.

## Isenthalpic Joule-Thomson temperature change

In a Joule-Thomson expansion, gas flows steadily through a thermally insulated porous plug from high pressure $P_1$ to lower pressure $P_2$. Because enthalpy is conserved ($H_1 = H_2$), the temperature response to a small pressure drop $\Delta P = P_2 - P_1 < 0$ is governed by the **Joule-Thomson coefficient**:
$$\mu_{\text{JT}} = \left(\frac{\partial T}{\partial P}\right)_H, \qquad \Delta T \approx \mu_{\text{JT}}\,\Delta P.$$
Since $\Delta P < 0$, the gas cools ($\Delta T < 0$) when $\mu_{\text{JT}} > 0$ and warms ($\Delta T > 0$) when $\mu_{\text{JT}} < 0$.

## Joule-Thomson coefficient and inversion temperature

Thermodynamic identities express $\mu_{\text{JT}}$ in terms of measurable equation-of-state derivatives:
$$\mu_{\text{JT}} = \frac{1}{C_P}\left[T\left(\frac{\partial v}{\partial T}\right)_P - v\right].$$
For a low-density van der Waals gas, $v \approx RT/P + b - a/(RT)$, which yields
$$\mu_{\text{JT}} \approx \frac{1}{C_P}\left(\frac{2a}{RT} - b\right), \qquad T_{\text{inv}} = \frac{2a}{Rb}.$$
Below the inversion temperature $T_{\text{inv}}$, attractive potential energy gained during expansion lowers kinetic energy and cools the gas; above $T_{\text{inv}}$, excluded-volume work warms the gas.

## Definition

**Enthalpy** is the extensive state function $H = U + PV$ (SI unit: joule, $\text{J}$; dimension $\text{M L}^2\text{T}^{-2}$). The **Joule-Thomson coefficient** $\mu_{\text{JT}} = (\partial T / \partial P)_H$ has SI units $\text{K/Pa}$ (dimension $\Theta \text{M}^{-1}\text{L}\text{T}^2$). Sign conventions follow $\Delta U = Q - W$ with $W = \int P\,dV$.

## Derivation

Consider a parcel of gas of volume $V_1$ pushed into an insulated porous plug by constant upstream pressure $P_1$ and emerging on the downstream side with volume $V_2$ against constant pressure $P_2$. The net work done *by* the parcel is $W = P_2 V_2 - P_1 V_1$. Because the plug is adiabatic ($Q = 0$), the first law $\Delta U = Q - W$ gives
$$U_2 - U_1 = -(P_2 V_2 - P_1 V_1) \implies U_1 + P_1 V_1 = U_2 + P_2 V_2 \implies H_1 = H_2.$$
Now expand $dH(T, P) = C_P\,dT + (\partial H/\partial P)_T\,dP = 0$ along an isenthalp to get $\mu_{\text{JT}} = -(\partial H/\partial P)_T / C_P$. Using the thermodynamic identity $(\partial H/\partial P)_T = V - T(\partial V/\partial T)_P$ (from $dH = T\,dS + V\,dP$ and the Maxwell relation $(\partial S/\partial P)_T = -(\partial V/\partial T)_P$) immediately yields $\mu_{\text{JT}} = [T(\partial V/\partial T)_P - V]/C_P$.

## Worked example

Nitrogen gas at $T = 300\text{ K}$ has $C_P = 29.1\text{ J/(mol}\cdot\text{K)}$ and $\mu_{\text{JT}} = 2.50 \times 10^{-6}\text{ K/Pa}$. It is throttled adiabatically from $P_1 = 5.0\text{ MPa}$ to $P_2 = 1.0\text{ MPa}$. Estimate $\Delta T$, and compute the van der Waals inversion temperature using $a = 0.137\text{ Pa}\cdot\text{m}^6/\text{mol}^2$, $b = 3.87 \times 10^{-5}\text{ m}^3/\text{mol}$ and $R = 8.314\text{ J/(mol}\cdot\text{K)}$.

The pressure change is $\Delta P = 1.0\text{ MPa} - 5.0\text{ MPa} = -4.0 \times 10^6\text{ Pa}$, giving
$$\Delta T \approx \mu_{\text{JT}}\,\Delta P = (2.50 \times 10^{-6}\text{ K/Pa})(-4.0 \times 10^6\text{ Pa}) = -10.0\text{ K}.$$
Dimensional check: $(\text{K/Pa})\cdot\text{Pa} = \text{K}$, and the negative sign confirms cooling. The low-pressure inversion temperature is
$$T_{\text{inv}} = \frac{2a}{Rb} = \frac{2(0.137)}{8.314 \times 3.87 \times 10^{-5}} = 852\text{ K}.$$
Because $300\text{ K} < 852\text{ K}$, nitrogen cools upon throttling at room temperature.

## Limiting cases and validity

For an ideal gas, $v = RT/P$ gives $T(\partial v/\partial T)_P - v = 0$, so $\mu_{\text{JT}} = 0$ identically: an ideal gas experiences zero temperature change during throttling. At very high pressures where $v$ approaches $b$, the low-density approximation $T_{\text{inv}} = 2a/(Rb)$ breaks down and the full inversion curve closes into a loop in the $P$-$T$ plane. Also, throttling is intrinsically irreversible (entropy increases even though $H$ is conserved), so $H$ is equal at endpoints rather than constant along a reversible path.

### Common mistake

Assuming that Joule-Thomson throttling always cools a gas fails dramatically for helium and hydrogen at room temperature: because their inversion temperatures are below $300\text{ K}$ ($T_{\text{inv}} \approx 40\text{ K}$ for He and $202\text{ K}$ for $\text{H}_2$), throttling them at room temperature actually *warms* them and requires precooling before liquefaction.

## Related concepts

This lesson builds on Heat capacities at constant volume and pressure. It leads directly to Gibbs free energy and constant-T-P equilibrium and Clausius-Clapeyron coexistence slope.
