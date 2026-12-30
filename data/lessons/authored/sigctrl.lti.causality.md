# Causality and impulse-response support

Causality means a system cannot produce an output before the input that causes it arrives. For linear time-invariant systems this physical requirement becomes a support condition on the impulse response. Causality constrains convolution limits and determines whether a practical real-time implementation is possible.

## Definition

A system is causal when the output at time $t$ depends only on input values $x(\tau)$ with $\tau\le t$ for all initial states and inputs. In particular, a causal system with zero initial rest satisfies $x(t)=0$ for all $t<t_0\Rightarrow y(t)=0$ for all $t<t_0$. For an LTI system with impulse response $h$, causality is equivalent to $h(t)=0$ for $t<0$ in continuous time and $h[n]=0$ for $n<0$ in discrete time. A finite-horizon causal convolution evaluates upper limits at the current output time rather than at infinity.

## Impulse-response support test

The impulse response is the output to an impulse applied at time zero. If $h(t)$ is nonzero for any $t<0$, an impulse at zero produces output before it was applied, so the system is noncausal. Conversely, when $h(t)$ vanishes for negative time, the convolution integral only reads input values at times no later than $t$. For discrete systems the same test reads $h[n]=0$ for all negative integers.

## Delayed inputs and outputs

If a causal LTI system has impulse response $h$ and the input is delayed by $t_d$, then the output is delayed by the same amount. For first-order $h(t)=Ae^{-at}u(t)$ driven by $u(t-t_d)$, the output at $T\ge t_d$ is $A(1-e^{-a(T-t_d)})/a$. The delay $T-t_d$, not the absolute time $T$, enters the exponent. For an impulse input $\delta[n-n_0]$, the output at $n\ge n_0$ is simply $h[n-n_0]$.

## Finite windows and causal sums

When $h[n]$ is supported on $0\le n\le L-1$ and the input is the step $x[n]=Au[n]$, the output at $n$ sums only the taps that see a past or present input. The number of active taps is $\min(n+1,L)$, so $y[n]=A\min(n+1,L)$. The output rises in steps until the window fills, then holds constant. A causal anti-aliasing or smoothing filter therefore cannot respond before its first input arrives.

## Derivation

Write the convolution output $y(t)=\int h(\tau)x(t-\tau)\,d\tau$. Causality of $h$ means $h(\tau)=0$ for $\tau<0$, so the integral runs from 0 to $\infty$ instead of over all real numbers. If $x(t)=0$ for $t<t_d$, then $x(t-\tau)=0$ whenever $t-\tau<t_d$, that is $\tau>t-t_d$. Intersecting this with $\tau\ge0$ gives the effective upper limit $t-t_d$ and hence the delayed first-order response.

## Worked example

Take the causal system $h(t)=5e^{-2t}u(t)$ with input $x(t)=u(t-2)$. At $T=5$, the elapsed causal window is $T-t_d=3$, so $y(5)=5(1-e^{-6})/2=2.5(1-0.002479)\approx2.49$. For the discrete causal response $h[n]=8/2^n$ for $n\ge0$ and zero otherwise, input $\delta[n-2]$ produces at $n=5$ the value $h[5-2]=8/2^3=1.00$. For the FIR filter $h[n]=1$ on $0\le n\le7$ and step input $x[n]=6u[n]$, at $n=14$ the sum uses all eight taps, giving $6\times8=48$.

## Counterexample

The impulse response $h(t)=e^{t}u(-t)$ is supported entirely on negative time. It is noncausal: an impulse at $t=0$ produces a nonzero response at $t<0$. Its bilateral Laplace transform exists in a left-half-plane region of convergence, which shows why the region of convergence must be specified alongside a transform when causality matters.

### Common mistake

Causality and stability are often conflated. A causal system can be unstable, as with $h(t)=e^{t}u(t)$, and a noncausal system can be stable, as with $h(t)=e^{-|t|}$. A second error is applying $h[t-t_d]$ when the system shift enters the convolution variable with the opposite sign; always check the support inequality directly.

## Related concepts

This lesson builds on Unit impulse, unit step and sifting property and Linearity, time invariance and memory. It prepares BIBO stability and absolute summability and Bilateral Laplace transform and regions of convergence.
