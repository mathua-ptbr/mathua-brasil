# Monthly and m-thly payable annuities and Woolhouse

Real annuity and insurance contracts frequently pay monthly, quarterly or semiannually rather than annually. Fractional payment frequency changes both the timing of cash flows and the applicable discount factors, introducing nominal m-thly interest and discount rates. Exact relations use these nominal rates, while Woolhouse approximations express m-thly annuities in terms of annual values and the force of mortality.

## m-thly discount factor d^(m)

For m payments per year, the nominal m-thly interest rate $i^{(m)}$ and discount rate $d^{(m)}$ satisfy $1+i=(1+i^{(m)}/m)^m$ and $1-d=(1-d^{(m)}/m)^m$, equivalently $i^{(m)}=m((1+i)^{1/m}-1)$ and $d^{(m)}=m(1-(1+i)^{-1/m})$. The effective one-period discount factor for a one-mth period is $(1+i)^{-1/m}$. For $i=0.06$ and $m=12$, $i^{(12)}=12(1.06^{1/12}-1)=0.058411$ and $d^{(12)}=12(1-1.06^{-1/12})=0.058128$. Note that $d^{(m)}<d<i$ and $i^{(m)}<i$ as compounding frequency increases.

## m-thly whole-life annuity under UDD

Under the uniform distribution of deaths assumption, an m-thly whole-life insurance paying one unit at the end of the mthly period of death is $A_x^{(m)}=(i/i^{(m)})A_x$. The corresponding m-thly whole-life annuity-due satisfies the fractional identity $1-d^{(m)}\ddot a_x^{(m)}=A_x^{(m)}$, so $\ddot a_x^{(m)}=(1-A_x^{(m)})/d^{(m)}$. For $A_x=0.40$, $i=0.06$ and $m=12$, $A_x^{(12)}=(0.06/0.058411)(0.40)=0.410884$ and $\ddot a_x^{(12)}=(1-0.410884)/0.058128=10.134859$. Payments more frequent than annual are less heavily discounted, so the m-thly annuity value is larger than an annual annuity with equivalent rates, while the m-thly insurance is also slightly larger under UDD.

## Woolhouse approximation for m-thly annuity

The Woolhouse approximation expresses an m-thly annuity-due directly in terms of the annual annuity-due, the force of mortality and the force of interest: $\ddot a_x^{(m)}\approx\ddot a_x-\frac{m-1}{2m}-\frac{m^2-1}{12m^2}(\mu_x+\delta)$. The first correction accounts for shifting payments from annual to m-thly timing, and the second corrects for curvature of the survival-discount function through $\mu_x+\delta$. With $\ddot a_x=12$, $\mu_x=0.02$, $i=0.06$ (so $\delta=0.058269$) and $m=12$, the correction is $11/24=0.458333$ plus $(143/1728)(0.078269)=0.006477$, giving $\ddot a_x^{(12)}\approx11.535190$. The approximation works best when mortality and interest are moderate and m is not too large.

## Definition and notation

For integer $m\ge1$ and annual effective interest rate $i>-1$, define $i^{(m)}=m((1+i)^{1/m}-1)$ and $d^{(m)}=m(1-(1+i)^{-1/m})$. The m-thly whole-life annuity-due under UDD is $\ddot a_x^{(m)}$ paying $1/m$ at each m-thly period or equivalently one unit per year in total at m-thly starts; its identity is $1-d^{(m)}\ddot a_x^{(m)}=A_x^{(m)}$ with $A_x^{(m)}=(i/i^{(m)})A_x$. The Woolhouse approximation for a unit-per-year annuity-due is $\ddot a_x^{(m)}\approx\ddot a_x-(m-1)/(2m)-((m^2-1)/(12m^2))(\mu_x+\delta)$ with $\delta=\ln(1+i)$.

## Assumptions and scope

- Payments are level within each year and occur at the start of each m-thly period for annuity-due values.
- The UDD relation $A_x^{(m)}=(i/i^{(m)})A_x$ requires deaths to be uniformly distributed within each year of age.
- Interest is constant and converts at the stated nominal m-thly rate; $m$ is a positive integer.
- The Woolhouse expansion is an approximation that drops higher-order derivatives of the survival-discount function and is most accurate for moderate mortality and interest.

## Derivation

Starting from one year of accumulation, $(1+i^{(m)}/m)^m=1+i$, taking m-th roots gives $1+i^{(m)}/m=(1+i)^{1/m}$ and $i^{(m)}=m((1+i)^{1/m}-1)$. Similarly $1-d^{(m)}/m=(1+i)^{-1/m}$ gives $d^{(m)}=m(1-(1+i)^{-1/m})$. Under UDD, integrating the death benefit at the end of the mthly period of death produces the standard factor $A_x^{(m)}=(i/i^{(m)})A_x$. The fractional annuity-insurance identity follows by splitting one dollar into the death benefit at the mthly period end and the m-thly discount rate times the annuity-due: $1=A_x^{(m)}+d^{(m)}\ddot a_x^{(m)}$. The Woolhouse formula comes from an Euler-Maclaurin expansion of the m-thly sum of discounted survival probabilities around the annual integral.

## Worked example

Take $i=0.06$, $m=12$ and UDD mortality with $A_x=0.40$. First $i^{(12)}=12(1.06^{1/12}-1)=0.058411$, so $A_x^{(12)}=(0.06/0.058411)(0.40)=0.410884$. Next $d^{(12)}=12(1-1.06^{-1/12})=0.058128$, so $\ddot a_x^{(12)}=(1-0.410884)/0.058128=10.134859$. As a check, $1-0.058128(10.134859)=1-0.589116=0.410884$, returning the m-thly insurance value. For the Woolhouse approximation with $\ddot a_x=12$ and $\mu_x=0.02$, $\delta=\ln(1.06)=0.058269$, the corrections are 0.458333 and 0.006477, giving 11.535190.

## Counterexample

The UDD relation $A_x^{(m)}=(i/i^{(m)})A_x$ fails if deaths are concentrated at particular times within the year, such as at the start of the month following diagnosis. Then the mthly payment timing is not uniformly spread and the factor $i/i^{(m)}$ misstates the discounting. The Woolhouse formula also degrades if the force of mortality changes sharply within the year or if $\mu_x+\delta$ is large. For example, using the first-order Woolhouse formula with only $(m-1)/(2m)$ at high interest and old age omits the curvature term; with $\mu_x=0.20$, $\delta=0.10$ and $m=12$, the omitted term is $(143/1728)(0.30)=0.0248$ years of annuity value, a noticeable error.

## Common mistake

A common error is to convert an annual interest rate to an m-thly rate by dividing by $m$, writing $i^{(12)}=0.06/12=0.005$ per month, without compounding. The nominal annual rate is $12[(1.06)^{1/12}-1]=0.058411$, and treating $0.06/12$ as the periodic rate overstates the effective annual yield. Another mistake is to apply the annual identity $A_x=1-d\ddot a_x$ to m-thly payments; the correct fractional identity uses $d^{(m)}$ and $A_x^{(m)}$, not $d$ and $A_x$. Finally, Woolhouse is an approximation, so its output should be labeled approximate rather than treated as an exact relation.

## Related concepts

This lesson builds on Annuity-insurance identity and continuous annuities and Uniform distribution of deaths fractional-age assumption. It supports later risk aggregation and capital applications in the domain.
