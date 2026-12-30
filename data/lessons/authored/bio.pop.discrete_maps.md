# Discrete-time Ricker and Beverton-Holt models

Many populations reproduce in non-overlapping generations, so abundance is updated by a difference equation rather than a differential equation. The Ricker map allows overcompensation at high density and the Beverton-Holt map produces monotone compensation toward carrying capacity. Both have positive fixed points whose local stability is controlled by a derivative or multiplier.

## Model assumptions

A discrete map has the form $N_{t+1}=F(N_t)$ with $N_t \ge 0$ and $t$ an integer generation. The Ricker map is $N_{t+1}=N_t e^{r(1-N_t/K)}$ with $r>0$ and $K>0$. The Beverton-Holt map is $N_{t+1}=\frac{RN_t}{1+(R-1)N_t/K}$ with $R>1$ and $K>0$. Populations are closed, all individuals reproduce at the same discrete census and parameters are constant.

## Derivation

### Ricker map and density-dependent survival

In the Ricker map $F(N)=N e^{r(1-N/K)}$. At low density $F(N)/N\approx e^r>1$, so the population grows; at $N=K$ the factor $e^{r(1-1)}=1$ gives $F(K)=K$. Unlike the continuous logistic equation, the map is not monotone in $N$ for all $r$: differentiating $F'(N)=e^{r(1-N/K)}(1-rN/K)$ shows $F'$ becomes negative when $N>K/r$, so large densities can crash the next generation. This overcompensation is biologically plausible when a huge cohort depletes food for survivors.

## Beverton-Holt map and compensation

The Beverton-Holt map $F(N)=\frac{RN}{1+(R-1)N/K}$ has fixed point $K$ because $F(K)=\frac{RK}{1+R-1}=K$. Its derivative is $F'(N)=\frac{R}{[1+(R-1)N/K]^2}$. At $N=0$ the derivative is $R>1$ and at $N=K$ it is $F'(K)=\frac{R}{R^2}=\frac{1}{R}\in(0,1)$. Thus $K$ is locally stable for every $R>1$ and the map is increasing, so there are no cycles or chaos. The low-density multiplication factor is $R$ while the asymptotic ceiling is $K$. Compared with Ricker, Beverton-Holt assumes scramble competition without overcompensatory crashes.

## Fixed points and multipliers of discrete maps

For a one-dimensional map $N_{t+1}=F(N_t)$ a fixed point $N^*$ satisfies $F(N^*)=N^*$. If $N_t=N^*+\epsilon_t$ with small $\epsilon_t$, Taylor expansion gives $\epsilon_{t+1}=F'(N^*)\epsilon_t+O(\epsilon_t^2)$. The multiplier $\mu=F'(N^*)$ controls local stability: $|\mu|<1$ attracts nearby orbits and $|\mu|>1$ repels them. For Ricker at $N^*=K$, $F'(K)=1-r$. Therefore $K$ is locally stable when $|1-r|<1$, that is $0<r<2$, neutral at $r=2$ and unstable for $r>2$. This is why Ricker can produce oscillations and chaos whereas Beverton-Holt stays stable.

## Worked example

For the Beverton-Holt map with $R=4$, $K=500$ and $N_0=100$, the next generation is $N_1=\frac{4\cdot 100}{1+3\cdot 100/500}=\frac{400}{1.6}=250$. The next is $N_2=\frac{4\cdot 250}{1+3\cdot 250/500}=\frac{1000}{2.5}=400$, approaching $K=500$. For the Ricker map with $r=1$, $K=500$ and $N_0=100$, $N_1=100 e^{1(1-0.2)}=100e^{0.8}\approx 222.55$. Its fixed-point multiplier is $1-r=0$, so local perturbations around $K$ vanish in one linear step.

## Counterexample and limitations

A common false claim is that every positive discrete population map converges to its fixed point. For Ricker with $r=3$ the multiplier at $K$ is $1-3=-2$, whose magnitude exceeds one, so $K$ is unstable and the orbit can enter a two-cycle or chaos. Another misuse is to apply the continuous logistic formula to Ricker data: the maps have different underlying mechanisms. Finally, computing the multiplier as $F(N)/N$ instead of $F'(N)$ gives the per-capita growth factor, not the local stability derivative.

### Common mistake

Students often evaluate stability at the nonzero fixed point using the biological carrying capacity $K$ but forget to differentiate the exponential factor correctly, stating the Ricker multiplier as $e^r$ or $1+r$. The correct value is $F'(K)=1-r$. Another error is to call Beverton-Holt unstable for large $R$; its multiplier at $K$ is $1/R$, which is always between zero and one.

## Related concepts

This lesson builds on logistic growth and discrete recurrences. It leads to period doubling, chaos and cobweb stability analysis.
