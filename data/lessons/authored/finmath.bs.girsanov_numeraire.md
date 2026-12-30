# Girsanov theorem and change of numeraire

Girsanov's theorem changes the probability measure of a Brownian motion by adding a drift to the driving process while preserving no-arbitrage pricing. In finance the change from the physical measure to the risk-neutral measure removes the market price of risk from every traded asset, and changing the numeraire generalizes the same idea to forward and foreign-currency measures.

## Girsanov theorem and change of numeraire: definition and assumptions

Let $W_t$ be a Brownian motion under a probability measure $\mathbb{P}$ and let $\lambda_t$ be an adapted process satisfying the integrability conditions of Girsanov's theorem, such as Novikov's condition. Define the Radon-Nikodym density
$$\zeta_T=\exp\left(-\int_0^T\lambda_s\,dW_s-\frac{1}{2}\int_0^T\lambda_s^2\,ds\right)$$
and set $d\mathbb{Q}=\zeta_T\,d\mathbb{P}$ on the horizon $[0,T]$. Then $\mathbb{Q}$ is equivalent to $\mathbb{P}$, and the process
$$W_t^{\mathbb{Q}}=W_t+\int_0^t\lambda_s\,ds$$
is a Brownian motion under $\mathbb{Q}$. For constant $\lambda$, the density simplifies to $\zeta_T=\exp(-\lambda W_T-\frac{1}{2}\lambda^2T)$. In the Black-Scholes model with stock drift $\mu$, volatility $\sigma>0$ and risk-free rate $r$, choosing the market price of risk $\lambda=(\mu-r)/\sigma$ converts the physical dynamics $dS=\mu S\,dt+\sigma S\,dW$ into the risk-neutral dynamics $dS=rS\,dt+\sigma S\,dW^{\mathbb{Q}}$ (or $dS=(r-q)S\,dt+\sigma S\,dW^{\mathbb{Q}}$ with dividend yield $q$). A change of numeraire works similarly: when prices are divided by a positive traded numeraire $N_t$, the ratio $V_t/N_t$ is a martingale under the measure associated with $N$. The assumptions require integrable $\lambda$, equivalent measures and no arbitrage; if $\lambda=0$ the two measures coincide.

## Girsanov theorem and change of numeraire: derivation and core formulas

Girsanov's theorem is proved by verifying that $\zeta_t$ is a positive martingale and applying Ito's formula to $\zeta_t f(W_t,t)$ to show that expectations under $\mathbb{Q}$ correspond to $\mathbb{P}$-expectations weighted by $\zeta_T$. Under $\mathbb{Q}$, the quadratic variation of $W^{\mathbb{Q}}$ equals $t$ and its increments are Gaussian with zero mean, so it is a Brownian motion. For the stock, substitute $dW=dW^{\mathbb{Q}}-\lambda\,dt$ into the physical SDE:
$$\frac{dS}{S}=\mu\,dt+\sigma(dW^{\mathbb{Q}}-\lambda\,dt)=(\mu-\sigma\lambda)\,dt+\sigma\,dW^{\mathbb{Q}}.$$
Choosing $\lambda=(\mu-r)/\sigma$ makes the drift $\mu-\sigma(\mu-r)/\sigma=r$, so the discounted stock price $e^{-rt}S_t$ is a local martingale and, with integrability, a martingale. For a dividend yield $q$ the drift target is $r-q$ and $\lambda=(\mu-(r-q))/\sigma$. Under the money-market numeraire $B_t=e^{rt}$ the measure is risk-neutral; under the $T$-forward measure with numeraire the zero-coupon bond $P(t,T)$ the forward price becomes a martingale; under a foreign currency numeraire the foreign interest rate appears as a dividend yield. Changing the numeraire changes drifts but not the quadratic variation, so volatilities are unchanged under equivalent measures for diffusion models.

## Girsanov theorem and change of numeraire: worked example and boundary cases

Suppose a stock has physical expected return $\mu=10$ percent, volatility $\sigma=20$ percent and the continuously compounded risk-free rate is $r=4$ percent. The market price of risk is
$$\lambda=\frac{\mu-r}{\sigma}=\frac{0.10-0.04}{0.20}=0.30.$$
For a sample path with $W_T=-1$ over $T=1$ year, the Radon-Nikodym density for the change of measure is
$$\zeta_T=\exp\left(-0.30(-1)-\frac{1}{2}(0.30)^2(1)\right)=e^{0.255}=1.2905.$$
If the stock trades at 100 dollars and pays a continuous dividend yield of 1 percent, its risk-neutral expected price after one year is
$$E^{\mathbb{Q}}[S_T]=100e^{(0.04-0.01)\times 1}=103.05\text{ dollars}.$$
At the boundary $\lambda=0$, the density is identically one, the two measures coincide and the physical drift already equals the risk-free rate. For constant coefficients the density stays positive for every finite $W_T$, reflecting equivalence of $\mathbb{P}$ and $\mathbb{Q}$.

## Counterexample and common pitfalls

The claim that every equivalent probability measure is risk-neutral is false. Starting from the physical measure with drift $\mu=10$ percent and setting $\lambda=0$ leaves the measure unchanged, so the discounted stock price has drift $\mu-r=6$ percent rather than zero and is not a martingale. Only the particular choice $\lambda=(\mu-r)/\sigma=0.30$ removes the excess drift and produces the risk-neutral measure. Both measures are equivalent on finite horizons because the density $\zeta_T>0$, yet only one satisfies the pricing martingale condition; this example shows why Girsanov's theorem specifies the drift adjustment rather than claiming that any equivalent measure works.

### Common mistake

A common mistake is to think that changing measure changes the volatility of the stock; for equivalent measures on a diffusion, quadratic variation is unchanged and only the drift changes in Girsanov's theorem. Another error is to apply the density formula with the wrong sign or to omit the $-\frac{1}{2}\lambda^2T$ Ito correction, which breaks the martingale property of $\zeta_t$. In numeraire changes, forgetting to convert the drift of the claim as well as the numeraire causes inconsistent pricing, and using a non-integrable $\lambda$ can violate the theorem's hypotheses.

## Related concepts

This lesson builds on Brownian motion, geometric Brownian motion and risk-neutral pricing. It leads to the risk-neutral measure used in Black-Scholes and Monte Carlo pricing, the forward measure for interest-rate derivatives, the foreign-exchange measure for Garman-Kohlhagen options and the martingale pricing framework behind the fundamental theorems of asset pricing.
