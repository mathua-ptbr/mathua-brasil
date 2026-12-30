# Exact Bayesian credibility and conjugate priors

Bayesian credibility updates a prior distribution on a risk parameter with observed data to produce a posterior distribution. For conjugate families such as Poisson-gamma and binomial-beta, the posterior has the same form as the prior with updated parameters, and the posterior mean is a credibility-weighted average of the prior mean and the observed mean. Exact Bayesian credibility provides the theoretical benchmark against which linear credibility methods are compared.

## Poisson-gamma posterior mean

Suppose claim frequency $\Lambda$ has a prior Gamma distribution with shape $\alpha$ and rate $\beta$, so the prior mean is $\alpha/\beta$. Conditional on $\Lambda=\lambda$, the number of claims $X$ over exposure $E$ years is Poisson with mean $\lambda E$ (or if $E=1$ and several years observed, mean $\lambda E$ with Poisson likelihood proportional to $\lambda^Xe^{-\lambda E}$). Multiplying the gamma prior density by the Poisson likelihood produces a posterior that is Gamma with shape $\alpha+X$ and rate $\beta+E$. The posterior mean is $\mathrm{E}[\Lambda\mid X,E]=(\alpha+X)/(\beta+E)$. With $\alpha=2$, $\beta=5$, $X=10$ and $E=3$, the posterior mean is $(2+10)/(5+3)=12/8=1.5$ claims per year.

## Posterior standard deviation of claim frequency

The posterior variance of a Gamma($\alpha'$, rate $\beta'$) distribution is $\alpha'/(\beta')^2$, so with $\alpha'=\alpha+X$ and $\beta'=\beta+E$ the posterior standard deviation is $\sqrt{\alpha+X}/(\beta+E)$. With $\alpha=2$, $\beta=5$, $X=10$ and $E=3$, this is $\sqrt{12}/8=3.464102/8=0.433013$. The posterior mean can also be written as $Z(X/E)+(1-Z)(\alpha/\beta)$ with credibility weight $Z=E/(\beta+E)$; here the weight is $3/8=0.375$, the observed frequency is $10/3=3.3333$, the prior mean is 0.4, and $0.375(3.3333)+0.625(0.4)=1.5$.

## Binomial-beta posterior mean

For a binomial likelihood, suppose a claim probability $\theta$ has a Beta($a,b$) prior with mean $a/(a+b)$. Observing $X$ claims in $n$ independent trials gives posterior Beta($a+X,b+n-X$), with posterior mean $\mathrm{E}[\theta\mid X,n]=(a+X)/(a+b+n)$. With $a=2$, $b=3$, $n=10$ and $X=4$, the posterior mean is $(2+4)/(2+3+10)=6/15=0.4$. This is again a credibility-weighted average: weight $Z=n/(a+b+n)=10/15=0.6667$ on the observed proportion $X/n=0.4$ and $1-Z=0.3333$ on the prior mean $2/5=0.4$, which happen to coincide here.

## Definition and notation

In exact Bayesian credibility, a prior density $\pi(\theta)$ is combined with a likelihood $L(\theta\mid\text{data})$ to form the posterior density $\pi(\theta\mid\text{data})\propto\pi(\theta)L(\theta\mid\text{data})$. For a Gamma($\alpha$, rate $\beta$) prior on a Poisson rate and $X$ claims observed over exposure $E$, the posterior is Gamma($\alpha+X,\beta+E$) with mean $(\alpha+X)/(\beta+E)$ and standard deviation $\sqrt{\alpha+X}/(\beta+E)$. For a Beta($a,b$) prior on a binomial probability and $X$ claims in $n$ trials, the posterior is Beta($a+X,b+n-X$) with mean $(a+X)/(a+b+n)$. All parameters must be positive and exposure or trial count positive for updating.

## Assumptions and scope

