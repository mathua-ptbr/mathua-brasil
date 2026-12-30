# Average-reward MDPs and relative value iteration

Average-reward Markov decision processes optimize long-run reward per period rather than discounted total reward. When rewards are repeatedly earned forever, discounting may vanish in the long run and the relevant objective is the limiting average reward. The average-reward optimality equation introduces a scalar gain $g$ and a relative value function $h$ defined only up to an additive constant, leading to relative value iteration.

## Definition and notation

For an MDP with states $S$, actions $A(s)$, transitions $P(s' \mid s,a)$ and rewards $r(s,a)$, the average reward of a stationary policy $\pi$ starting at state $s$ is
$$g^\pi(s) = \lim_{T \to \infty} \frac{1}{T} \mathbb{E}_\pi\left[\sum_{t=0}^{T-1} r(S_t, A_t) \mid S_0 = s\right],$$
when the limit exists. For an irreducible unichain under policy $\pi$, the gain $g^\pi$ is independent of starting state and equals $\sum_s \pi_s^\pi r(s)$ where $\pi^\pi$ is the stationary distribution of the chain. For a deterministic cycle of period $L$ with rewards $r_1, \dots, r_L$, the average reward is
$$g = \frac{1}{L}\sum_{j=1}^{L} r_j.$$
For a stationary distribution with probabilities $p_s$ and state rewards $r_s$, the average reward is $g = \sum_s p_s r_s$.

The average-reward optimality equation is
$$g + h(s) = \max_{a \in A(s)} \left[ r(s,a) + \sum_{s' \in S} P(s' \mid s,a) h(s') \right],$$
where $g$ is the optimal average reward and $h$ is the relative value function. Adding a constant $C$ to all $h(s)$ leaves the equation unchanged because transition probabilities sum to one. Relative value iteration updates
$$h_{k+1}(s) = \max_a \left[ r(s,a) + \sum_{s'} P(s' \mid s,a) h_k(s') \right] - \max_a \left[ r(s_0,a) + \sum_{s'} P(s' \mid s_0,a) h_k(s') \right]$$
using a reference state $s_0$ to remove the additive drift and gain estimates converge to $g$. The span $\max_s h(s) - \min_s h(s)$ is a stopping measure for convergence.

## Assumptions and derivation

The average-reward formulation assumes finite states and actions, bounded rewards and an ergodic or unichain structure so long-run average rewards exist and are independent of initial state for each stationary policy. For multichain problems, policies may have different gains in different recurrent classes, requiring more elaborate gain vectors. Relative value iteration convergence assumptions often include aperiodicity or using enhanced span contraction; pure relative value iteration can fail to converge without conditions.

The scalar gain $g$ can be derived from the asymptotic behavior of discounted values as $\beta \to 1$. For a policy with stationary distribution $\pi$, discounted value satisfies $(1-\beta)V_\beta(s) \to g$ as $\beta \to 1$ under unichain ergodicity and the O(1) deviation from $g/(1-\beta)$ is the relative value (bias) $h(s)$ measuring transient advantage of starting in state $s$. In the Bellman equation, moving $g$ to the right gives the relative value equation.

For a cycle, the long-run fraction of time spent in each state is $1/L$, so averaging rewards over the cycle yields $g$. For a general stationary chain, the ergodic theorem says the empirical distribution of states converges to the stationary distribution $\pi$, so the time-average reward per period converges to $\sum_s \pi_s r_s$. For a two-state chain spending fraction $p$ in state 1, the weighted formula $p r_1 + (1-p) r_2$ is direct. Relative value iteration removes the gain each iteration so iterates stay bounded; without subtraction, values drift upward by about $g$ per period. The span of $h$ measures remaining differences between states and contracts under suitable aperiodicity.

## Algorithm and worked example

Set an initial relative value $h_0$, for example all zeros. Compute the Bellman backup $T h_k$. Estimate gain $g_k = (T h_k)(s_0) - h_k(s_0)$ at a reference state, set $h_{k+1}(s) = (T h_k)(s) - (T h_k)(s_0)$ to keep $h_{k+1}(s_0) = 0$ and monitor span $\max h_k - \min h_k$ until the span and gain estimates are stable. Then extract greedy actions from $h$ and $g$.

Worked example. A deterministic policy cycles through three states with rewards $r_1 = 30$, $r_2 = 60$ and $r_3 = 30$. Over one cycle total reward is $30 + 60 + 30 = 120$ across 3 periods, so the long-run average reward is
$$g = \frac{120}{3} = 40.00 \text{ per period}.$$

Suppose a relative value vector is $(h_1, h_2, h_3) = (20, 55, 10)$. Its maximum is 55 and its minimum is 10, so the span used to assess convergence is
$$\operatorname{span}(h) = 55 - 10 = 45.$$

For a two-state stationary chain, suppose state 1 has stationary probability $p = 60$ percent and state rewards are $r_1 = 25$ and $r_2 = 10$. Then the average reward is
$$g = 0.60 \times 25 + 0.40 \times 10 = 15 + 4 = 19.00 \text{ per period}.$$

## Counterexample

In a multichain MDP, different closed recurrent classes can have different average rewards depending on initial state. A stationary deterministic policy that enters a low-reward recurrent class from one initial state and a high-reward class from another has a state-dependent gain vector, not a single scalar $g$. The scalar optimality equation $g+h(s)=\max[r+Ph]$ can fail to have a solution with a single $g$ and one bias function across all states. Biased optimality or general multichain algorithms are needed.

A second counterexample is assuming average-reward optimal policies maximize discounted reward for every $\beta$ close to one. In multichain or periodic problems, Blackwell optimal policies may not coincide with all average-reward optimal policies and taking $\beta \to 1$ can favor policies with better transient bias even when average gain ties. Conversely, an average-reward optimal policy can be suboptimal for a finite horizon or significant discounting because transients matter.

## Common mistakes

Students often compute the average reward by dividing total reward by the number of distinct states when the policy is not a simple unweighted cycle or when transitions make some states more frequent. Use stationary probabilities or cycle period weighting. Another mistake forgets to subtract the gain or reference state value in relative value iteration, so the value vector grows without bound and span becomes meaningless.

A frequent conceptual error treats the relative value function $h$ as unique. It is defined only up to an additive constant and normalization such as $h(s_0)=0$ is a convention, not a property. Students also confuse average reward per decision epoch with reward per unit time when holding times differ by state; semi-Markov formulations require time-weighting.

## Related concepts

Average-reward MDPs connect to discounted MDPs through the limit $\beta \to 1$ and to policy iteration through gain-bias improvement steps. They rely on Markov chain stationary distributions and relative value iteration and they model long-run throughput, cost rates and service-system performance.
