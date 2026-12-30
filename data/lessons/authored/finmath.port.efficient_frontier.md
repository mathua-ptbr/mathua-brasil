# Efficient frontier and two-fund separation

The efficient frontier is the set of portfolios offering the highest expected return for each level of volatility. With a risk-free asset, every efficient portfolio is a combination of cash and the tangency portfolio on the risky frontier, which is the content of two-fund separation.

## Efficient frontier and two-fund separation: definition and assumptions

Let risky portfolios have expected return $\mu_p$ and volatility $\sigma_p>0$, with a feasible set determined by asset means and the covariance matrix. A portfolio is efficient if no other feasible portfolio has at least as much expected return with less volatility. With a risk-free asset yielding $r_f$ and volatility zero, the capital allocation line through a tangency portfolio $T$ with mean $\mu_T$ and volatility $\sigma_T$ has
$$E[R_p]=r_f+y(\mu_T-r_f),\qquad \sigma_p=y\sigma_T,$$
where $y\in\mathbb{R}$ is the fraction invested in the tangency portfolio and $1-y$ is invested in the risk-free asset. Two-fund separation states that every portfolio on this line is a combination of the risk-free asset and $T$; risk aversion chooses $y$ while the tangency portfolio itself does not depend on risk aversion. The tangency portfolio maximizes the Sharpe ratio $(\mu_T-r_f)/\sigma_T$. The construction assumes frictionless markets, unrestricted borrowing and lending at $r_f$ and mean-variance preferences; borrowing constraints cap $y\le 1$.

## Efficient frontier and two-fund separation: derivation and core formulas

Eliminating $y$ from the return and volatility equations gives
$$E[R_p]=r_f+\frac{\mu_T-r_f}{\sigma_T}\sigma_p=r_f+S_T\sigma_p,$$
which is a straight line in $(\sigma,E[R])$ space whose slope is the tangency Sharpe ratio. For a target expected return $R$ with $r_f<R<\mu_T$, solve $R=r_f+y(\mu_T-r_f)$ to obtain
$$y=\frac{R-r_f}{\mu_T-r_f}.$$
Because volatility is linear in $y$ when the risk-free asset has zero volatility, the resulting portfolio volatility is $y\sigma_T$. To derive tangency, maximize $(\mu_T-r_f)/\sigma_T$ over risky weights; the first-order conditions make the tangent line from $(0,r_f)$ touch the risky frontier at the point where the marginal reward-to-risk ratio equals the slope.

## Efficient frontier and two-fund separation: worked example and boundary cases

Suppose the risk-free rate is 2 percent, the tangency portfolio has expected return 10 percent and volatility 20 percent, and an investor targets an expected return of 8 percent. Two-fund separation requires
$$y=\frac{8-2}{10-2}=0.75,$$
so the investor places 75.00 percent in the tangency portfolio and the rest in the risk-free asset. The portfolio volatility is then
$$\sigma_p=0.75\times 20=15.00\text{ percent},$$
and the tangency Sharpe ratio is $(10-2)/20=0.40$. At the boundary $R=r_f$ the weight $y$ is zero and volatility is zero; at $R=\mu_T$ the weight is one and volatility equals 20 percent. If $y>1$ is permitted, the investor borrows at $r_f$ to lever the tangency portfolio and moves further up the same straight line.

## Counterexample and common pitfalls

Two-fund separation fails if borrowing is prohibited and the investor demands a target return above the tangency return. With $y\le 1$, the point on the capital allocation line with $y=1.25$ is infeasible, so the investor cannot reach that return by a long-only combination of cash and the tangency portfolio; the effective frontier becomes a straight segment ending at the tangency point followed by a curved segment of the risky frontier. The claim that two-fund separation holds for all target returns therefore requires the ability to borrow at the risk-free rate.

### Common mistake

A common misconception is that the tangency portfolio changes with the investor's risk aversion. Under two-fund separation the tangency portfolio is determined by expected returns, covariances and the risk-free rate; risk aversion only changes the allocation $y$ between cash and tangency. Another error is to treat the lower branch of the risky frontier as efficient even though it gives lower expected return for the same volatility, and a third is to compute portfolio volatility as $y+\sigma_T$ rather than $y\sigma_T$.

## Related concepts

This lesson builds on Markowitz mean-variance optimization and the Sharpe ratio. It provides the separation logic behind the capital asset pricing model and guides how risk aversion enters portfolio choice through the cash allocation rather than through the risky weights.
