# Macaulay and modified duration

Duration summarizes the timing and interest-rate sensitivity of a bond's cash flows in one number. Macaulay duration is the present-value-weighted average waiting time of the cash flows, while modified duration rescales it to measure the percentage price change for a small parallel shift in yield.

## Macaulay and modified duration: definition and assumptions

Let a bond have price $P>0$, yield $y>-1$ and cash flows $CF_t$ at dates $t=1,\dots,n$. The Macaulay duration is
$$D_{\text{Mac}}=\frac{1}{P}\sum_{t=1}^{n}\frac{t\,CF_t}{(1+y)^t}.$$
For annual compounding, modified duration is
$$D_{\text{mod}}=\frac{D_{\text{Mac}}}{1+y}.$$
A zero-coupon bond with maturity $n$ has $D_{\text{Mac}}=n$. A level perpetuity has $D_{\text{Mac}}=(1+y)/y$, and a coupon bond has $D_{\text{Mac}}<n$ whenever coupons are positive. The first-order price sensitivity is $\Delta P/P\approx -D_{\text{mod}}\Delta y$ for a small change $\Delta y$ in the yield. The approximation assumes a parallel shift of a flat yield curve and unchanged cash flows, so it weakens for large rate moves and for bonds with embedded options.

## Macaulay and modified duration: derivation and core formulas

Differentiate the bond price $P(y)=\sum CF_t(1+y)^{-t}$ with respect to $y$:
$$\frac{dP}{dy}=-\sum_{t=1}^{n} t\,CF_t(1+y)^{-t-1}
=-\frac{1}{1+y}\sum_{t=1}^{n}\frac{t\,CF_t}{(1+y)^t}
=-D_{\text{mod}}P.$$
Dividing by $P$ and multiplying by $\Delta y$ gives the linear approximation $\Delta P/P\approx -D_{\text{mod}}\Delta y$. The weighted-average interpretation follows because the weights $w_t=(1/P)CF_t(1+y)^{-t}$ are positive and sum to one, so $D_{\text{Mac}}=\sum t w_t$ is an average of the cash-flow dates.

## Macaulay and modified duration: worked example and boundary cases

For a three-year annual bond with face value 1000 dollars, coupon rate 5 percent and yield 6 percent, the price is $P=973.27$ dollars. The discounted cash flows are 47.17, 44.50 and 881.60 dollars at dates 1,2,3, so the weighted average is
$$D_{\text{Mac}}=\frac{1\times 47.17+2\times 44.50+3\times 881.60}{973.27}=2.86\text{ years}.$$
Modified duration is $D_{\text{mod}}=2.86/1.06=2.70$ years. A one percentage point rise in yield is therefore expected to lower the price by about 2.70 percent. For a zero-coupon bond with the same maturity the duration is exactly 3 years, and as $y\to 0$ modified duration approaches Macaulay duration.

## Counterexample and common pitfalls

Using only linear duration for a large yield move fails systematically. For the same bond priced at 6 percent, a rise to 12 percent gives an exact price of 831.87 dollars, whereas the duration approximation predicts $P(1-D_{\text{mod}}\times 0.06)=815.86$ dollars. The approximation overstates the loss because the bond's price-yield curve is convex, so the linear tangent lies below the true curve for both rate increases and decreases.

### Common mistake

A common mistake is to treat modified duration and Macaulay duration as interchangeable; they differ by the factor $1+y$ and coincide only when $y=0$. Another mistake is applying duration to a large nonparallel shift or to a callable bond whose cash flows change when rates fall, because the derivation holds cash flows fixed and shifts the yield curve in parallel.

## Related concepts

This lesson builds on yield to maturity and the derivative as a linear approximation. It leads directly to bond convexity, duration-based immunization of liabilities, and the interest-rate risk measures used for trading books and fixed-income portfolios.
