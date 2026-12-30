# Net profit condition and Lundberg adjustment coefficient

The Lundberg adjustment coefficient measures the exponential decay rate of the ruin probability in the classical risk model. It is defined as the positive solution of the Lundberg equation equating the claim moment generating function to the premium drift term. For exponential claims it has a simple closed form in terms of the mean and safety loading, and it is the key ingredient in Lundberg's inequality and the Cramer-Lundberg approximation.

## Adjustment coefficient for exponential claims

Let claims have moment generating function $M_X(r)=\mathrm{E}[e^{rX}]$, finite for $r$ in some interval containing zero up to a right endpoint. The Lundberg equation is $\lambda M_X(R)=\lambda+cR$, or equivalently $M_X(R)=1+(c/\lambda)R$, and its positive solution $R$ is the adjustment coefficient under the net profit condition $c>\lambda\mu$. For exponential claims with mean $\mu$, $M_X(r)=1/(1-\mu r)$ for $r<1/\mu$. Substituting $M_X(R)=1/(1-\mu R)$ and $c=(1+\theta)\lambda\mu$ gives $R=\theta/((1+\theta)\mu)$. With $\mu=1{,}000$ and $\theta=0.20$, $R=0.20/(1.2\cdot1{,}000)=1/6{,}000=0.000166667$.

## Moment generating function at the adjustment coefficient

The moment generating function of an exponential severity with mean $\mu$ is $M_X(r)=1/(1-\mu r)$ for $r<1/\mu$, and it can be evaluated at any admissible $R$ below that singularity. With $\mu=1{,}000$ and $R=0.0005$, $\mu R=0.5$ and $M_X(R)=1/(1-0.5)=2.0$. At the adjustment coefficient $R=\theta/((1+\theta)\mu)$, $\mu R=\theta/(1+\theta)<1$, so $M_X(R)=1/(1-\theta/(1+\theta))=1+\theta$. The Lundberg equation then reads $1+\theta=1+\theta$, confirming the closed-form $R$ is consistent with the moment generating function.

## Safety loading for a target adjustment coefficient

To achieve a target adjustment coefficient $R$ for exponential claims, invert $R=\theta/((1+\theta)\mu)$. Let $t=\mu R$; then $t=\theta/(1+\theta)$, so $\theta=t/(1-t)$ provided $0<t<1$. With $\mu=1{,}000$ and target $R=0.0005$, $t=1{,}000(0.0005)=0.5$ and $\theta=0.5/(1-0.5)=1.0$, a 100 percent loading. As $t$ approaches one, the required loading grows without bound, reflecting the fact that very large adjustment coefficients require heavy safety margins.

## Definition and notation

The Lundberg adjustment coefficient $R>0$ is the positive root of $\lambda M_X(R)=\lambda+cR$, where $M_X(r)=\mathrm{E}[e^{rX}]$ is the claim severity moment generating function, $\lambda$ is the Poisson claim arrival rate, $c$ is the premium rate and $M_X$ is finite at $R$. Under the net profit condition $c>\lambda\mu$ there is a unique positive root before the right endpoint of $M_X$. For exponential claims with mean $\mu>0$ and safety loading $\theta>0$, $R=\theta/((1+\theta)\mu)$. The moment generating function at $R$ must satisfy $\mu R<1$ for exponential claims. The required loading to achieve a target $R$ is $\theta=\mu R/(1-\mu R)$ when $0<\mu R<1$.

## Assumptions and scope

- Claims follow the Cramer-Lundberg model with Poisson arrivals, i.i.d. severity and premium rate $c$, with the net profit condition $c>\lambda\mu$.
- The severity moment generating function exists and is finite in a neighborhood of the adjustment coefficient $R$; heavy tails without exponential moments may have no finite $R$.
- The premium rate in the Lundberg equation is $c=\lambda+cR$ right side; equivalently $c=(1+\theta)\lambda\mu$ when using the safety loading.
- For exponential severity, $R$ must lie below the singularity $1/\mu$ so that $M_X(R)=1/(1-\mu R)$ is finite and positive.

## Derivation

Define $g(r)=\lambda M_X(r)-\lambda-cr$. At $r=0$, $g(0)=0$ and $g'(0)=\lambda\mu-c=-\theta\lambda\mu<0$ under the net profit condition. For small positive $r$, $g(r)<0$. As $r$ approaches the right endpoint of the moment generating function, $M_X(r)$ becomes infinite for distributions with exponential tails such as exponential, gamma or Weibull with shape above one, so $g(r)\to\infty$. Convexity of $M_X$ guarantees at most one additional positive root, so there is exactly one $R>0$ with $g(R)=0$. For exponential claims, substitute $M_X(R)=1/(1-\mu R)$ and $c=(1+\theta)\lambda\mu$: $\lambda/(1-\mu R)=\lambda+(1+\theta)\lambda\mu R$. Divide by $\lambda$: $1=(1-\mu R)(1+(1+\theta)\mu R)=1+\theta\mu R-(1+\theta)\mu^2R^2$, so for $R>0$, $(1+\theta)\mu R=\theta$ and $R=\theta/((1+\theta)\mu)$.

## Worked example

Take exponential claims with mean $\mu=1{,}000$ and safety loading $\theta=0.20$. Then $R=0.20/((1.20)(1{,}000))=0.20/1{,}200=0.000166667=1/6{,}000$. If instead $R=0.0005$ and $\mu=1{,}000$, the moment generating function at $R$ is $M_X(0.0005)=1/(1-0.5)=2.0$. The safety loading required for that $R$ is found from $t=\mu R=0.5$ and $\theta=t/(1-t)=0.5/0.5=1.0$, or 100 percent. As a check, substituting $\theta=1.0$, $\mu=1{,}000$ into $R=\theta/((1+\theta)\mu)=1/(2{,}000)=0.0005$ returns the target.

## Counterexample

If claims have a heavy-tailed Pareto distribution with tail index $\alpha\le1$, the moment generating function is infinite for every $r>0$, so no finite adjustment coefficient exists and the Lundberg equation has no positive solution. Even when exponential moments exist, an insufficient premium loading can make the equation have no positive root: at $\theta\le0$, $g'(0)\ge0$ and the net profit condition fails, so there is no $R>0$ solving the equation. Another failure is using the exponential formula $R=\theta/((1+\theta)\mu)$ for non-exponential claims; for example, if severity is deterministic at $\mu$, the true equation is $e^{R\mu}=1+(1+\theta)\mu R$, which gives a different $R$ from the exponential formula because the denominator $1-\mu R$ is absent.

## Common mistake

A common error is to invert the safety loading expression, writing $R=(1+\theta)\mu/\theta$ or $R=\theta\mu/(1+\theta)$. Dimensional analysis helps: $R$ has units of inverse currency, and $\theta/((1+\theta)\mu)$ has that unit, while the alternatives have units of currency. Another mistake is to evaluate $M_X(R)$ at a value with $\mu R\ge1$ for exponential claims, where $1/(1-\mu R)$ becomes zero or negative and is not a valid moment generating function. Finally, learners sometimes omit the factor $(1+\theta)$ in $c=\lambda(1+\theta)\mu$ when deriving $R$, obtaining $\theta/\mu$ instead.

## Related concepts

This lesson builds on Cramer-Lundberg classical surplus process. It provides the foundation for Lundberg inequality and exact exponential ruin.
