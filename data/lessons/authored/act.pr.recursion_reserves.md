# Recursive reserve relations and net amount at risk

Reserve recursions link consecutive policy years through a one-year survival-death accounting identity. Starting from the current reserve and premium, the fund earns interest and must cover the death benefit for those who die and the next reserve for those who survive. The recursion is the basis for asset-share models, profit testing and continuous Thiele equations, and it connects the net amount at risk to the reserve.

## Forward reserve recursion to next year

The forward net premium reserve recursion is $({}_tV+P)(1+i)=q_{x+t}B+p_{x+t}{}_{t+1}V$, where ${}_tV$ is the reserve at duration $t$ before the premium is paid, $P$ is the annual net premium, $q_{x+t}$ is the one-year death probability, $p_{x+t}=1-q_{x+t}$ and $B$ is the death benefit. Solving for the next reserve gives ${}_{t+1}V=(({}_tV+P)(1+i)-q_{x+t}B)/p_{x+t}$. With ${}_tV=1{,}000$, $P=500$, $i=0.05$, $q=0.01$ and $B=50{,}000$, the fund after interest is $1{,}500(1.05)=1{,}575$, death claims consume $0.01(50{,}000)=500$, and dividing the remaining $1{,}075$ by 0.99 gives ${}_{t+1}V=1{,}085.86$.

## Backward reserve recursion to prior year

Rearranging the same recursion gives the prior reserve from the next reserve: ${}_tV=(q_{x+t}B+p_{x+t}{}_{t+1}V)/(1+i)-P$. This backward form shows that the prior fund must equal the discounted expected year-end obligation minus the premium paid at duration $t$. With ${}_{t+1}V=1{,}200$, $P=500$, $i=0.05$, $q=0.02$ and $B=50{,}000$, the expected year-end obligation is $0.02(50{,}000)+0.98(1{,}200)=1{,}000+1{,}176=2{,}176$, which discounts to $2{,}176/1.05=2{,}072.38$; subtracting the premium gives ${}_tV=1{,}572.38$.

## Net amount at risk mortality charge

The net amount at risk at the end of the year is $B-{}_{t+1}V$, the extra amount the insurer must pay on death beyond the reserve already held. The present value of the expected mortality charge for the coming year is $(1+i)^{-1}q_{x+t}(B-{}_{t+1}V)$. With $B=100{,}000$, ${}_{t+1}V=5{,}000$, $q=0.02$ and $i=0.05$, the net amount at risk is $95{,}000$ and the mortality charge present value is $0.02(95{,}000)/1.05=1{,}809.52$. The recursion can be rewritten as $({}_tV+P)=v[{}_{t+1}V+q_{x+t}(B-{}_{t+1}V)]$, showing that the reserve plus premium funds the survival reserve plus the discounted mortality charge.

## Definition and notation

For a policy with reserve ${}_tV$ at duration $t$, annual net premium $P$, one-year death probability $q_{x+t}$, survival probability $p_{x+t}=1-q_{x+t}$ and death benefit $B$, the net premium reserve recursion is $({}_tV+P)(1+i)=q_{x+t}B+p_{x+t}{}_{t+1}V$. Equivalent forms are ${}_{t+1}V=(({}_tV+P)(1+i)-q_{x+t}B)/p_{x+t}$ and ${}_tV=(q_{x+t}B+p_{x+t}{}_{t+1}V)/(1+i)-P$. The net amount at risk at duration $t+1$ is $B-{}_{t+1}V$, and the present value of the expected mortality charge is $q_{x+t}(B-{}_{t+1}V)/(1+i)$. The forward formula requires $p_{x+t}>0$.

## Assumptions and scope

- The premium $P$ is paid at the start of the policy year and the death benefit $B$ is paid at the end of the year if death occurs during it.
- Interest is credited at constant effective rate $i$ over the year, and mortality during the year follows probability $q_{x+t}$.
- Reserves are net premium reserves with no expenses, lapses or surrender benefits unless those are explicitly added to the recursion.
- The survival probability $p_{x+t}=1-q_{x+t}$ must be positive for the forward recursion, and ${}_0V=0$ under issue equivalence for a net premium policy.

## Derivation

At the start of the year the insurer holds ${}_tV$ and receives premium $P$. Invested at rate $i$, the fund becomes $({}_tV+P)(1+i)$ at year end before claims. With probability $q_{x+t}$ the policyholder dies and the insurer pays $B$; with probability $p_{x+t}$ the policyholder survives and the insurer must hold ${}_{t+1}V$ to back future obligations. The expected year-end requirement is $q_{x+t}B+p_{x+t}{}_{t+1}V$. Setting the available fund equal to this expected requirement gives the recursion. Rearrangement yields the forward, backward and mortality-charge forms immediately; the mortality-charge form writes $qB+pV_{\text{next}}=V_{\text{next}}+q(B-V_{\text{next}})$ and discounts by $v$.

## Worked example

Take ${}_tV=1{,}000$, $P=500$, $i=0.05$, $q=0.01$ and $B=50{,}000$. The available fund at year end is $(1{,}000+500)(1.05)=1{,}575$. The death claim contribution is $0.01(50{,}000)=500$, leaving $1{,}075$ to fund survivors. Dividing by $p=0.99$ gives ${}_{t+1}V=1{,}085.86$. Reversing from ${}_{t+1}V=1{,}200$ with $P=500$, $q=0.02$ and $B=50{,}000$, the expected year-end obligation is $0.02(50{,}000)+0.98(1{,}200)=2{,}176$; discounted to $2{,}072.38$ and reduced by the premium 500 gives ${}_tV=1{,}572.38$. For $B=100{,}000$, ${}_{t+1}V=5{,}000$, $q=0.02$ and $i=0.05$, the net amount at risk is $95{,}000$ and its mortality charge present value is $0.02(95{,}000)/1.05=1{,}809.52$.

## Counterexample

If $p_{x+t}=0$, the forward recursion divides by zero and no next reserve exists because no one survives to the next duration. Another invalid use is to treat ${}_{t+1}V$ as the net amount at risk itself; the net amount at risk is $B-{}_{t+1}V$, which equals $B$ only when the reserve is zero. If reserves exceed the face amount, the net amount at risk becomes negative, which can occur for some savings-type contracts; in that case the mortality charge is negative and the recursion still balances algebraically, but the interpretation as a positive amount of insurance at risk no longer holds.

## Common mistake

A common mistake is to discount the death benefit and the survival reserve at the same time as crediting interest, or to omit interest on the premium received at the start of the year. The fund available at year end is $({}_tV+P)(1+i)$, not ${}_tV+P+qB$ or $({}_tV+P)+i{}_tV$. Another frequent error is using $B$ instead of $B-{}_{t+1}V$ in the mortality-charge form, which counts the entire death benefit as extra risk even though the reserve already backs part of it.

## Related concepts

This lesson builds on Prospective policy values and net premium reserves. It provides the foundation for Thiele's differential equation for continuous reserves, Hattendorff's theorem and annual loss orthogonality and Cash-flow profit testing and asset shares.
