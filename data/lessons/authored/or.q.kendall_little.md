# Kendall notation and Little's law

Queueing models describe random arrivals and services with a compact notation that records arrival process, service time distribution, number of servers and system capacity. Regardless of the detailed distribution, any stationary queue satisfies Little's law, which links the long-run average number in system to arrival rate and average time spent in system. Little's law converts between customer counts and time delays without solving balance equations.

## Definition and notation

Kendall notation writes a queue as $A/S/c/K/N/D$ where $A$ describes the interarrival time distribution, $S$ describes the service time distribution, $c$ is the number of parallel servers, $K$ is system capacity, $N$ is the calling population and $D$ is the queue discipline. Common symbols are $M$ for Markovian exponential interarrival or service times, $G$ for a general distribution and $D$ for deterministic times. When the last three fields take default infinite-capacity, infinite-population, first-come-first-served values, the shorthand $M/M/1$ or $M/M/c$ is used.

Let $\lambda > 0$ be the long-run arrival rate in customers per unit time, $L$ the time-average number of customers in the system, $L_q$ the time-average number waiting in queue, $W$ the average sojourn time in system and $W_q$ the average waiting time in queue. Little's law states
$$L = \lambda W, \qquad L_q = \lambda W_q.$$
When time is measured in hours and waiting time in minutes, convert with $1/60$ so units match.

## Assumptions and derivation

Little's law requires a stable stationary system with finite long-run averages, conservation of customers (no creation or loss inside the region) and time-average and customer-average limits that agree. It does not assume Poisson arrivals, exponential service, independent customers or any specific queue discipline. It does require that arrivals and departures balance in the long run so the number in system does not drift to infinity.

Consider a long observation interval $[0,T]$ during which $A(T)$ customers arrive. For each customer $i$, let $T_i$ be time spent in system. The integral of the number in system over time counts area under the sample path, which also equals the sum of sojourn times of customers present because each customer contributes one unit of area per unit time present:
$$\int_0^T L(t)\,dt = \sum_{i} T_i \quad \text{up to boundary terms}.$$
Dividing by $T$ gives the time-average number in system on the left and the arrival rate times average sojourn time on the right as $T \to \infty$. Boundary customers present at the start or end contribute $O(1)$ and vanish in the long-run limit. The same argument restricted to customers waiting in the queue gives $L_q = \lambda W_q$.

For tandem or network systems, Little's law applies to the whole system and to any measurable subsystem, which makes it a consistency check for any computed queueing model. If a calculation produces $L$ and $W$ that violate $L = \lambda W$, at least one computation or unit conversion is wrong.

## Algorithm and worked example

To use Little's law, identify the region (system or queue), determine whether the given time is sojourn time $W$ or queue wait $W_q$, ensure arrival rate and time share compatible units and apply the appropriate identity. Rearranged forms are $W = L/\lambda$, $L_q = \lambda W_q$ and $W_q = L_q/\lambda$.

Worked example. A clinic waiting room modeled as a stationary queue has arrival rate $\lambda = 18$ customers per hour and each customer spends an average of $W = 25$ minutes in the system. Convert sojourn time to hours: $25/60$ hour. Little's law gives
$$L = 18 \times \frac{25}{60} = 7.50 \text{ customers on average in the system}.$$

If instead the system has arrival rate 24 per hour and average number in system $L = 10$, the average time in system is
$$W = \frac{10}{24} \text{ hours} = \frac{10}{24} \times 60 = 25.00 \text{ minutes}.$$

For the queue alone, suppose arrivals are 30 per hour and customers wait in queue an average of $W_q = 6$ minutes. Then
$$L_q = 30 \times \frac{6}{60} = 3.00 \text{ customers waiting}.$$

## Counterexample

Little's law fails if the system is unstable and the number in system grows without bound. In an $M/M/1$ queue with arrival rate $\lambda = 10$ and service rate $\mu = 8$, traffic intensity exceeds one, the queue grows linearly in time and neither $L$ nor $W$ has a finite stationary limit. Applying $L = \lambda W$ with a finite computed $W$ from a transient snapshot would be meaningless.

A second failure is mixing regions. Applying the system formula $L = \lambda W$ using queue waiting time $W_q$ instead of sojourn time $W$ omits service time and understates $L$. The relation connects $L_q$ with $W_q$ and $L$ with $W$, not cross pairs.

## Common mistakes

Students frequently forget to convert minutes to hours or hours to minutes when $\lambda$ is expressed per hour. Dimensional analysis catches this: $\lambda$ has customers per hour, so $W$ must be in hours to produce customers.

Another mistake assumes Little's law requires exponential distributions. It is distribution-free and holds for any stationary queueing system with well-defined long-run averages. A third error applies $L = \lambda W$ to a finite-horizon batch with a known transient profile where boundary effects are not negligible; the long-run identity requires the limits to exist.

## Related concepts

Kendall notation classifies queues whose performance Little's law relates. The law is used to derive waiting times from mean queue lengths in birth-death queues, multi-server models, priority queues and queueing networks and it reappears in discrete-event simulation validation.
