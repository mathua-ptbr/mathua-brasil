# Finite-buffer M/M/c/K and Erlang B loss systems

Finite-buffer queues cap the number of customers allowed in the system, so arrivals that find the buffer full are blocked or lost. The Erlang B formula describes a loss system with $c$ servers and no waiting room, which is the classical telephone trunking model. More generally, an $M/M/c/K$ birth-death queue truncates the stationary distribution at capacity $K$, changing normalization and making blocking probability a central performance measure.

## Definition and notation

An $M/M/c/K$ queue has Poisson arrivals at rate $\lambda$, exponential service at rate $\mu$ per server, $c$ servers and total capacity $K$ customers including those in service, with $1 \le K \le \infty$. Birth rates are $\lambda_n = \lambda$ for $0 \le n < K$ and zero at $n = K$; death rates are $\mu_n = n\mu$ for $1 \le n \le c$ and $c\mu$ for $c < n \le K$. Offered load is $a = \lambda/\mu$.

When $K = c$, there is no waiting room and the system is an $M/M/c/c$ loss system. The stationary blocking probability is Erlang B:
$$B(c,a) = \frac{a^c/c!}{\sum_{n=0}^{c} a^n/n!}.$$

For the special case $M/M/1/K$ with $c=1$ and $\rho = \lambda/\mu \ne 1$, truncating the geometric distribution at $K$ gives
$$P_K = \frac{(1-\rho)\rho^K}{1-\rho^{K+1}}.$$
Effective accepted throughput is $\lambda_{\text{eff}} = \lambda(1 - P_K)$ because blocked arrivals do not enter the system.

## Assumptions and derivation

The loss model assumes Poisson arrivals, exponential services, identical servers, capacity limit $K$, no waiting beyond capacity and blocked customers leave without retrying. For $M/M/1/K$ the single-server birth-death chain has finite state space $0,\dots,K$ and does not require $\lambda < \mu$ for a stationary distribution because capacity bounds the queue. Erlang B assumes a pure loss system with $K = c$ and no queue.

For $M/M/c/c$, solving birth-death balance gives $P_n = P_0 a^n/n!$ for $0 \le n \le c$ because death rate is $n\mu$ up to $c$. Normalization requires $P_0 = 1/\sum_{n=0}^c a^n/n!$ and blocked probability is the probability the system is in state $c$:
$$P_c = P_0 \frac{a^c}{c!} = \frac{a^c/c!}{\sum_{n=0}^c a^n/n!}.$$
This is Erlang B. Unlike Erlang C, there is no geometric tail because state $c$ is absorbing against additional arrivals.

For $M/M/1/K$, balance gives $P_n = \rho^n P_0$ for $n = 0,\dots,K$. Normalization yields
$$P_0 = \frac{1-\rho}{1-\rho^{K+1}}, \qquad P_K = P_0 \rho^K = \frac{(1-\rho)\rho^K}{1-\rho^{K+1}}.$$
When $\rho = 1$, all $K+1$ states are equally likely and $P_K = 1/(K+1)$ by direct normalization. Throughput is arrival rate times probability not blocked, $\lambda_{\text{eff}} = \lambda(1-P_K)$ and completed departure rate equals throughput in steady state.

## Algorithm and worked example

For Erlang B, compute $a$ if given $\lambda$ and $\mu$, then sum $a^n/n!$ from $n=0$ to $c$ and divide the last term by the sum. For $M/M/1/K$, compute $\rho = \lambda/\mu$, evaluate $P_K$ using the closed form, then multiply $\lambda$ by $1-P_K$ for throughput.

Worked example. A loss system has offered load $a = 4$ erlangs and $c = 3$ servers. Compute terms $a^n/n!$: 1, 4, 8 and $4^3/6 = 64/6 \approx 10.6667$. The sum is $1 + 4 + 8 + 10.6667 = 23.6667$. Erlang B blocking probability is
$$B(3,4) = \frac{10.6667}{23.6667} \approx 0.4507.$$

For a finite-buffer $M/M/1/4$ queue with service rate $\mu = 20$ and arrival rate $\lambda = 15$ customers per hour, $\rho = 0.75$ and $K = 4$. Then
$$P_4 = \frac{(1-0.75)0.75^4}{1-0.75^5} = \frac{0.25 \times 0.3164}{1 - 0.2373} = \frac{0.0791}{0.7627} \approx 0.1037.$$
Effective throughput is $\lambda(1-P_4) = 15 \times (1 - 0.1037) \approx 13.44$ customers per hour.

## Counterexample

Applying the infinite-buffer $M/M/c$ Erlang C formula to an $M/M/c/c$ loss system overstates waiting and gives a positive queue length even though no queue exists. In a trunk group with $c=c$ capacity, arrivals seeing all servers busy are blocked and never wait. The state space stops at $c$, so a geometric tail beyond $c$ must not be included.

A second failure is assuming $M/M/1/K$ requires $\rho < 1$ for stability. Because the state space is finite, a stationary distribution exists for every finite $\rho > 0$. At $\rho = 1.5$ and $K = 3$, the truncated geometric distribution still normalizes; the queue simply spends most time near capacity and blocks arrivals. However formulas using $1-\rho^{K+1}$ must handle $\rho = 1$ separately to avoid division by zero.

## Common mistakes

Students often confuse Erlang B with Erlang C. Erlang B is the blocking probability in a loss system with no waiting room and uses sum to $n=c$; Erlang C is the probability of waiting in a queue with unlimited waiting room and includes the tail factor $1/(1-\rho)$.

Another mistake uses $\rho$ instead of offered load $a$ in Erlang B. With $c$ servers, the factorial terms involve $a = \lambda/\mu$, while $\rho = a/c$ is per-server utilization. In finite-buffer formulas, students sometimes compute throughput as $\lambda$ instead of $\lambda(1-P_K)$, forgetting that blocked customers never enter.

## Related concepts

Erlang B loss systems are the finite-capacity limit of $M/M/c$ queues and connect to Erlang C by changing whether blocked arrivals queue or depart. Finite-buffer birth-death chains generalize to $M/M/c/K$ with waiting room and throughput calculations feed into queueing network blocking analysis and discrete-event simulation.
