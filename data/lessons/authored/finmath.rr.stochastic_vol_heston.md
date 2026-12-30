# Stochastic volatility and the Heston model

Stochastic-volatility models let the instantaneous variance of the underlying follow its own diffusion process rather than remaining constant. The Heston model uses a mean-reverting square-root variance process correlated with stock returns, generating leverage effects and volatility smiles while retaining tractable Fourier pricing formulas for European options.

## Stochastic volatility and the Heston model: definition and assumptions

The Heston model under the risk-neutral measure specifies the stock price $S_t$ and instantaneous variance $v_t$ by
$$\frac{dS_t}{S_t}=(r-q)\,dt+\sqrt{v_t}\,dW_t^S,\qquad
dv_t=\kappa(\theta-v_t)\,dt+\xi\sqrt{v_t}\,dW_t^v,$$
with $dW_t^S\,dW_t^v=\rho\,dt$. The parameters are the mean-reversion speed $\kappa>0$, the long-run variance $\theta>0$, the volatility of variance $\xi>0$ and the correlation $\rho\in[-1,1]$. The variance process is a Cox-Ingersoll-Ross diffusion; its conditional expectation is
$$E[v_t]=\theta+(v_0-\theta)e^{-\kappa t}.$$
The Feller condition $2\kappa\theta\ge\xi^2$ is sufficient for the variance to remain strictly positive when $v_0>0$; when it fails the variance can reach zero. The correlation $\rho$ governs the leverage effect: negative $\rho$ makes stock-price declines coincide with variance increases, producing a downward-sloping implied volatility skew, while nonzero $\xi$ and $\rho$ generate a smile. The instantaneous covariance between stock returns and variance changes is
$$\operatorname{Cov}\left(\frac{dS_t}{S_t},dv_t\right)=\rho\xi v_t\,dt.$$
European option prices do not have an elementary closed form in Heston, but they can be computed by Fourier inversion from the characteristic function of the log stock price or by solving the two-dimensional pricing PDE for $V(S,v,t)$. The model assumes constant parameters, continuous trading, no jumps, equivalent diffusions for variance and stock, and a risk-neutral measure; the variance risk premium or market price of variance risk is often absorbed into the drift parameters under the pricing measure. When $\xi=0$ the variance is deterministic and the model reduces to a time-dependent Black-Scholes case with variance following $\theta+(v_0-\theta)e^{-\kappa t}$; when $\rho=0$ there is no leverage correlation; when $\xi$ and $\rho$ are both zero and $v_0=\theta$, the model reduces to Black-Scholes with constant volatility $\sqrt{\theta}$.

## Stochastic volatility and the Heston model: derivation and core formulas

The variance SDE is the CIR process, so taking expectations of $dv_t=\kappa(\theta-v_t)dt+\xi\sqrt{v_t}dW_t^v$ yields the linear ODE $m_v'(t)=\kappa(\theta-m_v(t))$ for $m_v(t)=E[v_t]$. Solving with $m_v(0)=v_0$ gives $m_v(t)=\theta+(v_0-\theta)e^{-\kappa t}$. The Feller condition follows from the boundary classification of the squared Bessel process associated with CIR: comparing the drift $\kappa\theta$ near zero with the diffusion coefficient $\xi^2v/2$ shows that the drift away from zero dominates when $2\kappa\theta\ge\xi^2$, making zero unattainable; otherwise zero is attainable and may be reflecting. For option pricing, the Heston PDE is
$$V_t+\frac{1}{2}vS^2V_{SS}+\rho\xi vSV_{Sv}+\frac{1}{2}\xi^2vV_{vv}+(r-q)SV_S+\kappa(\theta-v)V_v-rV=0,$$
with terminal payoff $V(S,v,T)=\max(S-K,0)$ or $(K-S)^+$ and appropriate boundary conditions. Because the characteristic function of $\ln S_T$ is known in closed form under the affine structure of the Heston model, the call price can be obtained by the Gil-Pelaez or Carr-Madan Fourier inversion integral; this is faster and more accurate than solving the PDE in two dimensions. The leverage covariance follows directly from the quadratic covariation of the two SDEs: $\operatorname{Cov}(dS/S,dv)=\rho\xi v\,dt$. The implied volatility surface produced by Heston has skew and term structure determined by $\rho,\xi,\kappa,\theta$ and $v_0$, which is why the model can calibrate both the level and shape of market smiles better than constant-volatility Black-Scholes.

## Stochastic volatility and the Heston model: worked example and boundary cases

Suppose a Heston model has initial variance $v_0=0.04$ (corresponding to initial volatility 20 percent), long-run variance $\theta=0.09$ (long-run volatility 30 percent), mean-reversion speed $\kappa=0.5$ and volatility of variance $\xi=0.30$. After $t=2$ years the expected variance is
$$E[v_2]=0.09+(0.04-0.09)e^{-0.5\times 2}=0.09-0.05e^{-1}=0.07.$$
The Feller ratio is
$$\frac{2\kappa\theta}{\xi^2}=\frac{2(0.5)(0.09)}{0.09}=1.00,$$
which exceeds one, so with $v_0>0$ the variance remains strictly positive. With correlation $\rho=-0.60$, the instantaneous covariance between stock returns and variance changes at time zero is
$$\rho\xi v_0=(-0.60)(0.30)(0.04)=-0.01.$$
The negative covariance is the leverage effect: negative stock shocks tend to raise variance, which raises the price of down-side puts and creates a negative skew in implied volatility. At the boundary $t=0$ the expected variance equals $v_0=0.04$; as $t\to\infty$ it approaches $\theta=0.09$; when $\xi=0$ the variance follows a deterministic exponential path and the model reduces to the time-dependent Black-Scholes variance case.

## Counterexample and common pitfalls

The claim that a constant-volatility Black-Scholes model can reproduce a non-flat implied volatility smile is false, and likewise the claim that Heston with $\xi>0$ and $\rho\ne0$ must produce a flat smile is false. In Heston the random variance process and its correlation with stock returns make the risk-neutral distribution of $\ln S_T$ non-normal with heavier tails and skewness; for example, with $\rho=-0.60$ and $\xi=0.30$, downward stock moves are associated with variance increases, which makes out-of-the-money puts relatively more expensive and produces upward implied volatility at low strikes. The parameters satisfy positivity and the Feller condition, yet the resulting Black-Scholes implied volatility varies with strike, so a single constant volatility cannot match all quoted options. The counterexample respects the Heston dynamics and isolates the source of the smile as stochastic variance and leverage rather than a violation of no-arbitrage.

### Common mistake

A common mistake is to confuse variance $v_t$ with volatility $\sqrt{v_t}$ when plugging numbers into the Heston SDE or when comparing with Black-Scholes volatility quotes; volatility of 20 percent corresponds to $v_0=0.04$, not $v_0=0.20$. Another error is to assume the Feller condition is required for the model to be well posed; the variance process still has a nonnegative solution when $2\kappa\theta<\xi^2$, but zero becomes attainable and numerical schemes must handle the boundary. A third mistake is to use a crude Euler scheme that allows negative variance, producing imaginary stock volatilities; full-truncation or QE schemes preserve nonnegativity. Finally, the correlation sign matters: negative $\rho$ corresponds to equity leverage and a downward skew, not upward skew, and the variance risk premium should be reflected in the drift under the pricing measure.

## Related concepts

This lesson builds on geometric Brownian motion, the CIR short-rate process and implied volatility smiles. It connects to local volatility and Dupire's equation, Fourier and simulation methods for exotic option pricing, volatility-surface calibration and variance-swap and volatility-arbitrage analysis.
