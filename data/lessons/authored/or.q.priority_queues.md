# Nonpreemptive priority queues and c-mu rule

Priority queues serve customers from different classes according to a priority discipline rather than arrival order. In a nonpreemptive single-server queue, a customer already in service finishes before the highest-priority waiting customer starts. The $c\mu$ rule orders classes by the product of waiting cost per unit time and service rate and the Pollaczek-Khinchine residual-time decomposition extends to give waiting times for each priority class.

## Definition and notation

Let classes $k = 1, \dots, m$ have Poisson arrival rate $\lambda_k$, independent exponential service rate $\mu_k$ and waiting cost $c_k > 0$ per unit time spent waiting. Assume nonpreemptive service with strict priority order $1, 2, \dots, m$. Total utilization is $\rho = \sum_k \rho_k$ with $\rho_k = \lambda_k/\mu_k$ and stability requires $\rho < 1$. For class $k$ with exponential service, define the mean residual service time of a random arrival:
$$W_0 = \sum_{j=1}^{m} \frac{\lambda_j}{\mu_j^2}.$$
This equals $\frac{1}{2}\sum_j \lambda_j \mathbb{E}[S_j^2]$ because $\mathbb{E}[S_j^2] = 2/\mu_j^2$ for exponential service.

For the highest-priority class 1, mean waiting time before service is
$$W_1 = \frac{W_0}{1 - \rho_1}.$$
More generally for nonpreemptive strict priority,
$$W_k = \frac{W_0}{(1 - \sum_{j=1}^{k-1}\rho_j)(1 - \sum_{j=1}^{k}\rho_j)}.$$
The $c\mu$ index of class $k$ is $c_k \mu_k$. Optimal static priority order serves larger $c_k\mu_k$ first.

## Assumptions and derivation

The formulas assume Poisson arrivals, independent exponential service times, a single server, nonpreemptive service, unlimited waiting room, class-independent arrival processes and stability $\rho < 1$. The $c\mu$ rule additionally assumes waiting costs are linear in time and the objective minimizes expected total weighted waiting cost per unit time.

The $(c\mu)$ rule derivation is an interchange argument. Consider two adjacent classes $a$ then $b$ in priority order with service times $1/\mu_a$ and $1/\mu_b$ and arrival rates $\lambda_a$ and $\lambda_b$. Swapping their order changes the expected weighted waiting cost. The difference favors serving class $a$ before $b$ exactly when $c_a \mu_a \ge c_b \mu_b$, because each unit of service capacity allocated to a class reduces its expected waiting by a factor proportional to $\mu$ and is valued at cost rate $c$. Sorting all classes by decreasing $c_k \mu_k$ reaches a local exchange that is globally optimal.

The waiting-time derivation uses work conservation. Any arrival sees a residual service time $W_0$ from the customer currently in service and from higher-priority classes that may be waiting. After accounting for the server's busy fraction with each higher class, the workload seen by class $k$ when it starts waiting satisfies the recursive balance that yields the denominator product. For class 1 there are no higher-priority classes, so only own-class utilization $\rho_1$ enters the denominator $1-\rho_1$, while lower classes do not delay class 1 because class 1 is never queued behind them. Note that $W_1$ is waiting time before service and excludes class 1's own service time.

## Algorithm and worked example

Compute each class's index $c_k\mu_k$ and sort classes descending to apply the $c\mu$ rule. For waiting times, compute $W_0 = \sum_k \lambda_k/\mu_k^2$ in the time unit of the rates, then apply $W_k = W_0/[(1-\sum_{j<k}\rho_j)(1-\sum_{j\le k}\rho_j)]$ and convert to the desired time unit if needed.

Worked example. Class 1 has waiting cost $c_1 = 10$ and service rate $\mu_1 = 12$ jobs per hour, so its index is $c_1\mu_1 = 120$. Class 2 has $c_2 = 6$ and $\mu_2 = 15$, so its index is 90. The index difference is $120 - 90 = 30$, favoring class 1 as higher priority.

For waiting times, suppose class 1 has $\lambda_1 = 5$ and $\mu_1 = 20$ per hour, while class 2 has $\lambda_2 = 3$ and $\mu_2 = 10$ per hour. Then
$$W_0 = \frac{5}{20^2} + \frac{3}{10^2} = \frac{5}{400} + \frac{3}{100} = 0.0125 + 0.0300 = 0.0425 \text{ hours}.$$
In minutes this is $0.0425 \times 60 = 2.55$ minutes. Class 1 utilization is $\rho_1 = 5/20 = 0.25$, so its mean waiting time is
$$W_1 = \frac{2.55}{1 - 0.25} = \frac{2.55}{0.75} = 3.40 \text{ minutes}.$$

## Counterexample

Applying the $c\mu$ rule when service times are not exponential and waiting costs are nonlinear can fail. With non-exponential service, the second moment of each class's service time enters the priority objective, so ordering by $c_k\mu_k$ alone ignores service variability. A class with cheaper waiting cost but huge service variance can impose larger residual delay on other classes than the index predicts.

A second failure is using the priority waiting formula for a preemptive discipline. Under preemptive-resume priority, a high-priority arrival interrupts service in progress, so a class 1 customer never waits for a lower-priority customer already in service. The nonpreemptive formula $W_1 = W_0/(1-\rho_1)$ includes residual service from lower classes via $W_0$ and therefore overstates preemptive waiting.

## Common mistakes

Students often write the $c\mu$ index as $c/\mu$ instead of $c\mu$. Since $\mu$ is service rate, larger $\mu$ means shorter service time and higher index, so a class with high waiting cost and fast service gets top priority.

Another mistake forgets that $\rho_1$ alone appears in the denominator for the highest-priority class. Including total utilization in $W_1$ incorrectly counts delays from lower-priority classes that class 1 never experiences. Students also compute waiting time instead of sojourn time; total time in system adds the class's own mean service time $1/\mu_k$.

## Related concepts

Priority queues extend the Pollaczek-Khinchine residual-time analysis from $M/G/1$ to multiple classes and connect to scheduling and cost-based resource allocation. They build on Little's law and utilization and they appear in service operations, hospital triage models and telecommunication traffic engineering.
