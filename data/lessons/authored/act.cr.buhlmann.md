# Buhlmann linear empirical Bayes credibility

Buhlmann credibility is the linear empirical Bayes method for estimating a risk's mean when the risk parameter is random across a collective. It chooses the credibility weight to minimize expected squared error among linear combinations of the collective mean and the risk's sample mean. The weight depends only on the number of observations and the structural parameter $k$, the ratio of expected process variance to variance of hypothetical means.

## Buhlmann credibility factor

Let $\Theta$ index risks in a collective, with risk mean $\mu(\Theta)=\mathrm{E}[X\mid\Theta]$ and process variance $v(\Theta)=\operatorname{Var}(X\mid\Theta)$. Define the expected process variance $\mathrm{EPV}=\mathrm{E}[v(\Theta)]$ and the variance of hypothetical means $\mathrm{VHM}=\operatorname{Var}(\mu(\Theta))$. The Buhlmann structural parameter is $k=\mathrm{EPV}/\mathrm{VHM}$. Given $n$ independent observations on a risk with sample mean $\bar X$, the credibility factor is $Z=n/(n+k)$ and the credibility premium is $Z\bar X+(1-Z)\mu$, where $\mu=\mathrm{E}[\mu(\Theta)]$ is the collective mean. With $n=5$ and $k=10$, $Z=5/15=0.333333$.

## Buhlmann credibility premium

For $n=10$, $k=5$, observed mean $\bar X=1{,}200$ and collective mean $\mu=1{,}000$, the credibility factor is $Z=10/15=0.666667$. The credibility premium is $0.666667(1{,}200)+0.333333(1{,}000)=800+333.33=1{,}133.33$. The estimate lies between the collective mean and the observed mean because $0<Z<1$; larger $n$ or smaller $k$ pushes $Z$ toward one and gives more weight to the risk's own experience.

## Structural parameters EPV and VHM

The structural parameters can be estimated from data, but once $\mathrm{EPV}$ and $\mathrm{VHM}$ are given the formula is direct. With $\mathrm{EPV}=500$ and $\mathrm{VHM}=250$, $k=500/250=2$. A small $k$ relative to $n$ means risks differ substantially in their underlying means relative to within-risk noise, so experience earns credibility quickly. Conversely, large $\mathrm{EPV}$ or small $\mathrm{VHM}$ produces a large $k$, requiring many observations before the risk's sample mean dominates the collective mean.

## Definition and notation

In the Buhlmann credibility model, observations on a risk are independent and identically distributed conditional on a risk parameter $\Theta$. Let $\mu(\Theta)=\mathrm{E}[X\mid\Theta]$, $v(\Theta)=\operatorname{Var}(X\mid\Theta)$, $\mu=\mathrm{E}[\mu(\Theta)]$, $\mathrm{EPV}=\mathrm{E}[v(\Theta)]$ and $\mathrm{VHM}=\operatorname{Var}(\mu(\Theta))$. The structural parameter is $k=\mathrm{EPV}/\mathrm{VHM}$ when $\mathrm{VHM}>0$, and the credibility factor for $n$ observations is $Z=n/(n+k)$. The Buhlmann credibility estimate is $Z\bar X+(1-Z)\mu$. The model requires finite second moments and positive $\mathrm{VHM}$ for a finite $k$.

## Assumptions and scope

- Conditional on the risk parameter $\Theta$, observations $X_1,\dots,X_n$ are independent and identically distributed with finite conditional mean and variance.
- Risk parameters vary across the collective with finite variance $\mathrm{VHM}>0$, and a collective mean $\mu$ is available for borrowing.
- The estimator is restricted to linear combinations of the collective mean and sample mean; Buhlmann credibility is not the exact Bayesian posterior mean unless the posterior mean happens to be linear.
- Observations are equally weighted and have the same exposure, so the sample mean is the natural summary; exposure weighting is the Buhlmann-Straub extension.

## Derivation

Consider an estimator of the form $Z\bar X+(1-Z)\mu$ and minimize its expected squared error over $Z$. Conditional on $\Theta$, $\bar X$ has mean $\mu(\Theta)$ and variance $v(\Theta)/n$. The mean squared error is $\mathrm{E}[(Z(\bar X-\mu(\Theta))+(Z-1)(\mu(\Theta)-\mu))^2]$. Cross terms vanish in expectation because $\mathrm{E}[\bar X-\mu(\Theta)\mid\Theta]=0$ and $\mathrm{E}[\mu(\Theta)-\mu]=0$. Hence the objective is $Z^2\mathrm{EPV}/n+(1-Z)^2\mathrm{VHM}$. Differentiating with respect to $Z$ and setting the derivative to zero gives $2Z\mathrm{EPV}/n-2(1-Z)\mathrm{VHM}=0$, so $Z(\mathrm{EPV}/n+\mathrm{VHM})=\mathrm{VHM}$ and $Z=\mathrm{VHM}/(\mathrm{VHM}+\mathrm{EPV}/n)=n/(n+\mathrm{EPV}/\mathrm{VHM})=n/(n+k)$.

## Worked example

Take $n=10$, $k=5$, observed mean $\bar X=1{,}200$ and collective mean $\mu=1{,}000$. The credibility factor is $Z=10/(10+5)=10/15=0.666667$. The credibility premium is $Z\bar X+(1-Z)\mu=0.666667(1{,}200)+0.333333(1{,}000)=800+333.33=1{,}133.33$. For $n=5$ and $k=10$, $Z=5/15=0.333333$. If $\mathrm{EPV}=500$ and $\mathrm{VHM}=250$, then $k=500/250=2$, so with $n=10$ the credibility factor rises to $Z=10/12=0.833333$. Doubling the exposure doubles the numerator of $Z$ while $k$ stays fixed, increasing credibility without bound toward one.

## Counterexample

If $\mathrm{VHM}=0$, all risks have the same true mean and $k$ is infinite; then $Z=n/(n+k)=0$ for every finite $n$, so the risk's own experience receives no credibility and the collective mean is optimal. This is not a failure of the formula but a boundary case showing that zero heterogeneity eliminates the value of individual data. Another failure is using Buhlmann credibility when observations within a risk are correlated: the derivation assumes conditional independence, so positive serial correlation makes the effective sample size smaller than $n$ and $Z=n/(n+k)$ overstates credibility. Finally, if the collective mean is misestimated or risks are not exchangeable, shrinkage toward that mean biases estimates.

## Common mistake

A common error is to place $k$ in the numerator, writing $Z=k/(n+k)$ or $Z=n/(n+k)$ with $k$ inverted. If $\mathrm{EPV}$ is large relative to $\mathrm{VHM}$, credibility should be low, so $k=\mathrm{EPV}/\mathrm{VHM}$ belongs in the denominator with $n$ in the numerator. Another mistake is to use $k=\mathrm{VHM}/\mathrm{EPV}$; for $\mathrm{EPV}=500$ and $\mathrm{VHM}=250$ the correct $k$ is 2, not 0.5. Learners also confuse the credibility estimate with the posterior variance or standard deviation; $Z$ is a weight on the mean, not a variance reduction percentage.

## Related concepts

This lesson builds on Exact Bayesian credibility and conjugate priors and Variance. It provides the foundation for Buhlmann-Straub exposure-weighted credibility.
