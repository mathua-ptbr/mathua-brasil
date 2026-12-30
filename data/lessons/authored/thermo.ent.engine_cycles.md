# Otto, Diesel and Brayton thermodynamic cycles

Practical internal-combustion engines and gas turbines do not follow Carnot isotherms because transferring heat rapidly at constant temperature is mechanically impractical. Instead, spark-ignition cars follow the **Otto cycle**, compression-ignition engines follow the **Diesel cycle** and jet turbines follow the **Brayton cycle**. Idealized air-standard models treat the working fluid as an ideal gas with constant $\gamma$, turning each cycle into four closed-form reversible steps whose efficiencies depend directly on geometric compression or pressure ratios.

## Air-standard Otto cycle thermal efficiency

The Otto cycle consists of isentropic compression ($1 \to 2$, compression ratio $r = V_1/V_2$), isochoric heat addition ($2 \to 3$), isentropic expansion ($3 \to 4$) and isochoric heat rejection ($4 \to 1$). Its efficiency depends solely on $r$ and $\gamma$:
$$\eta_{\text{Otto}} = 1 - \frac{1}{r^{\gamma - 1}}.$$

## Brayton cycle efficiency from pressure ratio

The Brayton cycle (used in gas turbines) replaces the two isochors with two isobars: isentropic compression from $P_1$ to $P_2$ (pressure ratio $r_p = P_2/P_1$), isobaric heat addition, isentropic turbine expansion back to $P_1$ and isobaric heat rejection. Its thermal efficiency is
$$\eta_{\text{Brayton}} = 1 - r_p^{(1 - \gamma)/\gamma}.$$

## Diesel cycle cutoff ratio and work output

In the Diesel cycle, fuel ignites at constant pressure as the volume expands from $V_2$ to $V_3$, defining the **cutoff ratio** $r_c = V_3 / V_2 > 1$ alongside the compression ratio $r = V_1 / V_2$. Its efficiency is
$$\eta_{\text{Diesel}} = 1 - \frac{1}{r^{\gamma - 1}}\left[\frac{r_c^{\gamma} - 1}{\gamma(r_c - 1)}\right].$$
Because $(r_c^\gamma - 1)/[\gamma(r_c - 1)] > 1$ for $r_c > 1$, an Otto engine is more efficient than a Diesel engine at the same $r$, though real Diesels operate at much higher $r$ without fuel knock.

## Definition

The **compression ratio** is $r = V_{\max}/V_{\min} > 1$, the **pressure ratio** is $r_p = P_{\max}/P_{\min} > 1$ and the **cutoff ratio** is $r_c = V_3/V_2 \ge 1$ (all dimensionless). Cycle thermal efficiency $\eta = W_{\text{net}}/Q_{\text{in}}$ is dimensionless, with $W_{\text{net}} = Q_{\text{in}} - Q_{\text{out}}$ in $\text{J}$ and adiabatic index $\gamma = C_P/C_V > 1$.

## Derivation

For the Otto cycle, heat enters along the isochor $2 \to 3$ as $Q_{\text{in}} = n C_V (T_3 - T_2)$ and leaves along $4 \to 1$ as $Q_{\text{out}} = n C_V (T_4 - T_1)$. Thus
$$\eta_{\text{Otto}} = 1 - \frac{Q_{\text{out}}}{Q_{\text{in}}} = 1 - \frac{T_4 - T_1}{T_3 - T_2}.$$
Along the two isentropic legs with $V_1/V_2 = V_4/V_3 = r$, we have $T_2 = T_1 r^{\gamma - 1}$ and $T_3 = T_4 r^{\gamma - 1}$. Factoring $r^{\gamma - 1}$ from the denominator gives
$$T_3 - T_2 = r^{\gamma - 1}(T_4 - T_1) \implies \eta_{\text{Otto}} = 1 - \frac{1}{r^{\gamma - 1}}.$$
An identical derivation for the Brayton cycle using $Q_{\text{in}} = n C_P (T_3 - T_2)$, $Q_{\text{out}} = n C_P (T_4 - T_1)$ and $T_2/T_1 = T_3/T_4 = r_p^{(\gamma-1)/\gamma}$ produces $\eta_{\text{Brayton}} = 1 - r_p^{(1-\gamma)/\gamma}$.

## Worked example

An air-standard Otto engine operates with diatomic air ($\gamma = 1.4$), compression ratio $r = 8.0$ and heat input $Q_{\text{in}} = 1500\text{ J}$ per cycle. Compute $\eta_{\text{Otto}}$ and the net work $W_{\text{net}}$ per cycle.

Evaluate $r^{\gamma - 1} = 8.0^{0.4} = (2^3)^{0.4} = 2^{1.2} \approx 2.2974$:
$$\eta_{\text{Otto}} = 1 - \frac{1}{2.2974} = 1 - 0.4353 = 0.5647\text{ (56.5\%)}.$$
The net work output per cycle is
$$W_{\text{net}} = \eta_{\text{Otto}} Q_{\text{in}} = 0.5647 \times 1500\text{ J} = 847.1\text{ J}.$$
Dimensional check: $r$ and $\gamma$ are dimensionless, giving dimensionless $\eta_{\text{Otto}}$ and work in $\text{J}$.

## Limiting cases and validity

In the limit $r_c \to 1^+$ (vanishing constant-pressure burn duration), L'Hopital's rule gives $(r_c^\gamma - 1)/[\gamma(r_c - 1)] \to 1$, so the Diesel efficiency reduces smoothly to the Otto efficiency. As $r \to 1$ (no compression), $\eta_{\text{Otto}} \to 0$. All three efficiencies stay strictly below the Carnot efficiency $1 - T_{\min}/T_{\max}$ because heat is absorbed over a rising temperature interval rather than at a single peak temperature $T_{\max}$. Real engines fall further below air-standard values due to friction, heat loss through cylinder walls and temperature-dependent $\gamma(T)$.

### Common mistake

Comparing an Otto engine's efficiency $1 - r^{1-\gamma}$ directly against $1 - T_1/T_3$ and assuming they should match overlooks that $T_2 = T_1 r^{\gamma-1} < T_3$; the Otto efficiency equals $1 - T_1/T_2$, which is strictly smaller than the Carnot limit $1 - T_1/T_3$.

## Related concepts

This lesson builds on Carnot cycle and reversible efficiency and Adiabatic processes and polytropic relations.
