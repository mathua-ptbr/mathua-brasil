# Fixed-charge network design and cut inequalities

Fixed-charge network design pays a binary opening cost for each arc that carries positive flow, in addition to a per-unit flow cost. This models infrastructure decisions such as building links, laying cable or expanding capacity, where cost is dominated by a setup charge rather than usage. Cut inequalities express the requirement that enough capacity crosses every partition separating demand from supply and they form the basis of cutting-plane algorithms for network design.

## Definition and notation

Let $G = (V, A)$ be a directed network with binary design variables $y_a \in \{0,1\}$ for arcs $a \in A$, fixed opening cost $f_a \ge 0$, capacity $U_a \ge 0$ and variable flow cost $c_a \ge 0$. Flow variables $f_a$ (or $x_a$) satisfy $0 \le x_a \le U_a y_a$, so flow on arc $a$ is allowed only if the arc is opened. A single-commodity fixed-charge network design model minimizes
$$\sum_{a \in A} f_a y_a + \sum_{a \in A} c_a x_a$$
subject to flow conservation with source supply $D$ and sink demand $D$, linking constraints $x_a \le U_a y_a$ and integrality $y_a \in \{0,1\}$. In the undirected Steiner tree problem, terminals must be connected by a minimum-edge-cost subgraph and every cut separating terminals must contain at least one selected edge.

For a cut $(S, V \setminus S)$, let $\delta(S)$ denote the set of arcs with one endpoint in $S$ and one outside. In an undirected complete graph with $|S| = a$ and $|V \setminus S| = b$, the number of crossing edges is $ab$.

## Assumptions and derivation

The fixed-charge model assumes costs and capacities are known constants, opening an arc incurs its full fixed cost whether flow is tiny or large and arc flow is continuous. The LP relaxation replaces $y_a \in \{0,1\}$ with $0 \le y_a \le 1$ and often sets $y_a = x_a/U_a$ at optimum, which underprices fractional capacity.

A cut inequality for a single commodity with demand $D$ follows from summing flow conservation over all nodes in $S$ when $S$ contains the source and not the sink. Internal arcs cancel because each contributes once positively and once negatively, leaving
$$\sum_{a \in \delta^+(S)} x_a - \sum_{a \in \delta^-(S)} x_a = D.$$
Since reverse flow is nonnegative, $\sum_{a \in \delta^+(S)} x_a \ge D$. Combined with $x_a \le U_a y_a$, this yields the capacity cut inequality $\sum_{a \in \delta^+(S)} U_a y_a \ge D$. Every feasible integer design must satisfy it for every $s$-$t$ cut.

When capacity must be met by opening parallel identical arcs of capacity $u$, demand $d$ requires at least $\lceil d/u \rceil$ open arcs. That ceiling is itself a cut inequality summed over the parallel arc set. In general, cut inequalities are necessary conditions and the LP relaxation strengthened by them gives lower bounds used inside branch-and-cut.

## Algorithm and worked example

A basic branch-and-cut scheme solves the LP relaxation with linking constraints, separates violated cut inequalities by finding minimum cuts with capacities $U_a y_a$, adds the violated cuts and branches on fractional $y_a$ variables. For the pure fixed-charge transshipment with a small network, the same method is known as the fixed-charge network flow problem. The Steiner tree variant can be solved by dynamic programming over terminal subsets for small terminal counts or by integer programming with cut constraints.

Worked example. A design opens two arcs with fixed charges $f_1 = 150$ and $f_2 = 80$. It sends $d = 12$ units of flow on the first arc at unit cost $c_1 = 3$ and no flow on the second. Total cost is
$$150 + 80 + 12 \times 3 = 230 + 36 = 266.$$

In a complete graph cut separating $a = 4$ nodes from $b = 6$ nodes, the number of crossing edges is $4 \times 6 = 24$. Every Steiner tree connecting terminals on both sides must include at least one of those 24 edges.

For capacity expansion, suppose demand is $d = 50$, each parallel candidate arc has capacity $u = 20$ and fixed opening cost $f = 100$. The minimum number of arcs by cut capacity is $\lceil 50/20 \rceil = 3$, so the minimum opening cost is $3 \times 100 = 300$.

## Counterexample

The LP relaxation of the linking constraints can be strictly fractional and far below the integer optimum. Suppose demand is 10, a single arc has capacity 10 and fixed cost 100 and unit flow cost is zero. Setting $y = 0.5$ and $x = 5$ is feasible in the relaxation and costs 50, but no integer design can carry 10 units unless $y = 1$, costing 100. The relaxation underprices the fixed charge because it scales the opening decision linearly with flow.

Another failure is checking cut capacity only for the minimum cardinality cut. Different cuts have different opened capacities. A design can satisfy the cut with fewest edges and still violate a cut whose opened arcs are saturated. Every separating cut must be checked or separated algorithmically.

## Common mistakes

Students often write $x_a \le U_a$ without the $y_a$ multiplier, allowing flow on unopened arcs. Another mistake treats fixed cost as a per-unit charge, which removes the binary decision and gives an invalid lower bound that may understate total cost.

In cut inequalities, forgetting the direction of $\delta^+(S)$ and $\delta^-(S)$ can produce a bound with the wrong sign. Students also assume satisfying the three obvious cuts of a small graph guarantees connectedness; cut conditions must hold for all subsets or the formulation is incomplete.

## Related concepts

Fixed-charge network design extends minimum-cost flow and multi-commodity flow by adding binary arc decisions. It uses cut inequalities and cutting planes much as the TSP uses subtour cuts and its capacitated variants connect to facility location when arcs stand for open links with throughput limits.
