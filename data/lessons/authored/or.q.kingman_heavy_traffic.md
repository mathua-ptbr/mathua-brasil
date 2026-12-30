# G/G/1 Kingman approximation and heavy traffic

General $G/G/1$ queues with arbitrary arrival and service distributions rarely have closed-form exact performance formulas. Kingman's approximation estimates mean waiting time from arrival rate, service rate and squared coefficients of variation of interarrival and service times. It matches exact $M/M/1$ values and captures the heavy-traffic blowup as utilization approaches one, making it a standard rapid capacity-planning tool.

## Definition and notation

For a single-server queue with general stationary interarrival times and service times, let $\lambda$ be arrival rate, $\mu$ service rate, $\rho = \lambda/\mu$ traffic intensity, $c_a^2 = \operatorname{Var}(A)/\mathbb{E}[A]^2$ squared coefficient of variation of interarrival times and $c_s^2 = \operatorname{Var}(S)/\mathbb{E}[S]^2$ squared coefficient of variation of service times. Kingman's approximation for mean waiting time in queue is
$$W_q \approx \frac{\rho}{1-\rho} \cdot \frac{c_a^2 + c_s^2}{2} \cdot \frac{1}{\mu}.$$
Equivalently, in terms of mean service time $s = 1/\mu$, $W_q \approx \frac{\rho}{1-\rho} \frac{c_a^2+c_s^2}{2} s$. Mean queue length follows from Little's law:
$$L_q = \lambda W_q \approx \frac{\rho}{1-\rho} \cdot \frac{c_a^2 + c_s^2}{2} \cdot \frac{\lambda}{\mu} = \rho^2 \frac{c_a^2+c_s^2}{2(1-\rho)}.$$
For exponential arrivals and service, $c_a^2 = c_s^2 = 1$, so the formula reduces to $W_q = \rho/(\mu(1-\rho)) = \rho/(\mu-\lambda)$, the exact $M/M/1$ waiting time. In heavy traffic with $\rho = 0.9$, the prefactor $\rho/(1-\rho)$ equals 9.

## Assumptions and derivation

Kingman's formula assumes a stationary single-server queue with finite arrival and service variance, stability $\rho < 1$, independent interarrival times and independent service times and general dependence between arrival and service processes only through rate. It is an approximation, not an exact identity, unless arrival process is Poisson and service is exponential. It becomes asymptotically exact in heavy traffic under broad conditions (the heavy-traffic diffusion limit) and is accurate for moderate utilization when variance terms are measured well.

The decomposition comes from the Pollaczek-Khinchine mean-value structure with two variability sources. In an $M/G/1$ queue, the waiting time formula is $\lambda \mathbb{E}[S^2]/[2(1-\rho)] = [\rho/(1-\rho)][(1+c_s^2)/2](1/\mu)$ because $c_a^2 = 1$ for Poisson arrivals. Kingman symmetrizes variability by replacing $(1+c_s^2)/2$ with $(c_a^2+c_s^2)/2$ so that arrival variability and service variability contribute equally. For $M/M/1$, both $c_a^2$ and $c_s^2$ equal one and the formula is exact. When arrivals are deterministic, $c_a^2 = 0$ and the approximation predicts lower waiting than Poisson arrivals, reflecting smoother input. When service is deterministic, $c_s^2 = 0$ reduces waiting relative to exponential service with the same mean.

In heavy traffic, $\rho \to 1$ and the prefactor $1/(1-\rho)$ dominates. The waiting time scales like $\rho/(1-\rho)$ times average residual variability. At $\rho = 0.9$, a queue is highly sensitive to utilization: a small increase in arrival rate or service time causes large waiting-time increase. This behavior motivates capacity buffers and variability reduction in service systems.

## Algorithm and worked example

Estimate arrival rate $\lambda$, service rate $\mu$ and squared coefficients of variation $c_a^2$ and $c_s^2$ from data. Check $\rho = \lambda/\mu < 1$, compute average variability $(c_a^2+c_s^2)/2$, evaluate $W_q$ in the time unit of $1/\mu$ and convert minutes or hours as needed. For queue length use Little's law $L_q = \lambda W_q$, ensuring arrival rate uses the same time unit as $W_q$.

Worked example. A $G/G/1$ queue has arrival rate $\lambda = 16$ and service rate $\mu = 20$ customers per hour, arrival squared coefficient of variation $c_a^2 = 1$ and service squared coefficient of variation $c_s^2 = 2$. Utilization is $\rho = 16/20 = 0.8$. Kingman's approximation gives
$$W_q \approx \frac{0.8}{1-0.8} \cdot \frac{1+2}{2} \cdot \frac{1}{20} \text{ hours} = 4 \times 1.5 \times \frac{1}{20} = 0.3 \text{ hours} = 18.00 \text{ minutes}.$$
Mean queue length follows from Little's law: $L_q = \lambda W_q$ with $\lambda$ per hour and $W_q = 0.3$ hours gives $L_q = 16 \times 0.3 = 4.80$ customers.

For a heavy-traffic instance at utilization $\rho = 0.9$ with mean service time $s = 5$ minutes, $c_a^2 = 1$ and $c_s^2 = 3$, average variability is $(1+3)/2 = 2$. Then
$$W_q \approx 9 \times 2 \times 5 = 90.00 \text{ minutes}.$$
The factor $9 = \rho/(1-\rho)$ shows why a queue near saturation builds dramatic waiting times.

## Counterexample

Kingman's approximation can be inaccurate when arrival or service processes have strong autocorrelation or long-range dependence. A service process with bursty batches has correlated service times, so the variance of a sum over many customers grows faster than linearly in the number of customers. The approximation uses only marginal variance and misses this correlation, often underestimating queueing delay substantially. Similarly, a single deterministic arrival stream with periodic peaks may have low marginal variance but produce synchronized bursts that increase waiting relative to the formula.

The formula also fails when $\rho \ge 1$. At $\rho = 1.2$, the prefactor $\rho/(1-\rho) = -6$ produces negative waiting time, which is impossible. The queue is unstable and long-run mean waiting time is infinite. Heavy-traffic $1/(1-\rho)$ scaling applies only in the stable region $\rho < 1$.

## Common mistakes

Students often plug in standard deviations $c_a, c_s$ instead of squared coefficients of variation $c_a^2, c_s^2$, making the variability term too small or mixing units. The formula uses squared coefficients because variability in the Pollaczek-Khinchine second moment is measured by variance.

Another mistake uses $\rho/(1-\rho)$ with traffic intensity expressed in percent or uses total service capacity instead of single-server $1/\mu$. Finally, treating Kingman's estimate as exact for any $G/G/1$ queue ignores its approximation status; for high accuracy with correlated or nonstationary input, discrete-event simulation or queueing approximations tailored to those processes are needed.

## Related concepts

Kingman's approximation generalizes Pollaczek-Khinchine and $M/M/1$ waiting times to general arrival and service variability. It is used in capacity planning, service-system design and as a first check for queueing network or simulation models and its heavy-traffic scaling connects to diffusion approximations of queues.
