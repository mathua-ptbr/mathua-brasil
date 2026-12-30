# Structural credit risk and Merton's default model

Merton's structural model treats a firm's equity as a call option on its assets with the debt face value as strike. Default occurs at debt maturity if asset value falls below the promised payment. This limited-liability interpretation links equity value, risky debt value, distance to default and default probability directly to the Black-Scholes pricing framework.

## Structural credit risk and Merton's default model: definition and assumptions

Let the firm's asset value $V_t$ follow geometric Brownian motion
$$dV_t=\mu V_t\,dt+\sigma V_t\,dW_t$$
with asset volatility $\sigma>0$ and expected asset return $\mu$. The firm has a single class of zero-coupon debt with face value $D>0$ maturing at $T$ and no intermediate coupons. At maturity the equity holders receive $\max(V_T-D,0)$ because limited liability lets them default rather than pay more than the firm is worth. Equity value is therefore a European call on the firm's assets with underlying $V$, strike $D$, rate $r$ and volatility $\sigma$:
$$E=V N(d_1)-De^{-rT}N(d_2),\qquad
d_1=\frac{\ln(V/D)+(r+\frac{1}{2}\sigma^2)T}{\sigma\sqrt{T}},\quad d_2=d_1-\sigma\sqrt{T}.$$
The risky debt value is $D_{\text{risky}}=V-E$, which equals a riskless bond minus a put on the assets. Under the risk-neutral measure the probability of default at maturity is
$$\mathbb{Q}(V_T<D)=N(-d_2).$$
The physical distance to default uses the asset expected return $\mu$:
$$DD=\frac{\ln(V/D)+(\mu-\frac{1}{2}\sigma^2)T}{\sigma\sqrt{T}},$$
and $N(-DD)$ gives an approximate physical default probability under the lognormal asset distribution. The model assumes continuous GBM asset value, known simple debt structure with default only at maturity, absolute priority, no bankruptcy costs, constant rate and volatility and frictionless markets. It does not capture intermediate default, multiple debt maturities or stochastic interest rates; extensions add first-passage barriers, jump risk or reduced-form intensity.

## Structural credit risk and Merton's default model: derivation and core formulas

The equity payoff at maturity is $(V_T-D)^+$, the same payoff as a European call on an asset with price $V_T$ and strike $D$. Applying the Black-Scholes formula gives $E=VN(d_1)-De^{-rT}N(d_2)$ with the stated $d_1,d_2$. The debt holders receive $D$ if $V_T\ge D$ and $V_T$ if $V_T<D$, so their payoff is $\min(V_T,D)=D-\max(D-V_T,0)$, the payoff of a riskless zero-coupon bond minus a European put on the firm's assets. By put-call parity, $D_{\text{risky}}=V-E=De^{-rT}-P$, which shows that the credit spread is the yield that compensates for the put value. Under the risk-neutral measure, $\ln(V_T/V)$ is normal with mean $(r-\frac{1}{2}\sigma^2)T$ and variance $\sigma^2T$, so
$$\mathbb{Q}(V_T<D)=\mathbb{Q}\left(\frac{\ln(V_T/V)-(r-\frac{1}{2}\sigma^2)T}{\sigma\sqrt{T}}<\frac{\ln(D/V)-(r-\frac{1}{2}\sigma^2)T}{\sigma\sqrt{T}}\right)=N(-d_2),$$
because the standardized threshold equals $-d_2$ after substituting the definition of $d_1$ and $d_2$. Distance to default uses the same standardization with the physical drift $\mu$, and credit spreads can be computed by comparing the promised yield on debt to the risk-free rate. In the limit $V\gg D$ equity approaches $V-De^{-rT}$ and default probability goes to zero; as $V/D$ falls, equity approaches zero and debt approaches firm value minus recovery.

## Structural credit risk and Merton's default model: worked example and boundary cases

Suppose a firm has asset value $V=150$ dollars, debt face value $D=100$ dollars maturing in one year, risk-free rate $r=5$ percent and asset volatility $\sigma=30$ percent. Then
$$d_1=\frac{\ln(150/100)+(0.05+\frac{1}{2}(0.30)^2)}{0.30}=\frac{0.4055+0.095}{0.30}=1.668,$$
and $d_2=1.668-0.30=1.368$. With $N(d_1)\approx 0.9524$ and $N(d_2)\approx 0.9144$, the equity value is
$$E=150(0.9524)-100e^{-0.05}(0.9144)=55.88\text{ dollars}.$$
The risk-neutral default probability is $N(-d_2)=1-N(d_2)\approx 8.56$ percent. If the expected asset return is $\mu=10$ percent, the physical distance to default is
$$DD=\frac{\ln(1.5)+(0.10-\frac{1}{2}(0.30)^2)}{0.30}=1.53,$$
which corresponds to a physical default probability $N(-DD)$ smaller than the risk-neutral probability when the asset expected return exceeds the risk-free rate. At the boundary $D\to0$ equity approaches the full asset value $V$, risky debt approaches $De^{-rT}$ and default probability approaches zero; when $V$ drops far below $D$ equity approaches zero and default probability approaches one.

## Counterexample and common pitfalls

The claim that the risk-neutral default probability $N(-d_2)$ from Merton equals the real-world default frequency for any asset drift is false. Two firms with the same $V,D,\sigma,T,r$ have the same equity value and the same risk-neutral probability $N(-d_2)$ regardless of their physical asset drifts, yet a firm with expected asset return $\mu=10$ percent has physical distance to default 1.53 and physical default probability $N(-1.53)$, while another with $\mu=2$ percent has a lower distance to default and higher physical default likelihood. Both satisfy the GBM asset-value model; the difference is the measure used to take the expectation. Risk-neutral probabilities are appropriate for pricing derivatives and credit spreads, while physical probabilities require the physical drift and may differ materially.

### Common mistake

A common mistake is to use the physical expected return $\mu$ in the Black-Scholes formula for equity value, which would double-count the risk premium; option pricing uses the risk-free rate $r$ in $d_1,d_2$ while distance to default as a risk-management statistic may use the physical drift $\mu$. Another error is to confuse asset volatility with equity volatility; equity volatility is a nonlinear function of asset volatility and leverage, typically higher than asset volatility due to the call-option leverage effect. The model also assumes a single zero-coupon debt claim and default only at maturity, so applying it to firms with coupons, multiple maturities, dividends or intermediate default requires structural extensions or reduced-form intensity models.

## Related concepts

This lesson builds on the Black-Scholes formula, put-call parity and zero-coupon debt valuation. It leads to reduced-form credit-intensity models and credit default swaps, distance-to-default credit scoring, first-passage structural models with default barriers and the pricing of risky corporate bonds and credit derivatives.
