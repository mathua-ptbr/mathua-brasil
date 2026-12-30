# Prospective policy values and net premium reserves

A policy reserve is the amount the insurer must hold to meet future obligations on policies already in force. The prospective method values future benefits minus future premiums at the valuation date, using current assumptions about mortality and interest. It is the standard statutory and accounting measure for net premium reserves and connects directly to the loss-at-issue random variable.

## Prospective net premium reserve with given premium

The prospective net premium reserve at duration $t$ for a whole-life policy is ${}_tV=B A_{x+t}-P\ddot a_{x+t}$, where $B$ is the face amount, $A_{x+t}$ is the future whole-life insurance value for an attained age $x+t$ and $\ddot a_{x+t}$ is the future annuity-due, and $P$ is the annual net premium fixed at issue. With $B=100{,}000$, future $A=0.40$, future $\ddot a=10$ and $P=3{,}500$, the reserve is $40{,}000-35{,}000=5{,}000$. If assets exceed this liability the insurer has surplus; if assets fall short the reserve reveals a deficiency. The reserve grows generally with duration as future premiums become fewer relative to remaining benefits.

## Prospective reserve for term insurance

For term insurance the prospective reserve uses the remaining term factors: ${}_tV^1=B A^1_{x+t:\overline{n-t}|}-P\ddot a_{x+t:\overline{n-t}|}$. If at duration $t$ the remaining term insurance value is 0.10 per unit on $B=50{,}000$, the remaining annuity-due is 7 and the annual premium is $P=500$, then the reserve is $50{,}000(0.10)-500(7)=5{,}000-3{,}500=1{,}500$. Notice that both the mortality factor and the annuity factor are for the remaining term $n-t$, not the original term $n$; using original factors mixes past and future coverage.

## Prospective reserve from issue equivalence

The prospective reserve can be computed from issue equivalence without a separately supplied premium. If at issue $B=100{,}000$, $A_0=0.30$ and $\ddot a_0=12$, then $P=100{,}000(0.30)/12=2{,}500$. At duration $t$ with future $A_t=0.35$ and $\ddot a_t=9$, the reserve is ${}_tV=100{,}000(0.35)-2{,}500(9)=35{,}000-22{,}500=12{,}500$. This calculation shows explicitly that the reserve is the future obligation after subtracting the expected present value of the fixed premium stream. Changing valuation assumptions changes both $A_t$ and $\ddot a_t$ while the contractual premium $P$ remains fixed, producing a different reserve.

## Definition and notation

At policy duration $t$, the prospective net premium reserve is ${}_tV=\mathrm{E}[\text{PV future benefits}-\text{PV future net premiums}\mid T_x>t]$ evaluated with the valuation mortality and interest assumptions. For whole life with level premium $P$ and face amount $B$, ${}_tV=B A_{x+t}-P\ddot a_{x+t}$. For term insurance the reserve is ${}_tV^1=B A^1_{x+t:\overline{n-t}|}-P\ddot a_{x+t:\overline{n-t}|}$. The reserve is defined conditional on survival to $t$ and requires well-defined future insurance and annuity factors at attained age $x+t$.

## Assumptions and scope

- Valuation mortality and interest are specified at duration $t$ and may differ from pricing assumptions, while the contractual premium $P$ is fixed at issue.
- Premiums and benefits follow the policy contract, with future premiums paid at the start of each year while the policy remains in force.
- The reserve is a prospective conditional expectation given survival to duration $t$, so past experience does not affect the formula except through the fixed premium.
- For term insurance the remaining benefit and premium periods shrink to $n-t$, and reserves require $t\le n$.

## Derivation

Condition on survival to time $t$. At that date the present value of future benefits for a whole-life policy is $B Z_t$ where $Z_t=v^{K_{x+t}+1}$ for the remaining lifetime, and the present value of future net premiums is $P\sum_{j=0}^{K_{x+t}}v^j=P\ddot a_{\overline{K_{x+t}+1}|}$. Taking conditional expectations gives ${}_tV=B\mathrm{E}[Z_t]-P\mathrm{E}[\ddot a_{\overline{K_{x+t}+1}|}]=B A_{x+t}-P\ddot a_{x+t}$. For term insurance restrict both the benefit indicator and premium sum to the remaining term $n-t$, giving the temporary factors. If $P$ is not given, derive it from issue equivalence $P=B A_{x}/\ddot a_{x}$ and substitute into the prospective formula.

## Worked example

Take a whole-life policy with $B=100{,}000$, issue factors $A_0=0.30$ and $\ddot a_0=12$, so the net premium is $P=100{,}000(0.30)/12=2{,}500$. At duration $t=10$, suppose future factors are $A_{10}=0.35$ and $\ddot a_{10}=9$. The prospective reserve is ${}_{10}V=100{,}000(0.35)-2{,}500(9)=35{,}000-22{,}500=12{,}500$. For a term policy with remaining insurance value 0.10 per unit, remaining annuity-due 7, face $50{,}000$ and premium $P=500$, the reserve is $50{,}000(0.10)-500(7)=1{,}500$. As a check, if the future annuity-due were zero the reserve would equal the full future benefit value.

## Counterexample

Using issue-age factors at duration $t$ instead of attained-age factors overstates or understates the reserve. For the whole-life example, using $A_0=0.30$ and $\ddot a_0=12$ at duration 10 gives $30{,}000-2{,}500(12)=0$, whereas the correct attained-age reserve is $12{,}500$; the issue factors describe a policy just issued, not one already in force. Another failure is to insert a gross premium $G$ into the prospective net premium reserve while also using net benefit values; the resulting reserve mixes incompatible funding assumptions and is neither a net premium reserve nor a gross premium policy value.

## Common mistake

A common mistake is to calculate the reserve as past premiums minus past claims, which is the retrospective method and equals the prospective reserve only under specific equivalence assumptions. Another error is to apply the factor $\ddot a_{x+t}$ with the original age $x$ instead of attained age $x+t$; the policyholder has aged and the future annuity starts from the current valuation date. Finally, for term insurance learners sometimes forget to shorten the term to $n-t$, leaving a reserve that includes coverage beyond the contract maturity.

## Related concepts

This lesson builds on Future loss-at-issue random variable. It provides the foundation for Retrospective reserves and equivalence equality and Recursive reserve relations and net amount at risk.
