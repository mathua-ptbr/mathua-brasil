# Increasing and decreasing insurances and annuities

Many life insurance and annuity contracts have benefits that change with duration, such as increasing term insurance tied to inflation or decreasing term insurance matching a declining mortgage balance. Varying benefits are handled by weighting the present value at each duration by the benefit amount, which turns geometric survival sums into derivatives of the geometric series.

## Increasing whole-life insurance present value

An increasing whole-life insurance pays $k+1$ at the end of policy year $k+1$ if death occurs that year, so its present value is $\sum_{k=0}^\infty (k+1)v^{k+1}\mathbf{1}_{K_x=k}$ and its actuarial present value is $(IA)_x=\sum_{k=0}^\infty(k+1)v^{k+1}{}_k p_x q_{x+k}$. Under constant survival $p$ and $q=1-p$, this is $qv\sum_{k=0}^\infty(k+1)(pv)^k=qv/(1-pv)^2$ using the derivative of the geometric sum. For $p=0.9$ and $i=0.05$, $pv=6/7$, $qv=2/21$, so $(IA)_x=(2/21)/(1/7)^2=98/21=4.666667$.

## Increasing life annuity-due present value

An increasing whole-life annuity-due pays $k+1$ at the start of year $k+1$ for $k=0,1,2,\dots$ while the life survives. Its present value is $\sum_{k=0}^{K_x}(k+1)v^k$ and its actuarial present value is $(I\ddot a)_x=\sum_{k=0}^\infty(k+1)v^k{}_k p_x$. Under constant survival this is $\sum(k+1)(pv)^k=1/(1-pv)^2$. For $p=0.9$, $i=0.05$, $(I\ddot a)_x=49$. Note that $(I\ddot a)_x=(IA)_x/(qv)$ under constant survival; this ratio is the reciprocal of the first-year discounted death probability.

## Decreasing term insurance present value

Decreasing term insurance of term $n$ pays $n-k$ at the end of year $k+1$ for $k=0,\dots,n-1$, so $(DA)^1_{x:\overline{n}|}=\sum_{k=0}^{n-1}(n-k)v^{k+1}{}_k p_x q_{x+k}$. Under constant survival, let $r=pv$. The weighted sum $\sum_{k=0}^{n-1}(n-k)r^k$ equals $(n-(n+1)r+r^{n+1})/(1-r)^2$, so $(DA)^1_{x:\overline{n}|}=qv\,[n-(n+1)r+r^{n+1}]/(1-r)^2$. With $p=0.9$, $i=0.05$ and $n=5$, the bracket is $5-6(6/7)+(6/7)^6=0.253710$, divided by $(1/7)^2=1/49$ gives 12.431794, and multiplying by $qv=2/21$ yields 1.183991.

## Definition and notation

For a life aged $x$ and constant annual survival $p$ with $q=1-p$ and $v=1/(1+i)$, the increasing whole-life insurance is $(IA)_x=\sum_{k=0}^\infty(k+1)v^{k+1}{}_k p_x q_{x+k}$, the increasing whole-life annuity-due is $(I\ddot a)_x=\sum_{k=0}^\infty(k+1)v^k{}_k p_x$, and the decreasing $n$-year term insurance is $(DA)^1_{x:\overline{n}|}=\sum_{k=0}^{n-1}(n-k)v^{k+1}{}_k p_x q_{x+k}$. The closed forms require $0\le p<1$, $i>-1$ and $pv<1$; the decreasing term requires an integer term $n\ge1$.

## Assumptions and scope

- Benefit amounts change by a known deterministic schedule, typically one unit per policy year.
- Increasing whole-life insurance and annuity benefits continue for the entire lifetime while the life survives.
- Decreasing term insurance pays $n-k$ in year $k+1$ and nothing after year $n$.
- Constant-survival closed forms require mortality to be the same each year and interest to be constant.

## Derivation

Start from $\sum_{k=0}^\infty r^k=1/(1-r)$ for $|r|<1$. Differentiating with respect to $r$ gives $\sum_{k=0}^\infty k r^{k-1}=1/(1-r)^2$, and multiplying by $r$ gives $\sum_{k=0}^\infty k r^k=r/(1-r)^2$; adding $\sum r^k$ yields $\sum_{k=0}^\infty(k+1)r^k=1/(1-r)^2$. Substituting $r=pv$ and multiplying by $qv$ gives $(IA)_x=qv/(1-pv)^2$, while the discounted survival weights $v^k p^k=r^k$ give $(I\ddot a)_x=1/(1-r)^2$. For the finite decreasing sum, subtract $r$ times the sum from itself or use the finite arithmetic-geometric formula to obtain $\sum_{k=0}^{n-1}(n-k)r^k=(n-(n+1)r+r^{n+1})/(1-r)^2$; multiplying by $qv$ yields the decreasing term insurance value.

## Worked example

Let $p=0.9$, $i=0.05$, so $v=20/21=0.952381$, $r=pv=6/7=0.857143$, $q=0.1$ and $qv=0.095238$. The increasing whole-life insurance value is $(IA)_x=0.095238/(1/7)^2=0.095238(49)=4.666667$. The increasing life annuity-due is $(I\ddot a)_x=1/(1/7)^2=49.0$. For a five-year decreasing term insurance, $r^6=(6/7)^6=0.396569$, so $5-6(0.857143)+0.396569=0.253712$; dividing by $(1/7)^2=1/49$ gives 12.4319 and multiplying by 0.095238 gives $(DA)^1_{x:\overline{5}|}=1.18399$. The decreasing term value is far below the increasing whole-life value because benefits stop after five years and decline over that short period.

## Counterexample

The formulas for increasing benefits assume the payment schedule starts at one and increments by one each year without a cap. If a contract uses a different growth rate $g\ne1$, for example paying $(1+g)^k$, then the geometric factor becomes $pv(1+g)$ and substituting $qv/(1-pv)^2$ gives the wrong value. Likewise, if a decreasing term contract has a benefit that decreases linearly to zero at a fractionally timed maturity, the discrete finite sum must be adjusted for the fractional year; treating a ten-year decreasing term as if it had ten full annual payments when the first payment is 9.5 changes the weighted sum. Finally, the closed form requires $|r|<1$; at $p=1$ and $i=0$, $r=1$ and the denominator vanishes.

## Common mistake

A common error is to multiply a level benefit value by the average benefit; for example computing $(IA)_x$ as $(n+1)/2$ times $A_x$ for term insurance. Because higher benefits are paid later and are discounted more heavily, the weighted value is not the product of averages. Another mistake is to differentiate or sum with the wrong index: writing $\sum k p^k$ instead of $\sum(k+1)p^k$ shifts the benefit by one year and understates the increasing insurance by the level insurance value. In the decreasing term formula, forgetting to multiply the finite sum by $qv$ leaves a pure discounted annuity-due value rather than a death-benefit present value.

## Related concepts

This lesson builds on Life annuities-due and annuities-immediate. It supports later risk aggregation and capital applications in the domain.
