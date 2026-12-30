# Approximate dynamic programming and curse of dimensionality

Exact dynamic programming enumerates every state and action, but the number of states grows exponentially with the number of state variables, a phenomenon called the curse of dimensionality. Approximate dynamic programming replaces exact value tables or expectations with compact function approximations and sampled estimates. Linear basis function approximations, state aggregation and Monte Carlo evaluation make large dynamic programs tractable while introducing approximation and sampling error that must be controlled.

## Definition and notation

The curse of dimensionality appears when $k$ state variables each take $m$ possible values: the joint state space contains
$$m^k$$
states. For a tabular value function this is the number of entries to store and update. A linear value-function approximation represents value as
$$V_\theta(s) = \sum_{i=1}^{d} \theta_i \phi_i(s) = \theta^\top \phi(s),$$
where $\phi_1,\dots,\phi_d$ are basis functions and $\theta \in \mathbb{R}^d$ are fitted weights. If basis functions are all monomials in $n$ state variables of total degree at most $d$, the number of basis functions equals the stars-and-bars count
$$\binom{n+d}{d}.$$
Approximation quality can be summarized by a weighted sup-norm error $\|V - \hat V\|$, while sampled value estimates have standard error
$$\mathrm{SE} = \frac{s}{\sqrt{M}},$$
where $s$ is the sample standard deviation of individual samples and $M$ is the number of independent samples used in the average.

## Assumptions and derivation

Linear approximation assumes the value function lies close to the span of chosen basis functions over states visited under relevant policies. It assumes features can be evaluated cheaply and fitting weights can be done by regression, temporal-difference updates or least squares. Sampled backups assume samples are independent or have known correlation structure, rewards are integrable with finite variance and simulation can draw transitions from the model. Exact error guarantees typically require bounded rewards, discounted problems and bounded approximation error at each Bellman step.

The state-space count $m^k$ follows from the multiplication principle: each of $k$ coordinates has $m$ independent choices, so ordered state tuples number $m^k$. Adding a single state dimension multiplies the table size by $m$, which is why exact tables become infeasible for high-dimensional inventory, routing or resource allocation models.

The monomial basis count follows from stars and bars. A monomial has the form $x_1^{e_1} x_2^{e_2} \cdots x_n^{e_n}$ with nonnegative integer exponents satisfying $e_1 + \dots + e_n \le d$. Introducing a slack variable converts the inequality to $e_1 + \dots + e_n + e_{\text{slack}} = d$ with $n+1$ nonnegative integers summing to $d$. The number of solutions is $\binom{d + n}{n} = \binom{n+d}{d}$.

For value iteration with an approximate representation, each backup applies the Bellman operator and then projects the result back onto the basis span. Even if one-step approximation error is at most $\epsilon$, the discounted fixed-point error can amplify to $\epsilon/(1-\beta)$ because repeated Bellman backups accumulate approximation error across time. With Monte Carlo estimation, averaging $M$ independent unbiased samples has standard deviation $s/\sqrt{M}$, so variance decreases as $1/M$ while standard error decreases as $1/\sqrt{M}$, requiring quadrupling samples to halve error.

## Algorithm and worked example

Choose a compact feature map or aggregation scheme. Initialize weights $\theta$. Repeatedly sample states or trajectories, compute Bellman targets using current weights and sampled transitions, fit weights by minimizing squared error or applying stochastic gradient updates and monitor projected Bellman residual and validation error. For Monte Carlo evaluation of a fixed policy, draw $M$ independent trajectories or samples, compute sample mean and sample standard deviation $s$ and report estimate with uncertainty $s/\sqrt{M}$.

Worked example. An approximate dynamic programming model discretizes $k = 6$ state variables, each taking $m = 5$ possible values. The exact state space size is
$$5^6 = 15{,}625 \text{ states}.$$
Even a modest grid with $k = 10$ variables and $m = 5$ would have $5^{10} = 9{,}765{,}625$ states, showing exponential growth.

For monomial basis functions in $n = 4$ state variables of total degree at most $d = 2$, the number of basis functions is
$$\binom{4+2}{2} = \binom{6}{2} = 15.$$
This includes constant, linear terms $x_i$, squared terms $x_i^2$ and cross terms $x_i x_j$.

For a Monte Carlo value estimate using $M = 100$ independent samples with sample standard deviation $s = 20$, the standard error is
$$\mathrm{SE} = \frac{20}{\sqrt{100}} = \frac{20}{10} = 2.000.$$

## Counterexample

The curse of dimensionality can make a state table impossible even when the underlying model has very few decision variables. If each of 20 binary variables defines a state coordinate, the full table has $2^{20} \approx 10^6$ states; with 40 variables it has $2^{40} \approx 1.1 \times 10^{12}$ states and cannot be stored. Approximate dynamic programming is necessary, but a fixed low-dimensional linear basis cannot represent arbitrary value functions on such a space without potentially large approximation error; the number of features must grow or structure must be exploited.

A second counterexample is treating a Monte Carlo average as exact or using correlated simulation samples as if they were independent. If samples are positively correlated due to using the same random stream or common queue warm-up, the naive standard error $s/\sqrt{M}$ underestimates true error and confidence intervals are too narrow. Similarly, if the sample standard deviation is infinite (heavy-tailed rewards with finite mean but infinite variance), the standard error formula does not hold.

## Common mistakes

Students often assume the number of basis functions equals the number of state variables or that linear features remove the curse of dimensionality automatically. The basis dimension $\binom{n+d}{d}$ grows polynomially in $n$ for fixed degree $d$, which is much better than exponential, but expressiveness is limited and approximation error may grow.

Another common mistake confuses variance with standard error and reports $s/M$ or $s^2/M$ as uncertainty; standard error of a mean is $s/\sqrt{M}$. In approximate policy iteration, forgetting the discount amplification $1/(1-\beta)$ leads to overestimating accuracy. Finally, optimizing surrogate value functions on sampled states can overfit visited states and perform poorly on unvisited parts of the state space unless exploration or regularization is included.

## Related concepts

Approximate dynamic programming extends value iteration and policy iteration to large state spaces using function approximation. It builds on linear algebra and regression, Monte Carlo sampling and concentration inequalities and it connects simulation optimization and reinforcement learning methods such as temporal-difference learning.
