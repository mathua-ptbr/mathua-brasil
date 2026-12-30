# Constant force and Balducci fractional-age assumptions

Constant force of mortality and the Balducci assumption provide two alternative bridges between annual life-table values and fractional ages. Constant force makes survival exponential inside the year and preserves a constant hazard, while Balducci makes the conditional probability of death in the remainder of the year linear in the remaining fraction. Comparing the two with UDD clarifies how fractional-age assumptions change premiums and reserves.

## Constant force implied by annual mortality

Under constant force within a year, a life aged $x$ has hazard $\mu$ constant for $0\le s\le1$, so ${}_s p_x=e^{-\mu s}$. At $s=1$ this gives $p_x=e^{-\mu}$ and thus $\mu=-\ln p_x=-\ln(1-q_x)$. The approximation $\mu\approx q_x+q_x^2/2+\cdots$ shows why the constant force is slightly larger than the annual death probability $q_x$ for moderate mortality. For example with $q_x=0.10$, $\mu=-\ln 0.90=0.105361$ per year, whereas the UDD initial force would be only 0.10.

## Survival over t years under constant force

Under constant force over multiple years, survival from age $x$ for $t$ years is ${}_t p_x=e^{-\mu t}=(1-q_x)^t$, where $q_x$ is the one-year death probability and $\mu=-\ln(1-q_x)$. Fractional survival is $(1-q_x)^s$ for any $s\ge0$, and the force at age $x+s$ equals the force at age $x$ throughout the interval. With $q_x=0.10$ and $t=5$, five-year survival is $0.90^5=0.590490$, while half-year survival is $0.90^{0.5}=0.948683$. The constant-force curve lies below the linear UDD curve $1-sq_x$ at fractional times because exponential decay is convex.

## Balducci fractional survival

The Balducci assumption specifies the other endpoint of the year by assuming $q_{x+s}=(1-s)q_x$: the probability of dying before age $x+1$ for a life alive at $x+s$ declines linearly as $s$ increases. Substituting $q_{x+s}=1-p_{x+s}$ gives $p_{x+s}=1-(1-s)q_x=s+(1-s)p_x$. Multiplying the two pieces of survival, ${}_s p_x\,p_{x+s}=p_x$, yields the explicit formula ${}_s p_x=\frac{p_x}{1-(1-s)q_x}=\frac{p_x}{s+(1-s)p_x}$ for $0\le s\le1$. At $s=0$ this equals $p_x/p_x=1$, and at $s=1$ it equals $p_x$. For $q_x=0.10$ and $s=0.5$, Balducci gives $0.90/(0.5+0.45)=0.90/0.95=0.947368$, compared with UDD 0.95 and constant force 0.948683.

## Definition and notation

Under constant force on a year, $\mu_{x+s}=\mu$ for $0\le s<1$, so ${}_s p_x=\exp(-\mu s)$ and $q_x=1-e^{-\mu}$. Equivalently ${}_s p_x=(1-q_x)^s$ for fractional $s$. Under the Balducci assumption, $q_{x+s}=(1-s)q_x$ for $0\le s\le1$, equivalently ${}_s p_x=\frac{1-q_x}{1-(1-s)q_x}$ with $0\le q_x<1$. Both definitions require $0\le q_x<1$ and are applied within one year of age.

## Assumptions and scope

- Constant force assumes the hazard does not change within the year, so mortality is exponential in fractional time.
- Balducci assumes the remaining-year death probability $q_{x+s}$ decreases linearly in $s$ from $q_x$ at $s=0$ to zero at $s=1$.
- Both assumptions require $0\le q_x<1$; at $q_x=1$ the Balducci denominator $1-(1-s)q_x$ can vanish at $s=0$ and the constant-force force is infinite.
- Each assumption is local to one year; applying it across multiple years requires repeating the annual conversion.

## Derivation

For constant force, the hazard relation $S'(t)/S(t)=-\mu$ integrates to $S(t)=e^{-\mu t}$. With $S(1)=p_x$ we get $\mu=-\ln p_x$ and ${}_s p_x=S(s)=e^{s\ln p_x}=p_x^s=(1-q_x)^s$. For Balducci, start from $q_{x+s}=(1-s)q_x$, hence $p_{x+s}=1-(1-s)q_x$. Since $p_{x+s}=l_{x+1}/l_{x+s}$ and ${}_s p_x=l_{x+s}/l_x$, their product is $p_x$; therefore ${}_s p_x=p_x/p_{x+s}=p_x/(1-(1-s)q_x)$. Rewriting $1-(1-s)q_x=s+(1-s)p_x$ gives the equivalent form $p_x/(s+(1-s)p_x)$.

## Worked example

Let $q_x=0.10$ and consider fractional survival to $s=0.5$. Under constant force, $\mu=-\ln(0.90)=0.105361$ and ${}_{0.5}p_x=0.90^{0.5}=0.948683$. Under Balducci, ${}_{0.5}p_x=0.90/(1-0.5(0.10))=0.90/0.95=0.947368$. Under UDD, ${}_{0.5}p_x=1-0.5(0.10)=0.95$. For a one-year $q_x=0.10$, constant force also gives $\mu=0.105361$ per year, while UDD implies initial force $\mu_x=q_x=0.10$ and end-of-year force $q_x/(1-q_x)=0.111111$. The three assumptions therefore disagree by about 0.0013 to 0.0026 in half-year survival at this mortality level.

## Counterexample

If $q_x$ is close to one, Balducci can produce extreme fractional survival. Take $q_x=0.90$ and $s=0.5$: Balducci gives ${}_{0.5}p_x=0.10/(1-0.5(0.90))=0.10/0.55=0.181818$, whereas constant force gives $\sqrt{0.10}=0.316228$ and UDD gives 0.55. The Balducci formula is still algebraically defined for $q_x<1$, but it implies an extremely low survival to midyear followed by a very high conditional survival in the second half because $q_{x+0.5}=0.5(0.90)=0.45$ is applied to the small survivor group. At $q_x=1$, constant force has $\mu=\infty$ and Balducci has division by zero at $s=0$, so both formulas fail at the boundary.

## Common mistake

A common error is to use $(1-q_x)^s$ while claiming to apply UDD or Balducci, or to use $1-sq_x$ while claiming constant force. These expressions coincide only to first order in $q_x$. Another mistake is to mix assumptions within one calculation, for instance computing fractional survival with constant force and then using the UDD force formula $q_x/(1-sq_x)$ for insurance integration; the two fractions belong to different survival curves and cannot be combined consistently.

## Related concepts

This lesson builds on Uniform distribution of deaths fractional-age assumption and Force of mortality and hazard integration. It supports later risk aggregation and capital applications in the domain.
