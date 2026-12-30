# Hysteresis and multistable ecological outbreaks

The spruce budworm system couples logistic forest insect growth to predation by birds that saturates at high budworm density. Because the predation term is sigmoidal, the system can have two stable equilibria: a low-density refuge and a high-density outbreak. Changing forest conditions can move the system across a fold and produce hysteresis, where the outbreak persists until conditions improve well beyond the threshold that triggered it.

## Model assumptions

Let $N$ be budworm density and model $\frac{dN}{dt}=rN\left(1-\frac{N}{K}\right)-\frac{SN^2}{B^2+N^2}$, where $r>0$ is insect growth rate, $K>0$ is foliage carrying capacity, $S>0$ is maximum avian predation rate and $B>0$ is the half-saturation density. Birds respond quickly relative to budworm dynamics; no spatial dispersal or age structure is included.

## Spruce budworm model with avian predation

The net growth function is $g(N)=rN(1-N/K)-S N^2/(B^2+N^2)$. The first term is logistic recruitment and the second term is a Type III predation loss that is small when $N\ll B$ and approaches $S$ when $N\gg B$. Per-capita net growth is $g(N)/N = r(1-N/K)-SN/(B^2+N^2)$. The predation fraction of its maximum is $N^2/(B^2+N^2)$, which equals one half at $N=B$. At $N=0$ growth is zero; small positive densities grow at per-capita rate $r$ if predation is negligible, which corresponds to the budworm refuge.

## Bistability and hysteresis loops

Depending on parameters, $g(N)=0$ can have three positive roots: a low stable refuge $N_L$, an unstable threshold $N_M$ and a high stable outbreak $N_H$. The stable roots have $g'(N)<0$ and the threshold has $g'(N)>0$. As forest carrying capacity $K$ increases, the refuge and threshold move closer and annihilate in a saddle-node bifurcation, after which the population jumps to the outbreak state. If $K$ is then decreased, the outbreak branch persists past the original trigger until a second fold removes it. This dependence on history is hysteresis: the state is not a single-valued function of current forest conditions.

## Derivation

### Outbreak threshold and relaxation to refuge

The unstable middle root is the outbreak threshold. For densities below it the population relaxes toward the refuge; above it the population grows toward the outbreak equilibrium. Linearizing near a stable root $N^*$ gives decay rate $\lambda = g'(N^*)$. Because $g'(N_L)$ is negative, small disturbances below the threshold decay at rate $|g'(N_L)|$. The relaxation time grows as the threshold is approached from below because the stable and unstable roots approach each other at the fold. Predation saturation is the mechanism that makes the threshold possible: without the sigmoidal term, logistic growth has only one positive equilibrium.

## Worked example

Take $r=0.5$, $K=1200$, $S=100$ and $B=50$. At $N=400$ logistic recruitment is $0.5\cdot 400\cdot(1-400/1200)=0.5\cdot 400\cdot(2/3)=133.33$, while predation is $100\cdot 160000/(2500+160000)=98.46$, so $dN/dt=34.87>0$ and the population increases toward an outbreak state. At $N=80$ recruitment is $0.5\cdot 80\cdot(1-80/1200)=37.33$ while predation is $100\cdot 6400/(2500+6400)=45.71$, so $dN/dt=-8.38$ and the population declines toward a refuge. The two signs show that a threshold lies between 80 and 400. At $N=B=50$ the predation fraction is $50^2/(50^2+50^2)=0.5$.

## Counterexample and limitations

Hysteresis requires a fold in both directions; a model with a single stable equilibrium cannot show it. If avian predation is replaced by a linear term proportional to $N$, the equation reduces to logistic growth with a shifted carrying capacity, so no refuge-outbreak bistability appears. Also, if $B$ is large relative to $K$, predation is weak across the relevant range and the unstable root disappears. Finally, the simple deterministic model ignores spatial synchrony, which can smooth a local jump but does not remove the underlying fold structure.

### Common mistake

Students often call the middle equilibrium a stable threshold and predict that a population near it stays there. It is unstable: perturbations either fall to the refuge or rise to the outbreak. Another mistake is to treat the fold values of $K$ as the same for the up-jump and down-jump; hysteresis means the two thresholds differ. Finally, they may confuse $S$ with the predation rate at density $N$; $S$ is only the limiting maximum as $N\to\infty$.

## Related concepts

This lesson builds on the logistic equation and harvesting bifurcations. It connects to Allee thresholds and to bifurcation theory for one-dimensional maps and flows.
