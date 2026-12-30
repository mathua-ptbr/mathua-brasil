# Call and put option payoffs and combinations

An option payoff at expiry is a piecewise-linear function of the underlying price. A long call benefits from prices above the strike, a long put benefits from prices below the strike and combinations such as straddles add several option positions to shape the payoff profile. Option profit subtracts the premium paid from the expiry payoff.

## Call and put option payoffs: definition and assumptions

Let $S_T>0$ be the underlying price at expiry $T$ and $K>0$ the strike price. A European call payoff per unit of underlying is
$$\Pi_{\text{call}}=\max(S_T-K,0),$$
and a European put payoff is
$$\Pi_{\text{put}}=\max(K-S_T,0).$$
A long straddle holds one call and one put with the same strike and expiry, so its payoff is $|S_T-K|$. A short position reverses the sign of the payoff and can create negative payoffs; a short call has unbounded loss as $S_T$ rises. Profit differs from payoff by the option premium: a long call purchased for premium $c$ has profit $\max(S_T-K,0)-c$. The formulas apply at expiry after all contractual payments have been determined, before taxes and transaction costs, and assume the option is European so it cannot be exercised earlier. At $S_T=K$ both call and put pay zero; for $S_T>K$ the put is out of the money and for $S_T<K$ the call is out of the money.

## Call and put option payoffs: derivation and core formulas

Because a call payoff equals zero below $K$ and $S_T-K$ above $K$, it can be written as $(S_T-K)^+$ and is continuous and piecewise linear with a kink at $K$. The put payoff is $(K-S_T)^+$, also nonnegative and piecewise linear. Adding a long call and a long put at the same strike gives $(S_T-K)^++(K-S_T)^+=|S_T-K|$, a V-shaped payoff symmetric around the strike. More complex combinations are built by adding these piecewise-linear functions with positive or negative signs. A long payoff is bounded below by zero, but a short position has sign reversed, so a short call payoff is $-(S_T-K)^+$ and tends to $-\infty$ as $S_T$ grows.

## Call and put option payoffs: worked example and boundary cases

Suppose at expiry the stock trades at 110 dollars and the option strike is 100 dollars. The call payoff is $\max(110-100,0)=10.00$ dollars and the put payoff is $\max(100-110,0)=0$ dollars. A long straddle with this strike therefore pays $10.00+0=10.00$ dollars. If the call premium was 4 dollars, the call buyer's profit is $10.00-4=6.00$ dollars, while the payoff excludes the premium. In the boundary case $S_T=K$, both option payoffs are zero and a long straddle expires worthless; when $S_T=90$, the call pays zero and the put pays 10 dollars, so the straddle still pays 10 dollars.

## Counterexample and common pitfalls

The claim that the payoff of a long call can be negative is false. Since the payoff is $\max(S_T-K,0)$, it is never below zero for any $S_T$; what can be negative is profit after subtracting a positive premium, as when $S_T=100$, $K=100$ and the premium was 4 dollars, giving payoff 0 and profit $-4$ dollars. The distinction between payoff and profit resolves the confusion without violating the nonnegative limited-liability feature of a long option position.

### Common mistake

A common mistake is to compute an option payoff as $S_T-K$ even when that quantity is negative, which turns a long option into a forward-like obligation. Another error is to confuse payoff with profit and omit the premium, or to forget that writing an option reverses the sign and creates margin obligations. For combinations, check each leg separately and then add, paying attention to whether each leg is long or short and to whether strikes differ.

## Related concepts

This lesson builds on forward contracts and introduces the option payoff functions needed for put-call parity, binomial pricing and the Black-Scholes formula. It also prepares for option combinations such as spreads, strangles and covered calls used in hedging.
