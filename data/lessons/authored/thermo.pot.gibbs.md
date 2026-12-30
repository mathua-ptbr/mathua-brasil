# Gibbs free energy and constant-T-P equilibrium

Benchtop chemistry, atmospheric phase transitions and biological metabolism all take place open to constant temperature $T$ and constant ambient pressure $P$. Under these constraints, volume adjusts freely against the atmosphere, so spontaneous change minimizes the **Gibbs free energy** $G = H - TS$. Its decrease equals the maximum useful *non-expansion* work — such as electrical work from a battery — that a constant-$T$, constant-$P$ system can deliver.

## Gibbs free energy G = H - TS

Performing a Legendre transform on Helmholtz free energy $F(T, V, N)$ to trade volume $V$ for pressure $P$ defines the Gibbs free energy:
$$G = F + PV = U + PV - TS = H - TS.$$
At constant temperature $T$ and constant pressure $P$, a finite change satisfies
$$\Delta G = \Delta H - T\Delta S.$$

## Spontaneity criterion at constant T and P

With no non-expansion work, any spontaneous process at fixed $T$ and $P$ obeys $\Delta G \le 0$, reaching equilibrium when $\Delta G = 0$. When $\Delta H$ and $\Delta S$ share the same sign, spontaneity switches direction at the equilibrium crossover temperature
$$T_{\text{eq}} = \frac{\Delta H}{\Delta S}.$$

## Non-expansion work and pressure dependence of G

The fundamental differential of $G(T, P, N)$ is
$$dG = -S\,dT + V\,dP + \mu\,dN,$$
giving $S = -(\partial G/\partial T)_{P,N}$, $V = (\partial G/\partial P)_{T,N}$ and $\mu = (\partial G/\partial N)_{T,P}$. At constant $T$ and $P$, the maximum non-$P\,dV$ work is $W_{\text{other},\max} = -\Delta G$. At constant $T$ and $N$, integrating $dG = V\,dP$ gives $\Delta G = V\Delta P$ for incompressible liquids/solids and $\Delta G = nRT \ln(P_2/P_1)$ for an ideal gas.

## Definition

**Gibbs free energy** $G = U + PV - TS = H - TS$ is an extensive state function with SI unit joule ($\text{J}$; dimension $\text{M L}^2\text{T}^{-2}$) and natural variables $(T, P, N)$. The work sign convention separates total work into expansion work $P\Delta V$ and useful other work $W_{\text{other}}$ via $\Delta U = Q - P\Delta V - W_{\text{other}}$.

## Derivation

Consider a closed system in thermal and mechanical contact with a bath at fixed $(T, P)$. Total work is $W = P\Delta V + W_{\text{other}}$, so the first law gives $Q = \Delta U + P\Delta V + W_{\text{other}} = \Delta H + W_{\text{other}}$. By the second law, $\Delta S_{\text{tot}} = \Delta S - Q/T \ge 0$, so $Q \le T\Delta S$. Substituting $Q$ yields
$$\Delta H + W_{\text{other}} \le T\Delta S \implies W_{\text{other}} \le -(\Delta H - T\Delta S) = -\Delta G.$$
If $W_{\text{other}} = 0$, then $\Delta G \le 0$. Differentiating $G = F + PV$ and substituting $dF = -S\,dT - P\,dV + \mu\,dN$ cancels $-P\,dV + P\,dV$, leaving $dG = -S\,dT + V\,dP + \mu\,dN$.

## Worked example

A chemical reaction at $P = 100\text{ kPa}$ has $\Delta H = +48.0\text{ kJ}$ and $\Delta S = +120\text{ J/K}$ (assumed constant over temperature). Find the equilibrium crossover temperature $T_{\text{eq}}$ and compute $\Delta G$ at $T = 500\text{ K}$.

Setting $\Delta G = \Delta H - T_{\text{eq}}\Delta S = 0$ gives
$$T_{\text{eq}} = \frac{\Delta H}{\Delta S} = \frac{48\,000\text{ J}}{120\text{ J/K}} = 400\text{ K}.$$
At $T = 500\text{ K} > T_{\text{eq}}$:
<!-- verify: unit-bearing terms and the kJ conversion are dropped by the parser; manual arithmetic gives -12000 J = -12.0 kJ -->
$$\Delta G = 48\,000\text{ J} - (500\text{ K})(120\text{ J/K}) = 48\,000 - 60\,000 = -12\,000\text{ J} = -12.0\text{ kJ}.$$
Dimensional check: $\text{J}/(\text{J/K}) = \text{K}$, and $\Delta G < 0$ confirms the endothermic reaction is spontaneous above $400\text{ K}$.

## Limiting cases and validity

In the low-temperature limit $T \to 0$, $\Delta G \to \Delta H$, so exothermic processes ($\Delta H < 0$) are favored. In the high-temperature limit $T \to \infty$, $-T\Delta S$ dominates, favoring entropy-increasing processes ($\Delta S > 0$). Remember that $\Delta G < 0$ predicts thermodynamic favorability, not reaction speed: diamond has higher $G$ than graphite at room conditions yet does not convert rapidly because of a large kinetic activation barrier.

### Common mistake

Forgetting to convert $\Delta H$ from kilojoules to joules (or $\Delta S$ from $\text{J/K}$ to $\text{kJ/K}$) before evaluating $\Delta G = \Delta H - T\Delta S$ produces a factor-of-1000 error in $T_{\text{eq}}$ and the wrong sign of $\Delta G$. Always unify energy units first.

## Related concepts

This lesson builds on Helmholtz free energy and constant-T equilibrium and Enthalpy and Joule-Thomson throttling. It directly supports Maxwell thermodynamic relations and Chemical potential and diffusive equilibrium.
