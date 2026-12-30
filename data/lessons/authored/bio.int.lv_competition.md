# Lotka-Volterra competition and competitive exclusion

When two species share limiting resources, each suppresses its own growth more strongly than it suppresses the other only under specific parameter combinations. Lotka-Volterra competition captures this with linear competition coefficients in logistic equations. Nullcline geometry gives the coexistence and competitive exclusion criteria and shows why a species that can invade a resident monoculture displaces it.

## Model assumptions

Let $N_1,N_2\ge 0$ be the densities of two competing species. Each grows logistically with carrying capacity $K_i>0$ and intrinsic rate $r_i>0$. Interspecific competition is measured by $\alpha_{12}\ge 0$ (effect of species 2 on species 1) and $\alpha_{21}\ge 0$ (effect of species 1 on species 2). The equations are $\dot N_1=r_1 N_1(1-(N_1+\alpha_{12}N_2)/K_1)$ and $\dot N_2=r_2 N_2(1-(N_2+\alpha_{21}N_1)/K_2)$.

## Derivation

### Lotka-Volterra competition equations

The per-capita growth of species 1 is $r_1(1-N_1/K_1-\alpha_{12}N_2/K_1)$. Setting it to zero gives the zero-growth isocline $N_1=K_1-\alpha_{12}N_2$, a descending line joining $(K_1,0)$ to $(0,K_1/\alpha_{12})$. Species 2 has isocline $N_2=K_2-\alpha_{21}N_1$ joining $(0,K_2)$ to $(K_2/\alpha_{21},0)$. On the species-1 isocline $\dot N_1=0$; below and left of it species 1 grows, while above and right it declines. The isoclines divide the positive quadrant into regions of sign patterns for the two growth rates.

## Nullclines and coexistence criteria

The coexistence equilibrium solves $N_1+\alpha_{12}N_2=K_1$ and $\alpha_{21}N_1+N_2=K_2$. Solving gives $N_1^*=\frac{K_1-\alpha_{12}K_2}{1-\alpha_{12}\alpha_{21}}$ and $N_2^*=\frac{K_2-\alpha_{21}K_1}{1-\alpha_{12}\alpha_{21}}$ when $\alpha_{12}\alpha_{21}\ne 1$. Coexistence requires both numerators positive, so $\frac{K_1}{K_2}>\alpha_{12}$ and $\frac{K_2}{K_1}>\alpha_{21}$. When both species limit themselves more than each other, $\alpha_{12}<K_1/K_2$ and $\alpha_{21}<K_2/K_1$, the isoclines cross and the coexistence equilibrium is stable. If one species has a larger carrying capacity and weak interspecific effect, the other is excluded depending on the isocline configuration.

## Competitive exclusion and invasion fitness

Species 1 can invade a resident population of species 2 at its carrying capacity $N_2=K_2$ if its per-capita growth rate there is positive: $r_1(1-\alpha_{12}K_2/K_1)>0$, which is equivalent to $\alpha_{12}K_2<K_1$. Symmetrically species 2 invades resident species 1 if $\alpha_{21}K_1<K_2$. If species 1 can invade but species 2 cannot, species 2 is competitively excluded and species 1 reaches $K_1$. This invasion criterion is more robust than comparing carrying capacities alone because it includes the competition coefficients and the resident equilibrium. The principle of competitive exclusion says that two species competing for the same single limiting resource with identical trade-offs cannot coexist indefinitely.

## Worked example

Take $K_1=1000$, $K_2=800$, $\alpha_{12}=0.2$ and $\alpha_{21}=0.3$. The coexistence equilibrium is $N_1^*=\frac{1000-0.2\cdot 800}{1-0.2\cdot 0.3}=\frac{840}{0.94}\approx 893.62$ and $N_2^*=\frac{800-0.3\cdot 1000}{0.94}=\frac{500}{0.94}\approx 531.91$. Both are positive. With $r_1=0.4$, the invasion growth rate of species 1 at $N_2=800$ is $0.4(1-0.2\cdot 800/1000)=0.4(1-0.16)=0.336>0$. With $r_2=0.3$, species 2's invasion growth rate at $N_1=1000$ is $0.3(1-0.3\cdot 1000/800)=0.3(1-0.375)=0.1875>0$. Both can invade, consistent with stable coexistence.

## Counterexample and limitations

Competitive exclusion can reverse when resources fluctuate or when species occupy different niches not captured by constant coefficients. The model also fails when $\alpha_{12}\alpha_{21}=1$, because the isoclines are parallel or coincident and no unique interior equilibrium exists. When one species is at zero density its per-capita growth rate is still evaluated at the resident density of the other species; the boundary equilibrium can be stable and represents exclusion. Finally, the linear isocline assumption ignores nonlinear functional responses and Allee effects.

### Common mistake

Students often claim the species with larger $K$ always wins. In the example $K_1>K_2$ and species 1 has the larger equilibrium, but with a large $\alpha_{21}$ species 2 could exclude species 1 despite a smaller carrying capacity. Another mistake is to treat $\alpha_{12}K_2<K_1$ and $\alpha_{21}K_1<K_2$ as the condition for exclusion; those inequalities are exactly the coexistence and mutual-invasion condition.

## Related concepts

This lesson builds on logistic growth and nullcline geometry. It leads to community Jacobian stability, May's complexity bound and mutualism models.
