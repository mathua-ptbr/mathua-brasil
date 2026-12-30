# Black-Scholes-Merton PDE via delta hedging

The Black-Scholes-Merton partial differential equation prices European derivatives on a geometric Brownian motion stock by combining Ito's formula with a delta hedge. By choosing the stock position to eliminate the random Brownian term, the hedged portfolio becomes locally riskless, so no-arbitrage forces its return to equal the risk-free rate. The resulting PDE contains volatility and the interest rate but not the stock's expected return.

## Black-Scholes-Merton PDE derivation: definition and assumptions

Let $V(S,t)$ be the price of a European derivative on a stock $S$ following $dS=\mu S\,dt+\sigma S\,dW$ with constant $\sigma>0$ and constant risk-free rate $r$, and assume the stock pays no dividends. The Black-Scholes-Merton PDE is
$$\frac{\partial V}{\partial t}+\frac{1}{2}\sigma^2 S^2\frac{\partial^2 V}{\partial S^2}+rS\frac{\partial V}{\partial S}-rV=0.$$
A delta hedge holds one option and short $\Delta=\partial V/\partial S$ shares, so the portfolio value is $\Pi=V-\Delta S$ and its instantaneous change is
$$d\Pi=\left(\frac{\partial V}{\partial t}+\frac{1}{2}\sigma^2 S^2\frac{\partial^2 V}{\partial S^2}\right)dt$$
when $\Delta=V_S$. The portfolio is locally riskless, so no-arbitrage requires $d\Pi=r\Pi\,dt=r(V-SV_S)\,dt$, which rearranges to the PDE. The terminal condition is $V(S,T)=g(S)$ for a European payoff $g$, with boundary behavior appropriate to the payoff at $S\to 0$ and $S\to\infty$. The derivation assumes frictionless continuous trading, short selling, perfect divisibility, no transaction costs, constant volatility and rate, and GBM without jumps. The expected stock drift $\mu$ cancels from the hedge and therefore does not appear in the pricing PDE.

## Black-Scholes-Merton PDE derivation: derivation and core formulas

Ito's formula applied to $V(S,t)$ gives
$$dV=\left(V_t+\mu S V_S+\frac{1}{2}\sigma^2 S^2 V_{SS}\right)dt+\sigma S V_S\,dW.$$
The stock itself satisfies $dS=\mu S\,dt+\sigma S\,dW$. Form the self-financing delta-hedged portfolio $\Pi=V-\Delta S$ with $\Delta$ held constant over the instantaneous interval. Then
$$d\Pi=dV-\Delta dS=\left(V_t+\mu S V_S+\frac{1}{2}\sigma^2 S^2 V_{SS}-\Delta\mu S\right)dt+\left(\sigma S V_S-\Delta\sigma S\right)dW.$$
Choosing $\Delta=V_S$ eliminates the $dW$ coefficient, leaving a deterministic change equal to $(V_t+\frac{1}{2}\sigma^2 S^2 V_{SS})dt$. Because the portfolio is riskless over the instant, its return must equal the risk-free rate: $d\Pi=r\Pi\,dt=r(V-V_S S)\,dt$. Equating the deterministic drift and rearranging yields $V_t+\frac{1}{2}\sigma^2 S^2 V_{SS}+rSV_S-rV=0$. Any other choice of $\Delta$ leaves Brownian risk that cannot be priced by the risk-free rate alone, which is why delta hedging is the key step.

## Black-Scholes-Merton PDE derivation: worked example and boundary cases

Suppose an option has value $V=10$ dollars, delta $\Delta=0.6$, the stock trades at $S=100$ dollars and the risk-free rate is 5 percent. The financing carry term in the PDE is
$$r(V-\Delta S)=0.05(10-0.6\times 100)=-2.50\text{ dollars per year}.$$
For a stock at 100 dollars with volatility 20 percent and option gamma $\Gamma=0.02$, the convexity term is
$$\frac{1}{2}\sigma^2 S^2\Gamma=0.5(0.20)^2(100)^2(0.02)=4.00\text{ dollars per year}.$$
If a trader is short 10 call contracts controlling 1000 shares and the option delta is 0.6 per share, the delta-hedge requires
$$10\times 100\times 0.6=600.00\text{ shares}$$
to be purchased. At the boundary of zero volatility the convexity term vanishes and the PDE reduces to a deterministic discounting relation; at zero gamma the local hedge loses its second-order sensitivity.

## Counterexample and common pitfalls

The claim that the expected stock drift $\mu$ must be estimated to price a European option under Black-Scholes is false. The derivation cancels $\mu$ when $\Delta=V_S$ removes the Brownian coefficient, and the PDE contains only $\sigma$, $r$ and the payoff. For instance, two stocks with the same $S=100$, $\sigma=20$ percent and $r=5$ percent but expected returns 5 percent and 15 percent have the same Black-Scholes call and put prices because the delta-hedged portfolio earns only the risk-free rate in both cases. Both stocks satisfy the GBM hypotheses and differ only in physical drift, so the example isolates the irrelevance of $\mu$.

### Common mistake

A common mistake is to build a hedge with a fixed number of shares and forget to rebalance as delta changes, which reintroduces second-order gamma risk; the PDE derivation is instantaneous and continuous. Another error is to omit the financing term $r(V-\Delta S)$ when equating the hedged portfolio return to the risk-free rate, or to use a physical expected return instead of the risk-free rate. Finally, the PDE assumes continuous trading and no jumps; discrete hedging and jump risk invalidate exact replication.

## Related concepts

This lesson builds on geometric Brownian motion, Ito's formula and no-arbitrage replication. It leads to the closed-form Black-Scholes formula through a change of variables to the heat equation, to the option Greeks as derivatives of the solution and to the Feynman-Kac representation of derivative prices.
