# Put-call parity and no-arbitrage bounds

Put-call parity links the prices of European calls and puts with the same strike and expiry to the underlying stock and a risk-free bond. The relation is a no-arbitrage identity obtained by comparing two portfolios with identical terminal payoffs, and it implies lower and upper bounds on option prices.

## Put-call parity and no-arbitrage bounds: definition and assumptions

Let $c$ and $p$ be European call and put prices with strike $K>0$ and maturity $T>0$, let $S_0>0$ be the current non-dividend-paying stock price and let $r>-1$ be the annual risk-free rate with annual compounding. Put-call parity states
$$c+\frac{K}{(1+r)^T}=p+S_0.$$
With continuous compounding the discount factor is $e^{-rT}$. The no-arbitrage lower bounds are
$$c\ge\max\left(S_0-\frac{K}{(1+r)^T},0\right),\qquad p\ge\max\left(\frac{K}{(1+r)^T}-S_0,0\right).$$
The equality requires the same strike, the same expiry, European exercise and no dividends or other income on the underlying; if the stock pays a known dividend with present value $PV(D)$, parity becomes $c+K/(1+r)^T=p+S_0+PV(D)$. The bounds follow from payoff dominance and hold for any nonnegative option price. At the boundary where the stock price is far below the discounted strike, the call lower bound is zero; when the stock is far above, the put lower bound is zero.

## Put-call parity and no-arbitrage bounds: derivation and core formulas

Consider portfolio A: long one European call plus a zero-coupon bond paying $K$ at maturity, worth $c+K/(1+r)^T$ today. At expiry its value is $\max(S_T-K,0)+K=\max(S_T,K)$. Consider portfolio B: long one European put plus one share of stock, worth $p+S_0$ today. At expiry its value is $\max(K-S_T,0)+S_T=\max(K,S_T)$. The two portfolios have identical terminal payoffs in every state, so by no-arbitrage they must have the same price today, which proves the parity equation. To prove the call lower bound, compare a long call with a portfolio of one share financed by borrowing the present value of the strike; the call payoff dominates the portfolio payoff $\max(S_T-K,0)$ and the call also cannot have negative value. The put bound is analogous with the strike bond dominating stock below the strike.

## Put-call parity and no-arbitrage bounds: worked example and boundary cases

Suppose a non-dividend-paying stock trades at 100 dollars, a European call with strike 100 dollars and one year to expiry trades at 8 dollars and the annual rate is 5 percent with annual compounding. The discount factor is $1/1.05=0.9524$, so parity gives
$$p=c+\frac{K}{1.05}-S_0=8+100(1.05)^{-1}-100=3.24\text{ dollars}.$$
The call lower bound is
$$c\ge\max\left(100-\frac{100}{1.05},0\right)=4.76\text{ dollars},$$
and the observed call price 8 dollars satisfies the bound. In the boundary case $S_0=K=100$ with zero rate and zero volatility, both option prices would be zero because the terminal payoffs are zero at the single possible outcome; with a positive rate the call is worth at least the discounted-strike bound.

## Counterexample and common pitfalls

The claim that put-call parity requires no adjustment when the underlying pays a dividend is false. If a stock pays a dividend before expiry, the stock portfolio B receives the dividend while portfolio A's bond and call do not, so terminal values no longer match unless the dividend is added to the right-hand side as $+PV(D)$ or subtracted from the stock price. Using unadjusted parity in that case would misprice the call and create an apparent arbitrage that is really the missing dividend term. The counterexample respects same strike and expiry and isolates the dividend hypothesis.

### Common mistake

A common mistake is to apply European put-call parity to American options, where early exercise changes the terminal payoff comparison and the equality becomes an inequality. Another error is to use the spot strike $K$ instead of the discounted strike $K/(1+r)^T$, or to forget the dividend present value when the stock pays income before expiry. Parity also requires the same strike and expiry; pairing a different strike or maturity produces a spread relation rather than the parity identity.

## Related concepts

This lesson builds on option payoffs and forward discounting. It supplies the no-arbitrage bounds used in binomial trees, the Black-Scholes call and put formulas and the pricing of European options on dividend-paying stocks and foreign exchange.
