# Option Greeks: Delta and Gamma

Delta measures the sensitivity of an option price to a change in the underlying stock price and is the hedge ratio for a first-order replication. Gamma measures the rate at which delta itself changes with the stock price, capturing the curvature of the option value and the risk left behind by a static delta hedge.

## Option delta and gamma: definition and assumptions

For a European option on a non-dividend-paying stock with price $V(S,t)$, delta and gamma are the partial derivatives
$$\Delta=\frac{\partial V}{\partial S},\qquad \Gamma=\frac{\partial^2 V}{\partial S^2}.$$
Under the Black-Scholes model with $d_1$ and $d_2$ as defined in the closed-form formula, the call and put deltas are
$$\Delta_{\text{call}}=N(d_1),\qquad \Delta_{\text{put}}=N(d_1)-1,$$
so $\Delta_{\text{call}}-\Delta_{\text{put}}=1$. Gamma is the same for a call and put with the same strike and expiry:
$$\Gamma=\frac{N'(d_1)}{S\sigma\sqrt{T}}=\frac{\phi(d_1)}{S\sigma\sqrt{T}},$$
where $\phi$ is the standard normal density. The formulas assume the Black-Scholes hypotheses of geometric Brownian motion with constant volatility and rate, European exercise and no dividends. A call delta lies in $(0,1)$ and a put delta lies in $(-1,0)$; deep in-the-money calls approach delta one, deep out-of-the-money calls approach zero, and gamma is positive for long option positions and peaks near the strike and near expiry. Delta is not the risk-neutral probability that the option expires in the money; that probability is $N(d_2)$ for a call.

## Option delta and gamma: derivation and core formulas

Differentiate the call price $C=SN(d_1)-Ke^{-rT}N(d_2)$ with respect to $S$. Note that
$$\frac{\partial d_1}{\partial S}=\frac{\partial d_2}{\partial S}=\frac{1}{S\sigma\sqrt{T}}.$$
By the chain rule,
$$\Delta=\frac{\partial C}{\partial S}=N(d_1)+S\phi(d_1)\frac{1}{S\sigma\sqrt{T}}-Ke^{-rT}\phi(d_2)\frac{1}{S\sigma\sqrt{T}}.$$
The last two terms cancel because the Black-Scholes identity $S\phi(d_1)=Ke^{-rT}\phi(d_2)$ holds; substituting $d_1-d_2=\sigma\sqrt{T}$ verifies it. Hence $\Delta_{\text{call}}=N(d_1)$. For the put, differentiating $P=Ke^{-rT}N(-d_2)-SN(-d_1)$ gives $\Delta_{\text{put}}=-N(-d_1)=N(d_1)-1$, or obtain it from put-call parity by differentiating $C-P=S-Ke^{-rT}$ to get $\Delta_{\text{call}}-\Delta_{\text{put}}=1$. Gamma is the derivative of delta with respect to $S$:
$$\Gamma=\frac{\partial N(d_1)}{\partial S}=\phi(d_1)\frac{1}{S\sigma\sqrt{T}},$$
and the same expression follows for the put because differentiating the constant $-1$ in $\Delta_{\text{put}}$ contributes zero. Gamma is always positive for plain vanilla European options, which makes their price convex in the underlying.

## Option delta and gamma: worked example and boundary cases

For $S=100$, $K=100$, $r=5$ percent, $\sigma=20$ percent and $T=1$ year we computed $d_1=0.35$ and $d_2=0.15$. Then
$$\Delta_{\text{call}}=N(0.35)=0.6368,\qquad \Delta_{\text{put}}=N(0.35)-1=-0.3632.$$
The gamma is
$$\Gamma=\frac{\phi(0.35)}{100\times 0.20\times\sqrt{1}}=0.0188.$$
Thus a one-dollar rise in the stock increases the call value by about 0.6368 dollars, and the call delta itself rises by about 0.0188 for each dollar of stock price increase. At the boundary where $S$ is far above $K$, $N(d_1)\to 1$ and gamma approaches zero; when $S$ is far below $K$, $N(d_1)\to 0$ and gamma also approaches zero. Gamma reaches its maximum near at-the-money and grows as maturity approaches, which is why hedging near expiry is sensitive to small stock moves.

## Counterexample and common pitfalls

The claim that call delta equals the probability that the call expires in the money is false. In the same example, the call delta is $N(d_1)=0.6368$, while the risk-neutral probability of finishing in the money is $N(d_2)=0.5596$. The two numbers differ because the call delta weights the discounted stock payoff in the risk-neutral expectation and arises from the stock-price term in the Black-Scholes integral, whereas $N(d_2)$ is the probability of the event $S_T>K$. Both are valid quantities in the same model, so treating delta as a probability misstates the hedge ratio and the exercise likelihood.

### Common mistake

A common mistake is to quote put delta as positive or to forget the relation $\Delta_{\text{call}}-\Delta_{\text{put}}=1$; a put delta is negative for a non-dividend stock because the put loses value when the stock rises. Another error is to ignore the contract multiplier of one hundred shares when translating per-share delta into hedge shares, or to compute gamma with the normal density missing the factor $S\sigma\sqrt{T}$. Finally, delta and gamma are local sensitivities that change as $S$ and time change, so a static hedge does not remain delta-neutral.

## Related concepts

This lesson builds on the Black-Scholes closed-form formula and the PDE derivation. It leads to dynamic delta and delta-gamma hedging, the remaining Greeks vega, theta and rho, and the gamma-theta trade-off in option market making.
