# Kermack-McKendrick SIR epidemic model

The SIR model partitions a closed population into susceptible, infectious and recovered classes. Infection moves individuals from susceptible to infectious at a rate proportional to contacts between the two classes, and recovery moves them to a permanent immune class. The model explains epidemic threshold behavior, the peak of an outbreak and why an epidemic can end before everyone is infected.

## Model assumptions

Let $S(t)$, $I(t)$ and $R(t)$ be nonnegative numbers of susceptible, infectious and recovered individuals in a closed population of constant size $N=S+I+R$. Parameters are transmission coefficient $\beta>0$ and recovery rate $\gamma>0$. The equations are $\dot S=-\beta SI/N$, $\dot I=\beta SI/N-\gamma I$ and $\dot R=\gamma I$. Contacts are homogeneous, recovery is exponential with mean $1/\gamma$, and infection confers permanent immunity. No births, deaths, latency or waning immunity occur.

## Derivation

### Kermack-McKendrick SIR equations

The SIR system is $\frac{dS}{dt}=-\frac{\beta SI}{N}$, $\frac{dI}{dt}=\frac{\beta SI}{N}-\gamma I$ and $\frac{dR}{dt}=\gamma I$. The mass-action incidence term $\beta SI/N$ counts new infections per unit time: each infectious individual makes $\beta/N$ effective contacts per time and a fraction $S/N$ of them are with susceptibles. Summing the three equations gives $\frac{d}{dt}(S+I+R)=0$, so $N$ is conserved. The recovered equation is decoupled once $I$ is known because $R(t)=N-S(t)-I(t)$. The state space is the simplex $S,I,R\ge 0$ with $S+I+R=N$.

## Incidence, recovery and infected balance

The infected class gains $\beta SI/N$ each time unit and loses $\gamma I$. Thus $dI/dt=I(\beta S/N-\gamma)$. When $\beta S/N>\gamma$ infections grow; when $\beta S/N<\gamma$ they decline. The recovery outflow is $\gamma I$, and at early times when almost all individuals are susceptible the per-capita recovery hazard is constant $\gamma$. If $I=0$ then $dI/dt=0$ and no epidemic can start from a purely susceptible and recovered population. The total number ever infected is $R(\infty)$, not necessarily $N$, because susceptibles can remain after transmission stops.

## Epidemic peak and threshold susceptibility

At the peak of the infected curve $dI/dt=0$ with $I>0$, so $\beta S/N=\gamma$ and the susceptible fraction is $S/N=\gamma/\beta=1/R_0$ where $R_0=\beta/\gamma$. Before the peak $S/N>1/R_0$ and $I$ rises; after the peak susceptible depletion reduces $S/N$ below the threshold and $I$ falls. Even without vital dynamics the epidemic stops with $S(\infty)>0$ because transmission becomes subcritical before susceptibles are exhausted. The condition $R_0>1$ is necessary for an initially growing outbreak.

## Worked example

Take $N=1000$, $S=800$, $I=50$, $R=150$, $\beta=0.6$ per day and $\gamma=0.2$ per day. Daily incidence is $\beta SI/N=0.6\cdot 800\cdot 50/1000=24$ new infections per day and recovery is $\gamma I=0.2\cdot 50=10$ individuals per day, so $dI/dt=24-10=14$ infectious individuals per day. The peak occurs when $S/N=\gamma/\beta=0.2/0.6=1/3$, so $S=333.33$ susceptibles remain at peak. The basic reproduction number is $R_0=\beta/\gamma=0.6/0.2=3$.

## Counterexample and limitations

The basic SIR model assumes homogeneous mixing; in a contact network a single well-connected superspreader can cause an outbreak even when the mean-field estimate is subcritical. It also assumes exponentially distributed infectious periods. If the infectious period is nearly fixed the epidemic may behave differently and the simple threshold $R_0>1$ still governs initial growth but the shape changes. The model ignores births and deaths, so it applies to a single outbreak over a short time. Finally, the peak condition $S/N=1/R_0$ requires $I>0$; if no infected individual is present the infected class stays zero for all time.

### Common mistake

Students often set $S/N=1/R_0$ at the end of the epidemic; that condition describes the peak of $I$, not the end. Another mistake is to use the total population $N$ instead of the current susceptible fraction in the incidence rate, or to forget that $\beta$ has units of inverse time only when multiplied by $I$. Finally, they may think all $N$ individuals eventually become infected, but in SIR an epidemic stops with positive $S(\infty)$ unless $R_0\to\infty$ or infectivity is modified.

## Related concepts

This lesson builds on mass-action kinetics and two-dimensional dynamical systems. It underpins $R_0$, final-size relations, vaccination thresholds and SEIR extensions.
