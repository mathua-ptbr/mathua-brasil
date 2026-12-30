# Maximum entropy and minimum energy principles

The second law does more than forbid perpetual motion machines: it gives a variational principle that determines the unique equilibrium state of any isolated composite system. When an internal constraint — such as a locked piston or an insulating wall — is released, internal energy, volume and particles redistribute until the total entropy reaches a maximum. Equivalently, if total entropy is held fixed, equilibrium minimizes total internal energy.

## Thermal equilibrium from maximum total entropy

Consider two rigid subsystems inside an isolated enclosure with fixed total energy $U_{\text{tot}} = U_1 + U_2$. Allowing heat exchange frees $U_1$, and total entropy $S_{\text{tot}}(U_1) = S_1(U_1) + S_2(U_{\text{tot}} - U_1)$ is maximized when
$$\frac{dS_{\text{tot}}}{dU_1} = \left(\frac{\partial S_1}{\partial U_1}\right)_{V_1} - \left(\frac{\partial S_2}{\partial U_2}\right)_{V_2} = \frac{1}{T_1} - \frac{1}{T_2} = 0 \implies T_1 = T_2.$$

## Mechanical equilibrium from entropy maximization

If the separating wall is both diathermal and movable with fixed total volume $V_{\text{tot}} = V_1 + V_2$, maximizing $S_{\text{tot}}(U_1, V_1)$ with respect to $V_1$ gives
$$\frac{\partial S_{\text{tot}}}{\partial V_1} = \frac{P_1}{T_1} - \frac{P_2}{T_2} = 0.$$
Combined with $T_1 = T_2$, this forces mechanical equilibrium $P_1 = P_2$. For two ideal gases ($n_1, n_2$ moles), the equilibrium volume splits proportionally: $V_1 = V_{\text{tot}} \cdot n_1/(n_1 + n_2)$.

## Concavity of entropy and stability bounds

For a stationary point of $S_{\text{tot}}$ to be a true maximum rather than a minimum, $S(U, V)$ must be a concave function:
$$\left(\frac{\partial^2 S}{\partial U^2}\right)_V = \frac{\partial (1/T)}{\partial U} = -\frac{1}{T^2 C_V} \le 0 \implies C_V \ge 0.$$
Analogously, mechanical stability requires positive isothermal compressibility $\kappa_T \ge 0$. Dualizing at constant $S$ shows that $U(S, V)$ is convex and minimized at equilibrium.

## Definition

The **maximum entropy principle** states that among all constrained states of an isolated system (fixed $U, V, N$), the unconstrained equilibrium state maximizes $S_{\text{tot}}$ ($\text{J/K}$). The equivalent **minimum energy principle** states that at fixed $(S, V, N)$, equilibrium minimizes $U_{\text{tot}}$ ($\text{J}$). Stability requires $C_V > 0$ and $\kappa_T > 0$.

## Derivation

To show equivalence of the maximum entropy and minimum energy principles, suppose a system at fixed $S$ were in equilibrium at some state $X$ that did *not* minimize $U$. Then we could extract mechanical work $\Delta W > 0$ by lowering $U$ at constant $S$ and immediately feed that work back into the system as heat (for example via friction), raising its entropy at the original total energy $U$. That would contradict the assumption that $S$ was already maximal at fixed $U$. Algebraically, for a perturbation $\delta U$ between two identical halves of a uniform system, expanding $S(U + \delta U) + S(U - \delta U) \le 2S(U)$ to second order gives $(\partial^2 S/\partial U^2)_V (\delta U)^2 \le 0$. Using $(\partial S/\partial U)_V = 1/T$ and $(\partial U/\partial T)_V = C_V$ gives $(\partial^2 S/\partial U^2)_V = -1/(T^2 C_V) \le 0$, proving $C_V \ge 0$.

## Worked example

An isolated rigid cylinder of total volume $V_{\text{tot}} = 0.060\text{ m}^3$ is divided by a movable diathermal piston. Chamber 1 holds $n_1 = 2.0\text{ mol}$ of monatomic ideal gas ($C_{V,1} = \frac{3}{2}R$) initially at $T_1 = 300\text{ K}$ and chamber 2 holds $n_2 = 4.0\text{ mol}$ of monatomic ideal gas initially at $T_2 = 450\text{ K}$. Find the equilibrium temperature $T_f$ and chamber volume $V_{1,f}$.

Total internal energy conservation ($U_1 + U_2 = U_{\text{tot}}$) with $T_{1,f} = T_{2,f} = T_f$ gives
$$T_f = \frac{n_1 T_1 + n_2 T_2}{n_1 + n_2} = \frac{2.0(300) + 4.0(450)}{2.0 + 4.0} = \frac{2400}{6.0} = 400\text{ K}.$$
Mechanical equilibrium $P_1 = P_2$ at common $T_f$ gives $n_1/V_{1,f} = n_2/(V_{\text{tot}} - V_{1,f})$, so
$$V_{1,f} = V_{\text{tot}} \frac{n_1}{n_1 + n_2} = 0.060\text{ m}^3 \times \frac{2.0}{6.0} = 0.020\text{ m}^3.$$
Dimensional check: $T_f$ has units $\text{K}$ and $V_{1,f}$ has units $\text{m}^3$; pressure equality gives $P_1 = 2RT_f/0.020 = 4RT_f/0.040 = P_2$.

## Limiting cases and validity

When $n_2 \gg n_1$, chamber 2 acts as a thermal and pressure reservoir: $T_f \to T_2$ and $P_f \to P_2$, bridging isolated entropy maximization to free-energy minimization in contact with a bath. In self-gravitating astrophysical systems (star clusters, black holes), long-range attractive forces break extensivity and allow negative microcanonical heat capacity $C_V < 0$, where canonical and microcanonical stability diverge.

### Common mistake

Trying to minimize internal energy $U$ for a system in thermal contact with a constant-temperature heat bath ($T = \text{const}$) gives the wrong equilibrium state because entropy is *not* fixed when heat can enter or leave. Minimum energy holds at fixed $S$; at fixed $T$ and $V$, one must minimize Helmholtz free energy $F = U - TS$.

## Related concepts

This lesson builds on Fundamental thermodynamic identity and Convex sets.
