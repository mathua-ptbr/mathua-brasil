# Whole-life insurance present value

Whole-life insurance promises a benefit payable at the end of the policy year of death whenever death occurs, so the insurer faces a claim with probability one. The actuarial present value of that promise is the expected discounted benefit, where the discounting runs from issue to the random time of death. Whole-life insurance is the building block for term, endowment and annuity contracts and for premium and reserve calculations.

## Whole-life insurance present value from geometric survival

Let the curtate future lifetime of a life aged $x$ be $K_x$, with death benefit paid at time $K_x+1$. For a unit benefit the present value random variable is $Z=v^{K_x+1}$ where $v=1/(1+i)$ is the annual discount factor for effective interest rate $i>-1$. The whole-life actuarial present value is $A_x=\mathrm{E}[Z]=\sum_{k=0}^\infty v^{k+1}\,{}_k p_x\,q_{x+k}$. If annual survival is constant $p$ and death probability is $q=1-p$, then ${}_k p_x=p^k$ and $A_x=qv\sum_{k=0}^\infty(pv)^k=qv/(1-pv)$, provided $0\le p<1$. For $p=0.9$ and $i=0.05$, $v=20/21$, $pv=6/7$ and $A_x=(0.1)(20/21)/(1/7)=2/3$.

## Annuity-insurance identity for whole life

The whole-life annuity-due $\ddot a_x=\sum_{k=0}^\infty v^k\,{}_k p_x$ satisfies the annuity-insurance identity $A_x=1-d\ddot a_x$ with $d=i/(1+i)$. Under constant survival $\ddot a_x=1/(1-pv)$, so $A_x=1-(i/(1+i))/(1-pv)$ equals $qv/(1-pv)$ after clearing denominators; for $p=0.9$, $i=0.05$, $\ddot a_x=7$ and $A_x=1-(1/21)(7)=2/3$. The identity is the discrete analogue of the continuous relation between insurance and annuity values: the annuity pays one unit at every year start while alive, and the insurance pays one unit at the year end of death.

## Benefit scaling for a whole-life policy

For a face amount $B$ the single benefit premium is $B A_x$, because the present value scales linearly with the benefit. If the benefit is paid at the end of the year of death and the premium is a single payment at issue, $B A_x$ is also the expected present value of the claim. For $B=100{,}000$ with $p=0.9$ and $i=0.05$, the single premium is $100{,}000(2/3)=66{,}666.67$. Keeping $B$ as a separate factor makes it easy to compare policies of different sizes and to add riders or expense loadings later.

## Definition and notation

For a life aged $x$ with curtate future lifetime $K_x$ and annual effective interest rate $i>-1$, the whole-life insurance present value random variable for a unit benefit paid at the end of the year of death is $Z=v^{K_x+1}$ with $v=1/(1+i)$. Its actuarial present value is $A_x=\mathrm{E}[Z]=\sum_{k=0}^\infty v^{k+1}\,{}_k p_x\,q_{x+k}$. For a benefit of $B$ the single benefit premium is $B A_x$. The sum requires the series to converge, which holds when the effective discount factor and mortality tail are such that $\sum v^k\,{}_k p_x<\infty$.

## Assumptions and scope

- Death benefit is paid at the end of the policy year of death, not continuously at the moment of death.
- The interest rate is constant and known, so a single discount factor $v=1/(1+i)$ applies to every year.
- Annual mortality probabilities are conditional on survival to the start of each policy year.
- For the closed form $qv/(1-pv)$, annual survival $p$ is constant across years, $0\le p<1$, and $i>-1$ implies $0<v\le\infty$ with $pv<1$.

## Derivation

Starting from $A_x=\mathrm{E}[v^{K_x+1}]$, condition on $K_x=k$ to obtain $\sum_{k\ge0}v^{k+1}\Pr(K_x=k)$ and substitute $\Pr(K_x=k)={}_k p_x\,q_{x+k}$. Under constant survival this is $qv\sum_{k\ge0}(pv)^k$. The geometric sum converges to $1/(1-pv)$ because $0\le p<1$ and $0<v<1$ when $i>0$, giving $A_x=qv/(1-pv)$. For the annuity-insurance identity, write $1-v^{K_x+1}=(1-v)(1+v+\dots+v^{K_x})=d\,\ddot a_{\overline{K_x+1}|}$ and take expectations: $1-A_x=d\,\mathrm{E}[\ddot a_{\overline{K_x+1}|}]=d\ddot a_x$. Solving gives $A_x=1-d\ddot a_x$.

## Worked example

Let $p=0.9$, $i=0.05$ and face amount $B=100{,}000$. The discount factor is $v=1/1.05=20/21=0.952381$, so $pv=0.857143=6/7$ and $1-pv=1/7$. The unit whole-life value is $A_x=qv/(1-pv)=(0.1)(0.952381)/(0.142857)=0.666667$. The single premium for $B$ is $100{,}000(0.666667)=66{,}666.67$. As a check, $\ddot a_x=1/(1-pv)=7$ and $d=0.05/1.05=0.047619$, so $1-d\ddot a_x=1-0.333333=0.666667$, agreeing with the direct expectation.

## Counterexample

The formula $A_x=qv/(1-pv)$ fails if $p$ is allowed to equal one: then $1-pv=1-v=d>0$ but $q=0$ and the sum $\sum(pv)^k$ diverges, giving $A_x=0$ by the formula while the random variable $Z=v^{K_x+1}$ is never realized because death never occurs. The formula is also invalid when mortality varies by age: with $q_{30}=0.01$ and $q_{31}=0.50$, using an average $p$ for two years produces a different value from $v q_{30}+v^2p_{30}q_{31}$. A subtler failure is using an annuity value from one mortality table with an interest rate from another; the identity $A_x=1-d\ddot a_x$ requires both values to come from the same survival law and rate.

## Common mistake

A common mistake is to pay the benefit at the start of the year of death by discounting with $v^{K_x}$ instead of $v^{K_x+1}$, which overstates the present value by a full year of discount. Another error is to use $q/(1-p)$ or $q(1-v)/(1-pv)$ in place of $qv/(1-pv)$; the latter omits the discount factor $v$ on the claim and equals the value of an insurance paid immediately rather than at year end. Learners also forget that a whole-life benefit is certain to be paid eventually, so the limit as $i\to0$ of $A_x$ should equal one.

## Related concepts

This lesson builds on Force of mortality and hazard integration and Present value, annuities and net present value. It provides the foundation for Term, pure endowment and endowment insurances, Life annuities-due and annuities-immediate and Joint-life and last-survivor statuses.
