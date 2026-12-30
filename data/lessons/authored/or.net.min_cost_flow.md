# Minimum-cost network flow and total unimodularity

Routing supply to demand at minimum cost forces every intermediate node to balance what arrives with what leaves. A minimum-cost network flow model represents this as a linear program on a directed graph whose constraint matrix has one row per node and one column per arc. The special structure of that node-arc incidence matrix makes the constraint matrix totally unimodular, so every vertex of the feasible polytope is integral whenever supplies, demands and capacities are integers.

## Definition and notation

Let $G = (V, A)$ be a finite directed graph with arc capacities $u_{ij} \ge 0$ and unit costs $c_{ij} \in \mathbb{R}$ for each arc $(i,j) \in A$. Each node $v \in V$ has a supply $b_v \in \mathbb{Z}$; positive $b_v$ means the node produces flow and negative $b_v$ means it consumes flow, with $\sum_{v \in V} b_v = 0$. A feasible flow is a vector $x \in \mathbb{R}^{|A|}$ satisfying flow conservation
$$\sum_{(i,j) \in A} x_{ij} - \sum_{(j,i) \in A} x_{ji} = b_i \quad \text{for every } i \in V,$$
together with bounds $0 \le x_{ij} \le u_{ij}$ for every arc. The objective is to minimize total cost $\sum_{(i,j) \in A} c_{ij} x_{ij}$.

The node-arc incidence matrix $N$ has rows indexed by nodes and columns indexed by arcs, with entry $+1$ at the tail and $-1$ at the head of each arc. A matrix is totally unimodular when every square submatrix has determinant 0, 1 or $-1$. Because each column of $N$ has exactly one $+1$ and one $-1$, $N$ is totally unimodular.

## Assumptions and derivation

The integrality guarantee assumes finite capacities, a feasible flow, integer supplies and demands and a pure network constraint matrix. It does not require integer costs, because integrality of an optimal basic solution depends on the right-hand side $b$ and bound matrix, not on the objective coefficients.

The total unimodularity proof proceeds by induction on the size of a square submatrix of $N$. Any submatrix with a zero column has determinant zero. Otherwise choose a column with a single nonzero entry; its value is $+1$ or $-1$, so expanding along that column reduces the determinant to the determinant of a smaller network submatrix up to sign. A submatrix whose columns all have two nonzeros either contains a cycle, in which case the columns are linearly dependent and the determinant is zero or can be reduced after deleting a row because each column sums to zero in the full matrix. Repeating this argument leaves only 0, $+1$ or $-1$.

By Cramer's rule, every basic feasible solution solves $N_B x_B = b$. Since $N_B$ is unimodular, $x_B = N_B^{-1} b$ is an integer vector when $b$ is integer. Therefore solving the linear programming relaxation with the simplex or network simplex method returns an integer optimal flow and no branch-and-bound is needed.

## Algorithm and worked example

The cycle-canceling and network simplex algorithms keep a feasible flow and improve it through residual cycles. Build the residual network with forward residual capacity $u_{ij} - x_{ij}$ at cost $c_{ij}$ and backward residual capacity $x_{ij}$ at cost $-c_{ij}$. A negative-cost residual cycle strictly reduces cost. In network simplex, maintain a spanning-tree basis, compute node potentials from tree reduced costs and pivot along an entering arc cycle when a nonbasic arc has negative reduced cost.

Worked example. Two parallel arcs connect source $s$ to sink $t$. Arc A has capacity 6 and unit cost 2, while arc B has capacity 8 and unit cost 5. The supply at $s$ is 10 units. Since A is cheaper, send 6 units on A and the remaining 4 units on B. Total cost is
$$6 \times 2 + 4 \times 5 = 12 + 20 = 32.$$
The flow on each arc lies within its bounds and conservation holds at $s$ and $t$. If unit costs were reversed, the same fill-cheapest-first logic would send 8 units on the cheaper arc before using the remaining 2 on the expensive one.

## Counterexample

Total unimodularity is a property of the constraint matrix, not of network language in prose. Suppose a planner adds an unrelated side constraint $x_1 + x_2 \le 1$ where both variables are network arcs sharing the same tail. The augmented matrix now has a row with two $+1$ entries and its square submatrix can have determinant 2. The resulting LP can have a fractional vertex even with integer data, so rounding an LP solution is no longer unnecessary or safe. Another failure occurs when capacities are missing and an unbounded negative-cost cycle sends cost to $-\infty$.

## Common mistakes

A common mistake is solving a multi-commodity model with one flow variable per arc and assuming the single-commodity integrality theorem still applies. With several commodities, each shared capacity constraint couples columns from different commodities, the matrix loses total unimodularity and fractional optima can appear.

A second mistake is forgetting backward residual arcs during cycle canceling. Moving flow along a residual path may require canceling earlier flow on a forward arc. Without the reverse arc at cost $-c_{ij}$, the algorithm misses cheaper reroutings and can stop at a suboptimal flow. A third mistake is confusing the sign convention for node balance or reduced cost $c_{uv} + \pi_u - \pi_v$.

## Related concepts

This lesson builds on max-flow min-cut and linear programming standard form. It supplies the integrality foundation used by spanning-tree bases and network simplex, transportation and assignment problems and multi-commodity flow relaxations. Fixed-charge network design adds binary opening variables that deliberately break total unimodularity.
