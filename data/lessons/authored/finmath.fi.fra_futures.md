# Forward rate agreements and Eurodollar conventions

A forward rate agreement fixes an interest rate for a future accrual period, with cash settlement at the start of the period based on a reference rate. Eurodollar futures quote an implied money-market rate using the convention that the rate equals one hundred minus the quoted price, and both instruments use actual/360 day counts.

## Forward rate agreements and Eurodollar conventions: definition and assumptions

A forward rate agreement on notional $N>0$ covers an accrual period of $d$ days on an actual/360 basis, with fixed contract rate $r_k$ and realized reference rate $r_m$, both expressed as decimals. The long position receives floating and pays fixed, so its cash settlement at the start of the period is
$$S=\frac{N(r_m-r_k)\frac{d}{360}}{1+r_m\frac{d}{360}}.$$
The numerator is the accrual-period gain and the denominator discounts it from the end of the period back to settlement. For a Eurodollar futures contract with quoted price $Q$, the implied simple rate is $(100-Q)/100$ percent, and the implied 90-day interest on notional $N$ is
$$I=N\frac{100-Q}{100}\frac{90}{360}.$$
The money-market conventions assume linear accrual inside each period, no default, a single reference curve and, for comparing futures with forwards, the absence of convexity bias. A $t_2$-day spot rate $s_2$ and $t_1$-day spot rate $s_1$ imply the simple forward rate over $[t_1,t_2]$ by equating growth factors.

## Forward rate agreements and Eurodollar conventions: derivation and core formulas

Over an accrual period of $d$ days, simple interest accrues as $r\,d/360$. The long FRA receives the difference between floating and fixed interest, $N(r_m-r_k)d/360$, at the end of the period. Because the contract settles at the beginning, that amount is discounted by $1+r_m d/360$, giving the settlement formula. If the reference rate equals the contract rate the settlement is zero, and if the long position instead paid fixed and received floating the sign would reverse. For the implied forward rate, matching spot growth factors requires
$$\left(1+s_1\frac{d_1}{360}\right)\left(1+f\frac{d_2-d_1}{360}\right)=1+s_2\frac{d_2}{360},$$
which solves to $f=\left[\frac{1+s_2 d_2/360}{1+s_1 d_1/360}-1\right]\frac{360}{d_2-d_1}$. The Eurodollar interest formula is the direct linear accrual definition with $r=(100-Q)/100$ and $d=90$.

## Forward rate agreements and Eurodollar conventions: worked example and boundary cases

Take a forward rate agreement on $1{,}000{,}000$ dollars with contract rate 4 percent, market reference rate 5 percent and 180 days on actual/360. The un-discounted gain to the long is
$$1{,}000{,}000(0.05-0.04)\frac{180}{360}=5000.00\text{ dollars}.$$
Discounting to settlement at the market rate gives
$$S=\frac{5000.00}{1+0.05\times 180/360}=4878.05\text{ dollars}.$$
For a Eurodollar futures contract quoted at 95 with notional $1{,}000{,}000$ dollars, the implied rate is 5 percent and the implied 90-day interest is $1{,}000{,}000\times 0.05\times 90/360=12500.00$ dollars. At the boundary where the futures quote equals 100, the implied rate and interest are zero; when the market rate equals the contract rate in the FRA, settlement is zero regardless of the day count.

## Counterexample and common pitfalls

The claim that the long position in a forward rate agreement loses money when market rates rise reverses the cash-flow direction. With contract rate 4 percent and market rate 5 percent, the long receives floating and pays fixed, so the settlement is 4878.05 dollars in its favor. Similarly, failing to discount the settlement from period end to period start overstates the amount by the factor $1+r_m d/360$. Both examples satisfy the accrual conventions and isolate a sign or timing error rather than a violation of the no-arbitrage formula.

### Common mistake

Learners often use a 365-day year for Eurodollar or FRA accrual even though the quotes follow actual/360, or they confuse the futures quote $100-Q$ with a discount factor. Another error is to ignore the convexity adjustment when treating a futures rate as a forward rate in a volatile rate environment; futures are marked to market daily and are not identical to forward contracts. Always specify the day count, the settlement timing and which leg the investor receives.

## Related concepts

This lesson uses forward rates from the spot curve and money-market discounting. It connects to Eurodollar futures hedging, interest rate swaps, basis conventions in fixed income and the convexity adjustments that appear when moving between forwards and futures in term-structure models.
