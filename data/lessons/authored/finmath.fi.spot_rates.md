# Zero-coupon yield curve and bootstrapping

Zero-coupon spot rates price single payments at each maturity and define the discount curve used across fixed income. Because most traded bonds pay coupons, spot rates at longer maturities are recovered sequentially by bootstrapping from par or coupon bond prices using already known shorter rates.

## Zero-coupon yield curve and bootstrapping: definition and assumptions

Let $s_t>-1$ be the annual effective spot rate for a zero-coupon payment at maturity $t\ge 0$. The spot discount factor is
$$d_t=\frac{1}{(1+s_t)^t}$$
and a zero-coupon bond paying face $F$ at $t$ has price $P_t=F d_t$. The curve $\{s_t\}$ must produce discount factors consistent with every traded default-free bond: for a bond with annual coupon $cF$ and price $P$,
$$P=\sum_{t=1}^{n}\frac{cF}{(1+s_t)^t}+\frac{F}{(1+s_n)^n}.$$
Bootstrapping solves this equation for $s_n$ after the shorter rates $s_1,\dots,s_{n-1}$ are known. The procedure assumes no arbitrage, default-free cash flows, annual compounding and a single discount curve. At $t=0$ the discount factor is 1; if all spot rates equal a constant $s$, the curve is flat and every coupon bond yields $s$.

## Zero-coupon yield curve and bootstrapping: derivation and core formulas

For a two-year par bond with face value 100 dollars and annual coupon rate $c$, the price equals 100 dollars and the cash flows are $100c$ at year one and $100(1+c)$ at year two. The one-year spot rate $s_1$ is already known, so
$$100=\frac{100c}{1+s_1}+\frac{100(1+c)}{(1+s_2)^2}.$$
Isolating the unknown zero-coupon price gives
$$(1+s_2)^2=\frac{100(1+c)}{100-\frac{100c}{1+s_1}},$$
and taking the positive square root yields $s_2$. For a longer maturity the same logic subtracts the present values of earlier coupons and solves for the final discount factor $d_n$. The general recursion is $d_n=(P-\sum_{t<n}cF d_t)/(F(1+c))$, followed by $s_n=d_n^{-1/n}-1$.

## Zero-coupon yield curve and bootstrapping: worked example and boundary cases

Suppose the one-year spot rate is 4 percent and a two-year par bond with face value 100 dollars pays a 5 percent annual coupon. Then
$$(1+s_2)^2=\frac{105}{100-\frac{5}{1.04}}=\frac{105}{95.1923}\approx 1.10303,$$
so $s_2\approx 5.03$ percent. Notice that the two-year spot rate is slightly above the 5 percent par coupon and above the first-year rate, which reflects the upward-sloping curve. As a boundary check, if the one-year rate were 5 percent as well, the par bond equation would give $s_2=5$ percent exactly, and a flat curve at any level $s$ prices every par bond at 100 with $s_t=s$.

## Counterexample and common pitfalls

The claim that the yield to maturity of a coupon bond equals the spot rate at its maturity is false when the curve is not flat. A two-year 8 percent coupon bond priced from spot rates $s_1=3$ percent and $s_2=7$ percent has a single yield that is a weighted average of the two spot rates rather than 7 percent, and discounting both coupons at that single yield reproduces the price but misprices each dated cash flow. Using the par coupon as a proxy for the zero rate would also misprice a zero-coupon bond maturing at the same date.

### Common mistake

A common mistake is to treat the yield of a coupon bond as the zero-coupon rate for its maturity. Another mistake in bootstrapping is to discount all coupons with the final unknown rate, which creates a circular equation. Always discount earlier coupons using the already bootstrapped spot rates before solving for the next discount factor, and keep the compounding convention consistent with the quoted rates.

## Related concepts

This lesson builds on bond pricing and discount factors from compounding. It supplies the zero curve for forward rates, interest rate swaps, floating-rate notes and the short-rate models that describe how the entire curve evolves.
