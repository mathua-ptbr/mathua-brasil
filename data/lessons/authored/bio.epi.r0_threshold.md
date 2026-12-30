# Basic reproduction number and epidemic threshold

The basic reproduction number $R_0$ is the expected number of secondary infections produced by one typical infectious individual in a completely susceptible population. For the SIR model it equals transmission rate divided by recovery rate. $R_0$ determines whether an epidemic grows or dies out and sets the critical susceptible fraction below which transmission cannot sustain itself.

## Model assumptions

For the SIR model with transmission coefficient $\beta>0$ and recovery rate $\gamma>0$ in a population of constant size $N$, define $R_0=\beta/\gamma$. In the early phase almost everyone is susceptible so $S/N\approx 1$ and the infected equation linearizes to $dI/dt\approx (\beta-\gamma)I$. The threshold fraction is $s_c=1/R_0=\gamma/\beta$ for the proportion of susceptibles. The same threshold applies to any disease with one infectious class and exponentially distributed infectious period.

## Derivation

### Basic reproduction number R0

In an SIR model an infectious individual makes $\beta$ effective contacts per unit time when the population is fully susceptible. The infectious period has mean $1/\gamma$ because recovery occurs at per-capita rate $\gamma$. Multiplying gives $R_0=\beta\cdot(1/\gamma)=\beta/\gamma$. If $R_0>1$ one case generates more than one new case and an outbreak grows; if $R_0<1$ transmission dies out; if $R_0=1$ the disease is at threshold. The definition assumes a fully susceptible population, so the effective reproduction number at time $t$ is $R_t=R_0 S(t)/N$, not the constant $R_0$.

## Early exponential growth rate

Near the disease-free state $S/N\approx 1$ and $dI/dt=(\beta-\gamma)I$, whose solution is $I(t)=I(0)e^{rt}$ with $r=\beta-\gamma$. Because $R_0=\beta/\gamma$, the growth rate is $r=\gamma(R_0-1)$. If $R_0>1$ then $r>0$ and cases increase exponentially; if $R_0<1$ then $r<0$ and cases decline. Doubling time during early growth is $t_d=\ln 2/r$ when $r>0$. Measuring $r$ and knowing $\gamma$ lets one estimate $R_0=1+r/\gamma$ even if absolute contact rates are hard to measure.

## Critical susceptible fraction

At a given susceptible fraction $s=S/N$, the per-capita growth rate of infected individuals is $\beta s-\gamma=\gamma(R_0s-1)$. It is positive when $s>1/R_0$ and negative when $s<1/R_0$. Thus $s_c=1/R_0=\gamma/\beta$ is the critical susceptible fraction: an epidemic grows while the susceptible proportion exceeds $s_c$ and begins to decline once depletion pushes it below $s_c$. Equivalently the critical immune fraction is $1-s_c=1-1/R_0$, which is the herd immunity threshold. For a disease with $R_0=3$ the critical susceptible fraction is $1/3$ and the herd immunity threshold is $2/3$.

## Worked example

Suppose $\beta=0.5$ per day and $\gamma=0.1$ per day. Then $R_0=0.5/0.1=5$, which exceeds one, so an outbreak grows. The early growth rate is $r=0.5-0.1=0.4$ per day and the doubling time is $\ln 2/0.4\approx 1.73$ days. The critical susceptible fraction is $s_c=1/5=0.2$, so once fewer than 20 percent of the population is susceptible the infected curve declines. The corresponding herd immunity threshold is $1-0.2=0.8$, or 80 percent immune.

## Counterexample and limitations

$R_0$ is not a fixed biological constant of a pathogen; it depends on contact patterns, population density and behavior. For a disease with multiple stages or vectors the simple ratio $\beta/\gamma$ fails and one must compute a next-generation matrix, as in SEIR or vector-borne models. Also, $R_0$ describes transmission in a fully susceptible population; using it directly after vaccination overstates the effective reproduction number. Finally, $R_0=1$ is a sharp threshold only in the deterministic model; near one, stochastic extinction can occur even when $R_0>1$ for a small outbreak.

### Common mistake

Students often treat $R_0$ as a percentage, writing $R_0=300$ percent and then using 300 in formulas that expect 3. Percentages must be converted to decimals or dimensionless ratios. Another mistake is to define $R_0=\beta-\gamma$; that difference is the growth rate, not the reproduction number. Finally, they may confuse the critical susceptible fraction $1/R_0$ with the fraction immune $1-1/R_0$.

## Related concepts

This lesson builds on the SIR model. It leads to the final-size relation, herd immunity, SEIR latency and the next-generation matrix.
