# Maxwell thermodynamic relations

Entropy cannot be read directly from a gauge the way pressure, volume and temperature can. Maxwell relations solve this experimental barrier by equating partial derivatives of entropy to directly measurable $P$-$V$-$T$ derivatives. They arise purely from the equality of mixed second partial derivatives (Clairaut-Schwarz theorem) applied to the four thermodynamic potentials $U$, $H$, $F$ and $G$, providing a systematic algebra for linking thermal and mechanical measurements.

## Entropy pressure and volume derivatives via Maxwell relations

Applying $\partial^2 \Phi / (\partial x\,\partial y) = \partial^2 \Phi / (\partial y\,\partial x)$ to $dU = T\,dS - P\,dV$, $dH = T\,dS + V\,dP$, $dF = -S\,dT - P\,dV$ and $dG = -S\,dT + V\,dP$ yields the four **Maxwell relations**:
$$\left(\frac{\partial T}{\partial V}\right)_S = -\left(\frac{\partial P}{\partial S}\right)_V, \qquad \left(\frac{\partial T}{\partial P}\right)_S = \left(\frac{\partial V}{\partial S}\right)_P,$$
$$\left(\frac{\partial S}{\partial V}\right)_T = \left(\frac{\partial P}{\partial T}\right)_V, \qquad \left(\frac{\partial S}{\partial P}\right)_T = -\left(\frac{\partial V}{\partial T}\right)_P.$$

## Internal energy volume derivative and thermodynamic equation of state

Combining $dU = T\,dS - P\,dV$ with the Helmholtz Maxwell relation $(\partial S/\partial V)_T = (\partial P/\partial T)_V$ gives the **thermodynamic equation of state**:
$$\left(\frac{\partial U}{\partial V}\right)_T = T\left(\frac{\partial P}{\partial T}\right)_V - P.$$
For an ideal gas, $T(nR/V) - P = 0$, proving rigorously that $U$ is independent of $V$. For a van der Waals gas, $T\frac{nR}{V-nb} - P = a\frac{n^2}{V^2} > 0$, directly capturing cohesive attraction energy.

## Isothermal entropy change of real and ideal gases

The Gibbs Maxwell relation expresses isothermal entropy change under pressure using the volume thermal expansion coefficient $\alpha = \frac{1}{V}(\partial V/\partial T)_P$:
$$\left(\frac{\partial S}{\partial P}\right)_T = -\alpha V \implies \Delta S_T \approx -\alpha V\,\Delta P$$
for an incompressible solid or liquid. Similarly, integrating $(\partial S/\partial V)_T = nR/(V - nb)$ yields $\Delta S_T = nR\ln[(V_2 - nb)/(V_1 - nb)]$ for a van der Waals gas.

## Definition

**Maxwell relations** are exact identities among first partial derivatives of $(T, S, P, V)$ valid for any single-phase equilibrium system with smooth thermodynamic potentials. Here $\alpha = \frac{1}{V}(\partial V/\partial T)_P$ has SI units $\text{K}^{-1}$, $(\partial S/\partial V)_T$ has units $\text{J/(K}\cdot\text{m}^3) = \text{Pa/K}$ and $(\partial U/\partial V)_T$ has units $\text{J/m}^3 = \text{Pa}$.

## Derivation

Start with the Helmholtz differential $dF = -S\,dT - P\,dV$, where $S = -(\partial F/\partial T)_V$ and $P = -(\partial F/\partial V)_T$. Because $F(T, V)$ is a twice continuously differentiable state function away from phase transitions, Clairaut's theorem guarantees
$$\frac{\partial^2 F}{\partial V\,\partial T} = \frac{\partial^2 F}{\partial T\,\partial V} \implies \left(\frac{\partial (-S)}{\partial V}\right)_T = \left(\frac{\partial (-P)}{\partial T}\right)_V \implies \left(\frac{\partial S}{\partial V}\right)_T = \left(\frac{\partial P}{\partial T}\right)_V.$$
Now divide $dU = T\,dS - P\,dV$ by $dV$ at constant $T$ and substitute this relation:
$$\left(\frac{\partial U}{\partial V}\right)_T = T\left(\frac{\partial S}{\partial V}\right)_T - P = T\left(\frac{\partial P}{\partial T}\right)_V - P.$$
Repeating Clairaut's theorem on $dU$, $dH$ and $dG$ produces the remaining three Maxwell relations.

## Worked example

A block of copper of volume $V = 2.0 \times 10^{-3}\text{ m}^3$ at $T = 300\text{ K}$ has volume expansivity $\alpha = 5.0 \times 10^{-5}\text{ K}^{-1}$. Its pressure is increased isothermally by $\Delta P = 1.0 \times 10^8\text{ Pa}$ ($100\text{ MPa}$). Use a Maxwell relation to compute $\Delta S$ and the heat $Q$ absorbed by the copper.

By $(\partial S/\partial P)_T = -(\partial V/\partial T)_P = -\alpha V$:
$$\Delta S \approx -\alpha V\,\Delta P = -(5.0 \times 10^{-5}\text{ K}^{-1})(2.0 \times 10^{-3}\text{ m}^3)(1.0 \times 10^8\text{ Pa}) = -10.0\text{ J/K}.$$
The reversible heat absorbed is
$$Q = T\Delta S = (300\text{ K})(-10.0\text{ J/K}) = -3000\text{ J},$$
meaning $3.0\text{ kJ}$ of heat must leave the copper to keep its temperature constant during compression. Dimensional check: $\text{K}^{-1}\cdot\text{m}^3\cdot\text{Pa} = \text{J/K}$.

## Limiting cases and validity

For liquid water between $0^{\circ}\text{C}$ and $4^{\circ}\text{C}$, $\alpha < 0$, so $(\partial S/\partial P)_T = -\alpha V > 0$: compressing cold water isothermally actually *increases* its entropy and absorbs heat! Across a first-order phase boundary (such as boiling), first derivatives $S$ and $V$ jump discontinuously, so second partials diverge and Maxwell relations do not apply across the jump (Clausius-Clapeyron governs the coexistence curve instead).

### Common mistake

Dropping the minus sign in $(\partial S/\partial P)_T = -(\partial V/\partial T)_P$ predicts that compressing a normal solid ($\alpha > 0$) absorbs heat instead of releasing it. Always re-derive the sign directly from $dG = -S\,dT + V\,dP$ (opposite signs on $S$ and $V$ yield a minus sign).

## Related concepts

This lesson builds on Gibbs free energy and constant-T-P equilibrium and Clairaut-Schwarz theorem on mixed partials. It leads directly to Response functions and thermodynamic identities.
