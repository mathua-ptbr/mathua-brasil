# Discrete dividends and early-exercise boundaries

A known cash dividend paid before an option expires changes both parity relations and early-exercise decisions. The stock price drops by roughly the dividend on the ex-dividend date, and a call holder does not receive the dividend unless the call is exercised before that date. This creates an early-exercise incentive for American calls that is absent when the underlying pays no dividends.

## Discrete dividends and early exercise: definition and assumptions

Let a stock pay a known discrete cash dividend $D>0$ at ex-dividend date $t_d$ before option expiry $T$, with annual discount rate $r>-1$. The present value of the dividend is $PV(D)=D/(1+r)^{t_d}$. For a forward contract maturing at $T$,
$$F_0=\left(S_0-PV(D)\right)(1+r)^T,$$
and for a one-year forward with a dividend paid at maturity this simplifies to $F_0=S_0(1+r)-D$. European put-call parity with dividends becomes
$$p+S_0=c+\frac{K}{(1+r)^T}+PV(D),$$
which solves to $c=p+S_0-K/(1+r)^T-PV(D)$. An American call may be optimally exercised immediately before the ex-dividend date if the dividend exceeds the time value lost by exercising early; for a deep in-the-money call with little remaining time value, capturing $D$ can dominate waiting. The relations assume the dividend amount and date are known with certainty, no taxes or transaction costs, a constant rate and no other corporate actions. When $D=0$ the dividend terms vanish and the standard no-dividend parity and forward formulas are recovered.

## Discrete dividends and early exercise: derivation and core formulas

A share of stock bought today is entitled to the dividend if held through the ex-date, whereas a call gives the holder the right to buy the share later and therefore does not entitle the holder to the dividend unless exercise occurs before the ex-date. To derive parity, compare portfolio A (a call plus a bond paying $K$ at $T$) with portfolio B (a put plus one share). Portfolio B receives the dividend $D$ at $t_d$; if that dividend is reinvested at rate $r$ until $T$, its terminal value is $D(1+r)^{T-t_d}$, while portfolio A receives no dividend. Adding a separate trust holding the present value of the dividend to portfolio A makes terminal payoffs match, yielding the dividend-adjusted parity equation. For the forward price, subtract $PV(D)$ from the spot cost because the holder of the underlying receives the dividend while the forward buyer does not; the net cost of carry is $(S_0-PV(D))(1+r)^T$. Early exercise of an American call just before the ex-date compares the dividend $D$ received by exercising with the time value and interest on the strike that would be retained by waiting.

## Discrete dividends and early exercise: worked example and boundary cases

Consider a stock trading at 100 dollars, a dividend of 5 dollars paid at option expiry in one year, a strike of 100 dollars, a risk-free rate of 5 percent with annual compounding and a European put price of 6 dollars. The dividend present value is $5/1.05=4.7619$ dollars, and parity gives
$$c=p+S_0-\frac{K+D}{1.05}=6+100-\frac{105}{1.05}=6.00\text{ dollars}.$$
The one-year forward price with the dividend paid at maturity is $F_0=100(1.05)-5=100.00$ dollars. If no dividend were paid, the forward price would be 105 dollars instead. At the boundary where the dividend is zero, the parity equation reduces to $c=p+S_0-K/(1+r)^T$ and the forward price is $S_0(1+r)$; when the dividend is paid immediately at time zero, $PV(D)=D$ and the ex-dividend stock price drops to $S_0-D$.

## Counterexample and common pitfalls

The no-dividend rule that an American call is never optimally exercised early is false once a dividend is present. Suppose a deep in-the-money American call has strike 50 dollars, the stock trades at 100 dollars and a dividend of 10 dollars goes ex-dividend tomorrow. The call has little remaining time value because it is already deep in the money, while waiting until after the ex-date loses the 10 dollar dividend because the stock price will drop by approximately 10 dollars. Exercising immediately before the ex-date captures the dividend and preserves the intrinsic payoff $100-50=50$ dollars. The example satisfies positive strike, stock price and dividend and shows why the no-dividend theorem requires the zero-dividend hypothesis.

### Common mistake

A common mistake is to subtract the full dividend from the spot price without discounting it to time zero when it is paid later, or to use parity and forward formulas without the dividend term at all. Another error is to treat the ex-dividend price drop as exactly equal to the dividend regardless of taxes, market microstructure or timing, or to assume American call early exercise is never optimal when dividends exist. For a discrete dividend, always place its present value at the correct date $t_d$ and compare the dividend gain with the option time value at the ex-date.

## Related concepts

This lesson builds on American option optimal stopping, put-call parity and cost-of-carry forward pricing. It leads to continuous dividend yields in Merton's formula, American call early-exercise boundaries around ex-dividend dates and the pricing of employee stock options and index options with known dividend schedules.
