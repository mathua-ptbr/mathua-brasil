# Sharpe ratio, Sortino ratio and information ratio

Performance ratios rescale average return by a measure of risk so that strategies with different leverage or volatility can be compared. The Sharpe ratio uses total volatility, the Sortino ratio penalizes only downside deviation and the information ratio measures active return per unit of tracking error against a benchmark.

## Sharpe, Sortino and information ratios: definition and assumptions

Let $R_p$ be the portfolio return and $R_f$ the risk-free rate. The Sharpe ratio is
$$SR=\frac{R_p-R_f}{\sigma_p},$$
where $\sigma_p>0$ is the standard deviation of returns. The Sortino ratio replaces total volatility with downside deviation $\sigma_{\text{down}}>0$ measured relative to a target return $T$:
$$Sortino=\frac{R_p-T}{\sigma_{\text{down}}}.$$
The information ratio compares portfolio and benchmark returns $R_p,R_b$ using tracking error $TE>0$, the standard deviation of active returns:
$$IR=\frac{R_p-R_b}{TE}.$$
All three ratios require positive denominators and consistent return frequency, currency and compounding. When excess return is zero the Sharpe and information ratios are zero, and when the portfolio equals its benchmark the tracking error is zero and the information ratio is undefined rather than zero. The Sharpe ratio is the slope of the capital allocation line; the Sortino ratio ignores upside volatility by construction.

## Sharpe, Sortino and information ratios: derivation and core formulas

For the Sharpe ratio, consider the line from the risk-free point $(0,R_f)$ to the portfolio point $(\sigma_p,R_p)$ in risk-return space. Its slope is $(R_p-R_f)/\sigma_p$, so maximizing the Sharpe ratio picks the tangency portfolio on the efficient frontier. The Sortino ratio applies the same slope logic but replaces the horizontal axis with downside deviation, which equals $\sqrt{E[\min(R-T,0)^2]}$ when measured around target $T$; only returns below $T$ contribute, so large positive returns do not raise the denominator. The information ratio is the t-statistic-like ratio of mean active return to its standard error proxy, since active return has mean $R_p-R_b$ and standard deviation equal to tracking error. Under common scaling of return and risk by leverage, Sharpe and information ratios are unchanged because numerator and denominator scale together.

## Sharpe, Sortino and information ratios: worked example and boundary cases

Suppose a portfolio earned 12 percent with volatility 15 percent, the risk-free rate was 3 percent, downside deviation was 8 percent and the benchmark returned 9 percent with tracking error 4 percent. Then
$$SR=\frac{12-3}{15}=0.60,\qquad Sortino=\frac{12-3}{8}=1.12,\qquad IR=\frac{12-9}{4}=0.75.$$
Each ratio uses the same excess return concept but a different risk denominator. If the portfolio returned exactly the risk-free rate, all three numerators would be appropriate to check: Sharpe and Sortino would be zero, while the information ratio would be zero only if the benchmark also returned the risk-free rate. At zero tracking error with nonzero active return the information ratio diverges in the limit, which signals an undefined ratio rather than an infinite skill measure.

## Counterexample and common pitfalls

The claim that a higher Sharpe ratio always means better performance for every investor is false when return distributions are skewed. Consider two strategies with risk-free rate 2 percent. Strategy A has return 10 percent, volatility 10 percent and downside deviation 9 percent, so its Sharpe ratio is 0.80 and its Sortino ratio is $8/9\approx 0.89$. Strategy B has return 8 percent, volatility 8 percent and downside deviation 3 percent, so its Sharpe ratio is 0.75 but its Sortino ratio is $6/3=2.00$. Sharpe ranks A first while Sortino ranks B first, and both sets of denominators are positive. The ranking depends on which risk dimension the investor cares about.

### Common mistake

A common mistake is to compute the Sortino ratio with total volatility as the denominator or with raw return rather than return above target. Another error is annualizing a Sharpe ratio by multiplying by the square root of the number of periods while failing to use non-overlapping returns, or dividing by zero tracking error when the portfolio replicates the benchmark. Risk-adjusted ratios must also compare strategies with the same measurement horizon and return frequency.

## Related concepts

This lesson builds on the capital asset pricing model, mean-variance utility and portfolio risk. It is used in performance evaluation, manager selection and the comparison of active strategies against benchmarks, and it connects to tracking-error optimization in portfolio construction.
