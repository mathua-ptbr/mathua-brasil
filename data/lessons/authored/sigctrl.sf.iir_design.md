# IIR filters: Butterworth, Chebyshev and bilinear transform

Infinite impulse response filters use feedback to obtain sharp cutoff with low order compared with FIR designs. Classical analog prototypes such as Butterworth and Chebyshev provide standard magnitude shapes, and the bilinear transform maps them to stable discrete-time filters. Frequency prewarping must compensate for the nonlinear mapping of the frequency axis.

## Definition

An IIR filter has rational transfer function with nonzero denominator, recursively using past outputs. The Butterworth low-pass magnitude squared is $|H(j\omega)|^2=1/(1+(\omega/\omega_c)^{2N})$ for order $N$. The Chebyshev type-I passband is $|H(j\omega)|^2=1/(1+\varepsilon^2T_N^2(\omega/\omega_c))$, where $T_N$ is the Chebyshev polynomial and the ripple $R$ in decibels satisfies $\varepsilon=\sqrt{10^{R/10}-1}$. The bilinear transform substitutes $s=\frac{2}{T}\frac{z-1}{z+1}$ with $T=1/f_s$, mapping the unit circle to the imaginary axis and the left half-plane into the unit disk. To place a digital cutoff $f_d$ at $f_d$ after bilinear mapping, prewarp the analog frequency to $f_a=\frac{f_s}{\pi}\tan(\frac{\pi f_d}{f_s})$.

## Butterworth attenuation and order

At a frequency $\omega=r\omega_c$ the Butterworth magnitude is $1/\sqrt{1+r^{2N}}$, so attenuation in decibels is $10\log_{10}(1+r^{2N})$. Higher order increases the slope at the cutoff and makes the passband flatter at the cost of more poles and a sharper phase transition. At $r=1$ every order has attenuation $10\log_{10}2\approx3.01$ dB.

## Chebyshev passband ripple parameter

Chebyshev filters allow equiripple behavior in the passband in exchange for a steeper transition than Butterworth of the same order. The ripple parameter is determined solely by the allowed ripple $R$ in decibels: $\varepsilon=\sqrt{10^{R/10}-1}$. For $R=1$ dB this gives $\varepsilon\approx0.5088$, and for $R=3$ dB it gives $\varepsilon\approx0.9976\approx1.00$.

## Bilinear prewarping

The bilinear transform compresses the entire analog frequency axis onto the finite digital interval $(-f_s/2,f_s/2)$. To achieve a specified digital cutoff $f_d$, an analog prototype cutoff must be placed at the prewarped value $f_a=(f_s/\pi)\tan(\pi f_d/f_s)$. For a quarter-sample-rate cutoff $f_d=f_s/4$, the tangent equals one and the prewarped analog frequency is $f_s/\pi\approx0.3183f_s$, substantially higher than the un-warped value $f_s/4$.

## Derivation

Butterworth poles are obtained by choosing $|H(j\omega)|^2$ with maximally flat derivatives at the origin and placing $2N$ poles on a circle of radius $\omega_c$ in the left half-plane. Substituting into the squared magnitude gives the attenuation formula. Chebyshev polynomials satisfy $T_N(\cos\theta)=\cos(N\theta)$, so in the passband $|H|$ oscillates between 1 and $1/\sqrt{1+\varepsilon^2}$; setting the peak-to-valley ratio to the specified ripple yields $\varepsilon^2=10^{R/10}-1$. The bilinear substitution maps $z=e^{j2\pi f_d/f_s}$ to $s=j\frac{2}{T}\tan(\pi f_d/f_s)$, and dividing by $2\pi$ converts angular to cyclic frequency, producing $f_a=(f_s/\pi)\tan(\pi f_d/f_s)$.

## Worked example

A second-order Butterworth filter at $\omega=2\omega_c$ has attenuation $10\log_{10}(1+2^{4})=10\log_{10}17\approx12.30$ dB. A Chebyshev type-I filter with $R=1$ dB ripple has $\varepsilon=\sqrt{10^{0.1}-1}=\sqrt{0.2589}\approx0.51$. A digital cutoff at one quarter of $f_s=1000$ Hz is prewarped to $f_a=(1000/\pi)\tan(\pi/4)=1000/\pi\approx318.31$ Hz.

## Counterexample

If a designer takes the desired digital cutoff 250 Hz at $f_s=1000$ Hz and sets the analog prototype cutoff directly to 250 Hz without prewarping, the bilinear map places the final digital cutoff where $\tan(\pi f_d/f_s)=\pi/4$, which gives $f_d/f_s=\arctan(\pi/4)/\pi\approx0.2119$ and $f_d\approx211.9$ Hz rather than 250 Hz. The omission shifts the cutoff down by about thirty-eight hertz, showing why prewarping is necessary whenever cutoff accuracy matters.

### Common mistake

Frequent errors include using $10^{R/20}$ instead of $10^{R/10}$ in the ripple parameter, forgetting that $R$ in decibels is a power ratio for magnitude squared and applying the bilinear transform without prewarping. Another mistake is to assume a higher-order filter is always better: high order increases phase lag, numerical sensitivity and the risk of coefficient quantization errors.

## Related concepts

This lesson builds on Poles, zeros and geometric frequency response, Bilateral Laplace transform and regions of convergence and Z-transform and discrete regions of convergence. It prepares Linear-phase FIR digital filters and Kalman-Bucy filtering, LQG and H-infinity robustness.
