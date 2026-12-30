# Policy evaluation and Howard policy iteration

Policy iteration solves discounted Markov decision processes by alternating two steps: evaluate the exact value of the current stationary policy by solving a linear system, then improve the policy greedily with respect to that value. Because only finitely many deterministic stationary policies exist, Howard's policy iteration terminates in finitely many improvements and returns an optimal policy.

## Definition and notation

For a discounted MDP with state set $S$, action set $A(s)$, transition probabilities $P(s' \mid s,a)$, rewards $r(s,a)$ and discount factor $0 \le \beta < 1$, a stationary deterministic policy $\pi$ chooses one action $\pi(s) \in A(s)$ per state. Policy evaluation for $\pi$ computes the unique solution $V^\pi$ of the linear system
$$V^\pi(s) = r(s,\pi(s)) + \beta \sum_{s' \in S} P(s' \mid s, \pi(s)) V^\pi(s'), \qquad s \in S,$$
or in matrix form $V^\pi = (I - \beta P_\pi)^{-1} r_\pi$. Given $V^\pi$, define action values
$$Q^\pi(s,a) = r(s,a) + \beta \sum_{s'} P(s' \mid s,a) V^\pi(s').$$
Policy improvement sets $\pi'(s) \in \arg\max_{a \in A(s)} Q^\pi(s,a)$ for every state. If no action achieves a strict improvement over $\pi(s)$, then $V^\pi = V^*$ and $\pi$ is optimal. The advantage of action $a$ over current policy action is $A^\pi(s,a) = Q^\pi(s,a) - V^\pi(s) \ge 0$ for the improved candidate comparison.

The number of deterministic stationary policies is $|A|^{|S|}$ when every state has the same number of actions $|A|$; this is an upper bound on the number of policy evaluations before termination.

## Assumptions and derivation

The method assumes finite states and actions, bounded rewards, $0 \le \beta < 1$, known transition model and ability to solve linear systems exactly. It assumes stationary deterministic policies suffice, which holds for discounted MDPs. It does not require that transitions be acyclic; cycles and self-loops are handled by the matrix inverse $(I-\beta P_\pi)^{-1}$.

Invertibility of $I - \beta P_\pi$ follows because $P_\pi$ is a stochastic matrix with spectral radius one, so $\beta P_\pi$ has spectral radius at most $\beta < 1$. The Neumann series $\sum_{k=0}^{\infty} \beta^k P_\pi^k = (I-\beta P_\pi)^{-1}$ converges and equals the expected discounted occupancy kernel, so the solution $V^\pi$ is the expected discounted reward starting from each state.

For policy improvement, suppose $\pi'$ chooses actions satisfying $Q^\pi(s,\pi'(s)) \ge V^\pi(s) = Q^\pi(s,\pi(s))$ for all states with strict inequality in at least one state. Then
$$T_{\pi'} V^\pi \ge V^\pi,$$
where $T_{\pi'}$ is policy backup operator. Because $T_{\pi'}$ is a monotone $\beta$-contraction, iterating gives $V^{\pi'} \ge V^\pi$, with strict improvement in at least one state when there is a strict action advantage. Since there are finitely many deterministic policies, the sequence of policy values strictly increases until no improving action remains. At termination, $T V^\pi = V^\pi$, so $V^\pi$ satisfies Bellman optimality and $\pi$ is optimal.

## Algorithm and worked example

Initialize any stationary deterministic policy $\pi_0$. Repeat: evaluate $V^\pi$ by solving $(I-\beta P_\pi)V = r_\pi$, compute $Q^\pi(s,a)$ for all state-action pairs, set $\pi'(s)$ to a maximizing action and stop if $\pi' = \pi$. Ties can be broken by keeping the current action to avoid unnecessary switching, though discounted Howard improvement still converges with consistent tie-breaking.

Worked example. A one-state discounted MDP has immediate reward $r = 40$, self-loop probability $p = 0.8$ under the current policy and discount factor $\beta = 0.5$. Policy evaluation solves
$$V = 40 + 0.5 \times 0.8 V = 40 + 0.4V,$$
so $0.6V = 40$ and $V = 40/0.6 \approx 66.67$.

For a policy-improvement comparison, action A gives reward 15 and next value 40, while action B gives reward 10 and next value 30, with $\beta = 0.5$. Then
$$Q_A = 15 + 0.5 \times 40 = 35, \qquad Q_B = 10 + 0.5 \times 30 = 25,$$
so the advantage of A over B is $35 - 25 = 10$ and A is selected.

For a finite MDP with $S = 4$ states and $A = 3$ actions per state, the number of deterministic stationary policies is
$$3^4 = 81.$$

## Counterexample

In average-reward or undiscounted multichain MDPs, naive policy iteration can cycle or fail to converge because different states may have different long-run average gains and comparison of biases is subtle. Discounted MDPs avoid this pathology because $I-\beta P_\pi$ is always invertible and policy improvement strictly increases a bounded value vector. Thus the finite termination guarantee is specific to the discounted setting or requires extra structure in average-reward methods.

A second failure is performing policy improvement without exact policy evaluation, for example using only one-step lookahead values. One-step greedy choices without solving the evaluation equations can oscillate between policies and are not Howard policy iteration. Exact evaluation of $V^\pi$ is needed to guarantee monotone improvement.

## Common mistakes

Students often update the policy inside the evaluation solve or use old action values after changing only some states. Policy iteration requires a complete evaluation of the current policy before computing improvements for all states. Another common error solves $(I-\beta P_\pi)V = r_\pi$ with wrong sign or omits $\beta$ on transitions; the matrix has ones on the diagonal minus $\beta P_\pi$, not plus.

A frequent mistake forgets that policy evaluation value includes rewards starting at the current state with the current action, so the first reward is not discounted by $\beta$ in the standard convention. Finally, counting policies as $|A| \times |S|$ instead of $|A|^{|S|}$ misses independent action choices per state.

## Related concepts

Policy iteration is an alternative to value iteration for discounted MDPs and relies on linear systems and the Bellman optimality equation. It connects to the simplex method for linear programming through the primal-dual structure of the LP formulation and its greedy improvement step reappears in reinforcement learning and average-reward policy iteration.
