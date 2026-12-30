# Markowitz mean-variance optimization

Markowitz portfolio choice trades expected return against variance. An investor either minimizes variance for a required expected return or maximizes expected return minus a risk-aversion penalty. For two assets the minimum-variance weight has a closed form, and for one risky asset plus a risk-free asset the optimal risky weight is proportional to the Sharpe ratio.

## Markowitz mean-variance optimization: definition and assumptions

Let $\Sigma$ be the positive-definite covariance matrix of $n$ risky assets, $\mu$ their expected return vector and $w$ portfolio weights with $w^\top\mathbf{1}=1$. The mean-variance problem minimizes $\frac{1}{2}w^\top\Sigma w$ subject to $w^\top\mu=R$ and $w^\top\mathbf{1}=1$, or equivalently maximizes $w^\top\mu-\frac{1}{2}A w^\top\Sigma w$ with risk aversion $A>0$ when there is no return constraint. For two risky assets with volatilities $\sigma_1,\sigma_2>0$ and correlation $\rho$, the global minimum-variance weight on asset 1 is
$$w_1^*=\frac{\sigma_2^2-\rho\sigma_1\sigma_2}{\sigma_1^2+\sigma_2^2-2\rho\sigma_1\sigma_2}.$$
With one risky asset, risk-free rate $r_f$ and risk aversion $A>0$, the optimal fraction in the risky asset is $w^*=(\mu-r_f)/(A\sigma^2)$. Long-only constraints add $w_i\ge 0$; without them weights may exceed one or turn negative, which corresponds to short positions or borrowing.

## Markowitz mean-variance optimization: derivation and core formulas

To derive the one-risky-asset weight, maximize $f(w)=r_f+w(\mu-r_f)-\frac{1}{2}A w^2\sigma^2$. The first-order condition is $f'(w)=\mu-r_f-Aw\sigma^2=0$, so $w^*=(\mu-r_f)/(A\sigma^2)$; the second derivative is $-A\sigma^2<0$, which confirms a maximum. For two assets with $w_2=1-w_1$, differentiate the quadratic variance $\sigma_p^2(w_1)$ with respect to $w_1$ and set the derivative to zero. Solving the linear equation gives the stated $w_1^*$. In matrix form, the unconstrained optimum with a risk-free asset is the tangency portfolio proportional to $\Sigma^{-1}(\mu-r_f\mathbf{1})$, scaled by $1/A$ when leverage is unrestricted.

## Markowitz mean-variance optimization: worked example and boundary cases

Take two risky assets with volatilities 20 percent and 30 percent and zero correlation. The minimum-variance weight on asset 1 is
$$w_1^*=\frac{30^2}{20^2+30^2}=\frac{900}{1300}=0.6923,$$
so the portfolio holds 69.23 percent in asset 1 and 30.77 percent in asset 2. Its volatility is
$$\sigma_{\min}=\sqrt{(0.6923\times 20)^2+(0.3077\times 30)^2}=16.64\text{ percent}.$$
For comparison, the equal-weight portfolio has volatility $\sqrt{0.25(400)+0.25(900)}=18.03$ percent, so the minimum-variance portfolio is safer. As a boundary case, when the two assets have equal volatility the minimum-variance weight is 50 percent when correlation is zero, and if correlation is one the variance quadratic becomes linear and every portfolio has the same volatility weighted average.

## Counterexample and common pitfalls

The claim that equal weights always minimize variance is false when volatilities differ. With volatilities 10 percent and 30 percent and zero correlation, equal weights give $\sigma_p=\sqrt{0.25(100)+0.25(900)}\approx 15.81$ percent, while the minimum-variance weight $w_1^*=30^2/(10^2+30^2)=0.90$ gives $\sigma_p=\sqrt{0.81(100)+0.01(900)}=\sqrt{90}\approx 9.49$ percent. Both portfolios are feasible and long-only, so equal weighting is not optimal.

### Common mistake

A common error is to choose the portfolio with the highest expected return and ignore variance, which is only optimal for risk-neutral investors with $A=0$. Another error is to minimize variance for a target return without imposing that target return lies in the feasible range, or to forget that unconstrained minimum-variance weights can exceed one or become negative. Risk aversion $A$ must also match the units of returns and variance when computing $w^*=(\mu-r_f)/(A\sigma^2)$.

## Related concepts

This lesson builds on portfolio expected return, variance and covariance and on quadratic optimization. It leads to the efficient frontier, two-fund separation, the capital asset pricing model and risk-parity alternatives that replace mean-variance utility with equal risk contributions.
