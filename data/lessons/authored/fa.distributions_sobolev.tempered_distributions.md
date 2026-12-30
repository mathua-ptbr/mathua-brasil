# Tempered distributions

Tempered distributions are continuous linear functionals on the Schwartz space of rapidly decreasing smooth functions. They include all polynomials, locally integrable functions of polynomial growth and derivatives of delta, and they are closed under Fourier transform and differentiation.

## Schwartz space and tempered distributions

The Schwartz space $\mathcal{S}(\mathbb{R}^n)$ consists of smooth functions $\varphi$ such that $\sup_{x\in\mathbb{R}^n}|x^\alpha\partial^\beta\varphi(x)|<\infty$ for all multi-indices $\alpha,\beta$. It is a Frechet space with the countable family of seminorms $p_{\alpha,\beta}(\varphi)=\sup_x|x^\alpha\partial^\beta\varphi(x)|$. A **tempered distribution** is a continuous linear functional $T:\mathcal{S}(\mathbb{R}^n)\to\mathbb{C}$. Continuity means there exist finitely many multi-indices and a constant $C$ with $|T(\varphi)|\le C\sum p_{\alpha_i,\beta_i}(\varphi)$. Every Schwartz function is tempered, every polynomial defines a tempered distribution, and every locally integrable function $f$ satisfying a polynomial growth bound $|f(x)|\le C(1+|x|)^N$ is tempered. The delta distribution and all its derivatives are tempered. The scaling degree of the derivative $D^k\delta$ in $\mathbb{R}^n$ is $n+k$; with $n=4$ and $k=12$ this is 16. Under dilation $\delta$ scales as $\lambda^{-n}$ and each derivative adds one to the scaling degree.

## Operations on tempered distributions

Tempered distributions are closed under differentiation, multiplication by polynomials, dilation and linear changes of variables. Differentiation is defined by $(\partial_jT)(\varphi)=-T(\partial_j\varphi)$ and preserves temperateness because $\partial_j\varphi$ is again Schwartz. Multiplication by a polynomial $p$ is defined by $(pT)(\varphi)=T(p\varphi)$ and preserves temperateness because multiplication by $p$ maps Schwartz functions to Schwartz functions; the resulting estimate uses the polynomial growth of $p$ against the Schwartz seminorms. More general smooth multipliers must satisfy derivative growth bounds to act on $\mathcal{S}'$, so not every smooth function maps tempered distributions into tempered distributions. The Fourier transform of a tempered distribution is defined by duality and is also tempered, which is the main advantage of the Schwartz space over $C_c^\infty$.

## Order of a tempered distribution

For a tempered distribution $T$ one defines its order from the least derivative order needed in a continuity estimate against weighted Schwartz seminorms; every tempered distribution has finite order. The derivative $\delta^{(k)}$ has order $k$, the delta itself has order 0, and a polynomial $p$ as a regular distribution has order 0 in the derivative sense because the weight seminorm absorbs the polynomial growth.

## Theorem

The order of a sum $T+S$ is at most the maximum of the orders of $T$ and $S$: if both are bounded by derivative seminorms up to orders $a$ and $b$ with weights of some orders, then on functions with sufficiently rapid decay the sum is bounded by the maximum of the two bounds.

## Worked example

With $a=4$ and $b=8$ the upper bound is 8.

### Proof sketch

**Proof sketch:** $|(T+S)(\varphi)|\le|T(\varphi)|+|S(\varphi)|\le(C_1+C_2)\max(p_a(\varphi),p_b(\varphi))$ after refining to a common weighted seminorm family.

## Counterexample

The function $f(x)=e^{x^2}$ is locally integrable on $\mathbb{R}$, but it does not define a tempered distribution. The Schwartz function $\varphi(x)=e^{-x^2}$ satisfies $\int_{\mathbb{R}}e^{x^2}e^{-x^2}\,dx=\int_{\mathbb{R}}1\,dx=\infty$, so the integral pairing diverges. This contradicts the claim that every locally integrable function is tempered; polynomial growth is required, and $e^{x^2}$ exceeds every polynomial bound.

### Common mistake

Assuming every distribution is tempered, or treating the Schwartz space as identical to $C_c^\infty$. The delta distribution is both tempered and compactly supported, but the distribution $e^{x^2}$ is neither tempered; on the other hand every compactly supported distribution is tempered, while many tempered distributions have unbounded support.

## Related concepts

This lesson builds on Test functions, Distributions and Fourier analysis on Schwartz space. It prepares Fourier transform of tempered distributions, Sobolev spaces and pseudodifferential operators.
