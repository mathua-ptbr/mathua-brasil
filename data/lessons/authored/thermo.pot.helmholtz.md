# Helmholtz free energy and constant-T equilibrium

Laboratory systems rarely sit in perfect thermal isolation; instead they exchange heat with a surrounding bath at fixed temperature $T$. Controlling $T$ rather than entropy $S$ transforms the internal energy minimum principle into minimization of the **Helmholtz free energy** $F = U - TS$. Physically, $F$ balances the drive toward low energy against the drive toward high entropy and its decrease bounds the maximum mechanical work extractable at constant temperature.

## Helmholtz free energy F = U - TS

Replacing the natural variable $S$ of $U(S, V, N)$ with its conjugate $T = (\partial U/\partial S)_V$ via a Legendre transform defines the Helmholtz free energy:
$$F = U - TS, \qquad \Delta F_T = \Delta U - T\Delta S.$$
For any spontaneous process at fixed $T$, $V$ and $N$, $\Delta F \le 0$, reaching a minimum at equilibrium.

## Maximum isothermal work from Delta F

For a system in contact with a single thermal reservoir at temperature $T$, the total mechanical work done by the system cannot exceed the decrease in its Helmholtz free energy:
$$W \le -\Delta F, \qquad W_{\max} = -\Delta F = T\Delta S - \Delta U.$$
For an ideal gas expanding isothermally from $V_1$ to $V_2$, $\Delta U = 0$ and $\Delta S = nR\ln(V_2/V_1)$, so $\Delta F = -nRT\ln(V_2/V_1)$ and $W_{\max} = nRT\ln(V_2/V_1)$.

## Pressure and entropy from partial derivatives of F

Taking the differential of $F = U - TS$ and substituting $dU = T\,dS - P\,dV + \mu\,dN$ yields
$$dF = -S\,dT - P\,dV + \mu\,dN.$$
Hence the equation of state, entropy and chemical potential follow immediately as first partial derivatives:
$$S = -\left(\frac{\partial F}{\partial T}\right)_{V,N}, \qquad P = -\left(\frac{\partial F}{\partial V}\right)_{T,N}, \qquad \mu = \left(\frac{\partial F}{\partial N}\right)_{T,V}.$$

## Definition

**Helmholtz free energy** $F = U - TS$ is an extensive thermodynamic potential with SI unit joule ($\text{J}$; dimension $\text{M L}^2\text{T}^{-2}$) and natural variables $(T, V, N)$. Its differential $dF = -S\,dT - P\,dV + \mu\,dN$ uses the standard work sign convention $W = \int P\,dV$ and $\Delta U = Q - W$.

## Derivation

Consider a closed system in diathermal contact with a heat reservoir at fixed temperature $T$. The total entropy change of system plus reservoir satisfies $\Delta S_{\text{tot}} = \Delta S - Q/T \ge 0$, where $Q$ is the heat entering the system. Thus $Q \le T\Delta S$. Substituting $Q = \Delta U + W$ from the first law yields
$$\Delta U + W \le T\Delta S \implies W \le -(\Delta U - T\Delta S) = -\Delta F.$$
At constant volume with no non-expansion work ($W = 0$), this reduces to $\Delta F \le 0$. Meanwhile, differentiating $F = U - TS$ gives $dF = dU - T\,dS - S\,dT = (T\,dS - P\,dV + \mu\,dN) - T\,dS - S\,dT = -S\,dT - P\,dV + \mu\,dN$.

## Worked example

At fixed $T = 300\text{ K}$, a chemical process in a rigid vessel has $\Delta U = -12.0\text{ kJ}$ and $\Delta S = -30.0\text{ J/K}$. Compute $\Delta F$ and determine whether the process is spontaneous and also evaluate $W_{\max}$ if $n = 2.0\text{ mol}$ of ideal gas expands isothermally from $V_1 = 0.010\text{ m}^3$ to $V_2 = 0.030\text{ m}^3$ at $300\text{ K}$.

For the rigid-vessel process:
$$\Delta F = \Delta U - T\Delta S = -12\,000\text{ J} - (300\text{ K})(-30.0\text{ J/K}) = -12\,000 + 9000 = -3000\text{ J} = -3.0\text{ kJ}.$$
Since $\Delta F < 0$, the process is spontaneous at $300\text{ K}$. For the isothermal expansion ($\ln 3 \approx 1.0986$):
$$W_{\max} = -\Delta F = nRT\ln(V_2/V_1) = 2.0 \times 8.314 \times 300 \times 1.0986 = 5480\text{ J}.$$
Dimensional check: $\text{K}\cdot(\text{J/K}) = \text{J}$.

## Limiting cases and validity

In the zero-temperature limit $T \to 0\text{ K}$, the entropic term $TS$ vanishes and $F \to U$, so equilibrium minimizes internal energy alone. In the high-temperature limit $T \to \infty$, $-TS$ dominates over $U$ and equilibrium favors high-entropy disordered states. Note that $\Delta F \le 0$ governs spontaneity specifically at constant $(T, V)$; if pressure rather than volume is held constant, Gibbs free energy $G$ must be minimized instead.

### Common mistake

Assuming that a negative $\Delta S$ makes a process impossible at constant $T$ ignores heat released to the reservoir: as long as $\Delta U < T\Delta S$ (exothermic enough that $\Delta F < 0$), the reservoir's entropy gain exceeds the system's entropy drop and total entropy still increases.

## Related concepts

This lesson builds on Fundamental thermodynamic identity and The Legendre transform. It underpins Gibbs free energy and constant-T-P equilibrium and Canonical ensemble and Boltzmann weights.
