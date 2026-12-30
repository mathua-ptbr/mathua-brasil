# Continuous dividends and Garman-Kohlhagen FX options

A continuous dividend yield lowers the stock's ex-dividend growth rate and reduces the cost of carrying the underlying. Merton's formula adjusts the Black-Scholes model by discounting the stock price at the dividend yield and shifting the drift in d1 and d2. Garman-Kohlhagen applies the same structure to foreign exchange, where the foreign interest rate plays the role of a continuous dividend yield.

## Continuous dividends and Garman-Kohlhagen FX options: definition and assumptions

Let $S>0$ be the stock price, $q\ge0$ a continuous dividend yield, $r\in\mathbb{R}$ the continuously compounded risk-free rate, $\sigma>0$ volatility, $T>0$ maturity and $K>0$ strike. Merton's dividend-yield European call and put prices are
$$C=Se^{-qT}N(d_1)-Ke^{-rT}N(d_2),\qquad P=Ke^{-rT}N(-d_2)-Se^{-qT}N(-d_1),$$
where
$$d_1=\frac{\ln(S/K)+(r-q+\frac{1}{2}\sigma^2)T}{\sigma\sqrt{T}},\qquad d_2=d_1-\sigma\sqrt{T}.$$
The put-call parity relation with dividends is $C+Ke^{-rT}=P+Se^{-qT}$, which follows by adding the two formulas and using $N(x)+N(-x)=1$. For Garman-Kohlhagen foreign-exchange options, let $S$ be the domestic currency price of one unit of foreign currency, $K$ the strike in domestic currency, $r_d$ the domestic risk-free rate, $r_f$ the foreign risk-free rate and $\sigma$ the exchange-rate volatility. Then the call price is
$$C_{\text{FX}}=Se^{-r_fT}N(d_1)-Ke^{-r_dT}N(d_2)$$
with $d_1=[\ln(S/K)+(r_d-r_f+\frac{1}{2}\sigma^2)T]/(\sigma\sqrt{T})$ and $d_2=d_1-\sigma\sqrt{T}$, and the put price is $Ke^{-r_dT}N(-d_2)-Se^{-r_fT}N(-d_1)$. Both formulas assume constant rates and yield, continuous dividend or foreign interest accrual, European exercise, geometric Brownian motion under the risk-neutral measure and no jumps or transaction costs. When $q=0$ Merton reduces to Black-Scholes; when $q=r$ the drift term cancels in $d_1$; for FX when $r_d=r_f$ the formula reduces to Black-Scholes with zero dividend yield. A higher dividend yield lowers call prices and raises put prices because it reduces the ex-dividend value of the stock but not the fixed strike payment.

## Continuous dividends and Garman-Kohlhagen FX options: derivation and core formulas

Under the risk-neutral measure the stock with continuous dividend yield follows $dS=(r-q)S\,dt+\sigma S\,dW^{\mathbb{Q}}$, so its risky-discounted price is $e^{-qt}S_t$ rather than $S_t$ itself. Integrating the SDE gives $S_T=S\exp((r-q-\frac{1}{2}\sigma^2)T+\sigma\sqrt{T}Z)$ with $Z\sim\mathcal{N}(0,1)$. The call price is the discounted expectation of $(S_T-K)^+$. Using the same lognormal integral as in Black-Scholes but with $r-q$ in place of $r$ and multiplying the stock term by $e^{-qT}$ yields the Merton formula. Equivalently, define the dividend-adjusted underlying $\tilde S_t=e^{-q(T-t)}S_t$; it has drift $r$ and the same volatility, so Black-Scholes applies to $\tilde S$ with strike $K$ and rate $r$, producing $Se^{-qT}N(d_1)-Ke^{-rT}N(d_2)$. In the foreign-exchange case, the foreign currency is an asset that pays the foreign interest rate $r_f$ continuously, like a dividend yield; pricing with the domestic money-market numeraire gives $Se^{-r_fT}N(d_1)-Ke^{-r_dT}N(d_2)$. The put formula follows from exchange-rate put-call parity or direct integration of $(K-S_T)^+$. For discrete dividends the continuous yield is a convenient approximation between ex-dividend dates; exact treatment requires subtracting the present value of known discrete dividends as in the earlier discrete-dividend lesson.

## Continuous dividends and Garman-Kohlhagen FX options: worked example and boundary cases

Take $S=100$, $K=100$, $r=5$ percent, $q=2$ percent, $\sigma=20$ percent and $T=1$ year. Then
$$d_1=\frac{0+(0.05-0.02+0.02)}{0.20}=0.25,\qquad d_2=0.25-0.20=0.05.$$
Using $N(0.25)\approx 0.5987$ and $N(0.05)\approx 0.5199$, the call price is
$$C=100e^{-0.02}(0.5987)-100e^{-0.05}(0.5199)=9.23\text{ dollars},$$
and the put price is
$$P=100e^{-0.05}N(-0.05)-100e^{-0.02}N(-0.25)=6.33\text{ dollars}.$$
For comparison, with zero dividend yield the same inputs give call 10.45 dollars and put 5.57 dollars, so the 2 percent dividend yield lowers the call and raises the put by about 1.22 dollars and 0.76 dollars respectively, preserving the adjusted parity $C-P=Se^{-qT}-Ke^{-rT}$. For a Garman-Kohlhagen example with spot $S=1.20$, strike $K=1.20$, domestic rate 4 percent, foreign rate 2 percent, volatility 10 percent and one year to expiry, $d_1=(0.04-0.02+0.005)/0.10=0.25$ and $d_2=0.15$, giving a call price of
$$C_{\text{FX}}=1.20e^{-0.02}N(0.25)-1.20e^{-0.04}N(0.15)=0.0590$$
in domestic currency per unit of foreign currency. At the boundary $q=0$ the Merton call equals the standard Black-Scholes call 10.45; when $q=r$ the forward price equals spot and the call becomes a call on an asset with zero drift.

## Counterexample and common pitfalls

The claim that a continuous dividend yield affects calls and puts in the same direction is false. Raising $q$ from 0 to 2 percent lowers the European call from 10.45 to 9.23 dollars because the stock term $Se^{-qT}$ shrinks while the strike discount is unchanged, but it raises the put from 5.57 to 6.33 dollars because the put benefits from the lower ex-dividend stock value underneath its fixed strike. Put-call parity with the term $Se^{-qT}$ reflects both movements consistently. The example uses positive strike and maturity, constant rates and a valid dividend yield, so it isolates the asymmetric effect of dividends on calls and puts.

### Common mistake

A common mistake is to omit the dividend yield from the drift of $d_1$ while keeping $Se^{-qT}$, or to subtract a discrete dollar dividend from $S$ and then also discount at a continuous yield, which double-counts the income. In foreign-exchange options, a frequent error is reversing domestic and foreign rates or treating the foreign rate as a discount rate on the strike rather than as a dividend yield on the spot exchange rate; the domestic rate discounts the domestic strike and the foreign rate discounts the foreign asset. Another error is applying Merton's formula to American options or to discrete dividends without checking early-exercise and timing effects. Finally, in the equity model the forward price equals spot when $q=r$, and in the FX model it equals spot when $r_d=r_f$; these are useful boundary checks on the sign conventions.

## Related concepts

This lesson builds on the Black-Scholes formula, put-call parity and cost-of-carry forward pricing. It leads to option pricing on equity indices with dividend yields, foreign-exchange option pricing and the local-volatility and stochastic-volatility models that generalize the constant-volatility assumption while retaining the dividend and rate structure.
