# Logistic growth and carrying capacity

Resources cannot support indefinite exponential growth. The logistic equation adds a density-dependent penalty proportional to population size so that growth slows as the population approaches a carrying capacity. The model produces a sigmoid curve and introduces the carrying capacity as an attracting equilibrium for positive initial populations.

## Model assumptions

The logistic model assumes a closed population with per-capita growth rate $r(N)=r(1-N/K)$, where the intrinsic rate $r>0$ and carrying capacity $K>0$ are constant. The state $N(t)$ is nonnegative and time is continuous. The per-capita rate decreases linearly with density, becomes zero at $N=K$ and is negative above $K$. No time delay, Allee effect or stochasticity is included.

## Logistic equation and carrying capacity

The equation is $\frac{dN}{dt}=rN\left(1-\frac{N}{K}\right)$. Its equilibria solve $rN(1-N/K)=0$, giving $N=0$ and $N=K$. For $0<N<K$ the derivative is positive; for $N>K$ it is negative. Linearizing $f(N)=rN(1-N/K)$ gives $f'(N)=r(1-2N/K)$. At $N=0$ the eigenvalue is $r>0$, so extinction is unstable. At $N=K$ the eigenvalue is $-r<0$, so the carrying capacity is locally asymptotically stable. The per-capita growth rate $r(1-N/K)$ is maximal at low density and declines to zero at $K$.

## Closed-form logistic solution

Separate variables in $\frac{dN}{N(1-N/K)}=r\,dt$ and use partial fractions $\frac{K}{N(K-N)}=\frac{1}{N}+\frac{1}{K-N}$. Integration gives $\ln\frac{N}{K-N}=rt+C$. Imposing $N(0)=N_0$ with $0<N_0<K$ yields $N(t)=\frac{K}{1+A e^{-rt}}$ where $A=\frac{K-N_0}{N_0}>0$. As $t\to\infty$ the term $A e^{-rt}\to 0$ and $N(t)\to K$. The inflection point occurs at $N=K/2$, where absolute growth $dN/dt$ is maximized at $rK/4$.

## Derivation

### Time to a target fraction and density dependence

To find when $N$ reaches a fraction $f$ of carrying capacity solve $f=\frac{1}{1+A e^{-rt}}$. Rearrangement gives $e^{rt}=A\frac{f}{1-f}$ and therefore $t=\frac{1}{r}\ln\left(\frac{K-N_0}{N_0}\frac{f}{1-f}\right)$. The expression requires $N_0 < fK$, otherwise the population is already above the target and no positive solution exists. The instantaneous growth rate at density $N$ is $rN(1-N/K)$, which vanishes at $K$ and is negative above $K$. Density dependence is the source of self-regulation and of the sensitivity of recovery time to $r$.

## Worked example

Let $K=1000$, $N_0=100$ and $r=0.5$ per day. Then $A=(1000-100)/100=9$ and $N(t)=1000/(1+9e^{-0.5t})$. After 4 days, $N(4)=1000/(1+9e^{-2})\approx 1000/(1+1.218)=450.8$. To reach 75 percent of carrying capacity, $t=\frac{1}{0.5}\ln\left(9\cdot \frac{0.75}{0.25}\right)=2\ln 27\approx 6.59$ days. At $N=500$ the growth rate is $0.5\cdot 500\cdot 0.5=125$ individuals per day, which equals $rK/4=125$.

## Counterexample and limitations

The logistic model predicts recovery from any positive initial population, so it cannot describe a strong Allee effect where small populations decline to extinction. It also assumes that $r$ and $K$ stay constant and that density dependence acts without delay; delayed density dependence can generate cycles or chaos. Using $N(t)=K/(1+A e^{-rt})$ with $N_0>K$ is invalid because $A$ becomes negative and the expression has a singularity at finite time if extended carelessly. For $N_0>K$ the same algebraic form still works with $A=(K-N_0)/N_0\in(-1,0)$ and the solution declines monotonically toward $K$ without any finite-time singularity.

### Common mistake

Students often think the logistic growth rate $dN/dt$ is maximized at $N=K/2$ regardless of the initial condition; this is true for the symmetric logistic curve, but the maximum sustainable harvest per unit time is $rK/4$ only when harvest keeps the stock near $K/2$. Another mistake is to interpret $K$ as a ceiling that instantaneously stops growth rather than an attracting equilibrium approached asymptotically. Finally, confusing the intrinsic rate $r$ with the realized per-capita rate $r(1-N/K)$ leads to wrong doubling times away from low density.

## Related concepts

This lesson builds on exponential population growth. It underpins harvesting models, the Allee effect, Lotka-Volterra competition and the Fisher-KPP reaction-diffusion equation.
