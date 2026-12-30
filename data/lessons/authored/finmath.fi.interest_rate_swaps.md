# Interest rate swaps and par swap rates

An interest rate swap exchanges a stream of fixed-rate payments for floating-rate payments on a notional principal. The par swap rate is the fixed rate that makes the swap worth zero at inception, and it is determined by the same discount factors that price fixed-income cash flows.

## Interest rate swaps and par swap rates: definition and assumptions

Consider a swap on notional $N>0$ with annual payment dates $t=1,\dots,n$ and discount factors $d_i=(1+s_i)^{-i}$ from a default-free zero curve. One party pays a fixed rate $c$ and receives a floating reference rate reset each period. The present value of the fixed leg is $Nc\sum_{i=1}^{n}d_i$. Under single-curve discounting the floating leg, viewed as a par floating-rate note, has value $N(1-d_n)$ for its coupon stream, so the value to the fixed-rate payer is
$$V_{\text{payer}}=N\left(1-d_n-c\sum_{i=1}^{n}d_i\right).$$
The par swap rate sets $V_{\text{payer}}=0$, giving
$$c=\frac{1-d_n}{\sum_{i=1}^{n}d_i}.$$
For a single settlement period this equals the corresponding simple forward rate. The formula assumes a single discount curve, no credit or basis spread, no optional termination and principal used only to define payments.

## Interest rate swaps and par swap rates: derivation and core formulas

A par floating-rate note pays the market reference rate and is worth its notional amount at a reset date; its coupon stream therefore has value $N-Nd_n$ once the principal repayment $Nd_n$ is separated out. The fixed-rate leg pays $Nc$ on each date, so its present value is $Nc\sum d_i$ and does not include principal because principal is not exchanged in a plain vanilla swap. Subtracting fixed from floating gives the payer value formula. Setting the value to zero and dividing by $N\sum d_i$ yields the par swap rate. Equivalently, value the swap as the difference between a fixed-rate note and a floating-rate note: both have principal $N$, and the $Nd_n$ terms cancel between the legs.

## Interest rate swaps and par swap rates: worked example and boundary cases

Suppose the one-year spot rate is 4 percent and the two-year spot rate is 5 percent, both annual. The discount factors are
$$d_1=\frac{1}{1.04}=0.96,\qquad d_2=\frac{1}{1.05^2}=0.91.$$
The two-year par swap rate is
$$c=\frac{1-d_2}{d_1+d_2}=4.98\text{ percent}.$$
If the fixed rate were set at 6 percent, the fixed-rate payer would have a negative value at inception because the fixed payments exceed the par rate. At the boundary where both spot rates are equal to 5 percent, the discount factors satisfy $1-d_2=0.05(d_1+d_2)$ for a flat curve and the par swap rate equals 5 percent; for $n=1$ the formula returns the one-year spot rate.

## Counterexample and common pitfalls

The assertion that the par swap rate equals the average of the spot rates is false. For $s_1=4$ percent and $s_2=5$ percent the average is 4.5 percent, but the par swap rate is approximately 4.98 percent. Entering a swap at 4.5 percent when the par rate is 4.98 percent gives the fixed-rate payer a positive initial value at the expense of the fixed-rate receiver, which is not an arbitrage because the receiver would reject the off-market trade. The example satisfies the single-curve hypotheses and shows why discount factors, not simple averages, determine the par rate.

### Common mistake

A common mistake is to confuse the fixed-rate payer with the floating-rate receiver: the fixed-rate payer gains when floating rates rise above the fixed rate, so the value is floating minus fixed. Another mistake is to include an exchange of principal at inception and maturity in a plain swap, which double-counts principal. After inception, a par swap does not remain worth zero when rates or the curve move, so its value must be recomputed from current discount factors.

## Related concepts

This lesson applies bootstrapped discount factors and forward rates to swap valuation. It connects to forward rate agreements, swap-curve construction, fixed-income duration hedging and short-rate models that calibrate to swap or swaption prices.
