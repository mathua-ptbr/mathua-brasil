# Open Jackson queueing networks

An open Jackson network generalizes tandem queues to a network of nodes where external arrivals enter, customers move between nodes according to routing probabilities and eventually leave. Under Markovian assumptions, the stationary distribution of the joint queue-length vector has product form, so each node behaves like an independent $M/M/c$ queue with arrival rate equal to its total traffic. Traffic equations determine those total arrival rates from external arrivals and routing probabilities.

## Definition and notation

Let nodes be $i = 1, \dots, m$. External arrivals to node $i$ form a Poisson process of rate $r_i \ge 0$. A customer departing node $j$ routes to node $i$ with probability $p_{ji}$, leaves the network with probability $1 - \sum_i p_{ji}$ and all routing choices are independent of queue states. Node $i$ has $c_i$ identical exponential servers with per-server rate $\mu_i$. The traffic equations for total arrival rates $\lambda_i$ are
$$\lambda_i = r_i + \sum_{j=1}^{m} \lambda_j p_{ji}, \qquad i = 1,\dots,m.$$
Stability requires $\lambda_i < c_i \mu_i$ at every node, with utilization $\rho_i = \lambda_i/(c_i\mu_i)$. The stationary joint distribution is product form:
$$P(n_1,\dots,n_m) = \prod_{i=1}^{m} P_i(n_i),$$
where $P_i(n_i)$ is the stationary distribution of an isolated $M/M/c_i$ queue with arrival rate $\lambda_i$ and service rate $\mu_i$. For single-server nodes this gives $P_i(0) = 1-\rho_i$ and in particular the probability all nodes are empty is $\prod_i (1-\rho_i)$.

## Assumptions and derivation

Open Jackson networks assume Poisson external arrivals, exponential service times at each server, independent routing decisions with fixed probabilities, unlimited buffers and no state-dependent routing or blocking. The network is open because customers can leave and external customers can enter, so the total number in the network has no conservation constraint. Stability requires the effective traffic at every node to be below its service capacity.

The traffic equation derivation is flow balance over long time. Arrivals to node $i$ come from external stream $r_i$ plus departures from every node $j$ routed to $i$. In stationarity the departure rate from node $j$ equals its arrival rate $\lambda_j$ because each customer eventually leaves the node. Thus total inflow rate to $i$ is $r_i + \sum_j \lambda_j p_{ji}$ and stationarity sets this equal to $\lambda_i$. In matrix form $\lambda = r + \lambda P$ where $P$ is the routing matrix; if spectral radius of $P$ is below one, $(I-P^T)\lambda = r$ has a unique nonnegative solution.

Jackson's theorem proves product form by substituting the product-form candidate into the global balance equations of the continuous-time Markov chain. Transitions that increase or decrease one node's queue length combine with routing terms from other nodes. The routing probabilities fold into effective arrival rates satisfying the traffic equations, making the balance equations separate node by node exactly as for independent birth-death queues. Once product form holds, node marginals are $M/M/c_i$ distributions and queue lengths at distinct nodes are independent at a fixed time. Expected total number in network is $\sum_i L_i$ and probability a path of nodes is empty factors across nodes.

## Algorithm and worked example

Solve the traffic equations for all $\lambda_i$, verify $\lambda_i < c_i\mu_i$, compute each node's utilization and isolated $M/M/c_i$ stationary distribution, then multiply probabilities across nodes for joint events and sum means for expected totals. For a feedforward network where routing goes only from node 1 to node 2, the equations solve sequentially; for cycles, solve a linear system.

Worked example. An open network has two nodes. External arrivals are $r_1 = 10$ per hour at node 1 and $r_2 = 4$ per hour at node 2. A fraction $p = 25$ percent of node 1 departures routes to node 2. Then $\lambda_1 = r_1 = 10$ and the traffic equation for node 2 gives
$$\lambda_2 = r_2 + 0.25 \lambda_1 = 4 + 0.25 \times 10 = 6.50 \text{ per hour}.$$
If node 2 has service rate $\mu_2 = 13$ per hour, its utilization is $\rho_2 = 6.5/13 = 0.50$.

For a two-node network with single-server nodes, suppose node 1 has arrival rate 4 and service rate 8 and node 2 has arrival rate 6 and service rate 10. Then $\rho_1 = 0.5$ and $\rho_2 = 0.6$, so the stationary probability both nodes are empty is
$$P(0,0) = (1-0.5)(1-0.6) = 0.5 \times 0.4 = 0.20.$$

## Counterexample

A closed network has no external arrivals and a fixed customer population $N$, so its traffic equations differ by a normalization constant and queue lengths are not independent. Applying the open product-form formula $\prod(1-\rho_i)$ to a closed network ignores the fixed-population constraint and the normalizing constant over states with $\sum n_i = N$. The open traffic equation with $r_i = 0$ has only the trivial solution $\lambda = 0$ when routing is conservative, confirming that throughput in a closed network is determined by the customer population rather than external rates.

A second counterexample is a network with blocking or finite buffers. If node 2 is full, node 1 cannot transfer customers, which couples queue lengths and violates the independent routing and unlimited-buffer assumptions. Product form no longer holds and the open Jackson traffic equations overestimate throughput because they ignore blocking.

## Common mistakes

Students often transpose the routing matrix in the traffic equation or use external rate $r_i$ as total arrival rate. Total rate includes all internal routed flow from other nodes, so a node with zero external arrivals can still have positive $\lambda_i$.

A frequent error multiplies probabilities of node events without checking that product form applies or assumes departures from one node are independent of its queue state at every time. The independence in Jackson product form concerns joint stationary queue lengths, not arbitrary temporal independence. Students also forget to check stability at every node, not just total network utilization.

## Related concepts

Open Jackson networks generalize Burke's theorem and tandem queues to arbitrary routing topologies. They rely on traffic flow balance, Markovian birth-death marginals and product-form stationary distributions. Closed networks require Gordon-Newell analysis, while non-Markovian or blocking networks need approximation or discrete-event simulation.
