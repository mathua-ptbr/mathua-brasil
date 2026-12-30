# Infinite-horizon discounted Markov decision processes

Infinite-horizon discounted Markov decision processes model sequential decisions over an unbounded horizon while weighting future rewards by a discount factor $\beta \in [0,1)$. Discounting keeps values finite, makes the Bellman optimality operator a contraction and guarantees existence of a stationary deterministic optimal policy. The value function is the unique fixed point of the Bellman optimality equation.

## Definition and notation

A discounted MDP consists of finite state set $S$, finite action set $A(s)$ for each state, transition probabilities $P(s' \mid s, a)$ and rewards $r(s,a)$ bounded in absolute value. The discount factor satisfies $0 \le \beta < 1$. For a stationary deterministic policy $\pi: S \to A$, the value function is
$$V^\pi(s) = \mathbb{E}_\pi\left[\sum_{t=0}^{\infty} \beta^t r(S_t, A_t) \mid S_0 = s\right].$$
The Bellman optimality equation for the optimal value $V^*$ is
$$V^*(s) = \max_{a \in A(s)} \left[ r(s,a) + \beta \sum_{s' \in S} P(s' \mid s, a) V^*(s') \right].$$
The Bellman optimality operator $T$ maps a value function $V$ to $(TV)(s) = \max_a [r(s,a) + \beta \sum_{s'} P(s' \mid s,a)V(s')]$.

## Assumptions and derivation

The model assumes finite states and actions, time-homogeneous transition probabilities and rewards, bounded rewards, Markov transitions and discount factor strictly less than one. It assumes the decision maker maximizes expected discounted reward and can observe the current state. Discounting can be interpreted as a survival probability $\beta$ each period or as a preference for earlier rewards.

Existence and uniqueness of $V^*$ follow from the contraction mapping theorem in the sup norm. For any two bounded value functions $U$ and $V$,
$$|(TU)(s) - (TV)(s)| \le \max_a \beta \left|\sum_{s'} P(s' \mid s,a)(U(s')-V(s'))\right| \le \beta \|U - V\|_\infty.$$
Because $0 \le \beta < 1$, $T$ is a contraction with modulus $\beta$, so it has a unique fixed point $V^*$. Iterating $T$ converges to $V^*$ from any bounded initial value and the fixed point satisfies the Bellman optimality equation.

For a fixed stationary policy $\pi$, value satisfies the linear system $V^\pi = r^\pi + \beta P^\pi V^\pi$, which solves to $V^\pi = (I - \beta P^\pi)^{-1} r^\pi$ since the spectral radius of $\beta P^\pi$ is at most $\beta < 1$. Standard MDP theory shows there exists a stationary deterministic policy attaining $V^*$; randomization is unnecessary for expected discounted reward with observed state.

For a deterministic alternating two-state cycle with rewards $r_1$ and $r_2$, value at state 1 satisfies
$$V_1 = r_1 + \beta(r_2 + \beta V_1) = \frac{r_1 + \beta r_2}{1-\beta^2}.$$

## Algorithm and worked example

Two major exact methods solve discounted MDPs: value iteration repeatedly applies $T$ until the sup-norm change is small and policy iteration alternates policy evaluation via a linear solve with greedy policy improvement. For tiny problems, solve the nonlinear Bellman equation by comparing policy values or by enumerating deterministic policies. Once $V^*$ is known, extract an optimal action in each state by maximizing $r(s,a) + \beta \sum P(s' \mid s,a)V^*(s')$.

Worked example. A stationary policy alternates between reward $r_1 = 20$ in state 1 and reward $r_2 = 10$ in state 2, returning to state 1 after state 2. With discount factor $\beta = 0.5$, the value of state 1 is
$$V_1 = \frac{20 + 0.5 \times 10}{1 - 0.5^2} = \frac{20 + 5}{0.75} = \frac{25}{0.75} \approx 33.33.$$

For a Bellman backup, action A gives reward 10 and transitions to value 20; action B gives reward 8 and transitions to value 30; discount factor is $\beta = 0.5$. Then
$$Q_A = 10 + 0.5 \times 20 = 20.00, \qquad Q_B = 8 + 0.5 \times 30 = 23.00.$$
The optimal backup value is $\max(20, 23) = 23.00$ and action B is selected.

For a discounted cash flow of $r = 1000$ received in $T = 2$ periods with per-period discount rate 10 percent, $\beta = (100-10)/100 = 0.90$ and present value is
$$1000 \times 0.90^2 = 1000 \times 0.81 = 810.00.$$

## Counterexample

If $\beta = 1$ and rewards are positive forever, the infinite sum $\sum_{t=0}^{\infty} r$ diverges. The Bellman operator with $\beta = 1$ is not a contraction, fixed points may not exist in bounded functions and the discounted MDP framework fails. Such problems require average-reward or total-reward formulations with different optimality notions.

Another counterexample is choosing actions by maximizing only immediate reward $r(s,a)$. A one-step greedy rule ignores future discounted value and can lock into a low-reward trap state. The Bellman operator compares $r(s,a) + \beta \mathbb{E}[V(s')]$, not just $r(s,a)$.

## Common mistakes

Students often treat the discount factor as the interest rate rather than the one-period discount multiplier. If the interest or discount rate is $b$ percent, the multiplier is $\beta = 1 - b/100 = (100-b)/100$, a number between zero and one, not $b$ itself.

Another mistake applies discounting after the first reward incorrectly or writes $V = \beta r + \beta V'$ for a reward received at the beginning of the period. Timing convention must be consistent and solving $V = r + \beta V'$ yields $V = r/(1-\beta)$ for constant reward. Students also assume the optimal policy must be randomized or time-dependent; for discounted MDPs a stationary deterministic optimal policy always exists.

## Related concepts

Discounted MDPs extend finite-horizon dynamic programming and underpin value iteration, policy iteration and linear programming formulations. They connect to contraction mappings and linear systems and their solution methods reappear in reinforcement learning and approximate dynamic programming.
