# Continuous-time convolution integrals

Continuous-time convolution integrates an input against a reversed and shifted system impulse response. It is the continuous counterpart of the discrete convolution sum and the basis for LTI frequency-domain analysis. Piecewise support checks matter because the integration limits move with the output time.

## Definition

For continuous-time signals $x$ and $h$, the convolution integral is $y(t)=(x*h)(t)=\int_{-\infty}^{\infty}x(\tau)h(t-\tau)\,d\tau$, defined when the integral converges absolutely for the $t$ of interest. If both signals are causal, the lower limit becomes zero and the upper limit is $t$. For absolutely integrable signals the operation is commutative and associative. A causal system has impulse response supported on $t\ge0$.

## Convolution of rectangular pulses

Let $x(t)=A$ on $[0,L]$ and $h(t)=B$ on $[0,K]$, both zero outside. For a fixed output time $t$, the integrand is nonzero when $0\le\tau\le L$ and $0\le t-\tau\le K$. The overlap interval is $[\max(0,t-K),\min(L,t)]$ and its length multiplies $AB$. The result rises linearly, reaches a plateau of height $AB\min(L,K)$ and then falls linearly back to zero.

## Convolution with an exponential and a step

For $x(t)=Ae^{-at}u(t)$ with $a>0$ and $h(t)=Bu(t)$, causality limits the integral to $0\le\tau\le t$ for $t\ge0$. The result is $y(t)=AB\int_0^t e^{-a\tau}\,d\tau=AB(1-e^{-at})/a$ for $t\ge0$, and zero for $t<0$. As $t\to\infty$ this approaches the finite value $AB/a$.

## Two exponential kernels and distinct rates

For $x(t)=Ae^{-at}u(t)$ and $h(t)=Be^{-bt}u(t)$ with $a\neq b$, the causal integral evaluates to $y(t)=AB(e^{-at}-e^{-bt})/(b-a)$ for $t\ge0$. The denominator is the difference of the two decay rates. When $b\to a$, this expression takes the repeated-pole limit $ABte^{-at}$ rather than diverging.

## Derivation

Convolution replaces the input by a continuous sum of shifted impulses; the response to an impulse at $\tau$ is $h(t-\tau)$, weighted by $x(\tau)\,d\tau$. For two causal functions the integration range reduces to $[0,t]$. For distinct exponentials, factor out the slower exponential and integrate the remaining exponential over $[0,t]$, then combine the two resulting terms over the common denominator $b-a$. For rectangles, writing the support inequalities for $\tau$ directly gives the moving overlap length.

## Worked example

Let $x(t)=2$ on $[0,4]$ and $h(t)=3$ on $[0,2]$. At $t=5$, the overlap requires $\tau\in[0,4]$ and $5-\tau\in[0,2]$, so $\tau\in[3,4]$. The length is one, hence $y(5)=2\times3\times1=6$. For $x(t)=4e^{-2t}u(t)$ and $h(t)=5u(t)$, at $t=3$ the integral is $20(1-e^{-6})/2=10(1-e^{-6})\approx9.98$. For $x(t)=6e^{-t}u(t)$ and $h(t)=4e^{-3t}u(t)$ at $t=2$, $y(2)=24(e^{-2}-e^{-6})/(3-1)=12(e^{-2}-e^{-6})\approx1.59$.

## Counterexample

Applying the distinct-rate formula to equal rates $a=b$ would divide by $b-a=0$. For $x(t)=e^{-t}u(t)$ and $h(t)=e^{-t}u(t)$ the true convolution is $\int_0^t e^{-\tau}e^{-(t-\tau)}\,d\tau=te^{-t}$, which is finite for every $t\ge0$ and contains the polynomial factor $t$. The singular formula is invalid in this case.

### Common mistake

Learners often forget that the integration limits depend on $t$, or drop the causal support condition and integrate over all real $\tau$. For a causal convolution the upper limit is $t$, not infinity, and for $t<0$ the output is zero. Another error is reversing the sign in $t-\tau$ and integrating from $t$ to zero without correcting limits.

## Related concepts

This lesson builds on Discrete-time convolution sums and Definite integrals and area. It prepares Complex exponentials as LTI eigenfunctions and Continuous-time Fourier transform and duality.
