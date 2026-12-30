# Clausius inequality and thermodynamic entropy

Carnot's theorem holds for cycles touching two reservoirs, but real systems exchange heat across a continuous range of temperatures. Rudolf Clausius generalized Carnot's result to arbitrary cycles interacting with any number of thermal reservoirs and uncovered a hidden conservation law for reversible paths: the integral of $\delta Q_{\text{rev}}/T$ around any closed loop vanishes. That path-independent integral defines thermodynamic entropy $S$, turning the qualitative second law into a quantitative state function.

## Clausius sum over cyclic heat transfers

For any closed cycle in which a system exchanges signed heats $Q_i$ (positive when absorbed by the system, negative when rejected) with reservoirs at boundary temperatures $T_i$, the **Clausius inequality** states
$$\sum_i \frac{Q_i}{T_i} \le 0, \qquad \oint \frac{\delta Q}{T_b} \le 0.$$
Equality holds if and only if the cycle is completely reversible. A strictly negative sum signals internal irreversibility; a positive sum violates the second law.

## Reversible entropy change along an isotherm

Because $\oint \delta Q_{\text{rev}}/T = 0$, the integral $\Delta S = \int_A^B \delta Q_{\text{rev}}/T$ is independent of the reversible path connecting equilibrium states $A$ and $B$. Along a reversible isothermal transfer or equilibrium phase change at constant temperature $T$,
$$\Delta S = \frac{Q_{\text{rev}}}{T} = \frac{m L}{T}.$$

## Entropy change of reservoirs and universe

For an irreversible path from $A$ to $B$, $\Delta S_{\text{sys}} = S(B) - S(A)$ must be computed along any convenient *reversible* path joining $A$ and $B$, while a reservoir at $T_{\text{res}}$ absorbing heat $-Q$ experiences $\Delta S_{\text{res}} = -Q/T_{\text{res}}$. The total entropy change satisfies
$$\Delta S_{\text{univ}} = \Delta S_{\text{sys}} + \Delta S_{\text{surr}} \ge 0.$$

## Definition

**Thermodynamic entropy** $S$ (SI unit: $\text{J/K}$; dimension $\text{M L}^2\text{T}^{-2}\Theta^{-1}$) is the extensive state function defined up to an additive constant by $dS = \delta Q_{\text{rev}} / T$. In the Clausius inequality $\oint \delta Q / T_b \le 0$, $T_b$ is the absolute temperature ($\text{K}$) of the boundary reservoir supplying $\delta Q$ and $\delta Q > 0$ means heat enters the system.

## Derivation

Consider a cyclic system $X$ exchanging small heats $\delta Q_i$ with reservoirs at temperatures $T_i$. Introduce a single auxiliary reference reservoir at $T_0$ and connect reversible Carnot engines $C_i$ between $T_0$ and each $T_i$ so that $C_i$ delivers $\delta Q_i$ to $T_i$ (restoring every $T_i$ reservoir to zero net change) while drawing $\delta Q_{0,i} = (T_0/T_i)\delta Q_i$ from $T_0$. The composite system ($X$ plus all $C_i$) operates in a cycle interacting with only one reservoir at $T_0$ and absorbs net heat $Q_0 = T_0 \sum_i (\delta Q_i / T_i)$. By the Kelvin-Planck statement, a single-reservoir cycle cannot produce positive net work, so $W_{\text{tot}} = Q_0 \le 0$. Since $T_0 > 0$, dividing by $T_0$ yields $\sum_i \delta Q_i / T_i \le 0$. If $X$ is reversible, running it backward reverses the sign, forcing $\oint \delta Q_{\text{rev}}/T = 0$ and proving that $dS = \delta Q_{\text{rev}}/T$ is an exact differential.

## Worked example

A cyclic device absorbs $Q_1 = +1200\text{ J}$ at $T_1 = 600\text{ K}$, absorbs $Q_2 = +400\text{ J}$ at $T_2 = 400\text{ K}$ and rejects $Q_3 = -1050\text{ J}$ at $T_3 = 300\text{ K}$. Compute the Clausius sum and classify the cycle.

Evaluate each signed ratio $Q_i / T_i$:
$$\sum_{i=1}^3 \frac{Q_i}{T_i} = \frac{1200\text{ J}}{600\text{ K}} + \frac{400\text{ J}}{400\text{ K}} + \frac{-1050\text{ J}}{300\text{ K}} = 2.0 + 1.0 - 3.5 = -0.5\text{ J/K}.$$
Dimensional check: each term has units $\text{J/K}$. Because $-0.5\text{ J/K} < 0$, the cycle satisfies the Clausius inequality and is physically possible but irreversible (with $0.5\text{ J/K}$ of entropy generated per cycle).

## Limiting cases and validity

For a reversible Carnot cycle with two reservoirs, $\sum Q_i/T_i = Q_H/T_H - Q_C/T_C = 0$, recovering Carnot's identity. For an adiabatic process ($\delta Q = 0$), the Clausius inequality implies $\Delta S \ge 0$, with $\Delta S = 0$ strictly for reversible adiabats (isentropic processes). Note that $\int \delta Q / T$ is only guaranteed to equal $\Delta S$ along a reversible path; using the actual $\delta Q$ of an irreversible process underestimates $\Delta S$.

### Common mistake

Setting $\Delta S = 0$ for an *irreversible* adiabatic process (such as free expansion of a gas into vacuum) because $Q = 0$ confuses $dS = \delta Q_{\text{rev}}/T$ with $\delta Q_{\text{actual}}/T$. In free expansion $Q = 0$, yet $\Delta S = nR \ln(V_2/V_1) > 0$.

## Related concepts

This lesson builds on Carnot cycle and reversible efficiency and Line integrals. It establishes the foundation for Entropy calculation for ideal gases and mixing and Fundamental thermodynamic identity.
