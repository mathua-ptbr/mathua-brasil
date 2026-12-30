# Certainty equivalents and portfolio choice

A certainty equivalent converts a risky payoff into the risk-free amount that gives the same expected utility. The gap between expected value and certainty equivalent is the risk premium, so certainty equivalent provides a single dollar or percent scale for comparing risky prospects across utility functions.

## Certainty equivalents and portfolio choice: definition and assumptions

Let $W$ be a random payoff and $U$ a strictly increasing utility function on an interval of wealth values. The certainty equivalent $CE$ is the unique value satisfying
$$U(CE)=E[U(W)].$$
Because $U$ is strictly increasing, its inverse exists on the range of $U$ and $CE=U^{-1}(E[U(W)])$. The risk premium is $\pi=E[W]-CE$. For log utility and a two-outcome gamble paying $w_1$ with probability $p$ and $w_2$ with probability $1-p$, with $w_1,w_2>0$,
$$CE=w_1^p w_2^{1-p}.$$
For mean-variance preferences with expected return $\mu$, volatility $\sigma$ and risk aversion $A>0$, certainty equivalent in return units is $CE=\mu-\frac{1}{2}A\sigma^2$. The log formula requires positive outcomes, while the mean-variance formula can fall below the risk-free rate or become negative when the variance penalty is large, which signals that the quadratic approximation is being used outside a sensible wealth range. For a deterministic payoff $W=w$ every formula gives $CE=w$ and $\pi=0$.

## Certainty equivalents and portfolio choice: derivation and core formulas

For two outcomes under log utility, $E[\ln W]=p\ln w_1+(1-p)\ln w_2$. Exponentiating both sides uses the fact that the inverse of $\ln$ is $\exp$, giving $CE=e^{p\ln w_1+(1-p)\ln w_2}=w_1^p w_2^{1-p}$. For mean-variance utility $U(\mu,\sigma)=\mu-\frac{1}{2}A\sigma^2$, the certainty equivalent is read directly as the utility in return units because utility is already expressed as a certainty-equivalent return. In general Jensen's inequality for concave $U$ gives $E[U(W)]\le U(E[W])$, so applying the increasing inverse yields $CE\le E[W]$ and $\pi\ge 0$ for every risk-averse investor and every non-degenerate gamble.

## Certainty equivalents and portfolio choice: worked example and boundary cases

Consider the fair gamble paying 150 dollars or 50 dollars with probability 0.5 each. Its expected value is 100 dollars and its log-utility certainty equivalent is
$$CE=150^{0.5}50^{0.5}=\sqrt{7500}=86.60\text{ dollars}.$$
The risk premium is $100-86.60=13.40$ dollars. For a mean-variance investor with expected return 10 percent, volatility 20 percent and risk aversion $A=3$,
$$CE=10-\frac{1}{2}(3)(0.20)^2\times 100=10-6=4.00\text{ percent}.$$
The risk penalty is 6 percentage points, which leaves a positive certainty equivalent. At the boundary of a deterministic outcome, with $w_1=w_2=100$, the log formula returns 100 and the risk premium is zero; as $A\to 0$ the mean-variance certainty equivalent approaches expected return.

## Counterexample and common pitfalls

The claim that a higher expected value always implies a higher certainty equivalent for every risk-averse investor is false. Compare a certain 100 dollars with a gamble paying 10 dollars or 210 dollars with equal probabilities. The gamble has expected value 110 dollars, which is higher, but its log-utility certainty equivalent is $\sqrt{10\times 210}=45.83$ dollars, far below the certain 100. Both options are positive and log utility is strictly concave, so the example satisfies the certainty-equivalent definition and shows that risk can dominate a higher mean.

### Common mistake

A common mistake is to report expected value as the certainty equivalent, which sets the risk premium to zero and ignores risk aversion. Another error is to average the outcomes with equal weights when the probabilities differ, or to apply the log certainty equivalent to a gamble with a zero or negative outcome where the logarithm is undefined. Mean-variance certainty equivalents must also use variance in the same units as the mean: a volatility quoted in percent must be divided by one hundred before squaring or the penalty is off by a factor of ten thousand.

## Related concepts

This lesson applies expected utility and Arrow-Pratt risk aversion and builds on portfolio expected return and variance. It leads to mean-variance portfolio choice, the Kelly criterion and the risk-adjusted evaluation of uncertain projects and insurance decisions.
