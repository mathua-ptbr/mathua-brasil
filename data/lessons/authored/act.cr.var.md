# Value-at-Risk quantile capital measure

Value-at-Risk is a quantile-based capital measure: it is the loss threshold that will not be exceeded with a specified confidence probability. For known severity distributions it can be computed from the quantile function, and for aggregate losses it is often approximated by a normal distribution using the first two moments. VaR is intuitive and widely used in regulation, but it is not subadditive and ignores the severity of losses beyond the threshold.

## Value-at-Risk under a normal loss distribution

For a loss random variable $L$ and confidence level $\alpha\in(0,1)$, Value-at-Risk is the generalized inverse $\operatorname{VaR}_\alpha(L)=\inf\{x:\Pr(L\le x)\ge\alpha\}$. For a normal loss with mean $\mu$ and standard deviation $\sigma$, $\operatorname{VaR}_\alpha=\mu+z_\alpha\sigma$, where $z_\alpha$ is the standard normal quantile at probability $\alpha$. With $\mu=100{,}000$, $\sigma=20{,}000$ and $\alpha=0.95$ using $z=1.645$, $\operatorname{VaR}_{0.95}=100{,}000+1.645(20{,}000)=132{,}900$. For a 99 percent level with $z=2.326$, VaR is $100{,}000+46{,}520=146{,}520$.

## Value-at-Risk for exponential losses

For an exponential loss with mean $\theta$, survival is $\Pr(L>x)=e^{-x/\theta}$, so setting $e^{-x/\theta}=1-\alpha$ gives $\operatorname{VaR}_\alpha=-\theta\ln(1-\alpha)$. With $\theta=1{,}000$ and $\alpha=0.95$, $\operatorname{VaR}_{0.95}=-1{,}000\ln(0.05)=2{,}995.73$. At 99 percent confidence, $\operatorname{VaR}_{0.99}=-1{,}000\ln(0.01)=4{,}605.17$, showing how VaR increases with confidence level but remains a single point of the loss distribution rather than an expectation over the tail.

## Normal approximation for compound Poisson VaR

For aggregate loss $S$ in a compound Poisson model with rate $\lambda$ and exponential severity mean $\theta$, the mean is $\lambda\theta$ and variance is $2\lambda\theta^2$. A normal approximation to the aggregate distribution gives $\operatorname{VaR}_\alpha\approx\lambda\theta+z_\alpha\theta\sqrt{2\lambda}$. With $\lambda=4$, $\theta=1{,}000$ and $\alpha=0.95$ using $z=1.645$, mean is $4{,}000$, variance is $2(4)(10^6)=8{,}000{,}000$, standard deviation is $\sqrt{8{,}000{,}000}=2{,}828.43$, and approximate VaR is $4{,}000+1.645(2{,}828.43)=8{,}652.76$. The normal approximation can be poor when the compound Poisson distribution is skewed or has a high probability of zero claims.

## Definition and notation

For a loss random variable $L$ and confidence level $\alpha\in(0,1)$, Value-at-Risk is $\operatorname{VaR}_\alpha(L)=\inf\{x\in\mathbb{R}:\Pr(L\le x)\ge\alpha\}$. For a normal distribution with mean $\mu$ and standard deviation $\sigma>0$, $\operatorname{VaR}_\alpha=\mu+z_\alpha\sigma$ where $\Phi(z_\alpha)=\alpha$. For an exponential distribution with mean $\theta>0$, $\operatorname{VaR}_\alpha=-\theta\ln(1-\alpha)$. For a compound Poisson aggregate with rate $\lambda>0$ and exponential severity mean $\theta>0$, the normal approximation is $\operatorname{VaR}_\alpha\approx\lambda\theta+z_\alpha\theta\sqrt{2\lambda}$. All formulas require the stated probability law and valid confidence level.

## Assumptions and scope

