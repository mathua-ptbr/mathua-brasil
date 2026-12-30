# Feynman-Kac link between PDEs and expectations

The Feynman-Kac theorem connects a parabolic partial differential equation with the expectation of a functional of a stochastic process. In finance it explains why solving the Black-Scholes PDE is equivalent to taking a discounted risk-neutral expectation of the terminal payoff and why zero-coupon bonds and digital options can be computed directly as expectations.

## Feynman-Kac link between PDEs and expectations: definition and assumptions

Let $X_t$ follow a Markov diffusion $dX_t=\mu(t,X_t)\,dt+\sigma(t,X_t)\,dW_t$ and let $r(t,X_t)$ be a discount rate. Suppose $u(t,x)$ is a sufficiently smooth solution of the backward parabolic PDE
$$\frac{\partial u}{\partial t}+\mu(t,x)\frac{\partial u}{\partial x}+\frac{1}{2}\sigma^2(t,x)\frac{\partial^2 u}{\partial x^2}-r(t,x)u=0$$
with terminal condition $u(T,x)=g(x)$ and appropriate growth or boundary conditions. Then the Feynman-Kac representation is
$$u(t,x)=E\left[\left.\exp\left(-\int_t^T r(s,X_s)\,ds\right)g(X_T)\right|X_t=x\right].$$
For constant discount rate $r$ and risk-neutral geometric Brownian motion $dS=(r-q)S\,dt+\sigma S\,dW^{\mathbb{Q}}$, the Black-Scholes PDE is a special case with $g(S)=\max(S-K,0)$ for a call. A zero-coupon bond paying $F$ at $T$ has price $F e^{-r(T-t)}$ with no dependence on the stock process. A cash-or-nothing digital call paying one dollar if $S_T>K$ has price $e^{-rT}\mathbb{Q}(S_T>K)=e^{-rT}N(d_2)$. The theorem assumes measurable coefficients, adequate integrability and regularity for a unique solution, and terminal and boundary conditions compatible with the payoff. When the discount rate is zero, the PDE lacks the $-ru$ term and the representation is a pure expectation; in general the discount factor inside the expectation must use the same short-rate process that appears in the PDE.

## Feynman-Kac link between PDEs and expectations: derivation and core formulas

Apply Ito's formula to the discounted process $Y_t=e^{-\int_0^t r(s,X_s)ds}u(t,X_t)$. Its differential is
$$dY_t=e^{-\int_0^t r ds}\left(u_t+\mu u_x+\frac{1}{2}\sigma^2 u_{xx}-ru\right)dt+e^{-\int_0^t r ds}\sigma u_x\,dW_t.$$
The drift vanishes by the PDE, so under integrability $Y_t$ is a local martingale and, with boundedness or localization, a martingale. Therefore $Y_t=E[Y_T\mid\mathcal{F}_t]$, and substituting $Y_T=e^{-\int_0^T r ds}g(X_T)$ yields the Feynman-Kac formula. For the Black-Scholes call, the expectation is the same risk-neutral integral that leads to $SN(d_1)-Ke^{-rT}N(d_2)$; for a digital claim $g(S)=\mathbf{1}_{S_T>K}$, the expectation reduces to the exercise probability $N(d_2)$ times the discount factor. For expected log price, linearity of expectation and the normal log-return distribution give $E^{\mathbb{Q}}[\ln S_T]=\ln S_0+(r-q-\frac{1}{2}\sigma^2)T$, which also solves the corresponding degenerate linear PDE. The representation makes clear that the PDE drift and the expectation drift must match: using the physical drift $\mu$ in the SDE while retaining risk-neutral discounting in the PDE would price the wrong process.

## Feynman-Kac link between PDEs and expectations: worked example and boundary cases

Take $S=100$, $K=100$, $r=5$ percent, $\sigma=20$ percent, $q=0$ and $T=1$ year. The risk-neutral probability of finishing above the strike is $N(d_2)$ with
$$d_2=\frac{\ln(100/100)+(0.05-0.5(0.20)^2)}{0.20}=\frac{0.03}{0.20}=0.15,$$
so $N(d_2)\approx 0.5596$. The cash-or-nothing digital call price is
$$e^{-0.05}N(0.15)=0.5323\text{ dollars}.$$
A zero-coupon bond paying 100 dollars in one year has price
$$100e^{-0.05}=95.12\text{ dollars}.$$
The risk-neutral expected log stock price is $\ln 100+(0.05-0.02)=4.6352$. At the boundary $r=0$ the discount factors equal one and the digital price equals $N(d_2)$; when the payoff is constant $g(S)=100$, the expectation is deterministic and reduces to the zero-coupon bond price $100e^{-r(T-t)}$ independent of volatility.

## Counterexample and common pitfalls

The claim that Feynman-Kac links a PDE to an undiscounted expectation even when the PDE contains a discount-rate term is false. For the digital claim above, the discounted expectation is $e^{-0.05}N(0.15)\approx 0.5323$ dollars, while omitting the discount factor gives $N(0.15)\approx 0.5596$ dollars. The PDE for the digital price has a $-ru$ term whose effect is precisely to multiply the expectation by $e^{-rT}$; dropping it corresponds to a different PDE with zero discount rate and violates no-arbitrage because receiving one dollar at maturity is worth less than one dollar today. Both numbers use the same $d_2$ and normal probability, so the comparison isolates the discount-rate term.

### Common mistake

A common mistake is to mix the physical drift in the stochastic process with the risk-neutral drift required by the pricing PDE, or to forget the discount factor in the expectation while keeping the $-ru$ term in the PDE. Another error is to apply the representation without checking boundary and growth conditions, which can produce divergent expectations for payoffs growing faster than the process allows. For a constant payoff the stock volatility cancels and the price is a deterministic discount factor; confusing this degenerate case with a general formula that ignores volatility in option payoffs leads to incorrect call prices.

## Related concepts

This lesson builds on geometric Brownian motion, the Black-Scholes PDE and Girsanov's theorem. It underlies risk-neutral option pricing, zero-coupon bond pricing in short-rate models, the pricing of digital and barrier claims and the Monte Carlo estimator whose expectation is justified by the Feynman-Kac representation.
