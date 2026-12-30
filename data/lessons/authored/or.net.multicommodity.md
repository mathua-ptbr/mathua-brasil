# Multi-commodity flow and LP relaxations

Multi-commodity flow routes several distinct commodities through one shared network, coupling them only through shared arc capacities. Each commodity has its own conservation equations and demand, so the model keeps one flow variable per commodity and per arc. The shared capacity rows break the total unimodularity that single-commodity flow enjoys, making fractional LP relaxations and weak integrality gaps central features of the theory.

## Definition and notation

Let $K$ be a finite set of commodities. Each commodity $k \in K$ has a source $s_k$, a sink $t_k$ and a demand $d_k \ge 0$. Variables $x_{ij}^k \ge 0$ give the flow of commodity $k$ on arc $(i,j) \in A$. Arc $(i,j)$ has capacity $u_{ij} \ge 0$ shared by all commodities and commodity-specific unit costs $c_{ij}^k$. The multi-commodity flow linear program is
$$\min \sum_{k \in K} \sum_{(i,j) \in A} c_{ij}^k x_{ij}^k$$
subject to commodity flow conservation at every node, shared capacity constraints
$$\sum_{k \in K} x_{ij}^k \le u_{ij} \quad \text{for every arc } (i,j)$$
and bounds $x_{ij}^k \ge 0$. The LP relaxation drops any requirement that a commodity use a single unsplit path.

## Assumptions and derivation

The standard LP model assumes flow can split fractionally and arc capacities are additive across commodities. If commodities cannot share capacity, the shared constraint is omitted and the problem decomposes into separate single-commodity min-cost flows, one per commodity. With shared capacity the matrix is block-diagonal in commodity rows but coupled by capacity rows whose entry pattern is not a network incidence matrix.

To see why integrality can fail, consider a node with two incoming commodity arcs and one shared outgoing arc. The capacity row contains multiple variables from different commodity blocks. A small submatrix can have determinant greater than one, so basic solutions may be fractional. Nevertheless the LP remains a valid convex relaxation: every integral feasible multi-commodity flow is feasible for the LP, so the optimal LP value is a lower bound on the optimal unsplittable or integer flow.

A simple capacity bound follows directly from the shared constraint. If two commodities with demands $d_1$ and $d_2$ must both traverse a single shared arc of capacity $C$, the total flow through that arc cannot exceed $\min(d_1 + d_2, C)$. This bound holds for any feasible relaxation because no commodity can exceed its demand and the arc cannot exceed its capacity.

## Algorithm and worked example

For a small number of commodities, column generation or a path-based LP formulation writes one variable per candidate path. The master problem selects path flows subject to demand equalities and shared arc capacities. Pricing finds a negative reduced-cost path for each commodity using shortest paths with arc lengths equal to $c_{ij}^k$ plus dual capacity prices. Dantzig-Wolfe decomposition and Lagrangian relaxation decouple the commodities by assigning temporary prices to shared capacities.

Worked example. Two commodities have demands $d_1 = 14$ and $d_2 = 11$ units and both must cross a shared arc of capacity $C = 20$. The independent demands sum to 25, which exceeds capacity 20. In the LP relaxation the maximum total flow across the shared arc is
$$\min(14 + 11, 20) = 20 \text{ units}.$$
At node balance, suppose a commodity arrives with 18 units, receives 9 units of node supply and withdraws 7 units of local demand. Its required outflow is $18 + 9 - 7 = 20$ units. A two-commodity routing of 9 units of commodity 1 at cost 4 per unit and 6 units of commodity 2 at cost 7 per unit has total variable cost
$$9 \times 4 + 6 \times 7 = 36 + 42 = 78.$$

## Counterexample

Solving each commodity separately and then summing the routes ignores the shared capacity rows. With two commodities each demanding 8 units across a shared arc of capacity 10, each independent min-cost flow may route 8 units through that arc, suggesting a combined flow of 16. The combined routing is infeasible because $16 > 10$, so separate shortest-path routing is not a feasible multi-commodity solution.

A second counterexample to integrality is the loss of total unimodularity once two commodities share an arc. A fractional LP optimum can split a unit of flow across two paths even when every demand and capacity is an integer. Rounding each commodity independently can then violate shared capacity or miss a demand.

## Common mistakes

A common mistake is using a single shared flow variable $x_{ij}$ for all commodities. That loses commodity identity, makes per-commodity conservation impossible and turns the model back into a single-commodity flow.

Another mistake is assuming the multi-commodity LP relaxation is always integral because each commodity block looks like a network matrix. The coupling capacity rows destroy total unimodularity. Students also confuse node supply with demand signs and assign the same cost variable to every commodity even when costs differ by commodity.

## Related concepts

Multi-commodity flow generalizes minimum-cost network flow and motivates Lagrangian decomposition and column generation. Fixed-charge network design adds binary arc-opening variables on top of multi-commodity coupling and cutting-plane methods are used to strengthen the resulting LP relaxations.
