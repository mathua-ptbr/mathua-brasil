# Nernst heat theorem and the third law

Clausius's definition $dS = \delta Q_{\text{rev}}/T$ determines only entropy *differences*, leaving an arbitrary integration constant for every substance. Walther Nernst discovered from low-temperature thermochemistry that entropy changes between equilibrium phases vanish as temperature approaches absolute zero. Max Planck strengthened this into the third law of thermodynamics: the entropy of a perfect crystal with a unique quantum ground state approaches zero as $T \to 0\text{ K}$, fixing an absolute entropy scale and making absolute zero unattainable in finitely many steps.

## Low-temperature heat capacity power laws

For the integral $S(T) = \int_0^T [C(T')/T']\,dT'$ to converge as $T \to 0$, heat capacity must vanish at absolute zero ($C(T) \to 0$). Insulating crystals follow the Debye cubic law $C_V = a T^3$, giving
$$S(T) = \int_0^T \frac{a T'^3}{T'}\,dT' = \frac{1}{3}a T^3 = \frac{1}{3}C_V(T).$$
Metals add a linear electronic term $C_V = \gamma T + \beta T^3$, integrating to $S(T) = \gamma T + \frac{1}{3}\beta T^3$.

## Absolute entropy integration from absolute zero

Setting $S(0) = 0$ lets us measure the **absolute molar entropy** of any pure substance at temperature $T$ by calorimetric integration across heating ranges and phase transitions:
$$S(T) = \int_0^{T_m} \frac{C_{P,\text{solid}}}{T'}\,dT' + \frac{\Delta H_{\text{fus}}}{T_m} + \int_{T_m}^{T} \frac{C_{P,\text{liq}}}{T'}\,dT'.$$

## Residual entropy and unattainability of zero kelvin

If a disordered crystal (like water ice or carbon monoxide) freezes into $g$ energetically equivalent microstates per molecule, it retains a finite **molar residual entropy**
$$S_0 = R \ln g.$$
For any equilibrium system obeying Nernst's theorem, all entropy curves $S(T, X)$ for different external fields $X$ converge to the same point at $T = 0$, making it impossible to cool a system to $T = 0$ in a finite sequence of isothermal and adiabatic steps.

## Definition

The **third law of thermodynamics (Planck form)** states $\lim_{T \to 0^+} S(T, X) = 0$ for a system with a non-degenerate ground state and the **Nernst heat theorem** states $\lim_{T \to 0^+} [S(T, X_2) - S(T, X_1)] = 0$ for any thermodynamic parameter $X$ (such as pressure or magnetic field). Here $S$ and $C$ have SI units $\text{J/K}$ (or $\text{J/(mol}\cdot\text{K)}$) and $T$ is in $\text{K}$.

## Derivation

Suppose a thermodynamic system has a smooth entropy function $S(T, X)$ satisfying the Nernst condition $\lim_{T \to 0} (\partial S / \partial X)_T = 0$. By the definition of heat capacity at fixed $X$, $S(T, X) - S(0, X) = \int_0^T [C_X(T')/T']\,dT'$. Because $S(T, X)$ must remain finite at $T = 0$, $C_X(T)$ must decay to zero faster than $1/|\ln T|$ as $T \to 0$; for a power law $C_X = A T^n$ with $n > 0$,
$$S(T) = \int_0^T A T'^{n-1}\,dT' = \frac{A}{n} T^n = \frac{C_X(T)}{n} \xrightarrow{T \to 0} 0.$$
Furthermore, by the Maxwell relation $(\partial V/\partial T)_P = -(\partial S/\partial P)_T$, Nernst's theorem implies that the thermal expansion coefficient $\alpha_P = \frac{1}{V}(\partial V/\partial T)_P$ must also vanish as $T \to 0$.

## Worked example

At cryogenic temperatures below $10\text{ K}$, a dielectric crystal has molar heat capacity $C_V(T) = a T^3$ with $a = 2.40 \times 10^{-4}\text{ J/(mol}\cdot\text{K}^4)$. Find the molar entropy at $T = 5.0\text{ K}$. Also calculate the molar residual entropy of a crystal with $g = 2$ frozen orientations per molecule ($R = 8.314\text{ J/(mol}\cdot\text{K)}$).

Integrating $C_V(T)/T$ from 0 to $5.0\text{ K}$:
$$S(5.0\text{ K}) = \frac{1}{3}a T^3 = \frac{1}{3}(2.40 \times 10^{-4})(5.0)^3 = (8.0 \times 10^{-5})(125) = 0.0100\text{ J/(mol}\cdot\text{K)}.$$
Dimensional check: $[\text{J/(mol}\cdot\text{K}^4)]\cdot\text{K}^3 = \text{J/(mol}\cdot\text{K)}$. For a two-fold frozen orientational degeneracy,
$$S_0 = R \ln 2 = 8.314 \times 0.69315 = 5.76\text{ J/(mol}\cdot\text{K)}.$$

## Limiting cases and validity

As $T \to 0\text{ K}$, the classical ideal gas formula $S = n C_V \ln T + \text{const}$ diverges to $-\infty$, proving that no classical ideal gas can survive down to absolute zero: quantum degeneracy (Fermi-Dirac or Bose-Einstein) takes over and forces $C_V \to 0$. In glasses and quenched spin systems trapped out of equilibrium, measured residual entropy $S_0 > 0$ reflects kinetic arrest rather than a violation of the third law for true ground states.

### Common mistake

Assuming the classical ideal-gas entropy formula $S \propto \ln T$ applies all the way down to $T = 0\text{ K}$ leads to an unphysical negative-infinity divergence. The third law is fundamentally quantum mechanical and requires $C_V(T) \to 0$ as $T \to 0$.

## Related concepts

This lesson builds on Entropy calculation for ideal gases and mixing.
