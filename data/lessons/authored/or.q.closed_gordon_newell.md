# Closed queueing networks and mean-value analysis

A closed queueing network holds a fixed population of customers circulating among nodes without external arrivals or departures. Because total customers are conserved, queue lengths are correlated and the open product-form traffic equations do not apply directly. Gordon-Newell product form still holds for Markovian closed networks and mean-value analysis computes mean performance measures for small customer populations iteratively without evaluating the full normalizing constant.

## Definition and notation

Consider a closed network with $m$ nodes and a fixed customer population $N \ge 1$. Each node $i$ is a single server with exponential service time having mean $s_i$ (the service demand per visit) and routing probabilities $p_{ij}$ are irreducible and conservative, $\sum_j p_{ij} = 1$. Each customer has a visit ratio $e_i$ to node $i$ satisfying $e_i = \sum_j e_j p_{ji}$, normalized so the total throughput is $X$ and throughput at node $i$ is $X_i = e_i X$. The Gordon-Newell product-form stationary distribution over states $n$ with $\sum_i n_i = N$ is
$$P(n) = \frac{1}{G(N)} \prod_{i=1}^{m} \frac{(e_i s_i)^{n_i}}{n_i!},$$
where $G(N)$ is the normalizing constant summing over all states with population $N$.

For two single-server nodes with service times $s_1$ and $s_2$, mean-value analysis (MVA) initializes $Q_i(0) = 0$ and iterates for $n = 1, \dots, N$:
$$R_i(n) = s_i(1 + Q_i(n-1)), \qquad X(n) = \frac{n}{\sum_{i=1}^{m} R_i(n)}, \qquad Q_i(n) = X(n) R_i(n).$$
Here $X(n)$ is system throughput, $R_i(n)$ is mean response time at node $i$ with $n$ customers and $Q_i(n)$ is mean number at node $i$. As $N \to \infty$, throughput approaches the bottleneck bound $X_{\max} = 1/\max_i s_i$.

## Assumptions and derivation

The closed network model assumes a fixed population $N$, Markovian exponential service at single-server nodes, fixed routing probabilities independent of state and no blocking or priorities. The Gordon-Newell product form requires the routing chain to be irreducible and conservative so every customer keeps circulating. Service demands $s_i$ can be thought of as total service time per visit divided by visit frequency, giving load-independent service centers.

The MVA recursion comes from Little's law applied to node $i$ with population $n$. A customer arriving at node $i$ sees the server busy with probability equal to the mean number at node $i$ with $n-1$ customers because of the arrival theorem for closed networks. If the node has $Q_i(n-1)$ customers on average, by Little's law the fraction of time it is busy is $X_i(n-1)s_i = Q_i(n-1)$ for a single server, so response time at node $i$ with $n$ customers is $s_i(1 + Q_i(n-1))$. Total response time across nodes is $\sum_i R_i(n)$; throughput carries $n$ customers through this cycle, so Little's law for the whole system gives $X(n) = n/\sum_i R_i(n)$. Then node queue lengths follow from $Q_i(n) = X_i(n) R_i(n)$ with $X_i = X$ for visit ratio one.

The bottleneck throughput bound follows because no node can process more than one customer per service time $s_i$, so network throughput cannot exceed $1/s_i$ for any node $i$. Conversely, as population grows, all nodes eventually stay busy and throughput approaches the reciprocal of the largest service time.

## Algorithm and worked example

For MVA, initialize queues to zero. For each population level $n = 1, \dots, N$, compute each node response time $R_i(n) = s_i(1+Q_i(n-1))$, sum responses, compute throughput $X(n) = n/\sum_i R_i(n)$ and update $Q_i(n)=X(n)R_i(n)$. The final iteration gives performance at population $N$. For bottleneck analysis, compute $X_{\max}=1/\max_i s_i$.

Worked example. A closed network has $N = 3$ customers and two single-server nodes with service times $s_1 = 1$ minute and $s_2 = 3$ minutes. Iteration $n=1$: $R_1(1)=1$, $R_2(1)=3$, $X(1)=1/4=0.25$, $Q_1(1)=0.25$, $Q_2(1)=0.75$. Iteration $n=2$: $R_1(2)=1(1+0.25)=1.25$, $R_2(2)=3(1+0.75)=5.25$, $X(2)=2/6.5 \approx 0.3077$, $Q_1(2)=0.3846$, $Q_2(2)=1.6154$. Iteration $n=3$: $R_1(3)=1(1+0.3846)=1.3846$, $R_2(3)=3(1+1.6154)=7.8462$, $X(3)=3/9.2308 \approx 0.3250$ customers per minute and $Q_1(3)=0.3250 \times 1.3846 \approx 0.45$ customers.

For a three-node network with service times $s_1 = 2$, $s_2 = 5$ and $s_3 = 10$ minutes, the bottleneck is node 3 with service time 10, so the maximum asymptotic throughput is $1/10 = 0.1000$ customers per minute.

## Counterexample

Applying open Jackson traffic equations with zero external arrivals produces only the zero throughput solution, which is wrong for a closed network with $N > 0$. A closed network has fixed customer population, so throughput is determined by the normalizing constant and bottleneck service time, not by external arrival rates. Ignoring conservation and treating nodes as independent open queues misses the coupling that total queue lengths sum to $N$.

A second failure is using the bottleneck bound as exact throughput for finite $N$. With $N = 1$, a two-node network with service times 1 and 3 has throughput $1/(1+3) = 0.25$, not $1/3 \approx 0.333$, because the single customer spends time at both nodes. The bottleneck bound is approached only as population grows, not attained at small $N$.

## Common mistakes

Students often run MVA using the current iteration's queues $Q_i(n)$ instead of the previous iteration's $Q_i(n-1)$ when computing $R_i(n)$. The arrival theorem requires the network with one fewer customer in steady state, so the lag is essential.

Another mistake forgets that $X(n)$ equals throughput at each single-server node only when visit ratios are equal or normalized to one. With routing probabilities that send customers to node 1 more often than node 2, node throughputs differ and service demands should incorporate visit ratios. Students also confuse mean number at a node with total number across network; the sum $\sum_i Q_i(N)$ should equal $N$ at convergence.

## Related concepts

Closed queueing networks extend Jackson product form to conserved populations and use mean-value analysis as an efficient alternative to evaluating normalizing constants. They build on Little's law and bottleneck reasoning and they model systems such as manufacturing cells, computer batch throughput and health-care capacity planning with a fixed number of jobs.
