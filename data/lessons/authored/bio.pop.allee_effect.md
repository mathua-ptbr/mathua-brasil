# Allee effect and extinction thresholds

At very low density, individuals may struggle to find mates or cooperators, so per-capita growth declines instead of reaching its maximum. A strong Allee effect creates an unstable threshold below which the population falls to extinction; a weak Allee effect slows growth at low density without producing a positive extinction threshold. These ideas explain why small introduced populations may fail and why recovery from overharvesting can be slow.

## Model assumptions

Consider a single-species continuous model $dN/dt = g(N)$ with $N \ge 0$. A strong Allee effect means $g(N)<0$ for $0<N<A$, $g(A)=0$ at a threshold $A>0$, $g(N)>0$ for $A<N<K$ and $g(K)=0$ at carrying capacity $K>A$. A weak Allee effect has $g(N)>0$ for all small $N>0$ but $g(N)/N$ increasing initially. No migration, age structure or stochastic extinction is included.

## Strong Allee growth model

A standard strong Allee model is $\frac{dN}{dt}=rN\left(\frac{N}{A}-1\right)\left(1-\frac{N}{K}\right)$ with $0<A<K$ and $r>0$. Its equilibria are $N=0$, $N=A$ and $N=K$. For $0<N<A$ the factor $N/A-1$ is negative while $1-N/K$ is positive, so growth is negative. For $A<N<K$ both factors are positive and growth is positive. Above $K$ overcompensation makes growth negative. The threshold $A$ is an unstable equilibrium that separates the basin of extinction from the basin of persistence.

## Extinction threshold and basins of attraction

Linearizing $g(N)=rN(N/A-1)(1-N/K)$ at an equilibrium shows stability. At $N=0$ the small-$N$ expansion is $g(N)\approx -rN$, so 0 is locally stable. At $N=A$ the derivative is $g'(A)=rA(A/A-1)(-1/K)+rA(1/A)(1-A/K)=r(1-A/K)>0$, so $A$ is unstable. At $N=K$ the derivative is $g'(K)=rK(K/A-1)(-1/K)=-r(K/A-1)<0$, so $K$ is locally stable. Thus initial populations below $A$ decay to 0 even if $K$ is large, while initial populations above $A$ grow toward $K$. A small perturbation that pushes $N$ across $A$ changes the long-term fate.

## Derivation

### Maximum growth density and weak Allee effect

For the strong Allee model, total growth is not largest at $K/2$ when $A>0$. Differentiating $h(N)=N(N/A-1)(1-N/K)$ gives $h'(N)=0$ equivalent to $3N^2-2(A+K)N+AK=0$. The larger root is $N_*=\frac{A+K+\sqrt{A^2-AK+K^2}}{3}$, which lies between $A$ and $K$ and is the density of maximum absolute growth. As $A\to 0$ this root approaches $2K/3$ for the cubic form with factor $(N/A-1)$ replaced by the limiting linear factor, while for the standard logistic limit without the extra $N$ factor the peak is $K/2$. A weak Allee model such as $dN/dt=rN(1-N/K)\frac{N+B}{B}$ with $B>0$ has positive growth for all $N>0$ but a per-capita rate that increases with $N$ at low density, slowing recovery without an extinction threshold.

## Worked example

Take $r=0.2$ per day, $A=50$ and $K=500$. At $N=25$ the model gives $dN/dt=0.2\cdot 25\cdot(25/50-1)\cdot(1-25/500)=0.2\cdot 25\cdot(-0.5)\cdot(0.95)=-2.375$ individuals per day, so the population declines. At $N=200$ the rate is $0.2\cdot 200\cdot(4-1)\cdot(1-0.4)=0.2\cdot 200\cdot 3\cdot 0.6=72$ individuals per day, so it grows toward $K$. For the maximum growth density, $A=50$ and $K=500$ give discriminant $A^2-AK+K^2=2500-25000+250000=227500$, so $N_*=(550+\sqrt{227500})/3\approx(550+476.96)/3\approx 342.32$, which is above $A$ and below $K$.

## Counterexample and limitations

A common invalid move is to apply the logistic formula to a strong Allee model and claim the population always reaches $K$. At $N=10$ in the example above the population declines despite $K=500$. Another misuse is to treat the Allee threshold as a stable refuge; it is unstable, so remaining exactly at $A$ is mathematically possible only with exact initial condition and no noise. Finally, a weak Allee effect has no positive unstable equilibrium, so citing an extinction threshold for a model whose per-capita growth remains positive near zero is incorrect.

### Common mistake

Students often confuse the Allee threshold $A$ with the carrying capacity $K$ or reverse their stability: $K$ attracts nearby populations while $A$ repels them. When computing $dN/dt$ they also forget the extra factor $N$ in $rN(N/A-1)(1-N/K)$ and evaluate only the per-capita rate. Finally, they assume that the maximum growth density is always $K/2$; with a strong Allee effect the cubic shifts the peak upward toward $K$.

## Related concepts

This lesson builds on logistic growth and carrying capacity. It prepares for harvesting collapse, spruce budworm outbreaks and obligate mutualism dynamics.
