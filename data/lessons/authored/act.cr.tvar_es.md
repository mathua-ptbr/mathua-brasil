# Tail Value-at-Risk and expected shortfall

Tail Value-at-Risk, also called expected shortfall, averages losses in the tail beyond the Value-at-Risk threshold. Unlike VaR it captures the severity of extreme losses and is subadditive and coherent for continuous distributions. TVaR is expressed as a conditional expectation above VaR or through a stop-loss transform, and it is a standard measure for regulatory capital and risk aggregation.

## TVaR under a normal loss distribution

For a loss $L$ and confidence level $\alpha\in(0,1)$, the Tail Value-at-Risk is $\operatorname{TVaR}_\alpha(L)=\mathrm{E}[L\mid L>\operatorname{VaR}_\alpha(L)]$ for continuous distributions, with a generalized average at atoms. For a normal loss with mean $\mu$ and standard deviation $\sigma$, $\operatorname{TVaR}_\alpha=\mu+\sigma\frac{\phi(z_\alpha)}{1-\alpha}$, where $\phi$ is the standard normal density. With $\mu=100{,}000$, $\sigma=20{,}000$, $\alpha=0.95$ and $z=1.645$, $\phi(1.645)=0.103111$, so TVaR is $100{,}000+20{,}000(0.103111/0.05)=100{,}000+41{,}244.32=141{,}244.32$.

## Exponential TVaR and memoryless excess

For an exponential loss with mean $\theta$, the memoryless property implies that conditional on exceeding VaR the excess has mean $\theta$. Hence $\operatorname{TVaR}_\alpha=\operatorname{VaR}_\alpha+\theta=-\theta\ln(1-\alpha)+\theta=\theta(1-\ln(1-\alpha))$. With $\theta=1{,}000$ and $\alpha=0.95$, TVaR is $1{,}000(1-(-2.995732))=1{,}000(3.995732)=3{,}995.73$. The difference $\operatorname{TVaR}-\operatorname{VaR}=1{,}000=\theta$ is the expected excess over the threshold, and TVaR exceeds VaR for every $\alpha\in(0,1)$.

## Expected shortfall of a two-point loss

Expected shortfall can also be computed directly from the distribution of losses above the quantile. For a two-point loss that equals 0 with probability $p_0$ and $L$ with probability $1-p_0$, suppose the confidence level $\alpha$ is less than $p_0$. Then the $(1-\alpha)$ upper tail includes the loss state with conditional probability $(1-p_0)/(1-\alpha)$ and the zero state otherwise, so $\operatorname{ES}_\alpha=(1-p_0)L/(1-\alpha)$. With $p_0=0.95$, $L=100{,}000$ and $\alpha=0.90$, this is $0.05(100{,}000)/0.10=50{,}000$. Here VaR is zero because $p_0>\alpha$, yet expected shortfall is positive, illustrating how ES sees tail risk that VaR misses.

## Definition and notation

For a loss random variable $L$ with finite mean and confidence level $\alpha\in(0,1)$, the Tail Value-at-Risk is defined by $\operatorname{TVaR}_\alpha(L)=\frac{1}{1-\alpha}\int_\alpha^1\operatorname{VaR}_q(L)\,dq$, equivalently the average of the upper $(1-\alpha)$ quantile tail. For continuous distributions with finite mean it simplifies to $\mathrm{E}[L\mid L>\operatorname{VaR}_\alpha(L)]$; at atoms the integral definition avoids ambiguity. For normal loss with mean $\mu$ and standard deviation $\sigma>0$, $\operatorname{TVaR}_\alpha=\mu+\sigma\phi(z_\alpha)/(1-\alpha)$. For exponential loss with mean $\theta>0$, $\operatorname{TVaR}_\alpha=\theta(1-\ln(1-\alpha))$. The formulas require valid confidence level and, for the conditional form, no mass complications at the quantile.

## Assumptions and scope

- The loss random variable has finite mean and the confidence level $\alpha$ lies strictly between zero and one.
- The integral definition using quantiles is the general definition; the conditional expectation form applies directly for continuous distributions with strictly positive density at the quantile.
- The normal formula uses the matching one-sided quantile $z_\alpha$ and standard normal density $\phi$.
- The exponential formula uses memorylessness and constant mean $\theta$, and requires an exponential loss distribution specifically.

