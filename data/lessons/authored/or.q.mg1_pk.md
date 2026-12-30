# M/G/1 queue and Pollaczek-Khinchine formula

The $M/G/1$ queue keeps Poisson arrivals and a single server but allows a general service-time distribution with finite mean and variance. The Pollaczek-Khinchine formula expresses mean waiting time in terms of the first two moments of service time and the traffic intensity. It shows that, at fixed mean service time, greater service-time variability increases customer waiting.

## Definition and notation

Arrivals form a Poisson process at rate $\lambda$, service times $S$ are independent identically distributed random variables with mean $\mathbb{E}[S]$ and second moment $\mathbb{E}[S^2]$ and there is one server with first-come-first-served discipline. Traffic intensity is $\rho = \lambda \mathbb{E}[S]$ and stability requires $\rho < 1$. The Pollaczek-Khinchine mean waiting time in queue is
$$W_q = \frac{\lambda \mathbb{E}[S^2]}{2(1-\rho)}.$$
If service time has mean $s$ and variance $v$, then $\mathbb{E}[S^2] = v + s^2$, so
$$W_q = \frac{\lambda (v + s^2)}{2(1-\lambda s)}.$$
For service with squared coefficient of variation $C_s^2 = v/s^2$, the formula becomes $W_q = \rho(1+C_s^2)/(2(\mu-\lambda))$ when service rate is $\mu = 1/s$. Mean number in queue follows from Little's law, $L_q = \lambda W_q$.

## Assumptions and derivation

The formula assumes Poisson arrivals, independent identically distributed service times with finite second moment, one server, unlimited waiting room and stability $\lambda \mathbb{E}[S] < 1$. Unlike $M/M/1$, it does not require exponential service, but waiting-time distributions and higher moments require more detailed analysis. FCFS discipline is used for individual waiting time; mean queue length and mean wait are insensitive to work-conserving order under some conditions.

The derivation uses renewal theory and the embedded Markov chain at departure epochs. Consider a departing customer and let $N$ be the number of customers left behind. The next customer's waiting time is the sum of service times of those $N$ customers if $N > 0$ and zero if $N = 0$. Taking expectations and using the fact that Poisson arrivals see time averages gives
$$W_q = \mathbb{E}[N]\mathbb{E}[S] + \text{residual correction}.$$
More precisely, the mean waiting time decomposes into the mean residual time of the customer in service seen on arrival plus the mean workload of customers already in queue. The mean residual service time for a renewal process is $\mathbb{E}[S^2]/(2\mathbb{E}[S])$ and it is present with probability equal to the server utilization $\rho = \lambda\mathbb{E}[S]$. Hence the scaled residual contribution is $\rho \mathbb{E}[S^2]/(2\mathbb{E}[S])$ and Little's law converts queue load into $\lambda W_q \mathbb{E}[S]$. Solving
$$W_q = \lambda W_q \mathbb{E}[S] + \frac{\lambda \mathbb{E}[S^2]}{2}$$
for $W_q$ yields $W_q = \lambda \mathbb{E}[S^2]/[2(1-\rho)]$.

The variance term in $\mathbb{E}[S^2] = v + s^2$ shows why variability matters. For fixed mean $s$, a deterministic service time has $v = 0$ and halves the $M/M/1$ waiting time where $v = s^2$ and $C_s^2 = 1$. Higher variance increases waiting even though average service work is unchanged.

## Algorithm and worked example

Check stability $\lambda \mathbb{E}[S] < 1$, compute service second moment from mean and variance, evaluate $W_q$ in the time unit of service times, convert to desired units if necessary, then compute $L_q = \lambda W_q$ using matching arrival-rate units. Convert arrival rate to the service time unit before multiplying if $\lambda$ is per hour and service is in minutes.

Worked example. An $M/G/1$ queue receives $\lambda = 6$ arrivals per hour. Service time has mean $s = 5$ minutes and variance $v = 25$ square minutes. Convert to minutes: arrival rate is $6/60 = 0.1$ per minute. Traffic intensity is $\rho = (6/60) \times 5 = 0.5$. The second moment is
$$\mathbb{E}[S^2] = v + s^2 = 25 + 25 = 50 \text{ minutes}^2.$$
Pollaczek-Khinchine gives
$$W_q = \frac{0.1 \times 50}{2(1 - 0.5)} = \frac{5}{1} = 5.00 \text{ minutes}.$$
Here squared coefficient of variation is $C_s^2 = 25/25 = 1$, so service is as variable as exponential and this matches $M/M/1$ waiting time $\rho/(\mu-\lambda)$.

If mean service is $s = 4$ minutes and squared coefficient of variation is $C_s^2 = 0$ (deterministic service) with arrival rate $\lambda = 6$ per hour, then $\rho = 6 \times 4/60 = 0.4$ and $\mu = 15$ per hour. Using the $C_s^2$ form converted to minutes gives
$$W_q = \frac{\rho(1+C_s^2)}{2(\mu-\lambda)} = \frac{0.4 \times 1}{2(15-6)} \text{ hours} = \frac{0.4}{18} \times 60 \approx 1.33 \text{ minutes}.$$

## Counterexample

The formula requires finite second moment of service time. Suppose service times follow a heavy-tailed distribution with infinite variance, such as a Pareto distribution with tail exponent between one and two. The mean service time may be finite, but $\mathbb{E}[S^2] = \infty$ and the Pollaczek-Khinchine formula diverges, predicting infinite mean waiting time even when traffic intensity is below one. Finite mean service time is not enough; the second moment must exist.

A second failure is using the formula when $\rho \ge 1$. If $\lambda \mathbb{E}[S] \ge 1$, the denominator $1-\rho$ is zero or negative. The queue is unstable and mean waiting time is infinite, so a negative algebraic result from substituting $\rho > 1$ is invalid.

## Common mistakes

Students often forget to convert arrival rate units when service time is in minutes. A rate of 6 per hour is 0.1 per minute, not 6 per minute. Another common error uses variance alone as $\mathbb{E}[S^2]$, omitting $s^2$; the second moment is always $\operatorname{Var}(S) + (\mathbb{E}[S])^2$.

A frequent conceptual mistake claims Pollaczek-Khinchine requires exponential service. It applies to any service distribution with finite second moment and reduces to the $M/M/1$ formula when $C_s^2 = 1$. Students also confuse $W_q$ with total sojourn time $W = W_q + \mathbb{E}[S]$, forgetting the customer's own service time.

## Related concepts

The $M/G/1$ formula generalizes $M/M/1$ by replacing memoryless service with mean and variance. It is the foundation for Kingman's G/G/1 approximation and for nonpreemptive priority queues, where residual service time determines priority waiting times before class-specific terms are added.
