# Control variates and stratified simulation sampling

Control variates and stratified sampling reduce Monte Carlo variance by exploiting known structure. A control variate uses a correlated random variable whose expectation is known to adjust the response estimate without introducing bias. Stratified sampling divides the input space into strata and samples each stratum, removing between-stratum variability from the estimator. Both techniques can substantially lower variance for the same computational budget.

## Definition and notation

Let $Y$ be a simulation response with unknown mean $\mu_Y$ and let $X$ be a control variate with known exact mean $\mu_X$. From a sample with averages $\bar Y$ and $\bar X$, the control-variate estimator is
$$\hat\mu_{\text{CV}} = \bar Y + \beta(\mu_X - \bar X).$$
Because $\mathbb{E}[\bar X] = \mu_X$ and $\mathbb{E}[\bar Y] = \mu_Y$, the estimator is unbiased for every fixed or sample-independent $\beta$: $\mathbb{E}[\hat\mu_{\text{CV}}] = \mu_Y + \beta(\mu_X - \mu_X) = \mu_Y$. Its variance is
$$\operatorname{Var}(\hat\mu_{\text{CV}}) = \operatorname{Var}(\bar Y) + \beta^2 \operatorname{Var}(\bar X) + 2\beta \operatorname{Cov}(\bar Y, \bar X).$$
Minimizing over $\beta$ yields optimal $\beta^* = -\operatorname{Cov}(\bar Y,\bar X)/\operatorname{Var}(\bar X)$, which for per-replication variances gives residual variance
$$\operatorname{Var}(Y + \beta^*(X-\mu_X)) = v(1 - \rho^2),$$
where $v = \operatorname{Var}(Y)$ and $\rho = \operatorname{Corr}(Y,X)$. The reduction factor is $1-\rho^2$, so correlation near one removes most variance while zero correlation gives no reduction.

For stratified sampling, divide a population into $K$ disjoint strata of equal probability with within-stratum variance $v$ and draw $n_i$ independent samples from each stratum. The stratified mean estimator $\sum_i w_i \bar Y_i$ with equal weights $w_i = 1/K$ has variance
$$\operatorname{Var}(\bar Y_{\text{st}}) = \sum_{i=1}^{K} w_i^2 \frac{v}{n_i} = \frac{v}{K n_i}$$
when all strata have equal weights and equal sample sizes. Its standard error is $\sqrt{v/(K n_i)}$.

## Assumptions and derivation

Control variates assume the mean $\mu_X$ is known exactly from theory or independent prior computation, $X$ is observed on the same simulation replications as $Y$ and coefficients are chosen without using the same data in a way that biases estimation or estimated coefficients are handled with appropriate sample-size corrections. For simple variance formulas it assumes pairs $(X_i,Y_i)$ are independent across replications and identically distributed. Stratified sampling assumes strata partition the input distribution with known weights, samples within different strata are independent and within-stratum variance estimates are available; equal-variance equal-weight formulas require those symmetries.

Unbiasedness of the control-variate estimator follows from linearity of expectation. Its variance expansion follows from bilinearity of variance and covariance. Minimizing the quadratic $v_Y + 2\beta \operatorname{Cov}(Y,X) + \beta^2 v_X$ by setting derivative $2\operatorname{Cov}(Y,X) + 2\beta v_X = 0$ gives $\beta^* = -\operatorname{Cov}(Y,X)/v_X$. Substituting back gives $v_Y - \operatorname{Cov}(Y,X)^2/v_X = v_Y(1 - \rho^2)$ since $\rho^2 = \operatorname{Cov}(Y,X)^2/(v_Y v_X)$. When $\rho = 0$, the control variate is uncorrelated and cannot help; when $|\rho| = 1$, residual variance would vanish in exact arithmetic, though in practice finite sample effects prevent exact zero.

For stratified sampling, total variance of the estimator decomposes into weighted sum of within-stratum estimator variances plus between-stratum variance. Because one stratum mean is estimated separately in each stratum and weighted by known stratum probability, between-stratum variance is eliminated relative to simple random sampling. With $K$ equal-probability strata, each weight is $1/K$ and each stratum variance of its sample mean is $v/n_i$, so multiplying by $(1/K)^2$ and summing $K$ terms gives $K(1/K^2)(v/n_i) = v/(K n_i)$. Compared with unstratified sampling with total sample $K n_i$ and variance $v/(K n_i)$, the gain in this equal-within-variance setup comes when strata differ in means or variances; the formula also shows standard error shrinks as $1/\sqrt{K n_i}$.