## Derivation

Starting from the quantile integral, substitute $q=\Phi((x-\mu)/\sigma)$ for a normal loss. Then $\operatorname{VaR}_q=\mu+\sigma z_q$ and $dq=\phi(z_q)\,dz_q$, so the tail average becomes $\frac{1}{1-\alpha}\int_{z_\alpha}^\infty(\mu+\sigma z)\phi(z)\,dz$. The constant term contributes $\mu$; using $\int_{z_\alpha}^\infty z\phi(z)\,dz=\phi(z_\alpha)$ gives the extra term $\sigma\phi(z_\alpha)/(1-\alpha)$. For exponential loss, $\mathrm{E}[L\mid L>x]=x+\theta$ by memorylessness, and $x=\operatorname{VaR}_\alpha=-\theta\ln(1-\alpha)$, yielding $\theta(1-\ln(1-\alpha))$. For the two-point loss with $p_0>\alpha$, the VaR is zero and the upper-tail integral is $\frac{1}{1-\alpha}\int_\alpha^1\operatorname{VaR}_q\,dq$; the quantile is zero for $q\le p_0$ and $L$ for $q>p_0$, for $q>p_0$, $\operatorname{VaR}_q=L$, so the integral is $\int_\alpha^1 \operatorname{VaR}_q\,dq=\int_{p_0}^1 L\,dq=L(1-p_0)$; dividing by $1-\alpha$ gives $(1-p_0)L/(1-\alpha)$.

## Worked example

Normal example: $\mu=100{,}000$, $\sigma=20{,}000$, $\alpha=0.95$ and $z=1.645$ give $\phi(1.645)=0.103111$ and $\operatorname{TVaR}_{0.95}=100{,}000+20{,}000(0.103111/0.05)=100{,}000+41{,}244.32=141{,}244.32$. Exponential example: $\theta=1{,}000$ and $\alpha=0.95$ give $\operatorname{TVaR}_{0.95}=1{,}000(1+2.995732)=3{,}995.73$, while $\operatorname{VaR}_{0.95}=2{,}995.73$, so the difference is $\theta=1{,}000$. Two-point example: $p_0=0.95$, $L=100{,}000$ and $\alpha=0.90$ give $(0.05)(100{,}000)/0.10=50{,}000$. As a check, as $\alpha\to1$ the normal TVaR approaches $\mu+\sigma\cdot\frac{0}{0}$ in a limiting sense growing like $\sigma\sqrt{2\ln(1/(1-\alpha))}$, and exponential TVaR grows like $\theta\ln(1/(1-\alpha))$.

## Counterexample

If the confidence level $\alpha$ is greater than or equal to $p_0$ in the two-point loss with a zero state probability $p_0$, the formula $(1-p_0)L/(1-\alpha)$ no longer applies because the VaR is already positive. For example with $p_0=0.80$, $L=100{,}000$ and $\alpha=0.90$, the upper 10 percent tail contains only the loss state, so $\operatorname{VaR}_{0.90}=L$ and $\operatorname{ES}_{0.90}=L=100{,}000$, not $(0.20)(100{,}000)/0.10=200{,}000$. The formula assumed $\alpha<p_0$ so that the zero state lies inside the tail region and the conditional average mixes zero and $L$. Another failure is using the conditional expectation definition at a distribution with an atom exactly at VaR without specifying how the atom is split; the quantile integral definition resolves it, while a naive conditional average can be ambiguous.

## Common mistake

A common error is to write exponential TVaR as $-\theta\ln(1-\alpha)$ without adding $\theta$, which reports VaR instead of TVaR. Another mistake is to use the two-sided quantile $z=1.96$ inside the normal density formula for 95 percent TVaR when the one-sided formula requires $z=1.645$ and $1-\alpha=0.05$. Learners also confuse expected shortfall with the variance or with the standard deviation of tail losses; ES is a currency amount measuring expected tail loss, not a dispersion measure. Finally, in the two-point formula, forgetting the condition $\alpha<p_0$ can produce an ES larger than the maximum possible loss $L$.

## Related concepts

This lesson builds on Value-at-Risk quantile capital measure. It provides the foundation for Artzner axioms and coherent risk measures.
