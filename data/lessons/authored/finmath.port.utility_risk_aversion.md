# Expected utility and Arrow-Pratt risk aversion

Expected utility ranks uncertain payoffs by weighting the utility of each outcome by its probability. Concavity of the utility function captures risk aversion, and the Arrow-Pratt coefficients measure how strongly a marginal dollar of risk is disliked at a given wealth level.

## Expected utility and risk aversion: definition and assumptions

Let $U$ be a utility function over wealth $w$ in an interval of the positive real line, twice differentiable with $U'(w)>0$. For a random wealth $W$ with probabilities $p_i$, expected utility is
$$E[U(W)]=\sum_i p_i U(w_i).$$
Risk aversion means $U''(w)<0$ so $U$ is strictly concave. The Arrow-Pratt absolute risk aversion coefficient is
$$A(w)=-\frac{U''(w)}{U'(w)},$$
and relative risk aversion is $R(w)=wA(w)$. For constant relative risk aversion (CRRA) utility
$$U(w)=\frac{w^{1-\gamma}}{1-\gamma},\qquad \gamma>0,\ \gamma\ne 1,$$
with $U(w)=\ln w$ at $\gamma=1$, one obtains $A(w)=\gamma/w$ and $R(w)=\gamma$. For exponential utility $U(w)=-e^{-aw}$ with $a>0$, $A(w)=a$ is constant. For a small zero-mean gamble $X$ with variance $\sigma^2$, the second-order risk premium is $\pi\approx\frac{1}{2}A(w)\sigma^2$. The derivation uses a von Neumann-Morgenstern expected utility representation and smooth positive wealth; it does not apply directly if wealth can become negative under power utility.

## Expected utility and risk aversion: derivation and core formulas

Take a Taylor expansion of $U$ around current wealth $w$ for a small gamble $X$ with $E[X]=0$ and $\operatorname{Var}(X)=\sigma^2$:
$$E[U(w+X)]\approx U(w)+\frac{1}{2}U''(w)\sigma^2.$$
The certainty equivalent $w-\pi$ satisfies $U(w-\pi)\approx U(w)-\pi U'(w)$. Equating the two expressions and solving gives
$$\pi\approx-\frac{U''(w)}{2U'(w)}\sigma^2=\frac{1}{2}A(w)\sigma^2.$$
For CRRA utility, differentiate $U'(w)=w^{-\gamma}$ to get $U''(w)=-\gamma w^{-\gamma-1}$, so $A(w)=\gamma/w$ and $R(w)=w(\gamma/w)=\gamma$. For log utility $\gamma=1$, expected utility is $E[\ln W]$ and its inverse maps expected utility back to a geometric mean certainty equivalent. The relative risk aversion coefficient is scale-invariant because multiplying wealth and gamble size by a constant leaves $R$ unchanged.

## Expected utility and risk aversion: worked example and boundary cases

Suppose an investor with log utility faces a fair gamble paying 150 dollars or 50 dollars with equal probabilities. Expected utility is
$$E[\ln W]=0.5\ln 150+0.5\ln 50=\ln\sqrt{7500}\approx 4.46.$$
The certainty equivalent is $\sqrt{150\times 50}=86.60$ dollars, while the expected value is 100 dollars, so the risk premium is $100-86.60=13.40$ dollars. For a CRRA investor with $\gamma=2$ and wealth 100 dollars, absolute risk aversion is $A=2/100=0.02$. A small gamble with standard deviation 10 dollars therefore has risk premium $\pi\approx 0.5\times 0.02\times 100=1.00$ dollars, while doubling the standard deviation to 20 dollars raises the approximate premium to 4.00 dollars.

## Counterexample and common pitfalls

The claim that risk premium scales linearly with standard deviation is false in the Arrow-Pratt approximation. For the same CRRA investor with $A=0.02$, a gamble with standard deviation 10 dollars has approximate premium 1.00 dollar, while a gamble with standard deviation 20 dollars has approximate premium 4.00 dollars rather than 2.00 dollars, because $\pi\approx\frac{1}{2}A\sigma^2$ is quadratic in volatility. The approximation satisfies all smooth-utility hypotheses and shows why doubling risk quadruples the second-order compensation.

### Common mistake

A common mistake is to confuse absolute and relative risk aversion. For CRRA utility, relative risk aversion equals the constant $\gamma$, while absolute risk aversion is $\gamma/w$ and decreases as wealth rises. Another error is to use expected wealth rather than expected utility to rank gambles, which ignores risk aversion, or to apply the small-gamble approximation to large gambles with negative outcomes where the Taylor expansion is inaccurate and power utility may be undefined.

## Related concepts

This lesson builds on probability expectation and differential calculus. It leads to certainty equivalents, mean-variance utility as a quadratic approximation, the Kelly criterion for log utility and risk-premium calculations in portfolio choice.
