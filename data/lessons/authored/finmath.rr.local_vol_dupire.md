# Local volatility and Dupire's equation

Local volatility models specify the instantaneous diffusion coefficient as a deterministic function of stock price and time. Dupire's equation extracts that function uniquely from a complete surface of European call prices, while the Breeden-Litzenberger relation links strike convexity to the risk-neutral probability density. Together they show how the volatility smile can be encoded in a one-factor diffusion.

## Local volatility and Dupire's equation: definition and assumptions

Let $C(K,T)$ be the price of a European call with strike $K>0$ and maturity $T>0$ on a stock paying continuous dividend yield $q\ge0$ with risk-free rate $r\in\mathbb{R}$. In a local-volatility model the stock follows
$$\frac{dS_t}{S_t}=(r-q)\,dt+\sigma_{\text{loc}}(S_t,t)\,dW_t^{\mathbb{Q}},$$
where $\sigma_{\text{loc}}$ is a deterministic function of price and time. Dupire's equation relates the local variance to call-price derivatives:
$$\frac{\partial C}{\partial T}=\frac{1}{2}\sigma_{\text{loc}}^2(K,T)K^2\frac{\partial^2 C}{\partial K^2}-(r-q)K\frac{\partial C}{\partial K}-qC.$$
Solving for local variance when the denominator is nonzero gives
$$\sigma_{\text{loc}}^2(K,T)=\frac{\frac{\partial C}{\partial T}+(r-q)K\frac{\partial C}{\partial K}+qC}{\frac{1}{2}K^2\frac{\partial^2 C}{\partial K^2}}.$$
In the zero-rate, zero-dividend case this simplifies to $\sigma_{\text{loc}}^2=2(\partial C/\partial T)/(K^2\partial^2C/\partial K^2)$. The Breeden-Litzenberger relation gives the risk-neutral density of $S_T$ at strike $K$ as
$$\rho_T(K)=e^{rT}\frac{\partial^2 C}{\partial K^2}.$$
The total implied variance smile is commonly written as $w(k)=\sigma_{\text{imp}}^2(k)T$ in log-moneyness $k=\ln(K/F)$, with slope $dw/dk$ governing the skew of local volatility. The formulas require a smooth arbitrage-free call surface with strictly positive strike convexity $\partial^2C/\partial K^2>0$, regular derivatives and appropriate boundary conditions; if strike convexity is negative the implied density and local variance are invalid and the surface admits arbitrage. When implied volatility is constant across strikes and maturities, $\sigma_{\text{loc}}$ is constant and equal to that implied volatility; when the smile varies, local volatility generally differs from implied volatility and depends on both strike and maturity.

## Local volatility and Dupire's equation: derivation and core formulas

Breeden-Litzenberger follows by differentiating the risk-neutral call price $C(K,T)=e^{-rT}E^{\mathbb{Q}}[(S_T-K)^+]$ twice with respect to $K$. The first derivative is $-e^{-rT}\mathbb{Q}(S_T>K)$ and the second derivative is $e^{-rT}$ times the density $\rho_T(K)$ of $S_T$ at $K$ (for a continuous distribution), so $\rho_T(K)=e^{rT}C_{KK}$. To derive Dupire's equation, write the martingale representation of the call price and use the Tanaka-Meyer formula or differentiate the Fokker-Planck equation for the transition density. The density $\rho(t,S)$ of the local-volatility diffusion satisfies the forward Kolmogorov equation
$$\frac{\partial\rho}{\partial t}=-\frac{\partial}{\partial S}\left((r-q)S\rho\right)+\frac{1}{2}\frac{\partial^2}{\partial S^2}\left(\sigma_{\text{loc}}^2(S,t)S^2\rho\right).$$
Integrating this equation against $(S-K)^+$ over $S$ from $K$ to infinity, integrating by parts using the payoff derivatives and boundary terms, yields
$$C_T=\frac{1}{2}\sigma_{\text{loc}}^2(K,T)K^2C_{KK}-(r-q)KC_K-qC,$$
after using the risk-neutral forward drift $r-q$ to cancel the remaining call term. Solving for $\sigma_{\text{loc}}^2$ gives Dupire's formula. The smile slope relation for total variance is obtained by differentiating $w(k)=\sigma_{\text{imp}}^2T$; in simple polynomial parameterizations $w(k)=a+bk^2$, the derivative is $dw/dk=2bk$, which is zero at the money and changes sign across the wings.

## Local volatility and Dupire's equation: worked example and boundary cases

Suppose a zero-rate, zero-dividend call surface has strike $K=100$ dollars, time derivative $\partial C/\partial T=2.00$ dollars per year and strike convexity $\partial^2 C/\partial K^2=0.02$ per dollar. Dupire's simplified formula gives
$$\sigma_{\text{loc}}^2=\frac{2(2)}{100^2(0.02)}=0.02,$$
so local volatility is $\sigma_{\text{loc}}=\sqrt{0.02}=14.14$ percent. If the total implied variance smile is parameterized as $w(k)=a+0.50k^2$, then at log-moneyness $k=0.20$ the slope is
$$\frac{dw}{dk}=2(0.50)(0.20)=0.20.$$
For the density relation, if $r=5$ percent, $T=1$ and the second strike derivative is 0.01 per dollar, Breeden-Litzenberger gives
$$\rho_1(K)=e^{0.05}(0.01)=0.01,$$
a positive risk-neutral density. At the boundary of a flat implied-volatility surface with constant $\sigma$, Dupire returns $\sigma_{\text{loc}}=\sigma$; as strike convexity tends to zero the local variance formula becomes singular because the implied density vanishes, so the surface must be handled with care in the wings.

## Counterexample and common pitfalls

The claim that any smooth function $C(K,T)$ can serve as a call price surface with a real local volatility is false. The Breeden-Litzenberger relation requires $\partial^2C/\partial K^2\ge0$ because it equals $e^{-rT}$ times a probability density. If a proposed surface has a region where call prices are concave in strike, then $\partial^2C/\partial K^2<0$, the implied risk-neutral density is negative, and Dupire's formula would produce a negative local variance $\sigma_{\text{loc}}^2<0$, which cannot correspond to any real diffusion. Such a surface violates static no-arbitrage (butterfly spreads with negative cost) before local volatility is even considered. The counterexample satisfies differentiability of the surface but fails convexity, isolating the arbitrage constraint that Dupire's denominator must be positive.

### Common mistake

A common mistake is to equate local volatility with implied volatility at the same strike and maturity. Dupire's formula differentiates call prices with respect to both maturity and strike, so a smile with nonzero term structure produces a local-volatility surface that differs from the implied-volatility surface, especially near the money and in the wings. Another error is to omit the $(r-q)KC_K+qC$ terms when rates or dividends are nonzero, which biases the local variance; similarly, using log-moneyness $k$ as if it were strike $K$ without converting the derivatives introduces errors. Finally, interpolating implied volatilities without enforcing strike convexity or calendar arbitrage can generate negative local variance and unstable hedges, so smoothing and arbitrage checks are essential before applying Dupire's equation.

## Related concepts

This lesson builds on implied volatility, the Black-Scholes formula and risk-neutral densities. It connects to the smile and skew observed in option markets, to stochastic-volatility models such as Heston that generate smiles, and to local-volatility Monte Carlo and finite-difference pricing used for exotic and American options.
