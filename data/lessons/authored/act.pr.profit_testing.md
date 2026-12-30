# Cash-flow profit testing and asset shares

Profit testing projects the cash flows of an insurance policy year by year and measures profitability after expenses, claims, reserve increases and investment income. The profit signature records expected profit at the end of each projection year, and discounting it at a risk discount rate gives the present value of profit. Asset shares track the accumulation of premiums and investment income attributable to policies still in force.

## Annual profit from reserve roll-forward

In a one-year profit project, the insurer starts with reserve $V_0$, receives gross premium $G$, pays expense $E$, and earns interest at rate $i$ on the net fund. At year end it pays death claims $qB$ and must set up ending reserve $V_1$ for survivors. The annual profit is $({V_0+G-E})(1+i)-qB-(1-q)V_1$. With $V_0=1{,}000$, $G=1{,}500$, $E=100$, $i=0.05$, $q=0.02$, $B=50{,}000$ and $V_1=1{,}100$, the fund before claims is $2{,}400(1.05)=2{,}520$; death claims are $0.02(50{,}000)=1{,}000$ and reserve requirement is $0.98(1{,}100)=1{,}078$, leaving profit 442.

## Present value of profit signature

The profit signature lists the expected profit emerging at the end of each year. If a three-year projection has profits $pr_1=500$, $pr_2=400$ and $pr_3=300$, and the risk discount rate is $i=0.06$, the present value of the profit signature is $pr_1v+pr_2v^2+pr_3v^3$ with $v=1/1.06$. Numerically this is $500/1.06+400/1.06^2+300/1.06^3=471.70+356.00+251.89=1{,}079.58$. The project is profitable at this discount rate because the present value is positive; changing the discount rate or assumption changes the value and the implied internal rate of return.

## Asset share roll-forward per surviving policy

An asset share tracks the accumulated amount per surviving policy from premiums and investment returns minus expenses and claims. Starting with asset share $AS_0$ at the beginning of the year, the end-of-year asset share per survivor is $AS_1=((AS_0+G-E)(1+i)-qB)/(1-q)$. With $AS_0=100$, $G=150$, $E=10$, $i=0.05$, $q=0.02$ and $B=1{,}000$, the fund after interest is $(240)(1.05)=252$, death claims are $0.02(1{,}000)=20$, and dividing the remaining 232 by 0.98 gives $AS_1=236.73$. Comparing the asset share with the reserve or surrender value reveals whether the policy is generating surplus.

## Definition and notation

Annual profit in a one-year profit test is $\Pi=({V_0+G-E})(1+i)-qB-(1-q)V_1$, where $V_0$ and $V_1$ are beginning and ending reserves, $G$ is gross premium, $E$ is expense, $q$ is one-year death probability, $B$ is death benefit and $i$ is the earned interest rate. The profit signature is the sequence of expected annual profits, and its present value is $\sum_{t\ge1}pr_t v_t$ at the chosen discount factors. The asset share per survivor after one year is $AS_1=((AS_0+G-E)(1+i)-qB)/(1-q)$, requiring $q<1$.

## Assumptions and scope

- Cash flows occur at the stated times within each projection year, with premium and expenses at the start and claims and reserve at the end.
- Interest is credited at a deterministic rate $i$ on the net fund, and mortality follows one-year probabilities conditional on survival to the year start.
- The profit is expected profit under the assumed experience, not a random outcome; sensitivity analysis varies assumptions separately.
- The asset-share denominator $1-q$ must be positive, and all policies in the cohort are homogeneous with respect to the projected cash flows.

## Derivation

At the start of the year the insurer holds $V_0$, collects $G$ and pays $E$, leaving $V_0+G-E$. Investing at rate $i$ produces $({V_0+G-E})(1+i)$ at year end before claims and reserve transfers. With probability $q$ the policyholder dies and the insurer pays $B$, contributing expected claims $qB$; with probability $1-q$ the policy survives and requires reserve $V_1$, contributing $(1-q)V_1$. Profit is the residual after subtracting both expected outflows. For the asset share, divide the same residual per policy by the survival probability $1-q$ so that it is expressed per surviving policy; this matches accumulating a fund over the survivors only. The present value of the profit signature discounts each year's expected profit by the risk discount factors.

## Worked example

One-year project: $V_0=1{,}000$, $G=1{,}500$, $E=100$, $i=0.05$, $q=0.02$, $B=50{,}000$ and $V_1=1{,}100$. The net fund is $2{,}400$ and grows to $2{,}520$. Expected claims are $0.02(50{,}000)=1{,}000$, and the expected reserve transfer is $0.98(1{,}100)=1{,}078$. Profit is $2{,}520-1{,}000-1{,}078=442$. For the profit signature with $pr_1=500$, $pr_2=400$, $pr_3=300$ and $i=0.06$, $v=0.943396$ and the present value is $500v+400v^2+300v^3=471.70+356.00+251.89=1{,}079.58$. For the asset share with $AS_0=100$, $G=150$, $E=10$, $i=0.05$, $q=0.02$ and $B=1{,}000$, the result is $(252-20)/0.98=236.73$.

## Counterexample

Using a single deterministic interest rate and expected mortality in a profit test ignores the variability of outcomes, so a positive expected present value does not guarantee solvency in adverse scenarios. For instance, if mortality is $q=0.02$ in the projection but an epidemic raises it to 0.10 while the reserve and premium are fixed, annual profit in the example falls by $0.08(50{,}000)=4{,}000$ for claims plus the change in reserve transfer, turning the 442 profit deeply negative. Another misuse is to discount profits at the investment rate earned on assets; if liabilities are risky, the risk discount rate must include a risk margin and cannot equal the asset earning rate without justification.

## Common mistake

A common mistake is to omit the change in reserves from annual profit, counting only premium minus claims and expenses. That ignores the liability created for surviving policies and overstates early profit. Another error is to divide by survival probability twice in the asset-share calculation or to forget the denominator entirely; the per-survivor asset share requires dividing the surplus fund by $1-q$ after subtracting claims. Finally, profit testing must use cash-flow timing consistent with interest crediting: multiplying by $(1+i)$ after subtracting claims understates investment income on the fund.

## Related concepts

This lesson builds on Gross premiums, expenses and profit loading and Recursive reserve relations and net amount at risk. It supports later risk aggregation and capital applications in the domain.