- The loss distribution is known and continuous at the relevant quantile, or a generalized inverse definition is used; the stated normal, exponential and compound Poisson forms require those specific laws.
- Confidence level $\alpha$ lies strictly between zero and one, and the chosen standard normal quantile $z_\alpha$ matches that confidence level.
- The normal approximation for compound Poisson aggregate relies on the central limit theorem and is unreliable for small $\lambda$ or very high quantiles.
- VaR is a deterministic quantile of the loss distribution and does not incorporate the expected size of losses beyond VaR.

## Derivation

The quantile definition requires the smallest $x$ with cumulative probability $\alpha$. For normal $L$, standardizing gives $\Pr((L-\mu)/\sigma\le x)=\Phi(x)$, so $\Phi((x-\mu)/\sigma)=\alpha$ and $x=\mu+\sigma\Phi^{-1}(\alpha)=\mu+z_\alpha\sigma$. For exponential $L$, $\Pr(L\le x)=1-e^{-x/\theta}$ and setting this equal to $\alpha$ gives $e^{-x/\theta}=1-\alpha$, so $x/\theta=-\ln(1-\alpha)$ and $x=-\theta\ln(1-\alpha)$. For compound Poisson, the moments follow from conditioning on Poisson $N$: $\mathrm{E}[S]=\lambda\theta$ and $\operatorname{Var}(S)=\lambda\mathrm{E}[X^2]=2\lambda\theta^2$. Applying the normal quantile formula with mean $\mu=\lambda\theta$ and $\sigma=\theta\sqrt{2\lambda}$ yields the stated approximation.

## Worked example

Normal example: $\mu=100{,}000$, $\sigma=20{,}000$, $\alpha=0.95$ and $z=1.645$ give $\operatorname{VaR}_{0.95}=100{,}000+1.645(20{,}000)=132{,}900$. Exponential example: $\theta=1{,}000$ and $\alpha=0.95$ give $\operatorname{VaR}_{0.95}=-1{,}000\ln(0.05)=2{,}995.73$. Compound Poisson example: $\lambda=4$, exponential severity mean $\theta=1{,}000$ and $\alpha=0.95$ give aggregate mean $4{,}000$ and standard deviation $\theta\sqrt{2\lambda}=1{,}000\sqrt 8=2{,}828.43$, so the normal-approximation VaR is $4{,}000+1.645(2{,}828.43)=4{,}000+4{,}652.76=8{,}652.76$. As a check, at $\alpha=0.50$ the normal VaR reduces to the mean $4{,}000$ because $z_{0.5}=0$.

## Counterexample

Value-at-Risk fails subadditivity. Take two independent default risks each losing 100 with probability 0.05 and zero otherwise. At $\alpha=0.95$, each individual loss has $\operatorname{VaR}_{0.95}=0$ because $\Pr(L=0)=0.95\ge0.95$, but the combined loss is positive whenever either defaults, with probability $1-0.95^2=0.0975>0.05$, so $\operatorname{VaR}_{0.95}(L_1+L_2)=200$. Thus $\operatorname{VaR}_{0.95}(L_1+L_2)=200>0+0=\operatorname{VaR}(L_1)+\operatorname{VaR}(L_2)$, violating subadditivity. Another limitation is tail blindness: VaR at 95 percent says nothing about the average loss conditional on exceeding the 95th percentile, which is why TVaR is used alongside or instead of VaR.

## Common mistake

A common error is to use $-\theta\ln(\alpha)$ instead of $-\theta\ln(1-\alpha)$ for exponential VaR; at $\alpha=0.95$ the wrong expression gives 51.29 instead of $2{,}995.73$. Another mistake is to substitute a one-sided quantile for VaR while using a two-sided confidence statement, mixing $z=1.96$ with a 95 percent one-sided VaR that should use $z=1.645$. In the normal approximation for compound Poisson aggregate, learners also forget the factor 2 in the variance $2\lambda\theta^2$, using $\lambda\theta^2$ and understating the standard deviation by $\sqrt2$.

## Related concepts

This lesson builds on Collective risk model and compound distributions. It provides the foundation for Tail Value-at-Risk and expected shortfall.
