# Poisson-gamma mixing and compound negative binomial

The compound negative binomial model arises when Poisson claim frequency is mixed with a gamma-distributed random rate. The resulting negative binomial frequency has variance greater than its mean, capturing overdispersion relative to Poisson. Mixing Poisson with gamma is the conjugate Bayesian mechanism behind the negative binomial distribution, and it extends naturally to aggregate loss moments and zero-claim probabilities.

## Variance of Poisson-gamma mixed frequency

Let $\Lambda$ follow a gamma distribution with shape $\alpha>0$ and scale $\theta>0$, so $\mathrm{E}[\Lambda]=\alpha\theta$ and $\operatorname{Var}(\Lambda)=\alpha\theta^2$. Conditional on $\Lambda=\lambda$, claim count $N$ is Poisson with mean $\lambda$. By the law of total expectation, $\mathrm{E}[N]=\mathrm{E}[\Lambda]=\alpha\theta$. By the law of total variance, $\operatorname{Var}(N)=\mathrm{E}[\Lambda]+\operatorname{Var}(\Lambda)=\alpha\theta+\alpha\theta^2=\alpha\theta(1+\theta)$. With $\alpha=5$ and $\theta=0.4$, mean is 2 and variance is $5(0.4)(1.4)=2.8$, exceeding the mean by 0.8.

## Aggregate variance under compound negative binomial frequency

For aggregate loss $S=\sum_{i=1}^N X_i$ with independent severity mean $\mu$ and variance $\sigma^2$, the law of total variance uses frequency mean $m=\alpha\theta$ and frequency variance $v=\alpha\theta(1+\theta)$: $\operatorname{Var}(S)=m\sigma^2+v\mu^2=\alpha\theta\sigma^2+\alpha\theta(1+\theta)\mu^2$. With $\alpha=5$, $\theta=0.4$, $\mu=1{,}000$ and $\sigma=500$, this is $2(250{,}000)+2.8(1{,}000{,}000)=500{,}000+2{,}800{,}000=3{,}300{,}000$. The extra frequency variance term compared with compound Poisson is $\alpha\theta^2\mu^2$.

## Zero-claim probability under Poisson-gamma mixing

Zero-claim probabilities follow from averaging the Poisson zero probability over the gamma mixing distribution: $\Pr(N=0)=\mathrm{E}[e^{-\Lambda}]=(1+\theta)^{-\alpha}$ using the gamma Laplace transform. With $\alpha=3$ and $\theta=0.5$, $\Pr(N=0)=1.5^{-3}=1/3.375=0.296296$. This probability is generally larger than the Poisson value $e^{-\alpha\theta}=e^{-1.5}=0.223130$ because gamma mixing places probability on small rates of $\Lambda$, producing more zero-claim periods as well as more high-claim periods.

## Definition and notation

In the Poisson-gamma mixture, $\Lambda\sim\text{Gamma}(\alpha,\text{scale }\theta)$ with mean $\alpha\theta$ and variance $\alpha\theta^2$, and $N\mid\Lambda\sim\text{Poisson}(\Lambda)$. Then $N$ has negative binomial distribution with $\mathrm{E}[N]=\alpha\theta$ and $\operatorname{Var}(N)=\alpha\theta(1+\theta)$, and $\Pr(N=0)=(1+\theta)^{-\alpha}$. For aggregate loss $S=\sum_{i=1}^N X_i$ with independent severity mean $\mu$ and variance $\sigma^2$, $\mathrm{E}[S]=\alpha\theta\mu$ and $\operatorname{Var}(S)=\alpha\theta\sigma^2+\alpha\theta(1+\theta)\mu^2$. The parameters must satisfy $\alpha>0$ and $\theta>0$; the scale parameterization fixes the variance formulas above.

## Assumptions and scope

