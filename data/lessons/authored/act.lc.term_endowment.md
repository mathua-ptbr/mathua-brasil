# Term, pure endowment and endowment insurances

Term insurance covers death only within a specified number of years, while a pure endowment pays only if the insured survives to the end of the term. Combining the two gives endowment insurance, which pays at the earlier of death and maturity. These three contracts isolate the mortality and survivorship components of life insurance and let actuaries price temporary protection, savings vehicles and combinations.

## Term insurance as a discounted death benefit

An $n$-year term insurance on a life aged $x$ pays one unit at the end of the year of death if death occurs within $n$ years, so its present value is $Z=v^{K_x+1}\mathbf{1}_{K_x<n}$ and its actuarial present value is $A^1_{x:\overline{n}|}=\sum_{k=0}^{n-1}v^{k+1}\,{}_k p_x\,q_{x+k}$. Under constant annual survival $p$ and $q=1-p$, this finite geometric sum is $qv\,\frac{1-(pv)^n}{1-pv}$. The term value increases with $n$ and with $q$, and decreases as the interest rate rises because claims are discounted more heavily.

## Pure endowment present value

A pure endowment of term $n$ pays one unit at time $n$ only if the life survives, so its present value is $v^n\mathbf{1}_{T_x>n}$ and its expectation is $A_{x:\overline{n}|}^{\,1}=\mathrm{E}[v^n\mathbf{1}_{K_x\ge n}]=v^n\,{}_n p_x$. Under constant survival this is $(pv)^n$. The symbol is often written ${}_n E_x$. Unlike term insurance, the pure endowment increases with survival and is not affected by the timing of deaths before $n$; it is essentially a zero-coupon bond with survival probability attached.

## Endowment insurance combining term and pure endowment

An $n$-year endowment insurance pays one unit at the end of the year of death if death occurs within $n$ years and otherwise pays one unit at maturity if the life survives $n$ years. By partitioning the outcomes, $A_{x:\overline{n}|}=A^1_{x:\overline{n}|}+A_{x:\overline{n}|}^{\,1}=A^1_{x:\overline{n}|}+v^n{}_n p_x$. Endowment insurance combines decreasing term protection with increasing pure endowment savings, so its value lies between the term value and one. For constant survival it equals $qv(1-(pv)^n)/(1-pv)+(pv)^n$, which tends to one as $n\to\infty$ if $p>0$ and the contract becomes a deferred whole-life insurance.

## Definition and notation

For a life aged $x$ and integer term $n\ge1$, the $n$-year term insurance present value is $A^1_{x:\overline{n}|}=\sum_{k=0}^{n-1}v^{k+1}{}_k p_x q_{x+k}$, the $n$-year pure endowment is $A_{x:\overline{n}|}^{\,1}=v^n{}_n p_x$, and the $n$-year endowment insurance is $A_{x:\overline{n}|}=A^1_{x:\overline{n}|}+A_{x:\overline{n}|}^{\,1}$. The pure endowment notation $v^n{}_n p_x$ requires $n$ to be a nonnegative integer and $i>-1$ so $v=1/(1+i)$ is defined and positive.

## Assumptions and scope

- Term insurance pays at the end of the policy year of death and pays nothing if death occurs after year $n$.
- A pure endowment pays a lump sum at exact time $n$ only when the insured is alive then, with no earlier death benefit.
- Endowment insurance splits the benefit between death within the term and survival to maturity without overlap.
- For the closed forms, annual survival $p$ is constant and $0\le p<1$ with $v=1/(1+i)$ and $i>-1$.

## Derivation

Partition the curtate lifetime events into $K_x=k$ for $k=0,\dots,n-1$ and $K_x\ge n$. On the first events the term insurance pays $v^{k+1}$; summing those contributions gives $A^1_{x:\overline{n}|}=\sum_{k=0}^{n-1}v^{k+1}{}_k p_x q_{x+k}$. Under constant survival ${}_k p_x=p^k$, so the sum is $qv\sum_{k=0}^{n-1}(pv)^k=qv(1-(pv)^n)/(1-pv)$. On the survival event the pure endowment pays $v^n$ with probability ${}_n p_x=p^n$, giving $(pv)^n$. Adding the disjoint event expectations gives the endowment insurance value.

## Worked example

Let $p=0.9$, $i=0.05$ and $n=5$. Then $v=20/21=0.952381$ and $pv=6/7=0.857143$. The term insurance value is $A^1_{x:\overline{5}|}=0.1(0.952381)(1-(0.857143)^5)/(1-0.857143)$. Since $(6/7)^5=0.462664$, this equals $0.095238(0.537336)/0.142857=0.358224$. The pure endowment is ${}_5 E_x=(6/7)^5=0.462664$. Therefore the five-year endowment insurance is $0.358224+0.462664=0.820888$. As a check, the values sum to less than one and exceed the term value by the survival payment.

## Counterexample

A common misuse is to apply the term formula to a whole-life policy or to let $n$ be non-integer without defining fractional timing. More fundamentally, the decomposition $A_{x:\overline{n}|}=A^1_{x:\overline{n}|}+A_{x:\overline{n}|}^{\,1}$ fails if an endowment contract pays both a death benefit and a maturity benefit on the same event, for example a return-of-premium rider. It also fails for a contract where the death benefit is paid at the moment of death and the maturity benefit is paid at the year end because the two components then use different discount timing conventions. The algebraic additivity relies on the events being disjoint and each paying exactly once.

## Common mistake

Students often confuse a pure endowment with an endowment insurance. The pure endowment pays only on survival to $n$ and has value $v^n{}_n p_x$, while the endowment insurance also pays on death within $n$ and is strictly larger. Another frequent error is to write the term insurance as $A_x(1-p^n)$ or to discount the pure endowment without multiplying by survival probability. For $p=0.9$, $i=0.05$, $n=5$, $v^5=0.783526$ is much larger than $(pv)^5=0.462664$ because the former omits the probability of living five years.

## Related concepts

This lesson builds on Whole-life insurance present value. It provides the foundation for Variance of insurance present value and rule of moments and Multiple-decrement models and associated single decrements.
