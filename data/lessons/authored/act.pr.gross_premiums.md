# Gross premiums, expenses and profit loading

Gross premiums include the net cost of benefits plus margins for expenses, commissions, taxes and profit. The gross premium equation balances the present value of all premiums against the present value of benefits and expenses, often with expenses split into per-policy amounts and percentages of premium. Solving the balance equation for the premium gives the premium actually charged to policyholders.

## Gross premium with percent commission and fixed expenses

Suppose a policy with face amount $B$ and insurance value $A$ has annual annuity-due $\ddot a$, initial expense $E_0$ at issue, fixed annual expense $e$ and commission $c$ as a fraction of each premium. Equating present values gives $G\ddot a=B A+E_0+(e+cG)\ddot a$, which rearranges to $G=(B A+E_0+e\ddot a)/((1-c)\ddot a)$. The factor $(1-c)$ in the denominator reflects that each premium dollar simultaneously funds benefits and costs, while only $1-c$ is available net of commission. With $B=100{,}000$, $A=0.30$, $\ddot a=12$, $E_0=2{,}000$, $e=200$ and $c=0.10$, the gross premium is $(30{,}000+2{,}000+2{,}400)/((0.90)(12))=34{,}400/10.8=3{,}185.19$.

## Gross premium with target profit margin

When expenses and profit are specified as percentages of premium with no fixed amounts, the gross premium equation is $G\ddot a=B A+(c+r)G\ddot a$, where $c$ is the expense ratio and $r$ the target profit margin. Solving gives $G=B A/((1-c-r)\ddot a)$. For $B=100{,}000$, $A=0.30$, $\ddot a=12$, $c=0.10$ and $r=0.05$, the gross premium is $30{,}000/((0.85)(12))=30{,}000/10.2=2{,}941.18$. The combined load $c+r=0.15$ means 15 percent of each premium is diverted from benefit funding, so the denominator shrinks by a factor of 0.85 and the premium rises relative to the net premium of $2{,}500$.

## Gross premium for term insurance with acquisition expense

For term insurance with a short premium period, the same balance includes acquisition expenses spread over the temporary annuity-due. If $B=100{,}000$, term insurance value $A^1_{x:\overline{n}|}=0.08$, temporary annuity-due $\ddot a_{x:\overline{n}|}=8$, initial expense $E_0=1{,}500$ and annual fixed expense $e=150$, then $G=(B A^1_{x:\overline{n}|}+E_0+e\ddot a_{x:\overline{n}|})/\ddot a_{x:\overline{n}|}$. Substituting gives $G=(8{,}000+1{,}500+1{,}200)/8=10{,}700/8=1{,}337.50$. The initial expense alone adds $E_0/\ddot a=187.50$ per year on top of the net premium and recurring expense.

## Definition and notation

The gross premium balance equation is $\mathrm{E}[\text{PV gross premiums}]=\mathrm{E}[\text{PV benefits}]+\mathrm{E}[\text{PV expenses and margins}]$. For a level gross premium $G$, benefit present value $B A$, annuity-due $\ddot a$, initial expense $E_0$, fixed annual expense $e$ and proportional loading terms $c$ (commission) and $r$ (profit margin), the general equation is $G\ddot a=B A+E_0+(e+(c+r)G)\ddot a$. Solving requires $1-c-r>0$ and $\ddot a>0$; otherwise no positive finite premium exists.

## Assumptions and scope

- All premiums, expenses and benefits are evaluated at the same issue date using consistent survival and interest assumptions unless expense timing explicitly differs.
- Expense percentages apply to each gross premium and fixed expenses are incurred while the policy remains in force according to the stated pattern.
- Initial expenses occur at issue and are not persisted; renewal expenses and commissions may depend on premium or duration as specified.
- A finite positive solution requires the total proportional loading $c+r<1$ and a strictly positive annuity-due.

## Derivation

Start with the present value identity for one policy: expected premiums plus any initial contribution equal expected benefits plus expenses and profit. For level annual premiums $G$ payable while alive over the premium period, the expected premium value is $G\ddot a$. Benefits contribute $B A$, initial expenses $E_0$, annual fixed expenses $e\ddot a$, commission $cG\ddot a$ and profit margin $rG\ddot a$. Combining gives $G\ddot a=B A+E_0+e\ddot a+(c+r)G\ddot a$. Move the $G$ terms to the left and factor: $G(1-c-r)\ddot a=B A+E_0+e\ddot a$. Dividing by $(1-c-r)\ddot a$ yields the gross premium formula. Each simplification in the sections is this equation with the unused terms set to zero.

## Worked example

Consider a whole-life policy with $B=100{,}000$, $A=0.30$ and $\ddot a=12$. First take $E_0=2{,}000$, $e=200$, $c=0.10$ and no profit margin. Then $G\ddot a=30{,}000+2{,}000+200(12)+0.10G(12)$, so $0.90(12)G=34{,}400$ and $G=3{,}185.19$. If instead expenses and profit are purely proportional with $c=0.10$ and $r=0.05$ and no fixed amounts, $G=30{,}000/((0.85)(12))=2{,}941.18$. Finally for a term policy with $B A^1=8{,}000$, $\ddot a=8$, $E_0=1{,}500$ and $e=150$, the gross premium is $(8{,}000+1{,}500+1{,}200)/8=1{,}337.50$. In each case multiplying the premium by the annuity-due returns the benefit value plus expenses.

## Counterexample

If $c+r\ge1$, the gross premium formula has a zero or negative denominator and no positive finite premium can fund the contract. For example with $c=0.70$ and $r=0.30$, each premium dollar is entirely consumed by commission and profit target, leaving nothing for benefits. A second failure is ignoring expenses in the premium but then subtracting them from surplus; this creates an immediate expected loss even though the net premium satisfied equivalence. Finally, treating initial expenses as a percentage of premium is wrong when they are fixed per policy, because dividing by $(1-c-r)$ would not recover a fixed dollar acquisition cost.

## Common mistake

A common mistake is to put the commission addition in the numerator as $(1+c)$ instead of subtracting $c$ from the denominator. Because commission is a fraction of the premium itself, $cG\ddot a$ must move to the left side, giving $(1-c)$ in the denominator; using $(1+c)$ understates the gross premium. Another frequent error is applying the profit margin to benefits rather than to premium or mixing the net premium with a gross expense ratio; the load percentage must multiply the same gross premium being solved for.

## Related concepts

This lesson builds on Future loss-at-issue random variable. It provides the foundation for Cash-flow profit testing and asset shares.
