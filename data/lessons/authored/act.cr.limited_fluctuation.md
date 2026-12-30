# Limited fluctuation classical credibility

Limited fluctuation credibility is the classical actuarial method for deciding how much weight to give a risk's own experience relative to a collective manual rate. It sets a full credibility standard so that the observed aggregate loss falls within a tolerance of its expected value with a chosen probability. When experience is insufficient for full credibility, a square-root partial credibility factor blends the observed and prior estimates.

## Full credibility exposure standard

Let $X$ be aggregate loss with mean $\mu$ and standard deviation $\sigma$. With $n$ independent exposure units, the observed mean $\bar X$ has mean $\mu$ and variance $\sigma^2/n$. Requiring $\Pr(|\bar X-\mu|\le k\mu)=p$ brings in the standard normal quantile $z$, giving $z\sigma/\sqrt n\le k\mu$. Solving for $n$ gives the full credibility standard $n_F=(z/k)^2(\sigma/\mu)^2=(z/k)^2\mathrm{cv}^2$, where $\mathrm{cv}=\sigma/\mu$ is the coefficient of variation and $k$ is the relative tolerance. With $\mathrm{cv}=1.0$, $k=0.05$ and $z=1.96$ for 95 percent confidence, $n_F=(1.96/0.05)^2(1.0)^2=1536.64$.

## Square-root partial credibility factor

Partial credibility assigns a factor $Z=\sqrt{n/n_F}$ when actual exposure $n$ is below $n_F$, and $Z=1$ when $n\ge n_F$. The square root reflects that the standard deviation of the observed mean decreases only as $1/\sqrt n$; giving $Z$ proportional to $n/n_F$ would either underweight or overweight small samples. With $n=384$, $\mathrm{cv}=0.8$, $k=0.05$ and $z=1.96$, the full standard is $n_F=(39.2)^2(0.64)=983.45$, so $Z=\sqrt{384/983.45}=\sqrt{0.39046}=0.624870$. The value lies between zero and one, as required for a credibility weight.

## Credibility-weighted claim estimate

The credibility-weighted estimate combines the observed risk mean and the collective prior mean: $\hat\mu=Z\bar X+(1-Z)\mu_0$. With $Z=0.6$, observed mean $\bar X=1{,}200$ and prior mean $\mu_0=1{,}000$, the weighted estimate is $0.6(1{,}200)+0.4(1{,}000)=720+400=1{,}120$. The larger $Z$ is, the closer the estimate stays to the risk's own experience; as $n$ grows relative to $n_F$, $Z$ approaches one and the prior is eventually ignored.

## Definition and notation

Limited fluctuation credibility defines the full credibility exposure standard $n_F=(z/k)^2(\sigma/\mu)^2=(z/k)^2\mathrm{cv}^2$, where $k>0$ is the relative tolerance, $z$ is the standard normal quantile matching the desired probability, and $\mathrm{cv}=\sigma/\mu$ is the coefficient of variation with $\mu>0$. The partial credibility factor is $Z=\min(1,\sqrt{n/n_F})$ for exposure $n>0$. The credibility estimate of the mean is $Z\bar X+(1-Z)\mu_0$. All formulas require positive mean and exposure, finite variance, and normal approximation for the probability statement.

## Assumptions and scope

- The underlying risk has finite mean $\mu>0$ and finite variance $\sigma^2$, and exposures have approximately normal sample means for the probability calculation.
- The tolerance $k$ is expressed as a fraction of the mean, not as an amount in currency units, and the confidence quantile $z$ matches the intended probability.
- Exposure units are independent and identically distributed, and the collective prior mean $\mu_0$ is known or estimated from a larger pool.
- Partial credibility uses the square-root rule and caps $Z$ at one so the risk estimate never receives more than full credibility weight.

## Derivation

The observed sample mean $\bar X$ of $n$ independent exposure units has mean $\mu$ and standard deviation $\sigma/\sqrt n$. By the central limit theorem, $(\bar X-\mu)/(\sigma/\sqrt n)$ is approximately standard normal. The condition $\Pr(|\bar X-\mu|\le k\mu)=p$ requires the half-width $z\sigma/\sqrt n$ to be at most $k\mu$, so $z\sigma/\sqrt n\le k\mu$. Squaring and rearranging gives $n\ge(z/k)^2(\sigma/\mu)^2=n_F$. For partial credibility, requiring the credibility-weighted estimate's error variance to be proportional to remaining uncertainty yields $Z=\sqrt{n/n_F}$ when $n<n_F$; larger exposure increases $Z$ without exceeding one. The weighted estimate is the convex combination $Z\bar X+(1-Z)\mu_0$.

## Worked example

Aggregate loss has coefficient of variation $\mathrm{cv}=1.0$. For $k=0.05$ and $z=1.96$ (95 percent confidence), the full credibility standard is $n_F=(1.96/0.05)^2(1.0)^2=39.2^2=1536.64$ exposures. Now take a risk with $n=384$ exposures, $\mathrm{cv}=0.8$, $k=0.05$ and $z=1.96$. Then $n_F=(39.2)^2(0.8)^2=1536.64(0.64)=983.45$, and $Z=\sqrt{384/983.45}=0.624870$. If the observed mean is $\bar X=1{,}200$ and the prior mean is $1{,}000$, the credibility estimate is $0.624870(1{,}200)+0.375130(1{,}000)=749.84+375.13=1{,}124.97$. With a rounded $Z=0.6$ the estimate would be $1{,}120$.

## Counterexample

Limited fluctuation credibility relies on a normal approximation and can fail badly for heavy-tailed losses or small samples. If severity is Pareto with infinite variance, $\sigma$ is infinite, so $n_F$ is infinite and no finite exposure earns full credibility under the formula even though a finite-mean estimate exists. Another failure is using a one-sided quantile for a two-sided tolerance statement without adjusting $z$; for a 90 percent two-sided interval one needs $z_{0.95}=1.645$, not $z_{0.90}=1.282$. Finally, treating the credibility factor as a probability or as an estimate of correlation is incorrect: it is a weight chosen by a variance criterion, and it does not by itself produce a Bayesian posterior mean.

## Common mistake

A common mistake is to write $Z=n/n_F$ instead of $\sqrt{n/n_F}$; that overstates the influence of small samples and contradicts the square-root rate of standard error reduction. Another error is to enter tolerance $k$ as a percentage number such as 5 rather than as a fraction 0.05, which inflates $n_F$ by a factor of $10{,}000$. Learners also confuse the two-sided quantile $z=1.96$ for 95 percent confidence with the one-sided $z=1.645$, and they sometimes apply the formula with $Z>1$ instead of capping at full credibility.

## Related concepts

This lesson builds on Collective risk model and compound distributions and The central limit theorem by characteristic functions. It provides the foundation for Exact Bayesian credibility and conjugate priors.