## Algorithm and worked example

For a control variate, during each simulation replication record both $Y_r$ and control $X_r$; compute sample averages and covariance or use a theoretically derived $\beta$; form $\bar Y + \beta(\mu_X - \bar X)$ and estimate its variance from adjusted values $Y_r + \beta(X_r - \mu_X)$ or from $(1-\rho^2)$ factor. For stratified sampling, choose strata covering the input distribution, allocate sample counts (proportional or optimal), simulate independently within each stratum, compute weighted stratum averages and sum weights; estimate standard error from $\sqrt{v/(K n_i)}$ when symmetric or from general weighted variance formula.

Worked example. A control-variate estimator has raw response mean $\bar Y = 50$, control mean $\bar X = 15$, known control expectation $\mu_X = 20$ and coefficient $\beta = 0.5$. The adjusted estimate is
$$\hat\mu_{\text{CV}} = 50 + 0.5(20 - 15) = 50 + 2.50 = 52.50.$$

If response variance is $v = 100$ and correlation with the control variate is $\rho = 0.60$, the optimal control-variate residual variance is
$$v(1 - \rho^2) = 100(1 - 0.60^2) = 100(1 - 0.36) = 64.00.$$
Variance is reduced by 36 percent relative to 100.

For stratified sampling with $K = 4$ equal strata, within-stratum variance $v = 80$ and $n_i = 5$ samples per stratum, estimator variance is $80/(4 \times 5) = 4$ and standard error is
$$\mathrm{SE} = \sqrt{\frac{80}{4 \times 5}} = \sqrt{4} = 2.0000.$$

## Counterexample

A control variate with the wrong correlation sign or estimated coefficient can increase variance. If correlation is $\rho = -0.5$ and one incorrectly uses positive $\beta$ matched to the minus sign in $\beta(\mu_X-\bar X)$, the variance term $2\beta \operatorname{Cov}(Y,X)$ can become positive and push residual variance above $v$. Even with a valid correlation, using an arbitrary large $\beta$ increases variance because of the $\beta^2 v_X$ term; the optimal magnitude proportionally matches covariance to variance. Estimating $\beta$ from the same sample that estimates the mean introduces small-sample bias if not careful, though asymptotically approach remains consistent.

A second counterexample is applying the equal-weight formula $v/(K n_i)$ to strata with unequal probabilities or unequal within-stratum variances. Suppose two strata have probabilities 0.9 and 0.1 and within variances 100 and 1; weighting each by $1/2$ instead of 0.9 and 0.1 gives a biased stratum-weighted target and incorrect variance. General stratified variance is $\sum_i w_i^2 v_i/n_i$, which reduces to the simple formula only when weights and variances are equal. Likewise, if samples within a stratum are correlated, the $v/n_i$ term underestimates true variance.

## Common mistakes

Students often confuse the sign of the control adjustment or write $\bar Y + \beta(\bar X - \mu_X)$ with positive $\beta$ when the optimal coefficient is negative covariance. Because $\bar Y$ and $\bar X$ tend to move together when positively correlated, subtracting the excess $\bar X - \mu_X$ reduces variance; the estimator is $\bar Y - \beta_{\text{positive}}(\bar X - \mu_X)$ when $\beta_{\text{positive}} = \operatorname{Cov}(Y,X)/\operatorname{Var}(X)$. Our formula with $\beta$ as signed coefficient uses $\beta(\mu_X-\bar X)$.

Another mistake uses the observed sample average $\bar X$ as $\mu_X$ itself. If $\mu_X$ is replaced by the data average from the same sample, the correction term becomes identically zero and the control variate has no effect; $\mu_X$ must be an externally known constant or estimated from independent data.

In stratified sampling, students forget square weights or use total sample size $N = K n_i$ directly in $v/(K n_i)$ versus $v/N$; when strata have different means, stratification variance differs from $v/N$ by removal of between-stratum variance and reporting the simple within-stratum formula as exact for unequal strata is invalid. Finally, using the same samples to choose strata and estimate error understates uncertainty.

## Related concepts

Control variates and stratified sampling are Monte Carlo variance-reduction techniques related to regression and conditional expectation. They build on covariance and variance of weighted sums, connect to common random numbers and antithetic variates and feed into simulation output analysis for queueing and reliability models.
