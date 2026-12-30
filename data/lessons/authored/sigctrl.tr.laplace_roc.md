# Bilateral Laplace transform and regions of convergence

The bilateral Laplace transform extends the Fourier transform to a complex frequency variable $s=\sigma+j\omega$ and requires a region of convergence in the $s$ plane. Right-sided and left-sided exponential signals produce half-plane regions while two-sided signals produce vertical strips. The region of convergence must accompany any rational transform because the same algebraic expression can describe different time-domain signals.

## Definition

The bilateral Laplace transform of a signal $x(t)$ is $X(s)=\int_{-\infty}^{\infty}x(t)e^{-st}\,dt$ for complex $s$ values where the integral converges absolutely. The region of convergence is an open vertical strip, half-plane or the entire plane determined by growth bounds on $x(t)$. For $x(t)=Ae^{-at}u(t)$ with real $a$, the transform is $A/(s+a)$ and the region is $\operatorname{Re}(s)>-a$. For $x(t)=Ae^{bt}u(-t)$ with real $b$, the transform is $-A/(s-b)$ and the region is $\operatorname{Re}(s)<b$.

## Causal exponentials and evaluation inside the ROC

On the right half-plane $\operatorname{Re}(s)>-a$, the causal exponential $Ae^{-at}u(t)$ transforms to $A/(s+a)$. Evaluating at a real point $s_0>-a$ gives $A/(s_0+a)$. Points on or left of the vertical line $\operatorname{Re}(s)=-a$ lie outside the region and the defining integral diverges, even though the algebraic rational expression still produces a finite number there.

## Two-sided signals and strip of convergence

A signal $Ae^{-at}u(t)+Be^{bt}u(-t)$ with $a>0$ and $b>0$ has a right-sided exponential part converging for $\operatorname{Re}(s)>-a$ and a left-sided part converging for $\operatorname{Re}(s)<b$. The intersection is the vertical strip $-a<\operatorname{Re}(s)<b$, a region of width $a+b$. If $b\le -a$ the two halves do not overlap and the bilateral transform does not exist.

## Multiplication by t and repeated poles

Differentiating the transform with respect to $s$ multiplies the time signal by $-t$: $\mathcal{L}\{t x(t)\}=-dX(s)/ds$ within the same region of convergence. For $x(t)=Ae^{-at}u(t)$, this gives $\mathcal{L}\{t x(t)\}=A/(s+a)^2$. Multiplication by $t$ raises the pole order from one to two without changing the vertical convergence boundary.

## Derivation

Integrate the causal exponential from zero to infinity: $\int_0^{\infty}Ae^{-at}e^{-st}\,dt=A/(s+a)$ provided $\operatorname{Re}(s+a)>0$. For the left-sided exponential integrate from negative infinity to zero: $\int_{-\infty}^{0}Be^{bt}e^{-st}\,dt=B/(b-s)$ provided $\operatorname{Re}(s-b)<0$. Linearity adds the two rational terms when the two convergence half-planes overlap. Differentiating $X(s)$ with respect to $s$ places a factor $-t$ under the integral sign, which yields $\int t x(t)e^{-st}\,dt=-dX/ds$.

## Worked example

For $x(t)=6e^{-2t}u(t)$, the transform is $6/(s+2)$ on $\operatorname{Re}(s)>-2$. At $s=3$ the value is $6/(3+2)=1.20$. The two-sided signal $3e^{-2t}u(t)+4e^{5t}u(-t)$ has strip $-2<\operatorname{Re}(s)<5$ of width 7. For $x(t)=4e^{-t}u(t)$, the transform of $tx(t)$ is $4/(s+1)^2$, which at $s=2$ equals $4/9\approx0.44$.

## Counterexample

The exponential $x(t)=e^{2t}u(t)$ has transform $1/(s-2)$ only for $\operatorname{Re}(s)>2$. Plugging $s=0$ into the rational expression gives $-1/2$, but the defining integral $\int_0^{\infty}e^{2t}\,dt$ diverges. The algebraic value outside the region of convergence has no meaning for this signal, which demonstrates why a rational transform alone is incomplete.

### Common mistake

A common error is to ignore the region of convergence and treat rational transforms as unique without conditions. Another is to use the unilateral formula on a signal that has a nonzero left-sided part, losing the strip boundary and the pole contribution from negative time. Always determine the growth of $x(t)$ as $t\to+\infty$ and $t\to-\infty$ before writing the region.

## Related concepts

This lesson builds on BIBO stability and absolute summability and Laplace transforms. It prepares Poles, zeros and geometric frequency response, Z-transform and discrete regions of convergence and Closed-loop feedback, sensitivity and disturbance rejection.
