# Optimal stopping and the secretary problem

Optimal stopping problems decide when to stop a stochastic process and collect a reward, balancing the value of stopping now against the expected value of continuing. The dynamic programming principle compares immediate stopping payoff with continuation value. The secretary problem is the classic no-information stopping problem where candidates arrive in random order, a decision to accept is irrevocable and the goal is to select the best applicant.

## Definition and notation

Let $(X_t)_{t \ge 0}$ be a Markov process observed sequentially, $g(x)$ the reward for stopping in state $x$ and $\mathcal{F}_t$ the history up to time $t$. A stopping time $\tau$ is a random time whose event $\{\tau \le t\}$ depends only on information available up to $t$. The optimal stopping value over a finite horizon $T$ satisfies the dynamic programming recursion
$$V_T(x) = g(x) \quad \text{at the final decision}, \qquad V_t(x) = \max\left\{ g(x),\; \mathbb{E}\left[V_{t+1}(X_{t+1}) \mid X_t = x\right] \right\}.$$
For an infinite horizon with discount factor $\beta < 1$, the recursion is $V(x) = \max\{g(x), \beta \mathbb{E}[V(X_1) \mid X_0 = x]\}$. For two-stage backward induction, if continuing yields equally likely values $a,b,c$, continuation value is $(a+b+c)/3$ and optimal value is $\max\{v, (a+b+c)/3\}$.

In the secretary problem with $n$ applicants in uniformly random order, a threshold policy rejects the first $r$ applicants and then accepts the next applicant who is the best seen so far. The probability of selecting the overall best is
$$P_n(r) = \frac{r}{n} \sum_{j=r}^{n-1} \frac{1}{j}.$$
The optimal cutoff $r^*$ maximizes this probability over $1 \le r \le n-1$ and for large $n$ is approximately $n/e$.

## Assumptions and derivation

Optimal stopping assumptions include: a known stochastic process or distribution, observed state, ability to stop only at decision epochs, reward $g$ realized upon stopping, no recall of rejected opportunities and optimization of expected reward. The secretary problem adds a uniformly random arrival order of $n$ applicants, only relative rank information (no cardinal scores), irrevocable decisions and the objective of choosing the single best applicant. It assumes the decision maker learns whether each applicant is the best so far but not whether they are best overall.

The Bellman recursion follows from the principle of optimality at the first decision time. At state $x$, either stop and receive $g(x)$ or continue; after continuing, nature transitions to a next state and the decision maker acts optimally thereafter, yielding conditional expectation of $V_{t+1}$. Taking the larger of the two alternatives gives the value. Existence of optimal stopping times under integrability conditions follows from martingale theory and backward induction in finite horizon.

For the secretary problem, condition on the overall best applicant being in position $j$. Under the threshold policy, if $j \le r$ the best was rejected and success probability is zero. If $j > r$, the policy selects the applicant at position $j$ exactly when the best among positions $1,\dots,j-1$ occurs within the rejected first $r$ positions. Among the first $j-1$ positions, the best is equally likely to occupy any one of those positions, so the probability it lies in the first $r$ is $r/(j-1)$. Summing over $j = r+1,\dots,n$ with probability $1/n$ of the best being at position $j$ gives
$$P_n(r) = \sum_{j=r+1}^{n} \frac{1}{n}\frac{r}{j-1} = \frac{r}{n}\sum_{k=r}^{n-1}\frac{1}{k}.$$
Maximizing over $r$ yields the discrete optimal cutoff; the continuous approximation replacing the sum by an integral gives $r/n \approx 1/e$.

## Algorithm and worked example

For a finite-horizon stopping problem, start at the last decision epoch with value equal to stop payoff, then work backward computing continuation expectation and taking the maximum. Record the stopping region where stop payoff is at least continuation value. For the secretary problem, evaluate $P_n(r)$ for every integer $r = 1,\dots,n-1$ and choose the maximizing $r$, keeping the first in case of ties. For two-stage problems, compute the average of possible continuation outcomes and compare with the current offer.

Worked example. In a secretary problem with $n = 5$ applicants, suppose the policy rejects the first $r = 2$ applicants and then accepts the first subsequent record. The success probability is
$$P_5(2) = \frac{2}{5}\left(\frac{1}{2} + \frac{1}{3} + \frac{1}{4}\right) = \frac{2}{5} \times \frac{13}{12} = \frac{26}{60} \approx 0.4333.$$
Checking other cutoffs: $r=1$ gives $(1/5)(1+1/2+1/3+1/4) \approx 0.4167$, $r=3$ gives $(3/5)(1/3+1/4)=0.3500$ and $r=4$ gives $(4/5)(1/4)=0.2000$. Thus $r^* = 2$ is optimal for $n = 5$.

For a two-stage optimal-stopping problem, suppose a current offer is $v = 40$. If the planner continues, the final offer is equally likely to be 20, 50 or 80. The continuation value is
$$\frac{20 + 50 + 80}{3} = 50.00,$$
so the optimal expected payoff is $\max(40, 50) = 50.00$ and the planner should continue.

## Counterexample

A stopping rule that ignores time remaining or future information can be suboptimal. In the two-stage example, accepting the current offer 63 merely because it exceeds the average of all possible offers can be worse than continuing if the true continuation distribution is favorable; conversely, always continuing at the last stage forfeits guaranteed positive rewards. The dynamic program must compare stop and continue values at the actual information set.

Another counterexample is applying the secretary cutoff to problems where cardinal values are observed and recall is allowed. With full cardinal values and recall, one can wait and choose the maximum among all observed values, achieving a different and generally higher success probability. The no-information, no-recall assumptions are essential to the secretary formula. Similarly, adversarial arrival order rather than uniformly random order can make the threshold strategy fail badly.

## Common mistakes

Students often interpret $r$ in the secretary formula as the number of acceptances or confuse $r$ with the probability threshold. Here $r$ is the number of initial applicants rejected before any can be accepted. Another mistake omits the first rejected period from the sum, using $j=r+1$ in the denominator rather than $k = j-1$ starting at $r$.

In dynamic stopping recursions, a common error uses the expected maximum of future offers as if foresight were available. Optimal stopping compares stop value with expected continuation value under optimal future decisions, not the expected value of a clairvoyant maximum. Finally, students forget to discount continuation value when the infinite-horizon formulation uses $\beta < 1$.

## Related concepts

Optimal stopping builds on dynamic programming and martingale theory of stopping times. The secretary problem connects to record statistics and asymptotic cutoff $1/e$, while finite-horizon stopping recursion underlies American option pricing, search theory and sequential decision problems.
