# Option Greeks: Vega, Theta and Rho

Vega, theta and rho measure option price sensitivity to volatility, calendar time and the risk-free rate. Together with delta and gamma they form the local risk profile of an option. Vega is largest for at-the-money long-dated options, theta captures time decay and rho measures interest-rate sensitivity.

## Option vega, theta and rho: definition and assumptions

For a European option priced by the Black-Scholes formula with $d_1,d_2$ as before, the remaining first-order Greeks are
$$\nu=\frac{\partial V}{\partial \sigma}=S\phi(d_1)\sqrt{T},\qquad
\Theta=\frac{\partial V}{\partial t},\qquad
\rho=\frac{\partial V}{\partial r}.$$
With $t$ measured as calendar time and $T$ as time to expiry, $V$ declines as $T$ shrinks, so the call theta is
$$\Theta_{\text{call}}=-\frac{S\phi(d_1)\sigma}{2\sqrt{T}}-rKe^{-rT}N(d_2),$$
and the put theta is $-\frac{S\phi(d_1)\sigma}{2\sqrt{T}}+rKe^{-rT}N(-d_2)$. The call rho is
$$\rho_{\text{call}}=KTe^{-rT}N(d_2),$$
while the put rho is $-KTe^{-rT}N(-d_2)$. Vega is positive and identical for calls and puts with the same strike and expiry. Its units are dollars per unit of decimal volatility; a one percentage point volatility move changes the price by about $\nu/100$. Theta is usually quoted per year and often divided by 365 or 252 for daily decay, while rho is quoted per unit change in the decimal rate. The formulas assume the Black-Scholes model with constant volatility and rate, European exercise and no dividends. At $T\to 0$, vega tends to zero for fixed moneyness away from the strike while theta can become very large in magnitude near the strike; deep in or out of the money many Greeks approach zero.

## Option vega, theta and rho: derivation and core formulas

Differentiate the call formula $C=SN(d_1)-Ke^{-rT}N(d_2)$ with respect to $\sigma$. Both $d_1$ and $d_2$ depend on $\sigma$ with derivatives $\partial d_1/\partial\sigma=\sqrt{T}-d_2/\sigma$ and $\partial d_2/\partial\sigma=\partial d_1/\partial\sigma-\sqrt{T}$. Using $\partial C/\partial d_1=S\phi(d_1)\frac{\partial d_1}{\partial\sigma}$ and $\partial C/\partial d_2=-Ke^{-rT}\phi(d_2)\frac{\partial d_2}{\partial\sigma}$, the identity $S\phi(d_1)=Ke^{-rT}\phi(d_2)$ cancels all terms except $S\phi(d_1)\sqrt{T}$, giving $\nu=S\phi(d_1)\sqrt{T}$. Differentiating with respect to $r$ gives the two terms in $Ke^{-rT}N(d_2)$: the derivative of $N(d_2)$ with respect to $r$ combines with the derivative of $d_1,d_2$ and cancels against the $S$-term by the same identity, leaving $\rho=KTe^{-rT}N(d_2)$. For theta, note that $\partial C/\partial t=-\partial C/\partial T$. Differentiating the call price with respect to $T$ and simplifying using the same identity yields $\Theta_{\text{call}}=-\frac{S\phi(d_1)\sigma}{2\sqrt{T}}-rKe^{-rT}N(d_2)$, with the first term from the time decay of the stock-volatility density and the second from discounting the strike. Put Greeks follow from put-call parity or direct differentiation.

## Option vega, theta and rho: worked example and boundary cases

Using the at-the-money data $S=100$, $K=100$, $r=5$ percent, $\sigma=20$ percent, $T=1$, we have $d_1=0.35$, $d_2=0.15$, $\phi(0.35)\approx 0.3752$, $N(d_2)\approx 0.5596$. Then
$$\nu=100(0.3752)\sqrt{1}=37.52\text{ dollars per unit volatility},$$
$$\Theta_{\text{call}}=-\frac{100(0.3752)(0.20)}{2}-0.05(100)e^{-0.05}(0.5596)=-6.41\text{ dollars per year},$$
$$\rho_{\text{call}}=(100)(1)e^{-0.05}(0.5596)=53.23\text{ dollars per unit rate}.$$
The annual theta corresponds to about $-0.02$ dollars per calendar day. If volatility rises by one percentage point from 20 percent to 21 percent, the call price increases by approximately $37.52/100=0.38$ dollars. At the boundary of zero time to expiry, vega vanishes for fixed $d_1$ away from a discontinuous payoff; at $\sigma=0$ the probabilistic terms collapse to deterministic intrinsic values and theta from the volatility term vanishes.

## Counterexample and common pitfalls

The claim that vega is negative for a long put is false. A European put and call with the same strike and expiry have the same vega $S\phi(d_1)\sqrt{T}>0$ because increasing volatility raises the value of both the upside and downside optionality. In the worked data both have vega 37.52 dollars per unit volatility. A short option position reverses the sign to negative vega, but a long put does not. The counterexample satisfies the Black-Scholes European hypotheses and isolates the sign distinction between long and short positions rather than between calls and puts.

### Common mistake

A common mistake is to quote theta per day using a calendar convention different from the one used to annualize volatility or to fail to divide vega by one hundred when reporting sensitivity to a one percentage point volatility move. Another error is to assign a negative rho to a call or a positive rho to a put; call rho is positive because higher rates lower the discounted strike, while put rho is negative. Greeks also assume constant volatility and rate, so in a market with a volatility smile, vega itself changes with strike and expiry and a single Black-Scholes vega understates the full volatility exposure.

## Related concepts

This lesson builds on the Black-Scholes closed-form formula and the delta and gamma Greeks. It leads to delta-gamma-vega hedging, implied volatility calculations, theta-gamma relations in the Black-Scholes PDE and risk management of option portfolios across volatility and rate scenarios.
