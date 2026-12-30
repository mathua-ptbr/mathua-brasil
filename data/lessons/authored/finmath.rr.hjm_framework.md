# Heath-Jarrow-Morton forward-rate drift condition

The Heath-Jarrow-Morton framework models the entire forward-rate curve directly as a diffusion process with a deterministic initial curve. No arbitrage restricts the drift of every forward rate to be a deterministic function of its volatility across maturities, eliminating the possibility of riskless profits from trading bonds of different maturities while retaining enough freedom to fit the initial term structure and volatility surface.

## Heath-Jarrow-Morton forward-rate framework: definition and assumptions

Let $f(t,T)$ be the instantaneous continuously compounded forward rate at time $t$ for borrowing or lending at date $T\ge t$. Under a risk-neutral measure, the single-factor HJM dynamics are
$$df(t,T)=\alpha(t,T)\,dt+\sigma(t,T)\,dW_t,$$
with deterministic initial forward curve $f(0,T)$ and adapted volatility function $\sigma(t,T)$. No arbitrage requires the drift restriction
$$\alpha(t,T)=\sigma(t,T)\int_t^T \sigma(t,s)\,ds.$$
For $K$ Brownian factors the drift generalizes to $\alpha(t,T)=\sum_{k=1}^{K}\sigma_k(t,T)\int_t^T \sigma_k(t,s)\,ds$. The zero-coupon bond price is $B(t,T)=\exp(-\int_t^T f(t,s)\,ds)$, and its log volatility is $-\int_t^T\sigma(t,s)\,ds$, so the bond return volatility is the integrated forward-rate volatility. With constant forward-rate volatility $\sigma(t,T)=\sigma$, the drift is $\alpha(t,T)=\sigma^2(T-t)$ and the bond volatility is $\sigma(T-t)$. The framework assumes frictionless trading, continuous trading in a continuum of maturities, no arbitrage, no default and a risk-neutral measure with well-defined stochastic integrals. HJM contains Vasicek and Hull-White as special cases with particular volatility functions and initial curves. The no-arbitrage condition is a restriction on drift given volatility; specifying volatility and an initial curve completely determines the risk-neutral dynamics.

## Heath-Jarrow-Morton forward-rate framework: derivation and core formulas

Start from the bond price equation and the definition of the forward curve. The instantaneous forward rate satisfies $f(t,T)=-\partial_T\ln B(t,T)$, and the short rate is $r_t=f(t,t)$. Over a small interval $dt$, the excess return on a $T$-maturity bond relative to the short rate is a stochastic integral of its volatility:
$$\frac{dB(t,T)}{B(t,T)}=r_t\,dt-\left(\int_t^T\sigma(t,s)\,ds\right)dW_t^{\mathbb{Q}}$$
under the risk-neutral measure. Applying Ito's formula to $\ln B(t,T)=-\int_t^T f(t,s)\,ds$ and comparing differentials yields
$$df(t,T)=\left[\sigma(t,T)\int_t^T\sigma(t,s)\,ds\right]dt-\sigma(t,T)\,dW_t^{\mathbb{Q}}$$
when the drift is zero in the risk-neutral bond dynamics. More generally, writing $df=\alpha\,dt+\sigma\,dW$ and requiring the bond price discounted by the money-market account to be a martingale forces the drift condition above: any other drift lets an investor construct a self-financing portfolio of bonds with zero initial cost and positive expected return without risk, a violation of no arbitrage. Conversely, when the drift restriction holds, bond prices are martingales after discounting and the model is arbitrage-free. Because the drift is determined by $\sigma$ through an integral, the modeller chooses the initial forward curve and the volatility function rather than an independent drift. The bond price volatility follows by integrating $\partial_T\ln B$ and equals $\int_t^T\sigma(t,s)ds$. For a constant $\sigma$ the drift becomes $\sigma^2(T-t)$ and the bond volatility $\sigma(T-t)$; for a linear volatility $\sigma(t,T)=a(T-t)$ the integral is $a(T-t)^2/2$ and the drift is $a^2(T-t)^3/2$.

## Heath-Jarrow-Morton forward-rate framework: worked example and boundary cases

Suppose a single-factor HJM model has constant forward-rate volatility $\sigma=10$ percent per year and initial forward curve arbitrary. At time zero, for maturity $T=5$ years, the no-arbitrage drift is
$$\alpha(0,5)=\sigma^2 T=(0.10)^2(5)=0.05,$$
or 5.00 percent per year. The log volatility of the five-year zero-coupon bond is
$$\int_0^5\sigma\,ds=\sigma T=0.50,$$
or 50.00 percent. If instead the volatility is linear, $\sigma(t,T)=a(T-t)$ with $a=10$ percent per year, then for $T=2$ years
$$\alpha(0,2)=\frac{a^2T^3}{2}=\frac{(0.10)^2(2)^3}{2}=0.04,$$
or 4.00 percent per year. At the boundary $\sigma=0$ the no-arbitrage drift is zero and the forward curve is deterministic, equal to its initial value; as $T\to0$ the drift with constant volatility vanishes because the integral interval shrinks to zero. For linear volatility the drift vanishes cubically as $T\to0$, reflecting the even faster decay of the volatility near maturity.

## Counterexample and common pitfalls

The claim that arbitrary choices of forward-rate volatility and forward-rate drift produce an arbitrage-free interest-rate model is false. Set the forward-rate volatility to $\sigma=10$ percent and maturity $T=5$ so that no-arbitrage drift is 5.00 percent per year, but choose drift $\alpha=0$ instead. Then long-maturity bond prices carry a risk exposure $\sigma T$ to Brownian shocks while their drift is lower than required by the no-arbitrage condition; by taking long and short positions across maturities an investor can construct a portfolio with positive expected excess return and no initial cost or risk, an arbitrage. The counterexample satisfies the diffusion form and an initial forward curve, and it isolates why HJM imposes the drift integral condition rather than allowing drift to be chosen independently.

### Common mistake

A common mistake is to choose the forward-rate drift freely in an HJM simulation and then price bonds without enforcing $\alpha(t,T)=\sigma(t,T)\int_t^T\sigma(t,s)ds$. Another error is to confuse the volatility of the forward rate with the volatility of the bond price: the bond volatility is the integral of forward-rate volatilities over maturities, not the pointwise forward volatility at $T$. For multiple factors, the drift involves the sum over factors of each volatility times its own integral, so ignoring correlation between factors breaks the no-arbitrage condition. Finally, HJM requires a smooth initial forward curve and sufficient integrability; naive discretization can introduce negative levels of forward variance or arbitrage in the simulated curve.

## Related concepts

This lesson builds on forward rates, spot rates and short-rate models such as Hull-White. It leads to the BGM/LIBOR market model, HJM tree and simulation methods, Gaussian HJM closed-form bond option prices and the local-volatility and stochastic-volatility models for interest-rate smiles.
