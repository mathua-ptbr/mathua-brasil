# M/M/1 birth-death queue and stability

The $M/M/1$ queue is the simplest continuous-time queue with Poisson arrivals, exponential service times and one server. Its state is the number of customers in system and transitions occur only between neighboring states, forming a birth-death process. Stability requires arrival rate strictly below service rate. In steady state the number in system is geometric and all mean performance measures follow from the traffic intensity.

## Definition and notation

Arrivals form a Poisson process with rate $\lambda > 0$ customers per unit time and service times are independent exponential random variables with rate $\mu > 0$ per server. There is one server and unlimited waiting room with first-come-first-served discipline. The traffic intensity is
$$\rho = \frac{\lambda}{\mu}.$$
Stability requires $\rho < 1$. In steady state, the probability of $n$ customers in system is
$$P_n = (1-\rho)\rho^n, \qquad n = 0,1,2,\dots$$
Mean number in system, mean number waiting, mean sojourn time and mean waiting time are
$$L = \frac{\rho}{1-\rho} = \frac{\lambda}{\mu-\lambda}, \qquad L_q = \frac{\rho^2}{1-\rho} = \frac{\lambda^2}{\mu(\mu-\lambda)},$$
$$W = \frac{1}{\mu-\lambda}, \qquad W_q = \frac{\rho}{\mu-\lambda} = \frac{\lambda}{\mu(\mu-\lambda)}.$$

## Assumptions and derivation

The model assumes Poisson arrivals (memoryless interarrival times), exponential service times (memoryless service), a single server, unlimited queue capacity, infinite calling population and independent arrival and service processes. It assumes the queue is stable so a stationary distribution exists.

The number in system is a birth-death process with birth rate $\lambda_n = \lambda$ for all $n \ge 0$ and death rate $\mu_n = \mu$ for all $n \ge 1$. Global balance between states $n-1$ and $n$ gives $\lambda P_{n-1} = \mu P_n$, so $P_n = \rho P_{n-1}$ and by induction $P_n = \rho^n P_0$. Normalization requires
$$\sum_{n=0}^{\infty} P_n = P_0 \sum_{n=0}^{\infty} \rho^n = \frac{P_0}{1-\rho} = 1,$$
which converges exactly when $\rho < 1$. Hence $P_0 = 1-\rho$ and $P_n = (1-\rho)\rho^n$.

The expected number in system is the mean of a geometric distribution on nonnegative integers:
$$L = \sum_{n=0}^{\infty} n(1-\rho)\rho^n = \frac{\rho}{1-\rho}.$$
The queue length $L_q$ counts customers beyond the one in service, so $L_q = L - (1-P_0) = L - \rho = \rho^2/(1-\rho)$. Little's laws $W = L/\lambda$ and $W_q = L_q/\lambda$ then yield the time formulas. Equivalently, fraction $1-\rho$ of arrivals find an empty system and enter service immediately; the remaining fraction wait.

At $\rho \ge 1$, arrivals arrive at least as fast as the server can process them and the queue drifts to infinity with positive probability one; formulas with $\mu - \lambda \le 0$ are invalid.

## Algorithm and worked example

Check stability $\lambda < \mu$ first, compute $\rho = \lambda/\mu$, then compute $L = \rho/(1-\rho)$ or $\lambda/(\mu-\lambda)$ and derive $L_q, W, W_q$ using Little's law or closed forms. Ensure time units of $\lambda$ and $\mu$ match; if $\lambda$ is per hour, $W$ is in hours.

Worked example. An $M/M/1$ queue has arrival rate $\lambda = 12$ jobs per hour and service rate $\mu = 20$ jobs per hour. Traffic intensity is
$$\rho = \frac{12}{20} = 0.60.$$
Mean number in system is
$$L = \frac{0.60}{1-0.60} = \frac{0.60}{0.40} = 1.50 \text{ jobs}.$$
Mean number waiting is
$$L_q = \frac{0.60^2}{0.40} = \frac{0.36}{0.40} = 0.90 \text{ jobs}.$$
Then $W = L/\lambda = 1.50/12$ hours $= 7.5$ minutes and $W_q = 0.90/12$ hours $= 4.5$ minutes.

If parameters change to $\lambda = 10$ and $\mu = 12$, then $\rho = 10/12 \approx 0.8333$, $L = 10/(12-10) = 5$ jobs and $L_q = 100/(12 \times 2) = 100/24 \approx 4.17$ jobs.

## Counterexample

Applying the steady-state formula with $\lambda = 15$ and $\mu = 10$ gives $\rho = 1.5$, $L = 1.5/(1-1.5) = -3$ and $W = 1/(10-15) = -0.2$. These negative values are nonsense; they arise because the geometric series $P_0\sum \rho^n$ diverges and no stationary distribution exists. The queue grows without bound and average waiting time over a long horizon increases linearly.

A second counterexample is using the geometric formula for a finite-buffer system or a system with a different service distribution. If the buffer has capacity $K$, the state space is truncated and the blocking probability changes normalization to a finite geometric sum. If service is not memoryless, the Markov state must track elapsed service time and $P_n = (1-\rho)\rho^n$ need not hold.

## Common mistakes

Students often confuse $\rho$ with utilization of the whole system including queue; in $M/M/1$ the single server is busy with probability $\rho$, which equals one minus empty probability. Another mistake reports $L_q$ as $L - 1$; the server is busy only with probability $\rho$, so $L - L_q = \rho$, not always one.

A common error uses $\lambda/(\mu-\lambda)$ as waiting time in queue rather than in system. Waiting time in queue is $\rho/(\mu-\lambda)$ and sojourn time includes service, giving $1/(\mu-\lambda)$. Finally, applying formulas at $\rho = 1$ causes division by zero; the critical queue has no stationary limit.

## Related concepts

The $M/M/1$ queue introduces birth-death balance used by $M/M/c$ and finite-buffer loss systems. Its Pollaczek-Khinchine extension removes the exponential service assumption for mean waiting times, while Kingman's approximation generalizes to general arrival and service variability.
