# Life annuities-due and annuities-immediate

A life annuity converts a lump sum into a stream of payments contingent on survival. Payments at the start of each year define an annuity-due, while payments at the end of each year define an annuity-immediate. The actuarial present value of both is a discounted survival sum; the only difference between them is the timing of the first payment, which makes the immediate annuity exactly one payment smaller than the annuity-due.

## Whole-life annuity-due present value

A whole-life annuity-due on a life aged $x$ pays one unit at times $0,1,2,\dots$ as long as the life survives to each payment date. Its present value is $Y=\sum_{k=0}^{K_x}v^k$ and its actuarial present value is $\ddot a_x=\mathrm{E}[Y]=\sum_{k=0}^\infty v^k\,{}_k p_x$. Under constant annual survival $p$ this is $\sum_{k=0}^\infty(pv)^k=1/(1-pv)$ for $0\le p<1$ and $i>-1$. For $p=0.9$ and $i=0.05$, $pv=6/7$ and $\ddot a_x=7$. The annuity-due includes a payment at issue, so even if death occurs in the first year the policyholder has received one payment.

## Annuity-immediate from annuity-due

A whole-life annuity-immediate pays one unit at times $1,2,3,\dots$ while the life survives. Its present value is $\sum_{k=1}^{K_x}v^k$, so its actuarial present value is $a_x=\ddot a_x-1$ because the only difference from the annuity-due is the certain payment at time zero. Under constant survival $a_x=pv/(1-pv)$. With $p=0.9$, $i=0.05$, $a_x=6$. Equivalently $a_x=v({}_1 p_x)(1+\ddot a_{x+1})$; at constant survival this becomes $vp(1/(1-pv))=pv/(1-pv)$.

## Temporary life annuity-due

A temporary life annuity-due of term $n$ pays one unit at times $0,1,\dots,n-1$ while the life survives, giving $\ddot a_{x:\overline{n}|}=\sum_{k=0}^{n-1}v^k{}_k p_x$. Under constant survival this is $(1-(pv)^n)/(1-pv)$. For $p=0.9$, $i=0.05$, $n=10$, $(pv)^{10}=(6/7)^{10}=0.214058$ and $\ddot a_{x:\overline{10}|}=7(1-0.214058)=5.501592$. As $n\to\infty$ the temporary annuity approaches the whole-life annuity-due, and as $n=1$ it pays only the issue payment of one.

## Definition and notation

For a life aged $x$ and annual effective interest rate $i>-1$ with $v=1/(1+i)$, the whole-life annuity-due actuarial present value is $\ddot a_x=\sum_{k=0}^\infty v^k{}_k p_x$, the whole-life annuity-immediate is $a_x=\sum_{k=1}^\infty v^k{}_k p_x$, and the $n$-year temporary annuity-due is $\ddot a_{x:\overline{n}|}=\sum_{k=0}^{n-1}v^k{}_k p_x$. For $n\ge1$ the temporary sum is finite whenever $v$ and the survival probabilities are well defined, while infinite sums require convergence.

## Assumptions and scope

- Payment amounts are level and equal to one unit, with payments only while the annuitant is alive at the payment date.
- Annuity-due payments occur at times $0,1,\dots$ and annuity-immediate payments occur at times $1,2,\dots$ with no payment at issue.
- The annual effective interest rate is constant and known, and survival probabilities are conditional on being alive at each payment date.
- The closed form $1/(1-pv)$ requires constant annual survival $p$ with $0\le p<1$ and $i>-1$; at $p=1$ and $i=0$ the series diverges.

## Derivation

For the annuity-due, condition on the number of survival payments: payment at time $k$ occurs with probability ${}_k p_x$ and has present value $v^k$, so linearity of expectation gives $\ddot a_x=\sum_{k\ge0}v^k{}_k p_x$. Under constant survival ${}_k p_x=p^k$, and the geometric series sums to $1/(1-pv)$. The annuity-immediate omits the time-zero payment, so $a_x=\sum_{k\ge1}v^k{}_k p_x=\ddot a_x-1=pv/(1-pv)$. The temporary annuity-due truncates the same sum at $n$ payments, giving the finite geometric sum $(1-(pv)^n)/(1-pv)$.

## Worked example

Let $p=0.9$ and $i=0.05$, so $v=20/21=0.952381$ and $pv=6/7=0.857143$. The whole-life annuity-due is $\ddot a_x=1/(1-6/7)=7.0$, and the whole-life annuity-immediate is $a_x=7-1=6.0$. For a ten-year temporary annuity-due, $(6/7)^{10}=0.214058$, so $\ddot a_{x:\overline{10}|}=7(1-0.214058)=5.501592$. As a check, the difference between the ten-year and infinite annuity-due is $7-5.501592=1.498408=7(0.214058)$, the discounted value of payments after year ten.

## Counterexample

The relation $a_x=\ddot a_x-1$ assumes both annuities have the same mortality and interest assumptions and differ only in the timing of the first payment. If an annuity-immediate has a longer guaranteed payment period or a different indexation, subtracting one is invalid. Another failure is using $1/(1-pv)$ when $p=1$ and $i=0$: then $v=1$ and $pv=1$, so the geometric series diverges and the actuarial present value is infinite. Even with $p<1$, if the interest rate is negative enough that $pv\ge1$ the sum can diverge or change sign, so the condition $pv<1$ must be checked.

## Common mistake

A common error is to write the annuity-immediate as $\ddot a_x-1$ but then discount it again by $v$, or to forget that $a_x$ is not simply $v\ddot a_x$. Under constant survival $v\ddot a_x=vp/(1-pv)=a_x$, so both happen to agree there, but for general mortality $v\ddot a_x=v\sum_{k\ge0}v^k{}_k p_x=\sum_{k\ge0}v^{k+1}{}_k p_x$, whereas $a_x=\sum_{k\ge1}v^k{}_k p_x$; the coefficients differ at time $k$ by survival from issue to $k$ versus paying at $k$ and including mortality between times. The correct relation for general mortality is $a_x=\ddot a_x-1$.

## Related concepts

This lesson builds on Whole-life insurance present value. It provides the foundation for Annuity-insurance identity and continuous annuities and Increasing and decreasing insurances and annuities.
