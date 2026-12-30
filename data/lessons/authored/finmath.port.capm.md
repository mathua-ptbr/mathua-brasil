# Capital asset pricing model and market beta

The capital asset pricing model expresses an asset's expected excess return as a compensation for systematic market risk alone. Market beta measures how strongly an asset covaries with the market portfolio, and the security market line turns that beta into a required expected return.

## Capital asset pricing model and beta: definition and assumptions

Let $R_f$ be the risk-free return, $R_m$ the market portfolio return and $R_i$ an asset return. The market beta of asset $i$ is
$$\beta_i=\frac{\operatorname{Cov}(R_i,R_m)}{\operatorname{Var}(R_m)},$$
with $\operatorname{Var}(R_m)>0$. The capital asset pricing model states that
$$E[R_i]=R_f+\beta_i\left(E[R_m]-R_f\right).$$
Jensen alpha is the realized or forecast excess return relative to this required return, $\alpha_i=E[R_i]-R_f-\beta_i(E[R_m]-R_f)$. The model assumes mean-variance investors with homogeneous expectations, frictionless markets, a single period and unrestricted risk-free borrowing and lending so that the market portfolio is the tangency portfolio. When $\beta_i=1$ the asset has the market expected return, when $\beta_i=0$ it has expected return $R_f$, and negative beta gives expected return below $R_f$. Total volatility does not enter the formula once beta is fixed.

## Capital asset pricing model and beta: derivation and core formulas

In a mean-variance equilibrium every investor holds the same tangency portfolio, so in aggregate the market portfolio is that tangency portfolio. The first-order condition for optimal portfolio choice says the expected excess return of any asset is proportional to its covariance with the market portfolio: $E[R_i]-R_f=\lambda\operatorname{Cov}(R_i,R_m)$ for a common price of risk $\lambda$. Applying the same condition to the market itself gives $E[R_m]-R_f=\lambda\operatorname{Var}(R_m)$. Dividing the two equations eliminates $\lambda$ and yields
$$E[R_i]-R_f=\frac{\operatorname{Cov}(R_i,R_m)}{\operatorname{Var}(R_m)}\left(E[R_m]-R_f\right)=\beta_i(E[R_m]-R_f).$$
This proves the security market line. Beta is also the slope of the regression of asset excess returns on market excess returns, so it captures only comovement with the market, not stand-alone variance.

## Capital asset pricing model and beta: worked example and boundary cases

Suppose the risk-free rate is 3 percent, the expected market return is 9 percent and an asset has beta 1.2. CAPM gives
$$E[R_i]=3+1.2(9-3)=10.20\text{ percent}.$$
If the asset actually returned 11.5 percent over the period, its Jensen alpha is
$$\alpha=11.5-10.20=1.30\text{ percent}.$$
The positive alpha indicates that the realized return exceeded the compensation required for its systematic risk. As a second check, an asset with covariance 0.03 with the market and market variance 0.05 has beta 0.60; a zero-beta asset has required return equal to the risk-free rate regardless of its total volatility.

## Counterexample and common pitfalls

The statement that a high-volatility stock must have a high expected return under CAPM is false. Beta measures systematic risk, not total risk. Take a stock with annual volatility 60 percent but zero covariance with the market because its movements are driven entirely by idiosyncratic news. Its beta is zero, so CAPM assigns expected return equal to the risk-free rate even though its total volatility is very high. A mean-variance investor can diversify away the idiosyncratic component, so the market does not pay a premium for it. The example respects positive market variance and shows why total volatility and beta are distinct.

### Common mistake

A common mistake is to compute beta as the ratio of asset volatility to market volatility, omitting correlation, or to use variance instead of covariance. Another error is to forget to subtract the risk-free rate from the market return when computing the market risk premium, and a third is to treat Jensen alpha as a risk-free arbitrage when it may reflect estimation error, omitted factors or luck in a single period.

## Related concepts

This lesson builds on the efficient frontier and two-fund separation, and on covariance from portfolio risk. It leads to performance ratios such as the Sharpe and Treynor measures, to multifactor arbitrage pricing theory and to empirical asset pricing tests of the security market line.
