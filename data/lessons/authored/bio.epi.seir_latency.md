# SEIR latency and serial-interval dynamics

Many infections have an exposed period during which an individual is infected but not yet infectious. The SEIR model inserts an exposed class between susceptible and infectious. Latency lengthens the generation interval and changes the timing of an epidemic even when $R_0$ is unchanged, so growth can be slowed without reducing total transmissibility.

## Model assumptions

Let $S,E,I,R$ be susceptible, exposed, infectious and recovered counts with constant population $N=S+E+I+R$. Exposed individuals progress to infectious at rate $\sigma>0$, so mean latent period is $1/\sigma$. Infectious individuals recover at rate $\gamma>0$, mean infectious period $1/\gamma$. Transmission is $\beta SI/N$ with no transmission from exposed individuals in the simplest version. Equations are $\dot S=-\beta SI/N$, $\dot E=\beta SI/N-\sigma E$, $\dot I=\sigma E-\gamma I$, $\dot R=\gamma I$.

## SEIR model and latent class

The SEIR equations are $\dot S=-\beta SI/N$, $\dot E=\beta SI/N-\sigma E$, $\dot I=\sigma E-\gamma I$ and $\dot R=\gamma I$. The exposed class $E$ accumulates new infections and loses individuals to the infectious class at per-capita rate $\sigma$. The residence time in $E$ is exponential with mean $1/\sigma$ when $\sigma$ is constant. Summing the four equations gives $\dot S+\dot E+\dot I+\dot R=0$, so $N$ is conserved. Setting $\dot E=0$ and $\dot I=0$ at $E=I=0$ recovers the disease-free state; a growing outbreak requires $R_0=\beta/\gamma>1$ as in SIR because each infectious case still has mean infectious period $1/\gamma$.

## Serial interval and latent survival

With independent exponential latent and infectious periods the mean latent time is $1/\sigma$ and mean infectious time is $1/\gamma$. The mean serial interval from one case's symptom onset to its secondary case's symptom onset is approximately the sum $1/\sigma+1/\gamma$ when presymptomatic transmission is ignored or stages are measured from infection. If latent period is measured from infection, the generation time is the sum of mean latent and infectious periods. The probability that a newly exposed individual is still latent at time $t$ is $P(T_E>t)=e^{-\sigma t}$ because of the memoryless exponential distribution. Thus a larger $\sigma$ shortens latency and makes the survival curve decay faster.

## Derivation

### Transmission rate from R0

In SEIR as in SIR, $R_0=\beta/\gamma$ when transmission is from infectious individuals only and the infectious period is exponential. Solving for transmission rate gives $\beta=R_0\gamma$. If $R_0=3$ and $\gamma=0.2$ per day then $\beta=0.6$ per day, which in percent-per-day units is 60 percent per day. Latency $\sigma$ does not appear in $R_0$ for this simplest model because exposed individuals do not transmit and every survivor of the latent period enters the same infectious class. Latency does affect the early growth rate: the linearization gives a characteristic equation $(\lambda+\sigma)(\lambda+\gamma)=\beta\sigma$, which has a smaller positive root than the SIR value $\beta-\gamma$.

## Worked example

An SEIR infection has $\sigma=0.25$ per day and $\gamma=0.2$ per day. Mean latent time is $1/0.25=4$ days and mean infectious time is $1/0.2=5$ days, so the mean generation interval is about $4+5=9$ days. The probability an exposed person remains latent after 4 days is $e^{-0.25\cdot 4}=e^{-1}\approx 0.3679$, or 36.79 percent. If $R_0=3$, then $\beta=R_0\gamma=3\cdot 0.2=0.6$ per day. For comparison, a model with no latency and the same rates would have early growth rate $0.6-0.2=0.4$ per day, whereas SEIR latency delays the rise.

## Counterexample and limitations

Latency does not always leave $R_0$ unchanged: if exposed individuals can transmit, if latent period is not exponential or if infectiousness varies over the infectious period, the next-generation calculation changes. The simple sum $1/\sigma+1/\gamma$ is the mean generation interval only when the two stages are independent and all transmission happens during the infectious stage. If symptoms begin before the end of latency, the observed serial interval can be shorter than the generation interval and even negative due to presymptomatic transmission. Finally, exponential latent periods put substantial mass near zero latency, which may not match a virus with a tightly timed incubation period.

### Common mistake

Students often write the mean serial interval as $1/(\sigma+\gamma)$ or $\sigma+\gamma$ instead of $1/\sigma+1/\gamma$. Another mistake is to include latency in $R_0$ as $\beta/(\gamma+\sigma)$; that treats latency as removal and is wrong when exposed individuals eventually become infectious. Finally, they may interpret $\sigma$ as the mean latent period rather than its reciprocal.

## Related concepts

This lesson builds on the SIR model and R0. It leads to the next-generation matrix, vector-borne disease models and epidemic forecasting with generation intervals.
