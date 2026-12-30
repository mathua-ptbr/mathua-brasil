# Finite-horizon dynamic programming and Bellman recursion

Finite-horizon dynamic programming solves sequential decision problems over a known number of stages by working backward from the terminal period. At each stage and state, the planner chooses the action that maximizes immediate reward plus expected continuation value. The Bellman recursion is the computational heart of this backward induction principle.

## Definition and notation

A finite-horizon Markov decision process has a finite state set $S$, a finite action set $A(s)$ available in each state $s \in S$, horizon $T \ge 1$ stages and time-homogeneous transition probabilities $P(s' \mid s, a)$ and rewards $r(s,a)$. Let $V_t(s)$ be the maximum expected total reward obtainable starting in state $s$ with $t$ stages remaining. The terminal value is $V_0(s) = 0$ unless a terminal reward is specified. The Bellman recursion is
$$V_{t+1}(s) = \max_{a \in A(s)} \left[ r(s,a) + \sum_{s' \in S} P(s' \mid s, a) V_t(s') \right], \qquad t = 0,1,\dots,T-1.$$
An optimal action at stage with $t+1$ stages remaining is any action attaining the maximum. The optimal value from an initial state $s_0$ with horizon $T$ is $V_T(s_0)$.

## Assumptions and derivation

The recursion assumes a finite state and action space, Markov transitions depending only on current state and action, additive rewards, known transition probabilities and rewards and risk-neutral expected-value optimization. It assumes no discounting within the finite horizon, though a discount factor can multiply the continuation term if desired. It also assumes the horizon and reward structure are known in advance.

The proof is by backward induction on remaining stages. For $t = 0$, no decisions remain, so value is zero or the prescribed terminal payoff. Suppose the formula holds for $t$ stages. With $t+1$ stages remaining, choose an action $a$; receive immediate reward $r(s,a)$, transition to random next state $s'$ with probability $P(s' \mid s, a)$ and then obtain optimal expected value $V_t(s')$ from that state with $t$ stages left. Because the decision after observing $s'$ can be optimized separately in each state, the best expected total from choosing $a$ is the bracketed expression. Taking the maximum over available actions yields $V_{t+1}(s)$. This proves both optimality of the recursion and existence of deterministic Markov optimal policies at each stage.

A useful special case is a deterministic reward $r$ received every period for $T$ periods with discount factor $\beta \in [0,1)$:
$$V_T = r + \beta r + \dots + \beta^{T-1}r = r\frac{1-\beta^T}{1-\beta}.$$
For a single state with two actions and known continuation values, the recursion reduces to comparing two numbers $r_a + \beta V_{a}'$ and $r_b + \beta V_b'$.

## Algorithm and worked example

Initialize $V_0(s)$ for every state. For stage $t = 0, \dots, T-1$, compute for each state $s$ the expected value of each action using $V_t$ on the right-hand side and store the maximum in $V_{t+1}(s)$. Store the maximizing action for policy recovery. Values from stage $t$ must remain intact until all stage $t+1$ values are computed, because updates are synchronous across states. After $T$ stages, $V_T(s_0)$ is the optimal expected reward and backtracking through argmax actions gives an optimal policy.

Worked example. At a finite-horizon state, action A yields immediate reward $r_A = 12$ and continuation value $v_A = 30$, while action B yields $r_B = 18$ and $v_B = 20$. The Bellman values are
$$Q_A = 12 + 30 = 42, \qquad Q_B = 18 + 20 = 38,$$
so the optimal value is $\max(42, 38) = 42$ and action A is optimal.

For a probabilistic backup with immediate reward $r = 5$, probability $p = 60$ percent of continuation value $V_1 = 40$ and 40 percent of continuation value $V_2 = 20$, the expected value is
$$V = 5 + 0.60 \times 40 + 0.40 \times 20 = 5 + 24 + 8 = 37.00.$$

For a constant reward $r = 50$ received for $T = 4$ periods with discount factor $\beta = 0.5$, the finite geometric sum is
$$V_4 = 50 \frac{1 - 0.5^4}{1 - 0.5} = 50 \frac{0.9375}{0.5} = 93.75.$$

## Counterexample

Choosing the action with the largest immediate reward ignores continuation value. Suppose action A gives immediate reward 5 but leads to continuation value 100, while action B gives immediate reward 20 but leads to continuation value 0. Myopic selection chooses B with total 20, while action A gives 105 and is far better. The Bellman recursion combines immediate and future rewards; a greedy rule that examines only $r(s,a)$ is not Bellman optimal.

A second failure is applying an infinite-horizon stationary policy rule to a finite-horizon problem without tracking time remaining. With finite horizon, the optimal action can depend on stages remaining because the continuation value $V_t$ changes with $t$. Reusing a single policy computed for stationary rewards can be suboptimal near the horizon end.

## Common mistakes

Students often update $V_{t+1}(s)$ in place while still using it for other states at the same stage, effectively mixing stages and breaking backward induction. Use separate arrays for old and new values or update in a careful order only when the transition graph is acyclic and direction is known.

Another common mistake adds immediate reward at every transition including terminal stage or forgets terminal payoff $V_0(s)$. A third mistakes a probability-weighted continuation for an unweighted average of next-state values; probabilities must multiply $V_t(s')$ inside the sum before taking the maximum.

## Related concepts

Finite-horizon dynamic programming builds on the principle of optimality and dynamic programming over sequential stages. Adding discounting and infinite horizon yields discounted Markov decision processes solved by value iteration or policy iteration. Optimal stopping and inventory lot sizing are finite-horizon Bellman recursions with specific action sets.
