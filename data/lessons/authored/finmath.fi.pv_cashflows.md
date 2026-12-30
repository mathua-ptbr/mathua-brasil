# Present value, annuities and net present value

A dollar received later is worth less than a dollar today because it can be invested at a positive rate. Present value converts dated cash flows to a common time-zero basis, an annuity sums a regular stream of equal payments, and net present value compares the present value of inflows with the initial outlay.

## Present value and annuities: definition and assumptions

Let $r>-1$ be the annual discount rate written as a decimal and let $t\ge 0$ be a date in years. The discount factor at date $t$ is
$$d(t)=\frac{1}{(1+r)^t}.$$
For dated cash flows $C_t$ at $t=0,1,\dots,n$, the present value is $PV=\sum_{t=0}^{n} C_t d(t)$ and the net present value of an investment with initial outlay $C_0<0$ is $NPV=-C_0+\sum_{t=1}^{n} C_t d(t)$. An ordinary annuity pays $C$ at the end of each year for $n\ge 1$ years, with $C$ constant and $r\ne 0$, and has
$$PV_{\text{ann}}=C\frac{1-(1+r)^{-n}}{r}.$$
At $r=0$ the annuity value is the undiscounted sum $nC$. The formula requires a finite horizon $n$ and positive payments; for a perpetuity the limit is $C/r$ when $r>0$.

## Present value and annuities: derivation and core formulas

Discounting one cash flow means dividing by the growth factor $(1+r)^t$, which is the inverse of the compounding formula. For an ordinary annuity, discounting each payment gives $C/(1+r)+C/(1+r)^2+\cdots+C/(1+r)^n$, a finite geometric series with first term $C/(1+r)$ and ratio $1/(1+r)$. Summing the geometric series gives
<!-- verify: nested bracketed fraction misparsed by the sampler; manual geometric-series algebra cancels the 1/(1+r) factor -->
$$C\frac{1/(1+r)\left[1-(1+r)^{-n}\right]}{1-1/(1+r)}=C\frac{1-(1+r)^{-n}}{r}.$$
For an investment, accepting a project when $NPV>0$ is equivalent to earning more than the opportunity cost $r$; rejecting when $NPV<0$ is equivalent to destroying value at that discount rate.

## Present value and annuities: worked example and boundary cases

A project costs 1200 dollars today and pays 500 dollars after one year and 700 dollars after two years at a discount rate of 5 percent. The present value of the inflows is
$$PV=\frac{500}{1.05}+\frac{700}{1.05^2}=1111.11\text{ dollars},$$
so the net present value is $NPV=1111.11-1200=-88.89$ dollars, and the project destroys value at a 5 percent hurdle rate. As a second check, an ordinary annuity paying 200 dollars for 5 years at 4 percent has
$$PV_{\text{ann}}=200\frac{1-1.04^{-5}}{0.04}=890.36\text{ dollars}.$$
When the rate is 0, the annuity value collapses to $5\times 200=1000$ dollars; as $n\to\infty$ with $r>0$ it approaches $200/0.04=5000$ dollars.

## Counterexample and common pitfalls

The claim that a positive undiscounted surplus guarantees a positive net present value is false. Consider an investment costing 1000 dollars today that returns 1050 dollars in one year, evaluated at a 10 percent discount rate. The undiscounted surplus is $+50$ dollars, but the present value of the inflow is $1050/1.10\approx 954.55$ dollars, so $NPV\approx -45.45$ dollars. The example satisfies every condition of the NPV formula and shows that the timing of cash flows changes the decision.

### Common mistake

Learners often apply the ordinary-annuity formula to an annuity due that pays at the beginning of each period, which omits one period of compounding; such a cash flow is worth $PV_{\text{ann}}(1+r)$. Another common error is discounting the time-zero outlay $C_0$ even though it is already at $t=0$, or using a nominal rate with annual periods without matching the frequency.

## Related concepts

This lesson uses the discounting conventions from discrete and continuous compounding. It is the foundation for bond pricing, yield to maturity, duration, net present value capital budgeting and the no-arbitrage pricing formulas in the derivatives lessons.
