# Retrospective reserves and equivalence equality

The retrospective reserve accumulates the premiums actually paid, minus benefits actually paid, from issue to the valuation date and divides by the surviving fund. Under the equivalence principle and consistent assumptions it equals the prospective reserve. The retrospective viewpoint is useful for analysis of surplus, policyholder dividends and the cost of insurance over a policy's history.

## Retrospective reserve from past premiums and benefits

At duration $t$, past net premiums have present value at issue $P\ddot a_{x:\overline{t}|}$ and past death benefits have present value $B A^1_{x:\overline{t}|}$. Their difference is the accumulated fund attributable to the cohort. Dividing by the $t$-year pure endowment factor ${}_t E_x=v^t{}_t p_x$ converts the issue-date present value into an amount per survivor at duration $t$: ${}_tV^{\text{retro}}=(P\ddot a_{x:\overline{t}|}-B A^1_{x:\overline{t}|})/{}_t E_x$. With $P=2{,}500$, past annuity-due 5, $B=100{,}000$, past term insurance 0.03 and ${}_t E_x=0.60$, this is $(12{,}500-3{,}000)/0.60=15{,}833.33$.

## t-year pure endowment factor

The divisor ${}_t E_x=v^t{}_t p_x$ is the present value of one unit payable at duration $t$ contingent on survival, also called the pure endowment factor. It discounts for $t$ years and multiplies by the probability of surviving from issue to $t$. Under constant annual survival $p$ and interest $i$, ${}_t E_x=(pv)^t$. With $p=0.9$, $i=0.05$ and $t=5$, $pv=6/7$ and ${}_5 E_x=(6/7)^5=0.462664$. The factor is always between zero and one for $p<1$ and $i>0$.

## Accumulated premiums per survivor

The accumulated value per survivor of past premiums alone is $P\ddot a_{x:\overline{t}|}(1+i)^t/{}_t p_x$, because multiplying the issue-date present value by $(1+i)^t$ moves it to duration $t$ and dividing by survival probability expresses it per surviving policy. With $P=2{,}500$, past annuity-due 5, $i=0.05$ and survival probability 0.90, the accumulated premiums per survivor are $2{,}500(5)(1.05)^5/0.90=12{,}500(1.276282)/0.90=17{,}726.13$. Subtracting the accumulated cost of past death benefits per survivor gives the retrospective reserve; equality with the prospective reserve holds when the premium satisfies equivalence at issue.

## Definition and notation

The retrospective reserve at duration $t$ is ${}_tV^{\text{retro}}=(\mathrm{E}[\text{PV past premiums}]-\mathrm{E}[\text{PV past benefits}])/{}_tE_x$, where ${}_tE_x=v^t{}_t p_x$ is the pure endowment factor. For whole-life insurance with level premium $P$, face $B$ and past term value $A^1_{x:\overline{t}|}$, this is $(P\ddot a_{x:\overline{t}|}-B A^1_{x:\overline{t}|})/{}_tE_x$. The accumulated premiums per survivor are $P\ddot a_{x:\overline{t}|}(1+i)^t/{}_t p_x$. The formula requires ${}_tE_x>0$ and a survival probability strictly positive at duration $t$.

## Assumptions and scope

- Past premiums and benefits are valued using the same mortality and interest assumptions as the prospective reserve, for the equivalence equality to hold exactly.
- The premium $P$ is the net premium determined at issue, and past benefits consist only of death benefits paid within the first $t$ years.
- The pure endowment factor ${}_tE_x$ is strictly positive so division is defined; this excludes zero survival probability at duration $t$.
- Expenses, lapses and surrender benefits are excluded from the net retrospective reserve unless they are explicitly incorporated into the model.

## Derivation

At issue, the present value of premiums received during the first $t$ years is $P\sum_{k=0}^{t-1}v^k{}_k p_x=P\ddot a_{x:\overline{t}|}$. The present value of death benefits paid during those years is $B\sum_{k=0}^{t-1}v^{k+1}{}_k p_x q_{x+k}=B A^1_{x:\overline{t}|}$. Their difference is the accumulated fund at issue date. To convert to a per-survivor amount at time $t$, accumulate at interest to time $t$ and divide by the probability of survival: multiply by $(1+i)^t/{}_t p_x=1/{}_tE_x$. This gives the retrospective reserve formula. Under equivalence, the prospective and retrospective reserves are equal because both express the same zero expected loss at issue rearranged conditionally on survival to $t$.

## Worked example

Let $P=2{,}500$, past annuity-due $\ddot a_{x:\overline{t}|}=5$, $B=100{,}000$, past term insurance $A^1_{x:\overline{t}|}=0.03$ and pure endowment factor ${}_tE_x=0.60$. The numerator is $2{,}500(5)-100{,}000(0.03)=12{,}500-3{,}000=9{,}500$, so the retrospective reserve is $9{,}500/0.60=15{,}833.33$. If $p=0.9$, $i=0.05$ and $t=5$, the pure endowment factor is $(6/7)^5=0.462664$. For accumulated premiums per survivor with $P=2{,}500$, annuity-due 5, $i=0.05$ and ${}_5p_x=0.90$, the value is $2{,}500(5)(1.05)^5/0.90=17{,}726.13$. Dividing the reserve by the pure endowment factor and multiplying by survival and accumulation recovers the net accumulated fund.

## Counterexample

The retrospective and prospective reserves are equal only when the same assumptions and equivalence premium are used. Suppose the actual premium is $P=2{,}000$ instead of the net premium $2{,}500$ in the example. The retrospective numerator becomes $2{,}000(5)-3{,}000=7{,}000$, giving $7{,}000/0.60=11{,}666.67$, while a prospective reserve using future factors consistent with equivalence may be larger; the gap measures the premium deficiency accumulated to date. Another failure is using ${}_t p_x$ instead of ${}_tE_x$ as divisor, which omits the interest accumulation $(1+i)^t$ and understates the per-survivor fund.

## Common mistake

A common error is to divide by survival probability alone rather than by the pure endowment factor $v^t{}_t p_x$; the latter both accumulates interest and adjusts for survivors, so omitting the interest factor gives values at issue date per survivor rather than at duration $t$. Another mistake is to use the face amount $B$ times the full insurance value $A_x$ instead of the past term value $A^1_{x:\overline{t}|}$ for benefits paid before $t$; deaths after $t$ have not yet generated claims and should not be subtracted in a retrospective accumulation to duration $t$.

## Related concepts

This lesson builds on Prospective policy values and net premium reserves. It supports later risk aggregation and capital applications in the domain.
