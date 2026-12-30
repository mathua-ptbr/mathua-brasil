# Transportation and assignment problems

Transportation problems move goods from supply sources to demand destinations at minimum cost, while assignment problems match workers to jobs with one-to-one constraints. Both are special minimum-cost network flow models with totally unimodular constraint matrices, so their linear programming relaxations have integral optimal solutions. Their tableaus and specialized algorithms exploit the bipartite structure to avoid generic simplex overhead.

## Definition and notation

A balanced transportation problem has $m$ supply sources with supplies $s_i \ge 0$ and $n$ destinations with demands $d_j \ge 0$ satisfying $\sum_i s_i = \sum_j d_j$. Unit shipping costs are $c_{ij}$. Decision variables $x_{ij} \ge 0$ give the amount shipped from source $i$ to destination $j$ and the model is
$$\min \sum_{i=1}^m \sum_{j=1}^n c_{ij} x_{ij} \quad \text{subject to} \quad \sum_j x_{ij} = s_i, \quad \sum_i x_{ij} = d_j.$$
An assignment problem has $n$ workers and $n$ jobs with cost matrix $C = (c_{ij})$ and binary variables $x_{ij} \in \{0,1\}$ such that each worker and job is matched once. The LP relaxation replaces $x_{ij} \in \{0,1\}$ with $x_{ij} \ge 0$ and remains integral.

## Assumptions and derivation

Balanced transportation assumes total supply equals total demand; when one side is larger, a dummy destination or dummy source with zero cost restores balance. Costs need not be nonnegative, but all supplies and demands must be nonnegative. A nondegenerate basic feasible solution of the $m \times n$ transportation tableau has exactly $m + n - 1$ basic cells, one fewer than the total number of row and column equations because the sum of all row equations equals the sum of all column equations, creating one linear dependence.

The upper bound on basic cells follows from rank. The constraint matrix has $m+n$ rows, but the all-ones linear combination of source rows equals the all-ones combination of destination rows, so rank is $m+n-1$. A basic solution sets all but $m+n-1$ variables to zero, provided the basis is nonsingular. Degeneracy occurs when one or more basic cells carry value zero, so fewer than $m+n-1$ entries are positive even though the basis has $m+n-1$ cells.

Integrality follows from total unimodularity of the bipartite incidence matrix: each variable column has a $+1$ in one source row and a $+1$ in one destination row after a sign flip and the matrix is a network incidence matrix with a row deleted. Integer supplies and demands then produce integer vertices.

The assignment model admits the same argument and Hall's marriage theorem characterizes when a perfect matching exists. The Hungarian algorithm maintains dual labels $u_i$ and $v_j$ with $u_i + v_j \le c_{ij}$ and builds an equality graph until an augmenting matching saturates all workers.

## Algorithm and worked example

For transportation, the stepping-stone or MODI method starts with a basic feasible solution from the northwest-corner or minimum-cost rule, computes dual potentials from basic cells, evaluates reduced costs $c_{ij} - u_i - v_j$ on nonbasic cells and pivots along the unique closed loop of a negative reduced-cost cell.

Worked example. A balanced transportation tableau has $m = 3$ sources and $n = 4$ destinations. Its basic solution therefore has $3 + 4 - 1 = 6$ basic cells. If the tableau is nondegenerate, all six carry strictly positive flow.

For an assignment model placing $k = 4$ distinct inspectors into $n = 20$ distinct sites with at most one inspector per site, the number of injective assignments is
$$20 \times 19 \times 18 \times 17 = 116{,}280.$$
The first inspector has 20 choices and the second has 19. Continuing for four factors counts every ordered assignment without repetition.

## Counterexample

A greedy assignment that processes workers in order and gives each the cheapest remaining job can fail. With two workers and two jobs, let the cost matrix be
$$C = \begin{pmatrix} 1 & 2 \\ 2 & 100 \end{pmatrix}.$$
Greedy gives worker 1 job 1 at cost 1 and forces worker 2 into job 2 at cost 100, for total 101. The optimal assignment gives worker 1 job 2 at cost 2 and worker 2 job 1 at cost 2, for total 4. The counterexample shows that local cheapest choices do not solve an assignment problem without dual prices or augmenting paths.

For transportation, ignoring balance and solving an unbalanced tableau directly breaks the $m+n-1$ rank count. Without a dummy row or column, the row and column equations are inconsistent and no basic feasible solution exists.

## Common mistakes

A frequent mistake is requiring $m+n$ basic cells because there are $m+n$ constraints. One constraint is redundant, so a basis has $m+n-1$ cells. A related mistake declares a degenerate tableau infeasible because some basic cells are zero; zero-valued basic cells are legal and signal degeneracy rather than infeasibility.

In assignment problems, students sometimes allow a worker to take two jobs or forget to subtract the full row and column minima in the Hungarian method. They also confuse the cost of a matching with the sum of independently cheapest edges, which the two-by-two counterexample refutes.

## Related concepts

Transportation and assignment are integral minimum-cost flow problems on bipartite networks. They connect minimum-cost flow and total unimodularity to facility location and vehicle routing, where assignment decisions reappear inside capacitated location and routing formulations.
