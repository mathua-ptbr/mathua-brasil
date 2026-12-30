# Fixed-rate bond pricing and accrued interest

A fixed-rate bond promises a stream of level coupon payments and repayment of face value at maturity. Its price is the present value of those contractual cash flows discounted at the bond yield. Between coupon dates the seller is also entitled to interest that has already accrued, so clean prices must be adjusted by accrued interest to obtain the dirty price.

## Fixed-rate bond pricing: definition and assumptions

Let $F>0$ be face value, $c>0$ the annual coupon rate as a decimal, $n\in\mathbb{Z}_{n\ge 1}$ the number of annual periods to maturity and $y>-1$ the annual yield to maturity. The annual coupon is $C=cF$. The bond price is
$$P=\sum_{t=1}^{n}\frac{C}{(1+y)^t}+\frac{F}{(1+y)^n}
=C\frac{1-(1+y)^{-n}}{y}+\frac{F}{(1+y)^n}$$
when $y\ne 0$. For semiannual coupons the periodic coupon is $cF/2$, the periodic yield is $y/2$ and there are $2n$ periods. When a bond trades between coupon dates, accrued interest is $AI=C\,d_{\text{elapsed}}/d_{\text{period}}$, and the dirty price equals the quoted clean price plus $AI$. The formula assumes no default, no embedded options and a single constant discount rate.

## Fixed-rate bond pricing: derivation and core formulas

Discount each contractual cash flow at the yield $y$ and add the present values. The coupon stream is an ordinary annuity with payment $C$, so its value is $C[1-(1+y)^{-n}]/y$; the principal repayment is a single cash flow worth $F(1+y)^{-n}$. Summing these two terms gives the price formula. Two useful consequences follow directly. If $c=y$, then $C=cF=yF$ and the price simplifies to $F$, so a bond priced at par has coupon equal to yield. If $c>y$, the coupon annuity is worth more than $yF$ times its factor, which pulls the price above par. Differentiating the price with respect to $y$ shows that price falls as yield rises for $n\ge 1$.

## Fixed-rate bond pricing: worked example and boundary cases

Consider a three-year annual-coupon bond with face value 1000 dollars, coupon rate 5 percent and yield 6 percent. Each coupon is 50 dollars. The annuity factor is $(1-1.06^{-3})/0.06=2.67$ and the face-value discount factor is $1.06^{-3}=0.84$. Therefore
$$P=50\times 2.67+1000\times 0.84=973.27\text{ dollars}.$$
Because the coupon rate is below the yield, the bond trades at a discount. For accrued interest, suppose a semiannual bond with face value 1000 dollars and annual coupon rate 5 percent has accrued 90 days in a 180-day coupon period. The semiannual coupon is 25 dollars, so $AI=25\times 90/180=25.00$ dollars. At the coupon date $d_{\text{elapsed}}=0$ gives zero accrued interest and at period end it equals the full coupon.

## Counterexample and common pitfalls

The statement that a bond with a coupon rate above its yield must trade below par is false. Take a two-year annual bond with face value 1000 dollars, coupon rate 7 percent and yield 5 percent. Its price is $70/1.05+1070/1.05^2\approx 1037.19$ dollars, which is above par. Both cash flows and discounting satisfy the pricing formula, so the counterexample shows why the relation between coupon and yield determines the direction of the premium or discount.

### Common mistake

A common mistake is to compare the current yield $C/P$ with the yield to maturity and treat them as identical; the current yield ignores the capital gain or loss as the bond converges to face value. Another mistake is quoting a clean price without adding accrued interest when settling a trade between coupon dates, or discounting semiannual coupons with an annual yield without dividing the yield by two.

## Related concepts

This lesson applies present value and annuity valuation to contractual cash flows. It leads to yield to maturity, duration, convexity, spot-rate bootstrapping and the credit-risk models that relax the assumption of certain payment.
