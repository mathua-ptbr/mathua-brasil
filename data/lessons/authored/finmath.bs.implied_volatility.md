# Implied volatility and the volatility smile

Implied volatility is the Black-Scholes volatility that reproduces an observed option price for fixed strike, expiry, rate and underlying price. Because vega is positive for European options, the Black-Scholes price is increasing in volatility and an implied value is unique when the market price lies within no-arbitrage bounds. When implied volatilities differ across strikes and maturities, they trace a volatility smile or skew rather than a single constant parameter.

## Implied volatility and the volatility smile: definition and assumptions

Let $C^{\text{BS}}(S,K,T,r,\sigma)$ be the Black-Scholes European call price and $C^{\text{mkt}}$ an observed market price with the same $S,K,T,r$. The implied volatility $\sigma_{\text{imp}}>0$ solves
$$C^{\text{BS}}(S,K,T,r,\sigma_{\text{imp}})=C^{\text{mkt}}.$$
For a European call with $S,K,T>0$ and $\sigma>0$, vega is positive, so the Black-Scholes price is strictly increasing in $\sigma$. As $\sigma\to 0$ the call price approaches the deterministic payoff value $\max(S-Ke^{-rT},0)$; as $\sigma\to\infty$ it approaches $S$. Therefore an implied volatility exists and is unique whenever
$$\max(S-Ke^{-rT},0)<C^{\text{mkt}}<S,$$
and no solution exists if the market price violates these bounds. Newton's method updates a current guess $\sigma_0$ by
$$\sigma_{1}=\sigma_0-\frac{C^{\text{BS}}(\sigma_0)-C^{\text{mkt}}}{\nu(\sigma_0)},$$
where $\nu=\partial C^{\text{BS}}/\partial\sigma=S\phi(d_1)\sqrt{T}$. The volatility smile is the graph of implied volatility against strike for a fixed expiry, with skew defined as the difference between out-of-the-money put and call implied volatilities, and butterfly as the average wing volatility minus at-the-money volatility. The method assumes the Black-Scholes formula structure only as a quotation convention; if the true model has jumps, stochastic volatility or trading frictions, implied volatility varies with strike and maturity rather than being constant.

## Implied volatility and the volatility smile: derivation and core formulas

First show monotonicity. Differentiating the call price with respect to $\sigma$ gives vega $\nu=S\phi(d_1)\sqrt{T}>0$, so for fixed $S,K,T,r$ the call price is strictly increasing in $\sigma$. Its limit as $\sigma\downarrow0$ is the discounted intrinsic value of the forward payoff, $e^{-rT}\max(Se^{rT}-K,0)=\max(S-Ke^{-rT},0)$, and its limit as $\sigma\to\infty$ is $S$ because $N(d_1)\to1$ and $Ke^{-rT}N(d_2)\to0$. By continuity and strict monotonicity, every market price strictly between these limits has exactly one implied volatility. Newton's method solves $f(\sigma)=C^{\text{BS}}(\sigma)-C^{\text{mkt}}=0$ by linearizing $f$ around $\sigma_0$: $0\approx f(\sigma_0)+\nu(\sigma_0)(\sigma_1-\sigma_0)$, which rearranges to the update formula. Repeating the update converges quadratically when the starting guess is near the root and vega is not tiny, though deep out-of-the-money options with very small vega require bracketing or bisection safeguards. Converting a decimal volatility change to percent multiplies by one hundred, so an update $\Delta\sigma$ in decimal form corresponds to $100\Delta\sigma$ percentage points.

## Implied volatility and the volatility smile: worked example and boundary cases

Suppose a European option has an initial Black-Scholes volatility of 30 percent, the market price exceeds the model price by 0.70 dollars and vega at the current volatility is 35 dollars per unit volatility. One Newton step gives
$$\sigma_1=30-100\times\frac{0.70}{35}=30-2=28.00\text{ percent},$$
because the decimal update $-0.70/35=-0.02$ corresponds to $-2$ percentage points. For a volatility smile with a 25-delta put implied volatility of 25 percent, an at-the-money implied volatility of 20 percent and a 25-delta call implied volatility of 18 percent, the skew is
$$25-18=7.00\text{ percentage points},$$
and the butterfly is
$$\frac{25+18}{2}-20=1.50\text{ percentage points}.$$
At the boundary where the market price equals the lower bound $\max(S-Ke^{-rT},0)$, implied volatility approaches zero; when the market price equals $S$, implied volatility diverges to infinity and no finite Black-Scholes volatility matches it. When put and call implied volatilities are equal and flat across strikes, the smile skew and butterfly are both zero.

## Counterexample and common pitfalls

The claim that every observed European option price has a finite implied volatility is false. Take $S=100$, $K=100$, $r=5$ percent and $T=1$, so the no-arbitrage lower bound is $100-100e^{-0.05}\approx 4.76$ dollars. Suppose a call trades at 2 dollars, below that lower bound. Even as $\sigma\to0$ the Black-Scholes call price approaches 4.76 dollars and it increases with $\sigma$, so it can never equal 2 dollars; the market price itself violates no-arbitrage parity and no finite implied volatility exists. The example satisfies positive $S,K,T$ and a valid rate, and it isolates a market price below the lower bound rather than an insufficiency of Newton's method.

### Common mistake

A common mistake is to treat implied volatility as a forecast of future realized volatility or as a fixed property of the stock; it is the volatility inputs that make a model price match a particular option quote, and it varies across strikes and expiries. Another error is to update volatility in decimal units while quoting it in percent without the factor of one hundred, as seen in Newton's method. Applying Newton blindly when vega is near zero or the price lies outside the no-arbitrage bounds can produce negative or explosive volatility estimates; bracket the root and check the bounds first. Finally, averaging put and call implied volatilities at different strikes without matching expiry and delta convention mixes smile points.

## Related concepts

This lesson builds on the Black-Scholes closed-form formula and vega. It leads to the volatility smile and skew observed in option markets, local volatility and Dupire's equation, stochastic-volatility models such as Heston and the calibration of model parameters to market option prices.
