# Reduced-form intensity models and credit default swaps

Reduced-form credit models treat default as an unpredictable stopping time with an intensity or hazard rate rather than deriving default from firm balance-sheet value. Survival probability is the exponential of the integrated intensity, and credit default swaps transfer default risk in exchange for a periodic premium spread. The approach is tractable for pricing credit-sensitive instruments and calibrating to market CDS quotes.

## Reduced-form intensity models and credit default swaps: definition and assumptions

Let $\tau>0$ be the random default time of a credit issuer and let $\lambda_t\ge0$ be its adapted default intensity or hazard rate. Conditional on survival to time $t$, the instantaneous probability of default over a small interval $[t,t+dt]$ is
$$\mathbb{P}(\tau\in(t,t+dt]\mid\tau>t)=\lambda_t\,dt.$$
The survival probability from 0 to $t$ is therefore $S(t)=\exp(-\int_0^t\lambda_s\,ds)$, and for constant intensity $\lambda>0$ this becomes $S(t)=e^{-\lambda t}$ with default density $f(t)=\lambda e^{-\lambda t}$. In a credit default swap, the protection buyer pays a periodic spread $s$ on notional $N$ until default or maturity $T$, and the protection seller pays $N(1-R)$ at default, where $R\in[0,1]$ is the recovery rate. Ignoring discounting and accrual approximations, equating expected premium and protection payments gives the approximate par spread
$$s\approx\lambda(1-R)$$
for constant intensity and small hazard. With continuous discounting at risk-free rate $r$ and constant $\lambda,R$, the present value of expected credit losses on notional $N$ over $[0,T]$ is
$$\int_0^T e^{-rt}N(1-R)\lambda e^{-\lambda t}\,dt
=N(1-R)\frac{\lambda}{r+\lambda}\left(1-e^{-(r+\lambda)T}\right).$$
The formulas assume constant or deterministic intensity, recovery rate $R$ known and paid at default, independence of recovery and default timing or appropriate conditional expectations, no wrong-way risk and continuous premium accrual for the integral approximation. When $\lambda=0$ the issuer never defaults, survival is one and spreads are zero; when $R=1$ there is no loss given default and protection is worthless. When $T\to\infty$ the expected loss integral converges to $N(1-R)\lambda/(r+\lambda)$ provided $r+\lambda>0$.

## Reduced-form intensity models and credit default swaps: derivation and core formulas

Let $S(t)=\mathbb{P}(\tau>t)$. Over a small interval, the conditional default probability is $\lambda_t dt$, so $S(t+dt)=S(t)(1-\lambda_t dt+o(dt))$. Rearranging gives $S'(t)=-\lambda_t S(t)$ with $S(0)=1$, whose solution is $S(t)=\exp(-\int_0^t\lambda_s ds)$. For constant $\lambda$ the default density is $-S'(t)=\lambda e^{-\lambda t}$. A par CDS equates the premium leg, where the buyer pays $sN$ on surviving dates, to the protection leg, where the seller pays $N(1-R)$ at default. In the simplest continuous-time approximation with no discounting and continuous premium accrual, the premium leg value up to $T$ is $sN\int_0^T S(t)dt$ and the protection leg value is $N(1-R)\int_0^T f(t)dt=N(1-R)(1-S(T))$. Equating them gives $s=(1-R)(1-S(T))/\int_0^T S(t)dt$; for small $\lambda T$ with $S(t)\approx1$ this reduces to $s\approx\lambda(1-R)$. For the expected loss present value, use the survival function inside the expectation: the loss at time $t$ occurs with density $f(t)=\lambda e^{-\lambda t}$ and is discounted at $e^{-rt}$, so
$$ELPV=\int_0^T e^{-rt}N(1-R)\lambda e^{-\lambda t}dt
=N(1-R)\frac{\lambda}{r+\lambda}\left(1-e^{-(r+\lambda)T}\right).$$
This is the integral of discounted expected loss over the horizon. In reduced-form pricing, the intensity can be deterministic or stochastic and calibration to observed CDS spreads solves for $\lambda$ or a piecewise intensity curve given recovery assumptions. The model does not explain why default occurs, unlike structural Merton models; instead it treats default as a jump with conditional intensity, allowing tractable survival and loss calculations.

## Reduced-form intensity models and credit default swaps: worked example and boundary cases

Suppose a credit issuer has constant default intensity $\lambda=5$ percent per year. Over $t=5$ years the survival probability is
$$S(5)=e^{-0.05\times 5}=e^{-0.25}=77.88\text{ percent}.$$
With recovery rate $R=40$ percent, the approximate par CDS spread is
$$s\approx\lambda(1-R)=0.05(1-0.40)=0.03,$$
or 3.00 percent per year. For a bond with notional $N=1000$ dollars, recovery 40 percent, intensity 5 percent, risk-free discount rate 3 percent and horizon $T=3$ years, the expected present value of credit losses is
$$ELPV=1000(0.60)\frac{0.05}{0.03+0.05}\left(1-e^{-(0.03+0.05)3}\right)=80.01\text{ dollars}.$$
At the boundary $t=0$ survival is 100 percent; as $t\to\infty$ with $\lambda>0$ survival tends to zero; when $\lambda=0$ survival stays at 100 percent and the spread and expected loss are zero. A larger recovery rate reduces the loss given default and lowers both the spread and expected loss in direct proportion.

## Counterexample and common pitfalls

The claim that the default probability over a horizon $t$ equals $\lambda t$ for large $t$ is false because $\lambda t$ can exceed one while a probability cannot. With constant intensity $\lambda=20$ percent per year and horizon $t=5$ years, the linear approximation gives $\lambda t=1.0$, which is impossible as a probability, whereas the exact exponential survival formula gives default probability
$$1-S(5)=1-e^{-0.20\times 5}=1-e^{-1}\approx 0.6321,$$
or about 63.21 percent. The example uses a valid positive intensity and horizon, and it shows why survival must use the exponential of minus integrated intensity rather than a first-order linear shortcut once $\lambda t$ is not small.

### Common mistake

A common mistake is to treat the intensity $\lambda$ as the survival probability or to forget the recovery factor in the CDS spread, reporting $s=\lambda$ instead of $\lambda(1-R)$. Another error is to compute expected loss present value with undiscounted probabilities or to use a default density that ignores survival when the intensity varies over time. In reduced-form models, the intensity is defined under a pricing measure for valuation and may include a risk premium relative to physical default frequencies, so calibrating CDS spreads requires the risk-neutral intensity and consistent recovery and day-count assumptions. For stochastic intensities, survival is the expectation of $\exp(-\int\lambda_s ds)$, not simply the exponential of the expected integrated intensity.

## Related concepts

This lesson builds on the Merton structural credit model, probability survival functions and the Poisson process. It leads to CDS and credit-linked note valuation, hazard-rate bootstrapping from market spreads, stochastic-intensity and doubly stochastic default models and wrong-way-risk extensions for counterparty credit exposures.
