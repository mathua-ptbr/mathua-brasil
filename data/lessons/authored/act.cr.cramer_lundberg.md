# Cramer-Lundberg classical surplus process

The Cramer-Lundberg model describes the surplus of an insurer as initial capital plus premium income minus aggregate claims, with claims arriving according to a Poisson process and claim sizes independent and identically distributed. It is the classical continuous-time risk process used to study solvency, surplus drift and the probability of ruin. The net profit condition requires premiums to exceed expected claims so the surplus has positive drift.

## Premium rate with safety loading

In the Cramer-Lundberg process, surplus is $U(t)=u+ct-S(t)$, where $u\ge0$ is initial capital, $c>0$ is the premium rate per year, and $S(t)=\sum_{i=1}^{N(t)}X_i$ is aggregate claims up to time $t$. Claim arrivals $N(t)$ form a Poisson process with rate $\lambda>0$, claim sizes $X_i$ are i.i.d. with mean $\mu=\mathrm{E}[X]$, and $N$ is independent of severity. The expected claim outgo per year is $\lambda\mu$. Setting $c=(1+\theta)\lambda\mu$ introduces a relative safety loading $\theta>0$, so the premium rate exceeds expected claims and the net profit condition $c>\lambda\mu$ holds.

## Expected surplus at time t

The expected surplus at time $t$ follows from linearity of expectation: $\mathrm{E}[S(t)]=\mathrm{E}[N(t)]\mathrm{E}[X]=\lambda t\mu$, so $\mathrm{E}[U(t)]=u+ct-\lambda\mu t=u+(c-\lambda\mu)t$. Under premium rate $c=(1+\theta)\lambda\mu$, this is $u+\theta\lambda\mu t$. With initial capital $u=10{,}000$, $\lambda=5$, $\mu=1{,}000$ and safety loading $\theta=0.20$, the premium rate is $c=1.2(5)(1{,}000)=6{,}000$ per year, the drift is $c-\lambda\mu=1{,}000$ per year, and $\mathrm{E}[U(5)]=10{,}000+5(1{,}000)=15{,}000$.

## Surplus before the first claim

The first claim arrival time $T$ is exponential with rate $\lambda$ and mean $1/\lambda$. Before $T$, no claims have occurred, so the surplus immediately before the first claim is $U(T^-)=u+cT$. Its expectation is $u+c/\lambda$, and substituting $c=(1+\theta)\lambda\mu$ gives $\mathrm{E}[U(T^-)]=u+(1+\theta)\mu$. With $u=10{,}000$, $\theta=0.20$ and $\mu=1{,}000$, this is $10{,}000+1.2(1{,}000)=11{,}200$, independent of the arrival rate $\lambda$ because higher arrival rate reduces the time to the first claim in inverse proportion to the premium earned.

## Definition and notation

The Cramer-Lundberg surplus process is $U(t)=u+ct-\sum_{i=1}^{N(t)}X_i$ for $t\ge0$, where $u\ge0$ is initial capital, $c>0$ is the premium rate, $N(t)$ is a Poisson process of rate $\lambda>0$, and claim sizes $X_i$ are i.i.d., independent of $N$, with finite mean $\mu>0$. The relative safety loading is $\theta=(c-\lambda\mu)/(\lambda\mu)$ when $\lambda\mu>0$; the net profit condition is $c>\lambda\mu$, equivalently $\theta>0$. The expected surplus is $\mathrm{E}[U(t)]=u+(c-\lambda\mu)t$, and the expected surplus just before the first claim is $\mathrm{E}[U(T^-)]=u+c/\lambda$.

## Assumptions and scope

- Claim arrivals follow a homogeneous Poisson process with constant intensity $\lambda$, so interarrival times are independent exponentials with mean $1/\lambda$.
- Claim sizes are independent and identically distributed and independent of arrival times; the severity distribution has finite mean $\mu$ and, for deeper results, finite exponential moments in a neighborhood of zero.
- Premiums are collected continuously at constant rate $c$ without expenses, investment income or taxes, and claims are paid immediately upon arrival.
- The net profit condition $c>\lambda\mu$ is required for the surplus to have positive drift and for ruin probability often to be strictly less than one.

## Derivation

Since $N(t)$ is Poisson with mean $\lambda t$ and independent of claim sizes, Wald's identity and iterated expectation give $\mathrm{E}[S(t)]=\mathrm{E}[\mathrm{E}[S(t)\mid N(t)]]=\mathrm{E}[N(t)\mu]=\lambda t\mu$. Subtracting from $u+ct$ gives $\mathrm{E}[U(t)]=u+(c-\lambda\mu)t$. Writing $c=(1+\theta)\lambda\mu$ gives drift $\theta\lambda\mu$. The first arrival time $T$ is the minimum of the Poisson event times and has survival $\Pr(T>t)=e^{-\lambda t}$, so density $\lambda e^{-\lambda t}$ and mean $1/\lambda$. Because no claim occurs before $T$, $U(T^-)=u+cT$ and taking expectations yields $u+c/\lambda=u+(1+\theta)\mu$.

## Worked example

Take initial capital $u=10{,}000$, Poisson claim rate $\lambda=5$ per year, mean claim size $\mu=1{,}000$ and relative safety loading $\theta=0.20$. The expected annual claim outgo is $\lambda\mu=5{,}000$, and the premium rate is $c=(1+0.20)(5{,}000)=6{,}000$ per year. The expected surplus at time $t=5$ is $\mathrm{E}[U(5)]=10{,}000+(6{,}000-5{,}000)(5)=10{,}000+5{,}000=15{,}000$. The expected surplus just before the first claim is $\mathrm{E}[U(T^-)]=u+c/\lambda=10{,}000+6{,}000/5=11{,}200$, which equals $u+(1+\theta)\mu=10{,}000+1{,}200=11{,}200$.

## Counterexample

If the premium rate does not satisfy the net profit condition, for example $c=4{,}000$ with $\lambda\mu=5{,}000$, the surplus has negative drift and ultimate ruin occurs with probability one for any finite initial capital in the classical model. Another failure is treating the deterministic path $U(t)=u+ct-\lambda\mu t$ as the actual surplus; the true process is random because $N(t)$ and claim sizes are random, and ruin can occur even with positive expected surplus. Finally, if claim arrivals are not Poisson but clustered or time-dependent, the expected surplus formula still follows from expected counts only when the compensated process is integrable, but the ruin probability and exponential martingale arguments require the independent-increment Poisson structure.

## Common mistake

A common error is to omit the safety loading and set $c=\lambda\mu$, which yields zero drift and certain ultimate ruin in the classical process despite the expected surplus staying equal to $u$. Another mistake is to write the drift as $c-\mu$ instead of $c-\lambda\mu$, forgetting that expected claims per unit time include the arrival rate. In the first-claim surplus, learners often multiply $c$ by the expected interarrival time and forget to divide by $\lambda$, giving $u+c\lambda$ instead of $u+c/\lambda$. Finally, using $u+(1+\theta)\lambda\mu$ for the pre-claim surplus adds an extra factor of $\lambda$ to the claim term.

## Related concepts

This lesson builds on Compound Poisson additivity and thinning and Renewal theory. It provides the foundation for Net profit condition and Lundberg adjustment coefficient.
