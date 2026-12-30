# Diversification, marginal risk contribution and risk parity

Risk parity allocates capital so that each asset contributes an equal share of total portfolio risk rather than an equal share of capital. The construction uses marginal risk contributions from the Euler decomposition of portfolio volatility and is closely related to the diversification ratio, which measures how much risk reduction comes from imperfect correlation.

## Risk parity and risk contributions: definition and assumptions

Let $w$ be a vector of long-only weights with $w_i\ge 0$ and $\sum_i w_i=1$, and let $\Sigma$ be a positive-definite covariance matrix with portfolio volatility $\sigma_p=\sqrt{w^\top\Sigma w}>0$. The marginal risk contribution of asset $i$ to volatility is
$$MRC_i=\frac{\partial\sigma_p}{\partial w_i}=\frac{(\Sigma w)_i}{\sigma_p},$$
and its total risk contribution is $RC_i=w_iMRC_i=w_i(\Sigma w)_i/\sigma_p$. Euler's homogeneous-function theorem gives $\sum_i RC_i=\sigma_p$. The percentage contribution to variance is
$$RC_i^{(\%)}=\frac{w_i(\Sigma w)_i}{w^\top\Sigma w}\times 100,$$
and the percentage contributions sum to one hundred across assets. Risk parity requires $RC_i=RC_j$ for all pairs, equivalently $w_i(\Sigma w)_i=w_j(\Sigma w)_j$. For two uncorrelated assets this reduces to $w_1\sigma_1=w_2\sigma_2$, giving $w_1=\sigma_2/(\sigma_1+\sigma_2)$. The diversification ratio is
$$DR=\frac{\sum_i w_i\sigma_i}{\sigma_p}\ge 1,$$
with equality when all assets are perfectly correlated or when only one asset is held. The formulas assume finite variances, positive volatility and no short sales when weights are constrained; risk parity equalizes risk, not expected return.

## Risk parity and risk contributions: derivation and core formulas

Portfolio volatility $\sigma_p(w)=\sqrt{w^\top\Sigma w}$ is homogeneous of degree one in $w$: $\sigma_p(tw)=t\sigma_p(w)$ for $t>0$. Differentiating with respect to $t$ at $t=1$ yields Euler's identity $\sum_i w_i\partial\sigma_p/\partial w_i=\sigma_p$. Computing the partial derivative gives $\partial\sigma_p/\partial w_i=(\Sigma w)_i/\sigma_p$, so $w_i(\Sigma w)_i/\sigma_p$ sums to $\sigma_p$. Squaring and normalizing by $\sigma_p^2$ gives variance shares that sum to one hundred percent. For two uncorrelated assets, $\Sigma$ is diagonal, so $w_1^2\sigma_1^2=w_2^2\sigma_2^2$ at equal risk contributions; taking positive square roots gives $w_1\sigma_1=w_2\sigma_2$ and with $w_1+w_2=1$ yields the closed form. The diversification ratio satisfies $DR\ge 1$ because the covariance matrix of unit-weight exposures has nonnegative cross terms bounded by $\sigma_i\sigma_j$, and equality holds at correlation one throughout.

## Risk parity and risk contributions: worked example and boundary cases

Take two uncorrelated assets with volatilities 20 percent and 10 percent. Equal risk contributions require
$$w_1=\frac{\sigma_2}{\sigma_1+\sigma_2}=\frac{10}{20+10}=0.3333,$$
so the weights are 33.33 percent and 66.67 percent. Portfolio volatility is
$$\sigma_p=\sqrt{(0.3333\times 20)^2+(0.6667\times 10)^2}=9.43\text{ percent},$$
and each asset contributes exactly 50 percent of variance. The weighted average volatility is $0.3333(20)+0.6667(10)=13.33$ percent, so the diversification ratio is $13.33/9.43=1.41$, which exceeds one because correlation is below one. At the boundary where both volatilities are equal and correlation is zero, risk parity reduces to equal weights of 50 percent; with a single asset the diversification ratio is exactly one.

## Counterexample and common pitfalls

The claim that risk parity always maximizes the Sharpe ratio is false. Consider two uncorrelated assets with equal volatility 20 percent, expected returns 12 percent and 4 percent, and risk-free rate 2 percent. Risk parity assigns 50 percent to each, giving expected return 8 percent, volatility $\sqrt{0.5^2 20^2+0.5^2 20^2}\approx 14.14$ percent and Sharpe ratio $(8-2)/14.14\approx 0.42$. The tangency portfolio puts roughly 83.3 percent in the higher-return asset and 16.7 percent in the lower-return asset, giving expected return about 10.67 percent, volatility about 16.97 percent and Sharpe ratio about 0.51. Both portfolios are long-only and use the same covariance matrix, so equal risk does not imply maximum reward per unit of total risk.

### Common mistake

A common mistake is to assume equal weights equal risk parity when volatilities differ; equal weights equalize capital, not risk contributions. Another error is to compute marginal risk contribution from asset variance alone and ignore covariance terms, which is valid only when all correlations are zero. In the variance-share formula the weights must be kept as fractions and the covariance matrix must be positive definite; if an asset has zero volatility or the portfolio volatility is zero, the risk contributions are undefined rather than zero.

## Related concepts

This lesson builds on portfolio variance and covariance and on the Euler decomposition of homogeneous risk measures. It connects to diversification measures, risk-budgeting portfolio construction and the contrast between risk-parity portfolios and mean-variance tangency portfolios.
