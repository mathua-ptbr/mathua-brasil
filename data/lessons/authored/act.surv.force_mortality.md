# Force of mortality and hazard integration

The force of mortality translates a survival function into an instantaneous hazard rate, measuring the rate of death per alive person at exact age $y$. It is the natural language for continuous-time models, for assembling hazards from several causes and for connecting survival probabilities through integration of a hazard function. Every continuous survival distribution determines a unique force, and conversely a nonnegative hazard with divergent integral determines a unique survival law.

## Force of mortality from the survival function

For a differentiable survival function $S$, the force of mortality at age $y$ is $\mu(y)=-S'(y)/S(y)=-\frac{d}{dy}\ln S(y)$. Over a short interval $[y,y+dy]$, an alive life has conditional death probability $\mu(y)\,dy+o(dy)$, so $\mu$ is a rate with units of inverse years. If $S(y)=((\omega-y)/\omega)^\alpha$ on $0\le y<\omega$, then $S'(y)=-\alpha(\omega-y)^{\alpha-1}/\omega^\alpha$ and dividing by $-S(y)$ gives $\mu(y)=\alpha/(\omega-y)$. The force rises with age, blows up as $y\to\omega$, and reduces to $1/(\omega-y)$ for the De Moivre law.

## Integrating the hazard to recover survival

Cumulative hazard $H(x)=\int_0^x\mu(y)\,dy$ accumulates instantaneous risk from birth to age $x$, and survival is recovered from $S(x)=\exp(-H(x))$. For an interval model with $\mu(y)=a+by$ and $b\ge0$, the cumulative hazard from age $x$ to $x+t$ is $\int_x^{x+t}(a+by)\,dy=at+b(xt+t^2/2)$. Thus $\Pr(T_x>t)=\exp(-(at+b(xt+t^2/2)))$. This additive linear hazard is a tractable case of a Gompertz-type force with a constant background component, and it shows how integrating a rate over an interval produces a dimensionless survival probability only after multiplying by years.

## Relating constant force to annual survival

A constant force $\mu$ over time produces exponential survival $S(t)=e^{-\mu t}$ and survival ${}_t p_x=e^{-\mu t}$ regardless of starting age. When only an annual or $t$-year survival probability $p$ is available, inverting the exponential relation gives $\mu=-\ln(p)/t$ if the constant-force assumption over that period is defensible. For example, dying within one year with probability $q_x$ implies $p_x=1-q_x$ and $\mu=-\ln(1-q_x)$. The approximation $\mu\approx q_x+q_x^2/2$ reveals why $\mu$ slightly exceeds the annual death probability for moderate $q_x$.

## Definition and notation

For a survival function $S$ that is continuously differentiable and positive on an interval $I$, the force of mortality is $\mu(y)=-\frac{d}{dy}\ln S(y)$ on $I$. It is nonnegative, has units of inverse time, and satisfies $S(y)=\exp(-\int_{y_0}^y \mu(u)\,du)$ when $S(y_0)=1$ at a reference point. The conditional probability of surviving from age $x$ to $x+t$ is $\exp(-\int_x^{x+t}\mu(u)\,du)$, which requires the integral to be finite on the interval considered.

## Assumptions and scope

- The survival function is positive and differentiable on the age interval where the force is evaluated.
- The hazard is nonnegative; negative values would make survival increase with age and violate the meaning of mortality.
- Recovering survival from a hazard uses the boundary value $S(0)=1$ or a known survival probability at the starting age.
- The constant-force inversion $\mu=-\ln(p)/t$ assumes the hazard is constant over the entire interval of length $t$, not merely average.

## Derivation

Differentiating the logarithm of $S$ gives $\frac{d}{dy}\ln S(y)=S'(y)/S(y)=-\mu(y)$. Integrating from 0 to $x$ yields $\ln S(x)-\ln S(0)=-\int_0^x\mu(u)\,du$, and $S(0)=1$ gives $S(x)=e^{-\int_0^x\mu(u)\,du}$. For conditional survival from $x$ to $x+t$, divide $S(x+t)$ by $S(x)$ so the exponent is the negative of $\int_x^{x+t}\mu(u)\,du$. With $\mu(u)=a+bu$, evaluating the definite integral gives $at+b(xt+t^2/2)$ directly. For constant force, integrating $\mu$ across $t$ years gives $\mu t$ and $p=e^{-\mu t}$, so $\ln p=-\mu t$ and $\mu=-\ln(p)/t$.

## Worked example

Take the power survival law $S(y)=((100-y)/100)^2$. At age $x=60$, the force is $\mu(60)=2/(100-60)=0.05$ per year. The probability of surviving from 60 to 70 is $S(70)/S(60)=(30/100)^2/(40/100)^2=(0.3/0.4)^2=0.5625$. Now take the linear hazard $\mu(y)=0.01+0.0005y$. From age 40 to 60, the cumulative hazard is $0.01(20)+0.0005(60^2-40^2)/2=0.20+0.50=0.70$, so ${}_{20}p_{40}=e^{-0.70}=0.496585$. Finally, if a constant force gives $p=0.90$ over one year, $\mu=-\ln(0.90)=0.105361$ per year.

## Counterexample

If the survival function is not positive on the interval, the logarithmic derivative fails: at a limiting age $\omega$ where $S(\omega)=0$ and $\mu(y)=\alpha/(\omega-y)$ blows up, the force is undefined at $\omega$ even though survival probabilities strictly below $\omega$ are well defined. Another failure occurs when $\mu$ changes with age but a student uses a single constant-force formula over a long period. Suppose $\mu(50)=0.02$ and $\mu(70)=0.08$; applying $\mu=-\ln({}_{20}p_{50})/20$ returns only an average hazard, not the force at age 50 or 70. The identity is valid for recovering survival from $\mu$, but not for recovering a nonconstant $\mu$ from one endpoint survival number.

## Common mistake

A common mistake is to equate the force of mortality with the one-year death probability, writing $\mu_x=q_x$. They agree only to first order for very small $q_x$: for $q_x=0.20$, the constant-force value is $\mu=-\ln(0.80)=0.223144$, while $q_x=0.20$ understates the instantaneous rate. Another error is to integrate $\mu(x)$ over $t$ instead of $\mu(x+s)$ over $s\in[0,t]$, which silently holds the hazard fixed at issue age and understates or overstates survival whenever mortality is increasing.

## Related concepts

This lesson builds on Future lifetime random variable and survival probabilities and The hazard rate. It provides the foundation for Constant force and Balducci fractional-age assumptions, Gompertz and Makeham mortality laws, Whole-life insurance present value and Multiple-decrement models and associated single decrements.
