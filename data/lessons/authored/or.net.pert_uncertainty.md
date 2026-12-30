# PERT stochastic project scheduling

Program Evaluation and Review Technique models uncertain activity durations with three point estimates rather than one deterministic duration. Each activity receives an optimistic time, a most likely time and a pessimistic time. These are converted into a mean and variance and the critical path mean and variance feed a normal approximation for project completion probabilities.

## Definition and notation

For an activity with optimistic time $a$, most likely time $m$ and pessimistic time $b$, where $0 \le a \le m \le b$, PERT defines the expected duration
$$t_e = \frac{a + 4m + b}{6}$$
and the activity variance
$$\sigma^2 = \left(\frac{b-a}{6}\right)^2.$$
The interval $[a,b]$ is treated as roughly a six-standard-deviation spread centered near $t_e$, with standard deviation $\sigma = (b-a)/6$. For a path of independent activities with durations $D_i$, path mean is $\mu_P = \sum_i t_{e,i}$ and path variance is $\sigma_P^2 = \sum_i \sigma_i^2$.

## Assumptions and derivation

PERT assumes activity durations are independent random variables, the three estimates are reliable summaries of each activity distribution and the beta-like family is adequately summarized by its mean and variance. For probability calculations it assumes the path duration is approximately normal, which is most reasonable when many independent activities contribute and no single activity dominates the variance.

The expected-duration weights come from a beta distribution on $[a,b]$ whose mode is $m$. With unimodal beta parameters chosen so the mean equals the weighted average and the variance matches the six-sigma range, the standard approximation yields weights $1/6$, $4/6$ and $1/6$ on $a$, $m$ and $b$. The variance formula follows from treating the range $b-a$ as six standard deviations.

Variances add for independent activities because $\operatorname{Var}(\sum D_i) = \sum \operatorname{Var}(D_i)$ under independence. Standard deviations do not add; only after summing variances do you take a square root to obtain the path standard deviation. For a target completion time $T$, the standardized score is
$$z = \frac{T - \mu_P}{\sigma_P},$$
and a normal CDF evaluates the probability of finishing by $T$.

## Algorithm and worked example

First compute $t_e$ and $\sigma^2$ for every activity. Second propagate expected durations through the network to identify the expected critical path and its mean $\mu_P$. Third sum variances of activities on that path, assuming they are independent, to obtain $\sigma_P$. Fourth compute $z$ for a target date or use a normal table to find the completion probability. Because the true project mean can differ from the deterministic longest path when paths have similar lengths, analysts also inspect near-critical paths.

Worked example. An activity has optimistic time 2, most likely time 5 and pessimistic time 14. Its expected duration is
$$t_e = \frac{2 + 4(5) + 14}{6} = \frac{36}{6} = 6,$$
and its variance is $\left((14-2)/6\right)^2 = 2^2 = 4$.

A path contains two independent activities with ranges $(2,14)$ and $(4,10)$. Their variances are 4 and $\left((10-4)/6\right)^2 = 1$, so path variance is $4 + 1 = 5$. For the first activity with mean 6 and standard deviation 2, a target time $T = 10$ gives
$$z = \frac{10 - 6}{2} = 2.$$
Under a normal approximation the probability of finishing within 10 is the standard normal area to the left of $z = 2$, about 0.977.

## Counterexample

Summing variances along a path that shares a common activity with another path double-counts that activity's uncertainty. If two paths both use activity C and the planner adds both path variances into the variance of the maximum of the paths, the common term is counted twice. Independence across all terms in the sum is required for simple variance addition.

A second failure is applying the normal approximation to a path dominated by one activity with very skewed estimates. The true distribution is bounded below by $a$, while a normal distribution assigns positive probability to completion times below the sum of optimistic times, which is physically impossible.

## Common mistakes

Students often report $(b-a)/6$ as the variance instead of the standard deviation and forget to square it. Another mistake treats the most likely time $m$ as the mean; the mean is pulled toward the pessimistic side when $b-a$ is asymmetric because $t_e$ weights $m$ by four but also includes $a$ and $b$.

A third mistake sums standard deviations instead of variances when combining activities on a path. Combining independent standard deviations uses the square root of the sum of squares. Finally, probabilities depend on the variance of the critical path, not on deterministic path length alone.

## Related concepts

PERT extends critical path method by replacing deterministic durations with means and variances. It builds on expectation and variance of independent random variables and connects to project crashing when cost and uncertainty trade off and to Monte Carlo simulation when normal approximations are unreliable.
