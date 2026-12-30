# Linear programming formulation of discounted MDPs

Discounted Markov decision processes can be solved as linear programs over value variables. The Bellman optimality equation is nonlinear because of the max over actions, but it is equivalent to a linear program that minimizes the sum of state values subject to one linear inequality per state-action pair. The dual linear program uses discounted occupancy measures and has an economic interpretation as maximizing expected discounted reward over stationary occupancy flows.

## Definition and notation

For a discounted MDP with $n = |S|$ states, action sets $A(s)$, transition probabilities $P(s' \mid s,a)$, rewards $r(s,a)$ and discount factor $0 \le \beta < 1$, the primal LP has one variable $V(s)$ per state and one constraint per state-action pair $(s,a)$:
$$\min \sum_{s \in S} V(s) \quad \text{subject to} \quad V(s) - \beta \sum_{s' \in S} P(s' \mid s,a) V(s') \ge r(s,a) \quad \forall s \in S,\; a \in A(s).$$
The number of constraints is $\sum_s |A(s)|$, equal to $n m$ when every state has $m$ actions and the number of decision variables is $n$. If the total number of state-action pairs is $M = \sum_s |A(s)|$, the primal has $n$ variables and $M$ inequality constraints plus nonnegativity or free variables depending on sign conventions.

The Bellman constraint slack for state $s$ and action $a$ at a candidate value $V$ is
$$V(s) - r(s,a) - \beta \sum_{s'} P(s' \mid s,a) V(s').$$
For a policy with constant reward $r$ and discount $\beta$ forever, dual total discounted reward is $r/(1-\beta)$.

## Assumptions and derivation

The LP formulation assumes finite states and actions, bounded rewards and $0 \le \beta < 1$. It requires the feasible region to be nonempty and bounded below; with $\beta < 1$ the optimal value function $V^*$ is finite and feasible and the minimization prevents values from being driven downward arbitrarily because constraints require $V(s)$ to exceed rewards plus discounted future values.

Why does minimizing sum of $V(s)$ produce $V^*$? The Bellman optimality equation requires $V(s) \ge r(s,a) + \beta \sum P V$ for every action at every state, so any feasible $V$ satisfies $V \ge T V$. Monotonicity of $T$ implies $V \ge V^*$ componentwise: starting from feasible $V$, repeated application of $T$ contracts toward $V^*$ while staying below $V$ by monotonicity. Thus every feasible solution is an upper bound on $V^*$ and $V^*$ itself is feasible because it satisfies equality at maximizing actions and inequality at all others. Minimizing the sum of components therefore selects the componentwise smallest feasible vector, which is $V^*$. Once $V^*$ is found, any action attaining the equality gives an optimal policy.

The dual LP uses occupation measures $y(s,a) \ge 0$ and maximizes $\sum_{s,a} y(s,a) r(s,a)$ subject to flow balance $\sum_a y(s',a) - \beta \sum_{s,a} P(s' \mid s,a) y(s,a) \le$ initial-state weighting, with normalization on total discounted occupancy. For a single repeating state with constant reward $r$ and discount $\beta$, total discounted occupancy sums to $\sum_{t=0}^\infty \beta^t = 1/(1-\beta)$, so dual objective is $r/(1-\beta)$. The discounted factor ensures this geometric sum is finite.

## Algorithm and worked example

Build one variable per state and one inequality per state-action pair. Solve the LP with a standard simplex or interior-point solver. Extract $V^*$ and choose for each state an action whose constraint is tight (or whose Q-value is maximal). Check optimality by verifying no Bellman constraint has negative slack $V(s) - r - \beta V'>0$ at an action exceeding the maximizing value; at optimum all slacks are nonnegative and at least one per state is zero.

Worked example. A discounted MDP has $n = 5$ states and $m = 3$ actions per state. The primal Bellman LP has one constraint for every state-action pair, so the number of constraints is
$$5 \times 3 = 15.$$
The primal has 5 value variables before any free-variable splitting.

For a slack calculation, suppose a candidate value function assigns $V(s) = 100$ to state $s$. For an action with immediate reward $r = 10$ and next-state value $V(s') = 60$ under discount factor $\beta = 0.5$, the Bellman right-hand side is
$$10 + 0.5 \times 60 = 40,$$
so the constraint slack is $V(s) - 40 = 100 - 40 = 60.00$. A nonnegative slack satisfies the inequality; the optimal policy uses an action with zero slack in each state.

For a constant-reward policy with $r = 80$ every period forever and $\beta = 0.5$, the dual total discounted reward is
$$\frac{80}{1 - 0.5} = 160.00.$$

## Counterexample

The minimization direction is essential. If one instead maximizes $\sum_s V(s)$ subject to $V(s) \ge r+\beta P V$, the objective is unbounded above because adding any positive constant $C$ to all values preserves the inequalities when $\beta < 1$: $V(s)+C - \beta \sum P (V(s')+C) = V(s) - \beta \sum P V(s') + (1-\beta)C$. With $\beta < 1$, the slack increases as $C$ grows, so no finite maximum exists. Minimization picks the smallest feasible supersolution, which is the optimal value.

A second counterexample is setting $\beta = 1$ in the LP formulation without additional constraints or average-reward normalization. Then adding a constant to all values leaves all constraints unchanged because $1-\beta = 0$, the primal objective is indifferent to shifts and the problem is unbounded or degenerate. Discounting $\beta < 1$ is what makes the Bellman LP well-posed.

## Common mistakes

Students often maximize the primal objective or forget that feasible solutions are upper bounds on $V^*$. The primal LP is a minimization over supersolutions, not a maximization. Another mistake writes the inequality with the wrong sign, such as $V(s) \le r + \beta P V$, which would force $V$ below $V^*$ and makes the problem infeasible for positive rewards.

A frequent error omits the discount factor $\beta$ from transition terms or multiplies the reward by $\beta$ under a beginning-of-period convention inconsistently with the value definition. Students also forget that the number of constraints is the number of state-action pairs, not just the number of states; constraints for suboptimal actions enforce the Bellman inequalities but may be nonbinding at optimum.

## Related concepts

The discounted MDP linear program connects Bellman optimality to linear programming duality and occupancy measures. It shares the value-policy equivalence of value and policy iteration and its dual structure links to the simplex method and to average-reward and multi-objective MDP formulations.
