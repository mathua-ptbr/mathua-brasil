# Asian arithmetic and geometric average options

Asian options pay based on the average price of the underlying over a set of observation dates rather than a single terminal price. The geometric average has a tractable lognormal distribution under geometric Brownian motion and admits a closed-form price, while the arithmetic average is a sum of correlated lognormal prices and typically requires numerical methods. By the arithmetic-geometric mean inequality the arithmetic average is at least the geometric average for the same path.

## Asian arithmetic and geometric average options: definition and assumptions

Let observation dates be $0<t_1<\dots<t_n=T$ with equal weights and let $S_{t_i}>0$ be the underlying price at date $t_i$. The arithmetic average is
$$A=\frac{1}{n}\sum_{i=1}^{n}S_{t_i}$$
and the geometric average is
$$G=\left(\prod_{i=1}^{n}S_{t_i}\right)^{1/n}.$$
A fixed-strike arithmetic Asian call pays $\max(A-K,0)$ at maturity, while a geometric Asian call pays $\max(G-K,0)$. Under risk-neutral geometric Brownian motion $dS=(r-q)S\,dt+\sigma S\,dW^{\mathbb{Q}}$, the log prices are jointly normal and $\ln G=\frac{1}{n}\sum_i\ln S_{t_i}$ is normally distributed, so $G$ is lognormal and its call price has a Black-Scholes-like closed form with an adjusted forward and variance. For $n$ equally spaced observations over horizon $T$ with price process starting at $t_0=0$, the variance of the average log price is
$$\operatorname{Var}\left(\frac{1}{n}\sum_{i=1}^{n}\ln S_{t_i}\right)=\sigma^2T\,\frac{(n+1)(2n+1)}{6n^2},$$
which tends to $\sigma^2T/3$ as $n\to\infty$ and equals $\sigma^2T$ when $n=1$ (with $t_1=T$). The arithmetic average does not have a simple normal-lognormal distribution because it sums correlated lognormals, so arithmetic Asian prices are usually computed by Monte Carlo, finite differences or moment matching. The formulas assume continuous trading, constant rate and volatility, no jumps, frictionless markets and either continuous or equally spaced discrete monitoring; when all observed prices are equal, $A=G$ and both payoffs coincide with the corresponding vanilla payoff at that price.

## Asian arithmetic and geometric average options: derivation and core formulas

For the geometric average, take logarithms:
$$\ln G=\frac{1}{n}\sum_{i=1}^{n}\ln S_{t_i}.$$
Let $X_i=\ln S_{t_i}$ with $t_i=iT/n$ and $X_0=\ln S_0$. Under risk-neutral GBM, $X_i-X_{i-1}=(r-q-\frac{1}{2}\sigma^2)\Delta t+\sigma\sqrt{\Delta t}\,Z_i$ with independent standard normal $Z_i$. Then
$$\frac{1}{n}\sum_{i=1}^{n}X_i=X_0+\left(r-q-\frac{1}{2}\sigma^2\right)T\frac{n+1}{2n}+\sigma\sqrt{\frac{T}{n}}\sum_{j=1}^{n}\frac{n-j+1}{n}Z_j,$$
whose mean is $\ln S_0+(r-q-\frac{1}{2}\sigma^2)T(n+1)/(2n)$ and whose variance is $\sigma^2 T\frac{1}{n^3}\sum_{j=1}^{n}(n-j+1)^2=\sigma^2T\frac{(n+1)(2n+1)}{6n^2}$. Therefore $G$ is lognormal with explicit log mean $m_G$ and log variance $v_G$, and a call on $G$ with strike $K$ is priced by $e^{-rT}[e^{m_G+v_G/2}N(d_1)-KN(d_2)]$ with $d_1=(m_G-\ln K+v_G)/\sqrt{v_G}$ and $d_2=d_1-\sqrt{v_G}$. As $n\to\infty$ the sum of squares converges to $\sigma^2T/3$, corresponding to the continuous geometric average $\exp(\frac{1}{T}\int_0^T\ln S_t\,dt)$; for $n=1$ the formula reduces to the vanilla Black-Scholes variance $\sigma^2T$. For the arithmetic average, the sum of lognormals prevents this simple lognormal reduction; moment matching approximates $A$ by a lognormal with the exact first two moments, and control variates using the geometric Asian price reduce Monte Carlo variance. The inequality $A\ge G$ follows from the arithmetic-geometric mean inequality applied to the positive observations, with equality if and only if all observed prices are identical.

## Asian arithmetic and geometric average options: worked example and boundary cases

Suppose a stock is observed at four dates at prices 100, 110, 90 and 120 dollars. The arithmetic average is
$$A=\frac{100+110+90+120}{4}=105.00\text{ dollars},$$
while the geometric average is
$$G=(100\times 110\times 90\times 120)^{1/4}=104.40\text{ dollars}.$$
The arithmetic average exceeds the geometric average as guaranteed by the arithmetic-geometric mean inequality, with a gap of about 0.17 dollars. For a geometric Asian option with $\sigma=20$ percent, horizon $T=1$ year and $n=4$ equally spaced observations, the standard deviation of the average log price is
$$\sigma\sqrt{T}\sqrt{\frac{(4+1)(2\cdot4+1)}{6\cdot4^2}}
=20(1)\sqrt{\frac{45}{96}}=13.69\text{ percent}.$$
As the number of observations grows without bound this approaches $20/\sqrt{3}\approx 11.55$ percent, the continuous-average limit; when $n=1$ it returns 20 percent, the vanilla terminal volatility. If all four observations were equal to 105 dollars, both averages would equal 105 dollars and the gap would be zero.

## Counterexample and common pitfalls

The claim that the arithmetic and geometric averages of the same price path are interchangeable in option pricing is false. For the observations 100, 110, 90 and 120, the arithmetic average is 105.00 dollars and the geometric average is 104.40 dollars; for a strike of 105 dollars the arithmetic Asian call pays $\max(105-105,0)=0$ while the geometric Asian call also pays zero, but for a strike of 104 dollars the arithmetic call pays about 1.00 dollar while the geometric call pays about 0.82 dollars. More generally, because $A\ge G$ on every path, an arithmetic Asian call payoff is at least the geometric Asian call payoff for the same strike, and they are equal only when all observations are identical. The example uses positive prices and the standard equal-weight averaging convention, so it isolates the strict AM-GM inequality rather than an issue with path construction.

### Common mistake

A common mistake is to assume that the arithmetic average of lognormal prices is itself lognormal and apply the Black-Scholes formula to it, which gives an approximation rather than an exact price. Another error is to use the vanilla volatility $\sigma$ for the geometric average; averaging reduces the log variance by a factor that depends on the number and spacing of observations, ranging from one for a single observation to one third in the continuous limit. For discrete monitoring, it is also wrong to assume independent price observations with variance $\sigma^2T$; the log prices are correlated because they share earlier increments. Finally, fixed-strike and floating-strike Asian options have different payoff conventions and require matching the strike treatment in the pricing formula.

## Related concepts

This lesson builds on geometric Brownian motion, the Black-Scholes formula and risk-neutral expectations. It leads to path-dependent option pricing by Monte Carlo and finite differences, control variates using geometric averages, and volatility and variance swap approximations that use realized averages of log returns.
