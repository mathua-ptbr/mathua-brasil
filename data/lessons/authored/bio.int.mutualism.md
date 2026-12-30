# Obligate and facultative mutualism dynamics

Mutualism occurs when each of two species increases the other's growth or survival. A facultative mutualist can persist alone while an obligate mutualist cannot survive without its partner. Linear mutualism models show two qualitatively different outcomes: stable coexistence when the product of benefit coefficients is below one and unbounded runaway growth when it exceeds one.

## Model assumptions

Let $N_1,N_2\ge 0$ be partner densities. Facultative mutualism is modeled by $\dot N_1=r_1 N_1(1-N_1/K_1+\beta_{12}N_2/K_1)$ and $\dot N_2=r_2 N_2(1-N_2/K_2+\beta_{21}N_1/K_2)$ with $r_i,K_i>0$ and $\beta_{ij}\ge 0$. The benefit is linear in partner density and is added to logistic self-limitation. Obligate mutualism modifies the benefit or removes the single-species positive growth term so that each species declines when its partner is absent. Parameters are constant and space is homogeneous.

## Facultative mutualism equations

In facultative mutualism the per-capita growth of species 1 is $r_1(1-N_1/K_1+\beta_{12}N_2/K_1)$. Self-limitation enters as $-N_1/K_1$ while partner benefit enters as $+\beta_{12}N_2/K_1$. If $N_2=0$ species 1 still grows logistically toward $K_1$ when $0<N_1<K_1$, hence facultative. At low densities the zero-growth isocline of species 1 is $N_1=K_1+\beta_{12}N_2$, which slopes upward: more partner increases the density at which species 1 stops growing. Species 2 has the analogous upward-sloping isocline $N_2=K_2+\beta_{21}N_1$.

## Derivation

### Coexistence and runaway conditions

Solving the two isoclines $N_1-\beta_{12}N_2=K_1$ and $N_2-\beta_{21}N_1=K_2$ gives $N_1^*=\frac{K_1+\beta_{12}K_2}{1-\beta_{12}\beta_{21}}$ and $N_2^*=\frac{K_2+\beta_{21}K_1}{1-\beta_{12}\beta_{21}}$. When $\beta_{12}\beta_{21}<1$ the denominator is positive and the coexistence equilibrium exists. Linear stability of the interior equilibrium is governed by the Jacobian whose determinant is positive proportional to $1-\beta_{12}\beta_{21}$; for $\beta_{12}\beta_{21}<1$ the equilibrium is stable when $\beta_{ij}$ are not too large relative to $r_i$ ratios and the product condition is the standard linear-model runaway threshold. When $\beta_{12}\beta_{21}>1$ the denominator is negative, the isoclines diverge and the linear model predicts runaway growth because mutualistic reinforcement outpaces self-limitation. When the product equals one the system is degenerate; nonlinear saturation is then required to bound the population.

## Obligate mutualism and Allee thresholds

In obligate mutualism each species has negative growth when its partner is absent. A minimal model adds a positive baseline death rate or multiplies growth by partner-dependent terms, for example $\dot N_1=r_1N_1(-a_1+\beta_{12}N_2)(1-N_1/K_1)$ with $a_1>0$. When $N_2=0$ species 1 declines toward extinction. A positive survival threshold requires $N_2>a_1/\beta_{12}$, and species 2 requires $N_1>a_2/\beta_{21}$. The two nullclines can intersect at a positive unstable threshold and a positive stable equilibrium similar to a two-species Allee effect. Small partner densities below threshold lead to joint extinction while larger densities support persistence. This explains why introducing only one obligate partner cannot establish the mutualism.

## Worked example

Take $r_1=0.5$, $r_2=0.4$, $K_1=100$, $K_2=80$, $\beta_{12}=0.4$ and $\beta_{21}=0.3$. Then $\beta_{12}\beta_{21}=0.12<1$. The coexistence equilibrium is $N_1^*=\frac{100+0.4\cdot 80}{1-0.12}=\frac{132}{0.88}=150$ and $N_2^*=\frac{80+0.3\cdot 100}{0.88}=\frac{110}{0.88}=125$. Both species exceed their partner-free carrying capacities $K_i$ because mutualistic benefits raise equilibrium densities above the single-species levels. If $\beta_{12}=2$ and $\beta_{21}=0.6$, the product is $1.2>1$ and the linear model has no positive coexistence equilibrium, predicting runaway instead.

## Counterexample and limitations

The linear mutualism model is structurally unrealistic past $\beta_{12}\beta_{21}=1$ because actual populations cannot grow without bound. Saturation of benefits, predator control or resource limitation must be added to close the model. It also does not include cheaters or partner choice, which can erode mutualism over evolutionary time. Finally, fitting $\beta_{ij}$ from field densities at a single equilibrium is non-identifiable: many parameter combinations produce the same $N_i^*$ with different stability properties.

### Common mistake

Students often think mutualism always increases both populations indefinitely as long as $\beta_{ij}>0$. The product condition shows that stable linear coexistence requires $\beta_{12}\beta_{21}<1$; otherwise positive feedback dominates. Another mistake is to apply the same equations to obligate mutualists while allowing a positive carrying capacity with no partner: obligate means single-species growth must be negative, not zero or positive.

## Related concepts

This lesson builds on Lotka-Volterra competition and logistic growth. It connects to Allee effects, community stability and evolutionary stability of cooperation.
