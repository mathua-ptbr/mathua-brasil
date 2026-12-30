# Uniform distribution of deaths fractional-age assumption

Life tables typically list mortality at integer ages, while claims and annuity payments occur at fractionally timed dates. The uniform distribution of deaths assumption interpolates between integer ages by making the number of survivors a linear function of age within each year of life. It gives simple formulas for fractional survival and fractional hazard, and it is the standard bridge between annual tables and fractional-age calculations.

## Survival to a fractional age under UDD

Under the uniform distribution of deaths assumption, deaths are spread evenly through each year of age, so for integer $x$ and $0\le s\le1$ the survivorship count satisfies $l_{x+s}=l_x-s d_x=l_x(1-s q_x)$. Dividing by $l_x$ gives ${}_s p_x=1-s q_x$ and ${}_s q_x=s q_x$. The interpolation is linear in $s$ and joins the integer-age values at $s=0$ and $s=1$. For example if $q_{60}=0.02$, then half-year survival is ${}_{0.5}p_{60}=1-0.5(0.02)=0.99$ and half-year death probability is 0.01.

## Fractional deaths within a policy year

For a subinterval inside a year, the probability of dying between ages $x+s$ and $x+t$ with $0\le s<t\le1$, measured unconditionally from age $x$, is ${}_{s|t-s}q_x={}_s p_x-{}_t p_x=(t-s)q_x$. If the question conditions on being alive at age $x+s$, the remaining probability of dying before $x+t$ is $\frac{(t-s)q_x}{1-s q_x}$. Under UDD the deferred unconditional probability is simply the length $t-s$ times the annual rate $q_x$. For $s=0.25$, $t=0.75$ and $q_x=0.08$, this gives $0.5(0.08)=0.04$.

## Force of mortality under UDD

Differentiating the linear survivorship gives the force of mortality within the year. Since ${}_s p_x=1-s q_x$, the conditional density of death at age $x+s$ given survival to $x+s$ is $\mu_{x+s}=q_x/(1-s q_x)$ for $0\le s<1$. The force is increasing in $s$ because deaths are uniform in count while the exposed population shrinks linearly. This formula is useful for continuous insurances and for reconciling annual table rates with continuous-time models. At $s=0$ the force equals $q_x$, and as $s\to1$ it tends to $q_x/(1-q_x)$, which is the conditional probability $q_{x+1}$ if the next year repeated the same pattern.

## Definition and notation

The uniform distribution of deaths assumption sets $l_{x+s}=l_x-s d_x$ for every integer age $x$ and $0\le s\le1$. Equivalently, ${}_s p_x=1-s q_x$, ${}_s q_x=s q_x$, and for $0\le s<t\le1$ the probability of death between fractional ages $x+s$ and $x+t$ is $(t-s)q_x$ when measured from age $x$. The fractional force follows by differentiation as $\mu_{x+s}=q_x/(1-s q_x)$. UDD requires $0\le q_x\le1$ and is applied separately inside each year of age.

## Assumptions and scope

- Deaths are uniformly distributed in number, not merely in probability, across each single year of age.
- The annual death probability satisfies $0\le q_x\le1$; linear interpolation is applied only for $0\le s\le1$.
- The assumption resets at each integer age, so it does not require the same shape across different years.
- The derived force $\mu_{x+s}=q_x/(1-s q_x)$ is valid only inside the year; a piecewise-linear survival curve generally has jumps in slope at integer ages.

## Derivation

Uniform deaths mean $d_x$ deaths occur at a constant density over the year, so the number alive at $x+s$ is $l_x-s d_x$. Dividing by $l_x$ gives ${}_s p_x=1-s q_x$ and subtracting from one gives ${}_s q_x=s q_x$. Taking the difference at $t$ and $s$ gives ${}_{s|t-s}q_x={}_s p_x-{}_t p_x=(t-s)q_x$. For the force, differentiate ${}_s p_x$ with respect to $s$: $\frac{d}{ds}{}_s p_x=-q_x$, and since the density satisfies $f_{T_x}(s)=-S'(s)={}_s p_x\,\mu_{x+s}$, dividing by ${}_s p_x$ yields $\mu_{x+s}=q_x/(1-s q_x)$.

## Worked example

Take $q_{60}=0.02$. The probability of surviving to age 60.5 is ${}_{0.5}p_{60}=1-0.5(0.02)=0.99$. The probability of dying between ages 60.25 and 60.75 is $(0.75-0.25)(0.02)=0.01$. Given survival to age 60.5, the probability of dying before 60.75 is the conditional ratio $0.01/0.99=0.010101$. The force of mortality at age 60.5 is $\mu_{60.5}=0.02/(1-0.5(0.02))=0.02/0.99=0.020202$ per year. As a consistency check, note that $1-{}_{0.5}p_{60}=0.01$ and the unconditional probability of dying in the second half of the year equals 0.01 as well, reflecting uniform deaths in count.

## Counterexample

UDD is not appropriate when mortality is heavily concentrated at the start of a policy year, as in select mortality or immediate post-operative risk. Suppose $q_x=0.20$ but all deaths occur in the first quarter so that ${}_{0.5}p_x=0.90$. UDD would predict ${}_{0.5}p_x=1-0.5(0.20)=0.90$, which happens to agree here for half-year survival, but it would predict ${}_{0.25}p_x=0.95$ whereas if deaths are concentrated early the true quarter-year survival might be 0.91. More directly, differentiating UDD predicts a continuous force $\mu_{x+s}=0.20/(1-0.20s)$ that is smooth and increasing, while a front-loaded pattern has a much higher hazard early in the year. Thus UDD fails for fractional hazards and fractional intervals when the uniform-count assumption is false.

## Common mistake

A common mistake is to write ${}_s p_x=(1-q_x)^s$ under UDD; that expression is the constant-force interpolation, not linear interpolation. For $q_x=0.20$ and $s=0.5$, UDD gives $1-0.10=0.90$ while constant force gives $\sqrt{0.80}=0.894427$. Another error is to forget conditioning when a fractional interval starts after age $x+s$: the probability of dying in $[x+s,x+t]$ given survival to $x+s$ is $(t-s)q_x/(1-s q_x)$, not simply $(t-s)q_x$.

## Related concepts

This lesson builds on Life tables and radix survivorship counts. It provides the foundation for Constant force and Balducci fractional-age assumptions and Monthly and m-thly payable annuities and Woolhouse.
