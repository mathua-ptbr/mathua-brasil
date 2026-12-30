# Equivalence principle and net level premiums

The equivalence principle sets the premium so that the expected present value of premiums equals the expected present value of benefits at issue. It is the standard actuarial foundation for net premiums and produces a premium that depends on mortality, interest and benefit timing but not on insurer expenses or profit targets. Net level premium formulas are the starting point for gross premiums and policy reserves.

## Net level annual premium for whole-life insurance

For a whole-life insurance with face amount $B$, annual net premium $P$ payable at the start of each policy year while the life survives, and whole-life insurance value $A_x$ per unit, equivalence requires $P\ddot a_x=B A_x$. Thus the net level annual premium is $P=B A_x/\ddot a_x$. Here $\ddot a_x$ is the annuity-due for the premium payment stream and $A_x$ is the insurance value for the death benefit; both must use the same mortality and interest assumptions. With $B=100{,}000$, $A_x=0.30$ and $\ddot a_x=12$, the premium is $P=100{,}000(0.30)/12=2{,}500$ per year.

## Net premium for term insurance

For term insurance the same principle gives $P^1_{x:\overline{n}|}=B A^1_{x:\overline{n}|}/\ddot a_{x:\overline{n}|}$, where both numerator and denominator are restricted to the $n$-year term because coverage and premium payments stop at maturity. If $B=100{,}000$, $A^1_{x:\overline{n}|}=0.08$ and $\ddot a_{x:\overline{n}|}=8$, the annual term premium is $1{,}000$. Note that the denominator is the temporary annuity-due, not the whole-life annuity-due; using whole-life exposures would understate the premium because premiums stop at year $n$ while benefits end there too.

## Net premium with limited premium payment period

Limited-premium policies decouple the benefit period from the premium payment period. If a whole-life benefit of $B$ is paid for premiums over only $h$ years, equivalence is $P\ddot a_{x:\overline{h}|}=B A_x$, so $P=B A_x/\ddot a_{x:\overline{h}|}$. With $B=100{,}000$, $A_x=0.30$ and a ten-year limited annuity-due of 7.5, the limited annual premium is $4{,}000$. The premium is higher than the whole-life level premium because the same benefit value is spread over fewer expected premium payments. If the premium-paying period exceeds the benefit period, the formula must be adjusted or else the policy overfunds.

## Definition and notation

The equivalence principle requires $\mathrm{E}[\text{PV premiums at issue}]=\mathrm{E}[\text{PV benefits at issue}]$ under the policy's mortality and interest assumptions. For a level annual net premium $P$ payable while alive for $h$ years on a benefit with actuarial present value $B A$, the equation is $P\ddot a_{x:\overline{h}|}=B A$, giving $P=B A/\ddot a_{x:\overline{h}|}$. All annuity and insurance factors must come from the same survival model and interest rate, and the premium payment period must have positive expected present value $\ddot a_{x:\overline{h}|}>0$.

## Assumptions and scope

- Mortality, interest and benefit timing are fixed and known at issue, with no expense loading or profit margin in the net premium.
- Premiums are level and payable at the start of each policy year while the insured is alive and within the premium-paying period.
- Benefits are paid according to the contract's death or maturity timing, and no policy fees or surrender values are included in the net calculation.
- The annuity-due denominator must be strictly positive; if survival is zero or the payment period is empty, equivalence cannot determine a finite premium.

## Derivation

Let $L$ denote the present value of future benefits minus future net premiums at issue. Equivalence requires $\mathrm{E}[L]=0$. For a benefit with expected present value $B A$ and level premiums of $P$ payable at the start of each year while alive for $h$ years, the expected present value of premiums is $P\sum_{k=0}^{h-1}v^k{}_k p_x=P\ddot a_{x:\overline{h}|}$. Setting $\mathrm{E}[L]=B A-P\ddot a_{x:\overline{h}|}=0$ and solving gives $P=B A/\ddot a_{x:\overline{h}|}$. For whole-life premiums, set $h=\infty$; for term insurance, replace $A$ by the term insurance value and $\ddot a$ by the matching temporary annuity-due.

## Worked example

Consider a whole-life policy on a life aged $x$ with $B=100{,}000$, whole-life insurance value $A_x=0.30$ and whole-life annuity-due $\ddot a_x=12$. The net level annual premium is $P=100{,}000(0.30)/12=2{,}500$. If the policy instead pays benefits only for ten years with $A^1_{x:\overline{10}|}=0.08$ and $\ddot a_{x:\overline{10}|}=8$, then $P=100{,}000(0.08)/8=1{,}000$. If the whole-life benefit is kept but premiums are limited to ten years with $\ddot a_{x:\overline{10}|}=7.5$, the premium rises to $P=100{,}000(0.30)/7.5=4{,}000$. In each case, multiplying the premium by the matching annuity-due returns the benefit value: $2{,}500(12)=30{,}000$, $1{,}000(8)=8{,}000$ and $4{,}000(7.5)=30{,}000$.

## Counterexample

Using the whole-life annuity-due to price a term policy violates equivalence over the actual policy period. If a ten-year term policy with benefit value $8{,}000$ is priced with a whole-life annuity-due of 12 instead of the ten-year value 8, the proposed premium is $8{,}000/12=666.67$, but the present value of ten years of premiums is only $666.67(8)=5{,}333.33$, leaving a $2{,}666.67$ shortfall. Another failure is to divide by an annuity-due that includes years after the premium period; that understates the premium and creates a policy that cannot fund its benefits on an expected basis.

## Common mistake

A common mistake is to mix a net premium formula with a gross premium denominator or to use the annuity-immediate instead of the annuity-due. Since premiums are paid at the start of the year, the denominator should be $\ddot a$, not $a=\ddot a-1$. Dividing by $a$ instead of $\ddot a$ overstates the premium because it removes the first premium payment from the expected present value. Another error is to forget the face amount $B$ and report the premium per unit of benefit when a currency premium was requested.

## Related concepts

This lesson builds on Annuity-insurance identity and continuous annuities. It provides the foundation for Future loss-at-issue random variable.
