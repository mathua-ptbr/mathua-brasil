# Compound Poisson additivity and thinning

The compound Poisson model is the workhorse of short-term aggregate claims: claim arrivals follow a Poisson process and claim sizes are i.i.d. and independent of arrivals. Two structural properties make it especially tractable: the sum of independent compound Poisson variables remains compound Poisson, and thinning a compound Poisson process by a random classification produces independent compound Poisson components. These properties underpin risk aggregation, segmentation and Panjer recursion.

## Expected aggregate loss for a sum of compound Poisson models

Let $S_1$ and $S_2$ be independent compound Poisson aggregate losses with rates $\lambda_1,\lambda_2$ and severity distributions $F_1,F_2$. Then $S=S_1+S_2$ is compound Poisson with rate $\lambda=\lambda_1+\lambda_2$ and severity distribution $F$ equal to the mixture $(\lambda_1/\lambda)F_1+(\lambda_2/\lambda)F_2$. The expected aggregate loss is $\mathrm{E}[S]=\lambda_1\mu_1+\lambda_2\mu_2$, where $\mu_j$ is the mean severity in component $j$. With $\lambda_1=2$, $\mu_1=1{,}000$, $\lambda_2=3$ and $\mu_2=1{,}500$, the combined expected loss is $2{,}000+4{,}500=6{,}500$.

## Variance of a sum of compound Poisson models

Variance also adds across independent components. For a compound Poisson component with severity distribution having second moment $m_{2,j}=\mathrm{E}[X_j^2]$, its variance is $\lambda_j m_{2,j}$. Hence the combined variance is $\operatorname{Var}(S)=\lambda_1 m_{2,1}+\lambda_2 m_{2,2}$. For exponential severities with means $\theta_1,\theta_2$, $m_{2,j}=2\theta_j^2$, so variance is $2\lambda_1\theta_1^2+2\lambda_2\theta_2^2$. With $\lambda_1=2$, $\theta_1=1{,}000$, $\lambda_2=3$ and $\theta_2=1{,}500$, the variance is $2(2)(10^6)+2(3)(2.25\times10^6)=4{,}000{,}000+13{,}500{,}000=17{,}500{,}000$.

## Thinned compound Poisson severity rate and aggregate mean

Thinning classifies each claim independently as type A with probability $p$ and type B with probability $1-p$. If the original process has rate $\lambda$ and severity distribution $F$, then the type A claims form a compound Poisson process with rate $\lambda_A=\lambda p$ and the same severity distribution for type A claims, and similarly $\lambda_B=\lambda(1-p)$, independently of each other. The expected aggregate loss of type A claims is $\lambda_A\mu=\lambda p\mu$. With $\lambda=10$, $p=0.30$ and $\mu=2{,}000$, the type A expected loss is $10(0.30)(2{,}000)=6{,}000$.

## Definition and notation

A compound Poisson aggregate loss has $S=\sum_{i=1}^N X_i$ where $N\sim\text{Poisson}(\lambda)$, the $X_i$ are i.i.d. with severity distribution $F$, and $N$ is independent of the $X_i$. If $S_1,S_2$ are independent compound Poisson with parameters $(\lambda_1,F_1)$ and $(\lambda_2,F_2)$, then $S_1+S_2$ is compound Poisson with rate $\lambda_1+\lambda_2$ and severity mixture $(\lambda_1/\lambda)F_1+(\lambda_2/\lambda)F_2$. Under independent thinning with classification probability $p$, the type A process has rate $\lambda p$ and severity distribution $F_A$ matching the conditional severity of type A claims. All sums and mixtures require positive rates or case-by-case limiting interpretation.

## Assumptions and scope

- Claim arrivals follow a Poisson process with constant rate $\lambda$, so counts in disjoint intervals are independent Poisson and claim sizes are independent of arrival times.
- Severities are i.i.d. and independent of the claim count; they have finite first and second moments when means and variances are computed.
- Thinning classifications are independent across claims and independent of claim sizes and arrival times.
- The sum of compound Poisson processes requires independence between the component processes.

## Derivation

For the mean and variance, condition on the Poisson count: $\mathrm{E}[S]=\lambda\mu$ and $\operatorname{Var}(S)=\lambda\mathrm{E}[X^2]$ because $\mathrm{E}[N]=\operatorname{Var}(N)=\lambda$. For additivity of means, linearity of expectation directly gives $\mathrm{E}[S_1+S_2]=\lambda_1\mu_1+\lambda_2\mu_2$. For sums, the pooled point process is Poisson with rate $\lambda_1+\lambda_2$; the probability that the next claim belongs to component 1 is $\lambda_1/(\lambda_1+\lambda_2)$, giving the mixture severity distribution. For thinning, each arrival is independently labelled A with probability $p$; by the thinning property of Poisson processes, type A arrivals form a Poisson process with rate $\lambda p$, and their claim sizes retain the original conditional severity distribution.

## Worked example

Take two independent compound Poisson models: component 1 has rate $\lambda_1=2$ and exponential severity mean $\theta_1=1{,}000$; component 2 has rate $\lambda_2=3$ and exponential severity mean $\theta_2=1{,}500$. Combined expected loss is $2(1{,}000)+3(1{,}500)=2{,}000+4{,}500=6{,}500$. Combined variance is $2(2)(1{,}000)^2+2(3)(1{,}500)^2=4{,}000{,}000+13{,}500{,}000=17{,}500{,}000$, giving standard deviation about $4{,}183.30$. For thinning with $\lambda=10$, $p=0.30$ and $\mu=2{,}000$, the type A rate is 3 and its expected aggregate loss is $3(2{,}000)=6{,}000$. The type B part has rate 7 and expected loss $14{,}000$.

## Counterexample

Additivity of compound Poisson models fails when the component processes are dependent, for example when the same storm generates claims in two lines of business. If $S_1$ and $S_2$ are positively correlated, the variance of $S_1+S_2$ includes a positive covariance term $2\operatorname{Cov}(S_1,S_2)$ that the independent sum formula omits. Another failure is applying the mixture severity formula without checking rates: if both rates are zero the mixture is undefined, and if one component has rate zero its weight is zero so it contributes nothing. Finally, thinning assumes classification independent of claim size; if type A claims are systematically larger than type B claims, the type A process does not retain the original severity distribution and its expected loss is not $\lambda p\mu$.

## Common mistake

A common error is to add variances without adding rates, or to mix up the component weights in the severity mixture. The combined process rate is $\lambda_1+\lambda_2$, not the average of rates, and the mixture weight on $F_1$ is $\lambda_1/(\lambda_1+\lambda_2)$. Another mistake is to use the original rate $\lambda$ for a thinned component, overstating its expected loss by a factor of $p$. In the variance of a sum, learners sometimes include the mean-squared term twice or forget that for compound Poisson the variance already equals rate times second moment, not rate times variance.

## Related concepts

This lesson builds on Collective risk model and compound distributions. It provides the foundation for Poisson-gamma mixing and compound negative binomial, Quota-share and excess-of-loss reinsurance and Cramer-Lundberg classical surplus process.
