# Burke's theorem and tandem exponential queues

Burke's theorem states that in a stable $M/M/1$ or $M/M/c$ queue with Poisson arrivals, the departure process is also Poisson with the same rate as arrivals. Moreover, the number in queue at time $t$ is independent of departure times before $t$. This remarkable output property means a tandem chain of exponential queues behaves as if each stage receives an independent Poisson stream, so performance measures of stages add.

## Definition and notation

Consider a tandem of two single-server exponential queues in series. External arrivals enter the first queue as a Poisson process of rate $\lambda$. Stage 1 has service rate $\mu_1$ and stage 2 has service rate $\mu_2$, with $\lambda < \min(\mu_1,\mu_2)$ for both stages to be stable. Departures from stage 1 become arrivals to stage 2.

By Burke's theorem, the departure process from stage 1 is Poisson at rate $\lambda$ and independent of the queue state at any fixed time. Therefore stage 2 is an $M/M/1$ queue with arrival rate $\lambda$ and service rate $\mu_2$. Its empty probability is $P_{0,2} = 1 - \rho_2$ with $\rho_2 = \lambda/\mu_2$. The expected total number in both queues is
$$L_{\text{tot}} = \frac{\rho_1}{1-\rho_1} + \frac{\rho_2}{1-\rho_2}, \qquad \rho_i = \frac{\lambda}{\mu_i},$$
and total mean sojourn time is
$$W_{\text{tot}} = \frac{1}{\mu_1-\lambda} + \frac{1}{\mu_2-\lambda}.$$

## Assumptions and derivation

Burke's theorem assumes each queue has Poisson arrivals, independent exponential service times, unlimited waiting room, a single server (or multiple identical servers) and stability $\rho < 1$. The theorem applies to the stationary process; during a transient start-up, departures do not yet form a Poisson process. Independence between departure process and queue state holds for a fixed time and is what makes tandem stages decompose.

The proof uses reversibility of the birth-death chain for $M/M/1$. In stationarity, the queue length process is a reversible Markov chain, so if the process is reversed in time it has the same transition law as the forward chain. Forward arrivals are Poisson at rate $\lambda$ and under time reversal the forward departure events become arrivals of the reversed process, which are therefore Poisson at rate $\lambda$. Time reversal also shows that departures up to time $t$ are independent of the state at time $t$. For $M/M/c$ the same argument applies to the birth-death chain with rates $\lambda$ and $\min(n,c)\mu$.

Because stage 2 receives a Poisson stream at rate $\lambda$ independent of its own service process, it is exactly an $M/M/1$ queue. Its mean system length and sojourn time are the standard $M/M/1$ formulas. Queue lengths at the two stages are actually independent in stationary equilibrium for a tandem $M/M/1$ with infinite buffers, so expectations and probabilities factor. Total system length is the sum of individual lengths and total mean sojourn time is the sum of stage sojourn times. Even without independence, linearity of expectation would suffice for the means.

## Algorithm and worked example

Check stability at every stage, $\lambda < \mu_i$. Treat each stage as an independent $M/M/1$ queue with arrival rate $\lambda$ and its own service rate $\mu_i$. Compute each stage's utilization $\rho_i$, empty probability $1-\rho_i$, mean system length $\rho_i/(1-\rho_i)$ and mean sojourn time $1/(\mu_i-\lambda)$. Sum lengths for total system inventory and sum times for total sojourn time; if rates are per hour, convert time to minutes by multiplying by 60.

Worked example. External arrivals enter a two-stage tandem at $\lambda = 6$ customers per hour. Stage service rates are $\mu_1 = 10$ and $\mu_2 = 12$ per hour. Both stages are stable because $6 < 10$ and $6 < 12$. Utilizations are $\rho_1 = 6/10 = 0.60$ and $\rho_2 = 6/12 = 0.50$. The probability that the second queue is empty is
$$P_{0,2} = 1 - 0.50 = 0.50.$$
Expected total number in both queues is
$$L_{\text{tot}} = \frac{0.60}{0.40} + \frac{0.50}{0.50} = 1.50 + 1.00 = 2.50 \text{ customers}.$$
Mean total time in the system is
$$W_{\text{tot}} = \frac{1}{10-6} + \frac{1}{12-6} = \frac{1}{4} + \frac{1}{6} = \frac{5}{12} \text{ hours} = 25.00 \text{ minutes}.$$

## Counterexample

If service times at the first stage are not exponential, the departure process need not be Poisson. Consider an $M/D/1$ first stage with deterministic service time $1/\mu_1$. Departures occur at fixed intervals after each service completion, creating a more regular process with lower variability than Poisson arrivals. Feeding that stream into a second queue changes its waiting time relative to an $M/M/1$ assumption; it may reduce variability for the downstream stage, but the simple Poisson decomposition fails.

Similarly, a finite-buffer first stage blocks arrivals, so the departure process is not Poisson at rate $\lambda$; it is thinned by blocking and correlated with the first queue's state. Burke's theorem requires infinite waiting room or a loss-free stationary $M/M/c$ system with Poisson departures under the theorem conditions.

## Common mistakes

Students often assume tandem queues with general service distributions can be analyzed as independent $M/M/1$ stages. Burke's theorem is specific to Markovian exponential systems; for general service, departure variability is characterized by their inter-departure distribution and superposition is not Poisson.

Another common error adds service times incorrectly or adds waiting times as reciprocals of sums. Each stage's sojourn time is $1/(\mu_i-\lambda)$ and total sojourn time is the sum of stage sojourn times, not $1/(\mu_1+\mu_2-\lambda)$. Finally, students forget to verify stability at every stage; if one stage has $\mu_i \le \lambda$, the whole tandem is unstable even if the other stage is fast.

## Related concepts

Burke's theorem connects tandem exponential queues to open Jackson networks, where Poisson departures and independent product-form behavior generalize to arbitrary routing among nodes. It relies on reversible birth-death chains and $M/M/1$ performance formulas and it provides intuition for why splitting or merging exponential stages simplifies network analysis.
