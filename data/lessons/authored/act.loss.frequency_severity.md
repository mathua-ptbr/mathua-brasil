# Claim frequency and severity distributions

Short-term insurance losses are modeled by separating the number of claims from the amount of each claim. Frequency describes how often claims occur, usually through Poisson, binomial or negative binomial models, while severity describes the distribution of individual claim sizes. Independence between frequency and severity lets expected aggregate loss and variance be expressed in terms of frequency and severity moments.

## Expected aggregate claims from frequency and severity

For a portfolio of $n$ independent policies, let $N_i$ be claim count and $X_{ij}$ the severity of the $j$-th claim on policy $i$, with aggregate loss $S=\sum_{i=1}^n\sum_{j=1}^{N_i}X_{ij}$. If frequency and severity are independent, the expected aggregate loss is $\mathrm{E}[S]=n\,\mathrm{E}[N]\mathrm{E}[X]$. With Poisson frequency mean $\lambda$ and exponential severity mean $\theta$, $\mathrm{E}[S]=n\lambda\theta$. For $n=100$, $\lambda=2$ and $\theta=1{,}000$, the expected aggregate loss is $100(2)(1{,}000)=200{,}000$. Linear scaling in portfolio size and mean severity makes this formula the first step in pricing and budgeting.

## Variance of aggregate claims for Poisson frequency

The variance of aggregate loss uses the law of total variance. For one policy, $\operatorname{Var}(S_i)=\mathrm{E}[N]\operatorname{Var}(X)+\operatorname{Var}(N)(\mathrm{E}[X])^2$. With Poisson frequency $\mathrm{E}[N]=\operatorname{Var}(N)=\lambda$, and exponential severity has mean $\theta$ and second moment $2\theta^2$, so $\operatorname{Var}(S_i)=\lambda\theta^2+\lambda\theta^2=2\lambda\theta^2$. For $n$ independent policies the portfolio variance is $n$ times this, giving $2n\lambda\theta^2$. With $n=100$, $\lambda=2$ and $\theta=1{,}000$, the variance is $2(100)(2)(10^6)=400{,}000{,}000$ and the standard deviation is $20{,}000$.

## Expected aggregate excess over a deductible

Deductibles alter severity before aggregation. With an ordinary per-claim deductible $d$, the insurer pays $(X-d)_+$; for exponential severity the memoryless property gives $\mathrm{E}[(X-d)_+]=\theta e^{-d/\theta}$. Hence expected aggregate insurer payment is $n\lambda\theta e^{-d/\theta}$. With $n=100$, $\lambda=2$, $\theta=1{,}000$ and $d=500$, the expected payment per claim is $1{,}000e^{-0.5}=606.53$ and the expected aggregate payment is $200(606.53)=121{,}306.13$. The deductible reduces expected cost by a larger fraction when losses are small and when the attachment is large relative to the mean severity.

## Definition and notation

For a portfolio of $n$ policies with claim counts $N_i$ and individual claim severities $X_{ij}$, aggregate loss is $S=\sum_{i=1}^n\sum_{j=1}^{N_i}X_{ij}$. Under independence of frequency and severity and identical distributions, $\mathrm{E}[S]=n\,\mathrm{E}[N]\mathrm{E}[X]$ and $\operatorname{Var}(S)=n(\mathrm{E}[N]\operatorname{Var}(X)+\operatorname{Var}(N)(\mathrm{E}[X])^2)$. For Poisson frequency with mean $\lambda$ and exponential severity with mean $\theta$, $\mathrm{E}[S]=n\lambda\theta$, $\operatorname{Var}(S)=2n\lambda\theta^2$, and expected aggregate payment with ordinary deductible $d$ is $n\lambda\theta e^{-d/\theta}$. All means and variances require finite moments.

## Assumptions and scope

- Claim counts and claim severities are independent, and policies in the portfolio are independent and identically distributed unless stated otherwise.
- Poisson frequency has equal mean and variance $\lambda$; exponential severity has mean $\theta$ and variance $\theta^2$.
- Each claim is subject to the same deductible rule and claims are aggregated without a policy limit unless one is stated.
- Severity distributions have finite second moments; heavier-tailed severities may make variance infinite even when the mean exists.

## Derivation

Condition on the number of claims: $\mathrm{E}[S_i]=\mathrm{E}[\mathrm{E}[S_i\mid N_i]]=\mathrm{E}[N_i]\mathrm{E}[X]$ by independence. For variance, the law of total variance gives $\operatorname{Var}(S_i)=\mathrm{E}[\operatorname{Var}(S_i\mid N_i)]+\operatorname{Var}(\mathrm{E}[S_i\mid N_i])$. Given $N_i$, the sum of $N_i$ independent severities has variance $N_i\operatorname{Var}(X)$ and conditional mean $N_i\mathrm{E}[X]$, so $\operatorname{Var}(S_i)=\mathrm{E}[N_i]\operatorname{Var}(X)+\operatorname{Var}(N_i)(\mathrm{E}[X])^2$. For exponential severity, $\mathrm{E}[X^2]=2\theta^2$ and $\operatorname{Var}(X)=\theta^2$. The deductible expectation follows from $\mathrm{E}[(X-d)_+]=\int_d^\infty(x-d)\theta^{-1}e^{-x/\theta}\,dx=\theta e^{-d/\theta}$, which can be verified by differentiating or by integration by parts.

## Worked example

Take $n=100$, Poisson frequency $\lambda=2$ and exponential severity mean $\theta=1{,}000$. Expected aggregate loss is $100(2)(1{,}000)=200{,}000$. Variance for one policy is $\lambda\mathrm{E}[X^2]=2(2{,}000{,}000)=4{,}000{,}000$, so the portfolio variance is $100(4{,}000{,}000)=400{,}000{,}000$ and the standard deviation is $\sqrt{400{,}000{,}000}=20{,}000$. With an ordinary deductible $d=500$, expected payment per claim is $1{,}000e^{-500/1000}=1{,}000(0.606531)=606.53$. Expected aggregate payment is $200(606.53)=121{,}306.13$, a reduction of $78{,}693.87$ from the no-deductible expectation.

## Counterexample

If frequency and severity are not independent, the product formula for the mean can fail. Suppose large storms both increase the number of claims and increase the size of each claim. Then $\mathrm{E}[N X]\ne\mathrm{E}[N]\mathrm{E}[X]$, and using $n\lambda\theta$ understates expected loss because claims arrive more frequently when severities are large. Another failure is using the exponential variance $2n\lambda\theta^2$ for a heavy-tailed severity; if severity is Pareto with tail index $\alpha\le2$, the second moment is infinite, so aggregate variance is infinite even though the mean is finite. The Poisson variance formula also assumes no overdispersion; a negative binomial frequency has variance exceeding its mean and increases aggregate variance.

## Common mistake

A common mistake is to write $\operatorname{Var}(S)=n\lambda\theta^2$ by ignoring the variability of the claim count. For compound Poisson, the variance is $n\lambda\mathrm{E}[X^2]=2n\lambda\theta^2$ for exponential severity, twice the fixed-count variance. Another error is to subtract the deductible naively from expected severity, using $\theta-d$ instead of $\theta e^{-d/\theta}$, which can even become negative when $d>\theta$. Finally, mixing frequency and severity units, such as using an annual rate with a per-claim mean over a monthly period, produces a factor-of-twelve error in the expectation.

## Related concepts

This lesson builds on The binomial distribution and The Poisson process. It provides the foundation for Individual risk model for fixed portfolios, Collective risk model and compound distributions and Ordinary and franchise deductibles and loss elimination.
