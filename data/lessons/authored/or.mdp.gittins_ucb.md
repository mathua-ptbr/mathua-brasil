# Gittins index and upper confidence bound algorithms

Two major approaches solve the exploration-exploitation tradeoff in bandit problems. Gittins indices provide an exact index policy for infinite-horizon discounted Bernoulli or general Markovian arms, where each arm receives a priority score computed independently of other arms and the highest index arm is played. Upper confidence bound algorithms provide practical finite-time performance with explicit confidence bonuses and regret guarantees. Both reduce a multi-arm decision to computing one number per arm.

## Definition and notation

For a discounted multi-armed bandit with discount factor $\beta \in [0,1)$, a single arm is a Markov process with rewards and state transitions. The Gittins index of an arm in state $x$ is
$$\nu(x) = \sup_{\tau \ge 1} \frac{\mathbb{E}\left[\sum_{t=0}^{\tau-1} \beta^t R_t \mid X_0 = x\right]}{\mathbb{E}\left[\sum_{t=0}^{\tau-1} \beta^t \mid X_0 = x\right]},$$
where the supremum is over stopping times $\tau$ with respect to the arm's observations. It is the best possible discounted reward per discounted unit of time obtainable by playing that arm until a stopping rule retires it. The Gittins policy pulls the arm with highest $\nu(x)$ at each decision epoch.

For a deterministic two-period reward stream $r_0$ now and $r_1$ next period, the numerator for stopping after two periods is $r_0 + \beta r_1$ and denominator is $1 + \beta$, while stopping after one period gives ratio $r_0$. Hence the two-period Gittins index is
$$\max\left\{ r_0, \frac{r_0 + \beta r_1}{1+\beta} \right\}.$$
For an upper confidence bound rule, if arm $k$ has been pulled $n_k$ times with $s_k$ successes and horizon $T$, the UCB1 index is
$$\hat\mu_k + \sqrt{\frac{2\ln T}{n_k}} = \frac{s_k}{n_k} + \sqrt{\frac{2\ln T}{n_k}}.$$
For nonnegative bounded rewards with empirical mean $m_k$ and pull count $n_k$, the same exploration bonus $\sqrt{2\ln T/n_k}$ is added. The UCB policy selects the arm with largest index.

## Assumptions and derivation

Gittins index optimality assumes independent arms, an infinite horizon with discounting $\beta < 1$, Marked arm state transitions independent of other arms and the ability to observe each arm's state. Under these assumptions, the index theorem states that an optimal policy at every epoch plays an arm with maximal Gittins index. The theorem does not hold exactly for finite horizon without discounting, where the optimal policy can depend on how many pulls remain across all arms. It also requires independent arms; correlated arms break the index decomposition.

Upper confidence bound algorithms assume independent arms with rewards bounded in a known interval, for example Bernoulli rewards in $[0,1]$, so Hoeffding's inequality provides a high-probability upper bound on the true mean. For Bernoulli rewards, Hoeffding gives $\Pr(\hat\mu_k - \mu_k \le -\sqrt{2\ln T/n_k})$ small. The bonus decreases with $n_k$ as information accumulates and increases with $\ln T$ as more arms compete for confidence across horizon $T$. The UCB1 regret analysis shows expected pull counts of suboptimal arms grow at most logarithmically, yielding $O(\ln T)$ regret.

The Gittins two-period formula comes directly from the definition restricted to stopping times $\tau \in \{1,2\}$. For $\tau = 1$, numerator $r_0$ divided by denominator 1 equals $r_0$. For $\tau = 2$, expected discounted reward is $r_0 + \beta r_1$ and expected discounted time is $1+\beta$. The supremum over the two stopping times is their maximum and if $r_1 \le r_0$ then the weighted average is at most $r_0$, so the index equals $r_0$; if $r_1 > r_0$, continuing raises the index above $r_0$.

## Algorithm and worked example

For a Gittins index policy, compute or approximate each arm's index from its current posterior or Markov state, play the highest-index arm, observe its reward and update its posterior, then recompute its index. For a Bernoulli arm with beta prior, indices require dynamic programming or calibration tables; for deterministic reward streams, evaluate the supremum reward-to-time ratio over stopping rules. For UCB, initialize each arm with one pull, then at each step compute empirical mean plus bonus $\sqrt{2\ln t/n_k}$ and pull the maximizing arm.

Worked example. An arm has $s = 12$ successes in $n = 20$ pulls with total horizon $T = 500$. Its UCB1 index is
$$\frac{12}{20} + \sqrt{\frac{2\ln 500}{20}} = 0.6000 + \sqrt{\frac{2 \times 6.2146}{20}} = 0.6000 + \sqrt{0.6215} \approx 1.3883.$$
The empirical mean is 0.6 and the exploration bonus is about 0.7883, so optimism dominates until more pulls arrive.

For a two-period deterministic reward stream with $r_0 = 10$, $r_1 = 20$ and discount factor $\beta = 0.5$, stopping after one period yields index 10, while continuing two periods yields
$$\frac{10 + 0.5 \times 20}{1 + 0.5} = \frac{20}{1.5} \approx 13.33.$$
The Gittins index is $\max(10, 13.33) = 13.33$.

For a two-arm UCB comparison, suppose arm 1 has empirical mean 50 with $n_1 = 10$ pulls, arm 2 has mean 45 with $n_2 = 40$ pulls and horizon $T = 1000$. Bonuses are $\sqrt{2 \times 6.9078/10} \approx 1.1754$ and $\sqrt{2 \times 6.9078/40} \approx 0.5877$, giving scores 51.1754 and 45.5877 with difference 5.5877 favoring arm 1.

## Counterexample

The Gittins index theorem fails for finite-horizon undiscounted bandits. Suppose two arms are deterministic but one has a high initial reward and another has a higher later reward discovered only by sequential sampling, with exactly $T$ pulls remaining. The optimal finite-horizon choice can depend on the remaining horizon and on the states of all other arms, so no single index independent of the horizon and other arms reproduces the optimal policy. Gittins index is an infinite-horizon discounted result, not a universal finite-horizon solution.

A second counterexample is using UCB confidence bonuses without bounded or sub-Gaussian reward assumptions. For heavy-tailed reward distributions with infinite variance, the Hoeffding bound and standard UCB regret guarantee do not apply; empirical means can fluctuate wildly and the bonus may be insufficient. Correlated arms also break the independent confidence idea because observing one arm gives information about another that UCB ignores.

## Common mistakes

Students often confuse the UCB index with the empirical mean, forgetting the exploration bonus or confuse the bonus with the standard error of a sample mean. The UCB1 bonus is $\sqrt{2\ln T/n}$ and grows slowly with horizon and shrinks as inverse square root of pulls, not $1/\sqrt n$ alone.

Another common mistake treats the Gittins index as the immediate reward or as the discounted sum of rewards. It is a ratio of expected discounted reward to expected discounted time, so it has units of reward per period and equals the average reward of the best stopping rule. Students also swap $\beta$ and $1-\beta$ in the two-period denominator; expected discounted time over two periods is $1+\beta$, not $1-\beta$.

## Related concepts

Gittins indices and UCB algorithms solve the multi-armed bandit exploration problem using dynamic programming and concentration inequalities. They connect to optimal stopping through index computation, to Bayesian decision theory through posterior states and to reinforcement learning through optimism in the face of uncertainty.