- The data are generated conditionally from a Poisson likelihood with rate exposure $E$ or a binomial likelihood with $n$ independent trials, and observations are independent conditional on the parameter.
- The prior belongs to a conjugate family (Gamma for Poisson rate, Beta for binomial probability) so the posterior remains in that family with updated parameters.
- The Gamma prior is parameterized by shape and rate; using a scale parameter changes the update to reciprocal scale and must be handled consistently.
- The posterior summaries assume the full likelihood is summarized by the sufficient statistics $X$ and $E$ (or $X$ and $n$) and that no other covariate information is conditioned on.

## Derivation

For Poisson-gamma, the prior density is proportional to $\lambda^{\alpha-1}e^{-\beta\lambda}$ and the likelihood for $X$ claims over exposure $E$ is proportional to $\lambda^Xe^{-\lambda E}$. Multiplying gives $\lambda^{(\alpha+X)-1}e^{-(\beta+E)\lambda}$, the kernel of a Gamma($\alpha+X,\beta+E$) density, so the normalizing constant is $(\beta+E)^{\alpha+X}/\Gamma(\alpha+X)$. The mean of Gamma($\alpha',\beta'$) is $\alpha'/\beta'$ and the variance is $\alpha'/(\beta')^2$, yielding the stated mean and standard deviation. For binomial-beta, prior $\theta^{a-1}(1-\theta)^{b-1}$ times likelihood $\theta^X(1-\theta)^{n-X}$ yields $\theta^{a+X-1}(1-\theta)^{b+n-X-1}$, a Beta($a+X,b+n-X$) kernel with mean $(a+X)/(a+b+n)$.

## Worked example

Let the prior claim frequency be Gamma with shape $\alpha=2$ and rate $\beta=5$, so prior mean is $2/5=0.4$. Over exposure $E=3$ years, $X=10$ claims are observed. The Poisson-gamma posterior is Gamma with shape $2+10=12$ and rate $5+3=8$, giving posterior mean $12/8=1.5$ claims per year and posterior standard deviation $\sqrt{12}/8=0.433013$. As a weighted-average check, the credibility weight is $E/(\beta+E)=3/8=0.375$, the observed frequency is $10/3=3.3333$, and $0.375(3.3333)+0.625(0.4)=1.5$. For binomial-beta with prior Beta(2,3), $n=10$ trials and $X=4$ claims, the posterior mean is $(2+4)/(2+3+10)=6/15=0.4$.

## Counterexample

If the data are overdispersed relative to the assumed Poisson or binomial likelihood, conjugate updating understates posterior uncertainty. For example, if claims arrive in clusters so that conditional variance exceeds the Poisson mean, the Gamma-Poisson model fits poorly and the posterior standard deviation $\sqrt{\alpha+X}/(\beta+E)$ is too small. Another failure is mixing rate and scale parameterizations: a Gamma prior stated with scale $\theta$ has mean $\alpha\theta$ and variance $\alpha\theta^2$, and updating with exposure $E$ changes the scale denominator in a different way; substituting the wrong parameterization gives an incorrect posterior mean. Finally, if the exposure $E$ does not match the time units of the rate prior, the update mixes incompatible scales.

## Common mistake

A common mistake is to update only the shape parameter and leave the prior rate unchanged, giving $(\alpha+X)/\beta$ instead of $(\alpha+X)/(\beta+E)$. Exposure must increase the denominator because more exposure provides information about the rate. Another error is to average prior and observed means with equal weights or with weight $E/(\alpha+\beta+E)$ instead of $E/(\beta+E)$ for the Poisson-gamma model. In the binomial-beta model, learners often forget to include both $a+b$ and $n$ in the denominator or write $(a+X)/(a+b+X)$ instead of $(a+X)/(a+b+n)$.

## Related concepts

This lesson builds on Limited fluctuation classical credibility and Bayes' theorem with priors. It provides the foundation for Buhlmann linear empirical Bayes credibility.
