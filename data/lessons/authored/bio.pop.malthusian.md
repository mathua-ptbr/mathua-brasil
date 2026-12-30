# Exponential population growth and doubling time

A closed population whose per-capita birth rate exceeds its per-capita death rate by a constant fraction grows or decays exponentially. The doubling time depends only on the net per-capita rate and is independent of the initial population size. This lesson treats the continuous exponential law, its discrete geometric counterpart and the relation between net growth rate, half-life and doubling time.

## Model assumptions

The continuous model assumes a closed population with no migration, unlimited resources, no density dependence and a constant per-capita rate $r = b - d$ in units of inverse time. $N(t)$ is the population size at time $t \ge 0$ and $N_0 > 0$ is the initial size. The discrete model assumes generations do not overlap and each generation multiplies the population by the same factor $1 + r$.

## Continuous exponential law and doubling time

With constant per-capita rate $r$ the balance equation is $\frac{dN}{dt} = rN$ with $N(0)=N_0$. Separation of variables gives $\int_{N_0}^{N} \frac{dN}{N} = \int_0^t r\,dt$, hence $N(t)=N_0 e^{rt}$. If $r>0$ the population grows without bound; if $r<0$ it decays toward zero; if $r=0$ it stays at $N_0$. The doubling time solves $N(t_d)=2N_0$, so $e^{rt_d}=2$ and $t_d = \ln 2 / r$ for $r>0$. The initial size cancels, so every exponentially growing population with the same $r$ has the same doubling time.

## Discrete geometric growth

When generations are discrete and the population multiplies by $\lambda = 1+R$ each generation, the recurrence is $N_{t+1} = \lambda N_t$ with $N_0$ given. Iterating gives $N_t = N_0 \lambda^t$ for integer $t \ge 0$. Here $R$ is the proportional increase per generation and $\lambda$ is the finite rate of increase. If $\lambda>1$ the population grows geometrically; if $0<\lambda<1$ it declines to zero. Comparing $\lambda^t$ with $e^{rt}$ shows that the continuous per-capita rate corresponding to a discrete factor $\lambda$ is $r=\ln \lambda$, not $\lambda-1$.

## Derivation

### Net growth rate and half-life

For a decaying exponential with rate $r<0$ write $a=-r>0$. The half-life $t_{1/2}$ solves $N(t_{1/2})=N_0/2$, so $e^{-a t_{1/2}}=1/2$ and $t_{1/2}=\ln 2 / a = \ln 2/(-r)$. Doubling time and half-life share the numerator $\ln 2$ and differ only through the absolute value of the rate. A useful check is the doubling rule of thumb: a rate of $r=0.07$ per unit time gives $t_d \approx 10$ time units because $0.693/0.07 \approx 9.9$. The per-capita rate is an intensive quantity while total births and deaths are extensive and scale with $N$.

## Worked example

In a bacterial culture with $N_0=200$ cells and net per-capita rate $r=0.05$ per hour, the population after $t=10$ hours is $N(10)=200e^{0.05\cdot 10}=200e^{0.5}\approx 329.74$ cells. The doubling time is $t_d=\ln 2/0.05\approx 13.86$ hours. In the discrete model with a 10 percent increase per generation, $N_0=200$ and $t=3$ generations give $N_3=200(1.10)^3=200(1.331)=266.2$ cells. Both models agree qualitatively on growth but differ quantitatively because $\ln(1.10)\approx 0.0953$ is not equal to 0.10.

## Counterexample and limitations

If a population grows exponentially at 5 percent per hour, a prediction of 50 percent growth in 10 hours is wrong because compounding gives $e^{0.5}-1\approx 64.87$ percent. The formula also fails when resources become limiting or when per-capita rates depend on density. Applying $t_d=\ln 2/r$ to a logistic population at its carrying capacity gives a finite number even though growth has stopped; the exponential law requires constant $r$ and no carrying capacity.

### Common mistake

A frequent mistake is to use the percentage rate $R$ directly in $e^{Rt}$ after converting a discrete factor incorrectly, for example writing $e^{0.10t}$ when the true continuous rate is $\ln(1.10)\approx 0.0953$. Another error is to divide by the initial population size when computing a doubling time, but $N_0$ cancels from $e^{rt}=2$. Always state whether the rate is per unit time in continuous time or a per-generation multiplier.

## Related concepts

This lesson builds on separable first-order differential equations. It provides the baseline for logistic growth, age-structured Leslie matrices and Lotka-Volterra predator-prey dynamics.
