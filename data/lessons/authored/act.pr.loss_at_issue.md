# Future loss-at-issue random variable

The future loss-at-issue random variable measures the insurer's financial outcome on a policy as the present value of benefits minus the present value of premiums. Its expectation is zero when premiums satisfy the equivalence principle, and its variance quantifies the risk remaining after premiums are set. Realized values depend on the year of death, while the distribution supports risk analysis and premium adequacy testing.

## Realized loss at issue for a death at year n

For a whole-life policy with face amount $B$, annual net premium $P$ payable at the start of each year while alive, and death at the end of policy year $n$, the realized loss at issue is $L_0=B v^n-P\ddot a_{\overline{n}|}$, where $\ddot a_{\overline{n}|}=(1-v^n)/d$ is the certain annuity-due for $n$ premium payments. With $B=100{,}000$, $P=2{,}500$, $i=0.05$, $n=10$ and $v=20/21$, we have $v^{10}=0.613913$, $\ddot a_{\overline{10}|}=(1-0.613913)/(1/21)=8.107823$, so $L_0=61{,}391.33-20{,}269.56=41{,}121.77$. A late death with many premiums paid can still produce a positive loss if the benefit value exceeds the accumulated premiums.

## Expected loss at issue and premium adequacy

The expected loss at issue is $\mathrm{E}[L_0]=B A_x-P\ddot a_x$, where $A_x$ is the whole-life insurance value and $\ddot a_x$ the whole-life annuity-due for the same mortality and interest. Under the equivalence principle $P=B A_x/\ddot a_x$, so $\mathrm{E}[L_0]=0$. If the actual premium differs from the net premium, the expectation is a premium deficiency or surplus. For example with $B=100{,}000$, $A_x=0.30$, $\ddot a_x=12$ and $P=2{,}000$, $\mathrm{E}[L_0]=30{,}000-24{,}000=6{,}000$, meaning the premium is below the net level premium by 500 per year and creates an expected loss of $6{,}000$ at issue.

## Variance of loss at issue for whole life

The loss random variable can be written in terms of the discounted death benefit $Z=v^{K_x+1}$. Since $\ddot a_{\overline{K_x+1}|}=(1-Z)/d$, the loss is $L_0=BZ-P(1-Z)/d=(B+P/d)Z-P/d$, an affine function of $Z$. Therefore $\operatorname{Var}(L_0)=(B+P/d)^2\operatorname{Var}(Z)$ where $\operatorname{Var}(Z)$ is the variance of the unit whole-life insurance present value. With $B=100{,}000$, $P=2{,}500$, $i=0.05$ and unit variance $4/81=0.049383$, $B+P/d=100{,}000+2{,}500(21)=152{,}500$, so $\operatorname{Var}(L_0)=152{,}500^2(4/81)=1{,}148{,}456{,}790$.

## Definition and notation

The future loss-at-issue random variable for a policy with death benefit $B$ and annual premium $P$ is $L_0=Bv^{K_x+1}-P\ddot a_{\overline{K_x+1}|}$, where $K_x$ is the curtate future lifetime and $\ddot a_{\overline{k}|}=(1-v^k)/d$ for $k\ge1$ with $\ddot a_{\overline{0}|}=0$. Its expectation is $\mathrm{E}[L_0]=B A_x-P\ddot a_x$ for whole-life premiums, and its variance is defined when the second moment of the benefit present value is finite. For a death at the end of year $n$, the realized value is $L_0(n)=Bv^n-P(1-v^n)/d$.

## Assumptions and scope

- Mortality and interest are deterministic given in the model, and the sole random event is the curtate lifetime $K_x$.
- Premiums are paid at the start of each year while alive and the benefit is paid at the end of the year of death.
- The loss is measured at issue, so all cash flows are discounted to time zero using $v=1/(1+i)$.
- The variance formula requires finite second moments and a well-defined discount rate $d=i/(1+i)$ with $i>-1$.

## Derivation

Condition on the curtate lifetime $K_x=k$. The death benefit has present value $Bv^{k+1}$ and the premiums paid at times $0,\dots,k$ have present value $P\sum_{j=0}^k v^j=P(1-v^{k+1})/(1-v)=P(1-v^{k+1})/d$. Subtracting gives $L_0(k)=Bv^{k+1}-P(1-v^{k+1})/d=(B+P/d)v^{k+1}-P/d$. Taking expectations over $K_x$ gives $\mathrm{E}[L_0]=(B+P/d)A_x-P/d$. Using $A_x=1-d\ddot a_x$ yields $\mathrm{E}[L_0]=B A_x-P\ddot a_x$. For variance, the constant shift $-P/d$ disappears, so $\operatorname{Var}(L_0)=(B+P/d)^2\operatorname{Var}(v^{K_x+1})$.

## Worked example

Take $B=100{,}000$, $P=2{,}500$, $i=0.05$ and a death at the end of year $n=10$. Then $v=20/21=0.952381$ and $v^{10}=0.613913$. The certain annuity-due is $\ddot a_{\overline{10}|}=(1-0.613913)/(1/21)=8.107823$. The realized loss is $100{,}000(0.613913)-2{,}500(8.107823)=61{,}391.33-20{,}269.56=41{,}121.77$. If instead the policy has whole-life factors $A_x=0.30$ and $\ddot a_x=12$ with premium $P=2{,}000$, the expected loss is $100{,}000(0.30)-2{,}000(12)=6{,}000$. For variance with $P=2{,}500$ and unit variance $4/81$, $B+P/d=152{,}500$ and $\operatorname{Var}(L_0)=152{,}500^2(4/81)=1.1485\times10^9$.

## Counterexample

The expression $L_0=(B+P/d)Z-P/d$ assumes premiums continue until death with no surrender or term limit. For an $n$-year term policy, a life who survives past $n$ pays only $n$ premiums and receives no benefit, so using the whole-life factor $P/d$ gives a nonzero loss for survivors instead of the correct $L_0=-P\ddot a_{\overline{n}|}$. Another failure is to treat expected loss zero as meaning the realized loss is always zero; even with the net premium, $L_0$ varies widely with the year of death and has positive variance whenever mortality is random and benefits are discounted.

## Common mistake

A common mistake is to use an annuity-immediate instead of an annuity-due in the premium present value. Because premiums are paid at the start of the year, the factor is $\ddot a_{\overline{k}|}=(1-v^k)/d$, not $a_{\overline{k}|}=(1-v^k)/i$. Another error is to scale the loss variance by $B^2$ only, forgetting that the premium stream also depends on $Z$ and adds $P/d$ inside the squared factor $(B+P/d)^2$. Finally, mixing a rounded mean into the variance calculation can produce an apparent negative variance.

## Related concepts

This lesson builds on Equivalence principle and net level premiums and Variance of insurance present value and rule of moments. It provides the foundation for Gross premiums, expenses and profit loading and Prospective policy values and net premium reserves.
