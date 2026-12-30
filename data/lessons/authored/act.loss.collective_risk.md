# Collective risk model and compound distributions

The collective risk model lets the number of claims be random and independent of claim severities. Aggregate loss is a compound distribution $S=X_1+\dots+X_N$, where $N$ is a frequency random variable and the $X_i$ are independent severities. Unlike the individual risk model, the number of policies or opportunities is not fixed. The model is the standard framework for aggregate claims in property and casualty insurance.

## Compound aggregate variance from frequency and severity moments

Let $S=\sum_{i=1}^N X_i$ with $N$ independent of the severities $X_i$, which are identically distributed with mean $\mu_X$ and variance $\sigma_X^2$. Conditioning on $N$ gives $\mathrm{E}[S]=\mathrm{E}[N]\mu_X$. The law of total variance gives $\operatorname{Var}(S)=\mathrm{E}[N]\sigma_X^2+\operatorname{Var}(N)\mu_X^2$. If $\mathrm{E}[N]=m_N$, $\operatorname{Var}(N)=v_N$, $\mathrm{E}[X]=m_X$ and $\operatorname{Var}(X)=v_X$, the variance is $m_N v_X+v_N m_X^2$. With $m_N=5$, $v_N=8$, $m_X=2{,}000$ and $v_X=500{,}000$, the variance is $5(500{,}000)+8(4{,}000{,}000)=34{,}500{,}000$.

## Compound Poisson-gamma aggregate variance

For compound Poisson frequency $N\sim\text{Poisson}(\lambda)$ and gamma severity with shape $\alpha$ and scale $\theta$, $\mathrm{E}[N]=\operatorname{Var}(N)=\lambda$. The gamma severity has mean $\alpha\theta$ and variance $\alpha\theta^2$, so its second moment is $\mathrm{E}[X^2]=\alpha\theta^2+(\alpha\theta)^2=\alpha(\alpha+1)\theta^2$. The compound Poisson variance simplifies to $\operatorname{Var}(S)=\lambda\mathrm{E}[X^2]=\lambda\alpha(\alpha+1)\theta^2$. With $\lambda=3$, $\alpha=2$ and $\theta=500$, the variance is $3(2)(3)(250{,}000)=4{,}500{,}000$.

## Probability of zero aggregate claims under Poisson frequency

The probability of no aggregate claims equals the probability that the claim count is zero when every severity is strictly positive, so $\Pr(S=0)=\Pr(N=0)$. For Poisson frequency with mean $\lambda$, this is $e^{-\lambda}$; for a portfolio of $n$ independent Poisson-insured units each with mean $\lambda$, total frequency is Poisson with mean $n\lambda$ and $\Pr(S=0)=e^{-n\lambda}$. With $n=20$ units and $\lambda=0.02$, $\Pr(S=0)=e^{-0.4}=0.670320$. This probability is useful for zero-claim discounts, reserves and aggregate stop-loss layers.

## Definition and notation

In the collective risk model, aggregate loss is $S=\sum_{i=1}^N X_i$ where $N$ is a nonnegative integer-valued frequency random variable independent of the i.i.d. severities $X_i$. If $\mathrm{E}[N]=m_N$, $\operatorname{Var}(N)=v_N$, $\mathrm{E}[X]=m_X$ and $\operatorname{Var}(X)=v_X$, then $\mathrm{E}[S]=m_Nm_X$ and $\operatorname{Var}(S)=m_Nv_X+v_Nm_X^2$. For $N\sim\text{Poisson}(\lambda)$, $\mathrm{E}[S]=\lambda m_X$ and $\operatorname{Var}(S)=\lambda\mathrm{E}[X^2]$. For nonnegative severities with no mass at zero, $\Pr(S=0)=\Pr(N=0)$.

## Assumptions and scope

