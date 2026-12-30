# Dynamic delta and delta-gamma hedging

Dynamic hedging keeps a portfolio neutral to movements in the underlying by periodically rebalancing. A delta hedge removes first-order price risk, but because delta changes with the stock price, a large move leaves gamma exposure. Delta-gamma hedging adds a second option position to neutralize both first and second derivatives locally, leaving higher-order and volatility risks to be managed separately.

## Dynamic delta and delta-gamma hedging: definition and assumptions

Let a portfolio have value $V$ with delta $\Delta_p=\partial V/\partial S$ and gamma $\Gamma_p=\partial^2 V/\partial S^2$. For a small stock price change $\Delta S$, the second-order Taylor expansion of the portfolio value change is
$$\Delta V\approx \Delta_p\,\Delta S+\frac{1}{2}\Gamma_p(\Delta S)^2.$$
A delta hedge sets the net delta to zero; after a delta-neutral hedge the residual local profit and loss from a stock move is $\frac{1}{2}\Gamma_p(\Delta S)^2$, which is the gamma exposure. To neutralize both delta and gamma using shares of the underlying plus one hedge option contract with delta $\Delta_h$ and gamma $\Gamma_h$, choose $n$ option contracts and $y$ shares to solve
$$\Gamma_p+n\Gamma_h=0,\qquad \Delta_p+n\Delta_h+y=0.$$
The solution is $n=-\Gamma_p/\Gamma_h$ and $y=-(\Delta_p+n\Delta_h)$. If the hedge option is quoted per contract covering one hundred shares, its delta and gamma in these equations are already in per-contract or per-share units consistently; use a contract multiplier if the Greeks are quoted per share. Delta-gamma hedging is local and assumes continuous frictionless trading, constant volatility and no jumps. It fails if $\Gamma_h=0$ because the gamma equation cannot be solved, or if the second instrument has insufficient gamma; higher-order gamma derivatives, vega, theta and rho remain exposed.

## Dynamic delta and delta-gamma hedging: derivation and core formulas

Differentiate the delta-neutral condition over time using Ito's formula to see why gamma risk is unavoidable with only the underlying. A self-financing delta-hedged portfolio with value $\Pi$ has change
$$d\Pi=\left(V_t+\frac{1}{2}\sigma^2 S^2 V_{SS}\right)dt,$$
because the delta term cancels the Brownian shock. The remaining term is proportional to gamma and theta, so a delta-neutral position still has local exposure to squared stock moves and time decay. Adding a second option gives a second instrument whose gamma can cancel the portfolio's gamma. Solving the two linear equations for $n$ and $y$ makes the coefficients of $\Delta S$ and $(\Delta S)^2$ vanish in the Taylor expansion, so the leading unhedged term is cubic in $\Delta S$, which is small for small moves but grows quickly for large moves. In the Black-Scholes PDE this hedge is exact only in continuous time with continuous rebalancing and frictionless trading; discrete rebalancing leaves residual delta and gamma between trades, and jumps produce non-local price changes that no local Greek hedge removes.

## Dynamic delta and delta-gamma hedging: worked example and boundary cases

Suppose a portfolio has delta 100.00 shares and gamma 400.00. A hedge option has delta 30.00 shares per contract and gamma 50.00 per contract. To make gamma zero, choose
$$n=-\frac{\Gamma_p}{\Gamma_h}=-\frac{400.00}{50.00}=-8.00\text{ contracts},$$
so the investor shorts 8 option contracts. The option position contributes $n\Delta_h=-8.00\times 30.00=-240.00$ shares to delta, leaving a residual delta of
$$\Delta_p+n\Delta_h=100.00-240=-140.00\text{ shares}.$$
To complete the hedge the investor buys $y=-(\Delta_p+n\Delta_h)=140.00$ shares of the underlying. If the hedge option had $\Gamma_h=0$, the gamma equation $-400/0$ would be undefined: a linear instrument such as the underlying or a forward has gamma zero and cannot change a portfolio's gamma, so a second option with nonzero gamma is required. Once both equations are solved, a small stock move changes value only at third order; a large move still leaves gamma and vega risk because the hedge Greeks change.

## Counterexample and common pitfalls

The claim that a delta-gamma neutral portfolio is completely riskless for all stock moves and volatility changes is false. Setting the first two terms of the Taylor expansion to zero removes only the linear and quadratic terms locally; the third derivative, time decay and vega remain. Suppose portfolio and hedge option have the same delta and gamma but different maturities, so their vegas differ; a one percentage point rise in implied volatility changes the two legs by different dollar amounts even though delta and gamma are matched, producing a loss or gain despite the delta-gamma hedge. The example respects the linear algebra of the hedge and isolates the ignored volatility risk rather than an arithmetic error.

### Common mistake

A common mistake is to forget to recompute delta after adding the gamma-hedging option, or to treat option Greek quotes per share as per contract when the contract covers one hundred shares. Another error is to attempt gamma hedging with the underlying alone, which has gamma zero, or to assume continuous rebalancing is free; transaction costs and bid-ask spreads make frequent rebalancing expensive. Finally, a delta-gamma hedge does not neutralize vega or theta, so a volatility shock can still cause large mark-to-market changes.

## Related concepts

This lesson builds on delta and gamma, the remaining Greeks vega, theta and rho, and the Black-Scholes PDE. It leads to options market-making risk management, gamma scalping, static option portfolio replication and the practical limitations of discrete hedging under transaction costs and jumps.
