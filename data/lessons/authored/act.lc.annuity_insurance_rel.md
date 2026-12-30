# Annuity-insurance identity and continuous annuities

Annuity and insurance values are two views of the same survival and discount process. The annuity-insurance identity connects them through the discount rate $d$ in discrete time or the force of interest $\delta$ in continuous time. It lets actuaries convert between benefit and income streams, check numerical tables and price contracts whose cash flows mix survival payments and death benefits.

## Discrete annuity-insurance relation

In discrete time, the identity $A_x=1-d\ddot a_x$ follows from $1-v^{K_x+1}=d\,\ddot a_{\overline{K_x+1}|}$ and taking expectations. Rearranging gives $\ddot a_x=(1-A_x)/d$ with $d=i/(1+i)$. For a policy where $\ddot a_x=12$ and $i=0.06$, $d=0.06/1.06=0.056604$, so $A_x=1-(0.056604)(12)=0.320755$. Conversely if $A_x=0.35$ and $i=0.06$, then $\ddot a_x=(1-0.35)/0.056604=11.483333$. The identity is exact for whole-life contracts with level benefits and payments at the start of each year.

## Continuous annuity-insurance identity

In continuous time the force of interest is $\delta=\ln(1+i)$, and the continuous whole-life insurance $\bar A_x$ and continuous annuity $\bar a_x$ satisfy $\bar A_x=1-\delta\bar a_x$. The continuous annuity pays at rate one per year while alive, and the insurance pays one unit at the moment of death, so the discounting uses $e^{-\delta t}$ rather than $v^t$. For $\bar a_x=12$ and $i=0.06$, $\delta=0.058269$, giving $\bar A_x=1-0.058269(12)=0.300773$. The continuous identity is the limit of the discrete identity as payment frequency increases, with $d^{(m)}\to\delta$ and $A^{(m)}\to\bar A$.

## Recovering annuity-due from insurance and discount

Rearranging the identity recovers the annuity-due or continuous annuity from an insurance value and the discount factor: $\ddot a_x=(1-A_x)/d$ and $\bar a_x=(1-\bar A_x)/\delta$. With $A_x=0.35$ and $i=0.06$, $d=0.056604$ and $\ddot a_x=0.65/0.056604=11.483333$. With $\bar A_x=0.300773$ and $\delta=\ln(1.06)=0.058269$ for the same interest rate, $\bar a_x=(1-0.300773)/0.058269=12.0000$, which matches the original continuous annuity value. In both cases the denominator is the corresponding discount rate ($d$ discrete or $\delta$ continuous), not the effective interest rate $i$.

## Definition and notation

For a life aged $x$ with whole-life insurance present value $A_x$ and whole-life annuity-due $\ddot a_x$, the discrete annuity-insurance identity is $A_x+d\ddot a_x=1$ with discount rate $d=i/(1+i)$ and $v=1/(1+i)$. Equivalently $A_x=1-d\ddot a_x$ and $\ddot a_x=(1-A_x)/d$. In continuous time with force of interest $\delta=\ln(1+i)$, the identity is $\bar A_x+\delta\bar a_x=1$. Both identities require $i>-1$ so that $d$ and $\delta$ are defined, and they apply to whole-life contracts with unit benefits and level payments.

## Assumptions and scope

- The insurance and annuity share the same mortality law and the same constant interest rate.
- The discrete annuity pays at the start of each year while alive and the insurance pays at the end of the year of death.
- The continuous identity uses a constant force of interest $\delta=\ln(1+i)$ and a continuous benefit paid at the moment of death.
- Benefits and annuity payments are level unit amounts; multiplying both sides by a common face amount or payment level preserves the identity.

## Derivation

In discrete time, expand the finite annuity-due over the years actually lived: $\ddot a_{\overline{K_x+1}|}=1+v+\dots+v^{K_x}$. Multiplying by $d=1-v$ telescopes to $d\ddot a_{\overline{K_x+1}|}=1-v^{K_x+1}$. Taking expectations gives $d\ddot a_x=1-A_x$, since $\mathrm{E}[\ddot a_{\overline{K_x+1}|}]=\ddot a_x$ by the survival-sum identity. In continuous time, the deterministic identity $1-e^{-\delta T}=\delta\int_0^T e^{-\delta t}\,dt$ holds for every realized death time $T$; taking expectations over $T=T_x$ gives $1-\bar A_x=\delta\bar a_x$.

## Worked example

Suppose a whole-life annuity-due on a life aged $x$ has value $\ddot a_x=12$ and the annual effective interest rate is $i=0.06$. Then $d=0.06/1.06=0.056604$ and the identity gives $A_x=1-(0.056604)(12)=1-0.679245=0.320755$. For the same annuity value in continuous time, $\delta=\ln(1.06)=0.058269$ so $\bar A_x=1-0.058269(12)=1-0.699227=0.300773$. Notice that $\bar A_x<A_x$ because the continuous death benefit is paid earlier than the end of the year, so less discounting is applied. Reversing the discrete relation with $A_x=0.35$ gives $\ddot a_x=0.65/0.056604=11.483333$.

## Counterexample

Using $A_x=1-i\ddot a_x$ instead of $1-d\ddot a_x$ is a classic error. With $i=0.06$ instead of $d=0.056604$ and $\ddot a_x=12$, the wrong calculation gives $A_x=0.28$ rather than 0.320755, a material understatement of the insurance value. Another failure is mixing conventions: applying the continuous identity with $i$ in place of $\delta$ gives $1-0.06(12)=0.28$ again. Finally, the identity does not hold for term insurance unless the annuity is also truncated to the term and the benefit is appropriately adjusted, because $1-v^{K+1}\mathbf{1}_{K<n}$ includes the pure endowment component for survivors beyond $n$.

## Common mistake

Students frequently substitute the nominal interest rate $i$ for the discount rate $d=i/(1+i)$ or for the force $\delta=\ln(1+i)$. At $i=0.06$ the three values are 0.06, 0.056604 and 0.058269, and using the wrong one changes the implied insurance value by several percent. Another common slip is to treat $A_x$ and $\ddot a_x$ as applicable to any term length; for temporary contracts the correct relation involves $\ddot a_{x:\overline{n}|}$ and both term insurance and pure endowment, not the whole-life identity alone.

## Related concepts

This lesson builds on Life annuities-due and annuities-immediate. It provides the foundation for Monthly and m-thly payable annuities and Woolhouse and Equivalence principle and net level premiums.
