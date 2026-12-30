# Refrigerators, heat pumps and coefficients of performance

Running a heat engine cycle in reverse consumes external mechanical work to pump heat uphill from a cold space to a warm environment. The same physical cycle acts as a refrigerator when our goal is removing heat $Q_C$ from the cold interior, or as a heat pump when our goal is delivering heat $Q_H$ into a warm building. Because useful heat moved can exceed the work invested, performance is measured by a coefficient of performance (COP) rather than an efficiency bounded by unity.

## Refrigerator coefficient of performance

A refrigerator absorbs heat $Q_C > 0$ from a cold reservoir at $T_C$, consumes mechanical work $W > 0$ and rejects $Q_H = Q_C + W$ to a warm reservoir at $T_H$. Its **coefficient of performance** is the ratio of cooling extracted to work spent:
$$\text{COP}_R = \frac{Q_C}{W} = \frac{Q_C}{Q_H - Q_C}.$$

## Heat pump coefficient of performance

A heat pump uses the identical energy balance $Q_H = Q_C + W$ with the warm reservoir as the desired output:
$$\text{COP}_{\text{HP}} = \frac{Q_H}{W} = \frac{Q_C + W}{W} = \text{COP}_R + 1.$$
Because $\text{COP}_{\text{HP}} > 1$ for any real heat pump, it delivers strictly more thermal energy to a room than direct resistive heating ($\text{COP} = 1$) using the same electrical work.

## Carnot COP bounds and cooling power

For a reversible Carnot refrigerator or heat pump, $Q_C/Q_H = T_C/T_H$, yielding the upper bounds
$$\text{COP}_{R,\max} = \frac{T_C}{T_H - T_C}, \qquad \text{COP}_{\text{HP},\max} = \frac{T_H}{T_H - T_C}.$$
For steady cooling rate $\dot{Q}_C$ (in watts), the minimum mechanical power required is $\dot{W}_{\min} = \dot{Q}_C (T_H - T_C) / T_C$.

## Definition

**Coefficient of performance** ($\text{COP}_R$ or $\text{COP}_{\text{HP}}$) is a dimensionless positive ratio of desired thermal energy transfer ($Q_C$ or $Q_H$, in $\text{J}$) to external work input ($W_{\text{in}} > 0$, in $\text{J}$). Energy conservation over a cycle gives $Q_H = Q_C + W_{\text{in}}$, where $W_{\text{in}} = -W_{\text{by}}$ relative to the engine sign convention $\Delta U = Q - W_{\text{by}}$.

## Derivation

For any reversed cycle operating between $T_C$ and $T_H$, the first law gives $W_{\text{in}} = Q_H - Q_C$. By the second law (Clausius inequality), the total entropy change of the reservoirs per cycle must satisfy
$$\Delta S_{\text{tot}} = \frac{Q_H}{T_H} - \frac{Q_C}{T_C} \ge 0 \implies \frac{Q_H}{Q_C} \ge \frac{T_H}{T_C}.$$
Subtracting 1 from both sides gives $(Q_H - Q_C)/Q_C \ge (T_H - T_C)/T_C$, which inverts to
$$\text{COP}_R = \frac{Q_C}{Q_H - Q_C} \le \frac{T_C}{T_H - T_C}.$$
Adding 1 to both sides immediately yields $\text{COP}_{\text{HP}} = \text{COP}_R + 1 \le T_H / (T_H - T_C)$, with equality precisely when $\Delta S_{\text{tot}} = 0$ (reversible Carnot operation).

## Worked example

A Carnot refrigerator keeps a cold chamber at $T_C = 250\text{ K}$ in a room at $T_H = 300\text{ K}$ while removing heat at rate $\dot{Q}_C = 600\text{ W}$. Find $\text{COP}_{R,\max}$, the minimum electrical power input $\dot{W}_{\min}$ and the rate of heat rejected to the room $\dot{Q}_H$.

First compute the Carnot refrigerator COP:
$$\text{COP}_{R,\max} = \frac{T_C}{T_H - T_C} = \frac{250\text{ K}}{300\text{ K} - 250\text{ K}} = \frac{250}{50} = 5.0.$$
The minimum power input and heat rejection rate are
$$\dot{W}_{\min} = \frac{\dot{Q}_C}{\text{COP}_{R,\max}} = \frac{600\text{ W}}{5.0} = 120\text{ W}, \qquad \dot{Q}_H = \dot{Q}_C + \dot{W}_{\min} = 600\text{ W} + 120\text{ W} = 720\text{ W}.$$
Dimensional check: $\text{K}/\text{K} = 1$ for COP and $\text{W}/1 = \text{W}$ for power; note $\dot{Q}_H/\dot{W}_{\min} = 720/120 = 6.0 = \text{COP}_R + 1$.

## Limiting cases and validity

As $T_H - T_C \to 0$, both $\text{COP}_{R,\max}$ and $\text{COP}_{\text{HP},\max}$ diverge to $+\infty$ because pumping heat across an infinitesimal temperature step requires vanishing work. Conversely, as $T_C \to 0\text{ K}$ at fixed $T_H$, $\text{COP}_{R,\max} \to 0$, showing why cryogenic refrigeration demands huge work per joule extracted. Real vapor-compression refrigerators typically achieve $30\%$ to $60\%$ of the Carnot COP due to throttling losses and finite temperature differences across heat-exchanger coils.

### Common mistake

Computing $\text{COP}_R$ as $1 - T_C/T_H$ (the engine efficiency formula) or swapping $T_C$ and $T_H$ in the numerator confuses a refrigerator with a heat pump or heat engine. Remember: $\text{COP}$ puts the *desired* heat temperature in the numerator ($T_C$ for cooling, $T_H$ for heating) and always divides by $T_H - T_C$.

## Related concepts

This lesson builds on Carnot cycle and reversible efficiency.
