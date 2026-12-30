# SIS dynamics and endemic equilibria

In an SIS model recovered individuals return immediately to the susceptible class because there is no lasting immunity. The population can settle at a positive endemic prevalence whenever transmission exceeds recovery. The endemic level is set by the balance between infection and recovery and approaches a logistic-like form as prevalence grows.

## Model assumptions

Let $S(t)$ and $I(t)$ be susceptible and infectious individuals in a population of constant size $N=S+I$, or let $I(t)$ be infectious count with $S=N-I$. Transmission is $\beta SI/N$ and recovery returns individuals directly to $S$ at rate $\gamma I$. Parameters $\beta>0$ and $\gamma>0$ are constant, mixing is homogeneous and there is no immunity or demography beyond the fixed population size. Equivalently $dI/dt=\beta I(1-I/N)-\gamma I$.

## SIS model with no immunity

The SIS dynamics are $dI/dt=\frac{\beta I(N-I)}{N}-\gamma I=\beta I(1-I/N)-\gamma I=(\beta-\gamma)I-\frac{\beta}{N}I^2$. Susceptibles satisfy $S=N-I$. The state space is $I\in[0,N]$. At $I=0$ the disease-free state has linear growth rate $\beta-\gamma$, so it is stable if $\beta<\gamma$ and unstable if $\beta>\gamma$. At $I=N$ the entire population is infected and $dI/dt=-\gamma N<0$, so the whole population cannot remain endemic because recovery continually returns individuals to susceptibility. The quadratic term represents saturation of transmission as susceptibles become scarce.

## Derivation

### Endemic equilibrium

Setting $dI/dt=0$ with $I>0$ gives $\beta(1-I^*/N)=\gamma$, so $I^*/N=1-\frac{\gamma}{\beta}=1-\frac{1}{R_0}$ where $R_0=\beta/\gamma$. The endemic equilibrium exists as a positive fraction when $\beta>\gamma$. In terms of counts $I^*=N(1-\gamma/\beta)$. Linearizing $f(I)=I[(\beta-\gamma)-\beta I/N]$ gives $f'(0)=\beta-\gamma$ and $f'(I^*)=\beta-\gamma-2\beta I^*/N=-(\beta-\gamma)<0$, so the endemic equilibrium is locally stable when it exists. Thus the model exhibits a transcritical bifurcation at $\beta=\gamma$: for $\beta\le\gamma$ the only equilibria have $I=0$ and for $\beta>\gamma$ a stable positive equilibrium appears.

## Net growth away from equilibrium

At an arbitrary infected count $I$ the instantaneous rate is $dI/dt=(\beta-\gamma)I-\frac{\beta}{N}I^2$. The per-capita rate is $(1/I)dI/dt=\beta(1-I/N)-\gamma$, which decreases linearly with prevalence. This negative density dependence stabilizes the endemic state: above $I^*$ recovery exceeds infection and below $I^*$ infection exceeds recovery. In a small perturbation $I=I^*+u$ with $|u|\ll N$, $du/dt\approx -(\beta-\gamma)u$, so deviations decay at rate $\beta-\gamma$. The same expression shows why treating $R_0$ as constant fails at high prevalence: the effective reproduction number is $R_0(1-I/N)$.

## Worked example

Take $N=1000$, $\beta=0.4$ per day and $\gamma=0.1$ per day. Then $R_0=\beta/\gamma=4$ and the endemic fraction is $1-1/4=0.75$, so $I^*=750$ infectious individuals. At $I=200$ the rate is $dI/dt=(0.4-0.1)\cdot 200-(0.4/1000)\cdot 200^2=60-16=44$ individuals per day, so prevalence grows. At $I=900$ the rate is $0.3\cdot 900-0.0004\cdot 810000=270-324=-54$ individuals per day, so prevalence declines toward 750.

## Counterexample and limitations

The SIS model with homogeneous mixing predicts a smooth approach to endemic prevalence, but real sexually transmitted or hospital infections often show oscillations due to behavioral changes or seasonality. It also ignores the possibility that immunity is partial or temporary, which requires an SIRS model. When $\beta\le\gamma$ there is no positive endemic equilibrium and the formula $1-\gamma/\beta$ is zero or negative; reporting a negative prevalence is invalid. Finally, the model assumes a closed population without births and deaths, so it cannot capture endemic persistence by demographic replenishment of susceptibles when recovery is fast.

### Common mistake

Students often confuse SIS endemic prevalence with SIR final size. In SIS the disease persists indefinitely at $I^*/N=1-\gamma/\beta$, while in SIR the infected class eventually goes to zero. Another error is to use $I^*=N(1-\beta/\gamma)$ and reverse the ratio. Finally, they may think increasing recovery rate always lowers endemic prevalence linearly; it does until $\gamma=\beta$, at which point the equilibrium disappears discontinuously in derivative behavior at threshold.

## Related concepts

This lesson builds on R0 threshold and logistic dynamics. It leads to SEIR models, endemic SIR with demography and vaccination in recurrent infections.
