# Multi-armed bandits and regret lower bounds

Multi-armed bandit problems model sequential experiments with several unknown reward distributions, where each pull yields a reward and updates knowledge only about the chosen arm. The goal is to maximize cumulative reward or minimize regret relative to pulling the best arm from the start. Exploration is necessary to identify good arms, while exploitation earns reward and the tradeoff is quantified by asymptotic regret lower bounds involving Kullback-Leibler divergence.

## Definition and notation

There are $K$ arms with reward distributions having means $\mu_1,\dots,\mu_K$. At each time $t = 1,\dots,T$ the learner selects an arm $I_t$, observes reward $X_t$ drawn independently from that arm's distribution and accumulates $\sum_{t=1}^T X_t$. Let $\mu^* = \max_k \mu_k$ be the best mean. Cumulative regret is
$$R_T = T \mu^* - \mathbb{E}\left[\sum_{t=1}^T X_t\right] = \sum_{k=1}^{K} \Delta_k \mathbb{E}[N_k(T)],$$
where $\Delta_k = \mu^* - \mu_k$ is the suboptimality gap and $N_k(T)$ is the number of pulls of arm $k$. Simple regret at horizon $T$ is the gap $\Delta_{\hat{k}_T}$ of the recommended arm, a different quantity.

For Bernoulli arms with success probabilities $p$ and $q$, Kullback-Leibler divergence is
$$D_{\mathrm{KL}}(p \| q) = p \ln\frac{p}{q} + (1-p)\ln\frac{1-p}{1-q}.$$
For two Bernoulli arms with means $p$ and $q$, the Lai-Robbins asymptotic lower bound states that any uniformly good policy satisfies
$$\liminf_{T \to \infty} \frac{\mathbb{E}[N_k(T)]}{\ln T} \ge \frac{1}{D_{\mathrm{KL}}(p_k \| p^*)}$$
for each suboptimal arm $k$, implying a regret lower bound of order $\sum_k \Delta_k \ln T / D_{\mathrm{KL}}(p_k \| p^*)$.

## Assumptions and derivation

The standard bandit model assumes arms are independent, rewards from a fixed arm are independent over time and identically distributed, the learner observes only the chosen arm's reward and the horizon or objective is known. Lai-Robbins lower bounds assume the distributions belong to a regular parametric family, the policy is uniformly good across parameter values and the gap is positive. For finite-time bounds, additional assumptions such as sub-Gaussian or bounded rewards are needed to obtain explicit constants.

The regret decomposition follows by noting that optimal mean $\mu^*$ is earned at every pull if the best arm is always played. Each pull of arm $k$ loses $\Delta_k$ in expectation relative to that benchmark, so linearity of expectation gives $R_T = \sum_k \Delta_k \mathbb{E}[N_k(T)]$. This identity converts reward maximization into minimizing expected suboptimal pulls.

The KL lower bound arises from hypothesis testing between two bandit instances that differ only in arm $k$'s distribution. To perform nearly as well under both instances, the policy must gather enough information to distinguish them. The expected number of pulls of arm $k$ required to separate distributions with KL divergence $D_{\mathrm{KL}}(p_k \| p^*)$ grows like $\ln T / D_{\mathrm{KL}}$ by the change-of-measure inequality for sequential probability ratios. If arm $k$ is pulled much less, the two instances are statistically indistinguishable with nonvanishing error, forcing either large regret under one instance or failure of the uniformly good condition. Summing over suboptimal arms yields the logarithmic regret lower bound.

An upper-confidence-bound algorithm such as UCB1 balances exploration by adding a bonus $\sqrt{2\ln T/n_k}$ to each arm's empirical mean with $n_k$ pulls. The bonus shrinks as an arm is sampled and grows slowly with horizon $T$, guaranteeing that every suboptimal arm is pulled only logarithmically often and matching the order of the lower bound up to constants.

## Algorithm and worked example

For UCB-style learning, initialize each arm with one pull, compute empirical mean $\hat\mu_k$ and pull count $n_k$, select the arm maximizing $\hat\mu_k + \sqrt{2\ln t / n_k}$ at time $t$, observe reward, update mean and count and repeat. For analyzing regret, compute gaps $\Delta_k$, pull counts and the regret decomposition; for Bernoulli information, compute KL divergences in nats.

Worked example. A two-arm bandit compares Bernoulli arms with success probabilities $p = 0.70$ and $q = 0.30$. The KL divergence is
$$D_{\mathrm{KL}}(0.7 \| 0.3) = 0.7 \ln\frac{0.7}{0.3} + 0.3 \ln\frac{0.3}{0.7}.$$
Since $\ln(0.3/0.7) = -\ln(0.7/0.3)$, this simplifies to $(0.7 - 0.3)\ln(7/3) = 0.4 \times 0.8473 \approx 0.3389$ nats.

For cumulative regret, suppose horizon is $T = 500$, arm 1 is pulled 120 times with gap $\Delta_1 = 3$ reward units and the remaining 380 pulls are on arm 2 with gap $\Delta_2 = 1$. Then
$$R_T = 120 \times 3 + 380 \times 1 = 360 + 380 = 740.$$

For UCB exploration bonus with horizon $T = 400$ and an arm pulled $n = 16$ times,
$$\sqrt{\frac{2\ln 400}{16}} = \sqrt{\frac{2 \times 5.9915}{16}} = \sqrt{0.7489} \approx 0.8654.$$

## Counterexample

A purely greedy algorithm that always pulls the arm with the highest empirical mean can lock onto a suboptimal arm forever. Suppose arm 1 is optimal with mean 0.8 and arm 2 has mean 0.4, but on the first pull arm 2 happens to return 1 and arm 1 returns 0. Greedy sees empirical means 0 versus 1, continues pulling arm 2 and may never gather enough samples on arm 1 to correct its estimate. Expected regret then grows linearly in $T$ with positive probability, violating the logarithmic optimality rate.

A second counterexample is applying the Lai-Robbins lower bound to deterministic or perfectly correlated arms where the KL divergence between distributions is zero or infinite. If two arms are indistinguishable ($p_k = p^*$), the gap is zero and the bound is not informative. If arms are correlated or rewards occur in nonstationary environments, the independent fixed-distribution assumptions fail and index policies need not be optimal.

## Common mistakes

Students often minimize simple regret or maximize immediate empirical mean while ignoring exploration. The bandit objective is cumulative regret over the pull sequence, which penalizes every suboptimal pull rather than only the final recommendation.

A frequent error swaps the arguments of KL divergence. $D_{\mathrm{KL}}(p \| q)$ is not symmetric: $D_{\mathrm{KL}}(0.7 \| 0.3)$ differs from $D_{\mathrm{KL}}(0.3 \| 0.7)$ unless $p+q=1$, where they happen to coincide. In general denominators and probabilities must match the true versus alternative distributions. Another common mistake uses standard error without the $\ln T$ exploration term in UCB or treats the UCB index as an estimate of true mean rather than an optimistic upper bound.

## Related concepts

Multi-armed bandits connect probability and information theory through regret decomposition and KL divergence. They lead to Gittins index policies and upper confidence bound algorithms and they share the exploration-exploitation dynamic programming structure of MDPs and simulation optimization.
