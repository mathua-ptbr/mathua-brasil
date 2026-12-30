# Traveling salesman and vehicle routing formulations

The traveling salesman problem seeks the shortest closed tour visiting every city exactly once, while the vehicle routing problem generalizes it to a fleet of capacitated vehicles serving customers from a depot. Both models are combinatorial and NP-hard, so their integer programming formulations rely on structural inequalities such as subtour elimination cuts and capacity bounds. Their relaxations guide branch-and-bound and cutting-plane algorithms.

## Definition and notation

For the symmetric traveling salesman problem on a set of $n$ cities with symmetric distances $c_{ij} = c_{ji} \ge 0$, binary variables $x_{ij} \in \{0,1\}$ indicate whether edge $\{i,j\}$ is used in the tour. The degree-constrained formulation requires each city to have degree two:
$$\sum_{j \ne i} x_{ij} = 2 \quad \text{for every city } i,$$
and must be completed with subtour elimination constraints. For every nonempty proper subset $S \subset V$ with $2 \le |S| \le n-2$, the cut constraint
$$\sum_{i \in S, j \notin S} x_{ij} \ge 2$$
forces the tour to leave and re-enter $S$. Complementary subsets $S$ and $V \setminus S$ define the same cut.

In vehicle routing, a depot 0 is given together with customers $1,\dots,n$, each with demand $q_i$ and vehicles of capacity $Q$. A route is a depot-tour-depot cycle serving a subset of customers whose total demand is at most $Q$. Every customer must be visited exactly once across all routes.

## Assumptions and derivation

TSP formulations assume a complete metric or at least triangle-inequality cost matrix when using standard approximations, though integer programming formulations accept any costs. Symmetric TSP identifies a tour with its reversal, so the number of distinct tours up to reversal and starting city is $(n-1)!/2$ for $n \ge 3$. Fixing a start city removes rotational symmetry and then identifying reversed traversals halves the count.

For the count of subtour inequalities, there are $2^n$ subsets of $V$. The empty set and full set do not define proper cuts. Singletons and co-singletons ($n-1$ elements) would refer to an edge, not a nontrivial subtour and are excluded in the standard nontrivial count. That leaves subsets with sizes 2 through $n-2$, whose number is
$$2^n - 1 - n - n - 1 = 2^n - 2 - 2n.$$
Identifying each subset with its complement pairs these cuts, so the number of distinct nontrivial subtour elimination inequalities is
$$\frac{2^n - 2 - 2n}{2} = 2^{n-1} - n - 1.$$
For $n = 4$, only subsets of size 2 remain, giving 3 distinct cut inequalities.

For VRP capacity, total demand across all customers is $\sum_i q_i$. Since each vehicle carries at most $Q$, any routing requires at least
$$k_{\min} = \left\lceil \frac{\sum_i q_i}{Q} \right\rceil$$
vehicles. This bound is necessary but not always sufficient because geography and route duration constraints can require more vehicles.

## Algorithm and worked example

Small TSP instances can be solved by dynamic programming over subsets in $O(n^2 2^n)$ time or by branch-and-bound with subtour elimination cutting planes. For VRP, column generation or branch-and-price generates feasible routes as columns and solves a set-partitioning master problem. Heuristics such as nearest neighbor, savings and local search provide upper bounds, while LP relaxations provide lower bounds.

Worked example. For a symmetric TSP on $n = 5$ cities, the number of distinct nontrivial subtour elimination inequalities is
$$2^{5-1} - 5 - 1 = 16 - 6 = 10.$$
These correspond to the $\binom{5}{2} = 10$ cuts with a two-city side.

For a VRP instance with three customer demands 6, 7 and 5 and vehicle capacity $Q = 8$, total demand is $6 + 7 + 5 = 18$, so the capacity lower bound on vehicles is
$$\left\lceil \frac{18}{8} \right\rceil = 3.$$
No two of these demands fit together because $6 + 5 = 11 > 8$, so each vehicle serves one customer and 3 vehicles are indeed required.

For a routing instance with $n = 12$ customers and a first vehicle that must receive an unordered subset of $k = 3$ customers, the number of candidate subsets is
$$\binom{12}{3} = 220.$$

## Counterexample

The degree constraints alone do not define a TSP tour. On six cities, a feasible solution to the degree equations can be two disjoint three-city cycles, each city having degree two, yet the solution is disconnected and not a single tour. Subtour elimination cuts are required to forbid such disconnected cycle covers.

A second counterexample is assuming the capacity lower bound for VRP is always achievable. If three customers each demand 4 units with capacity 8 and locations lie on three far-separated branches, two customers could fit by capacity but may violate a driving-time limit not captured by the pure demand bound. Even with only demand capacity, indivisible customer demands can make the ceiling bound loose; for demands 5,5,5 and $Q = 6$, $\lceil 15/6 \rceil = 3$ is tight, but for demands 4,4,4,4 and $Q = 7$, ceiling is 3 while each route can carry at most one customer, so 4 vehicles are needed.

## Common mistakes

Students often count all $n!$ orderings of $n$ cities as distinct tours, forgetting rotation and reversal symmetry. When symmetry is ignored, fixing a starting city gives $(n-1)!$ directed tours, while symmetric undirected tours number $(n-1)!/2$.

A common formulation error is omitting subtour elimination constraints and accepting a disconnected cycle cover. In VRP, students sometimes use average demand instead of total demand to estimate fleet size or forget that one customer demand larger than vehicle capacity makes the instance infeasible.

## Related concepts

The TSP is a special case of vehicle routing with one uncapacitated vehicle and connects to assignment relaxations and subtour cutting planes. VRP builds on TSP plus facility location and bin-packing capacity logic. Both rely on graph theory, integer programming and route-generation methods.
