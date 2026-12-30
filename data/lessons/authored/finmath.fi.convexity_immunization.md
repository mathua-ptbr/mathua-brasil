# Bond convexity and portfolio immunization

Convexity measures how the slope of the price-yield curve changes as yields move, correcting the linear duration approximation. Immunization uses duration and convexity matching to protect the value of a bond portfolio against interest-rate shifts while satisfying a liability schedule.

## Bond convexity and immunization: definition and assumptions

For an annual-coupon bond with price $P>0$, yield $y>-1$ and cash flows $CF_t$, convexity is
$$C=\frac{1}{P}\sum_{t=1}^{n}\frac{t(t+1)CF_t}{(1+y)^{t+2}}.$$
The second-order Taylor expansion of relative price change is
$$\frac{\Delta P}{P}\approx -D_{\text{mod}}\Delta y+\frac{1}{2}C(\Delta y)^2.$$
For an option-free bond convexity is positive. In a two-bond immunization with durations $D_1<D_L<D_2$ and portfolio weights $w_1+w_2=1$, matching duration requires $w_1D_1+w_2D_2=D_L$, which solves to $w_1=(D_2-D_L)/(D_2-D_1)$. Full immunization additionally matches the present value and convexity of assets and liabilities and assumes parallel shifts of a flat curve; nonparallel twists, credit deterioration and embedded options remain outside the model.

## Bond convexity and immunization: derivation and core formulas

Differentiate the bond price twice with respect to $y$:
$$\frac{d^2P}{dy^2}=\sum_{t=1}^{n} t(t+1)CF_t(1+y)^{-t-2}.$$
Dividing by $P$ defines convexity, so the second-order Taylor polynomial for $P(y+\Delta y)$ gives $\Delta P/P\approx -D_{\text{mod}}\Delta y+\frac{1}{2}C(\Delta y)^2$. The positive convexity term explains why actual prices exceed the duration-only tangent for both positive and negative rate shifts. For immunization, solve the two linear constraints $w_1+w_2=1$ and $w_1D_1+w_2D_2=D_L$; the duration constraint alone gives the closed-form weight, and matching convexity with a third asset removes the residual second-order gap.

## Bond convexity and immunization: worked example and boundary cases

For the three-year bond with face value 1000 dollars, coupon rate 5 percent and yield 6 percent, convexity is
$$C=\frac{1}{973.27(1.06)^2}\sum_{t=1}^{3} t(t+1)\frac{CF_t}{1.06^t}=10.00.$$
A 6 percentage point upward yield shift gives a duration-plus-convexity estimate of
$$\frac{\Delta P}{P}\approx -2.70(0.06)+\frac{1}{2}10.00(0.06)^2,$$
which is $-14.37$ percent. For immunization, a liability with duration 6 years can be matched by bonds of durations 3 and 9 years only if
$$w_1=\frac{9-6}{9-3}=0.50.$$
So 50 percent is placed in the shorter bond and 50 percent in the longer bond. At the boundary where the liability duration equals 3 years the solution places 100 percent in the first bond, and when it equals 9 years the weight on the first bond is zero.

## Counterexample and common pitfalls

Matching duration alone does not guarantee immunity against large or nonparallel shifts. Suppose a liability is a single zero-coupon payment in five years, so its duration is five years, and it is matched with a portfolio of coupon bonds whose Macaulay duration is also five years. The coupon portfolio has a different convexity from the zero-coupon liability, so a large parallel rate move changes the surplus; a twist that raises short rates while lowering long rates changes it further. Thus the claim that duration matching eliminates all interest-rate risk is false under shifts that violate the parallel-flat-curve hypothesis.

### Common mistake

Learners often forget the factor $(1+y)^2$ in the convexity denominator or use $t^2$ instead of $t(t+1)$ for annual compounding. Another common error is assuming convexity always helps regardless of position: for callable bonds or mortgage-backed securities, negative convexity means price rises less than duration predicts when rates fall. Immunization weights must also be rebalanced as durations drift over time.

## Related concepts

This lesson extends Macaulay and modified duration and uses the second derivative as a Taylor approximation. It connects to portfolio risk management, asset-liability management and the fixed-income hedging problems that use duration and convexity simultaneously.
