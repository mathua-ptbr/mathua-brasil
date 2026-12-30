# Value iteration and contraction error bounds

Value iteration computes the optimal value function of a discounted Markov decision process by repeatedly applying the Bellman optimality operator. Because the operator is a contraction in the supremum norm with modulus $\beta$, each iteration geometrically shrinks the error by factor $\beta$ in the fixed-point sense. Contraction bounds quantify how many iterations are needed to guarantee a target accuracy without knowing the optimal value.

## Definition and notation

Let $T$ be the Bellman optimality operator for a discounted MDP with discount factor $\beta \in [0,1)$. Value iteration starts from a bounded initial value function $V_0$ and defines
$$V_{k+1} = T V_k, \qquad k = 0,1,2,\dots$$
If $d = \|V_0 - V^*\|_\infty$ is the unknown initial sup-norm error, then after $k$ iterations
$$\|V_k - V^*\|_\infty \le \beta^k \|V_0 - V^*\|_\infty = \beta^k d.$$
If instead the initial Bellman residual is known, $\delta = \|T V_0 - V_0\|_\infty$, then
$$\|V_k - V^*\|_\infty \le \frac{\beta^k}{1-\beta}\delta.$$
For any two value functions $U$ and $W$, $\|TU - TW\|_\infty \le \beta \|U - W\|_\infty$.

To guarantee error at most $\epsilon > 0$ using the residual bound, it suffices to choose the smallest integer $k$ satisfying
$$\frac{\beta^k}{1-\beta}\delta \le \epsilon, \qquad k \ge \frac{\ln(\epsilon(1-\beta)/\delta)}{\ln \beta},$$
with a ceiling because $k$ is an integer and $\ln \beta < 0$ reverses the inequality carefully.

## Assumptions and derivation

The bounds assume a discounted MDP with finite states and actions, bounded rewards and $0 \le \beta < 1$. They assume exact Bellman backups without approximation. The residual bound requires knowing $\delta = \|TV_0 - V_0\|_\infty$, which can be computed from $V_0$; the direct bound using $d$ requires knowing $V^*$ or an upper bound on it.

The contraction inequality follows from the max inequality and the triangle inequality on probability mixtures:
$$\|TU - TW\|_\infty = \max_s \left|\max_a [r(s,a)+\beta \sum P U] - \max_a [r(s,a)+\beta \sum P W]\right| \le \beta \max_s |U(s)-W(s)|.$$
By induction, $\|V_k - V^*\|_\infty = \|T^k V_0 - T^k V^*\|_\infty \le \beta^k \|V_0 - V^*\|_\infty$.

To derive the residual bound, write $V_0 - V^* = (V_0 - TV_0) + (TV_0 - TV^*) = (V_0 - TV_0) + T(V_0 - V^*)$ because $TV^* = V^*$. Taking sup norms gives
$$\|V_0 - V^*\|_\infty \le \delta + \beta \|V_0 - V^*\|_\infty,$$
hence $\|V_0 - V^*\|_\infty \le \delta/(1-\beta)$. Applying the $\beta^k$ contraction bound then yields $\|V_k - V^*\|_\infty \le \beta^k \delta/(1-\beta)$. Taking logarithms of $\beta^k \delta/(1-\beta) \le \epsilon$ gives the iteration count formula; since $\ln \beta < 0$, the inequality direction flips when dividing and the smallest valid integer is the ceiling of the resulting ratio.

## Algorithm and worked example

Initialize $V_0$, compute residual $\delta = \|TV_0 - V_0\|_\infty$ and choose a stopping tolerance $\epsilon$. Compute required iterations from the logarithmic bound or iterate and monitor the contraction bound $\beta^k \delta/(1-\beta)$. At each step form $V_{k+1}(s) = \max_a [r(s,a) + \beta \sum_{s'}P(s'|s,a)V_k(s')]$ for every state using old values simultaneously. Stop when the certified bound is at most $\epsilon$ and extract a greedy policy from $V_k$.

Worked example. Suppose discount factor is $\beta = 0.8$, initial residual is $\delta = 10$ and $k = 5$ iterations have been completed. The certified error bound is
$$\frac{\beta^k}{1-\beta}\delta = \frac{0.8^5}{0.2} \times 10 = \frac{0.32768}{0.2} \times 10 = 16.3840.$$

If two initial value functions differ by at most $D = 50$, after $k = 3$ Bellman applications with $\beta = 0.8$, their difference is at most
$$\beta^3 D = 0.512 \times 50 = 25.6000.$$

For an iteration count, let $\delta = 10$, $\beta = 0.8$ and target $\epsilon = 0.001$. Then
$$\frac{\epsilon(1-\beta)}{\delta} = \frac{0.001 \times 0.2}{10} = 0.00002,$$
and
$$k = \left\lceil \frac{\ln(0.00002)}{\ln(0.8)} \right\rceil = \left\lceil \frac{-10.8198}{-0.2231} \right\rceil = \lceil 48.49 \rceil = 49.$$

## Counterexample

The contraction error bound is invalid if $\beta \ge 1$ or if rewards are unbounded without a growth condition. With $\beta = 1$, $\|TU-TW\|_\infty \le \|U-W\|_\infty$ is only nonexpansive, not a contraction and value iteration need not converge to a unique fixed point. With $\beta > 1$ on a growing reward, values may diverge.

A subtler counterexample is using the difference between successive iterates $\|V_{k+1}-V_k\|_\infty$ as if it equaled the true error. That difference equals about $(1-\beta)$ times the remaining error in the worst case, so stopping when successive difference is below $\epsilon$ can leave true error as large as $\epsilon/(1-\beta)$. Near $\beta = 0.99$, true error can be a hundred times larger than the stopping change. The residual bound must divide by $1-\beta$ to be conservative.

## Common mistakes

A frequent error forgets the $(1-\beta)$ denominator in the residual bound and reports $\beta^k \delta$ as the error bound. Another mistake rounds the logarithmic iteration count down instead of taking the ceiling, stopping one iteration early. Since $\ln \beta$ is negative, algebra with inequality signs must be handled carefully; testing the resulting integer $k$ directly by evaluating $\beta^k \delta/(1-\beta) \le \epsilon$ avoids sign errors.

Students also update one state at a time and immediately use the updated value for other states within the same iteration, which changes the algorithm to Gauss-Seidel asynchronous iteration and invalidates the standard contraction iteration-count formula unless analyzed separately. Finally, extracting a policy from an early iterate before $\epsilon$ is small can produce a suboptimal policy even when values look close.

## Related concepts

Value iteration is the direct fixed-point iteration for discounted MDPs and is built on the Bellman operator and contraction mapping theorem. Policy iteration solves the same optimality equation through linear systems and greedy improvement, while the LP formulation encodes the fixed point as a program. Approximate dynamic programming replaces exact backups with sampled or projected approximations.
