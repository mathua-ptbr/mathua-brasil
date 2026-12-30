# Forwards, futures and cost-of-carry pricing

A forward contract fixes a price today for delivery of an asset at a future date. Cost-of-carry pricing links that forward price to the spot price, the financing rate and any income or storage costs incurred over the contract life. Futures prices obey the same no-arbitrage relation when daily marking to market is ignored, and the small difference between futures and forwards comes from stochastic interest rates and marking-to-market cash flows.

## Forwards, futures and cost of carry: definition and assumptions

Let $S_0>0$ be the spot price, $r>-1$ the annual risk-free rate and $T\ge 0$ the time to delivery. For an asset with continuous dividend or convenience yield $q\ge 0$ and no storage cost, the forward price is
$$F_0=S_0 e^{(r-q)T}.$$
With a discrete present value of storage or income $C$ and annual discrete compounding,
$$F_0=(S_0+C)(1+r)^T,$$
where a storage cost raises the forward price and a cash income reduces it. The no-arbitrage fair value is the cost of buying the asset today and carrying it to delivery, net of the value of income received. The relation assumes frictionless markets, known rates and income, no default and no short-sale constraints. At $T=0$ the forward price equals the spot price; when $q=0$ it simplifies to $S_0e^{rT}$; when $q=r$ it equals the spot price. A futures price differs from a forward price in general because futures settle daily and reinvest gains at changing rates, a convexity adjustment that vanishes when rates are deterministic.

## Forwards, futures and cost of carry: derivation and core formulas

To derive the continuous relation, buy one unit of the asset today at $S_0$ and finance the purchase at rate $r$. Carrying the asset until $T$ costs $S_0e^{rT}$, while holding the asset earns the dividend or convenience yield $q$, whose continuously reinvested value reduces the net carrying cost to $S_0e^{(r-q)T}$. The forward price must equal this net carrying cost; otherwise an investor can make a riskless profit by buying spot and shorting the forward when $F_0$ is too high (cash-and-carry), or by shorting spot and buying the forward when $F_0$ is too low (reverse cash-and-carry). In discrete-time form, pay $S_0+C$ today and carry the total to $T$ at $(1+r)^T$. The sign of the mispricing is $F_{\text{observed}}-F_0$; positive mispricing invites cash-and-carry and negative mispricing invites reverse cash-and-carry.

## Forwards, futures and cost of carry: worked example and boundary cases

Suppose a stock trades at 100 dollars, pays a continuous dividend yield of 2 percent and the continuously compounded risk-free rate is 5 percent. For a one-year forward,
$$F_0=100e^{(0.05-0.02)\times 1}=100e^{0.03}=103.05\text{ dollars}.$$
If the observed futures price were 105.00 dollars, the signed mispricing would be $105.00-103.05=1.95$ dollars per unit. An investor could buy the stock at 100, short the futures at 105.00 and carry the position for one year to lock in that difference, before transaction costs and margin effects. In the boundary case $q=0.05$ equal to the rate, the exponent vanishes and the forward price equals 100 dollars; at $T=0$ every forward price collapses to the spot price regardless of $q$.

## Counterexample and common pitfalls

The statement that dividends always raise the forward price is false. If $q>r$ and $T>0$, the dividend yield reduces the net cost of carry and makes the forward price lower than the spot price. For example, with $S_0=100$, $r=3$ percent, $q=5$ percent and $T=1$, the forward price is $100e^{-0.02}\approx 98.02$ dollars, which is below the spot price. The formula satisfies positive spot and nonnegative yields and shows why storage costs and income enter with opposite signs.

### Common mistake

A common mistake is to set the forward price equal to $S_0(1+r)^T$ while ignoring dividends or storage costs, or to subtract a future dividend from the spot price without discounting it to time zero. Another error is treating a futures price as exactly a forward price when interest rates are stochastic, which ignores the daily settlement convexity adjustment, or forgetting that a cash-and-carry arbitrage also requires financing the spot purchase and handling margin calls.

## Related concepts

This lesson builds on continuous and discrete compounding and present value. It leads to option payoffs and put-call parity, to discrete-dividend and continuous-dividend option pricing and to the commodity and foreign-exchange carry relations used in risk management.
