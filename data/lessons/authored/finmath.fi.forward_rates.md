# Implied forward rates and no-arbitrage curve

A forward rate is the interest rate fixed today for borrowing or lending over a future interval. No-arbitrage links forward rates to the spot curve: investing for the longer maturity must produce the same growth as investing to an intermediate date and rolling over at the locked forward rate.

## Implied forward rates and no-arbitrage: definition and assumptions

Let $s_{t_1}$ and $s_{t_2}$ be annual effective spot rates for maturities $0\le t_1<t_2$, with both rates greater than $-1$. The annually compounded forward rate $f_{t_1,t_2}$ for the interval $[t_1,t_2]$ is defined by
$$(1+s_{t_2})^{t_2}=(1+s_{t_1})^{t_1}(1+f_{t_1,t_2})^{t_2-t_1}.$$
Solving gives
$$f_{t_1,t_2}=\left[\frac{(1+s_{t_2})^{t_2}}{(1+s_{t_1})^{t_1}}\right]^{1/(t_2-t_1)}-1.$$
The corresponding no-arbitrage forward price today of a zero-coupon bond paying $F$ at $t_2$ and purchased at $t_1$ is $F(1+s_{t_1})^{t_1}/(1+s_{t_2})^{t_2}$. The calculation assumes a single default-free curve, no transaction costs and no arbitrage. The case $t_1=t_2$ is not defined because the investment interval has zero length, and on a flat curve $s_{t_1}=s_{t_2}=s$ every forward rate equals $s$.

## Implied forward rates and no-arbitrage: derivation and core formulas

Consider two replication strategies over $[0,t_2]$. The first invests one dollar at the $t_2$ spot rate and grows to $(1+s_{t_2})^{t_2}$. The second invests at the $t_1$ spot rate to reach $(1+s_{t_1})^{t_1}$ at date $t_1$ and then contracts today to roll that amount forward at the rate $f_{t_1,t_2}$ for the remaining $t_2-t_1$ years. Its terminal wealth is $(1+s_{t_1})^{t_1}(1+f_{t_1,t_2})^{t_2-t_1}$. If the two terminal amounts differed, an investor could borrow in the cheaper strategy and lend in the more expensive one for a riskless profit, so no arbitrage forces equality. Rearranging the equality proves the forward-rate formula. For $t_2=t_1+1$ it reduces to $(1+s_{t_1,t_1+1})=(1+s_{t_1+1})^{t_1+1}/(1+s_{t_1})^{t_1}$.

## Implied forward rates and no-arbitrage: worked example and boundary cases

Suppose $s_1=4$ percent and $s_2=5$ percent with annual compounding. The one-year forward rate one year from now is
$$f_{1,2}=\frac{(1.05)^2}{1.04}-1=0.0601\approx 6.01\text{ percent}.$$
The no-arbitrage forward price today of a zero-coupon bond paying 100 dollars at year two and delivered at year one is
$$F_0=\frac{100(1.04)}{(1.05)^2}=94.33\text{ dollars}.$$
The forward rate exceeds the two-year spot rate because the upward-sloping curve makes the later interval command a higher rate. In the limiting case of a flat curve at 5 percent, the formula returns exactly 5 percent for every interval, and when $t_1=0$ the forward rate equals $s_{t_2}$.

## Counterexample and common pitfalls

Substituting the arithmetic average of the two spot rates, 4.5 percent, for the forward rate is incorrect. At 4.5 percent the rollover strategy grows to $100(1.04)(1.045)=108.68$ dollars, while the two-year spot investment grows to $100(1.05)^2=110.25$ dollars, leaving a riskless arbitrage difference of 1.57 dollars per 100 invested. Both spot rates satisfy the no-arbitrage curve hypotheses, so the example refutes the averaging shortcut.

### Common mistake

A common misconception is that a forward rate is a forecast of future spot rates. It is instead the rate locked in today by no-arbitrage; realized spot rates may differ and the expectations hypothesis is an additional behavioral assumption, not an identity. Another mistake is to compute a forward rate over an interval while ignoring the exponent $1/(t_2-t_1)$ when the interval is longer than one year.

## Related concepts

This lesson builds on zero-coupon spot rates and bootstrapping. Forward rates feed directly into forward rate agreements, interest rate swaps, floating-rate notes, forward prices with cost of carry and the Heath-Jarrow-Morton forward-curve framework.
