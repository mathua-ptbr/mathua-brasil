# Complex exponentials as LTI eigenfunctions

Complex exponentials are eigenfunctions of every stable LTI system: the output is the same exponential multiplied by a complex frequency-dependent scalar. This property converts differential and difference equations into algebraic equations and motivates both Fourier and Laplace analysis. The eigenvalue is the transfer function evaluated at the complex frequency.

## Definition

For a continuous-time LTI system with impulse response $h$, the response to $x(t)=e^{st}$ is $y(t)=H(s)e^{st}$ whenever the Laplace integral $H(s)=\int_{-\infty}^{\infty}h(\tau)e^{-s\tau}\,d\tau$ converges absolutely. For a discrete-time LTI system the response to $x[n]=z^n$ is $y[n]=H(z)z^n$ with $H(z)=\sum_{n=-\infty}^{\infty}h[n]z^{-n}$. On the unit circle $z=e^{j\Omega}$ and imaginary axis $s=j\omega$, these functions are the Fourier transforms. The complex exponential is an eigenfunction with eigenvalue $H(s)$ or $H(e^{j\Omega})$.

## Continuous-time eigenfunction response

For a causal first-order system $h(t)=Ae^{-at}u(t)$ with $a>0$, the eigenvalue at $s=j\omega$ is $H(j\omega)=A/(a+j\omega)$. Its magnitude is $A/\sqrt{a^2+\omega^2}$ and its phase is $-\arctan(\omega/a)$. The input $x(t)=e^{j\omega t}$ produces $y(t)=H(j\omega)e^{j\omega t}$, so a sinusoidal input experiences the same gain and phase at every time.

## DC and frequency response

Setting $s=0$ gives the DC eigenvalue $H(0)=\int h(\tau)\,d\tau$. For $h(t)=Ae^{-at}u(t)$ this is $A/a$, so a constant input of level $C$ produces steady output $CA/a$. The same value is the zero-frequency limit of $H(j\omega)$ and equals the BIBO gain only for nonnegative impulse responses. Constant inputs probe the net area under the impulse response.

## Discrete-time eigenfunctions

For $h[n]=Ar^nu[n]$ with $|r|<1$, the discrete-time eigenvalue is $H(e^{j\Omega})=A/(1-re^{-j\Omega})$. At $\Omega=\pi/2$ the denominator is $1+jr$, so the magnitude is $A/\sqrt{1+r^2}$. Because $e^{j(\Omega+2\pi)n}=e^{j\Omega n}$, the discrete eigenvalue is periodic in $\Omega$ with period $2\pi$.

## Derivation

Substitute $x(t)=e^{st}$ into the convolution integral: $y(t)=\int h(\tau)e^{s(t-\tau)}\,d\tau=e^{st}\int h(\tau)e^{-s\tau}\,d\tau=H(s)e^{st}$. The integral is independent of $t$, so the exponential passes through the system unchanged up to the scalar $H(s)$. The discrete proof is the same with a sum. For the first-order impulse response, evaluating the integral gives $\int_0^{\infty}Ae^{-(a+s)\tau}\,d\tau=A/(a+s)$ when $\operatorname{Re}(s)>-a$.

## Worked example

Take $h(t)=6e^{-2t}u(t)$ and input $x(t)=e^{j4t}$. Then $|H(j4)|=6/\sqrt{2^2+4^2}=6/\sqrt{20}\approx1.3416$, which rounds to 1.34. For a constant input of level 5, $H(0)=6/2=3$, so the output level is $5\times3=15$. In discrete time, $h[n]=12(0.5)^nu[n]$ with $\Omega=\pi/2$ gives $|H(e^{j\pi/2})|=12/\sqrt{1+0.25}=12/\sqrt{1.25}\approx10.73$.

## Counterexample

The unit step impulse response $h(t)=u(t)$ is not absolutely integrable, and its Laplace transform at $s=0$ does not converge. A constant input $x(t)=1$ does not produce a constant multiple of itself; the output is the ramp $y(t)=tu(t)$. Thus the eigenfunction statement requires the defining transform integral to converge, which fails at the pole $s=0$.

### Common mistake

A common error is to assume that any exponential input is an eigenfunction regardless of stability or region of convergence. For an unstable exponential system or a frequency outside the convergence region, the convolution integral diverges and the eigenfunction relation is meaningless. Another error is to confuse the eigenvalue $H(j\omega)$ with its magnitude; the complex value carries both gain and phase.

## Related concepts

This lesson builds on Continuous-time convolution integrals and Exponential functions of a complex variable. It prepares Continuous-time Fourier transform and duality, Bilateral Laplace transform and regions of convergence and Z-transform and discrete regions of convergence.
