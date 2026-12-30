# Nyquist-Shannon sampling theorem

The Nyquist-Shannon sampling theorem states when a continuous-time bandlimited signal can be reconstructed exactly from its samples. It sets a lower bound on the sampling rate in terms of the highest signal frequency. In practice engineers also need an anti-aliasing filter and often choose an oversampling factor above the theoretical limit.

## Definition

A real signal $x(t)$ is bandlimited to $f_{\max}$ when its Fourier transform vanishes for $|f|>f_{\max}$. Ideal point sampling at rate $f_s=1/T_s$ produces the sequence $x[n]=x(nT_s)$. The sampling theorem states that if $f_s>2f_{\max}$, then $x(t)$ is uniquely determined by its samples and can be reconstructed by sinc interpolation $x(t)=\sum_{n}x[n]\,\mathrm{sinc}((t-nT_s)/T_s)$. The Nyquist rate is $2f_{\max}$ and the Nyquist frequency is $f_s/2$.

## Minimum sampling rate

The minimum rate that avoids spectral overlap is twice the highest frequency: $f_{s,\min}=2f_{\max}$. Sampling above this rate leaves a guard band between replicated spectral copies. For example, a signal bandlimited to 12 kHz requires at least 24 kHz sampling. Sampling below the bound causes the copies to overlap and high-frequency energy folds into lower frequencies.

## Sample count over an interval

At the minimum rate $2f_{\max}$ samples per second, a duration $T$ contains $N=2f_{\max}T$ samples. For $f_{\max}=20$ kHz and $T=25$ ms, the count is $2\times20\times25=1000$ samples because kilohertz times milliseconds is dimensionless. Doubling the observation time doubles the sample count at the same rate.

## Oversampling ratio and guard band

The oversampling ratio is $f_s/(2f_{\max})$, which equals one at the Nyquist rate and exceeds one for oversampling. If an anti-aliasing filter requires a transition guard band $g$ below the Nyquist frequency, the maximum usable passband edge becomes $f_s/2-g$. Choosing a larger sampling rate widens the available transition band and relaxes the analog filter order.

## Derivation

Sampling multiplies $x(t)$ by an impulse train of period $T_s$, whose Fourier transform is another impulse train at integer multiples of $f_s$. Multiplication in time becomes convolution in frequency, so the spectrum of the sampled signal is $X_s(f)=\frac{1}{T_s}\sum_{k}X(f-kf_s)$. The copies centered at $kf_s$ each have width $2f_{\max}$. They are disjoint exactly when $f_s- f_{\max}>f_{\max}$, that is $f_s>2f_{\max}$, and then an ideal low-pass filter at $f_s/2$ recovers $X(f)$.

## Worked example

A signal bandlimited to 12 kHz requires a minimum sampling rate of $2\times12=24$ kHz. A signal with $f_{\max}=20$ kHz sampled at its Nyquist rate for 25 ms yields $2\times20\times25=1000$ samples. If a signal with highest frequency 40 kHz is sampled at 100 kHz, the oversampling ratio is $100/(2\times40)=1.25$.

## Counterexample

At the boundary $f_s=2f_{\max}$ reconstruction can fail even though the formula gives equality. Take $f_{\max}=500$ Hz and $f_s=1000$ Hz with $x(t)=\sin(2\pi\cdot500t)$. Every sample at $t=n/1000$ is $\sin(\pi n)=0$, so the sample sequence is identically zero and cannot distinguish the nonzero sinusoid from the zero signal. Strict inequality or careful treatment of the boundary is required for robust reconstruction.

### Common mistake

A common error is to use $f_s=f_{\max}$ instead of $2f_{\max}$, or to confuse the Nyquist rate $2f_{\max}$ with the Nyquist frequency $f_s/2$. Another mistake is to believe that post-sampling digital processing can remove aliasing; once high-frequency content folds into the baseband it is indistinguishable from genuine low-frequency signal. Anti-aliasing must occur before sampling.

## Related concepts

This lesson builds on Continuous-time Fourier transform and duality and Discrete-time Fourier transform and spectral periodicity. It prepares Spectral aliasing and anti-aliasing filters and Decimation, interpolation and polyphase resampling.
