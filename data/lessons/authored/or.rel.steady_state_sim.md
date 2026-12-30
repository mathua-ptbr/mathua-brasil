# Warm-up bias, batch means and output confidence intervals

Steady-state simulation estimates long-run system performance from a finite run, but simulations typically start from an artificial initial condition such as an empty queue. Early observations reflect a transient that biases estimates until the system approaches stationarity. Warm-up deletion removes initial observations and batch means partitions the remaining run into approximately independent blocks to construct confidence intervals without replicating the entire simulation.

## Definition and notation

Suppose a simulation outputs a stationary time series $Y_1, Y_2, \dots$ after an initial transient. Deleting the first $w$ observations as warm-up yields post-warm-up outputs. If the initial bias is $B$ and decays geometrically by factor $\rho \in (0,1)$ per period, remaining bias after $w$ periods is
$$B_w = B \rho^w,$$
or in percent terms $B(\rho_{\%}/100)^w$ when decay factor is given as a percentage $\rho_{\%}$.

In the method of batch means, a long post-warm-up run of length $m$ is divided into $b$ consecutive batches of length $k$ with $m = bk$ and batch means $\bar Y_1,\dots,\bar Y_b$ are computed. If batch means are approximately independent normal with sample standard deviation $s_b$, the overall mean estimator has standard error
$$\mathrm{SE} = \frac{s_b}{\sqrt{b}}.$$
An approximate 95 percent confidence interval for the steady-state mean is
$$\bar Y \pm z_{0.975}\frac{s_b}{\sqrt{b}}, \qquad z_{0.975} \approx 1.96,$$
when $b$ is large enough for the normal approximation; for small $b$ use Student-$t$ critical value $t_{b-1,0.975}$. The half-width is $1.96\, s_b/\sqrt{b}$.

## Assumptions and derivation

Batch-means inference assumes the post-warm-up process is stationary or approximately stationary, the simulation is long enough that batch size $k$ is much larger than the system correlation time so successive batch means are nearly independent and batch means are approximately normally distributed or $b$ is large enough for the central limit theorem. Warm-up deletion assumes the initial output bias decays and that deleting a sufficiently long prefix makes remaining bias negligible relative to desired accuracy. It assumes the simulation run is long enough after warm-up to estimate variance accurately.

Let $\bar Y = (1/b)\sum_{j=1}^{b}\bar Y_j$ be the average of batch means, which equals the overall post-warm-up sample mean. If the $\bar Y_j$ are independent with common variance $\sigma_b^2$, then
$$\operatorname{Var}(\bar Y) = \frac{1}{b^2}\sum_{j=1}^{b}\operatorname{Var}(\bar Y_j) = \frac{\sigma_b^2}{b},$$
so standard error is $\sigma_b/\sqrt{b}$, estimated by $s_b/\sqrt{b}$. The central limit theorem or approximate normality gives $\Pr(|\bar Y - \mu| \le 1.96\, \mathrm{SE}) \approx 0.95$, yielding the confidence interval. Positive correlation between batch means would mean true variance exceeds the independent formula, so batch size must be chosen large enough to make correlation negligible.

Warm-up bias of an empty-start queue is largest at time zero and decays as the queue empties and fills toward stationarity. If $\mathbb{E}[Y_t] = \mu + B\rho^t$ for $t \ge 0$, then after deleting the first $w$ observations, the expectation of remaining observations is $\mu + B\rho^{w+1}/(1-\rho)$ in the worst geometric sum sense and the per-period bias at period $w$ is $B\rho^w$. To make remaining bias small, choose $w$ so $B\rho^w$ is below a target fraction of standard error; since $\rho^w$ decays exponentially, warm-up length grows logarithmically with $B/\epsilon$ for fixed $\rho$. Too short a warm-up leaves positive or negative bias that the confidence interval, which accounts only sampling variability, does not cover.

## Algorithm and worked example

Run the simulation with a generous warm-up, inspect time-series plots or cumulative averages to choose a deletion point, discard observations before that point. Partition the remaining run into $b$ batches large enough to reduce autocorrelation, compute batch means and their sample standard deviation $s_b$, then report overall mean and confidence half-width $z s_b/\sqrt{b}$ or $t_{b-1} s_b/\sqrt{b}$. Check that batch number $b$ is at least roughly 20 to 30 for normal/t approximations and that halving batch size changes variance estimate little. For warm-up bias planning, compute $B\rho^w$ for candidate $w$ and choose deletion length that makes it negligible.

Worked example. A steady-state queue simulation forms $b = 16$ batch means with sample standard deviation $s_b = 5$. The batch-means standard error is
$$\mathrm{SE} = \frac{5}{\sqrt{16}} = \frac{5}{4} = 1.2500.$$
The approximate 95 percent confidence half-width is
$$1.96 \times \frac{5}{\sqrt{16}} = 1.96 \times 1.25 = 2.450.$$

If a simulation starts with initial transient bias $B = 80$ and the bias decays by factor $\rho = 0.80$ per warm-up period, after $w = 3$ warm-up periods the remaining bias is
$$B_w = 80 \times 0.80^3 = 80 \times 0.512 = 40.9600.$$
After $w = 10$ periods it would be $80 \times 0.8^{10} \approx 8.59$, showing exponential decay but also why several periods may be needed for high accuracy.

## Counterexample

Ignoring warm-up bias can produce a confidence interval that misses the true steady-state mean. Consider a heavily loaded queue initialized empty. During the first many periods, average queue length is far below steady state, so early batch means are systematically low. If those batches are included in the sample, the mean estimate is biased downward and the reported confidence interval reflects only batch variance around a biased mean; it may not cover the true steady-state value at all. The more biased the initialization, the more deletion or alternative warm-up is required.

A second counterexample is choosing batch size too small when outputs are strongly autocorrelated. In a queue with long busy periods, batch means over short intervals are positively correlated because a busy spell spans multiple batches. Treating them as independent underestimates the variance of the overall mean, producing confidence intervals that are too narrow and nominal 95 percent coverage far below 95 percent. Increasing batch size reduces correlation between means at the cost of fewer batches and wider t-critical values; output analysis must balance these effects.

## Common mistakes

Students often compute standard error as $s/\sqrt{n}$ using the total number of individual observations $n$ rather than the number of batch means $b$. Because batch means are the independent units for inference, denominator is $\sqrt{b}$, not $\sqrt{n}$; within-batch variability is absorbed into $s_b$.

Another mistake confuses standard deviation $s_b$ with standard error and omits $\sqrt{b}$ in the confidence half-width or uses $z = 1$ instead of 1.96 for 95 percent coverage. In batch means, students sometimes use zero warm-up deletion because "the simulation runs long enough" and include initialization transient, causing bias. Finally, applying a confidence interval for a mean to a ratio or quantile estimate without appropriate variance estimator understates uncertainty; batch means can be applied to batch estimates of those functionals when batches are independent, with different scaling.

## Related concepts

Steady-state output analysis builds on discrete-event simulation architecture and on variance estimation. Batch means and warm-up deletion connect to the central limit theorem and confidence intervals, while variance-reduction techniques and independent replications provide alternative estimators. Renewal-reward theory gives long-run averages whose finite-run simulation estimates require exactly these bias and variance controls.
