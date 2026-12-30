# Individual risk model for fixed portfolios

The individual risk model treats a fixed portfolio of independent policies, each of which may generate at most one claim during the period. Policy $i$ has claim probability $q_i$ and claim amount distribution. Although the number of policies is known and finite, aggregate loss is a compound distribution because each policy's claim indicator is Bernoulli rather than Poisson. The model is widely used for small portfolios and group coverage.

## Mean aggregate loss for homogeneous individual risks

In the homogeneous individual risk model, $n$ independent policies each produce a claim of fixed amount $c$ with probability $q$ and zero with probability $1-q$. Writing $S=\sum_{i=1}^n c I_i$ with independent Bernoulli indicators $I_i$, the expected aggregate loss is $\mathrm{E}[S]=ncq$. With $n=50$, $q=0.02$ and $c=10{,}000$, the expected loss is $50(0.02)(10{,}000)=10{,}000$. The count of claims is binomial with mean $nq$ and variance $nq(1-q)$, which differs from a Poisson count whose variance equals its mean.

## Variance of homogeneous individual risk aggregate

The variance of homogeneous aggregate loss follows from independence as $\operatorname{Var}(S)=n c^2\operatorname{Var}(I_i)=nq(1-q)c^2$. With the same values $n=50$, $q=0.02$ and $c=10{,}000$, the variance is $50(0.02)(0.98)(10{,}000)^2=98{,}000{,}000$ and the standard deviation is about $9{,}899.49$. The binomial factor $(1-q)$ reduces variance relative to a Poisson approximation $nqc^2$; the reduction is important when $q$ is not small.

## Expected loss for two heterogeneous risk classes

For heterogeneous portfolios with two classes, expected losses simply add across classes because expectation is linear even when claim amounts or probabilities differ. If class 1 has $n_1=100$ policies with claim probability $q_1=0.01$ and fixed claim $c_1=5{,}000$, its expected loss is $100(0.01)(5{,}000)=5{,}000$. If class 2 has $n_2=50$ policies with $q_2=0.04$ and $c_2=2{,}000$, its expected loss is $50(0.04)(2{,}000)=4{,}000$. The total expected aggregate loss is $9{,}000$, and the class contributions can be added without independence across classes for the mean; independence is needed for variance additivity.

## Definition and notation

In the individual risk model, a fixed portfolio of $n$ policies has aggregate loss $S=\sum_{i=1}^n c_i I_i$, where $I_i\in\{0,1\}$ is the claim indicator for policy $i$ with $\Pr(I_i=1)=q_i$ and $c_i$ is the claim amount. If policies are independent and homogeneous with claim probability $q$ and fixed claim $c$, then $\mathrm{E}[S]=ncq$ and $\operatorname{Var}(S)=nq(1-q)c^2$. For heterogeneous policy groups, $\mathrm{E}[S]=\sum_i n_iq_ic_i$ by linearity, and variance requires the covariance structure between policies; independence makes variances add.

## Assumptions and scope

- The set of policies is fixed at the start of the period, so there is no random number of policies as in the collective risk model.
- Each policy produces at most one claim in the period, with claim indicator $I_i$ Bernoulli with probability $q_i$.
- Claim amounts $c_i$ are fixed and deterministic unless a separate severity distribution is specified.
- Independence across policies is required for variance additivity; expectation linearity alone does not require independence.

## Derivation

For a homogeneous portfolio write $S=c\sum_{i=1}^n I_i$. Since $I_i$ is Bernoulli with mean $q$ and variance $q(1-q)$, linearity of expectation gives $\mathrm{E}[S]=c(nq)=ncq$. Independence makes the indicators uncorrelated, so $\operatorname{Var}(S)=c^2\sum_{i=1}^n\operatorname{Var}(I_i)=nc^2q(1-q)$. For two classes with counts $n_1,n_2$, probabilities $q_1,q_2$ and fixed claims $c_1,c_2$, expected aggregate loss is $\mathrm{E}[S]=n_1q_1c_1+n_2q_2c_2$; if the two classes are also independent, variances add as $n_1q_1(1-q_1)c_1^2+n_2q_2(1-q_2)c_2^2$.

## Worked example

Take a homogeneous portfolio with $n=50$, $q=0.02$ and $c=10{,}000$. Expected aggregate loss is $50(0.02)(10{,}000)=10{,}000$. Variance is $50(0.02)(0.98)(10{,}000)^2=98{,}000{,}000$, giving standard deviation $\sqrt{98{,}000{,}000}=9{,}899.49$. Now split the portfolio into class 1 with $n_1=100$, $q_1=0.01$, $c_1=5{,}000$ and class 2 with $n_2=50$, $q_2=0.04$, $c_2=2{,}000$. Class expected losses are $5{,}000$ and $4{,}000$, so total expected loss is $9{,}000$. As a check, if all 150 policies had the same expected loss per policy, the heterogeneous total still follows linearity of expectation.

## Counterexample

The individual risk model breaks if policies are positively correlated, as when all policies in a region are exposed to the same earthquake. Suppose 100 policies each have claim probability 0.01 and claim $10{,}000$, but claims occur all together with probability 0.01 and none otherwise. Then expected loss is still $100(0.01)(10{,}000)=10{,}000$, matching the independent formula, but the variance is $(0.01)(0.99)(100\cdot10{,}000)^2=980{,}100{,}000{,}000$, vastly larger than the independent variance $100(0.01)(0.99)(10^8)=9{,}900{,}000$. Independence is essential for the variance formula, and ignoring correlation can dramatically understate capital.

## Common mistake

A common error is to use Poisson variance $nc^2q$ instead of the binomial $nc^2q(1-q)$ for a fixed portfolio. The two differ by the factor $(1-q)$, which matters for large $q$; for $q=0.2$ the Poisson variance overstates by 25 percent. Another mistake is to assume claim counts are independent across years or policies without checking common exposures. Finally, when claim severities are random rather than fixed, the variance also includes severity variance: $\operatorname{Var}(S)=nq\operatorname{Var}(X)+nq(1-q)(\mathrm{E}[X])^2$, not just binomial count variance.

## Related concepts

This lesson builds on Claim frequency and severity distributions and Variance. It supports later risk aggregation and capital applications in the domain.
