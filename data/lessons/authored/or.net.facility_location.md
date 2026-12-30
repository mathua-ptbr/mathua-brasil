# Uncapacitated and capacitated facility location

Facility location decides where to open service sites and how to assign customer demand to them. Opening a site incurs a fixed cost independent of the volume served, while serving a customer incurs a per-unit transportation cost. Uncapacitated models allow any open site to serve unlimited demand, while capacitated models limit each site's throughput. Fixed charges create economies of scale and make location a combinatorial optimization problem.

## Definition and notation

Let $I$ be a set of candidate facility sites and $J$ a set of customers. Each site $i \in I$ has fixed opening cost $f_i \ge 0$ and capacity $U_i$ in the capacitated model. Customer $j \in J$ has demand $d_j \ge 0$ and assigning customer $j$ to site $i$ costs $c_{ij}$ per unit of demand. Define binary variables $y_i \in \{0,1\}$ with $y_i = 1$ when site $i$ opens and assignment variables $x_{ij} \ge 0$ giving the fraction of customer $j$ served by site $i$. The uncapacitated facility location model is
$$\min \sum_{i \in I} f_i y_i + \sum_{i \in I} \sum_{j \in J} c_{ij} d_j x_{ij}$$
subject to $\sum_{i \in I} x_{ij} = 1$ for each $j$, $x_{ij} \le y_i$ for every $i,j$ and $y_i \in \{0,1\}$. The capacitated version adds $\sum_{j \in J} d_j x_{ij} \le U_i y_i$ for each site.

## Assumptions and derivation

The standard model assumes Euclidean or known assignment costs, demand that can be split fractionally in the LP relaxation, additive fixed and transport costs and no economies or diseconomies beyond the fixed charge. In the uncapacitated case, if a site opens, each customer can be assigned entirely to its cheapest open site because there is no capacity coupling. In the capacitated case, assignment is constrained by site throughput and can split demand.

The linking constraint $x_{ij} \le y_i$ enforces the logical implication that customer $j$ may receive flow from site $i$ only if site $i$ opens. Setting $y_i = 0$ forces all $x_{ij} = 0$ for that site. If $y_i = 1$, the linking constraint is inactive for $x_{ij} \le 1$.

For capacitated feasibility, total open capacity must cover total demand. If all open facilities are identical with capacity $U$ and fixed cost $f$, the minimum number required by capacity alone is
$$k_{\min} = \left\lceil \frac{\sum_j d_j}{U} \right\rceil,$$
so any feasible plan has fixed cost at least $f k_{\min}$. This is a valid lower bound when facility sites are identical, although actual assignment geometry may require more or different sites.

The uncapacitated facility location problem is NP-hard because it contains set cover as a special case. Its LP relaxation can be strengthened by valid inequalities and solved by branch-and-bound or approximation algorithms, while small instances can be evaluated by enumerating subsets of open sites.

## Algorithm and worked example

For small instances, enumerate candidate open subsets, assign each customer to its cheapest open facility and sum fixed plus transport costs. For larger instances, use an integer programming solver with the formulation above or the primal-dual and greedy 3-approximation algorithms for metric UFL. Capacitated instances use the same branching model with added capacity rows and can be strengthened with flow-cover and knapsack inequalities.

Worked example. An uncapacitated solution opens $k = 3$ facilities at fixed cost $f = 120$ each. Total demand is $d = 45$ units and unit transportation cost is $c = 4$. Fixed cost is
$$3 \times 120 = 360,$$
transportation cost is
$$45 \times 4 = 180,$$
and total cost is $360 + 180 = 540$.

For a capacitated instance with demand $d = 58$, identical capacity $U = 15$ and fixed cost $f = 90$, the minimum number of facilities by capacity is
$$\left\lceil \frac{58}{15} \right\rceil = 4,$$
with minimum fixed cost $4 \times 90 = 360$.

For two candidate sites with demand $d = 40$, site A has fixed cost 100 and unit transport cost 2, while site B has fixed cost 50 and unit transport cost 5. Site A costs $100 + 2(40) = 180$ and site B costs $50 + 5(40) = 250$, so the better choice is site A at total cost 180.

## Counterexample

Ignoring capacity can choose an infeasible open set. Suppose two customers each demand 10 units. Site A has the lowest unit transport cost and capacity 10, while site B is more expensive with capacity 20. Assigning both customers to A minimizes the uncapacitated objective but violates A's capacity because $10 + 10 = 20 > 10$. A feasible solution must route at least part of the demand to B.

A second counterexample is opening a site with no assigned demand. The fixed cost $f_i > 0$ is pure waste, so an optimal solution never opens an unused facility. In a proposed plan with an open site serving zero customers, closing it strictly reduces cost without affecting feasibility.

## Common mistakes

Students sometimes charge fixed cost per unit shipped rather than once per open facility, which removes the economy of scale that defines facility location. Another mistake omits the linking constraint $x_{ij} \le y_i$, allowing customers to receive service from closed sites.

In capacitated problems, using total demand divided by capacity without rounding up undercounts the number of identical facilities. A related mistake treats the capacity lower bound as sufficient for feasibility when site locations and assignment costs may force additional open capacity. Finally, fractional LP solutions with $y_i$ between zero and one are relaxations, not implementable opening decisions.

## Related concepts

Facility location builds on transportation and assignment models and on integer programming branching. It connects to vehicle routing because depot location and delivery routes interact and to fixed-charge network design because opening arcs shares the same fixed-charge linking logic as opening facilities.
