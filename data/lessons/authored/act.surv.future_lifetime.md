# Future lifetime random variable and survival probabilities

Actuarial survival analysis models the remaining life of a policyholder as a nonnegative random variable rather than as a deterministic schedule. Conditional on a life being aged $x$, the future lifetime $T_x$ records the number of additional years lived, and its distribution determines every survival probability, expected lifetime and life-contingent benefit used later in the domain. Writing survival probabilities in terms of a single survival function keeps definitions consistent across ages and makes the algebra of conditional probability transparent.

## Survival function and t-year survival probability

Let $S(y)=\Pr(T_0>y)$ be the survival function for a newborn life, with $S(0)=1$ and $S(y)$ nonincreasing and right-continuous. A life observed alive at age $x$ has future lifetime distribution $\Pr(T_x>t)=\Pr(T_0>x+t \mid T_0>x)=S(x+t)/S(x)$, provided $S(x)>0$. The actuarial symbol ${}_t p_x$ denotes this conditional survival probability and ${}_t q_x=1-{}_t p_x$ denotes the conditional probability of dying within $t$ years. Under the De Moivre law $S(y)=(\omega-y)/\omega$ on $0\le y<\omega$, the conditional probability simplifies to $(\omega-x-t)/(\omega-x)$ whenever $0\le t<\omega-x$. The general survival function also satisfies the multiplication rule ${}_{t+u}p_x={}_t p_x\,{}_u p_{x+t}$.

## Deferred survival and failure probability

The event that a life survives $t$ years and dies within the following $u$ years has probability ${}_{t|u}q_x=\Pr(t<T_x\le t+u)={}_t p_x-{}_{t+u}p_x={}_t p_x\,{}_u q_{x+t}$. This deferred probability is the difference of two survival probabilities at the same issue age, so it is always between zero and one and vanishes as $u\to0$. With a power survival function $S(y)=((\omega-y)/\omega)^\alpha$ on $0\le y<\omega$, the conditional survival to $t$ years is $((\omega-x-t)/(\omega-x))^\alpha$, and the deferred probability is the difference of this expression at $t$ and at $t+u$. The power $\alpha$ controls the shape of the hazard: larger $\alpha$ pushes more deaths toward the limiting age without changing the support boundary $\omega$.

## Complete life expectancy and survival moments

The complete expectation of future lifetime at age $x$ is the area under the conditional survival curve, $e_x=\mathrm{E}[T_x]=\int_0^{\omega-x}{}_t p_x\,dt$. For the power survival model with integer $\alpha\ge1$, substituting $u=(\omega-x-t)/(\omega-x)$ gives $\int_0^{\omega-x}(1-t/(\omega-x))^\alpha\,dt=(\omega-x)/(\alpha+1)$. The result reduces to the familiar De Moivre mean $(\omega-x)/2$ when $\alpha=1$ and shrinks as $\alpha$ increases because mortality is concentrated near older ages. Higher moments of $T_x$ follow from $\mathrm{E}[T_x^m]=m\int_0^{\omega-x}t^{m-1}{}_t p_x\,dt$ for integer $m\ge1$, so the same survival curve supplies variances and tail moments without separate formulas.

## Definition and notation

For a life aged $x$ with survival function $S$ satisfying $S(x)>0$, define $T_x$ by $\Pr(T_x>t)=S(x+t)/S(x)$ for $t\ge0$. Then ${}_t p_x=\Pr(T_x>t)$, ${}_t q_x=1-{}_t p_x$, ${}_{t|u}q_x=\Pr(t<T_x\le t+u)$, and the complete expectation is $e_x=\int_0^\infty {}_t p_x\,dt$. The survival function is nonincreasing, right-continuous, tends to zero as $y\to\infty$ (or at a finite limiting age $\omega$), and has $S(0)=1$ when mortality starts at birth; restricting to a life aged $x$ requires $S(x)>0$.

## Assumptions and scope

- The survival function is nonincreasing, right-continuous and satisfies $0\le S(y)\le1$ with $S(0)=1$ and $\lim_{y\to\infty}S(y)=0$.
- Conditional probabilities divide by $S(x)$ only when $S(x)>0$, so the age $x$ must lie below the support endpoint where survival is positive.
- The De Moivre and power-survival examples assume a finite limiting age $\omega$ and exact survival to ages below $\omega$.
- Independence between distinct lives is not assumed here; these formulas describe one life, and joint-life extensions require a separate joint survival specification.

## Derivation

By the definition of conditional probability, $\Pr(T_x>t)=\Pr(T_0>x+t\mid T_0>x)=S(x+t)/S(x)$ whenever $S(x)>0$. Subtracting this from one yields ${}_t q_x=(S(x)-S(x+t))/S(x)$, and taking the difference at $t+u$ and $t$ yields ${}_{t|u}q_x=(S(x+t)-S(x+t+u))/S(x)$. Integrating the survival probability by parts and using $T_x\ge0$ gives $\mathrm{E}[T_x]=\int_0^\infty\Pr(T_x>t)\,dt=\int_0^\infty {}_t p_x\,dt$. For the power model substitute $u=(\omega-x-t)/(\omega-x)$ so $dt=-(\omega-x)du$ and the integral becomes $(\omega-x)\int_0^1 u^\alpha\,du=(\omega-x)/(\alpha+1)$.

## Worked example

Take the De Moivre law with limiting age $\omega=100$ and a life aged $x=40$, so $S(y)=1-y/100$. The conditional survival probability for 25 years is ${}_{25}p_{40}=S(65)/S(40)=0.35/0.60=0.583333$. The probability of surviving 10 years and dying in the following 15 years is ${}_{10|15}q_{40}={}_{10}p_{40}-{}_{25}p_{40}=S(50)/S(40)-S(65)/S(40)=(0.50-0.35)/0.60=0.25$. The complete expectation is $e_{40}=(100-40)/2=30$ years. As a check, the deferred probability plus $\Pr(T_{40}\le10)$ plus survival beyond 25 years is $0.25+0.166667+0.583333=1$.

## Counterexample

Consider a survival function that jumps downward or is not right-continuous, such as $S(y)=0.5$ for $0\le y<70$ and $S(y)=0$ for $y\ge70$. At age $x=70$ the denominator $S(x)$ is zero, so ${}_t p_{70}=S(70+t)/S(70)$ is undefined even though the formula looks harmless. This shows why the condition $S(x)>0$ cannot be dropped. A second invalid manipulation is to assume ${}_t p_x$ is decreasing in $t$ while holding the age fixed if the survival function is not monotone; a piecewise function that rises between ages violates the defining property of a survival function and breaks the subtraction identity for deferred probabilities.

## Common mistake

A common error is to write ${}_t q_x=1-S(x+t)$ instead of $1-S(x+t)/S(x)$, forgetting to condition on survival to age $x$. With $S(40)=0.60$ and $S(65)=0.35$, the incorrect expression gives 0.65 whereas the correct conditional probability is 0.583333. Another frequent mistake is to treat $T_x$ as memoryless in $x$ without checking whether the survival law actually has constant force; a decreasing force such as Gompertz mortality makes surviving from age 40 to 50 quite different from surviving from age 80 to 90.

## Related concepts

This lesson builds on Survival functions and Conditional probability of an event. It provides the foundation for Force of mortality and hazard integration and Curtate future lifetime and life expectancy.
