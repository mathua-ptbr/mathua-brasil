# Short-rate models: Vasicek and Cox-Ingersoll-Ross

Short-rate models describe the instantaneous risk-free rate as a stochastic diffusion and imply the entire zero-coupon yield curve through bond pricing. The Vasicek model uses a Gaussian Ornstein-Uhlenbeck process that allows negative rates, while the Cox-Ingersoll-Ross model uses a square-root diffusion that can keep the short rate nonnegative under the Feller condition.

## Vasicek and CIR short-rate models: definition and assumptions

The Vasicek model specifies the short rate $r_t$ under a probability measure as
$$dr_t=\kappa(\theta-r_t)\,dt+\sigma\,dW_t,$$
where $\kappa>0$ is the speed of mean reversion, $\theta$ is the long-run mean rate, $\sigma>0$ is rate volatility and $W_t$ is Brownian motion. Its conditional expectation is
$$E[r_t]=\theta+(r_0-\theta)e^{-\kappa t},$$
and its conditional variance is $\frac{\sigma^2}{2\kappa}(1-e^{-2\kappa t})$. Because the distribution is Gaussian for every $t>0$, Vasicek assigns positive probability to negative interest rates. The Cox-Ingersoll-Ross model modifies the diffusion coefficient to
$$dr_t=\kappa(\theta-r_t)\,dt+\sigma\sqrt{r_t}\,dW_t,$$
with $\kappa,\theta,\sigma>0$. It shares the same conditional mean formula but keeps $r_t\ge0$ when $r_0\ge0$ and the Feller condition
$$2\kappa\theta\ge\sigma^2$$
holds; when the inequality is strict the origin is inaccessible and the rate stays strictly positive. Both models are affine term-structure models: zero-coupon bond prices have the form $P(t,T)=A(t,T)e^{-B(t,T)r_t}$ with explicit functions of $\kappa,\theta,\sigma$ and maturity. For Vasicek with zero market price of risk, $B=(1-e^{-\kappa T})/\kappa$ and $\ln A=(\theta-\sigma^2/(2\kappa^2))(B-T)-\sigma^2B^2/(4\kappa)$ at $t=0$. The formulas assume constant parameters, Markov diffusion and frictionless bond markets; they do not fit an arbitrary initial yield curve without calibration or time-dependent drift.

## Vasicek and CIR short-rate models: derivation and core formulas

Taking expectations of the Vasicek SDE gives the ordinary differential equation $m'(t)=\kappa(\theta-m(t))$ for $m(t)=E[r_t]$ with $m(0)=r_0$. Separating variables and integrating yields $m(t)=\theta+(r_0-\theta)e^{-\kappa t}$, so the expected rate decays geometrically toward $\theta$ with half-life $\ln 2/\kappa$. Solving the SDE explicitly gives
$$r_t=\theta+(r_0-\theta)e^{-\kappa t}+\sigma\int_0^t e^{-\kappa(t-s)}\,dW_s,$$
whose stochastic integral is Gaussian with variance $\sigma^2\int_0^t e^{-2\kappa(t-s)}ds=\frac{\sigma^2}{2\kappa}(1-e^{-2\kappa t})$. For bond pricing, substitute the affine ansatz $P(t,T)=A(\tau)e^{-B(\tau)r_t}$ with $\tau=T-t$ into the Vasicek pricing PDE and match coefficients of $r_t$ to obtain $B'(\tau)=1-\kappa B(\tau)$ and a scalar ODE for $\ln A$. Solving with $B(0)=0$ gives $B=(1-e^{-\kappa\tau})/\kappa$ and the stated $\ln A$. For CIR the same affine ansatz leads to different Riccati equations because the diffusion coefficient is $\sigma^2r_t$, producing $B(\tau)=2(e^{\gamma\tau}-1)/(( \gamma+\kappa)(e^{\gamma\tau}-1)+2\gamma)$ with $\gamma=\sqrt{\kappa^2+2\sigma^2}$. The squared Bessel boundary classification shows that $r_t$ cannot hit zero when $2\kappa\theta\ge\sigma^2$; when the inequality fails the origin is attainable and the process may spend time at zero.

## Vasicek and CIR short-rate models: worked example and boundary cases

Suppose a Vasicek model has current short rate 5 percent, long-run mean 6 percent and mean-reversion speed $\kappa=0.5$ per year. After $t=2$ years the expected short rate is
$$E[r_2]=6+(5-6)e^{-0.5\times 2}=6-e^{-1}=5.63\text{ percent}.$$
The expected rate moves most of the way toward the long-run mean over four mean-reversion half-lives. For a CIR model with $\kappa=0.5$, $\theta=0.06$ and $\sigma=0.20$, the Feller ratio is
$$\frac{2\kappa\theta}{\sigma^2}=\frac{2(0.5)(0.06)}{0.04}=1.50,$$
which exceeds one, so the origin is inaccessible and the CIR short rate remains strictly positive. At the boundary $\kappa\to0$ the Vasicek SDE becomes Brownian motion with drift $\theta$ and no mean reversion, while the expectation formula tends to $r_0+\theta t$; when $t=0$ the expected rate equals the current rate in both models.

## Counterexample and common pitfalls

The claim that the Vasicek model guarantees nonnegative interest rates is false. For any $t>0$ the Vasicek rate is normally distributed with mean $E[r_t]$ and positive variance $\frac{\sigma^2}{2\kappa}(1-e^{-2\kappa t})$. Even when $r_0=1$ percent, $\theta=1$ percent and $\kappa=0.5$, a positive volatility such as $\sigma=5$ percent gives positive probability to the event $r_t<0$ because the normal density is positive on the entire real line. The model satisfies its SDE with constant positive parameters; the negative-rate probability is a structural feature, not a calibration error. The CIR model addresses this by using $\sigma\sqrt{r_t}$ with the Feller condition, whereas Vasicek does not.

### Common mistake

A common mistake is to confuse the Feller condition with existence of the CIR process: the square-root diffusion has a nonnegative solution without the inequality, but the boundary at zero is attainable when $2\kappa\theta<\sigma^2$ and the rate can hit zero, which is problematic for negative rates and some pricing formulas. Another error is to use the same affine bond coefficients for Vasicek and CIR even though the CIR Riccati equations differ because of the $\sigma^2r_t$ diffusion term. Finally, the expectation formula gives the mean rate, not the whole yield curve; bond prices require the affine $A$ and $B$ functions and a market-price-of-risk assumption.

## Related concepts

This lesson builds on stochastic differential equations, the spot-rate curve and affine bond pricing. It leads to Hull-White no-arbitrage calibration, multi-factor short-rate models, the CIR variance process inside the Heston model and credit-risk structural models that use diffusion processes for firm value.
