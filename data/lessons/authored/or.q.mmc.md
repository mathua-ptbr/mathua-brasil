# Multi-server M/M/c queues and Erlang C formula

The $M/M/c$ queue generalizes the single-server queue to $c$ parallel identical servers sharing one waiting line. Arrivals follow a Poisson process and each server works independently at exponential rate $\mu$. With offered load $a = \lambda/\mu$, stability requires $a < c$ or equivalently per-server utilization $\rho = a/c < 1$. The Erlang C formula gives the stationary probability that an arriving customer must wait because all servers are busy.

## Definition and notation

There are $c \ge 1$ identical servers, Poisson arrivals at rate $\lambda$, exponential service at rate $\mu$ per server, unlimited queue capacity and first-come-first-served discipline. Define offered load $a = \lambda/\mu$ and per-server utilization $\rho = \lambda/(c\mu) = a/c$. The number in system is a birth-death process with birth rates $\lambda_n = \lambda$ and death rates
$$\mu_n = \begin{cases} n\mu, & 1 \le n \le c, \\ c\mu, & n > c. \end{cases}$$
The stationary empty-system probability is
$$P_0 = \left[ \sum_{n=0}^{c-1} \frac{a^n}{n!} + \frac{a^c}{c!(1-\rho)} \right]^{-1}.$$
For $0 \le n \le c$, $P_n = P_0 a^n/n!$ and for $n > c$, $P_n = P_0 a^n/(c! c^{n-c})$. The Erlang C probability of waiting is
$$C(c,a) = \frac{a^c}{c!(1-\rho)} P_0.$$

## Assumptions and derivation

The model assumes Poisson arrivals, independent exponential service times at identical servers, a single shared queue, unlimited waiting room and stability $\lambda < c\mu$. Servers never idle while customers wait and service order is first-come-first-served, though the stationary number in system does not depend on the order among identical servers.

Balance between states $n-1$ and $n$ gives $\lambda P_{n-1} = \mu_n P_n$. For $n \le c$, $\mu_n = n\mu$, so $P_n = (\lambda/\mu)^n P_0/n! = a^n P_0/n!$. For $n > c$, $\mu_n = c\mu$, so
$$P_n = \frac{\lambda}{c\mu} P_{n-1} = \rho P_{n-1},$$
which yields geometric decay $P_n = P_{n-c} \rho^{n-c}$ above $c$. Normalizing the two pieces gives the $P_0$ formula, where the infinite tail is a geometric series summing to $a^c/[c!(1-\rho)]$.

The Erlang C formula equals the probability that all $c$ servers are busy, which is $\sum_{n=c}^{\infty} P_n$. Summing the geometric tail from $n=c$ gives
$$\sum_{n=c}^{\infty} P_n = P_0 \frac{a^c}{c!} \sum_{k=0}^{\infty} \rho^k = P_0 \frac{a^c}{c!(1-\rho)}.$$
By the PASTA property (Poisson arrivals see time averages), the stationary probability all servers are busy equals the probability a new arrival waits. Waiting customers queue behind the $c$ in service, so $L_q = C(c,a)\,\rho/(1-\rho)$ and mean waiting time follows from Little's law, $W_q = L_q/\lambda$.

## Algorithm and worked example

Check $a < c$, compute $P_0$ by summing the finite terms $a^n/n!$ for $n=0,\dots,c-1$ and adding the tail term $a^c/[c!(1-\rho)]$, invert to obtain $P_0$, then multiply the tail term by $P_0$ to obtain Erlang C. From Erlang C, compute queue length and waiting time if needed.

Worked example. An $M/M/2$ queue has arrival rate $\lambda = 9$ customers per hour and each of its 2 servers works at rate $\mu = 6$ customers per hour. Then $a = 9/6 = 1.5$ and
$$\rho = \frac{9}{2 \times 6} = 0.75.$$
The sum for $P_0$ is
$$\sum_{n=0}^{1} \frac{1.5^n}{n!} + \frac{1.5^2}{2!(1-0.75)} = 1 + 1.5 + \frac{2.25}{0.50} = 1 + 1.5 + 4.5 = 7.$$
Thus $P_0 = 1/7 \approx 0.1429$. The Erlang C waiting probability is
$$C(2,1.5) = \frac{4.5}{7} = 0.6429.$$
So about 64.29 percent of arrivals must wait. With $C \approx 0.6429$, mean queue length is $L_q = C \rho/(1-\rho) = 0.6429 \times 0.75/0.25 \approx 1.93$ customers.

## Counterexample

If $\lambda \ge c\mu$, the system is unstable and no stationary distribution exists. For $\lambda = 15$, $\mu = 6$ and $c = 2$, offered load is $2.5 > 2$ and utilization would be 1.25. The term $1-\rho$ is negative, so the normalization formula has a negative tail and the Erlang C expression is meaningless. Queues grow without bound.

A second failure is using Erlang C for a loss system with no waiting room. When blocked arrivals are lost rather than queued, the relevant blocking probability is Erlang B, not Erlang C. The normalizations differ because Erlang B truncates the state space at $c$ instead of summing a geometric tail.

## Common mistakes

A frequent error computes utilization as $\rho = \lambda/\mu$ without dividing by $c$. In an $M/M/c$ queue with $c>1$, total service capacity is $c\mu$, so $\rho = \lambda/(c\mu)$, while offered load $a = \lambda/\mu$ appears in the $P_n$ formulas.

Another mistake forgets the factorial in the tail term or uses $a$ where $\rho$ belongs. The tail term is $a^c/[c!(1-\rho)]$: $a$ comes from the birth-death product and $1-\rho$ comes from summing the geometric tail above $c$ servers. Students also apply Erlang C to a finite-buffer system or to servers with non-identical rates.

## Related concepts

The $M/M/c$ queue extends birth-death balance from $M/M/1$ and connects to the Erlang B loss formula when buffer capacity equals the number of servers. Erlang C underlies staffing calculators for call centers and service systems, while queueing networks and priority queues build on multi-server behavior and Little's law.
