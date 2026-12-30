# Spanning-tree bases and network simplex

Network simplex adapts the primal simplex method to minimum-cost flow by restricting every basis to a spanning tree of the underlying graph. Because a spanning tree on $n$ nodes has exactly $n-1$ arcs, the basis equations triangularize and node potentials can be computed by a single traversal. Reduced costs of nonbasic arcs then certify optimality or select an entering arc whose fundamental cycle yields a ratio-test step.

## Definition and notation

Let $G = (V, A)$ be a connected directed network with $n = |V|$ nodes and $m = |A|$ arcs. A basis $B \subset A$ is a spanning tree: it is acyclic and connects all $n$ nodes, so $|B| = n - 1$. The remaining $m - n + 1$ arcs are nonbasic and sit at either their lower bound 0 or their upper bound $u_{ij}$. A basic flow $x_B$ is determined uniquely by the node balances after nonbasic arcs are fixed at bounds.

For a basis $B$, node potentials $\pi_i$ satisfy $\pi_i - \pi_j = c_{ij}$ along each basic arc $(i,j)$ or the equivalent convention $\pi_j - \pi_i = c_{ij}$. The reduced cost of an arc is
$$\bar c_{ij} = c_{ij} + \pi_i - \pi_j,$$
with the sign convention that for a basic arc $\bar c_{ij} = 0$. A nonbasic arc at its lower bound with $\bar c_{ij} < 0$ can decrease cost by entering the basis. A nonbasic arc at its upper bound with $\bar c_{ij} > 0$ can also decrease cost by decreasing its flow.

## Assumptions and derivation

The method assumes a feasible bounded flow, a connected support network and no degeneracy unless anti-cycling rules are added. If the network has several connected components, one artificial root node or separate simplex bases are needed. Costs may be negative, but finite capacities keep the objective bounded.

Given a nonbasic entering arc $e = (p,q)$, adding $e$ to the tree $B$ creates a unique cycle. Sending $\theta$ units around that cycle in the improving direction changes each cycle arc by $\theta$ with a sign. The cost change per unit is exactly the reduced cost $\bar c_{e}$ because basic arcs have zero reduced cost and the potentials telescope around the cycle:
$$\Delta \text{cost} = \theta \sum_{\text{cycle}} c_{ij} s_{ij} = \theta \bar c_e.$$
The ratio test limits $\theta$ by the first cycle arc whose lower or upper bound is reached. That arc leaves the tree and the updated basis remains a spanning tree. The proof of optimality mirrors LP duality: if every nonbasic arc satisfies $\bar c_{ij} \ge 0$ at lower bound and $\bar c_{ij} \le 0$ at upper bound, no feasible cycle has negative cost, so the current flow is optimal.

## Algorithm and worked example

Initialization requires a feasible spanning-tree basis, often found by a phase-one artificial arc method or a known basic feasible flow. Each iteration performs four steps: compute node potentials from the tree, scan nonbasic arcs for a violating reduced cost, select an entering arc, then perform the cycle ratio test to choose the leaving arc and update flows.

Worked example. A connected network has $n = 5$ nodes and $m = 9$ arcs. A spanning-tree basis therefore has $5 - 1 = 4$ tree arcs and $9 - 4 = 5$ nonbasic arcs. Suppose 2 of the nonbasic arcs are currently fixed at their upper bounds. Then $5 - 2 = 3$ nonbasic arcs remain at lower bounds. For a basis pivot, suppose shifting flow $\theta = 4$ units around the fundamental cycle has entering arc cost $c_{\text{enter}} = 9$ and leaving reverse arc cost $c_{\text{leave}} = 5$. The objective change is
$$\Delta = \theta(c_{\text{enter}} - c_{\text{leave}}) = 4(9 - 5) = 16.$$
Because the pivot was selected as improving, a negative value would indicate a cost decrease, while the positive value here reflects the stated cost orientation.

## Counterexample

A spanning-tree basis requires the basis arcs to connect all nodes. If the graph is disconnected, no spanning tree exists and the basis has fewer than $n-1$ arcs, so the potential equations do not determine all $n$ potentials uniquely. Another failure is treating an arbitrary set of $n-1$ arcs as a basis when those arcs contain a cycle and leave a node isolated: the resulting submatrix is singular, so basic flows and potentials are not well defined.

Degeneracy is a subtler failure of naive pivoting. When the ratio test gives $\theta = 0$, the basis changes but the flow and objective do not. Without a Bland rule or lexicographic perturbation the same degenerate basis can recur, creating cycling even though the simplex method terminates in exact arithmetic under a valid anti-cycling rule.

## Common mistakes

Students often count nonbasic arcs as $m - n$ rather than $m - (n - 1) = m - n + 1$. The missing one is the distinction between a tree on $n$ nodes and a tree on $n-1$ nodes.

A second error flips the sign of the reduced cost or uses the forward cost of the leaving arc instead of the reverse direction. Always derive the cycle cost directly from the direction in which flow moves, then compare with $c_{uv} + \pi_u - \pi_v$. A third error updates tree flows without preserving flow conservation at the nodes on the cycle.

## Related concepts

Network simplex specializes the simplex pivot to network structure. It builds directly on minimum-cost flow and total unimodularity and it provides an efficient engine for transportation and assignment models. Degeneracy and anti-cycling rules connect it to general linear programming simplex methods.
