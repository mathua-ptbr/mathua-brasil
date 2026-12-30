# Black-Scholes closed-form pricing formula

The Black-Scholes formula solves the Black-Scholes PDE for European calls and puts on a non-dividend-paying stock. It expresses the option price in terms of the current stock price, strike, rate, volatility and time to expiry through the standard normal cumulative distribution function evaluated at d1 and d2.

## Black-Scholes closed-form pricing formula: definition and assumptions

Let $S>0$ be the current stock price, $K>0$ the strike, $r\in\mathbb{R}$ the continuously compounded risk-free rate, $\sigma>0$ the volatility and $T>0$ the time to expiry. Define
$$d_1=\frac{\ln(S/K)+(r+\frac{1}{2}\sigma^2)T}{\sigma\sqrt{T}},\qquad d_2=d_1-\sigma\sqrt{T}.$$
Let $N(x)$ be the standard normal cumulative distribution function. The Black-Scholes prices of a European call and put are
$$C=SN(d_1)-Ke^{-rT}N(d_2),\qquad P=Ke^{-rT}N(-d_2)-SN(-d_1).$$
Here $N(d_2)$ is the risk-neutral probability that the call finishes in the money and is not the call delta; the delta is $N(d_1)$. The formula assumes the stock follows geometric Brownian motion with constant $\sigma$ and $r$, pays no dividends, the option is European, markets are frictionless, trading is continuous, short selling is allowed and there are no jumps or transaction costs. At $T\to 0$ the price tends to the discounted intrinsic value or expiry payoff; as $\sigma\to 0$ the call tends to $e^{-rT}\max(S e^{rT}-K,0)$; deep in- or out-of-the-money limits are governed by $N(d_1)$ and $N(d_2)$ near zero or one. The put-call parity relation $C+K e^{-rT}=P+S$ holds identically for these formulas.

## Black-Scholes closed-form pricing formula: derivation and core formulas

Under the risk-neutral measure the terminal price is $S_T=S\exp((r-\frac{1}{2}\sigma^2)T+\sigma\sqrt{T}Z)$ with $Z\sim\mathcal{N}(0,1)$. The call price is the discounted risk-neutral expectation
$$C=e^{-rT}E^{\mathbb{Q}}[(S_T-K)^+]=e^{-rT}\int_{Z>z^*}(S e^{(r-\frac{1}{2}\sigma^2)T+\sigma\sqrt{T}z}-K)\phi(z)\,dz,$$
where $z^*=(\ln(K/S)-(r-\frac{1}{2}\sigma^2)T)/(\sigma\sqrt{T})=-d_2$. Splitting the integral into the stock term and the strike term and completing squares in the exponential yields $SN(d_1)-Ke^{-rT}N(d_2)$, with the two normal integrals giving $N(d_2)$ and $N(d_1)$. Alternatively, changing variables $y=\ln S_t$ and $t\to T-t$ transforms the Black-Scholes PDE into the heat equation, whose fundamental solution is the normal density; integrating against the terminal payoff gives the same formula. The put formula follows either by repeating the expectation with $(K-S_T)^+$ or by substituting the call formula into put-call parity.

## Black-Scholes closed-form pricing formula: worked example and boundary cases

Take $S=100$, $K=100$, $r=5$ percent, $\sigma=20$ percent and $T=1$ year. Then
$$d_1=\frac{\ln(1)+(0.05+0.02)}{0.20}=0.35,\qquad d_2=0.35-0.20=0.15.$$
Using standard normal values $N(0.35)\approx 0.6368$ and $N(0.15)\approx 0.5596$, the call price is
$$C=100(0.6368)-100e^{-0.05}(0.5596)=10.45\text{ dollars}.$$
The put price is
$$P=100e^{-0.05}N(-0.15)-100N(-0.35)=5.57\text{ dollars},$$
and parity checks: $C-P=10.45-5.57=4.88\approx S-Ke^{-rT}=100-95.12=4.88$. At the boundary $\sigma\to 0$ the call value approaches $\max(S-Ke^{-rT},0)$; at $T\to 0$ it approaches $\max(S-K,0)$; when $S\to\infty$ the call approaches $S-Ke^{-rT}$ and when $S\to 0$ it approaches zero.

## Counterexample and common pitfalls

The claim that the Black-Scholes European put formula also gives the price of an American put is false. Consider a deep in-the-money American put with $K=110$, $S=100$, $r=5$ percent and small volatility. Immediate exercise pays 10 dollars whereas waiting discounts the strike payment and exposes the holder to the stock recovering; in a one-step comparison the American value can be strictly above the European value. Since the closed-form formula assumes European exercise and no early stopping, it can understate the American put. The example satisfies the European formula's own hypotheses while violating the European exercise restriction, which is exactly the hypothesis that fails for the American option.

### Common mistake

A common mistake is to interpret $N(d_2)$ as the option delta; the delta is $N(d_1)$ and $N(d_2)$ is the risk-neutral exercise probability. Other frequent errors are using time in days rather than years, dividing the rate by 252 or 365 when the formula expects a continuously compounded annual rate, using an annual discrete rate without converting $Ke^{-rT}$, or applying the formula to an American option or to a stock with dividends without replacing $S$ by $Se^{-qT}$ and adjusting the drift. Always verify put-call parity as an arithmetic check on the two prices.

## Related concepts

This lesson solves the Black-Scholes-Merton PDE and connects to risk-neutral valuation and put-call parity. It is the basis for the option Greeks, implied volatility, dividend and foreign-exchange variants, the Feynman-Kac representation, local volatility models and the multi-step binomial limit.
