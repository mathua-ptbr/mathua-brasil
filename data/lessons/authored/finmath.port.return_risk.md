# Expected return, variance and covariance of portfolios

A portfolio combines assets into a single random return. Its expected return is the weighted average of asset expected returns, while its variance depends on individual variances and on the covariances between assets. Covariance is the channel through which diversification reduces risk below a simple weighted average of volatilities.

## Portfolio return and risk: definition and assumptions

Let $n\ge 1$ assets have expected returns $\mu_i$ and weights $w_i$ satisfying $\sum_{i=1}^{n}w_i=1$. The portfolio return is $R_p=\sum_i w_i R_i$, so its expected return is
$$E[R_p]=\sum_{i=1}^{n}w_i\mu_i.$$
For two assets with standard deviations $\sigma_1,\sigma_2>0$ and correlation $\rho\in[-1,1]$, covariance is $\operatorname{Cov}(R_1,R_2)=\rho\sigma_1\sigma_2$ and portfolio variance is
$$\sigma_p^2=w_1^2\sigma_1^2+w_2^2\sigma_2^2+2w_1w_2\rho\sigma_1\sigma_2.$$
More generally $\sigma_p^2=w^\top\Sigma w$ where $\Sigma$ is the covariance matrix. The formulas require finite second moments and constant weights over the measurement period. At $\rho=1$ the portfolio volatility is the weighted average $w_1\sigma_1+w_2\sigma_2$; at $\rho=-1$ it can vanish for the right weights; at $\rho=0$ the cross term disappears.

## Portfolio return and risk: derivation and core formulas

Expectation is linear, so $E[\sum w_iR_i]=\sum w_iE[R_i]$ with no independence assumption. For variance, write $R_p-E[R_p]=\sum_i w_i(R_i-\mu_i)$ and square it:
$$\operatorname{Var}(R_p)=\sum_i\sum_j w_iw_j\operatorname{Cov}(R_i,R_j).$$
Collecting diagonal terms $w_i^2\sigma_i^2$ and twice each off-diagonal covariance gives the two-asset formula. The factor of two appears because both $(1,2)$ and $(2,1)$ terms contribute $w_1w_2\operatorname{Cov}(R_1,R_2)$. Covariance scales as $\operatorname{Cov}(R_1,R_2)=\rho\sigma_1\sigma_2$, which makes correlation the unitless ingredient that determines how much the cross term offsets individual variances.

## Portfolio return and risk: worked example and boundary cases

Let asset 1 have expected return 8 percent and volatility 20 percent, and asset 2 have expected return 4 percent and volatility 10 percent, with correlation 25 percent. With 60 percent in asset 1 and 40 percent in asset 2,
$$E[R_p]=0.6(8)+0.4(4)=6.40\text{ percent}.$$
In decimal units, $\sigma_p^2=0.36(0.04)+0.16(0.01)+2(0.6)(0.4)(0.25)(0.2)(0.1)=0.02$, so $\sigma_p=\sqrt{0.02}=13.56$ percent. The covariance in percentage-squared units is $\rho\sigma_1\sigma_2=0.25\times 20\times 10=50.00$ percent squared. If correlation were 100 percent instead, the cross term would rise and portfolio volatility would equal $0.6(20)+0.4(10)=16$ percent, the weighted average of volatilities.

## Counterexample and common pitfalls

The claim that adding a second asset always makes a portfolio safer than its safest asset is false when correlation is high. Take weights 50 percent each, volatilities 20 percent and 30 percent and correlation 100 percent. Portfolio volatility is $0.5(20)+0.5(30)=25$ percent, which is higher than the 20 percent volatility of asset 1 alone. The two-asset variance formula applies with $\rho=1$ and confirms that diversification lowers risk relative to the weighted average, not necessarily below every individual component.

### Common mistake

A common mistake is to compute portfolio variance as $w_1^2\sigma_1^2+w_2^2\sigma_2^2$ while ignoring the covariance term, which is correct only when correlation is zero. Another error is to use correlation directly in place of covariance in the variance formula, or to forget the factor of two on the cross term. Weights must also be kept in decimal form rather than percentages when squaring variance.

## Related concepts

This lesson builds on univariate variance and covariance and on matrix multiplication for quadratic forms. It leads to Markowitz mean-variance optimization, the efficient frontier, the capital asset pricing model and risk-parity risk decomposition.
