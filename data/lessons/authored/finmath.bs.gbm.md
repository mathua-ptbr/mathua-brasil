# Geometric Brownian motion and lognormal returns

Geometric Brownian motion is the standard continuous-time model for a positive stock price. The price itself has a lognormal distribution, while log returns are normal with mean equal to the arithmetic drift minus half the variance rate times time. This distinction between arithmetic drift, expected log return and expected price is essential throughout option pricing.

## Geometric Brownian motion and lognormal returns: definition and assumptions

Let $S_t>0$ follow the geometric Brownian motion stochastic differential equation
$$dS_t=\mu S_t\,dt+\sigma S_t\,dW_t,$$
where $W_t$ is a standard Brownian motion under a probability measure, $\mu\in\mathbb{R}$ is the arithmetic drift and $\sigma>0$ is the volatility. Applying Ito's formula to $\ln S_t$ gives
$$d\ln S_t=\left(\mu-\frac{1}{2}\sigma^2\right)dt+\sigma\,dW_t,$$
so over a horizon $t\ge 0$ the log return is normal:
$$\ln\frac{S_t}{S_0}\sim\mathcal{N}\left(\left(\mu-\frac{1}{2}\sigma^2\right)t,\ \sigma^2 t\right).$$
Equivalently $S_t=S_0\exp((\mu-\frac{1}{2}\sigma^2)t+\sigma W_t)$ is lognormal. Its expectation is $E[S_t]=S_0e^{\mu t}$ and its median is $S_0e^{(\mu-\frac{1}{2}\sigma^2)t}$. The model assumes constant drift and volatility, continuous trading, no jumps, frictionless markets and a single source of Brownian risk. At $t=0$ the formula returns $S_0$; when $\sigma=0$ it reduces to deterministic exponential growth $S_0e^{\mu t}$. Under the risk-neutral measure the same process has drift $r-q$ instead of $\mu$.

## Geometric Brownian motion and lognormal returns: derivation and core formulas

Ito's formula for a smooth function $f(S,t)$ gives
$$df=\left(f_t+\mu S f_S+\frac{1}{2}\sigma^2 S^2 f_{SS}\right)dt+\sigma S f_S\,dW_t.$$
Apply this to $f(S,t)=\ln S$. Then $f_S=1/S$, $f_{SS}=-1/S^2$ and the diffusion coefficient is $\sigma S(1/S)=\sigma$, while the drift is $\mu S(1/S)+\frac{1}{2}\sigma^2 S^2(-1/S^2)=\mu-\frac{1}{2}\sigma^2$. Integrating from 0 to $t$ gives $\ln S_t-\ln S_0=(\mu-\frac{1}{2}\sigma^2)t+\sigma W_t$, and exponentiating gives the closed-form solution. The expectation follows from the moment-generating function of a normal random variable: $E[e^{\sigma W_t}]=e^{\frac{1}{2}\sigma^2t}$, so $E[S_t]=S_0e^{(\mu-\frac{1}{2}\sigma^2)t}e^{\frac{1}{2}\sigma^2t}=S_0e^{\mu t}$. The median is the exponential of the mean log return because the exponential is monotone. Because $\ln$ is concave, Jensen's inequality gives $E[\ln S_t]< \ln E[S_t]$ whenever $\sigma>0$.

## Geometric Brownian motion and lognormal returns: worked example and boundary cases

Suppose a stock trades at $S_0=100$ dollars with arithmetic drift $\mu=8$ percent and volatility $\sigma=20$ percent over $T=1$ year. The expected price is
$$E[S_T]=100e^{0.08}=108.33\text{ dollars},$$
while the median price is
$$S_0e^{(\mu-\frac{1}{2}\sigma^2)T}=100e^{0.08-0.02}=106.18\text{ dollars}.$$
The expected continuously compounded log return in percent is $(\mu-\frac{1}{2}\sigma^2)T\times 100=(0.08-0.02)\times 100=6.00$ percent. The expected log price is $\ln 100+0.06=4.67$, whereas $\ln E[S_T]=4.69$ is slightly larger. At the boundary $\sigma=0$ the median and expected price both equal $100e^{0.08}=108.33$ dollars and the mean log return equals the arithmetic drift times $T$.

## Counterexample and common pitfalls

The claim that the expected log return equals the arithmetic drift $\mu$ is false when volatility is positive. With $\mu=8$ percent and $\sigma=20$ percent over one year, the expected log return is $8-2=6$ percent, not 8 percent. Equivalently the median price 106.18 dollars is below the expected price 108.33 dollars, and $E[\ln S_T]=4.67$ is below $\ln E[S_T]=4.69$. The example satisfies positive volatility and constant parameters, and it illustrates the Ito correction $-\frac{1}{2}\sigma^2$ rather than a violation of the model.

### Common mistake

A common mistake is to model the arithmetic return as normal or to forget the $-\frac{1}{2}\sigma^2$ term in the log-return mean, which overstates median and log-expected prices. Another error is to use the expected price $S_0e^{\mu T}$ as the median or as the expected log price. When moving to risk-neutral pricing the drift must also change from $\mu$ to $r-q$; keeping the physical drift in a pricing expectation produces a price that reflects the asset's expected return rather than no-arbitrage.

## Related concepts

This lesson builds on Brownian motion and Ito's formula and supplies the stochastic process behind the Black-Scholes-Merton PDE. It leads directly to risk-neutral Girsanov drift changes, the lognormal terminal distribution used in closed-form option prices, Feynman-Kac expectations and Monte Carlo simulation of asset paths.
