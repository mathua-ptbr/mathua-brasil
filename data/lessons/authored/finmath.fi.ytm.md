# Yield to maturity and internal rate of return

Yield to maturity is the single discount rate that equates the present value of a bond's promised cash flows to its market price. More generally, an internal rate of return solves the same present-value equation for an arbitrary cash-flow stream, which makes it an application of one-dimensional root finding.

## Yield to maturity and internal rate of return: definition and assumptions

For a bond with price $P>0$ and promised cash flows $CF_t$ at dates $t=1,\dots,n$, the yield to maturity is the real number $y>-1$ satisfying
$$P=\sum_{t=1}^{n}\frac{CF_t}{(1+y)^t}.$$
For a zero-coupon bond with face $F$ and maturity $n$, this gives $y=(F/P)^{1/n}-1$. For a two-period annual coupon bond the equation is a quadratic in $x=1+y$. The internal rate of return of a project is defined by the same equation with $P$ equal to the initial outlay and $CF_t$ equal to the later net cash flows. A unique solution is guaranteed when the cash-flow sequence has exactly one sign change, as with an ordinary bond; multiple sign changes can produce multiple real IRRs. The calculation also assumes coupons are reinvested at $y$ until maturity.

## Yield to maturity and internal rate of return: derivation and core formulas

For a zero-coupon bond, raising both sides of $P(1+y)^n=F$ to the power $1/n$ gives the closed form. For a two-year coupon bond with coupon $C$, write
$$P=\frac{C}{1+y}+\frac{C+F}{(1+y)^2}.$$
Multiplying by $x^2=(1+y)^2$ yields the quadratic $P x^2-Cx-(C+F)=0$. Its positive root is
$$x=\frac{C+\sqrt{C^2+4P(C+F)}}{2P},$$
and the economically relevant yield is $y=x-1>-1$. For longer maturities, no closed-form root exists in general, so Newton's method solves $g(y)=\sum CF_t/(1+y)^t-P=0$ using the derivative $g'(y)=-\sum t\,CF_t/(1+y)^{t+1}$.

## Yield to maturity and internal rate of return: worked example and boundary cases

A two-year annual-coupon bond has face value 1000 dollars, coupon rate 5 percent and price 980 dollars. The coupon is 50 dollars and the second cash flow is 1050 dollars. The quadratic is $980x^2-50x-1050=0$, with positive root
$$x=\frac{50+\sqrt{50^2+4(980)(1050)}}{2(980)}=1.0609$$
and therefore $y=(x-1)\times 100=6.09$ percent. The yield exceeds the 5 percent coupon rate because the bond was purchased below par. As boundary checks, a par bond with $y=c$ returns the coupon rate exactly, and a zero-coupon bond with $P=1000$, $F=1000$ returns $y=0$.

## Counterexample and common pitfalls

The assertion that every cash-flow stream has a unique internal rate of return is false. Consider the cash flows $(-100,230,-132)$ at times 0,1,2. The IRR equation is $-100+230/(1+y)-132/(1+y)^2=0$, and both $y=0.10$ and $y=0.20$ satisfy it: at 10 percent the present value is $-100+209.09-109.09=0$, and at 20 percent it is $-100+191.67-91.67=0$. The pattern has two sign changes, which violates the single-sign-change condition for uniqueness.

### Common mistake

Learners often quote the current yield $C/P$ as the yield to maturity, which ignores the price convergence to face value. A second error is using an annual yield to discount semiannual payments without converting both the coupon frequency and the rate. A third error is reporting a negative or arbitrary root of the quadratic without checking that $1+y>0$ and that the rate is economically meaningful.

## Related concepts

This lesson extends bond pricing by inverting the price-yield relation and connects to Newton root finding. It prepares the duration and convexity sensitivity measures, the internal rate of return rule in capital budgeting and the yield-based calibration of short-rate models.