- The claim count $N$ is independent of the individual claim severities $X_i$, and conditional on $N$ the severities are i.i.d.
- Frequency $N$ is a nonnegative integer random variable with finite mean and variance, and severities have finite first and second moments when variance is used.
- The aggregate loss sums individual claim amounts without a per-claim limit unless a truncated severity variable is used.
- Severities are nonnegative, so $S=0$ occurs exactly when $N=0$; zero severity claims could change the zero probability.

## Derivation

Using iterated expectation, $\mathrm{E}[S]=\mathrm{E}[\mathrm{E}[S\mid N]]=\mathrm{E}[N\mu_X]=\mu_X\mathrm{E}[N]$. For variance, condition on $N$: $\operatorname{Var}(S\mid N)=N\sigma_X^2$ and $\mathrm{E}[S\mid N]=N\mu_X$. The law of total variance gives $\operatorname{Var}(S)=\mathrm{E}[N\sigma_X^2]+\operatorname{Var}(N\mu_X)=\sigma_X^2\mathrm{E}[N]+\mu_X^2\operatorname{Var}(N)$. For Poisson frequency, $\mathrm{E}[N]=\operatorname{Var}(N)=\lambda$, so $\operatorname{Var}(S)=\lambda(\sigma_X^2+\mu_X^2)=\lambda\mathrm{E}[X^2]$. If severities are gamma with mean $\alpha\theta$ and variance $\alpha\theta^2$, then $\mathrm{E}[X^2]=\alpha\theta^2+\alpha^2\theta^2=\alpha(\alpha+1)\theta^2$. When severities are strictly positive, $S=0$ requires $N=0$, so the probabilities equal.

## Worked example

Consider a collective risk model with frequency mean $m_N=5$, frequency variance $v_N=8$, severity mean $m_X=2{,}000$ and severity variance $v_X=500{,}000$. Expected aggregate loss is $5(2{,}000)=10{,}000$. Variance is $m_Nv_X+v_Nm_X^2=5(500{,}000)+8(4{,}000{,}000)=2{,}500{,}000+32{,}000{,}000=34{,}500{,}000$. For a compound Poisson model with $\lambda=3$, gamma severity shape $\alpha=2$ and scale $\theta=500$, the variance is $3(2)(3)(250{,}000)=4{,}500{,}000$. For $n=20$ independent Poisson units with $\lambda=0.02$ each, the total rate is 0.40, so $\Pr(S=0)=e^{-0.40}=0.670320$.

## Counterexample

If claim frequency and severity are dependent, conditioning on $N$ no longer gives $\mathrm{E}[S\mid N]=N\mu_X$ with constant $\mu_X$. Suppose claims are more frequent in catastrophe years and also larger; then $N$ and $X_i$ are positively associated, and the formula $\mathrm{E}[S]=\mathrm{E}[N]\mu_X$ understates expected loss. Another failure is applying the compound Poisson variance formula to an overdispersed frequency such as negative binomial without replacing $\lambda$ by the frequency variance. For negative binomial with mean $\lambda$, variance exceeds $\lambda$, so $\operatorname{Var}(S)$ includes an extra $\operatorname{Var}(N)\mu_X^2$ term.

## Common mistake

A common mistake is to confuse the collective model variance with the fixed-portfolio individual risk variance, omitting the frequency variance term $\operatorname{Var}(N)\mu_X^2$. Another error is to use $\mathrm{E}[N]\mathrm{E}[X^2]$ as variance for arbitrary frequency; that expression equals variance only when $\mathrm{E}[N]=\operatorname{Var}(N)$, as in the Poisson case. Finally, assuming $\Pr(S=0)=e^{-\mathrm{E}[N]}$ for any frequency is wrong: it is the Poisson zero probability, while for binomial frequency $\Pr(S=0)=(1-q)^n$ and for negative binomial it is $(1+\theta)^{-\alpha}$.

## Related concepts

This lesson builds on Claim frequency and severity distributions and The law of total expectation. It provides the foundation for Compound Poisson additivity and thinning, Limited fluctuation classical credibility and Value-at-Risk quantile capital measure.