- The mixing variable $\Lambda$ follows a gamma distribution with positive shape $\alpha$ and scale $\theta$, and conditional on $\Lambda$ the claim count is Poisson with mean $\Lambda$.
- Given the claim count, individual severities are i.i.d. and independent of the count, with finite first and second moments when variance is computed.
- The gamma mixing distribution is the conjugate prior for a Poisson rate, which makes the negative binomial marginal distribution exact.
- Zero-claim probability equals $(1+\theta)^{-\alpha}$ under the scale parameterization; a rate parameterization changes $\theta$ to its reciprocal and must be handled consistently.

## Derivation

Condition on $\Lambda$. E[N]=E[E[N|\Lambda]]=E[\Lambda]=\alpha\theta$. The law of total variance gives Var(N)=E[Var(N|\Lambda)]+Var(E[N|\Lambda])=E[\Lambda]+\operatorname{Var}(\Lambda)=\alpha\theta+\alpha\theta^2$. For S, condition on both N and severity: E[S]=E[N]\mu=\alpha\theta\mu$, and Var(S)=E[N]\sigma^2+\operatorname{Var}(N)\mu^2=\alpha\theta\sigma^2+\alpha\theta(1+\theta)\mu^2$. For the zero probability, $\Pr(N=0\mid\Lambda)=e^{-\Lambda}$, so integrating against the Gamma density gives $\int_0^\infty e^{-\lambda}\lambda^{\alpha-1}e^{-\lambda/\theta}/(\Gamma(\alpha)\theta^\alpha)\,d\lambda=(1+\theta)^{-\alpha}$ by recognizing the normalizing constant of a Gamma($\alpha$, scale $\theta/(1+\theta)$) density.

## Worked example

Take gamma shape $\alpha=5$, scale $\theta=0.4$, severity mean $\mu=1{,}000$ and severity variance $\sigma^2=250{,}000$. The frequency mean is $\alpha\theta=5(0.4)=2$ and frequency variance is $\alpha\theta(1+\theta)=2(1.4)=2.8$. Aggregate mean is $2(1{,}000)=2{,}000$. Aggregate variance is $\alpha\theta\sigma^2+\alpha\theta(1+\theta)\mu^2=2(250{,}000)+2.8(1{,}000{,}000)=500{,}000+2{,}800{,}000=3{,}300{,}000$. For the zero-claim probability with $\alpha=3$ and $\theta=0.5$, $(1+0.5)^{-3}=1.5^{-3}=0.296296$, compared with the Poisson value $e^{-1.5}=0.223130$ at the same mean 1.5.

## Counterexample

If the mixing distribution is not gamma, the negative binomial formulas for mean, variance and zero probability do not hold. For example, if $\Lambda$ is lognormal with the same mean and variance as a gamma, the marginal count is not negative binomial and its zero probability is not $(1+\theta)^{-\alpha}$. Another failure is to use the rate and scale parameterizations interchangeably. If a gamma has rate $\beta=1/\theta$, then the variance is $\alpha/\beta^2$, and the variance formula becomes $\alpha\theta(1+\theta)$ only when $\theta$ is the scale; substituting rate for scale gives the wrong overdispersion. Finally, the formulas require a finite gamma mixing variance; using a heavy-tailed mixing distribution can make count variance infinite.

## Common mistake

A common mistake is to apply the compound Poisson variance $\lambda\mathrm{E}[X^2]$ to negative binomial frequency. That omits the frequency variance excess term $\operatorname{Var}(N)-\mathrm{E}[N]=\alpha\theta^2$, which contributes $\alpha\theta^2\mu^2$ to aggregate variance. Another error is to treat the negative binomial as a sum of independent Poisson variables with a fixed rate; the extra variance comes precisely from the random rate. Learners also confuse the zero probability $(1+\theta)^{-\alpha}$ with the Poisson $e^{-\alpha\theta}$ or use $e^{-\alpha\theta}$ for the negative binomial.

## Related concepts

This lesson builds on Compound Poisson additivity and thinning. It provides the foundation for Ab0 class and Panjer recursion for aggregate claims.
