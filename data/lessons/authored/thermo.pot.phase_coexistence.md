# Phase coexistence and Gibbs phase rule

Ice, liquid water and steam can coexist in a single sealed vessel at exactly one temperature and pressure — the triple point — whereas liquid and vapor coexist along a whole curve of boiling points. The **Gibbs phase rule** explains why this geometric structure appears across all of chemistry and materials science by counting intensive variables against the equality constraints of thermal, mechanical and diffusive equilibrium. Inside a coexistence region, the **lever rule** determines exact phase proportions from overall density or composition.

## Gibbs phase rule degrees of freedom

For a non-reacting thermodynamic system with $C$ independent chemical components distributed among $\Phi$ coexisting phases, the number of independently variable intensive parameters (the **variance** or degrees of freedom $F$) is
$$F = C - \Phi + 2.$$
For a pure substance ($C = 1$): one phase ($\Phi = 1$) gives $F = 2$ (an area in the $P$-$T$ plane), two phases ($\Phi = 2$) give $F = 1$ (a coexistence curve $P(T)$) and three phases ($\Phi = 3$) give $F = 0$ (an isolated triple point). Four phases cannot coexist in equilibrium for $C = 1$ since $F \ge 0$.

## Chemical potential equality across coexisting phases

Two phases $\alpha$ and $\beta$ coexist in stable equilibrium when their intensive driving forces match across the interface:
$$T^{\alpha} = T^{\beta}, \qquad P^{\alpha} = P^{\beta}, \qquad \mu_i^{\alpha} = \mu_i^{\beta}\quad (i = 1, \dots, C).$$
Away from coexistence, the thermodynamically stable phase of a pure substance is the one with strictly smaller chemical potential $\mu(T, P) = G/n$.

## Lever rule for two-phase mixtures

Inside a two-phase liquid-vapor region at fixed $(T, P)$, any overall molar volume $v$ between saturated liquid $v_L$ and saturated vapor $v_V$ splits into vapor fraction $f_V$ and liquid fraction $f_L = 1 - f_V$ obeying $v = f_L v_L + f_V v_V$:
$$f_V = \frac{v - v_L}{v_V - v_L}, \qquad f_L = \frac{v_V - v}{v_V - v_L}.$$

## Definition

In the **Gibbs phase rule** $F = C - \Phi + 2$, $C$ is the number of independent chemical components, $\Phi$ is the number of distinct homogeneous phases in equilibrium and $F \ge 0$ is the number of independent intensive degrees of freedom (all dimensionless integers). In the **lever rule**, $f_V, f_L \in [0, 1]$ are dimensionless mole or mass fractions.

## Derivation

Each of the $\Phi$ phases is characterized by $T$, $P$ and $C - 1$ independent mole fractions (since $\sum_{i=1}^C x_i^{\alpha} = 1$). Wait: if all phases share the same $T$ and $P$ (thermal and mechanical equilibrium), there are $2 + \Phi(C - 1)$ total intensive variables left. Diffusive equilibrium requires chemical potential equality across all $\Phi$ phases for each component $i$: $\mu_i^{(1)} = \mu_i^{(2)} = \dots = \mu_i^{(\Phi)}$, supplying $C(\Phi - 1)$ independent equations. Subtracting constraints from variables gives
$$F = [2 + \Phi(C - 1)] - C(\Phi - 1) = 2 + \Phi C - \Phi - C\Phi + C = C - \Phi + 2.$$
If $r$ independent chemical reactions equilibrate among species, each reaction adds one constraint $\sum_i \nu_i \mu_i = 0$, reducing $C$ to $C_{\text{eff}} = C - r$.

## Worked example

First, find the degrees of freedom $F$ for a binary alloy ($C = 2$) with three coexisting solid and liquid phases ($\Phi = 3$). Second, a sealed tank at $373\text{ K}$ holds saturated water with overall specific volume $v = 0.420\text{ m}^3/\text{kg}$, where $v_L = 0.001\text{ m}^3/\text{kg}$ and $v_V = 1.677\text{ m}^3/\text{kg}$. Find the vapor mass fraction $f_V$.

By the Gibbs phase rule:
$$F = C - \Phi + 2 = 2 - 3 + 2 = 1.$$
Thus pressure or temperature (but not both independently) may be varied while preserving three-phase coexistence. By the lever rule:
$$f_V = \frac{v - v_L}{v_V - v_L} = \frac{0.420 - 0.001}{1.677 - 0.001} = \frac{0.419}{1.676} = 0.250.$$
Dimensional check: $(\text{m}^3/\text{kg})/(\text{m}^3/\text{kg}) = 1$, giving $25.0\%$ vapor and $75.0\%$ liquid by mass.

## Limiting cases and validity

When $v \to v_L$, the lever rule gives $f_V \to 0$ (all liquid); when $v \to v_V$, $f_V \to 1$ (all vapor). When pressure is fixed externally (condensed-phase diagrams at $P = 1\text{ atm}$), one degree of freedom is spent, yielding the condensed phase rule $F' = C - \Phi + 1$. If additional external fields such as magnetic field $B$ or electric field $E$ affect phase stability, the constant 2 increases by the number of extra intensive fields.

### Common mistake

Using the *total* number of chemical species instead of *independent* components when reactions occur gives the wrong variance $F$. For $\text{CaCO}_3(s) \rightleftharpoons \text{CaO}(s) + \text{CO}_2(g)$, there are 3 species minus 1 equilibrium reaction so $C = 2$ and $\Phi = 3$, yielding $F = 2 - 3 + 2 = 1$ (a unique $\text{CO}_2$ equilibrium pressure at each $T$).

## Related concepts

This lesson builds on Extensivity and the Gibbs-Duhem relation. It leads directly to Clausius-Clapeyron coexistence slope.
