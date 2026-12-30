# Response functions and thermodynamic identities

How much does a solid expand when warmed, how much does it shrink when squeezed and how much heat does it absorb per kelvin? Those three laboratory measurements define the **response functions**: thermal expansivity $\alpha$, isothermal compressibility $\kappa_T$ and heat capacities $C_P$ and $C_V$. Remarkably, thermodynamic identities derived from Maxwell relations bind these seemingly independent material constants together so tightly that measuring three of them determines the fourth for every substance in nature.

## General heat capacity difference C_P - C_V

For any homogeneous fluid or isotropic solid of volume $V$ at temperature $T$, the difference between constant-pressure and constant-volume heat capacities obeys the universal identity
$$C_P - C_V = \frac{T V \alpha^2}{\kappa_T},$$
where $\alpha = \frac{1}{V}(\partial V/\partial T)_P$ and $\kappa_T = -\frac{1}{V}(\partial V/\partial P)_T$. Because $T > 0$, $V > 0$, $\alpha^2 \ge 0$ and mechanical stability requires $\kappa_T > 0$, we always have $C_P \ge C_V$.

## Ratio of isothermal to adiabatic compressibility

The adiabatic compressibility $\kappa_S = -\frac{1}{V}(\partial V/\partial P)_S$ is related to $\kappa_T$ by the exact ratio
$$\frac{\kappa_T}{\kappa_S} = \frac{C_P}{C_V} = \gamma \ge 1, \qquad B_S = \gamma B_T.$$
Compressing a material adiabatically traps heat and raises its temperature, adding thermal pressure that makes it stiffer ($B_S \ge B_T$, $\kappa_S \le \kappa_T$).

## Thermal expansion and isothermal work identities

The cyclic partial-derivative rule $(\partial P/\partial T)_V (\partial T/\partial V)_P (\partial V/\partial P)_T = -1$ links the isochoric pressure slope directly to $\alpha$ and $\kappa_T$:
$$\left(\frac{\partial P}{\partial T}\right)_V = \frac{\alpha}{\kappa_T}.$$
Thus heating a confined liquid or solid at fixed volume by $\Delta T$ generates thermal pressure $\Delta P \approx (\alpha / \kappa_T)\Delta T$.

## Definition

**Isobaric thermal expansivity** $\alpha = \frac{1}{V}(\partial V/\partial T)_P$ has SI units $\text{K}^{-1}$, **isothermal compressibility** $\kappa_T = -\frac{1}{V}(\partial V/\partial P)_T$ and **adiabatic compressibility** $\kappa_S = -\frac{1}{V}(\partial V/\partial P)_S$ have SI units $\text{Pa}^{-1}$ and total heat capacities $C_P, C_V$ have SI units $\text{J/K}$.

## Derivation

Express entropy $S(T, V)$ and differentiate with respect to $T$ at constant $P$:
$$C_P = T\left(\frac{\partial S}{\partial T}\right)_P = T\left(\frac{\partial S}{\partial T}\right)_V + T\left(\frac{\partial S}{\partial V}\right)_T\left(\frac{\partial V}{\partial T}\right)_P = C_V + T\left(\frac{\partial P}{\partial T}\right)_V \left(\frac{\partial V}{\partial T}\right)_P,$$
where the last step used the Maxwell relation $(\partial S/\partial V)_T = (\partial P/\partial T)_V$. Now apply the cyclic rule $(\partial P/\partial T)_V = -(\partial V/\partial T)_P / (\partial V/\partial P)_T = \alpha / \kappa_T$, and substitute $(\partial V/\partial T)_P = \alpha V$:
$$C_P - C_V = T\left(\frac{\alpha}{\kappa_T}\right)(\alpha V) = \frac{T V \alpha^2}{\kappa_T}.$$
Similarly, using Jacobian ratios $\frac{\kappa_S}{\kappa_T} = \frac{(\partial V/\partial P)_S}{(\partial V/\partial P)_T} = \frac{(\partial S/\partial T)_V}{(\partial S/\partial T)_P} = \frac{C_V}{C_P}$ proves $\kappa_T/\kappa_S = \gamma$.

## Worked example

A metal block of volume $V = 1.00 \times 10^{-4}\text{ m}^3$ at $T = 300\text{ K}$ has $\alpha = 6.0 \times 10^{-5}\text{ K}^{-1}$, $\kappa_T = 1.2 \times 10^{-11}\text{ Pa}^{-1}$ and $C_P = 360\text{ J/K}$. Find $C_P - C_V$ and the thermal pressure rise if heated by $\Delta T = 10\text{ K}$ at constant volume.

Substitute into the general heat capacity identity:
$$C_P - C_V = \frac{T V \alpha^2}{\kappa_T} = \frac{300 \times (1.00 \times 10^{-4}) \times (6.0 \times 10^{-5})^2}{1.2 \times 10^{-11}} = \frac{1.08 \times 10^{-10}}{1.2 \times 10^{-11}} = 9.0\text{ J/K}.$$
Hence $C_V = 351\text{ J/K}$. At constant volume,
$$\Delta P \approx \frac{\alpha}{\kappa_T}\Delta T = \frac{6.0 \times 10^{-5}\text{ K}^{-1}}{1.2 \times 10^{-11}\text{ Pa}^{-1}}(10\text{ K}) = 5.0 \times 10^7\text{ Pa} = 50\text{ MPa}.$$
Dimensional check: $\text{K}\cdot\text{m}^3\cdot\text{K}^{-2}/\text{Pa}^{-1} = \text{Pa}\cdot\text{m}^3/\text{K} = \text{J/K}$.

## Limiting cases and validity

For an ideal gas, $\alpha = 1/T$ and $\kappa_T = 1/P$, giving $C_P - C_V = TV(1/T^2)/(1/P) = PV/T = nR$, recovering Mayer's relation identically. For water at $4^{\circ}\text{C}$, $\alpha = 0$ so $C_P = C_V$ and $\kappa_S = \kappa_T$ exactly. As $T \to 0\text{ K}$, $\alpha \to 0$ faster than $C_V$ so $(C_P - C_V)/C_V \to 0$. Near a critical point, both $\alpha$ and $\kappa_T$ diverge while $C_P$ diverges more strongly than $C_V$.

### Common mistake

Assuming $C_P - C_V = nR$ for liquids or solids overestimates the difference dramatically — for condensed matter $TV\alpha^2/\kappa_T$ is typically only a few percent of $C_P$ because $\alpha$ is small. Use $TV\alpha^2/\kappa_T$ whenever the material is not an ideal gas.

## Related concepts

This lesson builds on Maxwell thermodynamic relations and Heat capacities at constant volume and pressure.
