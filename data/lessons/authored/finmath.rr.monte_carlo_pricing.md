# Monte Carlo option pricing and variance reduction

Monte Carlo pricing estimates a derivative value by simulating risk-neutral paths, averaging discounted payoffs and quantifying sampling error. Because convergence is slow at rate one over the square root of the number of paths, variance-reduction techniques such as antithetic variates and control variates are used to lower standard error for a fixed simulation budget.

## Monte Carlo option pricing and variance reduction: definition and assumptions

Let $Y_i$ for $i=1,\dots,n$ be independent identically distributed discounted payoff samples from a risk-neutral simulation. The Monte Carlo estimator is
$$\hat V_n=\frac{1}{n}\sum_{i=1}^{n}Y_i.$$
It is unbiased for the true price $V=E[Y]$ with finite variance $\sigma_Y^2$, and its standard error is
$$SE(\hat V_n)=\frac{s_Y}{\sqrt{n}},$$
where $s_Y$ is the sample standard deviation of the simulated payoffs. By the central limit theorem an approximate 95 percent confidence interval is $\hat V_n\pm 1.96\,SE(\hat V_n)$ for large $n$. Antithetic variates pair each simulated normal $Z_i$ with $-Z_i$ to produce payoffs $Y_i(Z_i)$ and $Y_i(-Z_i)$ whose average has variance
$$\operatorname{Var}\left(\frac{Y(Z)+Y(-Z)}{2}\right)=\frac{\sigma_Y^2+\sigma_{Y}^2}{4}+\frac{2\operatorname{Cov}(Y(Z),Y(-Z))}{4}
=\frac{\sigma_Y^2}{2}(1+\rho_{\text{anti}}),$$
where $\rho_{\text{anti}}$ is the correlation between paired payoffs; for negatively correlated pairs this is less than the variance $\sigma_Y^2/2$ of two independent draws, and if $\rho_{\text{anti}}=-1$ the pair average has zero variance. A control variate $X$ with known expectation $\mu_X$ defines
$$Y^*=Y-\beta(X-\mu_X),$$
which remains unbiased for any constant $\beta$. The variance $\operatorname{Var}(Y)-\beta\operatorname{Cov}(Y,X)+\beta^2\operatorname{Var}(X)$ is minimized at
$$\beta^*=\frac{\operatorname{Cov}(Y,X)}{\operatorname{Var}(X)}.$$
The formulas assume correct simulation under the risk-neutral measure, independent samples with finite variance and negligible time-discretization bias. When the payoff is nonlinear, antithetic correlation is generally between minus one and one so variance is reduced but not eliminated; when simulating continuous-time processes with Euler or other discretization, there is also a deterministic discretization bias that increases as the time step grows and is distinct from Monte Carlo standard error.

## Monte Carlo option pricing and variance reduction: derivation and core formulas

Unbiasedness follows from linearity of expectation: $E[\hat V_n]=\frac{1}{n}\sum E[Y_i]=E[Y]=V$. For independent samples, $\operatorname{Var}(\hat V_n)=\frac{1}{n^2}\sum_{i=1}^n\operatorname{Var}(Y_i)=\sigma_Y^2/n$, so taking square roots gives the standard error formula; the sample standard deviation $s_Y$ estimates $\sigma_Y$. The central limit theorem justifies normal confidence intervals asymptotically. For antithetic variates, define $Z$ and $-Z$ as standard normal inputs to a path simulation. Each has the same variance $\sigma_Y^2$, and by symmetry under the normal distribution the pair average is unbiased. The variance of the pair average is $\frac{1}{4}[\operatorname{Var}(Y(Z))+\operatorname{Var}(Y(-Z))+2\operatorname{Cov}(Y(Z),Y(-Z))]=\frac{1}{2}\sigma_Y^2(1+\rho_{\text{anti}})$. For a linear payoff in $Z$, $Y(Z)=a+bZ$ and $Y(-Z)=a-bZ$ are perfectly negatively correlated with $\rho=-1$, so the average is constant $a$ and variance vanishes; a nonlinear payoff has residual correlation above minus one. For the control variate, write $\operatorname{Var}(Y-\beta(X-\mu_X))=\operatorname{Var}(Y)-2\beta\operatorname{Cov}(Y,X)+\beta^2\operatorname{Var}(X)$. Differentiating with respect to $\beta$ gives $-2\operatorname{Cov}(Y,X)+2\beta\operatorname{Var}(X)=0$, so $\beta^*=\operatorname{Cov}(Y,X)/\operatorname{Var}(X)$, and the second derivative $2\operatorname{Var}(X)>0$ confirms a minimum. In practice $\beta$ is estimated from pilot simulations or analytic moments; a zero correlation gives $\beta^*=0$ and no variance reduction.

## Monte Carlo option pricing and variance reduction: worked example and boundary cases

Suppose a Monte Carlo option price estimator uses $n=10{,}000$ independent paths and has sample standard deviation $s=5$ dollars. The standard error is
$$SE=\frac{5}{\sqrt{10{,}000}}=\frac{5}{100}=0.05\text{ dollars}.$$
An approximate 95 percent confidence interval has half-width $1.96\times 0.05\approx 0.098$ dollars. Looking at antithetic variates, if a single-sample estimator has variance 100 and antithetic pairing produces correlation $-0.50$ between paired payoffs, the variance of the average of one pair is
$$\frac{100}{2}(1-0.50)=25.00,$$
compared with variance 50 for two independent draws; the pair average has standard deviation 5 rather than 7.07. With a control variate whose covariance with the payoff is 60 and whose own variance is 100, the optimal coefficient is
$$\beta^*=\frac{60}{100}=0.60.$$
At the boundary of zero correlation $\rho_{\text{anti}}=0$, antithetic pairs have variance $\sigma_Y^2/2$, the same as two independent draws; for a perfectly negatively correlated linear payoff $\rho_{\text{anti}}=-1$ the pair average has zero variance. At the boundary $n=1$ the standard error equals the payoff standard deviation itself.

## Counterexample and common pitfalls

The claim that doubling the number of simulated paths halves the standard error is false. Standard error scales as $1/\sqrt{n}$; with $s=5$ dollars and $n=10{,}000$ paths the standard error is 0.05 dollars, while doubling to $n=20{,}000$ paths gives
$$SE=\frac{5}{\sqrt{20{,}000}}\approx 0.04\text{ dollars},$$
not 0.025 dollars. To halve the standard error from 0.05 to 0.025 dollars requires quadrupling the paths to $40{,}000$, because $(1/2)^2=1/4$ in the variance. The calculation satisfies independent sampling with finite variance and shows the slow square-root convergence rate that motivates variance reduction.

### Common mistake

A common mistake is to report the standard deviation of simulated payoffs as the standard error, forgetting to divide by $\sqrt{n}$, or to build confidence intervals with the wrong multiplier or too few samples for the central limit approximation. Another error is to assume antithetic variates always reduce variance; if the payoff is not monotone or the pairing induces positive correlation, variance can increase, so the negative correlation must be checked. Control variates require knowing the control's expectation exactly and estimating $\beta$ without bias, and combining variance reduction with time-stepping requires separating discretization bias from statistical error. In a risk-neutral simulation, using the physical drift instead of the risk-free or risk-neutral drift produces a biased price regardless of how many paths are simulated.

## Related concepts

This lesson builds on the Feynman-Kac risk-neutral expectation, geometric Brownian motion simulation and antithetic variance-reduction methods. It leads to stochastic-volatility and local-volatility Monte Carlo pricing, quasi-Monte Carlo and multilevel methods, and the confidence-interval and error-analysis practices used to validate numerical derivative prices.
